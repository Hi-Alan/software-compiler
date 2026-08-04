package conformance_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const releaseSpecVersion = "0.2.0-rc.1"

func TestReleaseDocumentsHaveConsistentVersionAndStatus(t *testing.T) {
	files := []string{
		"README.md", "00-conventions.md", "01-scope-and-model.md", "02-kernel.md",
		"03-patterns.md", "03-pattern-composition.md", "04-expressions.md",
		"05-actions-and-capabilities.md", "06-processing-and-diagnostics.md",
		"07-conformance.md", "08-versioning-and-evolution.md",
		"level-1-profile.md", "level-2-profile.md", "appendix-a-traceability.md",
		"appendix-b-open-decisions.md",
	}
	for _, name := range files {
		body := readTestFile(t, filepath.Join("../../spec", name))
		if !strings.Contains(body, releaseSpecVersion) {
			t.Errorf("%s does not declare %s", name, releaseSpecVersion)
		}
		firstLines := strings.ToLower(strings.Join(strings.Split(body, "\n")[:min(8, len(strings.Split(body, "\n")))], "\n"))
		for _, stale := range []string{"status:** final", "status:** draft", "status:** skeleton"} {
			if strings.Contains(firstLines, stale) {
				t.Errorf("%s has stale status %q", name, stale)
			}
		}
	}
}

func TestSpecMarkdownLinksResolve(t *testing.T) {
	link := regexp.MustCompile(`\]\(([^)]+)\)`)
	err := filepath.WalkDir("../../spec", func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		body := readTestFile(t, path)
		for _, match := range link.FindAllStringSubmatch(body, -1) {
			target := strings.Split(match[1], "#")[0]
			if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(path), target)); err != nil {
				t.Errorf("broken link in %s: %s", path, match[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReleaseClausesHaveCoverage(t *testing.T) {
	clauses := []string{
		"L1-SER-001", "L1-KERN-001", "L1-KERN-002", "L1-REL-001", "L1-HINT-001",
		"L1-NORM-001", "L1-EXP-001", "L1-DIAG-001", "L1-CONF-001", "L1-PAT-001",
		"L2-SCOPE-001", "L2-SER-001", "L2-KERN-001", "L2-EXPR-001", "L2-LIFE-001",
		"L2-AUTH-001", "L2-CONF-001", "L2-PAT-001", "PAT-INV-001", "PAT-CONFLICT-001",
		"PROC-TRACE-001",
	}
	sources := readTestFile(t, "../../spec/level-1-profile.md") + readTestFile(t, "../../spec/level-2-profile.md") +
		readTestFile(t, "../../spec/03-patterns.md") + readTestFile(t, "../../spec/03-pattern-composition.md") +
		readTestFile(t, "../../spec/06-processing-and-diagnostics.md")
	coverage := readTestFile(t, "../../conformance/level-1/COVERAGE.md") + readTestFile(t, "../../conformance/level-2/COVERAGE.md")
	seen := map[string]bool{}
	for _, clause := range clauses {
		if seen[clause] {
			t.Fatalf("duplicate clause in release catalog: %s", clause)
		}
		seen[clause] = true
		if !strings.Contains(sources, clause) {
			t.Errorf("release clause missing from normative source: %s", clause)
		}
		if !strings.Contains(coverage, clause) {
			t.Errorf("release clause has no coverage mapping: %s", clause)
		}
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
