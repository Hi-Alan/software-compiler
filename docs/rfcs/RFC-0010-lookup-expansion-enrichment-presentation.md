# RFC-0010: Lookup Expansion · Enrichment (X5) · Presentation Spec Wiring (X6)

| Field | Value |
|-------|-------|
| **Status** | `draft`（X5）/ `scope-bounded`（X6） |
| **Created** | 2026-07-28 |
| **Closes** | X5（Enrichment 标准表示）、X6（Presentation Spec 接线）；并收口 lookup Pattern 的 Expand 正文 |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §4（Enrichment 标准表示）、[docs/patterns/lookup.md](../../docs/patterns/lookup.md)（Expand 正文）、[theory/PRESENTATION.md](../../theory/PRESENTATION.md)（X6 接线） |
| **Conformance** | lookup：已实现；X5/X6：conformance plan |
| **Reference case** | [corpus/systems/dolibarr.md](../../corpus/systems/dolibarr.md) DL-06、[corpus/systems/odoo.md](../../corpus/systems/odoo.md) OD-07、[corpus/systems/salesforce.md](../../corpus/systems/salesforce.md) SF-03；MVP 编译实践；[theory/PRESENTATION.md](../../theory/PRESENTATION.md) |

---

## 1. Summary

本 RFC 一次性收口三件互相关联、但优先级与落点各异的事项：

1. **lookup Expand 收口**：把 [`lookup` Pattern](../../docs/patterns/lookup.md) 的 `Expand` 正文化为规范性文本（catalog 角色、display 解析、`on_delete`、FK 列命名），该 Pattern 本身已 `implemented`；
2. **X5 — Enrichment 标准表示（draft, P2）**：将 `internal/pass/{relation,normalize}.go` 当前**内存态** `Enrichment`（物理表名 / 物理 FK 列 / display 字段）固化为**可序列化标准表示**，落 [02-kernel.md](../../spec/02-kernel.md) §4，使其可移植、可审计、可被 conformance 检查；
3. **X6 — Presentation Spec 接线（scope-bounded, P1）**：给出 `scc compile` 读取 `presentation.yaml` → 扩展 Frontend IR `compose` / `emphasis` → BIR hint vs PS 优先级 → `投影 = 消费集 ∩ 授权` 诊断的接线与 conformance 计划。**PS 不属于 BM Spec 规范性范围**，故 X6 为 scope-bounded 关闭（明边界，不进 Kernel MUST）。

本 RFC 状态：X5 = `draft`（P2，实现表示尚可变），X6 = `scope-bounded`（P1，接线计划明确、范围定界）。

---

## 2. Motivation

- **lookup 已实现但 Expand 未正文化**：编译器已按 `lookup` 生成 catalog、FK 列、display，但 `03-patterns §3.3` 仅注「Expand 正文见 docs/patterns/lookup.md」，规范正文缺 `on_delete` / `orphan` / 级联规则与「候选集过滤」边界（SN-06 作为未来项），造成「实现超前于规范」；
- **X5 — Enrichment 无标准表示**：当前 `pass.Enrichment` 是内存结构，表名 / FK 列名散落在 Normalize / Relation Pass，无法被 conformance 序列化为 golden、也无法跨 Target 复用；落点 appendix-b 标 `02-kernel §4`；
- **X6 — PS 接线无规范锚**：`scc compile` 是否 / 如何读取 `presentation.yaml`、Frontend IR 如何扩展 `compose` / `emphasis`、BIR hint 与 PS 的优先级、投影冲突诊断，散落在 `theory/PRESENTATION.md §5/§7`，缺一个把「实现计划 + conformance」钉死的 RFC。

**不得声称语料完备。** lookup 候选集过滤（SN-06）作为未来项；Enrichment 仅覆盖 MVP 已沉淀的表名 / FK 列 / display 字段。

参考案例断言（informative）：

```yaml
# conformance/level-2/lookup/manifest.yaml（规划）
- id: pattern.lookup
  expect:
    catalog_role: created_for(reference.target)
    fk_column: payment_term_id
    on_delete: restrict
    display_field: name
  corpus: [DL-06, OD-07, SF-03]
- id: kernel.enrichment          # X5
  expect: { tables: {PaymentTerm: {physical: "payment_term"}}, fk_columns: {payment_term: {column: payment_term_id}} }
- id: cross.presentation_spec     # X6
  expect: { reads: presentation.yaml, ir_extends: [compose, emphasis], projection_rule: "consumption ∩ authorization" }
```

---

## 3. Corpus Evidence

| 样本 | 语料 | 形态 | 简述 |
|------|------|------|------|
| **dictionary / catalog 引用** | **DL-06 / OD-07 / SF-03** | convergent | 引用字段带 catalog 角色 + display 字段（如 `payment_term.name`）；提供 lookup Expand 的候选集与展示语义 |
| **MVP 编译实践** | MVP | single（已运行） | `pass.Enrichment` 已在 Normalize / Relation Pass 产出表名 / FK 列 / display |
| **Presentation Spec** | `theory/PRESENTATION.md` | design | PS 接线状态与开放项（§4 / §7 项 6、8） |

X5 / X6 证据强度：X5 = P2（表示尚可变），X6 = P1（设计已定，范围外）。

---

## 4. Alternatives

### X5 — Enrichment 表示

**A. 可序列化标准表示（采纳，draft）：** 定义 `Enrichment` 结构（§6.2），落 02-kernel §4。

| 优点 | 缺点 |
|------|------|
| 可移植 / 可审计 / conformance 可序列化 | 需与现有 `pass.Enrichment` 对齐 schema（实现波次） |

**B. 维持内存态（否决）：** 不固化。

| 优点 | 缺点 |
|------|------|
| 零改动 | 无法 conformance / 跨 Target 复用，违反「可移植」 |

### X6 — Presentation 接线

**C. PS 进 Kernel MUST（否决）：** 把 PS 的 `compose` / `emphasis` 写进 Kernel。

| 优点 | 缺点 |
|------|------|
| 一处定义 | 违反 appendix-b X6「**不属于 BM Spec 规范性范围**」；Presentation 是 Target 关注 |

**D. scope-bounded 接线计划（采纳）：** PS 不进 Kernel；仅定义 `scc compile` 接线 + Frontend IR 扩展 + 优先级 + 投影诊断（§6.3）。

| 优点 | 缺点 |
|------|------|
| 边界清晰、不污染 Kernel；实现可 conformance | 需维护 PS ↔ BIR 一致性诊断 |

---

## 5. Pattern vs Kernel vs Target

| 关注 | 层 |
|------|----|
| lookup Expand（catalog 角色 / display / on_delete） | **Pattern**（lookup） |
| Enrichment 标准表示（表名 / FK 列 / display 字段映射） | **Kernel**（02-kernel §4，可序列化 artifact） |
| Presentation Spec 接线（`compose` / `emphasis` / 优先级） | **Target**（Frontend IR 扩展；不进 Kernel MUST） |

三者耦合点：lookup Expand 产出候选集与 display 字段（Pattern）→ 物理 FK 列名由 Enrichment 标定（Kernel）→ 展示强调由 PS 接线（Target）。本 RFC 把三条链路各自钉死，并明确 X6 不污染 Kernel。

---

## 6. Normative Text

### 6.1 lookup Expand（收口，写入 docs/patterns/lookup.md + 03-patterns §3.3）

```
# Expand 产出（已 implemented，现正文化）：
- catalog 角色：对被引用实体生成 catalog 实体，role = created_for(reference.target)
- 物理 FK 列：reference.field → <target>_<id>，命名由 Enrichment(X5) 标定
- display 字段：catalog 的 display_field（默认 name）；i18n 见 RFC-0007（display_i18n / code_field 已升 proposed）
- on_delete：引用字段可声明 on_delete ∈ { restrict, set_null, cascade, orphan }；
    - restrict = 默认，引用目标存在才允许；违反触发 KERN-REL-02（RFC-0005）
    - cascade = 删除目标连带删除本行；orphan = 允许悬空（FK 置 NULL）
- 候选集过滤：默认返回全部目标行；SN-06 的「候选集按调用上下文过滤」作为未来项（不在 L2）
```

### 6.2 X5 — Enrichment 标准表示（PROPOSAL，02-kernel §4，draft）

> 写入 [02-kernel.md](../../spec/02-kernel.md) §4；状态 `draft`。

```
Enrichment ::= {
  tables:       { EntityName: { physical: TableName, discriminator?: FieldName } }
  fk_columns:   { ReferenceName: { column: ColumnName, on_delete: OnDelete } }
  display_fields: { CatalogName: FieldName }   # lookup display 字段
  sentinels?:   { FieldName: Value }            # 排序 / 哨兵字段
}
```

| 规则 | 级别 |
|------|------|
| 每个实体 MUST 有 `tables[entity].physical`（默认 = name 单数化） | MUST（对齐现有 Normalize Pass） |
| 每个 reference MUST 有 `fk_columns[ref].column`（默认 `<target>_<id>`） | MUST |
| lookup catalog 的 display 字段 MUST 登记于 `display_fields` | MUST |
| `Enrichment` MUST 可序列化为 golden（conformance 可比对） | MUST（本 RFC 新增） |

> 当前 `internal/pass/{relation,normalize}.go` 的内存 `Enrichment` 在 accepted 后应平滑迁移到该标准表示；实现波次见 §9。

### 6.3 X6 — Presentation Spec 接线（scope-bounded，theory/PRESENTATION.md）

> 写入 [theory/PRESENTATION.md](../../theory/PRESENTATION.md) §5 / §7；PS **不进 BM Spec Kernel MUST**。

1. **读取**：`scc compile` 若存在 `presentation.yaml`，加载为 Frontend IR 插件（不阻断无 PS 的编译）；
2. **IR 扩展**：Frontend IR 扩展 `compose`（组合列 / 区块）与 `emphasis`（强调样式）节点；
3. **优先级**：BIR `list_columns` / `form_fields`（hint）与 PS 冲突时，PS 优先；编译器发出一致投影诊断（见 4）；
4. **投影 = 消费集 ∩ 授权**（收敛 appendix-b §7）：UI 渲染列集 = `consumption set`（BIR/PS 声明的可见列）∩ `authorization set`（field-security `readable_by` 受限字段）。当某列被授权排除但被 PS 请求 → diagnostic `PRES-PROJ-001`；列被 PS 强调但不在消费集 → `PRES-PROJ-002`；**已接线**（`internal/projection`，`data.projection.yaml` 落盘）；
5. **范围**：PS 形态、优先级细则、golden 由 `theory/PRESENTATION.md` 维护，不在 Kernel 规范正文。

---

## 7. Spec Impact

| 文档 | 动作 |
|------|------|
| [docs/patterns/lookup.md](../../docs/patterns/lookup.md) | §未确定语义：`display_i18n` / `code_field` 链接 RFC-0007（proposed）；§追溯与实现状态 链接本 RFC（Expand 收口 + X5/X6） |
| [03-patterns.md](../../spec/03-patterns.md) §3.3 | lookup 增补 §6.1 Expand 正文引用 |
| [02-kernel.md](../../spec/02-kernel.md) §4 | 填入 §6.2 Enrichment 标准表示（X5 draft） |
| [theory/PRESENTATION.md](../../theory/PRESENTATION.md) | §4 接线状态、§7 开放项 6 / 8 → 随本 RFC 关闭（X6 scope-bounded） |
| [appendix-a-traceability.md](../../spec/appendix-a-traceability.md) | 新增 `pattern.lookup`（specified）、`kernel.enrichment`（draft）、`cross.presentation_spec`（scope-bounded） |
| [appendix-b](../../spec/appendix-b-open-decisions.md) | X5 → RFC-0010 `draft`；X6 → RFC-0010 `scope-bounded` |

---

## 8. Conformance Impact

| 项 | 状态 |
|----|------|
| `pattern.lookup` | 已实现（implemented）；golden 见 §10 |
| `kernel.enrichment`（X5） | conformance plan：序列化 `Enrichment` 比对 |
| `cross.presentation_spec`（X6） | 已实现：读取 `presentation.yaml` + 投影诊断（`PRES-PROJ-001/002`）+ `data.projection.yaml` 落盘 |

| Level | 影响 |
|-------|------|
| Level 1 | lookup 已实现；Enrichment 内部；PS 无 MUST |
| Level 2 | lookup Expand 正文化；Enrichment 标准表示 draft；X6 接线 plan |
| Level 3 | 继承 Level 2；候选集过滤（SN-06）仍 Unspecified |

---

## 9. Migration

| 来源 | 策略 |
|------|------|
| `pass.Enrichment`（内存态） | accepted 后迁移到 §6.2 标准表示；序列化 golden |
| 无 `presentation.yaml` 的编译 | 零影响；X6 不阻断 |
| 既有 lookup catalog / FK 列 | 命名沿用既有约定；由 Enrichment 标定而非硬编码 |

BIR `version`：Enrichment 表示为 Kernel 关注，draft 期间不强制；accepted 后 MINOR bump。

---

## 10. Test Plan

### 10.1 lookup golden（DL-06 / OD-07 / SF-03）

| 断言 | expect |
|------|--------|
| catalog 角色 | `created_for(reference.target)` |
| FK 列 | `payment_term_id` |
| `on_delete` | `restrict`（默认） |
| display 字段 | `name` |

### 10.2 X5 / X6 conformance plan

| 项 | expect |
|----|--------|
| `kernel.enrichment` | `{ tables: {PaymentTerm:{physical:"payment_term"}}, fk_columns: {payment_term:{column: payment_term_id}} }` 可序列化比对 |
| `cross.presentation_spec` | 读取 `presentation.yaml`；Frontend IR 扩展 `compose` / `emphasis`；触发 `PRES-PROJ-001/002`；落盘 `data.projection.yaml`；受限字段裁剪 `Resource.Fields` |

### 10.3 Artifacts

- Manifest：`pattern.lookup`、`kernel.enrichment`、`cross.presentation_spec`
- 可执行 runner：lookup = implemented；X5 / X6 = 规划

---

## 11. Open Questions（out of scope）

| ID | 问题 | 归属 |
|----|------|------|
| SN-06 | lookup 候选集按调用上下文过滤 | 未来项（不在 L2） |
| — | Enrichment 与多 Target 的物理形态差异 | 后续细化 |
| X5 | Enrichment 是否纳入 BIR `version` 契约 | 待 accepted 定 |
| X6 | PS 优先级细则的完整 Diagnostic 集 | theory/PRESENTATION.md |

---

## 12. Decision Record

**裁决（2026-07-28）：**

1. **lookup Expand 收口**：§6.1 正文化；候选集过滤（SN-06）留未来项；
2. **X5（draft）**：采纳可序列化 `Enrichment` 标准表示（§6.2），落 02-kernel §4；状态 `draft`（P2）；
3. **X6（scope-bounded）**：采纳接线计划（§6.3），**PS 不进 Kernel MUST**；状态 `scope-bounded`（P1）；
4. 三件耦合但落点分明：Pattern（lookup）/ Kernel（Enrichment）/ Target（PS）。

**理由：** lookup 已 implemented，需正文化闭合「实现超前」；Enrichment 固化使 MVP 实践可 conformance；X6 明确边界避免污染 Kernel 规范性。
