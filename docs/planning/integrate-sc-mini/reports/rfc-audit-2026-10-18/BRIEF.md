# RFC 生产表达力审计 · 共用审查简报（BRIEF）

> 生成时间：2026-10-18 · 审计代号：`rfc-audit-2026-10-18`
> 每个 RFC 由**独立 subagent** 审查，产出**独立文件**（见 §5），供第三方逐份确认。
> 本 BRIEF 是所有审查者的唯一共同准绳：**判据、术语、评分口径、输出结构一律照此执行**，否则跨份结论会互相矛盾。

---

## 1. 审计目标（唯一目标）

以**面向生产**为立场，回答一个问题：

> 这份 RFC 所定义的表达能力，能否**灵活且完整**地描述现实世界企业需求？
> 具体是两半：
> - **常用需求**：能否「快速、简单、清晰」地写出来（默认路径够不够用、样板是否少、意图是否一望即知）；
> - **个性化需求**：能否在不破坏模型的前提下**被扩充表达**（受控扩展点是否存在、是否有唯一落点）。

审计**不是**代码评审、不是实现进度统计、不是排版校对。核心产物是**表达力缺口（expressiveness gap）清单**。

---

## 2. 四条内核（仅作打破僵持的判据，不做完整价值排序）

| 内核 | 判定用途 |
|---|---|
| **业务优先于技术** | 两条路都能实现时，选更贴业务语义、技术泄漏更少的那条。框架词法/存储细节/宿主语言类型出现在上游模型 = 扣分项。 |
| **一份定义**（One Source of Truth） | 同一语义出现第二份定义/第二份真值（RFC 与 spec、RFC 与 registry、RFC 与另一 RFC 各写一套）→ **默认判错**，结论要指向收敛，不主张并存。 |
| **双 IR 互不污染** | 任何「顺手把框架/target 词法写进 BIR/上游」的做法一律否。 |
| **代码是产物，不是设计核心** | 优先建议改数据/模板/词汇表/registry，而不是新增编译逻辑分支。建议里出现「在编译器里加 if」必须给出为何无法用声明层表达的论证。 |

---

## 3. 审查方法（每个 agent 都按此顺序取证）

1. **通读被审 RFC 全文**（含 §6 规范草案、§7 未定项、附录）。
2. **核对语料证据**：RFC 引用的 `corpus/systems/*.md` 条目必须回查原文件；再主动补查**至少 2 个 RFC 未引用的系统清点**，看是否存在该 RFC 无法表达的机制（这是缺口的第一手来源，禁止凭空想象需求）。
3. **核对规范落点**：`spec/` 对应章节（权威顺序：Level Profile → `spec/` 正文 → 被 Profile 纳入的 accepted RFC）与 `docs/patterns/<name>.md`、`patterns/registry/<name>.yaml`。
4. **核对相邻 RFC**：与被审 RFC 共享术语/边界的其他 RFC（至少 2 份），把发现的**不一致点写进 front matter 的 `cross_cutting_claims`**，不要自行裁决谁对。
5. **避开已裁定事项**：先扫 `docs/planning/integrate-sc-mini/DECISION-JOURNAL.md`、`00-decision-*.md`、`docs/rfcs/README.md` 的状态与落点台账。已由 owner 裁定的结论**不得重开**；若认为裁定本身有表达力风险，写进 `owner_escalations`，标注「不推翻裁定，只提风险」。
6. **每个缺口必须落成一个具体业务场景**：谁、在什么系统、要表达什么规则、当前 RFC 写不出来或写出来很别扭。给出 corpus 出处或行业通用实践出处。

---

## 4. 评分口径（六维，各 1–5 分，必须给证据行号）

| 维度 | 5 分含义 | 1 分含义 |
|---|---|---|
| **D1 常用需求覆盖** | 语料中该域的高频需求全部有默认路径，且默认参数即可用 | 高频需求需绕过 RFC 或落到编译逻辑特例 |
| **D2 表达简洁度** | 典型场景 ≤5 行声明、无重复样板 | 同一意图多处重复声明、必要字段淹没语义 |
| **D3 个性化扩展力** | 有明确受控扩展点（declared function/service、registry 词条、projection 覆盖），且扩展不改内核 | 个性化需求只能等下一版 RFC |
| **D4 一份定义** | 与 spec/registry/相邻 RFC 无重复定义 | 存在 ≥2 处真值且口径不同 |
| **D5 双 IR 纯净 / 技术泄漏** | 上游零框架词法 | 类型/存储/路由细节渗入上游 |
| **D6 失败可见性** | 无法表达/冲突/降级路径有确定诊断与规格里写死 | 缺口静默退化为「实现自己决定」 |

分数是**定位工具，不是结论**；结论以 §6 的缺口清单为准。

---

## 5. 输出文件与结构（严格照此）

写入：`docs/planning/integrate-sc-mini/reports/rfc-audit-2026-10-18/RFC-<编号>-review.md`（ADR 写 `ADR-0001-review.md`）。
**只允许创建/覆盖自己这一份文件**；禁止修改 RFC、spec、pattern、registry、corpus 或他人报告。

文件开头必须是 YAML front matter（供程序汇总跨份矛盾）：

```yaml
---
audit: rfc-audit-2026-10-18
rfc: RFC-00NN
title: <原样标题>
status_in_index: <docs/rfcs/README.md 登记的状态>
verdict: pass | pass-with-gaps | not-expressive | conflicts
scores: {D1: n, D2: n, D3: n, D4: n, D5: n, D6: n}
blocking_gaps: [<GAP-ID 列表，无则空>]
corpus_checked: [corpus/systems/xxx.md, ...]
spec_checked: [spec/xx-yyy.md#section, ...]
cross_cutting_claims:
  - with: RFC-00MM | spec/... | patterns/registry/...
    topic: <共享术语或边界>
    this_rfc_says: <一句原话或行号>
    other_says: <一句原话或行号>
    kind: duplicate-definition | terminology-drift | boundary-overlap | ordering-conflict
owner_escalations:
  - <需第三方/owner 拍板的问题，含为何不能自决>
evidence_confidence: high | medium | low
---
```

正文五节，总长 **120–200 行**（超出则删冗余，不删证据）：

1. `## 1. 一句话结论` —— 能否投产、卡在哪。
2. `## 2. 常用需求走一遍` —— 挑 3 个该域高频场景，逐个给出「按 RFC 怎么写」的最小声明（代码块）+ 是否顺畅；不顺处即缺口。
3. `## 3. 个性化需求走一遍` —— 挑 2 个语料里的偏门机制（必须是真实清点过的条目），说明能否用扩展点表达、落点在哪。
4. `## 4. 缺口清单` —— 每条：`GAP-<RFC编号>-<序号>` | 严重度（blocking / major / minor）| 业务场景 | 现状为何不行（行号）| 四条内核下建议的收敛方向（改数据/模板/词汇表优先）| 影响的 spec/pattern/registry 文件。
5. `## 5. 与相邻 RFC 的关系` —— 只陈述 §5 front matter 里登记的交叠点，**不裁决**。

写作约定沿用 [spec/00-conventions.md](../../../../../spec/00-conventions.md)：中文表述，规范词用 必须/禁止/应当/可以；禁止 `TBD`/`待补充`；每个论断给文件+行号证据。**不要把示例 DSL 写成真实语法时须标「示意」**。

---

## 6. 反矛盾条款（所有 agent 必须遵守）

- 术语按 `spec/00-conventions.md` §3.2 与 `theory/README.md` §4 为准；与被审 RFC 用词不同时，**记录差异**而不是自创第三套词。
- 判 `conflicts` 之前，必须已经读到对方原文行号；仅凭记忆或旧报告推断 = 无效。
- 同一现象在六维里只归一个主维度，避免跨份口径漂移。
- 严重度定义：**blocking** = 该域生产场景无法表达或语义有二义真值；**major** = 能表达但样板/泄漏明显；**minor** = 打磨项。
- 结尾 `## 5` 之后加一行：`<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->`
