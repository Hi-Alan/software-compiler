# 能力审计 · impl-47 closeout（STALE-CAP-ACT-SVC-2 残余：`spec/05` 三处 `Unspecified` → 带落点的非符合性声明）

- **日期**：2026-10-20
- **批次**：波次 7 / impl-47（S 面，纯文本）
- **依据**：[`cap-audit-index-reconciliation-2026-10-19.md`](cap-audit-index-reconciliation-2026-10-19.md) §2 `STALE-CAP-ACT-SVC-2` 行
  （残余 = `spec/05:44/119/144/191` 四处仍标 `Unspecified`）；impl-40 closeout 的 §7 指针化先例；
  D-47 Q1 风格（指针化，不假装立法未实现行为）
- **范围**：只改 `spec/05-actions-and-capabilities.md` + 三份 planning 记录；未改 Go、未 commit、未写 memory

## 1. 缺口事实（改动前）

| 位置 | 改动前 | 后果 |
|------|--------|------|
| `spec/05:44` §2.1 | 裸 `Unspecified in this version：` + 四项列表 | 读者无法区分「永久空白」与「已裁边界」：RFC-0020 裁决 8 已明确本轮 effect 仅 `mode: sync`、事件半边整体推迟，spec 却把已裁部分也一起埋进 Unspecified |
| `spec/05:119` §2.3 | `Catalog 的传输协议与存储格式` Unspecified | 与 §2.2「`implementations` 属 Target」的既有边界脱节；读者易把 Catalog 传输误读成编译器 core 义务 |
| `spec/05:144` §3.3 | 「统计方法 Unspecified」且只引 BOSE「§6 20% 警戒线」 | 公式在 BOSE **§5**（加权点数比），§6 只有 20% 线的定性句；引用落点错位，且未说明该统计是否可作门禁 |
| `spec/05:191` §5 勘误段 | 「事件半边仍为 Unspecified」 | 与 §2.1 重复且更粗；未指向 D-27 已登记的事件半边 RFC 输入要求（`spec/07` §9.2） |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 事件面 | `spec/05` §2.1 | 四项改为「未定义项 ↔ 落点」两列表，并抬头写明 **本 Level Profile 不要求事件面符合性**、实现 MUST NOT 据此声称符合（保留 `spec/00` §3 的 `Unspecified` 语义）。落点：EventName 词表 → appendix-b G2/G4 + `spec/07` §9.2；挂点 EP-10/SN-30 → G2 语料；sync/async → §4.1 + RFC-0020 裁决 8（`mode: sync` 为本轮唯一值，async/Outbox/重试整体推迟）；编排 → G2「编排语义 MUST 显式」 |
| Catalog | `spec/05` §2.3 | 三条：语义以 BM-SPEC §3.3 为准（编译期目录唯一真相、运行时二次发现不改契约）；传输绑定（进程内/HTTP/gRPC）与持久化形态属 **target / service 扩展面，非编译器 core MUST**，`implementations` 同属 Target（§2.2 词法边界）；Catalog/SDK 延至 RFC-0020 裁决 8 推迟清单 Phase 9 |
| 统计 | `spec/05` §3.3 | 引用改为 BOSE §5（公式）+ §6（20% 线）+ BM-SPEC §3.6 第 1 条，并注「终态口径以 VALIDATION 为准」；补一句：本 Profile 不定义采集方法，编译器 MAY 出 informative 计数、**MUST NOT** 作 Level 2 门禁 |
| ACT 勘误段 | `spec/05` §5 末尾 | 「仍为 Unspecified」→「不在本版定义（Future Level 3；落点见 §2.1、输入要求见 `spec/07` §9.2），未来诊断码届时另配」。**表体一行未动** |

## 3. 与施工单的一处偏差（有据）

施工单要求统计项指向「`theory/BOSE.md` §6 公式」。核对原文：**公式在 §5**（「度量体系」表：模型外扩展占比 = 加权点数 ÷ 全部结构化业务规则加权点数；以 `VALIDATION.md` 为准），**§6 只有 20% 警戒线的定性句**。故写成 `§5–§6` 并分别说明，避免把公式挂错节号。除此之外无偏差。

## 4. 验收

```bash
# 1) §2.1 / §2.3 / §3.3 不再有裸 Unspecified 块；全文仅剩 3 处提及
grep -n "Unspecified" spec/05-actions-and-capabilities.md
# 44（引用 spec/00 §3 语义）· 160（§4.1 事务语义，本批未派）· 236（ActionRule 示例标签，仍属未定义）

# 2) §5 码表逐字未动（diff 中 §5 仅勘误段一行）
git diff -U0 spec/05-actions-and-capabilities.md | grep -n "CAP-00\|ACT-00"
# 无输出

# 3) 指向的落点均存在
ls theory/VALIDATION.md spec/07-conformance.md spec/appendix-b-open-decisions.md docs/rfcs/RFC-0020-action-contract.md
# 四个文件均存在
```

`codes.go` 未改，`spec/05` §5 表也未改 ⇒ CAP-001..007 / ACT-001/002 与 `internal/diagnostic/codes.go:478-499` 的对齐状态保持 D-47 Q1 的结论（本轮仅回读复核，未新增号位、未改 Condition）。

## 5. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | §4.1「事务语义（待 RFC）」仍是 `Unspecified`（含 sync/async 一词两表） | 事件半边 RFC 立项时一并收口；本批按施工单只做指针，不预先立法 |
| R2 | §6 示例「ActionRule 形状（Unspecified）」标签与 §2.1 的新表述并存 | 语义正确（该形状确实未定义），措辞可在事件半边 RFC 落地时统一 |
| R3 | appendix-b G2/G4 仍 `pending` | 事件半边走 RFC 流程，`spec/05` 无权自我关闭 |

## 6. 边界遵守

- 未改 `internal/**` 任何 Go 文件；未新增诊断号。
- 未 commit；未写 `.workbuddy/memory/**`（工作区中该目录的两处改动为本批开工前既有状态，非本次产生）。
- 改动文件：`spec/05-actions-and-capabilities.md`、`reports/cap-audit-index-reconciliation-2026-10-19.md`、
  `tasks/capability-audit-wave7.md`、`PROGRESS.md`、本 closeout。
