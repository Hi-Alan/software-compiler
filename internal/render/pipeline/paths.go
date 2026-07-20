package pipeline

import (
	"fmt"
	"regexp"
	"strings"
)

var pathPlaceholderRe = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)

// expandPath replaces {{key}} placeholders in a path template.
func expandPath(tmpl string, vars map[string]string) (string, error) {
	if tmpl == "" {
		return "", fmt.Errorf("empty path template")
	}
	var missing []string
	out := pathPlaceholderRe.ReplaceAllStringFunc(tmpl, func(match string) string {
		sub := pathPlaceholderRe.FindStringSubmatch(match)
		if len(sub) != 2 {
			return match
		}
		key := sub[1]
		if v, ok := vars[key]; ok {
			return v
		}
		missing = append(missing, key)
		return match
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("path %q missing vars: %s", tmpl, strings.Join(missing, ", "))
	}
	return out, nil
}

// ExpandPathForTest exports expandPath for unit tests.
func ExpandPathForTest(tmpl string, vars map[string]string) (string, error) {
	return expandPath(tmpl, vars)
}
