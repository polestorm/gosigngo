package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fixture buduje małe repozytorium ze zmyślonymi wymaganiami (prefiks ZZ, żeby nie mylić ich z prawdziwymi).
func fixture(t *testing.T) string {
	root := t.TempDir()
	write(t, root, "requirements/README.md", "# x\n")
	write(t, root, "requirements/zz.md", "Status: przyjęte\n\n| Id | Wymaganie |\n|---|---|\n| ZZ-001 | first |\n| ZZ-002 | second |\n\nStatus: szkic\n\n| ZZ-003 | draft |\n")
	write(t, root, "requirements/regulations.md", "| REG-001 | Point A | text | ZZ-001, CR-001 |\n| REG-002 | Point B | text | CR-001 |\n")
	write(t, root, "docs/caller-responsibilities.md", "| CR-001 | caller does it | x |\n")
	write(t, root, "pkg/a_test.go", "package pkg\n\n// TestOne checks.\n// REQ"+": ZZ-001 ZZ-002\nfunc TestOne(t *testing.T) {}\n\n// not attached\n\nfunc TestLoose(t *testing.T) {}\n\n// REQ"+": ZZ-002\nfunc FuzzTwo(f *testing.F) {}\n")
	return root
}

func results(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

func event(action, pkg, test string) string {
	return `{"Action":"` + action + `","Package":"` + pkg + `","Test":"` + test + `"}`
}

// Raport łączy wymagania i przepisy z testami i ich wynikiem; komplet dowodów to kod 0, brak testu, test
// nieudany albo nieuruchomiony to kod 1 i wskazanie w raporcie.
// REQ: EVD-001 EVD-002
func TestReport(t *testing.T) {
	root := fixture(t)
	res := filepath.Join(root, "results.json")
	runWith := func(body string) (int, string) {
		if err := os.WriteFile(res, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		return run([]string{"-root", root, "-results", res}, &out, &errOut), out.String()
	}
	code, out := runWith(results(event("pass", "pkg", "TestOne"), event("pass", "pkg", "FuzzTwo"), event("pass", "pkg", "TestOne/sub"), event("output", "pkg", "TestOne")))
	if code != 0 || !strings.Contains(out, "evidence complete") {
		t.Fatalf("complete evidence: exit %d\n%s", code, out)
	}
	for _, want := range []string{
		"| REG-001 | Point A | ZZ-001, CR-001 (caller) | ok |",
		"| REG-002 | Point B | CR-001 (caller) | caller only |",
		"| ZZ-001 | accepted | `pkg.TestOne` pass | ok |",
		"| ZZ-002 | accepted | `pkg.TestOne` pass<br>`pkg.FuzzTwo` pass | ok |",
		"| ZZ-003 | draft |  | draft |",
		"2 requirements accepted, 1 drafts; 2 regulation points",
		"Tests run: 2 passed, 0 failed, 0 skipped",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q\n%s", want, out)
		}
	}
	if code, out := runWith(results(event("pass", "pkg", "TestOne"), event("fail", "pkg", "FuzzTwo"))); code != 1 ||
		!strings.Contains(out, "| ZZ-002 | accepted | `pkg.TestOne` pass<br>`pkg.FuzzTwo` fail | NOT PASSED |") || !strings.Contains(out, "evidence INCOMPLETE") {
		t.Errorf("failed test: exit %d\n%s", code, out)
	}
	if code, out := runWith(results(event("pass", "pkg", "FuzzTwo"))); code != 1 || !strings.Contains(out, "`pkg.TestOne` not run | NOT PASSED |") ||
		!strings.Contains(out, "| REG-001 | Point A | ZZ-001, CR-001 (caller) | NOT PASSED ZZ-001 |") {
		t.Errorf("test not run: exit %d\n%s", code, out)
	}
	write(t, root, "requirements/zz.md", "Status: przyjęte\n\n| ZZ-001 | first |\n| ZZ-002 | second |\n| ZZ-004 | untested |\n")
	if code, out := runWith(results(event("pass", "pkg", "TestOne"), event("pass", "pkg", "FuzzTwo"))); code != 1 || !strings.Contains(out, "| ZZ-004 | accepted |  | NO TEST |") {
		t.Errorf("requirement without a test: exit %d\n%s", code, out)
	}
	write(t, root, "requirements/regulations.md", "| REG-001 | Point A | text | ZZ-009, CR-007 |\n")
	if code, out := runWith(results(event("pass", "pkg", "TestOne"), event("pass", "pkg", "FuzzTwo"))); code != 1 || !strings.Contains(out, "UNKNOWN") {
		t.Errorf("unknown references: exit %d\n%s", code, out)
	}
}
