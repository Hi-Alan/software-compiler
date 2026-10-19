---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-ACT-SVC
title: Action 契约、Declared Service 与 Effects
scope_files: [internal/lower, internal/capir/action.go, internal/capir/service.go, internal/bir/actions.go, internal/bir/capabilities.go, internal/pass/actions.go, internal/pass/contract.go, internal/pattern/crud.go, internal/pattern/importexport.go, internal/render/v2/actiongate.go, templates/laravel/overlays, patterns/registry/crud.yaml, conformance/extensions/actions.x6, conformance/extensions/service.x6]
capabilities_enumerated: 18
verdict: conflicts-and-gaps
counts: {CONF: 1, GAP: 3, STALE: 5, OK: 10}
blocking: [STALE-CAP-ACT-SVC-1, STALE-CAP-ACT-SVC-2]
decisions_checked: [D-27, D-31, D-33, D-38, D-41, RFC-0020-Q1..Q6（00-decision-rfc0020-review-2026-10-09）, S3D-PROGRESS rb-ring 裁决（方案 A）, RFC-0021 §14 owner 裁决]
spec_checked: [spec/05-actions-and-capabilities.md, spec/02-kernel.md#2.6, spec/03-pattern-composition.md, spec/level-1-profile.md, spec/level-2-profile.md]
rfcs_checked: [RFC-0019, RFC-0020, RFC-0020-revision-ownership-ring, RFC-0021, RFC-0021-decision-brief, RFC-0016, RFC-0004, ADR-0001 §11 D-code-3]
scmini_source_confirmed: high
evidence_confidence: high
---

# CAP-ACT-SVC 审查报告

## 1. 一句话结论

- **Q1（冲突）**：一处实质冲突——export 投影的字段授权在产物里是「表头保留 + 运行时单元格置空」，与 accepted RFC-0019 §6「被裁字段不出现在文件头和数据里」相反且无裁定覆盖（CONF-1）；六环闸门 ownership 归属存在「RFC 正文 vs 修订件 vs 代码」三份真值，但 owner 已裁方案 A 且代码与钉住用例一致，判 STALE 不判 CONF。
- **Q2（立法空白）**：本域是「accepted 未吸收」的重灾区——service/action/effects/export 形态已由代码产出为现行产物，而 `spec/05` 通篇 Unspecified、`spec/02` §2.6 仍写「precondition 待 Level 3」；accumulate effect 只在 **draft** RFC-0021 里立法却已被代码强制执行；CAP-023（selection 基数拒绝）**没有任何 RFC 或 spec 条款**，唯一来源是 code-mapping 注释与 Go 代码。

## 2. 能力清单与立法映射

取证按 BRIEF §4 六步执行：清单来自源码符号 → 对照 `/Users/edo/Projects/sc-mini`（`internal/bir/types.go:218-231` `Action{Kind: list|…|export|command, Method/Path/Filters/Sorts}`、`:293-305` `Service{Kind: export|command, Implementation, Scope}`，只读）确认迁移血统 → 在 spec/RFC/registry/conformance 定位立法 → 读规范原句后再判。sc-mini 的 `Action.Service` 直挂与 `Method/Path` 覆盖按 00-decisions §7 未迁移，不构成缺口。

| # | 能力 | 作者面键 / 产物 / 诊断 | 来源 | 立法落点 | 判定 |
|---|------|----------------------|------|----------|------|
| 1 | BIR `actions:` 块 command 声明（kind 闭集收窄 `{command}`） | `name/entity/kind/effects/bindings`；CAP-001..004（`internal/bir/actions.go:35 declaredActionKinds, :89-92`） | sc-mini `bir.Action` 迁入后按 RFC-0020 重设计 | RFC-0020 §4.2/§10（accepted）；spec/05 无 | OK（见 STALE-2） |
| 2 | enrichment 条目（kind 省略，给派生合约补 effects） | CAP-006/007（`internal/pass/actions.go:111-120`） | 迁入后重设计 | RFC-0020 §4.2 | OK |
| 3 | crud `actions` 子集参数 | PAT-CRUD-001..003（`internal/pattern/crud.go:46-57`；`patterns/registry/crud.yaml:22-33`） | 父项目新增（owner Q1 裁决默认 5 全开） | RFC-0020 §5 | OK |
| 4 | ActionContract 派生只读视图（8 值 kind 闭集）+ `scc actions` | `capir.ActionContract`（`internal/capir/action.go:16-165`）；`cmd/scc/main.go:149` | 迁入后重设计 | RFC-0020 §4.1/§4.4；spec/05 无 | OK（覆盖注册缺 → STALE-5） |
| 5 | precondition 约束两形态（闭集谓词 `require` / CEL `expression`）+ `on:` | PAT-VAL-015/016/021、EXPR-PROJ-002（`internal/diagnostic/codes.go:78,201`） | 迁入后重设计（sc-mini Constraint+on，F9/F18） | RFC-0020 §6/§7（accepted）；**spec/02 §2.6 仍写待 Level 3** | STALE-3 |
| 6 | 六环闸门（顺序 + 5+1 个 runtime 码 + 403/422） | `render/v2/actiongate.go:68-79 SixRingSpec`；`templates/laravel/overlays/action_controller.php.jet:267-273` | 父项目重设计（sc-mini 求值顺序 F10/F12 为参照） | RFC-0020 §11 + 修订件（owner 裁 A）——**同一条 ownership 判定两份文档相反** | STALE-1 |
| 7 | effects 之 service 变体（`{service, mode:sync}`、单事务、回滚、错误码透传） | CAP-005/018/019；actions.x6 `610/620` 场景 | 迁入后重设计 | RFC-0019 §3 / RFC-0020 §4.1/§13 | OK |
| 8 | effects 之 accumulate 变体（op `{add}`、数值闭集、`via` 引用解析、宿主只 transition、分区 scope） | CAP-024/CAP-006/CAP-019（`internal/bir/actions.go:47-56,126-128,202-276 validateAccumulate`） | 父项目 v1 窄槽 `TransitionHook` 声明化（非 sc-mini 直迁） | **仅 draft RFC-0021** + D-27/D-31；spec/05 §4.1 事务语义 Unspecified | GAP-1 |
| 9 | `selection` 绑定基数拒绝 | CAP-023（`internal/bir/actions.go:160-172`；`codes.go:490`） | 父项目新增（T12b 修复批） | **无 RFC、无 spec**；conformance 已钉负例（`manifest.yaml:285-306`），规则文字仅 code-mapping §4.7 注 | GAP-2 |
| 10 | `capabilities:` 应用级注册表（kind `{service}`、`usable_in {action_effect}`、inputs/outputs/errors、CAP-017 implementation 陷阱） | `internal/bir/capabilities.go:28,37,46-102`；`capir/service.go:13-37` | sc-mini `bir.Service` 拆半重组（export 半边归 §14） | RFC-0019 §3/§4/§7；spec/05 §2.2 UseSite 词汇相反（见 STALE-2） | OK（见 STALE-2） |
| 11 | usable_in 单值闭集盲区登记 + svc.021 负例钉住 | `closedset_v2_test.go:54`；service.x6 `svc.021` | 父项目 | RFC-0020 §12（含转正三条件） | OK |
| 12 | CAP-008/009/010 转 reserved（构造消除，逐码理由注释） | `codes.go:453-462 StatusReserved` | — | RFC-0020 §10/§16 Q6 owner 二裁 | OK |
| 13 | ACT-001/002 合并冲突码落地（号位预留兑现） | `pass/actions.go:106 ACT-001`；`pass/contract.go:195 ACT-002`；`codes.go:428-429` | 父项目 | RFC-0020 §10 + ADR-0001 §11 D-code-3；**spec/05 §5 仍是旧语义**（见 STALE-2） | OK |
| 14 | export 投影（列 = L1 读投影交集、filters 共享 L3 形状、format 闭集 + target 片段闸门、`scope.range`/CAP-022、CSV 流式） | `lower/export.go:24-147`；`methods/export.php.jet:47-54`；`registry.yaml exports:` 片段表 | sc-mini export service 迁入后重设计 | RFC-0019 §6 | **CONF-1**（运行时字段授权语义） |
| 15 | service 三件套产物（Contract 每次重写 / Impl once+abi / Provider generated） | `templates/laravel/overlays/registry.yaml:34-35`（条目式 `once: true, abi: {service_signature: "*"}`）；`conformance/goldens/targets/crm.once-abi.json` | sc-mini svc_contract/svc_impl 迁入 | RFC-0019 §5——**正文写顶层 once 通配列表** | STALE-4 |
| 16 | 命名切片 `scope.set` / search `slices` | 未实现（`ExportScope` 无 set；`pattern/search.go` 无 slices 参数） | — | RFC-0020 §8 owner 裁「实现推迟」 | OK（按裁定未落地，一致） |
| 17 | service 错误码透传（`ServiceCap.Errors` → 合约 `errors` → T2 失败路径） | `internal/pass/contract.go:242-244`；`capir/action.go:60 Errors` | sc-mini errors/retryable 概念迁入 | RFC-0020 §4.1（errors 行）/§13 案例 2；spec/05 无 | OK（见 STALE-2） |
| 18 | binding 缺 param 名的拒绝（KERN-007 复用） | `internal/bir/actions.go:140-143` | 父项目原生 kernel 码复用 | RFC-0020 只立法了 `from` 闭集，param 缺席判定借用 KERN-007 | OK（口径见 GAP-3 同类问题） |

枚举方式说明：以本域源码符号为准（`declaredActionKinds` / `effectModes` / `accumulateOps` / `usableInClosedSet` / `SixRingSpec` / `ActionContractKinds` / `lowerExport` / `validateCapabilities` / `checkActionReferences` / `DeriveActionContracts` 及 `actions.x6`/`service.x6` manifest），未采用任何旧清单。
验证覆盖参考（判 STALE/GAP 时的钉住面依据）：`actions.x6/scenarios/` 共 13 例（000/100/110/200/300/400/500/510/600/610/620/700/720），六环各至少一发环负例加 effects 触发/回滚/行级拒绝；accumulate 分区、CAP-023 运行时半边两处缺钉住点（分别见 GAP-1、GAP-2）。

## 3. 冲突逐条（Q1）

**CONF-CAP-ACT-SVC-1** ｜ major ｜ export 列的字段授权是「运行时单元格置空」，规范写的是「列整体被裁」

- 代码事实：`internal/lower/export.go:55-74`（`lowering.lowerExport` 只按 DP L1 `dp.ListKeys` 裁列，字段授权以 `ReadableBy` 逐列附着）；`templates/laravel/overlays/methods/export.php.jet:51-54`（文件头**无条件列出全部列** `fputcsv($out, [...'{{ c.Field }}'...])`，数据行对受限列输出 `($visible['{{ c.Field }}'] ?? false) ? $row->… : ''`——空占位）。
- 规范原句：RFC-0019 §6（`docs/rfcs/RFC-0019-declared-service-export.md:245-247`）：「**columns**：最终列集 = `columns ∩ L1 读投影 ∩ 字段授权`。……被裁字段**不出现在文件头和数据里**（S5-B T2 负例）」。
- 为何不是已裁定：DECISION-JOURNAL D-1…D-46 无相关条目；「列授权在单元格级生效」只登记在实现报告 `reports/S5-B.md:85`，BRIEF §2 的裁定源不含 planning 报告。T2 的 `body_absent` 断言（S5-B.md:151）只验证了**编译期缺席**的列（`created_at` 不在 L1），运行时受限列的「文件头缺席」从未被钉住——恰好因为实现选择了另一语义。
- 收敛方向：单构建产物服务全部角色，编译期整列裁剪不可行——应**改文档**：把 §6 的 columns 条款改写为两层（编译期 L1 交集 ⇒ 整列不存在；运行时字段授权 ⇒ 表头保留、单元格置空），并在 spec/05 吸收批一并落笔；若 owner 反而要求整列消失，则 per-subject 表头过滤是代码改法（改一处 `export.php.jet`）。
- 判 CONF 而非 STALE 的理由：代码并非「未实现某条款」——交集裁剪存在，但其**运行时形态与条款措辞相反**（置空 vs 缺席），且无裁定覆盖；同时该行为已被产物钉住（模板逐字节 generated），文档一侧必须动。
- 相邻小漂移（不另立案）：`lower/export.go:110-114` 允许 `scope.range.field` 落在 `created_at/updated_at` 等系统列（`systemDateColumns`），RFC-0019 §6 只写「MUST 为宿主 date/datetime 字段」——系统列非 BIR 字段，代码注释自辩「pattern 层接受同一集合」，属该 MUST 的未立法扩边，随 GAP-3 的条件清单重写一并收口。
- ref 差集：`rfc-audit-2026-10-18/CONFLICTS-actions.md` 未覆盖本条（其题目为文档内部）；本条为代码 vs 文档。

## 4. 规范空白与勘误逐条（Q2）

**STALE-CAP-ACT-SVC-1** ｜ **blocking** ｜ 六环 ownership 归属三份真值已漂移

同一判定（「越权访问他主体记录」）在四处文档/代码中的现值：

| 处 | 现值 | 状态 |
|---|---|---|
| `RFC-0020-action-contract.md:477`（§11 环 1 行） | 「rbac ∩ **ownership** ∩ field-security → 403」 | 与裁决一致，未改 |
| `RFC-0020-action-contract.md:481`（§11 环 5 行）+ `:104`（§4.1 guards 行） | 「结构化守卫（terminal/**ownership**）→ 422 guard_failed」 | **旧值残留，与裁决相反** |
| `RFC-0020-revision-ownership-ring.md:2-3` | 「提案（待 owner 裁决）」；§6 自述裁决通过后须回改 RFC-0020 §11/§4.1 | 状态未更新、勘误未执行 |
| 代码 + 钉住用例 | `actiongate.go:29-33,43-47`（环 1 双半、环 5 ownership_deny 为 no-op）；`scenarios/500_ring1_authorization_denied_ownership.yaml`（403） | 与 owner 裁决一致 |
| 裁定载体（DECISION-JOURNAL 外） | `S3D-PROGRESS.md:295` 裁 A、`:312` 落地 `b18c741`（RB-02 转绿） | 有效裁决，但未入任何登记裁定源 |

- 现状：owner 已裁**方案 A**（提案 → `S3D-PROGRESS.md:295,312` 裁 A 并落地 `b18c741` ✅，RB-02 转绿 403）。BRIEF §2：裁定方向不得重开——代码判 OK；但「同一条 MUST 有两份且已漂移」成立，落 STALE、blocking。
- 漂移隔离：其余 5 环中环 2/3/4/6 的环名/码/HTTP 与 `SixRingSpec`（`actiongate.go:68-79`）逐项一致；双违规验收条款（RFC-0020:487-488）在代码注释（`actiongate.go:11-15`）复述并被 `110_ring1_precedes_later_rings.yaml:1-14` 钉住（三环同犯只报环 1 码）。多真值恰好收敛于 §11 环 5 行（:481）与 §4.1 guards 行（:104）两处——勘误的最小改动面即这两行加修订件状态行。
- 裁定载体本身是漂移根因：方案 A 只落在 `S3D-PROGRESS.md:295,312` 与提交 `b18c741`，DECISION-JOURNAL 无对应 D 条目、落点台账（`docs/rfcs/README.md:69-70`）亦无此勘误记录——按 BRIEF §2 裁定方向不得重开（故不判 CONF），但这条 MUST 的「裁定源」缺位使三份文档各自漂移无人拦截；收口时台账应一并补录。
- 立法建议（不推翻裁定，只收口多源）：把修订件转为 RFC-0020 的**勘误节**（改 §11 环表第 5 行 + §4.1 guards 行；修订件状态改「已采纳（方案 A，b18c741）」并入 `docs/rfcs/README.md` 落点台账）。最小 MUST：ownership 的存在性与身份两半**必须**都由环 1 判定并返回 403 `authorization_denied`；环 5 的结构化守卫闭集**必须**只含 `terminal_state_deny`；`ownership_deny` 子句在契约 guards 中保留为**声明位**但闸门环 5 对其不判定；同一环的判定内容**禁止**在两份文档中列举不同。

**STALE-CAP-ACT-SVC-2** ｜ **blocking** ｜ spec/05 整层仍写 Unspecified，而 service/action/effects/export 已是现行产物

- 现状：`spec/05-actions-and-capabilities.md:3`（「Future Level 3; no current Profile capability MUST」）、`:34-39`（EventName/事务语义 Unspecified）、`:75 UseSite ::= expression | validation | workflow_step | entity_action | agent_tool`（与现行闭集 `{action_effect}` 词汇相反，RFC-0019 §4 已明拒 `entity_action`）、`:158-159`（ACT-001 未知 EventName / ACT-002 编排冲突——owner Q4 二裁已重定义为合并冲突并落地 `codes.go:428-429`）、`:223-231` §7 符合性表全 Unspecified、`:233`「Level 1–2 不包含本层」。落点台账（`docs/rfcs/README.md:69-70`）：0019/0020 均「accepted 未吸收」。代码现实：level-2 产物正在产出上述全部形态（本报告 §2 第 1-15 行，均有 `文件:行`）。
- 该写在哪：spec/05 §2.2（Capability/Service 条目形状）、§2.3（actions 块与派生 Contract）、§4.1（事务：sync 单事务）、§5（诊断码表 CAP-001..024 / ACT-001/002 / EXPR-PROJ-002）、§7（把「一旦引入 Capability 即 MUST」落为 Level 2 Profile 条款）；`spec/level-2-profile.md` 增加 capability/actions 节并声明与 `actions.x6`/`service.x6` 的符合性挂钩。
- 为何不是实现缺口而是 STALE：spec 侧写着的形态（UseSite 六值词汇、ACT-001/002 旧语义、ActionRule `on/when/do` 形状 §2.1/§6）正被现行代码**部分废弃**——文档在立法一个当前产物不再完全呈现的东西；而现行产物形态的完整立法只存在于 accepted RFC，未入任何 spec 落点（台账「accepted 未吸收」正是这一空档的登记名）。
- 判读边界（BRIEF §2 第三行）：spec/05 头注「Level 1–2 不包含本层」与 level-2 产物实含 actions/service 的矛盾，**不构成对 owner 既往裁定的重开**——22 个任务批从未裁定「L2 不得含 capability 层」，该句只是吸收批未完成留下的旧文。
- 最小 MUST 集合：`capabilities:` 条目 kind 闭集 `{service}`，`usable_in` 闭集 `{action_effect}`（越界 error，禁 warning）；`actions:` 块可声明 kind 闭集 `{command}` ∪ enrichment（kind 省略），结构动词显式声明报 CAP-003；effect 条目为判别式 union，恰含一个变体；副作用只经 effects 进入，command 与 effects 在同一本地事务；派生 ActionContract 为只读、排序 `(subject, name)` 且逐字节确定；服务端六环按固定顺序短路求值。

**STALE-CAP-ACT-SVC-3** ｜ major ｜ kernel Constraint 仍是旧闭集文字

- `spec/02-kernel.md:226`：「`precondition` / `postcondition` 待 Level 3」——而 `kind: precondition` + `on:` 已进 BIR/IR schema 并产出 L2 产物（`internal/pass/contract.go:291-338 attachPreconditions`；EXPR-PROJ-002 已注册 `codes.go:78`；PAT-VAL-021 `codes.go:201`）。RFC-0020 §14 明文「修订 spec 02」但未派发（台账:70）。
- 该写在哪：spec/02 §2.6。最小 MUST：constraint kind 闭集含 `precondition`；`on: [action名]` 仅 `precondition/validation` 合法（PAT-VAL-021）；`require`（闭集谓词，前后端两投影）与 `expression`（CEL，服务端唯一 + EXPR-PROJ-002 info）互斥（PAT-VAL-016）；`on` 引用宿主派生∪声明动作词汇外报 PAT-VAL-015。

**STALE-CAP-ACT-SVC-4** ｜ major ｜ RFC-0019 §5 的 once 机制文字与交付形态不符

- RFC 正文（`RFC-0019-declared-service-export.md:167-181`）裁决「顶层 `once:` 列表 + 单层通配 `app/Services/*.php`」，且 §5 拒绝方案表明拒「条目式 `once: true`」；交付实况是条目式：`templates/laravel/overlays/registry.yaml:35` `service_impl … once: true, abi: {service_signature: "*"}`，`internal/render/v2/registry.go:72-96`（Overlay.Once bool + Abi 校验）。归并方向 RFC 自己预告过（§5「条目机制由 S3b 统一交付，S5-B 允许最小挂载并登记归并点」；`reports/S5-B.md:99-101` 已登记）——故非 CONF，是 §5 正文待勘误。
- 该写在哪：RFC-0019 勘误节（§5 决定段 + 拒绝方案表划去条目式一行）。最小 MUST：一个 target 的 once 归属**只有条目式 `once: true` 一种语法**（顶层 Once 列表限 v1 管线）；`abi:` 只能出现在 once 条目上且 kind ∈ `{read_shape, service_signature}`；契约文件每次重写、不在任何 once 声明内；once 文件 abi 变更必须是 build 可见破坏（T1，golden `conformance/goldens/targets/*.once-abi.json`）。

**STALE-CAP-ACT-SVC-5** ｜ minor ｜ RFC-0020 §4.4 的 8 值 kind 闭集覆盖检查未注册（实现缺口）

- RFC 正文（`RFC-0020-action-contract.md:159`）：「`kind` 8 值闭集注册 `CheckV2ClosedSetCoverage`」；实查 `internal/conformance/closedset_v2_*.go` 注册项只有 guard_kind / org_scope / constraint_kind / field_type / relation_strength 等，**无 action kind / binding source 集合**；`capir.ActionContractKinds`（`internal/capir/action.go:162-165`）除自身包外零消费。按 BRIEF §2 属「accepted 条款未实现」，登记不判冲突。落点：随 spec/05 吸收批注册 `v2.action_kind`（8 值）与 `v2.binding_source`（4 值）两组覆盖。

**GAP-CAP-ACT-SVC-1** ｜ major ｜ accumulate effect 已被代码强制执行，立法停留在 draft RFC-0021

- 事实：声明面/校验面/产物面全链路可作者使用（`internal/bir/actions.go:43-56,99-129,202-276`；`pass/contract.go:215-229`；`action_controller.php.jet applyEffects` + transition 路径调用；actions.x6 manifest 含 command-mount 负例；RC-02 转绿 `reports/RC-02-impl-report.md`）。规范侧：`RFC-0021-accumulating-effect.md:5` Status=**draft**；D-27/D-31 记「本轮不实现」而实现批 `92fce5c`（2026-10-11）早于裁决落盘（2026-10-15）——代码随后逐条**符合**裁决（Q1 transition-only=CAP-006 挂载拒绝 `actions.go:126-128`；Q3 `{add}`；Q8 分区 scope `RC-02-impl-report` §③），故无冲突，但**能力的现行规范是一份未升 accepted 的 draft + planning 报告 + Go 注释**，spec/05 §4.1 事务语义表仍是 Unspecified。
- 钉住侧的验证缺口：RFC-0021:353 要求 Q8 经 T2 跨角色负例验证（例 TN-05：租户 A 的 receipt 指向租户 B 的 order ⇒ 不得改写 B 的行），但 `conformance/` 全树 grep `TN-05|cross_tenant` 零命中——`actions.x6/scenarios/` 清单止于 `720_row_level_denied`（行级字段拒绝，与 accumulate 分区无关）；现行证据只有 `RC-02-impl-report.md:54-87` 的编译产物片段推演（对应代码现坐标 `templates/laravel/overlays/action_controller.php.jet:172-182`，报告引 `templates/laravel.v2/...` 为 C2 改名前旧路径）。draft 条款既无 accepted 地位、其 MUST 的负例验证又未钉住——GAP-1 判 major 的第二理由。
- 建议：owner 批文将 RFC-0021 升 `accepted`（§14 补一句「实现批 92fce5c 先于裁决、裁决追认」的勘误），并入 STALE-2 的 spec/05 §4.1/§5 吸收。最小 MUST：effect 条目恰含一个变体（违者 CAP-019、空者 CAP-005）；`op` 闭集 `{add}`，`sub/set` 未经 RFC 禁止落地；`target.field`/`value.field` 类型 ∈ 数值闭集 `{integer,decimal,money,quantity}`，禁浮点；引用不解析报 CAP-024；本轮宿主只允许派生 lifecycle transition，command 挂载必须编译期拒绝（CAP-006）；累计与主体变更同事务、回滚不得残留；目标行解析 MUST 施加 multi-company 分区 scope 并经 T2 跨角色负例验证；BIR/CapIR 禁止声明舍入（归 target）。

**GAP-CAP-ACT-SVC-2** ｜ major ｜ CAP-023（selection 基数拒绝）无任何 RFC / spec 条款

- 事实：现行编译错误、作者可触发（`internal/bir/actions.go:160-172`；`codes.go:490`「new issue number」；commit `34e497e` 2026-10-10）。`grep -rn CAP-023 spec/ docs/rfcs/` 仅命中 RFC-0021 F15 的**现状转述**，非立法；唯一规范性描述在 `code-mapping.md` §4.7 新增号注（「T12b-selection-binding 修复批」）——planning 层。RFC-0020 §11 环 6 只立法了 binding_complete（非空数组），未立法「selection 投喂单值入参 ⇒ 声明层拒绝」这条基数规则。
- 行为已钉住、规则未立法：`actions.x6/manifest.yaml:285-306` 负例 `act.cap023_selection_delivered_to_service_input`（status: pass，`expect_codes: [CAP-023]`、`expect_no_publish: true`）与 `input/business.ir.yaml:46-58` 注释完整解释了「selection 是行集、service 入参是单值」的基数论证——但按 BRIEF §2，conformance 场景与其注释是**验证载体不是立法载体**，规则文本仍无任何 spec/RFC 出处；且该负例只覆盖编译期拒绝，「运行时禁止取首元素静默降基数」一侧无独立钉住点（见 §5）。
- 该写在哪：spec/05 §5 诊断表（随吸收批）+ RFC-0020 勘误节（§4.1 bindings 段补一行）。最小 MUST：`from: selection` 的绑定**禁止**对应 effect service 的任何 input 名（CAP-023 error）；不投喂 service 入参的 selection 绑定合法、仅由环 6 判非空；运行时**禁止**以「取首元素」静默降基数。

**GAP-CAP-ACT-SVC-3** ｜ minor ｜ CAP-015/019 的触发条件清单已被代码超出（口径不完整）

- 事实：`codes.go:486`（CAP-019 现义含 param **name** 模式、error code UPPER_SNAKE、effect mode、binding source、accumulate 形状共 8 项——RFC-0019 §7 表只列 format/range.field/param type/required+from；错误码形状与 param 名两项来自 `capabilities.go:42,86,114-116` 的注入面理由，无条款）；`lower/export.go:76-78`（交集后**空列集**报 CAP-015——RFC-0019 §7 CAP-015 只写「列名不解析」）；`lower/export.go:87`（filter 不在 L3 请求面时报 WIRE-007，其 Meaning 未提 export：`codes.go:506`）。
- 该写在哪：RFC-0019 §7 勘误 + spec/05 §5。最小 MUST：CAP-019 的条件**必须**逐项列举（含标识符模式与错误码模式，理由是拼入产物）；空列集与不可服务的 filter 各自的码**必须**成文；诊断码的 Meaning 必须覆盖其全部现行触发点。

## 5. 未取证与残余不确定性

- **未实跑**（遵 BRIEF §5，全量 `targets.x6` 禁跑）：`actions.x6`/`service.x6` 本域窄检查未在本会话执行，以报告历史基线为证（`RFC-0020-revision-ownership-ring.md:97-103` PASS 95；`RC-02-impl-report.md` ② PASS 99 + `targets.x6` PASS 84）；CONF-1 的 T2 断言细节取自 S5-B 报告文字，未现场复跑 body_absent 场景。
- RFC-0020 §4.4「同一语义不同声明顺序 ⇒ Contract 输出逐字节一致」的确定性 golden：只确认了排序实现（`contract.go` 输出按 `(subject, name)`）与 `scc actions` 视图存在（`cmd/scc/main.go:149`），未做换序差分实跑。
- CAP-023 的运行时半边（「禁止取首元素静默降基数」）未取证：conformance 只有编译期负例 `expect_no_publish`，运行时分支按声明层设计不可达，但**无独立钉住点证明产物里不存在降基数路径**——吸收批立法时应把这条写为环 6/执行层的显式 MUST 并补构造。
- enrichment 声明 kind 与派生 kind 不符 → ACT-002 的分支（RFC-0020 §4.2）：因 CAP-003 已拒一切非 command 声明 kind，该 ACT-002 子条件疑似**不可达**；未逐一构造负例验证，留待吸收批核措辞（若不可达应在 RFC 标注，避免立法死分支）。
- `transition.cases[].guard` 与环 3 求值、`field_rules` 可编辑切片对 WriteProjection 的收窄（`contract.go:392 caseEditable`）行为与 RFC-0020 §7 相符性做了读码级核对，未做产物级抽查。
- 跨域指针（不在本域立案）：guard 裁剪与权限半轴细节归 `CAP-PERM`；`:id` 路由词法与 `/commands/{action}` 端点形状归 `CAP-TARGET-INFRA`（RFC-0016 本身仍是 draft，其端点身份键规则与本域 `lower/endpoint.go` 的关系不在本题）；overlay/position 呈现词汇被 RFC-0020 §4.2 排除在 BIR 外的执行归 `CAP-PRESENT`；service param `reference.target` 的类型系统归 `CAP-KERN-TYPES`；templates 目录 v2→laravel 改名（C2 批）造成的 RFC/报告路径漂移未逐条列出。

<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->
