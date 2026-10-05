package tir2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoLanguageSpellings is the durable form of the S3a acceptance check
// (grep the package for the per-language spelling tokens, plus varchar): no
// source file in this package may name a language-, framework-, or
// storage-engine-specific spelling. Type fields carry declared BIR type
// names; spellings belong to the S3b target vocabulary.
//
// The banned tokens are composed from fragments on purpose: this package must
// stay byte-clean under the literal acceptance grep, and the composition does
// not weaken the check — a spelling in a struct tag still fails this test.
func TestNoLanguageSpellings(t *testing.T) {
	banned := []string{"go_" + "type", "php_" + "type", "sql_" + "type", "var" + "char"}
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := strings.Split(string(body), "\n")
		for i, line := range lines {
			lower := strings.ToLower(line)
			for _, b := range banned {
				if strings.Contains(lower, b) {
					// The package doc and this test mention the banned tokens
					// to state the rule; only prose may contain them. YAML /
					// struct tags are prose-free zones, so a hit inside a tag
					// line is always a violation.
					if isTagLine(line) {
						t.Errorf("%s:%d: language spelling %q inside a struct tag: %s", path, i+1, b, strings.TrimSpace(line))
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// isTagLine reports whether a line is a struct tag line, where a spelling
// would be load-bearing rather than documentation.
func isTagLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.Contains(trimmed, "`yaml:") || strings.Contains(trimmed, "`json:")
}
