# T1 — C 批改名影响面地图（只读侦察）

> 侦察性质：**只读**。本报告不修改、不重命名、不删除任何文件；不运行任何破坏性命令；不提交。
> 仓库：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
> 背景已读：`docs/planning/integrate-sc-mini/tasks/S3d-pipeline-cutover.md`、`PROGRESS.md`（§0 A/B/C 定义、§85 B 批收口）、`R44-s3d-gate-dossier.md`、`R45-tir-scope.md`、`R55-delete-prec.md`、`S3d-cutover-plan.md`。
> 兄弟会话在途约束：**不碰 `internal/conformance/targetlayer.go`**。

---

## 0. 摘要（headline）

| 指标 | 数值 | 说明 |
|---|---|---|
| (a) 引用 `internal/tir2` 的 Go 文件 | **62** | 其中 **56** 为 import 站点；**6** 仅注释/字符串（不 import）；另 `internal/tir2` 自身 8 文件（含 `package tir2` 声明） |
| (b) 含 `.v2` 的 IR 产物文件名 | **27** | 22 个 `*.ir.v2.yaml` 测试 golden + 5 个 `target.v2.yaml`；外加 **5 个 `*.v2` 模板目录** |
| (c) 符号级改名数 | **612** | 612 处 `tir2.` 用法 + **8** 处 `package tir2` 声明；C 批验收要求 Go 内 `tir2` 零命中（`S3d.md` 验收），故必须全部改为 `tir` |

---

## 1. 改名地图（旧 → 新 + 计数）

### 1.1 包路径 `internal/tir2` → `internal/tir`
- **import 站点：56 个 Go 文件**（精确 import 串 `"github.com/Alan/SoftwareCompiler/internal/tir2"`）。
- **仅注释/字符串引用（不 import）：6 个** —— `internal/tir2/tir2.go`（:14 注释）、`cmd/scc/main.go`（:239 注释，⚠️ main.go **不 import tir2**）、`internal/conformance/closedset.go`（:34 注释）、`internal/conformance/action_vocab.go`（:51 注释）、`internal/render/v2/target.go`（:2 注释）、`internal/tir2/service.go`（:13 注释路径）。
- **`internal/tir2` 包自身文件（8 个，全部含 `package tir2` 声明，须改 `package tir`）**：`spelling_test.go`、`composite.go`、`documentflow.go`、`reporting.go`、`service.go`、`endpoint.go`、`tir2.go`、`frontend.go`。

> 注：历史报告（R45 §6.1、S3d-cutover-plan.md:298）记 "47 文件"，已过时——当前为 **56** import 站点（更多消费包已接入）。

### 1.2 `.v2` 文件名 → 去 `.v2`
- `backend.ir.v2.yaml` → `backend.ir.yaml`
- `frontend.ir.v2.yaml` → `frontend.ir.yaml`
- `target.v2.yaml` → `target.yaml`
- 模板目录 `templates/<name>.v2` → `templates/<name>`

### 1.3 符号 `tir2.X` → `tir.X`
- **612 处** `tir2.` 前缀用法（跨 56+ 文件，含注释），必须全部改为 `tir.`。
- 代表文件：`internal/lower/endpoint.go`（44）、`internal/lower/reporting.go`（32）、`internal/lower/fields.go`（28）、`internal/lower/composite.go`（24）、`internal/render/v2/context.go`（24）、`internal/lower/lower.go`（18）、`internal/render/v2/pipeline_frontend_test.go`（20）、`internal/conformance/v2_conformance_golden_test.go`（20）。
- ⚠️ `internal/analytics/window.go`（:12-58 注释）与 `internal/capir/types.go`（:81 注释）中的 `tir2.Bound`/`tir2.Tree` 为注释，亦须随包改名更新。

### 1.4 「v2」命名后缀（**超出 C 批严格定义，建议单列或附带清理**）
C 批严格定义只含 `internal/tir2 → internal/tir` 与 `.v2` 文件后缀。以下「v2」命名**不在严格范围**，但验收 grep `S3d.md` 只查 `tir2|\.v2|pipeline v1`，**不会**强制改这些；是否清理需决策：

| 项 | 位置 | 是否改名建议 |
|---|---|---|
| `PipelineV2` 常量 + `runV2` | `internal/compile/compile.go`（:34 常量、:82-85、:239 `runV2` 定义）+ ~30 处 `compile.PipelineV2` 调用 | B 批删 v1 后已是唯一管线；可改名 `Pipeline`/`run`（机械，中等量）。**无歧义，风险低** |
| `ProjectV2` 函数 + 文件 `spec_v2.go` | `internal/presentation/spec_v2.go`（:50 `func ProjectV2`，文件名 `spec_v2.go`） | 可改名 `Project`/`spec.go`（presentation 内部，无歧义） |
| 测试文件名 `v2_*.go` / `*_v2_*.go` | `v2_ir_test.go`、`v2_authz_test.go`、`v2_relations_test.go`、`v2_ps_reference_test.go`、`v2_conformance_golden_test.go`、`closedset_v2_test.go`、`closedset_v2_authz_test.go`、`closedset_v2_mechanism_test.go` | 纯文件名，可批量去 `v2`（可选） |
| `internal/render/v2` 目录名 | `internal/render/v2/*` | **C 严格定义未要求**；但 `discover.go:29` 用 `.v2` 后缀发现模板目录，与模板改名强耦合（见 §6.3）。若 `internal/render` 槽位（v1 已删）要并名，需连同 discover 逻辑一起改 |

---

## 2. 按目录分组的 `internal/tir2` 引用清单（import 站点，56 文件）

| 目录 | 文件数 | 文件 |
|---|---|---|
| `internal/render/v2` | 27 | context.go, context_actions.go, context_cap_test.go, context_composite.go, context_documentflow.go, context_export.go, context_export_test.go, context_fragments.go, context_frontend.go, context_frontend_action_test.go, context_frontend_shape_test.go, context_query.go, context_reporting.go, context_reporting_join_test.go, context_reporting_test.go, context_service.go, context_service_test.go, onceabi.go, pipeline.go, pipeline_frontend_test.go, pipeline_frontend_realtemplate_test.go, pipeline_test.go, plain_list_query_test.go, composite_test.go, prohibited_target_test.go, validation_exception_import_test.go, action_controller_test.go |
| `internal/lower` | 16 | lower.go, endpoint.go, frontend.go, fields.go, reporting.go, documentflow.go, composite.go, service.go, authz.go, export.go, composite_test.go, export_test.go, get_keys_split_test.go, reporting_test.go, validation_prohibited_test.go, zero_consumption_test.go |
| `internal/conformance` | 5 | derived.go, derived_test.go, onceabi_test.go, v2_conformance_golden_test.go, action_vocab.go（注：action_vocab.go 仅注释引用，见 §1.1；closedset.go 仅注释） |
| `internal/projection/wire` | 4 | wire.go, wire_test.go, reporting_test.go, list_row_crosscheck_test.go |
| `internal/compile` | 5 | compile.go, v2_ir_test.go, v2_authz_test.go, v2_relations_test.go, frontend_routes_test.go |
| `internal/presentation` | 1 | spec_v2.go |
| `cmd/scc` | 0（仅注释 :239） | — |
| **合计** | **56** | — |

> 仅注释/字符串引用（不 import，6 个）：`internal/tir2/tir2.go`、`internal/tir2/service.go`、`cmd/scc/main.go`、`internal/conformance/closedset.go`、`internal/conformance/action_vocab.go`、`internal/render/v2/target.go`。

---

## 3. 含 `.v2` 的 IR 产物文件名清单（逐条 + 建议新名）

### 3.1 测试 golden（`internal/compile/testdata/v2ir/`）—— 20 个
每个样例目录含 `backend.ir.v2.yaml` + `frontend.ir.v2.yaml`，建议新名 `backend.ir.yaml` / `frontend.ir.yaml`：

| 目录 | 文件 |
|---|---|
| crm | backend.ir.v2.yaml, frontend.ir.v2.yaml |
| led-erp | backend.ir.v2.yaml, frontend.ir.v2.yaml |
| lookup-demo | backend.ir.v2.yaml, frontend.ir.v2.yaml |
| quote-to-cash | backend.ir.v2.yaml, frontend.ir.v2.yaml |
| procurement | backend.ir.v2.yaml, frontend.ir.v2.yaml |
| led-erp-full | backend.ir.v2.yaml, frontend.ir.v2.yaml |
| conformance-presentation-x6 | backend.ir.v2.yaml, frontend.ir.v2.yaml |
| conformance-level1-quote-to-cash | backend.ir.v2.yaml, frontend.ir.v2.yaml |
| conformance-level2-lifecycle | backend.ir.v2.yaml, frontend.ir.v2.yaml |
| conformance-level2-unit-conversion | backend.ir.v2.yaml, frontend.ir.v2.yaml |

### 3.2 测试 golden（`internal/lower/testdata/ps-narrow-list-columns/golden/`）—— 2 个
`backend.ir.v2.yaml`, `frontend.ir.v2.yaml` → 同上新名。

### 3.3 模板 manifest（`templates/<name>.v2/target.v2.yaml`）—— 5 个 + 5 目录
| 目录（旧） | 建议新目录 | manifest 新名 |
|---|---|---|
| templates/gin.v2 | templates/gin | target.yaml |
| templates/laravel.v2 | templates/laravel | target.yaml |
| templates/laravel-cap.v2 | templates/laravel-cap | target.yaml |
| templates/vue.v2 | templates/vue | target.yaml |
| templates/vue-cap.v2 | templates/vue-cap | target.yaml |

> ⚠️ `data.projection.yaml` 是 v2 artifact 但**无 `.v2` 后缀**（见 `v2Artifacts` 列表），C 批**不改名**；`capability.ir.yaml` 同理无 `.v2`。

---

## 4. 中央注册表 / `.v2` 硬编码清单（精确行号）

### 4.1 `v2Artifacts` 主注册表
- `internal/conformance/runner.go:1172` —— `var v2Artifacts = []string{"backend.ir.v2.yaml", "frontend.ir.v2.yaml", "data.projection.yaml"}`（**定义**）
- 使用点：`runner.go:433`、`runner.go:503`、`runner.go:573`、`runner.go:1259`、`runner.go:1260`、`runner.go:1268`

### 4.2 其它 artifact 列表副本（测试内联，须同步）
- `internal/conformance/v2_conformance_golden_test.go:65` —— `r9b1V2Artifacts = []string{...}`（**测试局部副本**）
- `internal/lower/ps_narrow_list_columns_golden_test.go:35` —— `psNarrowArtifacts = []string{...}`（**测试局部副本**）
- `internal/compile/v2_ir_test.go:86` 与 `:185` —— 内联 `[]string{"backend.ir.v2.yaml","frontend.ir.v2.yaml","data.projection.yaml"}`

### 4.3 内联文件名字符串（须逐个替换）
- `internal/conformance/runner.go:180,184,322,326,733,745`（`"backend.ir.v2.yaml"` / `"frontend.ir.v2.yaml"` 比较）
- `internal/conformance/presentation_x6_ps_independence_test.go:83,95`（同）
- `internal/compile/v2_relations_test.go:82,83`（`read("backend.ir.v2.yaml", ...)`）
- `internal/compile/frontend_routes_test.go:51`（`"ir/frontend.ir.v2.yaml"`）
- `internal/compile/compile_test.go:62`（`"ir/backend.ir.v2.yaml"`, `"ir/frontend.ir.v2.yaml"`，注意同列含无后缀的 `ir/capability.ir.yaml`）
- `internal/compile/compile.go:282,285` —— **写出点**：`writeYAML(filepath.Join(irDir, "backend.ir.v2.yaml"), ...)` / `"frontend.ir.v2.yaml"`（必须改，否则产物名不变）

### 4.4 `target.v2.yaml` manifest 名 + 模板目录 `.v2` 后缀（**关键耦合**）
- `internal/render/v2/target.go:60` —— `const manifestName = "target.v2.yaml"`（**必须改**）
- `internal/render/v2/discover.go:29` —— `strings.HasSuffix(d.Name(), ".v2")`（**必须改**：若模板目录去 `.v2`，此发现逻辑会漏掉全部 target；见 §6.3）
- `internal/conformance/action_vocab.go:141,455` —— `gateVocabGoBackend+".v2"` / `target+".v2"`（模板目录拼接，必须改）
- `internal/conformance/action_vocab.go` 测试 `:42` `tc.target+".v2"`；`internal/render/v2/action_vocab_test.go:282` `name+".v2"`；`go_test.go` 多处字面 `"gin.v2"`/`"laravel.v2"`
- `internal/conformance/targetlayer.go:27,155`（`"target.v2.yaml"`）—— ⛔ **不碰**（兄弟会话在途）；但此文件引用必须改，**需与兄弟会话协调**
- `internal/conformance/targetlayer_behavior_test.go:155`（`"target.v2.yaml"`）
- `internal/conformance/t2_target_filter_test.go:185`（`"target.v2.yaml"`）
- `internal/conformance/onceabi_test.go:84,299`（`"target.v2.yaml"`）

### 4.5 脚本层
- `scripts/acceptance.sh:33,243`（注释提及 `templates/*.v2` / `templates/laravel.v2/target.v2.yaml`）
- `scripts/lib/v2-acceptance-prepare.sh:7`（注释提及 `templates/laravel.v2/target.v2.yaml`）

---

## 5. 爆炸半径（blast radius）

### 5.1 必须同步改的 golden / 测试 / 代码（硬编码 `.v2` 路径）
- **写入侧**：`internal/compile/compile.go:282,285`（产物文件名）
- **发现侧（最高风险）**：`internal/render/v2/discover.go:29`、`internal/render/v2/target.go:60`
- **比对侧**：`internal/conformance/runner.go`（:180,184,322,326,433,503,573,733,745,1172,1259,1260,1268）、`internal/compile/v2_ir_test.go`（:86,146,163,172,185）、`internal/compile/v2_relations_test.go`（:82,83）、`internal/compile/frontend_routes_test.go:51`、`internal/compile/compile_test.go:62`、`internal/conformance/presentation_x6_ps_independence_test.go`（:83,95）、`internal/lower/ps_narrow_list_columns_golden_test.go`（:35,187,213）
- **模板目录拼接**：`internal/conformance/action_vocab.go`（:141,455）、其测试、`internal/render/v2/go_test.go`/`action_vocab_test.go` 字面量
- **manifest 写入**：`internal/conformance/onceabi_test.go`（:84,299）、`t2_target_filter_test.go:185`、`targetlayer_behavior_test.go:155`、⛔`targetlayer.go:155`（兄弟在途）

### 5.2 仅 import（机械替换，低风险）
56 个 import 站点（§2 列表）—— `go mod`/`gofmt -r`/`goimports` 可一次性替换 import 路径；若决定改 `package tir` 则连同 `tir2.`→`tir.` 一起工具化替换。

### 5.3 内嵌 v2 语义（需人工审，**不止机械替换**）
- `internal/render/v2/discover.go` 与 `target.go` 把 `.v2` 当作**目录/文件布局事实**而非仅命名约定；改名需同步改发现逻辑，否则渲染全部失效（R55-delete-prec.md:170 已预警）。
- `internal/compile/compile.go:280-290` 注释解释 `.v2` 后缀是为隔离 v1/v2 产物命名空间——v1 删除后该隔离理由消失，但命名空间机制本身（IR 目录 `ir/`）仍依赖写出的文件名。
- `ProjectV2`/`runV2`/`PipelineV2` 等语义性「v2」命名：改不改是策略选择，且影响 `compile_test.go` 等大量断言（§1.4）。

### 5.4 协调阻塞点
- ⛔ `internal/conformance/targetlayer.go`（:27,155）引用 `target.v2.yaml`，但被兄弟会话在途占用。**C 批执行前必须：①确认兄弟会话已合入/释放；②或将该文件的 `.v2` 引用改动作纳入同一 PR**。否则会产生编译/测试断裂。

---

## 6. 风险登记

| # | 风险 | 等级 | 说明 / 缓解 |
|---|---|---|---|
| R1 | `discover.go:29` 用 `.v2` 后缀发现模板目录，模板去 `.v2` 后全部 target 消失 | 🔴 高 | 必须同步改 discovery（改为无后缀或新标记）；单测 `go build` 不报，运行时/集成测试才暴露 |
| R2 | `target.go:60 manifestName` 与模板 `target.v2.yaml` 强耦合 | 🔴 高 | 文件名与常量须同时改 |
| R3 | `targetlayer.go` 在途占用（§5.4） | 🔴 高 | 协调兄弟会话；否则 C 批无法独立完成 |
| R4 | `package tir2` 是否一并改名 `tir` | 🟡 中 | 验收 `S3d.md` 要求 Go 内 `tir2` 零命中 → 必须改；工具化替换 612 处 + 8 声明 |
| R5 | `PipelineV2`/`runV2`/`ProjectV2`/`spec_v2.go` 等「v2」命名是否清理 | 🟡 中 | 超出 C 严格定义；建议单列批次，避免与改名纠缠 |
| R6 | `data.projection.yaml` / `capability.ir.yaml` 无 `.v2`，易误改名 | 🟢 低 | 明确不在 C 批改名范围 |
| R7 | 历史报告数字（R45「47 文件」）已过时 | 🟢 低 | 以本报告 56 import 站点为准 |
| R8 | `scripts/` 注释引用 `.v2` 模板路径 | 🟢 低 | 仅注释，不影响编译；顺手更新 |

---

## 7. 隔离 worktree 执行计划（未来 C 批）

> 全部在独立 worktree 进行；本侦察未执行任何此类操作。

**Stage-0 门禁（改前必绿）**
1. `go build ./...` 绿。
2. `go test ./internal/conformance/ -run TestPresentationExtensionSuite` 仍 **67/0**。
3. `go test ./internal/conformance/ -run 'TestValueGate.*'` 绿。
4. `git` 确认 worktree 基于 B 批已合主线的最新 `main`。

**Stage-1 包路径改名（`internal/tir2` → `internal/tir`）**
- 用 `git mv internal/tir2 internal/tir`；改 8 个文件的 `package tir2` → `package tir`。
- 全局替换 import 路径（`gofmt -r` / `goimports -w`）；同步 56 import 站点。
- 决定并执行 `tir2.`→`tir.`（612 处，工具化）。
- 更新注释/字符串中 `internal/tir2` 路径（§1.1 的 6 个）。

**Stage-2 `.v2` 文件改名**
- `git mv` 27 个文件（§3）；`git mv` 5 个模板目录去 `.v2`。
- 改写入侧 `compile.go:282,285`；改发现侧 `discover.go:29` + `target.go:60`；改所有比对/拼接点（§4.3/4.4）。

**Stage-3（可选，建议单列）「v2」命名清理**
- `PipelineV2`→`Pipeline`、`runV2`→`run`、`ProjectV2`→`Project`、`spec_v2.go`→`spec.go`、测试文件名去 `v2`；`internal/render/v2`→`internal/render`（如需并名）。

**Stage-4 验证**
- 重跑 Stage-0 三项；全量 `go build ./... && go vet ./...`；`go test ./...` 无新增失败。
- 验收 grep：`rg -n "pipeline v1|tir2|\.v2" --type go` **零命中**（注意 `.v2` 还会命中 `templates/...v2` 注释残留，须清零）。
- 重新生成四套 target 产物，与改名前快照逐字节比对（`S3d.md` 要求）。

---

## 8. Go / No-Go 评估（对实际 C 批）

**结论：GO（有条件）** —— 影响面清晰、可工具化、风险可控，但须先满足以下前置：

1. ✅ **B 批已合主线**（前提满足，v1 路径已空出 `internal/tir` 与 `internal/render` 槽位）。
2. ⚠️ **必解阻塞 R3**：`targetlayer.go` 兄弟会话必须先合入/释放；否则 C 批无法闭环。
3. ⚠️ **必解高风险 R1/R2**：`discover.go:29` 与 `target.go:60` 的 `.v2` 布局耦合是「改了编译过但运行时全灭」的陷阱——必须随模板改名同步改，并在 Stage-4 用集成测试（非仅 `go build`）验证。
4. 🟡 **决策 R4/R5**：C 批验收强制 `tir2` 零命中，故 `package tir2`→`tir` 与 612 处符号替换是**必做**；而 `PipelineV2`/`runV2`/`ProjectV2` 清理属增强，**建议拆为独立批次**，避免与目录/文件改名纠缠放大爆炸半径。
5. 🟢 **规模可控**：56 import 站点 + 27 文件改名 + 612 符号替换，全部可机械完成；真正的人工审点集中在 §5.3 的布局耦合（R1/R2）与决策（R4/R5）。

> 总体判断：C 批是**高机械度、低语义风险**的改名批次；唯一会「静默失败」的点是渲染发现逻辑的 `.v2` 后缀耦合（R1/R2），必须在 worktree 内用集成测试兜底。

---

*侦察完成，未改动任何文件。报告路径：`docs/planning/integrate-sc-mini/reports/T1-c-batch-rename-scope.md`*
