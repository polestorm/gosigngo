# Error codes

Every error the library returns has a fixed code. Messages are in English and may change between versions; codes
do not. A caller compares the code (`err.(*jcs.Error).Code`) and may translate it. The test `TestErrorCatalog` keeps
this page equal to the constants in the source.

## Package `jcs`

Errors are `*jcs.Error` with `Code`, `Offset` (byte offset in the input, or -1) and `Message`.

| Code | Constant | Meaning |
|---|---|---|
| `syntax` | `jcs.CodeSyntax` | the input is not a JSON text according to RFC 8259 |
| `unexpected-end` | `jcs.CodeUnexpectedEnd` | the input ends inside a value, or is empty |
| `trailing-data` | `jcs.CodeTrailingData` | something other than whitespace follows the JSON value |
| `byte-order-mark` | `jcs.CodeByteOrderMark` | the input starts with a UTF-8 byte order mark |
| `invalid-utf8` | `jcs.CodeInvalidUTF8` | a string holds a byte sequence that is not UTF-8 |
| `control-character` | `jcs.CodeControlCharacter` | a string holds an unescaped character below U+0020 |
| `invalid-escape` | `jcs.CodeInvalidEscape` | a string holds an escape sequence that JSON does not define |
| `lone-surrogate` | `jcs.CodeLoneSurrogate` | a `\u` escape names a surrogate that is not part of a pair |
| `noncharacter` | `jcs.CodeNoncharacter` | a string holds a Unicode noncharacter, which I-JSON forbids |
| `duplicate-name` | `jcs.CodeDuplicateName` | an object has two members with the same name (compared after unescaping) |
| `number-range` | `jcs.CodeNumberRange` | a number is outside the range of an IEEE 754 double, or is NaN or infinite |
| `number-inexact` | `jcs.CodeNumberInexact` | a number literal loses digits when held in an IEEE 754 double; write it as a string, or set `Options.AllowInexactNumbers` for the plain RFC 8785 behaviour |
| `limit-size` | `jcs.CodeLimitSize` | the input is longer than `Options.MaxSize` (default 16 MiB) |
| `limit-depth` | `jcs.CodeLimitDepth` | arrays and objects are nested deeper than `Options.MaxDepth` (default 128) |
| `unknown-algorithm` | `jcs.CodeUnknownAlgorithm` | the digest algorithm is not `sha-256`, `sha-384` or `sha-512` |
