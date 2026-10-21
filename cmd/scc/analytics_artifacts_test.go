package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
)

// failingVocab answers nothing; the tests below fail before a spelling is asked
// for, and an error rather than a panic keeps a call that DOES reach the
// vocabulary visible instead of silently returning "".
type failingVocab struct{}

func (failingVocab) AggregateExpr(string) (string, error)      { return "", errors.New("no aggregate") }
func (failingVocab) AggregateQuery(string) (string, error)     { return "", errors.New("no aggregate") }
func (failingVocab) KeyCastExpr(string) (string, error)        { return "", errors.New("no cast") }
func (failingVocab) BucketExpr(string, string) (string, error) { return "", errors.New("no bucket") }
func (failingVocab) LinkExpr(string, string) (string, error)   { return "", errors.New("no link") }
func (failingVocab) PerAvgQuery() (string, error)              { return "", errors.New("no per-avg") }
func (failingVocab) DateDiffDaysExpr(string) (string, error)   { return "", errors.New("no date diff") }

// TestGenerationFailureLeavesNoIR pins spec/12 §4.2's ordering guarantee: the
// output directory is created only after GenerateArtifacts has produced the
// whole set. The IR used to be written first, so a query the generator refuses
// (here an id that would escape the output root) still left analytics.ir.json
// on disk and made a failed run look partially successful.
func TestGenerationFailureLeavesNoIR(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out")
	res := &analytics.CompileResult{IR: &analytics.IR{
		Queries: []analytics.QueryIR{{ID: "bad/id"}},
	}}
	_, _, _, diags, err := writeAnalyticsArtifacts(out, res, failingVocab{})
	if err == nil {
		t.Fatal("a query id carrying a path separator must be refused by the generator")
	}
	if len(diags) != 0 {
		t.Errorf("the refusal is a generation error, not a twin-link diagnostic: %v", diags)
	}
	if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
		t.Fatalf("generation failed but the output directory exists: %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(out, "analytics.ir.json")); !os.IsNotExist(statErr) {
		t.Fatalf("generation failed but analytics.ir.json exists: %v", statErr)
	}
}
