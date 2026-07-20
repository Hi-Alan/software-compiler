package pipeline

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var pathVarRe = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.]+)\s*\}\}`)

// RenderPath substitutes {{ var }} placeholders in an output path template.
func RenderPath(tmpl string, vars map[string]any) (string, error) {
	out := pathVarRe.ReplaceAllStringFunc(tmpl, func(match string) string {
		sub := pathVarRe.FindStringSubmatch(match)
		if len(sub) != 2 {
			return match
		}
		key := sub[1]
		if key == "timestamp" {
			return time.Now().UTC().Format("20060102150405")
		}
		if strings.HasPrefix(key, "pad ") {
			parts := strings.Fields(key)
			if len(parts) == 3 {
				name := parts[1]
				width, _ := strconv.Atoi(parts[2])
				if v, ok := vars[name]; ok {
					return fmt.Sprintf("%0*d", width, toInt(v))
				}
			}
		}
		if v, ok := lookupVar(vars, key); ok {
			return fmt.Sprintf("%v", v)
		}
		return match
	})
	return out, nil
}

func lookupVar(vars map[string]any, key string) (any, bool) {
	if v, ok := vars[key]; ok {
		return v, true
	}
	parts := strings.Split(key, ".")
	var cur any = vars
	for _, p := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[p]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

func toInt(v any) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	default:
		return 0
	}
}
