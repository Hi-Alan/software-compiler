# S6a — 呈现与交互（本批：labels 派生时机重构 + 行级命令/selection 绑定 UI + 呈现形状断言）

日期：2026-10-10。执行批次：S6a 首批（理论阶段 A 与 interact/layout/blocks 三批代码均**未**在本批内，见 §6）。

派发要点共 5 项，本批闭合 3 项，2 项因需越界文件**停下报 lead 裁决**（§6），不静默遗漏、不把失败降级为告警。

---

## 1. 改动清单

### 1.1 labels 派生时机重构（派发要点 2，登记欠账）

**根因（实测复核）**：`frontAction` 在**通用前端上下文派生**里调 `resolveFragment("labels", "export", …)`。该派生被 vue.v2 与 vue-cap.v2 共用，而 vue-cap 的 `list.vue.jet` 根本不引用 `.CollectionActions` ⇒ 一个不挂载动作入口的 target 也被要求声明 `labels`。实测证据：删掉 vue-cap 的 `labels:` 后 `TestCrmCapOnceAbiGolden` 红 —— `v2 vue-cap render: entity Visit: export action export: overlays/registry.yaml: labels.export is not registered`。

**修法**：挂载点归 target 声明，机制留在编译器。

| 文件 | 改动 |
|---|---|
| `internal/render/v2/registry.go` | 新增 `action_mounts` 闭集 `ActionMountPoints = {collection, row}`、`OverlayRegistry.ActionMounts` 字段、加载期闭集校验、`(*OverlayRegistry).Mounts(point)` |
| `internal/render/v2/context_frontend_action.go` | `FrontActionView` 增 `LabelKey`；`frontAction` **不再**解析 label（改为只记 key），并去掉不再需要的 `*Renderer` 参数；`frontActions` / `frontEntityActions` 同步去参 |
| `internal/render/v2/context_frontend.go` | `frontActions` 仍在每个 target 上跑（kind 闭集校验不能因不挂载而失效），但**挂载**与 **label 解析**都挪进 `buildListPageContext` 的挂载点，受 `r.Registry.Mounts(MountCollection)` 门控 |
| `templates/vue.v2/overlays/registry.yaml` | 声明 `action_mounts: [collection, row]` |
| `templates/vue-cap.v2/overlays/registry.yaml` | **删除** `labels:` 那 4 行（B-5 的已披露例外就此清偿） |

约定/机制划分：`action_mounts` 是 target 词汇表（换个 target 变），"挂载点才要求词汇"是编译器机制；`action_mounts` 未知取值在 `LoadRegistry` 硬失败（闭集纪律）。

### 1.2 行级命令 / selection 绑定的 UI（派发要点 3，B-5 遗留未完成项 2）

| 文件 | 改动 |
|---|---|
| `internal/render/v2/context_frontend_action.go` | 新增 `selectionParam`（取 `from: selection` 的 binding param）、`rowPayload`（行可填充的请求键，绑定顺序）、`FrontPayloadEntry`、`frontRowCommands`；`FrontActionView` 增 `SelectionParam` / `RowPayload` |
| `internal/render/v2/context_frontend.go` | `FrontendPageContext` 增 `RowCommands` / `HasSelection`；`row` 挂载点门控行级入口，行级入口存在时 `RowOps` 为真 |
| `templates/vue.v2/overlays/list.vue.jet` | 选择列（`colKey: 'row-select', type: 'multiple'`）+ `selectedRowKeys` + `onSelectChange`；selection-bound 命令的批量按钮（空选禁用）与处理器（`{ <param>: selectedRowKeys.value }`）；行级入口链接与处理器（`{ <param>: [row.id], <field>: row.<field> }`）；表格 `:selected-row-keys` / `@select-change` |

语义（不是"各挂一套"）：L4 的 command 路由是**集合级**的（RFC-0020 §4.3），所以行级命令 = 同一条批量命令带**单元素行集** `[row.id]`，不是新拼一条路由。

**行级入口的挂载判据**（写进 `rowPayload`）：`selection` → `[row.id]`；`body` 且带 `field` → `row.<field>`；`subject` → 客户端不发（服务端事实）；`body` 无 `field`（自由输入）或 `path`（command 路由无 `:id` 段）→ **整条不可行级挂载**。理由：页面没有的值不发明；批量入口照常挂载（行集本身就是 ring 6 binding_complete 要的东西）。

### 1.3 呈现形状断言（派发要点 4，v1 前端 grep 残余语义迁移）

新增 `internal/render/v2/context_frontend_shape_test.go`：在**真实 vue-tdesign 产物**上断言

- `TestRenderFrontendListColumnsAreTheDeclaredShape`：每个声明列产出 `colKey`/`title`，且按**声明顺序**；删掉声明的列即从产物消失。
- `TestRenderFrontendAddressColumnJoinsTheDeclaredPlanes`：address 列的 cell 是六平面 join（`_line1…_postal_code`，不多不少）；同名字段声明为 `string` 时**不得**带 join。

为什么落 Go 测试而不是 presentation.x6：`negativepatch.go` 只有 `absent_frontend_mentions`，没有 `expect_frontend_artifact_contains`，而该文件在本批禁改（§6.3）。

### 1.4 测试（均在归属内）

`internal/render/v2/context_frontend_action_test.go` 增 5 个测试、改 2 处既有断言（导出条目期望从 `Label:"导出"` 改为 `LabelKey:"export"`）；
`internal/render/v2/pipeline_frontend_test.go` **仅**给合成 target 的 registry 常量补 4 行 `action_mounts`（否则该 fixture 不挂载任何入口，既有的"缺 label 必须失败"测试会退化成空跑）——这是本批唯一的非 `context_frontend*` 文件改动，属必需的 fixture 同步。

---

## 2. 验收输出（全部实跑，未用 `--level 2` 绕开）

| 命令 | 结果 |
|---|---|
| `regress.sh build` | ok |
| `go test -count=1 ./...` | **exit 0**（全量，含 `internal/render/v2` 与 `internal/conformance`） |
| `scc conformance --level all`（无扩展） | T0 **50 / 0 skipped** |
| `--extension wire.x6` | T0 **51 / 0** |
| `--extension reporting.x6` | T0 **79 / 0** |
| `--extension service.x6` | T0 **67 / 0** |
| `--extension presentation.x6` | T0 **77 / 0** |
| `--extension actions.x6` | T0 **74 / 0**、T1 **3 / 0**、T2 **13 / 0** |
| `regress.sh conformance actions.x6 presentation.x6 wire.x6 reporting.x6 service.x6` | **PASS**（聚合 T0 148 / T1 3 / T2 13，0 skipped） |
| `go test -count=1 -run TestCrmCapOnceAbiGolden ./internal/conformance/` | ok（vue-cap 已无 `labels:`） |
| 六样例前后产物 `diff -rq` | **0 文件差异**（crm / lookup-demo / quote-to-cash / procurement / led-erp / led-erp-full，含 manifest） |

两条需要点名的读数：

- **service.x6 是 67，不是派发单上的 66** —— 用 `git archive HEAD` 编出的改动前副本实测**同为 67**，故 +1 不是本批引入（service.x6 只编译后端，本批不动后端面）。派发单的 66 应是更早的状态。
- **actions.x6 的 T1 3 条里含 `t1.action_verify.actions.vue-tdesign.typecheck_and_build`，本轮实跑通过** ⇒ 带选择列 / `selectedRowKeys` / 批量载荷的产物真的过了 npm typecheck + build。派发单登记的 `@vue/language-core` 环境故障**本轮未复现**（两次独立运行均绿）；若它复现，该检查会红而不是静默跳过，故本次不需要标"未验证/环境阻塞"。

---

## 3. golden 漂移与前后产物归因

`git status --short` 中**无** `testdata/`、`goldens/`、`conformance/**/expected/` 条目 ⇒ **零 golden 漂移**。

产物归因取法：`git archive HEAD` 解到 `/tmp/s6a-pre`，用其**自带模板树**编出"改前"产物（改动前的二进制读不懂新 registry 字段，会硬失败——这正是闭集纪律的表现），再与改动后逐文件 `diff -rq`。

| 样例 | 差异文件 | 归因 |
|---|---|---|
| crm / lookup-demo / quote-to-cash / procurement / led-erp / led-erp-full | **0** | 六个样例均无 `selection` 绑定 ⇒ 选择列与批量载荷都不落；`action_mounts` 补齐后 vue.v2 的挂载集合与改前一致 |
| `conformance/extensions/actions.x6` 的 `Order` | `frontend/src/views/OrderList.vue` 一处 | `archive_orders` 带 `rows: selection` ⇒ 新增选择列、`selectedRowKeys`、`onSelectChange`、按钮空选禁用、载荷从 `commandOrderArchiveOrders()` 变为 `commandOrderArchiveOrders({ rows: selectedRowKeys.value })`。**行级入口未挂载**（该命令另有 `note` 的 `body` 绑定无 `field`，行填不出） |

一次自查修正：初版把 `<t-table>` 写成 `{{- if }}…{{- else }}…{{- end }}` 两个整行分支，`{{-` 吃掉前一行的缩进与换行，导致**六个样例全部多一行空白差异**。已改回单行内 `{{ if .HasSelection }}` 内联属性，差异归零。

---

## 4. 负例与塞垃圾记录（先红后绿，全部实跑）

| # | 塞的垃圾 | 结果 |
|---|---|---|
| 1 | 删 vue-cap `labels:`（重构前） | `TestCrmCapOnceAbiGolden` **RED**（`labels.export is not registered`）→ 重构后同一删法 **GREEN** ⇒ 欠账确已清偿 |
| 2 | 模板里把 `{ .SelectionParam }: selectedRowKeys.value` 改成 `: []` | `TestRenderFrontendSelectionBoundCommandMountsABatchEntry` + `TestRenderFrontendRowCommandSendsTheRowAsAOneElementSelection` **RED** → 恢复 **GREEN** |
| 3 | 模板里把列标题键 `title:` 改成 `titleText:` | `TestRenderFrontendListColumnsAreTheDeclaredShape` **RED**（两条列断言同时报缺失）→ 恢复 **GREEN** |
| 4 | 合成 target registry 去掉 `action_mounts`，同时去掉 `labels:` | 编译**成功**（不挂载 ⇒ 不欠词汇）；恢复 `action_mounts`、保留无 `labels:` ⇒ 编译**失败**且信息含 `labels.export` ⇒ 挂载点确实是"要求词汇"的那个开关，不是删掉一条检查 |
| 5 | `action_mounts` 写 `ghost` | `LoadRegistry` **RED**（闭集外取值硬失败） |
| 6 | 行级入口的两种不可行绑定（`body` 无 field / `path`） | 断言 `onRowCommandQuoteArchive` **不得出现**，且批量入口**必须仍在** ⇒ 两头都不是空断言 |

另：无 `selection` 绑定的命令（fixture 的 `import_lines`）⇒ 产物**不得**出现 `row-select` / `selectedRowKeys`（同一测试内的反向半边）。

---

## 5. labels 派生时机重构是否达成

**达成。** 判据是派发里给的"若移除后仍红，说明重构没到位"：

- 重构**前**：删 vue-cap 的 `labels:` → `TestCrmCapOnceAbiGolden` 红。
- 重构**后**：vue-cap 的 `labels:` 已删除并落盘，该测试绿；六个样例 + actions.x6 全量编译绿。

而且没有用"降级"换取：vue.v2 声明了 `collection` 挂载点，缺 `labels.export` **仍然硬失败**（actions.x6 的 `v2.action_label_is_target_vocabulary` 反向机制在每次运行时都跑一遍篡改树，篡改未命中原文直接报错），所以保护没有变弱，只是不再向不挂载的 target 收税。

---

## 6. 未完成项（显式 pending，均已按纪律停下报 lead）

| # | 项 | 阻塞原因（越界文件） |
|---|---|---|
| 6.1 | **dashboard 呈现**（T12b §6 pending：stat-bar / breakdown / filter-bar 挂载、PRES-059） | PS 视图种类闭集实测只有 `list\|form`（`internal/prespec/types.go:15`、`internal/presentation/spec.go:86`）；且 **PS 只在 v1 管线被消费** —— `runV2`（`internal/compile/compile.go:239` 起）全程不读 `presentation.yaml`，`presentation.Project` 取的是 v1 `tir.FrontendIR`。落地需动 `internal/prespec/**`、`internal/presentation/spec.go`、`internal/compile/compile.go`、`internal/tir2/**` |
| 6.2 | **PAT-WARN-004 / PAT-WARN-005 / KERN-026**（WRN-005/006/007 等价物） | 实测 `internal/diagnostic/codes.go` 对这三个号**零命中**（全库仅 code-mapping.md §4.14 有三行映射）。三个触发面还分别依赖：PS blocks/filter-bar（同 6.1，v2 无 PS）、"读响应无人消费的键"（`internal/projection/**`，本批禁改）、service filter 命中 `write_only`（`internal/bir/actions.go`，本批禁改）。⇒ 需授权 `internal/diagnostic/codes.go` + 对应触发层 |
| 6.3 | 呈现形状断言进 `presentation.x6` | `negativepatch.go` 只有 `absent_frontend_mentions`，无 `expect_frontend_artifact_contains`；该文件本批禁改 |
| 6.4 | S6a 阶段 A（理论修订）与批次 1–3（interact / layout / blocks） | 派发未包含；且依赖 6.1 的"PS 接入 v2"这一整块（管线顺序 `PS Load → Interaction Expand → DP Derive → …`，PS 现在根本不在 v2 管线里） |

---

## 7. 发现（任务外，未修）

1. **PS（presentation.yaml）在 v2 管线里完全不被消费**（见 6.1）。这意味着 `presentation.x6` 目前是一套 **v1 侧**扩展：它的 golden 走 `compile.Normalize/Check/LowerOnly/ProjectionOnly`，而 `runV2` 从不动 PS。任何"呈现"能力（emphasis、compose 列、blocks、dashboard）在 v2 侧目前都不存在——`list.vue.jet` 里的 `.em-*` 样式类已定义但**没有任何产物引用**（v1 的 emphasis 语义在 v2 未落）。
2. **`action_mounts` 是一个"先有鸡还是先有蛋"的妥协**：理想形态是编译器从 target 的模板读出它挂载什么，但模板是文本，读模板等于把约定塞回编译器。当前形态（target 显式声明挂载点）是词汇表侧的最小解，代价是 target 多一处可能与模板不同步的声明——已用 `TestActionMountPointIsWhatDemandsTheLabelVocabulary` 把"声明了就要求词汇"钉住，但"声明了 `row` 而模板没有 ops 列"这类不同步**没有**护栏。
3. **`/tmp/scc-regress/` 是多 agent 共享路径**（`scc` 二进制与 `conformance.log` 同名），并发跑一致性时会互相覆盖日志、也可能读到对方刚重建的二进制。本批有两次读数因此不可信，最终数字以 §7 末次独占复跑为准。
4. **改动前的二进制读不懂新 registry 字段**（`KnownFields(true)` ⇒ `field action_mounts not found` 硬失败）。这是刻意的闭集纪律，但意味着"改前/改后产物对比"必须用改前的**整棵模板树**，不能只换二进制。

---

## 8. 停止条件核查

- 派发要点与必读文档无矛盾。
- 需改动禁改文件时已停下并发消息给 lead（6.1 / 6.2 / 6.3），未越界。
- 同一失败尝试两次无进展：无（两处首轮失败分别是 Jet `range $i` 语法与 `{{-` 吃空白，各一次定位即修）。
