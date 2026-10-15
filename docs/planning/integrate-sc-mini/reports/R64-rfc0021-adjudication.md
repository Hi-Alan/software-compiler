# R64 — RFC-0021 八问 owner 裁决落盘 + 两项「维持」登记

> 🔴 **Q2 已于同日补裁（D-31）**：接受「重试即重复累加」并推迟；开放 command 宿主前必须先有重放保护。下表 Q2 行是补裁之前的快照，原文保留。权威行在 `RFC-0021` §14。

| Field | Value |
|---|---|
| **批次** | `R64`（记账批，⛔ 不实现任何代码） |
| **日期** | 2026-10-15 |
| **基线** | `86dbe01c68e7e5cb3f36e13ef8b8691e2ec6f109`（派发基线 `e806ebb` 之后 +1 提交） |
| **对象** | [`RFC-0021` §13](../../../rfcs/RFC-0021-accumulating-effect.md)（8 个开放问题，`docs/rfcs/RFC-0021-accumulating-effect.md:315-332`） |
| **决策材料** | [`RFC-0021-decision-brief.md`](../../../rfcs/RFC-0021-decision-brief.md)（2026-10-11 备好，**只读**，⛔ 未改写） |
| **性质** | 只落盘裁决与登记台账；⛔ 不改 `.go`、⛔ 不改两份 RFC 文件本体、⛔ 不执行 `git add`/`git commit` |

## 0. owner 原话（逐字）

> RFC-0021:Q8 必须加分区 scope;Q1 只开 transition;Q3–Q7 按简报默认。本轮不实现。

> RFC-0007 维持 `draft`（不派 S6b-B）；RFC-0022 维持 `proposed`（不派 S6c 后续代码）。

## 1. 八问逐问裁决表

> 「简报默认内容」逐条从 `RFC-0021-decision-brief.md` 读出；Q3–Q7 的「按简报默认」据此展开，⛔ 不写「按默认」了事。

| Q# | 问题一句话 | 裁决 | 简报默认内容（出处） | 落实前提 |
|---|---|---|---|---|
| Q1 | `accumulate` 是否允许挂在 **command**（非 transition）上？ | **只开 transition**（command 宿主**登记推迟**） | A 只开 transition（`brief:36-54`）：RC-02 只需 transition，transition 有状态机重放保护、command 无 | 挂载面收窄：command 落 `accumulate` → `CAP-006`；transition 重放由 `case_allowed` 环保护（`RFC-0021 §5.2`） |
| Q2 | 重试导致 command 宿主**重复累加**，是否接受并推迟？ | ⚠️ **未明示 ⇒ 待 owner 确认** | A 接受重复累加并推迟（`brief:56-79`）：与 RFC-0020 一致；transition 宿主无风险、command 宿主有风险但本轮不开 command ⇒ 暴露面≈0 | 若按默认：登记「开放 command 宿主前须先解决重放」为硬前置（gate） |
| Q3 | `op` 是否只 `{add}`？ | 按简报默认：只 `{add}` | A 只 `{add}`（`brief:81-99`；`sub`/`set` 属 ADR D5 业务决策，登记推迟） | 声明越界 → `CAP-019`；`sub`/`set` 待业务需求单独立裁 |
| Q4 | 是否对目标行 `lockForUpdate`？ | 按简报默认：本轮**只原子增量**、不加目标行锁 | A 只原子增量（`brief:101-118`）：无丢更新、无锁顺序/死锁面 | 随「防超收 / 读-判-写」需求到来时再引入（YAGNI） |
| Q5 | 是否沿用 owner「舍入归 target」裁决？ | 按简报默认：**确认沿用** | A 确认沿用（`brief:120-137`；确认题而非开放题）；RFC-0021 只保证类型相容 + 不引入浮点 | 舍入规则由 `target.yaml` 承载（RFC-0017）；`spec/02-kernel.md` 登记类型相容约束 |
| Q6 | 何时改 `examples/led-erp-full/business.ir.yaml`？ | 按简报默认：**实现批同批改**样例 | A 同批改（`brief:139-160`）：RC-02 验收绑定该真样例，不改则 RC-02 无法翻绿 | churn 3 个 golden（`internal/compile/testdata/v2ir/led-erp-full/*`），按确定性规则重生成 |
| Q7 | `received_cents` 累加溢出是否本轮处理？ | 按简报默认：**不处理并登记** | A 不处理并登记（`brief:162-179`）：依赖 DB 整数语义，RC-02 只加 3000 无溢出 | 若 owner 在意，作为 ADR D5 后续 tick 单独立项 |
| Q8 | 目标行解析是否自动施加 multi-company 分区 scope？ | **必须加（MUST）**，须经 **T2 跨角色场景**验证 | A MUST 施加并经 T2 验证（`brief:181-208`，本批唯一无条件真阻塞） | target 解析编译为 `whereKey(...)->where(<分区列>, subject.tenantId())`（非分区实体不加）；新增 T2 跨角色负例（如 TN-05：租户 A 的 receipt 指向租户 B 的 order ⇒ 不得改写 B 的行） |

**Q8 措辞要点**：裁决为 **MUST**，并要求经 **T2 跨角色场景**验证（防止按主键跨租户写；简报证实 v1/v2 当前按主键解析且无 tenant scope）。
**Q1 措辞要点**：本轮**只开 transition**；**command 宿主登记推迟**（非拒绝，属登记待裁）。

## 2. ⚠️ Q2 未点名的事实与影响（显著标注）

- **事实**：owner 裁决原话仅点名 **Q1、Q8、Q3–Q7**；**Q2（重放保护）未被点名**。
- **处理**：⛔ **不静默归入「按简报默认」**；在 `RFC-0021 §14` 裁决表与 `DECISION-JOURNAL D-27` 中均**单列 Q2 一行**，登记为 **「未明示 ⇒ 待 owner 确认」**，并附「**若按简报默认则如何**」（默认 A = 接受重复累加并推迟，`brief:56-79`）。
- **影响**：Q1 已收窄至 transition ⇒ 本轮 Q2 的**实际暴露面≈0**（transition 宿主由状态机保护）；但 Q2 未决意味着「未来开放 command 宿主」这一入口的**重放前置条件尚未被 owner 正式确认**。⇒ 须待 owner 就 Q2 明示后重开 D-27 并改写该行。

## 3. 两项「维持」登记

| 对象 | 裁决 | 现状（committed，🅒 亲读） | 解锁 / 不解锁 | 可证伪判据（重开条件） |
|---|---|---|---|---|
| **RFC-0007**（i18n/localization） | 维持 `draft`（**不派 S6b-B**） | `docs/rfcs/RFC-0007-i18n-localization.md:5` = `` `draft`（§11 为 S6b-A 阶段产出，**待 owner 人审**…） `` | ⛔ **S6b-B 继续冻结** | status 被改为非 `draft`，或出现 S6b-B 派发/提交 ⇒ 重开 `D-28` |
| **RFC-0022**（Remaining BIR Concepts） | 维持 `proposed`（**不派 S6c 后续代码**） | `docs/rfcs/RFC-0022-remaining-bir-concepts.md:5` = `` `proposed`（待 owner 审阅；本 RFC 只做落点裁决，**不改任何代码**） `` | ⛔ **S6c 后续代码不派**；⚠️ **S6c 本体（写 RFC）已完成**，停止点 ≠ 未完成 | status 被改为非 `proposed`，或出现 S6c 下游代码实现批 ⇒ 重开 `D-29` |

## 4. RFC-0021 status 现状

- 逐字：`| **Status** | \`draft\`（待 owner 审阅；本 RFC 只做设计，不改任何产品代码） |`，位于 `docs/rfcs/RFC-0021-accumulating-effect.md:5`。
- 依据 owner「**本轮不实现**」⇒ **status 保持 `draft`**，⛔ 未改为 accepted/proposed。
- §13 原文**未被修改**（⛔ 未回填勾选、未删问题）；裁决以新增 **§14** 追加（`AGENTS-02-decision-model.md` §5 S2：保留原述 + 追加标记）。

## 5. 改动文件清单（绝对路径，未提交）

1. `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/rfcs/RFC-0021-accumulating-effect.md`（**改**：新增 §14；§13 及之前正文未动；status 未动）
2. `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/DECISION-JOURNAL.md`（**改**：§2 追加 D-27/D-28/D-29 三条 + §4 追加 2 行变更记录）
3. `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/reports/R64-rfc0021-adjudication.md`（**新增**：本报告）

⛔ 未触碰：`docs/rfcs/RFC-0021-decision-brief.md`、`docs/rfcs/RFC-0007-*`、`docs/rfcs/RFC-0022-*`、`PROGRESS.md`、`reports/DECISION-R63-owner-packet.md`、任何 `.go`。⛔ 未执行 `git add` / `git commit`。

## 6. 未核实 / 存疑项（如实列）

1. **Q2 的最终口径**：owner 未明示，属**未核实**（本报告只给「若按默认则如何」，不代裁）。
2. **Q8 分区列名**：`§14` 落实前提写作 `<分区列>`，**未核实**其确切列名（简报仅描述语义「`where(PrimaryPartitionColumn, subject.tenantId())`」）；以实现批为准。
3. **Q6 churn 范围**：简报称 churn **3 个 golden 文件**（`brief:139-160` 及 `RFC-0021:225`），本报告**未逐一复验**这 3 个文件的当前路径/数量（属实现批取证）。
4. **TN-05 编号可用性**：简报举例「TN-05」，**未核实**该编号是否已被占用（参考 `shared/acceptance/led-erp-tenant.yaml` 现有 TN-01..TN-04，属**转述**，🅓）。
5. **证据等级**：本报告事实锚点均为 **🅒 亲读 committed 内容**；涉及实现的判断仅为「可能/倾向」，不构成实现结论。

---

*本报告只记录「本轮裁决了什么、登记了什么」；⛔ 不代表任何实现已派发或已完成。*
