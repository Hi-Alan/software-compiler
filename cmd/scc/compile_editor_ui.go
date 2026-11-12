package main

import (
	"path/filepath"

	"github.com/Alan/SoftwareCompiler/internal/bmedit/compileui"
)

func compileEditorUI(out, source string) error {
	if out == "" {
		out = filepath.Join("cmd", "bm-editor", "editor", "dist")
	}
	if source == "" {
		source = filepath.Join("examples", "bm-editor-ui")
	}
	return compileui.Compile(out, source)
}
