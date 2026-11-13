package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Alan/SoftwareCompiler/internal/bmedit/compileui"
)

// previewBuilds serialises bundle production per build directory. Two compile
// clicks on the same project must not run npm twice in the same tree.
var previewBuilds sync.Map

// buildPreview produces the runnable bundle for one compiled project. The
// generated index.html points at /src/main.ts and only works behind a Vite dev
// server, so without this step "open preview" opens a blank page.
func (s *server) buildPreview(frontendDir string) error {
	build := s.previewBuild
	if build == nil {
		build = buildPreviewBundle
	}
	lock, _ := previewBuilds.LoadOrStore(frontendDir, &sync.Mutex{})
	mu, ok := lock.(*sync.Mutex)
	if !ok {
		return build(frontendDir)
	}
	mu.Lock()
	defer mu.Unlock()
	return build(frontendDir)
}

func buildPreviewBundle(frontendDir string) error {
	return compileui.BuildFrontend(frontendDir, filepath.Join(os.TempDir(), "bm-editor-npm-cache"))
}

// previewBundleReady reports whether a build directory holds a servable bundle.
func previewBundleReady(buildDir string) bool {
	info, err := os.Stat(filepath.Join(buildDir, "frontend", "dist", "index.html"))
	return err == nil && !info.IsDir()
}

// writePreviewNotBuilt answers a preview request for a build with no bundle.
// It states the situation instead of serving the dev-shaped index.html, which
// references /src/main.ts and renders blank in a browser.
func writePreviewNotBuilt(w http.ResponseWriter, buildID, reason string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	var sb strings.Builder
	sb.WriteString("<!doctype html><html lang=zh-CN><meta charset=utf-8>")
	sb.WriteString("<title>预览尚未构建 · BM Editor</title>")
	sb.WriteString("<style>body{font:15px/1.6 system-ui,sans-serif;margin:0;padding:2.5rem;max-width:44rem;color:#182230}code{background:#f2f5fa;padding:.1rem .35rem;border-radius:4px}h1{font-size:1.25rem}</style>")
	sb.WriteString("<h1>预览尚未构建</h1>")
	fmt.Fprintf(&sb, "<p>构建 <code>%s</code> 的产物源码已生成，但前端 bundle 还不存在，所以没有可打开的页面。</p>", htmlEscape(buildID))
	if reason != "" {
		fmt.Fprintf(&sb, "<p>最近一次构建失败：<code>%s</code></p>", htmlEscape(reason))
	}
	sb.WriteString("<p>打开预览时会自动运行 <code>npm ci</code> 与 <code>vite build</code>；本次没有成功。修好上面的原因后刷新本页即可重试。</p>")
	sb.WriteString("</html>")
	_, _ = io.WriteString(w, sb.String())
}

// htmlEscape keeps request-derived text out of the markup as markup.
func htmlEscape(text string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\u0022", "&quot;", "\u0027", "&#39;")
	return replacer.Replace(text)
}
