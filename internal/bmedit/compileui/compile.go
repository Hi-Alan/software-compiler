package compileui

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Alan/SoftwareCompiler/internal/compile"
)

// buildTimeout caps one npm ci + typecheck + build sequence. A cold cache on a
// slow link is the only realistic way to approach it.
const buildTimeout = 10 * time.Minute

// Compile builds the Web UI from its own BIR/PS through the normal v2 compile
// pipeline and then produces the Vite bundle that cmd/bm-editor embeds.
//
// The source tree is never used as a build directory: compile.Run writes to a
// temporary output, npm runs there, and only the final dist directory is
// published atomically. A missing npm toolchain or a failed target/generated
// declaration is an error; there is no legacy UI fallback.
func Compile(outDir, sourceDir string) error {
	if strings.TrimSpace(outDir) == "" {
		return fmt.Errorf("empty output directory")
	}
	repo := repoRoot()
	if strings.TrimSpace(sourceDir) == "" {
		sourceDir = filepath.Join(repo, "examples", "bm-editor-ui")
	} else if !filepath.IsAbs(sourceDir) {
		sourceDir = filepath.Join(repo, sourceDir)
	}
	templates := filepath.Join(repo, "templates")
	stage, err := os.MkdirTemp("", "bm-editor-ui-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	targetOut := filepath.Join(stage, "target")
	if _, err := compile.Run(compile.Options{
		InputDir:       sourceDir,
		OutputDir:      targetOut,
		TemplatesDir:   templates,
		BackendTarget:  "gin",
		FrontendTarget: "vue-bm-editor",
		Pipeline:       compile.PipelineV2,
	}); err != nil {
		return fmt.Errorf("compile webui BIR/PS: %w", err)
	}
	frontend := filepath.Join(targetOut, "frontend")
	if _, err := os.Stat(filepath.Join(frontend, "package.json")); err != nil {
		return fmt.Errorf("generated frontend skeleton missing: %w", err)
	}
	generated := filepath.Join(frontend, "src", "generated", "editor-manifest.json")
	if _, err := os.Stat(generated); err != nil {
		return fmt.Errorf("generated editor manifest missing: %w", err)
	}
	if err := BuildFrontend(frontend, filepath.Join(stage, "npm-cache")); err != nil {
		return err
	}
	dist := filepath.Join(frontend, "dist")
	if _, err := os.Stat(filepath.Join(dist, "index.html")); err != nil {
		return fmt.Errorf("vite produced no index.html: %w", err)
	}
	return publish(dist, outDir)
}

// BuildFrontend turns a generated frontend skeleton into a runnable bundle at
// <dir>/dist. It is shared by the embed builder and the compile preview so both
// produce byte-identical output from the same generated sources.
//
// The generated index.html points at /src/main.ts and only works behind a Vite
// dev server; without this step a preview is guaranteed to render a blank page.
func BuildFrontend(dir, cacheDir string) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("empty frontend directory")
	}
	if _, err := os.Stat(filepath.Join(dir, "package.json")); err != nil {
		return fmt.Errorf("generated frontend skeleton missing: %w", err)
	}
	npm, err := exec.LookPath("npm")
	if err != nil {
		return fmt.Errorf("npm is required to build the web UI (no legacy fallback): %w", err)
	}
	if strings.TrimSpace(cacheDir) == "" {
		cacheDir = filepath.Join(os.TempDir(), "bm-editor-npm-cache")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return fmt.Errorf("npm cache directory: %w", err)
	}
	env := append(os.Environ(), "NPM_CONFIG_CACHE="+cacheDir, "npm_config_cache="+cacheDir,
		"NPM_CONFIG_FUND=false", "NPM_CONFIG_AUDIT=false")
	for _, step := range []struct {
		args []string
		what string
	}{
		{[]string{"ci", "--ignore-scripts", "--no-audit", "--no-fund"}, "npm ci"},
		{[]string{"run", "typecheck"}, "vue typecheck"},
		{[]string{"run", "build"}, "vite build"},
	} {
		if err := run(npm, dir, env, step.args...); err != nil {
			return fmt.Errorf("%s: %w", step.what, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "dist", "index.html")); err != nil {
		return fmt.Errorf("vite produced no index.html: %w", err)
	}
	return nil
}

func run(cmd, dir string, env []string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), buildTimeout)
	defer cancel()
	c := exec.CommandContext(ctx, cmd, args...)
	c.Dir = dir
	c.Env = env
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("timed out after %s", buildTimeout)
		}
		return err
	}
	return nil
}

func publish(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	parent := filepath.Dir(dst)
	stage, err := os.MkdirTemp(parent, ".bm-editor-dist-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := copyTree(src, stage); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(stage, "index.html")); err != nil {
		return err
	}
	backup := dst + ".previous"
	_ = os.RemoveAll(backup)
	if _, err := os.Stat(dst); err == nil {
		if err := os.Rename(dst, backup); err != nil {
			return err
		}
	}
	if err := os.Rename(stage, dst); err != nil {
		_ = os.Rename(backup, dst)
		return err
	}
	_ = os.RemoveAll(backup)
	return nil
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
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
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func repoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}
