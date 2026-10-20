# 能力审计 · impl-48 closeout（GAP-PRESENT-1…4：RFC-0025 §7.2–§7.4 吸收为 `spec/11`）

- **日期**：2026-10-20
- **批次**：波次 7 / impl-48（S 面，spec 吸收）
- **依据**：[`cap-audit-index-reconciliation-2026-10-19.md`](cap-audit-index-reconciliation-2026-10-19.md) §2 四行 `GAP-PRESENT-1…4`（均为「部分闭合：normative 正文在 RFC，未落 `spec/`」）
- **决策**：[`tasks/capability-audit-wave7.md`](../tasks/capability-audit-wave7.md) 抬头（owner 2026-10-20：以 spec 吸收 RFC normative 正文为准，RFC 改 informative 指针）
- **范围**：新建 `spec/11`、改 `spec/06` §5.3.1 一行、`spec/README` §2.1 一行、RFC-0025 与 RFC 索引；未改 Go / golden / schema / registry / templates；未 commit；未写 memory

## 1. 缺口事实（改动前）

| 位置 | 改动前 | 后果 |
|------|--------|------|
| `spec/` | 无章承载 PS 作者面 MUST | `spec/README §2.2` 把 PS 排除在符合性外；作者无法从规范判断「写错会怎样」 |
| `RFC-0025` §7.2–§7.4 | 完整 normative 正文，但 RFC 仍 `accepted` 且未落 spec | 按对账表 §0 口径「draft/accepted 未吸收不算已闭合」；合规声称只能引用 RFC |
| `spec/06` §5.3.1 `PRES` 行 | 语义归属写「RFC-0025 §7.6（accepted；阶段 B 回写前不构成现行作者契约）」 | 规范正文自述「本行不是现行法律」，与码表 `active` 状态矛盾 |
| `spec/README` §2.1 | 规范性材料表到 `spec/10` 为止 | 新增章无索引位 |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 新规范章 | `spec/11-presentation-authoring.md` | Status: **Normative**。§1 边界与指针；§2 交互（12 Kind 闭集与三类归属、`PRES-023` 优先于 advisory、规则绑定类八条、纯呈现类六条、advisory 四限制、槽位宇宙）；§3 布局几何（13 条）；§4 页面与路由（额外页 10 条、overlay 选择律 4 条 + 解析顺序、component 折叠 2 条）；§5 诊断 Condition 归属（含 `spec/06 §5.3.3` N4 的一号多义显式许可）；§6 符合性（`PS-CONF-001…004`）；§7 追溯 |
| RFC 改指针 | `docs/rfcs/RFC-0025-presentation-spec-x6.md` | Normative landing 指向 `spec/11`；§7.2/§7.3/§7.4 正文替换为 informative 指针（保留条目清单，防止读者以为被删）；§7.6 降为 informative 汇总并注明 Condition 归属；§7.5 第 5 条的 `§7.3` 悬空引用改指 `spec/11`；§8/§9/§13 同步现状 |
| 命名空间归属 | `spec/06-processing-and-diagnostics.md` §5.3.1 | `PRES` 行改为 `[11-presentation-authoring.md §5]`，并注明 `PRES-030/032/058` 随 §7.5 未吸收、分析族 `PRES-033…069` 另属 RFC-0026；计数 45 / 1 未动 |
| 规范索引 | `spec/README.md` §2.1 | 新增 `spec/11` 行，显式标「X6；不在 Level 1/2 范围内」 |
| RFC 索引 | `docs/rfcs/README.md` | 0025 状态与台账改为「已收口（spec 正文；§7.2–§7.4；Profile 外）」 |
| 对账 | `reports/cap-audit-index-reconciliation-2026-10-19.md` | 四行改「已闭合」；表 B 小计 17 / 1 / 0；§3 汇总 28 / 1 / 0；新增附录 §13 |
| 边界指针 | `spec/01` §2 非目标表、`spec/02` §3.3、`spec/06` §4 | 三处「PS 不在 BM Spec 规范性范围」的旧句改为「作者面见 `spec/11`，X6 扩展不在 Level 1/2 Profile」。否则新 Normative 章与旧边界句自相矛盾（`spec/README §2.2` 对 theory 的排除不变） |

## 3. 语义保真核对（逐条对 RFC）

吸收时未删任何 MUST / MUST NOT。逐条对照结果：

| RFC 节 | 条目数 | `spec/11` 落点 | 差异 |
|--------|-------:|----------------|------|
| §7.2.1 | 3 | §2.1 第 1–3 条 + 表 | 无（表内 effect/条件语言原样保留） |
| §7.2.2 | 8 | §2.2 | 无 |
| §7.2.3 | 6 | §2.3 | 无 |
| §7.2.4 | 7 | §2.4 | 无 |
| §7.2.5 | 1 | §2.5 | **补**了违反时的码（`PRES-002`），与 §2.2 第 6 条及 `internal/presentation/interact.go` 一致；原 RFC 未写码 |
| §7.3 | 13 | §3 | 无（槽位集合改为表格，内容等价） |
| §7.4.1 | 10 | §4.1 | 无 |
| §7.4.2 | 4 | §4.2 | 无；删除「当前实现尚未落地」注（已过期，见 §4） |
| §7.4.3 | 2 | §4.3 | 无 |

**新增（非 RFC 原文）**：§5 的 N4 许可句与 §6 的四条 `PS-CONF-*`。前者是 [spec/06 §5.3.3 N4](../../../../spec/06-processing-and-diagnostics.md) 对「一号多 Condition」的强制要求（RFC 未履行）；后者把 RFC §3.1/§9 的边界陈述写成可判定条款。二者都是**补足**，不改变既有 MUST 的强弱。

## 4. 与施工单/审计快照的差异（有据）

1. **重复 path-less 的现状**：RFC-0025 §7.4.2 注、§13 与审计快照均称「代码尚未实现」。核对
   `internal/presentation/spec.go:92/136` 与 `spec_test.go:81`：实现已在结构校验阶段以
   `PRES-001` 拒绝同 `(entity, kind)` 多条 path-less view，并点名冲突 view id（impl-3）。
   故 `spec/11` §4.2 按「已实现」书写，RFC §13 的过期句同步删除。
2. **GAP-PRESENT-7 顺带闭合**：施工单只点名 §7.2–§7.4，而 §7.4.3（component 折叠）位于
   §7.4 内，一并吸收。对账表 blocking 四行不受影响；README/追溯里注明。
3. **未吸收范围**：RFC §7.0（文档良构性）、§7.1（`views[]`，GAP-PRESENT-5）、§7.5
   （区域 kind，GAP-PRESENT-6）保持 RFC 条款。因此 `spec/11` 章首明写「不覆盖」，避免
   读者误以为 `PRES-001`/`PRES-030`/`PRES-032`/`PRES-058` 的 Condition 全部已迁移。
   `spec/06` 的 `PRES` 行也随之只指向 `spec/11 §5` 并排除分析族——这是 **D7「一个码一个
   规范落点」的已知缺口**，登记在 §6。

## 5. 验收

```bash
# 1) 新章存在且标 Normative
sed -n 1,6p spec/11-presentation-authoring.md
# Status: Normative（cap-audit GAP-PRESENT-1…4；吸收 RFC-0025 §7.2–§7.4）

# 2) RFC §7.2–§7.4 已无条款式 MUST（只剩三处「不再构成第二份 MUST」声明）
awk '/^### 7\.2 /,/^### 7\.5 /' docs/rfcs/RFC-0025-presentation-spec-x6.md | grep -c "MUST"
# 输出应为 3；逐行看只出现在「本节不再构成第二份 MUST」的指针声明里

# 3) 命名空间归属已改
grep -n '^| `PRES` |' spec/06-processing-and-diagnostics.md
# | `PRES` | — | [11-presentation-authoring.md §5](...)（…） | 45 | 1 |

# 4) README 已索引
grep -n '11-presentation-authoring' spec/README.md docs/rfcs/README.md

# 5) 未动 Go / golden
git status --short -- internal/ testdata/ schemas/ templates/ patterns/
# 无输出
```

`PRES` 码表计数（45 active / 1 reserved）与 `internal/diagnostic/codes.go` 均未改；本轮只改
Condition 的**归属指向**，不新增、不删除、不翻转状态。

## 6. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | `spec/06 §5.3.1` 的 `PRES` 行目前不可能做到「一族一落点」：`PRES-033…069` 属分析族、`PRES-030/032/058` 属区域 kind 参数面（RFC-0025 §7.5 未吸收） | impl-49（`spec/12` 收分析族）+ 后续 `spec/11` 扩章或 RFC-0025 §7.5 吸收 |
| R2 | RFC-0025 §7.0/§7.1/§7.5 仍是 RFC 条款，`GAP-PRESENT-5/6` 仍部分闭合 | 未派；不在 blocking 集 |
| R3 | `conformance/extensions/presentation.x6` 仍 `tests: []`（T1–T42 只是清单） | 符合性批；本批禁改 Go/golden |
| R4 | RFC-0025 §10.2 的四项 STALE（`PRES-015`、`PAT-REG-012`、`groups[].interaction`、`presentation_defaults`）未动 | 各自独立裁决 |

## 7. 边界遵守

- 未改 `internal/**`、`testdata/**`、`schemas/**`、`templates/**`、`patterns/**`。
- 未新增/删除诊断号，未改 `codes.go`，未 regen，未 commit。
- 未写 `.workbuddy/memory/**`（工作区内该目录的既有改动与本批无关）。
- 改动文件：`spec/11-presentation-authoring.md`（新建）、`spec/README.md`、
  `spec/01-scope-and-model.md`、`spec/02-kernel.md`、`spec/06-processing-and-diagnostics.md`、
  `docs/rfcs/RFC-0025-presentation-spec-x6.md`、`docs/rfcs/README.md`、
  `reports/cap-audit-index-reconciliation-2026-10-19.md`、`tasks/capability-audit-wave7.md`、
  `PROGRESS.md`、本 closeout。
