package pipeline

import (
	"fmt"
	"strings"
)

// JetGlobals returns Jet global helpers for manifest globals keys.
func JetGlobals(keys []string) map[string]any {
	out := map[string]any{
		"join": strings.Join,
	}
	for _, k := range keys {
		switch k {
		case "php":
			out["quoteList"] = quoteList
			out["phpBool"] = phpBool
			out["phpStr"] = phpStr
		case "vue":
			out["pascal"] = pascalCase
			out["jsStringArray"] = jsStringArray
		default:
			// ignore unknown; manifest schema documents allowed values
		}
	}
	return out
}

func quoteList(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = "'" + s + "'"
	}
	return strings.Join(quoted, ", ")
}

func phpBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// phpStr escapes a string for safe embedding inside a single-quoted PHP
// string literal (used to emit CEL expressions and messages verbatim).
func phpStr(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	return r.Replace(s)
}

func pascalCase(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, "")
}

func jsStringArray(v any) string {
	switch t := v.(type) {
	case []string:
		b := make([]string, len(t))
		for i, s := range t {
			b[i] = `"` + s + `"`
		}
		return "[" + strings.Join(b, ", ") + "]"
	default:
		return fmt.Sprintf("%v", v)
	}
}
