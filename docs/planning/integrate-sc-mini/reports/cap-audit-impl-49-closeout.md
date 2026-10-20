# 能力审计 · impl-49 closeout（GAP-ANL-01/02：RFC-0026 §5–§8 吸收为 `spec/12`）

- **日期**：2026-10-20
- **批次**：波次 7 / impl-49（S 面，spec 吸收）
- **依据**：[`cap-audit-index-reconciliation-2026-10-19.md`](cap-audit-index-reconciliation-2026-10-19.md) §2 `GAP-ANL-01`（「部分闭合：normative 正文在 RFC，未落 `spec/`」）；RFC-0026 §5–§8
- **决策**：[`tasks/capability-audit-wave7.md`](../tasks/capability-audit-wave7.md) 抬头（owner 2026-10-20：以 spec 吸收 RFC normative 正文为准，RFC 改 informative 指针）
- **范围**：新建 `spec/12`、改 `spec/06` §5.3.1 一行、`spec/07` §4.4 一句、`spec/README` §2.1 一行、RFC-0026 与 RFC 索引；未改 Go / golden / schema / registry / templates；未 commit；未写 memory

## 1. 缺口事实（改动前）

| 位置 | 改动前 | 后果 |
|------|--------|------|
| `spec/` | 无章承载分析轨 MUST | 作者与宿主只能读 RFC / 源码注释；无法从规范判定「声明错会怎样」 |
| `RFC-0026` §5–§8 | 完整 normative 正文，但 RFC 仍 `accepted` 且未落 spec | 按对账表 §0 口径「accepted 未吸收不算已闭合」；符合性只能引用 RFC |
| `spec/06` §5.3.1 `PRES` 行 | 分析族 `PRES-033…069` 指向 RFC-0026 | 码表自述「归属 RFC」而非现行规范正文，与 `active` 状态不一致 |
| `spec/07` §4.4 | 无分析轨落点 | 分层符合性读者无法判断分析轨是否属于 T0/T1/T2 |
| `spec/README` §2.1 | 规范性材料表到 `spec/11` 为止 | 新增章无索引位 |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 新规范章 | `spec/12-analytics-track.md` | Status: **Normative**。§1 目的与指针；§2 载体边界（非 Pattern、不进 Kernel）；§3 `analysis.yaml` 编译期契约（文档标识、query 形状、独有闭集、共享词表与方言、字段授权、失败方向）；§4 产物集与 G0–G10 闸门、`analytics.ir.json` 定位；§5 session 协议（请求/响应/11 拒绝码/与 build 字节同构）；§6 PHP 运行时孔契约（**target 义务**）；§7 诊断归属；§8 符合性 `ANL-CONF-001…004`；§9 追溯 |
| RFC 改指针 | `docs/rfcs/RFC-0026-analytics-track.md` | Normative landing 指向 `spec/12`；§5–§8 正文替换为 informative 指针（保留条目清单，防止读者以为被删）；§13/§14/§17-1/§18 同步现状 |
| 诊断归属 | `spec/06-processing-and-diagnostics.md` §5.3.1 | `PRES` 行的分析族 `PRES-033…069` 改指 `spec/12 §7`；计数 45 / 1 未动 |
| 符合性落点 | `spec/07-conformance.md` §4.4 | 新增一段：分析轨不属于 T0/T1/T2；规范正文 `spec/12`；定级仍为 L3 候选，不升级 Profile |
| 规范索引 | `spec/README.md` §2.1 | 新增 `spec/12` 行，显式标「不在 Level 1/2 范围内」 |
| RFC 索引 | `docs/rfcs/README.md` | 0026 状态与台账改为「已收口（spec 正文；§5–§8；Profile 外）」 |
| 对账 | `reports/cap-audit-index-reconciliation-2026-10-19.md` | `GAP-ANL-01` 改「已闭合」；表 B 小计 18 / 0 / 0；§3 汇总 31 / 31；新增附录 §14 |
| 批次表 | `tasks/capability-audit-wave7.md` | impl-49 标 ✅；六条全部 ✅ |
| 进度 | `PROGRESS.md` §0 | 波次 7 完成、INDEX blocking 对账全闭合 |

## 3. 语义保真核对（逐条对 RFC）

吸收时未删任何 MUST / MUST NOT。逐条对照结果：

| RFC 节 | 条目数 | `spec/12` 落点 | 差异 |
|--------|-------:|----------------|------|
| §5.1 | 5 | §3.1 | 无 |
| §5.2 | 11 键 + 4 补充约束 | §3.2 | 无；`limit` 的「§17-2」改为本节点名（`limit < 1` 无 active 门） |
| §5.3 | 8 闭集行 + `compare` 3 + `requires` 4 + `measures` 5 | §3.3 | 无 |
| §5.4 | 5 | §3.4 | 无 |
| §5.5 | 5 | §3.5 | 无 |
| §5.6 | 3 | §3.6 | 无 |
| §5.7 | 4 族码表 | §7 | 无；补「Condition 归属以本章为准」 |
| §6.1 | 7 产物 | §4.1 | 无 |
| §6.2 | G0–G10 + 7 条款 | §4.2 | 无 |
| §6.3 | 5 | §4.3 | 无 |
| §6.4 | 3 | §4.4 | 无 |
| §7.1 | 1 | §5.1 | 无 |
| §7.2 | 4 成员 + 1 条款 | §5.2 | 无 |
| §7.3 | 5 | §5.3 | 无 |
| §7.4 | 11 拒绝码 + 4 条款 | §5.4 | 无 |
| §7.5 | 2 | §5.5 | 无 |
| §8.1 | 3 | §6.1 | 无 |
| §8.2 | 1 | §6.2 | 无 |
| §8.3 | 2 模式 + 1 句 | §6.3 | 无 |
| §8.4 | 3 | §6.4 | 无 |
| §8.5 | 3 | §6.5 | 无；补「target 义务、参考实现 `packages/analytics-laravel`」 |
| §8.6 | 4 | §6.6 | 无；补零语义仍只引用 RFC-0018 |
| §8.7 | 3 | §6.7 | 无 |

**新增（非 RFC 原文）**：§8 的 `ANL-CONF-001…004`，以及 §6 的首段「target 义务」声明。
前者把 RFC §14 的边界（extension-only、字节 golden、失败即拒绝）写成可判定条款；
后者按施工单要求把 §8 与 `packages/analytics-laravel` 的指针对齐。二者都是**补足**，
不改变既有 MUST 的强弱。

## 4. 与施工单/审计快照的差异（有据）

1. **落点是 `spec/12`，不是 `spec/03`。** RFC-0026 原 §13 计划写入 `spec/03` 的「分析轨小节」，
   但分析轨不是 Pattern（RFC §12 自述），放进 Pattern 章会制造载体混淆。本批按 wave7
   施工单改为独立章 `spec/12`，并在 §2 明写「不是 Pattern」。RFC §13 已同步。
2. **诊断从 §5.7 升为独立 §7。** `spec/06` 需要一行指向「分析族 Condition 归属」；
   独立诊断节比埋在编译契约末尾更适合作跨章指针。条款内容未变。
3. **§6 明标「target 义务」。** RFC §8 只写「PHP 宿主」；本章按施工单把它写成 target 义务，
   并声明非 PHP 宿主 MAY 自实现但 MUST 满足同一组条款。
4. **`GAP-ANL-02` 随本条闭合。** 对账表 blocking 只列 `GAP-ANL-01`；`GAP-ANL-02`
   （PHP 运行时孔无立法）由 RFC-0026 header 的 `Closes` 登记，§8 吸收后一并闭合。
5. **定级未升级。** `spec/07 §4.4` 只登记落点；分析轨仍是 Level 3 数据/分析族候选，
   未获正式 T0/T1/T2 等级。本章 §8 与 RFC §14 口径一致。

## 5. 验收

```bash
# 1) 新章存在且标 Normative
sed -n 1,6p spec/12-analytics-track.md
# Status: Normative（cap-audit GAP-ANL-01/02；吸收 RFC-0026 §5–§8）

# 2) RFC §5–§8 已无条款式 MUST（只剩四处「不再构成第二份 MUST」声明）
awk '/^## 5\. /,/^## 9\. /' docs/rfcs/RFC-0026-analytics-track.md | grep -c "MUST"
# 输出应为 4

# 3) 命名空间归属已改
grep -n '^| `PRES` |' spec/06-processing-and-diagnostics.md
# 分析族指向 12-analytics-track.md §7；计数 45 / 1 未动

# 4) 符合性落点已加
grep -n '分析轨（analysis track）的落点' spec/07-conformance.md

# 5) README 已索引
grep -n '12-analytics-track' spec/README.md docs/rfcs/README.md

# 6) 未动 Go / golden
git status --short -- internal/ testdata/ schemas/ templates/ patterns/
# 无输出
```

`PRES` 码表计数（45 active / 1 reserved）与 `internal/diagnostic/codes.go` 均未改；本轮只改
Condition 的**归属指向**，不新增、不删除、不翻转状态。

## 6. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | 分析轨无正式 T0/T1/T2 定级；`spec/07 §4.4` 只给落点 | 符合性定级批（需 owner 裁） |
| R2 | `analytics.x6` 不覆盖 `PRES-040`、部分 duration 正例与 session 全部拒绝码 | 语料补批；本批禁改 Go/golden |
| R3 | `visits` 内层无行级孔；可解析 `via` 链仍全拒 | 编译器侧变更（RFC-0026 §17-4/5 已登记） |
| R4 | `limit < 1` 无 active 门；`PRES-040` 仍 Reserved | 独立裁决；本章不声称该门存在 |
| R5 | reporting 三处冲突（`CONF-RPT-01/02/03` 的后续面） | 见 RFC-0026 §9；各自独立批次 |

## 7. 边界遵守

- 未改 `internal/**`、`testdata/**`、`schemas/**`、`templates/**`、`patterns/**`。
- 未新增/删除诊断号，未改 `codes.go`，未 regen，未 commit。
- 未写 `.workbuddy/memory/**`；未改 `.workbuddy/**`。
- 改动文件：`spec/12-analytics-track.md`（新建）、`spec/README.md`、
  `spec/06-processing-and-diagnostics.md`、`spec/07-conformance.md`、
  `docs/rfcs/RFC-0026-analytics-track.md`、`docs/rfcs/README.md`、
  `reports/cap-audit-index-reconciliation-2026-10-19.md`、`tasks/capability-audit-wave7.md`、
  `PROGRESS.md`、本 closeout。
