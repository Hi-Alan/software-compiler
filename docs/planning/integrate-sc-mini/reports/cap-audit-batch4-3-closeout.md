# 能力审计 batch 4.3 closeout

- **日期**：2026-10-19
- **执行者**：WorkBuddy 派发受阻（无写权限）→ Cursor 按 WB 已定稿方向落盘
- **WB 日志**：[`cap-audit-wb-4.3-run.log`](cap-audit-wb-4.3-run.log)
- **产出**：
  - `spec/10-target-vocabulary.md`
  - `docs/rfcs/RFC-0024-target-manifest-vocabulary.md`（draft）
  - `schemas/target.manifest.schema.yaml`（去 v1 globals/steps）
  - `docs/mvp/extending-targets.md`（v2 形状）
  - 五份 `target.yaml` 注释 `internal/tir2`→`internal/tir`
  - `spec/README.md` 索引行
- **grep**：`grep -l '10-target-vocabulary' spec/README.md spec/10-target-vocabulary.md`
- **未完成**：Go 方言开键映射（GAP-3）、registry overlay 机制条文（GAP-6）、envelope 键词汇（CONF-2）
