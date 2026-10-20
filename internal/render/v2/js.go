// This file is the v2 render package's language module for JavaScript /
// TypeScript.
//
// Boundary (task S3b 语言与方言边界, mirroring php.go): the generic driver in
// this package names no target and no language; the frontend lexicon lives in
// the target's own data (templates/vue/). This module is the one lexical
// helper for the frontend side — it escapes a value for safe embedding inside
// a single-quoted JS string literal, which is where an IR-carried string (a
// page label, an enum value, a validation message) becomes client source. It
// carries no semantics and knows no target: the acceptance grep for language
// names hits this file, the tests, and the one registration line in
// pipeline.go by design, and the report registers it as the package's JS
// boundary.
//
// The escaped forms are JavaScript's own: inside a single-quoted literal the
// backslash, the single quote, and the line terminators are special, so those
// are what get escaped. A value that would break out of the literal cannot,
// which is what makes embedding an author-written label safe.

package v2

import (
	"encoding/json"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/routepath"
)

// jsonStr renders s as a complete JSON string literal, quotes included. It is
// the escaper for the generated i18n catalogs (S6b-B): a catalog is JSON, so
// a text may not be embedded with the single-quoted-literal helper above.
// encoding/json escapes every character JSON requires (quotes, backslashes,
// control characters) and nothing a reader would miss.
func jsonStr(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		// A string always marshals; the branch exists so the caller never
		// receives an empty literal that would render invalid JSON.
		return `""`
	}
	return string(b)
}

// SpellJSPath spells a route's member position as a JS template
// interpolation. It is this package's single place where route punctuation
// becomes JavaScript: the route's structure (base, member position, slot,
// suffix) comes from the carrier, and only the punctuation around the slot is
// spelled here.
//
// A zero carrier or a collection route returns path unchanged: a legacy path
// without a carrier is a collection route, and a collection route has no
// member position to interpolate. A member route replaces the portable
// member segment "/:"+Slot with "/${"+Slot+"}", so the usual slot "id"
// reproduces the historical `:id` -> `${id}` spelling while a named slot
// spells itself.
func SpellJSPath(route routepath.RoutePath, path string) string {
	if route.IsZero() || !route.Member {
		return path
	}
	return strings.ReplaceAll(path, "/:"+route.Slot, "/${"+route.Slot+"}")
}

// jsStr escapes s for embedding inside a single-quoted JavaScript string
// literal.
func jsStr(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\'':
			b.WriteString(`\'`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
