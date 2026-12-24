// Command gosign-verify checks an export of signed records without the application that made it and without a
// network: every signature against the content of its record version and the key registry in the export, the
// chain of signatures of each record version and, when the root key is given, the chain of keys.
//
// Usage:
//
//	gosign-verify [-root KEYID] [-json] export.json
//
// The identifier of the root key (the first key of the installation) must come from outside the export, for
// example from the validation documents of the installation; without it a registry replaced as a whole is not
// detected, and the command says so.
//
// Exit status:
//
//   - 0: everything was checked and is valid: at least one record version, each with at least one signature, and
//     the chain of keys from the root key;
//   - 1: a signature, a chain of signatures or the key registry is not valid;
//   - 2: the export cannot be read or the arguments are wrong;
//   - 3: nothing is wrong in what was checked, but the check is incomplete: no root key was given, the export has
//     no records, or a record version has no signatures. The reasons are written to standard error.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/polestorm/gosigngo/seal"
	"github.com/polestorm/gosigngo/verify"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gosign-verify", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", "", "identifier of the root key (64 hexadecimal characters), obtained outside the export")
	asJSON := flags.Bool("json", false, "print the report as canonical JSON")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: gosign-verify [-root KEYID] [-json] export.json")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	data, err := os.ReadFile(flags.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "gosign-verify:", err)
		return 2
	}
	export, err := verify.ParseExport(data)
	if err != nil {
		fmt.Fprintln(stderr, "gosign-verify:", printable(err.Error()))
		return 2
	}
	report := verify.VerifyExport(export, seal.KeyID(*root))
	gaps := unchecked(report)
	if *asJSON {
		out, err := report.JSON()
		if err != nil {
			fmt.Fprintln(stderr, "gosign-verify:", err)
			return 2
		}
		fmt.Fprintf(stdout, "%s\n", out)
	} else {
		printReport(stdout, report, len(gaps) > 0)
	}
	for _, gap := range gaps {
		fmt.Fprintln(stderr, "gosign-verify: incomplete:", gap)
	}
	switch {
	case !report.Valid:
		return 1
	case len(gaps) > 0:
		return 3
	}
	return 0
}

// unchecked podaje, czego weryfikacja nie objęła (ADR 0014). Raport biblioteki mówi tylko, że nic ze sprawdzonych
// rzeczy nie jest nieważne; pusty eksport i zapis bez podpisów też go spełniają.
func unchecked(report verify.Report) []string {
	var gaps []string
	if report.Keys == verify.KeysNotChecked {
		gaps = append(gaps, "the key registry was not checked (no -root given)")
	}
	if len(report.Records) == 0 {
		gaps = append(gaps, "the export has no records")
	}
	for _, r := range report.Records {
		if len(r.Signatures) == 0 {
			gaps = append(gaps, fmt.Sprintf("record %q %q version %q has no signatures", r.Record.Type, r.Record.ID, r.Record.Version))
		}
	}
	return gaps
}

// printable zwraca komunikat bez zmian, a gdy ma znaki sterujące (mogą pochodzić z eksportu), to w cudzysłowie
// z ucieczkami, żeby treść eksportu nie dopisała do raportu własnych wierszy.
func printable(s string) string {
	if strings.ContainsFunc(s, func(r rune) bool { return !strconv.IsPrint(r) }) {
		return strconv.Quote(s)
	}
	return s
}

func printReport(w io.Writer, report verify.Report, incomplete bool) {
	signatures, bad := 0, 0
	for _, r := range report.Records {
		state := "VALID"
		switch {
		case !r.Valid:
			state = "NOT VALID"
		case len(r.Signatures) == 0:
			state = "NO SIGNATURES"
		}
		fmt.Fprintf(w, "%q %q version %q: %s\n", r.Record.Type, r.Record.ID, r.Record.Version, state)
		for _, s := range r.Signatures {
			signatures++
			if s.Verdict != verify.Valid {
				bad++
			}
			fmt.Fprintf(w, "  %-18s %s  %q (%q)  %q\n", s.Verdict, s.Time, s.Signer.Name, s.Signer.AccountID, s.Meaning.Text)
			if s.Detail != "" {
				fmt.Fprintf(w, "  %-18s %s\n", "", printable(s.Detail))
			}
		}
		if r.Chain != verify.ChainValid {
			fmt.Fprintf(w, "  %-18s %s\n", r.Chain, printable(r.ChainDetail))
		}
	}
	switch report.Keys {
	case verify.KeysNotChecked:
		fmt.Fprintln(w, "key registry: NOT CHECKED (no -root given: a registry replaced as a whole would not be detected)")
	case verify.KeysValid:
		fmt.Fprintln(w, "key registry: valid chain from the root key")
	default:
		fmt.Fprintf(w, "key registry: NOT VALID: %s\n", printable(report.KeysDetail))
	}
	result := "VALID"
	switch {
	case !report.Valid:
		result = "NOT VALID"
	case incomplete:
		result = "INCOMPLETE"
	}
	fmt.Fprintf(w, "%d record version(s), %d signature(s), %d not valid: %s\n", len(report.Records), signatures, bad, result)
}
