// Command compare porównuje zapis liczb z odniesieniem ECMAScript (kryterium K2, ADR 0001): generuje z ustalonego
// ziarna ciąg wartości float64, podaje go Node.js (reference.js, czarna skrzynka: String(liczba), czyli
// Number::toString z ECMA-262, którego wymaga RFC 8785) i porównuje każdy wiersz z zapisem kandydata.
//
// Wsad jest wyznaczony ziarnem i liczbą wartości (numbers.go), więc każdy może go odtworzyć; wynik niesie skrót
// SHA-256 całego wyjścia odniesienia, czyli dwa przebiegi z tym samym ziarnem i tą samą liczbą wartości dają ten
// sam skrót, jeśli odniesienia są zgodne.
//
// Kandydat to jcs.AppendNumber. Wyrocznia pośrednia formatECMAScript (numbers.go) została w testach narzędzia:
// sprawdza samo narzędzie niezależnie od biblioteki.
//
// Użycie (z katalogu głównego repozytorium):
//
//	go -C tools/compare run .                                       # 10⁷ wartości, podsumowanie na wyjściu
//	go -C tools/compare run . -n 100000                             # krótszy przebieg
//	go -C tools/compare run . -raw ../../docs/results/numbers.tsv   # surowy wynik do publikacji
//
// Kod wyjścia: 0 przy pełnej zgodności, 1 przy różnicy albo błędzie odniesienia, 2 przy błędnych argumentach.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/polestorm/gosigngo/jcs"
)

//go:embed reference.js
var referenceScript string

// maxReported to liczba różnic zapisywanych w wyniku; dalsze są tylko liczone.
const maxReported = 50

type classResult struct {
	name       string
	count      int
	mismatches int
}

type mismatch struct {
	class     string
	bits      uint64
	reference string
	candidate string
}

type report struct {
	seed       uint64
	classes    []classResult
	mismatches []mismatch
	digest     string // SHA-256 wyjścia odniesienia
	elapsed    time.Duration
}

func (r *report) total() (count, mismatches int) {
	for _, c := range r.classes {
		count += c.count
		mismatches += c.mismatches
	}
	return
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("compare", flag.ContinueOnError)
	flags.SetOutput(stderr)
	n := flags.Int("n", 10_000_000, "number of random bit patterns (class \"bits\"); the other classes scale with it")
	seed := flags.Uint64("seed", defaultSeed, "seed of the generator")
	node := flags.String("node", "node", "the Node.js binary used as the reference")
	raw := flags.String("raw", "", "write the raw result (TSV) to this file")
	root := flags.String("root", "../..", "repository root (for the commit in the raw result)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *n < 0 || flags.NArg() > 0 {
		fmt.Fprintln(stderr, "compare: bad arguments")
		return 2
	}
	version, err := nodeVersion(*node)
	if err != nil {
		fmt.Fprintln(stderr, "compare:", err)
		return 1
	}
	rep, err := compare(*node, *seed, *n, candidate)
	if err != nil {
		fmt.Fprintln(stderr, "compare:", err)
		return 1
	}
	var out bytes.Buffer
	writeRaw(&out, rep, version, "gosigngo jcs.AppendNumber", gitCommit(*root))
	if *raw != "" {
		if err := os.MkdirAll(filepath.Dir(*raw), 0o755); err != nil {
			fmt.Fprintln(stderr, "compare:", err)
			return 1
		}
		if err := os.WriteFile(*raw, out.Bytes(), 0o644); err != nil {
			fmt.Fprintln(stderr, "compare:", err)
			return 1
		}
	}
	stdout.Write(out.Bytes())
	if _, bad := rep.total(); bad > 0 {
		return 1
	}
	return 0
}

// candidate zapisuje liczbę pakietem jcs; wsad zawiera tylko liczby skończone, więc błąd jest różnicą.
func candidate(f float64) string {
	b, err := jcs.AppendNumber(nil, f)
	if err != nil {
		return "error: " + err.Error()
	}
	return string(b)
}

// compare podaje odniesieniu wszystkie klasy wsadu jednym strumieniem i porównuje wiersz po wierszu z kandydatem.
// Wsad jest generowany dwa razy z tego samego ziarna: raz dla odniesienia, raz dla kandydata.
func compare(node string, seed uint64, n int, candidate func(float64) string) (*report, error) {
	start := time.Now()
	cmd := exec.Command(node, "-e", referenceScript)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting the reference: %w", err)
	}
	writeErr := make(chan error, 1)
	go func() {
		w := bufio.NewWriterSize(stdin, 1<<16)
		var buf [8]byte
		for _, c := range classes(seed, n) {
			for i := 0; i < c.count; i++ {
				binary.LittleEndian.PutUint64(buf[:], math.Float64bits(c.next()))
				if _, err := w.Write(buf[:]); err != nil {
					writeErr <- err
					return
				}
			}
		}
		if err := w.Flush(); err != nil {
			writeErr <- err
			return
		}
		writeErr <- stdin.Close()
	}()

	rep := &report{seed: seed}
	hash := sha256.New()
	lines := bufio.NewScanner(io.TeeReader(stdout, hash))
	short := false
	for _, c := range classes(seed, n) {
		res := classResult{name: c.name, count: c.count}
		for i := 0; i < c.count && !short; i++ {
			if !lines.Scan() {
				short = true
				break
			}
			f := c.next()
			got, want := candidate(f), lines.Text()
			if got != want {
				res.mismatches++
				if len(rep.mismatches) < maxReported {
					rep.mismatches = append(rep.mismatches, mismatch{c.name, math.Float64bits(f), want, got})
				}
			}
		}
		rep.classes = append(rep.classes, res)
	}
	extra := lines.Scan()
	io.Copy(io.Discard, stdout)
	werr := <-writeErr
	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("the reference failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	switch {
	case werr != nil:
		return nil, fmt.Errorf("writing to the reference: %w", werr)
	case lines.Err() != nil:
		return nil, lines.Err()
	case short:
		return nil, fmt.Errorf("the reference printed fewer lines than values sent")
	case extra:
		return nil, fmt.Errorf("the reference printed more lines than values sent")
	}
	rep.digest = hex.EncodeToString(hash.Sum(nil))
	rep.elapsed = time.Since(start)
	return rep, nil
}

// nodeVersion zwraca wersje Node.js i silnika V8 jako jeden wiersz.
func nodeVersion(node string) (string, error) {
	out, err := exec.Command(node, "-p", "'Node.js ' + process.version + ', V8 ' + process.versions.v8").Output()
	if err != nil {
		return "", fmt.Errorf("the reference %q does not run: %w", node, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// gitCommit zwraca skrót bieżącego commitu z dopiskiem przy niezatwierdzonych zmianach albo „none”, gdy repozytorium
// nie ma jeszcze commitu.
func gitCommit(root string) string {
	out, err := exec.Command("git", "-C", root, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "none"
	}
	commit := strings.TrimSpace(string(out))
	if status, err := exec.Command("git", "-C", root, "status", "--porcelain").Output(); err == nil && len(bytes.TrimSpace(status)) > 0 {
		commit += " (uncommitted changes)"
	}
	return commit
}

// writeRaw zapisuje surowy wynik: nagłówek z warunkami przebiegu, wiersz na klasę wsadu, potem różnice.
func writeRaw(w io.Writer, rep *report, reference, candidate, commit string) {
	count, bad := rep.total()
	fmt.Fprintf(w, "# number serialization: candidate against the ECMAScript reference (K2)\n")
	fmt.Fprintf(w, "# date\t%s\n", time.Now().UTC().Format("2006-01-02"))
	fmt.Fprintf(w, "# commit\t%s\n", commit)
	fmt.Fprintf(w, "# reference\t%s\n", reference)
	fmt.Fprintf(w, "# candidate\t%s\n", candidate)
	fmt.Fprintf(w, "# go\t%s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(w, "# seed\t0x%016x\n", rep.seed)
	fmt.Fprintf(w, "# reference output sha256\t%s\n", rep.digest)
	fmt.Fprintf(w, "# elapsed\t%s\n", rep.elapsed.Round(100*time.Millisecond))
	fmt.Fprintf(w, "class\tvalues\tmismatches\n")
	for _, c := range rep.classes {
		fmt.Fprintf(w, "%s\t%d\t%d\n", c.name, c.count, c.mismatches)
	}
	fmt.Fprintf(w, "total\t%d\t%d\n", count, bad)
	if len(rep.mismatches) > 0 {
		fmt.Fprintf(w, "# first mismatches\nclass\tieee754\treference\tcandidate\n")
		for _, m := range rep.mismatches {
			fmt.Fprintf(w, "%s\t%016x\t%s\t%s\n", m.class, m.bits, m.reference, m.candidate)
		}
	}
}
