# 裁：能力审计收口五问（2026-10-19 计划 · 2026-10-20 交付）

> **状态：待 owner（不自动开工）**  
> 本文档自包含，不要求读者记得 impl 波次史。  
> **依据**：[`capability-audit-disposition-2026-10-19.md`](capability-audit-disposition-2026-10-19.md)（WB-1 PASS）、[`cap-audit-impl-wave1-review-2026-10-20.md`](cap-audit-impl-wave1-review-2026-10-20.md)。  
> **滤镜**：D-47 仍有效——本代不开 Q5 例外口；Q3 / 全量「死声明变红」默认**不排期**；`decimal` 跨层 CEL（#23）**只登记不派代码**。

## D1 · 要你判什么

在 **INDEX blocking 31 条已基本闭合** 的前提下，请一次盖 **五枚章**（§D3），决定：治理队列怎么认、两份台账怎么并、成员槽听谁、i18n 合规怎么声称、Q3 是否解冻。

## D2 · 现在什么状态

- WB-1 对账：**30/31** 标 `closed-by-D47` 或 `closed-by-impl`；**1** 条 `owner`（`CONF-CAP-TARGET-VOCAB-3`，`spec/10:57-58` vs `spec/11:131`）。
- WB-2：`RFC-0007:355` 沿革段已改为 0.6 已落地；README / appendix-b 台账已于前置批同步。
- `cap-audit-index-reconciliation` 写「31/31 全闭合」，wave1-review 称闸门与成员槽仍高估——**两份账需合并口径**。
- RFC **0024–0032** 多为 `accepted` 或 draft，Normative 已写入 `spec/09`–`12`；**未统一 README「accepted 未吸收」行**。

## D3 · 五问（推荐在第一列）

| 问 | 选项 | 做什么 | 代价 | 可逆 |
|----|------|--------|------|------|
| **Q1 RFC 队列** | **A（推荐）**：认 0024–0032 为**治理队列**，只维护 README/台账，不新建正文 | 逐部标「规范落点在 spec/NN」；未吸收不得声称符合 | 纯文本 M | 是 |
| | B：不认编号，回退 INDEX §6 建议表重编号 | 可能撞车已存在的 `RFC-0025`…`0032` 文件 | L | 否 |
| **Q2 台账合并** | **A（推荐）**：以 disposition + reconciliation 为**唯一 blocking 真值**；INDEX §3–4 表头加「快照 2026-10-19，处置见 disposition」 | INDEX 不当活账 | S | 是 |
| | B：回改 INDEX 逐条「已闭合」 | 与 300+ 行历史叙述纠缠 | M | 半 |
| **Q3 成员槽** | **A（推荐）**：`spec/10` 逻辑名唯一；`spec/11` 的 `:id` 降为 **informative 示例** | 改 spec 两句；不改代码 | S | 是 |
| | B：强制全局 `:id` | 动 gin/laravel 路由生成 | L | 否 |
| | C：defer | 冲突维持 | — | — |
| **Q4 i18n 合规** | **A（推荐）**：坐标代数维持 **RFC-0007 §11.1.1（accepted）**；Level Profile **不加** i18n 直至有 `conformance`/`examples` 用例 | 不声称 L2 符合 i18n | 低 | 是 |
| | B：升 Profile + 补 1 正 1 负 conformace | 需新扩展目录 | M | 半 |
| **Q5 Q3 CEL 日期** | **A（推荐）**：**继续不排期**（D-47 原文） | — | — | — |
| | B：单开实现批改 `cel_types` + golden | 产物行为变 | — | 否 |

## D4 · 推荐默认

**Q1A · Q2A · Q3A · Q4A · Q5A**。不派 WorkBuddy 做编译器批；成员槽若选 Q3A 可派**纯文本** WB-2b（单文件 `spec/11`）。

## D5 · 证据

- 成员槽：`spec/10-target-vocabulary.md:57-58`；`spec/11-presentation-authoring.md:131`（lead 亲读 2026-10-20）。
- `EXPR-PROJ-001`：`closed-by-D47` · `spec/04:168`。
- 闸门高估：`status_consumer_test` 消息文本匹配 · wave1-review §2。

## D6 · 回滚

Q1–Q4 文本项 git revert。Q5B 另批，须 `regress.sh` 门禁。

## D7 · 不在范围

- 合并 `cap-audit-index-reconciliation` 与 INDEX 全文
- 逐码 193 修复
- T2 42 条（已另轨 `target-genericity-remediation-2026-10-20.md`）
