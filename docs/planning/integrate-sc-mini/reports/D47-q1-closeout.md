# D-47 Q1 收口报告（RFC + spec 文本批）

- **日期**：2026-10-19
- **权威**：`DECISION-JOURNAL.md` D-47（Q1 + 附议包）
- **施工单**：`tasks/D47-q1-rfc-spec-closeout.md`
- **cwd**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- **性质**：纯文本批（`spec/**` + `docs/rfcs/**`）。未改 Go / registry / templates / conformance / golden。
- **执行顺序**：WP1（编排者）→ WP2–WP5 四路并行 → 编排者回写落点表 + 本报告。

---

## 1. 变更文件列表（29 个）

### WP1｜台账与闸门（编排者）

| 文件 | 改动 |
|------|------|
| `docs/rfcs/README.md` | 「规范落点台账」定义段补三种状态对外口径 + 第四档（伴随文档）；Authoring 补「双闸门」（时序 / 完备性）+ 落地闸门；回写 Index「规范落点」列 |
| `spec/00-conventions.md` | §3.2 新增 **`via`** 词条（唯一定义方、五义锁定、引 RFC-0022 ViaChain） |
| `spec/appendix-b-open-decisions.md` | G14 补 **D-17 三项显式 defer**（锁账/结账截止、posting vs effective、`exchange_rate_policy`）；新增 **§10 当前不可表达（D-47 Q5）** 三型 |

> 说明：WP1 第 1、2 项的正文在本轮开工前已存在于工作区（未提交）；本轮核对后仅补「双闸门」标签，未重写。

### WP2｜类型 / Kernel（subagent A）

| 文件 | 改动 |
|------|------|
| `spec/02-kernel.md` | 新增 §2.4.3（Q2 A′ 物理列归属 + D-02 账本桶 decimal/units）、§2.4.4（D-23 五项准入契约 + D-15 UTC only）；§2.5.1 改「本节即规范正文」 |
| `spec/level-2-profile.md` | 仅在 §8 加 Informative 加注（bigint MUST 原文未动） |
| `docs/rfcs/RFC-0015-field-type-system.md` | 顶部收口注 + BIR 0.4 列类型修订注；§6 改 Informative 指针 |
| `docs/rfcs/RFC-0017-unit-conversion.md` | §4.1.5 补 D-04 口径；§4.4 补 D-02；§5 改 Informative 指针 |
| `docs/rfcs/RFC-0023-bir-temporal-types.md` | §6 改 Informative 指针 + D-15 注；§11 D-15 收口句 |

### WP3｜权限 / RFC-0020（subagent B）

| 文件 | 改动 |
|------|------|
| `spec/03-patterns.md` | §3.2.1 补 `current_user` 现行封闭集 `{id, roles}` 声明；§3.2.1/§3.2.2 改「本节即规范落点」；§6 示例块标 Informative |
| `docs/rfcs/RFC-0001-permission-composition-algebra.md` | §6 改 Informative 摘要表 + 指针；§8/§11 交叉引用同步 |
| `docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md` | Conformance 行改 Profile 外；§6 改 Informative 摘要表 + 指针 |
| `docs/rfcs/RFC-0005-relation-ownership-strength.md` | §6 改 Informative 摘要表 + 指针；§7 同步 |
| `docs/rfcs/RFC-0009-instance-sharing-permission.md` | 标题/Conformance/§0 标明 Profile 外；§6 改 Informative 形状 |
| `docs/rfcs/RFC-0012-permission-predicate-subset.md` | 补「draft 不得自立 MUST，扩展须 Profile 演进」 |
| `docs/rfcs/RFC-0020-action-contract.md` | §4.1 `authorization`/`guards` 行改写；§10/§11 加非现行 Profile 限定；§11 环表 403 + 析取 grant/合取收紧；新增 **§14.1 勘误** |
| `docs/rfcs/RFC-0020-revision-ownership-ring.md` | 状态改「已裁并回写本体勘误（方案 A，403）」；删「待 owner 裁决」；标伴随文档性质 |

### WP4｜动作 / 码表 / RFC-0021（subagent C）

| 文件 | 改动 |
|------|------|
| `spec/05-actions-and-capabilities.md` | 章首 Future L3 / 非现行 MUST 声明；§2.2 补 service 字段闭集；§5 CAP-001..007 + ACT-001/002 逐字对齐 `codes.go`、008–010 reserved；§7 示例改 `usable_in: [action_effect]` |
| `spec/04-expressions.md` | `EXPR-PROJ-001` severity `info` → `error` |
| `docs/rfcs/RFC-0019-declared-service-export.md` | §5 加 D-11 `once` 勘误；新增 §11（字段闭集 / `once` / 代码映射）；`CAP-PROJ-001` 改 error |
| `docs/rfcs/RFC-0021-accumulating-effect.md` | §7 勘误（command → CAP-006，以 §14 为准）；新增 §10.1 ledger 划界（Q7） |
| `docs/rfcs/RFC-0021-decision-brief.md` | Q1–Q8 已落地选项标「追认项」+ `92fce5c`；阻塞列注明为裁决时点状态 |

### WP5｜组合与其余（subagent D）

| 文件 | 改动 |
|------|------|
| `spec/03-pattern-composition.md` | §3.2 补 path 形态 MUST（目标无关、无前导斜杠、归一归生产者）；§3.4 补 lifecycle `on_transition` + `(from, action)` 钉子 |
| `spec/07-conformance.md` | §3 补 reporting 交叉表/财年/层级；新增 §9（9.1 D-20 owner 待指定 + 格式类不可表达；9.2 D-27 事件半边输入；9.3 D-12 两项 defer） |
| `docs/rfcs/RFC-0016-endpoint-identity-key.md` | §5 改「已落地 informative」；§6 标实施记录 |
| `docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md` | §6.7 `on_state` → `on_transition`，补寻址与 `events[]` 载荷说明 |
| `docs/rfcs/RFC-0006-multi-company-tenancy.md` | 新增 §6.3 分区维唯一登记方 + 八项本代 defer（含上卷/合并） |
| `docs/rfcs/RFC-0007-i18n-localization.md` | §7 改「已落地 informative」；§11 格式类引「当前不可表达」 |
| `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md` | 顶部加 D-22 范围边界（仅运营统计面） |
| `docs/rfcs/RFC-0022-remaining-bir-concepts.md` | §4.3/§4.4 补 `via` 唯一登记方；§6.1 新增第 15 条；统计 14 → 15 |
| `docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md` | PS overlay 句加 footnote：本句未裁决，现行实现为 Lower 之后 `ProjectV2`（D-25 冻结） |

---

## 2. 条款映射

| D-47 条款 | 落点 |
|-----------|------|
| Q1 / 审计 D-01 + D-05（三种台账状态 + 第四档） | `docs/rfcs/README.md` 落点台账定义段 |
| Q1 / 审计 D-29（伴随文档双闸门） | `docs/rfcs/README.md` Authoring |
| Q1 / 审计 D-28（ownership 403 / ring 1） | `RFC-0020` §11 + §14.1；`RFC-0020-revision` 状态 |
| Q2 A′（物理列归属 + 0.4 bigint 例外） | `spec/02-kernel.md` §2.4.3；`level-2-profile` §8 加注 |
| Q4（不加第四槽，ring 1 与 Profile 同形） | `RFC-0020` §11 / §14.1；`spec/03-patterns` §3.2.1 |
| Q5（三型不可表达） | `spec/appendix-b` §10；`spec/03-patterns` 封闭集重述 |
| Q6（码表 + 失败可见） | `spec/05` §5；`spec/04` `EXPR-PROJ-001` |
| Q7（ledger 可重放 / accumulate 限非账务标量） | `RFC-0021` §10.1 |
| 审计 D-02 | `spec/02-kernel` §2.4.3；`RFC-0017` §4.4 |
| 审计 D-04 | `RFC-0017` §4.1.5 |
| 审计 D-10 | `spec/05` §2.2；`RFC-0019` §11.1 |
| 审计 D-11 | `RFC-0019` §5 勘误 + §11.2 |
| 审计 D-12 | `spec/03-pattern-composition` §3.2；`spec/07` §9.3；`RFC-0016` |
| 审计 D-13 | `spec/03-pattern-composition` §3.4；`RFC-0003` §6.7 |
| 审计 D-15 | `spec/02-kernel` §2.4.4；`RFC-0023` |
| 审计 D-17 | `spec/appendix-b` G14 defer 表 |
| 审计 D-18 | `RFC-0006` §6.3 |
| 审计 D-19 | `spec/00-conventions` §3.2；`RFC-0022` §4.3/§6.1 |
| 审计 D-20 | `spec/07` §9.1 |
| 审计 D-21 | `ADR-0001` PS overlay footnote |
| 审计 D-22 | `RFC-0018` 顶部；`spec/07` §3 |
| 审计 D-23 | `spec/02-kernel` §2.4.4 |
| 审计 D-27 | `spec/07` §9.2 |

---

## 3. 未完成 / 保持原状（均非漏做）

1. **0019 / 0020 / 0022 仍为 `accepted 未吸收`** —— `spec/05` 章首仍是 Future Level 3、`spec/02 §2.6` 仍 Unspecified；本批只做文本，不升级状态，也不写阶段 B 正文。
2. **0003 / 0006 / 0012 仍为 `draft`** —— 本批只加 defer / 登记，不改生命周期。
3. **G14 本体仍 `pending`** —— D-17 三项只是显式 defer，不闭合时态语义。
4. **Presentation / Formatting owner 仅登记「待指定」** —— 按 D-20 不立项 widget registry。
5. **WP4 / WP5 的 subagent 最终摘要未回传到主会话** —— 两路文件改动已由编排者逐文件 `git diff` 复核（CAP-001..007 / ACT-001..002 已与 `codes.go:443-449,428-429` 逐字比对；`spec/07` §9 三项、`RFC-0006 §6.3`、`ADR-0001` footnote 均已确认存在）。

---

## 4. 明确未做

- ❌ **Q3**（CEL 日期有序标量 / `cel_types`）—— 属实现批，本轮不派。
- ❌ **编译器与 Go 代码** —— 未改任何 `internal/**`、`cmd/**`。
- ❌ **registry / templates / schema / conformance / golden** —— 未改。
- ❌ **commit** —— 工作区保持未提交状态。
- ❌ **`.workbuddy/memory/**`** —— 未写。
- ❌ **全量 conformance / `targets.x6` 聚合** —— 未跑。
- ❌ **deny/except/revoke 的 Expand 执行、第四授权槽、会签/升级/委派** —— 按 Q5 未开。

---

## 5. 验收清单

- [x] `RFC-0020-action-contract.md` 含 §14.1 勘误 / 403 / ring 1 与 Profile 同形表述
- [x] `RFC-0020-revision-ownership-ring.md` 不再「待 owner 裁决」
- [x] `spec/05` CAP 表与 `codes.go` Meaning 一致（CAP-001..007 + ACT-001/002 逐字；CAP-005/006 已抽样复核）
- [x] `spec/04` `EXPR-PROJ-001` = error
- [x] `spec/00-conventions.md` §3.2 含 `via`
- [x] `docs/rfcs/README.md` 四档口径 + 落点表已更新（含「双闸门」）
- [x] `reports/D47-q1-closeout.md` 存在

---

## 6. Subagent 自检回执

| WP | 禁止路径（README / internal / templates / conformance / golden） | 实现面（Go / new codes / commit / memory / conformance） | 结论 |
|----|------|------|------|
| WP2 | 未碰（自述 + 编排者 diff 复核） | 未开号位、未改 Go、未 commit | 通过 |
| WP3 | 未碰（自述 + 编排者 diff 复核） | 未引入第四槽 / deny 执行 | 通过 |
| WP4 | 未碰（编排者 diff 复核） | 未开号位、未改 Go | 通过（摘要未回传，以 diff 为准） |
| WP5 | 未碰（编排者 diff 复核） | 未写入 Q5 三型为 MUST | 通过（摘要未回传，以 diff 为准） |
