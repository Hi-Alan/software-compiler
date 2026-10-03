# 把 sc-mini 整合进父项目 software-compiler：执行总索引

**As-of：** 2026-10-02
**状态：** 计划已定稿，尚未开始执行
**读者：** 执行这些任务的 subagent（例如 Composer 2.5）和审阅它们的人

本目录取代 [`../archive/plans/merge-sc-into-parent.md`](../archive/plans/merge-sc-into-parent.md)。旧文档提出的"复制包 + 改写 import"路线已被否决，原因见 [`00-decisions.md`](00-decisions.md) §0。

---

## 1. 一句话目标

以父项目为底座：**前半段保留父项目**（薄 BIR、Go Pattern、CEL、spec/theory、conformance、SRA），**后半段换成 sc-mini 的实现**（TIR、含 WireContract 的数据投影 DP、CrossCheck、target 词汇表机制、码表、分析轨），两段在 CapIR → TIR 处交接。

## 2. 三个路径（所有任务都使用这些绝对路径）

| 代号 | 路径 | 用途 | 能否改动 |
|---|---|---|---|
| `SC` | `/Users/edo/Projects/sc-mini` | 参考实现（Go 模块 `github.com/edo/sc-mini`，go 1.24） | 只读。仅 S0-adr 会给旧计划加一条"已取代"标注 |
| `PARENT` | `/Users/edo/Projects/software-compiler` | 父项目的主工作区（Go 模块 `github.com/Alan/SoftwareCompiler`，go 1.26.3） | **冻结，禁止任何写操作**，包括 stash、commit、checkout、格式化 |
| `WT` | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` | 迁移工作区：从 PARENT 的 HEAD `8a08cc8` 拉出的 worktree，分支 `integrate/sc-mini` | 所有改动都写在这里 |

PARENT 工作区里有 37 项未提交的改动，其中有一个尚未完成的 Gin target（`internal/render/pipeline/{crud_backend,globals,ops}.go` 和 `docs/mvp/gin-target.md`）。这些改动**暂停且不带入 WT**。

## 3. 任务清单与依赖

| ID | 文件 | 依赖 | 性质 |
|---|---|---|---|
| S0-worktree | [tasks/S0-worktree-baseline.md](tasks/S0-worktree-baseline.md) | — | 环境 |
| S0-adr | [tasks/S0-adr.md](tasks/S0-adr.md) | S0-worktree | 文档（写完停下等人审） |
| T0 | [tasks/T0-conformance-compiler-layer.md](tasks/T0-conformance-compiler-layer.md) | S0-worktree | 代码 |
| S1 | [tasks/S1-dp-two-layer.md](tasks/S1-dp-two-layer.md) | S0-adr, T0（补丁负例机制） | 代码 |
| S2a | [tasks/S2a-diagnostics-registry.md](tasks/S2a-diagnostics-registry.md) | S0-adr | 代码 |
| S2b | [tasks/S2b-output-staging-once.md](tasks/S2b-output-staging-once.md) | S0-worktree | 代码 |
| S3-0 | [tasks/S3-0-pattern-relanding-estimate.md](tasks/S3-0-pattern-relanding-estimate.md) | S1 | 调研（产出报告后停下） |
| S3a | [tasks/S3a-tir-and-lowering.md](tasks/S3a-tir-and-lowering.md) | S3-0 获批, S2a | 代码（最大） |
| S3b | [tasks/S3b-target-vocabulary-on-jet.md](tasks/S3b-target-vocabulary-on-jet.md) | S3a | 代码 |
| S3c | [tasks/S3c-dp-l3-l4-crosscheck.md](tasks/S3c-dp-l3-l4-crosscheck.md) | S3a, S1 | 代码 |
| T12 | [tasks/T12-conformance-target-layers.md](tasks/T12-conformance-target-layers.md) | S3b, S3c | 代码 |
| S3d | [tasks/S3d-pipeline-cutover.md](tasks/S3d-pipeline-cutover.md) | S3a 全部批次, S3b, S3c, T12 | 删除 v1 管线（动手前需人确认） |
| S4 | [tasks/S4-reporting-metrics-breakdown.md](tasks/S4-reporting-metrics-breakdown.md) | S3c（RFC 部分可提前写） | RFC + 代码 |
| S5 | [tasks/S5-declared-service.md](tasks/S5-declared-service.md) | S3c, S2b | RFC + 代码 |
| S5b | [tasks/S5b-action-contract.md](tasks/S5b-action-contract.md) | S5 | RFC + 代码 |
| S6a | [tasks/S6a-presentation-interaction.md](tasks/S6a-presentation-interaction.md) | S3c, S5b | RFC + 代码 |
| S6b | [tasks/S6b-i18n.md](tasks/S6b-i18n.md) | S3b | RFC + 代码 |
| S6c | [tasks/S6c-remaining-bir-concepts.md](tasks/S6c-remaining-bir-concepts.md) | S4, S5b | 仅 RFC（写完停下） |
| S7a | [tasks/S7a-analytics-compile.md](tasks/S7a-analytics-compile.md) | S4 | 代码 |
| S7b | [tasks/S7b-analytics-laravel-runtime.md](tasks/S7b-analytics-laravel-runtime.md) | S7a, T12 | 代码（PHP） |
| S7c | [tasks/S7c-gin-target.md](tasks/S7c-gin-target.md) | S3b, T12 | 代码 |

```mermaid
flowchart TD
  S0w[S0-worktree] --> S0a[S0-adr]
  S0w --> T0
  S0w --> S2b
  S0a --> S1
  T0 --> S1
  S0a --> S2a
  S1 --> S30[S3-0 估算]
  S30 --> S3a
  S2a --> S3a
  S3a --> S3b
  S3a --> S3c
  S1 --> S3c
  S3b --> T12
  S3c --> T12
  T12 --> S3d
  S3c --> S4
  S3c --> S5
  S2b --> S5
  S5 --> S5b
  S5b --> S6a
  S3c --> S6a
  S3b --> S6b
  S4 --> S6c
  S5b --> S6c
  S4 --> S7a
  S7a --> S7b
  T12 --> S7b
  S3b --> S7c
  T12 --> S7c
```

**可以并行的组合**：S2b 与 T0；S4 的 RFC 部分与 S3a/S3b；S6b 与 S4/S5。

**v1 和 v2 管线**：S3a 开始后，v1 管线（旧 TIR、lower、渲染、模板）冻结。S4 及之后的所有新能力**只落在 v2 上**。S3d 只要求 v2 在 v1 的既有能力上做到同等功能，不要求 v1 跟上新能力。

**人审检查点**（subagent 会在这些地方停下，需要人来批准）：

- S0-adr：ADR；
- S3-0：估算和批次拆分；
- S3d：动手删除 v1 之前；
- 以下任务的"阶段 A"：S4、S5、S5b、S6a、S6b、S7b；
- S6c：整份 RFC。

一个检查点通过之后，再派发它的下一阶段或下游任务。

## 4. 每个任务通用的执行纪律（任务文件不再重复）

1. **先读后写**：先读完任务文件"必读"一节列出的文件，再动手。必读里的行号可能因格式化而漂移，以符号名为准。
2. **只在 WT 里改**；SC 和 PARENT 只读。
3. **改动范围紧贴任务**：任务文件"不做"一节列出的内容，即使看起来顺手也不要做。发现任务以外的问题，记到交付报告的"发现"一节。
4. **负例先行**：每个新诊断码都先写一个触发它的测试，确认改动前不触发、改动后触发。
5. **新增的闭集取值必须改变产物**：如果加了一个枚举值，产物却不变，说明这个值是死的，要么接通，要么删掉。
6. **golden 不直接全量刷新**：先生成新产物，与旧 golden 逐行 diff，确认删除的行数约为 0、新增的只来自本任务的意图，然后再落盘。
7. **硬闸门**：在 WT 里先 `go build -o /tmp/scc-wt ./cmd/scc`，再跑 `/tmp/scc-wt conformance`，必须全绿。`go test ./...` 的已知失败数（S0 记录的基线是 5 处）**只许减少，不许增加**。
8. **验证陷阱**：
   - macOS 的 BSD grep 不支持 `\|` 作交替，"或"检索必须用 `grep -E` 或 `rg`，否则会静默返回空。
   - zsh 下 `--include=*.yaml` 必须加引号。
   - 仓库根目录下的 `scc` 二进制可能已过期，一律现编到 `/tmp`。
   - 只对自己改过的文件跑 `gofmt`，不要格式化整个仓库。
9. **文档不超前于代码**：文档里写"已接线"的，代码必须已经接通。
10. **停止条件**：遇到以下情况立即停下，把现状和问题写进交付报告，不要绕过：
    - 任务文件里写着"停下等人审"；
    - 必读文件里的事实与任务描述矛盾；
    - 需要改动"不做"清单里的内容；
    - 同一个失败尝试了两次都没有新进展。
11. **交付报告**：每个任务结束时，在 `WT/docs/planning/integrate-sc-mini/reports/<任务ID>.md` 写一份报告，包含：改了哪些文件、验收命令和输出摘要、golden diff 摘要、新增或变更的诊断码、"发现"（任务外的问题）、未完成项。

## 5. 术语（全程统一）

| 术语 | 含义 |
|---|---|
| BIR | 业务 IR，作者写的业务模型。保持"薄"，语义由 Pattern 展开 |
| CapIR | 能力 IR，Pattern 展开后的可移植能力，不含物理表名 |
| TIR | 目标 IR（backend / frontend），可移植的技术形状，不含语言拼写 |
| PS | Presentation Spec，`presentation.yaml`，决定"呈现什么、什么形状"，不能引入业务规则 |
| DP | Data Projection，数据投影：页面要呈现什么数据，编译器就编出供给它的 API。分四层：L1 每个视图的读写投影；L2 每个实体的聚合（ReadShape）；L3 请求限定（过滤、排序、分页）；L4 线缆形状（WireContract） |
| WireContract | DP 的 L4：线上的 method、path、JSON 键集、统计格子。**不要**叫 projection |
| projection | 只指数据投影 DP |
| CrossCheck | 跨阶段一致性校验，归入 DP 的校验部分 |
| 闭集谓词 | sc-mini 的结构化 Predicate/Consequent，可以同时编译到前端、SQL、后端 guard |
| CEL | 父项目的表达式语言（cel-go），只在单一运行时求值 |
| once | 编译器只在文件不存在时写一次，之后归开发者所有 |
| T0 / T1 / T2 | 验证分层：T0 编译器层，与 target 无关；T1 target 静态层；T2 行为层，场景与 target 无关、按 target 执行 |

## 6. 派发 subagent 时的提示词模板

```text
你在执行 sc-mini → software-compiler 整合计划中的一个任务。
先完整阅读：
1. /Users/edo/Projects/sc-mini/docs/integrate-into-parent/README.md（全局纪律、路径、术语）
2. /Users/edo/Projects/sc-mini/docs/integrate-into-parent/00-decisions.md（已定决策，不得推翻）
3. /Users/edo/Projects/sc-mini/docs/integrate-into-parent/tasks/<任务文件>.md（你的任务）
只在 /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 中修改文件。
按任务文件的验收一节逐条自证；遇到停止条件就停下并写交付报告。
```
