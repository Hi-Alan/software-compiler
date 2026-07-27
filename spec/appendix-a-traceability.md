# Appendix A — Traceability Matrix

> **Status:** Informative  
> **Version:** 0.1.0-draft

本附录定义规范概念到语料、RFC、schema、conformance test 的追溯格式，并提供初始索引。矩阵随 RFC 实施逐步填充。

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
| `kernel.inheritance` | [02-kernel §2.2](02-kernel.md) | unspecified | SN-03, SN-04 | pending (G13) | — | — |
| `kernel.temporal.effective_dating` | — | unspecified | WD-02, WD-03, WD-04 | pending (G14) | — | — |

---

## 3. Pattern Concepts

| concept_id | spec_section | spec_status | corpus | rfc | schema | test |
|------------|--------------|-------------|--------|-----|--------|------|
| `pattern.crud` | [03-patterns §4.1](03-patterns.md) | specified | universal | — | business.ir.schema.yaml | testdata/crm/, conformance/level-1/quote-to-cash/ |
| `pattern.master_detail` | [03-patterns §3.3](03-patterns.md) | unspecified（Expand）；强度位见 RFC-0005 | strong | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted（Kernel） | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.lifecycle` | [03-patterns §3.3](03-patterns.md) | unspecified | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.approval` | [03-patterns §3.3](03-patterns.md) | unspecified | strong, WD-20~25 | pending | — | conformance/level-3/quote-to-cash/manifest.yaml |
| `pattern.ownership` | [03-patterns §3.3](03-patterns.md) | unspecified | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.org_scope` | [03-patterns §3.3](03-patterns.md) | unspecified | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.sharing` | [03-patterns §3.3](03-patterns.md) | unspecified | PD-32, SF-23 (G10) | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `pattern.rbac` | [03-patterns §3.3](03-patterns.md) | unspecified | strong | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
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
| `expr.validation_triple` | [04-expressions §2](04-expressions.md) | unspecified | SF-12 | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| `expr.computed.readonly` | [04-expressions §2](04-expressions.md) | unspecified | SF-11, SN-10 | pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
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
