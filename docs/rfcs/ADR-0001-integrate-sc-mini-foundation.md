# ADR-0001: sc-mini → software-compiler 整合底座决策

| Field | Value |
|-------|-------|
| **Status** | **`accepted`**（owner 2026-10-04 批准。**17 项待决中 Q2 / Q13 / Q15 / Q16 / Q17 已关闭**，剩余 12 项见 §14，**均为「方向已定、执行期细化」，不阻塞实施**。Q17 的 `Mask.Default` 暂定 `***`，须在 S3a 实现前回填。获批后 S1 / S2a / S3a / S3b 解锁） |
| **Created** | 2026-10-03 |
| **编号约定** | 父项目 RFC/ADR 同放 `docs/rfcs/`，编号 `NNNN` 仓库内自增（[spec/08 §4.3](../../spec/08-versioning-and-evolution.md)）。RFC-0001..0015 已占用，ADR 自 0001 起，无冲突 |
| **来源** | [`docs/planning/integrate-sc-mini/00-decisions.md`](../planning/integrate-sc-mini/00-decisions.md) §0–§12（决策来源，条目号 D-base / D-bir / D-expr / D-bir / D-target / D-engine / D-output / D-dp / D-freeze / D-verify）；[`S3-0-decisions.md`](../planning/integrate-sc-mini/reports/S3-0-decisions.md)（人审裁决 D1–D9 / V1–V7）；[`S3-0-estimate.md`](../planning/integrate-sc-mini/reports/S3-0-estimate.md)（实证盘点，§7.1–§7.5 / §10.4） |
| **取代** | `SC/docs/archive/plans/merge-sc-into-parent.md`（历史来源，原位于 `SC/docs/integrate-into-parent/`）。**该计划已被本 ADR 与 `docs/planning/integrate-sc-mini/` 整个目录取代**，其「复制包 + 改写 import」路线被否决（见 §1）。**SC 仓库始终只读**，本 ADR 不在 SC 内做任何标注 |
| **Closes** | （非 appendix-b 单号；sc-mini 整合计划 §0–§12 的父项目正式记录） |
| **Spec impact** | 本 ADR **不修改** `theory/` 或 `spec/` 正文。规范修订分散在各任务：S6a 修订 `INTERACTION.md`；S2a 依 [spec/06 §5.3](../../spec/06-processing-and-diagnostics.md) 重建码命名空间；S4/S5/S5b 出各自 RFC |
| **Conformance** | 不改变任何 Level 的定义。验证机制本身由 T0（编译器层）/ T12a（target 静态与行为层）落地，见 §10 |

> **本文的效力边界**：ADR 记录**是什么**（决策），任务文件记录**怎么做**（实现）。
> 执行中若发现本文与代码事实冲突，**停下来报告，不要自行改决策**。
> 本 ADR **不推翻、不扩充** `00-decisions.md`；凡有异议，一律进入 §14「待决问题」，由人审裁决。

---

## 目录

| 节 | 对应 `00-decisions.md` | 内容 |
|---|---|---|
| [§1](#1-被否决的路线d-neg) | §0 | 被否决的三条前提与「新建第三个项目」 |
| [§2](#2-底座与基础决策) | §1 | D-base / D-bir / D-expr / D-target / D-engine / D-output / D-dp / D-freeze / D-verify |
| [§3](#3-dp-统一模型四层) | §2 | DP L1–L4、两段编译、两条硬约束、可见性模型（V1）、卫星键（V7） |
| [§4](#4-service) | §3 | command / export |
| [§5](#5-metrics) | §4 | reporting 升级、聚合闭集、维度、range |
| [§6](#6-breakdown) | §5 | breakdown 写法与授权检查 |
| [§7](#7-wirecontractl4) | §6 | L4 包划分、CrossCheck 逐项处置、WIRE 码族前缀（提议值） |
| [§8](#8-action) | §7 | Action Contract、判定公式、字段去向、码归属 |
| [§9](#9-presentation-与-interaction-pattern) | §8 | 视图种类、跨槽关系三类、advisory、layout、`PatternInteraction`（提议值）、管线顺序 |
| [§10](#10-验证分层替代-runsh) | §9 | T0 / T1 / T2 |
| [§11](#11-诊断码编号冲突s2a-统一处理) | §10 | 233 码重编号与已知撞号 |
| [§12](#12-执行与验收边界) | §11 | 双管线、切换、回归比对纪律 |
| [§13](#13-跨项目实证后的迁移约束) | §12 | CapIR 可移植性快照、v1 等价范围、目标机制、专用行为、三类登记 |
| [§14](#14-待决问题) | — | 待人审问题清单 |
| [§15](#15-两项提议值待人审) | — | WIRE 前缀、`PatternInteraction` |

---

## 1. 被否决的路线（D-neg）

#### D-neg-1 「WireContract = 父项目的 Projection」

**背景**：旧计划（`SC/docs/archive/plans/merge-sc-into-parent.md`）的第一条前提是「父项目的 `internal/projection` 就是 WireContract 的宿主，所以只需把 sc-mini 的 WireContract 接过去」。若成立，DP 的 L4 层不需要独立设计。

**决策**：该前提不成立，否决。WireContract 作为 DP 的 **L4 层**独立存在，不由 `internal/projection` 的既有概念承载。

**依据**：父项目 `internal/projection` 是**数据投影**（PS 消费集 ∩ field-security 授权）。父项目**根本没有** `WireContract` 与 `CrossCheck` 的实现——不存在可挂载的宿主。盘点见 `S3-0-estimate.md` §3.1（父 `tir.BackendIR` 仅 7 个顶层字段，无 Wire 节点）与 §3.3（sc-mini `tir.WireContract`/`ViewShape`/`Source`/`StatsShape`/`Cell` 在父项目**全部缺失**）。追溯：`00-decisions.md` §0.1。

**后果**：L4 必须由 DP 单独产出（§3 的 L4 与 §7 的 `internal/projection/wire` 包），且必须证明它只读、不回流 Lower。父项目的 `Apis []API` 节点按 `S3-0-estimate.md` §3.2 判定为「删除并入 L4」。

#### D-neg-2 「诊断码冲突风险低」

**背景**：旧计划的第二条前提是「sc-mini 的 233 个诊断码与父项目基本不撞号，所以可以低成本整体搬运」。

**决策**：该前提不成立，否决。全部 233 个码按父项目命名空间重新编号（§11）。

**依据**：父项目内部定义与旧测试**已经漂移**——父项目旧测试把 `PAT-002` 用于「重复 pattern」，而 registry 定义的 `PAT-002` 实为「参数格式错」，宿主前置不满足是 `PAT-003`；sc-mini 的 `ACT-001..010` 与父项目 [spec/06 §5.3](../../spec/06-processing-and-diagnostics.md) 的 `ACT-001/002` 撞号。应校准测试与规范，而不是沿用旧测试的命名。追溯：`00-decisions.md` §0.2；冲突明细见 §11。

**后果**：S2a 必须在 S3a 之前完成（依赖图：S0-adr → S2a → S3a）。校准对象是**测试与规范**，不是让测试的既有命名获胜——`00-decisions.md` §0.2 明确「应校准测试与规范，而不能沿用旧测试的命名」。

#### D-neg-3 「把 BIR 对齐到 sc-mini」

**背景**：旧计划的第三条前提是「sc-mini 的 BIR 更完整（541 行，含 Actions/Services/Metrics/Scopes），把父项目的 BIR 扩成那样即可」。

**决策**：否决。父项目保持**薄 BIR**（D-bir），语义在 28 个 Go Pattern 与 CapIR 中，不在 BIR。

**依据**：父项目 BIR 只有 83 行，语义在 28 个 Go Pattern 里；sc-mini BIR 有 541 行，把 Actions/Services/Metrics/Scopes 都放在 BIR。追溯：`00-decisions.md` §0.3；Pattern 计数见 `S3-0-estimate.md` §1.1（`KnownNames()` 与 `patterns/registry/*.yaml` 双向差集为空，28 ↔ 28）。

**后果**：sc-mini 放在 BIR 里的概念必须改由 Pattern 参数、`capabilities` 注册表或 CEL/闭集谓词表达（D-bir）。这是一次**逐概念重落地**，不是复制——工作量由 `S3-0-estimate.md` §1.3 的「新 TIR 承载结构」列逐 Pattern 给出。

#### D-neg-4 「新建第三个项目」

**背景**：若前三条都不成立，剩余选项是建一个全新项目承接两侧。

**决策**：否决。

**依据**：那会是**第 5 份副本**——本机已有 `software-compiler-pattern-composition`、`software-compiler-spec-rc1` 两个半途停下的分叉。两边各要迁一次，golden 与 conformance 基线也会断档。追溯：`00-decisions.md` §0 末段。

**后果**：仓库用父项目（§2 D-base），迁移只在 worktree `integrate/sc-mini` 中进行（D-freeze）。

---

## 2. 底座与基础决策

#### D-base 底座

**背景**：整合有两条路——以 sc-mini 为底，或以父项目为底。选择影响后续所有批次的工作量与基线连续性。

**决策**：**以父项目为底座**。前半段（BIR、Pattern 与合并代数、CEL、spec/theory、conformance、SRA）**保留父项目的**；后半段（TIR、DP/Wire、CrossCheck、target 及分析机制）吸收 sc-mini 的机制，**按父项目契约重新落地**。

**依据**：`00-decisions.md` §1 D-base。同时该条明示了三项**不得当作已证明**的边界：
1. **Renderer 只读 TIR 是可保留的边界**；
2. **现有两仓 lowering 仍读 BIR**，父项目 CapIR 不含完整字段信息；
3. **跨后端共享 helper 尚未证明可移植**。

盘点证据：`S3-0-estimate.md` §7.4.2 列出必须解开的**三处反向依赖**——`pass → bir`（`lower.go:6` import bir）、`bir → pattern`（`types.go:27` 的 `[]pattern.PatternRef`、`validate.go:124-125` 的 `DefaultRegistry()`）、`render/pipeline → pass`（`crud_frontend.go:10` 用 `pass.ResourcePath`）。三者合计工作量 **L**，是 S3a-0 的准入内容。

**后果**：
- D-base 的路线**已经过 S3-0 批准**：CapIR 输入契约（`S3-0-estimate.md` §7.1，14 项逐项契约 + 三类来源划分）、行为矩阵（§7.2，6 样例 × 12 列）、目标差异表（§7.3，12 行 × 5 列）均已盘点。
- 「Renderer 只读 TIR」**不能**被当作 CapIR 可移植性的证明。可移植性由 §13 的 CapIR 完备输入契约承担，不由架构口号承担。
- 跨后端共享 helper 的可移植性**仍是开放问题**（`00-decisions.md` §12「共享 Go helper 不能作为 Laravel 实现」），S3b 落地时逐项验证。

#### D-bir 语义落点

**背景**：语义（字段关系、能力、业务规则）应该落在哪一层，决定了 Pattern 体系的天花板。

**决策**：**薄 BIR**。Kernel 字段与关系语义由编译前半段规范化进入 CapIR；业务能力由 Go Pattern 展开。sc-mini 放在 BIR 里的概念，改由 **Pattern 参数**、**`capabilities` 注册表**或 **CEL/闭集谓词**表达。

**依据**：`00-decisions.md` §1 D-bir；D-neg-3 的行数对比。承载方式已由盘点逐 Pattern 给出（`S3-0-estimate.md` §1.3「新 TIR 承载结构」列）。

**后果**：新增两个**闭集取值**（`write_only` / `sensitive`，见 §3 V1）属于「新增的闭集取值必须改变产物」（总索引 README §4 纪律 5）——声明后仍输出即为缺陷，必须发诊断。CapIR 输入契约需相应扩充（`S3-0-decisions.md` §3.3 已登记为 S3a 的输入契约变更）。

#### D-expr 表达式：CEL 与闭集谓词并存

**背景**：表达式要编到几个地方，决定了它能不能被结构化。sc-mini 只有结构化谓词一条路，父项目只有 CEL 一条路。

**决策**：**CEL 与闭集谓词并存**。判据：表达式**只在一个运行时求值** → CEL；**必须同时编译进多种语言**（前端 + SQL + 后端 guard）→ 结构化闭集谓词。CEL 用在需要前端可见的位置时，**必须**发投影降级诊断（`EXPR-PROJ-001` / `CAP-PROJ-001`）。

**依据**：`00-decisions.md` §1 D-expr。人审裁决 **D1**（`S3-0-decisions.md` §2.1）确认「同时支持」，与该判据一致，并追加**四条实施约束**：
1. TIR 需**同时**保留 CEL 字符串承载与结构化谓词承载两种形态，**二者不可互相替代**；
2. 走前端可见的那批（`validation`、`field-security.when`）**必须**走结构化谓词——CEL 无法编译到前端 `disabled` 态。这是 D1 分层的主要受益点；
3. CEL 用在需要前端可见的位置时必须发降级诊断，**不得静默丢弃**；
4. `crud_backend_vm.go:176-191` 的 `phpParamMap` 在 Go 里拼 PHP 数组字面量，**违反 D-target**，迁到 S3b 时必须改为 target 词汇表声明。

追溯：裁决项 **D1**；目标差异另见 `S3-0-estimate.md` §7.3「Go 表达式」「PHP 表达式」「JS/TS 表达式」三行。

**后果**：
- 「走前端可见」的**具体清单**尚未确定。裁决给了原则，名单需在 S3a-0 盘点 `validation` / `field-security` 的每条约束后确定（`S3-0-decisions.md` §2.1 待办框）。**这是待决问题 Q3**（§14）。
- 表达式的**跨 target 表达式边界**由 D-target 承接：Go 表达式（guard）、PHP 表达式、JS/TS 表达式三类各自重新实现，`unsupported` 必须报错（§13）。
- `tir.PageCol.CellExpr` 疑似死字段（`S3-0-estimate.md` F3：只命中声明本身，无生成点、无消费点）。**不擅自删**；若 D-expr 要求前端可见表达式，这里是父项目本该承载降级诊断的位置。归属 S3a 首批核实（§14 Q7）。

#### D-target 多目标，编译器不绑定目标

**背景**：父项目把 Laravel 的文件种类与 PHP 字面量写死在 Go 里（`render/pipeline/crud_backend.go`、`crud_backend_vm.go`）。这与「编译器不绑定任何目标」直接冲突，也是 sc-mini 无法复用 PHP 侧产物的原因之一。

**决策**：**多目标，编译器不绑定任何目标**。target 机制改为：`target.yaml` 写**词汇表**（`language.types`、`storage.*`、`paths`），`overlays/registry.yaml` 写 `scope` / `slot` / `once` / `optional`。

**依据**：`00-decisions.md` §1 D-target。盘点实证：`S3-0-estimate.md` §7.3 列出**三处违反**——
- `crud_backend_vm.go:180-190` `phpParamMap` 生成 PHP 数组字面量；
- `crud_backend_vm.go:527-547` `phpAssocMap` 生成 PHP 关联字面量；
- sc-mini 的 `templates/gin/target.yaml:35,54` 把 `decimal` 映成 `float64` / `REAL`，与 §13「金额不退化为 float64/REAL」**直接冲突**。

追溯：裁决项 D1 实施约束 4（同上，`phpParamMap`）。

**后果**：
- D-target 的**验证方式**是「`target.yaml` 声明 + `unsupported` 必须报错」（§13），不是「换了文件名的硬编码」。
- `storage.column_types.decimal` 的映射由 S3b 承担，**不接受** sc-mini 的 `float64`/`REAL`（`S3-0-estimate.md` R8）。
- `laravel` 与 `laravel-cap` 的产物能力**不对等**，行为矩阵必须**按 target 分别登记**，不能当作同一 target（`S3-0-estimate.md` R3）。S3d 的「四套 target」指 `laravel` / `laravel-cap` / `vue` / `vue-cap` **四套目录**（`vue` 与 `vue-tdesign` 是同一份 `templates/vue`）。

#### D-engine 模板引擎

**背景**：sc-mini 用 `text/template`，父项目用 Jet。

**决策**：**用 Jet**（父项目现有）。sc-mini 的 `text/template` 模板改写成 Jet 语法。

**依据**：`00-decisions.md` §1 D-engine。

**后果**：模板改写是机械工作，但**改写不得改变 overlay 的 `scope`/`slot`/`once`/`optional` 契约**（D-output）。Jet 模板清单与 `once` 声明的覆盖面由 S2b 扩展（`S3-0-estimate.md` §7.5.3：9 类输出绕过 `emit.Writer`，`Record{SHA256, Mode}` 只覆盖 overlays 那条路）。

#### D-output 输出方式：staging + manifest + 原子发布

**背景**：v1 的输出方式无法回答「哪些文件归编译器、哪些归开发者、哪些是上一代的残留」。

**决策**：渲染到 **staging** 并写 **manifest（含 sha256）**，把旧输出中标为 `once` 的文件拷回 staging（标记 `preserved`），再**原子发布**。契约：**不在 manifest 里、也不是 `once` 的文件，在发布时会被清掉。**

**依据**：`00-decisions.md` §1 D-output。机制已由 S2b 交付：`internal/compile/manifest.go:18` 定义 `.scc-manifest.json`，`compile.go:159/164` 已接入 `preserveOnceFiles` + `buildOutputManifest`，`publishStagingDir` 的原子语义未变（`S3-0-estimate.md` D10 复核）。

**后果**：
- D-output 的清理语义是**硬契约**，因此 manifest 覆盖面不足会**误清产物**。`S3-0-estimate.md` §7.5.3 登记的 9 类绕过 `emit.Writer` 的输出（i18n 消息目录/缺失键报告/骨架/后端/source-locale lock、analytics publish 资产、agent skill、analytics session 资产、IR 输出）**全部无 manifest 记录、无 once 保护、无 sha256**。S2b 已交付 manifest 机制，但 S6b/S7 交付时**仍须确认覆盖面已扩**，否则 i18n 目录、skill、session 资产会被误清。归属 S6b / S7a / S7b（§14 Q8）。
- `once` 语义的第一个真实使用者是 S5（Laravel service impl）。

#### D-dp DP 与 Wire 的归属

**背景**：WireContract 是数据投影的一部分，还是独立子系统？这决定包依赖方向。

**决策**：**WireContract 归入 DP，作为 DP 的 L4**。DP 分四层（见 §3）。

**依据**：`00-decisions.md` §1 D-dp 与 §2。DP 回答「页面要呈现什么数据，编译器就编出供给它的 API；数据切片受业务规则、用户权限和请求限定的约束，因此不需要手写页面 API」。

**后果**：L4 **只读，绝不回流到 Lower**（§3 的两段编译）。包划分见 §7。

#### D-freeze 环境冻结

**背景**：父项目主工作区有 40 项未提交改动（含一个未完成的 Gin target），且是本机唯一的主 checkout。

**决策**：**PARENT 工作区冻结**，迁移只在 worktree `integrate/sc-mini` 中进行。

**依据**：`00-decisions.md` §1 D-freeze；本机路径纪律见总索引 README §2（`PARENT` **冻结，禁止任何写操作**，包括 stash、commit、checkout、格式化；`SC` **只读**；`WT` 唯一可写）。

**后果**：PARENT 中暂停的 Gin target（`internal/render/pipeline/{crud_backend,globals,ops}.go` + `docs/mvp/gin-target.md`）**不带入 WT**。Gin 目标由 S7c 从 WT 重新实现（§13 的 `unsupported` 边界）。

#### D-verify 验证分层

**背景**：sc-mini 用三份 `run.sh`（合计 2231 行）做验证；父项目用 `examples.sh`（单行）。

**决策**：sc-mini 的 run.sh **迁移，但不用 shell**。按 **T0 / T1 / T2 分层**，扩展父项目的 Go `scc conformance`。父项目的 `examples.sh` **废弃**。

**依据**：`00-decisions.md` §1 D-verify；分层定义见 §10。行数事实经勘误 §5 复核：1319 + 679 + 233 = 2231。

**后果**：`conformance` 从 42 项扩到分层体系，**T0 与 target 无关（硬闸门）**，T1/T2 按 target 执行。T0 已交付（补丁负例 `negative_patch.go`、闭集覆盖 `CheckClosedSetCoverage`）。

---

## 3. DP 统一模型（四层）

#### D-dp-1 L1 每个视图的读写投影

**背景**：页面 API 目前是手写的，数据切片靠人记。

**决策**：**L1 = 每个视图的读写投影 = PS 消费集 ∩ 授权**。读侧与写侧**分开投影**。

**依据**：`00-decisions.md` §2 L1，来源为父项目 DP 两层计划的 Phase 1–2。现状证据：L1 已是 `projection.Derive`（`internal/projection/projection.go`），由 `compile.go:285-306 deriveProjection` 驱动，产物 `ir/data.projection.yaml`；但 `grep -rn "projection\." internal/pass internal/render` → **0**，即 **L1 产出未被 lower 消费**（`S3-0-estimate.md` §2 第 22 行）。

**后果**：「已是 L1」不等于「已接线」。按总索引 §「双管线规则」，未迁移能力必须**显式标 pending**，不得写「已交付」。

#### D-dp-2 L2 每个实体的聚合（ReadShape）

**背景**：L1 是逐视图的，无法回答「这个实体对外到底暴露哪些键」。

**决策**：**L2 = 每个实体的聚合（ReadShape）**，由 L1 派生，**方向不可逆**。字段沿用 sc-mini 命名 `ListKeys` / `GetKeys` / `AuthTrimmed`，再加上 `FieldAuthorizations`。

**依据**：`00-decisions.md` §2 L2，来源为 DP 计划 Phase 3。盘点：`S3-0-estimate.md` §7.2.1（丙）把「`ReadShape.GetKeys` 闭集」列为 **v1 没有的新增能力**（V3）。

**后果**：
- L2 是 **Wire 读侧的唯一来源**（§3 硬约束 2），因此**不移植** sc-mini 的 `internal/pass/wire_readshape.go`。
- `AuthTrimmed` 在父项目 L2 中**已有字段但当前无来源**；接入 V1 的两层可见性模型后才真正被填充（§3 V1）。
- **S1 阶段 L2 保留完整结构，阶段性 `GetKeys ≡ ListKeys`**；S3a 引入 `detail` 页面种类后再拆分（`00-decisions.md` §11 第 1 条）。无 PS 时 L1 退化为「BIR form surface ∩ 授权」，此时同样 `GetKeys ≡ ListKeys`（`S3-0-estimate.md` H2）。
- V3「读侧键集闭集化」是**兼容性变化**（多余键消失），**必须人审**（§14 Q4）。

#### D-dp-3 L3 请求限定

**背景**：filter / sort / pagination 的开放集会让查询面无法闭集验证。

**决策**：**L3 = 请求限定的闭集**（filter、sort、pagination）。归 DP，**推迟到 S3c**。

**依据**：`00-decisions.md` §2 L3，来源为 DP 计划 Phase 4（推迟到 S3c），以及 sc-mini 的 `tir.Source.QueryKeys / FilterKeys / Pagination`。另见 §4（`filters` / `sorts` 归 L3）、§5（`filters / sort_fields / max_page_size` 归 L3）。

**后果**：L3 是 `S3-0-estimate.md` §7.2.1（丙）的新增能力（`tir.Source.QueryKeys/FilterKeys/LookupKeys`）。「聚合闭集接受**不代表所有执行路径支持**」——metrics 的 `median`→`COUNT(*)` 实证是迁移负向参照，S4/S7 按结果逐操作验收（§13）。

#### D-dp-4 L4 线缆形状（WireContract）

**背景**：前端 API 客户端需要知道 method、path、响应键集、统计格子，但这些不该由前端模板各自拼。

**决策**：**L4 = 线缆形状（WireContract）**：method、path、response、stats cells、block 结构。包 `internal/projection/wire`，与 L1–L3 分包并导出编译调度入口；**lower 不依赖 Wire**。

**依据**：`00-decisions.md` §2 L4（来源：sc-mini `tir/frontend.go` 的 `WireContract / ViewShape / Source / StatsShape / Cell`）与 §6。盘点：`S3-0-estimate.md` §3.3 列出这五个类型在父项目**全部缺失**，需新增。

**后果**：模板**只读 L4**——vue / vue-cap 的 API 客户端直接从 `Sources` 取 path 和 keys；Laravel 的 API Resource `toArray` 输出 ListKeys/GetKeys，再加上 SRA 运行时的 `visibleFields` 过滤（§7）。父项目 `tir.FrontendIR.Apis []API` 按 `S3-0-estimate.md` §3.2 判定为「删除并入 L4」。

#### D-dp-5 编译期分两段

**背景**：DP 既是 Lower 的输入又是 Lower 的产物，会形成环。

**决策**：
- **Lower 之前**：`projection.Derive` 产出 L1–L3，驱动 Lower；
- **Lower 之后**：`wire.Wire(dp, backendTIR, frontendTIR)`（由 `internal/projection/wire` 提供）产出 L4；
- **L4 只读，绝不回流到 Lower。**

**依据**：`00-decisions.md` §2「编译期分两段」。无环约束的验证方式见 `S3-0-estimate.md` §7.4.2：`go list -deps ./internal/pass` 应不含 `wire`（✅ 尚无 `wire` 包，S3a 新建时须保证）。

**后果**：**「L4 不回流」是包可达性约束，不是命名约定**——`00-decisions.md` §11 第 3 条要求 S3a 在编码前给出 PS / L1–L3 / TIR / Wire 的**无环包依赖图**，且**包可达性和直接 import 都须验证，不能以未导出函数代替依赖隔离**。

#### D-dp-6 产物：`data.projection.yaml` 三段

**背景**：DP 的四层需要一处可审计的产物。

**决策**：产物 `data.projection.yaml` 分三段：`views`（L1）、`entities`（L2，含 L3）、`wire`（L4）。

**依据**：`00-decisions.md` §2「产物」。

**后果**：该文件是 T0 IR golden 的一部分（§10 T0），因此**格式变更即 golden 变更**，按纪律 6 逐行 diff 归因，不直接全量刷新。

#### D-dp-7 两条硬约束

**背景**：DP 语义若散落到 lowering，会出现两个真相源。

**决策**：
1. DP 语义**只写在** `internal/projection`，lowering **只消费**；
2. L2 是 Wire 读侧的**唯一来源**，**不移植** sc-mini 的 `internal/pass/wire_readshape.go`。

**依据**：`00-decisions.md` §2「两条硬约束」。

**后果**：与 D-bir 组合后得到可验证的命题——**新 lower 只读 CapIR**。该命题当前**不成立**（`S3-0-estimate.md` §7.4.2：`go list -deps ./internal/pass` 当前含 `bir`），必须由 S3a-0 解开 `pass → bir`。

#### D-dp-8 角色语义以父项目为准

**背景**：sc-mini 用静态 `write_only` / `sensitive` 裁剪；父项目 DP 计划 D2 用「角色条件可读 → 编译期不裁，由运行时 SRA 按主体过滤」。

**决策**：**角色语义以父项目为准**——DP 计划 D2 比 sc-mini 的静态裁剪**更完整**。

**依据**：`00-decisions.md` §2「角色语义以父项目为准」。

**后果**：**两层模型是叠加而非替代**。V1 的 `write_only` / `sensitive` 是**类型层**（编译期确定，与角色无关），`readable_by` 是**授权层**（DP L1 与运行时 SRA 协作），二者**不同层，不可互相替代**（`S3-0-decisions.md` §3.3 实施约束 3）。

#### D-dp-9 分析轨独立声明消费集合

**背景**：若分析轨复用 PS 的消费结果作为查询上限，未显示在页面上的合法字段就无法查询。

**决策**：**分析轨独立声明消费集合**，共用授权分拣规则，**不复用 PS 的消费结果作为查询上限**。catalog 与查询字段由**业务可查询契约 ∩ 当前主体授权**；未显示在页面上的合法字段仍可查询；`sensitive` / `write_only` 和越权字段拒绝。**运行时行级授权同时作用于聚合输入。**

**依据**：`00-decisions.md` §2「分析轨」。落地位置：`internal/projection` 内新增分析投影入口（与 L1–L3 平级，**不放在 `pass`**），复用 L2 的 `FieldAuthorizations` 做分拣（`S3-0-estimate.md` §7.5.1）。验证任务：**T12b**（随 S4/S5b）。

**后果**：分析轨与 PS 轨**共用规则但不共用消费集合**——这是两条独立轨道，验证时不可互相代替。

#### D-dp-10 V1：两层可见性模型（`write_only` / `sensitive`）

**背景**：owner 要求「令牌、密码类不可编辑、不可查看」。最初设想是加单一标志 `output: never`。但「连表单都不出现」这一边界情况无法用单一标志表达——`write_only` 的字段在**编辑表单里是可见的**（用户要填密码），只是不回显。

**决策**：**采纳 sc-mini 的两层可见性模型**，替代原先设想的单一 `output: never`：
- **`write_only`**：**可写不可读**（密码、令牌、一次性密钥）——出现在写请求，**永不**出现在任何响应；
- **`sensitive`**：**整个 API 面不可见**（表单、响应、客户端类型全无）——适用于「只有服务端知道」的字段。

**依据**：人审裁决 **V1**（`S3-0-decisions.md` §3.3）。sc-mini 的定义在 `internal/bir/types.go:137-146`，源码注释已说明设计意图。三种划法对比（按类型 / 按字段名 / 按显式标记）中**已裁决采纳显式标记**——前两种都是启发式：`token` 既可能是登录令牌也可能是 CSRF token。父项目现状实测：`grep -n "WriteOnly\|Sensitive\|NoList\|NoForm" internal/bir/types.go` → 无输出；`readable_by` / `ReadableBy` 亦无。**父项目完全没有这一层。**

**关键性质**：两者**都只是「裁掉读闭包」，不改存储 schema**——数据库列仍在，迁移不受影响。

**实施约束**（全部来自 `S3-0-decisions.md` §3.3，逐条登记）：
1. **新增两个标志**到 `internal/bir/types.go`：`write_only`、`sensitive`；
2. **沿用 sc-mini 的三条配套规则**，但诊断码重新编号进父项目命名空间（sc-mini 的 `BIR-028` / `BIR-030` 按 §10 需重映射，**归 S2a**）：
   - **互斥**（`validate.go:197-201`）：`write_only` 与 `sensitive` 不能同时声明——「both」没有第三种含义可回退；
   - **`sensitive` 不可 `required`**（`validate.go:207-210`）：写路径永不接受 sensitive 字段，故 `required` 永远无法满足；
   - **被裁键记入 `AuthTrimmed`**（`frontend.go:330-335`）：这是「授权裁剪的规范化可见痕迹，是未消费键告警永不误报的原因」；
     > **澄清（2026-10-05，lead）**：本条指 **sc-mini 的 `write_only` / `sensitive` 编译期不可见键**
     > ——它们**根本不进入授权分拣**（见第 4 点），故 `AuthTrimmed` 记的就是被裁集。
     > **它与 S1-P2 引入的运行时授权受限集是两回事**：`readable_by` 的字段**进入分拣**，
     > 若有角色可读则**保留在产物中**、仅在运行时按 `visibleFields` 过滤。
     > **S1-P2 的 `AuthTrimmed` 记该受限集的**全集**（含被保留的）**，
     > 理由是只记被裁集时，读者无从知道运行时还需过滤哪些字段。
     > ⇒ **两者语义不同、不冲突**：`AuthTrimmed` 承载「可见性痕迹」，
     > 对编译期不可见者=被裁集，对运行时受限者=受限全集。**
3. 与 `readable_by` 是**不同层**，不可互相替代（见 D-dp-8）；
4. 与父项目既有裁剪逻辑**并存**：类型层不可见者**根本不进入授权分拣**；
5. **必须改变产物**：`write_only` 字段不得出现在 `GetKeys` / `ListKeys`；`sensitive` 字段不得出现在任何 `ReadShape` **且不得出现在 `FormFields`**；两者均记入 `AuthTrimmed`；**声明后仍输出 = 缺陷**，必须发诊断（码归 **S2a**）。

**后果**：
- **两个新后果必须登记**（`S3-0-decisions.md` §3.3 末）：
  1. **V4 的授权模型需要补一个前置分类**——「永不输出」这一类必须在运行时授权**之前**生效，且不进入授权计算，否则会出现「有角色就可见 token」的荒谬结果；
  2. **这是一个新的闭集取值，必须改变产物**——字段不得出现在 `backend.ir.yaml` 的 `Resource.Fields`，不得出现在 `data.projection.yaml` 的任何视图/实体键集，且**必须发出一条诊断**（否则「声明了但不输出」与「忘了实现」无法区分）。**新增闭集取值的诊断码归 S2a 分配。**
- BIR 新增两字段属 **S3a 的 CapIR 输入契约变更**，已在 `S3-0-decisions.md` §7 变更登记表中登记。
- 「令牌、密码这一类」的判定标准 = **显式标记**（已裁决），不做类型/字段名启发式。

#### D-dp-11 V7：卫星常量键需要输出

**背景**：BIR 0.3 的复合字段类型在物理层拆成多列。`money` 展开为 `<name>` + `<name>_currency`，`quantity` 展开为 `<name>` + `<name>_unit`。这些附属列承载固定语义、不承载业务数值。问题是：它们是否出现在 API 响应里？

**决策**：**卫星常量键需要输出**——**无条件进入** `Resource.Fields` 与响应，**不进入** DP 的授权分拣。**存储**仍是物理列（migration 里可见），这一点不变。

**依据**：人审裁决 **V7**（`S3-0-decisions.md` §3.1）。理由：与 BIR 0.3 的设计一致——`money` 语义上就包含币种，`quantity` 包含单位，**卫星键是类型定义的一部分，不是可裁剪的附加物**。前端渲染金额必须知道币种。

术语澄清：「卫星常量键」对应代码里的 `satellite`（`internal/pass/field_expand.go:29-31` 注释「the main column plus satellites」），**不是「只读」的意思**。

实测证据（`conformance/level-2/procurement`，6 个卫星键全部在响应里）：`Product.list_price_currency`、`Product.stock_level_unit`、`PurchaseOrderLine.qty_unit`、`PurchaseOrderLine.unit_price_currency`、`PurchaseOrder.order_total_currency`、`Supplier.credit_limit_currency`。机制：`field_expand.go:117-123 compositeKeys`；`field_expand.go:121` 注释明确这些是「the flat form keys a BIR 0.3 field occupies in the frontend payload」。`S3-0-estimate.md` §10.4 已复核确认。

**实施约束**：
1. 卫星键**无条件**进入 `Resource.Fields` 与响应，**不进入** DP 的授权分拣——它与 D-dp-10 的运行时授权无关，是类型的一部分；
2. 涉及 D-money（int 存储）后，`_currency` 列的类型与宽度需重新确认（当前 `field_expand.go:47` 声明 `string` + `Max: 3`，与 int 存储无冲突）；
3. 卫星键的**存储**仍是物理列。

**后果**：`V7` 由「需确认现状」转为「已裁决：维持现状」。**它不属响应键集收窄**，因此不进入兼容性变化清单。若后续要剔除，属单独立项。

---

## 4. Service

依据：`PARENT/theory/BM-SPEC.md` §3——「读模型复用投影代数，写/事件/回调走 Declared Service」。

#### D-svc-1 command（写，有副作用）

**背景**：写操作与副作用需要声明式契约，且要能在重编译中幸存。

**决策**：
- 声明放在 BM-Spec §3 的 `capabilities:` 注册表：`kind: service`，`usable_in: [action_effect]`；
- **本轮只允许 Action effect 引用**；computed / validation 留待后续 RFC，**不进入本轮可解析闭集**；
- 通过 Action 挂到实体上。参数 `from: selection|input`，其中 `selection` 固定为 `[]id`；
- CapIR 新增 `ServiceCap`（放在 `EntityCapabilities.Services`）；TIR 沿用 sc-mini 的 `tir.Service`（含 `ContractFile/ImplFile`）；
- **contract 每次编译都重写；impl 是 `once`**，路径由 target 的 slot 决定（**实现绑定属于 Target，不进 BIR**）；
- Laravel 产物：`app/Services/Generated/XxxContract.php`（每次重写）和 `app/Services/Xxx.php`（once）。

**依据**：`00-decisions.md` §3 command。承载结构已盘点：`S3-0-estimate.md` §1.3 第 18 行确认 sc-mini `tir.Service`（`Format`/`Columns`/`Filters`/`ContractFile`/`ImplFile`/`ScopeRange*`）与 `import-export` 的 CapIR 投影「形状高度吻合」，工作量 **S**。§1.3 第 17 行确认 `tir.Service{Kind:"command", Method, Path}` 可承载 `document-flow` 的 derive。

**后果**：这补上了 `PARENT/theory/BCT.md` 中「手写代码如何在重编译中幸存，仍待机制设计」的缺口。**第一个真实 `once` 文件由 S5 声明**（总索引「已交付机制速查」）。`once` 的实现依赖 D-output 的 manifest 机制（已由 S2b 交付）。

#### D-svc-2 export（只读）

**背景**：导出是只读操作，走 Service 会把读模型与副作用混在一起。

**决策**：**归 DP 的导出投影**。列取 L1 读投影（声明的列 ∩ 字段授权），过滤归 L3。能力声明**扩展 `import-export` Pattern** 的 `ImportExportCapabilities`，增加 `columns / filters / format / scope.range`。

**依据**：`00-decisions.md` §3 export。该字段「目前在 pass/render/templates 里零消费」（`S3-0-estimate.md` §1.3 第 18 行：`ImportExport` 投影完整、零消费），所以这是**新建一条落线**，不是接线。

**后果**：
- sc-mini 的**手写 selection 钩子默认不迁移**：改用 CEL 或闭集 scope 表达；
- **本轮不为 export 引入独立 Service 引用位置**；定制 Service **只能作为 S5b 的 Action effect 使用**，其他接入留待后续 RFC。

---

## 5. Metrics

#### D-met-1 升级 reporting Pattern，不在 BIR 加 metrics 块

**背景**：metrics 放在哪里，决定了它能否编译到多种 SQL 与 stats。

**决策**：**升级父项目的 `reporting` Pattern**，**不在 BIR 里加 metrics 块**。

**依据**：`00-decisions.md` §4。三条现状事实：
- `patterns/registry/reporting.yaml` 是 `proposal-draft`；
- `MetricCap.Expression` 是一段**自由 DSL 字符串**；
- `Reporting` 在 CapIR 下游**零消费**。

因此**不能据此推断实现成本低**。追溯：`S3-0-estimate.md` §1.3 第 21 行（工作量 M（TIR 映射）+ **L**（语义重定义，S4））。

**后果**：**跨方言语义与结果验收由 S4 负责**，不在 S3a。`PAT-RPT-003` 已存在于父项目（`patterns/registry/reporting.yaml:214`，勘误 §5 复核），S2a 的码表基数需计入。

#### D-met-2 `reporting.metrics` 采用结构化闭集

**背景**：自由 DSL 字符串无法编译到多种 SQL 和 stats。

**决策**：`reporting.metrics` 采用 sc-mini 的结构 `{name, agg, field, date_field, unit, filter}`：
- `agg` 是**闭集**：`count / count_distinct / sum / avg / median / min / max`；
- `filter` 用**闭集谓词**；
- **删除自由 DSL `expression`**。

**依据**：`00-decisions.md` §4，理由明确：**metric 要编译到多种 SQL 和 stats，属于多语言投影（D-expr）**。承载结构见 `S3-0-estimate.md` §1.3 第 21 行（复用 sc-mini `tir.Metric{Name,Label,Entity,Table,Agg,Column,DateColumn,Distinct,Unit,Filter[]}`）。

**后果**：「聚合闭集接受**不代表所有执行路径支持**」——metrics 的 `median`→`COUNT(*)` 实证必须作为**迁移负向参照**，S4/S7 按结果**逐操作**验收（§13）。sc-mini 的 `MET-001..026` 按父项目命名空间重新编号（**S2a**）。

#### D-met-3 `reporting.dimensions` 增加 `via` / `bucket`，删除 `data_type`

**背景**：维度需要 join 路径与分桶方式；`data_type` 可由字段类型推导。

**决策**：`reporting.dimensions` **增加** `via`、`bucket`；**删除** `data_type`（可由字段类型推导）。

**依据**：`00-decisions.md` §4。

**后果**：删除 `data_type` 需在 S4 的 RFC 中论证「可推导」，否则失去显式覆盖能力。

#### D-met-4 `reporting.ranges` 采用 sc-mini 的 Range

**背景**：range 的定义（calendar / rolling、period、window_days、offset）需要统一词汇。

**决策**：`reporting.ranges` 采用 sc-mini 的 Range（`calendar/rolling`、`period`、`window_days`、`offset`）。

**依据**：`00-decisions.md` §4。承载：`S3-0-estimate.md` §1.3 第 21 行（复用 `tir.Range`）。

**后果**：**一个 stat-bar 跨多个实体时，各宿主上同名 range 的定义必须完全一致，否则报诊断**——**待 RFC 决定**。两选项：(a) 报诊断（**推荐**）；(b) 改成应用级词汇（会加厚 BIR，**不推荐**）。这是 §14 的 **Q5**。

#### D-met-5 分页与过滤归 L3

**背景**：`search` Pattern 声明了 `Paginated` / `CursorSupport` / `StableSortColumn` / `DefaultPageSize` / `MaxPageSize` / `PerContextPageSizeOverrides` 六个能力字段，但 lower 与 render 对它们**全无命中**——即 v1 的查询面是开放的，能力声明与产物脱节。

**决策**：`filters` / `sort_fields` / `max_page_size` 在 DP 中归 **L3**。

**依据**：`00-decisions.md` §4 末。承载：`S3-0-estimate.md` §1.3 第 22 行（`search` Pattern 的 `Paginated` / `CursorSupport` / `StableSortColumn` / `DefaultPageSize` / `MaxPageSize` / `PerContextPageSizeOverrides` 在 lower/render **全无命中**）。

**后果**：**现产物分页与 CapIR 的分页能力无关**——`list.php.jet:47-51` 的页大小是**硬编码 20/上限 100**，与 `DefaultPageSize=100` / `MaxPageSize` 无关。收窄到 L3 闭集是行为变更，须在 S3b 由 target 声明 `PageKey`/`SizeKey`/`ItemsKey`（V1，见下）。

---

## 6. Breakdown

#### D-bd-1 写法：`reporting.breakdowns`

**背景**：卡片数字与表格数字若各写一遍聚合，不一致无法在编译期发现。

**决策**：写法为 `reporting.breakdowns: [{name, metric, group_by}]`。**只引用同一宿主上的 metric 和 dimension，不重复写聚合。**

**依据**：`00-decisions.md` §5。目的明确：这样「卡片数字和表格数字不一致」在编译期就能查出。承载：`S3-0-estimate.md` §1.3 第 21 行（复用 `tir.Breakdown`/`tir.BreakdownJoin`）。

**后果**：TIR 沿用 sc-mini 的 `tir.Breakdown`（`GroupColumn / Bucket / ViaJoin / RuntimeSet`）。「同一宿主」是**编译期可检的约束**，不是运行时约定。

#### D-bd-2 三段接线

**背景**：`breakdown-table` 区块若由前端自行取数，聚合所依赖的字段是否被授权就无人检查——被裁掉的字段仍可能被聚合，导致越权统计。

**决策**：
- PS 的 `breakdown-table` 区块**引用 breakdown 名**；
- **DP L1 做授权检查**——被聚合的字段若被裁掉，**报诊断**；
- **L4 生成数据源路由**。

**依据**：`00-decisions.md` §5。

**后果**：授权检查在 L1（编译期），不是运行时。「被聚合的字段若被裁掉」这条诊断与 V1 的可见性模型联动——`sensitive` / `write_only` 字段被聚合时同样应触发（`S3-0-decisions.md` §3.3 实施约束 4：类型层不可见者根本不进入授权分拣）。

#### D-bd-3 `PRES-PROJ-005` 已被占用

**背景**：DP 计划 D2 想用 `PRES-PROJ-005` 承载一个 warning，但该编号在父项目里已被另一含义占用——若沿用，同一码会指向两件事。

**决策**：`PRES-PROJ-005` **已被占用**——`reporting.yaml`（第 54/169/240 行）与 `docs/RFC-0XXX-data-projection-interface.md`（第 163–175 行）已把它预留为「聚合了未声明的 metric」。DP 计划 D2 打算把它用作 warning，**必须改用别的编号**。

**依据**：`00-decisions.md` §5 末与 §10 第 1 条。**归属 S2a 统一处理。**

**后果**：这是一个**具体可核的撞号事实**，不是推测。S2a 必须为「聚合了未声明的 metric」分配新码。

---

## 7. WireContract（L4）

见 §3 的 L4 定义。本节补充包划分、CrossCheck 处置与码族前缀。

#### D-wire-1 包：`internal/projection/wire`

**背景**：若把 L4 并回 `internal/projection`，则「lower 不依赖 Wire」这条约束无法用 `go list -deps` 验证——只能靠约定，而约定会被绕过。

**决策**：包 `internal/projection/wire`，与 L1–L3 **分包**并导出编译调度入口；**lower 不依赖 Wire**。

**依据**：`00-decisions.md` §6 第 1 条。验证方式：`go list -deps ./internal/pass` 应不含 `wire`（`S3-0-estimate.md` §7.4.2，现状 ✅ 尚无 `wire` 包，S3a 新建时须保证）。

**后果**：分包是**为了让依赖方向可验证**。若把 L4 并回 `internal/projection`，则「lower 不依赖 Wire」无法用 `go list -deps` 区分。**不能用未导出函数代替依赖隔离**（`00-decisions.md` §11 第 3 条）。

#### D-wire-2 CrossCheck 逐项处置

**背景**：sc-mini 有一组 WIRE 码做形状一致性检查。在 DP 构造下，有些检查能由构造保证，有些不能。

**决策**：**逐项验证**能否由 DP 构造保证：
- **已证明可保证的** → 删除，或降为回归护栏；
- **未证明的** → 保留独立 CrossCheck；
- ⚠️ **尤其不能要求 writable-only 读回预填**。

**依据**：`00-decisions.md` §6 第 2 条。待验证清单：sc-mini 的 `WIRE-002/003`、`WRN-006`、`WIRE-004`（两条）、`PRES-WIRE-001/002`。

**后果**：
- 「不能要求 writable-only 读回预填」与 D-dp-10 的 `write_only` 语义一致（可写不可读）。**注意**：盘点另发现 v1 **连可写字段的 prefill 也没有**（`crud_frontend.go:183-275 buildFormData` 只渲染空表单；`api.ts.jet` 有 `getCustomer(id)` 但 form 页不调用）——即 H4「edit-prefill」应登记为**新增能力**而非既有行为，若不进本轮必须**显式标 `pending`，不得写「已交付」**（`S3-0-estimate.md` H4）。**归属 S6a，是 §14 的 Q6。**
- 归属 **S3c**（DP L3/L4 CrossCheck）。

#### D-wire-3 提议值：WIRE 码族前缀

**背景**：sc-mini 的 WIRE 码散落在多个前缀里（`WIRE-*` 与 `PRES-WIRE-*`），而父项目命名空间已有自己的前缀体系。给 WIRE 码族选前缀时，若不区分「线缆形状检查」与「授权投影检查」，会在码名里丢失语义。

**决策**：**提议值（待人审）**——其余 WIRE 码（HTTP 词法、query 面、页面结构、pass 锁步、analytics）**保留 `WIRE-*` 前缀**，并在 DP 文档中注明它是 **DP 码族的子段**。

**备选**：改为 `PROJ-WIRE-*`。

**依据**：`00-decisions.md` §6 第 2 条末把「前缀由 S0-adr 决定」显式授权给本 ADR。**理由**：WIRE 码是 **HTTP 词法 / 线缆形状**，语义**独立于** DP 的授权投影——`PROJ-` 前缀会暗示这些检查属于授权投影，与 D-wire-2「CrossCheck 是形状一致性检查，不是授权检查」冲突；且改前缀会让 sc-mini 的 **233 个码**的对齐更复杂（每个 WIRE 码都要重命名并同步映射表）。

**后果**：
- 若采纳，`WIRE-*` 与父项目 [spec/06 §5.3](../../spec/06-processing-and-diagnostics.md) 的现有前缀（`KERN-*` / `PAT-*` / `EXPR-*` / `CAP-*` / `ACT-*` / `PROC-*`）并列，属**新增命名空间**，须由 **S2a** 在码表登记；**本 ADR 不修改 `spec/06` 正文**。
- sc-mini 另有 `PRES-WIRE-*` 前缀（`00-decisions.md` §10 列出 16 个前缀，含 `PRES-WIRE`），二者关系需在 S2a 的映射表中一并明确。
- **这是提议值，不是已定决策。** 若人审选 `PROJ-WIRE-*`，本节与 §15 需改写。

#### D-wire-4 模板只读 L4

**背景**：若模板自行拼 path 与键集，则同一份路径/键集会出现在前端 API 客户端、Laravel API Resource 等多处，改一处漏一处。

**决策**：模板**只读 L4**：
- vue / vue-cap 的 API 客户端**直接从 `Sources` 取 path 和 keys**；
- Laravel 的 API Resource `toArray` **输出 ListKeys/GetKeys**，再加上 SRA 运行时的 `visibleFields` 过滤。

**依据**：`00-decisions.md` §6 第 3 条。

**后果**：「加 SRA 运行时 `visibleFields` 过滤」是 D-dp-8 的运行时一侧——**编译期不裁角色条件字段，由运行时按主体过滤**。因此模板的 `toArray` 输出的是 **L2 闭集（上界）**，不是「当前主体可见集」。对应地，`00-decisions.md` §11 第 6 条要求：**主体条件字段的 HTTP 键集断言使用独立场景授权预期，静态 ReadShape 只是候选上界**；无授权字段必须缺席；缺参场景先满足授权条件。

---

## 8. Action

#### D-act-1 落在 Canonical Action Contract 上

**背景**：sc-mini 用 `actions:` 块直接声明端点暴露；父项目已有设计好但未实现的 Canonical Action Contract。

**决策**：Action 落在父项目已设计好、但**还没实现**的 Canonical Action Contract 上（`PARENT/docs/superpowers/plans/2026-08-13-palantir-ontology-action-roadmap.md` §3）：**Pattern 是书写主视图，Action Contract 是派生出来的只读视图**，**不新增 BIR 的「暴露声明」块**。

**依据**：`00-decisions.md` §7 第 1 条。

**后果**：「派生」的方向不可逆——不能从 Action Contract 反推 Pattern。这与 L2「由 L1 派生，方向不可逆」是同一种纪律。

#### D-act-2 合并后的判定公式

**背景**：一个动作能否执行涉及多个正交条件（权限、参数、生命周期、precondition、guard、绑定完整性）。若各条件在不同代码路径独立判定，错误码顺序会随实现漂移，客户端无法稳定处理。

**决策**：服务端按**固定顺序**求值，保证错误码稳定：

```
allowed = authorization ∧ parameters_valid ∧ case_allowed(lifecycle from + when)
        ∧ preconditions ∧ action_guards ∧ binding_complete
UI 可见 = PS 场景 ∧ allowed 中可投影到前端的部分
```

**依据**：`00-decisions.md` §7 第 2 条。「按固定顺序」是**错误码稳定性**的要求，不是实现细节。

**后果**：「UI 可见 = allowed 中**可投影到前端的部分**」——这是 D-expr 判据的又一处落点：可投影部分走闭集谓词，不可投影部分（如 CEL）留在服务端并发降级诊断。

#### D-act-3 sc-mini `actions:` 各字段的去向

**背景**：sc-mini 的 `actions:` 块把「开哪些 CRUD 动词」「过滤排序」「导出」「命令」「自定义 method/path」混在一个块里。父项目的 Action Contract 与 DP 是分层的，若整体搬运会破坏分层。

**决策**：

| sc-mini 字段 | 去向 |
|---|---|
| `list\|get\|create\|update\|delete` | crud Pattern **新增 `actions` 子集参数**，默认 5 个全开；**catalog 实体只开 list** |
| `filters` / `sorts` | search Pattern 的 `filterable` / `sortable`，在 DP 中归 **L3** |
| `export` | 见 §4（D-svc-2） |
| `command` | 路线图 §3.1 的**显式 Action enrichment**，`effects` 引用 capabilities 中的 service |
| `method` / `path` 覆盖 | **不迁移**，由 L4 的命名约定统一生成 |

**依据**：`00-decisions.md` §7 第 3 条。

**后果**：
- 「`method`/`path` 覆盖不迁移」意味着**用户无法逐端点自定义路径**。这是有意的收敛——路径由 L4 统一生成，保证命名一致。
- crud `actions` 子集参数是**新的闭集取值**（5 个布尔/枚举），按纪律 5 必须改变产物；对应码从 `ACT-*` 改到 `PAT-*`（见 D-act-5）。

#### D-act-4 CapIR 新增 `ActionContract`

**背景**：v1 把端点、路由、动作压在一个 `Endpoint` 结构里，Action 语义散落其中；而 `ActionGuard` 虽由 `FreezeOnSubmitGuard` 等在交互阶段注入，**在 lower 中零消费**（`grep -rn "Guards" internal/pass internal/render` → 0），即声明了但没人执行。

**决策**：CapIR 新增 `ActionContract`：字段取路线图 §3.3 的**最小集**，再加上 sc-mini 的 `kind` 和 `bindings`。`EndpointCap.Actions` **降为派生出来的兼容字段**。目前**零消费**的 `ActionGuard` **合进**对应的 Contract。

**依据**：`00-decisions.md` §7 第 4 条。`ActionGuard` 零消费已实证：`S3-0-estimate.md` §1.3 第 13 行（`EndpointCap.Guards[]` 由 `FreezeOnSubmitGuard` 在交互阶段注入，但 `Guards` 在 lower 中无命中，`grep -rn "Guards" internal/pass internal/render` → 0）。

**后果**：「降为派生出来的兼容字段」意味着 v1 期间它**仍被产出**，但不再是真相源。删除时机属 S3d（切换）或更晚。

#### D-act-5 preconditions 分两种

**背景**：precondition 若用 CEL 表达，无法编译到前端 `disabled` 态——用户只能在提交后才知道不可用。若全用闭集谓词，则失去 CEL 的表达力。

**决策**：preconditions 分两种：
- **闭集谓词** → 前端 `disabled`，服务端 **422**；
- **CEL** → **只在服务端执行**，并发投影降级诊断。

**依据**：`00-decisions.md` §7 第 5 条。这是 D-expr 判据（D-dp-3 / §2 D-expr）的直接应用。

**后果**：「并发投影降级诊断」= 不得静默丢弃（`S3-0-decisions.md` §2.1 实施约束 3）。

#### D-act-6 命名切片（scope）的位置

**背景**：命名切片（saved views、按状态的切片）当前既可归 search Pattern，也可归 lifecycle。若不指定归属，同一能力会被两处声明，产生两个真相源。

**决策**：**待 RFC 决定**。候选：search Pattern 的 `saved_views` 改为编译期声明；lifecycle 的每个 state 自动派生同名切片。

**依据**：`00-decisions.md` §7 第 6 条。承载线索：`S3-0-estimate.md` §1.3 第 23 行（`org-scope` 需复用 `tir.EntityScope{Name,Filters[]}`，工作量 M）。

**后果**：`tir.EntityScope`（命名切片）属 `S3-0-estimate.md` §7.2.1（丙）的新增能力。**这是 §14 的 Q9。**

#### D-act-7 码的重新归属

**背景**：sc-mini 用 `ACT-*` 同时表达「结构类声明」（crud 的 actions 参数、service 的 command）与「Action Contract 的合并冲突」。父项目的 `ACT-*` 已归 `05-actions-and-capabilities.md`，若不拆分，同一前缀会指向两类不同事物。

**决策**：sc-mini 结构类的 `ACT-*` 改到 `PAT-*`（crud `actions` 参数）和 `CAP-*`（command/service）；**`ACT-*` 留给 Action Contract 的合并冲突**。

**依据**：`00-decisions.md` §7 第 7 条。父项目 [spec/06 §5.3](../../spec/06-processing-and-diagnostics.md) 已把 `ACT-*` 归给 `05-actions-and-capabilities.md`，与该分配一致。

**后果**：**S2a 执行**。撞号事实见 §11。

---

## 9. Presentation 与 Interaction Pattern

#### D-pres-1 视图种类扩为四种

**背景**：v1 只有 `{list, form}` 两种视图（三处硬约束：`crud.go:12` / `spec.go:141` / `presentation.spec.schema.yaml` 的 `enum: [list, form]`）。缺 `detail` 与 `dashboard`，就无法表达「详情页」与「卡片看板」；缺 `mode: create|edit`，同一张表单就无法区分新建与编辑——而 L2 的 `GetKeys` 与 `ListKeys` 拆分正需要这个区分。

**决策**：视图种类扩为 `list|form|detail|dashboard`，加上 `mode: create|edit`。

**依据**：`00-decisions.md` §8 第 1 条。**这会推翻 DP 计划 F5/F6 的前提**，所以放在 **S3** 做，届时 L2 的 GetKeys 与 ListKeys **正式分开**（与 D-dp-2 的阶段性 `GetKeys ≡ ListKeys` 衔接）。

**后果**：v1 硬约束是三处 `{list, form}`（`crud.go:12` / `spec.go:141` / `presentation.spec.schema.yaml` 的 `enum: [list, form]`，勘误 §5 F5 复核）。扩枚举是**新增闭集取值**，按纪律 5 必须改变产物；`S3-0-estimate.md` §7.2.1（丙）把 `detail` 页面种类、`mode: create|edit` 列为新增能力。

#### D-pres-2 跨槽关系分三类（已采纳）

**背景**：sc-mini 的 interaction 概念混了三种不同性质的关系。

**决策**：**跨槽关系分三类**（用户已采纳）：

| 类别 | 关系 | 约束 |
|---|---|---|
| **规则绑定类** | `conditional-reveal` / `enable-disable` / `read-only` / `conditional-required` / `range-gating` | 需要服务端执行的形态**必须**写 `binding: <BIR constraint>`，**PS 里不写条件**。effect 是闭集 `disable / reveal / hide / require / confirm` |
| **纯呈现类** | `filter-linkage` / `master-selection` / `selection-action` / `badge-count` | 只能引用**视图内已声明的**槽位；条件**只能用闭集谓词** |
| **归业务层** | `derived` / `cascading-select` / `default-value` | 归 CEL computed / 归 lookup 的 filter / 归 BIR 默认值 |

**依据**：`00-decisions.md` §8 第 2 条。⚠️ **需要修订 `PARENT/theory/INTERACTION.md` §2.3 和 §9**——**该修订属 S6a，本 ADR 不改 `theory/` 正文**（见 §14 Q10）。

**后果**：「PS 里不写条件」是硬约束（PS 决定「呈现什么、什么形状」，**不能引入业务规则**，术语表 §5）。「必须写 `binding: <BIR constraint>`」把条件的所有权归给 BIR。

#### D-pres-3 序关系不可投影

**背景**：`range-gating` 表达的是「若 A 则 B」的序关系。前端可以表达「A 时禁用 B」，但**无法表达「A 与 B 的序关系」**——服务端可能已接受 A 之后 B 却被前端拦住，导致两边判定不一致。

**决策**：**序关系不可投影**（`PRES-048`）：`range-gating` **只由服务端执行**，并发降级诊断。

**依据**：`00-decisions.md` §8 第 2 条 rule-binding 类的第三项。

**后果**：与 D-act-5 同构——服务端可表达的走服务端 + 降级诊断，不假装能投影到前端。

#### D-pres-4 规则因场景而异时的判据

**背景**：同一条交互规则在不同场景下性质不同。「金额超限时禁用提交」若是业务规则，绕过页面直接调 API 也应被拒；若只是界面偏好，绕过页面就不该算错误。混在一起会导致规则要么被过度执行、要么形同虚设。

**决策**：判据是：**「如果有人绕过这个页面直接调 API，结果算不算业务错误？」**

- **算**（业务错误）→ 规则留在 BIR，但**限定作用域**：
  - 按**状态** → lifecycle `field_rules`（父项目已有）；
  - 按**角色** → field-security `writable_by`；
  - 按**业务操作** → 该场景就是一个**独立 Action**，constraint 加 `on: [action]`（sc-mini 只有 precondition 支持 `on`，**需要扩展到 validation**）；「不可改 x」写成 **x 不在该 Action 的入参契约（L1 写投影）里**，服务端返回 **422**；
- **不算**（不是业务错误）→ PS interact 允许写 `advisory: true` + `when`，限制如下：
  - 只能**收紧**（require / readonly / disable / confirm），**不能**隐藏 BIR 必填的字段，**不能**解除 BIR 约束，**冲突时报 error**；
  - `when` **只能用闭集谓词**，**只能引用视图内的字段**；
  - **每条 advisory 发一条 info 级降级诊断**「仅前端生效」。

**依据**：`00-decisions.md` §8 第 3 条。判据的形式化价值：它把「这条规则该放哪」从口味问题变成可回答的问题。

**后果**：
- 「x 不在该 Action 的入参契约里 → 服务端 422」是**用 L1 写投影表达授权**，与 D-svc-1 的 `from: selection|input` 是同一套机制。
- 「每条 advisory 发一条 info 级降级诊断」意味着 advisory **不静默生效**。码待 S2a 分配。
- `on: [action]` 需**扩展到 validation**（sc-mini 只有 precondition 支持）——这是对 sc-mini 能力边界的扩展，属 S6a。

#### D-pres-5 `layout`：5 种 mode 全部迁移

**背景**：布局若只迁移部分 mode，样例要么无法表达要么被迫退化。同时 layout（几何分区）与 split-pane（带 master-selection 语义）职责相近，不登记分工会出现两种读法。

**决策**：**5 种 mode 全部迁移**（side-main、dbl-side、stack-2、stack-3、nsew），arrange 支持 stack/row/grid，**最大深度 3**。layout **归原子壳的容器族**。**layout-showcase 一并迁移**，作为验收样例。

**依据**：`00-decisions.md` §8 第 4 条。

**后果**：**在 INTERACTION.md 中登记 layout 与 split-pane 的分工**：**layout 只管几何分区，split-pane 带 master-selection 语义**。该登记属 S6a（`theory/` 正文修订）。

#### D-pres-6 blocks 的供数分工

**背景**：页面区块若自己取数或自己写聚合，会绕过 DP 的授权检查与闭集约束——`stat-bar` 里的数字可能来自被裁掉的字段，`filter-bar` 的字段集则可能超出 L3 闭集。

**决策**：
- `stat-bar`、`breakdown-table` **只引用 reporting 中的名字**，由 DP 供数；
- `filter-bar` 对应 filter-bar 壳 + `filter-linkage`，**字段闭集来自 L3**；
- `related-list` **只声明展示**，数据由 PS `includes` 声明（DP），**默认独立请求**。

**依据**：`00-decisions.md` §8 第 5 条。

**后果**：「只引用名字，不重复写聚合」与 D-bd-1 一致。`filter-bar` 的字段闭集来自 L3 ⇒ **L3 未完成前 filter-bar 无法收窄**（L3 属 S3c）。

#### D-pres-7 `annotate` 不迁移

**背景**：`annotate` 在 sc-mini 里是页面标注能力。父项目当前无消费方，也无对应的授权或投影语义——迁入会成为一个「有声明无产物」的闭集取值。

**决策**：**`annotate` 不迁移**（YAGNI）。

**依据**：`00-decisions.md` §8 第 6 条。

**后果**：无。这是本 ADR 中唯一一条纯删除的呈现能力。

#### D-pres-8 `InteractionRule` 改名 `PatternInteraction`（✅ 已批准并实施）

**背景**：`InteractionRule` 这个名字在两侧指两个不同概念——Pattern 侧是**能力合并代数**（合并后施加的 guard 合取），呈现侧是**槽位间关系**（`conditional-reveal` / `filter-linkage` 等）。同名会让读 `INTERACTION.md` 的人与读代码的人误以为它们是同一机制。

**决策**：**已批准并于 2026-10-03 实施**——父项目 `internal/pattern/interaction.go` 的 `InteractionRule` **改名为 `PatternInteraction`**；「**Interaction Pattern**」这个名字**留给呈现侧**。

**依据**：`00-decisions.md` §8 第 7 条把该改名列为 S0-adr 的决定项。**同名不同义的实证**：`internal/pattern/interaction.go:18-21` 的注释写「InteractionRule is a sparse, strong-typed **non-monotonic interaction**. Patterns declare them via the InteractionProvider interface; they are applied after the monotonic merge, before validation. There is no last-writer-wins: guards are ANDed (conjoined).」——它指 **Pattern 之间的非单调交互**（如 `approval.freeze_on_submit` × `field-security.writable_by` 的 `applyFreezeConjoin`），与呈现侧的「Interaction Pattern」（`conditional-reveal` / `filter-linkage` 等）**是两个不同概念**。

**实施记录**（owner 批准「此刻改名」，早于 S6a）：

| 项 | 内容 |
|---|---|
| 提交 | 见 `git log` 中 `refactor(pattern):` 前缀的提交 |
| 改动文件 | `internal/pattern/` 下 7 个：`interaction.go`、`interaction_test.go`、`registry_merge_test.go`、`crud_behaviors.go`、`registry.go`、`approval.go`、`lifecycle.go` |
| 改动性质 | **纯符号替换，零行为变化**。未动 `InteractionProvider` / `InteractionTarget` / `ApplyInteractions` / `addGuard` / `replaceIf` / `CreateFreezeInteraction` 的名字 |
| 命名空间效果 | 呈现侧可安全使用「Interaction Pattern」而不与既有代码冲突 |
| 溯源 | 类型定义处已加注释说明改名缘由与日期，防止后人误改回 |

**后果**：
- 呈现侧（S6a）可自由采用「Interaction Pattern」命名，无需担心与 Pattern 侧同名。
- 若后续发现改名反而增加阅读负担，回退成本极低（纯符号替换，反向亦然）。

#### D-pres-9 呈现层 Pattern 用父项目方式

**背景**：呈现层能力若走 sc-mini 的自定义声明机制，等于在父项目里引入第二套 Pattern 体系——两套体系的合并代数与诊断规则不同，会产生组合行为的不确定性。

**决策**：呈现层 Pattern 和业务 Pattern **一样**，用父项目的方式：**registry YAML 加 Go Expand**。

**依据**：`00-decisions.md` §8 第 8 条。

**后果**：`S3-0-estimate.md` §1.1 已确认父项目注册集合与 YAML 双向差集为空（28 ↔ 28），因此「加 YAML + 加 Go Expand」是既有机制，不是新机制。

#### D-pres-10 管线顺序

**背景**：当前 `presentation.Project(frontend, spec)` 在 **Lower 之后**改 FrontendIR。这意味着 PS 无法参与 DP 派生——L1 拿不到 PS 的消费集，L4 也无法在 Render 之前确定前端形状。PS 被降级成了「Lower 之后的 overlay」。

**决策**：管线顺序为

```
PS Load → Interaction Expand → DP Derive(L1–L3) → Lower → DP Wire(L4) → Render
```

**PS 不再作为 Lower 之后的 overlay。** [^ps-overlay]

[^ps-overlay]: **本句未裁决；现行实现为 Lower 之后 `ProjectV2`（D-25 冻结）。** 2026-10-14 owner 对本句涉及的位置问题裁「登记不裁」：`compile.go` 中 `presentation.ProjectV2` 仍在 `lower.Lower` 之后执行。本 ADR 本句只记录 D-pres-10 的目标管线，不构成对现行实现的否决；不得据此改写实现或文档中的现行描述。若后续裁定 PS 必须在 Lower 之前，须重排 `ProjectV2` 并重跑三类 golden（见 DECISION-JOURNAL D-25 的重开条件）。

**依据**：`00-decisions.md` §8 第 9 条。当前实现相反：`presentation/spec.go:384 Project(frontend, spec)` 在 **Lower 之后**改 FrontendIR，由 `compile.go:255-268` 调用（`S3-0-estimate.md` §2 第 21 行）。

**后果**：这是**编译顺序的变更**，影响 `internal/compile` 的阶段划分。S3a-0 建立的 `--pipeline` 开关在 `runPasses` 分叉（`S3-0-estimate.md` §4.1 第 1 条），**不需要改任何 pass 内部**。`presentation.Project` 当前只接受 `*tir.FrontendIR`（勘误 §5 F3 复核）——改为在 Lower 之前消费需要新的入口签名，属 S3a/S6a 的接口变更。

---

## 10. 验证分层（替代 run.sh）

#### D-t0 T0 编译器层

**背景**：sc-mini 的验证靠三份 shell 脚本（合计 2231 行），其中大量断言是对**前端产物文件**做 grep。产物级断言会因无关的格式变化失败，且 shell 无法表达结构化的负例（改一个码要复制整个 fixture 目录）。

**决策**：**T0 编译器层**（与 target 无关，**硬闸门**）：
- **IR golden**（含 `data.projection.yaml`）；
- **manifest 声明的负例**：「基础样例 + YAML 补丁 + 期望码」，**替代 sed**；
- **确定性**；
- **闭集覆盖**；
- 原来对**前端产物**的 grep 断言，**改写为对 Frontend IR 和 L4 的断言**。

**依据**：`00-decisions.md` §9 T0。机制已由 T0 交付：补丁负例 `internal/conformance/negative_patch.go`（manifest 写 `base` + `patches`（JSON Pointer）+ `expect_codes` + `expect_no_publish`）；闭集覆盖 `internal/conformance.CheckClosedSetCoverage`。

**后果**：
- 「替代 sed」意味着**负例不再复制 fixture 目录**——这消除了「同一语义两份样例」的漂移源。
- 「grep 断言改写为对 IR 的断言」是**断言层级的上移**：产物级 grep 会因无关的格式变化而失败，IR 级断言不会。
- T0 是硬闸门 ⇒ T0 失败阻断一切。`scc conformance` 当前 42/42 是 T0 的现状基线。

#### D-t1 T1 target 静态层

**背景**：「手写实现在新契约下仍能编译」是 target 相关检查（依赖各 target 的构建工具），但契约签名本身是编译器产物、与 target 无关。两者混在一层会导致「换 target 就要重签契约」。

**决策**：**T1 target 静态层**：
- `target.yaml` **新增 `verify:`**，声明构建和静态检查命令；
- **once ABI 拆两半**：契约签名 golden 放在 **TIR 层**（与 target 无关），「手写实现在新契约下仍能编译」作为 **T1 检查**；
- **SQL 方言 golden** 放在这一层。

**依据**：`00-decisions.md` §9 T1。归属分工：`00-decisions.md` §11 第 2 条——**S2b 负责 once 写入/保留，T12a 负责 `abi` 声明、TIR 子集提取和比较**；S3b 的注册表加载兼容二者。

**后果**：「once ABI 拆两半」是本计划里**验证与实现的交界设计**：契约签名是编译器产物（可比 golden），手写实现是开发者资产（只能验「还能编译」）。这直接支撑 D-svc-1 的「contract 每次重写 / impl 是 once」。

#### D-t2 T2 行为层

**背景**：行为场景若硬编码键名（如 `data.0.id`），四套 target 的 envelope 键名不同时（V1 语义变化）就要重写断言，且无法参数化。而「键集闭合」「被裁字段不出现」这类断言本质是**由 L4 派生的**，不必手写。

**决策**：**T2 行为层**：
- HTTP 场景写成 **YAML**，可以引用 L4（如 `keyset_equals: wire.read_shapes.<E>.list_keys`）；
- `target.yaml` **新增 `runtime: {prepare, start, ready, reset, stop}`**；
- **一部分场景由 WireContract 自动派生**：键集闭合、被裁字段不出现、缺参返回 422、selection 的数组/空数组/标量三种情况；
- **手写场景只保留业务语义**：度量恒等式、窗口偏移、补零、守恒、生命周期、export bind。

**依据**：`00-decisions.md` §9 T2。

**后果**：「场景由 WireContract 自动派生」是**四套 target 共享同一批场景**的技术基础——场景引用 L4 而不是硬编码键名，因此 target 差异不影响断言。**这也解决了 GAP-001 的一部分**：`S3-0-estimate.md` R1 建议「S3a 首批就把 CRM acceptance 改写为**参数化断言**（键集来自 L4），使 target 差异不影响断言」。

#### D-t3 golden 与基线协议

**背景**：父项目 `examples.sh` 只有一行 `go run ./cmd/scc compile examples/crm -o output`——既无 golden 比对，也无确定性检查，更无负例。它无法充当切换闸门。

**决策**：**golden 和基线协议沿用 sc-mini 的纪律**。父项目的 `examples.sh` **废弃**。

**依据**：`00-decisions.md` §9 末。sc-mini 的纪律内容即总索引 README §4 的纪律 5/6/7（闭集必须改变产物、golden 不直接全量刷新、硬闸门）。

**后果**：`examples.sh` 废弃后，唯一入口是 `scc conformance`（总索引硬闸门：`go build -o /tmp/scc-wt ./cmd/scc` → `/tmp/scc-wt conformance`）。

---

## 11. 诊断码编号冲突（S2a 统一处理）

#### D-code-1 `PRES-PROJ-005` 已被占用

**背景**：该编号在父项目里已被 reporting 预留为另一含义。若不先厘清，S2a 建映射表时会出现一个号指向两件事。

**决策**：`PRES-PROJ-005` 已被 `reporting.yaml` 与 RFC-0XXX 预留为「聚合了未声明的 metric」。DP 计划 D2 打算把它用作 warning，**必须改用别的编号**。

**依据**：`00-decisions.md` §10 第 1 条；证据行号 `reporting.yaml:54/169/240`、`docs/RFC-0XXX-data-projection-interface.md:163-175`。见 §6 D-bd-3。

**后果**：S2a 必须为该 warning 分配新码。

#### D-code-2 `PAT-002` / `PAT-003` 语义漂移

**背景**：父项目的旧测试与 registry 对同一个码的定义不一致——测试认为 `PAT-002` 是「重复 pattern」，registry 定义它是「参数格式错」，而「宿主前置不满足」才是 `PAT-003`。这不是新码冲突，是**父项目内部的既有漂移**。

**决策**：`PAT-002/003` 需处理：父项目的 `TestExpandEntity_DuplicatePattern`、`TestExpandEntity_MultiPatternMerge` 与 registry 的**语义定义不一致**；另核对 `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` 的 fixture 失败原因。

**依据**：`00-decisions.md` §10 第 2 条与 §0.2。**当前状态**：registry 定义的 `PAT-002` 实为「参数格式错」，「宿主前置不满足」是 `PAT-003`；而旧测试把 `PAT-002` 用于「重复 pattern」。

**后果**：
- **应校准测试与规范，而不能沿用旧测试的命名**（`00-decisions.md` §0.2 原文）。
- 事实修正（S3-0 §8 F1）：`TestDefaultRegistryHasExpectedPatterns` 期望 30 是**测试期望过时**——实际注册 28（`merge.go` 是合并代数不是 Pattern；`freeze-fieldlock` 是测试名不是 Pattern）。**不存在「缺失的 Pattern」**。归属 **S2a**。

#### D-code-3 `ACT-001` / `ACT-002` 撞号

**背景**：sc-mini 的 `ACT-001..010` 与父项目 spec §5 的 `ACT-001/002` 撞号。两者语义不同，直接搬运会让同一个码在两个项目里指不同事情。

**决策**：`ACT-001/002` 在 sc-mini 与父项目 spec §5 之间**撞号**。

**依据**：`00-decisions.md` §10 第 3 条。父项目 spec §5 即 [spec/06 §5.3](../../spec/06-processing-and-diagnostics.md) 的 `ACT-*`。

**后果**：按 D-act-7，`ACT-*` 留给 Action Contract 的合并冲突；sc-mini 的结构类 `ACT-*` 改到 `PAT-*` / `CAP-*`。**S2a 执行**。

#### D-code-4 233 个码全部重编号

**背景**：sc-mini 有 16 个诊断码前缀，与父项目的 6 个（`KERN-*` / `PAT-*` / `EXPR-*` / `CAP-*` / `ACT-*` / `PROC-*`）几乎不重叠。若整体搬运，父项目的诊断体系会出现两套互不相识的命名空间。

**决策**：sc-mini 的码共 **233 个**，前缀包括 `PRES`、`BIR`、`MET`、`WIRE`、`REG`、`REL`、`ACT`、`SVC`、`SCP`、`WRN`、`PAT`、`I18N`、`REN`、`SCM`、`PRES-WIRE`、`IR`，**全部按父项目命名空间**（[spec/06 §5.3](../../spec/06-processing-and-diagnostics.md)）**重新编号**。

**依据**：`00-decisions.md` §10 第 4 条。233 这个数字经勘误 §5 实测复核：`grep -oE 'Code = "[^"]+"' | sort -u | wc -l` = 233。**且**计划明确警告**不要**用 `[A-Z]+-[0-9]{3}` 提取（那样只得 **231**，会漏 `PRES-WIRE-*`）——这条警告正确，务必遵守。

**后果**：
- **诊断码唯一映射由 S2a 维护**，S4 RFC **引用并确认**；**变更同步映射表，不得并行另定命名空间**（`00-decisions.md` §11 第 8 条）。
- 已知需新增/重映射的码（本 ADR 各节登记）：`write_only`/`sensitive` 互斥（sc-mini `BIR-028`）、`sensitive` 不可 `required`（`BIR-030`）、「声明可见性但仍输出」（V1 后果 2，需新码）、「聚合了未声明的 metric」（D-bd-3，需新码）、「advisory 仅前端生效」（D-pres-4，需新码）、`MET-001..026`（D-met-2）、sc-mini 结构类 `ACT-*`（D-act-7）、WIRE 码族（§7 D-wire-3）。
- 负例必须**先写触发测试**（纪律 4：每个新诊断码都先写一个触发它的测试，确认改动前不触发、改动后触发）。

---

## 12. 执行与验收边界

#### D-exec-1 S1 先建立权限闭环

**背景**：DP 计划的 D2 语义是「角色条件可读 → 编译期不裁，由运行时 SRA 按主体过滤」。若在没有运行时过滤的情况下就先保留角色条件字段，产物会把「有角色才可见」的字段无条件输出——**DP 本身不是运行时安全边界**。

**决策**：**S1 先建立授权元数据传递、Resource 运行时过滤和真实 HTTP 跨角色验证，再保留角色条件字段**；**DP 本身不是运行时安全边界**。S1 的 L2 **保留完整结构**，阶段性 `GetKeys ≡ ListKeys`，S3a 引入 detail 后再拆分。

**依据**：`00-decisions.md` §11 第 1 条。盘点支撑：`S3-0-estimate.md` §7.3「认证/RBAC/审计/乐观锁」行——sc-mini 是**单角色基线**，`tir.Guard` 只做行级断言，**不提供认证、不提供 RBAC 角色矩阵、不提供审计、不提供乐观锁**，**不构成等价证据**。父项目的 `packages/sra-laravel`（RFC-0001 单调 OR）是资产。

**后果**：「DP 不是运行时安全边界」是**安全声明**，因此 S1 的「真实 HTTP 跨角色验证」是硬要求，不是加分项。盘点另发现 `restrictedFieldSet`（`lower.go:599-608`）把「按角色授权」退化为「全员剔除」——注释自述「hide the column, still return full data security illusion」，但它修的是**反方向**问题（避免无条件返回），代价是**授权角色也拿不到**。这是 V4 的语义修正，**归属 S1/S3a**。

#### D-exec-2 once / ABI / 注册表的分工

**背景**：`once` 语义（文件只写一次、之后归开发者）、`abi` 声明（契约签名 golden 与手写实现的编译检查）、注册表的 `once:` 加载三件事相互依赖。若不划清归属，S3a、S3b、T12a 会各自实现一部分，行为不一致。

**决策**：**S2b 负责 once 写入/保留**，**T12a 负责 `abi` 声明、TIR 子集提取和比较**；**S3b 的注册表加载兼容二者**。

**依据**：`00-decisions.md` §11 第 2 条。现状：S2b **已交付**（`internal/compile/manifest.go:18`、`.scc-manifest.json`）。

**后果**：与 D-t1 的「once ABI 拆两半」是同一件事的两侧表述。S3a-0 的准入条件「S2b 的 manifest + once 语义已落地」**自动成立**（`S3-0-estimate.md` D10），无需额外等待。

#### D-exec-3 S3a 编码前给出无环包依赖图

**背景**：「DP 语义只写在 `internal/projection`，lowering 只消费」是 D-dp-7 的硬约束。但当前三处反向依赖（`bir → pattern`、`render/pipeline → pass`、`pass → bir`）使这个约束**无法成立**。若先写代码再补依赖图，会出现「用未导出函数假装隔离」的情况——包边界形同虚设。

**决策**：**S3a 在编码前给出 PS、L1–L3、TIR、Wire 的无环包依赖图**；**包可达性和直接 import 都须验证，不能以未导出函数代替依赖隔离。**

**依据**：`00-decisions.md` §11 第 3 条。目标无环图已由盘点给出（`S3-0-estimate.md` §7.4.2）：

```
  PS (presentation)
        │  Load
        ▼
  Interaction Expand                     ← S6a 新增
        │
        ▼
  DP Derive  ──────────────────── internal/projection （L1 / L2 / L3）
        │                                        │
        ▼                                        ▼
  CapIR  ──────────────►  Lower  ──────────────►  TIR  ────────►  Render
（可移植语义快照）      （不读 BIR）        （Backend/Frontend）  （只读 TIR + L4）
   ▲                                                             ▲
   │ 读                                                          │ 只读
  BIR + Pattern 展开                                    Wire（L4）· 只读，绝不回流 Lower
```

**六条无环约束的现状**（`S3-0-estimate.md` §7.4.2）：

| 约束 | 验证方式 | 现状 |
|---|---|---|
| `lower` 不 import `bir` | `go list -deps ./internal/pass` 不含 `bir` | ❌ 当前含（`pass/lower.go:6`） |
| `wire` 不被 `lower` 依赖 | 同上，不含 `wire` | ✅ 尚无 `wire` 包 |
| `render` 不 import `bir`/`capir`/`pass` | `go list -deps ./internal/render ./internal/render/pipeline` | ⚠️ 当前含 `pass`（`crud_frontend.go:10` 用 `pass.ResourcePath`） |
| `projection` 不被 `lower` 依赖 | `go list -deps ./internal/pass` | ✅ 当前不含（但 DP 也未被 lower 消费，是「双向都未接」） |
| `bir` 不 import `pattern` | `go list -deps ./internal/bir` | ❌ 当前含（`types.go:27`、`validate.go:124-125`） |
| `capir` 不 import `bir` | `go list -deps ./internal/capir` | ✅ 只有 `trace` |

**后果**：**三处反向依赖**（`bir → pattern`、`render/pipeline → pass`、`pass → bir`）是「让新 lower 只读 CapIR」的**最小重构集**，工作量合计 **L**，必须在 **S3a-0** 解开。`bir.Document` 不再持有 `pattern.PatternRef`（改为中立的 `PatternRef{Name,Params}`，定义在 `bir` 或新 `patternref` 包），`pattern` 反向依赖 `bir`；这会改 `schemas/business.ir.schema.yaml` 的引用方式（`S3-0-estimate.md` R6）。

#### D-exec-4 双管线与回归纪律

**背景**：S3a 之后 v1 与 v2 并存。若 v1 的失败被降为告警，v2 引入的回归会被 v1 的既有失败掩盖；若只看总失败数下降，「修好了 3 个、弄坏了 1 个」也会显示为净改善。

**决策**：
- **v1 回归持续阻断**；**v2 已交付批次同样阻断**，未迁移能力**显式 pending**；
- 测试**按名称及失败原因**比对 S0 基线；**减少旧失败不能抵消新增失败**。

**依据**：`00-decisions.md` §11 第 4 条。总索引「双管线规则」同义。

**后果**：
- 当前基线（勘误 §5 复核）：`go test ./...` 有 **5 处既存失败**——`internal/bir` 的 `TestPositiveSamplesValidate`；`internal/pattern` 的 `TestDefaultRegistryHasExpectedPatterns`、`TestExpandEntity_DuplicatePattern`、`TestExpandEntity_MultiPatternMerge`、`TestExpandEntity_MergesCapabilitiesFromMultiplePatterns`。
- v2 检查 ID 独立，**加 `v2.` 前缀**（如 `v2.crm.crud`、`v2.q2c.lifecycle`——命名来自 `S3-0-estimate.md` §7.2 的「T12a 检查 ID」列）。**不能将 v2 所有失败降为告警。**
- 「未迁移能力显式 pending」是**登记义务**，不是可选项。盘点已识别 21 个「投影存在但未被消费」的 Pattern（`S3-0-estimate.md` §1.4），以及 37 个完全未被 lower 消费的 CapIR 顶层键。

#### D-exec-5 T12a / T12b / S3d 的分工

**背景**：若 S3d 切换要等 S4/S5b/T12b 全部完成，则切换时点会被新增能力的进度绑定；而新增能力本身不阻塞 v1 既有能力的等价性。两者混在一起会让切换无限期推迟。

**决策**：**T12a 验证机制与 v1 既有能力等价**；**T12b 随 S4/S5b 迁移新增场景**。**S3d 只依赖 T12a，不等待新增能力**；**切换必需验证 skipped 必须为零**。

**依据**：`00-decisions.md` §11 第 5 条。总索引「切换规则」同义：S3d 只要求 v1 既有能力等价，不等待 S4/S5b/T12b。

**后果**：「skipped 为零」当前**不可判定**——见 D-exec-7 与 §14 Q1。

#### D-exec-6 主体条件字段的断言口径

**背景**：角色条件字段在编译期**不裁**（D-dp-8），因此 `data.projection.yaml` 的键集是**所有角色可见字段的并集**——比任何单个主体的实际可见集都大。直接拿它当断言基准，会对「不该出现的字段」误报通过。

**决策**：**主体条件字段的 HTTP 键集断言使用独立场景授权预期，静态 ReadShape 只是候选上界**。**无授权字段必须缺席**；**缺参场景先满足授权条件**。

**依据**：`00-decisions.md` §11 第 6 条。这是 D-dp-8（编译期不裁）与 D-wire-4（SRA 运行时 `visibleFields`）的直接后果。

**后果**：不能用「`data.projection.yaml` 的键集」当断言基准——那只导出编译期能确定的**上界**。

#### D-exec-7 切换前的快照纪律

**背景**：S3d 会删除 v1 管线并改名 v2 产物。「删除后不可回退」这句话不准确——代码可通过 Git 快照恢复。但**产物等价性无法在删除后重建**：若没有删除前的 v1/v2 产物快照，改名后即使发现差异也无从判断是「本来就不同」还是「改名引入的」。

**决策**：**S3d 前记录提交 SHA、v1/v2 产物快照与恢复方法**，改名删除后的 v2 产物**逐字节一致**。代码删除**可通过 Git 快照恢复，不宣称不可回退**。

**依据**：`00-decisions.md` §11 第 7 条。

**后果**：「不宣称不可回退」是**诚实性要求**——代码可回退，但**产物等价性无法在删除后重建**（`gap.md` GAP-001「何时必须关闭」节的论证）。因此 T12a 的闸门必须在删除**之前**跑通。

#### D-exec-8 诊断码映射的单一所有权

**背景**：本计划涉及 233 个码的重编号，且 S2a、S4、S6a、S7a 都会提出新码需求。若各自分配，会出现并行命名空间——两套号表共存时，「这个码归谁」无法回答。

**决策**：**诊断码唯一映射由 S2a 维护**，**S4 RFC 引用并确认**；**变更同步映射表，不得并行另定命名空间**。

**依据**：`00-decisions.md` §11 第 8 条。

**后果**：本 ADR §11 列出的全部码需求**统一汇总给 S2a**，其他任务不自行分配（例外已明确标注：`MET-*` → `PAT-RPT-*` 的命名空间需进 S4 RFC 议题——勘误 E9；但**分配权仍在 S2a**）。

---

## 13. 跨项目实证后的迁移约束

本节逐条对应 `00-decisions.md` §12。**核心纪律**：§12 明确区分「**未接线**」与「**已落地**」——未接线的 CapIR **不是**既有行为。

#### D-mig-1 S3-0 提前于 ADR/S1

**背景**：D-base 的可行性前提（CapIR 是否含完整字段信息、跨后端 helper 是否可移植、lower 是否必须读 BIR）在决策时**都还没有实测答案**。若先写决策再盘点，决策可能建立在错误前提上——D-base 自身就曾被 S3-0 报告标为「触及可行性前提」。

**决策**：**S3-0 提前于 ADR/S1**，盘点 Kernel、Pattern、Lower 和模板的真实行为；**本轮审查只提供发现，不代替完整报告审批**。

**依据**：`00-decisions.md` §12 第 1 条。已执行：见 `S3-0-estimate.md` 与裁决记录 `S3-0-decisions.md`。

**后果**：本 ADR 的事实基础来自 S3-0 的实证盘点，而非推断。**但盘点结论本身曾被复核推翻过一次**（D9/V6，见 §13 末），说明**盘点结论也需复核**。

#### D-mig-2 CapIR 必须承载可移植语义快照

**背景**：D-base 说「Renderer 只读 TIR 是可保留的边界」，但这只证明了**渲染阶段**的边界。若 CapIR 缺字段与关系语义，新 lower 就必须回读 BIR——「只读 CapIR」破产，D-dp-7 的硬约束同时破产。因此需要一份**完备的 CapIR 输入契约**来承担可移植性证明，而不是靠架构口号。

**决策**：**CapIR 必须承载 lowering 所需的可移植语义快照**。普通字段、复合类型参数和关系语义**由前半段规范化提供，不能强行归入 Pattern**；**不复制** sc-mini 含物理表名的 CapIR。

**依据**：`00-decisions.md` §12 第 2 条。CapIR 输入契约由 `S3-0-estimate.md` §7.1 批准：
- **§7.1.1 三类来源**：**（甲）当前已有**（lower 已在读的 `EmitSchema`/`Endpoints`/`APIs`/`Menus`/`Pages`/`Computed`/`Constraints`/`Lifecycle`/`Permissions`/`FieldGrants[].Field`/`DeleteSemantics`/`DocumentFlow`/`MultiCompany`）；**（乙）前半段 Kernel 规范化新增**（实体字段全表、默认值、必填、唯一、decimal scale、money currency、quantity unit、address 子字段、关系基数/强度/on_delete、字段级 `Source`、`ListCols`/`FormFields` 缺省规则）；**（丙）Pattern 展开新增**（master-detail 的 `Relations[]`、lookup 全套、`tree` 全套、`OptimisticLock`/`SystemFields`、`Lifecycle.TerminalState`/`FieldRules`、`Transition.Guard`、`Permissions.RequiredOwner`/`OwnershipTarget`、`FieldGrant` 的 `ReadableBy`/`WritableBy`/`Mask`/`Exportable`/`Searchable`/`Storage`/`WhenOverrides`/`ProfileName`、`Stakeholder`、`Assignment`、`Notification`、`AuditLog`、`Approval`、`Sequence`、`Snapshot`、`Ledger`、`ImportExport`、`Paginated`/`CursorSupport`/`StableSortColumn`/`DefaultPageSize`/`MaxPageSize`/`PerContextPageSizeOverrides`、`Validatable`、`WebhookEndpoints`/`AllowedWebhookEvents`、`Reporting`、`SoDConstraints`、`EndpointCap.Guards[]`）。
- **§7.1.2 硬约束**：**不含物理表名/列名/框架词法**。当前 `tir.Column.Name` 是物理列名（`lower.go:250`）、`tir.Resource.Table` 是物理表名（`lower.go:305`）——**新契约必须把物理名留给 target 词汇表或 `Enrichment` 派生层，不能进 CapIR**。
- **§7.1.3**：`Enrichment`（`internal/pass/relation.go:5-15`）当前只在 lower 内部流转；建议保留独立的 `PhysicalNames` 中间层（因为 `FKName(target) = ToSnake(target)+"_id"`（`naming.go:53`）是**跨 target 的约定**，不是 Laravel 词法）。**双向关系强校验**（`relation.go:99-131`）是 BIR 级不变量，须在 Kernel 规范化阶段保留，**不能只存在于 lower**。

**后果**：
- 「不能强行归入 Pattern」是一条**反向约束**：有些语义（如字段全表、address 六子字段清单）**不属于任何 Pattern**，必须由 Kernel 规范化提供。
- 「可移植性证明」由**这份输入契约**承担，**不由「Renderer 只读 TIR」这句架构口号承担**（呼应 D-base 的后果）。
- 权限是**三条正交轴**：① 对象/动作（`Permissions.Roles[]{Role,Actions[]{Action,Scope}}`）② 记录级（`OwnershipField`/`OwnershipActions` + `FieldGrants[].Predicate`）③ 字段级（`FieldGrants[].ReadableBy`/`WritableBy`）。当前只有 `Field` 名被读（`lower.go:599 restrictedFieldSet`），且**语义是「剔除」而非「按角色授权」**——必须修正（D-exec-1）。

#### D-mig-3 v1 等价的范围

**背景**：「v1 等价」若不逐项列举，S3d 切换时无从判断「可以删 v1 了」。范围若不明确，容易出现两种误判：把 v1 实际**没有**的行为当成回归（虚增工作量），或把 v1 **有**的行为漏检（静默回归）。

**决策**：**v1 等价**包括：
- **生命周期独立 transition 路由**（✅ 已确证存在，见下 D-mig-3a）；
- **直接更新状态的拒绝规则**；
- **分页 envelope**；
- **CEL**；
- **关系**；
- **权限**；
- **decimal/money/quantity/address 的存储与响应契约**——⚠️ **此项已被 D-money 变更**（见下）。

且：**不得等 S5b 或 Gin 新增任务才处理**。

**依据**：`00-decisions.md` §12 第 3 条。范围登记见 `S3-0-estimate.md` §7.2（6 样例 × 12 列）与 §7.2.1 三类登记。

**后果**：T12a 的 v1 等价检查按此逐项对照。**「已交付 / 已有缺陷 / 新增能力」三类必须严格区分**（见 §13 末的三类登记）。

#### D-mig-3a V6 / D9：v1 确实生成独立 transition 路由

**背景**：S3-0 盘点报告的 §7.3 与 F4 记载「**本次未找到「独立 transition 路由」的生成代码**」，并把它列为 V6 阻塞项——若 v1 真的没有这条路由，§12 的 v1 等价范围就需要修正为「v2 新增」，S3a-2 的工作量与性质也随之改变（复现 vs 新建）。

**决策**：**v1 确实生成独立 transition 路由**，S3a-2 需**复现**而非新建。`00-decisions.md` §12 的该项**成立，无需修正为「v2 新增」**。

**依据**：人审复核（`S3-0-estimate.md` §10.4）**推翻了盘点报告的原推断**。实测证据：`templates/laravel/overlays/scc_api.php.jet:20-24`——

```
{{- if .HasTransition }}
Route::post('{{ .Path }}/{{ .Parameter }}/transitions/{action}',
    [{{ .Controller }}::class, 'transition']);
{{- end }}
```

端到端复现：`examples/quote-to-cash` → `Route::post('quotes/{quote}/transitions/{action}', …)`；`conformance/level-2/procurement` → `Route::post('purchase_orders/{purchase_order}/transitions/{action}', …)`；`examples/crm` → 无（该样例未用 lifecycle，`HasTransition=false`，符合预期）。

**原推断错在哪**：只看了 `crudActions`（`internal/pattern/crud.go:9`）与 `laravel-cap/overlays/registry.yaml` 的 `actions` 闭集（5 个 CRUD 动词），而 transition 走的是**模板里额外的第三条路由**，不经过该闭集。**原证据只能证明「CRUD 动词表里没有 submit」，不能证明「没有 transition 路由」——这是从缺失证据推断不存在。**

**后果**：S3a-2 的约束由「复现或新建」改为「**必须复现既有形态**」，落点明确为 `scc_api.php.jet` 的 `HasTransition` 分支。**D9 阻塞解除。** 这条同时是一个**方法论登记**：从缺失证据推断不存在，是本轮已犯过一次的错误。

#### D-mig-4 target 机制拆分与金额精度

**背景**：D-target 要求「编译器不绑定任何目标」，但盘点发现父项目在 Go 里拼 PHP 字面量、sc-mini 把 `decimal` 映成 `float64`/`REAL`。若不逐维度拆开判定，「多目标」会停在声明层——编译能过，但每个 target 都要人肉修。

**决策**：**target 机制拆分语言表达式和 SQL 方言能力，`unsupported` 必须报错**；**共享 Go helper 不能作为 Laravel 实现**。**父项目金额不退化为 float64/REAL。**

**依据**：`00-decisions.md` §12 第 4 条。目标差异表（`S3-0-estimate.md` §7.3，12 行 × 5 列，含负责人）逐项给出判定：

| 维度 | 判定 | 负责人 |
|---|---|---|
| Go 表达式（guard） | 需重新实现（Laravel 侧）；Go 侧可复用 sc-mini `context_guard.go` 的谓词→Go 拼装思路 | S3b / S7c |
| PHP 表达式 | 需重新实现（`phpParamMap` / `phpAssocMap` 违反 D-target） | S3b |
| JS/TS 表达式 | 需核实并重新实现（`CellExpr` 疑似死字段，F3） | S3b / S6a |
| SQLite SQL | **unsupported（当前轮）**——父项目 v1 只承诺 MySQL | S7c |
| MySQL SQL | 需重新实现（sc-mini 的 `filterSQL` 是 SQLite 风格，只适用 gin+SQLite） | S3b |
| 精确数值 | **unsupported（sc-mini 的 decimal 映射不可复用）** | S3b + T12a |
| JSON 类型 | 需重新实现（`ItemsKey` 由 target 声明） | S3b |
| 生命周期接口 | 需重新实现，但**必须复现既有形态**（D-mig-3a） | S3a 首批 |
| 分页 envelope | 需重新实现（target 声明三键） | S3b + T12a |
| 认证/RBAC/审计/乐观锁 | **sc-mini 不提供等价证据**（单角色基线） | S1 / S3a |
| i18n | 需重新实现（且 sc-mini 的输出全部绕过 `emit.Writer`） | S6b |
| 分析/analytics | 需重新实现，且**部署假设完全不同** | S7a / S7b |

**后果**：`unsupported` 必须报错是**硬要求**——静默降级会让「编译成功」失去意义。sc-mini `templates/gin/target.yaml:35,54` 的 `decimal: float64` / `REAL` **不可复用**（R8）。

#### D-mig-5 D-money：`money` 改 int 存储（**已批准的 v1→v2 变化**）

**背景**：BIR 0.3 的 `money` 展开为 `decimal(19, scale)` + 币种列（RFC-0015）。裁决改为 int 存储。

**决策**：**`money` 类型使用 `int` 存储，以分为单位**。前端编辑与展示使用**专门的金额组件**，**无需在 SQL 层换算**；**彻底消除浮点运算问题**；`json_encode` 对整数的输出是确定的，规避了 F5 那个未实测的 JSON 序列化风险。

**依据**：人审裁决 **D2**（`S3-0-decisions.md` §3.2）。三条理由如上。

> ⚠️ **这是对 `00-decisions.md` §12 的已批准偏离，必须显式登记。**
> §12 写「v1 等价包括 decimal/money/quantity/address 的**存储与响应契约**」，
> 而本裁决**改变了该契约**。`S3-0-decisions.md` §3.2 末与 §4 末均明确要求：
> **需在 S0-adr 中显式登记为「已批准的 v1→v2 变化」，否则 T12a 的 v1 等价检查会把它判为回归。**
> **本节即为该登记。**

**影响面（需 S3a 逐项落地，共 6 项）**：

| # | 受影响处 | 现状 | 需改为 | 归属 |
|---|---|---|---|---|
| 1 | `internal/pass/field_expand.go:35-50` | `money` 展开为 `Type: "decimal"` + `Scale` | 展开为 `Type: "bigint"`，**币种列保留** | S3a-4 |
| 2 | `internal/bir/field_types.go:31,132` | `FieldScale` 默认 2、上限 8 | int 存储下 scale 失去意义；**需定 int 位宽** | S3a-4 |
| 3 | `crud_backend_vm.go:332-334` 的 `casts` | 只对 `enum` 加 cast | **`money` 需显式声明为整数类型**，否则 PHP 侧会当字符串或浮点处理 | S3a-4 / S3b |
| 4 | `crud_backend_vm.go:180` 的 `phpParamMap` | 把 CEL 变量映射到 `'decimal'` 等 | 映射到 `'int'`，否则 CelEvaluator 类型强转错误 | S3a-4 |
| 5 | `examples/procurement` acceptance 断言 | 断言金额为 `123.45` 形态 | 断言 `12345`；**这是必然的断言改写** | T12a |
| 6 | `docs/rfcs/RFC-0015` 字段类型系统 | `money` → `decimal(19,scale)` + 币种 | **需出修订**（RFC-0015 已 `accepted`，改它需走 RFC 流程） | S4 RFC |

**与 §12 的关系**：§12 写「父项目金额不退化为 float64/REAL」——本裁决**符合**该约束（int 比 decimal 更远离 float）。但 §12 同时写「v1 等价包括 decimal/money/quantity/address 的存储与响应契约」——**本裁决改变了该契约**。

**后果**：
- **两个参数仍待补充**（`S3-0-decisions.md` §3.2）：**int 位宽**（建议 `bigint`——`int` 最大 2147483647 约 2147 万元不够；`bigint` 最大约 9223 万亿元，够绝大多数场景）；**非「分」单位怎么办**（`quantity` 是否也用 int？JPY 等无小币种货币如何表达？若放弃 scale，则 `money` 与 `int` 的差别只剩币种列）。**这是 §14 的 Q2（高优先级）。**
- **这两项参数不影响 S3a-0 的类型骨架**（`S3-0-decisions.md` §6），故不阻塞 S1/S2a/S3a-0。
- **T12a 必须把此项登记为「已批准的 v1→v2 变化」**，否则会判为回归（这是本节存在的唯一理由）。
- V5 相应由「decimal 存储不变」变更为「**已由 D2 裁决为变化**」——它是 V1–V7 中**唯一**被裁决为「变化」的一条（`S3-0-decisions.md` §4）。

#### D-mig-6 D3：`Validatable` 暂不删除

**背景**：S3-0 盘点报告把 `Validatable` 列为「零消费」，建议「待人审移除」。但移除需同步改 `validation.go` / `merge.go` / capir schema / golden 四处，代价与收益不对等——而它可能是未来某个 target 的必要信号。

**决策**：**`Validatable` 暂不删除**，在 S3a 的 CapIR 输入契约中登记为「**已声明但当前无消费点的扩展点**」。**不实现消费逻辑，也不删除。**

**依据**：人审裁决 **D3**（`S3-0-decisions.md` §3.4）。事实：`Validatable` 是 `internal/capir/types.go:98-99` 的**布尔标志位**（`capir.EntityCapabilities` 的一个字段），**不是** `DefaultRegistry()` 里的 Pattern 条目；唯一置 true 处是 `internal/pattern/validation.go:167`（`validation` Pattern 的 Expand）；合并规则在 `internal/pattern/merge.go:460-463`（任一来源 true 则 true；两来源都 true 但值不同则冲突）。「零消费」结论核实**成立**：`grep -rn "Validatable" internal/` 只命中定义、合并、置位三处，**无消费点**；实际生效的是 `validation.go:166` 的 `Constraints` 字段。

保留理由：`validation.yaml` 是**已注册的 Pattern**（`conformance_level: optional`），它会产出 `Constraints`；`Validatable` 与 `Constraints` 是同一事实的两种表达；将来某个 target 需要知道「此实体已装配校验器」时，`Validatable` 正是那个信号；它也是「声明了 vs 实现了」诊断的天然检查点。代价：几字节 IR。

**后果**：删除需同步改 `validation.go` / `merge.go` / capir schema / golden，代价大于收益。**若 S3a 发现它确实无用途，届时再单独裁决删除**（避免现在为未来的判断买单）。**D3 三档中另 14 个零消费能力尚未逐档确认**——是 §14 的 **Q11**（中优先级）。

#### D-mig-7 D4：provenance 分层承载

**背景**：sc-mini 的 TIR **完全不带 `Source`**，而父项目的 `PROC-TRACE-001` 是 Level 1 规范条款且有 `TestTraceabilityMandatory` 强制。若照搬 sc-mini 的 TIR 形状，会直接违反父项目的 conformance 门禁。

**决策**：**CapIR 层保留完整 provenance**；**v2 TIR 层新增可选的旁挂 trace 文件，不污染 TIR 本体**。

**依据**：人审裁决 **D4**（`S3-0-decisions.md` §2.2）。依据链：
- `PROC-TRACE-001` 是 `spec/06-processing-and-diagnostics.md` **§7.1 的 Level 1 正式条款**（"MUST attach a non-empty source reference to every derived table, column, resource, relation, endpoint, constraint, menu, page, page field/column, and API node… Missing provenance is a conformance failure."）；
- `internal/conformance/traceability_test.go:23` 有 `TestTraceabilityMandatory` 强制；
- `internal/tir/types.go` 现有 **23 处** `Source` 字段；
- 而 sc-mini TIR **完全不带** `Source`。

**后果**：**约束**——旁挂方案**不得削弱 `PROC-TRACE-001` 的可执行性**。**若 S3a 发现旁挂后 traceability 测试无法覆盖，等价性须重新论证。** 这是本裁决的硬边界，不是「实现细节」。归属 **S3a-0**（类型骨架必须先定）。

#### D-mig-8 D5：累计字段的可表达性

**背景**：H1 现状是 **Receipt → SalesOrder `received_cents` 硬编码 hook**（`internal/pass/documentflow_lower.go:113-151 attachReceiptTransitionHooks`），**实体名、字段名、动作名全部硬编码**：`entityByName["Receipt"]`、`entityByName["SalesOrder"]`、`findField(order,"received_cents")`、`findField(receipt,"sales_order")`、`findField(receipt,"amount_cents")`、`entityHasCompleteTransition(&receipt)` 里的 `m["action"]=="complete"`、`Kind: "increment_reference"`。产出 `tir.TransitionHook`，被 `crud_backend_vm.go:445-450` → `controller.php.jet` 消费，**无任何声明来源**。

**决策**：**收款额累计进订单已收额**（`received_cents` 累计）。**编译器本轮的义务仅三项**：
1. `received_cents` 这类**累计字段必须可表达**——需要一个「字段可被 transition 累加」的载体（sc-mini 的 `ledger` Pattern 有 `on_transition` 结构，父项目待评估）；
2. 累加必须**类型正确**——按 D-money 裁决，金额为 int 存储，**累加不得引入浮点**；
3. **不实现**任何具体的退款/负数/多币种业务规则。

**依据**：人审裁决 **D5**（`S3-0-decisions.md` §3.6，owner 纠正后收窄）。owner 指出「**业务类的决策与编译器无关，不应在目前决策并实现**」。

| 项 | 归属 | 本轮状态 |
|---|---|---|
| `received_cents` 累计进订单已收额 | **已裁决** | S5 实现 |
| 收款额如何累加（触发时机、幂等） | 编译器提供累加表达；业务何时触发由 Pattern 定 | 部分 |
| **退款如何处理** | **业务决策** | ❌ 不在本计划，需专门业务专题 |
| **负数是否允许** | **业务决策** | ❌ 不在本计划 |
| **多币种** | **业务决策** | ❌ 已有专门的多币种专题任务 |

**依据（承载落点）**：`ledger` 已有 `OnTransition *LedgerTransitionCap{Kind,Name,Events}`（`capir/types.go:158`）和 `AdjustSemantics`。⚠️ 但 **`ledger` 当前零消费**（`S3-0-estimate.md` §1.3 第 16 行），所以**这不是「接线」而是「新建一条落线」**。

**后果**：
- **边界提醒**：若 S5 实现时需要「退款」概念，**停下等人审**，不要自行推断。这与 GAP-002（软删除 trait 缺失）同理——**属业务语义，不是编译器该替用户决定的事**。
- **方法论登记**（`S3-0-decisions.md` §5 末的教训）：owner 已在裁决「多币种推迟」后，报告仍把退款/负数的场景表挂在待裁决清单里，**实际上是在要求用户替编译器做业务决定**。判据：**若某个问题的答案会因公司而异、因财务制度而异，就不该出现在编译器的决策清单里。** 本 ADR 已按此判据把该表移除。
- `00-decisions.md` §12 第 5 条要求：「Receipt → SalesOrder 硬编码 hook 等现有专用行为**必须有声明来源或经用户明确批准移除**；**当前缺陷与迁移回归分别登记**」——本决策满足前半句（建模为声明来源）。

#### D-mig-9 D7：acceptance 执行入口转 GAP-001

**背景**：T12a 要求「四套 target 的必需 T1/T2 全部实际执行且 skipped 为零」。但仓库无 CI 目录、`examples.sh` 只有一行，注入式 acceptance 无任何自动执行入口——**闸门无法执行**。这不是「会失败」，是「不可判定」，后者更危险。

**决策**：**转为 gap 登记**（`gap.md` **GAP-001**：生成应用的 acceptance 测试无自动执行入口）。**T12a 落地时必须补上执行入口。**

**依据**：人审裁决 **D7**（`S3-0-decisions.md` §3.5），经 lead 独立复核成立。事实：`.github/` 目录**不存在**；`examples.sh` 单行无换行（`go run ./cmd/scc compile examples/crm -o output`）；注入式 acceptance 引用在 CI 配置中**零命中**；而 `conformance/level-2/COVERAGE.md:32-35` 声称「CI executes it against MySQL 8…」。**即：测试文件在，声称的 CI 不存在。**

**后果**：
- **这不是「闸门会失败」，是「闸门无法执行」——更糟，因为失败可见，不可判定不可见**（`gap.md` 原话）。
- T12a 要求「四套 target 的必需 T1/T2 **全部实际执行且 skipped 为零**」——无执行入口则**该闸门不可判定**。
- ⚠️ **时序说明（lead 已复核，非冲突）**：裁决记录写「GAP-001 必须在 S3d 之前关闭」；`gap.md` 写「**S3d 之前**。具体节点：**T12a 落地时**建立」。**本 ADR 以 `gap.md` 的节点为准（T12a 落地时），且必须早于 S3d。** 二者不冲突——依赖图有 `T12a → S3d` 边（`README.md` mermaid 第 78 行），因此「T12a 落地时建立」蕴含「S3d 之前关闭」。**留 Q1 是为请人审确认节点表述统一，非发现矛盾。**
- 建议形态：先落本地脚本（`compile → composer install → php artisan migrate → php artisan test` + `npm ci && npm run typecheck && npm run build`），**CI 化另议**。

#### D-mig-10 聚合闭集接受 ≠ 所有执行路径支持

**背景**：闭集只保证「可表达」，不保证「可执行正确」。若把「`agg` 闭集接受了 `median`」当作「`median` 已正确实现」，就会把错误实现放过去——而聚合错误往往只在特定数据分布下暴露。

**决策**：**聚合闭集接受不代表所有执行路径支持。** metrics 的 **`median`→`COUNT(*)` 实证**必须作为**迁移负向参照**，S4/S7 按结果**逐操作**验收。

**依据**：`00-decisions.md` §12 第 6 条。这与 D-met-2 的闭集决策配套——**闭集只保证「可表达」，不保证「可执行正确」**。

**后果**：S4/S7 不得以「闭集已接受」跳过逐操作验证。同类纪律见 GAP-003（determinism 闸门是**绿的，但盲了**——三个 determinism 检查无一编译含 document-flow 线复制的输入）。

#### D-mig-11 分析运行时的成本与部署假设

**背景**：sc-mini 的分析运行时把 `SCMiniReplace`（指向开发机源码树的相对路径）写进生成的 `go.mod`。这样的产物**离开开发机就不能构建**——而分析资产的复制（`analytics_session.go:34-52`）本身是随产物走的，因此「资产根」必须也随产物走，不能引用开发机路径。

**决策**：**分析运行时成本按完整请求时编译依赖闭包估算**，**部署不依赖开发机绝对路径或本地源码 replace**。

**依据**：`00-decisions.md` §12 第 7 条。盘点证据（`S3-0-estimate.md` §7.5.2）：`internal/pass/analytics_session.go:55-68` 用 `filepath.Rel(backendOutDir, scMiniRoot)` 计算 `tir.AnalyticsSession.SCMiniReplace`，**写进生成的 `go.mod`**——即生成的应用 `go.mod` 含一条**指向开发机源码树的相对路径 replace**。

**后果**：
- `scMiniRoot` 是「sc-mini 模块根」，在父项目里**不存在对应物**。要么让 S7 声明等价的「分析运行时资产根」，要么改为发布到内部 module 并去掉 replace。**归属 S7b。**
- 部署资产（BIR、`patterns/registry`、analytics SQL target）被 `AttachAnalyticsSession` 复制到产物（`analytics_session.go:34-52`），因此「分析运行时资产根」必须**随产物走**，不能引用开发机路径。
- 「完整请求时编译依赖闭包」的实测闭包见 `S3-0-estimate.md` §7.5.2（`go list -deps ./internal/pass` 的 14 个 sc-mini 内部包）——成本基数以此为准，**不用单文件行数估算**。

#### D-mig-12 三类登记：已交付 / 已有缺陷 / 新增能力

**背景**：`00-decisions.md` §12 明确区分「未接线」与「已落地」。S3-0 盘点发现 **21 个 Pattern 是「投影存在但未被消费」**、**37 个 CapIR 顶层键完全未被 lower 读取**——若把这些算作「v1 已有能力」，T12a 会要求 v2 复现根本没实现的东西。

**决策**：**逐项登记「已有缺陷 / 已交付行为 / 新增能力」三类**，严格区分。**未接线的 CapIR 不是既有行为。**

**依据**：`00-decisions.md` §12 的「未接线 ≠ 已落地」区分。盘点已按此原则完成三类登记（`S3-0-estimate.md` §7.2.1）。

**（甲）已交付行为**（21 项，v1 产物实证存在）：5 动词 REST；Form Request 校验（8 种约束）；migration 列片段（8 种）；逻辑名↔物理列映射（`FieldMaps`/`FilterableMap`/`SortableMap`/`apiResourceFieldVM`）；Laravel `paginate()` envelope（`data`/`links`/`meta`，`per_page` 默认 20 上限 100）；关键字搜索（`keywords` + `SearchFields` 白名单，`LIKE %kw%` OR 串联）；白名单过滤（`filter[logical]=value`，支持 `in`/逗号分隔多值）；白名单排序（`sort` + `sort_dir`，默认 `orderByDesc('id')`）；白名单 eager-load（`with=rel`，仅 `belongsTo`）；生命周期 transition 路由（见 D-mig-3a）；document-flow derive（含行级复制、`allow_rederive: once` 幂等、`source_gate` 状态门）；multi-company 分区注入（create 注入 + list scope + 表单剔除）；soft delete（专用 migration + 模型 trait——⚠️ 见 GAP-002，trait 实际缺失）；lookup sentinel 保护（destroy 拒绝 sentinel 行、update 拒绝改 sentinel 行的 display 列）；`conditional_required`（选 sentinel 行时必填 reveal 字段，服务端查目录表）；CEL computed/constraints 后端求值 + 参数类型强转；RBAC Policy 生成（角色×动作矩阵 + ownership + 分区断言）；CurrentSubject 契约 + Laravel 实现；复合类型 money/quantity/address/decimal（列、API 键、约束、前端 scale/currency/unit/keys）；前端 9 种字段控件 × 4 个 slot（`widgets`/`field_init`/`field_setup`/`field_mount`）；菜单 / 路由 / API 客户端生成。

**（乙）已有缺陷**（8 项，v1 现状，**非迁移引入**）：

| # | 缺陷 | 证据 | 归属 |
|---|---|---|---|
| 1 | `led-erp` + `laravel` 编译失败（`soft_delete_migration.php.jet` 缺失） | 实跑报错原文；根因 `crud_backend.go:43 defaultBackendCRUDPaths()` 无条件设 `SoftDeletesMigration`，而 `templates/laravel/`（非 `-cap`）无此模板；`ops.go:68-95 backendPathsFromStep` 也无覆盖分支 | **S3b**（已由 R2 修复模板，但登记保留） |
| 2 | `crud-behaviors.system_fields` 的 YAML（array）与 Go（struct）形状不一致 | 实跑 `PAT-002`；`crud-behaviors.yaml:49-56` vs `crud_behaviors.go:45-50`；测试只测 map 形式 | **S2a** 或独立修复 |
| 3 | `restrictedFieldSet` 把「按角色授权」退化为「全员剔除」 | `lower.go:599-608` + 注释自述 | **S1 / S3a**（V4 语义修正） |
| 4 | `scc` 生成了 Policy，但 `packages/sra-laravel/README.md` 声称不生成 | 两侧文件原文 | **D6 待裁决**（§14 Q12） |
| 5 | 无 CI / 无 acceptance 执行入口 | `.github/` 不存在；`examples.sh` 单行 | **GAP-001**（D-mig-9） |
| 6 | `internal/bir` → `internal/pattern` 反向依赖 | `go list -deps`；`types.go:27`、`validate.go:124-125` | **S3a-0**（D-exec-3） |
| 7 | `internal/conformance` 在途代码曾破坏 `go build` | 编译错误原文（`closedset.go:65`、`:110`） | **已修复**（T0 完成）；登记保留 |
| 8 | `scc` 仓库根的 `scc` 二进制可能过期 | README §4.8 已警告 | 纪律：现编到 `/tmp` |

**（丙）新增能力**（v1 **没有**，S3a/S3b 引入；**不得写成「已交付」**）：L4 WireContract（五键分页 + `ReadShape.ListKeys/GetKeys/AuthTrimmed`）；L3 请求限定闭集（`tir.Source.QueryKeys/FilterKeys/LookupKeys`）；`tir.EntityScope`（命名切片）；`tir.Guard` 结构化谓词（替代/并行 CEL）；`tir.Service`（command/export，`ContractFile` 每次重写 + `ImplFile` once）；`tir.Metric`/`Range`/`Breakdown`；`tir.Display`（reference label）；`tir.Ref.Alias`（自引用别名）；`tir.Field.WriteOnly/Sensitive/NoList/NoForm`；`detail` 页面种类；`mode: create|edit`；`tir.Page.Layout/Shells/RelatedLists/Actions`；self-target 的 `abi`/`verify:`/`runtime:`（T1/T2）；Data Projection 三段产物（`views`/`entities`/`wire`）。

**后果**：
- **「已交付」21 项是 T12a v1 等价检查的基线**；「已有缺陷」8 项**不得**在 S3d 切换时被当成 v2 引入的回归；「新增能力」清单是 T12b 的起点。
- 另有 **37 个完全未被 lower 消费的 CapIR 顶层键**（`S3-0-estimate.md` §1.4）：`allocate_on`、`approval`、`assignment`、`audit_log`、`balance_key`、`buckets`、`candidate_roles`、`catalog_role`、`code`、`compose`、`directions`、`display_field`、`emit_schema`、`events`、`field_grants`、`guards`、`import_export`、`ledger`、`mask`、`max_page_size`、`metrics`、`mode`、`multiplicity`、`notification`、`predicate`、`readable_by`、`reporting_capabilities`、`reporting_queries`、`reset`、`sequence`、`stakeholder`、`stream_export`、`subject_types`、`system_fields`、`validatable`、`watch`。其中 `catalog_role`/`display_field`/`sentinel_field`/`sort_field`/`system_fields` 属**双轨**——CapIR 有投影，但 lower **从 BIR 重新解析**了一遍（`lookupCatalogMeta`、`crud.go` 硬编码）。
- **双轨是 D-base「不让新 lower 回读 BIR」的第一处硬冲突**（H3）：新 lower 必须改读 CapIR（`ec.SentinelField`/`SortField`），否则 CapIR 的 lookup 投影永远无效。
- 批次划分见 `S3-0-estimate.md` §7.4.3（S3a-0 至 S3a-5，6 批次）；README 依赖图的两条约束核对：「不把 v1 生命周期兼容延期到 S5b」✅（生命周期在 S3a-1/2）；「不把采购类型兼容延期到 S7c」✅（quantity/decimal 在 S3a-4），⚠️ 但**需在 S3a-1 就把 `columns.decimal` 与 `constraints.numeric` 的 target 映射做对**，否则 S3a-4 会被迫返工。

---

## 14. 待决问题

本节列出**本 ADR 无法自行决定**的事项。按纪律 5，**不擅自改动 `00-decisions.md` 的决策**。

> **本 ADR 已于 2026-10-04 由 owner 批准为 `accepted`。** 下表中 **Q2 / Q13 / Q15 / Q16 / Q17
> 已关闭**（见 §14bis / §14ter），**剩余 12 项均为「方向已定、执行期细化」**——
> 建议已完整，批准即执行，**不阻塞 S1 / S2a / S3a / S3b 的启动**。
> 唯一的实现期回填项：Q17 的 `Mask.Default` 暂定 `***`，须在 S3a 落地前定其取值。

| # | 问题 | 优先级 | 建议 | 归属 | 来源 |
|---|---|---|---|---|---|
| **Q1** | GAP-001 关闭节点的**措辞统一**（非矛盾）：裁决记录写「S3d 之前关闭」，`gap.md` 写「S3d 之前，具体节点 T12a 落地时建立」。lead 已复核二者一致——依赖图有 `T12a → S3d` 边，后者蕴含前者。请确认以 `gap.md` 的节点表述为准 | 低 | 确认表述；如需统一，修订 `S3-0-decisions.md` §3.5 | 人审（文档同步） | `gap.md` GAP-001 vs `S3-0-decisions.md` §3.5 |
| ~~**Q2**~~ | ~~D2 的 int 位宽；`quantity` 是否也用 int；JPY 等无小币种货币如何表达~~ | — | ✅ **已裁决 2026-10-04**，见下方 **Q15 补充裁决** | — | — |
| **Q3** | D1 实施约束 4 的落实：「走前端可见」的**具体清单**（`validation` / `field-security.when` 的每条约束） | 中 | 原则已定，名单需 S3a-0 盘点后确定。**不阻塞批准**——它是实现期的清单盘点，非方向选择 | S3a-0 | `S3-0-decisions.md` §2.1 待办框 |
| **Q4** | D8：V1 / V2 / V3 是否接受 §4 建议（分页 envelope 键名、reference 多 label 键、读侧键集闭集化） | 中 | V1 接受但**保留 `data` 为默认**（target 声明 `ItemsKey`，默认值不变则现有断言不必改写）；V2 接受（属响应**增**字段，不破坏既有读取）；V3 接受但**分两步**（先让闭集可声明、默认仍全投影，再逐步收窄） | S3a-1 | `S3-0-decisions.md` §4 |
| **Q5** | `reporting.ranges`：一个 stat-bar 跨多个实体时，各宿主上同名 range 定义不一致，**报诊断**还是改成应用级词汇 | 中 | **报诊断**（推荐）；应用级词汇会加厚 BIR，不推荐 | S4 RFC | `00-decisions.md` §4 |
| **Q6** | H4 `edit-prefill` 是否进本轮 | 中 | 盘点发现 **v1 连可写字段的 prefill 也没有**。若不进，必须**显式标 `pending`，不得写「已交付」** | S6a | `S3-0-estimate.md` H4 |
| **Q7** | F3：`tir.PageCol.CellExpr` 疑似死字段（无生成点、无消费点） | 中 | **不擅自删**。若 D-expr 要求前端可见表达式，这里是父项目本该承载降级诊断的位置 | S3a 首批核实 | `S3-0-estimate.md` F3 |
| **Q8** | D-output 的 manifest 覆盖面：9 类绕过 `emit.Writer` 的输出中，i18n 目录 / agent skill / session 资产**会被 D-output 的清理契约误清** | 中 | S2b 已交付 manifest 机制，但 **S6b/S7 交付时须确认覆盖面已扩** | S6b / S7a / S7b | `S3-0-estimate.md` §7.5.3 |
| **Q9** | 命名切片（scope）的位置 | 中 | 候选：search Pattern 的 `saved_views` 改为编译期声明 / lifecycle 的每个 state 自动派生同名切片 | RFC（§8 D-act-6） | `00-decisions.md` §7 |
| **Q10** | `INTERACTION.md` §2.3 / §9 的修订（跨槽关系三类、layout 与 split-pane 的分工） | 中 | 已由用户采纳三类划分；**本 ADR 不改 `theory/` 正文** | S6a | `00-decisions.md` §8 第 2/4 条 |
| **Q11** | D3 三档中**另 14 个零消费能力**的处置 | 中 | ① 接线（`field-security` 授权语义、`lifecycle` terminal/field_rules——v1 等价要求）；② 标 pending 并给出任务归属；③ 待人审移除。**不擅自移除任何一项** | S3a-5 | `S3-0-decisions.md` §5 |
| **Q12** | D6 Policy 边界：Policy 是编译产物还是运行时装配？ | 中 | **Policy 保持编译产物**（v1 已是 `policy.php.jet`），SRA 提供 `AuthzCompiler` 供其调用；`packages/sra-laravel/README.md` 的「`scc` 不生成 Policy」应更新为过时描述 | S3a-3 | `S3-0-estimate.md` R4 / D6 |
| ~~**Q13**~~ | ~~GAP-002 软删除：v1 是否承诺软删除？~~ | — | ✅ **已裁决 2026-10-04：承诺**，见下方 **Q16** | — | — |
| **Q14** | S6c 的 `INTERACTION.md` 修订与本 ADR §9 的登记是否需**并案** | 低 | 本 ADR 只登记不修订；若 S6c 只做 RFC，需确认 §9 的三分法与 layout 分工是否在 RFC 中一并定案 | S6a / S6c | `00-decisions.md` §8 |
| ~~**Q15**~~ | ~~`quantity` 的单位换算比例~~ | — | ✅ **已裁决并落地**：[RFC-0017](../rfcs/RFC-0017-unit-conversion.md) `accepted`，批次 1 已交付（`63731f8`）。见下方 **Q15 补充裁决** | — | — |
| ~~**Q16**~~ | ~~软删除的承诺范围~~ | — | ✅ **已裁决 2026-10-04：承诺 + 默认排除**，见下方 **Q16 / Q16 补充** | — | — |
| ~~**Q17**~~ | ~~`field-security` 授权语义~~ | — | ✅ **已裁决 2026-10-04：A + C**（`Mask.Default` 暂定 `***`），见下方 **Q17** | — | — |

---

## 14bis. owner 裁决（2026-10-04，已关闭）

### Q15 — Owner 裁决-2026-10-04（已关闭）

**裁决**：`quantity` **用整数**，且**同类计量单位之间必须可换算**（即声明换算比例）。

**背景与已核实的事实**：

- `quantity` 在 [RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)（**`accepted`**）中定义为
  `decimal` + 固定计量单位码，`unit` 匹配 `^[A-Za-z0-9]{1,16}$`，缺省 `scale: 2`；
  Lowering 展开为 `<name> decimal(19, scale)` + `<name>_unit varchar(16)`（常量）。
- [spec/02-kernel.md](../../spec/02-kernel.md) §2.4 第 83 行把 `quantity` 列为
  **Specified（0.3.0 + RFC-0015）**。
- **换算比例在现行规范中不存在**——`unit` 是**单个标签常量**，不是可换算的量纲。
  卫星列的注释也写明是「常量」（`internal/pass/field_expand.go` 的
  `compositeKeys` / `compositeColumns`）。

**后果**：本裁决引入**已 accepted 规范未定义的语义**。落地前必须先立 RFC 修订
RFC-0015 与 `02-kernel.md` §2.4，不能在 S3a 里顺手实现。三点待定：

| 待定 | 说明 |
|---|---|
| **换算比例的表达位置** | 候选：字段级 `conversions:` 声明 / 计量单位词典（应用级）/ target 词汇表。**这决定换算是业务语义还是 target 约定**——按本项目判据，若「换算比例换个 target 就变」则归 target，但计量单位换算本质是业务事实，**倾向业务侧声明** |
| **整数化与 `scale` 的关系** | 现规范 `quantity` 缺省 `scale: 2`（可存小数）。改整数后 `scale` 是否对 `quantity` 失效、`money` 是否受影响，需一并定案 |
| **换算的舍入规则** | 跨单位换算产生非整数时如何处理（进位 / 截断 / 报诊断）。**这是业务决策，编译器不应代决** |

**状态**：✅ **已关闭**。[RFC-0017](../rfcs/RFC-0017-unit-conversion.md) 已 `accepted`（owner 2026-10-04），
§11 五点全部定案；批次 1（规范变更）已交付（`63731f8`），批次 2/3 待派。
上述三点已在 RFC 中定案，见 RFC-0017 §4.1.5（标准单位 = 量纲内唯一 `standard` + 整数 `to_base`）与 §4.2（`scale` 降为 override）。

### Q16 — Owner 裁决-2026-10-04（已关闭）

**裁决**：**v1 承诺软删除**。

**依据**：[docs/patterns/crud.md](../docs/patterns/crud.md) §131 明文写
`delete_semantics: soft_delete` 语义为 `deleted_at IS NULL`；`00-decisions.md` §12 的
v1 等价清单含「直接更新状态的拒绝规则」，软删除是其组成部分。**承诺既成，撤回等于改 spec。**

**后果**：`soft_delete` 能力**不得降级为「未支持」**。S3a 必须补全缺失实现：

| 缺口 | 现状 | 需补 |
|---|---|---|
| **迁移** | ✅ 已由 `5a74c46` 补齐 `soft_delete_migration.php.jet` | — |
| **`use SoftDeletes` trait** | ❌ `model.php.jet` **不输出** → Eloquent 层仍**硬删** | 模板 + `modelVM` |
| **acceptance 覆盖** | ❌ 零覆盖 | 注入式验收 |

⚠️ **当前状态是「列已就位、trait 缺失」**——迁移建了 `deleted_at` 列，但模型不认它，
删除仍走硬删。这比完全未实现更危险：业务侧会以为软删除已生效。
登记为 `gap.md` **GAP-002**（open），**S3a 必做**。

> 📌 owner 于 2026-10-04 19:34 追加裁决了**「读取时默认排除软删除数据」**，
> 该要求需新增 BIR 表达位——见 §14ter 的「Q16 补充裁决」。

## 14ter. owner 第二轮裁决（2026-10-04 19:34）

### Q15 补充裁决 — 计量单位表（✅ **已落地：RFC-0017 `accepted`，批次 1 已交付**）

**裁决原文要点**：

1. **单独定义一个计量单位表**，含三部分：**计量单位分类**（量纲）、**与标准单位之间的换算比例**、**小数位数**（默认 2，**有的单位只能是整数**）。
2. **`money` 类似**（即也走一张表 + 小数位数字段），**但多币种之间的汇率不是固定的**——
   通常在业务模型上同时记录本币金额，按当时汇率计算，**可由业务实现，与编译器无关**。
3. **单位换算时一般四舍五入，但也应该交给 target 决定。**

#### 与现行规范的三处冲突（已逐条核实）

| # | 冲突 | 依据 |
|---|---|---|
| 1 | **「计量单位分类 + 换算比例」在规范中不存在** | [RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md) 只定义 `unit` 为**单个标签常量**（`^[A-Za-z0-9]{1,16}$`）；[spec/02-kernel.md](../../spec/02-kernel.md):83 同。无 dimension、无换算比例 |
| 2 | **「有的单位只能是整数」与 `scale` 缺省 2 冲突** | RFC-0015 表格：`quantity` 的 `scale` **缺省 2**（即可存小数）；`defaultScale = 2`、`maxScale = 8`（`internal/bir/field_types.go`）。整数化后 `scale` 对 `quantity` 须失效或改为由单位表决定 |
| 3 | **「舍入由 target 决定」是新的分层决定** | 现行规范无舍入概念。这与 §8.6 的判据**方向一致**（约定归 target），但需在 spec 中显式登记，否则实现者会默认用语言内置 `round()` |

#### 按项目判据的分层结论

| 决定 | 归属 | 理由 |
|---|---|---|
| 计量单位分类、换算比例、每个单位的小数位数 | **业务侧声明**（BIR 引用的单位表） | 「1 kg = 1000 g」是**业务事实**，换个 target 不变。若归 target 词汇表，则每个 target 都要自带一份单位表——**这正是 D-target 要消除的重复** |
| 汇率 | **业务实现，编译器无关** | owner 已明示。编译器**不得**提供汇率字段或换算钩子 |
| **舍入规则** | **target 词汇表** | owner 已明示归 target。DB 的 `ROUND()` 与 PHP 的 `round()` 行为不同（PHP 5.3+ 起 `round()` 采用「四舍六入五成双」而非四舍五入），**这不是能硬编码的默认值** |

⚠️ **实测更正（lead，2026-10-04，`scc-acceptance-php:8.4`）**：
我最初写「PHP `round()` 是四舍六入五成双」——**这是错的**，已实测推翻：

```
round(0.5) = 1.0    round(1.5) = 2.0    round(2.5) = 3.0    round(3.5) = 4.0
round(-2.5) = -3.0  round(-1.5) = -2.0    round(1.005) = 1.0  round(2.675) = 3.0
PHP_ROUND_HALF_UP=1  PHP_ROUND_HALF_DOWN=2  PHP_ROUND_HALF_EVEN=3
```

PHP 8.4 的 `round()` **就是四舍五入**（默认 `PHP_ROUND_HALF_UP`，负数亦然），
与 owner 说的「一般四舍五入」**一致**。传 `PHP_ROUND_HALF_EVEN` 才是银行家舍入。

**但「舍入归 target」的结论不变，理由需换成正确的依据**：

| 真实理由 | 说明 |
|---|---|
| **DB 与语言是两套实现** | MySQL 的 `ROUND()` 与 PHP 的 `round()` 独立实现，**对同一输入是否给出相同结果未经核实**——⚠️ lead 尝试起 `mysql:8.0` 容器实测**失败**（OrbStack 资源限制，容器无法启动），故**此项仍是推断，非实测**。RFC 须在能跑 MySQL 的环境补测 |
| **舍入时机由 target 的 cast 策略决定** | `decimal(19, scale)` 的 scale 在列定义里已固定截断行为；若 target 显式 cast，则舍入发生在 PHP 侧。**转换在哪一侧完成，取决于 target** |
| **中间精度策略** | 乘除法中间结果是否保留更高精度、最终在哪一步舍入，是 target 的实现选择 |

⇒ **结论：舍入归 target 成立**，但依据是「舍入时机与执行侧由 target 的 cast 策略决定」，
**不是**「PHP 舍入语义特殊」。RFC 必须补做 DB 与 PHP 的一致性实测。

**教训**：断言「某语言的内置函数是某语义」前必须实测。本轮我凭印象写「PHP 用银行家舍入」，
被一次 `docker run php -r` 就推翻了——**印象不可作为规范修订的依据**。



#### 落地要求

**必须先立 RFC** 修订 RFC-0015 与 `02-kernel.md` §2.4，再进 S3a。**三点需在 RFC 中定案**：

| 待定 | 现状 | 需定 |
|---|---|---|
| 单位表的载体 | 无 | 应用级声明文件 / BIR 内联 / 独立 registry（**建议独立 registry**，理由见上） |
| `scale` 的归属 | 字段级参数，缺省 2 | 改为**单位表的属性**后，字段级 `scale` 是否保留为覆盖（override） |
| 舍入的 target 表达位 | 无 | `target.yaml` 的 `numeric:` 段（名字待定），以及它如何同时影响 DB cast 与 PHP 运行时 |

**状态**：⏳ 方向已定，**RFC 待立**（建议编号 `RFC-0017-unit-conversion.md`），S3a-4 依赖之。

### Q16 补充裁决 — 软删除的**默认排除**（✅ **已定方向 + 表达位已裁决**）

**裁决原文要点**：**必须承诺软删除，包括读取数据时除非声明含软删除数据，应默认排除软删除数据。**
**表达位裁决（2026-10-04 19:58）**：`with_trashed` 放在**查询参数级或 endpoint 级**即可。

#### 已核实的现状（这部分是全新的，此前无人提出）

| 事实 | 位置 | 含义 |
|---|---|---|
| `DeleteSemantics` **只驱动迁移生成** | `internal/pass/lower.go:101-104`、`internal/render/pipeline/crud_backend_vm.go:259-268` | 两处消费点**都是 emit 迁移**，**没有一处影响读取** |
| 迁移已建 `deleted_at` 列 | `5a74c46` | ✅ |
| **`use SoftDeletes` trait 未输出** | `templates/laravel/overlays/model.php.jet` | ❌ |
| **`withTrashed` 无任何表达位** | 全仓 grep `with_trashed` / `include_trashed` / `trashed` → **0 命中** | ❌ BIR 与 Pattern **都没有「声明含软删除数据」的表达位** |

⚠️ **因此本裁决需要两件此前未识别的工作，缺一不可**：

| # | 缺口 | 性质 |
|---|---|---|
| 1 | **Model 输出 `use SoftDeletes`** | 模板缺陷，已知 |
| 2 | **「声明含软删除数据」的表达位** | **BIR 输入契约变更**——当前**无处声明**这个意图。若只做 #1，Laravel 会默认排除软删除记录，但**业务侧无法表达「我要看已删除的」** |

**关键区分**：`use SoftDeletes` 一旦启用，Laravel 的 Eloquent **默认就会排除**软删除记录
（`SoftDeletes` trait 自带 `SoftDeletingScope`）——所以「默认排除」这一半由 #1 自动满足。
但「**除非声明**」这一半需要 #2，因为**当前没有任何语法能表达它**。

这与 D2 的 `money` 改 int 同类——**都是 BIR 输入契约变更**，须在 RFC / ADR 中显式登记。

**表达位裁决（2026-10-04 19:58）**：owner 定「**查询参数级或 endpoint 级即可**」。

⚠️ **具体层级仍需实现时二选一**，因为两者的默认值与暴露面不同：

| 层级 | 默认行为 | 谁能看已删数据 | 代价 |
|---|---|---|---|
| **endpoint 级** | 该端点**恒定**排除或恒定包含 | **编译期决定** | 需新增 endpoint（如 `GET /invoices/{id}/trashed`），改 BIR EndpointCap |
| **查询参数级** | 恒定排除 | **运行时决定**（`?with_trashed=1`） | 需新增参数声明 + 运行时校验，暴露面更大（任何调用方都能查） |

**建议**：**查询参数级**。理由：① endpoint 级要新增端点，改 `EndpointCap` 结构，
而 `EndpointCap` 刚在 RFC-0016 中被重新定义（`(resource, path)` 作身份键），
**再动它会与 S3b 的批次 3 冲突**；② 运行时参数不增 CapIR 形状。

⚠️ 但查询参数级有个**安全面**：`?with_trashed=1` 若无授权校验，
**任何调用方都能看到已删数据**。实现时**必须配 `field-security` 的角色校验**
（Q17 的 A+C 正好提供这个机制），否则等于开后门。

**状态**：✅ 方向已定，**表达位层级已定为「查询参数级或 endpoint 级」**（实现时二选一，
建议查询参数级 + 角色校验）。GAP-002 保持 open，**含 #1 trait 缺失 + #2 表达位 + 读侧过滤**。

### Q17 — field-security 授权语义（✅ **已裁决：A + C**，`Mask.Default` 暂定 `***`）

**背景**：`00-decisions.md` §2 的 v1 等价清单含「**权限**」。D3 盘点出
`field-security` 的授权语义**声明了但零消费**。

#### 已核实的现状（lead 亲验，非转述）

`internal/pass/lower.go:594-608` 的实现与注释一致，**不是矛盾**：

```go
// restrictedFieldSet returns the set of authorization-restricted field names
// ... A field with a declared readable_by is restricted: it is not projected into
// the default resource shape because its visibility depends on the runtime
// reader's role (SF-24).
func restrictedFieldSet(grants []capir.FieldGrant) map[string]bool
```

⇒ 声明了 `readable_by` 的字段**一律不进 Resource 形状**，与角色无关。
消费点仅一处（`lower.go:78` → `buildResource`），**只影响响应键集，不影响写路径**。

#### 这不是一个二选一，而是两层

初版 ADR 把此项写成 A/B 两选，**遗漏了 `capir/types.go:471-473` 已定义的第三个维度**：

```go
// NEW: multi-dimensional security dimensions (field-security.yaml L107+)
Mask       *MaskConfig  `yaml:"mask,omitempty"`  // P0: degraded presentation for unauthorized readers
```

`MaskConfig`（`types.go:417-427`）的形态：

| 字段 | 取值 |
|---|---|
| `Default` | `omit` \| `null_mask` \| `error` |
| `Rules[].Strategy` | `partial` \| `full_placeholder` |
| `Rules[].Reveal` | `RevealConfig` —— **部分揭示**（如只显示后四位） |

⚠️ **`Mask` 在 `internal/pass/` 与 `internal/render/` 零消费**——与 `restrictedFieldSet`
同为死字段。即 `field-security` 的三个维度全部是「已声明未实现」。

#### 因此真正要定的是两层

| 层 | 问题 | 选项 |
|---|---|---|
| **L1 可见性** | 字段是否进入响应？ | **A** 按 `ReadableBy` 授权（有角色者可见，响应**新增**字段）<br>**B** 维持全员剔除（响应不变） |
| **L2 降级** | 若进入，未授权者看到什么？ | **C** `Mask` 降级展示：`omit` / `null_mask` / `error` / `partial` |

**A 与 C 不是互斥**：`Mask` 本身是「角色 → 策略」映射，`Mask.Default: omit` 语义上
接近 B，但 `Rules[].Reveal` 允许**同一字段对不同角色给不同可见度**。
**C 可覆盖 A**：有角色给完整值、无角色给遮蔽值。

#### 与 V1 裁决的关系（叠加，非替代）

`write_only` / `sensitive` 是「**与权限无关的业务内置规则**」（编译期直接裁剪读闭包）；
本项是「**与运行时授权有关**」（DP L1 授权 + SRA 运行时过滤）。
**两者同时作用于不同字段时，先裁剪再授权。**

#### 建议（lead）

**选 A + C 组合**：可见性按 `ReadableBy`，未授权时 `Mask.Default: partial`。

理由：剔除对无权限者最安全，但对**有权限者也信息全无**——而 `MaskConfig` 已把
「部分揭示」设计为 P0 项，不用它是浪费。且 `Mask` **已在 spec 中定义**，
不是新增概念。

⚠️ 代价：需在 PHP 侧按当前用户角色做运行时判断，而 SRA 的 `AuthzCompiler` 接口
尚未定案（Q12）。**若要最快上线则选 B**——响应不变、零回归风险，
但 `ReadableBy` / `Mask` 继续是死字段，v1 等价清单的「权限」项只能算**名义满足**。

**状态**：⏳ **未关闭**。需 owner 定 **L1（A/B）**；若选 A 则需再定 **L2（`Mask.Default` 取值，
以及是否启用 `Rules[].Reveal`）**。

#### Owner 裁决（2026-10-04 19:58）：**A + C**，`Mask.Default` 暂定 `***`

| 层 | 裁决 |
|---|---|
| **L1 可见性** | ✅ **A** —— 按 `ReadableBy` 授权（有角色者可见） |
| **L2 降级** | ✅ **C** —— 走 `Mask` 降级展示 |
| **`Mask.Default`** | ⏸ **暂定 `***`** —— 即**先不定具体取值**，实现时按 target/场景决定 |

⚠️ **`Mask.Default: ***` 的含义须在 S3a 落地前明确**。`MaskConfig.Default` 的合法值是
闭集 `omit | null_mask | error`（`capir/types.go:418`），**`***` 不是其中之一**。
故 `***` 应理解为「**留待实现时再定**」的占位，而非新增一个取值。三种可能：

| 解读 | 后果 |
|---|---|
| **占位符**（推荐读法） | S3a 实现前必须回填，否则该字段无合法值 |
| 「由 target 声明」 | 与 §8.6 一致，但需在 `target.yaml` 增 `numeric:`/`mask:` 段 |
| 「由 BIR 逐字段声明」 | 最灵活，但 `Default` 存在本身即意味着有缺省值，语义冲突 |

**归属**：S3a-5。**阻塞项**：回填 `Mask.Default` 取值 + `Rules[].Reveal` 是否启用。

**代价提示（已告知 owner）**：A + C 需在 PHP 侧按当前用户角色做**运行时判断**，
而 SRA 的 `AuthzCompiler` 接口尚未定案（Q12）。**S3a-5 与 S3a-3 有依赖关系。**

---

### Q15/Q16 与「v1 等价清单」的关系

`00-decisions.md:200` 的 v1 等价清单含「decimal/money/quantity/address 的**存储与响应契约**」。
本轮裁决**改变了这份契约**（整数化 + 单位表 + 舍入归 target），
因此**必须在 S0-adr 中登记为「已批准的 v1→v2 变化」**，否则 T12a 的等价检查会判为回归。
D2 的 `money` 改 int 已是同类登记（见 §13 D-mig-5），**本轮两项需并列登记**。

---

## 15. 两项提议值（✅ 均已批准）

以下两项由本 ADR 提出建议值，**owner 已于 2026-10-03 全部批准**。两项均已落地或已排期。

| 项 | 提议值 | 批准状态 | 实施 |
|---|---|---|---|
| **15.1 WIRE 码族前缀** | 保留 `WIRE-*` | ✅ **已批准** | 归 S2a 登记命名空间 |
| **15.2 `InteractionRule` 改名** | `PatternInteraction` | ✅ **已批准** | ✅ **已实施**（见 §9 D-pres-8） |

### 15.1 WIRE 码族前缀（✅ 批准保留 `WIRE-*`）

| 项 | 内容 |
|---|---|
| **提议值** | **保留 `WIRE-*`**（不改 `PROJ-WIRE-*`），在 DP 文档中注明它是 **DP 码族的子段** |
| **备选** | 改为 `PROJ-WIRE-*` |
| **理由** | ① WIRE 码是 **HTTP 词法 / 线缆形状**，语义**独立于** DP 的授权投影；`PROJ-` 前缀会暗示这些检查属于授权投影，与 D-wire-2「CrossCheck 是形状一致性检查，不是授权检查」冲突。② 改前缀会让 sc-mini 的 **233 个码**的对齐更复杂——每个 WIRE 码都要重命名并同步映射表，而映射表的唯一所有者是 S2a（§12 D-exec-8） |
| **影响面** | ① sc-mini 另有 `PRES-WIRE-*` 前缀，二者关系需在 S2a 映射表中一并明确；② `WIRE-*` 属**新增命名空间**（父项目 spec/06 §5.3 现有 `KERN-*`/`PAT-*`/`EXPR-*`/`CAP-*`/`ACT-*`/`PROC-*`），须由 S2a 登记；③ **本 ADR 不修改 `spec/06` 正文** |
| **决策来源** | `00-decisions.md` §6 第 2 条：「其余 WIRE 码……保留为 DP 码族的子段，**前缀由 S0-adr 决定**」 |
| **详见** | §7 D-wire-3 |

### 15.2 `InteractionRule` 改名（✅ 批准 `PatternInteraction`，已实施）

| 项 | 内容 |
|---|---|
| **批准值** | **`PatternInteraction`** |
| **实施状态** | ✅ **2026-10-03 已完成**（owner 指示「此刻改名」，早于 S6a）。7 个文件、纯符号替换、零行为变化 |
| **原现状** | 父项目 `internal/pattern/interaction.go:22` 的 `InteractionRule` 指 **Pattern 之间的非单调交互**（注释：`a sparse, strong-typed non-monotonic interaction… applied after the monotonic merge… guards are ANDed`） |
| **冲突** | 与呈现侧的「**Interaction Pattern**」（`conditional-reveal` / `enable-disable` / `filter-linkage` / `master-selection` 等，`00-decisions.md` §8）**同名不同义** |
| **理由** | 两者是不同层的概念：Pattern 侧是**能力合并代数**（合并后施加的 guard 合取），呈现侧是**槽位间关系**。同名会让 `INTERACTION.md` 的读者与代码的读者以为它们是同一机制 |
| **实施影响面** | `internal/pattern/` 下 7 个文件：`interaction.go`、`interaction_test.go`、`registry_merge_test.go`、`crud_behaviors.go`、`registry.go`、`approval.go`、`lifecycle.go`。**未动** `InteractionProvider` / `InteractionTarget` / `ApplyInteractions` / `addGuard` / `replaceIf` / `CreateFreezeInteraction` 的标识符 |
| **一个前提已核实** | 改动时呈现侧**尚无**「Interaction Pattern」实现（`internal/presentation/` 仅 `spec.go` + `spec_test.go`，全仓 grep 零命中）。故本次改名是**为 S6a 预留命名空间**，而非修现存的命名冲突 |
| **决策来源** | `00-decisions.md` §8 第 7 条已写明「改名为 `PatternInteraction`」——本项的实质是**确认而非新决策** |
| **详见** | §9 D-pres-8（含完整实施记录） |

---

## 附录 A：追溯索引

| ADR 节 | `00-decisions.md` 条目 | S3-0 裁决 / 盘点 |
|---|---|---|
| §1 D-neg-1..4 | §0.1 / §0.2 / §0.3 / §0 末 | 盘点 §3.1 / §3.3 / §1.1 |
| §2 D-base | §1 D-base | 盘点 §7.4.2、§7.4.3 |
| §2 D-bir | §1 D-bir | 盘点 §1.3 |
| §2 D-expr | §1 D-expr | **D1**（`S3-0-decisions.md` §2.1）；盘点 §7.3、F3 |
| §2 D-target | §1 D-target | D1 约束 4；盘点 §7.3、R8 |
| §2 D-engine | §1 D-engine | — |
| §2 D-output | §1 D-output | 盘点 §7.5.3；D10 |
| §2 D-dp | §1 D-dp | — |
| §2 D-freeze | §1 D-freeze | — |
| §2 D-verify | §1 D-verify | 勘误 §5（2231 行） |
| §3 D-dp-1..9 | §2 L1 / L2 / L3 / L4 / 两段编译 / 产物 / 硬约束 / 角色语义 / 分析轨 | 盘点 §7.2、§7.5.1 |
| §3 D-dp-10 | §2（角色语义）+ §9（命名冲突外的可见性） | **V1**（§3.3） |
| §3 D-dp-11 | §2（授权分拣） | **V7**（§3.1）、§10.4 |
| §4 D-svc-1..2 | §3 command / export | 盘点 §1.3 第 17/18 行 |
| §5 D-met-1..5 | §4 五条 | 盘点 §1.3 第 21/22 行 |
| §6 D-bd-1..3 | §5 三条 | `PRES-PROJ-005` 占用证据 |
| §7 D-wire-1..4 | §6 四条 | 盘点 §7.2.1（丙）、§3.3、H4 |
| §8 D-act-1..7 | §7 七条 | 盘点 §1.3 第 13 行 |
| §9 D-pres-1..10 | §8 十条 | 盘点 §1.1、§2 第 21 行 |
| §10 D-t0..D-t3 | §9 T0/T1/T2 + golden | T0 已交付机制 |
| §11 D-code-1..4 | §10 四条 | 勘误 §5（233 码）；F1 |
| §12 D-exec-1..8 | §11 八条 | 盘点 §7.4.2、§7.2.1 |
| §13 D-mig-1..12 | §12 七条 + 三类登记 | 盘点 §7.1 / §7.2.1 / §7.5 / §10.4 / F1–F8；D2 / D3 / D4 / D5 / D7 / D9 |
| §14 Q1..Q14 | — | `S3-0-decisions.md` §5、§6；`gap.md` |
| §15 两项提议值 | §6 第 2 条（码前缀）、§8 第 7 条（改名） | — |
