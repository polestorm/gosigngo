package jcs_test

import (
	"fmt"

	"github.com/polestorm/gosigngo/jcs"
)

func ExampleCanonicalize() {
	out, err := jcs.Canonicalize([]byte(`{ "title": "SOP-12", "version": 3.0, "approved": true, "tags": ["qa", "A\u0042"] }`))
	fmt.Println(string(out), err)
	// Output: {"approved":true,"tags":["qa","AB"],"title":"SOP-12","version":3} <nil>
}

// A number that a double cannot hold is rejected by default, because two different contents would otherwise
// have the same canonical form.
func ExampleCanonicalize_inexactNumber() {
	_, err := jcs.Canonicalize([]byte(`{"serial": 12345678901234567890}`))
	fmt.Println(err)

	out, _ := jcs.Options{AllowInexactNumbers: true}.Canonicalize([]byte(`{"serial": 12345678901234567890}`))
	fmt.Println(string(out))
	// Output:
	// jcs: number loses digits in an IEEE 754 double; use a string at offset 11 [number-inexact]
	// {"serial":12345678901234567000}
}

func ExampleOptions_Digest() {
	a, _ := jcs.Options{}.Digest(jcs.SHA256, []byte(`{"lot": "A1", "qty": 10}`))
	b, _ := jcs.Options{}.Digest(jcs.SHA256, []byte(`{"qty":1e1,"lot":"A1"}`))
	fmt.Println(a)
	fmt.Println(a.Equal(b))
	// Output:
	// sha-256:271e0a2216a7a68352c52bf98c4b8176cdb6c147155c3e520610f53f814c26b7
	// true
}
