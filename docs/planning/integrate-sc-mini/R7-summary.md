# R7 阶段总结 — A 批落地 + pass 拆分桥接（2026-10-11 22:3x）

> 提交链：`99b5c83`（R7-1 报告）→ `43d7ed1`（A 批 2 行）→ `fc6ebc6`（桥接搬移）
> → `222fbcf`（R7-2 报告）→ `695590b`（补显式契约 5 红）→ `fb44024`（补最后 1 红）
> → `92537ed`（记忆）
> **五包回归全 PASS**：`compile` / `conformance` / `lower` / `pattern` / `render/v2`
> `testdata/` **零漂移**

## 1. 本阶段完成

| 项 | 状态 | 提交 |
|---|---|---|
| **A 批**：`--pipeline` 默认翻 v2（两处） | ✅ **已落地并全绿** | `43d7ed1` + `695590b` + `fb44024` |
| **pass 拆分**：3 个纯 BIR 桥接函数搬出v1 文件 | ✅ 完成，行为逐字节一致 | `fc6ebc6` |
| **pass 拆分**：删 v1 四文件 | ⛔ **被阻塞**（需与摘 `compile.go` v1 路径同批） | — |

**A 批净效果**：`scc compile` 不带 `--pipeline` 时走 v2（实测输出 `endpoints: 3 (v2)` /
`pages: 9 (v2)` / `pending: 2 (v2)`）。**「两套共存」在日常使用层面已解除** —— v1 仅作为
对照参照物留在仓库。判据 6 反向证：改回 v1 后 v2 标注全部消失，确由这两行控制。

## 2. A 批的 7 个红灯：根因与修法

**根因不是 v2 有缺陷，而是隐式契约**：`compile.go:89` 翻的是**库API 兜底默认值**，
而大量测试与 manifest 依赖「`Pipeline` 留空 = v1」。二者**不是同一个默认值的两个入口**，
而是两种语义（A1 = 库兜底，A2 = CLI）。

**修法**（owner 裁决「补齐显式契约，两处都留 v2」）：给依赖 v1 行为的调用点
显式加 `Pipeline: compile.PipelineV1`。

### 🔴 但「补 v1」不等于「掩盖缺口」——判据要逐个分

| 测试族 | 判定 | 依据 |
|---|---|---|
| 3 个 compile 测试 | **契约** ⇒ 补 v1 | 被测对象**就是** v1 产物与文案 |
| `TestOnceDeclarationValidation` 越界拒绝 | **契约** ⇒ 补 v1 | v2 的 `paths` 表**无字面量槽位**可承载 `/etc/passwd` ⇒ **构造不出等价输入** |
| manifest 10 条 patch | **真缺口**，但**钉 v1 而非 skip** | skip 会掩盖 B 批删 v1 前的真实阻塞 |
| `x6.negative.*` 族 | **契约** ⇒ 补 v1 | 硬编码 Go 表（`runner.go:727`），不受 manifest 控制 |

⇒ **判「是缺口还是契约」的关键问题：能否构造出等价输入让 v2 也失败。构造不出 ⇒ 形态不同，不是缺口。**

## 3. 🔴 本轮最重要：lead 的判据前提被 agent 纠正（已复验成立）

我在派发 prompt 里给R7-4 的两条前提**都是错的**：

1. 我说失败用例在 manifest 里 —— **错**。`x6.negative.unknown-field` 来自
   `internal/conformance/runner.go:727` 的**硬编码 Go 表**（manifest grep 计数 0），
   **不受 manifest 的 `pipeline:` 字段控制** ⇒ 任何域内 manifest 改动都修不好。
2. 我说期望码是 `PRES-PROJ-001` —— **错**。`unknown-field` 期望 **`PRES-001`**；
   `PRES-PROJ-001` 属另一族。

⇒ **推广：派发前 lead 必须先确认「这条失败走的是哪条代码路径」，
否则会把错误前提固化进 prompt。agent 有责任且确实有权利推翻它 —— 本轮它推翻得对。**

## 4. R7-1 自身也犯了它批评 R6-3 的同一个错

R7-1 §1.4「11 文件最小保留集 / 7 个文件可删且全仓均绿」——
它只跑了 `go vet ./internal/pass/`（**单包**），没跑 `go build ./...`。

⚠️ **这是本项目第 3 次「验证范围窄于被验证物」**（R6-3 vet 单包 → R7-1 也 vet 单包）。

⇒ **固化纪律：判定删除清单一律以 `go build ./...` 为准，`go vet` 单包永远不算证据。**

R7-2 已用 `go build ./...` 复核：删 v1 四文件后撞红 5 处，全在 `internal/compile/compile.go`
（`:130/:532/:542/:546 pass.LowerOptions` + `:582 pass.LowerToTargetPass`），全是 v1 路径。

## 5. 待办

| # | 事项 | 阻塞| 建议 |
|---|---|---|---|
| 1 | **删 v1 四文件 + 摘 `compile.go` 的 v1 路径** | **必须同一次提交**（中间态不编译） | 下一步做这个 |
| 2 | `runner.go:809` 连带：level-1/level-2 两族也被固定 v1 | B 批删 v1 时须一并处理 | 已在代码注释登记 |
| 3 | **v2 的 once 路径缺越界校验**（`Slot()` 展开未校验落在输出目录内） | 无当前影响面 | **登记进 `gap.md`**，否则下轮没人看得见 |
| 4 | B 批前置 3 项未闭合（gin T2空洞 / cap 报告口径 / S3-0 矩阵 14 项） | 需owner 裁决 | 见 `R6-cutover-B-prereq.md` |
| 5 | C 批必须纳入 `gin.v2` 改名 | 需追认任务书 | 见 `R6-dispatch.md` |

## 6. 复用知识（给下一个会话/agent）

1. **A1 与 A2 是两种语义**：库 API 兜底 vs CLI 默认。翻默认值前先查有多少调用点依赖「空串 = 旧默认」。
2. **`go vet` 单包不是证据**，判定删除清单一律 `go build ./...`。
3. **负向断言测不出「从未支持」**（R6 教训）：「未注册必须报错」测不出「从未注册」。
4. **Go template 没有 `and` 函数**，必须嵌套 `if`；模板改动**必须实跑渲染验证**。
5. **跨 target 移植能力前先查目标 target 的片段形态** —— gin 是 Go 表达式，laravel 是框架规则名。
6. **判「缺口 vs 契约」问：能否构造等价输入让新路径也失败。**
7. 本机陷阱（老规矩）：无 `rg`；BSD grep 的 `\|`/`\b` 静默返回空；`grep -E` 无 `\s`；
   zsh `--include=*.go` 要加引号；`sed -i` 间歇失败 ⇒ 用 Edit 工具。
8. 回归只用 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`，只读 `PASS`/`FAIL` 摘要。