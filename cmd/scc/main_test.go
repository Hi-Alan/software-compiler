package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseNormalizeArgs(t *testing.T) {
	input, output := parseNormalizeArgs([]string{"examples/crm", "-o", "normalized.yaml"})
	if input != "examples/crm" || output != "normalized.yaml" {
		t.Fatalf("unexpected args: input=%q output=%q", input, output)
	}
}

func TestParseConformanceArgs(t *testing.T) {
	suite, templates := parseConformanceArgs([]string{
		"--level", "1",
		"--suite", "suite",
		"--templates", "target-templates",
	})
	if suite != "suite" || templates != "target-templates" {
		t.Fatalf("unexpected args: suite=%q templates=%q", suite, templates)
	}
}

func TestWriteFileAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "normalized.yaml")
	if err := writeFileAtomic(path, []byte("version: \"0.1\"\n")); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "version: \"0.1\"\n" {
		t.Fatalf("unexpected body: %q", body)
	}
}
