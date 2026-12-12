package main

import (
	"errors"
	"fmt"
	"io"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/polestorm/gosigngo/verify"
)

// measureExports mierzy format eksportu (jeden dokument JSON) na dużych zbiorach: dla każdej liczby wersji
// zapisów buduje eksport (4 podpisy na wersję, treść 2 KiB), zapisuje go, czyta i weryfikuje z kluczem korzenia.
// Wynik to rozmiar, czasy jednego przebiegu i przyrost pamięci zajętej przez proces. Nie ma tu progów: pomiar
// odpowiada na pytanie, do jakiej wielkości jeden dokument wystarcza (docs/methodology.md).
func measureExports(w io.Writer, sizes, commit, host string) error {
	if host == "" {
		host = "not given"
	}
	fmt.Fprintf(w, "# export of n record versions, 4 chained signatures each, content 2 KiB: one run\n")
	fmt.Fprintf(w, "# date\t%s\n", time.Now().UTC().Format("2006-01-02"))
	fmt.Fprintf(w, "# commit\t%s\n", commit)
	fmt.Fprintf(w, "# go\t%s %s/%s, %d logical CPUs\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	fmt.Fprintf(w, "# host\t%s\n", host)
	fmt.Fprintf(w, "record_versions\tsignatures\tbytes\tmarshal_ms\tparse_ms\tverify_ms\tpeak_heap_mib\tresult\n")
	for _, field := range strings.Split(sizes, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(field))
		if err != nil || n < 1 {
			return errors.New("-export takes positive numbers separated by commas")
		}
		registry, inputs, err := records(n)
		if err != nil {
			return err
		}
		runtime.GC()
		var peak uint64
		sample := func() {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			peak = max(peak, m.HeapInuse)
		}
		start := time.Now()
		data, err := verify.MarshalExport(verify.Export{Keys: registry, Records: inputs})
		if err != nil {
			return err
		}
		marshal := time.Since(start)
		sample()
		inputs = nil
		start = time.Now()
		parsed, err := verify.ParseExport(data)
		if err != nil {
			return err
		}
		parse := time.Since(start)
		sample()
		start = time.Now()
		report := verify.VerifyExport(parsed, registry[0].ID)
		check := time.Since(start)
		sample()
		result := "valid"
		if !report.Valid {
			result = "NOT VALID"
		}
		fmt.Fprintf(w, "%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\n", n, 4*n, len(data), marshal.Milliseconds(), parse.Milliseconds(), check.Milliseconds(), peak>>20, result)
		if !report.Valid {
			return fmt.Errorf("the export of %d record versions does not verify", n)
		}
	}
	return nil
}
