package v2

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Discover scans templatesRoot for v2 target directories and indexes them by
// their manifest name.
//
// A v2 target directory is a top-level directory whose name ends in ".v2".
// The suffix is what keeps the two discoveries separate: the v1 discovery
// (internal/render/pipeline) scans the same root and would try to parse a v2
// manifest as a v1 one, so a v2 directory is only visible to this loader and
// a v1 directory only to the v1 loader — the same name can exist on both
// sides without either overwriting the other (task S3b: v1/v2 分开发现与注册).
// The target ID is the manifest's name, never the directory name, so the
// ".v2" suffix stays a layout fact and never leaks into an ID.
func Discover(templatesRoot string) (map[string]*Target, error) {
	entries, err := os.ReadDir(templatesRoot)
	if err != nil {
		return nil, fmt.Errorf("read templates root %s: %w", templatesRoot, err)
	}
	out := map[string]*Target{}
	for _, d := range entries {
		if !d.IsDir() || !strings.HasSuffix(d.Name(), ".v2") {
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
