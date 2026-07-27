# MDA 可借鉴成果分析

> MDA（Model-Driven Architecture）因建模成本高、表达力不足而失败，但其二三十年积累中仍有大量**非显而易见的、可工程化**的成果值得本项目借鉴。
>
> 本项目与 MDA 在结构上高度同构：PIM ↔ Business IR，PSM ↔ Target IR，模型变换 ↔ Compiler Pass。差异在于本项目通过 AAC（AI 降成本）+ POEA（Pattern 提表达密度）消解了 MDA 失败的两个根本约束。

---

## 1. OCL 约束表达范式

→ 可服务于 Level 2 的 Expression 层设计

OCL 为模型约束提供了经过充分验证的语义约定：

- **导航表达式**：沿关联链访问属性（`customer.orders.amount->sum()`），这是 Expression 层遍历 BIR 关系图的核心能力
- **集合操作语义**：`forAll`、`exists`、`select`、`reject`、`collect`、`closure` 的闭包操作为权限传导（如 SRA L3 关系境）提供了精确的形式化基础
- **前后条件（Pre/Post-condition）**：生命周期状态转移的守卫条件可以借鉴 OCL 的契约模式
- **不变量（Invariant）**：Pattern 的六元组定义已包含 Invariants，OCL 提供了不变量声明的语法范式

**可落地的借鉴**：设计 Expression 层时，直接参考 OCL 2.4 规范的导航表达式语法和集合操作库，而不是从零发明一套约束语言。

---

## 2. 模型追溯性（Traceability / Trace Models）

→ 可直接提升 Diagnostics 和开发者体验

ATL（ATLAS Transformation Language）的一个关键设计是：每次转换自动产生**追溯链接（trace links）**，记录源元素到目标元素的映射。这对本项目极有价值：

- 当 Target IR 中某个 Controller 方法的校验规则报错时，能追溯到是哪个 BIR 实体的哪个字段产生的——当前项目缺少这种溯源能力
- Pass 管线的调试与审计
- 支撑"变更分类"（BOSE 推论3）：一次业务变更具体影响哪些生成产物

**可落地的借鉴**：在 IR 结构中增加可选的 `source` trace 元数据字段（仅用于诊断，不影响编译确定性）。

---

## 3. MOF 四层元建模体系的精粹

→ 可收紧 Meta-modeling 的形式化 rigor

MOF 的核心洞见是分层自反（每一层都严格定义了"什么是合法的模型"）：

| MOF 层 | 含义 | 项目对应 |
|---------|------|---------|
| M3（元元模型） | 定义元模型的语法 | 项目的 YAML Schema（`schemas/` 目录） |
| M2（元模型） | 定义模型的语法 | BM Spec / Kernel（Entity, Field, Relation, Pattern） |
| M1（模型） | 具体业务定义 | `examples/crm/` 中的 BIR |
| M0（实例） | 运行时数据 | 编译产物的数据库行 |

项目的 Kernel 已暗合 M2 层，但可以借鉴 MOF 的一个关键纪律：**M2 和 M1 的严格分离**——哪些概念是"定义模型的语法"（进 Kernel），哪些是"用模型表达的实例"（进 Pattern）。这种分离有助于抵抗 MDA 的"无限往元模型加概念"的退化。

---

## 4. QVT Relations 声明式转换模式

→ 可启发 Pattern Expansion 的形式化

QVT Relations 语言的核心模式是：声明"如果源满足 A，则目标应满足 B"，而非"如何从 A 计算出 B"。这是一种**双向、声明式**的变换规约，特点包括：

- `checkonly` domain（仅验证）vs `enforce` domain（执行转换）——对应 Validate pass vs Expand pass
- `when` / `where` 子句的自然链式组合——对应 Pattern 组合的展开有序规则
- **多目标一致性**：一个源声明同步影响多个目标方向——对应同一 Business IR 同时展开为后端 + 前端的能力

**可落地的借鉴**：Pattern 的 Expansion 定义可以借鉴 QVT Relation 的声明式风格，使每个 Pattern 的展开规则更像"关系契约"而非"转换步骤"。

---

## 5. 模型差异化（Semantic Model Differencing）

→ 比 `git diff` 更强的能力

EMF Compare 等项目研究了**语义级模型差异**，而非文本级：

- 语义 merge（两个团队分别加了 Entity C，应合并而非冲突）
- 重命名检测（Entity `Client` → `Customer` 的正确追溯）
- 冲突检测（两个变更对同一 IR 元素有矛盾主张）

本项目强调 BIR 是"可 diff、可版本化"的文本，这在 YAML 层面已成立。但 MDA 的经验表明，文本 diff 对模型语义的理解不够——当团队协作修改 Business Model 时，语义级 diff 工具的价值会凸显。

---

## 6. 可执行 UML（fUML / xUML）的精确语义

→ 为行为的平台无关执行提供参考

fUML 给 UML 的子集赋予了精确的执行语义，使"模型可以直接执行"成为可能。这与项目的 "Business is Source Code → compiler → executable software" 理念完全一致。

fUML 的一个关键设计是 **Token Flow 语义**——用 token 在节点间流转来描述行为，而非用图灵完备的编程语言。这种"受限但精确"的执行模型，可以启发项目在未来设计工作流（Workflow）的 BIR 语义时，用受限的行为描述替代图灵完备的脚本。

---

## 7. 领域本体建模（ODM / Ontology Definition Metamodel）

→ 对 Domain DSL 层有直接参考价值

MDA 的 ODM 规范将 OWL/RDF 本体论与 MOF 元建模结合。对项目而言，这对应尚未实现的 **Domain DSL**：

- **概念分类学（Taxonomy）**：Customer 是 Organization 的子类型还是独立概念？
- **等价性声明**：不同业务部门对同一概念的不同命名映射
- **属性继承**：如果两个 Entity 共享相同的 Field 集合，如何声明而不重复？

这与 BOSE 的一条核心主张直接相关：**业务知识的半衰期远长于技术**。Domain DSL 本质上是比 Business Model 更高层、更稳定的抽象，ODM 提供了形式化的起点。

---

## 8. 模型转换的编排与组合（Transformation Composition）

→ 可形式化 Pattern 组合代数

MDA 对"如何组合多个模型转换"有大量研究：

- **外部组合**（顺序串联）：T1; T2——对应 Pass 管线
- **内部组合**（并行展开）：同一个源同时触发多个转换规则——对应多 Pattern 同驻
- **高阶转换**（转换生成转换）：一个转换接收另一个转换的规约并产出新的转换——对应 Pattern 本身作为 meta-transformation 的角色

项目已经定义了 Pattern 组合的四条规则（展开有序、交互显式化、冲突即错误、不变量合取），但 MDA 的转换组合理论可以提供更系统的冲突检测和交互分析方法。

---

## 9. MDA 失败的工程经验（负资产的正用）

→ 验证当前设计决策的正确性

失败的经验同样有价值——它们验证了本项目的设计选择：

| MDA 失败项 | 根因 | 本项目的回答 | 经验迁移 |
|-----------|------|---------|---------|
| XMI 过于冗长 | 机器可读优先于人可读 | YAML 文本 | ✅ 确认正确；警惕未来不在 IR 上叠床架屋 |
| UML Profile 机制失败 | 每个团队自定义 Profile 导致模型不可互换 | Kernel 极小 + Pattern 泄洪 | ✅ 确认正确；新概念必须先证明无法作为 Pattern 表达 |
| QVT 实现学术界化 | 工具链不可用、性能差 | Go 编译器，确定性 Pass | ✅ 确认正确；保持工业级实现 |
| MDA 工具的封闭生态 | 厂商锁定、价格昂贵 | 开源 + 开放文本 + 任何团队可扩展 Target | ✅ 确认正确 |

---

## 总结：建议纳入项目的具体动作

| 优先级 | 借鉴成果 | 落地方式 | 时机 |
|--------|---------|---------|------|
| **P0** | OCL 约束表达范式 | Expression 层设计参考 OCL 2.4 导航表达式和集合操作语义 | Level 2（近期） |
| **P0** | 模型追溯性 | IR 增加 optional trace metadata，支持错误溯源 | 可与 diagnostics 增强一起做 |
| **P1** | QVT 声明式转换范式 | 新 Pattern expansion 定义采用"关系式"而非"步骤式" | Pattern 数量增多时 |
| **P1** | MOF 四层分离纪律 | 收紧 Kernel 边界——新增概念前必问"这是 M2 还是 M1" | 持续遵循 |
| **P2** | 语义模型差异化 | 团队协作规模扩大时引入 | 多人协作场景出现后 |
| **P2** | 领域本体建模 | Domain DSL 设计时参考 ODM | Domain DSL 阶段 |

**核心判断**：MDA 失败的根因是**成本和表达力**，但本项目在 AAC（AI 降成本）+ POEA（Pattern 提表达密度）框架下恰好消解了这两个约束。这意味着 MDA 很多被埋没的精良设计（OCL、追溯性、QVT 声明式规约、MOF 分层）在 AI 时代反而有了落地的可能——**不是 MDA 错了，是 MDA 太早了**。
