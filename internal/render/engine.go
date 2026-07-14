package render

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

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

// ParseOverlays loads all *.jet files from overlaysDir into a Jet set.
// globals are registered as Jet globals (helpers such as quoteList).
// HTML escaping is disabled — overlays generate source code, not HTML pages.
func ParseOverlays(overlaysDir string, globals map[string]any) (*jet.Set, error) {
	pattern := filepath.Join(overlaysDir, "*.jet")
	matches, err := filepath.Glob(pattern)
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
		name := filepath.Base(path)
		if _, err := set.GetTemplate(name); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
	}
	return set, nil
}

// ExecuteTemplate renders named Jet template to outPath.
func ExecuteTemplate(set *jet.Set, name, outPath string, data any) error {
	tmpl, err := set.GetTemplate(name)
	if err != nil {
		return fmt.Errorf("get %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, nil, data); err != nil {
		return fmt.Errorf("execute %s: %w", name, err)
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(outPath, buf.Bytes(), 0o644)
}

// TargetPaths returns skeleton and overlays dirs for a target under templatesRoot.
func TargetPaths(templatesRoot, target string) (skeleton, overlays string) {
	base := filepath.Join(templatesRoot, target)
	return filepath.Join(base, "skeleton"), filepath.Join(base, "overlays")
}
