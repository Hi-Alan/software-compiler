# Appendix A — Traceability Matrix

> **Status:** Informative  
> **Version:** 0.1.0-draft

本附录定义规范概念到语料、RFC、schema、conformance test 的追溯格式，并提供初始索引。矩阵随 RFC 实施逐步填充。

**强制要求（MUST）**：除概念追溯外，本附录规定 **IR provenance** 为强制实现——每个 Target IR 节点 MUST 携带编译期溯源元数据，编译诊断 MUST 携带溯源引用。详见 [§9](#9-ir-provenance-requirement-must)。

**重要：** 语料是**不完整参考**（九系统、四域采样），证据强度标注见 [00-conventions.md §7](00-conventions.md)。不得因某概念有语料证据即视为规范已定义——规范状态以 02–05 各章为准。

---

## 1. Matrix Format

每条追溯记录 SHOULD 包含：

| 列 | 说明 |
|----|------|
| `concept_id` | 规范概念标识，如 `kernel.field.money` |
| `spec_section` | 规范章节链接 |
| `spec_status` | `specified` \| `unspecified` \| `partial` |
| `corpus` | 语料编号列表 + 证据强度 |
| `rfc` | RFC 编号与状态 |
| `schema` | 伴随 schema 路径（若有） |
| `test` | golden / conformance 路径（若有） |
| `notes` | 补充说明 |

---

## 2. Kernel Concepts

| concept_id | spec_section | spec_status | corpus | rfc | schema | test |
|------------|--------------|-------------|--------|-----|--------|------|
| `kernel.entity` | [02-kernel §2.2](02-kernel.md) | specified | universal | — | business.ir.schema.yaml | testdata/crm/, conformance/level-1/quote-to-cash/ |
| `kernel.field.string` | [02-kernel §2.4](02-kernel.md) | specified | universal | — | business.ir.schema.yaml | testdata/crm/ |
| `kernel.field.enum` | [02-kernel §2.4](02-kernel.md) | specified | universal | — | business.ir.schema.yaml | testdata/crm/ |
| `kernel.field.reference` | [02-kernel §2.4](02-kernel.md) | specified | universal | — | business.ir.schema.yaml | testdata/crm/ |
| `kernel.relation.reference` | [02-kernel §2.5](02-kernel.md) | specified | convergent | — | business.ir.schema.yaml | testdata/crm/ |
| `kernel.relation.collection` | [02-kernel §2.5](02-kernel.md) | specified | convergent | — | business.ir.schema.yaml | testdata/crm/ |
| `kernel.field.money` | [02-kernel §2.4](02-kernel.md) | unspecified | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `kernel.relation.many_many` | [02-kernel §2.5](02-kernel.md) | unspecified | convergent | pending | — | — |
| `kernel.relation.ownership_strength` | [02-kernel §2.5.1](02-kernel.md) | specified | SF-03, EN-04 | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted | EdgeCarrier strength + on_delete；Field.reference ≡ Relation.reference | conformance/level-2/quote-to-cash/manifest.yaml |
| `kernel.entity.display_field` | [02-kernel §2.5](02-kernel.md) | unspecified | OD-43 | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `kernel.constraint.unique` | [02-kernel §2.6](02-kernel.md) | unspecified | OD-10, DL-09 | pending | — | — |
| `kernel.inheritance` | [02-kernel §2.2](02-kernel.md) | specified（提案性，RFC `draft`） | SN-03, SN-04 | [RFC-0008](../docs/rfcs/RFC-0008-entity-inheritance.md) draft | business.ir.schema.yaml | conformance/level-2/servicenow-bridge/manifest.yaml（规划） |
| `kernel.temporal.effective_dating` | — | unspecified | WD-02, WD-03, WD-04 | pending (G14) | — | — |

---

## 3. Pattern Concepts

| concept_id | spec_section | spec_status | corpus | rfc | schema | test |
|------------|--------------|-------------|--------|-----|--------|------|
| `pattern.crud` | [03-patterns §4.1](03-patterns.md) | specified | universal | — | business.ir.schema.yaml | testdata/crm/, conformance/level-1/quote-to-cash/ |
| `pattern.lookup` | [03-patterns §3.3](03-patterns.md) | specified（Expand 收口见 RFC-0010） | DL-06, OD-07, SF-03 | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted（强度）；[RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md)（Expand 收口） | business.ir.schema.yaml | conformance/level-2/lookup/manifest.yaml（规划） |
| `pattern.master_detail` | [03-patterns §3.3](03-patterns.md) | specified（Level 2 Core, frozen） | strong | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted（Kernel） | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.lifecycle` | [03-patterns §3.3](03-patterns.md) | specified（Level 2 Core, frozen） | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.approval` | [03-patterns §3.3](03-patterns.md) | unspecified | strong, WD-20~25 | pending | — | conformance/level-3/quote-to-cash/manifest.yaml |
| `pattern.ownership` | [03-patterns §3.3](03-patterns.md) | specified（Level 2 Core, frozen） | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.org_scope` | [03-patterns §3.3](03-patterns.md) | unspecified | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.sharing` | [03-patterns §3.3](03-patterns.md) | specified（L2 MUST） | PD-32, SF-23, SF-22 | [RFC-0009](../docs/rfcs/RFC-0009-instance-sharing-permission.md) accepted | business.ir.schema.yaml | conformance/level-2/sharing/manifest.yaml（规划） |
| `pattern.rbac` | [03-patterns §3.3](03-patterns.md) | specified（Level 2 Core, frozen） | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.stakeholder` | [03-patterns §3.3](03-patterns.md) | unspecified（Expand）；L2-D 纪律 specified（§3.2.2） | convergent（SRA L2；SF Teams） | [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) accepted | — | — |
| `pattern.permission_propagation` | [03-patterns §3.3](03-patterns.md) | unspecified（Expand）；落点纪律 specified（§3.2.2） | convergent（SRA L3-P） | [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) accepted | — | packages/sra-schema/golden/l3-propagation-parent.yaml（informative） |
| `pattern.sequence` | [03-patterns §3.3](03-patterns.md) | unspecified | convergent | pending | — | conformance/level-3/quote-to-cash/manifest.yaml |
| `pattern.sla_escalation` | [03-patterns §3.3](03-patterns.md) | unspecified | SN-33 | pending | — | — |
| `pattern.composition_algebra` | [03-patterns §3.2](03-patterns.md) | specified（权限细则见 §3.2.1） | POEA §4 | [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) accepted | — | conformance/level-2/quote-to-cash/manifest.yaml |

---

## 4. Expression Concepts

| concept_id | spec_section | spec_status | corpus | rfc | schema | test |
|------------|--------------|-------------|--------|-----|--------|------|
| `expr.language.core` | [04-expressions §2](04-expressions.md) | unspecified | SF-10, WD-10 | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `expr.unified_use_sites` | [04-expressions §3.4](04-expressions.md) | unspecified | SF-11, SN-11, WD-11 | pending | — | — |
| `expr.path_traversal` | [04-expressions §2](04-expressions.md) | unspecified | SF-10, WD-12 | pending | — | — |
| `expr.aggregate.master_detail` | [04-expressions §2](04-expressions.md) | specified（门控谓词）；增量细则 unspecified | SF-13 | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted | 仅 `strength=master_detail` | conformance/level-2/quote-to-cash/manifest.yaml |
| `expr.validation_triple` | [04-expressions §2](04-expressions.md) | specified（Level 2 Core, frozen） | SF-12 | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `expr.computed.readonly` | [04-expressions §2](04-expressions.md) | specified（Level 2 Core, frozen） | SF-11, SN-10 | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `expr.lint.depth` | [04-expressions §3.3](04-expressions.md) | unspecified | SF-15, WD-13 | pending | — | — |

---

## 5. Capability & Action Concepts

| concept_id | spec_section | spec_status | corpus | rfc | schema | test |
|------------|--------------|-------------|--------|-----|--------|------|
| `cap.registry` | [05 §2.2](05-actions-and-capabilities.md) | unspecified | BM-SPEC §3 | pending | — | conformance/level-3/quote-to-cash/manifest.yaml |
| `cap.function` | [05 §2.2](05-actions-and-capabilities.md) | unspecified | SF-10 | pending | — | conformance/level-3/quote-to-cash/manifest.yaml |
| `cap.service` | [05 §2.2](05-actions-and-capabilities.md) | unspecified | EN-24, EP-11 | pending | — | conformance/level-3/quote-to-cash/manifest.yaml |
| `cap.catalog` | [05 §2.3](05-actions-and-capabilities.md) | unspecified | BM-SPEC §3.3 | pending | — | — |
| `cap.projection_degradation` | [05 §4.2](05-actions-and-capabilities.md) | partial | SF-14, BM-SPEC §3.4 | — | — | conformance/level-3/quote-to-cash/manifest.yaml |
| `action.declarative_rule` | [05 §2.1](05-actions-and-capabilities.md) | unspecified | G2, 8 systems | pending | — | conformance/level-3/quote-to-cash/manifest.yaml |
| `action.sync_async` | [05 §4.1](05-actions-and-capabilities.md) | unspecified | EN-24, EP-11 | pending | — | conformance/level-3/quote-to-cash/manifest.yaml |

---

## 6. Cross-Cutting Decisions

| concept_id | spec_section | spec_status | corpus | rfc | notes |
|------------|--------------|-------------|--------|-----|-------|
| `perm.composition_algebra` | [03 §3.2.1](03-patterns.md) | specified | OD-32, SF-20, SN-20 | [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) accepted | monotone relaxation + OR of grants；effective = State ∧ WSB ∧ allowed_grants |
| `perm.propagation_crosscuts` | [03 §3.2.2](03-patterns.md) | specified（纪律）；Expand unspecified | SRA L3-P/L3-C/WSB；SF-25 | [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) accepted | L3-P↔L3-C 互斥；WSB 只能收紧；禁止 Pattern 名 `sra`；L2-D 子形态 |
| `perm.ownership_kernel_vs_pattern` | — | unspecified | SF-06 | pending | — |
| `ext.runtime_custom_fields` | — | unspecified | G1, 8 systems | pending | — |
| `meta.introspection_api` | — | n/a (Target) | G11 | pending | Target 需求池 |
| `meta.ir_traceability` | [02-traceability.md](../theory/mda/02-traceability.md) | specified（MUST，强制） | — | — | `internal/conformance/traceability_test.go`（`TestTraceabilityMandatory`） |
| `kernel.enrichment` | [02-kernel §4](02-kernel.md) | specified（草案，RFC `draft`） | MVP 实践 | [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) draft（X5） | — | conformance/level-2/lookup/manifest.yaml（规划，Enrichment 序列化比对） |
| `cross.presentation_spec` | [theory/PRESENTATION.md](../theory/PRESENTATION.md) | scope-bounded（PS 不进 Kernel MUST） | PRESENTATION.md | [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) scope-bounded（X6） | — | conformance（presentation.yaml 读取 + 投影诊断；规划） |

---

## 7. Corpus Index

| 系统 | 清点文件 | 前缀 |
|------|---------|------|
| Odoo | [corpus/systems/odoo.md](../corpus/systems/odoo.md) | OD- |
| Dolibarr | [corpus/systems/dolibarr.md](../corpus/systems/dolibarr.md) | DL- |
| Pipedrive | [corpus/systems/pipedrive.md](../corpus/systems/pipedrive.md) | PD- |
| ERPNext | [corpus/systems/erpnext.md](../corpus/systems/erpnext.md) | EN- |
| Salesforce | [corpus/systems/salesforce.md](../corpus/systems/salesforce.md) | SF- |
| ServiceNow | [corpus/systems/servicenow.md](../corpus/systems/servicenow.md) | SN- |
| Workday | [corpus/systems/workday.md](../corpus/systems/workday.md) | WD- |
| Infor/Epicor | [corpus/systems/infor-epicor.md](../corpus/systems/infor-epicor.md) | IN- / EP- |

汇总：[corpus/inventory.md](../corpus/inventory.md)

---

## 8. Maintenance

新增规范概念时 MUST 在本附录添加一行。RFC `accepted` 后 MUST 更新 `spec_status` 与 `rfc` 列。实现 conformance test 后 MUST 填入 `test` 列。

---

## 9. IR Provenance Requirement (MUST)

为实现端到端 MDA 溯源（生成产物 → 模型元素），下列规定 **MUST** 成立：

1. **IR 节点溯源（artifact 级，编译期）**：`internal/tir` 的每个派生节点——`Table`、`Column`、`Resource`、`ResourceField`、`ResourceRelation`、`Endpoint`、`FieldConstraints`、`Menu`、`Page`、`PageCol`、`PageField`、`API`——**MUST** 携带非空 `source` 字段（`*trace.SourceRef`），其 `element` 指向起源 BIR 元素：
   - 实体级节点：`Entity.<Name>`
   - 字段级节点：`Entity.<Name>.Field.<field>`
   - 关系级节点：`Entity.<Name>.Relation.<relation>`
   - 实现：`internal/trace/sourceref.go`（`SourceRef` 结构）、`internal/tir/types.go`（字段）、`internal/pass/lower.go`（`buildTable`/`buildResource`/`projectPage`/`buildValidation` 及 Endpoints/APIs/Menus 投影填充）。
2. **诊断溯源（artifact 级，编译期）**：`internal/diagnostic.Diagnostic` **MUST** 在可定位模型元素时携带 `source_ref`（`*trace.SourceRef`），记录触发该诊断的 `Entity` / `Entity.Field` / `Entity.Relation`。实现：`internal/bir/validate.go`。
3. **不变量测试**：`internal/conformance/traceability_test.go` 的 `TestTraceabilityMandatory` MUST 通过——所有正向 fixture（CRM、quote-to-cash L1/L2、quote-to-cash example）的 TIR 节点 MUST 携带非空 `source`。任何 Lower/投影改动导致 `source` 缺失 MUST 视为回归并阻断合并。
4. **与 `trace_field` 的关系**：`document-flow` 的 `trace_field` 是**实例级、运行时**溯源（一条数据 → 源单），与本条款的**编译期 artifact 溯源**互补，互不替代。通用 `trace` 能力的抽象（将 `trace_field` 泛化）**未在本条款范围**，见 `theory/mda/02-traceability.md` §7。

> 理由：当 Target IR 中某产物报错，MUST 能回溯到产生它的 Business IR 元素——这是诊断、审计、变更影响分析的基础设施。缺失该层即判定为 MUST 不满足。
