package verify

import (
	"github.com/polestorm/gosigngo/internal/cjson"
	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
	"github.com/polestorm/gosigngo/signature"
)

// ExportFormat is the format version of an export file.
const ExportFormat = "gosigngo-export/v1"

// ReportFormat is the format version of a report.
const ReportFormat = "gosigngo-report/v1"

// Export is a self-contained set of records with their signatures and the key registry.
type Export struct {
	// Keys is the key registry.
	Keys seal.Keys
	// Records are the record versions.
	Records []Input
}

// Code identifies the reason of an [Error].
type Code string

// The codes of all errors this package returns.
const (
	// CodeInvalidExport: the data is not an export in the documented format, or cannot be written as one.
	CodeInvalidExport Code = "invalid-export"
)

// Error is the error type of this package.
type Error struct {
	// Code is the stable reason.
	Code Code
	// Message is a short English description.
	Message string
	// Err is the underlying error, if any.
	Err error
}

// Error returns the message with the code.
func (e *Error) Error() string {
	s := "verify: " + e.Message
	if e.Err != nil {
		s += ": " + e.Err.Error()
	}
	return s + " [" + string(e.Code) + "]"
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

func invalid(message string, err error) error {
	return &Error{Code: CodeInvalidExport, Message: message, Err: err}
}

// MarshalExport returns the export as canonical JSON:
//
//	{"format":"gosigngo-export/v1","keys":{…},"records":[{"record":{…},"content":…,"head":"…","signatures":[…]}]}
//
// The content of each record is embedded as a JSON value, not as a string.
func MarshalExport(e Export) ([]byte, error) {
	keys, err := seal.MarshalKeys(e.Keys)
	if err != nil {
		return nil, invalid("the key registry cannot be written", err)
	}
	var records [][]byte
	for _, in := range e.Records {
		var ref cjson.Builder
		ref.String("type", in.Record.Type)
		ref.String("id", in.Record.ID)
		ref.String("version", in.Record.Version)
		refJSON, err := ref.Bytes()
		if err != nil {
			return nil, invalid("a record reference cannot be written", err)
		}
		content, err := jcs.Options{MaxSize: -1}.Canonicalize(in.Content)
		if err != nil {
			return nil, invalid("the content of record "+in.Record.ID+" cannot be canonicalized", err)
		}
		var sigs [][]byte
		for _, s := range in.Signatures {
			b, err := signature.Marshal(s)
			if err != nil {
				return nil, invalid("a signature of record "+in.Record.ID+" cannot be written", err)
			}
			sigs = append(sigs, b)
		}
		var rec cjson.Builder
		rec.Raw("record", refJSON)
		rec.Raw("content", content)
		rec.String("head", in.Head)
		rec.Raw("signatures", cjson.List(sigs))
		recJSON, err := rec.Bytes()
		if err != nil {
			return nil, invalid("record "+in.Record.ID+" cannot be written", err)
		}
		records = append(records, recJSON)
	}
	var b cjson.Builder
	b.String("format", ExportFormat)
	b.Raw("keys", keys)
	b.Raw("records", cjson.List(records))
	out, err := b.Bytes()
	if err != nil {
		return nil, invalid("the export cannot be written", err)
	}
	return out, nil
}

// ParseExport reads an export written by [MarshalExport]. It is strict about the format of the export, of the
// key registry and of each signature; anything else gives an [*Error] with [CodeInvalidExport]. It does not
// verify anything: call [VerifyExport]. There is no size limit: the caller decides what it reads.
func ParseExport(data []byte) (Export, error) {
	v, _, err := cjson.ParseOptions(data, jcs.Options{MaxSize: -1})
	if err != nil {
		return Export{}, invalid("the export is not valid JSON", err)
	}
	format, ok1 := v.Get("format")
	keys, ok2 := v.Get("keys")
	records, ok3 := v.Get("records")
	if v.Kind != cjson.Object || len(v.Members) != 3 || !ok1 || !ok2 || !ok3 || format.Kind != cjson.String || records.Kind != cjson.Array {
		return Export{}, invalid("an export has exactly the members format, keys and records", nil)
	}
	if format.Text != ExportFormat {
		return Export{}, invalid("unknown export format "+format.Text, nil)
	}
	var e Export
	if e.Keys, err = seal.ParseKeys(keys.Raw); err != nil {
		return Export{}, invalid("the key registry is not in its format", err)
	}
	for _, r := range records.Items {
		ref, ok1 := r.Get("record")
		content, ok2 := r.Get("content")
		head, ok3 := r.Get("head")
		sigs, ok4 := r.Get("signatures")
		if r.Kind != cjson.Object || len(r.Members) != 4 || !ok1 || !ok2 || !ok3 || !ok4 || head.Kind != cjson.String || sigs.Kind != cjson.Array {
			return Export{}, invalid("a record has exactly the members record, content, head and signatures", nil)
		}
		typ, ok1 := ref.Get("type")
		id, ok2 := ref.Get("id")
		version, ok3 := ref.Get("version")
		if ref.Kind != cjson.Object || len(ref.Members) != 3 || !ok1 || !ok2 || !ok3 || typ.Kind != cjson.String || id.Kind != cjson.String || version.Kind != cjson.String {
			return Export{}, invalid("a record reference has exactly the string members type, id and version", nil)
		}
		in := Input{Record: signature.Record{Type: typ.Text, ID: id.Text, Version: version.Text}, Content: content.Raw, Head: head.Text}
		for _, sv := range sigs.Items {
			s, err := signature.Parse(sv.Raw)
			if err != nil {
				return Export{}, invalid("a signature of record "+id.Text+" is not in its format", err)
			}
			in.Signatures = append(in.Signatures, s)
		}
		e.Records = append(e.Records, in)
	}
	return e, nil
}

// Report is the result of verifying an export.
type Report struct {
	// Valid is true when every record is valid and the key registry is not KeysBroken.
	Valid bool
	// Keys is KeysValid, KeysBroken or KeysNotChecked; KeysDetail says what is wrong.
	Keys       Verdict
	KeysDetail string
	// Records holds one result per record version, in the order of the export.
	Records []Result
}

// VerifyExport verifies every record of the export against its key registry. When root is not empty, the
// registry must be one chain from that key ([seal.Keys.VerifyChain]); the verifier obtains the identifier of the
// root key from outside the export, otherwise an export whose registry was replaced as a whole would verify.
func VerifyExport(e Export, root seal.KeyID) Report {
	rep := Report{Valid: true, Keys: KeysNotChecked}
	if root != "" {
		rep.Keys = KeysValid
		if err := e.Keys.VerifyChain(root); err != nil {
			rep.Keys, rep.KeysDetail, rep.Valid = KeysBroken, err.Error(), false
		}
	}
	for _, in := range e.Records {
		res := Record(e.Keys, in)
		rep.Valid = rep.Valid && res.Valid
		rep.Records = append(rep.Records, res)
	}
	return rep
}

// JSON returns the report as canonical JSON. The same export and root key give the same bytes.
func (r Report) JSON() ([]byte, error) {
	boolean := func(v bool) []byte {
		if v {
			return []byte("true")
		}
		return []byte("false")
	}
	var records [][]byte
	for _, res := range r.Records {
		var sigs [][]byte
		for _, s := range res.Signatures {
			var b cjson.Builder
			b.String("id", s.ID)
			b.String("verdict", string(s.Verdict))
			b.String("detail", s.Detail)
			b.String("signer_id", s.Signer.AccountID)
			b.String("signer_name", s.Signer.Name)
			b.String("meaning_code", s.Meaning.Code)
			b.String("meaning_text", s.Meaning.Text)
			b.String("time", s.Time)
			out, err := b.Bytes()
			if err != nil {
				// werdykt o podpisie, którego pól JSON nie odda: zostają identyfikator i werdykt
				var m cjson.Builder
				m.String("verdict", string(s.Verdict))
				m.String("detail", "the fields of the signature cannot be written as JSON")
				out, _ = m.Bytes()
			}
			sigs = append(sigs, out)
		}
		var b cjson.Builder
		b.String("type", res.Record.Type)
		b.String("id", res.Record.ID)
		b.String("version", res.Record.Version)
		b.Raw("valid", boolean(res.Valid))
		b.String("chain", string(res.Chain))
		b.String("chain_detail", res.ChainDetail)
		b.Raw("signatures", cjson.List(sigs))
		out, err := b.Bytes()
		if err != nil {
			return nil, invalid("the report cannot be written", err)
		}
		records = append(records, out)
	}
	var b cjson.Builder
	b.String("format", ReportFormat)
	b.Raw("valid", boolean(r.Valid))
	b.String("keys", string(r.Keys))
	b.String("keys_detail", r.KeysDetail)
	b.Raw("records", cjson.List(records))
	out, err := b.Bytes()
	if err != nil {
		return nil, invalid("the report cannot be written", err)
	}
	return out, nil
}
