package compile_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
)

const manifestName = ".scc-manifest.json"

// onceServicePath is the developer-owned path the lifecycle test seeds by hand.
// No template emits it yet — the declaration arrives with S5, which is the first
// feature that needs a developer-owned file. Until then the path is exercised
// through the manifest's own bookkeeping.
const onceServicePath = "backend/app/Services/OrderService.php"

// templatesWithOnceDeclaration copies the repository's real templates tree and
// adds a `once` declaration to the Laravel overlay registry.
//
// Using the real tree rather than a hand-built one keeps these tests honest: they
// run the same four targets the product ships, so a change to the registry format
// or the CRUD recipe shows up here rather than passing against a fixture that no
// longer resembles reality.
func templatesWithOnceDeclaration(t *testing.T, oncePaths ...string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "templates")
	if err := copyTree("../../templates", root); err != nil {
		t.Fatal(err)
	}
	if len(oncePaths) > 0 {
		registry := filepath.Join(root, "laravel", "overlays", "registry.yaml")
		body, err := os.ReadFile(registry)
		if err != nil {
			t.Fatal(err)
		}
		var declarations strings.Builder
		declarations.WriteString("\n# Developer-owned output: seeded by the compiler, then the developer's.\nonce:\n")
		for _, p := range oncePaths {
			declarations.WriteString("  - " + p + "\n")
		}
		merged := append(body, declarations.String()...)
		if err := os.WriteFile(registry, merged, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// realTemplates returns the repository templates unmodified.
func realTemplates() string { return "../../templates" }

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, relative)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, body, 0o644)
	})
}

const probeBIR = `version: "0.2"
app:
  name: probe
  title: Probe

entities:
  - name: Order
    label: 订单
    fields:
      - { name: code, type: string, required: true, label: 编号 }
    patterns:
      - crud
`

// probeInput writes a Business IR sample and returns its directory.
func probeInput(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "business.ir.yaml"), []byte(probeBIR), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// compileTo runs one compile with the repository's four real targets.
//
// PipelineV1 is explicit and load-bearing: the once/manifest lifecycle these
// tests exercise is declared in the **v1** overlay registry
// (templates/<target>/overlays/registry.yaml, top-level `once:` list of literal
// output paths). The v2 registry is a different file with a different format
// (templates/*.v2/..., where `once:` is a per-overlay boolean and the output
// path is derived from the target's paths table), so leaving Pipeline unset —
// which now means v2 — would point these tests at a registry they do not
// declare anything in.
func compileTo(t *testing.T, templatesDir, inputDir, outputDir string) {
	t.Helper()
	if _, err := compile.Run(compile.Options{
		Pipeline: compile.PipelineV1,
		InputDir: inputDir, OutputDir: outputDir,
		TemplatesDir: templatesDir, BackendTarget: "laravel", FrontendTarget: "vue-tdesign",
	}); err != nil {
		t.Fatalf("compile: %v", err)
	}
}

// readManifest loads the published write log.
func readManifest(t *testing.T, outputDir string) compile.OutputManifest {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(outputDir, manifestName))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var manifest compile.OutputManifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	return manifest
}

// TestOnceFileLifecycle walks the five acceptance cases as one sequence over
// three builds, because each case is defined by what the previous build left
// behind: a seeded file, a developer's edit to it, its deletion, an unmanaged
// file beside it, and a failed build.
func TestOnceFileLifecycle(t *testing.T) {
	templatesDir := templatesWithOnceDeclaration(t, "app/Services/OrderService.php")
	inputDir := probeInput(t)
	outputDir := filepath.Join(t.TempDir(), "output")
	servicePath := filepath.Join(outputDir, filepath.FromSlash(onceServicePath))

	// (1) First build: the manifest accounts for every published file, and all
	// of them are compiler-owned because no template emits a once file yet.
	compileTo(t, templatesDir, inputDir, outputDir)
	manifest := readManifest(t, outputDir)
	if len(manifest.Records) == 0 {
		t.Fatal("manifest records no files at all")
	}
	for _, record := range manifest.Records {
		if record.Mode != compile.ModeGenerated {
			t.Errorf("%s has mode %q, want generated", record.Path, record.Mode)
		}
	}
	// The declaration is known to the compiler even though nothing emits it, so
	// the path must not be recorded as generated.
	if record, found := manifest.Record(onceServicePath); found {
		t.Errorf("%s is recorded although no template emits it yet (mode %q)", onceServicePath, record.Mode)
	}

	// Seed the file the way a build that emits it would, then let the developer
	// edit it. From here the lifecycle is the real one.
	if err := os.MkdirAll(filepath.Dir(servicePath), 0o755); err != nil {
		t.Fatal(err)
	}
	edited := "<?php // developer's implementation\n"
	if err := os.WriteFile(servicePath, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	// An unmanaged file beside it: not declared once, so the compiler owns it.
	orphan := filepath.Join(outputDir, "backend", "app", "Handwritten.php")
	if err := os.WriteFile(orphan, []byte("<?php // mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// (2) Second build: the declared file survives untouched, marked preserved.
	compileTo(t, templatesDir, inputDir, outputDir)
	body, err := os.ReadFile(servicePath)
	if err != nil {
		t.Fatalf("developer-owned file was removed: %v", err)
	}
	if string(body) != edited {
		t.Errorf("developer-owned file was rewritten:\ngot  %q\nwant %q", body, edited)
	}
	record, found := readManifest(t, outputDir).Record(onceServicePath)
	if !found {
		t.Fatal("developer-owned file is missing from the manifest")
	}
	if !record.Once {
		t.Error("manifest does not mark the declared path as once")
	}
	if record.Mode != compile.ModePreserved {
		t.Errorf("mode = %q, want %q", record.Mode, compile.ModePreserved)
	}
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != record.SHA256 {
		t.Error("manifest hash does not match the file on disk")
	}

	// (4) The unmanaged file is gone: it is in neither the manifest nor once.
	if _, err := os.Stat(orphan); !os.IsNotExist(err) {
		t.Error("a hand-written file that is not once survived the build")
	}

	// (3) Delete it and it is not resurrected: no template emits it, so nothing
	// re-seeds it. The declaration keeps the path reserved for the developer.
	if err := os.Remove(servicePath); err != nil {
		t.Fatal(err)
	}
	compileTo(t, templatesDir, inputDir, outputDir)
	if _, err := os.Stat(servicePath); !os.IsNotExist(err) {
		t.Error("a deleted developer-owned file was re-seeded by a template")
	}
}

// TestUnmanagedFilesAreClearedOnPublish pins the contract directly: whatever the
// previous build left in the output that the new build does not produce is gone
// after publishing, except the paths the manifest marks once.
func TestUnmanagedFilesAreClearedOnPublish(t *testing.T) {
	templatesDir := realTemplates()
	inputDir := probeInput(t)
	outputDir := filepath.Join(t.TempDir(), "output")

	compileTo(t, templatesDir, inputDir, outputDir)
	before, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(before) == 0 {
		t.Fatal("first build produced nothing")
	}
	// Leave three kinds of debris: inside a rendered tree, beside it, and the
	// log itself (which must survive, or the next build loses all ownership).
	debris := []string{
		filepath.Join(outputDir, "backend", "app", "Stray.php"),
		filepath.Join(outputDir, "frontend", "stray.txt"),
		filepath.Join(outputDir, "stray-root.txt"),
	}
	for _, path := range debris {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("debris"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	compileTo(t, templatesDir, inputDir, outputDir)
	for _, path := range debris {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s survived a rebuild without being produced", strings.TrimPrefix(path, outputDir))
		}
	}
	if _, err := os.Stat(filepath.Join(outputDir, manifestName)); err != nil {
		t.Errorf("the write log did not survive its own build: %v", err)
	}
}

// TestFailedBuildLeavesOutputIntact is the atomicity contract: a compile that
// fails must not replace, reorder or truncate what was already published.
func TestFailedBuildLeavesOutputIntact(t *testing.T) {
	templatesDir := realTemplates()
	outputDir := filepath.Join(t.TempDir(), "output")

	compileTo(t, templatesDir, probeInput(t), outputDir)
	before := snapshotTree(t, outputDir)

	// An input the passes reject, written into a directory of its own so the
	// good sample stays intact.
	badInput := t.TempDir()
	if err := os.WriteFile(filepath.Join(badInput, "business.ir.yaml"),
		[]byte("version: \"0.2\"\napp: {name: bad}\nentities: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := compile.Run(compile.Options{
		InputDir: badInput, OutputDir: outputDir,
		TemplatesDir: templatesDir, BackendTarget: "laravel", FrontendTarget: "vue-tdesign",
	}); err == nil {
		t.Fatal("expected the invalid sample to fail compilation")
	}

	if after := snapshotTree(t, outputDir); !equalTrees(before, after) {
		t.Errorf("failed build changed the published output:\nbefore %d files\nafter  %d files",
			len(before), len(after))
		for path := range before {
			if _, ok := after[path]; !ok {
				t.Errorf("  lost %s", path)
			}
		}
		for path := range after {
			if _, ok := before[path]; !ok {
				t.Errorf("  gained %s", path)
			}
		}
	}
}

// TestManifestIsDeterministic asserts the log itself introduces no instability:
// no absolute paths, no timestamps, sorted records.
func TestManifestIsDeterministic(t *testing.T) {
	templatesDir := realTemplates()
	inputDir := probeInput(t)
	first := filepath.Join(t.TempDir(), "a")
	second := filepath.Join(t.TempDir(), "b")
	compileTo(t, templatesDir, inputDir, first)
	compileTo(t, templatesDir, inputDir, second)
	one, err := os.ReadFile(filepath.Join(first, manifestName))
	if err != nil {
		t.Fatal(err)
	}
	two, err := os.ReadFile(filepath.Join(second, manifestName))
	if err != nil {
		t.Fatal(err)
	}
	if string(one) != string(two) {
		t.Error("manifest differs between two compiles into different directories")
	}
	if strings.Contains(string(one), t.TempDir()) || strings.Contains(string(one), string(filepath.Separator)+"tmp"+string(filepath.Separator)) {
		t.Errorf("manifest embeds an absolute path:\n%s", one)
	}
	// Records must be sorted, so a diff between two logs is readable.
	var manifest compile.OutputManifest
	if err := json.Unmarshal(one, &manifest); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(manifest.Records); i++ {
		if manifest.Records[i-1].Path >= manifest.Records[i].Path {
			t.Errorf("records are not sorted: %q then %q",
				manifest.Records[i-1].Path, manifest.Records[i].Path)
		}
	}
}

// TestManifestCoversEveryPublishedFile is the anti-omission check: the log must
// account for the whole tree, since "not in the manifest" is what authorizes
// deletion at publish time.
func TestManifestCoversEveryPublishedFile(t *testing.T) {
	outputDir := filepath.Join(t.TempDir(), "output")
	compileTo(t, realTemplates(), probeInput(t), outputDir)
	onDisk := snapshotTree(t, outputDir)
	delete(onDisk, manifestName)
	manifest := readManifest(t, outputDir)
	if len(manifest.Records) != len(onDisk) {
		t.Errorf("manifest records %d files, tree holds %d", len(manifest.Records), len(onDisk))
	}
	for _, record := range manifest.Records {
		body, ok := onDisk[record.Path]
		if !ok {
			t.Errorf("manifest records %s, which is not in the tree", record.Path)
			continue
		}
		if len(body) != record.Bytes {
			t.Errorf("%s: manifest says %d bytes, tree holds %d", record.Path, record.Bytes, len(body))
		}
		sum := sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != record.SHA256 {
			t.Errorf("%s: manifest hash does not match the file", record.Path)
		}
	}
}

func snapshotTree(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(relative)] = body
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func equalTrees(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for path, left := range a {
		right, ok := b[path]
		if !ok || string(left) != string(right) {
			return false
		}
	}
	return true
}

// TestOnceDeclarationValidation covers the registry's `once` parsing, including
// the paths that would let a target reach outside the tree the manifest
// describes — a path carried over from outside would never be cleared, because
// the publish step only trusts what the manifest lists.
//
// PipelineV1 is explicit because the `once` declaration being validated is a
// **v1 registry format**: a free-form list of literal output paths at the top
// level of templates/<target>/overlays/registry.yaml. That is the only place
// an author can write an escaping literal, which is why only v1 can produce
// these four rejections. The v2 registry (templates/*.v2/overlays/registry.yaml)
// carries no literal path at all — `once` is a per-overlay boolean and the
// output path is expanded from the target's closed `paths` slot table in
// target.v2.yaml — so under v2 the four negative cases below pass vacuously
// rather than being enforced. That is a format difference, not a v2 leniency:
// there is no v2 input that `/etc/passwd` could be smuggled through. The v1
// validation this test pins is therefore the load-bearing guard for the format
// that accepts literal paths.
func TestOnceDeclarationValidation(t *testing.T) {
	cases := []struct {
		name     string
		once     string
		wantErr  string
		wantKept []string
	}{
		{name: "absent", once: "", wantKept: nil},
		{
			name:     "normalized and sorted",
			once:     "  - b/second.php\n  - a/first.php\n  - ./a/first.php\n",
			wantKept: []string{"a/first.php", "b/second.php"},
		},
		{name: "absolute rejected", once: "  - /etc/passwd\n", wantErr: "must be relative"},
		{name: "parent escape rejected", once: "  - ../outside.php\n", wantErr: "escapes the output directory"},
		{name: "nested escape rejected", once: "  - a/../../outside.php\n", wantErr: "escapes the output directory"},
		{name: "empty entry rejected", once: "  - \"   \"\n", wantErr: "is empty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			templatesDir := templatesWithOnceDeclaration(t)
			registry := filepath.Join(templatesDir, "laravel", "overlays", "registry.yaml")
			body, err := os.ReadFile(registry)
			if err != nil {
				t.Fatal(err)
			}
			// Strip any previous declaration, then append this case's.
			if index := strings.Index(string(body), "\n# Developer-owned output"); index >= 0 {
				body = body[:index]
			}
			if tc.once != "" {
				body = append(body, []byte("\n# Developer-owned output\nonce:\n"+tc.once)...)
			}
			if err := os.WriteFile(registry, body, 0o644); err != nil {
				t.Fatal(err)
			}

			outputDir := filepath.Join(t.TempDir(), "output")
			_, compileErr := compile.Run(compile.Options{
				Pipeline: compile.PipelineV1,
				InputDir: probeInput(t), OutputDir: outputDir,
				TemplatesDir: templatesDir, BackendTarget: "laravel", FrontendTarget: "vue-tdesign",
			})
			if tc.wantErr != "" {
				if compileErr == nil {
					t.Fatalf("expected %q to be rejected", tc.once)
				}
				if !strings.Contains(compileErr.Error(), tc.wantErr) {
					t.Errorf("error %q does not mention %q", compileErr, tc.wantErr)
				}
				return
			}
			if compileErr != nil {
				t.Fatal(compileErr)
			}
			if len(tc.wantKept) == 0 {
				return
			}
			declared, err := compile.DeclaredOnceOutputs(templatesDir, "laravel", "vue-tdesign")
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tc.wantKept {
				if !contains(declared, "backend/"+want) {
					t.Errorf("declared paths %v do not include backend/%s", declared, want)
				}
			}
			if len(declared) != len(tc.wantKept) {
				t.Errorf("declared %d paths, want %d (%v)", len(declared), len(tc.wantKept), tc.wantKept)
			}
		})
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
