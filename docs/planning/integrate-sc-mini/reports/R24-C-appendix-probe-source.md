# R24-C 附录 —— 探针源码固化（lead 补录，2026-10-13）

> **为什么有这个附录**：R24-C 的报告（`R24-C-q4-f1-probe.md`）**未内嵌探针源码**，
> 源码只存在于 `/tmp/r24c-q4probe` 隔离副本。
> 而 **Q4 的成本数字（94→188 组件、0 重复 import、路由 32/32 不变）全部由该探针产生**，
> 且 Q4 是 **owner 未裁**的决策项 ⇒ 一旦 `/tmp` 被回收，这些数字将**不可复现**。
> ⇒ 故由 lead 把「变体 B 的 5 文件改动」与「合成语料测试源码」原样固化在此，
> 使该批证据**不依赖容器留存**。

## 1. 变体 B 的完整 diff（隔离副本 `/tmp/r24c-q4probe` @ `b32821d`）

`git -C /tmp/r24c-q4probe diff`（**探针产品，不进仓库**）：

```diff
diff --git a/internal/render/v2/context_frontend.go b/internal/render/v2/context_frontend.go
index 51a4748..380c96d 100644
--- a/internal/render/v2/context_frontend.go
+++ b/internal/render/v2/context_frontend.go
@@ -44,17 +44,30 @@ type MenuView struct {
 // FrontRouteView is one resource route set (list + whichever form pages the
 // entity actually has) for the routes overlay.
 //
-// HasCreate / HasEdit are read off the entity's own pages in fe.Pages — the
-// same carrier the pages are rendered from — so the overlay never emits a
+// Forms carries one entry per form page the entity actually has in fe.Pages —
+// the same carrier the pages are rendered from — so the overlay never emits a
 // route (or a component import) for a page the IR does not lower. They are
 // never re-derived from the action subset or the BIR: the page set is the
 // single statement of which pages exist (RFC-0020 §5 — the crud page surface
 // converges with the verb subset).
+//
+// HasCreate / HasEdit are retained as the create/edit projection (R23-A); the
+// per-page Forms list is the R24-C probe's page-identity carrier.
 type FrontRouteView struct {
 	Entity    string
 	Path      string
 	HasCreate bool
 	HasEdit   bool
+	// Forms is one entry per form page of this entity, in IR page order.
+	Forms []FrontFormRoute
+}
+
+// FrontFormRoute is one form page's route: the page's own path (the IR's page
+// path, e.g. /customers/:id/addressEdit) and the component identifier the
+// import binds, which is also the .vue file's basename.
+type FrontFormRoute struct {
+	Path      string
+	Component string
 }
 
 // FrontendAPIContext is the context for api-scoped overlays: one API client
@@ -138,6 +151,35 @@ func tsPath(path string) string {
 	return strings.ReplaceAll(path, ":id", "${id}")
 }
 
+// pageSlug turns a page path into a flat, filesystem-safe token so a form
+// slot can name one component per page (R24-C probe). Every run of
+// non-alphanumeric characters collapses to a single '_'.
+func pageSlug(path string) string {
+	var b strings.Builder
+	prevUnderscore := false
+	for _, r := range path {
+		switch {
+		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
+			b.WriteRune(r)
+			prevUnderscore = false
+		default:
+			if !prevUnderscore {
+				b.WriteByte('_')
+				prevUnderscore = true
+			}
+		}
+	}
+	return strings.Trim(b.String(), "_")
+}
+
+// formComponentName is the single source of one form page's component
+// identifier: it is both the TS import binding and the .vue file's basename,
+// so the routes overlay's import and the form slot's file agree by
+// construction (R24-C probe).
+func formComponentName(entity, path string) string {
+	return entity + "Form_" + pageSlug(path)
+}
+
 // FrontendPageContext is the context for page-scoped overlays: one rendered
 // page. The v2 frontend IR has a create and an edit form page per entity with
 // identical field sets; the form context is built once per entity from the
@@ -152,6 +194,14 @@ type FrontendPageContext struct {
 	Path   string
 	API    string
 
+	// Slug is the page-identity discriminator (R24-C probe): a filesystem-
+	// safe token derived from the page's Path so the form slot can name one
+	// component per page instead of one per entity. Set on form pages only.
+	Slug string
+	// Component is the form component's identifier and .vue basename
+	// (R24-C probe). Set on form pages only.
+	Component string
+
 	// List facts.
 	Search    string
 	HasSearch bool
@@ -335,6 +385,7 @@ func buildFrontendAppContext(r *Renderer, fe *tir2.Frontend) (*FrontendAppContex
 			if q.Kind != "form" || q.Entity != p.Entity {
 				continue
 			}
+			rv.Forms = append(rv.Forms, FrontFormRoute{Path: q.Path, Component: formComponentName(q.Entity, q.Path)})
 			switch q.Mode {
 			case "create":
 				rv.HasCreate = true
@@ -431,16 +482,15 @@ func buildFrontendPageContexts(r *Renderer, fe *tir2.Frontend, be *tir2.Backend)
 			}
 			out = append(out, ctx)
 		case "form":
-			// One form component per entity, built from the create page (the
-			// v1 recipe); the edit page's field set is identical and its
-			// route is registered by the routes overlay.
-			if p.Path != "" && !strings.Contains(p.Path, "/create") {
-				continue
-			}
-			if formSeen[p.Entity] {
+			// R24-C probe: one form component per form PAGE (keyed by the
+			// page path — the only per-page discriminator), not per entity.
+			// The R23-A rule that only the create page builds the component
+			// is dropped: with page-identity naming a create-only entity's
+			// edit-only sibling now gets its own component instead of none.
+			if formSeen[p.Path] {
 				continue
 			}
-			formSeen[p.Entity] = true
+			formSeen[p.Path] = true
 			ctx, err := buildFormPageContext(r, p, entityFields[p.Entity], actions)
 			if err != nil {
 				return nil, fmt.Errorf("page %s: %w", p.Path, err)
@@ -618,6 +668,8 @@ func buildFormPageContext(r *Renderer, p *tir2.Page, fields map[string]*tir2.Fie
 		Label:   p.Label,
 		Path:    p.Path,
 		API:     p.API,
+		Slug:    pageSlug(p.Path),
+		Component: formComponentName(p.Entity, p.Path),
 	}
 
 	// Reveal fields are rendered inline by their owning reference widget, so
diff --git a/templates/vue-cap.v2/overlays/scc_routes.ts.jet b/templates/vue-cap.v2/overlays/scc_routes.ts.jet
index a5be822..10fcc85 100644
--- a/templates/vue-cap.v2/overlays/scc_routes.ts.jet
+++ b/templates/vue-cap.v2/overlays/scc_routes.ts.jet
@@ -1,8 +1,8 @@
 import type { RouteRecordRaw } from 'vue-router'
 {{- range .Routes }}
 import {{ .Entity }}List from '@/views/{{ .Entity }}List.vue'
-{{- if .HasCreate || .HasEdit }}
-import {{ .Entity }}Form from '@/views/{{ .Entity }}Form.vue'
+{{- range .Forms }}
+import {{ .Component }} from '@/views/{{ .Component }}.vue'
 {{- end }}
 {{- end }}
 
@@ -10,11 +10,8 @@ export const routes: RouteRecordRaw[] = [
   { path: '/', redirect: '{{ .LandingPath }}' },
 {{- range .Routes }}
   { path: '{{ .Path }}', component: {{ .Entity }}List },
-{{- if .HasCreate }}
-  { path: '{{ .Path }}/create', component: {{ .Entity }}Form },
-{{- end }}
-{{- if .HasEdit }}
-  { path: '{{ .Path }}/:id/edit', component: {{ .Entity }}Form },
+{{- range .Forms }}
+  { path: '{{ .Path }}', component: {{ .Component }} },
 {{- end }}
 {{- end }}
 ]
diff --git a/templates/vue-cap.v2/target.v2.yaml b/templates/vue-cap.v2/target.v2.yaml
index 5f6db33..5e2009e 100644
--- a/templates/vue-cap.v2/target.v2.yaml
+++ b/templates/vue-cap.v2/target.v2.yaml
@@ -78,7 +78,7 @@ paths:
   routes: "src/router/scc_routes.ts"
   menu: "src/config/scc_menu.ts"
   list: "src/views/{{ .Entity }}List.vue"
-  form: "src/views/{{ .Entity }}Form.vue"
+  form: "src/views/{{ .Component }}.vue"
 
 # --- T1 verification (T12a) ---------------------------------------------------
 #
diff --git a/templates/vue.v2/overlays/scc_routes.ts.jet b/templates/vue.v2/overlays/scc_routes.ts.jet
index a5be822..10fcc85 100644
--- a/templates/vue.v2/overlays/scc_routes.ts.jet
+++ b/templates/vue.v2/overlays/scc_routes.ts.jet
@@ -1,8 +1,8 @@
 import type { RouteRecordRaw } from 'vue-router'
 {{- range .Routes }}
 import {{ .Entity }}List from '@/views/{{ .Entity }}List.vue'
-{{- if .HasCreate || .HasEdit }}
-import {{ .Entity }}Form from '@/views/{{ .Entity }}Form.vue'
+{{- range .Forms }}
+import {{ .Component }} from '@/views/{{ .Component }}.vue'
 {{- end }}
 {{- end }}
 
@@ -10,11 +10,8 @@ export const routes: RouteRecordRaw[] = [
   { path: '/', redirect: '{{ .LandingPath }}' },
 {{- range .Routes }}
   { path: '{{ .Path }}', component: {{ .Entity }}List },
-{{- if .HasCreate }}
-  { path: '{{ .Path }}/create', component: {{ .Entity }}Form },
-{{- end }}
-{{- if .HasEdit }}
-  { path: '{{ .Path }}/:id/edit', component: {{ .Entity }}Form },
+{{- range .Forms }}
+  { path: '{{ .Path }}', component: {{ .Component }} },
 {{- end }}
 {{- end }}
 ]
diff --git a/templates/vue.v2/target.v2.yaml b/templates/vue.v2/target.v2.yaml
index 41a68f4..eb5abc3 100644
--- a/templates/vue.v2/target.v2.yaml
+++ b/templates/vue.v2/target.v2.yaml
@@ -63,7 +63,7 @@ paths:
   routes: "src/router/scc_routes.ts"
   menu: "src/config/scc_menu.ts"
   list: "src/views/{{ .Entity }}List.vue"
-  form: "src/views/{{ .Entity }}Form.vue"
+  form: "src/views/{{ .Component }}.vue"
 
 # --- T1 verification (T12a) ---------------------------------------------------
 #
```

## 2. 合成语料测试源码（`/tmp/r24c-q4probe/internal/render/v2/r24c_synth_test.go`）

同实体 4 页（list + create + edit + `/:id/addressEdit`），用**真实 `templates/vue.v2`** 渲染。

```go
package v2

// R24-C probe (Q3): synthetic corpus where one entity has MORE THAN the two
// crud form pages — a create page, the crud edit page, and an extra edit page
// at a distinct path (/customers/:id/addressEdit). Rendered against the REAL
// templates/vue.v2 target so the output is the same product the compile
// pipeline emits. Prints the views listing and scc_routes.ts; the test itself
// asserts only that the render succeeds (the probe reads the printed artifact).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

func r24cSynthFrontend() *tir2.Frontend {
	fields := []tir2.PageField{
		{Name: "name", Label: "名称", Type: "string", Required: true},
		{Name: "level", Label: "等级", Type: "enum", Values: []string{"a", "b"}},
	}
	return &tir2.Frontend{
		App: tir2.App{Name: "synth", Title: "Synth"},
		Pages: []tir2.Page{
			{Kind: "list", Entity: "Customer", Label: "客户", Path: "/customers", API: "customers",
				Search: "name",
				Columns: []tir2.PageCol{
					{Name: "name", Label: "名称", Type: "string"},
					{Name: "level", Label: "等级", Type: "enum"},
				}},
			{Kind: "form", Entity: "Customer", Label: "客户", Path: "/customers/create", API: "customers", Mode: "create", Fields: fields},
			{Kind: "form", Entity: "Customer", Label: "客户", Path: "/customers/:id/edit", API: "customers", Mode: "edit", Fields: fields},
			// The extra form page (Q4's motivating shape): a SECOND edit page
			// at a distinct path. Mode is edit for both edit pages — Mode
			// cannot tell them apart, which is why Path is the page key.
			{Kind: "form", Entity: "Customer", Label: "客户地址", Path: "/customers/:id/addressEdit", API: "customers", Mode: "edit", Fields: fields},
		},
		Menus: []tir2.Menu{{Title: "客户", Path: "/customers", Icon: "entity"}},
		APIs:  []tir2.API{{Name: "customers", Entity: "Customer", Base: "/api/customers"}},
	}
}

func r24cSynthWire() *wire.Contract {
	return &wire.Contract{
		App: "synth",
		Actions: []wire.ActionShape{
			{Entity: "Customer", Name: "create", Kind: "create", Method: "POST", Path: "/api/customers"},
			{Entity: "Customer", Name: "delete", Kind: "delete", Method: "DELETE", Path: "/api/customers/:id"},
			{Entity: "Customer", Name: "get", Kind: "get", Method: "GET", Path: "/api/customers/:id"},
			{Entity: "Customer", Name: "list", Kind: "list", Method: "GET", Path: "/api/customers"},
			{Entity: "Customer", Name: "update", Kind: "update", Method: "PUT", Path: "/api/customers/:id"},
		},
		Views: []wire.ViewShape{
			{ViewID: "/customers/create", Kind: "form", Entity: "Customer", Sources: []wire.Source{
				{Name: "submit", Method: "POST", Path: "/api/customers"},
			}},
			{ViewID: "/customers/:id/edit", Kind: "form", Entity: "Customer", Sources: []wire.Source{
				{Name: "submit", Method: "PUT", Path: "/api/customers/:id"},
			}},
			{ViewID: "/customers/:id/addressEdit", Kind: "form", Entity: "Customer", Sources: []wire.Source{
				{Name: "submit", Method: "PUT", Path: "/api/customers/:id"},
			}},
		},
	}
}

func TestR24CSynthTwoFormPages(t *testing.T) {
	target, err := LoadTarget("../../../templates/vue.v2")
	if err != nil {
		t.Fatalf("load target: %v", err)
	}
	r, err := New(target)
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}
	r.SetWire(r24cSynthWire())
	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(r24cSynthFrontend(), fixtureBackend(), out); err != nil {
		t.Fatalf("render: %v", err)
	}

	viewsDir := filepath.Join(out.root, "frontend", "src", "views")
	ents, _ := os.ReadDir(viewsDir)
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	fmt.Printf("\n=== R24C SYNTH: views/ (%d) ===\n%s\n", len(names), strings.Join(names, "\n"))

	routes, err := os.ReadFile(filepath.Join(out.root, "frontend", "src", "router", "scc_routes.ts"))
	if err != nil {
		t.Fatalf("read routes: %v", err)
	}
	fmt.Printf("\n=== R24C SYNTH: scc_routes.ts ===\n%s\n", string(routes))

	// Deliberately NOT asserting the shape here: the probe reads the printed
	// artifact. (Left as a compile-only guard so it runs in both the baseline
	// and the fixed worktree without referencing either's fields.)
	_ = capir.PageCap{}
}
```

## 3. 复现命令

```bash
git -C /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini worktree add --detach /tmp/r24c-q4probe b32821d
git -C /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini worktree add --detach /tmp/r24c-baseline b32821d
# 必须先把 regress.sh 复制进隔离副本（REPO_ROOT 由脚本位置向上找 go.mod，否则会改 MAIN golden）
mkdir -p /tmp/r24c-q4probe/.workbuddy/skills/scc-lowcost-regress/scripts
cp <repo>/.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh /tmp/r24c-q4probe/.workbuddy/skills/scc-lowcost-regress/scripts/
cd /tmp/r24c-q4probe && ./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
# 问3（旧做法/新做法分别运行）
cd /tmp/r24c-q4probe && go test -count=1 -run TestR24CSynthTwoFormPages -v ./internal/render/v2
```

## 4. lead 的独立复核（2026-10-13）

| 项 | 结果 |
|---|---|
| 全仓 `business.ir.yaml` 份数 | ✅ **61**（`find . -name business.ir.yaml -not -path "./.git/*"`），与报告 §3.1 一致 |
| `.jet` import 是否独立硬编码 | ✅ `templates/vue.v2/overlays/scc_routes.ts.jet:5` = `import {{ .Entity }}Form from "@/views/{{ .Entity }}Form.vue"`，**不读 `paths.form`** ⇒ 第 5 处硬编码成立 |
| `.jet` 路由字面量 | ✅ `:13-14` `/create`、`:16-17` `/:id/edit` 均为**模板字面量** |
| 静默覆盖机制 | ✅ `internal/render/v2/emit.go:31-36` 的 `Write` = `MkdirAll` + `os.WriteFile`（**无存在性检查**）；`pipeline.go` 非 `Once` overlay 走 `Write`，`Once` 走 `WriteOnce` 且 `_ = created` **丢弃了「是否新写」这一信号** |
