# Software Compiler — 架构审计报告

**日期：** 2026-10-25
**作者：** 架构审查（根 Agent + 子 Agent 审查）
**范围：** `integrate-sc-mini` 分支完整项目（MVP Level 2 Core）
**审查者：** 根 Agent（管线综合审查），子 Agent "代码审查员" × 3（并行）

---

## 执行摘要

Software Compiler 项目在早期阶段展现出令人瞩目的架构雄心和纪律。双 IR 哲学（Business IR → Capability IR → Target IR → Renderer）设计合理，正确地将业务语义与技术实现分离开来。拥有 28 个已注册 Pattern 的模式系统代表了真正的领域专业知识。

然而，若干关键架构问题威胁着长期可维护性：

1. **能力 IR（`capir.EntityCapabilities`）是一个 140 字段的单体**，违反单一职责原则（SRP），是所有能力扩展的单点故障。
2. **编译器管线是一个硬编码的 435 行函数**，无扩展性——添加一个 Pass 需要直接编辑 `compile.go`。
3. **50+ 诊断码被永久保留**，作为已设计掉的功能的"死重"，而非延期的功能。
4. **Pattern 文档承诺超出实现**——Level 3 完全未指定，多个 spec 承诺的诊断通道仍处于 `reserved` 状态，无运行时路径。

本报告分为三部分（管线、Pattern、Renderer/Target IR），后附综合建议。

---

## 第一部分：编译器管线审计

### 1.1 单体管线函数 (compile.go:103–538)

**发现：** `runV2` 函数是一个 435 行的单一过程，包含 ~18 个硬编码步骤。没有 `Pass` 接口，没有依赖图，没有扩展机制。

**证据：**
- `internal/compile/compile.go` 第 103–538 行：单一函数 `runV2()`
- 每个步骤有显式的 `if err != nil { return ... }`——结构重复但每步不同（有些返回 `(*Result, []Diagnostic, error)`，有些返回 `(*tir.Backend, *tir.Frontend, error)`）
- 无每 Pass 遥测（耗时、诊断分离）

**影响：** 添加新 Pass（如 Permission、Workflow）需要直接编辑此文件。没有机制支持社区或第三方 Pass 贡献。

### 1.2 位置依赖排序 (compile.go:175–275)

**发现：** 步骤按"位置理由"（解释某步骤为何位于特定行的散文注释）排序，而非由声明的依赖图排序。

**证据：** compile.go:194、compile.go:259 的注释解释"It sits HERE for the same reason..."——这是嵌入在散文中的手动依赖推理。

**影响：** 新步骤的位置是一个辩论而非算法。在两个现有步骤之间添加步骤需要阅读 ~80 行注释来理解排序理由。

### 1.3 能力 IR 单体 (capir/types.go:36–179)

**发现：** `EntityCapabilities` 有 ~140 个字段，跨越 12+ 个不同的能力域（CRUD、生命周期、认证、查找、树、通知、审批、审计、导入导出、序列、报告、SoD、利益相关者、分配、分类账、文档流、快照、多公司、附件、Webhook、分页、可验证）。

**证据：** `internal/capir/types.go`——915 行（含 ~70 个辅助类型）。`HasSemanticContent()`（第 440–470 行）枚举 30 个子字段作为启发式。

**影响：** 添加 ANY 能力（即使只是 Approval 的一个小字段）需要理解整个结构体。这是架构的电路瓶颈。

### 1.4 能力 IR 泄漏业务语义

**发现：** CapIR 本应是"可移植语义能力"层，但目前携带特定模式的**实现决策**（如 approval freeze_rules、ledger event_matrix）。

**证据：** `capir/types.go` 包含 `ApprovalCapabilities { FreezeRules []... }` 和 `LedgerCapabilities { EventMatrix ... }`——这些是域特定的，不可移植。

**TIR 设计正确**——`tir.go` 强制执行约束（第 14–32 行），即 Target IR 仅陈述结构事实，不含框架拼写。`spelling_test.go` 持久性强制执行此约束。

### 1.5 诊断系统：优势与死重

**优势：** 诊断系统是设计亮点：150+ 代码跨越 9 个命名空间，通过 `init()` panic 强制唯一性，锁步测试。

**问题：** 50+ 代码被永久 `reserved`——不是为未来功能，而是为**已设计掉**的功能（如 BIR 从未获得的"via/inverse"字段的 KERN-REL 代码）。

**问题：** 无每 Pass 诊断隔离——所有诊断合并为一个 `[]Diagnostic`，无 Pass 归属。

### 1.6 测试：结构缺口

**发现：** 黄金测试将输出 IR 与已知好的 YAML 文件比较，但无法捕获语义回归（规则静默失效、能力静默丢弃）。

**发现：** 测试覆盖不完整——`pass/expand_test.go` 仅 52 行；`pass/normalize_test.go` 仅 48 行。最易破坏的 Pass（ExpandPass、Lower）有最少的针对性测试覆盖。

---

## 第二部分：Pattern 系统审计

### 2.1 架构：注册表驱动，非代码硬编码（意外发现）

与初始假设（expand.go 会硬编码 Pattern 逻辑）相反，Pattern 系统**按设计是数据驱动**的，但有一个关键澄清：

**实际工作方式：**

`Pattern` 接口（`internal/pattern/registry.go:63-66`）是合约：
```go
type Pattern interface {
    Name() string
    Expand(ctx ExpandContext) (capir.EntityCapabilities, error)
}
```

`DefaultRegistry()`（第 87 行）通过 Go 代码显式注册所有 30 个 Pattern：
```go
r.Register(CrudPattern{})
r.Register(LifecyclePattern{})
r.Register(ApprovalPattern{})
// ... 共 30 个注册
```

每个 Pattern 实现为一个 Go 类型（如 `ApprovalPattern{}`、`LifecyclePattern{}`），带有 `Expand()` 方法。`patterns/registry/` 中的 28 个 YAML 文件作为**人类可读的规范/文档**——它们描述预期行为、参数、不变量和示例，但 YAML 操作在运行时**不执行**。实际扩展逻辑位于 Go 文件中（`internal/pattern/*.go`）。

**这不是坏设计**——它确保：
- 完整类型安全（Go 编译扩展）
- IDE 支持（Go 代码可导航、可测试）
- 编译时错误捕获
- YAML 文件充当活文档和设计合约

### 2.2 优势

1. **28 个 YAML 文件的一致性模式。** 每个 Pattern 声明：`__metadata`、`spec_version`、`intent`、`params`、`requires`、`render_touches`、`expansion`（操作）、`invariants`、`diagnostics` 和 `examples`。这是成熟的设计纪律。

2. **组合模型明确。** Pattern 声明其交互方式：
   - `composition:` 段（approval: "order: behavioral, after: [lifecycle]"）
   - `depends_on:`（crud: "composes crud-behaviors, required: true"）
   - `related_patterns:`（sharing: "orthogonal with ownership, composes via monotone OR"）
   - 显式冲突声明（master-detail: "conflict with lookup on same relation → PAT-CONFLICT-001"）

3. **不变量跟踪全面。** 每个 Pattern 记录后置条件（如 `repeated_expansion_equals` 用于幂等性，`does_not_inject_object_rbac` 用于 sharing）。这在实践中罕见。

4. **注册表 `ExpandEntity()` 干净**（第 150–229 行）：
   - 检查 requires（PAT-004）——必须声明前置 Pattern
   - 检查重复（PAT-002）
   - 检查未知 Pattern（PAT-001）
   - 逐个展开每个 Pattern，合并结果
   - 应用 InteractionProvider Pattern（可选后处理）
   - 验证合并能力
   - 结构良好且可扩展。

5. **42 个测试文件**用于 Pattern，包括 `level2_test.go`、`lifecycle_test.go`、`masterdetail_test.go`、`approval_test.go`、`sharing_test.go`、`registry_consistency_test.go`、`validation_only_test.go` 等。

### 2.3 设计问题

**严重：YAML-Go 漂移（文档-实现缺口）**

YAML 文件声明 `expansion.operations`（如 crud.yaml 有 `inject_endpoint`、`inject_api`、`inject_menu`、`inject_page`——9 个操作），但这些操作**不被 Go 代码执行**。实际扩展逻辑在 `internal/pattern/crud.go`。没有自动验证确保 YAML 操作与 Go 实现匹配。

**影响：** YAML 可能与 Go 代码静默不同步。随时间推移，YAML 作为规范变得不可靠。这与项目声明的哲学"Pattern 比代码更重要"矛盾。

**建议（P1）：** 要么 (a) 使 YAML 操作可执行（解析并驱动 Go 扩展），要么 (b) 从 YAML 文件中移除 `expansion.operations` 段，替换为"参见：internal/pattern/*.go"引用。

**中等：40% 的 Pattern 不产生能力 IR**

30 个已注册 Pattern 中，9 个明确为"仅验证"（audit-log、sequence、snapshot、permission-propagation、ledger、multi-company、import-export、document-flow 等）。它们被注册、检查，但**不产生**任何 CapIR 能力。

这在 `DefaultRegistry()` 注释中有文档："仅验证扩展器（sequence / audit-log / snapshot / permission-propagation / ledger / multi-company / import-export / document-flow）静态检查其文档参数合约，本波浪不产生任何能力。"

这在**架构上是正确的**（不产生输出的验证 Pattern 有用），但项目文档应澄清：
- 哪些 Pattern 产生 CapIR
- 哪些 Pattern 仅验证
- "仅验证"合约保证什么（仅编译时错误，还是运行时影响？）

**中等：`requires` 在运行时检查，非构建时检查**

`Requirer` 接口（第 72-74 行）由一些 Pattern 实现以声明前置条件（如 `ApprovalPattern.Requires()` 返回 `["lifecycle"]`）。这在 `ExpandEntity()` 中运行时检查（第 165–174 行）。

**风险：** 新 Pattern 的 `Requires()` 可能是错误的，且错误只在用户 BIR 引用该 Pattern 时才在编译时出现。没有注册表本身的构建时验证（如"所有声明的 Requires 目标必须已注册"）。

**建议（P1）：** 在 `DefaultRegistry()` 中添加构建时检查，验证所有 `Requires()` 目标也已注册。

**低：Pattern 大小不平等**

- `approval.yaml`：576 行——最大、最复杂 Pattern
- `lifecycle.yaml`：109 行——简洁
- `ownership.yaml`：81 行——最简单
- `master-detail.yaml`：380 行——复杂

大型 Pattern（approval 达 576 行）更难审计、审查和维护。仅 approval Pattern 就包含 ~125 行的 `proposed_params`（步骤）、~125 行的 `composition` 和 ~85 行的 `related_patterns`。

这本身没有错（approval 确实复杂），但造成审查疲劳：审计员和维护员跳过大型文件。

### 2.4 Spec 到注册表对齐

| Spec 声明 | 注册表状态 | 实现 |
|-----------|-----------|------|
| Level 1: crud | ✅ 已实现，活跃 | 完整 CapIR 投影 |
| Level 1: lifecycle | ✅ specified-core | 完整 CapIR 投影 |
| Level 2: 14 个附加 Pattern | 28 个总数，19 个活跃 | 19 个产生 CapIR，9 个仅验证 |
| Level 3: approval、workflow | approval = proposal-draft | 已实现，产生 CapIR |
| Level 3: Capability Registry | ❌ 未实现 | `Backend.Pending`（字符串列表，未使用） |

**缺口：** 9 个 Pattern（audit-log、sequence、snapshot、permission-propagation、ledger、multi-company、import-export、document-flow、validation）是"仅验证"——检查约束但不产生 CapIR 输出。这是可接受的设计，但在项目的公开材料中文档不充分。

### 2.6 风险评估

| 风险 | 严重性 | 可能性 | 缓解措施 |
|------|--------|--------|----------|
| YAML-Go 漂移（操作段不匹配） | 中等 | 高 | 移除或自动同步 |
| 9 个仅验证 Pattern 文档不足 | 低 | 中 | 在 README 中澄清 |
| 仅运行时 requires 检查 | 中等 | 中 | 添加构建时注册表验证 |
| Pattern 大小不平等（approval 576 行） | 低 | 低 | 将 approval 拆分为子 Pattern |
| 无自动注册表健康检查 | 低 | 中 | 添加 `go test ./internal/pattern -run TestRegistryHealth` |

---

## 第三部分：Renderer、Target IR、架构缺口审计

### 3.1 架构优势

**Renderer 与编译器 Pass 解耦（高）：** v2 renderer（`internal/render/v2/`）有意解耦。Renderer 结构体持有数据（`Target *Target`、`Registry *OverlayRegistry`），从不直接导入 BIR、CapIR 或降级管线。通过添加带有 `target.yaml`、覆盖模板和骨架文件的 `templates/newtarget/` 目录添加新 Target。**无需 Go 代码更改。**

**Staging + 原子发布（高）：** 三阶段方法（staging、backup、publish）保证发布期间崩溃无法损坏现有输出树。manifest 记录每个文件的 SHA256、模式（generated/written_once/preserved）和所有权标志。**这是生产级工具。无需更改。**

**加载时验证（中-高）：** `Target` 加载在加载时验证：
- 每个 overlay 的模板文件必须存在
- 每个 overlay 的 slot 必须在 Target 的路径表中声明
- ABI 声明通过闭集验证
- 结果："缺失模板 = 构建错误，非静默空字符串"

**TIR 既表达又无拼写：** TIR 携带结构事实（授权、报告、前端、状态机），但从不携带每种语言或方言的拼写。Target 的 `LanguageDesc.Types` 和 `StorageDesc.ColumnTypes` 在渲染时提供拼写层。

### 3.2 设计问题 / 架构气味

**严重：`laravel/` 和 `laravel-cap/` 之间大量模板重复：**

~50 个模板中 ~38 个几乎相同（仅几行不同）在两个后端 Target 之间。此外，~9 个骨架文件不同，laravel-cap 添加 2 个额外文件（AuthController.php + Middleware + personal_access_tokens 迁移）。这是 ~85% 重复。总计 6 个 Target 目录和 ~300 个模板，添加第 3 种后端类型会使此问题指数级增长。

**建议：** 在部署第 3 个后端之前引入**模板基系统**：
- `extends: laravel` 在 target.yaml 中（部分覆盖：继承所有模板，仅覆盖不同的 ones）
- 或一个 `fragments/` 目录，包含由多个 Target 引用的共享部分模板

**中等：Context 构建器紧密耦合到 Target：**

Context 构建器（`buildAppContext`、`buildEntityContexts`、`buildServiceContexts`，在 `pipeline.go:114-129`）直接操作 v2 TIR，是嵌入到 renderer 中的 Go 代码决策。需要不同 context 形状的第 3 个 Target（如 Spring DTO 描述符）需要 Go 代码更改。

**建议：** 通过 `Target` 结构体将 context 构建器定义为 Target 提供的函数（如 `Target.BuildContexts() ContextBuilderSpec`）。

**中等：`compile.go`（517 行）违反单一职责：**

该文件编排整个 v2 管线：Check → Normalize → RelationPass → ExpandPass → PS Load → PS Interaction/Layout Expand → DP Derive → Lower → ProjectV2 → i18n → Wire → Render → Publish。应拆分为子管线文件。

**低：源追踪不完整：**

TIR 注释明确表示"tir 节点不嵌入 SourceRefs"。这意味着**生成的输出文件无法追溯回产生它们的 BIR 字段或实体**。追踪存在于 IR 中，但渲染的代码中无链接回它的注释或标记。

**建议：** 在生成的代码中注入源追踪注释（如 `// @scc-trace: Entity.SalesOrder.Field.grand_total`）。

### 3.3 文档到实现缺口

| 缺口 | 严重性 | 描述 |
|------|--------|------|
| Capability Registry（未文档化） | 中等 | `Backend.Pending` 字段（第 93-99 行）以字符串列出未填充的功能。无 Capability Registry 子系统来验证、优先或追踪这些。 |
| 分析轨道（部分） | 中等 | TIR `EntityReporting` 和 `Breakdown` 载体存在，但某些聚合形式（per_avg、link 表表达式）可能不会被所有前端 Target 渲染。 |
| 运行时描述重复 | 低 | laravel 和 laravel-cap 都在 target.yaml 中声明相同的准备序列（第 411-580 行与 350-530 行）。运行时描述重复与模板重复镜像。 |

### 3.4 可扩展性问题

| 问题 | 风险 | 缓解措施 |
|------|------|----------|
| 第 3 个后端 Target | 高 | 在部署第 3 个后端之前引入模板继承/extends |
| 50+ 需要 Go 更改的 Pattern | 中 | 使 context 构建器由 Target 提供（非 renderer 硬编码） |
| 启动时编译 300+ Jet 模板 | 低 | 懒加载模板或预编译为字节码 |

### 3.5 风险评估

| 风险 | 严重性 | 可能性 | 缓解措施 |
|------|--------|--------|----------|
| 模板重复增长到 3+ 个 Target | 高 | 高 | 引入基 Target / extends 机制 |
| `compile.go` 517 行单体变得不可维护 | 中 | 高 | 提取子管线到单独文件 |
| Context 构建器紧密耦合到 v2 TIR | 中 | 中 | 使 context 构建器由 Target 提供 |
| 生成代码中无源追踪注释 | 低 | 中 | 在渲染时添加追踪注释注入 |
| 缺失 Capability Registry（文档缺口） | 中 | 高 | 实现或反文档化 |

---

## 综合建议

### P0 — 关键（立即）

1. **提取 `Pass` 接口和参数化管线。**
   - 定义：`type Pass interface { Name() string; Run(Inputs) (Outputs, []Diagnostic, error) }`
   - 至少提取 `ExpandPass` 和 `Lower` 作为首个 Pass 实例
   - 使 `runV2` 接受 `[]Pass`
   - **影响文件：** `internal/compile/compile.go`、`internal/pass/*.go`

2. **将 `EntityCapabilities` 分解为组合子结构体。**
   - `type EntityCapabilities struct { CRUD CRUDCapabilities; Lifecycle *Lifecycle; Auth *AuthPolicy; ... }`
   - 将每个域编辑表面从 140 个字段减少到 ~10
   - **影响文件：** `internal/capir/types.go`

### P1 — 高优先级

3. **声明显式 Pass 依赖图。** 用数据驱动的 DAG 替换散文排序，每个 Pass 声明 `Provides` 和 `Requires`。
4. **审计并清理保留的诊断码。** 将过时的标记为 `obsolete`（新状态），从活动锁步测试中移除。将注册表从 150+ 减少到 ~100。
5. **添加结构不变量测试。** 每个 `EmitSchema=true` 的 Entity 必须产生一个 TIR Entity；每个 CapIR 端点必须有匹配的 route 载体。

### P2 — 中等优先级

6. **添加每 Pass 可观测性。** Pass 耗时、诊断计数、Pass 错误归因在 `Result` 中。
7. **建立 Pattern 组合规则。** 文档化 Pattern 如何交互、冲突和组合（当前隐含在 YAML 中）。
8. **形式化"第三 Target"路径。** 文档化添加新 renderer（如 Flutter/Spring）的步骤和最小合约，无需重构核心。

### P3 — 低优先级 / 未来

9. **创建 Pattern 缺口分析。** 将全部 28 个已注册 Pattern 与 spec/03 声明映射；标记注册表中缺少 spec 对应项的 Pattern 和反之。
10. **解决能力 IR 泄漏。** 将"通用能力模型"（CRUD、生命周期、关系）与"特定 Pattern 能力载体"（approval、ledger、notification）分离。

---

## 架构评估：优势

1. **双 IR 哲学**合理。Business IR 从不泄漏框架语义。TIR 不包含业务语义。
2. **Staging + Manifest 系统**设计良好。`generated`/`written_once`/`preserved` 所有权模型实用，原子发布语义正确。
3. **TIR 设计**正确强制执行框架独立性（拼写测试持久性强制执行）。
4. **诊断系统**是编译器项目中设计良好的错误分类的罕见示例。
5. **Pattern 注册表**方法（28 个 YAML 文件）是好决策——Pattern 作为一等公民工件，独立于代码审查。
6. **文档到代码对齐**在此阶段项目中异常高。ARCHITECTURE.md、MVP.md 和 spec/ 紧密匹配实现。

## 架构评估：风险

| 风险 | 严重性 | 可能性 | 建议 |
|------|--------|--------|------|
| `EntityCapabilities` 单体（915 行） | 严重 | 高（立即） | 分解为组合子结构体（P0 #2） |
| 管线不可变性（无 Pass 接口） | 高 | 确定 | 提取 Pass 接口（P0 #1） |
| 50+ 死保留诊断码 | 中 | 中 | 审计并清理（P1 #4） |
| Pattern 扩展在 expand.go 中硬编码 | 高 | 确定 | 数据驱动模式注册（第二部分） |
| 黄金测试对语义 Bug 盲 | 高 | 确定 | 添加结构不变量测试（P1 #5） |
| 位置依赖排序（散文注释） | 中 | 高 | 依赖图（P1 #3） |

---

## 架构师结论：我会做什么不同？

了解我们现在所知道的，重新架构会做出以下更改：

1. **从第一天起定义 Pass 接口。** 管线将是具有声明输入/输出的 Pass 列表，而非硬编码过程。这是单一最高杠杆的更改。

2. **从第一天起将"通用能力"与"特定 Pattern 载体"分离。** EntityCapabilities 单体将永远不会形成。通用模型（CRUD 端点、生命周期、基本关系）将是稳定合约；Pattern 特定数据（approval freeze_rules、ledger event_matrix）将是可选附件。

3. **在黄金测试之前添加结构不变量测试。** 黄金测试是回归陷阱——它们编码当前（可能是 buggy 的）输出样子。不变量测试（必须始终成立的结构性约束）可靠地捕获回归。

4. **Pattern 组合将是一个一等关注点。** 不是 28 个独立 YAML 文件，而是一个组合 DSL 或至少一个组合图（哪些 Pattern 冲突、哪些组合、哪些覆盖）将防止运行时意外。

5. **三级阶梯（L1/L2/L3）创造虚假期望。** Level 3（approval、workflow、Capability Registry）完全未指定。文档要么承诺 L3，要么用平面功能优先级列表替换阶梯。

---

*第二部分和第三部在子 Agent 审查完成后填充。*
