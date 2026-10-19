# 00 — Conventions

> **Status:** Normative  
> **Version:** 0.3.0-rc.1

本文档定义 BM Spec 全文的写作约定、规范语言、术语引用规则与标识符格式。除非某章显式声明例外，本文档的所有 MUST 语句对规范正文具有约束力。

---

## 1. 规范语言

本文档采用 [RFC 2119](https://www.rfc-editor.org/rfc/rfc2119) 关键词：

| 关键词 | 含义 |
|--------|------|
| **MUST** / **MUST NOT** | 绝对要求或禁止；不符合即视为规范违背 |
| **SHOULD** / **SHOULD NOT** | 强烈建议；偏离须有书面理由（RFC 或实现说明） |
| **MAY** | 可选 |

在中文表述中，对应使用 **必须**、**禁止**、**应当**、**不应**、**可以**。

---

## 2. 文档类型标记

规范正文中每段内容 MUST 归属以下四类之一（通过小节标题或段首标记区分）：

| 标记 | 含义 | 约束力 |
|------|------|--------|
| **Normative requirement** | 规范要求 | 有 |
| **Informative note** | 解释、背景、动机 | 无 |
| **Example** | 说明性示例 | 无（除非标注为 conformance test） |
| **Unspecified** | 本版本未定义 | 实现 MUST NOT 声称符合该能力 |

**禁止**使用 `TBD`、`TODO`、`待补充` 等模糊占位符表示未定义能力。未定义能力 MUST 显式写为：

> **Unspecified in this version.** See [appendix-b-open-decisions.md](appendix-b-open-decisions.md).

---

## 3. 术语与词汇表

### 3.1 权威来源

学派 canonical 术语以 [theory/README.md §4](../theory/README.md) 为准。BM Spec 引入新术语时 MUST：

1. 在首次出现处给出定义；
2. 若与学派词汇表冲突，以 **BM Spec 正文为准** 并提交 RFC 更新词汇表；
3. 不得与 BCT、POEA 已有定义 silently 矛盾。

### 3.2 核心术语（本规范视角）

| 术语 | 定义 |
|------|------|
| **Business Model** | 对一个企业业务域的完整形式化描述；软件的「源代码」 |
| **Business DSL** | 供人书写 Business Model 的具体语法（文本或其他可 diff 格式） |
| **Business IR (BIR)** | Business Model 的规范化、技术无关的机器表示 |
| **Kernel** | BIR 的极小元模型层：Entity / Field / Relation / Constraint |
| **Pattern** | 可参数化、可展开、带不变量的业务模式（POEA 六元组） |
| **Expression** | 受限、非图灵完备的谓词/计算语言 |
| **Declared Function** | 契约在模型内、实现在模型外的纯计算/校验能力 |
| **Declared Service** | 契约在模型内、实现在模型外的副作用/集成能力 |
| **Capability Registry** | 统一登记 Function 与 Service 契约及发现接口 |
| **Projection** | BIR 语义到某层产物（DB 约束、API 校验、UI 表单等）的映射 |
| **Projection Degradation** | 含外部能力时，投影显式收缩为部分层执行的编译期诊断 |
| **Conformance Level** | 实现声明符合规范的能力子集（见 [07-conformance.md](07-conformance.md)） |
| **`via`** | 跨语境关系/维度/过滤词；**唯一定义方**为本表（D-47 / D-19）。同一词在不同语境（Field 名、Entity 名、export `scope`、报表维度、ViaChain 分析链等）MUST 在此登记或引用已登记义项；draft RFC MUST NOT 自立 `via` 词表。关系链分析形状见 [RFC-0022](../docs/rfcs/RFC-0022-remaining-bir-concepts.md) ViaChain；fan-out 硬禁不变 |

### 3.3 简写与可读性

规范正文、Pattern Spec、theory 与 examples 导读 **MUST** 避免过度简写。简写展开表见 informative 文件 [docs/abbreviations.md](../docs/abbreviations.md)（本表只解缩写，概念定义仍以 §3.1–3.2 与 [theory/README.md §4](../theory/README.md) 为准）。

1. **标题与首次出现**：应当优先使用全称；若使用简写，MUST 写作 `全称（简写）`（例如 `Quote-to-Cash（Q2C）`），并 SHOULD 链到 [docs/abbreviations.md](../docs/abbreviations.md) 对应条目。
2. **禁止**在同一段落堆叠多个未解释简写（例如连续写出未展开的 `Q2C BIR CapIR FLS`）。
3. **正文默认**：能写全称则写全称；同一节内已展开过的简写可以复用。
4. **标识符例外**：代码、YAML 键、Pattern 名、文件/目录路径（如 `field-security`、`quote-to-cash`）MUST 保持原样，不得在标识符中硬展开。
5. **登记义务**：在正文引入新简写前，MUST 先在 [docs/abbreviations.md](../docs/abbreviations.md) 登记。

### 3.4 禁止词汇（Target 污染）

规范正文（含示例中的 normative 部分）**MUST NOT** 出现任何 Target 框架、ORM、UI 库或数据库方言专名，包括但不限于：Laravel、Eloquent、Vue、React、Spring、PostgreSQL、`apiResource`、`fillable` 等。

判据与 [theory/BCT.md §2.4](../theory/BCT.md) 一致：删除所有 Renderer 与 Target IR 定义后，BM Spec 不需要任何修改。

---

## 4. 标识符约定

| 对象 | 规则 | 示例 |
|------|------|------|
| 实体名 | PascalCase，全局唯一 | `Customer`, `SalesOrder` |
| 字段名 | snake_case，实体内唯一 | `phone`, `order_date` |
| 关系名 | snake_case | `lines`, `customer` |
| Pattern 名 | kebab-case，全局唯一 | `master-detail`, `audit-log` |
| Capability 名 | snake_case，全局唯一 | `credit_score`, `send_contract_sms` |
| 诊断码 | 大写 + 下划线，前缀表章节 | `KERN-001`, `PAT-003`, `EXPR-012` |
| 角色码 | 限定名 `[group.]model.name`，`.` 分隔；各段 snake_case；全局唯一 | `customer.owner`，`sales.order.admin` |

标识符字符集：字母、数字、下划线；**MUST NOT** 以数字开头。角色码额外允许 `.` 作为段分隔符。

**角色标签**：每个角色 MUST 附带人类可读标签（自然语言，支持 i18n），用于 UI 展示与国际化。标签与角色码一一绑定，随角色声明一同登记。

---

## 5. 章节统一结构

02–05 各层正文 MUST 采用以下小节顺序（允许某节标为 Unspecified，但节标题 MUST 保留）：

1. **Purpose** — 该层在 BM 架构中的职责
2. **Abstract Syntax** — 抽象语法（BNF、表格或 YAML 形状，不含 Target 词汇）
3. **Static Semantics** — 良构条件、类型规则、命名约束
4. **Dynamic / Expansion Semantics** — 求值、展开或变换语义（若适用）
5. **Diagnostics** — 诊断码、严重级别、消息模板
6. **Examples** — 说明性示例（Informative）
7. **Conformance** — 该层在各 Conformance Level 下的 MUST/MAY 子集
8. **Traceability** — 指向语料、RFC、schema、golden test 的链接槽位

---

## 6. 诊断格式

所有编译期诊断 MUST 包含：

| 字段 | 必填 | 说明 |
|------|------|------|
| `code` | 是 | 唯一诊断码，如 `KERN-001` |
| `severity` | 是 | `error` \| `warning` \| `info` |
| `message` | 是 | 人类可读描述 |
| `location` | 应当 | 源文件路径 + 行/列，或 IR 路径（如 `entities[2].fields[0]`） |
| `related` | 可以 | 关联的其他诊断或 RFC |

**Severity 语义：**

- `error` — 编译 MUST 中止或拒绝输出；
- `warning` — 编译 MAY 继续，但产物 MAY 不完整；
- `info` — 投影降级、弃用提示等。

---

## 7. 语料引用格式

引用语料清点条目时 MUST 使用系统前缀编号，如 `SF-10`、`WD-02`。格式：

```
Evidence: SF-10, WD-11 (convergent, ≥2 systems)
```

证据强度标注（informative）：

| 标注 | 含义 |
|------|------|
| `universal` | 九系统样本全体出现 |
| `convergent` | ≥2 独立系统 |
| `strong` | ≥4 系统（定论级） |
| `single` | 仅 1 系统（孤证，不得单独支撑 Kernel 扩展） |
| `observation` | 领域观察 / 行业库候选（样本外或未达 convergent；不得单独支撑 Kernel 扩展） |

语料是**不完整参考**，不得作为「规范已完备」的论据。见 [corpus/inventory.md](../corpus/inventory.md) 与 [appendix-a-traceability.md](appendix-a-traceability.md)。

---

## 8. RFC 引用格式

待裁决或已裁决事项引用 RFC 时使用：

```
Decision: [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) (accepted) — see appendix-b-open-decisions.md §X1
```

RFC 编号、状态与落点统一登记在 [appendix-b-open-decisions.md](appendix-b-open-decisions.md) 与 [08-versioning-and-evolution.md](08-versioning-and-evolution.md)。存放目录：[docs/rfcs/](../docs/rfcs/README.md)。
