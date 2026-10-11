# 裁决点 1 决策材料：原 PHP acceptance 闸门是否放行 S3d

- **日期**：2026-10-10
- **执行人**：team-lead（实跑取证）
- **owner 裁决**：2026-10-10 「先更正记录再裁决」
- **证据**：`reports/evidence/v{1,2}-led-erp-{m1,otc}.spec-report.json`（含逐场景 `detail`）
- **容器**：`scc-acceptance-php:8.4`，全程 `--pull=never`，composer `--no-dev`（v1 baseline 对照轨因需PHPUnit 装了 dev）

---

## 0. 一句话结论

原报告登记的「2 项缺口」**不成立**——实跑一度是 **4 项 v2 回归**（另有一个
「spec 断言写错」的假缺口已撤销）。**截至 commit `8c49c72`，其中 2 项已闭合，
剩 2 项：`RB-02`（修法需 RFC 修订）与 `RC-02`（需新增 effect 累加算子）。**

另有一条**与上述数字无关但影响切换闸门**的发现：**cap 目标在带分区应用上
仍不可用**，故「四套 target T1/T2 实际执行」对 cap 只覆盖了无分区场景（§3.4.1）。

**建议：先闭合 RB-02 / RC-02 并解决 cap 的宿主装配，再决定是否放行 S3d。**

---

## 1. 为什么原记录不可信（机制性原因，非笔误）

`shared/acceptance/RunnerEngine.php` 的 `specRunAll` 存在两处叠加缺陷：

| 缺陷 | 后果 |
|---|---|
| 首个失败场景即 `throw $e` | 后续场景**从未执行** |
| `SPEC_REPORT` 写在循环**之后** | 失败时**根本不生成报告文件** |

⇒ **「拿不到分母」是机制性的**。汇总方按场景总数记「8/10」，把从未执行的 4 个场景计入了分子。

**已修复**：runner 改为「跑完全部 → 聚合 → 写报告 → 统一 fail」，报告新增
`summary{total,executed,passed,failed,failed_ids}`。判定逻辑未变（仍红），只是分母变真。

**四态证伪**（容器内，真实 trait + stub）：

| 场景 | 闸门 | 实际执行 | 结果 |
|---|---|---|---|
| 中间失败 | 红 ✓ | 5/5 | 4 passed, 1 failed |
| **全绿** | **绿 ✓** | 5/5 | 5 passed —排除「永远红」假修复 |
| 首场景失败 | 红 ✓ | 5/5 | 4 passed, 1 failed |
| 全部失败 | 红 ✓ | 5/5 | 0 passed, 5 failed |

---

## 2. 真实数字（更正后）

| spec | 通过 | 失败 | 失败场景 |
|---|---|---|---|
| M1 | **9/10** | 1 | RB-02 |
| OTC | **4/5** | 1 | RC-02 |

> **2026-10-10 21:0x 更新**（commit `8c49c72` 之后实跑）：
> **SR-01 / SR-02 已转绿**（`laravel.v2` list 补齐 C1/C2/C3，`sr-fix` 批 + lead 复核），
> **DF-02 已转绿**（spec 键名修正，见 §3.3）。
> ⇒ **有效回归 4 项 → 2 项**：仅剩 `RB-02`（需 RFC 修订）与 `RC-02`（需新增 effect 算子）。
>
> ⚠️ 另有**不影响上述数字但影响切换闸门**的发现：cap 在带分区应用上仍不可用（§3.4.1）。

原「M18/10 + OTC 4/5、125 条断言实际执行」**已作废**。
另：「125 条」无处可溯——yaml 业务断言总数 m1=19、otc=7（合计 26）；
`artisan test` 报的是 PHPUnit assertion 计数（含框架内部断言），两者不是同一口径。

---

## 3. 双轨对照：4 项 v2 回归（原记 5 项，DF-02 已撤销）

| 场景 | v1 | v2 | 判定 | 实测失败断言 | 根因层次 |
|---|---|---|---|---|---|
| **RB-02** | pass | **fail** | 🔴 v2 回归 | 期望 403 实得 **422** | **产物契约自相矛盾 + ownership 语义分层错误，修法需 RFC 修订** |
| **SR-01** | pass | **fail** | 🔴 v2 回归 | `k1` 不应含 $p2 实含 | 查询未生效（返回全量） |
| **SR-02** | pass | **fail** | 🔴 v2 回归 | `f1` 不应含 $p2 实含 | filter/sort 未实现 |
| **RC-02** | pass | **fail** | 🔴 v2 回归 | `received_cents` 期望 3000 实得 NULL | 无累加算子（S5/S5b pending） |
| **DF-02** | pass | fail | ⚠️ **已撤销，非回归**（见 §3.3） | `derive.partner_id` = NULL | **spec 断言用了 v1 的泄漏拼写** |
| RB-03 | **fail** | pass | ✅ v2 修好 v1 | v1 `list_all` 不含 $ob | v1 manager 数据范围缺陷 |
| 其余 9 项 | pass | pass | 两轨同态 | — | — |

⇒ **有效回归 4 项**（RB-02 / SR-01 / SR-02 / RC-02），非 5 项。

### 3.1 SR-01/SR-02 的根因应升级表述

原报告称「模板只实现 search」，据此归为「未迁移的新增能力」。实查**更严重**：

- `internal/compile/testdata/v2ir/led-erp/data.projection.yaml:27-33` 的 `query_keys`
  **已声明 `filter` / `sort` / `sort_dir`**（L4 契约层）
- 但 `templates/laravel.v2/overlays/methods/list.php.jet:1-13` 只渲染单字段 `search`
  + 硬编码 `orderByDesc('id')`，**零 filter、零 sort**

⇒ **契约声明了、模板没实现**。这不是「少做一个新功能」，而是**契约与产物不一致**——
已有守卫本应拦住它。

### 3.2 RB-02 是产物缺陷，且 spec 无解（`rb-diag` 诊断 + lead 复核）

**根因是产物契约自相矛盾**（lead 已逐条核实）：

- `examples/led-erp-full/business.ir.yaml:128` — `tenant` 是 `required: true`
  ⇒ Form Request 与 seed 必须带它
- 同文件 `:191` — `form_fields: [quote_no, partner]`
  ⇒ 闸门第 2 环 `parameters_valid` 禁止它
  （`action_controller.php.jet:228-246`：`foreach (array_keys($request->all()))`
  只要有键不在 `$action['input']` 里就返 422）
- `methods/update.php.jet:9-19` — update 方法体**第一件事**就是调闸门

⇒ **「必须带 tenant 才能过校验」与「带了 tenant 就被闸门拒」同时成立
⇒ 该请求在任何主体下都不可能成功。改 spec 会让 Form Request 反向失败——spec 无解。**
**这是产物缺陷，禁止改 spec 掩盖。**

**第二层（更严重）**：即使第 2 环不存在，也只会从 422 变成另一个 422——
ownership 的**身份半边在 ring 5（422）**，ring 1 只做**存在性**检查
（`action_controller.php.jet:196-201` 注释明说）。
本该给 403 的 `authorizeRecord`（`controller.php.jet:97-107`）排在
`update.php.jet:20-22`，**在闸门之后，永远到不了**。

⚠️ **修法需RFC 修订**：`docs/rfcs/RFC-0020-action-contract.md` 明文把 ownership_deny
定义在**第 5 环**。让越权访问回到 403，必须把身份半边上移 ring 1——
**这是契约语义变更，不是模板 bug**，且会触及 `actions.x6` 里「双违规返 403」的钉住用例。

**为什么只有 RB-02挂**：实测 create 调闸门 0 次、update 1 次、delete 1 次。
create 走 `authorizeObject('create')` 纯角色判定、不经六环 ⇒ seed 阶段从不触发第 2 环。
RB-02 是 M1 里**唯一**的 `call: update` 场景。

⚠️ 我先前称它是「T12a §4.1 发现 1 的同类残留」——**该判断错误**。
`0733aa4` 修的是 Form Request（缺 tenant），本次是闸门第 2 环（带了 tenant），
**不同层的第二个遮蔽点**。

报告：`reports/RB-02-diagnosis.md`（含 11 条已排除可能性、3 条已否决修法）。

### 3.3 DF-02 撤销：不是回归，是 spec 断言写错（2026-10-10 复核）

`df-diag` 诊断 + lead 独立复核，证据链闭合：

- **写入侧完整**：`business.ir.yaml:355` `preserve: [partner, lines, tenant]`
  → `internal/pattern/documentflow.go:96` → `internal/lower/documentflow.go:57-68`
  → `fieldCopies` 产出 FieldCopy → `derive.php.jet:29-32` 渲染 `$header['partner_id']`
  ⇒ **DB 里 partner_id = 5**
- **失败在读取侧键名**：`templates/laravel.v2/overlays/resource.php.jet:27-33`
  刻意分离「线上键」与「存储列」（注释原文：target 负责存储访问方式，wire 负责携带什么），
  实跑输出 `'partner' => $this->partner_id`，**无 `partner_id` 键**
- **v1 为何过**：`baselines/.../DeliveryOrderController.php:67-76` 的 show 直接
  `'data' => $deliveryOrder` 吐裸 Eloquent 模型 ⇒ **把存储拼写泄漏成了线上拼写**

⇒ **v2 的行为才是正确的那个。** spec 断言用了 v1 的泄漏拼写。

**已否决的修法**：在 `CompilerDialect` 加 `specValueAt` 覆写做 `_id` 回退（`insteadof` 解 trait 冲突）。
否决理由——那等于让 v2 去匹配 v1 的泄漏形态，与本项目「不得改断言掩盖产物缺陷」同型（方向相反）。
**采纳**：修正 spec 键名，且**必须同步** `baselines/.../tests/Acceptance/led-erp-otc.yaml`，
否则 v1 对照轨会红、双轨对照失效。
⚠️ `shared/acceptance/led-erp-tenant.yaml:15,56` 的 `tenant_id` 属同一类问题，需同批处理。

报告：`reports/DF-02-diagnosis.md`（含 11 条已排除可能性清单）。

---

### 3.4 🔴 追加发现：cap 的等价性从未在「带分区实体」上验证过

`s3b` 批次（`sr-fix`）在跑 cap 侧对照时实测：`--backend laravel-cap` 跑 led-erp-full
→ **M1 0/10、OTC 0/5**（全部 seed 阶段 HTTP 500）。lead 已复核到行。

**根因**（既存缺陷，非本批引入）：

- 产物 `PartnerController.php:111` 用了 `ValidationException::withMessages(...)`
  （在**分区注入分支**内），但头部 `use` 段缺
  `use Illuminate\Validation\ValidationException;` ⇒ `Class ... not found` ⇒ 每个 create 都 500。
- 模板守卫本身存在（`controller.php.jet:17-18` 按 `HasValidationException` 条件 import），
  **是判据算漏了**：`internal/render/v2/context.go:530`
  ```go
  c.HasValidationException = c.HasRules || c.Lifecycle != nil || len(ep.Derives) > 0
  ```
  未计入 `Computed` 分支与 `Partition.InjectOnCreate` 分支——两者都渲染 `ValidationException`
  （前者 plain/cap 共有，**后者 cap 独有**）。

**🔴 为什么这是 gate 盲区，且影响切换决策**：

`conformance/targets.yaml` 的 `crm-cap` 条目用的是 **`crm` 样例**（无 tenant/partition）
⇒ 不渲染 partition 分支 ⇒ 编译正常 ⇒ `t2.behavior.crm-cap.*` 全绿。

⇒ **cap 从未在带分区的应用上被执行过，而它在那种应用上 100% 不可用。**
⇒ 切换规则要求「四套 target 必需 T1/T2 **实际执行**」——cap 那一套目前
**只覆盖无分区场景**。任何「cap 对 laravel 等价」的结论都不成立。

⇒ 建议：修 `context.go:530` 一行判据（成本低、影响面大），
并**在 `crm-cap` 之外补一个带分区的 cap 条目**，让盲区闭合。

**✅ 第一层已修（commit `8c49c72`）**：判据补 `(c.Partition != nil && c.Partition.InjectOnCreate)`。
变异验证收敛到只需这一项——初版多补的 `len(ep.Computed) > 0` 是冗余
（`context.go:522` 的 `HasRules = len(c.Computed) != 0 || ...` 已覆盖）。
修复后端到端实跑确认：**`Class not found` 的 500 消失**。

#### 3.4.1 🔴 第二层：cap 在分区应用上**仍然不可用**，且不是一行能修的

修复后 cap 仍 0/10，真实错误变为：

```
seed partner create failed with HTTP 422:
  {"tenant":["Tenant context is required to create this record."]}
```

链路（lead 已复核到行）：

- `laravel-cap.v2/overlays/methods/create.php.jet` 的分区注入分支要求
  `$this->subject->tenantId()` 非空，否则 422
- `laravel-cap.v2/overlays/laravel_current_subject.php.jet:39-48` 读
  `$user->getAttribute('tenant_id')`
- acceptance 的 users 表**只有 `role` 列**
  （`scripts/lib/v2-acceptance-migrations/` 仅 `add_role_to_users_table`）
  ⇒ 该属性不存在 ⇒ 恒 null ⇒ 每个 create 都 422

**更深一层**：spec **每个场景建各自的租户**（SO-01租户 / QA-01租户 / …），
而 `CompilerDialect::specAuthMaterialize` 按角色 `firstOrCreate`，
**每个角色只有一个 user**、只能携带一个 tenant_id
⇒ 主体携带的 tenant 无法匹配所有场景。

⇒ **这是 acceptance 宿主的装配缺口，不是模板/编译器缺陷**——
cap 的「租户来自认证主体而非请求体」是正确的安全设计，缺的是让它可被验证的宿主。

⚠️ **因此不建议现在加「带分区的 cap conformance 条目」**：宿主装配未做前它必红，
是本项目忌讳的「永久红闸门」。**顺序必须是：先补宿主装配 → 条目才可加。**

⇒ 对切换闸门的影响（须写明）：README 的「四套 target 必需 T1/T2 实际执行」
对 cap 而言**只覆盖了无分区场景**。这不是可以静默接受的盲区，
需 owner 决定是否为「主体携带租户」的宿主装配投入。

---

## 4. 豁免清单（若 owner 决定放行，须逐条列明）

放行意味着接受 **4 项能力在切换后缺失**，且其中 1 项无既定归属批次：

| # | 场景 | 缺失能力 | 归属 |
|---|---|---|---|
| 1 | SR-01 | 多字段关键词搜索 | S3b 收尾批 / S5（**已有可移植实现，成本低**） |
| 2 | SR-02 | 白名单过滤 + 排序 | 同上 |
| 3 | RC-02 | transition 跨记录声明式累加 | S5/S5b（需新增 effect 算子，**成本最高**） |
| 4 | **RB-02** | **越权修改拒绝（403）**；且该请求体**在任何主体下都不可能成功** | **未定· 修法需 RFC 修订** |

~~5 DF-02~~ **已撤销**（§3.3）：非能力缺失，是 spec 断言键名须修正。

⚠️ 第 4 项**无归属批次，且修法涉及 RFC-0020 §11 的契约语义变更**（ownership 身份半边
从 ring 5 上移到 ring 1）——放行后它会成为无主缺口，且是**授权正确性**问题：
越权写请求被报成「数据不合法」，客户端无法区分「你的数据错了」与「你无权限」。

---

## 5. 三方案对比

| | A. 先闭合再切 | B. 有条件放行 | C. 全部放行 |
|---|---|---|---|
| 动作 | 派 S3b 收尾批（SR-01/02）+ 修 RB-02 + S5/S5b（RC-02）+ 修 spec 键名（DF-02） | 先切，SR-01/02/RC-02 按既定批次补，**RB-02 必须先定归属** | 直接切，4 项全部登记为已知缺口 |
| 切换规则 | ✅ 满足 | ⚠️ 违反，须背书 | ⚠️ 违反，须背书 |
| 风险 | 延后切换 | 授权语义（403/422）在现网产物上不可靠 | 同 B，且 1 项无主 |
| 可逆性 | — | v1 保留 → 双轨并存 | v1 删除后不可逆 |
| 建议 | **✅ 推荐** | ⚠️ 仅当 RB-02 已定归属 | ❌ 不建议 |

**关键判断**：RB-02 是**授权语义**问题（越权写请求返回 422 而非 403）。这类缺陷在真实业务里
不会被当作「小缺口」——它意味着客户端无法区分「数据不合法」与「你无权限」。
建议**至少 RB-02 先查清再决定**，它与 S3b/S5b 的既定缺口不同源。

---

## 6. 若选 A，建议的批次切分

| 批次 | 内容 | 依据 | 状态 |
|---|---|---|---|
| S3b-收尾 | SR-01、SR-02（filter/sort 模板移植） | **cap 模板已有完整实现**（C1/C2/C3），上下文文字段已通用 ⇒ 纯移植 | ✅ **完成**（M1 7/10→9/10，SR-01/02 转绿） |
| **cap import 缺陷** | `internal/render/v2/context.go:530` 判据补 `Computed` 与 `Partition.InjectOnCreate` 分支 | §3.4：cap 在带分区实体上 100% 不可用（M1 0/10） | 🔴 **建议立即做**（一行判据） |
| **补 cap 分区条目** | `conformance/targets.yaml` 在 `crm-cap` 之外加一个带分区的 cap 条目 | §3.4：cap 的等价性从未在分区场景验证过 ⇒ gate 盲区 | 🔴 **建议立即做**（否则盲区不闭合） |
| 契约对齐 | RB-02 **第一步**：`context_actions.go:361-365` `attachInput()` 对 create/update 并入 required 字段，使闸门第 2 环接受 `tenant` | 不碰前端表单面，影响面最小 | ⏸ 待批准 |
| **RFC 修订** | RB-02 **第二步**：ownership 身份半边从 ring 5 上移到 ring 1，使越权回 403 | `RFC-0020-action-contract.md` 明文把 ownership_deny 定在第 5 环 ⇒ **语义变更须走 RFC**；会触及 `actions.x6`「双违规返403」用例 | 🔴 **必须先走 RFC** |
| spec 修正 | DF-02 键名 `partner_id`→`partner`（须同步 v1 副本） | §3.3：v2 行为正确，spec 用了 v1 泄漏拼写 | ⏸ 待 owner 批准 |
| S5/S5b | RC-02（声明式累计 effect） | `S5b-B6.md §8` 已判定 pending，三项必需件缺②③ | ⏸ 待 owner 定是否纳入 |

⚠️ RB-02 的两步中，**第一步可立即做，第二步不做则 RB-02 仍返回 422**
（只是从 `parameters_invalid` 变成 `guard_failed`）。若owner 只批准第一步，
需接受「RB-02 仍红，但原因从『契约矛盾』变成『语义分层待RFC』」。

⚠️ 诊断批**不应与 S3d 切换混批**——同 `S3d-prebatch.md §6.2` 第 2 点「ownership merge 丢字段」的处置原则一致：
需要动共享 CapIR 产物的修复须独立批准。

---

## 7. 本次证据的可信度声明

- 实跑容器 `scc-acceptance-php:8.4`，全程 `--pull=never`，**未 pull/build 镜像**
- 逐场景 `detail` 落盘在 `reports/evidence/*.json`，**可复查**
- runner 改动经**四态证伪**，含「全绿仍绿」以排除「永远红」
- v1 baseline 与 v2 **用同一份 spec、同一份 runner 逻辑**（副本已同步），对照有效
- ⚠️ v1 baseline 对照轨因 PHPUnit 属 dev 依赖，composer 装了 dev（与项目 `--no-dev` 纪律的例外，已在此声明）