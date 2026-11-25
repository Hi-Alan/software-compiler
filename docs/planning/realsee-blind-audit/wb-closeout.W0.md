# closeout W0（需求抽取：合并、去重、独立复判）

> **Doc-status:** snapshot
> **As-of:** 2026-11-24
> **Authority:** yes（仅限 W0 的合并口径与复判数字；由 lead 写，数字可用 `data/merge.py` 重算）

## 1. 合并与去重

`cd data && python3 merge.py` 重写 `requirements.merged.jsonl`（1,399 行，每行多 `batch` 与 `dup_of` 两个字段）。

| 项 | 点数 | 权重 |
|---|---|---|
| 分母（`status=ok` 且 `dup_of` 为空） | 1,300 | 2,055 |
| blocked（不进分母） | 50 | 80 |
| 跨批重复（不进分母，未删除） | 49 | 88 |

去重规则（owner 2026-11-24 认可）：同 `kind`、不同批次、`source` 的第一个引用行范围重叠。同组保留批次顺序靠前的一条（`E1-AU`、`E1-PD`、`E1-PT`、`E2-SO`、`E2-PO`、`E2-SEC`）。
已知误差：14 对非路由非权限的重复里，我看出约 3 对是不同字段引用了重叠行（如 `REQ-SO-084` 对 `REQ-PO-079`）。到货单被 `E2-SO` 与 `E2-PO` 各抽了一遍，引用行不重叠的重复没有被本规则抓到。

## 2. 10% 独立复判

- 样本：分母 1,300 点里随机 130 点（种子 `20261124`），`data/rejudge.sample.jsonl`。复判会话只拿到 `kind` 与 `source`，没有第一判的文字。
- 复判：`data/rejudge.second.jsonl`。裁判会话比对两判（A、B 顺序随机），`data/rejudge.verdict.jsonl`。
- 三个会话都是 WorkBuddy 的同一个模型。裁判结论我只对照源码抽查了 2 条。

| 档 | 条数 | 占比 |
|---|---|---|
| agree | 74 | 56.9% |
| partial（同一规则，详略不同，裁判判两份都与代码相符） | 30 | 23.1% |
| disagree | 26 | 20.0% |

- 权重分歧 0 条；`status` 分歧 1 条（`REQ-PD-128`）。
- 26 条 disagree 里，裁判判第一判与代码相符 17 条，复判相符 6 条，两份各对一部分 3 条。
- 分歧集中在 `permission`：30 条里 13 条 disagree。争点都是同一类：某个授权能力在入口处有没有被检查。

## 3. 结论

- 按 `EXTRACT-STANDARD.md` §8 写死的门槛（分歧率大于 20% 作废），本次是 20.0%，没有超过，六批冻结。**余量为零**；130 点样本的抽样误差约正负 7 个百分点。
- 第一判被裁判判为与代码不符的 6 条：`REQ-PD-001`、`REQ-PD-015`、`REQ-PD-128`、`REQ-PD-144`、`REQ-PO-022`、`REQ-PT-045`。更正须走 `data/amendments.md` 并由 owner 批准，本次未改。
- 给 W1、W2 的提示：`permission` 类的文字描述不可靠，这一类的 E 桶判定必须以运行时断言为准。
