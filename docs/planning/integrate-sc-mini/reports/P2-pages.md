# P2-pages 执行报告

- **日期**：2026-10-17
- **依据**：`reports/production-design-audit-2026-10-17.md` §1、`OPEN-QUESTIONS.md` 文首
- **范围**：页面收成一份清单——路由逐页枚举、组件按页去重并验证、同一 path 报错。未 commit。
- **行号以符号名复核**：本文给的行号是落盘时的实际位置，复核请按函数名。

## 0. 结论摘要

1. 路由不再是「一个 list 页展开三条」，而是**逐页枚举**：每条路由的 path 是页面自己的 path，模板再无字符串拼接（`scc_routes.ts.jet` 两份内容一致）。
2. 组件去重从「每实体取一个 form 页、其余静默丢弃」改成**按目标路径归属 + 内容相等校验**：两个页共用一个组件文件是合法声明，但必须证明它们除了 path/mode 之外逐字段相同；不同则**构建失败**并点出两个 path。
3. 同一 path 声明两次 → **构建失败**（router 一个 path 只能有一条，后写覆盖会让一个页面静默不可达）。
4. list 页「新建」按钮改为读**create 页自己的 path**（`CreatePath`），不再 `{{ .Path }}/create`。
5. 默认样例零变化：crm 的 `frontend/` 与 `ir/` **逐字节相同**；8 个 vue 样例的路由序列与 IR 页面序列**逐条相等**。
6. **没能做的那一半（重要）**：PS 侧「声明额外页面」缺生产端，且它需要的两个文件都在本批允许路径之外——见 §5。本批只交付了消费端（路由/组件），并且当第三个 form 页真的出现时它会拿到路由，而不是被丢掉。

## 1. 探针（改代码之前）

基线二进制 `/tmp/scc-regress/.../scc compile examples/crm -o /tmp/p2-probe-before --backend laravel --frontend vue-tdesign`：

```
pages: 9 (v2)   ← 3 实体 × (list, create, edit)
```

路由表（改前）：

```
{ path: '/customers', component: CustomerList },
{ path: '/customers/create', component: CustomerForm },
{ path: '/customers/:id/edit', component: CustomerForm },
... 同样三组，共 9 条
```

改后同一命令输出到 `/tmp/p2-probe-after`：

```
diff -r /tmp/p2-probe-before/frontend /tmp/p2-probe-after/frontend   → 无差异
diff -r /tmp/p2-probe-before/ir       /tmp/p2-probe-after/ir         → 无差异
```

即**默认 crm 路由仍是 list、create、edit 三条**，产物逐字节不变（含 6 个 `.vue`）。vue-cap 变体（`--backend laravel-cap --frontend vue-cap`）的路由表与 create 按钮同样正确（`router.push('/customers/create')`）。

> 复验（防「陈旧二进制」质疑）：`go build -o /tmp/p2-fresh-scc ./cmd/scc` 后重跑同一命令到 `/tmp/p2-probe-after2`，与基线 `diff -r` 的 `frontend/`、`ir/` 仍无差异。目标模板是运行时从 `templates/` 读的，所以这次比对确实走的是新模板。

## 2. 改动

### 2.1 `internal/render/v2/context_frontend.go`

| 符号 | 改动 |
|---|---|
| `FrontendAppContext`（`:29`） | `Routes` 语义改为「一页一条，按 IR 页序」；新增 `Imports []string`（去重后的组件标识，按首次出现排序） |
| `FrontRouteView`（`:59`） | 由 `{Entity, Path, HasCreate, HasEdit}` 改为 `{Path, Component, Kind, Entity}`：条目就是页面本身，不再用两个布尔描述「该实体有没有 form 页」 |
| `frontendPageComponent`（`:90`，新） | 页面 kind → 目标 `paths` 槽位 → 组件标识（basename 去扩展名）。页面种类闭集（list\|form）也只在这里判一次；kind 无槽位直接失败，不会产出指向不存在文件的 import |
| `buildFrontendAppContext`（`:611`） | 遍历**全部**页面建路由；同一 path 第二次出现 → 报错并点名两个页面；`LandingPath` 显式取**第一个 list 页**而不是 `Routes[0]`（路由数组现在混入 form 页） |
| `pageLabel`（`:673`，新） | 诊断用的页面名（`<Entity> <kind> page`） |
| `buildFrontendPageContexts`（`:764`） | 去重键由 `formSeen[p.Entity]` 改为**组件**（=目标路径）；同一组件的第二个页面必须与种子页 `samePageRendering` 相等，否则构建失败；create 页仍优先作种子（`R24-A` 的产物稳定性） |
| `samePageRendering`（`:854`，新） | 比较两页时把 `Path`、`Mode` 归零：form 组件是 mode 无关的（`const isEdit = computed(() => !!id.value)`），除这两项外任何差异都不允许共用一个文件 |
| `FrontendPageContext.CreatePath`（`:246`） | 「新建」入口的目标；仅在 **契约有 create 且 IR 有 create 页** 时非空（`:942`）。任一不成立都不该出现按钮：没有页面无处可去，没有动词则提交路由不存在 |

### 2.2 模板

| 文件 | 改动 |
|---|---|
| `templates/vue/overlays/scc_routes.ts.jet` | `range .Imports` 出 import，`range .Routes` 出路由，`component: {{ .Component }}`。不再出现 `/create`、`/:id/edit` 两个字面量 |
| `templates/vue-cap/overlays/scc_routes.ts.jet` | 与上者**逐字节相同**（md5 `d22cf5be…`，改前两份也相同） |
| `templates/vue/overlays/list.vue.jet` | 新建按钮：`{{ if .RowCreate }}` + `'{{ .Path }}/create'` → `{{ if .CreatePath }}` + `'{{ .CreatePath }}'` |
| `templates/vue-cap/overlays/list.vue.jet` | 同上（该模板原本无条件渲染按钮，现在有页面才渲染） |

### 2.3 测试

- `internal/render/v2/context_frontend_routes_test.go`（新，4 个）：
  - `TestFrontendRoutesEnumerateEveryPage`：给 Customer 加第三个 form 页 `/customers/:id/addressEdit`，断言路由 4 条且顺序正确、`CustomerForm` 只 import 一次、落地页仍是 list。
  - `TestFrontendRoutesRejectDuplicatePath`：edit 页占用 create 页 path → 报错且点名该 path。
  - `TestFrontendSharedComponentRejectsDivergentPages`：第三个 form 页字段集不同 → 报错并同时点名两个 path。
  - `TestFrontendListCreateEntryUsesPagePath`：有 create 页时 `CreatePath == /customers/create`；把 create 页去掉后为 `""`。
- `pipeline_frontend_test.go`：夹具的两个 form 页补上 `Mode: create|edit`（真实 IR 一直带 Mode；此前夹具没写，`CreatePath` 会取不到值）。`TestRenderFrontendRejectsUnhandledWidgetType` 的变异改为同时改两页——两页共用一个组件，只改一页会被新增的「内容不等」检查先拦下，那就不再验证 widget 词汇表。
- `context_frontend_action_test.go`：夹具两个 form 页补 `Mode`。
- **无 golden 变化**：仓库里没有提交过渲染出的 `.vue`/路由产物（`grep -r "RouteRecordRaw" conformance/ internal/*/testdata` 零命中），因此本批没有需要归因的 golden。

## 3. 验证

### 3.1 定向测试

```
regress.sh test ./internal/render/v2   PASS
regress.sh test ./internal/compile     PASS   （含 frontend_routes_test.go 的 R23/R24-A 两个既有闸门）
regress.sh test ./internal/lower       PASS
regress.sh test ./internal/pattern     PASS
regress.sh build                       OK
```

### 3.2 判别力（突变注入，均已还原）

| 注入 | 变红的测试 |
|---|---|
| `if owner, taken := routeOwner[p.Path]; false && taken`（去掉 path 查重） | `TestFrontendRoutesRejectDuplicatePath` |
| `if false && !samePageRendering(...)`（去掉内容相等校验） | `TestFrontendSharedComponentRejectsDivergentPages` |
| `buildFrontendAppContext` 里恢复 `if p.Kind != "list" { continue }` | `TestFrontendRoutesEnumerateEveryPage`（路由只剩 1 条）+ `TestFrontendRoutesRejectDuplicatePath` |

`TestFrontendListCreateEntryUsesPagePath` 对旧代码不可编译（`CreatePath` 是新字段），所以它的判别力体现在第二个子用例（无 create 页必须为空），不做「改动前红」声明。

### 3.3 全语料

8 个 vue 样例全部编译成功（crm / quote-to-cash / led-erp / led-erp-full / blocks-showcase / layout-showcase / procurement / lookup-demo），并对每个产物做了「路由序列 == IR 页面 path 序列」的逐条比对：

```
OK p2-all-blocks-showcase pages=12 routes=12
OK p2-all-layout-showcase pages=27 routes=27
OK p2-all-led-erp         pages=33 routes=33
OK p2-all-led-erp-full    pages=39 routes=39
OK p2-all-lookup-demo     pages= 6 routes= 6
OK p2-all-procurement     pages=12 routes=12
OK p2-all-quote-to-cash   pages=21 routes=21
```

这一条同时证明了两件事：没有任何路由是从别处拼出来的（每条都能在 IR 页里找到），也没有页面被漏掉。crud 的默认页路径本来就是 `/{resource}`、`/{resource}/create`、`/{resource}/:id/edit`，所以既有样例的**路由表字符串**与改前完全相同；crm 已用逐字节 diff 直接证明。

## 4. 未改动（有意）

- `internal/pattern/crud.go`、`search.go`：默认仍发 list/create/edit 三个 `PageCap`，路径规则未动（P1-naming 在该文件里的未提交改动未触碰）。
- `internal/prespec/`：**没有加 `Path`/`API` 字段**。理由见 §5——在本批允许路径内没有消费者，加了就是「声明了却不执行」，正是审计第 3 条批评的形态。
- 分页 caps、`api_prefix`、`paths.*`、`target.yaml`：未动。

## 5. 缺口：PS 声明页面仍缺生产端（本批允许路径之外）

方向已定（PS 可声明额外页面、只引用既有端点），但生产端不在本批允许路径里。证据链：

1. `prespec.View` 没有 `path` / `api` 字段（`internal/prespec/types.go` 全文）。
2. `capir.PageCap{` 的生产字面量只有 `internal/pattern/crud.go:105/121/132` 与 `search.go:176`（全仓 grep）。
3. `pattern.ExpandContext` 只有 `{Entity, Params, Patterns}`（`internal/pattern/registry.go:55`）——pattern 看不到 PS。
4. `compile.runV2` 的次序是 `Check()`（pattern 展开、产出 CapIR 页）→ `presentation.LoadFromDir` → `DeriveV2FromPS` → `lower.Lower`。PS 加载发生在页面已经产出之后。
5. PS 对 IR 的唯一后置叠加 `presentation.ProjectV2`（`internal/presentation/spec_v2.go`）只**改写**已有页面（列/字段序/块），不新增页面。

所以「让 PS 多声明一个页面」最少要动两处允许路径之外的文件：

- `internal/presentation/spec_v2.go`（+ `prespec.View.Path`/`API`）：把声明变成 `tir.Page`，并让 `wire.Wire` 的 WIRE-001 去校验它引用的端点确实存在——「只许引用既有端点」这条闸门本仓已实现（`wire.go` 的 source/route 交叉校验），不需要新造。
- `templates/{vue,vue-cap}/target.yaml` 的 `paths.form: "src/views/{{ .Entity }}Form.vue"`：一个实体一个 form 组件文件。**即使 PS 能声明第三个 form 页，它也只能落进同一个 `XxxForm.vue`**。要做到「一个 path 一个组件文件」，路径模板必须能读页面（例如 `{{ .Entity }}{{ .Mode }}Form.vue` 或按 path 派生），那是 target 的声明。

本批在这两处之外的替代做法是：**把「共用一个文件」从假设改成受检的声明**。第三个 form 页现在会拿到自己的路由（不再静默无路由），如果它与 create/edit 页字段不同，构建立刻失败并点名两个 path，而不是后写覆盖。这是停止条件「同一 path 的冲突只能靠静默覆盖解决」的正面回答：冲突不静默，也不会被悄悄丢掉。

## 6. 残留（明确登记，不在本批允许路径）

- `templates/{vue,vue-cap}/overlays/list.vue.jet` 里行内「编辑」链接仍是 `` router.push(`{{ .Path }}/${row.id}/edit`) ``（vue 3 处、vue-cap 2 处）。它需要把 `:id` 换成 `row.id`，而本批允许改的 list 语句只写了「指向 create 的 router.push」。若要一并收敛，做法是上下文再给一个 `EditPath`（=`/{resource}/:id/edit`），模板写 `` router.push(`{{ .EditPath }}`.replace(':id', String(row.id))) ``；这需要授权改这几行。
- 渲染层只按「目标路径」判组件归属。将来若一个 target 把 list 与 form 命名到同一个文件，会在 `samePageRendering` 处失败（kind 不同）——失败是正确的，但错误文案只提「内容不同」，届时可再加一句提示。

## 7. 风险与说明

- **共享状态**：`internal/render/v2/context_frontend.go` 同时含 P1-pagination 的未提交改动。为做突变注入我把它整文件快照/还原过一次；当前文件里 P1 的 pager 逻辑（`buildPager`/`endpointFor`，`:962` 一带）与 `context_frontend_pager_test.go` 均在场且通过。若 P1 在本批期间又改过该文件，请以 `git diff` 复核其分页段。
- **组件归属读的是 target 的 `paths`**：`frontendPageComponent` 调 `Target.Slot(kind, …)`。一个不声明 `list`/`form` 槽位的 frontend target 现在会在渲染期失败，而不是产出指向空文件的 import。仓库内两个 frontend target 都声明了两者。
- **`CreatePath` 依赖两条事实**（契约的 create + IR 的 create 页）。crud 下二者同心同德，故产物不变；对非 crud 的 create 动作来源，按钮会因缺页而不出现，这是有意的收紧。
