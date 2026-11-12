package pathguard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ValidateModelDir ensures dir is under one of the allowed roots (repo-relative or absolute).
func ValidateModelDir(dir string, allowedRoots []string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", fmt.Errorf("empty dir")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("dir not found: %w", err)
	}
	if _, err := os.Stat(abs); err != nil {
		return "", err
	}
	if len(allowedRoots) == 0 {
		return abs, nil
	}
	for _, root := range allowedRoots {
		root = strings.TrimSpace(root)
		if root == "" {
			continue
		}
		rootAbs, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		rootAbs, _ = filepath.EvalSymlinks(rootAbs)
		if rootAbs == abs || strings.HasPrefix(abs, rootAbs+string(filepath.Separator)) {
			return abs, nil
		}
	}
	return "", fmt.Errorf("dir %q outside allowed roots", dir)
}
