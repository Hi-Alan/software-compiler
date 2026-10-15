# R59-a — GAP-013 实现：v2 补 PRES-003/PRES-002 生产者 + 切 x6.negative 到 v2 入口

> 批次 `r59-a-gap013-impl` · 主 worktree 实写 · 干净新尝试（前四批 500 错误，工作区零残留）。
> 路线（owner 裁定）：v2 补 **2 个诊断生产者**（PRES-003 app 名、PRES-002 未知实体）+ **1 例接受改码**（restricted-field 期望码改为 v2 实际报出的 PRES-002）。
> 目标：达成 v2 平价 ⇒ `runner.go` 的 10 个 `x6.negative.*` 切到 v2 入口。

## 1. 改动清单（file:line）

### 1.1 `internal/presentation/spec_v2.go`（仅 `ProjectV2`，新增生产者，IR 不变）
- **PRES-003（app 名比对）**：`ProjectV2` 在 `var diags`（`:54`）之后、`known` 建表之前（`:60-68`）新增 app 名比对，镜像 v1 `spec.go:344-352`，带**双非空守卫**（`spec.App != "" && frontend.App.Name != ""`）；不符 ⇒ `PRES-003`。新增 `trace` import（`:7`）。
- **PRES-002（未知实体/未知 kind）**：`:84` 新增 `pageKinds` 表（镜像 `spec.go:355-362`，在遍历 `frontend.Pages` 的循环中填充 `:84-91`）；`:105-118` 遍历 `spec.Views`，`Kind == "api"` 跳过，`!pageKinds[v.Entity][v.Kind]` ⇒ `PRES-002`。**只发诊断，不跳过投影、不改 IR**（`projectListColumnsV2`/`projectFormV2` 的投影循环 `:119-` 原样保留）。
- 复用既有 Active 号位（`codes.go:240` PRES-003 / `:241` PRES-002），**未开新号位、未翻转 Reserved→Active**。

### 1.2 `internal/conformance/runner.go`（仅 3 处）
- **期望码改写**（`:898`）：`restricted-field` 期望码 `PRES-PROJ-001` → **`PRES-002`**。
  - 语义依据：v2 不产生 `PRES-PROJ-001`（`psdriven.go` 注释自述只静默裁剪）；`restricted-field` 夹具的 `ssn` 被授权裁剪后从 v2 表单页表面消失，`ProjectV2` 的表单字段交叉校验（`spec_v2.go` `projectFormV2` `:183-190`，码 PRES-002）把它当「未知字段」拒掉——**仍断言一个具体错误码**，非「断言 v2 不报错」。
- **v2 入口切换**（概念 `:912`，当前 `:928-936`）：把 `compile.LowerOnly(caseDir)` 照抄 R57 实验 A 的写法换成
  `compile.Run(compile.Options{InputDir, OutputDir: tmp, Pipeline: compile.PipelineV2})`；`diagnostics` 取 `res.Diagnostics`（非空时覆盖 `diagnostic.FromError(lowerErr)`）。断言（`:938` `lowerErr == nil || !hasDiagnosticCode(...)`）与 `runInvalidInputNoPublish`（`:968` 仍 pin PipelineV1）不动。
- **修正 stale 注释**（`:837-838` 标题、`:850` 表注、`:856-863` 旧「v2 静默」前提、`:883-888` 收尾）：原「`runV2 never opens presentation.yaml`」已被 R57 实测推翻（`compile.go:303` 的 `LoadFromDir` 在 `runV2` 内）。改为事实并注明推翻来源（R57）+ 本批关闭动作。

## 2. 承重突变证据（PRES-003 / PRES-002 两生产者）

对两个新增生产者分别做**语义突变**（仅改该生产者使其不触发，仍可编译），实跑 `regress.sh conformance presentation.x6`，确认对应负例变红；撤除突变后回绿。

| 突变 | 改动 | 测试命令 | 结果 | 红在哪条断言 |
|---|---|---|---|---|
| **PRES-003** | `spec_v2.go:60` 守卫改为 `if false {` | `regress.sh conformance presentation.x6` | **FAIL** → 撤除后 **PASS** | `x6.negative.wrong-app: expected PRES-003 compile error` |
| **PRES-002** | `spec_v2.go:109` 条件改为 `if false {` | `regress.sh conformance presentation.x6` | **FAIL** → 撤除后 **PASS** | `x6.negative.wrong-entity: expected PRES-002 compile error` |

两突变均仅作用于目标负例（其余 9 例不受影响，因生产者各按 v1 触发条件实现），双向可复现。构建失败不构成承重证明——本证据为实跑红/绿。

## 3. 回归数字

- `regress.sh build`：PASS（scc 复用既有二进制）。
- `regress.sh test ./internal/presentation ./internal/projection ./internal/compile ./internal/conformance`：4 包全 **PASS**。
- `regress.sh conformance presentation.x6`：**PASS**，**77 passed / 0 skipped**（与锚点 `R58-b §3` 基线完全一致，未移动）。
- 计数锚点确认：日志 `T0 compiler: 77 passed, 0 skipped`；10 个 `x6.negative.*` 全绿。

## 4. `:912` 是否切换成功

**成功，未回滚。** 阶段 0 出口判定：切换后 10 例**全部**产生期望码（wrong-app→PRES-003、wrong-entity→PRES-002、wrong-bir-field→PRES-002、restricted-field→PRES-002、其余 6 例维持 PRES-001），`conformance presentation.x6` 全绿且计数 77/0 不变。无需触发「立即恢复原状」分支。

## 5. 未完成 / 不确定项

- **`restricted-field` 的 PRES-PROJ-001 残留语义**：本批选择「接受 v2 既有码 PRES-002」而非给 v2 补 `PRES-PROJ-001` 生产者（后者属另一路线，且 `psdriven.go` 不在本批可改域）。v1 仍用 `PRES-PROJ-001` 报该输入，v2 用 `PRES-002`——码族映射不一致，登记于 `gap.md` GAP-013（报告中 `runner.go:888` 注释已点明）。
- **`x6.frontend_projection` 仍走 v1**（`:757` `compile.LowerOnly`）——本批范围不含该处（owner 仍在裁决 GAP-011），未动。
- **未跑全量 `targets.x6` / acceptance**：按纪律只跑 T0 `presentation.x6`（无需容器）。
- **兄弟会话在途**：`internal/conformance/targetlayer.go`（M 状态）全程未触碰；提交仅限本批精确路径，未带入 `targetlayer.go` 或 `?? .workbuddy/...` 文件。
- **断言强度**：10 例均断言**具体错误码**（无「不含该码」/「断言 v2 不报错」式弱化），符合纪律。
