# gap006-scen 报告：cap 侧终态拒绝 T2 场景

- 分支：`integrate/sc-mini`，派发基线 HEAD `fb7423b`（派发时工作区 HEAD 已是 `8c52022`）。
- 派发文件域：`examples/led-erp-full/scenarios/**`、`conformance/extensions/targets.x6/**`、
  本报告。**未改任何禁止文件**（`templates/**`、`internal/**`、`shared/**`、`baselines/**`、
  `scripts/**`、`docs/rfcs/**`、`conformance/targets.yaml`、
  `conformance/extensions/actions.x6/**`、`examples/led-erp-full/business.ir.yaml`）。
- **结论（TL;DR）**：**当前样例集下，cap 侧无法落地一个「真的触发 `terminal_state_deny`」的
  T2 场景** —— 不是因为 cap 不渲染守卫（**已实测 cap 会渲染活守卫**，见 §③），而是因为
  **唯一带 lifecycle 的 cap 编译样例 `led-erp-full` 没有声明任何 `terminal` 状态**，
  而补这个声明需要改 `examples/led-erp-full/business.ir.yaml`（派发明令禁止，且
  `rc02-impl` 正在写该文件）。故本批**未提交场景**，改为交付「阻塞证据 + 最小解除方案」。
  见 §④ 的一行改动即可解锁。

---

## ① 派发给定的关键假设不成立（先排除）

派发称：「cap 现在渲染并调用 `ActionController::gate`，产物里 `terminal_state_deny` 字样落地」
⇒ 期望在 cap 加一个终态删除被拒的 T2 场景。**「字样落地」为真，但「有活守卫」为假**：

- `terminal_state_deny` 在 **led-erp-full 的 cap 产物**里只出现两处，**都不是活守卫**：
  1. `ActionController.php` 中 ring 5 解释器的 `case 'terminal_state_deny':`（静态模板文本）；
  2. 各 api 控制器里的一句注释（`templates/laravel-cap.v2/overlays/...` 渲染的固定文本）。
- led-erp-full 的 cap 产物 `.ActionGates` 注册表中，**每个 action 的 `guards` 数组只含
  `ownership_deny`**，`terminal_state_deny` **零命中**。实测命令：
  `grep -nE "ownership_deny|'kind' =>" /tmp/capout/.../ActionController.php`
  → 所有 `'kind' =>` 守卫项均为 `ownership_deny`，无一条 terminal。
- 复核：`grep -n "terminal" examples/led-erp-full/business.ir.yaml` → **0 命中**。

⇒ **§8.6 的「`terminal_state_deny` 在 cap 上尚无测试真正触发过」比登记的更严重：
cap 上根本没有任何一条 terminal 守卫可触发。**

---

## ② 根因（一条声明驱动链）

`terminal_state_deny` 守卫**只由 BIR 的 `lifecycle.params.terminal` 声明驱动**，样例没声明就没有：

| 环节 | 位置 | 事实 |
|---|---|---|
| 注册表默认值 | `patterns/registry/lifecycle.yaml:58-66` | `terminal` 可选，**`default: []`** |
| 展开 | `internal/pattern/lifecycle.go:131-132` | `TerminalState: len(cfg.Terminal) > 0`；`TerminalStates: cfg.Terminal` |
| lowering | `internal/lower/endpoint.go:144-149` | `if lc.TerminalState { … Kind: "terminal_state_deny", States: lc.TerminalStates }` |
| cap 渲染 | `templates/laravel-cap.v2/overlays/action_controller.php.jet:77-79` | 逐 guard 渲染 `'kind' => '{{ .Kind }}' …` |
| cap 执行 | 同上 `:308-324`（ring 5）+ delete 模板 `overlays/methods/delete.php.jet:3-17` | `case 'terminal_state_deny'` 命中即 `guard_failed`/422 |
| 场景发现 | `internal/conformance/targetlayer.go:220` | `scenarioDir = entry.Sample/scenarios`（**自动发现，无需注册**） |

**哪个 cap 编译样例声明了 terminal？没有。**
`conformance/targets.yaml` 里只有两个 cap 条目：
- `crm-cap`（`:57-64`，`sample: examples/crm`）：crm **完全没有 lifecycle**（`examples/crm/business.ir.yaml` 无 lifecycle/terminal）。
- `led-erp-full-cap`（`:80-86`，`sample: examples/led-erp-full`）：有 lifecycle，
  但 `Quotation`（`business.ir.yaml:149-159`）、`SalesOrder`（`:251-259`）、`DeliveryOrder`、
  `Receipt` 四条 lifecycle **都无 `terminal`**。

⇒ **`examples/led-erp-full/scenarios/` 下新增任何场景，都不可能命中 terminal 守卫。**

（仓库里唯一声明 terminal 的样例是 `conformance/extensions/actions.x6/input/business.ir.yaml:92`
`terminal: [approved, rejected]` 与 `conformance/level-2/lifecycle/input`，二者都**只**用 plain
`laravel` 目标编译，不经过 laravel-cap。）

---

## ③ 反证：cap **确实**会渲染并执行活守卫（本批实测，非推断）

为排除「cap 渲染器有 bug、根本不产守卫」这一可能，做了一次**仓库外、零副作用**的实验
（把样例复制到 `/tmp`，不改任何仓库文件）：

```
cp conformance/extensions/actions.x6/input/business.ir.yaml /tmp/gap006mut/
scc compile /tmp/gap006mut -o /tmp/gap006mut-out --backend laravel-cap --pipeline v2
```

**含 `terminal: [approved, rejected]` 时**，cap 产物出现 **2 条活守卫**（Order.update / Order.delete）：

```
'guards' => [
    ['kind' => 'terminal_state_deny', 'state_field' => 'status', 'states' => ['approved', 'rejected'], …],
    ['kind' => 'ownership_deny', …, 'field' => 'owner'],
],
```

且 `Api/OrderController.php::destroy()` 的**首行**即
`ActionController::gate('Order.delete', request(), $order)`，denial 经 `HttpResponseException`
抛 422 `guard_failed`（ring 5：`templates/laravel-cap.v2/overlays/action_controller.php.jet:44`）。

**「有牙」的渲染级证明（GAP-006 突变协议）**：删掉那一行 `terminal:` 后重新编译
⇒ 活守卫命中数 **2 → 0**，`ActionController.php` 与含活守卫版本的 diff **仅剩解释器的
注释/`case` 两处静态文本**（即：唯一变化就是守卫本身消失）。

⇒ **cap 的终态守卫机制是好的；缺的只是「样例声明」这一块拼图。**

---

## ④ 最小解除方案（给出即可落地，本批因文件域限制未施工）

**一行改动 + 一个场景文件**即可闭合 GAP-006 的 cap 行为验证：

1. **改 `examples/led-erp-full/business.ir.yaml`（owner: `rc02-impl`）** —— 给 Quotation 的
   lifecycle 加终态声明（`business.ir.yaml:149-159` 的 `params:` 下）：

   ```yaml
           terminal: [cancelled]
   ```

   `cancelled` 现状只作 `to`、从不出现在 `from`（`:157-159`），满足注册表不变式
   `terminal_states_have_no_outgoing_transitions`（`patterns/registry/lifecycle.yaml:98`）。
   SalesOrder（`:251-259`）同理也可。

2. **新增 `examples/led-erp-full/scenarios/terminal_deny.yaml`（本 agent 的文件域）** ——
   **自动发现，无需注册**。草稿（列名取自 cap 生成的
   `database/migrations/20000101000000_06_create_quotations_table.php`：
   `tenant_id/quote_no/partner_id/owner/state`；tenant/partner 造法与
   `partition_tenant.yaml` 同款）：

   ```yaml
   name: led_erp_terminal_deny
   description: >
     终态（cancelled）报价单的 delete 被 terminal_state_deny 守卫拒绝（422 guard_failed）。
   prepare:
     - run: |
         php artisan tinker --execute='
         use Illuminate\Support\Facades\DB;
         use App\Models\User;
         $tid = DB::table("tenants")->insertGetId([
             "code"=>"R5T-T","name"=>"终态测试租户","created_at"=>now(),"updated_at"=>now()]);
         $u = User::where("email","sales@example.test")->first();
         $u->forceFill(["tenant_id"=>$tid])->save();
         $pid = DB::table("partners")->insertGetId([
             "tenant_id"=>$tid,"name"=>"终态客户","code"=>"R5T-P1",
             "created_at"=>now(),"updated_at"=>now()]);
         echo DB::table("quotations")->insertGetId([
             "tenant_id"=>$tid,"quote_no"=>"R5T-1","partner_id"=>$pid,
             "owner"=>(string)$u->id,"state"=>"cancelled",
             "created_at"=>now(),"updated_at"=>now()]);
         '
       save_output: quotation_id
   steps:
     - name: 终态报价单的删除被守卫拒绝
       request:
         method: DELETE
         path: /api/quotations/{quotation_id}
         as_role: sales
       expect:
         status: 422
         json:
           code: guard_failed
   ```

   ⚠️ 草稿**未经实跑**（因为第 1 步被禁止，场景当前必然红）：owner 必须是 sales 主体 id
   （否则先被 ring 1 403 拦下、测不到 ring 5），tenant 必须与主体租户一致（分区 scope）。
   第 1 步落地后需按实跑微调列名/prepare。

**预期判据变化**：`targets.x6` PASS **84 → 85**，**T2 14 → 15**，0 skipped（该场景
自动发现、非 skipped）。

---

## ⑤ 「变红」验证结果（派发要求 ② / ③）

**② 断言反转 → 闸门变红（要求做，未完成）**：需要在 cap 运行时上真的发一次终态 delete
并观察 422↔204 翻转。**未执行**，因为它依赖 §④ 第 1 步的 `terminal` 声明；没有声明时，
场景期望 422 而实现返回 204/其它 ⇒ 只会得到一个「因错误原因变红」的红，不构成有牙证据。
**已完成的替代有牙证明**是 §③ 的渲染级突变（声明在 ⇒ 2 条守卫；声明删 ⇒ 0 条），
它证明断言所依赖的守卫**确实存在且由声明唯一决定**，但**不覆盖运行时 422 的端到端**。

**③ 闸门缺失时场景会怎样（要求做，未完成）**：派发授权「临时变异 `templates/**`」来做
（限时 + 恢复 + 不提交）。**未执行**：同样因为没有可触发的场景——删掉 `delete.php.jet` 的
`gate` 调用会改变产物，但在 led-erp-full 上**没有任何 terminal 守卫**，
场景本就取不到 422，故「删闸门前后」无法用同一断言区分。**代价过高，如实登记未做。**

---

## ⑥ 未完成项与已排除的可能性

**未完成**
- 未提交任何 cap 侧 T2 场景（提交一个当前必红、且红因错误的场景 = 假绿的反面，无价值，
  且会破坏 `targets.x6` PASS）。
- 未跑 `targets.x6`（无场景可加，跑了也不会变，且单次约 30 分钟、本机 SIGTERM 频发）。
- 未做运行时「变红」证明（见 §⑤）。

**已排除的可能性**
- ❌「cap 不渲染 terminal 守卫」——已实测排除（§③，2 条活守卫）。
- ❌「换个 cap 样例即可」——`crm` 无 lifecycle，`led-erp-full` 无 terminal，**没有第三个 cap 样例**
  （`conformance/targets.yaml` 全文只有 `crm-cap` / `led-erp-full-cap` 两个 `laravel-cap` 条目）。
- ❌「场景能自带 BIR 补丁」——`scenarioFile`（`internal/conformance/scenario.go:37-40`）只有
  `name/description/steps/prepare/targets`，**无 BIR patch 面**；场景不能引入终态。
- ❌「用 `conformance/extensions/targets.x6/**` 注册新条目」——`targets.x6` 的条目只在
  `conformance/targets.yaml`（**禁止**）里；该目录在仓库中**不存在**，runner 也不读它
  （`internal/conformance/runner.go:216` → `runTargetsLayer` → 只读 `targets.yaml`）。
  派发给的该路径是误记。
- ❌「改 `examples/crm/business.ir.yaml`」——非本 agent 文件域，且 crm 被 `crm`/`crm-gin`/
  `crm-cap` 三个条目（含 2 个 `required: true`）共用，加 lifecycle 会牵动其 golden 与
  once-ABI，**爆炸半径远超本批**，不做。

**为什么没照 §10.3 的授权去临时变异 `business.ir.yaml`**：§10.3 授权的是临时变异
**`templates/**`**，而 §④ 需要的是**永久**声明在 `business.ir.yaml`（`rc02-impl` 正在写）。
本工作区是**共享 worktree**，`rc02-impl` 随时可能在该文件写入未提交改动；此时对它做
编辑或 `git checkout` 恢复有摧毁他人在途工作的风险（本项目刚发生过归因事故）。
⇒ 判定代价/风险高于收益，**交给 lead 决策**，并给出 §④ 的一行方案。

---

## ⑦ 给 lead 的单一决策点

**要么**：授权把 §④ 第 1 步的一行 `terminal: [cancelled]` 加进
`examples/led-erp-full/business.ir.yaml`（由 `rc02-impl` 顺带做最省，它与 RFC-0021 不冲突），
之后再由本 agent 落地 `terminal_deny.yaml` 并跑 `targets.x6`（预期 85 / T2 15 / 0 skipped）；
**要么**：承认「cap 侧终态拒绝行为验证」**推迟到有带 terminal 的 cap 样例时**，
本报告即为该延期的依据。**两个方向的证据都指向同一处一行声明，不需要任何其它代码改动。**

---

## 附：本批用到的命令（仅摘要，不贴原始日志）

```
R=./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh
$R build                                        # PASS（scc -> /tmp/scc-regress/scc）
scc compile conformance/extensions/actions.x6/input -o /tmp/gap006exp  --backend laravel-cap --pipeline v2   # exit 0
scc compile /tmp/gap006mut                          -o /tmp/gap006mut-out  --backend laravel-cap --pipeline v2   # 含 terminal → 2 守卫
# 删 /tmp/gap006mut 的 terminal 行后：
scc compile /tmp/gap006mut                          -o /tmp/gap006mut-out2 --backend laravel-cap --pipeline v2   # 0 守卫
```
（`/tmp/gap006*` 为仓库外临时产物；结论依据均已换成正本仓库文件的 路径:行号，见正文。）

## 附：工具陷阱命中记录（供 lead）
- **BSD grep 的 `\|` 交替静默返 0**：本会话实测命中——`grep -n "terminal\|Terminal" 文件`
  漏报（返 0），改用 `grep -E` / Grep 工具后正常。派发提醒属实。
- `scc compile` 对含 `capabilities`/`actions` 的样例（actions.x6 input）用 cap 后端可正常出产物。
- 全程未触发 SIGTERM（未跑 `targets.x6` 长任务）。

---

## ⑧ lead 定案（2026-10-11）

**定案：走方案 A（授权加那一行），但排序在 `rc02-impl` 落地之后；执行者是后续批次，不是本 agent。**

- 定案内容：在 `examples/led-erp-full/business.ir.yaml` 的 **Quotation lifecycle** 加
  `terminal: [cancelled]`，再由后续批次一次性完成「加声明 + 加
  `scenarios/terminal_deny.yaml` + 跑 `targets.x6`」。预期判据
  **`targets.x6` PASS 85 / T2 15 / 0 skipped**。
- 为什么选 A 而非延期（B）：两个方向的实验都指向**同一处一行声明**，
  「一行能解决的事不该挂账」。为什么不现在做：该文件是 `rc02-impl` 独占域且正在写它，
  共享 worktree 下编辑再恢复有摧毁其在途改动之险（本 agent 的判断被 lead 采纳）。
- lead 另采纳的两处正面判断（写进交接文件）：① 拒绝提交「当前必红且红因错误」的场景；
  ② 拒绝编辑他人独占文件、改为请求决策且附两方向证据。

### 定案依据：`/tmp` 实验的三条关键证据（⚠️ 未入库）

1. **cap 渲染器会渲染活守卫**：对声明了 `terminal: [approved, rejected]` 的样例
   （`conformance/extensions/actions.x6/input/business.ir.yaml:92`）用 cap 编译，
   产物注册表出现 **2 条活 `terminal_state_deny` 守卫**（`Order.update` / `Order.delete`，
   `states => ['approved','rejected']`）。
2. **删声明 ⇒ 守卫消失（GAP-006 突变协议在 cap 上成立）**：删掉那行 `terminal:` 后重编译，
   活守卫命中数 **2 → 0**；与含守卫版本的 diff **仅剩解释器的注释/`case` 两处静态文本**。
   ⇒ 断言所依赖的守卫**确由声明唯一决定**。
3. **delete 端到端接线**：`Api/OrderController.php::destroy()` **首行**调
   `ActionController::gate('Order.delete', request(), $order)`，denial 经 `HttpResponseException`
   抛 **422 `guard_failed`**（ring 5）；模板侧对应
   `templates/laravel-cap.v2/overlays/methods/delete.php.jet:3-17` 与
   `overlays/action_controller.php.jet:44`（`action_guards → guard_failed/422`）。

（实验方式：把样例复制到 `/tmp` 后 `scc compile … --backend laravel-cap --pipeline v2`，
**未改任何仓库文件**。仓库内的等价依据见 §② 的驱动链与
`internal/compile/v2_relations_test.go:TestV2TerminalStateDenyGuard`。）

### 对该「未入库证据」的处置建议（lead 问）

- **现状**：三条证据只在 `/tmp` 产出、**未回迁入库**。按本项目纪律，此类证据只能作
  **方向性参考**，不能单独充当闸门依据。
- **建议：不必把这三条渲染级实验单独固化成新断言。** 理由：它们的内容已被两处既有资产覆盖 ——
  (i) `internal/compile/v2_relations_test.go:TestV2TerminalStateDenyGuard` 已把
  「`params.terminal` 在 ⇒ guard 在；删声明 ⇒ guard 消失」钉在 **IR 层**（目标无关）；
  (ii) cap 的 `action_controller.php.jet` 与 plain **逐字节相同**（`diff` IDENTICAL，
  `cap-gate` 报告 §①），故「cap 渲染 + 执行」由 (i) + 模板同源**传递覆盖**。
  再冻结一份渲染级 golden 只是重复，且会增加 golden 维护面。
- **真正需要固化的只有运行时那一条**：即后续批次的
  `scenarios/terminal_deny.yaml`（断言 **422 `guard_failed`**）。它才是 GAP-006
  「行为验证」的权威断言；本报告的 `/tmp` 实验只作其「为何能成立」的机制说明。
- **若仍想要一条不需要 cap 运行时的回归锁**：建议**扩展现有 cap 验收**
  （`scripts/acceptance.sh` 的 cap 轨）或加一个 `targets.x6` T1 静态检查，
  **优先于**新增 file-based golden；并复用 `actions.x6/input` 这类已声明 terminal 的样例，
  避免再改 `examples/led-erp-full`。此项非必需，交由后续批次裁量。
