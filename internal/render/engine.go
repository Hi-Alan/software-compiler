package render

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/CloudyKit/jet/v6"
)

// CopyDir copies src directory tree into dst.
func CopyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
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
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

// ParseOverlays loads all *.jet files under overlaysDir (recursively) into a Jet set.
// registry.yaml and other non-.jet files are ignored.
// Template names are slash-separated paths relative to overlaysDir (e.g. methods/list.php.jet).
// globals are registered as Jet globals (helpers such as quoteList).
// HTML escaping is disabled — overlays generate source code, not HTML pages.
func ParseOverlays(overlaysDir string, globals map[string]any) (*jet.Set, error) {
	var matches []string
	err := filepath.WalkDir(overlaysDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".jet" {
			return nil
		}
		matches = append(matches, path)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no templates in %s", overlaysDir)
	}

	set := jet.NewSet(
		jet.NewOSFileSystemLoader(overlaysDir),
		jet.WithSafeWriter(nil),
		jet.DevelopmentMode(true),
	)
	for name, val := range globals {
		set.AddGlobal(name, val)
	}

	for _, path := range matches {
		rel, err := filepath.Rel(overlaysDir, path)
		if err != nil {
			return nil, err
		}
		name := filepath.ToSlash(rel)
		if _, err := set.GetTemplate(name); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
	}
	return set, nil
}

// ExecuteTemplate renders named Jet template to outPath.
func ExecuteTemplate(set *jet.Set, name, outPath string, data any) error {
	body, err := ExecuteToString(set, name, data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(outPath, []byte(body), 0o644)
}

// ExecuteToString renders a named Jet template to a string.
func ExecuteToString(set *jet.Set, name string, data any) (string, error) {
	tmpl, err := set.GetTemplate(name)
	if err != nil {
		return "", fmt.Errorf("get %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, nil, data); err != nil {
		return "", fmt.Errorf("execute %s: %w", name, err)
	}
	return buf.String(), nil
}

// ComposeFragments resolves each key under kind, preflights, then renders and concatenates fragments.
// dataForKey supplies the Jet context for each registry key (may return the same shared data).
func ComposeFragments(
	set *jet.Set,
	reg *OverlayRegistry,
	kind string,
	keys []string,
	dataForKey func(key string) any,
) (string, error) {
	return ComposeFragmentsWithSep(set, reg, kind, keys, "", dataForKey)
}

// ComposeFragmentsWithSep is ComposeFragments with a separator between non-empty fragments.
func ComposeFragmentsWithSep(
	set *jet.Set,
	reg *OverlayRegistry,
	kind string,
	keys []string,
	sep string,
	dataForKey func(key string) any,
) (string, error) {
	if err := reg.Preflight(kind, keys); err != nil {
		return "", err
	}
	var parts []string
	for _, key := range keys {
		if key == "" {
			continue
		}
		tmpl, err := reg.Resolve(kind, key)
		if err != nil {
			return "", err
		}
		frag, err := ExecuteToString(set, tmpl, dataForKey(key))
		if err != nil {
			return "", fmt.Errorf("scc overlay: %s.%s: %w", kind, key, err)
		}
		if frag == "" {
			continue
		}
		parts = append(parts, frag)
	}
	return strings.Join(parts, sep), nil
}

// TargetPaths returns skeleton and overlays dirs for a target under templatesRoot.
func TargetPaths(templatesRoot, target string) (skeleton, overlays string) {
	base := filepath.Join(templatesRoot, target)
	return filepath.Join(base, "skeleton"), filepath.Join(base, "overlays")
}
