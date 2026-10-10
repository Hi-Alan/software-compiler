# S5b-B-6 — Action 六环 ring 1–5 真实实现 + `actions.x6` 一致性扩展

- 批次：S5b-B-6（Action Contract 阶段 B 收尾批）
- 日期：2026-10-10
- 权威依据：`README.md`（§3/§4/§5）、`00-decisions.md`、`tasks/S5b-action-contract.md`、
  `reports/S5b-A.md`、`reports/S5b-B.md`（§Notes for downstream (B-6)）、
  `00-decision-rfc0020-review-2026-10-09.md`（Q1–Q6）、`docs/rfcs/RFC-0020-action-contract.md`（§6/§7/§11）
- 结论：**完成**。ring 1–5 由「`return null` 透传桩」变为真谓词；新建 `conformance/extensions/actions.x6`
  （T0 18 / T1 2 / T2 9，共 29 项，0 skipped）；逐环证伪全部落地；既有扩展零回退。

---

## 1. 做了什么

### 1.1 ring 1–5：从桩到真谓词

B-4 交付的 `ActionController::GATE` 里，ring 6（`binding_complete`）是真实现，ring 1–5 是
`?string` 返回值恒为 `null` 的透传桩。本批把五个桩替换为从 **Canonical Action Contract** 读取事实的谓词。

谓词事实的唯一来源是 CapIR 的派生契约（`internal/capir`），不是 wire：wire（`internal/projection/wire`，
L4）只携带路由与调用点事实（method/path/bindings/effects），**不**携带"哪些角色被授予""这个 case 的可写切片
是什么""挂了哪些 precondition / guard"。因此本批新增了一条从编译器到渲染器的契约通路：

| 落点 | 改动 |
|---|---|
| `internal/render/v2/pipeline.go` | `Renderer` 增加 `Contracts *capir.Document`（nil 合法：此时 gate 只渲染 TIR 能填的部分）+ `SetActionContracts` |
| `internal/compile/compile.go` | v2 管线在 `SetWire` 之后调用 `backendRenderer.SetActionContracts(check.Capability)` |
| `internal/render/v2/context.go` | `AppContext` 增加 `ActionGates []ActionGateView` |
| `internal/render/v2/context_actions.go`（新） | `ActionGateView`：wire 面 ∪ 契约面 ∪ TIR 物理名的连接表；`buildActionGates` / `attachPermissions` / `attachCases` / `attachContractFacts` / `attachTIRGuards` / `attachInput` / `routePathOf` |

五个 ring 的谓词与事实来源：

| ring | code / http | 谓词 | 事实来源 |
|---|---|---|---|
| 1 authorization | `authorization_denied` / 403 | rbac 授予角色 ∩ ownership 存在半（记录带 owner） | `tir2.PermissionPolicy.Roles` + `OwnershipField/OwnershipActions` |
| 2 parameters_valid | `parameters_invalid` / 422 | 请求体 ⊆ 该 action 的输入契约（L1 写投影：create/update 用 `WriteProjection`；transition 用 case 的 `editable` 切片；command 用非 path 绑定参数） | `ActionContract.WriteProjection` + `caseEditable`（RFC-0020 §7） |
| 3 case_allowed | `case_not_allowed` / 422 | 当前状态命中某个 case 的 `from`，且该 case 的边 guard（CEL）成立 | `tir2.Transition.Rules` / `FieldRules` |
| 4 preconditions | `precondition_failed` / 422 | 闭集谓词 `require`（十算子）或 CEL `expression`，Constraint 的 message 透传 | `ActionContract.Preconditions`（RFC-0020 §6 两种形式互斥） |
| 5 action_guards | `guard_failed` / 422 | CEL guard 合取 + 两个结构化族 `terminal_state_deny` / `ownership_deny`；`all_within_tenant` 宽授予覆盖 ownership | `ActionContract.Guards` + `tir2.Guard` |

两条刻意的设计约束：

- **field-security 不进 ring 1**。声明层的字段授权已经切进输入契约（DP L1 写投影 = PS ∩ 字段授权），
  所以"这个字段此处不可改"由 ring 2 用 `parameters_invalid` 表达。ring 1 再查一遍会遮蔽 ring 2 的码。
- **未知算子/未知 guard 族 = 拒绝，绝不 fail open**。`predicateHolds` 的 `default:` 返回 `false`
  （带可见 message），CEL 求值失败同样是"不成立"。门禁唯一不能有的失效模式是静默放行。

### 1.2 一个门，两条路：ring 在每条到达 action 的路由上都跑

ring 函数改为 `public static`，由统一入口 `ActionController::gate()` 调度。三条路由现在共用同一张注册表：

| 路由 | 到达方式 | 改动 |
|---|---|---|
| `POST {base}/commands/{action}` | `ActionController::run()` | `scc_api.php.jet` 现在用 `.RoutePath`（剥掉 `/api` 前缀）并注入 `->defaults('actionId', '<Key>')` |
| `POST {base}/:id/transitions/{action}` | `Api/*Controller::transition()` | 把已 `lockForUpdate()` 的行交给 `gate()`（B-4 已有） |
| `PUT/DELETE {base}/:id` | `update()` / `destroy()` | **本批新增**：`methods/update.php.jet`、`methods/delete.php.jet` 开头委派 `gate()` |

第三条是补全而非扩张：`Order.update` / `Order.delete` 的契约里带着 `terminal_state_deny` 与
`ownership_deny`，但 B-4 只把 gate 接到了 transition 与 command 上——这两个 guard 族**在运行时不可达**，
是死声明。补上之后，"终态不可删"从声明变成了可执行的事实（见 §4 的 ring5t 场景）。

---

## 2. 变更文件清单

新增：
```
internal/conformance/actions.go                         # actions.x6 运行器（T0/T1/T2）
internal/render/v2/context_actions.go                   # ActionGateView 连接表
conformance/extensions/actions.x6/manifest.yaml         # T0 清单（16 负 / 2 正）
conformance/extensions/actions.x6/input/business.ir.yaml# 样本
conformance/extensions/actions.x6/scenarios/*.yaml      # 9 个 T2 场景
docs/planning/integrate-sc-mini/reports/S5b-B6.md
```

修改：
```
internal/compile/compile.go                             # SetActionContracts 接线
internal/conformance/runner.go                          # 扩展白名单 + 分发
internal/render/v2/context.go                           # AppContext.ActionGates
internal/render/v2/pipeline.go                          # Renderer.Contracts
templates/laravel.v2/overlays/action_controller.php.jet # ring 1–5 真实现 + 静态 gate()
templates/laravel.v2/overlays/controller.php.jet        # HttpResponseException 导入条件
templates/laravel.v2/overlays/methods/update.php.jet    # 委派 gate()
templates/laravel.v2/overlays/methods/delete.php.jet    # 委派 gate()
templates/laravel.v2/overlays/scc_api.php.jet           # 命令路由：RoutePath + actionId
templates/laravel.v2/skeleton/app/Services/CelEvaluator.php  # + evaluateBool（供 CEL ring 复用）
```

未触碰（纪律）：`templates/vue.v2/**`、`templates/*cap.v2/**`、`templates/gin.v2/**`、
`internal/projection/**`、`docs/rfcs/**`、其他 conformance 扩展、README 索引状态。
工作区里 `internal/render/v2/context_frontend_action.go`、`target.go`、`go.go`、`go_test.go`、
`templates/gin.v2/**` 属并行批（B-5 / gin v2）的在飞改动，本批未提交。

---

## 3. 一致性扩展 `actions.x6`

### 3.1 三层

`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance actions.x6`：

```
  ✓ actions.x6.negative_patch.act.cap001_bad_action_name
  ✓ actions.x6.negative_patch.act.cap002_duplicate_action
  ✓ actions.x6.negative_patch.act.cap003_kind_outside_closed_set
  ✓ actions.x6.negative_patch.act.cap004_undeclared_entity
  ✓ actions.x6.negative_patch.act.cap005_command_without_effects
  ✓ actions.x6.negative_patch.act.cap006_effects_on_structural_verb
  ✓ actions.x6.negative_patch.act.cap007_orphan_enrichment
  ✓ actions.x6.negative_patch.act.cap018_undeclared_service_effect
  ✓ actions.x6.negative_patch.act.act001_id_collision
  ✓ actions.x6.negative_patch.act.act002_non_monotone_binding
  ✓ actions.x6.negative_patch.act.val015_on_unknown_action
  ✓ actions.x6.negative_patch.act.val016_predicate_shape
  ✓ actions.x6.negative_patch.act.val021_on_unsupported_kind
  ✓ actions.x6.negative_patch.act.crud001_actions_outside_closed_set
  ✓ actions.x6.negative_patch.act.crud002_duplicate_verb
  ✓ actions.x6.negative_patch.act.crud003_without_list
  ✓ actions.x6.positive_patch.act.000_base_compiles
  ✓ actions.x6.positive_patch.act.expr002_cel_precondition_degrades
  ✓ t1.action_verify.actions.laravel.build_and_routes
  ✓ t1.action_verify.actions.laravel.service_contracts
  ✓ t2.action_behavior.actions.approve_allowed
  ✓ t2.action_behavior.actions.ring1_authorization_denied
  ✓ t2.action_behavior.actions.ring1_precedes_later_rings
  ✓ t2.action_behavior.actions.ring2_parameters_invalid
  ✓ t2.action_behavior.actions.ring3_case_not_allowed
  ✓ t2.action_behavior.actions.ring4_precondition_failed
  ✓ t2.action_behavior.actions.ring5_guard_failed_ownership
  ✓ t2.action_behavior.actions.ring5_guard_failed_terminal
  ✓ t2.action_behavior.actions.ring6_binding_incomplete
  extension: actions.x6
  T0 compiler: 68 passed, 0 skipped      # = 基线 50 + actions.x6 的 18
  T1 target static: 2 passed, 0 skipped
  T2 behavior: 9 passed, 0 skipped
```

- **T0**（编译器层，目标无关）：16 个 `negative_patch` 各偏离一处声明、钉一个码（CAP-001..007、
  CAP-018、ACT-001/002、PAT-VAL-015/016/021、PAT-CRUD-001..003），全部 `expect_no_publish: true`；
  2 个 `positive_patch`：基线干净编译 + CEL 形式 precondition 降级为 `EXPR-PROJ-002`（info 级，不拒绝）。
- **T1**（laravel v2 静态层）：跑目标自己在 `target.v2.yaml` 里声明的 `verify:`（`build_and_routes`、
  `service_contracts`）——产物能 build、`route:list` 能解析、服务契约完整。
- **T2**（行为层）：一个 runtime session，9 个场景，逐个 reset + re-prepare。

**T0 正例没有复用 `RunPositivePatchCases`**：那个 helper 走 v1 管线并要求 `result.Projection` 非空，
而 v1 在样本没有 `presentation.yaml` 时按设计返回 nil（`compile.go:603`）。service.x6 之所以没踩到，
是因为它的运行器只调 `RunNegativePatchCases`（`runner.go:580`）——它的 manifest 里那条正例从未被执行。
actions.x6 的正例改走自己的 v2 路径，断言"编译干净 **且 L4 wire 段存在**"（后者才是本扩展真正的主张）。

### 3.2 样本

`conformance/extensions/actions.x6/input/business.ir.yaml`：一个 `Order`（含 `principal` 型的 `owner`、
`enum` 的 `status`）、一个 `capabilities:` 服务 `record_approval_notification`、一个 `actions:` 命令
`archive_orders`（`selection` + `body` 绑定），以及 crud + lifecycle（draft→pending→approved/rejected，
`terminal: [approved, rejected]`，`field_rules.pending.editable: [remark]`）+ ownership（`approve` 在内）
+ rbac（sales/manager/viewer）+ 一条 `on: [approve]` 的 precondition。一个宿主就把五个 ring 都压上了真谓词。

### 3.3 为什么必须有一个正例

其余 8 个场景断言的都是"应当拒绝"。一个**拒绝一切**的门禁——正是本批替换掉的桩态，也是"ring fail-open
成 deny"这类失效模式——会让它们全绿。所以 `000_approve_allowed` 断言的是**状态真的变了**
（`status == approved`），不是只断言 200：200 但行还停在 `pending` 同样算失败。

---

## 4. 逐环证伪记录（篡改 → 红 → 恢复 → 绿）

桩态下端点恒 200/恒拒，一致性若绿即为假绿。本批对每个负例做了两层证伪。

**篡改方式**：把 `ActionController::gate()` 的首行注入 `return null;`——即把五个 ring 全部退回 B-4 的
透传桩（这正是"假绿"要防的状态），其余一切不变。

### 4.1 产物层（同一份编译产物、同一组请求，只动 gate）

在 `scc-acceptance-php:8.4` 容器内实测（真 gate 与桩 gate 各跑一遍完整 9 请求）：

| 场景 | 断言 | 真 gate 实测 | 桩 gate 实测 | 判定 |
|---|---|---|---|---|
| `approve_allowed`（正例） | 200 + `status=approved` | 200 `status=approved` | 200 `status=approved` | 绿→绿：证明下面的红不是"全红" |
| ring1 viewer 审批 | 403 `authorization_denied` | 403 `authorization_denied` | 403，body 无 `code`（裸 `abort(403)`） | **红** |
| ring1 双重违反 | 403 `authorization_denied` | 403 `authorization_denied` | 403，body 无 `code` | **红** |
| ring2 传 `amount` | 422 `parameters_invalid` | 422 `parameters_invalid` | **200 已放行**（amount 被静默丢弃） | **红** |
| ring3 draft 上审批 | 422 `case_not_allowed` | 422 `case_not_allowed` | 422 `Illegal lifecycle transition.`，无 `code` | **红** |
| ring4 无行项目 | 422 `precondition_failed` | 422 `precondition_failed` | **200 已放行**（无行项目也批了） | **红** |
| ring5 别人的记录 | 422 `guard_failed` | 422 `guard_failed` | 403 裸 `abort`，无 `code` | **红** |
| ring5 终态删除 | 422 `guard_failed` | 422 `guard_failed` | **204**（终态行被真的删掉） | **红** |
| ring6 缺 selection | 422 `binding_incomplete` | 422 `binding_incomplete` | 422 `service_error`（错误码） | **红** |

五个 ring 全部翻转，每条负例都是**真拒绝**，不是桩态巧合。

### 4.2 运行器层（一致性必须真的变红）

把同一处篡改写进 `templates/laravel.v2/overlays/action_controller.php.jet`，重建后跑
`regress.sh conformance actions.x6`：

```
FAIL  conformance actions.x6
conformance failed: t2.action_behavior.actions.ring1_authorization_denied: scenario
"ring1_authorization_denied": request POST http://127.0.0.1:57141/api/orders/1/transitions/approve:
json path "code" must equal authorization_denied but is absent
```

与 §4.1 表里的桩态实测逐字一致。排序在前的 `approve_allowed`（正例）仍然通过——运行器不是"什么都红"。
**恢复**模板后重跑 → `PASS`（见 §3.1）。

> 说明：运行器在首个失败场景即返回，因此一次运行只能看到第一条红。逐环的红由 §4.1 的产物层实测覆盖
> （同产物、同请求、只改 gate），运行器层的红由上面这条证明 harness 确实会失败。

---

## 5. 诊断码变化

**没有新增诊断码。** 六个运行时环码（`authorization_denied` / `parameters_invalid` /
`case_not_allowed` / `precondition_failed` / `guard_failed` / `binding_incomplete`）是 B-4 就写在
`GATE` 常量表里的契约词汇，本批未新增闭集值；编译期码（CAP-001..007/018、ACT-001/002、
PAT-VAL-015/016/021、PAT-CRUD-001..003）全部由既有实现发出，本批只给它们补上了负例钉子。

B-4 报告的 "Notes for downstream (B-6)" 点名的 **CAP-002** 已在 `act.cap002_duplicate_action` 上钉住
（同 `(entity, name)` 重复 → CAP-002，`expect_no_publish: true`），实测通过——它不是待补项，是已覆盖项。

## 6. 黄金文件

**零漂移。** `git status --short` 中无任何 `testdata/` `goldens/` `conformance/**/expected/` 条目。
新增的 `AppContext.ActionGates` 与 `Renderer.Contracts` 不进任何既有黄金（黄金比对的是 IR 与已声明的
产物清单，不是渲染上下文）。全量 conformance 与 `go test` 均未触发 regen 需求。

---

## 7. 验收命令与结果

```
.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
  → [build] scc -> /tmp/scc-regress/scc

.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance actions.x6
  → PASS  conformance actions.x6        （T0 68/0、T1 2/0、T2 9/0，29 项全绿 0 skipped）

.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance \
      presentation.x6 wire.x6 reporting.x6 service.x6 actions.x6
  → PASS  （T0 139/0、T1 2/0、T2 9/0）

scc conformance --extension reporting.x6   → T0 compiler: 77 passed, 0 skipped
scc conformance --extension service.x6     → T0 compiler: 66 passed, 0 skipped
scc conformance --extension wire.x6        → T0 compiler: 51 passed, 0 skipped
scc conformance --extension presentation.x6→ T0 compiler: 77 passed, 0 skipped
scc conformance（无 --extension，基线）      → T0 compiler: 50 passed, 0 skipped
```

既有扩展零回退（77 / 66 / 51 与派发前一致，基线 T0 50/0）。

```
go test -count=1 ./...
  ok   internal/compile        ok   internal/conformance
  ok   internal/pass           ok   internal/projection
  ok   internal/projection/wire
  FAIL internal/render/v2      ← 4 条，全部是 gin.v2（并行批在飞）
  FAIL templates/gin.v2/skeleton/scc [setup failed]  ← 同上
```

`internal/render/v2` 的 4 条失败全部来自 `go_test.go` 的
`TestGoStrEmbedsSafely` / `TestGinTarget*`，报错是 `read ../../templates/gin.v2/target.v2.yaml:
no such file or directory`——并行批正在重写该文件（其间还出现过 `render2.Discover` 因同一文件瞬时缺失
而失败的编译中断）。**非本批引入，未修**（`templates/gin.v2/**` 不在本批所有权内）。剔除这 4 条后
`internal/render/v2` 全绿。

框架/运行时断言（Laravel 路由前缀归一化、ring 的 HTTP 码与 body）全部在
`scc-acceptance-php:8.4` 容器内实跑，未从模板源码推断（`--pull=never`，未 pull/build 镜像）。

---

## 8. RC-02 判定（只判定，不扩范围）

**结论：本批不闭合 RC-02，保持 pending。**

RC-02（OTC：Receipt 完成 → SalesOrder.`received_cents` 累加）在 `capability-matrix.md` 里归在
`transition_hooks`（窄槽），语义是**跨记录声明式累计**：Receipt 进入 `complete` 时，把金额**累加**
到另一张单的 `received_cents` 上。

本批交付的是"命令 effect 在同一 `DB::transaction` 内同步调用 S5 Declared Service"。对照三项必需件：

| 必需件 | 状态 | 说明 |
|---|---|---|
| ① 事务基底（effect 与主变更同事务，环失败/服务报错即回滚，服务错误码透传） | **已交付**（B-4 + 本批 ring 全部接上后闭环） | 这是 RC-02 的前置条件，不是 RC-02 本身 |
| ② 声明式**累计**语义（目标字段 + 累加算子 + 来源表达式） | **缺** | effect 词汇只有 `service` + `mode`（且 `mode` 闭集里当前只有 `sync`），没有任何算术/累加运算符，也没有"写回哪张表的哪个字段"的声明位 |
| ③ effect 挂在 **transition** 上并**跨记录**写 | **缺** | 当前 effect 的参数只从请求绑定（`path`/`body`/`selection`/`subject`）解析，没有"目标记录"与"增量"的概念；RC-02 需要的是 Receipt→SalesOrder 的跨实体写 |

**消费路径**（待 ② 落地后）：谓词侧无需改动——effect 在所有 ring 通过后、在 B-4 已有的那个
`DB::transaction` 内执行，事务与回滚语义现成；要加的是声明面的累计算子 + lowering 把它编译成
`UPDATE ... SET received_cents = received_cents + :delta` 的 effect 步骤。

**待补的负例**（② 落地时应一起钉）：`received_cents` 在 Receipt 回滚后**不得**残留增量——即"服务报错 →
事务回滚 → 累计值不变"。这条负例现在写不出来，因为 ② 不存在；它不是被遗忘，是无对象可断言。

---

## 9. 发现（任务外，未修）

1. **`ActionController` 的基类从未被解析**（已修，属本批范围内）：B-4 生成的文件写的是
   `class ActionController extends Controller`，而它位于 `App\Http\Controllers\Generated` 命名空间——
   未加 `use App\Http\Controllers\Controller;`，解析成 `...\Generated\Controller`，类不存在 → 500。
   因为 B-4 之前没有任何路由真正加载过这个类，缺陷一直不可见。本批加 import 后 T2 才第一次跑通。
   → 教训与 §4 同源：**没有运行时消费者的生成代码，"能编译"不等于"能加载"**。
2. **CEL ring 的强制转换原本是第二份实现**：`celTrue` 自带一套类型强转，与 `CelEvaluator::coerceVars`
   并存。已改为复用 `CelEvaluator`（新增 `evaluateBool`），消除"同一份请求字符串在两处被解释成不同类型"
   的可能。
3. **未接 gate 的路由 = 死声明**：`update`/`delete` 的 guard 在 B-4 之后仍不可达（见 §1.2）。已补，
   但同类风险值得扫一遍：任何进入 `ActionContract.Guards`/`Preconditions` 却无路由调用 `gate()`
   的 action，都是声明了不执行的强语义。
4. **`RunPositivePatchCases` 对无 PS 样本必然失败**：v1 管线在无 `presentation.yaml` 时按设计返回
   nil Projection（`compile.go:603`），而该 helper 硬要求非空。service.x6 manifest 里的正例之所以
   从来没红，是因为它的运行器根本没调这个 helper（`runner.go:580`）——**一条从未被执行的正例**。
   本批未改 service.x6（不在所有权内），登记给 owner。
5. **`templates/gin.v2` 在飞导致 `render2.Discover` 瞬时失败**：并行批重写 `target.v2.yaml` 期间，
   任何 v2 编译（含本扩展）都会因 `open templates/gin.v2/target.v2.yaml: no such file` 中断。
   已复现两次，非本批问题。

---

## 10. 未完成项

1. **前端（vue v2）入口未建**（派发要求：B-5 先落地）。应加在：
   - 渲染侧：B-5 的 `internal/render/v2/context_frontend_action.go`（`FrontActionView`）→
     `templates/vue.v2/overlays/api.ts.jet` 的调用点面，以及 `list.vue.jet` / `form.vue.jet` 的
     UI 可见性（`UI visible = PS 场景 ∧ allowed 的可投影部分`）。
   - 一致性侧：`internal/conformance/actions.go:runActionsTargetLayers` 的 `compile.Options` 补上
     `FrontendTarget: "vue-tdesign"`，把 vue.v2 目标自己声明的 `verify:` 跑成
     `t1.action_verify.actions.vue-tdesign.*`；UI 行为断言再作为 `scenarios/*.yaml` 加入 T2。
   - 注意：本批的 T0/T1/T2 全部只编译后端目标，正是为了不与 B-5 的在飞模板互相阻塞。
2. **RC-02**：见 §8，保持 pending。
3. **CAP-008/009/010**：按 RFC-0020 §10 已被构造消除，保持保留号位，未在本批激活。
4. gin.v2 相关 `go test` 失败（并行批在飞），待其落地后重跑 `go test -count=1 ./...` 复核。
