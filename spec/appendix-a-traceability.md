# Appendix A — Traceability Matrix

> **Status:** Informative  
> **Version:** 0.3.0-rc.1

本附录定义规范概念到语料、RFC、schema、conformance test 的追溯格式，并提供初始索引。矩阵随 RFC 实施逐步填充。

IR provenance 的规范要求已移至 [06 §7.1 `PROC-TRACE-001`](06-processing-and-diagnostics.md)；本附录只索引证据，不增加符合性要求，也不表示所索引条款已被全量测试覆盖。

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
| `kernel.inheritance` | [02-kernel §2.2](02-kernel.md) | unspecified（RFC `draft`） | SN-03, SN-04 | [RFC-0008](../docs/rfcs/RFC-0008-entity-inheritance.md) draft | — | future（不计入 conformance） |
| `kernel.temporal.effective_dating` | — | unspecified | WD-02, WD-03, WD-04 | pending (G14) | — | — |

---

## 3. Pattern Concepts

| concept_id | spec_section | spec_status | corpus | rfc | schema | test |
|------------|--------------|-------------|--------|-----|--------|------|
| `pattern.crud` | [03-patterns §4.1](03-patterns.md) | specified | universal | — | business.ir.schema.yaml | testdata/crm/, conformance/level-1/quote-to-cash/ |
| `pattern.lookup` | [03-patterns §3.3](03-patterns.md) | extension | DL-06, OD-07, SF-03 | [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) | business.ir.schema.yaml | implementation regression（不计入 Level 2 Core） |
| `pattern.master_detail` | [03-patterns §3.3](03-patterns.md) | specified（Level 2 Core, frozen） | strong | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted（Kernel） | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.lifecycle` | [03-patterns §3.3](03-patterns.md) | specified（Level 2 Core, frozen） | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.approval` | [03-patterns §3.3](03-patterns.md) | unspecified | strong, WD-20~25 | pending | — | conformance/level-3/quote-to-cash/manifest.yaml |
| `pattern.ownership` | [03-patterns §3.3](03-patterns.md) | specified（Level 2 Core, frozen） | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.org_scope` | [03-patterns §3.3](03-patterns.md) | unspecified | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.sharing` | [03-patterns §3.3](03-patterns.md) | unspecified in 0.3.0-rc.1 | PD-32, SF-23, SF-22 | [RFC-0009](../docs/rfcs/RFC-0009-instance-sharing-permission.md) accepted | — | future（不计入 conformance） |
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
| `perm.propagation_crosscuts` | [03 §3.2.2](03-patterns.md) | accepted design; not in 0.3.0-rc.1 | SRA L3-P/L3-C/WSB；SF-25 | [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) accepted | future profile |
| `perm.ownership_kernel_vs_pattern` | — | unspecified | SF-06 | pending | — |
| `ext.runtime_custom_fields` | — | unspecified | G1, 8 systems | pending | — |
| `meta.introspection_api` | — | n/a (Target) | G11 | pending | Target 需求池 |
| `meta.ir_traceability` | [06 §7.1](06-processing-and-diagnostics.md) | specified (`PROC-TRACE-001`) | — | — | informative：`internal/conformance/traceability_test.go`（仅诊断支路，见 §9） |
| `kernel.enrichment` | [02-kernel §4](02-kernel.md) | extension design | MVP 实践 | [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) draft（X5） | — | implementation regression（不计入 Core） |
| `cross.presentation_spec` | [theory/PRESENTATION.md](../theory/PRESENTATION.md) | extension `presentation.x6` | PRESENTATION.md | [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) scope-bounded（X6） | — | `conformance/extensions/presentation.x6` |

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

维护约定（informative）：新增规范概念时在本附录添加一行；RFC 状态或测试落点变化时同步更新。

---

## 9. IR Provenance Evidence

规范条款见 [06 §7.1 `PROC-TRACE-001`](06-processing-and-diagnostics.md)。

本节为 **Informative** 证据索引，不构成符合性证据链，也不表示 `PROC-TRACE-001`
已被全量覆盖。当前索引的参考实现证据
`internal/conformance/traceability_test.go` 只覆盖**诊断支路**（可定位诊断必须携带
`SourceRef`）；v2 Target IR 的 provenance 不在该测试范围内，按 06 §7.1 由 Capability IR
与 diagnostics 承载。运行时数据溯源（例如 document-flow 的 `trace_field`）属于不同问题，
不由本矩阵定义。
