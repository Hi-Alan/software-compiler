package main

import (
	"path/filepath"
	"strings"
)

func safeRelativePath(rel string) bool {
	if rel == "" || filepath.IsAbs(rel) {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == ".." || part == "" && rel != "" {
			return false
		}
	}
	return true
}

func withinRoot(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
