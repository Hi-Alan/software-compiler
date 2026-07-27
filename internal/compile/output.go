package compile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func validateOutputDir(outputDir, inputDir, templatesDir string) (string, error) {
	if outputDir == "" {
		return "", fmt.Errorf("unsafe output directory: path is empty")
	}

	output, err := filepath.Abs(outputDir)
	if err != nil {
		return "", fmt.Errorf("resolve output directory: %w", err)
	}
	output = filepath.Clean(output)
	if output == filepath.VolumeName(output)+string(filepath.Separator) {
		return "", fmt.Errorf("unsafe output directory %q: filesystem root is not allowed", outputDir)
	}
	if info, err := os.Lstat(output); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("unsafe output directory %q: symbolic links are not allowed", outputDir)
	} else if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("inspect output directory: %w", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	cwd, err = filepath.Abs(cwd)
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	if sameOrAncestor(output, cwd) {
		return "", fmt.Errorf("unsafe output directory %q: it contains the working directory", outputDir)
	}

	for name, protected := range map[string]string{
		"input":     inputDir,
		"templates": templatesDir,
	} {
		if protected == "" {
			continue
		}
		protectedAbs, err := filepath.Abs(protected)
		if err != nil {
			return "", fmt.Errorf("resolve %s directory: %w", name, err)
		}
		if pathsOverlap(output, protectedAbs) {
			return "", fmt.Errorf("unsafe output directory %q: it overlaps the %s directory", outputDir, name)
		}
	}
	return output, nil
}

func pathsOverlap(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	return sameOrAncestor(a, b) || sameOrAncestor(b, a)
}

func sameOrAncestor(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !filepath.IsAbs(rel) &&
		!strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func newStagingDir(outputDir string) (string, error) {
	parent := filepath.Dir(outputDir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", fmt.Errorf("create output parent: %w", err)
	}
	staging, err := os.MkdirTemp(parent, "."+filepath.Base(outputDir)+".staging-")
	if err != nil {
		return "", fmt.Errorf("create output staging directory: %w", err)
	}
	return staging, nil
}

func publishStagingDir(stagingDir, outputDir string) error {
	if stagingDir == "" {
		return fmt.Errorf("publish output: staging directory is empty")
	}

	_, statErr := os.Lstat(outputDir)
	if os.IsNotExist(statErr) {
		if err := os.Rename(stagingDir, outputDir); err != nil {
			return fmt.Errorf("publish output: %w", err)
		}
		return nil
	}
	if statErr != nil {
		return fmt.Errorf("inspect previous output: %w", statErr)
	}

	backup, err := os.MkdirTemp(filepath.Dir(outputDir), "."+filepath.Base(outputDir)+".backup-")
	if err != nil {
		return fmt.Errorf("create output backup path: %w", err)
	}
	if err := os.Remove(backup); err != nil {
		return fmt.Errorf("prepare output backup path: %w", err)
	}
	if err := os.Rename(outputDir, backup); err != nil {
		return fmt.Errorf("backup previous output: %w", err)
	}
	if err := os.Rename(stagingDir, outputDir); err != nil {
		rollbackErr := os.Rename(backup, outputDir)
		if rollbackErr != nil {
			return fmt.Errorf("publish output: %v (rollback also failed: %v)", err, rollbackErr)
		}
		return fmt.Errorf("publish output: %w", err)
	}
	if err := os.RemoveAll(backup); err != nil {
		return fmt.Errorf("remove previous output backup: %w", err)
	}
	return nil
}
