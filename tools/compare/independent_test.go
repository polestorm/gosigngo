package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Wzorzec eksportu z repozytorium przechodzi weryfikację niezależną: skrypt verify.js w Node.js wykonuje kroki
// z docs/formats.md bez kodu gosigngo (własna kanonikalizacja, SHA-2 i Ed25519 z Node.js). Eksport ze zmienioną
// treścią, znaczeniem albo kluczem korzenia nie przechodzi. Bez Node.js test jest pomijany.
// REQ: VER-007 SIG-003 SEAL-001
func TestIndependentVerification(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not found")
	}
	golden := filepath.Join("..", "..", "testdata", "golden", "export-v1.json")
	data, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Keys struct {
			Keys []struct{ ID string }
		}
	}
	if err := json.Unmarshal(data, &doc); err != nil || len(doc.Keys.Keys) == 0 {
		t.Fatalf("golden export: %v", err)
	}
	root := doc.Keys.Keys[0].ID
	node := func(file, root string) (string, error) {
		out, err := exec.Command("node", "verify.js", file, root).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	out, err := node(golden, root)
	if err != nil || out != "VALID: 4 signatures in 2 record versions, 2 keys" {
		t.Fatalf("independent verification of the golden export: %q, %v", out, err)
	}
	dir := t.TempDir()
	for name, c := range map[string]struct{ old, new, want string }{
		"content":           {"Cleaning of line 2", "Cleaning of line 3", "NOT VALID: content of"},
		"meaning":           {"Meaning: approval", "Meaning: seen", "NOT VALID: id of"},
		"signer":            {`"signer":{"id":"acc-3"`, `"signer":{"id":"acc-1"`, "NOT VALID: id of"},
		"record":            {`"record":{"id":"F-7","type":"form","version":"1"},"signatures"`, `"record":{"id":"F-8","type":"form","version":"1"},"signatures"`, "NOT VALID: record of"},
		"root key validity": {`"not_before":"2026-01-01T12:00:00.000Z"`, `"not_before":"2026-01-02T12:00:00.000Z"`, "is not introduced by its predecessor"},
		"key validity":      {`"not_before":"2026-01-10T12:00:00.000Z"`, `"not_before":"2026-01-09T12:00:00.000Z"`, "is not introduced by its predecessor"},
	} {
		changed := bytes.Replace(data, []byte(c.old), []byte(c.new), 1)
		if bytes.Equal(changed, data) {
			t.Fatalf("%s: %q not in the golden export", name, c.old)
		}
		file := filepath.Join(dir, name+".json")
		if err := os.WriteFile(file, changed, 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := node(file, root); err == nil || !strings.Contains(out, c.want) {
			t.Errorf("%s: %q, %v; want %q", name, out, err, c.want)
		}
	}
	if out, err := node(golden, strings.Repeat("0", 64)); err == nil || !strings.Contains(out, "root key missing") {
		t.Errorf("wrong root: %q, %v", out, err)
	}
}
