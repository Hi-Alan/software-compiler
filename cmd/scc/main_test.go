package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

func TestParseNormalizeArgs(t *testing.T) {
	input, output := parseNormalizeArgs([]string{"examples/crm", "-o", "normalized.yaml"})
	if input != "examples/crm" || output != "normalized.yaml" {
		t.Fatalf("unexpected args: input=%q output=%q", input, output)
	}
}

func TestParseConformanceArgs(t *testing.T) {
	suite, templates, level, extensions := parseConformanceArgs([]string{
		"--level", "2",
		"--suite", "suite",
		"--templates", "target-templates",
		"--extension", "presentation.x6",
	})
	if suite != "suite" || templates != "target-templates" || level != 2 || len(extensions) != 1 || extensions[0] != "presentation.x6" {
		t.Fatalf("unexpected args: suite=%q templates=%q level=%d extensions=%v", suite, templates, level, extensions)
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

func TestActionContractViewSortedBySubjectAndName(t *testing.T) {
	cap := &capir.Document{
		App: capir.AppMeta{Name: "demo", Title: "Demo"},
		Entities: []capir.EntityCapabilities{
			{Entity: "Order", ActionContracts: []capir.ActionContract{
				{Subject: "Order", Name: "update"}, {Subject: "Order", Name: "create"}, {Subject: "Order", Name: "confirm"},
			}},
			{Entity: "Visit", ActionContracts: []capir.ActionContract{
				{Subject: "Visit", Name: "list"}, {Subject: "Visit", Name: "get"},
			}},
		},
	}
	got := actionContractView(cap)
	want := []struct{ subject, name string }{
		{"Order", "confirm"}, {"Order", "create"}, {"Order", "update"},
		{"Visit", "get"}, {"Visit", "list"},
	}
	if len(got) != len(want) {
		t.Fatalf("view length = %d, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].Subject != w.subject || got[i].Name != w.name {
			t.Fatalf("view[%d] = %s.%s, want %s.%s", i, got[i].Subject, got[i].Name, w.subject, w.name)
		}
	}
}
