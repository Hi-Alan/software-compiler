# sc-mini 迁移能力 ↔ RFC/spec 对照审计 · 共用审查简报（BRIEF）

> 生成时间：2026-10-19 · 审计代号：`sc-mini-capability-audit-2026-10-19`
> 每个能力域由**独立 subagent** 审查，产出**独立文件**（见 §6），供第三方逐份确认。
> 本 BRIEF 是所有审查者的唯一共同准绳：**方向、判据、分类、证据口径、输出结构一律照此执行**，否则跨份结论会互相矛盾、无法汇总。

---

## 1. 审计目标（唯一目标）

从**已迁移的能力**出发，而不是从 RFC 出发，回答两个问题：

> **(Q1) 冲突**：本次整合从 sc-mini 迁入本仓库的功能/特性/能力，其**当前代码实际行为**是否与 `spec/` 正文或 `docs/rfcs/` 的规范性陈述相矛盾？
> **(Q2) 规范空白**：哪些已迁入的能力**没有任何 RFC 或 spec 条款为其立法**（只有 planning 报告、registry yaml 注释或 Go 代码在充当事实来源），因而**应当新写或补足**规范？

方向是 **code → document**。这与 [`rfc-audit-2026-10-18`](../rfc-audit-2026-10-18/HANDOFF.md)（document → 表达力）**互补而不重叠**，见 §5 边界条款。

---

## 2. 事实来源与权威顺序

| 问题 | 权威来源 |
|---|---|
| 「现在实际是什么」 | 本仓库 `WT` 当前源码（含 `patterns/registry/*.yaml`、`templates/*/target.yaml`、`conformance/`、`packages/`）；必要时回查 sc-mini 原实现 `/Users/edo/Projects/sc-mini`（**只读**，⛔ 禁止任何写操作） |
| 「应当是什么」 | 权威顺序按 [spec/README.md](../../../../spec/README.md) §1.1：**Level Profile（`spec/level-1-profile.md` / `spec/level-2-profile.md`）→ `spec/` 正文 → 被 Profile 纳入的 accepted RFC** |
| 「已裁定，不得重开」 | `docs/planning/integrate-sc-mini/DECISION-JOURNAL.md`（D-1…D-46）、`00-decisions.md`、`docs/rfcs/README.md` 的「规范落点台账」 |

判读规则：

- owner 已裁定的**方向**（例如「`storage.i18n` 无 target 声明是已知阻塞」「O3/WIRE-014 按 D-32 不做」「T2 24 条按 D-39 冻结」「BIR-033/034/035 按 D-39 暂不迁移」）**不得重开为冲突**。若认为裁定本身造成立法空白，写入 `spec_gaps`，标注「不推翻裁定，只登记空白」。
- 「代码尚未实现某 RFC 的 accepted 条款」= **实现缺口**，不是冲突；归入 `stale_or_unimplemented`，并注明该 RFC 在台账里的落点标记（双源待收口 / accepted 未吸收 / Profile 外）。
- 「代码行为与 spec/RFC 的 MUST 相互矛盾，且无裁定记录覆盖该矛盾」= **CONFLICT**，这是 Q1 要找的东西。

---

## 3. 分类（四类，每条结论只能落一类）

| 代号 | 判定条件 | 对应目标 |
|---|---|---|
| `CONF` | 代码在作者可达路径上的实际行为，与 `spec/` 或 accepted RFC 的一条**规范性陈述**相反；且该矛盾未被 DECISION-JOURNAL 裁定消解 | Q1 |
| `GAP` | 能力已迁入且**作者可声明/可产出**，但 `spec/` 正文与 `docs/rfcs/` 均无条款定义它（唯一来源是 planning 报告、registry 注释或 Go 实现） | Q2 |
| `STALE` | `spec/`/RFC 仍写着**已被迁移实现改掉或废弃**的形态（文档在立法一个不存在的东西），或 accepted RFC 的关键条款从未进入任何落点 | Q2（补写/勘误） |
| `OK` | 相符，已核 | 无缺口，只记数量与抽查证据 |

**严重度**（`CONF`/`GAP` 必填）：
- `blocking` = 上游模型/产物的真值由代码单方面决定，符合性无法声称（含「同一条 MUST 有两份且已漂移」）；
- `major` = 有规范但口径不完整，作者/消费方可合法地写出两种解读；
- `minor` = 措辞、命名、章节归属问题。

---

## 4. 审查方法（每个 agent 按此顺序取证，禁止跳步）

1. **先立清单**：在指定文件域内枚举**该域实际存在的能力面**（作者可声明的键、可产生的产物、可抛出的诊断、target 词汇项、运行时行为）。以源码符号为准，⛔ 以报告标题或旧清单为准。
2. **回查来源**：对每条能力，判断它来自 sc-mini（对照 `/Users/edo/Projects/sc-mini`）还是父项目原生。审计只关心**迁入的能力**；父项目原生能力仅在它与迁入能力撞车时记录。
3. **找立法**：`grep -rn` 该能力的作者面键名 / 诊断码 / 产物名，在 `spec/`、`docs/rfcs/`、`spec/level-*-profile.md`、`docs/patterns/`、`patterns/registry/` 中定位条款。**没命中就是 `GAP` 的第一手证据**，命中但要对照行为才能判 `CONF`/`STALE`。
4. **读原文**：判 `CONF` 前必须读到规范陈述的原句（给文件+行号或引用原句），⛔ 凭记忆、凭 planning 报告结论或凭 `rfc-audit-2026-10-18` 的结论判定。
5. **核裁定**：每条 `CONF` 必须查 DECISION-JOURNAL 是否已裁定；已裁定的降级为 `OK` 或转 `GAP`/`STALE`，并在说明里写出裁定号。
6. **给立法建议**：每条 `GAP`/`STALE` 必须指出**该写在哪**（现有 RFC 的哪一节 / 现有 spec 的哪一章 / 需要新 RFC，给出建议标题与序号 `RFC-00NN`），以及该条款要覆盖的最小 MUST 集合。不要泛泛「应补充文档」。

**取证纪律**：每个论断给 `文件:行号` 或符号名（行号会漂移，**符号名必填**）。无法定位到源码或原文的论断一律删除，不要保留为「疑似」。

---

## 5. 边界条款（防重复、防互斥矛盾）

- ⛔ **不重开已裁事项**：见 §2 第三行。
- ⛔ **不做表达力审计**：不回答「RFC 能否描述现实企业需求」，那是 `rfc-audit-2026-10-18` 的题目。本审计只回答「代码与文档是否矛盾」「文档是否缺位」。
- ⛔ **不修改任何被审对象**：只允许创建/覆盖自己这一份输出文件。禁止改 RFC、spec、pattern、registry、corpus、模板、Go 代码与他人报告。
- ⛔ **不跑全量 `targets.x6`**（本机会 OOM，见 PROGRESS §0）；需要运行证据时只跑与本合同域相关的窄检查，跑不动就标注「未实跑，静态取证」。
- ✅ **可交叉引用** `rfc-audit-2026-10-18` 的 `CONF-*` 编号，但必须**独立取证**后才写入，写时标 `ref: rfc-audit/CONF-xxx`，并注明本条的差集（文档侧矛盾 vs 代码侧矛盾）。
- ✅ **跨域归属**：一条现象只写进**主责域**的报告；确需他域配合时写入 `cross_domain_pointers`，不重复立案。判据：该现象的**立法落点在哪个域**就归哪个域。

---

## 6. 输出文件与结构（严格照此）

写入：`docs/planning/integrate-sc-mini/reports/sc-mini-capability-audit-2026-10-19/CAP-<域代号>-review.md`。

文件开头必须是 YAML front matter（供程序汇总）：

```yaml
---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-<代号>
title: <域名>
scope_files: [internal/xxx, patterns/registry/yyy.yaml, ...]
capabilities_enumerated: <n>
verdict: conforms | conforms-with-gaps | conflicts-and-gaps | unlegislated
counts: {CONF: n, GAP: n, STALE: n, OK: n}
blocking: [<ID 列表，无则空>]
decisions_checked: [D-xx, ...]
spec_checked: [spec/xx-yyy.md#section, spec/level-2-profile.md, ...]
rfcs_checked: [RFC-00NN, ADR-0001, ...]
scmini_source_confirmed: high | medium | low   # 是否真的回查过 /Users/edo/Projects/sc-mini
evidence_confidence: high | medium | low
---
```

正文五节，总长 **130–220 行**（超出删冗余，不删证据）：

1. `## 1. 一句话结论` —— Q1、Q2 各一句。
2. `## 2. 能力清单与立法映射` —— 表格：能力 | 作者面键/产物/诊断 | 来源（sc-mini 迁入 / 父项目原生 / 迁入后重设计）| 立法落点（spec 章节 / RFC 节 / **无**）| 判定（`CONF`/`GAP`/`STALE`/`OK`）。**必须覆盖该域全部能力面**，这是 Q2 的主产物。
3. `## 3. 冲突逐条`（Q1）—— 每条：`CONF-<域>-<序>` | 严重度 | 代码事实（文件:行 + 符号）| 规范原句（文件:行 + 引用）| 为何不是已裁定 | 收敛方向（改代码还是改文档，按四条内核判：一份定义优先）。
4. `## 4. 规范空白与勘误逐条`（Q2）—— 每条：`GAP-<域>-<序>` / `STALE-<域>-<序>` | 严重度 | 缺什么 | 该写在哪（RFC/spec 章节 + 建议新 RFC 标题）| 要覆盖的最小 MUST 集合（3–6 条，用 必须/禁止/应当）。
5. `## 5. 未取证与残余不确定性` —— 明确列出没跑的检查、没读完的文件、判据薄弱的条目。

结尾加一行：`<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->`

写作约定沿用 [spec/00-conventions.md](../../../../spec/00-conventions.md)：中文表述；规范词用 必须/禁止/应当/可以；禁止 `TBD`/`待补充`；示意 DSL 必须标「示意」。
