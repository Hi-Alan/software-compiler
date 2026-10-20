# RFC-0024: Target manifest vocabulary (closed keys & missing-declaration semantics)

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-10-19 |
| **Normative landing** | [spec/10-target-vocabulary.md](../spec/10-target-vocabulary.md) |
| **Closes** | cap-audit GAP-CAP-TARGET-VOCAB-1…6 |

## 1. Summary

Target `target.yaml` 的顶层键、覆盖契约与缺声明行为收编为 spec 正文；方言名与拼写示例仅在本 RFC Informative 附表出现（spec 正文不出现框架专名，见 spec/00-conventions）。

## 2. Normative Text

**已落地，见 [spec/10-target-vocabulary.md](../spec/10-target-vocabulary.md)。** 本节不再构成第二份 MUST。

## 3. Informative — dialect spelling examples

引擎名 → 聚合/分桶拼写模板由 target 自报；新增引擎 SHOULD 只扩词汇表。参考实现现支持 `sqlite` / `mysql` 两支（见各 `templates/*/target.yaml` `storage.aggregates`）。

## 4. Open items (implementation batches)

- GAP-3：方言 struct 两字段硬编码 → 词汇表开键映射（Go 批）
- GAP-6：`overlays/registry.yaml` scope/slot/once 机制成文
- CONF-2：envelope `items_key` / `total_key` 词汇位
