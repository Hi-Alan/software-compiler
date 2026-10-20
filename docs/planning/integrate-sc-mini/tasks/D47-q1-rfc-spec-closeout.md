# D-47 Q1：RFC + spec 文本收口 — 施工单

- **日期**：2026-10-19
- **权威**：`DECISION-JOURNAL.md` **D-47**；细则 `reports/DECISION-2026-10-19-rfc-audit-owner-recs.md`
- **性质**：**纯文本批**（`docs/rfcs/**` + `spec/**`）。⛔ 不改 Go、registry、templates、conformance、golden；⛔ 不写 `.workbuddy/memory/**`；⛔ 不跑全量 `targets.x6` / conformance 聚合。
- **验收状态**：**已验收（Cursor lead，2026-10-19）** — 证据 [`reports/D47-q1-acceptance-cursor-lead.md`](../reports/D47-q1-acceptance-cursor-lead.md)、WB [`reports/D47-q1-closeout.md`](../reports/D47-q1-closeout.md)；轮询 [`D47-q1-watch.log`](../reports/D47-q1-watch.log) 双次 PASS。已 commit **`1cd9bf8`**（施工当时 WB 约束为不 commit，owner 后续指示落盘）。
- **cwd**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- **编排角色**：WorkBuddy 主会话。顺序：**WP1 自己做** → **WP2–WP5 派 4 个 subagent 并行** → **主会话独自回写 `docs/rfcs/README.md` 落点表** → 写 `reports/D47-q1-closeout.md`。

---

## 0. 全局纪律（每个 subagent 必读）

1. **双源 RFC**：Normative 已在 `spec/` 的，RFC §6（或 Normative Text）改为 Informative 摘要 + 指针「已落地，见 spec/…」。⛔ 不得仅把 RFC status 改为 `implemented` 而不核对 spec 正文。
2. **未吸收 / Future L3**：`spec/05` 表头仍是 Future Level 3。写入 CAP/ACT、0020 环表、0019 字段闭集时 MUST 注明「非当前 Level Profile 符合性要求」。
3. **Profile 外**（如 RFC-0009 sharing）：不写入 `spec/level-2-profile.md` 纳入条款；只写 README 对外口径。
4. **Q5 本代不开**：deny/except/revoke、临时到期、按组共享 — 必须在 spec 或 appendix-b 登记「当前不可表达」，⛔ 不得写 Expand 执行或第四槽。
5. **Q3 / 实现**：不改 `templates/*/target.yaml` 的 `cel_types`；不改编译器。
6. **码表**：从 `internal/diagnostic/codes.go` **只读** Meaning 抄入 `spec/05` §5；⛔ 不开新号位、不改 Go。
7. **禁止循环**：同一文件编辑失败两次无新证据 ⇒ 停止该条，记入 closeout「未完成」。
8. **README 落点表**：仅**编排者**在 WP2–5 全部完成后更新「规范落点台账」表的「规范落点」列；WP2–5 **不得**改 `docs/rfcs/README.md`（WP1 可改 Authoring / 口径段，但**不**填最终落点列）。

---

## WP1｜台账与闸门（编排者自己做，WP2 前完成）

**独占文件**

- `docs/rfcs/README.md`（只改「规范落点台账」**定义段**、**Authoring / 伴随文档**段；⛔ 本步不改 Index 表各行「规范落点」列的最终值）
- `spec/00-conventions.md`
- `spec/08-versioning-and-evolution.md`（若需一句 cross-ref，最小改动）
- `spec/appendix-b-open-decisions.md`

**必做内容**

1. **三种台账口径 + 第四档**（D-47 Q1 / 审计 D-05），写入 `docs/rfcs/README.md`「规范落点台账」：
   - **双源，待收口** → 对外：以 `spec/` 正文为准；RFC §6 为决策档案，不得与 spec 并列作第二份 MUST。
   - **accepted 未吸收** → 不得声称符合该 RFC 的 Normative；实现超范围视为实验/超前产物。
   - **Profile 外** → 不得增加当前 Level Profile 符合性要求（引 `spec/README.md` §1.1）。
   - **伴随文档（第四档）** → informative；结论仅作裁决输入；**裁决落地以本体勘误回写为完成标志**（扩展现有 Authoring 节）。
2. **伴随文档双闸门**（D-29）：在 `docs/rfcs/README.md` Authoring 追加：
   - **时序**：材料只列未开工选项；已落代码的选项 MUST 标「追认项」+ 提交号。
   - **完备性**：每问选项表 SHOULD 含「spec 落点 / 诊断 / registry」三列；末尾 SHOULD 有「已知不可表达」清单。
3. **`via` 词条**（D-19）：在 `spec/00-conventions.md` §3.2 表新增 **`via`** 行：登记处为本表；五义计数锁定；关系链分析形状见 RFC-0022 ViaChain；权限/报表/export 各义 MUST 引用本词条而非自立词表（一句，细节由 WP5 补 RFC 指针）。
4. **D-17 defer**：在 `spec/appendix-b-open-decisions.md` 为 **锁账/结账截止**、**posting vs effective 双日期**、**exchange_rate_policy 声明位** 各补一行显式 defer（pending，不闭合 G14 本体）。
5. **不可表达登记（Q5 三型）**：在 `spec/appendix-b-open-decisions.md` 或 `spec/03-patterns.md` 合适处新增小节「当前不可表达（D-47 Q5）」：按记录例外、临时授权到期、按组共享 — 本代无 Expand 落点。

**完成定义**：上述 5 项在文件中可 grep 到关键词（「第四档」「双闸门」「via」「D-47 Q5」）。

---

## WP2｜类型 / Kernel（subagent A）

**独占文件**

- `spec/02-kernel.md`
- `spec/level-2-profile.md`（**只加注**；⛔ 不得改 0.4 money/quantity = bigint 的 MUST）
- `docs/rfcs/RFC-0015-field-type-system.md`
- `docs/rfcs/RFC-0017-unit-conversion.md`
- `docs/rfcs/RFC-0023-bir-temporal-types.md`

**必做**

1. **Q2 A′**：在 `spec/02-kernel.md` §2.4 或新 Informative 注：新类型默认原则 — Kernel/Profile 定语义与量纲；**物理列类型由 target manifest 声明**；**例外**：Level 2 Profile 已指定 BIR 0.4 的 `money`/`quantity` 为 bigint 刻度（引用 level-2-profile），本条不得回退。
2. **D-23 准入契约**：同节或 appendix 指针 — 新 Kernel 类型须：单处词条、语料/出处、诊断、target 映射、批次排队。
3. **D-15**：平台记账时区本代 **UTC only**（一句 MUST/SHOULD 在 spec 或 0023 informative）。
4. **D-04**：`standard` vs `to_base==1` 最小成员一句注（0017 方向，不扩字段级 rounding）。
5. **账本桶 decimal + units**（D-02）：informative 注 — 无单位桶字段可用 decimal；有单位量纲走 quantity + units 表或显式 defer 交互。
6. **RFC §6 → 指针**：0015、0017、0023 的 Normative Text 改为「见 spec/02-kernel、level-2-profile、…」摘要。

**⛔ 禁止**：改 `docs/rfcs/README.md` 落点列；改 templates。

---

## WP3｜权限 / 0020（subagent B）

**独占文件**

- `spec/03-patterns.md`
- `docs/rfcs/RFC-0001-permission-composition-algebra.md`
- `docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md`
- `docs/rfcs/RFC-0005-relation-ownership-strength.md`
- `docs/rfcs/RFC-0009-instance-sharing-permission.md`
- `docs/rfcs/RFC-0012-permission-predicate-subset.md`
- `docs/rfcs/RFC-0020-action-contract.md`
- `docs/rfcs/RFC-0020-revision-ownership-ring.md`

**必做**

1. **0001/0002/0005 §6** 改指针至 `spec/03-patterns.md` 对应节。
2. **0009**：正文或 README 引用的口径 — Profile 外，不得升 Level 2 MUST。
3. **`spec/03-patterns.md`**：`current_user.managed_orgs` 等示例块标 **Informative**；重申 Profile `{id, roles}` 为现行封闭集（引 level-2-profile）。
4. **RFC-0020 勘误节**（D-28 / Q4）：ownership 身份校验失败 → **403** / authorization ring；与 `b18c741` 一致；§11 环表与 Profile 的 **OR grant + 合取收紧** 对齐（不写第四 object 槽）。
5. **RFC-0020-revision-ownership-ring.md**：状态改为「已裁并回写本体勘误（方案 A，403）」；顶部删除「待 owner 裁决」。
6. **0012**：draft 仍保持；加一句「扩展属性须 Profile 演进，不得以 draft 自立 MUST」。

**⛔ 禁止**：开 deny/except/revoke 执行；改 README 落点列。

---

## WP4｜动作 / 0021（subagent C）

**独占文件**

- `spec/05-actions-and-capabilities.md`
- `spec/04-expressions.md`
- `docs/rfcs/RFC-0019-declared-service-export.md`
- `docs/rfcs/RFC-0021-accumulating-effect.md`
- `docs/rfcs/RFC-0021-decision-brief.md`

**必做**

1. **`spec/05` §5**：按 `internal/diagnostic/codes.go` 更新 **CAP-001..007**（及 ACT-001/002 若 spec 已有表）的 Meaning；保留 Status 说明（008–010 reserved）。章首重申 Future Level 3 / 非现行 Profile MUST。
2. **0019 字段闭集**（D-10）：informative 形状 — `usable_in: {action_effect}` 闭集、与 `internal/capir/service.go` 对齐的字段列表；**once** 条目式为现行，顶层 once 列表为 RFC 勘误（D-11）。
3. **`spec/04-expressions.md`**：`EXPR-PROJ-001` severity 改为 **error**（与代码/RFC-0018 对齐，D-47 Q6）。
4. **0021 §7 勘误**：command 挂 accumulate → CAP-006；以 **§14** 为准。
5. **0021 划界**（Q7）：ledger 桶可重放；accumulate 限非账务标量；互指 `docs/patterns/ledger.md` / RFC-0003（文本级）。
6. **decision-brief**：已落地选项标追认；Q8 与本体 §14 一致处改「待查证」类措辞。

**⛔ 禁止**：改 Go；改 README 落点列。

---

## WP5｜组合与其余（subagent D）

**独占文件**

- `spec/03-pattern-composition.md`
- `spec/07-conformance.md`
- `docs/rfcs/RFC-0016-endpoint-identity-key.md`
- `docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md`
- `docs/rfcs/RFC-0006-multi-company-tenancy.md`
- `docs/rfcs/RFC-0007-i18n-localization.md`
- `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md`
- `docs/rfcs/RFC-0022-remaining-bir-concepts.md`
- `docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md`

**必做**

1. **D-12**：`spec/03-pattern-composition.md` — path = 目标无关逻辑路径 + 斜杠归一 MUST（或强化现有 §3.2）；0016 §6 指针。
2. **D-13**：lifecycle 钉子 — 寻址 `(from, action)`；名称 `on_transition`；`events[]` 为 pattern 参数非 kernel 语法（一句）；0003 `on_state` 旧名 pointer。
3. **D-18**：0006 — multi-company 为分区维登记方；八项能力 defer「本代不做上卷/合并」。
4. **D-22**：0018 / `spec/07` — reporting 本代仅运营统计面；交叉表/财年/层级 = Level 3 候选 / S7a。
5. **0022 §6 指针** + ViaChain 引 `spec/00-conventions.md` §3.2 `via`。
6. **ADR-0001**：在 PS overlay 相关句（约 §11 / D-pres 段）加 footnote：**「本句未裁决；现行实现为 Lower 之后 ProjectV2（D-25 冻结）」**。
7. **D-20**：`spec/07` 或 appendix 一行 — Presentation/Formatting owner 待指定；格式类「当前不可表达」。
8. **D-27**：appendix-b 或 0020 — 事件半边 RFC 输入含悬空清单、归属变更留痕、非变迁触发登记。

**⛔ 禁止**：改 README 落点列。

---

## 编排者收尾（WP2–5 完成后）

1. 更新 `docs/rfcs/README.md` 台账表：0001/0002/0005/0007/0015/0016/0017/0023 等「双源，待收口」→ **已收口（spec 正文）**（若对应 spec 已指针化）；0019/0020/0022 保持 **accepted 未吸收** 直至 spec/05、02 等仍标 Future/Unspecified 的部分如实写。
2. 写 `docs/planning/integrate-sc-mini/reports/D47-q1-closeout.md`：
   - 变更文件列表
   - 每条对应的 D-47 条款
   - 未完成项与原因
   - 明确「未做：Q3、编译器、registry、commit」

---

## WorkBuddy 编排 prompt（供 POST /api/v1/runs）

**HTTP 要点**（Gateway 消息体）：除 `text`、`sender` 外须带 `id`（UUID）、`type`: `"message"`；Header `X-CodeBuddy-Request: 1` + `Authorization: Bearer <token>`（或 query `password=`）。流式：`GET /api/v1/runs/:runId/stream`。

```
你是 D-47 Q1 编排者。先读：
docs/planning/integrate-sc-mini/tasks/D47-q1-rfc-spec-closeout.md
docs/planning/integrate-sc-mini/DECISION-JOURNAL.md 的 D-47 节

cwd: /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini

步骤：
1. 执行 WP1（你自己编辑文件）。
2. 并行派发 4 个 subagent：WP2、WP3、WP4、WP5，各带施工单对应节 + 全局纪律 §0。
3. 等全部返回后，独自更新 docs/rfcs/README.md 落点表，写 reports/D47-q1-closeout.md。
4. 不 commit；不写 .workbuddy/memory；不跑全量 conformance。

每个 subagent 输出：改动文件清单 + 3 条自检（是否碰了禁止路径）。
```

---

## 验收清单（Cursor lead）

- [x] `RFC-0020-action-contract.md` 含勘误 / 403 / ring 1 与 Profile 一致表述
- [x] `RFC-0020-revision-ownership-ring.md` 不再「待 owner 裁决」
- [x] `spec/05` CAP 表与 `codes.go` Meaning 一致（抽样 CAP-005/006；closeout 记 CAP-001..007 + ACT-001/002 逐字）
- [x] `spec/04` EXPR-PROJ-001 = error
- [x] `spec/00-conventions.md` §3.2 含 `via`
- [x] `docs/rfcs/README.md` 四档口径 + 落点表已更新
- [x] `reports/D47-q1-closeout.md` 存在

> **WP1–WP5 完成定义**：未在本表逐条打勾；以 closeout §1–2 + 上列抽样为准。已知刻意未闭合项见 closeout §3（0019/0020/0022 仍 accepted 未吸收、G14 pending 等）。
