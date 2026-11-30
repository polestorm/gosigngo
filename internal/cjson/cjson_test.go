package cjson

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/polestorm/gosigngo/jcs"
)

// toAny zamienia drzewo na wartości encoding/json, żeby porównać odczyt z wyrocznią.
func toAny(v Value) any {
	switch v.Kind {
	case Bool:
		return v.Bool
	case Number:
		return json.Number(v.Text)
	case String:
		return v.Text
	case Array:
		out := []any{}
		for _, it := range v.Items {
			out = append(out, toAny(it))
		}
		return out
	case Object:
		out := map[string]any{}
		for _, m := range v.Members {
			out[m.Name] = toAny(m.Value)
		}
		return out
	}
	return nil
}

func TestParseMatchesEncodingJSON(t *testing.T) {
	bs := string(rune(92))
	for _, in := range []string{
		`null`, `true`, `false`, `0`, `-1.5`, `1e21`, `""`, `[]`, `{}`, `[[],{},[{}]]`,
		`{"b":[1,2,{"c":null}],"a":"x","":true,"z":{"y":{"x":[false]}}}`,
		`"a` + bs + `"b` + bs + bs + `c` + bs + `n` + bs + `t` + bs + `r` + bs + `b` + bs + `f` + bs + `u0000` + bs + `u001f/é€😀"`,
		`{"` + bs + `u0041` + bs + `n":"` + bs + `ud83d` + bs + `ude00"}`,
		`[1,"]",{"}":"{"},",",":"]`,
	} {
		v, canonical, err := Parse([]byte(in))
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		var want any
		dec := json.NewDecoder(bytes.NewReader(canonical))
		dec.UseNumber()
		if err := dec.Decode(&want); err != nil {
			t.Fatal(err)
		}
		if got := toAny(v); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %#v, want %#v", in, got, want)
		}
	}
	v, canonical, _ := Parse([]byte(` { "b" : [ 1 , { "z" : "x" , "a" : null } ] , "a" : 1.50 } `))
	b, _ := v.Get("b")
	if string(v.Raw) != string(canonical) || string(b.Raw) != `[1,{"a":null,"z":"x"}]` || string(b.Items[1].Raw) != `{"a":null,"z":"x"}` || string(b.Items[0].Raw) != "1" {
		t.Errorf("Raw: %s / %s", v.Raw, b.Raw)
	}
	if a, _ := v.Get("a"); string(a.Raw) != "1.5" {
		t.Errorf("Raw of a number: %s", a.Raw)
	}
	if _, _, err := ParseOptions([]byte(`[1]`), jcs.Options{MaxSize: 2}); err == nil {
		t.Error("ParseOptions ignores the size limit")
	}
	if _, _, err := Parse([]byte(`{"a":1,"a":2}`)); err == nil {
		t.Error("duplicate names accepted")
	}
}

func TestBuilder(t *testing.T) {
	var b Builder
	b.String("z", "a\"b\\c\n\x00é")
	b.Int("n", -42)
	b.Raw("list", List([][]byte{[]byte(`1`), []byte(`"x"`)}))
	b.String("a", "")
	out, err := b.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
	want := map[string]any{"z": "a\"b\\c\n\x00é", "n": float64(-42), "list": []any{float64(1), "x"}, "a": ""}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v", got)
	}
	if string(out[:5]) != `{"a":` {
		t.Errorf("not canonical: %s", out)
	}
	v, _, _ := Parse(out)
	if z, ok := v.Get("z"); !ok || z.Text != "a\"b\\c\n\x00é" {
		t.Errorf("Get: %#v", z)
	}
	if _, ok := v.Get("missing"); ok {
		t.Error("Get finds a missing member")
	}
	var bad Builder
	bad.String("x", "\xff")
	if _, err := bad.Bytes(); err == nil {
		t.Error("invalid UTF-8 accepted")
	}
	var empty Builder
	if out, _ := empty.Bytes(); string(out) != "{}" {
		t.Errorf("empty: %s", out)
	}
}
