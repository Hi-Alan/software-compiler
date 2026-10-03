package conformance

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"gopkg.in/yaml.v3"
)

// Test type names declared by an extension manifest. Only negativePatch is
// executed by this package; the remaining names document checks that the
// runner asserts directly against goldens.
const (
	testTypeGeneratedTarget = "generated_target"
	testTypeNegative        = "negative"
	testTypeNegativePatch   = "negative_patch"
)

// Patch op values. The set is closed: an unknown op is a manifest error, never
// a silently ignored no-op.
const (
	patchOpAdd     = "add"
	patchOpReplace = "replace"
	patchOpRemove  = "remove"
)

// manifestTest is the subset of an extension manifest entry this package reads.
// Entries of any other type decode into the same struct; the Type field routes
// them.
type manifestTest struct {
	ID              string   `yaml:"id"`
	Type            string   `yaml:"type"`
	Status          string   `yaml:"status"`
	Base            string   `yaml:"base"`
	Patches         []Patch  `yaml:"patches"`
	ExpectCodes     []string `yaml:"expect_codes"`
	ExpectNoPublish bool     `yaml:"expect_no_publish"`
}

type extensionManifest struct {
	Extension string         `yaml:"extension"`
	Tests     []manifestTest `yaml:"tests"`
}

// Patch is one in-memory mutation of a base sample file, located by JSON
// Pointer (RFC 6901). It replaces the sed expressions used by sc-mini's
// run.sh: the target is addressed structurally, so a patch survives edits to
// the surrounding fixture.
type Patch struct {
	File  string `yaml:"file"`
	Op    string `yaml:"op"`
	Path  string `yaml:"path"`
	Value any    `yaml:"value,omitempty"`
}

// negativePatchCase is a manifest entry of type negative_patch: a base sample
// plus the patches that make it invalid.
type negativePatchCase struct {
	id              string
	baseDir         string
	patches         []Patch
	expectCodes     []string
	expectNoPublish bool
}

// RunNegativePatchCases executes every `negative_patch` entry in the manifest
// at manifestPath. Each case copies the base sample into a temporary directory,
// applies its patches in memory, and asserts the compile fails with the
// expected diagnostic codes.
//
// checkPrefix namespaces the recorded check IDs; recordPass receives one ID per
// case that passed.
func RunNegativePatchCases(manifestPath, templatesDir, checkPrefix string, recordPass func(string)) error {
	cases, err := loadNegativePatchCases(manifestPath)
	if err != nil {
		return confError(checkPrefix, err)
	}
	for _, tc := range cases {
		check := checkPrefix + "." + tc.id
		if err := runNegativePatchCase(tc, templatesDir); err != nil {
			return confError(check, err)
		}
		recordPass(check)
	}
	return nil
}

func loadNegativePatchCases(manifestPath string) ([]negativePatchCase, error) {
	body, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	var manifest extensionManifest
	if err := yaml.Unmarshal(body, &manifest); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(manifestPath), err)
	}
	baseRoot := filepath.Dir(manifestPath)
	cases := make([]negativePatchCase, 0, len(manifest.Tests))
	for _, entry := range manifest.Tests {
		if entry.Type != testTypeNegativePatch {
			continue
		}
		if entry.ID == "" {
			return nil, fmt.Errorf("negative_patch entry is missing an id")
		}
		if entry.Base == "" {
			return nil, fmt.Errorf("negative_patch %q is missing base", entry.ID)
		}
		if len(entry.Patches) == 0 {
			return nil, fmt.Errorf("negative_patch %q declares no patches", entry.ID)
		}
		if len(entry.ExpectCodes) == 0 {
			return nil, fmt.Errorf("negative_patch %q declares no expect_codes", entry.ID)
		}
		cases = append(cases, negativePatchCase{
			id:              entry.ID,
			baseDir:         filepath.Join(baseRoot, filepath.FromSlash(entry.Base)),
			patches:         entry.Patches,
			expectCodes:     entry.ExpectCodes,
			expectNoPublish: entry.ExpectNoPublish,
		})
	}
	return cases, nil
}

func runNegativePatchCase(tc negativePatchCase, templatesDir string) error {
	inputDir, cleanup, err := materializePatchedSample(tc)
	if err != nil {
		return err
	}
	defer cleanup()

	// The output must not sit inside the patched sample: compile.Run rejects an
	// output directory that overlaps its input, which would mask the diagnostic
	// under test behind a safety error.
	outputDir, err := os.MkdirTemp("", "scc-negative-patch-out-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(outputDir)
	outputDir = filepath.Join(outputDir, "output")

	result, compileErr := compile.Run(compile.Options{
		InputDir:       inputDir,
		OutputDir:      outputDir,
		TemplatesDir:   templatesDir,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	})
	if compileErr == nil {
		return fmt.Errorf("negative case unexpectedly compiled")
	}
	diagnostics := compileDiagnostics(result, compileErr)
	for _, code := range tc.expectCodes {
		if !hasDiagnosticCode(diagnostics, code) {
			return fmt.Errorf("expected %s, got %s", code, summarizeCodes(diagnostics))
		}
	}
	if tc.expectNoPublish {
		if _, err := os.Stat(outputDir); !os.IsNotExist(err) {
			return fmt.Errorf("negative case published an output directory")
		}
	}
	return nil
}

// compileDiagnostics merges the diagnostics attached to a failed compile with
// those parsed off the error, because the two stages report through different
// channels.
func compileDiagnostics(result *compile.Result, compileErr error) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	if result != nil {
		diagnostics = append(diagnostics, result.Diagnostics...)
	}
	seen := map[string]bool{}
	for _, d := range diagnostics {
		seen[d.Code+"/"+string(d.Severity)] = true
	}
	for _, d := range diagnostic.FromError(compileErr) {
		if seen[d.Code+"/"+string(d.Severity)] {
			continue
		}
		seen[d.Code+"/"+string(d.Severity)] = true
		diagnostics = append(diagnostics, d)
	}
	return diagnostics
}

func summarizeCodes(diagnostics []diagnostic.Diagnostic) string {
	if len(diagnostics) == 0 {
		return "no diagnostics"
	}
	codes := make([]string, 0, len(diagnostics))
	for _, d := range diagnostics {
		codes = append(codes, d.Code)
	}
	return strings.Join(codes, ", ")
}

// materializePatchedSample copies the base sample into a temporary directory
// and applies the case patches to the copy. The returned cleanup removes it.
func materializePatchedSample(tc negativePatchCase) (string, func(), error) {
	noop := func() {}
	root, err := os.MkdirTemp("", "scc-negative-patch-")
	if err != nil {
		return "", noop, err
	}
	cleanup := func() { _ = os.RemoveAll(root) }
	inputDir := filepath.Join(root, "input")
	if err := copyTree(tc.baseDir, inputDir); err != nil {
		cleanup()
		return "", noop, fmt.Errorf("copy base sample: %w", err)
	}
	// Group patches per file so each file is parsed and written once, in
	// declaration order.
	order := make([]string, 0, len(tc.patches))
	byFile := map[string][]Patch{}
	for _, p := range tc.patches {
		if p.File == "" {
			cleanup()
			return "", noop, fmt.Errorf("patch is missing file")
		}
		if _, seen := byFile[p.File]; !seen {
			order = append(order, p.File)
		}
		byFile[p.File] = append(byFile[p.File], p)
	}
	for _, file := range order {
		path := filepath.Join(inputDir, filepath.FromSlash(file))
		if err := patchFileInPlace(path, byFile[file]); err != nil {
			cleanup()
			return "", noop, err
		}
	}
	return inputDir, cleanup, nil
}

// patchFileInPlace applies patches to one YAML file, preserving everything the
// patches do not touch, including comments and key order.
func patchFileInPlace(path string, patches []Patch) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read patch target %s: %w", filepath.Base(path), err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(body, &doc); err != nil {
		return fmt.Errorf("parse patch target %s: %w", filepath.Base(path), err)
	}
	for _, p := range patches {
		if err := applyPatch(&doc, p); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
	}
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(&doc); err != nil {
		return fmt.Errorf("encode patched %s: %w", filepath.Base(path), err)
	}
	if err := encoder.Close(); err != nil {
		return fmt.Errorf("encode patched %s: %w", filepath.Base(path), err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write patched %s: %w", filepath.Base(path), err)
	}
	return nil
}

// applyPatch applies one patch to a parsed YAML document.
func applyPatch(doc *yaml.Node, p Patch) error {
	switch p.Op {
	case patchOpAdd, patchOpReplace, patchOpRemove:
	default:
		return fmt.Errorf("patch %q has unknown op %q (want add, replace, or remove)", p.Path, p.Op)
	}
	tokens, err := parsePointer(p.Path)
	if err != nil {
		return err
	}
	if len(tokens) == 0 {
		return applyDocumentOp(doc, p)
	}
	root, err := documentRoot(doc, p.Path)
	if err != nil {
		return err
	}
	parent, key, err := resolvePointerParent(root, tokens, p.Path)
	if err != nil {
		return err
	}
	switch parent.Kind {
	case yaml.MappingNode:
		return applyMappingOp(parent, key, p)
	case yaml.SequenceNode:
		return applySequenceOp(parent, key, p)
	default:
		return fmt.Errorf("patch path %q: cannot address a %s node", p.Path, nodeKind(parent.Kind))
	}
}

// applyDocumentOp handles the empty JSON Pointer, which addresses the document
// itself. Only add and replace can supply a new root; removing the root would
// leave nothing to compile.
func applyDocumentOp(doc *yaml.Node, p Patch) error {
	if p.Op == patchOpRemove {
		return fmt.Errorf("patch path %q: refusing to remove the document root", p.Path)
	}
	value, err := valueNode(p.Value)
	if err != nil {
		return err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return fmt.Errorf("patch path %q: document root is not a single-content node", p.Path)
	}
	doc.Content[0] = value
	return nil
}

func applyMappingOp(parent *yaml.Node, key string, p Patch) error {
	index := mappingIndex(parent, key)
	switch p.Op {
	case patchOpAdd:
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		if index >= 0 {
			parent.Content[index+1] = value
			return nil
		}
		parent.Content = append(parent.Content, scalarNode(key), value)
		return nil
	case patchOpReplace:
		if index < 0 {
			return fmt.Errorf("patch path %q: key %q does not exist", p.Path, key)
		}
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		parent.Content[index+1] = value
		return nil
	default: // remove
		if index < 0 {
			return fmt.Errorf("patch path %q: key %q does not exist", p.Path, key)
		}
		parent.Content = append(parent.Content[:index], parent.Content[index+2:]...)
		return nil
	}
}

func applySequenceOp(parent *yaml.Node, key string, p Patch) error {
	if key == "-" {
		if p.Op != patchOpAdd {
			return fmt.Errorf("patch path %q: %q is only valid for add", p.Path, key)
		}
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		parent.Content = append(parent.Content, value)
		return nil
	}
	index, err := strconv.Atoi(key)
	if err != nil {
		return fmt.Errorf("patch path %q: %q is not a sequence index", p.Path, key)
	}
	if index < 0 || index >= len(parent.Content) {
		return fmt.Errorf("patch path %q: index %d is out of range [0,%d)", p.Path, index, len(parent.Content))
	}
	switch p.Op {
	case patchOpAdd:
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		parent.Content = append(parent.Content, nil)
		copy(parent.Content[index+1:], parent.Content[index:])
		parent.Content[index] = value
		return nil
	case patchOpReplace:
		value, err := valueNode(p.Value)
		if err != nil {
			return err
		}
		parent.Content[index] = value
		return nil
	default: // remove
		parent.Content = append(parent.Content[:index], parent.Content[index+1:]...)
		return nil
	}
}

// parsePointer splits an RFC 6901 JSON Pointer into its decoded tokens. The
// empty pointer addresses the whole document and yields no tokens.
func parsePointer(pointer string) ([]string, error) {
	if pointer == "" {
		return nil, nil
	}
	if !strings.HasPrefix(pointer, "/") {
		return nil, fmt.Errorf("patch path %q must start with %q", pointer, "/")
	}
	raw := strings.Split(pointer[1:], "/")
	tokens := make([]string, len(raw))
	for i, token := range raw {
		// Order matters: ~1 must be expanded before ~0 so that a literal "~1"
		// in the document is not decoded twice.
		tokens[i] = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
	}
	return tokens, nil
}

func documentRoot(doc *yaml.Node, pointer string) (*yaml.Node, error) {
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return nil, fmt.Errorf("patch path %q: document root is not a single-content node", pointer)
	}
	return doc.Content[0], nil
}

// resolvePointerParent walks all but the last token and returns the node that
// holds the target together with the final key.
func resolvePointerParent(root *yaml.Node, tokens []string, pointer string) (*yaml.Node, string, error) {
	node := root
	for i, token := range tokens {
		last := i == len(tokens)-1
		switch node.Kind {
		case yaml.MappingNode:
			if last {
				return node, token, nil
			}
			index := mappingIndex(node, token)
			if index < 0 {
				return nil, "", fmt.Errorf("patch path %q: key %q does not exist", pointer, token)
			}
			node = node.Content[index+1]
		case yaml.SequenceNode:
			if last {
				return node, token, nil
			}
			index, err := sequenceIndex(node, token, pointer, len(tokens))
			if err != nil {
				return nil, "", err
			}
			node = node.Content[index]
		default:
			return nil, "", fmt.Errorf("patch path %q: cannot descend into a %s node at %q",
				pointer, nodeKind(node.Kind), token)
		}
	}
	return nil, "", fmt.Errorf("patch path %q resolves to no target", pointer)
}

func sequenceIndex(node *yaml.Node, token, pointer string, tokenCount int) (int, error) {
	if token == "-" {
		// "-" appends, so it can only be the final token.
		return 0, fmt.Errorf("patch path %q: %q is only valid as the last token", pointer, token)
	}
	index, err := strconv.Atoi(token)
	if err != nil {
		return 0, fmt.Errorf("patch path %q: %q is not a sequence index", pointer, token)
	}
	if index < 0 || index >= len(node.Content) {
		return 0, fmt.Errorf("patch path %q: index %d is out of range [0,%d) of %d tokens",
			pointer, index, len(node.Content), tokenCount)
	}
	return index, nil
}

func mappingIndex(node *yaml.Node, key string) int {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return i
		}
	}
	return -1
}

// valueNode converts a manifest-supplied value into a YAML node. Round-tripping
// through the encoder keeps one representation for values that arrive from a
// manifest and values that arrive from Go code.
func valueNode(value any) (*yaml.Node, error) {
	if node, ok := value.(*yaml.Node); ok {
		return node, nil
	}
	if value == nil {
		return scalarNode(""), nil
	}
	body, err := yaml.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode patch value: %w", err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("decode patch value: %w", err)
	}
	return documentRoot(&doc, "<value>")
}

func scalarNode(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func nodeKind(kind yaml.Kind) string {
	switch kind {
	case yaml.DocumentNode:
		return "document"
	case yaml.MappingNode:
		return "mapping"
	case yaml.SequenceNode:
		return "sequence"
	case yaml.ScalarNode:
		return "scalar"
	case yaml.AliasNode:
		return "alias"
	default:
		return "unknown"
	}
}

// copyTree copies a directory tree, creating the destination. Used to isolate a
// base sample before patching it, so the checked-in fixture is never mutated.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
