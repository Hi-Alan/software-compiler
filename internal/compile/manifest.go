package compile

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// outputManifestName is the write log published alongside the artifacts.
//
// The name is dot-prefixed so it does not collide with a target's own output,
// and so tooling that walks the tree for source files skips it by default.
const outputManifestName = ".scc-manifest.json"

// outputManifestVersion is bumped when the record shape changes in a way that
// breaks an existing reader.
const outputManifestVersion = 1

// OutputMode records who owns a published file.
//
// The distinction is the point of the log: a file the compiler owns may be
// rewritten on every build, and one the developer owns must survive every build.
// Without a record of which is which, "the compiler did not touch my file" is a
// claim nobody can check.
type OutputMode string

const (
	// ModeGenerated files are owned by the compiler and rewritten every build.
	ModeGenerated OutputMode = "generated"
	// ModeWrittenOnce files were seeded by the compiler because they did not
	// exist, and now belong to the developer.
	ModeWrittenOnce OutputMode = "written_once"
	// ModePreserved files already existed in the previous output and were
	// carried over untouched, because a previous build seeded them.
	ModePreserved OutputMode = "preserved"
)

// OutputRecord is one published file.
//
// Paths are relative to the output root and there is no timestamp: the
// determinism gate compiles one input twice into two different directories and
// compares the trees byte for byte, so an absolute root or an mtime here would
// fail every build.
type OutputRecord struct {
	Path   string     `json:"path"`
	Mode   OutputMode `json:"mode"`
	Bytes  int        `json:"bytes"`
	SHA256 string     `json:"sha256"`
	Once   bool       `json:"once,omitempty"`
}

// OutputManifest is the machine-readable write log, published with the artifacts
// so a build can assert what it owns.
type OutputManifest struct {
	Version int            `json:"version"`
	Records []OutputRecord `json:"records"`
}

// Record returns the record for a published path. It is a value method so a
// manifest read from a map or a function result can be queried directly.
func (m OutputManifest) Record(path string) (OutputRecord, bool) {
	for _, record := range m.Records {
		if record.Path == path {
			return record, true
		}
	}
	return OutputRecord{}, false
}

// buildOutputManifest records every file in the staging tree.
//
// It walks the finished tree rather than accumulating records at each write
// site. The output has several producers that share no write path — the IR dumps
// in this package, the skeleton copy, the overlay templates, and later the i18n,
// analytics and skill outputs — and a manifest fed by opt-in registration is
// only as complete as the last producer that forgot to register. Walking the
// tree makes an unregistered output impossible to miss, which is what lets the
// contract "anything not in the manifest is cleared at publish" be trusted.
//
// oncePaths are the developer-owned paths for this build; preserved are the
// subset carried over from the previous output. A once path that was preserved
// keeps the developer's bytes; one that appears for the first time was just
// seeded by this build.
func buildOutputManifest(stagingDir string, oncePaths, preserved map[string]bool) (*OutputManifest, error) {
	manifest := &OutputManifest{Version: outputManifestVersion}
	err := filepath.WalkDir(stagingDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || entry.Name() == outputManifestName {
			return nil
		}
		relative, err := filepath.Rel(stagingDir, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)

		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(body)
		record := OutputRecord{
			Path:   relative,
			Mode:   ModeGenerated,
			Bytes:  len(body),
			SHA256: hex.EncodeToString(sum[:]),
		}
		if oncePaths[relative] {
			record.Once = true
			if preserved[relative] {
				record.Mode = ModePreserved
			} else {
				record.Mode = ModeWrittenOnce
			}
		}
		manifest.Records = append(manifest.Records, record)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(manifest.Records, func(i, j int) bool {
		return manifest.Records[i].Path < manifest.Records[j].Path
	})
	return manifest, nil
}

// writeOutputManifest publishes the write log into the staging tree.
func writeOutputManifest(stagingDir string, manifest *OutputManifest) error {
	body, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	return os.WriteFile(filepath.Join(stagingDir, outputManifestName), body, 0o644)
}

// readOutputManifest loads a previously published write log.
//
// A missing log is not an error: the first build of a fresh output directory has
// none, and an output predating this mechanism has none either. A log that
// exists but does not parse is an error — silently treating it as absent would
// turn "the log is corrupt" into "your developer-owned files were deleted".
func readOutputManifest(outputDir string) (*OutputManifest, error) {
	body, err := os.ReadFile(filepath.Join(outputDir, outputManifestName))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var manifest OutputManifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		return nil, fmt.Errorf("parse %s: %w", outputManifestName, err)
	}
	return &manifest, nil
}

// oncePathsFromManifest returns the developer-owned paths recorded by a previous
// build.
func oncePathsFromManifest(manifest *OutputManifest) map[string]bool {
	paths := map[string]bool{}
	if manifest == nil {
		return paths
	}
	for _, record := range manifest.Records {
		if record.Once {
			paths[record.Path] = true
		}
	}
	return paths
}

// preserveOnceFiles carries developer-owned files from the previous output into
// staging, and returns the paths it carried over.
//
// It runs before the manifest is built, because a seeded file that was
// overwritten here would be indistinguishable from one the compiler had just
// rendered: on disk the two are the same bytes, and only the decision differs.
// The developer's copy has to win.
//
// The previous manifest is the source of truth for which paths are once. A path
// the current build no longer produces is still carried over: dropping it would
// delete a developer's file because a template was renamed, which is exactly the
// failure this mechanism exists to prevent.
func preserveOnceFiles(stagingDir, outputDir string, oncePaths map[string]bool) (map[string]bool, error) {
	preserved := map[string]bool{}
	if len(oncePaths) == 0 {
		return preserved, nil
	}
	if _, err := os.Stat(outputDir); err != nil {
		if os.IsNotExist(err) {
			return preserved, nil
		}
		return nil, err
	}
	// Sort for a deterministic error order if two reads fail at once.
	paths := make([]string, 0, len(oncePaths))
	for relative := range oncePaths {
		paths = append(paths, relative)
	}
	sort.Strings(paths)

	for _, relative := range paths {
		body, err := os.ReadFile(filepath.Join(outputDir, filepath.FromSlash(relative)))
		if os.IsNotExist(err) {
			// First build of this file: the rendered seed stands.
			continue
		}
		if err != nil {
			return nil, err
		}
		target := filepath.Join(stagingDir, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, body, 0o644); err != nil {
			return nil, err
		}
		preserved[relative] = true
	}
	return preserved, nil
}

// describeMissingOnceOutputs reports declared developer-owned paths that this
// build did not produce.
//
// It is the check that keeps a declaration honest. A `once` entry whose path no
// template emits is a promise the compiler is not keeping: the file will simply
// not appear, and a developer waiting for a service stub has no way to tell that
// apart from a build that failed. This is the state every declaration is in
// between being added and the feature that emits it landing, so it is reported
// rather than treated as an error.
//
// It deliberately does not report the reverse — a path that was developer-owned
// and is now compiler-owned. That cannot happen: once a path is recorded as once
// it stays once, so the compiler can never silently take a file back.
func describeMissingOnceOutputs(manifest *OutputManifest, oncePaths map[string]bool) string {
	if manifest == nil || len(oncePaths) == 0 {
		return ""
	}
	var missing []string
	for relative := range oncePaths {
		if _, produced := manifest.Record(relative); !produced {
			missing = append(missing, relative)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	sort.Strings(missing)
	return fmt.Sprintf("declared once but not produced by any template: %s", strings.Join(missing, ", "))
}
