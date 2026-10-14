# R49 —— v2 前端投影能力移植实现方案

批次：`r49-v2-frontend-proj-plan`（只读侦察）
仓库：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
分支：`integrate/sc-mini`，`HEAD=45bf81d`
行号锚点：一律 `git show HEAD:<file>`（本批未做任何写操作）。

**本报告只出方案，不写代码。** 所有行号均为 HEAD 锚点；凡未亲自核验者，标 ⚠️ 并列入 §7。

---

## 0. 结论速览

| 项 | 结论 |
|---|---|
| tir2 缺的载体 | `PageCol.{Format,Parts,Emphasis,CellExpr}`（4 字段）+ `Page.Blocks []PageBlock`（1 字段 + 1 新类型 `PageBlock`） |
| 接线落点 | **新函数**在 `compile.runV2` 内、`lower.Lower` 之后 `wire.Wire` 之前调用（镜像 v1 `presentation.Project`）；`lower.Lower` 签名**不必改** |
| 附带必改 | `internal/projection/wire/wire.go:407-425`（compose 列会被 `listRowFields` 判成非法列） |
| 模板 | `vue.v2` / `vue-cap.v2` 的 `list.vue.jet` 需补 Emphasis/CellExpr；`form.vue.jet` 需**新增** Blocks 段 |
| 门禁 | `presentation_x6_ps_independence_test.go:80-85` **必须反转**（等→不等）；`v2_ir_test.go:94-102`、`v2_conformance_golden_test.go:177-189` 名单收缩；`capabilities_probe_test.go:53-69` **不动**（见 §5.1 纠正） |
| golden | 10 个 `internal/compile/testdata/v2ir/**/frontend.ir.v2.yaml` + 1 个 `internal/lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml` |
| 首批 | `ps:label` + `ps:form-order`（复用已有载体、零新增字段、零 wire 影响） |

---

## 1. tir2 载体：要新增哪些字段

### 1.1 现状（v1 vs v2 逐字段对照）

| v1 `internal/tir/types.go` | 行号 | v2 `internal/tir2/frontend.go` | 行号 | 差异 |
|---|---|---|---|---|
| `Page.Columns []PageCol` | 326 | `Page.Columns []PageCol` | 42 | 一致 |
| `Page.Blocks []PageBlock` | 328 | **不存在** | — | 🔴 缺 |
| `PageCol.Name` | 338 | `PageCol.Name` | 62 | 一致 |
| `PageCol.Label` | 339 | `PageCol.Label` | 63 | 一致 |
| `PageCol.Type` | 340 | `PageCol.Type` | 65 | 一致 |
| `PageCol.Format` | 343 | **不存在** | — | 🔴 缺 |
| `PageCol.Parts` | 344 | **不存在** | — | 🔴 缺 |
| `PageCol.Emphasis` | 345 | **不存在** | — | 🔴 缺 |
| `PageCol.CellExpr` | 346 | **不存在** | — | 🔴 缺 |
| `PageBlock{ID,Type,Title,Fields}` | 350-355 | **不存在**（类型 + 用法全无） | — | 🔴 缺 |

> v1 定义原文（`internal/tir/types.go`）：
> - `PageCol.Format/Parts/Emphasis/CellExpr`（343-346）注释即写 "Presentation-spec projections (X6)"；
> - `struct PageBlock`（350-355）注释 "portable page section (presentation.x6 v0: field-group only)"。

### 1.2 `PageBlock` 类型存在性（已全量核验）

对 `internal/tir2/**` 全部文件（`composite.go endpoint.go reporting.go documentflow.go frontend.go service.go tir2.go spelling_test.go`）检索 `PageBlock` —— **零命中**（`git show HEAD:<each> | grep -n PageBlock` 全空）。`internal/tir2/frontend.go` 是唯一声明 `Page`/`PageCol` 的文件。

### 1.3 建议新增形态（落点行号）

**文件 `internal/tir2/frontend.go`：**

1. `Page` struct（现 :22-48）内、`Columns`(:42)/`Fields`(:43) 之后追加：
   - `Blocks []PageBlock \`yaml:"blocks,omitempty"\``（镜像 tir.go:328）
2. `PageCol` struct（现 :61-66）尾部追加（镜像 tir.go:343-346，**顺序与 yaml tag 保持一致**以保证 golden 字节稳定）：
   - `Format string \`yaml:"format,omitempty"\``
   - `Parts []string \`yaml:"parts,omitempty"\``
   - `Emphasis string \`yaml:"emphasis,omitempty"\``
   - `CellExpr string \`yaml:"cell_expr,omitempty"\``
3. 新增 `type PageBlock struct { ID string; Type string; Title string; Fields []string }`（镜像 tir.go:350-355），紧邻 `PageCol`。

> yaml tag 逐字对齐 v1，可让 v2 golden 与 v1 golden 的字段名（`cell_expr`）一致。

---

## 2. PS → tir2 接线：数据来源逐条对应

### 2.1 lower.go 的 `ps:*` pending 声明处

`internal/lower/lower.go`：
- 注释块 :168-225（逐条解释为何待办）；
- **实际断言列表** :226-234：
  ```go
  frontend.Pending = append(frontend.Pending,
      "ps:blocks", "ps:compose", "ps:emphasis", "ps:form-order",
      "ps:interaction", "ps:label", "ps:overlay",   // :227-233
  )
  sort.Strings(frontend.Pending)                    // :235
  ```

### 2.2 每条 pending 的数据来源（prespec 类型/字段）

prespec 类型定义锚点（`internal/prespec/types.go`）：
- `View` :19；`View.Columns []ColSpec` :26；`View.Fields []string` :27；`View.Groups []FieldGroup` :28；`View.Blocks []BlockSpec` :29
- `FieldGroup` :74；`BlockSpec` :81；`ColSpec` :109（`Name` :110 / `Label` :111 / `Kind` :112 / `Parts` :113 / `Format` :114 / `Emphasis` :115）
- 逻辑推导函数（`internal/prespec/form.go`）：`EffectiveFormFields` :4、`MaterializeBlocks` :23

| pending 名 | PS 源字段（prespec） | 目标 tir2 字段 |
|---|---|---|
| `ps:compose` | `ColSpec.Kind=="compose"` 的 `{Name,Label,Parts,Format}`（types.go:110-115） | **新增** `PageCol{Type:"compose",Format,Parts,CellExpr}`（append 到 `Page.Columns`） |
| `ps:emphasis` | `ColSpec.Emphasis`（types.go:115） | **新增** `PageCol.Emphasis`（覆盖同名普通列） |
| `ps:label` | `ColSpec.Label`（types.go:111） | 覆盖**已存在**的 `PageCol.Label` |
| `ps:form-order` | `EffectiveFormFields(view)`（form.go:4-20，源自 `Groups`/`Blocks`/`Fields`） | 重排**已存在**的 `Page.Fields` |
| `ps:blocks` | `MaterializeBlocks(view)`（form.go:23-32，源自 `Groups` 或 `Blocks`） | **新增** `Page.Blocks []PageBlock` |
| `ps:overlay` | — | 不在本次范围（预置登记） |
| `ps:interaction` | — | 不在本次范围（预置登记） |

`presentation` 包已经把 prespec 全部 re-export（`internal/presentation/spec.go:31-36` 别名：`Spec/View/FieldGroup/BlockSpec/IncludeEntry/ColSpec`），v2 投影器可直接复用而**无需新依赖**。

---

## 3. v1 参照实现：PS 源字段 → tir 目标字段对照表

`internal/presentation/spec.go`：
- `Project(frontend *tir.Frontend, spec *Spec)` :341 —— 校验后遍历 `spec.Views`，命中 view 后按 `page.Kind` 分派：list→`projectListColumns`（:413）、form 且 `EffectiveFormFields` 非空→`projectForm`（:415）。
- `projectListColumns(page *tir.Page, view *View)` :425
- `projectForm(page *tir.Page, view *View)` :458
- `findView` :486；`cellExpr` 在 :439 调用，`formatParts` 在 :497、`formatRe` 在 :495。

### 3.1 对照表（即 v2 接线的规格）

| PS 源 | v1 行为（行号） | tir 目标字段 |
|---|---|---|
| `ColSpec{Kd=compose}.Name` | :433 | `PageCol.Name`（新建） |
| `…Label` | :434 | `PageCol.Label` |
| — | :435 | `PageCol.Type = "compose"`（**字面量**） |
| `…Format` | :436 | `PageCol.Format` |
| `…Parts` | :437 | `PageCol.Parts` |
| `…Emphasis` | :438 | `PageCol.Emphasis` |
| `Format+Parts` | :439 `cellExpr(cs.Format, cs.Parts)` | `PageCol.CellExpr`（生成 JS 表达式） |
| — | :440-443 | `PageCol.Source`（provenance，v2 无 Source 字段→跳过） |
| 普通列 `Label` | :447-450 | 覆盖已有 `PageCol.Label` |
| 普通列 `Emphasis` | :451-453 | 覆盖已有 `PageCol.Emphasis` |
| `EffectiveFormFields(view)` | :463-468 | 重排 `Page.Fields`（按 view 序，缺失者丢） |
| `MaterializeBlocks(view)` | :470-483 | `Page.Blocks`（无块则 `nil`） |

### 3.2 生成器可直接复用

`cellExpr`/`formatParts`/`formatRe`（spec.go:495-500+）是纯字符串函数，与 tir 类型无关，v2 投影器可直接调用同包内的这两个函数（若新投影器与 `Project` 同包 `presentation`，则**零拷贝**）。

---

## 4. v2 模板消费点

### 4.1 模板数据适配器（先看）

- v2 渲染管线在 `internal/render/v2/`，前端数据在 `internal/render/v2/context_frontend.go`：
  - 视图结构 `ListColumnView` 定义在 :158；
  - `tir2.Page.Columns → ctx.Columns` 映射在 **:556-560**，目前**只搬运 `{Name,Label,Type}`**。
  - ⚠️ 未在该文件见到 Blocks/blocks 相关映射（grep 零命中）→ form 页块数据在 v2 侧**无适配点**。
- v1 侧适配器在 `internal/render/pipeline/crud_frontend.go`：`formPageData.HasBlocks/Blocks` :38-39；构建于 :243-267（读 `form.Blocks`，即 `tir.Page.Blocks`）。

### 4.2 需要改的 v2 模板

| 文件 | 现状（行号） | 需要 |
|---|---|---|
| `templates/vue.v2/overlays/list.vue.jet` | :22-23 只渲染 `colKey`+`title`（+address cell） | 补 `Emphasis`（className）与 `CellExpr`（cell 函数） |
| `templates/vue-cap.v2/overlays/list.vue.jet` | :18-19 同上 | 同上 |
| `templates/vue.v2/overlays/form.vue.jet` | 无 `HasBlocks`/`Blocks` | **新增** blocks 段 |
| `templates/vue-cap.v2/overlays/form.vue.jet` | 无 `HasBlocks`/`Blocks` | **新增** blocks 段 |

**v1 参照**（可直接照抄的渲染片段）：
- `templates/vue/overlays/list.vue.jet:12-13` —— `{{ if .Emphasis }}, className: 'em-{{ .Emphasis }}'{{ end }}{{ if .CellExpr }}, cell: (...) => h('span', {{ .CellExpr }}){{ end }}`
- `templates/vue/overlays/form.vue.jet:84-86` 与 `templates/vue-cap/overlays/form.vue.jet:94-96` —— `{{ if .HasBlocks }}…{{ range .Blocks }}`

### 4.3 后端模板

`templates/laravel.v2/overlays/methods/list.php.jet` 与 `templates/gin.v2/overlays/methods/list.jet` 只渲染 `SearchColumns` / filter 物理列（前者 :4-39，后者 :18/:43），**不渲染展示列** → compose/emphasis/label 属前端展示层，**这两个模板无需改**（⚠️ 需实现批复验：确认无展示列渲染路径）。

### 4.4 适配器必改

`internal/render/v2/context_frontend.go:158` 的 `ListColumnView` 需扩为 `{Name,Label,Type,Format,Parts,Emphasis,CellExpr}`，:560 的映射需同步搬运；form 页需新增 `HasBlocks/Blocks []…`（对齐 `crud_frontend.go:38-39`）。**否则模板即使改了也拿不到数据。**

---

## 5. 🔴 必须被推翻的门禁与断言

### 5.1 关于「pending 精确计数 = 15」的纠正（重要）

`internal/compile/capabilities_probe_test.go`：
- `wantProbePending` 定义 **:53-69**，恰 **15 条**；断言在 **:91-98**（长度 + 逐条相等）。
- 但这 15 条**全部是后端 pending**（`dp:*` / `field-security:storage` / `pattern:*` / `validation:legacy-expressions`），**不含任何 `ps:*`**。文件注释 :37-52 明写：ps: 条目只登记在 `Frontend.Pending`，后端列表**刻意不受其影响**；若有人误把 ps: 挪到后端，本测试变红是**预期告警**。

**结论：移植 5 条后该测试的计数仍是 15，名单不变，⛔ 不要改。** 任务书里「该测试含七条 ps:* 名单」是**误判**——七条名字只出现在 :40-41 的注释里，不在断言列表中。真正钉住七条名单的是下面 5.2/5.3。

### 5.2 前端 pending 名单的两处 containment 断言（需收缩）

| 文件:行号 | 断言 | 移植 5 条后应变为 |
|---|---|---|
| `internal/compile/v2_ir_test.go:94-102` | 前端 IR **必须含** 7 条 ps:（:96-97） | 收缩为**只剩** `ps:interaction`、`ps:overlay` |
| `internal/compile/v2_ir_test.go:107-113` | 后端 IR **不得含** 任一条 ps: | **保持**（语义不变） |
| `internal/conformance/v2_conformance_golden_test.go:177-189` | `psPending` 7 条，前端必含、后端必不含 | `psPending` 收缩为 2 条（:178-179） |
| `internal/lower/lower.go:226-234` | 七条字面量 | 收缩为 2 条（按批逐条删，见 §6） |
| `internal/lower/lower.go:168-225`、`internal/compile/capabilities_probe_test.go:40-41`、`v2_conformance_golden_test.go:170-175`、`presentation_x6_ps_independence_test.go:36-42`、`runner.go:738-746` | 注释解释 | 随对应能力落地同步改写（否则「注释说谎」） |

### 5.3 PS-blind 断言 `TestPresentationX6V2ReadsPS`（必须替换，非删除）

`internal/conformance/presentation_x6_ps_independence_test.go`：
- 函数 :56；分两段 staging（withPS :63-66 / withoutPS :67-73）。
- **关键断言（现 PS-blind）** :80-85：
  ```go
  if a, b := runV2Artifact(t, withPS, "frontend.ir.v2.yaml"), runV2Artifact(t, withoutPS, "frontend.ir.v2.yaml"); a != b {
      t.Error("v2 frontend.ir.v2.yaml changed when presentation.yaml was present: ... invalidates the basis for the ps:* pending entries ...")
  }
  ```
  → **应替换为「v2 前端 IR 随 PS 变化」的等价断言**，即：
  ```go
  if a, b := …; a == b {
      t.Error("v2 frontend.ir.v2.yaml did NOT change when presentation.yaml was present: the X6 frontend projection (compose column / emphasis / label override / form order / blocks) has stopped reaching the IR (or was never wired)")
  }
  ```
  失败信息方向整体反转，但**保留断言对象与 staging 结构**（同一对运行、同一 artifact）。
- **不要动的三段**（仍为真）：
  - :93-103 `data.projection.yaml` + `backend.ir.v2.yaml` 对 x6 仍 PS-不敏感（该 fixture views 授予全集）；
  - :109-115 v1 frontend 随 PS 变；
  - :119-125 v1 backend 不随 PS 变。
- 头注释 :14-55 需重写（原理由「v2 前端 PS-blind」已失效）。⚠️ 注意：`x6.frontend_projection`（`runner.go:747-752`）**仍跑 v1**——它比较的是 v1 golden，本批不动；GAP-011 的关闭是**可选后续**（见 §6.4）。

### 5.4 v2 golden 重生成范围

| golden | 数量 | 触发环境变量 | regress.sh 支持 |
|---|---|---|---|
| `internal/compile/testdata/v2ir/**/frontend.ir.v2.yaml` | **10**（conformance-level1-quote-to-cash / level2-lifecycle / level2-unit-conversion / presentation-x6 / crm / led-erp / led-erp-full / lookup-demo / procurement / quote-to-cash） | `S3A3_REGEN_V2IR=1`（`v2_ir_test.go:40`） | ✅ `regress.sh regen v2ir`（脚本 :290，只跑 `./internal/compile/...`） |
| `internal/lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml` | **1** | `R17_REGEN_PS_NARROW=1`（`ps_narrow_list_columns_golden_test.go:70`） | ❌ **regress.sh 不覆盖**（`all` 亦不含），须手跑 |
| `internal/conformance` 的 3 个 conformance-* golden | 已含在 10 中 | `R9B1_REGEN_V2CONF=1`（`v2_conformance_golden_test.go:44/128`） | ❌ 须手跑（或与 S3A3 同批） |

**变化来源两层**：
1. **pending 列表**：`lower.go:226-234` 是无条件的 → 10 个 compile golden **全部**变化（每条被移走的 ps: 从 `pending:` 段消失），即使该 fixture 无 PS。
2. **新投影字段**：仅 **PS-bearing** fixture 的 `frontend.ir.v2.yaml` 会额外出现 compose 列 / emphasis / label / form 序 / blocks。已知 `conformance-presentation-x6` 与 `crm` 的输入带 `presentation.yaml`（⚠️ crm 需复验，见 §7）。
3. ⚠️ **可能的第三层**：`data.projection.yaml` 的 `wire` 段若因 compose 列进入 `wire.listRowFields` 而变化（见 §6.2），则对应 DP golden 也变——须在实现批复验。

**regen 命令建议**：
```
S3A3_REGEN_V2IR=1 R9B1_REGEN_V2CONF=1 R17_REGEN_PS_NARROW=1 go test -count=1 ./internal/compile/... ./internal/lower/... ./internal/conformance/...
```
（或 `./regress.sh regen v2ir` + 两条手跑环境变量。）

---

## 6. 最小可交付切片与落地顺序

### 6.1 耦合分析

- **共享**（一次性基础设施）：新投影器 `ProjectV2`、调用点、`presentation_x6_ps_independence_test.go:80-85` 反转、注释改写。
- **独立可拆**：five 能力互相不依赖，但 `ps:emphasis` 与 `ps:compose` 共享「给 `tir2.PageCol` 加字段 → golden 字段位变化」这一动作；`ps:label`/`ps:form-order` 零新增字段。
- **独占风险**：`ps:compose` 是**唯一**会触碰 `wire.listRowFields` 的能力（见 6.2）。

### 6.2 compose 列的 wire 风险（关键）

`internal/projection/wire/wire.go`：
- `listRowFields(page *tir2.Page, …)` :385；
- **遍历 `page.Columns`** :407；对每个列名在 `fields`(存储字段) 里查（:408），查不到再按 `dp.ListKeys` 前缀匹配（:413-421），都不中则 **:422-424 报错** `"column %q matches no key …"`。

v1 `projectListColumns` 会把 compose 列 append 进 `Page.Columns`（spec.go:432-444），其 `Name`（如 `identity`）**不是**实体字段、也无 `prefix_` 键 → 若原样移植，`wire.Wire` 会在 :939（compile.go:339）失败。

**必须的伴随改动**（把 compose 列的行消费显式定义为它的 `Parts`）：
在 `wire.go:407` 的循环内，对 `col.Type == "compose"` 走分支：遍历 `col.Parts`，用 `fields[name]` 取字段并按 :430/:433-440 的既有规则 add 其 wire 键（reference 取裸 id，money/quantity 取卫星键），**复用 `responseKeys`**。若 `col.Type=="compose"` 但某 part 无字段/键 → 报错。

⚠️ 这会让 x6 的 `data.projection.yaml` wire 段可能变化（parts=[name] ⊆ ListKeys 应不新增键，故**大概率不变**，但须实测确认）。

### 6.3 建议落地顺序（风险从低到高）

**Batch R49-A（首批，最低风险）**：`ps:label` + `ps:form-order`
- 范围：新 `ProjectV2`（只含 label 覆盖 + `EffectiveFormFields` 重排）；compile.go 接线；`lower.go` 删这两条 pending；反转 `presentation_x6_ps_independence_test.go:80-85`；收缩 `v2_ir_test.go:96-97`、`v2_conformance_golden_test.go:178-179`；regen。
- 为什么先做：**零新增字段、零模板改动、零 wire 影响**，却能一次性打通「投影钩子 + 门禁反转 + golden regen」全链路。
- 验收判据：
  1. `S3A3_REGEN_V2IR=1` 后 x6 的 form `fields` 顺序 == PS `groups.fields` 序，且某列 `label` == PS 覆盖值；
  2. `TestPresentationX6V2ReadsPS` **反转后通过**（with/without PS 前端 IR **不等**）；
  3. `data.projection.yaml`/`backend.ir.v2.yaml` 对 x6 **不变**（:93-103 仍绿）；
  4. 10 个 compile golden 的 `pending:` 段只剩 `dp:l1 dp:l4 ps:interaction ps:overlay`。

**Batch R49-B**：`ps:emphasis` —— 给 `tir2.PageCol` 加 `Emphasis`（tir2/frontend.go:61-66 尾部）+ 普通列 emphasis 覆盖 + 模板 `list.vue.jet`(v2/cap) 渲染 className + 适配器 :158/:560 + 删 pending + regen。零 wire 影响。

**Batch R49-C**：`ps:blocks` —— 新增 `tir2.PageBlock` + `Page.Blocks` + `MaterializeBlocks` 投影 + v2 form 模板新增 Blocks 段 + 适配器加 `HasBlocks/Blocks` + 删 pending + regen。零 wire 影响（Blocks 不进 Columns）。

**Batch R49-D（最后，最高风险）**：`ps:compose` —— 加 `Format/Parts/CellExpr` + append compose 列 + **改 `wire.go:407-425`** + 模板 CellExpr 渲染 + 删 pending + regen（含 DP golden 复验）。

**收官（可选）**：`runner.go:747-752` 将 `x6.frontend_projection` 迁到 v2（关 GAP-011）——独立决策，不阻塞 A–D。

---

## 7. 未覆盖 / 不可判定项（如实列出）

1. **`examples/crm` 的 v2 fixture 是否带 PS、是否复用 `internal/compile/testdata/v2ir/crm` golden**：未核验（影响 crm golden 是否新增投影字段）。⚠️ 需实现批复验。
2. **`data.projection.yaml` golden 是否因 compose 的 wire 改动而变化**：未实测（本批禁跑 test）。理论上是「parts ⊆ ListKeys ⇒ 不变」，但未证。
3. **comment blocks 的完整清单**：我核验了 `lower.go:168-225`、`capabilities_probe_test.go:37-52`、`v2_conformance_golden_test.go:170-175`、`presentation_x6_ps_independence_test.go:14-55`、`runner.go:738-746`；其余零散提及 `ps:*` 的文档（`PROGRESS.md`、`reports/R12 R17 R45`）属文档同步，非门禁。
4. **`internal/render/v2/context_frontend.go` 是否还有第二个 form 构建点**：我只 grep 到 :158/:556-560 的 Columns 映射，**未逐行读完该文件**（>560 行）。⚠️ 实现批须确认 form 页在 v2 侧的完整适配链。
5. **laravel.v2 / gin.v2 是否有展示列渲染路径**：`list.php.jet`/`list.jet` 只见到 search/filter 物理列；**未穷尽**，需实现批确认「compose/emphasis 只影响 vue」。
6. **`ProjectV2` 的校验语义**：v1 `Project`（spec.go:341-419）会做 PRES-002/003 引用校验；v2 侧 R18 已是 build-fatal 门禁（compile.go:303-310），故 v2 投影器**可只做投影不重复校验**——此为**设计选择**，非确证最优。
7. **`PageBlock` 的 yaml `fields` tag 是否 `omitempty`**：v1 是 `Fields []string \`yaml:"fields"\``（无 omitempty，tir.go:355）；v2 若逐字镜像，空块会输出 `fields: []`，与 v1 golden 一致——建议逐字镜像但需实现批确认。
8. **工具调用已用 ~29 次**（上限 40），未再展开 `internal/render/v2/context_frontend.go` 全文与 `examples/crm` 输入核验。

---

## 附：本报告核验过的关键锚点（HEAD=45bf81d）

- tir2：`frontend.go:6/22/42/43/61/62/63/65`；全 tir2 无 `PageBlock`。
- tir：`types.go:319/326/328/337/338/339/340/343/344/345/346/350-355`。
- prespec：`types.go:19/26/27/28/29/74/81/109-115`；`form.go:4/23`。
- presentation：`spec.go:31-36/335/337/341/413/415/425/432-453/458/463-483/486/495-497`。
- lower：`lower.go:81/168-225/226-235`；`frontend.go:13/50/67-87`。
- compile：`compile.go:303/313-317/322/339`；v1 路径 `:639`。
- wire：`wire.go:385/407/408/413-424/430-440`。
- 门禁：`capabilities_probe_test.go:53-69/91-98`；`v2_ir_test.go:40/94-102/107-113`；`v2_conformance_golden_test.go:44/128/177-189`；`presentation_x6_ps_independence_test.go:56/80-85/93-103/109-125`；`runner.go:738-752`。
- 模板：`vue/overlays/list.vue.jet:12-13`；`vue/overlays/form.vue.jet:84-86`；`vue-cap/overlays/form.vue.jet:94-96`；`vue.v2/overlays/list.vue.jet:22-23`；`vue-cap.v2/overlays/list.vue.jet:18-19`。
- 适配器：`render/v2/context_frontend.go:158/556-560`；`render/pipeline/crud_frontend.go:38-39/243-267`。
- regen：`regress.sh:290/291`；`lower/ps_narrow_list_columns_golden_test.go:70`。
