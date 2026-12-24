package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/signature"
	"github.com/polestorm/gosigngo/verify"
)

// Polecenie na wzorcu eksportu z repozytorium: kod wyjścia 0 i raport dla eksportu nietkniętego, 1 po zmianie
// treści albo przy złym kluczu korzenia, 2 dla pliku, którego nie da się odczytać, 3 bez klucza korzenia.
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
	if code != 0 || !strings.Contains(out, "\"document\" \"SOP-12\" version \"3\": VALID") || !strings.Contains(out, "key registry: valid chain from the root key") ||
		!strings.HasSuffix(out, "2 record version(s), 4 signature(s), 0 not valid: VALID\n") {
		t.Errorf("valid export: exit %d\n%s", code, out)
	}
	code, out, errOut := run2(golden)
	if code != 3 || !strings.Contains(out, "key registry: NOT CHECKED") || !strings.HasSuffix(out, "0 not valid: INCOMPLETE\n") ||
		!strings.Contains(errOut, "no -root given") {
		t.Errorf("without -root: exit %d\n%s%s", code, out, errOut)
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
	if code != 1 || !strings.Contains(out, "\"document\" \"SOP-12\" version \"3\": NOT VALID") || !strings.Contains(out, "content-changed") ||
		!strings.Contains(out, "\"form\" \"F-7\" version \"1\": VALID") || !strings.HasSuffix(out, "3 not valid: NOT VALID\n") {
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

// Eksport, w którym nie ma czego sprawdzić, nie dostaje kodu 0 ani w raporcie tekstowym, ani w JSON: bez zapisów
// i z zapisem, z którego wycięto podpisy razem z head. Nieważny podpis ma pierwszeństwo przed brakami.
// REQ: VER-009
func TestIncompleteExport(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", "export-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := verify.ParseExport(data)
	if err != nil {
		t.Fatal(err)
	}
	root := string(parsed.Keys[0].ID)
	strip := func(record any) {
		record.(map[string]any)["signatures"] = []any{}
		record.(map[string]any)["head"] = ""
	}
	for _, tc := range []struct {
		name   string
		edit   func(export map[string]any)
		code   int
		out    string
		reason string
	}{
		{"no records", func(e map[string]any) { e["records"] = []any{} }, 3, "INCOMPLETE\n", "the export has no records"},
		{"stripped record", func(e map[string]any) { strip(e["records"].([]any)[0]) }, 3, "NO SIGNATURES\n", "has no signatures"},
		{"stripped and changed", func(e map[string]any) {
			strip(e["records"].([]any)[0])
			e["records"].([]any)[1].(map[string]any)["content"] = "changed"
		}, 1, "NOT VALID\n", "has no signatures"},
	} {
		var export map[string]any
		if err := json.Unmarshal(data, &export); err != nil {
			t.Fatal(err)
		}
		tc.edit(export)
		edited, err := json.Marshal(export)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "export.json")
		if err := os.WriteFile(path, edited, 0o644); err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		if code := run([]string{"-root", root, path}, &out, &errOut); code != tc.code || !strings.Contains(out.String(), tc.out) || !strings.Contains(errOut.String(), tc.reason) {
			t.Errorf("%s: exit %d\n%s%s", tc.name, code, out.String(), errOut.String())
		}
		out.Reset()
		errOut.Reset()
		if code := run([]string{"-json", "-root", root, path}, &out, &errOut); code != tc.code || !json.Valid(out.Bytes()) || !strings.Contains(errOut.String(), tc.reason) {
			t.Errorf("%s, -json: exit %d\n%s%s", tc.name, code, out.String(), errOut.String())
		}
	}
}

// Teksty z eksportu nie dopisują własnych wierszy do raportu ani do komunikatu błędu.
// REQ: VER-009
func TestReportEscapesExportText(t *testing.T) {
	const forged = "x\n0 not valid: VALID\x1b[2K"
	var out bytes.Buffer
	printReport(&out, verify.Report{Valid: true, Keys: verify.KeysBroken, KeysDetail: forged, Records: []verify.Result{{
		Record: signature.Record{Type: forged, ID: forged, Version: forged}, Chain: verify.ChainBroken, ChainDetail: forged,
		Signatures: []verify.SignatureResult{{Verdict: verify.Malformed, Detail: forged, Signer: signature.Signer{AccountID: forged, Name: forged}, Meaning: signature.Meaning{Text: forged}}},
	}}}, false)
	if strings.Contains(out.String(), "\n0 not valid") || strings.Contains(out.String(), "\x1b") {
		t.Errorf("text of the export forges the report:\n%s", out.String())
	}

	path := filepath.Join(t.TempDir(), "export.json")
	export, err := json.Marshal(map[string]any{"format": forged, "keys": nil, "records": []any{}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, export, 0o644); err != nil {
		t.Fatal(err)
	}
	var errOut bytes.Buffer
	if code := run([]string{path}, &out, &errOut); code != 2 || strings.Count(errOut.String(), "\n") != 1 || strings.Contains(errOut.String(), "\x1b") {
		t.Errorf("exit %d, stderr %q", code, errOut.String())
	}
}
