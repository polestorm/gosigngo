// Command bench mierzy kryterium K7 (ADR 0001): podpis z pieczęcią < 1 ms, weryfikacja 10 000 podpisów < 1 s,
// kanonikalizacja 1 MB JSON < 20 ms. Wsad jest generowany deterministycznie (bez plików), klucz powstaje
// z ustalonego ziarna. Każdy pomiar to -runs powtórzeń; wynikiem jest mediana, a kryterium jest spełnione, gdy
// mediana jest poniżej progu. Metoda: docs/methodology.md.
//
// Użycie (z katalogu głównego repozytorium):
//
//	go -C tools/bench run .                                      # podsumowanie na wyjściu
//	go -C tools/bench run . -raw ../../docs/results/bench.tsv    # surowy wynik do publikacji
//	go -C tools/bench run . -host "Apple M4, 10 cores"           # opis sprzętu w wyniku
//
// Kod wyjścia: 0, gdy wszystkie trzy progi są spełnione, 1 w przeciwnym razie, 2 przy błędnych argumentach.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/polestorm/gosigngo/ceremony"
	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
	"github.com/polestorm/gosigngo/signature"
	"github.com/polestorm/gosigngo/verify"
)

type measurement struct {
	name      string
	what      string
	threshold time.Duration
	runs      []time.Duration
}

func (m *measurement) median() time.Duration {
	s := append([]time.Duration(nil), m.runs...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return s[len(s)/2]
}

func (m *measurement) minMax() (time.Duration, time.Duration) {
	lo, hi := m.runs[0], m.runs[0]
	for _, r := range m.runs {
		lo, hi = min(lo, r), max(hi, r)
	}
	return lo, hi
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("bench", flag.ContinueOnError)
	flags.SetOutput(stderr)
	runs := flags.Int("runs", 15, "repetitions of each measurement; the result is the median")
	raw := flags.String("raw", "", "write the raw result (TSV) to this file")
	root := flags.String("root", "../..", "repository root (for the commit in the raw result)")
	host := flags.String("host", "", "description of the hardware for the raw result")
	export := flags.String("export", "", "instead of the K7 measurements: size and time of exports with this many record versions (comma-separated), 4 signatures each")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *runs < 1 || flags.NArg() > 0 {
		fmt.Fprintln(stderr, "bench: bad arguments")
		return 2
	}
	if *export != "" {
		var out bytes.Buffer
		if err := measureExports(&out, *export, gitCommit(*root), *host); err != nil {
			fmt.Fprintln(stderr, "bench:", err)
			return 1
		}
		if *raw != "" {
			if err := os.WriteFile(*raw, out.Bytes(), 0o644); err != nil {
				fmt.Fprintln(stderr, "bench:", err)
				return 1
			}
		}
		stdout.Write(out.Bytes())
		return 0
	}
	ms, err := measure(*runs)
	if err != nil {
		fmt.Fprintln(stderr, "bench:", err)
		return 1
	}
	var out bytes.Buffer
	ok := writeRaw(&out, ms, gitCommit(*root), *host)
	if *raw != "" {
		if err := os.MkdirAll(filepath.Dir(*raw), 0o755); err == nil {
			err = os.WriteFile(*raw, out.Bytes(), 0o644)
		}
		if err != nil {
			fmt.Fprintln(stderr, "bench:", err)
			return 1
		}
	}
	stdout.Write(out.Bytes())
	if !ok {
		return 1
	}
	return 0
}

// document buduje deterministycznie dokument JSON o rozmiarze co najmniej size bajtów: tablica obiektów
// z nazwami w kolejności odwrotnej do kanonicznej, napisami z polskimi znakami i sekwencjami ucieczki, liczbami
// całkowitymi, ułamkami i zapisem wykładniczym, zagnieżdżonymi obiektami i tablicami.
func document(size int) []byte {
	var b bytes.Buffer
	b.WriteString(`{"records": [`)
	for i := 0; b.Len() < size; i++ {
		if i > 0 {
			b.WriteString(",\n ")
		}
		b.WriteString(`{"version": ` + strconv.Itoa(i%7+1))
		b.WriteString(`, "title": "Procedura P-` + strconv.Itoa(i) + ` zażółć gęślą jaźń\n\t\"cytat\""`)
		b.WriteString(`, "status": "approved", "ratio": ` + strconv.FormatFloat(float64(i)/8, 'f', -1, 64))
		b.WriteString(`, "limits": [1e-` + strconv.Itoa(i%9+1) + `, ` + strconv.Itoa(i*1000) + `.50, true, null]`)
		b.WriteString(`, "id": "` + strconv.Itoa(1000000+i) + `", "attrs": {"z": [], "a": {}, "m": {"k": "v", "b": [1, 2, 3]}}}`)
	}
	b.WriteString(`], "format": 1}`)
	return b.Bytes()
}

type accept struct{}

func (accept) Reauthenticate(_ context.Context, s ceremony.Session, _ ceremony.Credentials, _ ceremony.Components) (ceremony.Authentication, error) {
	return ceremony.Authentication{AccountID: s.AccountID, Name: "Bench Person", Method: "password+totp"}, nil
}
func (accept) MaySign(context.Context, ceremony.Attempt) error        { return nil }
func (accept) SignatureAttempt(context.Context, ceremony.Event) error { return nil }

// fixture buduje wspólny wsad pomiarów: klucz instalacji z ustalonego ziarna, rejestr z kluczem korzenia,
// podpisującego z uwierzytelnieniem i polityką, które zawsze się zgadzają, treść zapisu ok. 2 KiB i żądanie
// podpisu zapisu o numerze i.
func fixture() (seal.Keys, *ceremony.Signer, []byte, func(i int, previous string) ceremony.Request, error) {
	seed := sha256.Sum256([]byte("gosigngo bench key"))
	key := ed25519.NewKeyFromSeed(seed[:])
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	first, err := seal.Introduce(key, seal.NewKey(key.Public().(ed25519.PublicKey), at.AddDate(0, -1, 0)))
	if err != nil {
		return nil, nil, nil, nil, err
	}
	signer := &ceremony.Signer{
		Key: key, Reauthenticator: accept{}, Policy: accept{}, Events: accept{},
		Clock: func() time.Time { return at }, TimeSource: "bench",
		Meanings: []signature.Meaning{{Code: "approval", Text: "I approve this document"}},
	}
	content := document(2 << 10)
	request := func(i int, previous string) ceremony.Request {
		return ceremony.Request{
			Session: ceremony.Session{ID: "sess", AccountID: "acc-1"}, AccountID: "acc-1",
			MeaningCode: "approval", ContentRule: "bench/1", Content: content, Previous: previous,
			Record: signature.Record{Type: "document", ID: "DOC-" + strconv.Itoa(i), Version: "1"},
		}
	}
	return seal.Keys{first}, signer, content, request, nil
}

// records buduje n wersji zapisów po 4 podpisy w łańcuchu, treść 2 KiB każda.
func records(n int) (seal.Keys, []verify.Input, error) {
	registry, signer, content, request, err := fixture()
	if err != nil {
		return nil, nil, err
	}
	var inputs []verify.Input
	for i := 0; i < n; i++ {
		in := verify.Input{Record: request(i, "").Record, Content: content}
		for j := 0; j < 4; j++ {
			s, err := signer.Sign(context.Background(), request(i, in.Head))
			if err != nil {
				return nil, nil, err
			}
			in.Signatures, in.Head = append(in.Signatures, s), s.ID
		}
		inputs = append(inputs, in)
	}
	return registry, inputs, nil
}

func measure(runs int) ([]*measurement, error) {
	registry, signer, _, request, err := fixture()
	if err != nil {
		return nil, err
	}
	_, inputs, err := records(2500)
	if err != nil {
		return nil, err
	}

	// 1. podpis z pieczęcią: cała ceremonia (skrót treści 2 KiB, struktura, pieczęć Ed25519, zdarzenie), bez
	// kosztu uwierzytelnienia, które należy do wywołującego; czas jednego podpisu to średnia z 200
	sign := &measurement{name: "sign", what: "one signature with seal (ceremony.Sign, content 2 KiB; mean of 200)", threshold: time.Millisecond}
	// 2. weryfikacja 10 000 podpisów: 2500 wersji zapisów po 4 podpisy w łańcuchu, treść 2 KiB każda
	check := &measurement{name: "verify", what: "10000 signatures (2500 record versions, 4 chained signatures each, content 2 KiB)", threshold: time.Second}
	// 3. kanonikalizacja 1 MiB JSON
	big := document(1 << 20)
	canon := &measurement{name: "canonicalize", what: "one JSON document of " + strconv.Itoa(len(big)) + " bytes (jcs.Canonicalize)", threshold: 20 * time.Millisecond}

	for r := 0; r < runs; r++ {
		start := time.Now()
		for i := 0; i < 200; i++ {
			if _, err := signer.Sign(context.Background(), request(i, "")); err != nil {
				return nil, err
			}
		}
		sign.runs = append(sign.runs, time.Since(start)/200)

		start = time.Now()
		for _, in := range inputs {
			if res := verify.Record(registry, in); !res.Valid {
				return nil, fmt.Errorf("record %s does not verify", in.Record.ID)
			}
		}
		check.runs = append(check.runs, time.Since(start))

		start = time.Now()
		if _, err := jcs.Canonicalize(big); err != nil {
			return nil, err
		}
		canon.runs = append(canon.runs, time.Since(start))
	}
	return []*measurement{sign, check, canon}, nil
}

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

// writeRaw zapisuje surowy wynik i mówi, czy wszystkie progi są spełnione.
func writeRaw(w io.Writer, ms []*measurement, commit, host string) bool {
	if host == "" {
		host = "not given"
	}
	fmt.Fprintf(w, "# performance (K7): median of %d runs against the threshold\n", len(ms[0].runs))
	fmt.Fprintf(w, "# date\t%s\n", time.Now().UTC().Format("2006-01-02"))
	fmt.Fprintf(w, "# commit\t%s\n", commit)
	fmt.Fprintf(w, "# go\t%s %s/%s, %d logical CPUs\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	fmt.Fprintf(w, "# host\t%s\n", host)
	fmt.Fprintf(w, "measurement\tmedian_us\tmin_us\tmax_us\tthreshold_us\tresult\twhat\n")
	all := true
	for _, m := range ms {
		lo, hi := m.minMax()
		result := "ok"
		if m.median() >= m.threshold {
			result, all = "FAIL", false
		}
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%s\t%s\n", m.name, m.median().Microseconds(), lo.Microseconds(), hi.Microseconds(), m.threshold.Microseconds(), result, m.what)
	}
	return all
}
