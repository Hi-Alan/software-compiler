// This file is the v2 render package's language module for Go.
//
// Boundary (task S3b 语言与方言边界, mirroring php.go and js.go): the generic
// driver in this package names no target and no language; the Go lexicon
// lives in the target's own data (templates/gin.v2/). This module is the one
// registered lexical helper for the Go side — it escapes a value for safe
// embedding inside a double-quoted Go string literal, which is where an
// IR-carried string (a CEL expression, a composed SQL query, a validation
// message) becomes Go source. It carries no semantics and knows no target:
// the acceptance grep for language names hits this file, the tests, and the
// one registration line in pipeline.go by design, and the report registers it
// as the package's Go boundary.
//
// The escaped forms are Go's own: inside a double-quoted interpreted string
// literal the backslash, the double quote and the control characters are
// special, so those are what get escaped. A value that would break out of the
// literal cannot, which is what makes embedding an author-written expression
// safe. A raw newline never survives: a Go string literal cannot span lines.

package v2

import (
	"fmt"
	"strings"
)

// goStr escapes s for embedding inside a double-quoted Go string literal.
//
// The control characters with a short spelling get it; every other C0 control
// character is emitted as a hex escape. That last branch is what makes the
// guarantee total rather than enumerative: a NUL (or any C0 byte) would
// otherwise be written into the source verbatim, where the Go scanner rejects
// it — the generated file would not compile, and the failure would surface as
// a syntax error in code the author never wrote.
func goStr(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\x%02x`, r)
				continue
			}
			b.WriteRune(r)
		}
	}
	return b.String()
}
