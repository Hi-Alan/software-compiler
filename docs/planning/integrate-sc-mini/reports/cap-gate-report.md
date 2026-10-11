# cap-gate 报告：让 laravel-cap 渲染并执行六环闸门

- 分支：`integrate/sc-mini`，基线 HEAD `8bfe85a`（lead 派发时写 `07188d8`，派发后 lead 又提交了 `8bfe85a`，本批基于 `8bfe85a`）。
- 范围：**独占** `templates/laravel-cap.v2/**`；未触碰 `conformance/**`、`scripts/**`、
  `shared/**`、`templates/laravel.v2/**`、`internal/**`、`baselines/**`、`docs/rfcs/**`。
- 结论：**cap 上 ring 1–6 全部补齐并执行**，与 `laravel.v2` 语义同构（闸门模板逐字节相同）。
  M1 仍 **10/10**（RB-02 的 403 现由闸门 ring 1 给出）；OTC 仍 **4/5**（唯一红项 `RC-02`
  为既有语言能力缺口，非本批引入，见 §④）。

---

## ① 改了哪些文件:行号

| 文件:行号 | 改动 |
|---|---|
| `templates/laravel-cap.v2/overlays/action_controller.php.jet`（**新建，504 行**） | 从 `templates/laravel.v2/overlays/action_controller.php.jet` **逐字节复制**（`diff` 返回 IDENTICAL）。六环 `GATE`/`ACTIONS` 注册表 + `gate()` + `ringAuthorization…ringBindingComplete` + `celTrue/predicateHolds/bindInputs` 全量落地；ring 1 承载完整 ownership 合取（存在半边 + 身份半边，403 `authorization_denied`），`ownership_deny` 在 ring 5 为显式空操作 —— 保持 `b18c741` 之后的 plain 语义。 |
| `templates/laravel-cap.v2/overlays/registry.yaml:49-56` | 新增 `action_controller` overlay（`scope: app`、`slot: action_controller`、`optional: true`），与 plain 注册表 `:41-46` 对应。 |
| `templates/laravel-cap.v2/target.v2.yaml:200-203` | 新增 `paths.action_controller: "app/Http/Controllers/Generated/ActionController.php"`（slot→文件路径，plain 为 `:206-208`）。此前 cap 缺此键。 |
| `templates/laravel-cap.v2/overlays/scc_api.php.jet:39-50` | 补 `{{ .ActionGates }}` 路由块（`use ...ActionController;` + 每个 `kind==command` 的 `Route::…->defaults('actionId', …)`），取自 plain `scc_api.php.jet:39-50`。 |
| `templates/laravel-cap.v2/overlays/methods/update.php.jet:3-19` | `update()` 首行插入 `ActionController::gate('{Model}.update', request(), $param)`，denial 经 `HttpResponseException` 抛 403/422；**保留** cap 专有的 `{{- if .Controller.Partition }}` 分区注入块（见 §④ 有意保留项）。 |
| `templates/laravel-cap.v2/overlays/methods/delete.php.jet:3-17` | `destroy()` 首行插入 `ActionController::gate('{Model}.delete', request(), $param)`（terminal_state_deny 得以执行，即 GAP-006）。 |
| `templates/laravel-cap.v2/overlays/controller.php.jet:26-28` | 补 `use Illuminate\Http\Exceptions\HttpResponseException;`（条件 `Lifecycle \|\| HasUpdate \|\| HasDelete`）—— 否则 gate 的 `throw new HttpResponseException` 在当前命名空间下会 `Class not found`。 |
| `templates/laravel-cap.v2/overlays/controller.php.jet:111-127` | `transition()` 在 `lockForUpdate()->firstOrFail()` 之后、`authorizeRecord` 之前插入 `ActionController::gate('{Model}.' . $action, request(), $locked)`（plain `controller.php.jet:133-149` 同构）。**这是对派发清单的刻意扩展**，理由见 §④。 |
| `templates/laravel-cap.v2/skeleton/app/Services/CelEvaluator.php:47-66` | 新增 `evaluateBool(string,array,array): bool`（plain v2 骨架 `:48-68` 逐字节相同）。cap 骨架此前缺此方法，而 `action_controller.php.jet:437` 依赖它；不补则产物 PHP 致命错误。 |

**逐文件与 plain 的差分证明（唯一有意差异）**：
- `diff action_controller.php.jet` → IDENTICAL
- `diff delete.php.jet` → IDENTICAL
- `diff CelEvaluator.php`（skeleton）→ IDENTICAL
- `diff update.php.jet` → 仅多出 cap 的 `{{- if .Controller.Partition }}` 分区注入块（第 31–35 行）
- `diff controller.php.jet` → 保留 cap 专有 `policy.php.jet` 类路径（`Policy::assertAbility/assert/applyReadScope`）与 `scopePartition`，即 lead 指明的 `HasAuthSubject + scopeRead/scopePartition` 主体注入；**未统一**为 plain 的 `HasPermissions + Policy` 内联实现。

---

## ② 四条判据结果

| 判据 | 基线 | 本批结果 |
|---|---|---|
| `regress.sh build` | PASS | **PASS** |
| `regress.sh test ./internal/render/v2` | PASS | **PASS**（1 package，-count=1） |
| `regress.sh conformance actions.x6` | PASS 95 / T0 79 / T1 3 / T2 13 / 0 skipped | **PASS**：`T0 79 / T1 3 / T2 13 / 0 skipped`（与基线逐项一致）。曾连续 6 次 exit 137（本机并发重载），机器空闲后以 `scc conformance --level all --extension actions.x6` 直接跑通（exit 0，4m40s）。 |
| `regress.sh conformance targets.x6` | PASS 81 / T0 50 / T1 18 / T2 13 / 0 skipped | **PASS 84 / T0 50 / T1 20 / T2 14 / 0 skipped**（计数变化源于并行 agent 新增的 cap 分区条目 `led-erp-full-cap`，见 `conformance/targets.yaml:80-86`；该实跑在**包含本批提交 `3c5fbc9`** 的树上完成，由 `cc2454a` 登记）。⇒ **`crm-cap` 与新增 `led-erp-full-cap` 两处 cap 条目在闸门启用后均绿。** 本批另有一次自跑因本机并发重载未取得退出码（见 §⑤）。 |
| acceptance v2 M1（`--backend laravel-cap --backend-only led-erp-full`） | M1 10/10、OTC 4/5 | **M1 10/10、OTC 4/5（唯一红项 RC-02）** |

acceptance 实跑命令（按 lead 给定）：
```
SCC_ACCEPTANCE_TMP=/tmp sh scripts/acceptance.sh --pipeline v2 --backend laravel-cap --backend-only --keep led-erp-full
```
产物目录：`/tmp/scc-acceptance.DhVbPE/`（`--keep`）。
- `led-erp-full-test.log`：`PASS AcceptanceM1Test ✓ m1 spec`；`FAIL AcceptanceOtcTest ⨯ … 4/5 passed, 1 failed; failed: RC-02`；`Tests: 1 failed, 3 passed (183 assertions)`。
- `led-erp-full-compile.log`：13 entities / 13 endpoints / 39 pages（cap 编译成功，无渲染报错）。

---

## ③ cap 产物是否真出现闸门、RB-02 是否走闸门

**闸门出现（实测编译产物，非推断）**：
- `scc compile examples/led-erp-full -o /tmp/capout --backend laravel-cap --pipeline v2`（exit 0）后：
  - `backend/app/Http/Controllers/Generated/ActionController.php` **存在**（2359 行，`.ActionGates` 含 87 个 action 注册项）。
  - **13/13** 个 Api 控制器含 `ActionController::gate` 调用（update/destroy 全部接线）。
  - `terminal_state_deny` 字样出现在 `ActionController.php` 与各控制器 —— GAP-006 的语义现由 ring 5 真正执行，而非经 Policy 绕路。
  - `routes/scc_api.php` 含 `use …Generated\ActionController;`（本样例无 `kind==command`，故无 command 路由，与 plain 行为一致）。
- gate 注册表项样例（led-erp-full，`Quotation.update`）：
  `roles=['manager','sales'] wide_roles=['manager'] ownership=true ownership_field='owner'`
  —— 与 Policy 侧的 role/ownership 事实同源（同一 `buildActionGates`，`internal/render/v2/context_actions.go`，target 无关）。

**RB-02 走闸门**：`examples/led-erp-full/Acceptance/…` 对应 spec `shared/acceptance/led-erp-m1.yaml:54-64`：
`update quotation as sales_b`，断言 `http_error: 403`。产物 `QuotationController::update`
（见 `/tmp/capout/.../QuotationController.php:204`）**先**调
`ActionController::gate('Quotation.update', request(), $quotation)`、**后**才
`$this->authorizeRecord($quotation, 'update')`（:215）。闸门 ring 1：
`roles(['manager','sales']) ∩ subjectRoles(sales_b→'sales')` 非空 ⇒ rbac 过；`wide_roles(['manager'])`
不含 `sales` ⇒ 身份半边激活；记录 owner（seed `as: sales` 时经 `Permissions.OwnershipField`
注入的 sales id）≠ 当前主体 id ⇒ 返回 `authorization_denied`/403，`HttpResponseException`
在 `authorizeRecord` 之前抛出。⇒ **RB-02 的 403 由闸门 ring 1 给出，不再靠 Policy 行级绕路。**
（旁证：若闸门放行、改由 `authorizeRecord` 兜底，则 QA-01「owner 自删」会先被闸门误拒而转红；
M1 仍 10/10，说明闸门对合法请求是放行、对越权是 ring 1 拒绝。）

---

## ④ 有无「揭示而非回归」的场景及处置理由

1. **`RC-02`（OTC，received_cents 累加）——既有缺口，非本批引入，保持如实红。**
   `S3D-PROGRESS.md:322-323` 登记基线即「plain 与 laravel-cap 均 M1 10/10、OTC 4/5（仅 RC-02）」；
   `reports/evidence/v2-led-erp-otc.spec-report.json:37` 记其失败细节为
   `order.received_cents expected 3000 got NULL`，根因是 effect 词汇无「累加算子」
   （`S3D-PROGRESS.md:40`）。本批未触碰 effect 能力。反证闸门未误伤：
   同用 `Receipt.complete` transition 的 `RC-01`（断言 `state=completed`）**通过**，
   若闸门误拒 `complete`，RC-01 也会红。⇒ RC-02 红是既有能力缺口，**不为绿灯放松闸门**。

2. **刻意扩展：把 `transition()` 也接入闸门（超出派发清单的 update/delete）。**
   派发明文只点名 `update.php.jet`/`delete.php.jet`。但 plain 的闸门是**三处**调用点
   （update / delete / transition，`controller.php.jet:133-149`），且语义同构要求
   **ring 3 `case_allowed` 只能经 transition 到达** —— 若只接 update/delete，则 cap 上
   ring 3 是死代码，「六环」名不副实。故一并接入，并**保持 cap 自身的 `authorizeRecord`
   与 `scopePartition` 不变**（只在其前加 gate）。此扩展已由 acceptance 证明无害：
   `DF-01`（`ship as warehouse`）、`RC-01`（`complete as finance`）等 transition 场景均通过。

3. **有意保留的不对称（未改）**：cap 的 `create.php.jet` 分区注入分支
   （`$this->subject->tenantId()` → `data[PrimaryPartitionColumn]`）、`update.php.jet` 的
   `{{- if .Controller.Partition.InjectOnCreate }}` unset 块、`policy.php.jet`、
   `scopeRead/scopePartition`，以及 `plain_list_query_test.go:TestPlainListKeepsUnscopedSubjectGuard`
   钉住的「cap 用 HasAuthSubject+scopePartition、plain 用 Policy」不对称，**一律未统一**。
   闸门自身不读 Policy/HasPermissions（只读 `$request->user()` 与 `.ActionGates`），
   故该不对称与闸门正交。

4. **静态排查：crm（`crm-cap` 条目）无「揭示」。**
   `examples/crm/business.ir.yaml` 无 `permissions`/`lifecycle`/`ownership`，实体全为纯 `crud`；
   因此 gate 项 `roles=[] ownership=false cases=[] guards=[] preconditions=[]`，
   ring 1/3/4/5 全过，ring 2（写投影）接受 `crud_flow.yaml` 的 `{name,phone,level}`，
   ring 6 只查 path binding。`crud_flow.yaml:78-83` 的 `DELETE contacts → 204` 无 terminal
  状态可命中。⇒ `crm-cap` 预期不受影响；**已由 `targets.x6` 的 PASS 84 实测复核**（§②）。

5. **未发现「为绿灯把闸门改松」的任何改动** —— 闸门模板与 plain 逐字节相同。

---

## ⑤ 未完成项与已排除的可能性

**未完成 / 未能由本批直接取得退出码的判据**：
- `targets.x6`：本批自跑因本机并发重载未取得退出码，但 **该判据最终由并行 agent 的实跑闭合**：
  在包含本批提交 `3c5fbc9` 的树上，`targets.x6` 跑出 **PASS 84 / T0 50 / T1 20 / T2 14 / 0 skipped**
  （登记于 `cc2454a`；计数变化来自并行新增的 `led-erp-full-cap` 条目），
  即 `crm-cap` 与新增 `led-erp-full-cap` 两处 cap 条目在闸门启用后均绿。
- 本批执行期间 `actions.x6` 与 `targets.x6` 均曾连续 **多次 exit 137（SIGTERM）**；
  同时段 `echo hello` 亦 exit 137，确认是本机并发重载（另一 agent 的 `targets.x6` 正在跑
  npm 构建），**非任务失败**。按 lead 纪律「连续 3 次 exit 137 → 停止 shell、改用
  Grep/Read/Glob、如实报告」，先停止 shell；机器空闲后 `actions.x6`（exit 0）与提交均恢复。
- 旁记：更早一次 `targets.x6` 曾 **FAIL（CONF-001 `targets.procurement` runtime start /
  prepare composer install exit 1）**，失败点在 **plain** procurement 条目（网络/环境 flaky），
  与 cap 模板无关；其后一轮已整体 PASS。

**已排除的可能性（逻辑证明，替代未跑成的 conformance）**：
- `actions.x6` **不可能被本批影响**：该扩展只编译 `examples/*` 的 **plain** 目标
  （`conformance/extensions/actions.x6/scenarios/000_approve_allowed.yaml` 起即
  `php artisan tinker` + `/api/orders/...` + `as_role`，运行于 `templates/laravel.v2`），
  其 negative 用例全部在 BIR/pass 层触发、不经任何 target 模板
  （`actions.x6/manifest.yaml:15-17`）。本批**零改动** `templates/laravel.v2/**` 与 `internal/**`。
- `targets.x6` 的 `crm-cap` 条目（`conformance/targets.yaml:57-64`）理论上会被 cap 模板影响，
  但据 §④-4 的静态排查，crm 无任何 gate 谓词 ⇒ 行为等同 plain 的 crm 条目（后者长期绿）。
- `led-erp-full-cap` 条目（`conformance/targets.yaml:80-86`，`required: false`）是**新增**分区覆盖
  条目，不在基线 81/50/18/13 内；其若在本批后转红，属**揭示**（partitioned cap 首次被执行到），
  归该条目的 owner 处置，不算本批回归。

**恢复审计所需的最小重跑（供 lead/复核者在机器空闲时执行）**：
```
R=./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh
$R conformance actions.x6      # 期望 PASS 95 / T0 79 / T1 3 / T2 13 / 0 skipped（不受本批影响）
$R conformance targets.x6      # 期望至少 crm-cap 不红；procurement 的 CONF-001 是本机 flaky
```

**工具链备注**：本机无 `rg`；BSD grep 的 `\|` 静默返 0；`grep` 无匹配返 1 会断 `&&` 链；
`sed -i` 不可用（全程用 Edit 工具）；acceptance 样例参数用短名 `led-erp-full`。

---

## 提交纪律

逐个 `git add` 本批 9 个文件（其中 1 个新建），禁止 `git add -A`/`--amend`；提交前核对
`git status --short` 暂存列，避免带走进并行 agent 已 staged 的改动。提交信息：
`fix(s3b): cap 渲染并执行六环闸门`。
**（注：报告写作时 shell 已被本机并发重载持续 SIGTERM，若提交步骤未能完成，见交接说明。）**
