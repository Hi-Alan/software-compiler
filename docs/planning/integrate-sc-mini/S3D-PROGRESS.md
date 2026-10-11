# S3d 收尾进展交接（跨会话续跑用）

> **新会话读这一个文件即可续跑**，不必重读全部历史报告。
> 最后更新：2026-10-10 19:00 · lead: team-lead

---

## 0. 当前状态一句话

裁决点 1已按owner 裁决「先更正记录再裁决」完成：**记录已更正，实跑证据已入库**，
真实缺口是**5 项 v2 回归**（原记录只认2 项）。修复批次已派发，**尚未回收结果**。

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

⇒ 归属：`internal/render/v2/context.go:530` 一行判据缺失。**成本低但影响面大**
（修它会让所有 partition/computed 实体的产物补上 import）。
建议独立批次，**并从 `crm-cap` 之外补一个带分区的 cap 条目**，让这个盲区闭合。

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

### 5.2 lead 建议立即做的两项（无需裁决，成本低、影响大）

| 项 | 依据 |
|---|---|
| 修 `internal/render/v2/context.go:530`，补 `Computed` 与 `Partition.InjectOnCreate` 分支 | §4.2：cap 在带分区实体上 100% 不可用（M1 0/10） |
| `conformance/targets.yaml` 补一个**带分区的 cap 条目** | §4.2：cap 的等价性从未在分区场景验证过 ⇒ gate 盲区 |

---

## 6. 纪律速查（本项目踩过的坑）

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