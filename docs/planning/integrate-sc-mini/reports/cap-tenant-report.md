# cap-tenant 报告 —— acceptance 宿主「主体携带租户」装配

**分支**：`integrate/sc-mini`
**基线 HEAD**：`066841e`（派发时注明的 `73a7453` 之后只有 docs 提交）
**验证命令**：
```bash
SCC_ACCEPTANCE_TMP=/tmp sh scripts/acceptance.sh --pipeline v2 --backend laravel-cap --backend-only --keep led-erp-full
```

---

## 0. 结论先行

| 项 | 改前 | 改后 |
|---|---|---|
| M1（led-erp-m1） | **0/10**（10 场景全在 seed 阶段 422） | **10/10** |
| OTC（led-erp-otc） | **0/5** | **4/5**（仅 RC-02 失败，与租户无关） |
| tenant 422 | 每个 create 都命中 | **消失**（日志 0 次，场景推进到真实断言） |

判据「tenant 422 消失、场景能推进」**达成**。M1 之所以能满绿，是因为本工作树里另有批次对
ownership 环的改动已生效（spec 里 RB-02 在本轮通过）——这不属于本任务范围，仅如实记录。

---

## 1. 改了什么

**唯一改动文件**：`shared/acceptance/CompilerDialect.php`

| 位置 | 改动 |
|---|---|
| `shared/acceptance/CompilerDialect.php:5-8` | 新增 `App\Models\Tenant`、`Illuminate\Support\Facades\Schema` 两个 import |
| `shared/acceptance/CompilerDialect.php:34-40` | 新增 trait 属性 `$specHostTenant`（分区宿主上的共享租户 id，非分区宿主为 null） |
| `shared/acceptance/CompilerDialect.php:42-61` | `specDialectSetup()`：宿主装配——分区宿主上 `firstOrCreate` 一个真实 `tenants` 行并存 id；非分区宿主直接返回 |
| `shared/acceptance/CompilerDialect.php:63-96` | `specAuthMaterialize()`：给每个主体 user 写入共享 `tenant_id`；默认（`null`）夹具主体在分区宿主上也实体化为带租户的认证主体 |

### 为什么这样设计（对齐 lead 的三条约束）

1. **所有主体共享同一个非空 tenant**：`specHostTenant` 是单例值，`specAuthMaterialize`
   对 `sales` / `manager` / `sales_b` / 默认夹具主体写入同一个 id。
   依据：cap 的读也走 `Policy::applyReadScope` → `where(tenant_id, subject.tantId)`
   （产物 `app/Policies/SalesOrderPolicy.php:110-121`）——跨角色断言（RB-03 manager 见全部）
   只有在两者同租户时才成立。
2. **tenant 在 `tenants` 表真实存在**：`specDialectSetup` 里 `Tenant::firstOrCreate`。
   依据：cap 的 create 会写 `tenant_id = 主体租户`，实体表对该列有外键
   （产物 `database/migrations/..._02_create_partners_table.php` 的
   `$table->foreignId('tenant_id')->constrained('tenants')`）。
3. **方言纪律**：新增逻辑放在 setup 钩子（夹具装配），不做业务语义判断；
   靠宿主能力探测（`Schema::hasColumn('users','tenant_id')`）决定是否装配，而不是猜业务。

### 关键发现：**不需要新增迁移**（与派发说明相反，附证据）

派发说明假定 acceptance 的 `users` 表**只有 `role` 列**，需要补 `tenant_id` 迁移。
实查（当前工作树，非 /tmp 旧产物）**该列已存在**：

- `templates/laravel-cap.v2/skeleton/database/migrations/0001_01_01_000000_create_users_table.php:21`
  ```php
  $table->unsignedBigInteger('tenant_id')->nullable()->index();
  ```
- 同骨架 `templates/laravel-cap.v2/skeleton/app/Models/User.php:25-26` 的 `$fillable` 已含 `tenant_id`。
- 实测产物 `/tmp/scc-acceptance.VPEeWT/out/led-erp-full/backend/database/migrations/0001_01_01_000000_create_users_table.php:20-21`
  确含 `role` + `tenant_id` 两列。

真正的缺口不是列，而是**没有任何代码给 user 写 `tenant_id` 的值**（列可空、留空 →
`LaravelCurrentSubject::tenantId()` 恒 null）。因此本任务只改夹具装配，**未动**
`scripts/lib/v2-acceptance-migrations/**`。

**刻意不新增迁移的理由**：`scripts/lib/v2-acceptance-migrations/*` 是
**cap 与 v2 laravel 共用**的注入集（`scripts/lib/v2-acceptance-prepare.sh:106-109` 全量拷贝）。
v2 laravel 目标的 users 表**没有**租户轴（实测 `/tmp/scc-acceptance.WtID4h/.../create_users_table.php`
只加 `role`）；若新增 `add_tenant_id_to_users_table`，会把租户轴**泄漏进 v2 laravel**，
使我的 `hasColumn` 探测在那里也为真、从而激活租户装配。用「cap 骨架自带该列 / 非 cap 无此列」
作为宿主信号，能精确区分两者，v2 laravel 行为逐位不变（见 §4）。

---

## 2. cap 上 M1/OTC 的新数字

官方完整运行（compile → inject → prepare → artisan test）：

```
PASS  Tests\Feature\AcceptanceM1Test  ✓ m1 spec
FAIL  Tests\Feature\AcceptanceOtcTest ⨯ otc spec track b   4/5 passed, 1 failed
      failed: RC-02
```

带 `SPEC_REPORT` 的逐场景证据（跑在官方产物 `/tmp/scc-acceptance.C5AtAh` 上）：

- M1：`{'total': 10, 'executed': 10, 'passed': 10, 'failed': 0}`
  场景：`SO-01 QA-01 RB-01 RB-02 RB-03 SR-01 SR-02 VL-01 VL-02 CM-01` 全 pass。
- OTC：`4/5`，唯一失败 `RC-02`（`order.received_cents expected 3000 got NULL`）——
  收款累加是另一批次的问题，与租户无关。

---

## 3. tenant 422 是否消失（判据）

**消失。** 证据：

- 改前（官方基线产物 `/tmp/scc-acceptance.VPEeWT`，带 `SPEC_REPORT`）：
  OTC 每个场景的 detail 都是
  `seed partner create failed with HTTP 422: {"message":"Tenant context is required to create this record.",...}`
  （DF-01/RC-01/RC-02/UQ-01/DF-02 全部卡在 seed），M1 同理 0/10。
- 改后（官方产物 `/tmp/scc-acceptance.C5AtAh`）：M1 全通过、OTC 推进到 RC-02 的真实业务断言，
  日志与报告中 `Tenant context is required` 出现 **0 次**。

---

## 4. 我**未做**的（只登记，不做）

1. **conformance runtime prepare**：`conformance/**` 全库无 `tenant_id` 引用
   （`grep -rlnE "tenant_id|HOST-TENANT" conformance/` 无命中）。当前无同类装配需求；
   若将来 conformance 也跑 cap 产物并命令式创建带租户实体，需要同样装配 —— **登记，不实施**。
2. **不碰产品模板**：`templates/laravel-cap.v2/**` 一律未动；分区注入（租户来自认证主体而非请求体）
   是正确安全设计，缺陷在宿主。
3. **不碰 spec / conformance / 他人文件**：`shared/acceptance/led-erp-*.yaml`、
   `RealseeDialect.php`、`RunnerEngine.php`、`conformance/**`、
   `internal/render/v2/actiongate.go`、`templates/laravel*.v2/overlays/action_controller.php.jet` 均未改。
4. **未手工跑 `go test`**（按派发纪律）。

### 非 cap 目标（v2 laravel）不回归的依据

`specDialectSetup` 在 `! Schema::hasColumn('users','tenant_id')` 时立即返回；
`specAuthMaterialize(null)` 在 `specHostTenant === null` 时立即返回 `null`（与原实现一致）；
对非 null 的 role 分支，结构化后与原实现逐字段等价（email、name、role、password 相同，
仅多一个 `specHostTenant !== null` 才写入的 `tenant_id` 分支）。
故 v2 laravel（users 无租户轴）行为**逐位不变**。基于预算未重复实跑 v2 laravel（约 10 分钟）。

---

## 5. 未完成项与已排除的可能性

- **未完成**：cap 上 RC-02 仍红（`received_cents` 未累加），属收款批次，非本任务。
- **已排除**：
  - 「users 缺 `tenant_id` 列」——列已由 cap 骨架提供（§1 证据）。
  - 「新增迁移即可修复」——迁移能让列存在，但**无法**给已存在的 user 写值，
    也修不了匿名 seed（见下条）。
  - 「只需给 role user 写租户」——不够。m1/otc 里 `tenant` / `partner` / `product` /
    `order-line` / `quotation-line` 等 seed **不带 `as:`**，经 `specActorFor(null)` 落到
    **匿名**主体，`subject` 为 null ⇒ `tenantId()` 仍 null ⇒ 仍 422，且匿名 list
    （SR-01/SR-02 查 partner）会被 `scopePartition` 的 `whereRaw('1 = 0')` 过滤成空。
    因此默认夹具主体必须实体化为「认证 + 带租户」的主体（本实现选中 role `manager`，
    与 RunnerEngine 注释所述 Realsee 轨「默认夹具主体 = manager」的既有决定一致）；
    这样匿名 seed 与匿名 list 都带同一租户，夹具可见。
- **可接受的不一致（已核实）**：spec 每个场景自建租户（SO-01 租户、QA-01 租户…），
  而 cap 忽略请求体租户、只用主体租户，故二者不一致；m1/otc 全文无租户值断言，无影响
  （实测 M1 10/10 佐证）。
