# RFC-0022: Remaining BIR Concepts（剩余三概念：Scopes · ViaChain · 序关系）

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Accepted** | 2026-10-15（owner 批准 §11：Q1 = B 并存；§5.3 序关系落 CEL；Q2 = A，仅有序标量 `date\|datetime\|integer\|decimal`；Q3 = 默认 CEL runtime，缺则 target 自扩展且扩展前必须报诊断。本轮接受文档，**不派实现批**） |
| **Created** | 2026-10-12 |
| **任务** | [S6c-remaining-bir-concepts.md](../planning/integrate-sc-mini/tasks/S6c-remaining-bir-concepts.md)（R22-C 批次） |
| **依赖** | S4（via 深度，[RFC-0018](RFC-0018-reporting-metrics-breakdown.md)）· S5b（命名切片裁决，[RFC-0020](RFC-0020-action-contract.md) §8） |
| **Closes** | `00-decisions.md` §7「命名切片放在哪里由 RFC 决定」的**剩余部分**（Scopes）；`code-mapping.md` §4.10 `SCP-*`「暂不迁移」的落点确认 |
| **依据** | [00-decisions.md](../planning/integrate-sc-mini/00-decisions.md) §0/§1（D-bir `:25`、D-expr `:26`）/§4（`:91`）/§7（`:136`）/§8（`:155`）· [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §D-pres-2 `:669`、§D-pres-3 `:677-685` · [RFC-0018](RFC-0018-reporting-metrics-breakdown.md) §6 `:179-214` · [RFC-0019](RFC-0019-declared-service-export.md) §6 `:255-275` · [RFC-0020](RFC-0020-action-contract.md) §8 `:323-372` |
| **Spec impact** | `spec/02-kernel.md` §2.6（Constraint）、`patterns/registry/reporting.yaml`（`dimension_def.via` 形状）、`patterns/registry/search.yaml`（`slices` 段）——**获批后另行派发**，本 RFC 不顺手做（RFC-0017 头部纪律） |
| **Conformance** | 无新增 extension；三节各自列出「后续代码任务验收要点」，只列要点不写代码 |
| **Reference** | `SC/internal/bir/scopes.go` · `SC/internal/bir/validate_scopes.go` · `SC/internal/bir/via_chain.go` · `SC/internal/bir/validate_ordering_test.go` · `SC/internal/analytics/types.go` · `SC/internal/analytics/validate.go` · `SC/internal/pass/analytics.go`（**本仓外部文件，路径前缀 `SC/` 指 `/Users/edo/Projects/sc-mini`**） |

> **读者注意**：本文已于 2026-10-15 获 owner 接受（`accepted`）。它只做落点裁决，不实现任何代码（任务书「写完停下等人审。不写代码」）。§11 的四条裁决是本文的规范后果。实现批另行派发。
> 每项裁决给出**决定 + 理由 + 拒绝的方案 + 后续验收要点**。
> 本文最重要的结构是**三类标注**——每一个论断都显式打上其中之一：
>
> | 标记 | 含义 |
> |---|---|
> | ✅ | **现行规范已有明文**（附 `文件:行号`，本文只引用不重裁） |
> | 🆕 | **需要本 RFC 新定义**（现行规范里不存在，本文首次提出） |
> | ⏳ | **需 owner 裁决**（存在真实权衡，本文给建议但不代裁） |
>
> **所有「文件:行号」均经本次起草逐条实读确认**（本仓纪律：内部文档的行号也必须验，
> 对外文档会被没读过代码的人当权威）。未实查的点显式标「待查证」。
> **本 RFC 不写 Go 代码、不改 schema、不改 golden、不注册诊断码。**

---

## 1. Summary

sc-mini 的 BIR 有 541 行（`SC/internal/bir/types.go`），父项目原状只有 83 行
（`/Users/edo/Projects/software-compiler/internal/bir/types.go`）。前面的任务已把
Metrics、Services、Actions、export、i18n 五个概念分流到 Pattern、CEL 或 DP。
本文处理**剩余三个**：Scopes、ViaChain、序关系。

| # | 概念 | 裁决 | 落点 | 依据强度 |
|---|---|---|---|---|
| 1 | **Scopes（命名行集切片）** | **行集部分采纳**：落 `search` Pattern 编译期 `slices`；**实体级 `scopes:` 块不迁移**；时间窗部分归 `reporting.ranges` + export `scope.range` | Pattern 参数（search `slices`） | ✅ 已有明文（RFC-0020 §8） |
| 2 | **ViaChain（跨关系路径）** | **采纳为结构化引用**（非 CEL 路径）：落 `reporting.dimensions[].via`，深度 ≤4，仅 many-to-one | Pattern 参数（reporting `via`） | ✅ 已有明文（RFC-0018 §6）+ 🆕 形状定义 |
| 3 | **序关系（`must_be_before / must_be_after`）** | **落 CEL constraint，不新增闭集 consequent**（§5.3 建议已由 owner 确认，§11） | CEL（`Constraint.Expression`） | 🆕 本 RFC 裁决，✅ 2026-10-15 确认 |

**三节的共同判据**：①**薄 BIR**（D-bir，`00-decisions.md:25`）——凡能由 Pattern 参数、
capabilities 注册表或 CEL/闭集谓词表达的，不进 BIR 原语；
②**D-expr**（`00-decisions.md:26`）——**只在一个运行时求值 → CEL**；
**必须同时编译进多种语言（前端、SQL、后端 guard）→ 闭集谓词**。

---

## 2. 事实基础（逐条给出位置）

### 2.1 sc-mini 三概念的定义与证据（外部仓，路径前缀 `SC/`）

| # | 事实 | 位置 |
|---|---|---|
| F1 | `Scope` 是实体上的**命名行集**：`{Name, Label, All []Predicate, Range *ScopeRange}`，注释自述「a conjunction of predicates (and an optional time range) that list, export and metrics can reference by name」 | `SC/internal/bir/scopes.go:5-13` |
| F2 | `ScopeRange` 把一个 metrics range 钉在业务日期字段上：`{Field, From(="metrics.ranges"), Required}` | `SC/internal/bir/scopes.go:15-20` |
| F3 | `ScopeSetSlot`（export 服务的切片绑定位）`{Name(固定名/空=调用方绑定), Required}`；`ServiceScope = {Set *ScopeSetSlot, Range *ScopeRange}` | `SC/internal/bir/scopes.go:22-34` |
| F4 | `ResolveScopeName` 把**lifecycle 状态值**综合成同名 scope（`status == <state>`） | `SC/internal/bir/scopes.go:68-91` |
| F5 | Scope 校验：`SCP-001..008`（名字格式/重名/空/引用/谓词/range）——**SCP-008 禁止实体 scope 只声明 range**（时间窗归 `services[].scope.range`） | `SC/internal/bir/validate_scopes.go:10-39`（SCP-008 在 `:26-28`） |
| F6 | scope 谓词复用闭集算子，但**拒绝 `ref_is_sentinel`**（它驱动表单行为、需目录 lookup，无法作为行集 WHERE） | `SC/internal/bir/validate_scopes.go:117-136`；测试 `SC/internal/bir/scopes_test.go:43-65` |
| F7 | `ViaChain []string`：一串**沿外键 parent-ward** 的引用字段跳（hop）；标量与单元素序列同义，空序列非法；多跳**保持粒度**（每行至多 join 一行，聚合不翻倍） | `SC/internal/bir/via_chain.go:5-19, 28-54` |
| F8 | 深度上限 `MaxViaChainDepth = 4`；注释说明该上限同时使**环**可在不做图遍历的情况下被检出（回访实体的链必比不回访的长） | `SC/internal/analytics/types.go:61-69` |
| F9 | ViaChain 的**唯一消费点**是分析查询维度：`analytics.Dimension.Via bir.ViaChain` | `SC/internal/analytics/types.go:154-165`（`:163`） |
| F10 | ViaChain 校验：逐跳必须是 reference 字段、target 已声明；超深报 `PRES-047`，跳解析失败报 `PRES-042` | `SC/internal/analytics/validate.go:181-219`（深度检查 `:183`） |
| F11 | ViaChain 下降为**每跳一个 LEFT JOIN**（`On: cur.id = alias.id`），many-to-one，行不复制 | `SC/internal/pass/analytics.go:207-291`；hop 定义 `:300-310` |
| F12 | via 目标字段若是 reference，再补一个 display join 取目录显示列 | `SC/internal/pass/analytics.go:257-280` |
| F13 | **另有一个同名但不同义的 `via`**：BIR metrics 的 `bir.Dimension.Via` 是 `string`（**单跳**），与分析轨的 `ViaChain`（多跳）不是一个类型 | `SC/internal/bir/types.go:326-335`（`:333`）；单跳校验 `SC/internal/bir/validate_measure.go:255-284` |
| F14 | 序关系是闭集 consequence 的两个算子：`OpMustBeBefore = "must_be_before"` / `OpMustBeAfter = "must_be_after"`；右侧操作数走 **`Consequent.OtherField`**（同实体的兄弟字段，不是字面量） | `SC/internal/bir/types.go:492-519`；`Consequent` 结构 `:528-541`（`:540`） |
| F15 | 序关系是**严格**的（`field` 必须严格前于/后于 `other_field`，零长区间即违规）；操作数类型闭集 = `date\|datetime\|integer\|decimal` | `SC/internal/bir/types.go:480-491`；闭集测试 `SC/internal/bir/validate_ordering_test.go:141-151` |
| F16 | 序关系的三条诊断：`CST-013`（缺 `other_field` 或自指）、`CST-014`（`other_field` 不可解析）、`CST-015`（两操作数类型不一致或类型不可排序）；CST-015 的消息必须点出可排序集 | `SC/internal/bir/validate_ordering_test.go:78-132` |
| F17 | 序关系「**没有任何 interaction shell 能投影**」——shell 的 effect 是表单控件状态（disable/reveal/hide/require），无法表达「此值必须前于彼值」 | `SC/internal/bir/types.go:507-512` 注释 |

### 2.2 父项目（集成后 worktree）已有的相近机制

| # | 事实 | 位置 |
|---|---|---|
| F18 | 集成后的 BIR `Entity` **没有 `Scopes` 字段**；`Constraint` 也**没有 `Then`/`Consequent`/`When`/`OtherField`**——它是 `{Name, Kind, Target, Expression, Message, On, Require}` | `internal/bir/types.go:121-130`（Entity）、`:261-280`（Constraint/ConstraintPredicate；2026-10-15 复读，起草时记作 `:253-279`） |
| F19 | kernel Constraint 的 `expression` 承载 **CEL**；`precondition`/`postcondition` 标注「待 Level 3」 | `spec/02-kernel.md:211-229`（`:225`） |
| F20 | CEL 类型环境只有 `bool\|int\|string`；未声明类型落 `DynType` | `internal/expression/expression.go:19-26, 41-51` |
| F21 | `validation` Pattern 的跨字段规则 `cross_field_dependency` 走 **CEL**（`condition_expr` → `capir.ExpressionRule{Kind:"validation", Expression: ...}`） | `internal/pattern/validation.go:118-135`；`patterns/registry/validation.yaml:40` |
| F22 | `reporting` Pattern 的 `dimension_def` **已有 `via`**：类型 `string`，描述「first hop must be a reference field declared on the host; further hops and the terminal `field` resolve in lowering. Depth cap 4, many-to-one only」 | `patterns/registry/reporting.yaml:202-230`（`via` 在 `:216-223`） |
| F23 | `PAT-RPT-002` 覆盖「field absent / via+bucket 同时声明 / via 不是宿主 reference / via 链不落地 / **via 深度超 4**」 | `patterns/registry/reporting.yaml:323-329` |
| F24 | export 的时间窗 `scope.range` = `{field, from, required}`，`field` MUST 是宿主 date/datetime，`from` 引用已声明 ranges 名（未声明 → `CAP-022`） | `internal/capir/types.go:707-721`；[RFC-0019](RFC-0019-declared-service-export.md) §6 `:255-260` |
| F25 | export 的**命名切片引用 `scope.set` 刻意缺席**，其落点「belongs to the S5b RFC」 | `internal/capir/types.go:707-709`；[RFC-0019](RFC-0019-declared-service-export.md) §6 `:274-275` |
| F26 | `search` Pattern 的 registry 已有 **`saved_views`**（运行时命名 filter+sort bundle，含 `visibility: private\|shared\|public`），但**尚无 `slices`** | `patterns/registry/search.yaml:97-163`；`internal/pattern/search.go:21-29`（`searchConfig` 无 slices） |
| F27 | 「scope」在父项目里已被多处占用：`org-scope` Pattern（授权数据域）、export `scope.range`、PS `bind.set`、`ServiceScope`。**它不是一个空闲名字** | `internal/pattern/org_scope.go:35-41`；`internal/capir/types.go:703-712` |

### 2.3 已 accepted / 已明文的上游裁决（本文只引用，不重裁）

| # | 裁决 | 位置 |
|---|---|---|
| F28 | **命名切片落点 = search Pattern 编译期 `slices`**（`saved_views` 机制改编译期声明）；**否决** lifecycle state 自动派生；**否决**实体级 `scopes:` 块（「加厚 BIR」）；实现推迟 | [RFC-0020](RFC-0020-action-contract.md) §8 `:325-372`（决定 `:327-340`，否决 `:366-372`） |
| F29 | **via 深度 ≤4，仅 many-to-one**（本文引用，S6c 承接该值） | [RFC-0018](RFC-0018-reporting-metrics-breakdown.md) §6.2 `:199-204` |
| F30 | ranges 载体 = `reporting.ranges`；**拒绝**应用级 range 词汇 | [RFC-0018](RFC-0018-reporting-metrics-breakdown.md) §5 `:166-178` |
| F31 | export 过滤必须是**闭集**而非 CEL——理由：同一过滤形状要**编进 list 与 export 两处 SQL**，CEL 只在单一运行时求值 | [RFC-0019](RFC-0019-declared-service-export.md) §6 `:261-270, 291` |
| F32 | **序关系不可投影**（`PRES-048`）：`range-gating` 只由服务端执行，并发降级诊断 | [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §D-pres-3 `:677-685`；`00-decisions.md:155` |
| F33 | 规则绑定类「需要服务端执行的形态**必须**写 `binding: <BIR constraint>`，PS 里不写条件」 | [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §D-pres-2 `:661-675`（`:669`） |
| F34 | S2a 映射把 sc-mini `CST-013/014/015` 映射为 `PAT-VAL-017/018/019`，归 **validation Pattern**；把 `SCP-001..008` 整段标「暂不迁移」，落点待命名切片 RFC | `code-mapping.md:160-162`、`:272-283` |

---

## 3. 裁决一：Scopes（命名数据切片）

> **本节性质**：RFC-0020 §8 已裁决**行集部分**的落点（F28）。本节**只引用并补齐剩余部分**，
> 不重开该裁决。补齐的对象是 F2/F3/F5 三处 sc-mini 独有但 RFC-0020 未覆盖的细节。

### 3.1 sc-mini 的语义（三段拆解）

sc-mini 的 `Scope`（F1）实际混了**三种不同性质**的东西，集成时必须逐段决定：

| 段 | sc-mini 形状 | 证据 | 性质 |
|---|---|---|---|
| **S-a 行集谓词** | `Scope.All []Predicate` | F1、F5、F6 | 命名的行集 ≈ 过滤面 |
| **S-b 时间窗** | `Scope.Range` / `ServiceScope.Range`（`ScopeRange`，`from: metrics.ranges`） | F2、F5（SCP-008） | 命名的时间窗 |
| **S-c 切片绑定位** | `ServiceScope.Set *ScopeSetSlot`（固定名或调用方绑定 + required） | F3 | 导出服务消费切片的接口 |

另有 `ResolveScopeName`（F4）这一**综合机制**：把 lifecycle 状态值当切片名解析。

### 3.2 逐段裁决

**(1) S-a 行集谓词 → `search` Pattern 的编译期 `slices`。** ✅ **已有明文**（F28）。
理由与拒绝方案见 RFC-0020 §8 `:357-372`（切片 = 命名行集；行集闭集 = L3 filter 面；
落点与 filters 同源）。本节**不重复论证**。

⚠️ **本文纠正一处混淆**：任务书把该落点描述为「命名数据切片」，而 §2.1 F7 的 **`ViaChain` 是另一个概念**——
sc-mini 的两个「路径/切片」类概念（`ViaChain` vs `Scope`）必须分开，本文 §4 另节处理 ViaChain。

**(2) S-b 时间窗 → `reporting.ranges`（声明）+ export `scope.range`（消费）。** ✅ **已有明文**：
- ranges 载体是 `reporting.ranges`（F30）。
- export 的时间窗形状 `{field, from, required}` 已在 `ExportRange` 落地（F24）。
- **实体级 `Scope.Range` 不迁移**：sc-mini 自己的 SCP-008 已禁止「实体 scope 只声明 range」
  （F5，`validate_scopes.go:26-28`），并把时间窗指向 `services[].scope.range`。
  集成后既无实体级 scope，也无动机保留一个「实体 scope 上的 range」位。

**(3) S-c 切片绑定位（`ScopeSetSlot`）→ 保持缺席，不本轮落地。** ✅ **已有明文**（F25、F28）：
`export.scope.set` 与 PS `bind.set`（`PRES-027`）在切片实现落地前不可用；切片实现属首个消费批次。

**(4) lifecycle state 综合（`ResolveScopeName`）→ 不迁移。** ✅ **已有明文**（F28 否决方案）。

### 3.3 🆕 需要本 RFC 新定义的部分

| # | 需定义 | 建议 | 说明 |
|---|---|---|---|
| N1 | **`slices` 的具体 schema 形状** | 按 RFC-0020 §8 `:336-339` 的示例定形：`slices: [{name, filter: [<闭集谓词>]}]`；谓词只能引用 search `params.fields`（= L3 filter 面） | RFC-0020 §8 给了 YAML 示例但未落 schema；`patterns/registry/search.yaml` 现无 `slices`（F26）。**形状本身由 RFC-0020 §8 定，本文只指出落 schema 是后续任务的活** |
| N2 | **`slices` 与既有 `saved_views` 的关系** | **并存**（§11 Q1 = B） | `search.yaml:97-163` 的 `saved_views` 是**运行时** bundle（含 `visibility`）；RFC-0020 §8「改编译期声明」的字面不删除该机制。选项分析保留在 §3.4 |
| N3 | **`Scope` 谓词拒绝 `ref_is_sentinel` 的规则是否随切片迁移** | 迁（切片谓词限定在 L3 filter 面，`ref_is_sentinel` 本就不在 L3 面内） | sc-mini 的 SCP-007/`validate_scopes.go:125-134` 是显式拒绝；集成后由「L3 filter 面不含 sentinel」**结构性**保证，无需专门码 |

### 3.4 ⏳ 需 owner 裁决

> **2026-10-15 已裁决：Q1 = B（并存）。** 记录见 §11。以下选项分析保留，不回填、不删。

> **Q1：`search.slices` 与 `search.saved_views` 是替换还是并存？**
>
> **事实**：`patterns/registry/search.yaml:97-163` 现有的 `saved_views` 是**运行时**机制——
> 它声明 `visibility: private|shared|public`（`search.yaml:116-120`）、`icon`、`share_link` 等
> **呈现/权限**字段，明显是「用户自建、可共享的过滤器集合」。而 RFC-0020 §8 的 `slices`
> 是**编译期**声明（谓词受限、名字是闭集）。两者**不是同一个东西**（F26 vs F28）。
>
> **选项**：(A) `slices` 取代 `saved_views`（compile-time only，砍掉运行时 bundle）；
> (B) 二者并存（`slices` = 编译期内置切片，`saved_views` = 用户运行时收藏）。
> **本文倾向 B**（并存），理由：`saved_views` 的 `visibility` 是**运行时可变的用户数据**，
> 不是 BIR 事实，编译期无法表达；而 RFC-0020 §8 的 `slices` 解决的是「PS/export 需要
> 一个**已声明的名字**去绑定」的问题——两者面向的消费者不同。
> **⚠️ 但 RFC-0020 §8 的措辞是「`saved_views` 机制改编译期声明」，字面读作替换**——
> 起草时这是**真·待裁**，本文不代裁。
> **2026-10-15 已推翻该悬置**：owner 裁并存（§11 Q1）。RFC-0020 正文不改。

### 3.5 后续代码任务验收要点（只列要点，不写代码）

| # | 要点 | 归属 |
|---|---|---|
| A1 | `search` registry 增 `slices` 段（形状按 RFC-0020 §8）；`searchConfig` 增 `Slices` 字段并解码 | 首个切片消费批次 |
| A2 | 切片谓词只能引用 `params.fields`；引用越界报 `PAT-SRCH-*`（号位待定） | 同上 |
| A3 | `SCP-001..008` 映射表由「暂不迁移」改为 `PAT-SRCH-*`（同步 `code-mapping.md` §4.10） | 同上（按 RFC-0018 先例由实现批次同步） |
| A4 | 切片落地后接通 `export.scope.set` 与 PS `bind.set`（`PRES-027`） | 首个消费批次 |
| A5 | **不变式**：实体 `Entity` **MUST NOT** 新增 `Scopes` 字段（保持 F18 现状）——回归护栏 | 全程 |

---

## 4. 裁决二：ViaChain（跨关系路径）

### 4.1 sc-mini 的语义与证据

`ViaChain`（F7）是一串**逐跳沿外键 parent-ward** 的引用字段跳：

- 第 1 跳是查询实体上的 reference 字段；第 N 跳是第 N-1 跳落点实体上的 reference 字段。
- **只允许 many-to-one**：每跳至多 join 一行，**保持粒度**（grain-preserving），聚合计数不变。
  反向（parent→children）会 fan out，**刻意不可表达**（F7、F11）。
- 深度上限 **4**（F8），超深报 `PRES-047`（F10）。
- 标量与单元素序列**同义**（`via: customer` ≡ `via: [customer]`），空序列非法（F7）。
- 下降为**每跳一个 LEFT JOIN**（F11）；目标字段是 reference 时再补 display join（F12）。

### 4.2 父项目已有机制

`reporting` Pattern 的 `dimension_def.via`（F22）**已经声明**了同一概念：深度 4、仅 many-to-one、
逐跳 reference、`PAT-RPT-002` 覆盖解析失败/深越界（F23）。RFC-0018 §6.2 已给出该深度值（F29，✅ 已有明文）。

### 4.3 候选落点与裁决

| 候选 | 判据检验 | 结论 |
|---|---|---|
| **A 结构化引用**（`reporting.dimensions[].via` 为一串 reference 字段名） | 必须编进 SQL JOIN（多投影位置）⇒ D-expr 的「多语言」分支 ⇒ 闭集/结构化 | ✅ **采纳** |
| **B CEL 中的路径表达式**（如 `customer.source.name`） | CEL 只在单一运行时求值；且 CEL 无法把路径拆成**逐跳 JOIN 计划**，也无法做「每跳必须是 reference 字段」的编译期类型门（F10 的核心校验） | ❌ 否决 |
| **C BIR 原语**（新增顶层 `via_paths:` 段） | 加厚 BIR；`reporting` Pattern 已能承载（F22） | ❌ 否决 |

**裁决：采纳 A（结构化引用），落 `reporting.dimensions[].via`。** ✅ 落点已有明文（F22/F29），
🆕 形状需本 RFC 补齐（见 §4.4）。

`via` 的词义**唯一登记方**是 [spec/00-conventions.md §3.2](../../spec/00-conventions.md)
（D-47 / D-19）。本节与 §4.4 的 ViaChain 是该词条下的**分析链形状**，不另立词表；
权限、报表、export 各语境下的 `via` MUST 引用同一词条。

**理由**：
1. **D-expr 直接形式化**：via 要编进 SQL JOIN，属于「必须同时编译进 SQL」的多投影位置 —— 与
   RFC-0019 §6 拒绝「export 走 CEL 过滤」是**同款判据**（F31）。CEL 路径表达式无法生成 JOIN 计划。
2. **编译期类型门**：每一跳必须是 reference 字段、且 target 必须已声明（F10）——这是
   「结构化引用」才能做的检查；CEL 里 `a.b.c` 的 b/c 是不是 reference、落点实体是谁，
   表达式字符串无法承载。
3. **薄 BIR**（D-bir）：`reporting` Pattern 已有 `via` 位（F22），无需新增 BIR 原语。

### 4.4 🆕 需要本 RFC 新定义的部分

| # | 需定义 | 现状问题 | 建议 |
|---|---|---|---|
| N4 | **`via` 的编码形状（scalar vs sequence）** | RFC-0018 §6.2 说深度 ≤4（**链**），但 `reporting.yaml:216-217` 把 `via` 的类型写成 **`string`**（单值）——二者不一致 | 照 sc-mini `ViaChain`（F7）：**标量与单元素序列同义**，接受 `via: customer` 与 `via: [customer, source]` 两种拼写；空序列非法。**schema 类型应改为 `string \| string[]`（或 `oneOf`）** |
| N5 | **两个 `via` 概念的合并** | sc-mini 有**两个** via：`bir.Dimension.Via string`（metrics，**单跳**，F13）与 `analytics.Dimension.Via ViaChain`（分析轨，**多跳**，F9） | 集成后**统一为** `reporting.dimensions[].via`（多跳，≤4）。单跳是其长度 1 的特例，不需要第二个概念。**不迁移** sc-mini 的双类型分裂 |
| N6 | **深度的强制点** | RFC-0018 §6.2 给了值 4（F29），`reporting.yaml` 把「深度超 4」归 `PAT-RPT-002`（F23），但集成 lowering 尚未实现该检查 | depth 检查在 reporting Pattern 的 via 解析处（= `PAT-RPT-002` 的现有归属位），**不新增码** |

### 4.5 ⚠️ 对任务书一处事实的纠正（附反证）

> **任务书原文**：「**ViaChain（跨关系路径）**：`SC/internal/bir/via_chain.go`，深度 4，只允许 many-to-one。
> 它**在 dimension、filter、display 中被引用**。」
>
> **反证（实测）**：`ViaChain` 在 sc-mini 全仓的引用**只有一处**——
> `analytics.Dimension.Via`（F9）。实测 `grep -rn "ViaChain" SC/` 的命中集中在
> `via_chain.go`（定义）、`analytics/types.go:163`（唯一消费字段）、`analytics/validate.go`
> 与 `pass/analytics.go`（校验与下降），以及测试。
> - **「filter」**：未采到任何 via 出现在过滤器上的证据。sc-mini 的度量过滤是
>   `Measure.Filter []bir.Predicate`，谓词结构里**没有** via 位。
> - **「display」**：只有一处，且是**间接**的——via 目标字段若为 reference，下降时补一个
>   display join（F12，`pass/analytics.go:257-280`）。这不是「display 引用 ViaChain」，
>   而是「ViaChain 的落点是一个要 display 的 reference」。
>
> **更强结论**：准确表述应是「**ViaChain 只在分析维度的 cross-entity 分组中被消费**；
> 其落点为 reference 时额外触发一次 display join」。任务书的「dimension、filter、display
> 三处」缺乏代码支撑。**这不改变裁决**（落点仍是结构化引用），但纠正了范围陈述。

### 4.6 后续代码任务验收要点

| # | 要点 | 归属 |
|---|---|---|
| B1 | `reporting.yaml` 的 `dimension_def.via` 类型由 `string` 改为「标量或序列」并注明同义（N4） | reporting 实现批次 |
| B2 | via 解析：逐跳校验 reference + target 已声明 + 深度 ≤4，全部报 `PAT-RPT-002`（F23，**不新增码**） | 同上 |
| B3 | via 下降：每跳一个 LEFT JOIN，many-to-one；**不得**表达 collection 方向 | 同上 |
| B4 | **负例**：via 回访实体（环）→ 必因超深被 `PAT-RPT-002` 拒绝（F8 的「深度即环检测」性质） | 同上 |
| B5 | **不变式**：via **MUST NOT** 表达 fan-out（parent→children）；这是「聚合不翻倍」的结构性保证 | 回归护栏 |

---

## 5. 裁决三：序关系（`must_be_before / must_be_after`）

### 5.1 sc-mini 的语义与证据

序关系在 sc-mini 是**闭集 consequence 的两个算子**（F14）：`must_be_before` / `must_be_after`，
右侧操作数是**同实体的兄弟字段**（`Consequent.OtherField`），语义是**严格**排序
（零长区间违规，F15）。三条诊断 CST-013/014/015（F16）。关键事实：**没有任何 interaction
shell 能投影它**（F17）。

### 5.2 父项目已有机制与上游裁决

| 机制 | 位置 | 与序关系的关系 |
|---|---|---|
| kernel Constraint 的 CEL 面 | `Constraint.Expression`（F18/F19） | 已存在，可承载 `a < b` 这类跨字段表达式 |
| validation Pattern 的 `cross_field_dependency` | `internal/pattern/validation.go:118-135`（F21） | 已经**用 CEL** 表达跨字段依赖，投影为 `capir.ExpressionRule{Kind:"validation"}` |
| PRotecondition 的两形态先例 | [RFC-0020](RFC-0020-action-contract.md) §6 | 闭集谓词形态**用于可投影**（前端 disabled + 422）；CEL 形态**服务端唯一**（`EXPR-PROJ-002`） |
| **序关系不可投影**（`PRES-048`） | [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §D-pres-3 `:677-685`（F32） | 序关系**只能**服务端执行 |
| 规则绑定必须写 `binding: <BIR constraint>` | ADR-0001 §D-pres-2 `:669`（F33） | 序关系的所有权归 BIR，PS 不写条件 |

### 5.3 候选落点与裁决

| 候选 | 判据检验 | 结论 |
|---|---|---|
| **A 闭集谓词的一种 consequent**（新增 `must_be_before/after` + `other_field`） | 闭集谓词的**存在理由**是「同时编进前端与后端」（D-expr 多语言分支 / RFC-0020 §6 的「可投影形态」）。但 **PRES-048 明示序关系不可投影**（F32）⇒ 它的多语言分支**不成立** | ❌ 否决 |
| **B CEL constraint**（`kind: validation` + `expression: "field_a < field_b"`） | D-expr 单运行时分支：序关系只在**后端 guard** 一处求值（前端不可投影、SQL 不求值）⇒ 落 CEL | ✅ **建议采纳** |
| **C 新增 BIR 原语**（如实体级 `orderings:` 段） | 加厚 BIR；无必要 | ❌ 否决 |

**建议裁决：采纳 B —— 序关系落 CEL constraint，不新增闭集 consequent，不引入 `other_field`。**

> **2026-10-15 owner 确认采纳 B。** 记录见 §11。上文候选比较保留。

**理由（逐条对照两条原则）**：
1. **D-expr**（`00-decisions.md:26`）：判别式是「**只在一个运行时求值 → CEL**；必须同时编译进
   多种语言 → 闭集谓词」。序关系**只**在服务端 guard 求值（F32：前端不可投影；SQL 不承载
   校验约束）⇒ 落在 CEL 分支。
   **反向对照**（同一判据的另一次应用）：RFC-0019 §6 之所以**拒绝** export 用 CEL，是因为
   export 过滤要**同时**编进 list 与 export **两处 SQL**（F31）——序关系没有第二处，故不适用该否决。
2. **PRES-048 的结构性含义**：闭集谓词的**好处**是「前端能 disable」。既然序关系**不能**投影
   （F32），那么引入闭集 consequent 只会得到「一个声称可投影、实际必须发降级诊断」的形态——
   而 CEL 形态**天生**就是服务端唯一，正好与 `EXPR-PROJ-002`（RFC-0020 §6 的 CEL 形态降级码）
   语义一致。**CEL 是更诚实的载体。**
3. **薄 BIR**（D-bir）：CEL 面**已经存在**（F18/F19），而 `Consequent`/`other_field`/`must_be_*`
   在集成 BIR 里**不存在**（F18）——采纳 A 等于新增一套 BIR 机制。
4. **任务书「不做」条款**：「不增加**可解析但无人消费**的闭集值」。若新增 `must_be_before/after`
   却因不可投影而无前端消费点，恰是这一条禁止的形态。

### 5.4 🆕 需要本 RFC 新定义的部分

| # | 需定义 | 内容 |
|---|---|---|
| N7 | **序关系的作者面** | 作者写 `kind: validation` + `target: <左侧字段>` + `expression: "a < b"`（CEL 比较）。**不新增** `then`/`other_field`/`must_be_*` |
| N8 | **有序类型门（编译期）** | sc-mini 的闭集 `date\|datetime\|integer\|decimal`（F15）在 CEL 路线下**不能**由表达式字符串承载。需在 BIR 校验层新增一条「CEL 比较的两操作数字段类型必须在有序闭集内」的检查。**号位待定**（本节不改码、不注册码） |
| N9 | **`CST-013/014/015 → PAT-VAL-017/018/019` 映射的改判请求** | `code-mapping.md:160-162`（F34）的三行预设了「`then.other_field` 闭集形状」，而集成 BIR **无该形状**（F18）。若采纳 CEL，这三码的**条件**不再成立。**建议**：①「缺操作数 / 操作数不可解析」退化为 CEL 的既有类型检查码（`EXPR-TYPE-001` / `EXPR-REF-001`，`internal/expression/expression.go:64-77`）；②「类型不可排序」保留为 N8 的新声明期检查。**本文只提出改判请求**，实际号位由 owner 与 S2a 决定（沿用 RFC-0018 先例：映射表由实现批次同步） |

### 5.5 ⏳ 需 owner 裁决

> **2026-10-15 已裁决：Q2 = A（仅有序标量）；Q3 = 默认 CEL runtime，缺则 target 自扩展且扩展前必须报诊断。** 记录见 §11。以下选项分析保留，不回填、不删。

> **Q2：序关系的 CEL 承载是否需要扩 CEL 类型环境？**
>
> **事实**：集成后的 CEL 类型环境只有 `bool\|int\|string`（F20，`expression.go:22-26`），
> 未声明类型落 `DynType`；而 sc-mini 的序关系闭集**包含 `date`/`datetime`/`decimal`**（F15）。
> 后者在现有 CEL 映射下会被当成 `string`（RFC-0017 §4.4.3 登记的 `expressionType`
> 默认分支行为），于是 `starts_on < ends_on` 会**按字符串字典序**比较。
>
> **选项**：(A) **扩 CEL 类型环境**（为 date/datetime/decimal 引入相应类型或显式约定），
> 使比较的语义由类型系统保证；(B) **接受 ISO-8601 字典序**（对 `YYYY-MM-DD` 的 date
> 字典序 ≡ 时间序），但在各 target 运行时**补一致性验证并登记**。
>
> **本文倾向 A**（更可验证、不依赖未实测的字典序假设），但 A 涉及 `internal/expression`
> 与各 target CEL runtime 的类型映射，**超出本 RFC 的纯文档范围**（任务书「不写代码」）。
> ⚠️ **起草时**本文不声称字序方案成立（见 §7.1）。**2026-10-15 已推翻该悬置**：字序方案（选项 B）不采纳，见 §11。各 target 上新类型比较是否正确仍未实测。
>
> **Q3（次生）：无 CEL 消费点的 target 怎么办？**
> CEL 的最终求值在 target 的 CEL runtime（`internal/expression/expression.go:6-8` 注释：
> 如 Laravel 用 `cel-php`）。若某 target 未接 CEL runtime，序关系约束在该 target 上**无消费点**。
> 这与 RFC-0017 §4.3.2 的 **GAP-006 教训**（「声明了但无消费点」）同型——
> 是否要求每个 target 显式声明「校验约束的求值路径」，请 owner 一并裁定。

### 5.6 后续代码任务验收要点

| # | 要点 | 归属 |
|---|---|---|
| C1 | 序关系作者面 = `kind: validation` + CEL 比较（N7）；**MUST NOT** 新增 `must_be_*`/`other_field` | validation/reporting 之外的约束批次 |
| C2 | 有序类型门（N8）：两操作数的 **BIR 字段类型**必须在 `date\|datetime\|integer\|decimal` 内（不看折叠后的 `expression.Type`，否则 `reference` 会伪装成 `int`，§11.3）；否则报声明期诊断（号位待定） | 同上 |
| C3 | `CST-013/014/015` 映射改判落地并同步 `code-mapping.md` §4.4（N9） | 同上 |
| C4 | **负例先行**：`a < b` 的两个操作数一个 `date` 一个 `integer` → MUST 被拒（对应 F16 的 `CST-015` 语义） | 同上 |
| C5 | Q2 已选 A（§11）：为 `date\|datetime\|decimal` 补 CEL 类型（`integer` 已是 `TypeInt`）+ 各 target 映射测试。复合字段不进此闭集 | 独立任务（获批后派发） |
| C6 | **不变式**：`Constraint` **MUST NOT** 新增 `Then`/`Consequent`/`When`/`OtherField` | 回归护栏 |

---

## 6. 三类标注汇总（本节是本文的核心结构）

### 6.1 ✅ 现行规范已有明文（本文只引用）

| # | 论断 | 位置 |
|---|---|---|
| 1 | 命名切片行集落 `search` 编译期 `slices` | RFC-0020 §8 `:327-340` |
| 2 | lifecycle state 自动派生切片被否决 | RFC-0020 §8 `:342-345, 372` |
| 3 | 实体级 `scopes:` 块被否决（加厚 BIR） | RFC-0020 §8 `:371` |
| 4 | ranges 载体 = `reporting.ranges`，拒绝应用级 range 词汇 | RFC-0018 §5 `:166-178` |
| 5 | export 时间窗 `scope.range = {field, from, required}`，未声明 range → `CAP-022` | RFC-0019 §6 `:255-260`；`internal/capir/types.go:714-721` |
| 6 | `export.scope.set`（命名切片引用）本轮缺席，实现推迟 | RFC-0019 §6 `:274-275`；RFC-0020 §8 `:347-352` |
| 7 | via 深度 ≤4、仅 many-to-one | RFC-0018 §6.2 `:199-204`；`patterns/registry/reporting.yaml:216-223` |
| 8 | via 解析失败/深越界归 `PAT-RPT-002` | `patterns/registry/reporting.yaml:323-329` |
| 9 | 序关系不可投影（`PRES-048`），只由服务端执行 | ADR-0001 `:677-685`；`00-decisions.md:155` |
| 10 | 规则绑定类必须写 `binding: <BIR constraint>`，PS 不写条件 | ADR-0001 `:669` |
| 11 | constraint CEL 面已存在；`Constraint.Expression` 承载 CEL | `internal/bir/types.go:260-268`；`spec/02-kernel.md:225` |
| 12 | validation Pattern 已用 CEL 表达跨字段依赖 | `internal/pattern/validation.go:118-135` |
| 13 | D-expr / D-bir 判据 | `00-decisions.md:25-26` |
| 14 | 「多投影位置 ⇒ 闭集，CEL 只在单一运行时」的反向先例（export） | RFC-0019 §6 `:261-270, 291` |
| 15 | `via` 词条的唯一登记方 = `spec/00-conventions.md` §3.2（五义锁定，D-47 / D-19）；本 RFC 的 ViaChain 只引用该词条、不另立词表 | [spec/00-conventions.md §3.2](../../spec/00-conventions.md) |

### 6.2 🆕 需要本 RFC 新定义

| # | 新定义 | 节 |
|---|---|---|
| 1 | `slices` 落 schema（形状由 RFC-0020 §8 定，落点是本文指出） | §3.3 N1 |
| 2 | `slices` 谓词面 = L3 filter 面（`ref_is_sentinel` 由结构性排除替代专门码） | §3.3 N3 |
| 3 | `via` 编码形状：标量与单元素序列同义（scalar-vs-sequence） | §4.4 N4 |
| 4 | 两个 via 概念合并为一个（多跳 `reporting.dimensions[].via`） | §4.4 N5 |
| 5 | via 深度强制点 = `PAT-RPT-002` 的现有归属位（不新增码） | §4.4 N6 |
| 6 | 序关系作者面 = CEL（不新增 `then`/`other_field`/`must_be_*`） | §5.4 N7 |
| 7 | 有序类型门（CEL 路线下的编译期校验） | §5.4 N8 |
| 8 | `CST-013/014/015` 映射改判请求 | §5.4 N9 |

### 6.3 ⏳ 需 owner 裁决

| # | 待裁 | 节 |
|---|---|---|
| 1 | `search.slices` 与 `search.saved_views` 是**替换**还是**并存** | §3.4 Q1 |
| 2 | 序关系 CEL 是否需扩 CEL 类型环境（date/datetime/decimal） | §5.5 Q2 |
| 3 | 未接 CEL runtime 的 target 上，序关系约束是否要求显式声明求值路径（GAP-006 同型） | §5.5 Q3 |

**统计**（D-47 收口批后）：✅ **15** 条 · 🆕 **8** 条 · ⏳ **3** 条。

> **2026-10-15**：上表三问均已裁决，见 §11。本表保留为问题索引，不改写问题原文。

---

## 7. 未决项与未实测项（诚实性清单）

### 7.1 未实测（不得在实施时当已知事实）

| # | 项 | 为何未实测 |
|---|---|---|
| 1 | **date/datetime/decimal 的 CEL 比较在各 target 上是否语义正确** | 政策已定：不采纳字典序，扩类型环境（§11 Q2）。**比较实现仍未实测**，与 [RFC-0023](RFC-0023-bir-temporal-types.md) §12 U2 同域。起草时「既不声称字序成立也不声称不成立」**已推翻** |
| 2 | **各 target 的 CEL runtime 覆盖度** | 未逐 target 实查「校验约束是否有求值路径」（§5.5 Q3） |
| 3 | **`reporting.yaml` 的 `via: {type: string}` 与 RFC-0018「链」的最终 schema 形状** | 形状由本文 N4 提出，实施批次落 schema 时确认 |

### 7.2 需实现批次解决的前置

| 项 | 归属 |
|---|---|
| `search.slices` 消费链（registry → Expand → 闭集覆盖 → export/PS 接通） | 首个切片消费批次（§3.5） |
| `reporting.dimensions[].via` 的多跳解析与下降（含 depth ≤4 强制） | reporting 实现批次（§4.6） |
| 有序类型门 + `CST-013/014/015` 映射改判 | 约束批次（§5.6） |
| `code-mapping.md` §4.10（SCP）与 §4.4（CST-013..015）同步 | 各实现批次按 RFC-0018 先例同步 |

### 7.3 ⚠️ 对任务书的两处事实纠正（附反证）

| # | 任务书原文 | 反证 | 更强结论 |
|---|---|---|---|
| 1 | ViaChain「在 dimension、**filter、display** 中被引用」 | 全仓 `ViaChain` 仅被 `analytics.Dimension.Via` 消费（F9）；「filter」无 via 位；「display」仅为 via 落点为 reference 时的 display join（F12） | ViaChain 只在**分析维度的 cross-entity 分组**中被消费；其落点为 reference 时额外触发 display join（§4.5） |
| 2 | 必读材料列 `WT/internal/bir/types.go`，并称「父项目的 BIR 只有 83 行」 | 起草时实测：父项目 `internal/bir/types.go` = **83 行** ✓；本 worktree 当时 **289 行**。2026-10-15 复读本 worktree 为 **290 行** | 「83 行」指**父项目原状**；集成后现状读本 worktree。行数会随集成继续变，结论不变：任务书的 `WT/` 与交付物所在 worktree 是同一仓的不同状态 |

> **另一处（不算错误，但需登记）**：任务书必读列 `SC/internal/bir/validate_ordering_test.go`，
> 实测存在（151 行 ✓）。任务书引用的 sc-mini 文件 **全部存在**，无「用不存在路径推理」的风险。

---

## 8. 与既有 accepted 规范的一致性（本文不改任何 accepted 文本）

| 对象 | 关系 | 说明 |
|---|---|---|
| [RFC-0018](RFC-0018-reporting-metrics-breakdown.md)（accepted） | **引用** | via 深度 ≤4 由 §6.2 给出，本文承接；本文对 `via` **形状**提出补齐（N4），不改 §6.2 的深度裁决 |
| [RFC-0019](RFC-0019-declared-service-export.md)（accepted） | **引用** | `scope.range` 形状与 `scope.set` 缺席由 §6 定，本文不改 |
| [RFC-0020](RFC-0020-action-contract.md)（accepted） | **引用；Q1 已裁** | 命名切片落点由 §8 定，本文不改其正文。§8「`saved_views` 机制改编译期声明」的适用读法 = 并存（§11 Q1），不删除 `saved_views` |
| [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md)（accepted） | **引用** | §D-pres-2/§D-pres-3 是本文 §5 的直接依据，本文不改 |
| `spec/02-kernel.md` §2.6（Normative） | **引用** | 本文不提议改 §2.6。Q2 已选 A（§11），类型环境扩展仍超本文范围，归 C5 |
| `code-mapping.md` §4.4/§4.10 | **改判请求** | §5.4 N9 与 §3.5 A3 提出改判；实际同步归实现批次（RFC-0018 先例） |

**本文不新增诊断码、不改 schema、不改 golden、不注册任何闭集取值**（任务书「不做」条款）。

---

## 9. 停止点

> 按任务书「写完后停下等人审。代码任务在获批后另行派发。」
> 本文交付后**即停**：不实现 BIR/CapIR/TIR/模板/运行时；不新增可解析但无人消费的闭集值。
> **§3.4 Q1、§5.3、§5.5 Q2、§5.5 Q3 已于 2026-10-15 裁决**（§11）。
> 起草时本节写「全文仍是 `proposed`」。**该句已推翻**：同日 owner 将全文接受为 `accepted`。
> 接受不等于开工。实现批按 §3.5 / §4.6 / §5.6 另行派发，本 RFC 仍不写代码。

---

## 10. References

| 链接 | 说明 |
|---|---|
| [RFC-0018](RFC-0018-reporting-metrics-breakdown.md) §6 `:179-214` | dimensions / via 深度 ≤4 / bucket 闭集 |
| [RFC-0019](RFC-0019-declared-service-export.md) §6 `:255-292` | export `scope.range` / `scope.set` 缺席 / 拒绝 CEL 过滤 |
| [RFC-0020](RFC-0020-action-contract.md) §8 `:323-372` | 命名切片落点裁决 |
| [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §D-pres-2 `:661-675` / §D-pres-3 `:677-685` | 规则绑定类 / 序关系不可投影 |
| [00-decisions.md](../planning/integrate-sc-mini/00-decisions.md) §0 `:16` / §1 `:25-26` / §4 `:91` / §7 `:136` / §8 `:151-166` | D-bir / D-expr / metrics via / 命名切片 / 跨槽关系 |
| [code-mapping.md](../planning/integrate-sc-mini/code-mapping.md) §4.4 `:148-162` / §4.10 `:272-283` | CST→PAT-VAL / SCP 暂不迁移 |
| `SC/internal/bir/scopes.go` `SC/internal/bir/validate_scopes.go` `SC/internal/bir/scopes_test.go` | sc-mini Scope 定义、校验、测试 |
| `SC/internal/bir/via_chain.go` `SC/internal/analytics/{types,validate}.go` `SC/internal/pass/analytics.go` | sc-mini ViaChain 定义、深度、下降 |
| `SC/internal/bir/types.go:480-541` `SC/internal/bir/validate_ordering_test.go` | sc-mini 序关系闭集与测试 |
| `internal/bir/types.go`（本 worktree；2026-10-15 复读 290 行） | 集成后 BIR 现状（无 Scopes/Consequent） |
| `internal/expression/expression.go` | CEL 类型环境与诊断码 |
| `patterns/registry/reporting.yaml` / `search.yaml` / `validation.yaml` | 三个 Pattern 的注册表现状 |
| [起草报告](../planning/integrate-sc-mini/reports/R22-s6c.md) | 本次交付报告 |
| [RFC-0017](RFC-0017-unit-conversion.md) §4.4.3 `:438-467` | `expressionType` 不把 `money`/`quantity` 收成可算术类型；§11 Q2 不推翻该条 |
| [RFC-0023](RFC-0023-bir-temporal-types.md) §12 U2 | date 的 CEL 比较仍未端到端验证；与 §11 Q2 同域 |
| `internal/pass/expand.go:149-158` | `expressionType`：未知字段类型默认 `TypeString`（§11 的机制落点） |

---

## 11. owner 裁决记录（2026-10-15）

> 追加记录（`AGENTS-02` §5 S2：被推进或被推翻的原述保留，并标明出处）。
> §3.4、§5.3、§5.5、§6.3 的选项分析**未被改写为结论**。
> 起草时本节写「全文状态保持 `proposed`」。**该句已推翻**：同日 owner 将全文接受为 `accepted`（见文首 Status）。本节仍只记录四条裁决，不改写 §3.4 / §5.5 的选项分析。

### 11.1 §5.3 确认

**采纳 B。** 序关系落 CEL constraint：`kind: validation` + 比较表达式。不新增 `must_be_before` / `must_be_after`、`other_field`、`then`。

Q2 以这条为前提。闭集 consequent（§5.3 候选 A）不采纳。

### 11.2 Q1 = B（并存）

| 机制 | 裁决后的位置 |
|---|---|
| `search.slices` | 编译期内置命名切片。名字是闭集，谓词限制在 L3 filter 面 |
| `search.saved_views` | 保留。运行时用户收藏，含 `visibility` |

RFC-0020 §8 `:327-328`「`saved_views` 机制改编译期声明」的适用读法以本节为准：该句**不**表示删除 `saved_views`。RFC-0020 正文不改（本文 §8）。只读 RFC-0020 的人仍会看到替换字面；适用读法在本节。

### 11.3 Q2 = A（扩类型环境），范围只到有序标量

**不采纳** ISO-8601 字典序（§5.5 选项 B）。比较语义由类型系统保证。

**有序闭集**（沿 N8，不扩大）：`date | datetime | integer | decimal`。`<` / `>` 的两侧必须都在此集内，否则声明期拒绝。

**不进该闭集**，声明期拒绝拿来做序比较：

| 类型 | 为何排除 |
|---|---|
| `localized_string` | 复合值（locale → text + fallback），无全序 |
| `money` | 金额 + 币种。币种不同不能比 |
| `quantity` | 数量 + 单位。单位不同不能比 |
| `address` | 六个子字段 |
| `reference` | 标识，不是有序标量 |
| `enum` | 封闭名，不是有序标量 |

这与 RFC-0017 §4.4.3 一致：不把 `money` / `quantity` 映射成可算术的 CEL 类型。本节**不推翻**该条。

**另登记、不在本 RFC 实施**：每个 Kernel 字段类型有显式 CEL 映射，不再掉进默认分支。本 RFC 只要求有序闭集四类的比较不按字符串进行。

**机制落点**（2026-10-15 实读）：

- 字符串比较的现因是 `internal/pass/expand.go:149-158` 的 `expressionType`：`integer` 与 `reference` → `TypeInt`，`boolean` → `TypeBool`，**其余默认 `TypeString`**。`date` / `datetime` / `decimal` 今天走这条默认。
- `internal/expression/expression.go:49-50` 的 `DynType` 只在 `expression.Type` 闭集（`bool|int|string`）之外的值传入 `celType` 时触发。序关系被当成字符串，**不是**这条分支造成的。
- 实施时改有序四类进入 CEL 环境的映射。`integer` 已是 `TypeInt`（`expand.go:151-152`），C5 要补的是 `date`、`datetime`、`decimal`。
- **类型门必须看 BIR 字段类型，不能看折叠后的 `expression.Type`。** 同一函数把 `reference` 收成 `TypeInt`（`:151-152`）。门若接在折叠之后，`ref_a < ref_b` 会伪装成整数比较而通过。N8 / C2 / C4 的操作数类型以字段声明为准。

**仍未实测**：各 target 上这三类的比较是否语义正确。与 RFC-0023 §12 U2 同域。本裁决是政策，不是测量结果。

### 11.4 Q3

- 默认：target 支持校验约束的 CEL runtime。
- 没有的 target 自行扩展该 runtime。编译器不提供第二条求值路径，也不把序关系改回闭集 consequent。
- 扩展完成前，若所选 target 没有该 runtime，编译 **MUST** 报诊断，不得静默发出无消费点的约束（GAP-006 同型）。
- 诊断号位由实现批次定。本 RFC 不注册新码（§8 末句）。
