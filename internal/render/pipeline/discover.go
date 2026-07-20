package pipeline

import (
	"fmt"
	"os"
	"path/filepath"
)

// DiscoverTargets scans templatesRoot/*/target.yaml and registers renderers.
func DiscoverTargets(templatesRoot string) error {
	entries, err := discoverManifests(templatesRoot)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("no target manifests found under %s", templatesRoot)
	}
	for _, m := range entries {
		RegisterManifest(m, templatesRoot)
	}
	return nil
}

func discoverManifests(templatesRoot string) ([]*Manifest, error) {
	dirs, err := os.ReadDir(templatesRoot)
	if err != nil {
		return nil, fmt.Errorf("read templates root %s: %w", templatesRoot, err)
	}
	var out []*Manifest
	for _, d := range dirs {
		if !d.IsDir() || d.Name() == "_shared" {
			continue
		}
		dir := filepath.Join(templatesRoot, d.Name())
		path := filepath.Join(dir, "target.yaml")
		if _, err := os.Stat(path); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		m, err := LoadManifest(dir)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}
