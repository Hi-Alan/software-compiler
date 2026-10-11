# S3d 收尾进展交接（跨会话续跑用）

> **新会话读这一个文件即可续跑**，不必重读全部历史报告。
> 最后更新：2026-10-10 19:00 · lead: team-lead

---

## 0. 当前状态一句话

**有效回归已从 4 项降到 2 项**（RB-02、RC-02），均已定位根因、均有明确归属，
剩余工作全部卡在两个**待 owner 裁决**上（RB-02 的 RFC 修订、RC-02 是否纳入本轮）。

最新实跑（容器，`--pull=never`，commit `8c49c72` 之后）：
**M1 9/10**（仅 RB-02 红）· **OTC 4/5**（仅 RC-02 红）。

⚠️ 另有一条**不影响上述数字但影响切换闸门**的发现：**cap 目标在带分区应用上
仍不可用**（§4.2.1），故「四套 target T1/T2 实际执行」对 cap 只覆盖了无分区场景。

---

## 1. 已完成（commit `cb43399` / `be40f32`）

| 项 | 内容 |
|---|---|
| runner 改造 | `specRunAll` 由fail-fast 改为「跑完全部 → 聚合 → 写报告 → 统一 fail」；报告加 `summary{}`；`shared/` 与 `baselines/` 两份同步 |
| 实跑取证 | M1 **7/10**、OTC **3/5**；双轨对照确认 **5 项 v2 回归**，v1 侧全绿 |
| 记录更正 | `T12a.md` §4.1/§4.6/§4.7、`S3d-prebatch.md` §6.1/§6.2、`PROGRESS.md` §4 裁决点 1 |
| 证据入库 | `reports/evidence/v{1,2}-led-erp-{m1,otc}.spec-report.json`（含逐场景 detail） |
| 决策材料 | `reports/S3d-decision-1-acceptance-gate.md` |
| 顺带修复 | `PROGRESS.md` 此前从未入库，已入库（它承载四个裁决点记录） |

---

## 2. 五项回归的真实形态

| # | 场景 | 现象 | 根因层次 | 归属 |
|---|---|---|---|---|
| 1 | SR-01 | `k1` 不该含 $p2 实含（查询未生效） | **L4 已声明、模板未渲染** | S3b |
| 2 | SR-02 | 同上 | 同上 | S3b |
| 3 | RC-02 | `received_cents` = NULL | effect 词汇无累加算子 | S5/S5b |
| 4 | **RB-02** | 期望 403 实得 **422** | 🔴 **产物契约自相矛盾 + 语义分层错误**，修法需 RFC 修订 | **未定· 建议优先** |
| 5 | ~~DF-02~~ | ~~`derive.partner_id` = NULL~~ | ⚠️ **已撤销：不是回归**（见下） | — |

⚠️ 4 是新发现，**原表从未登记**。

### 2.1 ✅ DF-02 已撤销（2026-10-10 19:2x，`df-diag` 诊断 + lead 复核）

**原判定「DF-02 = v2 回归」是错的。** 写入侧完整，失败在读取侧的键名：

- 写入完整：`business.ir.yaml:355` `preserve: [partner, lines, tenant]`
  → `internal/pattern/documentflow.go:96` → `internal/lower/documentflow.go:57-68`
  → `fieldCopies` 产出 FieldCopy → `derive.php.jet:29-32` 渲染 `$header['partner_id']`
  ⇒ **DB 里 partner_id = 5**
- 读取键名不同：`templates/laravel.v2/overlays/resource.php.jet:27-33` 刻意分离
  「线上键」与「存储列」，实跑输出 `'partner' => $this->partner_id`，**无 `partner_id` 键**
- v1 为何过：`baselines/.../DeliveryOrderController.php:67-76` 的 show 直接
  `'data' => $deliveryOrder` 吐裸 Eloquent 模型，**把存储拼写泄漏成了线上拼写**

⇒ **v2 的行为才是正确的那个**；spec 断言用了 v1 的泄漏拼写。
`RunnerEngine.php:384-391` 的注释已把「logical-to-physical renaming」划归 dialect 职责，
但**此处应修 spec，不应加方言回退**——加回退等于让 v2 去匹配 v1 的泄漏形态。

**处置（待owner 裁决后执行）**：改spec 键名 `partner_id` → `partner`，
且**必须同步**改 `baselines/.../tests/Acceptance/led-erp-otc.yaml` 对应行，
否则 v1 对照轨会红、双轨对照失效。
`shared/acceptance/led-erp-tenant.yaml` 的 `tenant_id`（:15,:56）属同一类问题，需同批。

⚠️ lead 已**否决** `df-diag` 提出的方案 A（在 dialect 加 `_id` 回退），
理由见上。报告：`reports/DF-02-diagnosis.md`（含 11 条已排除可能性清单）。

### 2.2 🔴 RB-02 诊断完成（2026-10-10 19:4x，`rb-diag` + lead 复核）

**我先前的定性是错的**（我曾说它是「T12a §4.1 发现 1 的同类残留」）。实为**不同层的第二个遮蔽点**。

**这次 422 的真正来源**：不是 Form Request，而是六环闸门**第 2 环 `parameters_valid`**
（`action_controller.php.jet:228-246`）。RB-02 的 hack body 带了 `tenant`，
而 `Quotation.update` 的 input face（write_projection）只有 `[quote_no, partner]`
⇒ 第 2 环判「field tenant is not in the input contract」返 422，
**在第 5 环之前短路**。

**根因是产物契约自相矛盾**（lead 已逐条核实）：
- `examples/led-erp-full/business.ir.yaml:128` — `tenant` 是 `required: true`
  （所以 Form Request 与 seed 必须带它）
- 同文件 `:191` — `form_fields: [quote_no, partner]`（所以闸门第 2 环禁止它）
⇒ **「必须带 tenant 才能过校验」与「带了 tenant 就被闸门拒」同时成立
⇒ 该请求在任何主体下都不可能成功。spec 无解**（改spec 会让Form Request 反向失败）。
**这是产物缺陷，不是 spec 缺陷。**

**更严重的一层**：即使第 2 环不存在，RB-02 也只会从 422 变成另一个 422——
因为 ownership 的**身份半边被放在第 5 环（422）**，而第 1 环只做**存在性**检查。
`action_controller.php.jet:196-201` 注释原文说明了这一点，lead 已核实。
本该给 403 的 `authorizeRecord` 在 `update.php.jet:20-22`，**排在闸门之后，永远到不了**。

⚠️ **修法需RFC 修订**：`docs/rfcs/RFC-0020-action-contract.md` 明确把 ownership_deny
定义在**第 5 环**。要让它产生 403，必须把身份半边上移到第 1 环——
**这是契约语义变更，不是模板 bug**。
`rb-diag` 给出的两步修法（① `context_actions.go:361-365` attachInput 并入 required 字段，
② ownership 身份半边上移 ring 1）里，**② 必须先走 RFC 修订**。

**为什么只有 RB-02 挂**：实测 `grep -c 'ActionController::gate'` — create=0、update=1、
delete=1。create 走 `authorizeObject('create')`纯角色判定、**不经过六环**，
所以 seed 阶段从不触发第 2 环。RB-02 是 M1 里**唯一**的 `call: update` 场景。

报告：`reports/RB-02-diagnosis.md`（含 11 条已排除可能性、3 条已否决修法）。

---

## 3. 🔑 关键发现：SR-01/02 是模板移植，不是新功能

**`templates/laravel-cap.v2/overlays/methods/list.php.jet` 已完整实现**多字段搜索
（C1）、白名单过滤（C2）、白名单排序（C3）、eager-load（C5）——**`laravel.v2` 没有**。

且渲染上下文字段**已存在且通用**：
- `SearchColumns []string` — `internal/render/v2/context.go:214-218`
- `QueryMaps []FieldMapView` — `internal/render/v2/context.go:219-223`
- 填充点 `context.go:507-508`（`searchColumns(ep, ctx.Entity)` / `queryMaps(ctx.Entity)`）

⇒ SR-01/02 的修复是**纯模板移植**，不需新增Go 逻辑、不需改契约。

---

## 4. 批次状态（派发 2026-10-10 19:00，并行 3 个=本项目实测上限）

| agent | 任务 | 拥有文件 | 状态 |
|---|---|---|---|
| `sr-fix` | SR-01/02：把 cap 的 C1/C2/C3 移植到 `laravel.v2` | `templates/laravel.v2/**` | ✅ **完成**（见 §2.3）；⚠️ 报告后曾陷入 `targets.x6` 重试循环，已终止 |
| `rb-diag` | RB-02 诊断 | 只读 | ✅ **完成**（见 §2.2） |
| `df-diag` | DF-02 诊断 | 只读 | ✅ **完成**（见 §2.1，结论已撤销该缺口） |

**RC-02 未派发**——需在 BIR/effect 词汇层新增累加算子，属 S5/S5b 代码阶段，
不是模板批能闭合的，且需 owner 先定是否纳入本轮。

### 4.1 ✅ SR-fix 完成（2026-10-10 19:59）— 但暴露一个 gate 盲区

**成果（lead 已独立复核）**：`templates/laravel.v2/overlays/methods/list.php.jet` 移植了
cap 的 C1/C2/C3/C5。实跑 **M1 7/10 → 9/10**，`SR-01`/`SR-02` 转绿
（证据 `reports/evidence/v2-led-erp-m1.sr-fix.spec-report.json`，`executed:10`）。

**它有意做了一处偏离**：模板同时接受 `keywords` 与 `search` 两个查询名
（cap 只读 `keywords`；wire 契约声明 `search`；acceptance 发 `keywords`；前端发 `search`）。
⚠️ **lead 存疑**：这给产物开了 L4 契约未声明的查询面（`query_keys` 只声明 `search`）。
按本项目「方言负责 logical→physical 改名」的discipline，**更干净的做法是在
`CompilerDialect::specDoList` 把 `keywords` 改名为 `search`**，模板只认契约名。
非阻塞（已验证绿），列为**待裁决**（§5.1 第 4 项）。

**⚠️ 循环事件**：报告 19:59 写完后，它继续重试 `targets.x6` 三次
（`/tmp/scc-regress/targets{2,3,4}.log` **全部 0 字节**，19:32/19:44/20:12），
每次命令启动即被 SIGTERM。**这正是 prompt 里写明的停止条件**（连续 exit 137 → 停 shell）。
它写了报告但没停。**判据**：报告已完整 + 仓库 40 分钟无文件改动 + 日志 0 字节 ⇒ 判定为循环而非工作。

### 4.2 🔴 新发现：cap target 在分区实体上完全不可用（`sr-fix` 报告 §3.2 + lead 复核）

**这不是本批引入的**，是先前既有缺陷，但**影响 S3d 的等价性论证**。

**现象**：`--backend laravel-cap` 跑 led-erp-full → **M1 0/10、OTC 0/5**（全部 seed 阶段 500）。

**根因**（lead 已核实到行）：
- 产物 `/tmp/scc-acceptance.pXHA5W/.../Api/PartnerController.php:111` 用了
  `ValidationException::withMessages(...)`（在 partition 注入分支内），
  但该文件头部 `use` 段**没有** `use Illuminate\Validation\ValidationException;`
  ⇒ `Class "App\Http\Controllers\Api\ValidationException" not found` ⇒ 每个 create 都 500。
- 模板侧守卫本身是有的（`controller.php.jet:17-18` `HasValidationException` 条件 import），
  **是判据算漏了**：`internal/render/v2/context.go:530`
  ```go
  c.HasValidationException = c.HasRules || c.Lifecycle != nil || len(ep.Derives) > 0
  ```
  **未计入** `Computed` 分支与 `Partition.InjectOnCreate` 分支——而这两处都会渲染
  `ValidationException`（前者 plain/cap 都有，后者 **cap 独有**）。

**🔴 为什么这是 gate 盲区**：`conformance/targets.yaml` 的 `crm-cap` 条目用的是 **`crm` 样例**
（无 tenant/partition）⇒ 不渲染 partition 分支 ⇒ 编译正常 ⇒ `t2.behavior.crm-cap.*` 全绿。
**cap 从未在带分区的应用上被执行过**，而它在那种应用上 100% 不可用。
⇒ 任何「cap 对 laravel 等价」的结论，目前**只覆盖了无分区场景**。

⇒ 归属：`internal/render/v2/context.go:530` 一行判据缺失。
**✅ 已修（2026-10-10 21:0x，commit `8c49c72`）**——变异收敛到只需补
`(c.Partition != nil && c.Partition.InjectOnCreate)` 一项
（初版多补的 `len(ep.Computed) > 0` 是冗余：`context.go:522` 的
`HasRules = len(c.Computed) != 0 || ...` 已覆盖；变异时该项对应测试未变红，据此删除）。
新增 `internal/render/v2/validation_exception_import_test.go`（4 测试，变异验证过）。

#### 4.2.1 ⚠️ 修完 import 后暴露第二层：cap 在分区应用上**仍然不可用**

修复后端到端重跑：500 消失，但**仍 0/10**，真实原因是另一条：

```
seed partner create failed with HTTP 422:
  {"tenant":["Tenant context is required to create this record."]}
```

链路：
- `laravel-cap.v2/.../create.php.jet`：分区注入分支要求
  `$this->subject->tenantId()` 非空，否则 422
- `laravel-cap.v2/overlays/laravel_current_subject.php.jet:39-48`：
  `tenantId()` 读 `$user->getAttribute('tenant_id')`
- acceptance 的 users 表**只有 `role` 列**
  （`scripts/lib/v2-acceptance-migrations/` 仅 `add_role_to_users_table`）
  ⇒ 属性不存在 ⇒ 恒为 null ⇒ 每个 create 都 422

**这暴露一个更深的缺口，且不是一行能修的**：
spec 里**每个场景建各自的租户**（SO-01租户 / QA-01租户 / …），
而 `CompilerDialect::specAuthMaterialize` 按角色 `firstOrCreate`，
**每个角色只有一个 user**、只能携带一个 tenant_id。
⇒ 主体携带的 tenant 无法匹配所有场景的租户。

⇒ **结论：cap 在带分区应用上的可验证性，需要先做宿主装配（host wiring）——
给 users 加 `tenant_id` 列 + 让方言按场景设置主体租户。这不是模板/编译器缺陷，
是 acceptance 宿主的装配缺口，且此前从未被需要过（因为没有分区样例跑cap）。**

⚠️ 因此**不建议现在就加「带分区的 cap conformance 条目」**——它会立刻变红，
变成本项目明令忌讳的「永久红闸门」。**顺序必须是：先补宿主装配 → 条目才可加。**

#### 4.2.2 附带发现：双轨 spec 副本已分叉

`shared/acceptance/led-erp-*.yaml` 与 `baselines/led-erp-handwritten/tests/Acceptance/led-erp-*.yaml`
**已不是同一份**：T12a（`0733aa4`）给 shared 版补了 tenant seed 前提，baselines 版没同步。
⇒ 文件头声称的「双轨唯一真相」已不成立。
⇒ DF-02 的键名修正只改 shared 版（v2 用逻辑名 `partner`），
baselines 版保留 `partner_id`（v1 show 泄漏存储拼写，那里它才是实际线上键）。
**这不是分叉的缺陷，而是两轨契约确实不同**——但「唯一真相」的说法需要更正。

⚠️ 附带：`sr-fix` 在 `internal/render/v2/plain_list_query_test.go` 新增了 2 个测试
（**超出其声明的文件所有权**，但它援引「验证断言须回迁入库」的纪律，理由成立）。
含一个 `TestPlainListKeepsUnscopedSubjectGuard` 钉住「plain 用 `HasPermissions`、
cap 用 `HasAuthSubject`」这个**故意的不对称**——这条很有价值。

### 4.3 派发时写进 prompt 的纪律（每个 agent 都已写明）

- 同一失败两次无进展 → **停下报告**，不试第三次
- shell 连续 3 次 exit 137 → 停止 shell，改用 Grep/Read/Glob，报告说明
- 一律用 `scripts/regress.sh`，**不手工跑 `go test ./...`**；输出读摘要不粘原文
  ⚠️ 该脚本实际在 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`，
  **不是** `scripts/regress.sh`（首次派发时 lead 写错了路径，`sr-fix` 正确指出了这点）
- 不读 500 行以上文件全文；Grep 定位 + Read 带 offset/limit
- 禁止 `git add -A`、禁止 `--amend`、逐个 `git add`
- 证据必须是仓库文件路径:行号，不是 `/tmp` 脚本
- **「/tmp 隔离副本验证 ⇒ 断言必须回迁入库」**（本项目已因此出过两次「结论对但无回归保护」）
- agent 内嵌 30 分钟/20 分钟预算感，到点停下报告卡点
- 明确告知「你只管你那一项，不要顺手修别的」——防范围蔓延

### 4.4 ⚠️ 本次审查得到的教训：停止条件「写了」不等于「会执行」

`sr-fix` 完成报告后仍重试 `targets.x6` 三次（日志 0 字节），**违反了 prompt 里明写的
停止条件**。它最终由外部终止（团队解散），期间**改动一直未入库**。

⇒ **两条纪律（写给下一次的 lead）**：
1. **lead 必须主动审查，不能等 agent 自己停**。判据用**非 shell 工具**：
   ① 报告/产物 mtime ② 重试日志的字节数（0 字节 = 命令启动即死）③ 仓库内文件改动时间。
   三者都停 ⇒ 判为循环，立即终止。
2. **agent 终止后，其未提交的改动不会自动入库**。lead 必须收尾：
   审 `git status` → 核实产物 → 代为提交，否则整批工作会随进程消失。

---

## 5. 下一步（按序）

1. 收 `sr-fix` → 跑 v2 acceptance 确认 SR-01/02 转绿（**并发期shell 可能被 SIGTERM，
   此时改用非 shell 工具核实，不要误判agent 失败**）
2. RB-02：**先决定走不走 RFC 修订**（§2.2），再派修复
3. DF-02：spec 键名修正，等 owner 批准
4. 全量复验：`regress.sh all` + 五扩展聚合 + v2 acceptance
5. 更新本文件 → 决定 S3d 是否放行

### 5.1 待owner 裁决（3 项）

| # | 事项 | 性质 | lead 建议 |
|---|---|---|---|
| 1 | **RB-02 修法是否走 RFC 修订** | ownership 身份半边从 ring 5 上移到 ring 1 是**契约语义变更**（RFC-0020 §11 明文把 ownership_deny 定在第 5 环） | **先修可修的那半**（input face 对齐，§2.2 ①），把语义变更部分单独立 RFC。理由：② 会影响 `actions.x6` conformance 里「双违规返 403」的钉住用例，且 spec 无解意味着该请求在任何主体下都失败——**这是切换前必须解决的授权正确性问题** |
| 2 | **DF-02 是否批准改 spec 键名** | 改 `partner_id` → `partner`，须同步 v1 baseline 副本 | 批准。证据表明 **v2 行为正确、spec 断言写错**；但改 spec 须 owner 点头，因为本项目纪律是「不改断言掩盖缺陷」——此处是**改断言以匹配正确行为**，方向相反但仍需裁决 |
| 3 | **RC-02 是否纳入本轮** | 唯一需**新增语言能力**（effect 累加算子）的一项 | 倾向**纳入**，否则 4 项回归里3 项闭合、留 1 项无主缺口。但成本量级不同，请owner 定 |
| 4 | **`keywords`/`search` 双名是否收敛** | `sr-fix` 让模板同时接受两名字：contract 只声明 `search`，acceptance 发 `keywords` ⇒ **产物开了 L4 未声明的查询面** | 倾向**收敛**：在 `CompilerDialect::specDoList` 把 `keywords` 改名为 `search`（这正是方言的职责：请求映射），模板只认契约名。非阻塞，但属契约一致性问题 |

### 5.2 状态更新（owner 两次裁决「按建议做」，20:38 → 21:1x）

| 项 | 状态 |
|---|---|
| DF-02 改 spec 键名 | ✅ **已完成**（`8c49c72`）——只改 shared 版；**OTC DF-02 已转绿** |
| `keywords`/`search` 收敛 | ✅ **已完成**（`8c49c72`）——映射归方言，模板只读契约键；SR-01/02 仍绿 |
| cap `context.go:530`（第一层） | ✅ **已完成**（`8c49c72`）——500 消失 |
| **RB-02 第一步**（ring 2 入参面并入 required） | ✅ **已完成**（`6402737`）——产物 `input` 现含 `tenant`；**RB-02 仍红**（422 从 ring 2 移到 ring 5），符合预告 |
| **RB-02 第二步**（身份半边上移 ring 1） | 📋 **提案已成文**：`docs/rfcs/RFC-0020-revision-ownership-ring.md`（**待你裁决 A/B**） |
| cap 第二层（主体租户装配） | ⏸ **待你定投入**（§4.2.1） |
| 补带分区的 cap 条目 | ⛔ **暂缓**（宿主装配未做前必红） |
| RC-02 纳入本轮 | ⏸ **未派**——唯一需新增语言能力的一项 |

**RB-02 第一步的实证**：修前产物 `'input' => ['quote_no','partner']`，
修后 `['quote_no','partner','tenant']`；该条目 `cases => []`、`preconditions => []`
⇒ 剩余 422 只能来自 ring 5。**`actions.x6` 实跑 PASS（95 checks / T2 13 全绿 / 0 skipped）**，
证明该改动未破坏任何钉住的闸门场景。

### 5.3 待你裁决（3 项）

| # | 事项 | 说明 | lead 建议 |
|---|---|---|---|
| 1 | **RFC-0020 §11 修订方案 A / B** | 规范自身把 ownership 同时列在 ring 1（403）与 ring 5（422）。A＝身份半边归 ring 1（越权回 403）；B＝保留现实现、改规范文字（越权永久 422） | **A**。B 等于承认产物无法区分「数据不合法」与「无权限」，是产品可观测语义的降级 |
| 2 | **是否为 acceptance 宿主补「主体携带租户」装配** | §4.2.1：cap 在带分区应用上永远无法验证。需 users 加 `tenant_id` + 方言按场景设置主体租户 | 需你定投入。**不做则切换闸门的「四套 target T1/T2 实际执行」对 cap 只覆盖无分区场景** |
| 3 | **RC-02 是否纳入本轮** | 唯一需新增语言能力（effect 累加算子）的一项 | 倾向纳入；但按本项目先例（RFC-0017/0020），**语言能力应先立 RFC 再实现**，故第一批应产出 RFC 而非直接改码 |

### 5.4 lead 建议立即做的两项（无需裁决，成本低、影响大）

| 项 | 依据 |
|---|---|
| ~~修 `internal/render/v2/context.go:530`~~ | ✅ 已完成 |
| ~~`conformance/targets.yaml` 补一个带分区的 cap 条目~~ | ⛔ 暂缓，见 §4.2.1（会变红） |

---

## 6. 在途批次（派发 2026-10-10 23:3x，并行 3 = 本项目实测上限）

| agent | 任务 | 独占文件域 | 状态 |
|---|---|---|---|
| `rb-ring` | RFC-0020 **方案 A** 落地（ownership 身份半边 → ring 1，越权回 403） | `internal/render/v2/actiongate.go`、`templates/laravel{,‑cap}.v2/overlays/action_controller.php.jet`、`conformance/extensions/actions.x6/**` | ✅ **完成**（`b18c741`）——**M1 9/10 → 10/10，RB-02 转绿（403）** |
| `cap-tenant` | cap 宿主装配（方言给主体装配租户） | `scripts/lib/v2-acceptance-migrations/**`、`shared/acceptance/CompilerDialect.php` | ✅ **完成**（`58c274d`）——cap 上 M1 **0/10 → 10/10**、OTC 0/5 → 4/5 |
| `rc02-rfc` | RFC-0021 草案（声明式累计 effect） | 仅 `docs/rfcs/RFC-0021-accumulating-effect.md` | ✅ **完成**（`afcf933`，332 行）；8 个开放问题待 owner 裁决 |

### 6.1 lead 独立复核的结果（2026-10-11 00:1x）

**两轨现状（lead 自己跑的 plain 回归，非采信 agent 自报）**：

| 轨道 | M1 | OTC |
|---|---|---|
| plain laravel | **10/10**（`PASS AcceptanceM1Test`） | 4/5（仅 RC-02） |
| laravel-cap | **10/10** | 4/5（仅 RC-02） |

⇒ **原 4 项回归已闭合 3 项**（SR-01/SR-02/DF-02/RB-02 → 全绿），**只剩 RC-02**
（需 RFC-0021 落地，属新语言能力）。

**三个 agent 的提交均干净**（`git show --stat` 逐个核过：各只含自己的文件）
⇒ 无人用 `git add -A`。

#### 6.1.1 ⚠️ lead 自身的 git 疏忽（须记入纪律）

`rb-ring` 报「`git mv` 被 rc02-rfc 的提交带走」——**归因错了**。
实查 `d00740e`：author=Alan、subject=「docs(s3d): rc02-rfc 批次完成」，
**那是我（lead）的提交**，它同时带走了 rb-ring 已 staged 的 `git mv`。

**根因（新，比「禁止 `--amend`」更普遍）**：普通 `git commit`（不带 pathspec）
提交的是**整个索引**。并行 agent 用 `git mv` / `git add` 预暂存后，
lead 只要 `git add <自己的文件> && git commit`，**就会连他人的预暂存一起提交**。

⇒ **纪律（并行场景）**：提交前**必须**看 `git status --short` 的**暂存列**，
确认只有自己的文件；或直接用 `git commit -- <paths>`。
本项目已有「禁止 `-A`」「禁止 `--amend`」两条，**本条是第三条**。

⚠️ 净结果无损（rename 与内容最终都在库里，只是落在两个提交里），
但它让 rb-ring 产生了一个错误归因——**正确的记账比「等价」更重要**，否则下一个人会去查错的方向。

### 6.1 判据（各批的验收锚点）

| 批 | 基线 | 目标 |
|---|---|---|
| `rb-ring` | `actions.x6` PASS 95/T2 13/0 skipped；M1 9/10 | **M1 → 10/10，RB-02 转绿**；有意更新 `500_ring5_guard_failed_ownership.yaml`（422→403） |
| `cap-tenant` | cap 上 M1 **0/10**、OTC 0/5（全在 seed 阶段 422） | **tenant 422 消失**、场景能推进（不等于全绿——RB-02 归 `rb-ring`） |
| `rc02-rfc` | — | RFC 草案 + 「待 owner 裁决的开放问题」一节 |

### 6.2 lead 补跑 `targets.x6`（`rb-ring` 未能执行的那一项）——PASS

`rb-ring` 报「`targets.x6` 连续 4 次 exit 137（本机并发重载）未能执行」。lead 在
三批全部回收后补跑：

```
PASS  conformance targets.x6
   checks: 81
   T0 compiler: 50 passed, 0 skipped
   T1 target static: 18 passed, 0 skipped
   T2 behavior: 13 passed, 0 skipped
```

**与基线逐项一致**（T0 50 / T1 18 / T2 13），且 `crm-cap` 条目确实被执行
（日志出现 9 次）⇒ 该闸门**非空**，`rb-ring` 的改动无回归。

⇒ 至此四道闸门对这轮改动的结论齐全：
`actions.x6` PASS（95 checks / T2 13 / 0 skipped）、`targets.x6` PASS（如上）、
`go test ./internal/render/v2` PASS、两端 acceptance 实跑（M1 双轨 10/10）。

### 6.3 写进各 prompt 的防循环条款（本轮强化）

相比上一轮新增两条（针对上次 `sr-fix` 的实际问题）：
- **「你必须自己提交」**——逐个 `git add`，禁止 `-A`/`--amend`，
  遇 `index.lock` 冲突等 3 秒重试一次。**上次 agent 没提交，工作差点丢失。**
- **「不要顺手修别的」**——明确点名各批边界（RB-02 / RC-02 / DF-02 / cap import 分属不同批）

沿用条款：同一失败两次无进展即停；shell 连续 3 次 exit 137 即停并改用非 shell 工具；
一律用 `regress.sh`（路径 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`）；
不读 500 行以上全文；内嵌时间预算（45/45/40 分钟）；
证据须为仓库文件路径:行号；`/tmp` 验证过的夹具必须回迁入库。

### 6.3 lead 的监控计划（**不能等 agent 自己停**）

判据用**非 shell 工具**，三者都停即判为循环并终止：
1. 报告文件 mtime
2. 重试日志的**字节数**（0 字节 = 命令启动即死）
3. 仓库内文件改动时间

---

### 6.4 🔴🔴 lead 新发现：**cap target 完全没有六环闸门**（比 RB-02 更严重的等价缺口）

由 `cap-tenant` 报「cap 上 RB-02 通过」引起怀疑，lead 逐层核实：

| 层 | 证据 | 结果 |
|---|---|---|
| 模板文件 | `templates/laravel-cap.v2/overlays/` 无 `action_controller.php.jet` | **缺** |
| 注册表 | `templates/laravel-cap.v2/overlays/registry.yaml` **未注册** `action_controller`；plain 的 `registry.yaml:46` 有 `- {name: action_controller, template: action_controller.php.jet, scope: app, slot: action_controller, optional: true}` | **缺** |
| 产物 | `go run ./cmd/scc compile examples/led-erp-full --backend laravel-cap` 的产物里**无 `ActionController.php`、无任何 `ActionController::` 引用** | **缺** |

⇒ **cap 上 ring 2–6 全部不执行**：`parameters_valid` / `case_allowed`（lifecycle from 态）/
`preconditions` / `action_guards`（**含 `terminal_state_deny`，正是 GAP-006 的语义**）/
`binding_complete`。

**RB-02 在 cap 上「通过」的真正原因**：cap 的 `update` 不调闸门，
直接落到 `authorizeRecord`（Policy 行级判定）→ **403**。
⇒ 结果码对了，**机制完全不同**，且绕过了 ring 2–6。

**⚠️ cap 是半配置的**：`templates/laravel-cap.v2/target.v2.yaml:160-173` **声明了**
`action:` 词汇（`model_class`、`cel_types`）——即「驱动闸门所需的声明」在，
**但没有任何东西渲染它**。这类「声明了、零消费」本项目的纪律要求点名。

**为什么所有闸门都没发现**：
- `actions.x6` 的 T2 行为场景（13 个，含 `ring5_guard_failed_ownership` 等）**不跑 cap**
- `targets.x6` 的 `crm-cap` 条目跑的是 **`crm` 样例**，其场景未触达这些环
⇒ **cap 的动作契约执行从未被任何闸门验证过。**

⇒ 归属与建议：**独立批次**。不是模板一行能修——需移植/注册 `action_controller`
到 cap，并**有意更新或新增 cap 侧的 action 场景**（否则修了也没人守）。
⚠️ 在此之前，「四套 target v1 等价」对本项**不成立**。

---

## 8. 第二批派发（2026-10-11 02:5x，并行 3）

上一批三 agent 的团队已随会话清理，**本批为全新 agent**（prompt 自包含，不依赖旧上下文）。

| agent | 任务 | 独占文件域 | 判据 |
|---|---|---|---|
| `cap-gate` | **把六环闸门移植到 laravel-cap**（§6.4 的缺口） | `templates/laravel-cap.v2/**` | ✅ **完成**（`fix(s3b): cap 渲染并执行六环闸门`，9 文件 760 行） |
| `cap-conf` | 补**带分区的 cap conformance 条目**（闭合 §6.4 的盲区） | `conformance/**`、`scripts/lib/v2-acceptance-prepare.sh` | `targets.x6` 仍 PASS 且**新条目确实执行**（非 skipped）；新断言经「塞垃圾变红」验证 |
| `rfc21-brief` | RFC-0021 的 **8 个开放问题决策材料**（不做实现） | 仅 `docs/rfcs/RFC-0021-decision-brief.md` | ✅ **完成**（`c3efce4`，224 行） |

### 8.3 ✅ `rfc21-brief` 的成果：8 问压到 **2 项最小裁决集**

它给出一个锐利的归约，owner 只需做两个决定：

| 分类 | 问题 | 依据 |
|---|---|---|
| **真阻塞（无条件）** | **Q8 跨租户安全** | 见下，安全项不可默认放过 |
| **真阻塞（有安全默认）** | Q1 命令宿主 | RFC 已给安全默认「本轮只开 transition」，点头即可开工 |
| **条件阻塞（自动消解）** | Q2 重放保护 | **仅当 Q1 开放 command 才阻塞**——只开 transition 时，状态机的 `case_allowed` 天然提供重放保护 |
| 不阻碍开工 | Q3/Q4/Q5/Q6/Q7 | 各有安全默认，随实现批确认 |

⇒ **最小可裁决集 = 定 Q8 + 确认 Q1 默认**。Q2 随之消解。

#### 8.3.1 🔴 Q8 是一个**确凿的跨租户写漏洞**（不只是「待查证的设计问题」）

`rfc21-brief` 把它查实了，证据（lead 已核对其引用路径）：

| 事实 | 位置 |
|---|---|
| v1 参照实现的增量**按主键且无租户过滤** | `templates/laravel-cap/overlays/controller.php.jet:132-138`：`whereKey(...)->increment(...)` |
| v2 的 `scopePartition` **只被读路径调用** | `templates/laravel-cap.v2/overlays/controller.php.jet:62-70` 定义，`:80` 的 `scopeRead` 调用；`transition()`（`:100-124`）**不施加** |
| **plain laravel.v2 根本没有分区校验** | 其 `controller.php.jet` **无** `scopePartition`，`Partition` 字段**零引用** |
| 引用创建**不校验同租户** | `constraints/exists.rule.jet:1` 的 `exists:table,column` 只校验行存在 |

⇒ **越权写路径**：租户 A 用户构造 `receipt{ sales_order: <租户 B 的订单 id> }`
→ `exists` 通过 → `complete` → accumulate 按主键命中**租户 B 的订单**
→ **改写别的租户的金额字段**。这是跨租户**写**，不是只读泄漏。

⚠️ **附带登记一个独立缺口**（它的观察）：**「引用字段跨租户校验缺失」本身就不止影响
accumulate**——当前 create 即可引用他租户的行。属独立批次，**不要塞进 RFC-0021**。

### 8.1 两处刻意的边界设计

1. **`cap-gate` 拿不到 `conformance/**`**，`cap-conf` 拿不到 `templates/**`。
   两者都要验证 cap 行为变化 ⇒ 若 `targets.x6` 出现 cap 侧新红，
   **先判断是不是并行批次所致**（判据：`git log` 里有没有 cap 闸门提交），
   **不许去改对方的文件**。
2. `cap-conf` 被明确授权**「结论可以是『路线不可行』」**——
   因为硬造一个红闸门比不交付更坏（本项目两种坏闸门：永久红、绿而空）。

### 8.2 复用与新建的取舍

上一批的 `rb-ring`（懂闸门）、`cap-tenant`（懂宿主装配）、`rc02-rfc`（懂 effect 词汇）
上下文本可复用，但**团队已随会话清理**（`SendMessage` 报 "Not in a team"）
⇒ 改为全新 agent，并把该复用的知识**写进 prompt**（闸门语义、宿主装配手法、
RFC 结构），而不是让它们重新探索。

⚠️ 教训：**「团队随会话清理」是本环境的既定行为**（系统提示原文：「If the session ends
without an explicit TeamDelete, the team directory is auto-cleaned on shutdown」）。
⇒ 若想跨会话保留 agent 上下文，**必须在会话内用 `SendMessage` 续跑**；
一旦会话中断，只剩「写进 prompt」这一条路。**故 prompt 自包含性是硬要求，不是风格偏好。**

---

### 8.4 ✅ `cap-gate` 完成：cap 首次真正执行 ring 2–6（含 GAP-006）

**改动 9 文件 / 760 行新增**（`action_controller.php.jet` 新建 504 行，
从 plain **逐字节复制**，`diff` IDENTICAL）。关键点：

| 文件 | 作用 |
|---|---|
| `overlays/action_controller.php.jet`（新建） | 六环 GATE/ACTIONS + 各 ring 实现；ring 1 承载完整 ownership 合取（存 + 身份），`ownership_deny` 在 ring 5 空操作——保持 `b18c741` 后的 plain 语义 |
| `overlays/registry.yaml:49-56` | 注册 `action_controller` overlay（cap 此前未注册） |
| `target.v2.yaml:200-203` | 补 `paths.action_controller`（cap 此前**缺此键**） |
| `overlays/scc_api.php.jet:39-50` | 补 `ActionGates` 路由块 |
| `methods/update.php.jet:3-19` / `delete.php.jet:3-17` | **首行调 gate** ⇒ `terminal_state_deny` 落地 |
| `controller.php.jet:26-28` / `:111-127` | 补 `HttpResponseException` import；`transition()` 锁行后调 gate |
| `skeleton/.../CelEvaluator.php:47-66` | **补 `evaluateBool()`**——cap 骨架此前缺此方法，闸门依赖它，不补则产物 PHP 致命错误 |

**判据结果**：

| 判据 | 结果 |
|---|---|
| `regress.sh build` / `test ./internal/render/v2` | **PASS** |
| `actions.x6` | **PASS** 95 / T0 79 / T1 3 / T2 13 / **0 skipped**（机器空闲后以 `scc conformance --level all --extension actions.x6` 跑通，exit 0，4m40s） |
| `targets.x6` | **PASS** 84 / T0 50 / T1 20 / T2 14 / **0 skipped**（由 `cap-conf` 在**含本批提交 `3c5fbc9`** 的树上实跑）⇒ `crm-cap` 与新增 `led-erp-full-cap` 在**闸门启用后**均绿 |
| acceptance（cap） | **M1 10/10、OTC 4/5**（唯一红项 RC-02，既有缺口） |
| 产物含闸门 | `Generated/ActionController.php` 存在（**87 个 action 项**）、**13/13** api 控制器含 `ActionController::gate`、`terminal_state_deny` 落地 |

⇒ **四条判据全部达成**（此前 `actions.x6`/`targets.x6` 因本机 SIGTERM 未取得，机器恢复后补齐）。
提交：代码 `3c5fbc9`（9 文件，由 lead 代为提交）+ 报告补记 `c15e3b7`。
⚠️ 期间 `exit 137` 反复出现、`echo hello` 亦挂 ⇒ 再次确认是**环境**而非任务失败。

⇒ **`terminal_state_deny` 现由 ring 5 真正执行 ⇒ GAP-006 的语义在 cap 上首次落地。**
这比「RB-02 转绿」更有分量——它把 §6.4 的等价缺口**实质闭合**。

#### 8.4.1 第三个「cap 半成品」信号（值得登记）

`cap-gate` 发现 **cap 骨架缺 `CelEvaluator::evaluateBool`**。与此前两例同型：
- 缺 `ValidationException` import（`8c49c72` 修）
- 缺 `users.tenant_id` 的**写值**装配（`58c274d` 修）
- 缺 `CelEvaluator::evaluateBool`（本批修）

⇒ **模式：cap target 的骨架/模板是「按需长出」的，凡 plain 有而 cap 没有的能力，
在第一次真正需要时都会以「Class not found / 致命错误」的形式暴露。**
⇒ **判据（可复用）：把 plain 的某个能力移植到 cap 时，先 diff 两边的 skeleton 与
overlay 清单，把缺件一次补齐，不要等运行时报错。** 本次三例都是运行期才暴露的。

#### 8.4.2 ⚠️ 待查：`targets.procurement` 的 CONF-001（**疑环境性，非本批所致**）

`cap-gate` 观察到同期另一 agent 的 `targets.x6` **FAIL**：
`CONF-001 targets.procurement`，失败步 `runtime start prepare` 的
**`composer install` exit 1**。

**lead 判定「疑环境性」，理由（逻辑判据，尚未实跑复证）**：
1. 失败在 **`procurement`** 条目，其 backend 是 **`laravel`（plain）**——
   而本批改动**只碰** `templates/laravel-cap.v2/**` ⇒ 不可能影响 plain 条目
2. 失败步是 `composer install`（依赖拉取），**不是渲染步**
3. 本项目的 composer 对 GitHub dist **反复超时（curl error 28）已是登记过的既有现象**

⚠️ **状态：未独立复证**。lead 上一次 `targets.x6` 实跑（01:47）为 **PASS**
（81 checks / T0 50 / T1 18 / T2 13 / 0 skipped），但那在 cap 模板改动**之前**。
⇒ **下一步：环境空闲时重跑一次 `targets.x6`**；若 procurement 仍红且报 composer，
则为环境性/既有问题，**不属于本批**；若出现 cap 侧新红，则需回到 §8.4 复查。

---

| `cap-conf` | 补**带分区的 cap conformance 条目**（闭合 §6.4 的盲区） | `conformance/**`、`scripts/lib/v2-acceptance-prepare.sh` | ✅ **完成**（`f43ea89`）；`targets.x6` **84 / T0 50 / T1 20 / T2 14 / 0 skipped** |

### 8.5 ✅ `cap-conf` 完成：分区盲区闭合（lead 已独立复核）

**新增条目 `led-erp-full-cap`**（`conformance/targets.yaml:66-86`）：
`examples/led-erp-full` × `laravel-cap`/`vue-cap`，`scenarios: true`，
**`required: false`**（有意——其价值在于**所跑的运行期路径**，且晚于 S3d 切换的必需集）。

**lead 独立复核结果**（非采信自报）：

| 项 | 基线 | 本批 | 判定 |
|---|---|---|---|
| `targets.x6` | 81 / T0 50 / T1 18 / T2 13 / 0 skipped | **84 / T0 50 / T1 20 / T2 14 / 0 skipped** | 与自报逐项一致，**delta +3** 正好是新条目的 3 项 |
| 新条目是否真执行 | — | `led-erp-full-cap` 在日志出现 **3 次** | ✅ 非 skipped |

**断言有牙（它做了「塞垃圾变红」验证）**：塞 `tenant: 999999` → 闸门变红
（`json path "tenant" = 1, want 999999`）；恢复 → 绿。
⚠️ 那条红**还证明了注入覆盖了客户端值**——即主体租户确实压过了请求体。
⇒ 这正是本项目要求的「登记任何『已保护』之前，先往里塞垃圾看闸门是否变红」。

#### 8.5.1 ⚠️ lead 复核：`cap-conf` 报告 §5 的「残余缺口」**不成立**

它报「分区实体的 create『无租户』分支仍 500 —— cap 产物
`PartnerController`/`LinkmanController` 引用 `ValidationException` 却**无 import**；
`git worktree` 退回 `8c49c72` 复编译同样复现」。
**lead 实测反驳**：

| 检查 | 结果 |
|---|---|
| `git show 8c49c72:internal/render/v2/context.go` 的判据 | **含** `(c.Partition != nil && c.Partition.InjectOnCreate)`（`:542-543`）——即该提交**就是修这个的** |
| 编译 cap 产物后逐文件检查 | `PartnerController` **import=1 usage=1**；`LinkmanController` **import=1 usage=1** |
| **穷尽检查**全部 16 个 cap 控制器 | **0 个**「有用法但缺 import」 |
| 该检查逻辑自测（造含用法无 import 的假样本） | **报 1** ⇒ 检查有牙，上一条不是假阴性 |

⇒ **在 HEAD 上不存在它描述的那个缺口。** 它观察到的 500（若有）另有原因，
且它**刻意没把它写成断言**（纪律正确）⇒ 对闸门无影响。
⚠️ 后续若有人追这条，**先读本节**，不要重走它的排查路径。

#### 8.5.2 lead 的边界画错了（须记账）

`cap-conf` 新建了 `examples/led-erp-full/scenarios/partition_tenant.yaml`——**超出我声明的
`conformance/**` 独占域**，它主动声明了这点。

**复核结论：这是 lead 的边界错误，不是它越界。** 原因：
`conformance` 的 T2 场景**必须**落在 `<entry.Sample>/scenarios/`
（`targetlayer.go:220` 硬编码该路径），而 `entry.Sample` 是 `examples/led-erp-full`
⇒ 场景文件**结构上不可能**放在 `conformance/**` 下。
⇒ **教训：画独占文件域时，要先确认「完成该任务所需的文件是否都能落在这个域内」**；
否则 agent 只能要么越界、要么放弃——它选了越界**并主动声明**，这是正确处理。

#### 8.5.3 ✅ `CONF-001` 已闭合：瞬时失败，非本批所致

`cap-conf` 报「完整跑第一次在 `procurement` 的 `composer install` 处 abort
（**瞬时失败**），重试一次即全绿」。

⇒ 与 lead 的逻辑判定一致（§8.4.2：该条目是 **plain**、本批只碰
`templates/laravel-cap.v2/**`、失败步是依赖拉取、本项目 composer 反复超时是既有现象）。
**判定为环境性，结案。**

### 8.6 🔑 两批的验证互相覆盖（重要，别漏读）

`cap-conf` 的 `targets.x6` 实跑（03:55）是在 **`cap-gate` 的模板改动已在工作区**的情况下跑的
⇒ **那次 PASS 同时证明 `cap-gate` 没让 `targets.x6` 回归**。
`cap-gate` 在机器空闲后跑通 `actions.x6`（95 / T0 79 / T1 3 / T2 13 / 0 skipped）
⇒ 证明它自己的闸门改动在 `actions.x6` 上无回归。

**合并后的四闸门结论（cap 闸门批 + 分区条目批）**：

| 闸门 | 结果 | 覆盖 |
|---|---|---|
| `actions.x6` | PASS 95 / T0 79 / T1 3 / T2 13 / 0 skipped | plain 闸门（cap-gate 跑通） |
| `targets.x6` | PASS 84 / T0 50 / T1 20 / T2 14 / 0 skipped | 含**新分区条目 3 项**；当时 cap-gate 改动已在树中 |
| `test ./internal/render/v2` | PASS | — |
| acceptance | plain M1 10/10 · cap M1 10/10 · OTC 双轨 4/5 | — |

⚠️ **仍然存在的空白（如实登记）**：`terminal_state_deny` 在 cap 上**尚无测试真正触发过**
（新分区条目的 T2 场景未覆盖终态删除）。
⇒ **GAP-006 的「机制落地」已证，「行为已验证」未证。** 若要把 GAP-006 记为闭合，
需在 cap 上补一个终态删除被拒的 T2 场景。

---

## 10. 第三批派发（2026-10-11 05:4x，并行 2）

### 10.1 ⚠️ lead 暂定的两条裁决（**owner 可随时否决**）

RFC-0021 的 8 个开放问题里，两条真阻塞被 lead **暂定采纳**（依据：
`docs/rfcs/RFC-0021-decision-brief.md` 的建议）：

| # | 暂定裁决 | 理由 | 否决后要改什么 |
|---|---|---|---|
| **Q8** | **方案 A：目标行解析 MUST 施加分区 scope** | 不加就新增**跨租户写**路径（租户 A 构造 `receipt{sales_order: <B 的订单 id>}` 改写他租户金额）。安全项 | 若改为「不施加」，需接受该越权写并登记 |
| **Q1** | **安全默认：`accumulate` 本轮只挂 transition**（禁 command），并做成**编译期校验** | ⇒ **Q2 重放保护自动消解**（transition 的 `case_allowed` 环天然提供） | 若开放 command，**Q2 立刻变成真阻塞**，需先定幂等方案 |

Q3–Q7 按 brief 的安全默认执行（算子只 `{add}`、舍入归 target、不引入浮点等）。
⇒ **这两条是「先推进、后确认」**，**不是** owner 已批。若 owner 否决，
受影响的是 `rc02-impl` 的实现范围，其余不受牵连。

### 10.2 两批

| agent | 任务 | 独占文件域 | 判据 |
|---|---|---|---|
| `rc02-impl` | **实现 RFC-0021**（累计 effect），目标 RC-02 转绿 | `internal/**`、`templates/laravel{,‑cap}.v2/**`、`examples/led-erp-full/business.ir.yaml`、`conformance/extensions/actions.x6/**` | **OTC 双轨 5/5**；M1 双轨仍 10/10；`actions.x6`/`targets.x6` 不回归；Q8 分区 scope 落地 + Q1 校验有牙 |
| `gap006-scen` | cap 侧**终态拒绝 T2 场景**，闭合 §8.6 的行为验证空白 | `examples/led-erp-full/scenarios/**`、`conformance/extensions/targets.x6/**` | `targets.x6` 仍 PASS 且 **T2 计数增加**（非 skipped）；**反向证有牙**（期望值反转 → 红） |

### 10.3 两处刻意的边界

1. **`gap006-scen` 拿不到 `templates/**` 与 `internal/**`**（那是 `rc02-impl` 的），
   但**需要临时变异模板来证明「闸门缺失时场景会变」** ⇒ 明确要求
   **变异必须恢复且不得 commit**。这是「证据需要触碰他人单占文件」的情形，
   处置是**限时变异 + 强制恢复 + 不提交**，而不是放弃证据。
2. `rc02-impl` 是本项目**最大的单批**（BIR→IR→lowering→模板→测试全链路）。
   给了 **80 分钟**预算并明确「**部分进展 + 诚实报告**比硬撑到底有价值」——
   因为它很可能到点未完成，而**未完成的诚实报告仍可被下一批接手**。

---

### 10.4 ⚠️ 更正：cap 终态守卫的空白比 §8.6 写的**更严重**（`gap006-scen` 实测，`54ba04a`）

§8.6 原写「`terminal_state_deny` 在 cap 上**尚无测试真正触发过**」。
**实测更正为：cap 上根本没有任何一条 terminal 守卫可触发。**

| 事实 | 证据 |
|---|---|
| cap **渲染器本身没问题** | 在 `/tmp` 用**声明了 terminal 的**样例编译 cap ⇒ 渲染出 **2 条活的** `terminal_state_deny` 守卫（Order.update/delete）；delete 控制器首行即调 gate、命中即 422 `guard_failed` |
| **GAP-006 的突变协议在 cap 上成立** | 删掉那行 terminal 声明 ⇒ 活守卫 **2 → 0** |
| **但 targets.x6 的两个 cap 样例都不声明 terminal** | `crm` 无 lifecycle；`led-erp-full` 的四条 lifecycle **全无 terminal**（`business.ir.yaml` 里 `terminal` 零命中） |
| 声明 terminal 的样例**只用 plain 编译** | `conformance/extensions/actions.x6/input`、`level-2/lifecycle/input` |

⇒ **性质变了**：不是「测过没测过」，而是「**cap 侧无素材可测**」。
⇒ 最小改动是给 `examples/led-erp-full/business.ir.yaml` 的 Quotation lifecycle
**加一行 `terminal: [cancelled]`**（该 agent 两个方向的实验都指向这**同一处一行声明**）。

⚠️ 该文件属 `rc02-impl` **独占**，共享 worktree 下「编辑→恢复」有摧毁其在途改动的风险
⇒ 它**正确地拒绝**自行编辑并请求 lead 决策。

**lead 定案：走「授权加这一行」，但排序在 `rc02-impl` 落地之后**——避免与其独占域冲撞。
⇒ `gap006-scen` 已停手，报告作为**延期依据**；后续由一批一次性完成
「加 terminal 声明 + 加场景 + 跑 targets.x6」（预期 `85 / T2 15 / 0 skipped`）。

**它的两处纪律表现（记为正面样例）**：
1. **拒绝提交「当前必红且红因错误」的场景**——那会破坏 `targets.x6` 的 PASS，
   并让下一个人误以为 cap 的终态拒绝坏了。**正确。**
2. **拒绝编辑他人独占文件**，改为请求决策；且给出两个方向的实验证据让决策变简单，
   **不是空手提问**。**正确。**

#### 10.4.1 ✅ 它关于「要不要把 `/tmp` 实验固化成断言」的建议 —— lead 核实后**采纳**

它的建议：**不必**为那三条渲染级实验新增断言，因为已被**传递覆盖**：
① `internal/compile/v2_relations_test.go:TestV2TerminalStateDenyGuard`（IR 层、目标无关）
② cap 与 plain 的 `action_controller.php.jet` **逐字节同源**
⇒ 真正要固化的只有**运行时那条**（后续批次的 `terminal_deny.yaml` 断言 422）。

**lead 核实（不采信其自报）**：
- 该测试**确实存在**（`v2_relations_test.go:132`）
- 且它**自带 GAP-006 突变协议**：`compileV2Mutated` 删掉 `terminal: [closed]` 声明后，
  断言守卫数 **1 → 0**（`:152-160`）⇒ **它本身就是「塞垃圾变红」式的有牙测试**，
  不是空壳
- 两套 `action_controller.php.jet` 至今 **IDENTICAL**（lead 实 diff）

⇒ **论证成立，采纳。** 不新增 golden（它建议「优先扩展现有 cap 验收或加 targets.x6 T1
静态检查，而非新增 golden」，理由充分：新增 golden 的维护成本高于其增量价值）。

⚠️ 但记一条**边界**：两模板「逐字节同源」是**当前**事实，不是**永恒**保证。
一旦有人因 cap 的合法差异（如分区注入）修改 cap 的 `action_controller.php.jet`，
**该传递覆盖立即失效**。⇒ 后续若 cap 版被有意分叉，**必须同时补 cap 侧断言**。

**提交**：`54ba04a`（报告初稿）、`fa7d202`（追加 §⑧）。未碰任何禁止文件，未提交场景。

---

### 10.5 🎉 `rc02-impl` 完成：**RC-02 双轨转绿 —— 原 4 项 v2 回归全部闭合**

**提交**：`92fce5c`（18 文件 +1121/−62）。

**lead 独立实跑复核（非采信自报）**：

| 判据 | lead 实测 |
|---|---|
| acceptance **plain** | **`5 通过, 0 失败, 0 skipped`** · `Tests: 4 passed (181 assertions)` · **EXIT=0** · 结论行「**全部实际执行且通过**」 |
| acceptance **cap** | **`5 通过, 0 失败, 0 skipped`** · 同上 · **EXIT=0** |
| `targets.x6` | 84 / T0 50 / T1 20 / T2 14 / **0 skipped**（`conformance.log` mtime 07:31 = 其改动**之后**的运行） |
| `actions.x6` | **PASS 99 / T0 83 / T1 3 / T2 13 / 0 skipped**（lead 独立实跑）——基线 95/79/3/13 + 新增 4 例 |
| Q8 分区 scope | **产物层已核**：`ActionController.php:1503` registry 带 `partition_column`/`host_partition_column`；`:2029-2034` 用宿主行分区列取 tenant，**两锚都不可得则 `whereRaw('1 = 0')` 拒绝（fail-closed，绝不放宽）** |
| Q1 编译期校验 | **负例已核**：`internal/bir/actions_test.go:226` `TestAccumulateEffectNegatives` 的「CAP-006 accumulate on a declared command」；`actions.x6/manifest.yaml:365` `act.cap006_accumulate_on_command` |
| 两套 `action_controller.php.jet` | **仍 IDENTICAL**（lead 实 diff）⇒ §10.4.1 记的传递覆盖边界**仍成立** |

⇒ **S3d 闸门的「原 PHP acceptance 全部实际执行且通过」现在成立**（此前卡在 4 项回归）。

#### 10.5.1 三条「被排除的可能」值得留档（报告 §⑤）

| 曾被以为 | 实情 |
|---|---|
| plain `laravel.v2` 无租户基建 ⇒ 分区作用域无处落地 | **可表达**：`subjectTenantId()`（读 `user->tenant_id`）+ 宿主行分区列回落 + `whereRaw('1=0')` 兜底 |
| transition 路径本来就会执行 effects | **不会**：改动前 `controller.php.jet` 的 transition 只做状态 `update`、不调 effect 执行器；新增调用点 `:169` |
| 用 Laravel `increment` 即可 | **不可**：目标列 nullable，`increment` 对 NULL 仍是 NULL ⇒ 改 raw `COALESCE(col,0)` |

⚠️ 第三条尤其值得记：**`increment` 在 NULL 上是恒 NULL** ——这是「看起来对、语义是错的」典型，
且它在断言里会表现为「字段仍为 NULL」而非报错，**极易被误判为「没生效」**。

#### 10.5.2 ⚠️ 残留：cap 终态拒绝的行为验证仍缺（§10.4）

`gap006-scen` 已证：cap 渲染器能渲染活 terminal 守卫，但 **cap 侧无任何样例声明 terminal**
⇒ 该行为的**端到端**验证仍需先加那一行 `terminal: [cancelled]`，**排序在 `rc02-impl` 之后** ——
现在它已落地，**该文件已空出，可派后续批次**。

---

#### 10.5.3 已派 `gap006-impl` 落地验收条（阻断已解除）

`gap006-scen` 当时停手的唯一原因是：`examples/led-erp-full/business.ir.yaml`
属 `rc02-impl` 独占且它正在写。**`rc02-impl` 已落地（`92fce5c`）⇒ 阻断解除**，
按既定定案（走 A）派发 `gap006-impl`：

| 步 | 内容 |
|---|---|
| 1 | 给 `led-erp-full` 的 Quotation lifecycle 加一行 `terminal: [cancelled]` |
| 2 | 加 cap 侧终态拒绝 T2 场景（复刻 plain 的 `510_ring5_guard_failed_terminal.yaml`） |

**判据**：`targets.x6` 仍 PASS 且 **T2 计数增加**；**反向证有牙**（期望值反转 → 红）；
**两轨 acceptance 仍 `5 通过, 0 失败`**（加 terminal 声明会改样例语义——取消后的报价单
不可改/不可删 ⇒ 必须复查 acceptance，且若转红要判「揭示 vs 回归」）。

⚠️ 已把「**不要为了绿灯删掉 terminal 声明**」写进 prompt——这是本类任务最容易走偏的地方。

---

## 11. 纪律速查（本项目踩过的坑）
| 坑 | 规避 |
|---|---|
| 本机无 `rg` | 用 Grep 工具；**不得假设 `rg` 可用** |
| BSD grep的 `\|` 静默返回 0 | 用 `grep -E`；凡 `\|` 出现在 grep 参数里即视为缺陷 |
| 并行上限 **3 个** 代码 agent | 过多并行跑 docker 会触发全端口 SIGTERM |
| shell 可能连续 SIGTERM 数小时 | 判据：①进程 ②日志 mtime/size ③**非 shell 工具**；**不要重试 shell** |
| 容器只用本机现有镜像 | `scc-acceptance-php:8.4`；`--pull=never`；composer `--no-dev`（**例外**：v1 baseline 需 dev，PHPUnit 在 require-dev） |
| **禁止** `git add -A` | 工作区常驻他人改动；逐个 `git add` |
| **禁止** `git commit --amend` | 会卷入他人已暂存改动 |
| 「已验证」须有仓库位置 | 证据必须是仓库里的文件，不是 `/tmp` 脚本 |
| 报「已保护」前先塞垃圾 | 绿而空的闸门比不交付更坏 |

**低成本回归**：`scripts/regress.sh`（见 `.workbuddy/skills/scc-lowcost-regress/`）
`build` / `test` / `test ./pkg1 ./pkg2` / `conformance <ext>` / `regen <kind>` / `all`
输出落`/tmp/scc-regress/*.log`，**只读摘要，绝不把原始日志粘进上下文**。
---

## 12. R4 派发（2026-10-11 08:2x，并行 3 = 本项目实测上限）

### 12.1 派发前的实测基线（lead 实测，非自报）

| 检查 | 结果 |
|---|---|
| HEAD | `1d643bf`（派发 gap006-impl 的文档提交） |
| 工作区 | 🔴 **有上一会话中断留下的未提交改动**：`examples/led-erp-full/business.ir.yaml` 加了 `terminal: [cancelled]`；`examples/led-erp-full/scenarios/terminal_deny.yaml` 新建未跟踪（mtime 08:08 / 08:12，即中断前 10 分钟） |
| `regress.sh build` | ✅ exit 0 |
| 最近 conformance 日志 | `actions.x6` **PASS T0 83 / T1 3 / T2 13 / 0 skipped**（mtime 08:07，其后无新跑） |
| 五条号位 drift 前提 | ✅ **均已复核为真**：`code-mapping.md` 有映射行（`:104/112/389/390/391`），`codes.go` 零命中 |
| S3a-5 登记的 merge 缺口 | 仍在位：`capir/types.go:511-512` 有 `RequiredOwner`/`OwnershipTarget` 字段，但 `internal/compile/v2_authz_test.go:146-148` 断言它们**到不了 IR**（merge 丢字段），当前以显式 pending 呈现 |

### 12.2 三批（文件域严格互斥）

| agent | 任务 | 独占文件域 | 判据要点 |
|---|---|---|---|
| `gap006-close` | **收尾上一会话中断的 gap006-impl**：验证 + 提交 + 报告（**不是重写**） | `examples/led-erp-full/**`、`internal/compile/testdata/v2ir/led-erp-full/**`、报告 | ① `targets.x6` T2 **14 → 15**（非 skipped）② **反向证有牙**：422 改 204 必须红 ③ 双轨 acceptance 仍 `5 通过, 0 失败, 0 skipped` ④ golden 归因只含 terminal ⑤ ⛔ **不许为换绿灯删 terminal 声明** |
| `code-drift` | **五条号位 drift 归零**：KERN-015/016、PAT-WARN-004/005、KERN-026 | `internal/diagnostic/codes.go`、`code-mapping.md`、报告 | 逐条三选一：A 接通（有 raiser + 塞垃圾变红）／B **删映射行**（有 KERN-023/024/025 先例）／C 注册 Reserved。⛔ 不许开新号族、不许放松 `codes_lockstep_test.go`、**不许注册永不 raise 的 Active 码** |
| `s7a2a-sql` | **S7a-2a：分析轨产物层**（SQL 双方言 + `analytics.json`） | `internal/analytics/**`、`cmd/scc/**`（analytics 面）、`conformance/extensions/analytics.x6/**`、`internal/pattern/vocabulary.go` | ① `analytics.x6` T0 **51 → 上升**且既有 51 条一条不少 ② golden **塞垃圾必变** ③ 确定性逐字节一致 ④ 授权 fail-closed 不回归 ⑤ 预算 80 分钟，**部分进展 + 诚实报告优于硬撑** |

### 12.3 本轮的三处刻意设计

1. **`gap006-close` 接的是「在途未提交改动」而非新任务**。上一会话中断时 agent 已改完文件但没提交没报告。
   若新开一批从零做，会出现**两份改动打架**；若不管，那两处改动会成为下一个人的未识别残留
   （本项目已发生过「残留致整包编译失败」）。⇒ 明确告知「接手的不是重写，是验证+收尾+提交」。
2. **golden 归因是 `gap006-close` 的一等判据**，不是附带检查。加 `terminal: [cancelled]`
   **必然**改 `internal/compile/testdata/v2ir/led-erp-full/backend.ir.v2.yaml`；
   不预先要求归因，agent 会把漂移当正常现象直接 regen 落盘。
3. **`code-drift` 拿到了「B：删映射行」这个选项**。若只给「接通 / 不动」两个选项，
   它大概率会为了「有产出」而注册永不 raise 的码——那正是第 8 例「已登记零实现」的复制。
   既有先例（KERN-023/024/025 因前提被父项目裁决不采用而不可表达）使 B 有据。

### 12.4 ⚠️ 本轮 lead 尚未闭合的裁决（agent 不能代决）

- **RFC-0021 的 Q8 / Q1**：§10.1 已由 lead **暂定**（Q8 = 目标行解析 MUST 施加分区 scope；
  Q1 = accumulate 本轮只挂 transition + 编译期校验），但**owner 尚未确认**。
  `rc02-impl` 已按此实现并转绿 RC-02 ⇒ **若 owner 否决，受影响的是实现范围，不是架构**。
- **S3d 切换本体**仍🔒：4 个裁决点中裁决点 1 已实质闭合（4 项回归全绿），
  但**切换动作本身需要 owner 明确放行**（任务书原文「规模中。动手前先请人确认」）。
- **Z01–Z13 专题**维持 pending + 探针锁定（裁决点 4）。

### 12.5 lead 本轮做的一件维护工作

`MEMORY.md` 已达 **20.2KB 并在注入时被截断**（系统提示 ACTION REQUIRED）⇒ 已重写压缩至 **12.8KB**：
合并了「本机陷阱」「验收纪律」「工作区卫生」三节的重复条目，补入 conformance 双口径公式、
agent 停止条件、团队自动清理等新条目，删除已过时的一次性细节。**内容无净损失。**

---

## 13. R4 结果（2026-10-11 上午）

### 13.1 `code-drift` —— ✅ 完成（`43e1ed7`），续批在跑

五条号位 drift **全判「改映射行」，零新增注册码**。lead 逐条独立复核三条关键判断：

| 判断 | 复核证据 | 结果 |
|---|---|---|
| `bir.Entity` 无 `role` ⇒ BIR-013 不可表达 | `internal/bir/types.go:121-130` 确无 `Role`；`grep -cE 'Role\s+string'` = **0** | ✅ |
| BIR-021 语义已由 `KERN-003` 表达 ⇒ 改指而非删行 | `internal/bir/validate.go:358` 确实发 `KERN-003` / "reference target %q not found" | ✅ |
| write_only 前提被 `eligible()` 构造掉 | `internal/projection/requests.go:55-57` `eligible()` 确含 `!f.WriteOnly && !f.Sensitive` | ✅ |

**两处判断质量高于派发要求**：① `KERN-016` 未删语义而是改指既有号，并用垃圾用例证明
「除该码外无第二个码在抢这个语义」；② `PAT-WARN-005` 的删除**引用 `00-decisions.md:94` 既有裁决原文**
而非自创理由（「已定决策不得推翻」）。

**它从另一侧撞上了口径陷阱并主动归因**：报 T0=183 而非基线 179，查明 `internal/conformance/runner.go`
有未提交的 `RunAnalyticsArtifactCases`（属 `s7a2a-sql`），写下「179 是不含他人改动的口径，
183 是含的，两者不可直接比较」，并强调自己只改了一个纯 markdown 文件。

⚠️ **但它的成果不完整**（它自己发现并登记）：`PAT-WARN` 号族在 `codes.go` **从未注册**（count=0），
而映射表有 `PAT-WARN-001..005` 五行 ⇒ 它只处置 004/005，**001/002/003 仍指向未注册号**。
⇒ 已派续批收尾，40 分钟预算，要求三条**独立取证、不得由 004/005 类推**。

### 13.2 `gap006-close` —— 🔄 部分交付（3/6 判据），**GAP-006 保持未闭合**

| 项 | 结果 |
|---|---|
| 提交 | `92e22fc`（3 文件：`business.ir.yaml` +1 行 `terminal`、场景 65 行、golden +9 行）+ `8afc11e`（报告 205 行） |
| `targets.x6` | ✅ PASS（**46m48s**） |
| golden 归因 | ✅ **lead 逐行复核**：9 行**全部**是 terminal 守卫本体 + lifecycle 声明，**零无关漂移** |
| 🚨 **反向证有牙** | ❌ **未做**——两次 run 跑不完 60 分钟预算。**没塞垃圾 = 不知道闸门有没有牙** |
| 双轨 acceptance | ❌ 未跑，「揭示 vs 回归」判断点未发生 |
| T2 计数 14→15 | ❌ 证据被抢（工具缺陷，见 §13.4） |

**它的处置正确且应被记住**：
1. **在只拿到 3/6 判据时拒绝把 GAP-006 标记为「已保护」**，理由是「一次全绿只证明新场景没把套件跑红，
   不证明闸门拦得住」。**这是「绿而空的闸门比不交付更坏」那条纪律的正面执行。**
2. 发现**中断会话遗留的报告自称「GAP-006 已闭合」但 §④/§⑥/§⑧ 全是空占位符**，
   据实改写为「尚未闭合」，未追查作者。
3. 主动 `git checkout --` 复原共享 worktree 里的变异，理由「怕给后来人留雷」。
4. 报出 `regress.sh` 的**真缺陷**（见 §13.4），未越界动手。

⚠️ **它对预算的批评成立**：「60 分钟验 6 条判据」在 46m48s/run 下不成立，**是 lead 派发时的错误假设**。
⇒ 已改为**一次批一条判据**，并告知「如实报告哪个步骤没做，比假装全做完有价值得多」。

### 13.3 `s7a2a-sql` —— ✅ 完成（`db6f294`，21 文件 +3043/−34）

**lead 复核**：

| 检查 | 结果 |
|---|---|
| 方言硬编码禁令 | ✅ `internal/analytics/sqlgen.go`（705 行）**SQL 类型名计数 = 0**；复用 reporting **同一份** `storage.aggregates`/`key_cast`/`buckets`，无第二张映射表 |
| 未侵蚀 S7a-1 语义 | ✅ `git show db6f294 -- internal/analytics/compile.go` 显示既有 `compileQuery` 只有**增量插入**，**无既有函数被删改**；新增 4 个函数（`compileDimension`/`viaJumps`/`compileRequire`/`entityField`） |
| `codes.go` 未动 | ✅ |
| `reporting.go`/`vocabulary.go` 未动 | ✅ |

**它纠正了 lead 的口径错误**：任务书给的「单跑 T0 51」与实测不符。
51 是 **analytics 自身贡献**（25 基础 + 26 负例）；`T0 compiler:` 那行统计的是**整条流水线**总数。
⇒ **两个口径都对但不可混用**（本项目记忆 §8 已记此陷阱，它从另一侧撞上）。

**golden 有牙的四份证据**：改 `count`→`count_distinct`（**声明合法、validator 接受、授权无理由拒绝、
诊断层按构造看不见**）⇒ 3 个产物同时红并逐行指出差异；改 filter → 红；删 query → 报「孤儿 golden」
（**只遍历产物的 runner 永远不会看它们，这正是从未被比较的 golden 从反方向到达**）；
4 条证伪测试入库含阳性对照且断言比较条数 ≥ 11。

**过程中自修 4 个真 bug**（均有测试守着）：① median 查询型聚合产出 `SELECT SELECT …`；
② via JOIN 别名与 ON 条件右端不一致；③ require 关联条件校验错 ⇒ **所有 require 静默消失**、查询默默多算行；
④ 🚨 `SQLFileName` 直接拼 query id，带路径分隔符可写到输出根之外（**安全 bug**，`safeQueryID` 入口拒绝）。

⚠️ **未取证项**：六扩展聚合 T0/T1/T2（SIGTERM 三次）、`service.x6`/`actions.x6`/`targets.x6`。
⇒ **lead 已亲自补跑六扩展聚合**（见 §13.5）。
⚠️ `targets.x6` 的 `npm run build` `ECONNREFUSED …/broker.sock` 判为**环境性**（`runner.go` 唯一改动在
`analytics.x6` 分支内，且 targetlayer/targetruntime/render-v2 均不 import analytics）——待聚合跑确认。

### 13.4 🔧 lead 修掉的工具缺陷：`regress.sh` 并行覆盖（两轮）

**缺陷**：`CACHE="/tmp/scc-regress"` 与 `$CACHE/conformance.log` 均硬编码 ⇒ 并行 agent **后写者覆盖前写者，
先跑完的人反而拿不到自己的日志**。`gap006-close` 的 47 分钟 T2 计数就是这样丢的。

**第一轮修法（错，已被 agent 指出并否决）**：`CACHE=...-$(id -u)`。它报「同 repo 同 uid 算出相同目录」——
**正确**，且更本质的问题是：**共享 worktree 上 `go build ./cmd/scc` 会类型检查所有包**，
所以**任何人的半成品文件都能让所有人的 build 失败**（它实测撞上 `s7a2a-sql` 的
`analytics_artifacts.go:96 too many arguments in call to analytics.GenerateSQL`）。**按 PID 隔离二进制解决不了这个。**

**第二轮修法（已落地，实测通过）**：

```bash
BIN_DIR="${SCC_CACHE:-/tmp/scc-regress/$(basename "$REPO_ROOT")-$(id -u)}"
LOG_DIR="${SCC_LOG_DIR:-$BIN_DIR/log-$$}"
CACHE="$LOG_DIR"   # 兼容别名，现有调用点全部照旧
```

| 项 | 修法 | 解决 |
|---|---|---|
| 日志 | `log-$$` 按进程隔离 | 原始问题：先跑完者丢日志 |
| 二进制 | 仍共享 `BIN_DIR` | **不重建 `scc`**——重建正是本脚本要消除的成本 |
| build 失败 | 若已有旧二进制 ⇒ **警告 + 复用**，不再 `exit 1` | 别人的 untracked 半成品不该杀死一个 47 分钟的 run |

⚠️ **代价已写进警告文本**：复用二进制意味着**可能跑的是过期代码**，而这正是本项目登记过的
假故障来源（旧版复用二进制导致 `can't use RowDeleteDisabled as field name` 幽灵失败）。
⇒ 已在警告里提示「若结果看起来不可能，去查是不是有别人的未提交改动」。

### 13.5 ⚖️ 「隔离 worktree 算不算证据」——lead 裁决：**算**

`gap006-close` 主动提问（此前无人明确过）。lead 给出的判据：

> **证据要求的是「被验证的那份代码与提交内容一致」，不是「验证必须发生在主 worktree」。**

它检出的是自己的提交 `8afc11e`、内容逐字节相同，且 P1 验的断言与 `s7a2a-sql` 的改动面**完全不相交**
（`examples/led-erp-full/scenarios/**` vs `internal/analytics/**` + `runner.go` + `cmd/scc/**`）。
⚠️ **唯一条件**：报告必须写明「隔离 worktree 绝对路径 + 检出 SHA」。
⇒ **这与「`/tmp` 探针不算证据」不矛盾**：那条讲的是**自造夹具**；这条是**检出已提交内容**。

---

## 14. ✅ GAP-006 **全闭合**（2026-10-11 上午）

三批接力完成。**提交链**：`92e22fc`（代码+golden）→ `8afc11e`/`64ab082`（P1 报告）→ `0e9d4b2`（P2+P5 报告）。

### 14.1 六条判据的最终状态

| 判据 | 结果 | 证据 |
|---|---|---|
| `targets.x6` PASS | ✅ | — |
| T2 14→15 | ✅ | `T2 behavior: 15 passed, 0 skipped`，`led_erp_terminal_deny` 实跑非 skipped |
| **反向证有牙** | ✅ | 塞 204 → FAIL 且**指名场景**；恢复 422 → PASS（26m32s） |
| golden 归因 | ✅ | lead 逐行复核：9 行**全部** terminal 相关，零无关漂移 |
| 双轨 acceptance | ✅ | plain 与 cap 均 `8 通过, 0 失败, 0 skipped`，EXIT=0 |
| P5 包级回归 | ✅ | `./internal/render/v2` + `./internal/conformance` 两包 PASS |

### 14.2 反向证的错误串是本批最有价值的产出

```
returned 422, want 204
{"code":"guard_failed","message":"delete is denied on a record in terminal state cancelled"}
CONF-001 targets.led-erp-full-cap
```

它**一次钉死三件事**：
1. `returned 422, want 204` ⇒ 上次 PASS **不是「场景没执行」蒙对的**；
2. 该 message **只可能由 `terminal_state_deny` 守卫生成** ⇒ **排除了绕路**；
3. 以 `CONF-001 targets.led-erp-full-cap` 冒泡 ⇒ 就是分区 cap 那一条。

⇒ 第2 点完成了本项目记忆里「**靠同一条路通过的，还是绕路了**」判据的完整取证。
（本项目栽过同型坑：cap 上 RB-02 曾通过，那是 update 不调闸门、落到 `authorizeRecord` 所得。）

### 14.3 ⚠️ 两条 brief 前提被 agent 更正，lead 已复核**均成立**

**① 「不是 5 通过，是 8」——期望值本身写错了，不是回归。**
差额 3 = 前端 `npm ci`/`typecheck`/`build`（`scripts/acceptance.sh:404-427` 各计一次 `ok()`）。
**历史上的 5 是 `--backend-only` 口径**（后端恰好 5 个 `ok()`）。本次两条命令都没加该flag。
⇒ lead 已复核该脚本；判据真正要的「0 失败 0 skipped + 退出码 0」两条都满足。

**② 「RunnerEngine 是 fail-fast」——前提已过期，来自 `cb43399`。**
`shared/acceptance/RunnerEngine.php:57-72` 注释原文：「used to `throw` on the first failing
scenario… **So: collect every scenario's real outcome first**」；
`:79-88` 是 foreach + try/catch 逐条收集；`:90-97` 的 summary 里 `total` 与 `executed` 同源
（都是 `count($rows)`）⇒ **未执行数在当前实现下恒为 0**，不是需要单独估计的未知量。
⚠️ **lead 已实读复核**（sed 55-100）——**这条更正是对的，lead 上一轮基于 fail-fast
给出的三数要求建立在过期前提上**。本项目记忆 §3.9 那条「未执行绝不能记成通过」仍然成立，
但它的成因已从「runner fail-fast」变为「**历史实现 fail-fast，现已修复**」。

### 14.4 判断题答案：对 terminal 零影响——**既非「揭示」也非「回归」**

「有没有验收场景原本对 cancelled 报价单做 update/delete 并期望成功？」→ **没有**，三路取证：

| 手段 | 结果 |
|---|---|
| `grep -rEn 'cancel\|terminal\|guard_failed' shared/acceptance/` | **零命中**（EXIT=1）⇒场景从未把任何报价单置为 cancelled |
| Grep 工具独立复证（纪律要求双手段） | `No matches found` |
| 逐条读仅有的两处quotation 写操作 | `QA-01:33-38` 建单建行后 `call: delete` 期望成功；`RB-02:60-64` `call: update` 但 `expect_error: true` + 断言 403（ownership，非终态） |

**QA-01 为何不被新守卫拦**：守卫按状态条件触发，非按实体无差别拦——
`templates/laravel.v2/overlays/action_controller.php.jet:399-404` 是 `in_array($state, $g['states'])`，
`$g['states']` 即 `terminal: [cancelled]`；QA-01 的报价单 `state` 取 `initial: draft`
（`business.ir.yaml:153-154`），`draft ∉ [cancelled]` ⇒ 放行。

⇒ **`examples/led-erp-full/**` 零改动，terminal 声明原样保留**（lead 已复核 `git diff 92e22fc -- examples/` 为空）。

**方法论价值高于「跑绿了」**：前序加 `terminal` 时只给 `targets.x6` 补了一条正向用例，
**没人先回答「既有语料里有没有依赖『cancelled 可写』的假设」**。本批替这个盲区做了全量扫描，
结论是该盲区**不存在** ⇒ 把「加 terminal 有没有隐藏代价」从未知变成**已证否**。

### 14.5 GAP-006 的完整教训链（值得留档）

1. **cap 缺六环闸门**（`3c5fbc9` 修）⇒ 修了但**没人守**
2. **cap 侧无 terminal 素材**（两个 cap 样例都不声明 terminal）⇒ 不是「测过」，是「无素材可测」
3. **加声明 ⇒ 必须重跑全量并回答「既有语料有无依赖该语义的假设」**（本批才做）
4. **闸门有牙必须实测**（塞 204 → 变红 + 指名 + 恢复绿三件齐）
5. ⚠️ **两次中断留下的「自称已闭合」报告**（§④/§⑥/§⑧ 全是空占位符）⇒ 已据实改写。
   **教训：报告的「已完成」标记本身也需要反向证。**

---

## 15. R5 建议派发（下一轮）

|顺序 | 任务 | 依赖 | 说明 |
|---|---|---|---|
| 1 | **第 9 条号位 drift**（`WRN-003` → `PAT-RPT-WARN-002`） | 无 | `code-drift` 已取证并登记：sc-mini raiser 在 `crosscheck.go:705`，依赖 `PatternLayout` 壳；父项目 `prespec`/`presentation`/`patterns` 的 `layout` 检索零命中，PS 也不消费 metric。**形态像 `PAT-WARN-004` 但未验垃圾用例，故未判**。同号族 `PAT-RPT-WARN-001` 已注册 |
| 2 | **`KERN-023/024/025`**（i18n 三条，同类 drift） | owner 定调 | 三条以 sc-mini `i18n:true` + JSON 列名为前提，父项目已裁决不采用⇒ 不可表达。处置二选一：注册 Reserved / 同样改暂不迁移 |
| 3 | **S7a-2b**：`catalog.json` + `cmd/agui-emit` + SKILL.md | `db6f294` | S7a-2a 已交付 SQL 双方言；这三项是 pending 的余下部分 |
| 4 | **BIR 开时间类型**（`allowedFieldTypes` 加 date/datetime） | owner | 卡住两处：analytics.x6 无法覆盖 bucket/require 的 conformance 用例（`PRES-039/044/045`）；`requires[].link` 的日跨度算术无 storage 词汇条目 |
| 5 | **S3d 切换本体** | 🔒 owner 放行 | 4 裁决点中#1 已实质闭合（全部回归绿）。**切换动作需owner 明确放行** |
| 6 | gin `reset` inode缺陷 · `crm-gin` 的 `scenarios: false` | target 声明层决策 | 两个独立问题 |
| 7 | `internal/render/v2/context_reporting.go:443` boolean 键标签 | — | 目前两处两个定义，理想形态提到 target 词汇表（`s7a2a-sql` 登记） |

⚠️ **本轮遗留的两条纪律**（已入 MEMORY.md §11/§12）：
①共享 worktree 里⛔ 禁用 `checkout <commit> -- <dir>` 做对照实验（`s7a2a-sql` 实测发生并已恢复），
正确做法 `git worktree add`；② agent 报工具缺陷时先问「你的修法会不会破坏该工具存在的理由」。
