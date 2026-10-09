# S5b 阶段 A 报告：Canonical Action Contract RFC（G2 RFC，proposed）

- **执行人**：s5b-agent
- **工作树**：`integrate/sc-mini`（起点 HEAD `21678cb`；S5-B 已在其前交付）
- **性质**：阶段 A（RFC）——**写完停下等 owner 人审，未写任何实现代码**
- **日期**：2026-10-09
- **交付物**：`docs/rfcs/RFC-0020-action-contract.md`（`proposed`）+ 路线图执行记录一行
  （`docs/superpowers/plans/2026-08-13-palantir-ontology-action-roadmap.md` §6，按任务书
  裁决点 8「写入路线图执行记录」的要求随 RFC 同一提交）

**前置事实修正**：派发提示称 HEAD 为 `022d5a3`；实际执行时 HEAD 已推进到 `21678cb`
（S5-B 九个提交 + env 文档三个提交已入库）。S5-B 报告位于仓库根 `reports/S5-B.md`
（非 docs/planning 下），已按派发要求完整阅读并引用。无矛盾，无需触发停止条件。

---

## 1. 八个裁决点摘要表

| # | 裁决点 | 结论 | 核心理由 | 证据位置 |
|---|---|---|---|---|
| 1 | crud `actions` 子集参数 | 闭集 {list,get,create,update,delete} 子集参数，默认 5 全开；catalog（lookup 宿主）默认收敛 `[list]`，维护动词显式声明；码 = 新族 **PAT-CRUD-001..003**（越界/重复/空集或缺 list） | 默认全开保 golden 零扰动；catalog 收敛是显式最小暴露默认；专用码保负例精确性 | RFC §5；`internal/pattern/crud.go:9,34-39`（现硬编码）；`internal/pattern/lookup.go:106-130`（catalog=lookup 宿主、维护走伴随 crud）；`SC/examples/mini-crm/business.ir.yaml:277-299`（sc-mini catalog 全 5 动词——父项目更收紧） |
| 2 | Contract 字段 + kind + bindings | 路线图 §3.3 最小集 + `kind`（8 值闭集）+ `bindings`（from: path\|body\|subject\|selection）；无消费方字段（idempotency/returns/status）登记推迟不落地；CapIR 落 `EntityCapabilities.ActionContracts`；显式面 = 应用级 `actions:` 段仅承载 command 与 enrichment（结构动词禁止显式声明）；`EndpointCap.Actions` 降派生兼容字段；**不加 `EntityCapabilities.Services`**（闭合 RFC-0019 开放项）；L4 命名约定固定且不支持覆盖（transition 用 v1 等价路由形状） | Pattern 主视图/Contract 派生视图；死字段不落地（纪律 5）；v1 等价硬要求（§12 独立 transition 路由） | RFC §4；`internal/lower/endpoint.go:136`（v1 transition 路由）；`SC/internal/pass/expand.go:363-365`（command 路由形状）；`reports/S5-B.md` §B.5（export 路由） |
| 3 | preconditions 两形态 | kernel Constraint `kind: precondition` + `on:`，**闭集谓词 `require`（前端 disabled + 422）与 CEL `expression`（服务端唯一 + info 级新码 EXPR-PROJ-002 降级）互斥**；谓词闭集沿用 sc-mini 十算子 | D-expr 判据直接形式化；EXPR-PROJ-001 已被 RFC-0018 收窄为 error，降级形态需独立 info 码 | RFC §6；`spec/02-kernel.md:226`（precondition 现待 Level 3）；`internal/diagnostic/codes.go:68-74`（EXPR-PROJ-001=error）；`SC/internal/bir/types.go:446-461`（谓词闭集） |
| 4 | constraint `on:` 扩展到 validation | `on:` 合法 kind 闭集 = {precondition, validation}；validation+on 仅在该动作写路径生效；**「不可改 x」= x ∉ 该 Action 入参契约（= L1 写投影；transition 再 ∩ field_rules editable 切片）→ 422 parameters_invalid**；PAT-VAL-015 扩义 + 新 PAT-VAL-021（on 落在不支持限定的 kind） | 00-decisions §8「规则因场景而异」判据的完整落形；写投影是 DP 已交付机制 | RFC §7；`00-decisions.md` §8；S3a-2 StateRules（field_rules 已交付） |
| 5 | 命名切片落点 | **采纳候选一**：search pattern 编译期命名切片（saved_views 机制改编译期声明，谓词限于 L3 filter keys）；**否决候选二**（lifecycle state 自动派生 = 枚举等值特例 + 第二命名机制）；**实现推迟**（S5b-B 清单无切片），SCP-* 改判映射 PAT-SRCH 族、ExportScope.set 继续缺席 | 切片 = 命名行集谓词，行集闭集 = L3 filter 面；落点同源保证 list/export/切片共享形状；状态可见性已由 lifecycle from 集承担 | RFC §8；`internal/capir/types.go:671-686`（scope.set 缺席注释指向 S5b）；`SC/docs/action-availability.md`（切片消费位实证） |
| 6 | PS view.actions/bind 引用 | 只能引用**已存在 Contract ID**（PRES-016 语义重指向）；bind 只引用已声明切片/range 名（PRES-027/028；切片未实现 ⇒ bind.set 本轮不可用）；PS 零新增业务语义；S5b-B vue 消费合约派生的默认动作集，PS 组织面归 S6a | 路线图 Phase 4「Presentation 只组织不改变语义」；sc-mini buildViewActions 全派生实证 | RFC §9；`examples/crm/presentation.yaml`（现无 view.actions）；`SC/internal/pass/availability.go:18-106` |
| 7 | ACT-* 只留合并冲突 | ACT-001（ID 冲突）/ACT-002（非单调合并主张）重定义（**修订 spec 05 §5**；ActionRule 事件诊断未来另配号）；sc-mini ACT-001..010 按 S2a 映射落 CAP-001..010（其中 CAP-008/009/010 构造消除转 reserved，005/006 语义修订到 effects 面）；PAT 族新号：PAT-CRUD-001..003、PAT-VAL-021、EXPR-PROJ-002 | D-code-3（ADR accepted）；号位全部沿用映射表预排，零新前缀 | RFC §10；`code-mapping.md` §4.7/§1.2；`internal/diagnostic/codes.go:229-251`（CAP-001..010 未注册=本批） |
| 8 | 本轮实现范围 | Phase 3 只做：统一 Action 端点 + 参数校验 + 授权 + 前置 + 边守卫 + 事务（sync 与本地事务同进同退）；**Outbox/异步/重试/审计/OpenAPI/Agent 全部推迟**，Domain Event/ActionRule/幂等键整体推迟（本轮 actions 产生零 Domain Event）——已写入路线图执行记录 | 任务书原文范围裁定；事件半边整体推迟避免半套语义 | RFC §15；路线图 §6 新增执行记录行 |

## 2. owner 特别指示：usable_in 闭集检查结论

**保持单值 `{action_effect}`，不新增合法值。** 理由（RFC §12 显式登记）：

1. 本 RFC 全部新消费位（preconditions 两形态、transition 边守卫、validation+on）均为
   拒绝路径，不引用 Service；表达式渗入由既有 CAP-KIND-001 拦截；
2. `computed`/`validation` 服务引用维持 RFC-0019 推迟；
3. CheckV2ClosedSetCoverage 单值盲区维持 blind-spot 登记 + svc.021 负例钉住；
4. 转正注册要求已写明：未来扩值任务必须同时扩闭集+接运行时与投影降级+达到 ≥2 后
   转正注册+同步映射表与 spec 05。

## 3. 判定公式与求值顺序（写入 RFC §11）

`allowed = authorization ∧ parameters_valid ∧ case_allowed(lifecycle from + when) ∧
preconditions ∧ action_guards ∧ binding_complete`；UI 可见 = PS 场景 ∧ 可投影部分。
六环固定顺序各配稳定 runtime 拒绝码（403/422）；「同时违反授权与前置 → 返回授权环
错误码」为阶段 B 验收项。

## 4. ActionGuard 零消费 grep 证据（验收要求）

- **写入方**（pattern 层）：`internal/pattern/interaction.go:81,138-151`、
  `lifecycle.go:165-194`、`approval.go:401`、`crud_behaviors.go:145`；
- **读取方为零**：`internal/lower/endpoint.go:46-166` 从不读 `ep.Guards`——tir2.Guard
  由 `Lifecycle.TerminalState`（:144-151）与 `Permissions.OwnershipField`（:158-164）
  另行派生；全仓 `.Guards` 消费仅 pattern 层测试与 `tir2.Endpoint.Guards`；
- 阶段 B 将 ActionGuard 合取进合约 guards 环后，此零消费状态结束（任务书验收原文：
  `rg -n "ActionGuard" WT/internal` 显示有消费方——注：本机无 rg，用 Grep 工具等价验证）。

## 5. owner 待审问题清单

> **2026-10-09 审阅完成**：Q1–Q6 全部裁决（Q1 推翻原稿——catalog 默认不收敛为
> `[list]`；Q5 选项 A 照 §8 确认；Q6 接受 5 行改判），RFC-0020 已转 `accepted`，
> 全文见 [00-decision-rfc0020-review-2026-10-09.md](00-decision-rfc0020-review-2026-10-09.md)。
> RFC §5/§16 已按裁决修订。

| # | 问题 | RFC 落点 | 建议 |
|---|---|---|---|
| Q1 | catalog（lookup 宿主）默认收敛 `[list]` 是比 sc-mini 更紧的新默认；维护动词改显式选择加入，sentinel/display 保护不变 | RFC §5 | 维持 owner 决策原文（最小暴露方向）；确认维护显式声明可接受 |
| Q2 | BIR 版本维持 0.2 不升 0.3（新增段均为可选增量；v2 现行 0.2 已含 transition `guard`；roadmap 的 0.3 是整合前父项目规划） | RFC §16 Q2 | 维持 0.2；版本演进窗口留给 spec impact 批次 |
| Q3 | 六个 runtime 拒绝码（authorization_denied 等）是响应体业务码，命名是否并入既有运行时错误码体系（如 SRA 403 词汇） | RFC §11/§16 Q3 | S5b-B 实现时与 owner 确认一次 |
| Q4 | ACT-001/002 重定义意味着修订 spec 05 §5 的两行（原 ActionRule 语义） | RFC §10/§14 | 获批后随 spec impact 派发修订 |
| Q5 | 命名切片裁决（search 落点 + 实现推迟 + SCP-* 改判 PAT-SRCH 族）是否符合 owner 对 saved_views 语义改编译期的预期 | RFC §8 | 获批即视为确认；实现归首个消费批次 |
| Q6 | CAP-008/009/010 转 reserved（构造消除）与 CAP-005/006 语义修订到 effects 面——映射表 §4.7 的四行将在 S5b-B 同步改判（RFC-0018 先例） | RFC §10 | 获批后由 S5b-B 同步 code-mapping.md |

## 6. 阶段 B 实施切分建议（获批后直接派发）

按依赖排序的六个批次（对应任务书 B.1–B.6，每批独立 commit + 负例先行）：

| 批次 | 内容 | 关键验收 |
|---|---|---|
| B-1 声明面 | crud `actions` 参数 + PAT-CRUD-001..003 负例；BIR `actions:` 段（command/enrichment）+ CAP-001..007 负例（008/009/010 reserved 登记）；Constraint `precondition/on:` + PAT-VAL-015 扩义/PAT-VAL-021/EXPR-PROJ-002 负例 | 每个新码 negative_patch 先行；`go test` 无新增失败 |
| B-2 Normalize/合约 | 派生 pass（Expand+Interactions 后、Lower 前）：lifecycle 隐式合约与 cases 归一化、显式单调合并、ActionGuard 合取（F2 接通）、ACT-001/002 负例、SourceRef；`EntityCapabilities.ActionContracts` + kind 闭集覆盖注册；`scc actions <example>` 视图 | 同语义不同声明顺序逐字节一致（T0 golden）；`ActionGuard` 出现下游消费方 |
| B-3 DP/L4 | 入参契约 = L1 写投影（transition ∩ field_rules）；L4 method/path 按约定生成；`EndpointCap.Actions` 降派生校验 | wire golden；WIRE 族无回归 |
| B-4 laravel v2 | 统一 Action 端点（六环固定顺序 + 稳定错误码）；command effects 调 S5 service 三件套、与本地事务同进同退；CAP-018 转正（reserved→active） | T2：六 kind 全链路 + 五类负例 + 授权/前置双违反→授权码 |
| B-5 vue v2 | 动作入口消费合约；可投影前置 disable；lifecycle 按状态筛候选 | npm build + 前端断言 |
| B-6 conformance | `actions.x6` extension（新码全负例 + 闭集覆盖 + 确定性）；T2 迁移 sc-mini step 5；CRM 样例加案例 2 动作与场景 | conformance 全绿；`go test ./...` 无新增失败；README 检查点本轮结束后更新 |

**不做过界提醒**：Outbox/异步/重试/审计/OpenAPI/Agent（RFC §15 推迟清单）；spec 修订
（RFC §14 表，获批后单独派发）；README 检查点表（阶段 A 未完成 S5b 整体，等阶段 B
后一起更新，派发令原文）。

## 7. 验收自证（阶段 A）

- RFC 覆盖路线图 Phase 1 清单（RFC §3 逐项落点表）+ 8 裁决点（§5–§10、§15）+
  usable_in 闭集检查（§12）+ 两个案例声明样例（§13：订单审批后通知；crm sync_to_erp
  失败/重试路径）✅
- 每个裁决点给出理由与影响面并引用具体文件/行号（RFC §2 事实表 F1–F22，含
  ActionGuard 零消费 grep 证据）✅
- 与已 accepted 规范无冲突：凡修订处显式标注（RFC §14 修订标记表，引用 RFC-0017
  「不得顺手实现」纪律）✅
- 停止条件未触发：路线图/00-decisions/任务书三者一致（F21 的顺序差异已按任务书
  原文裁决）；无需动阶段 B 代码即可回答全部裁决点 ✅
- RFC-0020 编号确认未占用（docs/rfcs 最高为 0019）；Status = `proposed`（非
  accepted）✅

## 8. 发现（任务外）

1. S5-B 报告原落在仓库根 `reports/S5-B.md`（其余报告在 `docs/planning/.../reports/`），
   目录不一致；**team-lead 已于 2026-10-09 归位**（git mv 至本目录，根 README 检查点段
   同步迁入规划 README 的 S5 行）。
2. 派发提示的 HEAD（`022d5a3`）与实际（`21678cb`）不一致——S5-B 与 env 文档提交已
   入库；规划 README 的 S5 行原停在「阶段 A 已获批」，**team-lead 已于 2026-10-09
   更新为 A + B 全部交付**。
3. spec 04 的 EXPR-PROJ-001 info 行与 codes.go 的 error 注册之间的 severity 分歧在
   code-mapping §4.9 已登记；本 RFC 的 EXPR-PROJ-002（info）不解决该分歧，仅在
   RFC §14 提请 spec impact 批次统一。
