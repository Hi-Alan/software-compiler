# RFC-0023: BIR Temporal Types (`date` / `datetime`)

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Accepted** | 2026-10-13（owner 批准 §11 五处 🟡 · §6.6 门控形态 · §6.7 要求 1 承载点）；同日**二次裁决**：§6.7 要求 1 的承载**层**由「BIR 值域校验」改判为**各 target 的入参校验面**（实现批实测：BIR 内无 substrate；见 §6.7 与 §12 U1/U6） |
| **Created** | 2026-10-13 |
| **Task** | 批次 `R27b`（起草任务）；证据来源 [R27-temporal-scope.md](../planning/integrate-sc-mini/reports/R27-temporal-scope.md) |
| **Closes** | appendix-b [G14](../../spec/appendix-b-open-decisions.md) 的**字段类型部分**（**部分关闭**，见 §10.3） |
| **Lifts** | [RFC-0015](RFC-0015-field-type-system.md) §9（`:183`）「v1 边界」中 `date`/`datetime` 的一半 |
| **Spec impact** | [02-kernel.md §2.4](../../spec/02-kernel.md)（`:85`）；[appendix-b](../../spec/appendix-b-open-decisions.md)（登记行 `:32` 与 §5 正文 `:149-163`）；[level-2-profile.md §1](../../spec/level-2-profile.md)（`:18-24`）。**本 RFC 只提议文本，不动 `spec/**`**（见 §6 头部） |
| **Conformance** | Level 2（字段类型系统，0.5.0 起）＋ analytics 扩展（时态锚的可达性） |
| **Reference** | `SC/internal/bir/field_types.go:41-42`（sc-mini 首类时态类型）；[R27-temporal-scope.md](../planning/integrate-sc-mini/reports/R27-temporal-scope.md) |

> **读者注意（本 RFC 的性质）。** 本文**已获 owner 接受**（`accepted`，2026-10-13），做**落点裁决与规范文本提议**，
> **不实现任何代码**，**不改 `spec/**`、`schemas/**`、`internal/**`、`templates/**`、`conformance/**`、`cmd/**`**。
> 每个决策点显式标注两类之一：
>
> | 标记 | 含义 |
> |---|---|
> | ✅ **DECIDED** | owner 已裁决，本文照录为其规范后果，不再作为选项呈现 |
> | 🟡 **PROPOSED** | 起草时存在真实权衡，本文给建议 + 理由 + 锚点、**不代裁**；**本文内五处 🟡 已全部获 owner 批准（2026-10-13）**，见 §11 |
>
> **证据纪律**：本文所有 `文件:行号` 均在当前 worktree（或只读 sc-mini 仓）**逐条实读确认**；
> 凡静态阅读支持的结论，强度上限为「倾向 / 推断」，**不写成绝对断言**。
> **「缺口存在」的证据**与**「修复后的目标形态」**严格分开，不互相转录（§6 的 before/after 是**提议文本**，不是既成事实）。

---

## 1. Summary

在 BIR Kernel 的字段类型闭集中新增 **`date`** 与 **`datetime`** 两种**时态类型**（temporal types），
由 Unspecified 升为 **Specified**，落 BIR 版本 **`0.5`**（MINOR，加性变更）。

- **`date` = 纯日期（无时刻分量）；`datetime` = 日期 + 时刻**（D3，由 D1 派生，见 §11）。
- 两种类型**无类型参数**（无 `currency`/`unit`/`scale`），`required` 语义沿用既有字段级标志（D5）。
- **同批解禁 `bucket` 粒度**（day/week/month/quarter/year，D7）——其 lowering 与 SQL 词汇**已就位**，边际成本≈0。
- **`duration`（`date_diff_days`）/ `link_days` 推迟到后续独立批次**（D9）。
- **交付覆盖全部 5 个 target**：3 个后端（`laravel.v2` / `laravel-cap.v2` / `gin.v2`）
  与 2 个前端（`vue.v2` / `vue-cap.v2`）。

| 类型 | BIR 参数 | 物理列（Lower 展开） | 语义 |
|------|---------|---------------------|------|
| `date` | 无 | 单列，列名 = 字段名（`FieldColumns` 的 default 分支） | 纯日期，无时刻 |
| `datetime` | 无 | 单列，列名 = 字段名 | 日期 + 时刻 |

**物理列类型由 target 声明**（D4）：SQLite 侧有既有先例 = **`TEXT`**，
并有 [R27c](../planning/integrate-sc-mini/reports/R27c-temporal-runtime-evidence.md) 的**实测**支撑（适用条件见 §6.7）；
MySQL 侧的 `DATE` / `DATETIME` 行为**已由同批次实测**——`DATE` 列收下带时刻值**静默截断为纯日期**（严格模式亦不报错），
`DATETIME` 无 2038 上限。**时态列的存储格式与比较方式见 §6.7（实测驱动的规范要求）。**

---

## 2. Motivation

### 2.1 流程动机（**必须写明**：这是一次 Kernel 变更）

**引入 `date` / `datetime` 是新增一个 Kernel 概念**——`spec/02-kernel.md` §2.4 的类型表（`:73-89`）
当前把 `date` / `datetime` 明确标为 **Unspecified**（`:85`），且 `spec/appendix-b-open-decisions.md`
的 **G14「时态数据模型」仍为 `pending`**（`:32`）。
按 `spec/08-versioning-and-evolution.md` §4.1，这同时命中两项 MUST 走 RFC 的条件：
第 1 项「Kernel 新概念（02-kernel）」与第 6 项「appendix-b 中登记的任何开放决策」。
**因此本变更 MUST 走 RFC，不能顺手落在实现批次里。**

### 2.2 动机面（**必须写明**：这是补齐被整合项目，不是修 v2 回归）

**被整合的项目（sc-mini）已经首类支持 `date` / `datetime`**（`SC/internal/bir/field_types.go:41-42`），
且其**分析轨能力大多锚在日期字段上**——`date_field`（窗口锚）、`bucket`（时间分桶）、
`compare`（同比/环比孪生）、`link`（要求日跨度）都以一个业务日期为入口。
本变更的动机是**补齐被整合项目的既有能力**，**不是修复 v2 的回归**——
父项目 v1 从未支持声明日期字段（`internal/bir/validate.go:14-26` 的闭集无 `date`/`datetime`）。

> **两句话都必须保留**，否则后续读者会把本 RFC 误判为「v2 漏做、事后补」：
> ①**流程上**这是新增 Kernel 概念（类型表标 Unspecified、G14 pending）⇒ 走 RFC；
> ②**动机上**被整合项目已支持、其分析轨锚在日期上 ⇒ 是**追平被整合项目**，不是修 v2 回归。

### 2.3 当前的具体痛点（缺口证据，不等于修复形态）

今天一个业务日期**只能建模为 `string`**，导致：

1. **物理列丧失类型语义。** 简单字段列的类型映射对未知类型落 `default: col.Type = "string"`
   （`internal/pass/lower.go:350-352`），endpoint 约束同样落 `default → string, max 255`
   （`internal/lower/endpoint.go:316-317`），migration 表映射也落 `default: mc.Type = "string"`
   （`internal/render/pipeline/crud_backend_vm.go:369-370`）。
2. **分析轨的时态门**在**结构上无法被满足**。`temporalFieldTypes`（`internal/pattern/reporting.go:115`）
   与 `FieldView.IsTemporal()`（`internal/analytics/snapshot.go:79-81`）测的都是
   `f.Type == "date" || f.Type == "datetime"`；而**没有任何 BIR 文档能声明出这两个类型**
   ⇒ 这些门只能靠托管时间戳一面触达。
3. **前端无「日期」概念。** `templates/vue.v2/overlays/registry.yaml` 的四个控件表（`widgets`/`field_init`/
   `field_setup`/`field_mount`，`:34-80`）键为声明字段类型，**无 `date`/`datetime` 键**。

---

## 3. Corpus Evidence

> 按 `spec/08` §4.2：给出**语料编号 + 证据强度**，**不得声称语料完备**。

### 3.1 外部语料（G14 登记的证据）

| 语料 | 内容 | 强度 |
|---|---|---|
| **WD-02 / WD-03 / WD-04** | G14 登记的三条语料（`spec/appendix-b-open-decisions.md:153`） | **single**（G14 行自述 `single (WD, 域公理)`，`:32`） |

### 3.2 被整合项目（sc-mini，只读参照）的实证计数

| 事实 | 计数 | 手段（本次实读/实跑） |
|---|---|---|
| sc-mini 把 `date`/`datetime` 定义为**首类**类型（含 `Temporal: true`） | 2 个类型 | `SC/internal/bir/field_types.go:41-42` |
| sc-mini `examples/` 中 `type: date` 的**声明数** | **5 处 / 3 个文件** | `grep -rn --include='*.yaml' -E "type: *(date\|datetime)" examples/` → 5 行；文件：`mini-crm`、`agent-analytics`、`layout-showcase` |
| sc-mini 的 SQLite 存储映射 | `date: TEXT`、`datetime: TEXT` | `SC/templates/sql/target.yaml:37-38` |

### 3.3 本 worktree 的现状计数（证明「加性、不改旧 golden」）

| 事实 | 计数 | 手段 |
|---|---|---|
| `conformance/` ＋ `examples/` 中 `type: date/datetime` 的声明 | **0** | `grep -rln -E "type: *(date\|datetime)" conformance/ examples/` → 无命中（exit 1） |
| 唯一「类型不支持」负例断言的类型 | `float`（与 date/datetime 无关） | `conformance/level-1/negative/unsupported-field-type/expected/diagnostics.json:2` |

**证据强度小结：** 外部语料为 `single`（弱），被整合项目的实证为**中等**（5 处声明 + 首类类型定义 + 存储映射）。
两者**方向一致**（时态类型是被整合项目的既有能力，且被真实语料使用），但**不构成「完备性」声明**。

---

## 4. Alternatives

### 方案 A（首选）：新增两种 Kernel 字段类型

在 `FieldType` 闭集中加 `date` / `datetime`。**采纳**（见 §5）。

### 方案 B：temporal Pattern（生效段子表展开）——G14 候选路线 2

**否决作为本 RFC 的替代。** 该路线解决的是**effective dating（生效段语义）**，
即「一个业务事实随时间的多个版本如何用子表承载」，与本 RFC 要解决的
「一个域能否声明一个业务日期字段」**不是同一问题**。
把 `date` 建模成 Pattern 无法让 `f.Type == "date"` 成立，因而**无法触达**已经写好、
只等类型存在的分析轨门（`internal/pattern/reporting.go:115`、`internal/analytics/snapshot.go:79-81`）。
B 路线是 G14 的**剩余**工作（§10.3），不是本变更的替代。

### 方案 C：规范声明适用域，BM 不覆盖时态——G14 候选路线 3

**否决。** 与 §2.2 的动机面直接冲突：被整合项目已把时态当首类类型并用于分析轨，
若声明「BM 不覆盖时态」，等于要求被整合项目的能力**回退**。且「域限制」不能解释
为什么同一次整合要把已经存在的 sc-mini 分析轨词汇（bucket 等）挂空。

### 方案 D：让 `date` 成为 `datetime` 的别名

**否决**（作为 D3 的反面）。若两者语义相同，则引入两个类型是**冗余**的，
与 D1「两者都要」自相矛盾——见 §11 的 D1→D3 派生论证。
sc-mini 也把二者**分设**为两个类型（`SC/internal/bir/field_types.go:41-42`，`Widget` 分别为 `date`/`datetime`）。

### 方案 E：维持现状（日期继续建模为 `string`）

**否决。** 见 §2.3 三条痛点；且 `string` 无法表达「这一列可参与时间分桶与窗口锚」这一业务事实。

---

## 5. Pattern vs Kernel

> `spec/08` §4.2 要求「若进 Kernel，论证无法作为 Pattern」；§6 要求 Kernel RFC 附带该论证。

**结论：本变更必须落 Kernel，无法作为 Pattern。理由三条：**

1. **`FieldType` 是 Kernel 闭集，只有 Kernel 变更能扩它。**
   类型的权威闭集是 `spec/02-kernel.md` §2.4 的类型表（`:73-89`），运行时权威是
   `allowedFieldTypes`（`internal/bir/validate.go:14-26`）。Pattern 是**在既有 BIR 语义之上**
   的展开/组合机制（`spec/03-patterns` 层），**不能引入一个新的类型名**并让
   `allowedFieldTypes[f.Type]`（`internal/bir/validate.go:183`）接受它。
2. **分析轨的门已经写在 Kernel 类型上，Pattern 无法填这个洞。**
   门测的是 BIR 字段类型本身（`temporalFieldTypes`，`internal/pattern/reporting.go:115`；
   `FieldView.IsTemporal()`，`internal/analytics/snapshot.go:79-81`）。
   一个 temporal Pattern 即便展开出时间子表，也不会让宿主字段的 `Type` 变成 `date`
   ⇒ 这些门继续不可达。
3. **G14 的候选路线 1（Kernel 字段级标记）与本方案同源，路线 2/3 是另一问题。**
   引入两种时态类型正是在 Kernel 层为「时态」提供一个**声明位**；
   路线 2（temporal Pattern）/路线 3（域限制）都不能提供这个声明位（见 §4 B/C）。

**对「模型外扩展占比」的影响评估（`spec/08` §6 第三项）：**

- Kernel 类型表是一个**枚举闭集**，不是**用户可扩的 extension slot**。
  新增 `date`/`datetime` **不引入**任何运行时扩展机制（`spec/appendix-b` G1「运行时自定义字段」仍为 `pending`，
  本 RFC 不触及），因此**不改变「模型外扩展」的通道**。
- 变化在于：过去必须**溢出到 `string`**（模型外的类型意图）来承载的业务日期，
  现在可以**落回模型内**。就**占比**而言，这**减少**了「本应是领域基元、却被建模成字符串」的溢出面。
- 同时，Kernel 概念数 **+2**，是 `spec/08` §6 引用的健康度信号（`theory/BM-SPEC.md` §5 信号 2）
  意义上的**增量**。本 RFC 的辩护是：日期是**领域基元**（被整合项目与 G14 语料均如此使用），
  属于**填充枚举基元**，而非给某个领域专有概念开口子。是否为可接受的增量，属 owner 判断。

---

## 6. Spec Impact（Informative — 已落地）

> **收口指针（D-47 Q1，2026-10-19）：** 本节提议文本已落地到 [02-kernel.md §2.4](../../spec/02-kernel.md)、[level-2-profile.md §1 / §8](../../spec/level-2-profile.md)（`L2-FTS-007`）与 [appendix-b](../../spec/appendix-b-open-decisions.md)。以下 §6.1–§6.7 的 before/after 为**历史档案（Informative）**，不得作为第二份 MUST；若与 `spec/` 正文不一致，以 `spec/` 为准。
>
> **D-15（记账时区，Normative）：** 本代平台记账时区 MUST 为 **UTC only**，见 [02-kernel.md §2.4.4](../../spec/02-kernel.md)。本地化显示归 target / Renderer，MUST NOT 回写存储或比较口径。

### 6.1 `spec/02-kernel.md:85`（类型表行）

**Before（现状，逐字）：**

```markdown
| `date` / `datetime` | — | **Unspecified**（0.4 候选） |
```

**After（提议，逐字）：**

```markdown
| `date` / `datetime` | — | **Specified**（0.5.0 + [RFC-0023](../docs/rfcs/RFC-0023-bir-temporal-types.md)）— `date` 为纯日期（无时刻），`datetime` 为日期 + 时刻；无 `currency`/`unit`/`scale` 参数；物理列类型由 target 声明（SQLite = `TEXT`） |
```

### 6.2 `spec/appendix-b-open-decisions.md` — 登记行 `:32`

**Before（现状，逐字）：**

```markdown
| **G14** | 时态数据模型 | single (WD, 域公理) | Kernel 标记 vs temporal Pattern vs 域限制 | 02-kernel / 01-scope | pending | P1 (域相关) |
```

**After（提议，逐字）：**

```markdown
| **G14** | 时态数据模型 | single (WD, 域公理) | **字段类型部分已收口**（`date`/`datetime` 升 Specified）；effective-dating / 双时态 / correction-rescind 仍开放 | 02-kernel / 01-scope | [RFC-0023](../docs/rfcs/RFC-0023-bir-temporal-types.md) `accepted`（部分） | P1 (域相关) |
```

> **注**：G14 本体**保持开放**（不改为 closed），因为 effective-dating / 双时态 / correction-rescind 均未裁决（§10.3）。
> 依 `spec/appendix-b` §8 的关闭清单，本行的 RFC 列与实际状态在 RFC `accepted` 时更新。

### 6.3 `spec/appendix-b-open-decisions.md` — §5 正文 `:149-163`

**Before（现状，逐字）：**

```markdown
## 5. G14 — 时态数据模型

**问题：** effective dating + 双时态 + correction/rescind 是否进入 BM？

**语料：** WD-02, WD-03, WD-04

**域声明：** HCM/财务域的入场券；CRM/ERP 主路径可声明不适用。

**候选路线：**

1. Kernel 字段级 `effective_dated` 标记；
2. temporal Pattern（生效段子表展开）；
3. 规范声明适用域，BM 不覆盖时态。

**不属于当前规范。**
```

**After（提议，逐字）：**

```markdown
## 5. G14 — 时态数据模型

**问题：** effective dating + 双时态 + correction/rescind 是否进入 BM？

**语料：** WD-02, WD-03, WD-04

**域声明：** HCM/财务域的入场券；CRM/ERP 主路径可声明不适用。

**候选路线：**

1. Kernel 字段级 `effective_dated` 标记；
2. temporal Pattern（生效段子表展开）；
3. 规范声明适用域，BM 不覆盖时态。

**部分裁决（[RFC-0023](../docs/rfcs/RFC-0023-bir-temporal-types.md) `accepted`）：** 字段**类型**层已收口——
`date` / `datetime` 由 Unspecified 升为 Specified（[02-kernel.md §2.4](02-kernel.md)），
域可声明时态字段，无需再靠 `created_at` 代偿。**但本条仍为开放**：effective dating（生效段）、
双时态、correction/rescind 三条路线**均未裁决**；RFC-0023 只解决「时态**类型**是否可得」，
不解决「时态**语义**如何建模」。故本条保持 `pending`。

**不属于当前规范**（effective dating / 双时态 / correction-rescind 部分）。
```

### 6.4 `spec/level-2-profile.md` §1（排除清单 `:17-24`）

**Before（现状，逐字）：**

```markdown
`lookup` is a reference-implementation extension and is not a Level 2 MUST.
org-scope, sharing, field-security, permission propagation, aggregate or
multi-hop CEL, injected functions, approval, free workflow,
`date`/`datetime`/`percent`/`journal`/`integer`（0.4 候选）,
Presentation Spec, Interaction Pattern, and authentication UI are out of scope.
`lookup` is a reference-implementation extension and is not a Level 2 MUST.
money/decimal/quantity/address were previously in scope and have been specified
since 0.3.0 — they are no longer listed here.
```

**After（提议，逐字）：**

```markdown
`lookup` is a reference-implementation extension and is not a Level 2 MUST.
org-scope, sharing, field-security, permission propagation, aggregate or
multi-hop CEL, injected functions, approval, free workflow,
`percent`/`journal`/`integer`（0.4 候选）,
Presentation Spec, Interaction Pattern, and authentication UI are out of scope.
`lookup` is a reference-implementation extension and is not a Level 2 MUST.
money/decimal/quantity/address were previously in scope and have been specified
since 0.3.0 — they are no longer listed here.
`date`/`datetime` were previously in scope and have been specified since 0.5.0
([RFC-0023](../docs/rfcs/RFC-0023-bir-temporal-types.md)) — they are no longer
listed here.
```

> 该 §1 的「0.4 候选」清单本身是 [RFC-0015](RFC-0015-field-type-system.md) §5（`:104`）安排的产物；
> 本 RFC 执行其中 **`date`/`datetime` 一项**，`percent` / `journal` / `integer` 保持不动。

### 6.5 实现批次必须触及、但本文**不给逐字文本**的位置

以下在 `spec/` 之外或在 `spec/` 内但措辞应留给实现批次（遵循 RFC-0015 §5 的先例）：

| 位置 | 需要的动作 | 为何本文不给逐字文本 |
|---|---|---|
| `schemas/business.ir.schema.yaml:240` | `type` 枚举加 `date`、`datetime` | 属 schema，随实现批次（`spec/08` §3.2：schema 不得领先正文） |
| `internal/bir/validate.go:14-26` | `allowedFieldTypes` 加两值 | 属 runtime |
| `internal/bir/field_types.go` | 版本门控（见 §6.6） | 属 runtime，且需配合新版本常量 |
| `spec/level-2-profile.md` §8 | 新增一条 L2 时态类型规则（RFC-0015 §5 曾在同处新增 L2-FTS-001）；**含 §6.7 的两条实测驱动要求**（存储格式闭集、半开区间比较） | 属 spec **正文**，随实现批次 |
| `spec/02-kernel.md` §2.1 grammar（`:68`） | **无需改**：`FieldType ::= ... | ...` 使用省略号，未逐类型枚举 | — |

### 6.6 ⚠️ 实现批次的**版本门控陷阱**（本文的实测发现）

**现状：非 composite 类型**（如 `date`/`datetime`）**会被既有版本门控漏过。**
证据：`internal/bir/field_types.go:258-274` 中，`validateFieldTypeParams` **先**判
`if !compositeFieldTypes[f.Type] { ...; return }`——date/datetime 会进这个**早退分支**
（只拒绝 `currency`/`unit`/`scale`），**根本不执行** `:275` 的版本检查；
而 `internal/bir/validate.go:187-191` 的旧门控**只在 `doc.Version == "0.1"` 时**生效，
且其消息写死「requires Business IR version 0.2」。

**后果：** 若实现批次只把 `date`/`datetime` 加进 `allowedFieldTypes` 而不加新门控，
则 `0.2`/`0.3`/`0.4` 文档也能声明 `type: date`——**新类型不会被版本门控拦住**。

**要求（实现批次）：** 新增一条门控——**声明 `date`/`datetime` 的文档版本 MUST ≥ `0.5`，否则报 `PROC-001`**，
与 RFC-0015 的 `TestFieldTypeSystemVersionGate` 同型（`PROC-001` 号位复用，不新增码）——**owner 已于 2026-10-13 确认此形态**。

### 6.7 存储格式与比较卫生（**实测驱动**的规范要求；已随 D4 获 owner 批准 2026-10-13）

「`date` 选 `TEXT`（SQLite）」的前提是一条**受条件约束**的性质：**「字典序 = 时间序」不是无条件成立的**。
[R27c](../planning/integrate-sc-mini/reports/R27c-temporal-runtime-evidence.md) E2/E1/E3 给出实测反例
（SQLite 3.50.4 / MySQL 8.0.46 / PHP 8.4.26）：

- **(a) 外来格式（带时区偏移/`T`/`Z` 的 ISO 串）会破序——条件性风险**：
  `'2026-01-05T09:00:00+08:00'`（= 01:00Z）按字典序排在 `'2026-01-05T02:00:00Z'`（= 02:00Z）**之后**，与时间序相反——
  逐字节比的是墙上钟面，不是瞬时。
  ⚠️ **证据边界**：R27c 证明的是「**若**这类串进入列则破序」，**并未测**「它们当前是否真能到达存储」
  （需读 wire/校验层，R27c 未越界，见其报告「仍未测」第 1 项）。
  ⇒ 这是**将要防止的注入风险**，**不是**已测量到的既有缺陷。
- **(b) 比较形状风险（`date` 形操作数对 `datetime` 形操作数）**：闭区间/相等比较会静默漏行——
  `d <= '2026-01-05'`、`d = '2026-01-05'`、`BETWEEN '2026-01-05' AND '2026-01-05'` 都会漏掉当日带时刻的行；
  半开区间 `d >= '2026-01-05' AND d < '2026-01-06'` 才正确。
  （下界 `>=` 安全——前缀更长的串恒大于纯日期；**危险在上界 `<=` 与相等 `=`**。）
  同一形态在三引擎一致：MySQL 把 date 字面量强转为**当日午夜**（故 DATETIME 列的 `<=`/`=` 上界漏同日）；
  PHP 把两者当纯字符串比较，结果相同。
  ⚠️ **证据边界**：R27c 实测的是**引擎层**行为；**编译器/Target 当前是否会产生这类比较形状**未被测量。

**因此实现批次 MUST 满足（拟并入 `level-2-profile.md` §8 的时态 L2 规则）：**

1. **存储格式闭集**：时态列只接受编译器 layout——`date` = `2006-01-02`、`datetime` = `2006-01-02 15:04:05`
   （常量见 `internal/analytics/window.go:122-123`）；**MUST 拒绝**其余拼写（含带 `T`/`Z`/时区偏移的 ISO 变体）。
   这是**防御性规范性选择**——目的是**防止未来载荷注入异形格式而破坏序**，**不是**对「当前已存在该注入」的修复。
   **承载该拒绝的消费者落点：各 target 的入参校验面**（owner 2026-10-13 二次裁决）。
   ⚠️ **原裁决「BIR 值域校验」已被实现批实测证伪**（`T-B`，`docs/planning/integrate-sc-mini/reports/R28-TB-implementation.md` §6）：
   它穷举了 BIR 中可能携带值的构造并**逐条给出消费点**，结论是**没有 substrate** ——
   BIR `Field` **无 `default` 字段**（`internal/bir/types.go:135-174`）· CEL 字面量**只有 `bool`/`int`/`string`**
   （`internal/expression/expression.go:22-26`）· 编译期**从不摄入行数据**（`internal/bir/load.go`）·
   `require.values` 是投影给客户端的**前置门**而**不写入列**（`internal/pass/contract.go:323-335`）。
   ⇒ 「时态**列**只接受编译器 layout」是关于**写进时态列的值**的规则，而 **BIR 中没有任何构造把值写进时态列** ⇒ 该层**无可校验对象**。
   ⚠️ 唯一近邻（reporting metric-filter 的 `values`）是**比较操作数**，属**要求 2** 的族；
   把要求 1 的逐字 layout 规则套上去会**与要求 2 自身的推荐形态矛盾**（要求 2 的例子正是用 `date` 形状的操作数去比 `datetime` 列）。
   ⇒ **因此承载层改判为「写入路径真正发生的地方」= 各 target 的入参校验面。**
   ⚠️ **该面尚未实现**（`templates/**` 的入参校验属后续批次）⇒ 本条当前 **MUST 视为未生效**，
   实现前**不得**声称已落实；**具体哪个 template / 哪个校验原语**留待该批次定位，
   **查不到消费者就不得臆造校验面**（§6 的形态纪律）。
2. **比较一律半开区间**：把「落在某一天内」表达为 `[d, d+1day)`；生成的目标代码 **MUST NOT** 以裸 `<=` 或 `=`
   去命中一个可能装有时刻的时态列。

> **证据强度的诚实交代**：R27c 实测的是「违反任一条时**引擎上**的后果」（破序 / 漏行），
> 属 ✅ 实测；而「编译器或 Target 当前是否会产生这类输入或比较形状」**未被测量**。
> 因此 §6.7 的两条 MUST 是**防御性规范约束（prevent）**，**不是**对既有缺陷的修复性规定——
> 读者 MUST NOT 把它读成「当前代码已存在该 bug」。
> 另：R27c 也**实测证伪**了「严格模式会把 DATETIME→DATE 截断升级为错误」的隐含前提——
> MySQL 严格模式对该情形只出 **Note 1292**（行仍插入），故规范文本 **MUST NOT** 写成「严格模式拒绝」，只能写「静默截断」。

---

## 7. Conformance Impact

**影响级别：** Level 2（字段类型系统）＋ analytics 扩展（时态锚的可达性）。

| 项 | 现状（证据） | 本 RFC 后 | 性质 |
|---|---|---|---|
| 现有 golden | `conformance/` ＋ `examples/` 中 **0 处** `type: date/datetime` 声明（§3.3） | **不变** | 加性，零回归 |
| `unsupported-field-type` 负例 | 断言 `float`（`.../expected/diagnostics.json:2`） | **不变** | 与 date/datetime 无关 |
| 正面语料 | 无 | **新增**：声明 `date`/`datetime` → 后端物理列 + 前端控件 + 分析轨可达 | 新工作 |
| 闭集覆盖注册 | `internal/conformance/closedset_v2_test.go` 仅注册 `v2.validation_constraint_kind`（`:190`）与 `v2.relation_strength`（`:228`），**无 field-type 注册** | **应新增** field-type 值的闭集覆盖注册 | 新工作（非改旧 golden） |
| 分析轨门 | `PAT-RPT-008`（`internal/pattern/reporting.go:372-379`）、`PAT-RPT-013`（`:479-490`）、`PRES-039`（`internal/analytics/validate.go:140-144`）、export `scope.range`（`internal/pattern/importexport.go:157-159`）**均不可达正例面** | 变为**可达** | 补正例 |

> `spec/08` §3.2 的闭集纪律要求「每个闭集取值都必须能到达产物并改变产物」
> ⇒ 新增的两个类型值**应**进入 conformance 闭集覆盖机制（实现批次）。
>
> **Errata（接受后补记，2026-10-13；仅更正落地批次，不改规范意图）。** `T-B` 实现批实测：上面「闭集覆盖注册」
> 一项**无法**在 BIR 批次内落地 —— 闭集探针要求目标为该类型声明 `action.cel_types`，而
> `templates/laravel.v2/target.v2.yaml:169-181` **无** `date`/`datetime` 条目（探针实报
> `target laravel declares no action.cel_types entry for "date"`）。⇒ 该项**已移交 `T-D1`**（`templates/**` 域），并已于 `91b77f5` 落地。
>
> **Errata 之二（接受后补记，2026-10-13；本节上表首行「不变 / 加性，零回归」经实测**证伪**）。**
> `T-B`（`9f2a6fe`）把 `date`/`datetime` 收进 `allowedFieldTypes` 之后，
> `conformance/extensions/service.x6/manifest.yaml:158` 的负例 `svc.019_param_type_outside_closed_set`
> **正是用 `datetime` 当「越界探针」** ⇒ 探针不再越界 ⇒ 补丁编译成功 ⇒ 负例**假绿** ⇒ `CONF-001`。
> **隔离 worktree 单变量归因**：`84cb832`（T-B 前）`--extension service.x6` = **T0 67 passed** →
> **`9f2a6fe`（T-B 本身）** = 红（`expected CAP-019, got no diagnostics`）→ lead 修正探针（`datetime` → `tensor`）后 = **67 passed**。
> ⇒ 本文的「零回归」结论**只在其采样口径内成立**：`analytics.x6` 单跑与裸跑**都不含** `service.x6`。
> **纪律（已入 `.workbuddy/memory/MEMORY.md` §37）**：给闭集加成员时，必须**全仓搜索该成员是否被当作「越界探针」使用**
> （Go 测试 **+ `conformance/**/manifest.yaml` + `examples/` + `schemas/` 负例**）；⛔ 只改「当前这个测试」不算。
> 该回归已由 **`7cce721`** 修复。

---

## 8. Migration

**`0.4 → 0.5` 是加性（超集）变更**（`spec/08` §2.1：MINOR = 向后兼容的功能增加）。

| 规则 | 内容 |
|---|---|
| 已有 BIR | `0.4` 及更早文档**不声明** `date`/`datetime` ⇒ 语义不变，**无需自动迁移 Pass** |
| 版本门控 | 文档版本 `< 0.5` 但声明 `date`/`datetime` ⇒ MUST 报 `PROC-001`（见 §6.6：需实现批次**新增**该门控） |
| 可选迁移 | 把现状建模为 `string` 的业务日期字段改为 `type: date`（`datetime`）是**可选的作者动作**，编译器不自动改字段 |
| 破坏性 | 无。`spec/08` §3.1：MINOR 不要求 MAJOR 递增 |

---

## 9. Test plan

> 本节只列**验收要点与判据**，不写代码。

| # | 验收点 | 判据 / 命令 | 备注 |
|---|---|---|---|
| T1 | BIR 正例：`0.5` 文档声明 `date` / `datetime` 通过 | `go test ./internal/bir/...` | — |
| T2 | BIR 负例：`0.4`（或更低）文档声明 `date` ⇒ `PROC-001` | 与 RFC-0015 `TestFieldTypeSystemVersionGate` 同型 | **依赖 §6.6 的新门控** |
| T3 | BIR 负例：`date` 携带 `currency`/`unit`/`scale` ⇒ `KERN-009` | 既有早退分支（`internal/bir/field_types.go:259-273`）已覆盖 | 需确认 `required` **不**被该分支拒绝 |
| T4 | schema ⊆ runtime 一致性 | `TestSchemaContractMatchesRuntimeEnforcer`（`schemas/business.ir.schema.yaml:240` 加值） | 与 schema 同批 |
| T5 | Lowering：date 列**不再落** `default → "string"` | `internal/pass/lower.go:333-352` 新增 arm | `go test ./internal/lower/... ./internal/pass/...` |
| T6 | endpoint 约束：date **不再落** `default → string max 255` | `internal/lower/endpoint.go:302-318` | — |
| T7 | migration 臂：date 有新 arm（否则落 `default → "string"`） | `internal/render/pipeline/crud_backend_vm.go:341-375`；守卫 `TestBackendSchemaColumnTypesHaveMigrationArm` | — |
| T8 | 3 个后端 target 各含 `date`/`datetime` 列类型臂 | `templates/{laravel.v2,laravel-cap.v2,gin.v2}/target.v2.yaml` 的 `storage.column_types` | 现状均无（§9.1） |
| T9 | 2 个前端 target 各含 4 表注册（`widgets`/`field_init`/`field_setup`/`field_mount`） | `templates/{vue.v2,vue-cap.v2}/overlays/registry.yaml`；新增 `fields/date/*` 四件套 | 现状无 date 键（`registry.yaml:34-80`） |
| T10 | bucket 5 粒度可达（day/week/month/quarter/year） | `internal/pattern/reporting.go:121` 的 `reportBuckets` 已含全部 5 值；lowering `internal/lower/reporting.go:247-255` 已就位 | D7 的依据 |
| T11 | MySQL / SQLite / PHP 物理行为与字典序 | **已由 [R27c](../planning/integrate-sc-mini/reports/R27c-temporal-runtime-evidence.md) E1/E2/E3 实测**；结论并入 D4 与 §6.7 | — |
| T11b | 存储格式闭集 + 半开区间比较（§6.7 两条要求） | 负例：带偏移 ISO 串入列 MUST 被拒；`d <= '<date>'` MUST NOT 出现在生成代码 | 与 §6.7 同批 |
| T12 | CEL 比较语义（date 走 `default → string`） | `internal/pass/expand.go` 的 `expressionType` default 分支 | **未实测**（见 §12 U2；R27c E3 已实测 PHP/引擎侧字符串比较为真，CEL 层仍待验） |

**T11 — 实测结论（[R27c](../planning/integrate-sc-mini/reports/R27c-temporal-runtime-evidence.md) E1/E2/E3；MySQL 8.0.46 / SQLite 3.50.4 / PHP 8.4.26）：**

- **SQLite**：`TEXT` 列的「字典序 = 时间序」**只在**「列内仅装编译器两种 layout + 用半开区间」时成立；
  带偏移 ISO 串或 date/datetime 混列 + 闭区间/相等比较会破序或漏行（E2）。
- **MySQL**：`DATE` 列收下带时刻串 ⇒ **静默截断为纯日期**（Note 1292，**行仍插入**，严格模式亦不报错——strict 只升级 Warning，不升级 Note）；
  `DATETIME` 无 2038 上限（直通 `9999-12-31`）；`TIMESTAMP` 上界实测 `2038-01-19 03:14:07`，+1 秒严格模式 `ERROR 1292`；
  date 字面量被强转为**当日午夜** ⇒ DATETIME 列上的 `<=`/`=` 上界漏同日（E1）。
- **PHP**：把 DATE/DATETIME 串当**纯字符串**逐字节比较，off-by-one-day 形态与上述一致；`json` 往返类型为 `string`（E3）。
- ⚠️ **规范措辞约束**：MySQL 严格模式**不会**把上述截断升级为错误 ⇒ **MUST NOT** 写成「严格模式拒绝」，只能写「静默截断」。

### 9.1 现有 3 后端 target 的日期臂缺失（实读）

| target | `storage.column_types` 现状 | 位置 |
|---|---|---|
| `laravel.v2` | 无 `date`/`datetime`（`timestamp: timestamp`） | `templates/laravel.v2/target.v2.yaml:56-66` |
| `laravel-cap.v2` | 无 `date`/`datetime`（`timestamp: timestamp`） | `templates/laravel-cap.v2/target.v2.yaml:63-73` |
| `gin.v2` | 无 `date`/`datetime`（`timestamp: TEXT`） | `templates/gin.v2/target.v2.yaml:73-85` |

---

## 10. Relationship to existing decisions

### 10.1 提升 RFC-0015 §9 的 v1 边界的**一半**

[RFC-0015](RFC-0015-field-type-system.md) §9「Assumptions (v1 边界)」（`:176-186`）逐行登记了 0.3 批的边界，
其中 `:183` 明确列出「不含 `date`/`datetime`/`percent`/`journal`」，并注明它们是 §2.4 的 Unspecified、列 0.4 候选。
**RFC-0023 提升的正是这一行的 `date`/`datetime` 两项**；`percent` / `journal` 仍保留在候选区。

### 10.2 执行 RFC-0015 §5 安排的 level-2-profile 排除清单动作（的时态部分）

RFC-0015 §5（`:104`）记录了对 `level-2-profile.md` §1 的动作：移除已规范类型、补入 `date`/`datetime`/`percent`/`journal`/`integer`（0.4 候选）。
该清单已落地（现为 `spec/level-2-profile.md:20`）。**RFC-0023 执行其中 `date`/`datetime` 的移除**（§6.4）。

### 10.3 与 G14 的关系：**部分关闭**，本体保持开放

| G14 的子问题 | RFC-0023 是否解决 | 依据 |
|---|---|---|
| 域能否声明一个**时态字段类型** | ✅ **解决**（升 Specified） | §6.1 / §6.4 |
| effective dating（生效段语义） | ❌ 未解决 | G14 候选路线 2（`appendix-b:160`） |
| 双时态（bitemporal） | ❌ 未解决 | G14 问题域（`appendix-b:151`） |
| correction / rescind | ❌ 未解决 | 同上 |

⇒ **G14 仅在「字段类型」层部分收口，本体仍 `pending`**（§6.2 / §6.3）。

### 10.4 与 RFC-0018（bucket 闭集）的关系

`bucket` 的粒度闭集（`day|week|month|quarter|year`）已由 [RFC-0018](RFC-0018-reporting-metrics-breakdown.md) 定为 **accepted**，
运行时侧 `reportBuckets` 已含全部 5 值（`internal/pattern/reporting.go:121`）。
**RFC-0023 不重定义该闭集**，只**解除其可达性**（D7）：此前 `PAT-RPT-013`（`internal/pattern/reporting.go:479-490`）
要求 bucket 落在 temporal 字段上，而 temporal 字段声明不出 ⇒ 分支未行使。

### 10.5 与 ADR-0001 / 00-decisions 的关系

`ADR-0001` 记录了 owner 关于「引入已 accepted 规范未定义的语义须先立 RFC」的裁决
（R27 §2.2 引用了 `ADR-0001:1315-1316` 与 `:1135`）。**RFC-0023 即是该流程要求的落点**。

### 10.6 与 `per` / `compare` 的**事实更正**（纠正一处常见误归因）

**`per` 与 `compare` 不是 temporal 门控，解禁 temporal 不会自动解除它们。**

- **`per`**：是 **reference 字段**上的子查询缺口（`validate.go:490-491` 要求 `per` 是 reference），
  refuse 位于 `internal/analytics/sqlgen.go:322-328`。
- **`compare`**：缺的是**窗口二绑定**，锚可以是 `created_at`，与 date **弱相关**；
  refuse 位于 `internal/analytics/sqlgen.go:329-333`。
- 二者与 **`link_days`**（`internal/analytics/sqlgen.go:334-340`，缺 `date_diff` 词汇）一样，
  属**独立的 S7a-2 缺口**，**不是**「因 temporal 不可达」。

（该更正由 [R27-temporal-scope.md](../planning/integrate-sc-mini/reports/R27-temporal-scope.md) §8 U2 首先登记；
本文承接并写成规范后果。）

---

## 11. Decision points（D1–D9）

> ✅ = owner 已裁决，本文照录为规范后果；🟡 = 起草时为建议，**现已全部获 owner 批准（2026-10-13）**。

| # | 决策点 | 裁决 / 提案 | 标记 | 锚点（本 worktree 实读） |
|---|---|---|---|---|
| **D1** | 要 `date` 还是同时要 `datetime`？ | **两者都要** | ✅ DECIDED | sc-mini 两者首类：`SC/internal/bir/field_types.go:41-42` |
| **D2** | 时区语义 | **沿用既有裁决**：IR 只记算术，时区归 serving target 的契约 | ✅ DECIDED | `internal/lower/reporting.go:108-110`（S3b/T2 UTC 裁决原文） |
| **D3** | `date` 的物理列语义（与 datetime 的关键区分） | **`date` = 纯日期（无时刻分量）**（由 D1 派生，见下） | ✅ DECIDED（派生） | `SC/internal/bir/field_types.go:41-42`（两类型分设，`Widget` = `date`/`datetime`） |
| **D4** | 各 dialect 物理类型 | **SQLite = `TEXT`**（有先例＋[R27c](../planning/integrate-sc-mini/reports/R27c-temporal-runtime-evidence.md) 实测，适用条件见 §6.7）；**MySQL：`date`→`DATE`、`datetime`→`DATETIME`**（行为已实测：DATE 列静默截断时刻、DATETIME 无 2038 上限、date 字面量=当日午夜致 `<=`/`=` 上界漏同日） | ✅ DECIDED | SQLite 先例：`templates/gin.v2/target.v2.yaml:63-65`、`:81`；sc-mini `SC/templates/sql/target.yaml:37-38`；layout `internal/analytics/window.go:122-123`；实测 [R27c](../planning/integrate-sc-mini/reports/R27c-temporal-runtime-evidence.md) E1/E2 |
| **D5** | 是否允许 `required` 与默认值 | **`required` 允许（同 string）；date 无意义零值 ⇒ 默认 = NULL，MUST NOT 自动填充** | ✅ DECIDED | `required` 是类型无关的字段标志：`internal/pass/lower.go:332`（`Nullable: !f.Required`） |
| **D6** | 与托管 `created_at`/`updated_at` 的关系 | **并存（选项 a）**：新类型与系统时间戳互不改变；系统时间戳继续作隐式锚 | ✅ DECIDED | `internal/lower/reporting.go:22`（`systemDateColumns`）；`internal/pattern/reporting.go:125`（`systemDateFields`）。反例（选项 b 高危）：现 `created_at` 是 tir 类型 `timestamp`，`internal/pass/lower.go:356-357` |
| **D7** | `bucket` 粒度是否同批解禁 | **同批解禁 day/week/month/quarter/year**（边际成本≈0） | ✅ DECIDED | lowering 已就位 `internal/lower/reporting.go:247-255`；闭集 `internal/pattern/reporting.go:121`；SQL 词汇 `templates/gin.v2/target.v2.yaml:141-156`（sqlite+mysql 双臂） |
| **D8** | 版本号落点 | **`0.5`** | ✅ DECIDED | `0.4` 已被 RFC-0017 占用：`internal/bir/validate.go:41-46`；`spec/08` §2.1（MINOR = 向后兼容的功能增加） |
| **D9** | 是否同批移植 `date_diff_days`（duration）/ `link_days` | **全部推迟到后续独立批次**；`per`/`compare` **不属于** temporal 工作 | ✅ DECIDED | `internal/analytics/sqlgen.go:322-340`（per/compare/link 三处 refuse）；`per` 要求 reference：`internal/analytics/validate.go:490-491` |

> **D-15 收口（2026-10-19，Informative）：** D2 的「时区归 serving target 契约」在本代收窄为「平台记账只服务 UTC」；规范落点为 [02-kernel.md §2.4.4](../../spec/02-kernel.md)。多法人本地时区仍无声明位。

### 11.1 D1 → D3 的派生论证（**必须显式写出**）

**因为 D1 决定同时引入 `date` 与 `datetime`，D3 只能取「`date` = 纯日期（无时刻分量）」。**
否则：若 `date` 只是 `datetime` 的别名，则两种类型的语义完全相同，
引入两个类型是**冗余**的——D1 的「两者都要」将**自相矛盾**。
因此 D3 不是独立选择，而是 D1 的**逻辑后果**。
sc-mini 的佐证：二者分设且 `Widget` 不同（`SC/internal/bir/field_types.go:41-42`）。
**代价（须登记）**：`date` 与 `datetime` 需要**两套**前端控件与**两套** SQL 映射，
不能靠别名省掉一半工作量——这是 D1 选择完整性的**已知代价**。

### 11.2 D5 的后果说明

- `required` **允许**：`required` 是 `Field` 的类型无关标志，`internal/pass/lower.go:332` 已按 `!f.Required` 决定列可空性，与类型无关。
- **默认/零值**：时态字段**没有有意义的零值**。**建议**：`required: false` ⇒ 列可空，缺省 = NULL；
  **MUST NOT** 自动填充一个占位日期（伪造的 `1970-01-01` 是**假事实**，与 money 卫星常量列的性质不同——
  卫星列的 `ConstValue` 是**真事实**，如「本行金额的币种」）。

### 11.3 D6 的代价说明（须登记）

选项 (b)（把系统时间戳重新声明为 `datetime` 字段）会**改变既有语义与 golden**：
现 `created_at`/`updated_at` 被 lower 为 tir 类型 `timestamp`（`internal/pass/lower.go:356-357`），
且它们是**隐式锚**（`systemDateColumns`/`systemDateFields`）。
本题**建议 (a) 并存**：新类型不触碰系统时间戳，系统时间戳继续作 `dateField` 的缺省锚
（`internal/lower/reporting.go:208-213` 在 `dateField == ""` 时回落 `created_at`）。

---

## 12. Open items

| # | 项 | 状态 |
|---|---|---|
| **U1** | MySQL / SQLite / PHP 物理类型与字典序行为 | ✅ **已实测**（[R27c](../planning/integrate-sc-mini/reports/R27c-temporal-runtime-evidence.md) E1/E2/E3）；结论已并入 D4 与 §6.7。**遗留**：带偏移 ISO 串是否会真进入列（R27c 未测）—— 该问题现归 **U6** 的承载面 |
| **U2** | CEL 侧 date 比较语义（走 `expressionType` 的 `default → TypeString`，即字符串字典序） | **未做端到端验证**（§9 T12）。与 RFC-0022 §5.5 Q2 同域 |
| **U3** | D2 / D4 / D5 / D6 / D8 五处 | ✅ **已获 owner 批准**（2026-10-13，见 §11） |
| **U4** | `duration`（`date_diff_days`）/ `link_days` 的后续批次范围 | **已决定推迟**（D9）；具体排期不在本文 |
| **U5** | `date` 的 `required` 与「无意义零值」在**各 target 运行时**的具体表达 | 设计层已由 D5 定；实现细节归实现批次 |
| **U6** | §6.7 要求 1（存储格式闭集）的**实现位置** | 承载层已由 owner 二次裁决为**各 target 的入参校验面**（原「BIR 值域校验」经 `T-B` 实测无 substrate）。⚠️ **该面尚未实现** ⇒ 本条 **MUST 视为未生效**；具名位置留待该批次定位，**未定位前不得臆造校验面**。相关：U1 的「带偏移 ISO 串是否会真进入列」正是由该面回答的问题 |

---

## 13. References

| 链接 | 说明 |
|---|---|
| [spec/02-kernel.md §2.4](../../spec/02-kernel.md)（`:73-89`） | 字段类型表；`:85` 为 `date`/`datetime` 行 |
| [spec/appendix-b-open-decisions.md](../../spec/appendix-b-open-decisions.md)（`:32`、`:149-163`、§8） | G14 登记行、§5 正文、关闭清单 |
| [spec/level-2-profile.md §1](../../spec/level-2-profile.md)（`:18-24`）/ §8（`:109-153`） | 排除清单；字段类型系统 L2 规则 |
| [spec/08-versioning-and-evolution.md](../../spec/08-versioning-and-evolution.md) §2.1/§3.2/§4.1/§4.2/§6 | 版本语义、schema 纪律、RFC 触发条件与文档要求、Kernel RFC 附加项 |
| [RFC-0015](RFC-0015-field-type-system.md) §5（`:104`）/ §9（`:176-186`） | level-2-profile 排除清单动作；v1 边界 |
| [RFC-0018](RFC-0018-reporting-metrics-breakdown.md) | bucket 粒度闭集（accepted） |
| [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) | 整合底座决策（含「须先立 RFC」的裁决） |
| [R27-temporal-scope.md](../planning/integrate-sc-mini/reports/R27-temporal-scope.md) | 本 RFC 的静态证据来源报告（Q1–Q5、D1–D9、U1–U6） |
| [R27c-temporal-runtime-evidence.md](../planning/integrate-sc-mini/reports/R27c-temporal-runtime-evidence.md) | 运行时/引擎**实测**（SQLite 字典序、MySQL DATE/DATETIME/TIMESTAMP、PHP 字符串比较）；D4 与 §6.7 的实测依据 |
| `internal/analytics/window.go:122-123` | 编译器时态 layout（`2006-01-02` / `2006-01-02 15:04:05`），§6.7 存储格式闭集的锚 |
| `SC/internal/bir/field_types.go:41-42` | sc-mini 首类时态类型（只读参照） |
| `SC/templates/sql/target.yaml:37-38` | sc-mini SQLite 映射（`date: TEXT`） |
