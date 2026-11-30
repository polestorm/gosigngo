// Command evidence składa pakiet dowodów (kryterium K9, ADR 0001): dla każdego wymagania z requirements/ i każdego
// punktu przepisów z requirements/regulations.md podaje testy, które się do niego odwołują (wiersz „REQ:” nad
// funkcją testu), i wynik tych testów w przebiegu wykonanym przez narzędzie (`go test -json` w module głównym
// i w modułach narzędzi). Wynik to jeden plik Markdown z datą, commitem i wersją Go.
//
// Użycie (z katalogu głównego repozytorium):
//
//	go -C tools/evidence run . -root ../.. -out ../../out/evidence.md
//
// Kod wyjścia: 0, gdy każde przyjęte wymaganie ma co najmniej jeden test i wszystkie jego testy przeszły, a każdy
// punkt przepisów wskazuje wymagania spełniające ten warunek albo obowiązek wywołującego; 1 w przeciwnym razie.
// Narzędzie czyta tylko repozytorium (EVD-002).
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

type requirement struct {
	id, text, file string
	accepted       bool
}

type regulation struct {
	id, point, text string
	refs            []string
}

// testRef to funkcja testu w pakiecie (ścieżka katalogu względem korzenia repozytorium).
type testRef struct{ dir, name string }

func (t testRef) String() string { return t.dir + "." + t.name }

var (
	reqRow   = regexp.MustCompile(`^\| ([A-Z]{2,5}-\d{3}) \| (.*) \|$`)
	regRow   = regexp.MustCompile(`^\| (REG-\d{3}) \| ([^|]+) \| ([^|]+) \| ([^|]+) \|$`)
	crRow    = regexp.MustCompile(`^\| (CR-\d{3}) \|`)
	anyID    = regexp.MustCompile(`\b[A-Z]{2,5}-\d{3}\b`)
	testFunc = regexp.MustCompile(`^func ((?:Test|Fuzz|Example)\w*)\(`)
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("evidence", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "repository root")
	out := flags.String("out", "", "write the report (Markdown) to this file; default: standard output")
	results := flags.String("results", "", "read test results from this file of `go test -json` lines instead of running the tests (for the tool's own tests)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "evidence:", err)
		return 1
	}
	reqs, err := readRequirements(*root)
	if err != nil {
		return fail(err)
	}
	regs, responsibilities, err := readRegulations(*root)
	if err != nil {
		return fail(err)
	}
	tests, err := readTests(*root)
	if err != nil {
		return fail(err)
	}
	var outcome map[testRef]string
	if *results != "" {
		b, err := os.ReadFile(*results)
		if err != nil {
			return fail(err)
		}
		outcome = parseResults(*root, map[string]string{}, b)
	} else if outcome, err = runTests(*root); err != nil {
		return fail(err)
	}
	var report bytes.Buffer
	ok := writeReport(&report, reqs, regs, responsibilities, tests, outcome, gitCommit(*root))
	if *out == "" {
		stdout.Write(report.Bytes())
	} else {
		if err := os.MkdirAll(filepath.Dir(*out), 0o755); err == nil {
			err = os.WriteFile(*out, report.Bytes(), 0o644)
		}
		if err != nil {
			return fail(err)
		}
		fmt.Fprintf(stdout, "evidence: %s written\n", *out)
	}
	if !ok {
		fmt.Fprintln(stderr, "evidence: the evidence is incomplete (see the report)")
		return 1
	}
	return 0
}

func lines(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), nil
}

func readRequirements(root string) ([]requirement, error) {
	docs, _ := filepath.Glob(filepath.Join(root, "requirements", "*.md"))
	var out []requirement
	for _, doc := range docs {
		base := filepath.Base(doc)
		if base == "README.md" || base == "regulations.md" {
			continue
		}
		ls, err := lines(doc)
		if err != nil {
			return nil, err
		}
		status := ""
		for _, l := range ls {
			if s, ok := strings.CutPrefix(l, "Status: "); ok {
				status = strings.TrimSpace(s)
			} else if m := reqRow.FindStringSubmatch(l); m != nil {
				out = append(out, requirement{id: m[1], text: m[2], file: base, accepted: status == "przyjęte"})
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no requirements found under %s", filepath.Join(root, "requirements"))
	}
	return out, nil
}

func readRegulations(root string) ([]regulation, map[string]bool, error) {
	ls, err := lines(filepath.Join(root, "requirements", "regulations.md"))
	if err != nil {
		return nil, nil, err
	}
	var regs []regulation
	for _, l := range ls {
		if m := regRow.FindStringSubmatch(l); m != nil {
			r := regulation{id: m[1], point: strings.TrimSpace(m[2]), text: strings.TrimSpace(m[3])}
			for _, ref := range strings.Split(m[4], ",") {
				r.refs = append(r.refs, strings.TrimSpace(ref))
			}
			regs = append(regs, r)
		}
	}
	ls, err = lines(filepath.Join(root, "docs", "caller-responsibilities.md"))
	if err != nil {
		return nil, nil, err
	}
	responsibilities := map[string]bool{}
	for _, l := range ls {
		if m := crRow.FindStringSubmatch(l); m != nil {
			responsibilities[m[1]] = true
		}
	}
	return regs, responsibilities, nil
}

// readTests zwraca dla każdego identyfikatora wymagania testy, nad którymi stoi wiersz „// REQ:” z tym
// identyfikatorem (blok komentarza bezpośrednio nad funkcją).
func readTests(root string) (map[string][]testRef, error) {
	out := map[string][]testRef{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			if rel == "out" || rel == "ref" || rel == filepath.Join("testdata", "fetched") || strings.HasPrefix(d.Name(), ".") && rel != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		ls, err := lines(p)
		if err != nil {
			return err
		}
		var ids []string
		for _, l := range ls {
			switch {
			case strings.HasPrefix(l, "// REQ:"):
				ids = append(ids, anyID.FindAllString(l, -1)...)
			case strings.HasPrefix(l, "//"):
			default:
				if m := testFunc.FindStringSubmatch(l); m != nil {
					for _, id := range ids {
						out[id] = append(out[id], testRef{filepath.ToSlash(filepath.Dir(rel)), m[1]})
					}
				}
				ids = nil
			}
		}
		return nil
	})
	return out, err
}

// runTests uruchamia testy modułu głównego i każdego modułu narzędzi i zwraca wynik każdego testu.
func runTests(root string) (map[testRef]string, error) {
	outcome := map[testRef]string{}
	modules := []string{"."}
	tools, _ := filepath.Glob(filepath.Join(root, "tools", "*", "go.mod"))
	for _, t := range tools {
		rel, _ := filepath.Rel(root, filepath.Dir(t))
		modules = append(modules, rel)
	}
	for _, mod := range modules {
		dir := filepath.Join(root, mod)
		list, err := exec.Command("go", "-C", dir, "list", "-f", "{{.ImportPath}}\t{{.Dir}}", "./...").Output()
		if err != nil {
			return nil, fmt.Errorf("go list in %s: %w", mod, err)
		}
		dirs := map[string]string{}
		for _, l := range strings.Split(strings.TrimSpace(string(list)), "\n") {
			if path, d, ok := strings.Cut(l, "\t"); ok {
				dirs[path] = d
			}
		}
		// błąd polecenia oznacza testy, które nie przeszły: wynik każdego jest w wyjściu JSON
		b, _ := exec.Command("go", "-C", dir, "test", "-json", "-count=1", "./...").Output()
		for k, v := range parseResults(root, dirs, b) {
			outcome[k] = v
		}
	}
	return outcome, nil
}

// parseResults czyta wiersze `go test -json`; dirs zamienia ścieżkę importu pakietu na katalog (gdy pakietu nie
// ma w dirs, ścieżka jest brana dosłownie: tak podają ją testy narzędzia).
func parseResults(root string, dirs map[string]string, b []byte) map[testRef]string {
	outcome := map[testRef]string{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		var e struct{ Action, Package, Test string }
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Test == "" || strings.Contains(e.Test, "/") {
			continue
		}
		if e.Action != "pass" && e.Action != "fail" && e.Action != "skip" {
			continue
		}
		dir := e.Package
		if d, ok := dirs[e.Package]; ok {
			if rel, err := filepath.Rel(root, d); err == nil {
				dir = filepath.ToSlash(rel)
			} else if abs, err2 := filepath.Abs(root); err2 == nil {
				if rel, err3 := filepath.Rel(abs, d); err3 == nil {
					dir = filepath.ToSlash(rel)
				}
			}
		}
		outcome[testRef{dir, e.Test}] = e.Action
	}
	return outcome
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

// verdict ocenia wymaganie: „ok”, gdy ma testy i wszystkie przeszły; inaczej powód.
func verdict(id string, tests map[string][]testRef, outcome map[testRef]string) (string, []string) {
	var cells []string
	if len(tests[id]) == 0 {
		return "NO TEST", nil
	}
	result := "ok"
	for _, t := range tests[id] {
		o := outcome[t]
		if o == "" {
			o = "not run"
		}
		if o != "pass" {
			result = "NOT PASSED"
		}
		cells = append(cells, "`"+t.String()+"` "+o)
	}
	return result, cells
}

// writeReport pisze raport i mówi, czy dowody są kompletne.
func writeReport(w io.Writer, reqs []requirement, regs []regulation, responsibilities map[string]bool,
	tests map[string][]testRef, outcome map[testRef]string, commit string) bool {
	complete := true
	byID := map[string]requirement{}
	for _, r := range reqs {
		byID[r.id] = r
	}
	passed, failed, skipped := 0, 0, 0
	for _, o := range outcome {
		switch o {
		case "pass":
			passed++
		case "fail":
			failed++
		default:
			skipped++
		}
	}
	fmt.Fprintf(w, "# Evidence: requirements and regulations, tests, results\n\n")
	fmt.Fprintf(w, "Generated by `tools/evidence` on %s at commit `%s` with %s on %s/%s. Tests run: %d passed, %d failed, %d skipped.\n\n",
		time.Now().UTC().Format("2006-01-02"), commit, runtime.Version(), runtime.GOOS, runtime.GOARCH, passed, failed, skipped)
	if failed > 0 {
		complete = false
	}

	fmt.Fprintf(w, "## Regulations (K1)\n\n| Id | Point | Implemented by | Result |\n|---|---|---|---|\n")
	for _, r := range regs {
		result := "ok"
		var cells []string
		libraryRefs := 0
		for _, ref := range r.refs {
			switch {
			case strings.HasPrefix(ref, "CR-"):
				if !responsibilities[ref] {
					result = "UNKNOWN " + ref
				}
				cells = append(cells, ref+" (caller)")
			default:
				libraryRefs++
				req, known := byID[ref]
				v, _ := verdict(ref, tests, outcome)
				switch {
				case !known:
					result = "UNKNOWN " + ref
				case !req.accepted:
					result = "DRAFT " + ref
				case v != "ok":
					result = v + " " + ref
				}
				cells = append(cells, ref)
			}
		}
		if libraryRefs == 0 && result == "ok" {
			result = "caller only"
		}
		if result != "ok" && result != "caller only" {
			complete = false
		}
		fmt.Fprintf(w, "| %s | %s | %s | %s |\n", r.id, r.point, strings.Join(cells, ", "), result)
	}

	fmt.Fprintf(w, "\n## Requirements (K4)\n\n| Id | Status | Tests and their result | Result |\n|---|---|---|---|\n")
	sort.SliceStable(reqs, func(i, j int) bool { return reqs[i].id < reqs[j].id })
	accepted, drafts := 0, 0
	for _, r := range reqs {
		v, cells := verdict(r.id, tests, outcome)
		status := "accepted"
		if !r.accepted {
			status, drafts = "draft", drafts+1
			if v == "NO TEST" {
				v = "draft"
			}
		} else {
			accepted++
			if v != "ok" {
				complete = false
			}
		}
		fmt.Fprintf(w, "| %s | %s | %s | %s |\n", r.id, status, strings.Join(cells, "<br>"), v)
	}
	fmt.Fprintf(w, "\n%d requirements accepted, %d drafts; %d regulation points; evidence %s.\n", accepted, drafts, len(regs),
		map[bool]string{true: "complete", false: "INCOMPLETE"}[complete])
	return complete
}
