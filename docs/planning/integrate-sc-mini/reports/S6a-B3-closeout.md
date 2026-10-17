# S6a 批次 3 收口报告（closeout）

日期：2026-10-16
工作区：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
上游：`docs/planning/integrate-sc-mini/reports/S6a-B3.md`（**未改写**）

本报告只闭两件 owner 明确指定的缺口：

| 缺口 | 内容 | 结论 |
|------|------|------|
| A | `vue-cap` 目标没有 filter-bar / related-list 分支 | 已定向移植，门控改跑两目标 |
| B | enum 筛选的闭集在前端被丢 | 两侧条目带 `values`，enum 挂 `t-select`，门控补闭集断言 |

**未重做批次 1/2/3 任何实现；未改 `internal/projection/wire/blocks.go`（契约正确）；未提交。**

我实际改动的文件只有 4 个：

| 文件 | 改动 |
|------|------|
| `templates/vue/overlays/list.vue.jet` | 条目带 `values`（`:234`）；enum 控件分支（`:384-406`） |
| `templates/vue-cap/overlays/list.vue.jet` | 移植 filter-bar / related-list（见 §2） |
| `templates/vue-cap/overlays/api.ts.jet` | 新增 `RelatedFetchs` 抓取函数（`:65-75`） |
| `internal/render/v2/pipeline_frontend_blocks_l4_test.go` | 门控改两目标 + enum 闭集断言 + 两处注释改事实陈述 + `TestRenderRealTemplateBlocksReadTheApiClient` 改两目标（见 §8） |

---

## 1. 逐条命令 + 显式退出码

全部用 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh` **原地**运行（脚本自向上找 `go.mod`）。
日志在 `/tmp/scc-regress/**`、`/tmp/scc-conf-*.log`。

| # | 命令 | 退出码 | 摘要 |
|---|------|--------|------|
| 1 | `regress.sh build`（基线） | **0** | `[build] scc -> …` |
| 2 | `regress.sh test ./internal/render/...`（基线） | **0** | `PASS ./internal/render/...` |
| 3 | `regress.sh test ./internal/render/...`（改后） | **0** | `PASS ./internal/render/...` |
| 4 | `go test -run TestRenderRealTemplateBlocksDataPathIsL4 -v ./internal/render/v2/` | **0** | `PASS`，两子测试 `…/vue`、`…/vue-cap` 均 PASS |
| 5 | `regress.sh test ./internal/presentation ./internal/projection/... ./internal/compile` | **0** | 3 包全 PASS |
| 6 | `regress.sh conformance presentation.x6` | **0** | PASS |
| 7 | `regress.sh conformance wire.x6` | **0** | PASS |
| 8 | `regress.sh conformance interact.x6` | **0** | PASS |
| 9 | `regress.sh conformance layout.x6` | **0** | PASS |
| 10 | `regress.sh conformance reporting.x6` | **0** | PASS |
| 11 | `regress.sh conformance service.x6` | **0** | PASS |
| 12 | `regress.sh conformance analytics.x6` | **0** | PASS |
| 13 | `regress.sh test ./...` | **0** | `PASS ./... (21 packages ok, 0 FAIL)` |
| 14 | `regress.sh build`（最终） | **0** | `[build] scc -> …` |
| 15 | `regress.sh test ./internal/render/...`（还原后复跑） | **0** | `PASS` |

（`actions.x6` 按派工书未列入本批验收；且派工书给出的 7 个扩展清单里没有它。）

---

## 2. 缺口 A：cap 侧新增的每一段（`文件:行号`）

### 2.1 `templates/vue-cap/overlays/list.vue.jet`

| 段 | 行号 | 内容 |
|----|------|------|
| import 行补 `RelatedFetchNames` | `:6` | `…{{ range .RelatedFetchNames }}, {{ . }}{{ end }} } from '@/api/{{ .API }}'` |
| `buildQuery()` 并入筛选参数 | `:29-34` | `Object.assign(params, filterQuery())`（仅 `{{- if .Filters }}` 时） |
| filter 脚本块 | `:148-189` | `filterShapes` 声明（`:157`）、`filterValues`（`:166`）、`filterQuery()`（`:168`）、`onFilterChange`（`:179`）、`onFilterReset`（`:184`） |
| related 脚本块 | `:190-211` | `rel_<suffix>_columns`（`:199`）、`rel_<suffix>_rows`、`load<SuffixPascal>()`（`:205`） |
| `onMounted` 挂载 related 抓取 | `:221-223` | `{{- range .RelatedRows }} load{{ .SuffixPascal }}() {{- end }}` |
| filter-bar 渲染（inline） | `:246-284` | `<div class="filter-bar">`（`:253`）；enum 分支 `v-if="f.type === 'enum'"`（`:258`）+ `<t-option v-for="v in f.values"`（`:266`）；非 enum `v-else` 走 `t-input`（`:268`） |
| related-list 渲染（inline） | `:308-312` | `<div class="related-list">` + `<t-table :columns="rel_{{ .Suffix }}_columns" />` |
| 样式 | `:327-328` | `.filter-bar` / `.related-list` |

### 2.2 `templates/vue-cap/overlays/api.ts.jet`

- `:65-75`：`{{- range .RelatedFetchs }}` → `export function {{ .Function }}(params?) { return http.get('{{ .Path }}', { params }) }`。
  **path 逐字来自 `.Path`（L4 契约），模板不拼**。

### 2.3 门控从「只 vue」改为「两目标」的前后证据

- **改前**（`pipeline_frontend_blocks_l4_test.go:124` 原文）：`got := renderRealList(t, "vue", nil, blocksWire())`，且文件头注释写死 `SCOPE: templates/vue ONLY … would be a permanently red gate`。
- **改后**：`TestRenderRealTemplateBlocksDataPathIsL4` 遍历 `realFrontendTargets`（定义在 `pipeline_frontend_realtemplate_test.go:37`，值 `{"vue","vue-cap"}`），`t.Run(target, …)`。
  为让区域**正文**渲染出来（plain 目标只在 PageFrame 区域槽里渲染区域 body），新增 `layoutPatch`（`:138`）给 `fe.Pages[0]` 挂一个含 `filter-bar` / `related-list` 的 `tir.PageLayout`；cap 侧渲染 inline、忽略该 carrier，因此同一 patch 对两目标都适用。
- **运行证据**：`go test -run TestRenderRealTemplateBlocksDataPathIsL4 -v` → `--- PASS …/vue` 与 `--- PASS …/vue-cap` 同时出现（§1 #4）。
- **注释改写**：文件头 `SCOPE` 段（`:33` 起）由「cap 是登记的永久红缺口」改为「**两目标都已接通，缺口由 S6a-B3 收口闭合**，出处指向本报告」。写法是**记录已知事实**，未用「删除历史」的写法。

> **更正（本报告早先措辞不准确，以此为准）**：早先把本文件里 `realFrontendTargets` 门控的覆盖面描述成「其余 L4 门控（stats/breakdown 等）仍是各自循环」，这句话会让人以为页面级的两个 L4 门控都已在跑两目标、**api 客户端那一条也是循环**。事实是：本文件里**页面级**的真实模板门控（`TestRenderRealTemplateListStats` / `ListBreakdowns` / `AddressColumnCell` 等，以及本批的 `TestRenderRealTemplateBlocksDataPathIsL4`）**确实是 `for target := range realFrontendTargets` 的循环**；但**另一条** `TestRenderRealTemplateBlocksReadTheApiClient`（api 客户端文件级门控）**不是循环，是把目标写死成 `"vue"`**（`realTemplateDir("vue")` + 硬编码 `frontend/src/api/customers.ts`）。这一条已由本轮 §8 收口改为遍历两目标。另：`TestRenderRealTemplateRefusedBlocksLeaveNoRegion` 同样写死 `"vue"`（属拒绝语义门控，不在本轮范围，见 §8.4）。

---

## 3. 缺口 B：enum 筛选闭集

### 3.1 发出的条目形状前后对比

两侧 `filterShapes` 的 `fields` 条目（模板同一处）：

- **改前**（`list.vue.jet` 原 `:231`）：`{ name, label, type }` — **无 `values`**。
- **改后**（vue `:234` / cap `:161`）：
  ```jet
  { name: '{{ .Name }}', label: '{{ jsStr(.Label) }}', type: '{{ .Type }}'{{ if .Values }}, values: [{{ range i, v := .Values }}{{ if i }}, {{ end }}'{{ jsStr(v) }}'{{ end }}]{{ end }} },
  ```
  实测产物里 enum 条目为（门控断言逐字命中，两目标皆然）：
  ```
  { name: 'level', label: '等级', type: 'enum', values: ['lead', 'active'] }
  ```
  非 enum 字段不变：`{ name: 'name', label: '名称', type: 'string' }`。

`FilterFieldView.Values` 在模板上下文**直接可访问**（`{{ .Values }}`），**未改任何 Go 结构**；`internal/projection/wire/blocks.go:74` 的契约字段一字未动。

### 3.2 控件分支写法

照本仓既有 enum 控件（`templates/vue/overlays/fields/enum/form_item.vue.jet:2-6`、`templates/vue-cap/overlays/fields/enum/form_item.vue.jet:2-6` 的 `t-select` + `t-option`）：

- vue（`templates/vue/overlays/list.vue.jet:384-406`，区域槽内）：
  ```
  <template v-for="f in filterById(id).fields" :key="f.name">
    <t-select v-if="f.type === 'enum'" v-model="filterValues[f.name]" … >
      <t-option v-for="v in f.values" :key="v" :value="v" :label="v" />
    </t-select>
    <t-input v-else v-model="filterValues[f.name]" … />
  </template>
  ```
- cap（`templates/vue-cap/overlays/list.vue.jet:255-279`，inline）：结构与上完全一致，只是外层没有 `kind`/`id` 区域守卫（cap 无 PageFrame）。

⇒ enum 筛选不再是无条件自由文本框；用户只能提交闭集内的值，`PRES-032` 在服务端要拦的那件事在前端不再被模板放行。

### 3.3 闭集断言的红/绿

门控新增两条断言（`pipeline_frontend_blocks_l4_test.go:174-180`）：

1. 条目闭集：`strings.Contains(got, "{ name: 'level', label: '等级', type: 'enum', values: ['lead', 'active'] }")`；
2. 控件分支：`strings.Contains(got, "<t-option v-for=\"v in f.values\"")`。

两条都对**两目标**各跑一次。阳性（正常还原态）：`PASS`。突变红见 §4。

文件中原来那段「The values field is NOT asserted, and that is a registered gap」已被改为事实陈述 `# The values field IS asserted; the closed set reaches the product`（`:112`），并说明原缺口已由本收口闭合、出处指向本报告——避免它变成活误导。

---

## 4. 两个承重突变的红/绿对照（含还原复跑）

所有突变均改**模板文件**，改完即用备份 `cp` 还原，`diff -q` 逐字节校验一致。

### 4.1 突变 A：删掉 cap 的 filter-bar 渲染分支 ⇒ 门控变红

操作：从 `templates/vue-cap/overlays/list.vue.jet` 删除刚移植的 `{{- if .Filters }} … filter-bar … {{- end }}` 整段（1411 字节）。

| 阶段 | 命令 | 退出码 | 观测 |
|------|------|--------|------|
| 突变态 | `go test -run TestRenderRealTemplateBlocksDataPathIsL4 ./internal/render/v2/` | **1** | `FAIL …/vue-cap`：`real vue-cap list.vue.jet must mount the enum filter as a choice control over the closed set, not an unconditional text box`（`…/vue` 仍 PASS） |
| 还原后 | 同上 | **0** | `ok … 0.277s`，两子测试全绿 |

要点：**只有把门控改成「跑两目标」，删 cap 分支才会红**；这正是缺口 A 的承重证明。若门控仍是「只 vue」，删 cap 分支只会减少覆盖、不会变红——与派工书判断一致。

### 4.2 突变 B：enum 分支退化 ⇒ 闭集断言变红

做了两个方向的退化，各自命中一条闭集断言：

| 突变 | 操作位置 | 退出码 | 观测 |
|------|----------|--------|------|
| B1 去掉 `values` | `templates/vue/overlays/list.vue.jet:234` 的 `{{ if .Values }} … {{ end }}` 整段 | **1** | `FAIL …/vue`：`must carry the wire's declared enum closed set into its field entry` |
| B2 `t-select` 改回 `t-input` | `templates/vue/overlays/list.vue.jet:385-395`（enum 分支的 `t-select`+`t-option`）换成 `t-input` | **1** | `FAIL …/vue`：`must mount the enum filter as a choice control over the closed set, not an unconditional text box` |
| 还原后 | 恢复备份 | **0** | `ok … 0.277s`；另 `diff -q` 三个模板与备份 `ALL RESTORED BYTE-IDENTICAL` |

⇒ 闭集两条断言**各自承重**：丢 `values` 与丢 `t-select` 都必定变红。

---

## 5. `templates/vue` 与 `templates/vue-cap` 的逐项差异（证明未把 cap 覆盖成 vue 副本）

**没有整文件覆盖**。两文件始终是不同的文件，收口后仍各自保留自身写法。行数与特征对照：

| 项 | `templates/vue/overlays/list.vue.jet` | `templates/vue-cap/overlays/list.vue.jet` |
|----|----------------------------------------|-------------------------------------------|
| 行数 | 487 | 329 |
| `PageFrame` / `layoutNode` | 5 / 2 | **0 / 0**（cap 无 Layout/PageFrame） |
| `HasSelection` / `selectedRowKeys` | 5 / 7 | **0 / 0**（cap 无 selection） |
| `t-pagination` | 0 | **1** |
| `DialogPlugin` | 0 | **2** |
| `useI18n` | 0 | **2**（`const { t } = useI18n()`） |
| `buildQuery` | 0 | **2**（cap 自己的查询构造） |
| `withSearch` | 2 | **0**（vue 的合并写法） |
| `filterQuery`（本批，两侧都新增） | 2 | 2 |
| `filterShapes`（本批，两侧都新增） | 3 | 2 |
| `rel_` / `RelatedFetchNames` | 4 / 1 | 4 / 1 |
| i18n 调用 `t('` | — | 5（cap 保留自己的 i18n 写法，例如 `title: t('common.actions')` `:21`） |

移植方式：**定向移植**。cap 只搬了「契约的读取与消费」，并保持 cap 自身骨架：

- **区域正文的落点不同**：vue 把 filter-bar / related-list 放进 PageFrame 的区域槽（`v-if="kind === 'filter-bar' && filterById(id)"` / `id === '{{ .BlockID }}'`）；cap 无 PageFrame，改为在表前/表后 **inline** 渲染（`:246-284` / `:308-312`）。**未**把 PageFrame 引入 cap。
- **筛选参数的合并点不同**：vue 用 `withSearch(filterQuery())` 挂在 `listCustomer(...)` 调用处；cap 沿用它自己的 `buildQuery()`，用 `Object.assign(params, filterQuery())`（`:33`）并入。门控按目标分别断言这两处（`narrowList`，`:128`），未强求两目标同一写法。
- **api.ts 的 http 客户端不同**：vue 是 `import http from './http'`，cap 是 `import http from '@/services/http'`；新增的 `RelatedFetchs` 块各自挂在自己文件里，**未**把 cap 的 import 改掉。
- **registry.yaml 未改**：两目标的 `overlays/registry.yaml` 结构本就相同，filter-bar / related-list 属 `list` 页 overlay 的一部分，无需新增注册项（这一点在收口前已确认，故未动）。

---

## 6. 未完成 / 需 owner 裁的项

| # | 项 | 位置 | 说明 |
|---|----|------|------|
| 1 | `decimal` 类型映射缺陷（`decimal→int` vs `decimal→string`） | `internal/bir/validate.go` / `internal/pass/expand.go` | **按派工书只登记不修**，本批一字未动。 |
| 2 | `PRES-032` 在 cap 目标上的「发送即失败」前端表现 | `templates/vue-cap/overlays/list.vue.jet:257-267` | cap 的 enum 控件已按闭集给 options，但服务端仍是最终裁定；无需本批处理，登记留档。 |
| 3 | `PRES-032/058` 的负例门控在 `wire.x6`（上游批次已补，4 条 `negative_patch`） | `conformance/extensions/wire.x6/manifest.yaml` | 本批未改；沿用上游。 |

无阻塞项。所有验收命令退出码见 §1。

---

## 7. 复现入口

- 门控：`go test -count=1 -run TestRenderRealTemplateBlocksDataPathIsL4 -v ./internal/render/v2/`
- 全量：`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./...`
- 备份（供突变对照复核）：`/tmp/scc-b3-closeout-bak/{vue-list.vue.jet,cap-list.vue.jet,cap-api.ts.jet}`

---

## 8. 同一批域内的残留收口：cap 侧 api 客户端门控

本轮是**同一批次域内的一处残留**，不扩大范围；只动一个测试文件，**未改任何模板、未改任何实现**。

### 8.1 残留是什么

`TestRenderRealTemplateBlocksReadTheApiClient`（`pipeline_frontend_blocks_l4_test.go`）是「传输路径只写在 L4 层、页面只引用」这条规则在 **api 客户端文件**上的半个门。它当时**把目标写死成 `"vue"`**：

- `r := loadFrontendFixture(t, realTemplateDir("vue"))`（写死，非 `realFrontendTargets` 循环）；
- `os.ReadFile(filepath.Join(out.root, "frontend/src/api/customers.ts"))`（硬编码 vue 的模块路径）。

⇒ 后果：§2.2 新增的 `templates/vue-cap/overlays/api.ts.jet:65` 的 `{{- range .RelatedFetchs }}` 分支**没有任何门控**。`TestRenderRealTemplateBlocksDataPathIsL4` 只断言**页面里出现** `await fetchCustomerRelatedInvoices(`，看不见「页面 import 的那个导出是否真实存在」——两件事，两个文件两个层。

### 8.2 先核实 cap 的 api 客户端产物落点（未沿用 vue 的路径去改 cap 结构）

用一次性探针测试渲染两目标并 `filepath.Walk` 产物，实测（探针跑完已删）：

| 目标 | api 客户端模块落点 | http 客户端 | 传输行拼写 |
|------|-------------------|-------------|-----------|
| `vue` | `frontend/src/api/customers.ts` | `frontend/src/api/http.ts`（`import http from './http'`） | `return http.get('/api/invoices', { params })` |
| `vue-cap` | **`frontend/src/api/customers.ts`（与 vue 同）** | `frontend/src/services/http.ts`（`import http from '@/services/http'`） | `return http.get('/api/invoices', { params })`（与 vue 同） |

**落点为什么同**：两目标 `target.yaml` 的 `root` 都是 `frontend`、`paths.api` 都是 `src/api/{{ .API.Name }}.ts`，而 `.API.Name` 来自 `tir.API`（`fixtureFrontend` 里为 `customers`）是**目标无关的 TIR 事实**，故两目标落在同一路径。cap 与 vue 的差异只在 **http 客户端的 import**（`@/services/http` vs `./http`）——**这是 §5 已登记的差异，本轮未碰、也未把它统一**。非「落点不同」，是「同落点、import 不同」。

⇒ 门控里把落点与传输行**按目标各写一份**（`apiModule` / `transportLine` 两个 map），所以即便将来某目标挪了 api 模块，也是**按它自己的真实落点**读，而不是拿 vue 的路径去误断言。

### 8.3 门控改动 + 承重突变（红/绿 + 显式退出码）

改动：`TestRenderRealTemplateBlocksReadTheApiClient` 改为 `for _, target := range realFrontendTargets` + `t.Run(target, …)`，对**两目标各自的** api 客户端模块断言同一件事：

1. 传输路径在 fetcher 里出现一次：`strings.Contains(got, "return http.get('/api/invoices', { params })")`；
2. `export function fetchCustomerRelatedInvoices(` 恰好一条（两区域一请求的去重规则）。

| 阶段 | 命令 | 退出码 | 观测 |
|------|------|--------|------|
| 改动后（阳性） | `go test -count=1 -run TestRenderRealTemplateBlocksReadTheApiClient -v ./internal/render/v2/` | **0** | `--- PASS …/vue` 与 `--- PASS …/vue-cap` 各一条 |
| **突变**：删 `templates/vue-cap/overlays/api.ts.jet` 的 `{{- range .RelatedFetchs }}` 整块（`:65-75`） | 同上（去 `-v`） | **1** | `--- FAIL …/vue-cap`：`real vue-cap api.ts.jet must declare the related source's transport path in its fetcher ("return http.get('/api/invoices', { params })")`；`…/vue` 仍 `PASS` |
| 还原后 | 同上 | **0** | `ok … 0.271s` |
| 还原逐字节校验 | `diff -q templates/vue-cap/overlays/api.ts.jet /tmp/scc-b3-api-gate-bak/api.ts.jet` | **0** | 无输出 ⇒ 完全一致；sha256 还原前后同为 `a937d152…d43a7` |

**承重成立**：`{{- range .RelatedFetchs }}` 块是 cap api 客户端里 `fetchCustomerRelatedInvoices` 的**唯一**来源；删掉它，cap 模块不再声明该导出，门控对 `vue-cap` 变红，而对 `vue` 不变红（vue 的执行路径不经过 cap 模板）。这正是「此前只覆盖 vue、cap 分支无门控」的证明。

### 8.4 边界与未动项

- 只改 `internal/render/v2/pipeline_frontend_blocks_l4_test.go` 一个文件；**未改 `templates/**`**（api.ts.jet 突变后已逐字节还原）。
- `TestRenderRealTemplateRefusedBlocksLeaveNoRegion` 仍写死 `"vue"`——它是**拒绝语义**门控（PRES-032/058 的渲染侧半边，`renderRealList(t, "vue", patch, c)`），**不是** L4 数据路径门控，按派工书**不属本轮范围**，未动。
- **未提交、未 `git add`、未 `--amend`。**

### 8.5 本轮命令与退出码（全部原地跑 `regress.sh`）

| # | 命令 | 退出码 | 摘要 |
|---|------|--------|------|
| 16 | `regress.sh build` | **0** | `[build] scc -> /tmp/scc-regress/…/scc` |
| 17 | `regress.sh test ./internal/render/...` | **0** | `PASS ./internal/render/...` |
| 18 | `regress.sh conformance presentation.x6 wire.x6 interact.x6 layout.x6 reporting.x6 service.x6 analytics.x6`（逐个单跑） | **0** | 七个各 `PASS conformance <ext>` |
| 19 | `regress.sh test ./...` | **0** | `PASS ./... (21 packages ok, 0 FAIL)` |
| 20 | 门控阳性 / 突变 / 还原 三次（见 §8.3） | **0 / 1 / 0** | 突变红在 `vue-cap`，`vue` 恒 PASS |
