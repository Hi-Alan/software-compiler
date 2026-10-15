package v2

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Discover scans templatesRoot for target directories and indexes them by
// their manifest name.
//
// A target directory is any top-level directory under the templates root;
// the v1 pipeline that once shared this root and needed a version suffix to
// keep the two discoveries separate is gone (task S3d), so no marker is
// required. The target ID is the manifest's name, never the directory name,
// so a target directory can be renamed without changing what callers ask for.
func Discover(templatesRoot string) (map[string]*Target, error) {
	entries, err := os.ReadDir(templatesRoot)
	if err != nil {
		return nil, fmt.Errorf("read templates root %s: %w", templatesRoot, err)
	}
	out := map[string]*Target{}
	for _, d := range entries {
		if !d.IsDir() {
			continue
		}
		t, err := LoadTarget(filepath.Join(templatesRoot, d.Name()))
		if err != nil {
			return nil, err
		}
		if prev, dup := out[t.Name]; dup {
			return nil, fmt.Errorf("duplicate v2 target name %q (%s and %s); target IDs come from the manifest and must be unique",
				t.Name, prev.Dir(), t.Dir())
		}
		out[t.Name] = t
	}
	return out, nil
}

// DiscoverBackends is Discover filtered to backend targets.
func DiscoverBackends(templatesRoot string) (map[string]*Target, error) {
	all, err := Discover(templatesRoot)
	if err != nil {
		return nil, err
	}
	return filterKind(all, KindBackend), nil
}

// DiscoverFrontends is Discover filtered to frontend targets.
func DiscoverFrontends(templatesRoot string) (map[string]*Target, error) {
	all, err := Discover(templatesRoot)
	if err != nil {
		return nil, err
	}
	return filterKind(all, KindFrontend), nil
}

func filterKind(all map[string]*Target, kind string) map[string]*Target {
	out := map[string]*Target{}
	for name, t := range all {
		if t.Kind == kind {
			out[name] = t
		}
	}
	return out
}

// Names lists the discovered target names, sorted (for error messages).
func Names(targets map[string]*Target) []string {
	out := make([]string, 0, len(targets))
	for name := range targets {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
