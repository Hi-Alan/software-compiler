# 能力审计 blocking 处置对账（WB-1）

> **日期**：2026-10-20  
> **施工单**：[`tasks/capability-audit-disposition.md`](../tasks/capability-audit-disposition.md)  
> **对象**：[`sc-mini-capability-audit-2026-10-19/INDEX.md`](sc-mini-capability-audit-2026-10-19/INDEX.md) §3.1（13 CONF）+ §4.1（15 GAP + 3 STALE）  
> **明细账**：[`cap-audit-index-reconciliation-2026-10-19.md`](cap-audit-index-reconciliation-2026-10-19.md)（impl 波次 1–61 回写）  
> **性质**：planning 对账；本文用 **四档 + impl 档** 映射计划中的 owner 分流。

## 0. 汇总

| 档位 | 条数 | 说明 |
|------|-----:|------|
| `closed-by-D47` | 3 | Q1/Q6 文本收口直接闭合 |
| `closed-by-impl` | 26 | batch1–4、impl-37…61、R1–R17 重裁后闭合 |
| `text-s1` | 0 | WB-2 已改 `RFC-0007:355`；README / appendix-b 此前已同步 |
| `owner` | 1 | 成员槽 `spec/10` vs `spec/11` 互斥立法（wave1-review） |
| `frozen` | 0 | blocking 表内无仍冻结项；`storage.i18n` 为 major GAP 非本表 |

**Cursor lead 验收（2026-10-20）**：抽检 `CONF-RPT-01`（`spec/04-expressions.md:168`）、`STALE-CAP-ACT-SVC-1`（`RFC-0020` §14.1）、`GAP-CAP-I18N-STATIC-1`（`RFC-0007` §11.1.1）、`CONF-CAP-TARGET-VOCAB-3`（`spec/10:57-58` vs `spec/11:131`）——前三项与 reconciliation 一致；成员槽项标 **owner** 成立。→ **WB-1 PASS**。

---

## 1. §3.1 blocking CONF（13）

| ID | 档位 | 证据 / 备注 |
|----|------|-------------|
| CONF-KERN-TYPES-1 | `closed-by-impl` | batch3 · `FieldCELType` 单点；reconciliation §1 |
| CONF-KERN-TYPES-2 | `closed-by-impl` | R1 + `level-2-profile` L2-FTS-005 |
| CONF-KERN-TYPES-3 | `closed-by-impl` | R2 + `L2-SER-001` 0.1–0.6 |
| CONF-KERN-TYPES-6 | `closed-by-impl` | impl-38 |
| CONF-REL-01 | `closed-by-impl` | impl-41 |
| CONF-REL-02 | `closed-by-impl` | batch2 + impl-42/45 |
| CONF-REL-03 | `closed-by-impl` | impl-44（+ impl-50 前端面） |
| CONF-REL-04 | `closed-by-impl` | impl-37 |
| CONF-RPT-01 | `closed-by-D47` | `spec/04-expressions.md:168`；`D47-q1-closeout` WP4 |
| CONF-RPT-02 | `closed-by-impl` | batch3 median + impl-54 golden |
| CONF-CAP-TARGET-VOCAB-3 | `owner` | `spec/10-target-vocabulary.md:57-58`（逻辑槽名）与 `spec/11-presentation-authoring.md:131`（`:id` 形态）并存 ⇒ 见 [`cap-audit-impl-wave1-review-2026-10-20.md`](cap-audit-impl-wave1-review-2026-10-20.md) |
| CONF-INFRA-2 | `closed-by-impl` | batch3b + B0 结构化抛出 |
| CONF-INFRA-4 | `closed-by-impl` | R5 §7.1 改写；impl-23 appendix-a |

---

## 2. §4.1 blocking GAP / STALE（18）

| ID | 档位 | 证据 / 备注 |
|----|------|-------------|
| GAP-CAP-TARGET-VOCAB-1 | `closed-by-impl` | `spec/10` Normative + impl-43 schema |
| GAP-INFRA-1 | `closed-by-impl` | `spec/06` §5.3.1 + batch4-7 |
| GAP-INFRA-4 | `closed-by-impl` | `spec/07` §4.4/4.5 + RFC-0032 draft |
| GAP-PERM-1 | `closed-by-impl` | `spec/09` + batch4-4 |
| GAP-KERN-TYPES-1 | `closed-by-impl` | impl-46 + impl-52 渲染残余另记 |
| GAP-KERN-TYPES-4 | `closed-by-impl` | impl-39 |
| GAP-REL-03 | `closed-by-impl` | R4 + `spec/05` §1.1 + KERN-017 |
| GAP-REL-04 | `closed-by-impl` | batch4 六页 `docs/patterns/` |
| GAP-RPT-01 | `closed-by-impl` | batch4 §4.2 + Level 2 optional |
| GAP-ANL-01 | `closed-by-impl` | impl-49 → `spec/12` |
| GAP-PRESENT-1…4 | `closed-by-impl` | impl-48 → `spec/11` |
| GAP-CAP-I18N-STATIC-1 | `closed-by-impl` | `RFC-0007` §11.1.1；台账与 `RFC-0007:355` 已由 WB-2 对齐 |
| STALE-CAP-ACT-SVC-1 | `closed-by-D47` | RFC-0020 §14.1 |
| STALE-CAP-ACT-SVC-2 | `closed-by-D47` + `closed-by-impl` | D-47 §5 + impl-47 |
| STALE-CAP-TARGET-VOCAB-1 | `closed-by-impl` | impl-43 schema |

---

## 3. WB-2 · `text-s1`（已完成 2026-10-20）

- `docs/rfcs/RFC-0007-i18n-localization.md:355`：沿革段已改为 0.6 已落地。
- `docs/rfcs/README.md:21,67`、`spec/appendix-b-open-decisions.md:46,119`：此前已同步。
- 不改：`docs/rfcs/README.md:53`「accepted 未吸收 … 阶段 B 未派」为台账术语。

---

## 4. 不进第一波（交 owner 简报）

见 [`DECISION-2026-10-19-capability-audit-closeout-five.md`](DECISION-2026-10-19-capability-audit-closeout-five.md)。

<!-- wb1-disposition-verified: 2026-10-20 lead spot-check 4 IDs -->
