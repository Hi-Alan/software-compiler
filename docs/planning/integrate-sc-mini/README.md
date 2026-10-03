# 把 sc-mini 整合进父项目 software-compiler：执行总索引

**As-of：** 2026-10-03（文档审查及跨项目实证修订）
**状态：** S0-worktree 已完成；正文已吸收审查修订，其余任务尚未交付
**读者：** 执行这些任务的 subagent（例如 Composer 2.5）和审阅它们的人

本目录取代 `SC/docs/archive/plans/merge-sc-into-parent.md`（历史来源）。旧文档提出的"复制包 + 改写 import"路线已被否决，原因见 [`00-decisions.md`](00-decisions.md) §0。

---

## 1. 一句话目标

以父项目为底座：**前半段保留父项目**（薄 BIR、Go Pattern、CEL、spec/theory、conformance、SRA），**后半段吸收 sc-mini 已验证的机制并按父项目契约重新落地**（TIR、含 WireContract 的数据投影 DP、CrossCheck、target 词汇表机制、码表、分析轨）。CapIR → TIR 是拟定边界，须先由 S3-0 补齐输入契约；不把 sc-mini 的单角色 Go/SQLite 实现视为企业能力或多后端等价证明。

## 2. 三个路径（所有任务都使用这些绝对路径）

| 代号 | 路径 | 用途 | 能否改动 |
|---|---|---|---|
| `SC` | `/Users/edo/Projects/sc-mini` | 参考实现（Go 模块 `github.com/edo/sc-mini`，go 1.24） | 只读，包括 S0-adr；旧计划取代说明写在 WT 的 ADR |
| `PARENT` | `/Users/edo/Projects/software-compiler` | 父项目的主工作区（Go 模块 `github.com/Alan/SoftwareCompiler`，go 1.26.3） | **冻结，禁止任何写操作**，包括 stash、commit、checkout、格式化 |
| `WT` | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` | 迁移工作区：从 PARENT 的 HEAD `8a08cc8` 拉出的 worktree，分支 `integrate/sc-mini` | 所有改动都写在这里 |

S0 报告记录 PARENT 工作区有 40 项未提交改动（历史快照，不作为实时固定断言），其中有一个尚未完成的 Gin target（`internal/render/pipeline/{crud_backend,globals,ops}.go` 和 `docs/mvp/gin-target.md`）。这些改动**暂停且不带入 WT**。

## 3. 任务清单与依赖（唯一派发索引）

阶段 A/B 的依赖分别列出；“获批”是人工检查点，不是已完成状态。

| ID | 文件 | 依赖 | 性质 |
|---|---|---|---|
| S0-worktree | [任务](tasks/S0-worktree-baseline.md) | — | 环境（已完成，勿重建） |
| S0-adr | [任务](tasks/S0-adr.md) | S0-worktree、S3-0 获批 | 文档，获批后继续 |
| T0 | [任务](tasks/T0-conformance-compiler-layer.md) | S0-worktree | 代码 |
| S1 | [任务](tasks/S1-dp-two-layer.md) | S0-adr 获批、T0 | DP 与真实 HTTP 权限闭环 |
| S2a | [任务](tasks/S2a-diagnostics-registry.md) | S0-adr 获批 | 码表 |
| S2b | [任务](tasks/S2b-output-staging-once.md) | S0-worktree | once writer |
| S3-0 | [任务](tasks/S3-0-pattern-relanding-estimate.md) | S0-worktree | 调研，获批后继续 |
| S3a | [任务](tasks/S3a-tir-and-lowering.md) | S3-0 获批、S1、S2a | 按批准批次实现 |
| S3b | [任务](tasks/S3b-target-vocabulary-on-jet.md) | S3a 至少第一批、S2b | 四套 target 分批 |
| S3c | [任务](tasks/S3c-dp-l3-l4-crosscheck.md) | S3a 第一批、S1、S3b 所需 laravel/vue/vue-cap 模板 | L3/L4 |
| T12a | [任务](tasks/T12a-conformance-target-layers.md) | S2b、S3b 所验收模板、S3c | 验证机制与既有能力回归 |
| S3d | [任务](tasks/S3d-pipeline-cutover.md) | S3a 全部批次、S3b 四套 target、S3c、T12a 四套验证 | 人审后切换；不依赖 T12b |
| S4 | [任务](tasks/S4-reporting-metrics-breakdown.md) | A：S0-adr；B：A 获批、S3c、T12a | reporting RFC + 代码 |
| S5 | [任务](tasks/S5-declared-service.md) | A：S0-adr；B：A 获批、S3c、S2b、T12a | Service / export |
| S5b | [任务](tasks/S5b-action-contract.md) | S5 | Action RFC + 代码 |
| T12b | [任务](tasks/T12b-new-capability-scenarios.md) | T12a、S4-B、S5b-B | 新增能力迁移覆盖 |
| S6a | [任务](tasks/S6a-presentation-interaction.md) | S3c、S5b | 理论 + 代码，使用 T12a |
| S6b | [任务](tasks/S6b-i18n.md) | A：S3b（间接含 S1）；B：A 获批、T12a | i18n RFC + 代码 |
| S6c | [任务](tasks/S6c-remaining-bir-concepts.md) | S4、S5b | 仅 RFC |
| S7a | [任务](tasks/S7a-analytics-compile.md) | S4 | 分析编译 |
| S7b | [任务](tasks/S7b-analytics-laravel-runtime.md) | S7a、T12a | PHP 运行时 |
| S7c | [任务](tasks/S7c-gin-target.md) | S3b、T12a | Gin；新增能力只在对应任务完成后覆盖 |

```mermaid
flowchart TD
  S0w[S0-worktree] --> S0a[S0-adr]
  S0w --> T0
  S0w --> S2b
  S0a --> S1
  T0 --> S1
  S0a --> S2a
  S0w --> S30[S3-0]
  S30 --> S0a
  S30 --> S3a
  S1 --> S3a
  S2a --> S3a
  S3a --> S3b
  S2b --> S3b
  S3a --> S3c
  S1 --> S3c
  S3b --> S3c
  S2b --> T12a
  S3b --> T12a
  S3c --> T12a
  S3a --> S3d
  S3b --> S3d
  S3c --> S3d
  T12a --> S3d
  S0a --> S4A[S4-A RFC]
  S4A --> S4[S4-B]
  S3c --> S4
  T12a --> S4
  S0a --> S5A[S5-A RFC]
  S5A --> S5[S5-B]
  S3c --> S5
  S2b --> S5
  T12a --> S5
  S5 --> S5b
  T12a --> T12b
  S4 --> T12b
  S5b --> T12b
  S5b --> S6a
  S3c --> S6a
  S3b --> S6bA[S6b-A RFC]
  S6bA --> S6b[S6b-B]
  T12a --> S6b
  S4 --> S6c
  S5b --> S6c
  S4 --> S7a
  S7a --> S7b
  T12a --> S7b
  S3b --> S7c
  T12a --> S7c
```

**可并行**：S3-0、T0 与 S2b；S4/S5 的 RFC 与 S3 的代码；S6b-A 与 S4/S5。阶段 B 必须等待表中所有依赖，不因 RFC 提前完成而提前派发。

**双管线规则**：S3a 后 v1 的 TIR/lower/render/templates 冻结；S4 及以后新能力只进入 v2。v1 回归持续阻断，v2 已交付批次的失败同样阻断；未迁移能力显式 pending。v2 golden 与检查 ID 独立，检查 ID 加 `v2.` 前缀。不能将 v2 所有失败降为告警。

**切换规则**：S3d 只要求 v1 既有能力等价，不等待 S4/S5b/T12b。T12a 的四套 target 必需 T1/T2、原 PHP acceptance 全部实际执行且 skipped 为零；已交付新增能力也不得回归。切换前保存提交 SHA 和 v1/v2 快照，改名删除后 v2 产物逐字节一致。

### 当前状态与人工检查点

状态依据交付报告更新，不把“任务存在”写成已交付。

| 任务/检查点 | 当前状态 | 继续条件 |
|---|---|---|
| S0-worktree | 已完成，见 [报告](reports/S0-worktree.md) | 不重建环境 |
| 计划审查修订 | 已完成，见 [首轮报告](reports/plan-revision-2026-10-03.md)及[跨项目修订报告](reports/cross-project-plan-refinement-2026-10-03.md) | 先执行 S3-0；实证审查不代替其完整盘点与审批 |
| T0 | 已完成，见 [报告](reports/T0.md) | 后续任务用 `negative_patch` 声明负例；闭集覆盖待各任务注册 |
| S2b | 已完成，见 [报告](reports/S2b.md) | 首个真实 once 文件由 S5 声明；`abi` 归 T12a |
| S3-0 | 已完成，见 [报告](reports/S3-0-estimate.md)（671 行 / 12 节）。**10 项待人审决策，其中 D7 / D9 / D10 阻塞** | 待人审。获批后 S0-adr；S3a 另须 S1/S2a |
| S0-adr | 待执行、待审（**被 S3-0 审批阻塞**） | S3-0 获批后编写；ADR 获批后 S1/S2a |
| S3d | 待执行、待审 | 全部切换闸门通过，删除前人审 |
| S4-A / S5-A / S5b-A / S6a-A / S6b-A / S7b-A | 待执行、待审 | 各自获批后阶段 B |
| S6c | 待执行、待审 | RFC 审阅，不实施代码 |
| 其余任务 | 待执行 | 满足任务表依赖后派发 |

### 当前卡点：等待 S3-0 人审（阻塞项已从 3 收敛为 1）

S3-0 已交付，其**基础契约**是 S0-adr 与 S3a 的准入条件。lead 已独立复核全部阻塞项，**D9 / D10 解除**，仅 **D7** 仍阻塞。

| ID | 复核结论 |
|---|---|
| **D9** | ✅ **已查实：v1 有独立 transition 路由**（原报告推断错误）。`scc_api.php.jet:21-23` 在 `HasTransition` 为真时发出 `POST {path}/{param}/transitions/{action}`；实测 `quote-to-cash` → `POST quotes/{quote}/transitions/{action}`，`level-2/procurement` 同形态，`crm` 无 lifecycle 故不产出。**原推断错在「从缺失证据推断不存在」**——`actions` 闭集是 CRUD 动词表，transition 走独立的第三条路由。`00-decisions.md` §12 成立，S3a-2 需**复现**而非新建。**阻塞解除。** |
| **D10** | ✅ **解除**。事实前提（S2b 的 manifest + once 语义）已由同日交付的 S2b 满足：`internal/compile/manifest.go:18` 定义 `.scc-manifest.json`，`compile.go:159/164` 接入 `preserveOnceFiles` + `buildOutputManifest`，`publishStagingDir` 原子语义未变。S3a-0 无需额外等待 |
| **D7** | ⚠️ **仍阻塞**。仓库确无 `.github/` 目录，`examples.sh` 为单行无换行，无处执行 acceptance；而 `conformance/level-2/COVERAGE.md:33` 声称「CI executes it against MySQL 8」。T12a 要求「skipped 为零」，**无执行入口则 S3d 闸门不可判定** |

**其余待裁决项**（按性质分组，技术选型与业务语义已分开）：

| 类别 | 项 |
|---|---|
| 技术选型（决定 S3a-0 类型骨架） | **D1** 表达式承载 · **D2** decimal JSON 类型 · **D4** provenance 存废 |
| **业务语义（编译器无法代决）** | **D5** `received_cents` 累加规则 · **V4** 字段授权反转 · **V7** 卫星键是否该在响应里 |
| 范围与批准 | **D3** 15 个零消费能力处置 · **D6** Policy 边界 · **D8** V1–V7 逐条 |

另有 R2 需更正路径——编译失败的是 **`examples/led-erp`**，不是 `led-erp-full`（后者编译成功，13 实体）。根因是 `soft_delete_migration.php.jet` 缺失 + `backendPathsFromStep` 漏覆盖分支，属 v1 既有缺陷，建议 S3b 修。

**审阅入口**：[`reports/S3-0-estimate.md`](reports/S3-0-estimate.md) §10.1（决策表 D1–D10）、§7.3 末尾（V1–V7）、§10.4（复核更正与收敛后的裁决清单）。

每个任务结束时更新本表的任务状态、报告链接和当前检查点；未完成任务保持 pending，不宣称整合已落地。

### 已交付机制速查

后续任务直接复用，不必重造：

| 机制 | 位置 | 用法 |
|---|---|---|
| 补丁负例 | `internal/conformance`（`negative_patch.go`） | 在 extension manifest 写 `base` + `patches`（JSON Pointer）+ `expect_codes` + `expect_no_publish`，不再复制 fixture 目录 |
| 闭集覆盖 | `internal/conformance.CheckClosedSetCoverage` | 断言闭集每个取值都改变产物；引入新闭集时注册到自己的检查 |
| 产物归属 manifest | `.scc-manifest.json`（`internal/compile/manifest.go`） | 遍历 staging 全树生成，`mode` 为 `generated` / `written_once` / `preserved` |
| once 声明 | overlay `registry.yaml` 的 `once:` | 声明归开发者所有的产物路径；S5 声明 Laravel service impl |

### 本机 shell 陷阱（实测，跨 agent 协作须知）

本机**无 `rg` 二进制**。BSD grep 有两处会**静默返回错误结果**（不是报错）：

| 写法 | 期望 | 实测 | 结论 |
|---|---|---|---|
| `grep -c 'alpha\|beta'` | 3 | **0** | BRE 不支持 `\|` 交替，须用 `grep -E` |
| `grep -c '\bbeta'` | 1 | **0** | **BSD grep 也不支持 `\b` 词边界**（原纪律只警告了 `\|`） |

后果：凡需要「应为空」或「应命中」的校验，用 shell `grep` 会得到**假阴性**——明明存在的行被判定为不存在，进而误导后续判断。**跨 agent 派发时不得假设 `rg` 可用**；优先用 Grep 工具，否则用 `grep -E` 并对关键结论改用其他手段二次验证。



## 4. 每个任务通用的执行纪律（任务文件不再重复）

1. **先读后写**：先读完任务文件"必读"一节列出的文件，再动手。必读里的行号可能因格式化而漂移，以符号名为准。
2. **只在 WT 里改**；SC 和 PARENT 始终只读（S0-worktree 的已完成环境操作见历史报告，不重复执行）。
3. **改动范围紧贴任务**：任务文件"不做"一节列出的内容，即使看起来顺手也不要做。发现任务以外的问题，记到交付报告的"发现"一节。
4. **负例先行**：每个新诊断码都先写一个触发它的测试，确认改动前不触发、改动后触发。
5. **新增的闭集取值必须改变产物**：如果加了一个枚举值，产物却不变，说明这个值是死的，要么接通，要么删掉。
6. **golden 不直接全量刷新**：先生成新产物，与旧 golden 逐行 diff，每条增删都能归因于本任务的语义；裁剪、重命名或 IR 替换允许必要删除，不用“删除约为零”掩盖正确变更，然后再落盘。
7. **硬闸门**：在 WT 里先 `go build -o /tmp/scc-wt ./cmd/scc`，再跑 `/tmp/scc-wt conformance`。v1 与已交付 v2 检查必须全绿，未迁移能力显式 pending。`go test ./...` 按 S0 的测试名称和失败原因逐项核对：不得新增失败或改变既有失败原因，修复项单独登记；总失败数下降不能抵消新增回归。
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
| CapIR | 能力 IR，承载 Kernel 语义快照及 Pattern 展开后的可移植能力，不含物理表名或框架词法 |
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

## 6. 派发任务时的提示词模板

```text
你在执行 sc-mini → software-compiler 整合计划中的一个任务。
先完整阅读以下 WT 权威文档：
1. /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/README.md
2. /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/00-decisions.md
3. /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/tasks/<任务文件>.md
只在 /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 中修改文件。
原 DP 计划、审查和勘误均为历史背景，不叠加成执行规格；按任务正文执行。
按验收逐条自证；遇到停止条件就停下并写交付报告。报告之后更新总索引的状态与检查点。
```

本文仅提供派发模板，不自动授权创建 subagent。旧 T12 文件仅为链接兼容入口，不在任务清单中派发。
