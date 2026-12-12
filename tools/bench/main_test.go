package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/gosigngo/jcs"
)

// Wsad jest deterministyczny i poprawny, a krótki przebieg daje trzy pomiary w ustalonym układzie.
// REQ: DET-003
func TestBench(t *testing.T) {
	a, b := document(1<<16), document(1<<16)
	if !bytes.Equal(a, b) || len(a) < 1<<16 {
		t.Fatal("document is not deterministic or too short")
	}
	if _, err := jcs.Canonicalize(a); err != nil {
		t.Fatalf("document is not accepted by jcs: %v", err)
	}
	if testing.Short() {
		t.Skip("the measurement builds 10000 signatures")
	}
	ms, err := measure(1)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	writeRaw(&out, ms, "abc1234", "")
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 9 || !strings.HasPrefix(lines[6], "sign\t") || !strings.HasPrefix(lines[7], "verify\t") || !strings.HasPrefix(lines[8], "canonicalize\t") {
		t.Errorf("raw result:\n%s", out.String())
	}
	slow := []*measurement{{name: "x", threshold: time.Millisecond, runs: []time.Duration{time.Second, time.Microsecond, 2 * time.Second}}}
	if out.Reset(); writeRaw(&out, slow, "c", "h") || !strings.Contains(out.String(), "x\t1000000\t1\t2000000\t1000\tFAIL\t") {
		t.Errorf("a slow measurement is not a failure:\n%s", out.String())
	}
	var errOut bytes.Buffer
	if code := run([]string{"-runs", "0"}, &out, &errOut); code != 2 {
		t.Errorf("exit %d", code)
	}
	if out.Reset(); measureExports(&out, "2,3", "c", "h") != nil || !strings.Contains(out.String(), "\n3\t12\t") || strings.Count(out.String(), "\tvalid\n") != 2 {
		t.Errorf("export measurement:\n%s", out.String())
	}
	if measureExports(&out, "0", "c", "h") == nil {
		t.Error("-export 0 is accepted")
	}
}
