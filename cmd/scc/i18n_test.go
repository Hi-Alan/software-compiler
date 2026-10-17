package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/i18n"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// These tests pin the ONCE axis of `scc i18n scaffold` (RFC-0007 §11.2): a
// corpus file a translator already edited must survive a re-run byte for
// byte. Without them, changing writeI18NScaffoldOnce to a plain Write would
// leave every compile gate green — the compile path never writes the input
// corpus at all, so nothing else could notice.

func scaffoldKeys() []tir.I18NKey {
	return []tir.I18NKey{
		{Key: "Customer.label", Group: tir.I18NGroupEntities, Source: "客户"},
		{Key: "app.title", Group: tir.I18NGroupApp, Source: "演示"},
	}
}

func TestWriteI18NScaffoldOncePreservesTamperedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, filepath.FromSlash(i18n.CorpusRelPath("en")))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	tampered := "locale: en\nCustomer.label: \"A translation a person wrote\"\n"
	if err := os.WriteFile(path, []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}

	seeded, err := writeI18NScaffoldOnce(dir, "en", scaffoldKeys())
	if err != nil {
		t.Fatalf("writeI18NScaffoldOnce: %v", err)
	}
	if seeded {
		t.Fatal("reported seeding a file that already existed — the once rule did not hold")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != tampered {
		t.Fatalf("existing corpus was overwritten:\n got: %q\nwant: %q", body, tampered)
	}
}

func TestWriteI18NScaffoldOnceSeedsWhenAbsent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, filepath.FromSlash(i18n.CorpusRelPath("en")))

	seeded, err := writeI18NScaffoldOnce(dir, "en", scaffoldKeys())
	if err != nil {
		t.Fatalf("writeI18NScaffoldOnce: %v", err)
	}
	if !seeded {
		t.Fatal("reported preserving a file that did not exist — nothing was seeded")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.Contains(text, "locale: en") {
		t.Errorf("seed does not carry the file-name locale:\n%s", text)
	}
	for _, want := range []string{"app.title:", "Customer.label:"} {
		if !strings.Contains(text, want) {
			t.Errorf("seed does not carry key %q:\n%s", want, text)
		}
	}
	// The source-language corpus is I18N-004; scaffold must never create one.
	if _, err := os.Stat(filepath.Join(dir, i18n.CorpusDir, "zh_CN.yaml")); err == nil {
		t.Error("scaffold created a source-language corpus")
	}
}
