# RFC-0006: Multi-Company / Multi-Tenant (数据切分轴 Pattern)

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-07-27 |
| **Closes** | —（corpus `inventory.md` §2 已列为定论级候选；X7 已治理配置分层） |
| **Spec impact** | [03-patterns.md](../../spec/03-patterns.md) §3.3（inventory 表升级 multi-company）；[02-kernel.md](../../spec/02-kernel.md)（MUST NOT 进 Kernel）；[appendix-b](../../spec/appendix-b-open-decisions.md) X7 双姿态 |
| **Conformance** | Level 3（候选数据族；与 org-scope 访问轴正交） |
| **Reference case** | [corpus/inventory.md §2](../../corpus/inventory.md)；EP-13 Company×Site；SN-22 domain separation |

---

## 1. Summary

将语料中已收敛为定论级的 `multi-company（多组织/租户）` 由 **Pattern 候选** 升级为 **正式注册的 Pattern**，归入数据/结构族。它是**数据切分轴（data-partition axis）**：声明业务实体的数据按哪些组织/租户维度归属，并暴露「定义共享 / 数据跨界」两个正交开关。

它与既有的**访问轴** Pattern（`org-scope` / `sharing` / `rbac`）**正交**：

- `multi-company` 回答「这条数据属于哪个租户/组织切片」（数据侧约束）；
- `org-scope` 回答「当前用户管辖的组织集能否触及这条数据」（访问侧 grant）；
- `rbac` 决定谁持有 `managed_orgs` 等主体能力；
- `sharing` 处理单条记录的例外授权。

访问侧三者按 [RFC-0001](RFC-0001-permission-composition-algebra.md) 单调 OR 叠加；`multi-company` 约束数据侧，二者经 X7 双姿态（product / embedded）决定「BIR 包络 vs 租户配置面」。

本 RFC **不**把多租户塞进 Kernel——它已是 Pattern 候选且 X7 已治理其配置分层，进 Kernel 违反 [02-kernel.md §1](../../spec/02-kernel.md) 准入门槛（无法证明其不能作 Pattern 表达）。

---

## 2. Motivation

语料给出跨域强收敛的「多组织/租户」形态，但当前仅停留在 `corpus/inventory.md` 候选表，未进入 registry 与 spec：

1. 若不显式建模，各 Target 对「数据归属维度」「共享定义 vs 跨界数据」的口径必然漂移（违反 POEA「冲突即错误」）；
2. `org-scope`（访问轴，已 proposal-draft）与 `multi-company`（数据轴）长期混谈——需明确二者正交，否则权限谓词会把「数据在哪一租户」与「谁能看」耦合；
3. EP-13 贡献的「定义共享 / 数据跨界」双开关是真实形态，当前无承载位置；
4. X7 已立「BIR 包络 vs 租户配置面」双姿态原则，但缺少 Pattern 级钩子把 partition 维度显式写进 BIR。

语料证据：OD-34、DL-34、SN-22（domain separation）、EP-13（Company×Site 两级，双开关）。

---

## 3. Corpus Evidence

| 样本 | 语料 | 维度 | 简述 |
|------|------|------|------|
| **多公司两级** | **EP-13** | **strong** | Company × Site 两级；提供「定义共享 / 数据跨界」双开关——本 RFC 双开关来源 |
| **Domain separation** | **SN-22** | strong | ServiceNow 租户/域隔离是平台公理级形态 |
| **多公司** | OD-34 | convergent | Odoo 多公司；公司间数据隔离 + 共享设置 |
| **多公司** | DL-34 | convergent | Dolibarr 多公司/多实体 |

证据强度：**定论级（≥4 系统收敛）**；选型上 EP-13 给出最完整的双开关与两级维度叙事。

**不得声称语料完备。** 本 RFC 以 ERP/CRM 多公司、ITSM domain separation 为第一适用域；纯 SaaS 单库多 schema、跨云租户等另议。

---

## 4. Design

### A. 数据切分轴 Pattern（采纳）

```
MultiCompanyDef ::= {
  name: multi-company,
  dimensions: FieldName+,          # 如 [company, site]；≥1；各字段 MUST required（禁空）
  shared_definitions: Boolean,     # 跨租户共享定义/字典开关（EP-13）；粒度 = 实体级（2026-08-25 增补）
  cross_partition: Enum,           # none | read_all | declared_pairs（EP-13；原 data_crossing 布尔收窄，2026-08-25 增补）
  ...
}
```

> **2026-08-25 增补（数据族审查分报告 06 · schema-prep D16）：** `data_crossing: Boolean` 收窄为 `cross_partition` 封闭枚举——布尔无法确定 Expand 谓词形状（放宽到全集？白名单对？只读？），破坏确定性；本版仅 `none` 规范化。同时钉死：多维匹配全维 AND、维度字段 required 禁空、`check_company` 同构不变量；共享粒度本版实体级（记录级混合 Unspecified）。详见 [schema-prep-open-questions.md §3.13 D16](../patterns/schema-prep-open-questions.md)。

- **Kernel**：不引入任何新概念；维度字段是既有 `reference`（常指向带 `tree` 的组织实体）。
- **Pattern `multi-company`** Expand：标记宿主的租户维度字段，注入数据分区元数据；按 `shared_definitions` 标记跨租户共享的目录/定义实体，按 `cross_partition` 枚举投影跨界形态（本版仅 `none`）。
- **访问轴正交**：`multi-company` 不产出记录级 grant；访问由 `org-scope`/`sharing`/`rbac` 按 RFC-0001 单调 OR 决定。

| 优点 | 缺点 |
|------|------|
| 与 EP-13 / SN-22 同构；数据轴与访问轴清晰解耦 | 需扩展 BIR / CapIR schema（partition 元数据） |
| 双开关精确覆盖「共享定义 vs 跨界数据」 | `cross_partition` 的跨租户可见性与 `org-scope` 谓词需显式交互规则 |
| 复用 X7 双姿态，不污染 BIR 包络 | embedded 姿态下 partition 可被租户 overlay，需约束边界 |

### B. 进 Kernel（否决）

把 partition 维度做成 Kernel 一等构造（如 Entity 自带 `tenant` 槽）。

| 优点 | 缺点 |
|------|------|
| 所有实体自动带租户 | 违反 02-kernel §1 准入门槛：租户维度是「参数化业务模式」而非「无法论证为 Pattern 参数的元模型概念」 |
| — | 与 X7「BIR 包络 vs 租户配置面」双姿态冲突——product 姿态下不应每实体强塞 tenant 槽 |
| — | 单维假设（强制 tenant 槽）与 EP-13 两级、SN-22 域隔离的多样形态不兼容 |

**否决 B。**

### C. 仅访问轴（org-scope 吞掉多租户）（否决）

把「数据在哪个租户」当作 org-scope 的又一 `via` 维度。

| 优点 | 缺点 |
|------|------|
| 不新增 Pattern | 混淆数据归属与访问授权；org-scope 是单调 OR grant，无法表达「数据物理归属 + 共享定义」 |
| — | 失去 `shared_definitions`/`cross_partition` 双开关的独立语义 |

**否决 C。**

---

## 5. Pattern vs Kernel

`multi-company` 是 **数据切分 Pattern**，不是 Kernel 概念：

| 问题 | 为何是 Pattern 而非 Kernel |
|------|---------------------------|
| 「数据按哪些维度归属租户？」 | 是参数化的业务模式（维度集、双开关均可参数化），可由既有 Pattern 组合表达性不足、需独立不变量 |
| 共享定义 / 数据跨界 | 是 Pattern 级的双开关策略，非元模型公共谓词 |
| 访问授权 | 仍归 `org-scope`/`sharing`/`rbac`——`multi-company` **不**内建权限 |

**为什么不能只是 Kernel：** 若 partition 仅作为隐式约定（每实体约定一个 company 字段），则共享定义、跨界数据、embedded 姿态 overlay 均无统一 IR 形状；Target 只能启发式猜测，违反「不定死则口径漂移」。

**X7 关联：** 本 Pattern 显式消费 X7 双姿态——`product` 姿态下 partition 维度锁进 BIR；`embedded` 姿态下允许租户管理员 overlay 维度/共享策略（不得把「每租户 fork BIR」当作合规路径）。

---

## 6. Normative Text（proposal）

> 以下文本待 `accepted` 后写入 [spec/03-patterns.md](../../spec/03-patterns.md) §3.3 及 registry。当前为提案。

### 6.0 POEA 六元组（提案）

| 要素 | `multi-company` 提案定义 |
|------|------------------------|
| Name | `multi-company` |
| Intent | 声明宿主数据按组织/租户维度切分（全维 AND、值禁空），并暴露定义共享与跨界形态枚举 |
| Params | `dimensions: FieldName+`（默认 `[company]`，各字段 required）；`shared_definitions: Boolean`（默认 `false`，实体级）；`cross_partition: Enum`（默认 `none`） |
| Requires | 宿主 Entity；`dimensions[]` 每个字段可解析为 required `reference`（常指向带 `tree` 的组织实体） |
| Expansion | 标记租户维度字段；注入数据分区元数据；按开关标记共享目录/跨界形态（本版仅 none 规范化） |
| Invariants | 维度字段存在且为 required reference；全维 AND；check_company 一致性；不产出记录级 grant；与访问轴按 RFC-0001 正交 |

### 6.1 Params 决议

| 参数 | 类型 | 必填 | 默认 | 语义 |
|------|------|------|------|------|
| `dimensions` | `FieldName+` | 是（≥1） | `[company]` | 数据归属维度字段；如 `[company]` 或 `[company, site]`（EP-13）；各字段 MUST required（禁空），匹配全维 AND |
| `shared_definitions` | Boolean | 否 | `false` | 宿主的定义/字典数据是否跨租户共享（EP-13「定义共享」开关）；粒度实体级，记录级混合 Unspecified |
| `cross_partition` | `none`\|`read_all`\|`declared_pairs` | 否 | `none` | 运营数据跨租户可见形态（EP-13「数据跨界」收窄为枚举）；本版仅 `none` 规范化 |

`dimensions` 任一字段不存在或非 `reference` → `PAT-003`；维度字段非 `required`（可空）→ `PAT-002`。维度字段不可同时被 `master-detail` 强属主占用（避免分区键随父漂移）→ `PAT-CONFLICT-001`；reference→分区宿主字段分区形状冲突（check_company）→ `PAT-CONFLICT-001`。

### 6.2 与访问轴协调（RFC-0001）

```
# 数据侧（本 Pattern）：数据属于租户 T
partition(T) ⇔ ∧_d (record.dimension[d] = T.d)

# 访问侧（org-scope/sharing/rbac，RFC-0001 单调 OR）：
allowed(op, r, u) ⇔ ∨ { ownership?, org-scope?, sharing?, rbac-grant?, … }
# 最终可见 ⇔ partition(record) 可落在 u 的可见租户集 ∪ shared_definitions ∪ cross_partition 放宽集
```

- `multi-company` 约束**数据归属**；`org-scope` 等约束**访问授权**；二者经组合代数正交叠加，不得互相伪装。
- `shared_definitions=true` 的目录实体对所有租户可见（如国家/币种表），但仍由 `org-scope` 决定谁能在业务单据上引用。
- `cross_partition ≠ none` 按枚举形态放宽分区谓词，使运营数据可跨租户可见——须与 `org-scope` 显式交互规则并存，不构成访问 grant（`read_all`/`declared_pairs` 语义 Unspecified）。

### 6.3 登记权与本代 defer（D-47 / D-18）

**登记权（采纳 A 的登记半边）：** `multi-company` 是**分区维度（partition dimension）的唯一登记方**。
其他 Pattern（包括 `org-scope` 的 `via`）MUST 引用本 Pattern 已登记的 `dimensions`，
MUST NOT 另立维度形状或第二套 `via` 词表；`via` 的词义登记处为
[spec/00-conventions.md §3.2](../../spec/00-conventions.md)。

**本代不做（采纳 B 的能力半边）：** 下列八项能力在本代**不进入**符合性范围，
登记为 defer（`Unspecified` / 非当前 Level Profile 要求）。其中**集团上卷（roll-up）与
合并报表（consolidation）本代明文不做**，归 Level 3 候选 / S7a：

| # | 能力 | 本代状态 |
|---|------|---------|
| 1 | `company_dependent_fields` | defer — 本代不做 |
| 2 | `record_level_mixing` | defer — 本代不做 |
| 3 | `active_company_default_on_create` | defer — 本代不做 |
| 4 | `inter_company_transactions` | defer — 本代不做 |
| 5 | `cross_partition_read_all` | defer — 本代不做 |
| 6 | `consolidation`（合并报表 / 集团上卷） | **本代不做**（Level 3 候选 / S7a） |
| 7 | `embedded_posture_overlay` | defer — 本代不做 |
| 8 | `cross_schema_isolation` | defer — 本代不做 |

本表只登记 defer 边界，不构成新的符合性要求；本 RFC 转为 `accepted` 前，上述能力均为提案。

---

## 7. Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `PAT-001` | error | 未知 Pattern 名 |
| `PAT-002` | error | params 类型或必填项不满足（如 `dimensions` 为空） |
| `PAT-003` | error | `dimensions[]` 字段不存在或非 `reference` |
| `PAT-CONFLICT-001` | error | 维度字段同时被 `master-detail` 强属主占用 |

---

## 8. Conformance

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| `multi-company` 声明 | — | — | **Specified（本 RFC）** |
| `dimensions` 参数 | — | — | MUST |
| `shared_definitions` / `cross_partition` | — | — | MAY |
| 与访问轴组合代数 | — | MUST（RFC-0001） | MUST |

---

## 9. Traceability

| 概念 | 语料 | RFC | Schema | Test |
|------|------|-----|--------|------|
| multi-company 双开关 | EP-13 | 本 RFC `draft` | pending | — |
| domain separation | SN-22 | 本 RFC | pending | — |
| 多公司 | OD-34 / DL-34 | 本 RFC | pending | — |
| 访问轴组合 | — | [RFC-0001](RFC-0001-permission-composition-algebra.md) accepted | — | conformance/level-2/quote-to-cash/permission-matrix.yaml |
| 配置分层双姿态 | — | [appendix-b X7](../../spec/appendix-b-open-decisions.md) informed | — | — |

详见 [appendix-a-traceability.md](../../spec/appendix-a-traceability.md)。
