package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/verify"
)

// Polecenie na wzorcu eksportu z repozytorium: kod wyjścia 0 i raport dla eksportu nietkniętego, 1 po zmianie
// treści albo przy złym kluczu korzenia, 2 dla pliku, którego nie da się odczytać.
// REQ: VER-006
func TestCommand(t *testing.T) {
	golden := filepath.Join("..", "..", "testdata", "golden", "export-v1.json")
	data, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	export, err := verify.ParseExport(data)
	if err != nil {
		t.Fatal(err)
	}
	root := string(export.Keys[0].ID)
	run2 := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := run(args, &out, &errOut)
		return code, out.String(), errOut.String()
	}

	code, out, _ := run2("-root", root, golden)
	if code != 0 || !strings.Contains(out, "document SOP-12 version 3: VALID") || !strings.Contains(out, "key registry: valid chain from the root key") ||
		!strings.HasSuffix(out, "2 record version(s), 4 signature(s), 0 not valid: VALID\n") {
		t.Errorf("valid export: exit %d\n%s", code, out)
	}
	code, out, _ = run2(golden)
	if code != 0 || !strings.Contains(out, "key registry: NOT CHECKED") {
		t.Errorf("without -root: exit %d\n%s", code, out)
	}
	code, out, _ = run2("-json", "-root", root, golden)
	want, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "report-valid-v1.json"))
	if code != 0 || out != string(want)+"\n" {
		t.Errorf("-json: exit %d\n%s", code, out)
	}
	if canonical, err := jcs.Canonicalize([]byte(out)); err != nil || string(canonical)+"\n" != out {
		t.Error("-json output is not canonical JSON")
	}

	dir := t.TempDir()
	edited := filepath.Join(dir, "edited.json")
	if err := os.WriteFile(edited, bytes.Replace(data, []byte("Cleaning of line 2"), []byte("Cleaning of line 3"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = run2("-root", root, edited)
	if code != 1 || !strings.Contains(out, "document SOP-12 version 3: NOT VALID") || !strings.Contains(out, "content-changed") ||
		!strings.Contains(out, "form F-7 version 1: VALID") || !strings.HasSuffix(out, "3 not valid: NOT VALID\n") {
		t.Errorf("edited content: exit %d\n%s", code, out)
	}
	code, out, _ = run2("-root", strings.Repeat("0", 64), golden)
	if code != 1 || !strings.Contains(out, "key registry: NOT VALID") {
		t.Errorf("wrong root: exit %d\n%s", code, out)
	}
	broken := filepath.Join(dir, "broken.json")
	os.WriteFile(broken, data[:len(data)/2], 0o644)
	for name, args := range map[string][]string{
		"truncated file": {broken}, "missing file": {filepath.Join(dir, "none.json")}, "no arguments": {}, "two files": {golden, golden}, "bad flag": {"-x", golden},
	} {
		if code, out, errOut := run2(args...); code != 2 || out != "" || errOut == "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, code, out, errOut)
		}
	}
}
