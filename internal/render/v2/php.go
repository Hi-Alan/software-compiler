// This file is the v2 render package's language module for PHP.
//
// Boundary (task S3b 语言与方言边界): the generic driver in this package names
// no target and no language; the language lexicon lives in the target's own
// data (templates/laravel.v2/). This module is the single registered
// exception — a lexical helper that escapes a value for safe embedding inside
// a PHP string literal, needed wherever an IR-carried string (a CEL
// expression, a validation message) becomes PHP source. It carries no
// semantics and knows no target: the acceptance grep for language names hits
// this file and the tests by design, and the report registers it as the
// package's language boundary.
//
// The escaped forms are PHP's own: inside a single-quoted literal only the
// backslash and the single quote are special, so only those two are escaped.
// A value that would break out of the literal cannot, which is what makes
// embedding an author-written expression safe.

package v2

import "strings"

// phpStr escapes s for embedding inside a single-quoted PHP string literal.
func phpStr(s string) string {
	return strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s)
}
