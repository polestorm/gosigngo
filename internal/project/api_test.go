package project

import (
	"flag"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/gosigngo/internal/testkit"
)

var update = flag.Bool("update", false, "rewrite the API snapshots api/*.txt")

const modulePath = "github.com/polestorm/gosigngo"

// publicPackages to pakiety biblioteki z publicznym API; każdy ma wzorzec api/<pakiet>.txt. Nowy pakiet dopisuje
// się tutaj. Pierwsze będą jcs (etap 1) i seal (etap 2): ich API stabilizujemy najwcześniej (ADR 0002).
var publicPackages = []string{}

// libraryPackages to wszystkie pakiety biblioteki (bez narzędzi testów i bez cmd/): ich importy pilnuje
// TestNoIOImports.
var libraryPackages = []string{}

// allowedImports to pakiety biblioteki standardowej, które wolno importować kodowi biblioteki: żaden nie daje
// dostępu do sieci ani systemu plików. Nowy pakiet na liście wymaga decyzji (.claude/CLAUDE.md, „Zasady własne”).
// Nie ma tu fmt ani log (wciągają os), os, net, syscall, unsafe.
var allowedImports = map[string]bool{
	"bytes": true, "context": true, "crypto": true, "crypto/ed25519": true, "crypto/sha256": true,
	"crypto/sha512": true, "crypto/subtle": true, "encoding/base64": true, "encoding/hex": true, "errors": true,
	"io": true, "math": true, "math/bits": true, "slices": true, "sort": true, "strconv": true, "strings": true,
	"time": true, "unicode/utf16": true, "unicode/utf8": true,
}

// goDirSkip to katalogi, w których nie szukamy pakietów biblioteki ani plików repozytorium do sprawdzenia.
func goDirSkip(p string, d os.DirEntry) bool {
	return p == "tools" || p == "testdata" || p == "out" || p == "ref" || strings.HasPrefix(d.Name(), ".") && p != "."
}

// requirementDocs zwraca pliki wymagań poza README i plikiem przepisów.
func requirementDocs(t *testing.T) []string {
	docs, err := filepath.Glob("requirements/*.md")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, d := range docs {
		if b := filepath.Base(d); b != "README.md" && b != "regulations.md" {
			out = append(out, d)
		}
	}
	return out
}

func readFile(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestAPISnapshot mierzy kryterium K4: publiczne API każdego pakietu jest równe wzorcowi api/<pakiet>.txt.
// Zmiana API wymaga `go test ./internal/project -run TestAPISnapshot -update`, przeglądu różnicy i wpisu w ADR
// albo docs/CHANGELOG.md. W etapie 0 lista pakietów jest pusta i test niczego nie porównuje.
// REQ: API-004
func TestAPISnapshot(t *testing.T) {
	if len(publicPackages) == 0 {
		t.Log("no public packages yet (stage 0)")
	}
	for _, pkg := range publicPackages {
		got, err := testkit.APISnapshot(pkg, modulePath+"/"+pkg)
		if err != nil {
			t.Fatal(err)
		}
		golden := filepath.Join("api", pkg+".txt")
		if *update {
			if err := os.MkdirAll("api", 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Errorf("%s: %v (run with -update)", pkg, err)
			continue
		}
		if got != strings.ReplaceAll(string(want), "\r\n", "\n") {
			t.Errorf("public API of %s differs from %s; if the change is intended, run with -update and record it", pkg, golden)
		}
	}
}

// TestNoDependencies: moduł główny nie ma sekcji require ani replace (CGO_ENABLED=0 sprawdza CI).
// REQ: API-002
func TestNoDependencies(t *testing.T) {
	for _, line := range strings.Split(readFile(t, "go.mod"), "\n") {
		if f := strings.Fields(line); len(f) > 0 && (f[0] == "require" || f[0] == "replace") {
			t.Errorf("go.mod: %q; the library module has no dependencies", line)
		}
	}
}

// TestNoIOImports mierzy część kryterium K6: pakiety biblioteki importują tylko pakiety z listy allowedImports
// i własne pakiety modułu. Pliki testów nie są sprawdzane: tam biblioteka standardowa bywa wyrocznią. Lista
// pakietów biblioteki musi być pełna: każdy katalog z kodem Go poza cmd/, narzędziami i pakietami testów jest na
// niej, więc nowy pakiet nie ominie sprawdzenia.
// REQ: SAFE-001
func TestNoIOImports(t *testing.T) {
	checked := 0
	for _, pkg := range libraryPackages {
		files, _ := filepath.Glob(filepath.Join(pkg, "*.go"))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			checked++
			for _, imp := range parsed.Imports {
				path, _ := strconv.Unquote(imp.Path.Value)
				if path == modulePath+"/internal/testkit" || !allowedImports[path] && !strings.HasPrefix(path, modulePath+"/") {
					t.Errorf("%s imports %s, which library code may not import", f, path)
				}
			}
		}
		if len(files) == 0 {
			t.Errorf("package %s in libraryPackages has no Go files", pkg)
		}
	}
	known := map[string]bool{"internal/testkit": true, "internal/project": true}
	for _, p := range libraryPackages {
		known[p] = true
	}
	filepath.WalkDir(".", func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if goDirSkip(p, d) || p == "cmd" {
			return filepath.SkipDir
		}
		if files, _ := filepath.Glob(filepath.Join(p, "*.go")); len(files) > 0 && !known[filepath.ToSlash(p)] {
			t.Errorf("package %s is not in libraryPackages", p)
		}
		return nil
	})
	t.Logf("%d library files in %d packages checked", checked, len(libraryPackages))
}

// TestNoPrivatePaths: pliki repozytorium nie zawierają ścieżek katalogów domowych, czyli śladu maszyny, na której
// powstały (dane prywatne nie trafiają do repozytorium). Pobrane dane i katalogi robocze są poza repozytorium.
// REQ: SAFE-007
func TestNoPrivatePaths(t *testing.T) {
	home := regexp.MustCompile(`/(Users|home)/[A-Za-z][A-Za-z0-9._-]+/|[A-Z]:\\Users\\[A-Za-z]`)
	allowed := regexp.MustCompile(`/home/runner/|/Users/runner/|/home/user/|/Users/me/`)
	checked := 0
	filepath.WalkDir(".", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p == "out" || p == "ref" || p == filepath.Join("testdata", "fetched") || strings.HasPrefix(d.Name(), ".") && p != "." {
				return filepath.SkipDir
			}
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		checked++
		for _, m := range home.FindAll(b, -1) {
			if !allowed.Match(m) {
				t.Errorf("%s holds a home directory path: %s", p, m)
			}
		}
		return nil
	})
	if checked < 20 {
		t.Errorf("only %d files checked", checked)
	}
}
