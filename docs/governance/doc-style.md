# 中文文档写作与状态规范

> **Doc-status:** living-spec
> **As-of:** 2026-10-21
> **Authority:** yes（仅限「怎么写」。写什么以 `spec/` 为准；术语以 `theory/README.md` §4 为准；文档分类以 `docs/DOC-MAP.md` 为准）

---

## 0. 适用范围与优先级

**适用**：`docs/`、`spec/`、`theory/`、`packages/**/docs`、根目录 `*.md` 的中文正文。

**不适用**：`baselines/**`（生成/对照产物）、`output/**`、`.codebuddy/`、`.workbuddy/`（[DOC-MAP](../DOC-MAP.md) 的 G 类，不进导航）。

**冲突时的优先级**（自上而下）：

1. `spec/` —— 规范正文
2. `docs/rfcs/README.md` + RFC Status —— 规范状态
3. `docs/patterns/README.md` 机器块 + `DefaultRegistry()` —— 实现进度
4. `docs/DOC-MAP.md` —— 分类与导航
5. **本文件** —— 表达与状态写法

本文件不定义任何业务语义。任何表述冲突以第 1 项为准；本文件只管同一份事实**怎么写、写在哪、写几次**。

---

## 1. 四条总则

STE 的精神（读者最坏假设、一词一义、一句一事、禁修辞）在本仓库只能落成四条。每条都对应 [2026-09-10-document-audit.md](2026-09-10-document-audit.md) 里的一次真实事故。该文件是主仓时点快照，其适用范围见文件 §0。

| 编号 | 总则 | 具体要求 | 对应事故 |
|------|------|----------|----------|
| **G1** | 一义一辞 | 一个概念全仓一个中文名。定义只存在于 `theory/README.md` §4；其他文档首次出现写「中文名（`English Term`）」，之后只用中文名 | 同一概念在进度/审查/计划里各叫一个名，被当成三件事 |
| **G2** | 一事一源 | 每类事实只有一个权威文件。其他文档**只链接，不复述**。进度不复述状态，状态不复述规范 | audit §1：*同一事实有多套进度叙事* |
| **G3** | 一句一断 | 一句只做一个判断，判断必须落到 §3 状态词表的某一格 | 「基本完成」「大致可用」 |
| **G4** | 零留白 | 无元话语、无预告、无复述、无修辞 | 开场三段不进入信息 |

**G2 是本仓库的首要矛盾，优先于其余三条。** 写任何一句「已实现 X」之前先问：这句话的权威文件是哪个。若答案是 `docs/patterns/README.md`，则不写结论，只写链接。

---

## 2. 文档头

A/B/D/E 四类文档 MUST 在正文前加引用块头：

```markdown
> **Doc-status:** <§3 五值之一>
> **As-of:** YYYY-MM-DD
> **Authority:** yes|no（<一句话说明权威范围>）
> **Supersedes:** <可选：被取代文档的相对路径>
```

规则：

- `As-of` MUST 是事实截止日，不是写作日。
- `Authority: yes` MUST 带范围说明，禁止裸 `yes`。
- D 类快照头部冻结：过期时新建文件，不改旧文件头部。
- `Supersedes` 与 `Doc-status: superseded` 必须成对出现。

---

## 3. 状态词表（封闭集）

`Doc-status` 只能取五值，不得自造：

| 值 | 含义 | 活文档 |
|------|------|--------|
| `living-spec` | 持续维护的规范或索引 | 是 |
| `snapshot` | 某时点结论，冻结 | 否 |
| `plan` | 执行计划 | 是 |
| `completed-plan` | 已执行完，冻结为历史记录 | 否 |
| `superseded` | 已被取代，顶部 MUST 给取代者链接 | 否 |

**能力/实现状态**在表格中只能取四值：

`已实现` / `部分` / `未实现` / `已否定`

**与 Pattern 契约的 `Status:` 区分**：`docs/patterns/*.md` 头部另有 `Status:`（`specified-draft`、`specified-core` 等），它表示**规范成熟度**，不受本五值约束。`Doc-status` 只描述文档生命周期。两者同处文件头部时 MUST 分块呈现，MUST NOT 合并成一行。

`部分` MUST 在同格或紧接一句写明「哪部分做、哪部分没做」；只写「部分」不合格。`已否定` MUST 给出 RFC 或裁决出处。

**禁用词**（出现即违规）：基本完成、大致可用、基本一致、初步实现、未来会、后续支持、暂时、大概、应该是、差不多。

---

## 4. 句式规则

七条。每条都能在 code review 中一句话判定。

| 编号 | 规则 | 依据 |
|------|------|------|
| **S1** | 拆名词化动词：「对参数进行修改」→「修改参数」 | 唯一有外部权威的中文规则：余光中《怎样改进英式中文？》1987，引 Barzun/Trilling 的 weak verb。收益「约 18% token」的出处状态见 §9 |
| **S2** | 一句 ≤ 2 个分句 | 本项目设定，非通用标准 |
| **S3** | 并列 ≥ 3 项用表格；表格达 5 列 × 4 行后优先于段落 | 本项目设定；收益「约 11% token」的出处状态见 §9 |
| **S4** | 条件-结论写 `若…则…`，技术判断句不省主语 | 项目工程约定。与 STE 显式化一致，但与汉语散文习惯相反，仅限技术判断句 |
| **S5** | 引用 MUST 用相对路径 + 章节锚或 `file:line`；MUST NOT 指向 `output/`、`.workbuddy/`、`.codebuddy/memory/` | G 类不进导航 |
| **S6** | 手写的状态表/参数表 MUST 在表头标注对齐对象与 `As-of` | 防 audit §7「冲突清单」重演 |
| **S7** | 中文正文用全角标点；标识符、路径、命令、参数用半角并加反引号 | 统一视觉与检索 |

S2/S3 是阈值而非共识。若与存量文档冲突，改本文件，不改存量文档。

---

## 5. 各类型最小骨架

| 类型 | 必填头 | 必填节（顺序固定） | 禁止出现 |
|------|--------|--------------------|----------|
| **A** 规范真相（`spec/`） | Doc-status + Authority | 按 `spec/README.md` 目录约定 | 教程口吻；进度数字 |
| **RFC**（`docs/rfcs/`） | Doc-status + Authority | `spec/08-versioning-and-evolution.md` §4.2 九节，一个不少 | 无 Corpus evidence；只有单一方案的 Alternatives |
| **B** 语义契约（`docs/patterns/*.md`） | Doc-status + Authority | 语义定义 → 参与实体 → 参数 → 组合约束 → 反例 | 实现进度、注册状态、审查日期 |
| **D** 快照审查 | Doc-status: snapshot + As-of | 执行摘要 → 逐项裁决 → 冲突清单 → 仍开放项 | 修改旧结论；未标时点的断言 |
| **E** 执行计划 | Doc-status: plan | 目标 → 范围与非目标 → 批次 → 验收 → 回滚 | 复述规范条文；把 checklist 提升为全局 TODO |
| **治理**（`docs/governance/`） | Doc-status + As-of + Authority | 见 §2 | 与 DOC-MAP 八类冲突的新分类 |

B 类只写目标语义。「已注册 / 已接线 / 已实现」属于 A 类或 `docs/patterns/README.md`，MUST NOT 出现在 B 类。

---

## 6. 术语纪律

定义唯一来源是 `theory/README.md` §4（Canonical Vocabulary）。本文件不复制该表，也不新增术语；增改术语 MUST 改 §4。

以下写法 MUST NOT 出现：

| 禁用写法 | 应当写 | 依据 |
|----------|--------|------|
| Domain Model（作为独立顶层层） | Business Model | `ARCHITECTURE.md` 术语段 |
| i18n Pattern | i18n 不是 Pattern | audit §2 / RFC-0007：已否定 |
| 自由 workflow 图进 BIR | approval + lifecycle | audit §2 / RFC-0004：已否定 |
| registry 参数 `source_entity`、`derive_action` | `from`、`action`、`preserve` | audit §3：Go 为权威，registry 为草案漂移 |

---

## 7. 可机械校验项

以下五条不需要人工判断，按落地优先级排列：

1. A/B/D/E 类文档缺 §2 头部字段。
2. `Doc-status` 取值不在 §3 五值内。
3. 正文出现 §3 禁用词或 §6 禁用写法。
4. S1 黑名单：`进行 + 名词`、`作出 + 名词`、`予以`、`加以`、`对…实施`。
5. S5 违规链接：指向 `output/`、`.workbuddy/`、`.codebuddy/memory/`。

S2/S3/S4/S6 不进自动化，留 code review。

**自指豁免**：第 3、4 条会把本文件的规则定义段判为违规。实现时 MUST 提供豁免机制（行内 `<!-- lint:ignore -->` 或 `docs/governance/doc-style.md` 整文件豁免），否则 lint 首跑即红。

**实现位置**：`scripts/doc-style-lint.py`。存量违规记入 `docs/governance/doc-style-baseline.txt`，计数超过基线的才返回非零退出码。分类由 [DOC-MAP](../DOC-MAP.md) §3 机器块决定，脚本不解析 DOC-MAP 的散文表格。

**规则有效性**：`scripts/doc-style-lint-probe.py` 为 R1–R5、基线棘轮与两级豁免各构造一条已知违规，断言脚本变红（豁免项断言放行）。只跑校验不报错不构成规则有效的证据。

---

## 8. 迁移

- 存量文档不重写。本文件只在新写或大改（≥ 30% 行变更）时适用。
- 存量缺头部的 A/D/E 类文档，补头部即可，不动正文。
- 存量补头部时 `As-of` 取该文件最后一次提交日（`git log -1 --date=short --format=%ad -- <path>`），MUST NOT 取回填当日：回填日不是事实截止日，写进去等于伪造「内容在那天被复核过」。
- 已冻结的 D 类（`docs/审查-*`、`pattern-review*`、`progress-*`）MUST NOT 回填，避免制造新的时点混淆。
- 与 [DOC-MAP](../DOC-MAP.md) 不冲突：DOC-MAP 管**归哪类**，本文件管**每类怎么写**。

---

## 9. 待补证据

下表两项是 S1、S3 的收益数字。它们在仓库内没有可复现记录，MUST NOT 作为对外证据引用，也不得据此推翻或支持某条改写建议。

| 项 | 现状 | 收口判据 |
|------|------|----------|
| S1「约 18% token」 | 无取样集与计数脚本，来源不可复核 | 给出取样文档集 + 改写前后 token 计数脚本；做不到则删除该数字 |
| S3「约 11% token」 | 同上 | 同上 |

