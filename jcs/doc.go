// Package jcs produces the canonical form of a JSON text according to RFC 8785 (JSON Canonicalization Scheme) and
// computes its digest.
//
// The canonical form has no whitespace, object members sorted by the UTF-16 code units of their names, strings
// with the minimal set of escapes and numbers written as ECMAScript writes them. Two JSON texts with the same
// content therefore give the same bytes, and the same digest.
//
// The input must be I-JSON (RFC 7493): UTF-8 without a byte order mark, no duplicate member names, no surrogates
// or noncharacters in strings, numbers within the range of an IEEE 754 double. Anything else is rejected with an
// [*Error] that carries a fixed [Code] and the byte offset.
//
// # Numbers that a double cannot hold
//
// RFC 8785 serializes the IEEE 754 double a number is parsed into, so the literals 12345678901234567890 and
// 12345678901234567891 have the same canonical form. A digest computed over that form would not notice the
// change. By default this package therefore rejects a number literal that loses digits on its way through a
// double ([CodeNumberInexact]): a literal is accepted when the shortest decimal form of its double denotes the
// same decimal number as the literal. So 0.1, 4.50 and 1e3 are accepted, 12345678901234567890 and
// 0.1000000000000000000001 are not. Put long identifiers and amounts with many digits into JSON strings.
// [Options.AllowInexactNumbers] switches the check off and gives the plain behaviour of RFC 8785.
//
// The package reads no files, opens no connections and has no dependencies outside the Go standard library.
package jcs
