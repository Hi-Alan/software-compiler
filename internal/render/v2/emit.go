package v2

import (
	"os"
	"path/filepath"
)

// Writer is the output sink of a v2 render pass. It is the S2b writer
// contract: plain writes are compiler-owned and rewritten every build; once
// writes seed a file only when it does not already exist, so a developer's
// bytes survive every subsequent build.
//
// The caller (compile's v2 pipeline) pairs the writer with the preserve /
// manifest / publish staging steps: the files it accepts are recorded in
// .scc-manifest.json with their ownership mode, and anything outside the
// manifest is cleared at publish.
type Writer struct {
	root string
	// Seeded / Preserved record the once-write outcomes, in write order.
	Seeded    []string
	Preserved []string
}

// NewWriter returns a writer rooted at an output directory (typically the
// staging directory of the compile pipeline).
func NewWriter(root string) *Writer {
	return &Writer{root: root}
}

// Write rel (slash-separated, relative to the output root) with data.
func (w *Writer) Write(rel string, data []byte) error {
	full := filepath.Join(w.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o644)
}

// WriteOnce writes rel only when no file is already there, reporting whether
// it seeded a new file. A file that exists is left untouched and recorded as
// preserved: it belongs to the developer now.
func (w *Writer) WriteOnce(rel string, data []byte) (bool, error) {
	full := filepath.Join(w.root, filepath.FromSlash(rel))
	if _, err := os.Stat(full); err == nil {
		w.Preserved = append(w.Preserved, rel)
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, err
	}
	if err := w.Write(rel, data); err != nil {
		return false, err
	}
	w.Seeded = append(w.Seeded, rel)
	return true, nil
}
