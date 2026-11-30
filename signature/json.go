package signature

import (
	"encoding/hex"
	"time"

	"github.com/polestorm/gosigngo/internal/cjson"
	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
)

// Marshal returns the signature as canonical JSON, the form the application stores. The members covered by the
// seal are written exactly as they were sealed; "id" and "seal" are added.
func Marshal(s Signature) ([]byte, error) {
	if err := s.Fields.validate(); err != nil {
		return nil, err
	}
	body, ferr := s.Fields.body()
	if ferr != nil {
		return nil, ferr
	}
	sealJSON, err := seal.MarshalSeal(s.Seal)
	if err != nil {
		return nil, err
	}
	// treść opieczętowana to obiekt: dopisujemy do niego dwie składowe i kanonikalizujemy całość
	var b cjson.Builder
	b.String("id", s.ID)
	b.Raw("seal", sealJSON)
	extra, err := b.Bytes()
	if err != nil {
		return nil, &Error{Code: CodeInvalidField, Field: "id", Message: "the identifier cannot be written as JSON", Err: err}
	}
	joined := append(append(body[:len(body)-1:len(body)-1], ','), extra[1:]...)
	out, err := jcs.Canonicalize(joined)
	if err != nil {
		return nil, &Error{Code: CodeInvalidFormat, Message: "the signature cannot be written as JSON", Err: err}
	}
	return out, nil
}

// Parse reads a signature written by [Marshal]. It is strict: an unknown or missing member, a value of the
// wrong kind or spelling gives [CodeInvalidFormat], an unknown format version [CodeUnsupportedFormat]. Parse
// does not verify the seal: call [Signature.Verify] on the result.
func Parse(data []byte) (Signature, error) {
	bad := func(message string) (Signature, error) {
		return Signature{}, &Error{Code: CodeInvalidFormat, Message: message}
	}
	v, _, err := cjson.Parse(data)
	if err != nil {
		return Signature{}, &Error{Code: CodeInvalidFormat, Message: "the signature is not valid JSON", Err: err}
	}
	if v.Kind != cjson.Object {
		return bad("a signature is a JSON object")
	}
	if format, ok := v.Get("format"); !ok || format.Kind != cjson.String {
		return bad("a signature has a string member format")
	} else if format.Text != Format {
		return Signature{}, &Error{Code: CodeUnsupportedFormat, Field: "format", Message: "unknown signature format " + format.Text}
	}
	top, ok := members(v, map[string]cjson.Kind{
		"format": cjson.String, "id": cjson.String, "signer": cjson.Object, "meaning": cjson.Object, "time": cjson.String,
		"time_source": cjson.String, "record": cjson.Object, "content": cjson.Object, "authentication": cjson.String,
		"session": cjson.String, "previous": cjson.String, "seal": cjson.Object,
	})
	if !ok {
		return bad("a signature has members outside the format, lacks one, or one has the wrong kind")
	}
	signer, ok1 := members(top["signer"], map[string]cjson.Kind{"id": cjson.String, "name": cjson.String})
	meaning, ok2 := members(top["meaning"], map[string]cjson.Kind{"code": cjson.String, "text": cjson.String})
	record, ok3 := members(top["record"], map[string]cjson.Kind{"type": cjson.String, "id": cjson.String, "version": cjson.String})
	content, ok4 := members(top["content"], map[string]cjson.Kind{"rule": cjson.String, "alg": cjson.String, "digest": cjson.String})
	sealV, ok5 := members(top["seal"], map[string]cjson.Kind{"alg": cjson.String, "key": cjson.String, "value": cjson.String})
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return bad("signer, meaning, record, content or seal has members outside the format, lacks one, or one has the wrong kind")
	}
	var s Signature
	s.ID = top["id"].Text
	s.Signer = Signer{AccountID: signer["id"].Text, Name: signer["name"].Text}
	s.Meaning = Meaning{Code: meaning["code"].Text, Text: meaning["text"].Text}
	t, err := time.Parse(timeLayout, top["time"].Text)
	if err != nil || t.Format(timeLayout) != top["time"].Text {
		return bad("time is not a UTC time with milliseconds")
	}
	s.Time = t
	s.TimeSource = top["time_source"].Text
	s.Record = Record{Type: record["type"].Text, ID: record["id"].Text, Version: record["version"].Text}
	s.ContentRule = content["rule"].Text
	sum, err := hex.DecodeString(content["digest"].Text)
	if err != nil || hex.EncodeToString(sum) != content["digest"].Text {
		return bad("content.digest is not lowercase hexadecimal")
	}
	s.Content = jcs.Digest{Algorithm: jcs.Algorithm(content["alg"].Text), Sum: sum}
	s.Authentication = top["authentication"].Text
	s.SessionID = top["session"].Text
	s.Previous = top["previous"].Text
	if !isID(s.ID) {
		return bad("id is not a signature identifier")
	}
	var b cjson.Builder
	b.String("alg", sealV["alg"].Text)
	b.String("key", sealV["key"].Text)
	b.String("value", sealV["value"].Text)
	sealJSON, _ := b.Bytes()
	if s.Seal, err = seal.ParseSeal(sealJSON); err != nil {
		return Signature{}, &Error{Code: CodeInvalidFormat, Field: "seal", Message: "the seal is not in its format", Err: err}
	}
	if ferr := s.Fields.validate(); ferr != nil {
		return Signature{}, &Error{Code: CodeInvalidFormat, Field: ferr.Field, Message: "a member has a value the format does not allow", Err: ferr}
	}
	return s, nil
}

// members czyta obiekt o dokładnie podanych składowych i rodzajach wartości.
func members(v cjson.Value, kinds map[string]cjson.Kind) (map[string]cjson.Value, bool) {
	if v.Kind != cjson.Object || len(v.Members) != len(kinds) {
		return nil, false
	}
	out := map[string]cjson.Value{}
	for _, m := range v.Members {
		kind, ok := kinds[m.Name]
		if !ok || m.Value.Kind != kind {
			return nil, false
		}
		out[m.Name] = m.Value
	}
	return out, true
}
