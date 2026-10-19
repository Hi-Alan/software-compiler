# RFC 生产表达力审计 · 交付与交接（2026-10-18）

> 目录：`reports/rfc-audit-2026-10-18/`
> 性质：**纯审查**，未改动任何 RFC / spec / registry / pattern 正文。
> 状态：26 份已于 2026-10-18 复核轮逐份第三方核实并就地纠正，结论见 `VERIFICATION-ROUND.md`、各份末尾 `## 6. 第三方复核记录`。

## 1. 做了什么

以「面向生产、能否灵活且完整地表达现实需求（常用需求快速清晰 + 个性化需求可扩充）」为目标，
对 `docs/rfcs/` 下**全部 26 份文件**（RFC-0001…0023 共 23 份、两份修订/决策伴随件、ADR-0001）逐份审查。

- 共同准绳：`BRIEF.md`（四条内核作破僵判据；六维评分 D1–D6；五节固定结构；反矛盾条款）。
- 独立性：每份 RFC 由**独立 subagent** 完成，产出**独立文件** `RFC-<编号>-review.md`（ADR 为 `ADR-0001-review.md`），
  每份带 YAML front matter（verdict / scores / blocking_gaps / cross_cutting_claims / owner_escalations）。
- 取证要求：每份必须回查 `corpus/systems/*.md`（≥2 份该 RFC 未引用的系统）、`spec/`、`docs/patterns/`、`patterns/registry/`。

## 2. 结果分布（见 `INDEX.md`）

| 项 | 数 |
|---|---|
| 审查对象 | 26 份，逐份一文件 |
| verdict | pass 0 · pass-with-gaps 15 · not-expressive 7 · conflicts 4 |
| blocking 缺口 | 63（复核轮由 67 重算：0013 −1、0015 −2、0016 −1） |
| 跨报告冲突条目 | 115（核实 92 · 驳回 7 · 需 owner 42） |
| 归口后未裁定项 | 0 |

需 owner 的 42 条已合并为 29 项决策（`OWNER-DECISIONS.md`，其中 blocking 21）。

## 3. 三条主线卡点

1. **一份定义失守**：同一条 MUST 在 `spec/`、`patterns/registry/*.yaml`、RFC §6 各存一份且已漂移
   （数值存储刻度 decimal vs bigint、`delete_behavior` 取值、`via` 五义、CAP/ACT 诊断码号位、生命周期钉子解析目标）。
2. **accepted ≠ 可用**：多份 RFC 标 accepted 却「未吸收进 spec 正文」或「在 Level Profile 之外」，
   现行法律里没有该能力，投产方无法声称符合（RFC-0009、0019、0020、0022 尤甚）。
3. **修订件未回写本体**：RFC-0020 归属环修订件已按 owner 裁定落地（`b18c741`），
   本体 §4.1/§11 未同步，同一 ownership 判定三份互斥真值；RFC-0021 决策材料把目标定成「RC-02 翻绿」，
   累计能力边界从未进入选项。

## 4. 新会话怎么接

1. 读 `reports/rfc-audit-2026-10-18/INDEX.md`（总览表 + 投产四档 + 系统性主题 + Top 16 缺口榜）。
2. 拍板顺序看 `OWNER-DECISIONS.md` 的 Top 5（先解「同一条规则三处各存一份」的归属与批次）。
3. 需要逐条证据时，按 `CONF-*` / `GAP-*` 编号回到对应 `CONFLICTS-{types,permission,actions}.md` 与单份 review。
4. 审计自身的局限与残余口径差见 `CONCLUSION-CHECK.md`（含 `RFC-0022-review.md:166` 的「四义」漂移实例）。
5. 该批报告已于 2026-10-18 复核轮过第三方逐份核实：26 份逐份判定与纠正（661 条目 / 275 处纠正）、
   blocking 由 67 重算为 63、7 类系统性缺陷与 4 处结论级改动见 `VERIFICATION-ROUND.md`；
   每份报告末尾的 `## 6. 第三方复核记录` 是该份的逐条判定与处置。**引用报告结论前先看这一节**——
   被降级/被证伪的条目在原处已改写，但 `INDEX.md` Top 16 榜位保留原排位存证（带 `⚠️ 复核轮已降为…` 注）。

<!-- verified-aggregates: verify-g3 2026-10-18 -->
