package jcs

import "strconv"

// Code identifies the reason of an [Error]. Codes are stable: callers may compare them and translate them.
type Code string

// The codes of all errors this package returns.
const (
	// CodeSyntax: the input is not a JSON text according to RFC 8259.
	CodeSyntax Code = "syntax"
	// CodeUnexpectedEnd: the input ends inside a value, or is empty.
	CodeUnexpectedEnd Code = "unexpected-end"
	// CodeTrailingData: something other than whitespace follows the JSON value.
	CodeTrailingData Code = "trailing-data"
	// CodeByteOrderMark: the input starts with a UTF-8 byte order mark.
	CodeByteOrderMark Code = "byte-order-mark"
	// CodeInvalidUTF8: a string holds a byte sequence that is not UTF-8.
	CodeInvalidUTF8 Code = "invalid-utf8"
	// CodeControlCharacter: a string holds an unescaped character below U+0020.
	CodeControlCharacter Code = "control-character"
	// CodeInvalidEscape: a string holds an escape sequence that JSON does not define.
	CodeInvalidEscape Code = "invalid-escape"
	// CodeLoneSurrogate: a \u escape names a surrogate that is not part of a pair.
	CodeLoneSurrogate Code = "lone-surrogate"
	// CodeNoncharacter: a string holds a Unicode noncharacter, which I-JSON forbids.
	CodeNoncharacter Code = "noncharacter"
	// CodeDuplicateName: an object has two members with the same name.
	CodeDuplicateName Code = "duplicate-name"
	// CodeNumberRange: a number is outside the range of an IEEE 754 double, or is NaN or infinite.
	CodeNumberRange Code = "number-range"
	// CodeNumberInexact: a number literal loses digits when held in an IEEE 754 double.
	CodeNumberInexact Code = "number-inexact"
	// CodeLimitSize: the input is longer than Options.MaxSize.
	CodeLimitSize Code = "limit-size"
	// CodeLimitDepth: arrays and objects are nested deeper than Options.MaxDepth.
	CodeLimitDepth Code = "limit-depth"
	// CodeUnknownAlgorithm: the digest algorithm is not one this package provides.
	CodeUnknownAlgorithm Code = "unknown-algorithm"
)

// Error is the error type of this package.
type Error struct {
	// Code is the stable reason.
	Code Code
	// Offset is the byte offset in the input the error refers to, or -1 when it does not refer to the input.
	Offset int
	// Message is a short English description.
	Message string
}

// Error returns the message with the offset and the code.
func (e *Error) Error() string {
	s := "jcs: " + e.Message
	if e.Offset >= 0 {
		s += " at offset " + strconv.Itoa(e.Offset)
	}
	return s + " [" + string(e.Code) + "]"
}

func errorAt(code Code, offset int, message string) *Error {
	return &Error{Code: code, Offset: offset, Message: message}
}
