package compile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateOutputDirRejectsProtectedPaths(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for name, output := range map[string]string{
		"empty":     "",
		"root":      string(filepath.Separator),
		"cwd":       cwd,
		"input":     "../../examples/crm",
		"templates": "../../templates",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := validateOutputDir(output, "../../examples/crm", "../../templates"); err == nil {
				t.Fatalf("expected %q to be rejected", output)
			}
		})
	}
}

func TestValidateOutputDirAllowsSeparatePath(t *testing.T) {
	parent := t.TempDir()
	output := filepath.Join(parent, "generated")
	got, err := validateOutputDir(output, "../../examples/crm", "../../templates")
	if err != nil {
		t.Fatal(err)
	}
	if got != output {
		t.Fatalf("want %q, got %q", output, got)
	}
}

func TestPublishStagingDirReplacesOutput(t *testing.T) {
	parent := t.TempDir()
	output := filepath.Join(parent, "output")
	if err := os.MkdirAll(output, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "old.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	staging, err := newStagingDir(output)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staging, "new.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := publishStagingDir(staging, output); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(output, "new.txt")); err != nil {
		t.Fatal("new output was not published")
	}
	if _, err := os.Stat(filepath.Join(output, "old.txt")); !os.IsNotExist(err) {
		t.Fatal("old output was not replaced")
	}
}

func TestCompileFailurePreservesExistingOutput(t *testing.T) {
	parent := t.TempDir()
	output := filepath.Join(parent, "output")
	if err := os.MkdirAll(output, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(output, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Run(Options{
		InputDir:       "../../examples/crm",
		OutputDir:      output,
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "missing",
	})
	if err == nil {
		t.Fatal("expected compile failure")
	}
	body, readErr := os.ReadFile(sentinel)
	if readErr != nil || string(body) != "keep" {
		t.Fatalf("existing output changed after failure: body=%q err=%v", body, readErr)
	}
}
