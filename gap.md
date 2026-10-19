# gap.md — 已知缺口登记

本文件登记**已确认存在、但当前不修**的缺口。每条写明：事实、影响、何时必须关闭、不修的后果。

与 `docs/planning/integrate-sc-mini/reports/S3-0-estimate.md` 的区别：那是盘点报告（一次性快照），
本文件是**活登记**——缺口关闭后在此划掉并记录关闭方式。

新增条目的纪律：必须有**代码或产物证据**，不接受「可能」「应该」。

> **版本锚点（2026-10-18 复核）**：本文 2026-10-18 这批行号**一律按 HEAD `fa84f8b`** 核对，本轮只改
> 本文档、未提交任何代码。⚠️ 工作区另有**未提交的在途改动**（`internal/compile/compile.go`、
> `internal/prespec/`、`internal/presentation/`、`internal/render/v2/context_frontend.go`、`schemas/`、
> `templates/vue{,-cap}/target.yaml`），这些文件的工作区行号会整体偏移 —— 例如 GAP-010 引的
> `compile.go:436` 在 HEAD 与工作区分别对应 `backendRenderer != nil` 与 `:477`。
> ⇒ 复核时请先 `git show HEAD:<file>`，不要直接拿工作区行号对本文。

---

## GAP-001：生成应用的 acceptance 测试无自动执行入口

- **状态**：**部分关闭**（2026-10-04）。执行入口已建立并实测通过 `crm`；
  `quote-to-cash` 的 `GeneratedMasterDetailTest` 因**模板缺 Model 工厂**而失败（见下「残余缺口」）。
  关闭方式与实测数据见 [`reports/GAP-001-acceptance-runner.md`](docs/planning/integrate-sc-mini/reports/GAP-001-acceptance-runner.md)。
  ⚠️ 残余 R1–R5 的**逐条现状**见下方「残余缺口现状（2026-10-18 代码复核）」表：R1 仍开放、
  R3 已关闭（独立 alter 迁移随 v1 删除）、R4/R5 未复跑故状态不变。
- **登记日期**：2026-10-03
- **来源**：S3-0 盘点 D7，经 lead 独立复核确认
- **裁决**：见 `reports/S3-0-decisions.md` §3.5（裁决为「后续实现」）

### 事实

| 项 | 实测 |
|---|---|
| `.github/` 目录 | **不存在** |
| `examples.sh` | 单行无换行：`go run ./cmd/scc compile examples/crm -o output` |
| 注入式 acceptance 引用 | `grep -rn acceptance` 在 CI 配置中**零命中** |
| acceptance 测试文件 | 存在，如 `examples/crm/acceptance/GeneratedCRMTest.php`、`examples/quote-to-cash/acceptance/GeneratedLevel2Test.php` |
| 文档声称 | `conformance/level-2/COVERAGE.md:32-35` 称「CI executes it against MySQL 8 and also runs Composer audit, Vue audit, typecheck, and production build」 |

**即：测试文件在，声称的 CI 不存在。**

### 影响

`docs/planning/integrate-sc-mini/README.md` §3 的切换规则要求：S3d 之前，
T12a 的四套 target 必需 T1/T2 **全部实际执行且 skipped 为零**。

**无执行入口 ⇒ skipped 必然为「全部跳过」或「无法判定」⇒ S3d 闸门不可判定。**
这不是「闸门会失败」，是「闸门无法执行」——更糟，因为失败可见，不可判定不可见。

`AGENTS.md` §6 同样把注入式验收列为硬性要求（「改动生成模板后必须保证这些验收测试仍通过」），
当前无自动执行，该要求只能靠人工记忆维持。

### 何时必须关闭

**S3d 之前。** 不可顺延到 S3d 之后——S3d 删除 v1 管线后若才发现无法验证，
已删代码无法回退（`reports/S0-worktree.md` §7 已论证代码可通过 Git 快照恢复，
但产物等价性无法在删除后重建）。

具体节点：**T12a 落地时**建立，T12a 自身的验收依赖它。

### 建议实现（不强制）

先落本地脚本，CI 化另议：

```bash
# 后端
scc compile examples/<sample> -o output
cd output/backend
composer install --no-interaction --prefer-dist
php artisan key:generate
php artisan migrate --force
cp <repo>/examples/<sample>/acceptance/Generated*.php tests/Feature/
php artisan test

# 前端
cd output/frontend
npm ci && npm run typecheck && npm run build
```

环境要求：PHP 8.4+（`AGENTS.md` §7 警告 `php56-mysql` 内置 PHP 5.6 **无法运行 Laravel 12**）、
MySQL 8、Node 22。

注意输出目录**必须在输入目录之外**，否则 `compile.Run` 的 `validateOutputDir`
会先以 `unsafe output directory` 失败。

> ⚠️ **上表两处环境要求经实测已修正**（2026-10-04，落地时发现）：
>
> 1. **不需要 MySQL 8**。骨架 `templates/laravel/skeleton/phpunit.xml:26-27` 已固定
>    `DB_CONNECTION=sqlite` + `DB_DATABASE=:memory:`，注入测试用 `RefreshDatabase`，
>    整条 `artisan test` 走内存 SQLite。`migrate --force` 用一个 SQLite 文件库即可
>    （`AGENTS.md` §7 记的「无 Docker 时用 SQLite」路径）。
> 2. **「PHP 8.4+」不够**。`composer.lock` 锁定的 `carthage-software/cel-php` 需要
>    `ext-bcmath`、`php-standard-library/*` 需要 `ext-intl`，而**没有任何官方 PHP 镜像
>    恰好齐备**（`php:8.4-cli` 无 composer/bcmath/intl/zip；`composer:2` 是 PHP 8.5；
>    `laravelsail/php84-composer` 缺 intl）。故新增 `scripts/Dockerfile.acceptance`。
>
> 另：注入应在 `composer install` **之前**（或直接在容器内做），理由见报告 §6.3。

### 已实现：执行入口

上表的建议实现已落地为 `scripts/acceptance.sh`（+ `scripts/lib/acceptance-env.sh`，
镜像定义 `scripts/Dockerfile.acceptance`）。
实测与用法见 [`reports/GAP-001-acceptance-runner.md`](docs/planning/integrate-sc-mini/reports/GAP-001-acceptance-runner.md)。

```bash
scripts/acceptance.sh --check-env    # 只做工具预检,打印报告(缺环境时退出码 2)
scripts/acceptance.sh                # 跑全部带 acceptance 的样例
scripts/acceptance.sh crm            # 只跑 crm
scripts/acceptance.sh --backend-only quote-to-cash
```

退出码：`0` 全通过 · `1` 有失败 · `2` 有 skipped（环境缺失，**未实际执行**）。

三条纪律（勿在后续修改中退化）：

1. **跳过 ≠ 通过。** 环境缺失一律 `skipped` + 退出码 2，绝不静默通过。
   这是硬要求：`README.md` §3 的 S3d 闸门要求 skipped 为零，
   一个「永远 skipped 因为没装 php」的脚本满足不了闸门，只会藏问题。
2. **输出目录与输入目录分离。** 编译产物落在 `mktemp -d` 下，
   否则 `validateOutputDir` 先以 `unsafe output directory` 失败。
3. **注入目标是产物内的 `tests/Feature/`**，绝不 `cp` 回 `examples/`——
   后者是 checked-in 的验收源，被污染就分不清「源」与「产物」。

### 残余缺口（入口建成后被暴露的产物缺陷，非入口问题）

入口一能跑，立刻暴露 5 个此前不可见的缺陷。**它们不属于 GAP-001**，
GAP-001 只负责「让它们可见」，修复各自另立：

下表五项**全部经本人逐条实跑核对**（`--backend-only <sample>`，报错信息逐字比对），
非转述他人结论：

| # | 缺陷 | 证据 | 性质 |
|---|---|---|---|
| R1 | 生成 Model **无工厂**（`templates/laravel/overlays/model.php.jet:9-13` 无 `HasFactory`，`database/factories/` 只有 `UserFactory`），而 `examples/quote-to-cash/acceptance/GeneratedMasterDetailTest.php:30,42,55` 调 `Quote::factory()` 等 | 实测 `Call to undefined method App\Models\Customer::factory()` | 模板能力缺失 |
| R2 | `led-erp-full` 的 acceptance `use Tests\Acceptance\AcceptanceRunner`，该 trait 与引擎/方言 checked-in 在 `shared/acceptance/` 但**从未被拷进产物** | 实测 `Trait "Tests\Acceptance\AcceptanceRunner" not found` | 注入缺失（脚本已代为注入，此处记录原始断裂） |
| R3 | `led-erp` 迁移顺序致 `migrate` 失败：`alter table "partners" add column "deleted_at"` 在建表前执行 | 实测 `SQLSTATE[HY000]: no such table: partners` | 迁移排序缺陷（可能与 GAP-002 同源） |
| R4 | `led-erp-full` 场景跑不下去：骨架未含 Sanctum（`Call to undefined method App\Models\User::createToken()`），且 `partners.tenant_id` 非空约束无 seeding 满足 | 实测 `2 failed, 2 passed (12 assertions)`，失败清单含 `NOT NULL constraint failed: partners.tenant_id` 与 `createToken()` | 认证能力 + 多租户 seeding |
| R5 | `procurement` 数值/金额断言类型不符 | 实测 `5 failed, 7 passed (52 assertions)`，含 `Failed asserting that 500 is identical to 500.0` | 类型投影 |

R2 已由脚本按需注入 `shared/acceptance/` 兜住（样例用到 `Tests\Acceptance\` 才注入），
注入后 `led-erp-full` 从「3 个用例全致命错误」变为 2 passed / 2 failed——
即引擎跑起来了，剩下的是 R4 这类真实能力缺口。
**R1、R3、R4、R5 属模板/生成逻辑缺陷，本任务不改 `templates/` 与 `examples/`，故留作残余。**

#### 残余缺口现状（2026-10-18 代码复核，逐条重核、不抄旧表）

| # | 现状 | 当前代码证据 |
|---|---|---|
| **R1** | 🔴 **仍开放** | `templates/laravel/overlays/model.php.jet` 与 `templates/laravel-cap/overlays/model.php.jet` 全文**无 `HasFactory`**（`git grep HasFactory templates/` 只命中骨架 `*/skeleton/app/Models/User.php` 与 `*/target.yaml` 的 User 改写步骤）；`examples/quote-to-cash/acceptance/GeneratedMasterDetailTest.php:30,31,43,44,55,56` 仍调 `Quote::factory()` / `QuoteLine::factory()` / `SalesOrder::factory()` / `OrderLine::factory()` / `Customer::factory()` / `Contact::factory()`。模板无工厂 + 验收调工厂 ⇒ 该样例后端链路仍不可能全绿 |
| **R2** | 维持（非缺陷） | 注入仍由 `scripts/acceptance.sh` 从 `shared/acceptance/` 按需完成，未改成引擎能力 |
| **R3** | ✅ **关闭** | 原因是「**独立 alter 迁移在建表前**」。该独立迁移文件 `templates/laravel/overlays/soft_delete_migration.php.jet`（`5a74c46` 引入）**已随 v1 管线删除**（`5a6c19b`）：`ls templates/laravel/overlays/` 无此文件。软删除列改为建表闭包内产出（`templates/{laravel,laravel-cap}/overlays/migration.php.jet:14-16`），且 `templates/` 内 `Schema::table(` **只剩 users.role 一处**（`laravel/target.yaml:508`、`laravel-cap/target.yaml:448`）⇒ 无「先 alter 后建表」的形态 |
| **R4** | ⚠️ **未复跑，状态不变（仍记为开放/未复验）** | 未在本轮执行 `--backend-only led-erp-full`；按纪律「未复跑不得写关闭」，保留原实测结论 |
| **R5** | ⚠️ **未复跑，状态不变（仍记为开放/未复验）** | 同上，`procurement` 未复跑 |

⛔ **不要把 R4/R5 写成「已修复」**：本轮只做了静态复核，没有跑 `scripts/acceptance.sh`，
没有任何新实测数据支撑其状态变化。R3 之所以能标关闭，是因为**缺陷的成因（独立 alter 迁移文件）
在代码里已不存在**，这是可静态判定的事实；R4/R5 的成因（缺 Sanctum、tenant_id 无 seeding、
数值类型投影）本轮**未逐项重核**，故不作判定。

按优先级：**R1 最高**——它让 `quote-to-cash` 这条 L2 全套样例永远无法变绿，
直接卡住 S3d 的闸门；其次 R3（建议与 GAP-002 软删除一并查）—— ⚠️ **R3 已在下方关闭**，
其成因（独立 alter 迁移）随 v1 管线删除而消失，此处优先级排序只对 R1 仍有效。

### 不修的后果

- S3d 的「skipped 为零」闸门形同虚设，切割 v1 管线时无回归防线；
- 生成的 Laravel/Vue 代码质量无自动化保障，模板改动可能静默破坏运行；
- `AGENTS.md` §6 的验收要求退化为口头约定。

### 相关

- `docs/planning/integrate-sc-mini/reports/GAP-001-acceptance-runner.md` — 交付报告（实测数据）
- `scripts/acceptance.sh` / `scripts/Dockerfile.acceptance` — 执行入口
- `reports/S3-0-decisions.md` §3.5 — 裁决记录
- `reports/S3-0-estimate.md` D7 / R5 — 原始盘点
- 任务 `T12a` — 承接方

---

## GAP-002：软删除「列就位、trait 缺失」

- **状态**：✅ **已关闭**（2026-10-18，代码复核）。三段链路齐全，均为当前树：
  ① `internal/lower/fields.go:52-55` —— `ec.DeleteSemantics == "soft_delete"` 时置 `out.SoftDelete = true` + `out.DeletedAtColumn = "deleted_at"`（载体字段定义在 `internal/tir/tir.go:133-138`）；
  ② `templates/laravel/overlays/model.php.jet:8-16` 与 `templates/laravel-cap/overlays/model.php.jet:8-16` —— 均在 `{{- if .Entity.SoftDelete }}` 内输出 `use Illuminate\Database\Eloquent\SoftDeletes;` 与类体 `use SoftDeletes;`；
  ③ `templates/{laravel,laravel-cap}/overlays/migration.php.jet:14-16` —— `Schema::create` 闭包内输出 `$table->softDeletes()`。
- **登记日期**：2026-10-03
- **来源**：R2 修复时顺带发现

> ⚠️ 下方「事实」「为何现在不修」两节是**关闭前的记录**，保留供追溯。其中
> 「`model.php.jet` 不输出 `use SoftDeletes`」已不成立；原生承载 `$table->softDeletes()` 的
> **独立迁移文件** `templates/laravel/overlays/soft_delete_migration.php.jet`（`5a74c46` 引入）
> 已随 v1 管线删除（`5a6c19b`），软删除列改为在建表模板内产出 —— 这正是 GAP-001 残余 R3 关闭的原因。

### 事实

R2 补齐了 `templates/laravel/overlays/soft_delete_migration.php.jet`（提交 `5a74c46`），
生成的迁移**含 `$table->softDeletes()`**。但 `templates/laravel/overlays/model.php.jet`
**不输出 `use SoftDeletes`**。

即：**数据库层有 `deleted_at` 列，Eloquent 层仍执行硬删。**

`patterns/registry/crud-behaviors.yaml` 声明的 `delete_semantics: soft_delete`
在 `examples/led-erp/business.ir.yaml:47` 有实际使用。

### 影响

声明 `soft_delete` 的实体在 Laravel 运行时会**永久删除**记录，而非软删除。
用户以为数据可恢复，实际不可逆。

### 为何现在不修

补全需改 `modelVM`（`crud_backend_vm.go`）让模型输出 trait，
属**语义变更**——它改变生成代码的运行时行为，不是补一个缺失文件。
S3-0 报告已把「是否真有软删除能力」列为待审（D5 关联项），裁决前不宜自行决定。

**更深一层**：本仓的 `soft_delete` 究竟是「完整能力」还是「半成品」尚未查清。
R2 修复时确认的是「模板遗漏」（`laravel-cap` 有、`laravel` 无，且同批引入 `775b4db`），
属遗漏；但 trait 缺失**可能是有意的**——若 Model 层另有机制，本次修复反而超出了 R2 范围。

### 何时必须关闭

S3a 裁决「v1 是否承诺软删除」时。若承诺 → S3a 必须补全并加 acceptance 覆盖；
若不承诺 → 应把 `soft_delete` 从 BIR 显式降级为「未支持」并发诊断，不静默硬删。

### 不修的后果

声明软删除的实体丢数据且用户无感知。这比编译失败更危险——编译失败会被发现。

### 相关

- `reports/S2b-r2-soft-delete-fix.md` §「发现」F1 — 原始发现
- `patterns/registry/crud-behaviors.yaml` — 能力声明
- `docs/patterns/lifecycle.md` — 软删除的 spec 承诺（待核）

---

## GAP-003：determinism 闸门未覆盖 document-flow 线复制

- **状态**：✅ **已关闭（闸门缺口部分）**（2026-10-18，代码复核）。
  证据：`internal/compile/compile_test.go:211` `TestDocumentFlowCompileIsDeterministic` —— 编译
  `examples/led-erp-full`（该样例 `business.ir.yaml:352` 声明 `document-flow`，是唯一含线复制推导的
  已交付样例），先断言渲染出的 `$row['x'] = $line->y;` 列**顺序逐项等于**
  `[product_id, shipped_qty, seq, tenant_id]`，再断言两次编译整树逐字节相同。
  ⇒ 「F3 这类缺陷从未被任何闸门捕获」这一条**不再成立**：该类缺陷现在有 e2e 闸门。
- **残余（仍开放，但不是「闸门盲」）**：**conformance 输入侧仍无 document-flow 线复制样例**。
  `conformance/` 下 `document-flow` 只出现在 (a) `level-1/negative/invalid-kernel/expected/diagnostics.json:6`
  的允许 pattern 名单字符串，(b) `level-3/quote-to-cash/manifest.yaml:65,78` 的断言 id；
  而 `conformance/level-3/quote-to-cash/` **只有 `manifest.yaml`、没有 `input/` 目录**，
  且 `level-3` 在 `internal/conformance/*.go` 与 `scripts/` 中**零引用**。
  ⇒ 闸门覆盖靠的是 Go 测试而非 conformance 样例；这一点按残余保留，待 T12a 决定是否新增最小样例。
- **登记日期**：2026-10-03
- **来源**：F3 修复时查实（提交 `65a360e`）

> ⚠️ 下方「事实」表的第三列是 2026-10-03 的快照，其中「三个 determinism 检查无一编译含
> document-flow 的输入」已被上述测试推翻；`LineFieldColumns` 类型本身也已随 GAP-005 的合并消失
> （`compile_test.go:211` 附近注释仍用该旧名，属注释滞后，不是代码残留）。

### 事实

F3（Go map 迭代顺序直达产物）已修复，根因在
`internal/pass/documentflow_lower.go:94` 的 `for src, dst := range fieldMap`。
修复后 pass 层加了排序。

但**闸门覆盖有盲区**：

| 闸门 | 编译的样例 | 含 document-flow？ |
|---|---|---|
| `runDeterminism`（`runner.go:543`，调用点 :149/:217/:276） | `conformance/level-{1,2}/quote-to-cash/input` | ❌ `grep -c document-flow` = 0 |
| `TestCompileIsDeterministic`（`internal/compile`） | `examples/crm` | ❌ 无 |
| 扩展 conformance（`presentation.x6`） | `conformance/extensions/presentation.x6/input` | ❌ 无 |

**三个 determinism 检查无一编译含 document-flow 线复制的输入** ⇒
F3 这类缺陷从未被现有闸门捕获。闸门是**绿的，但盲了**。

### 影响

同类缺陷将来仍会静默通过 `scc conformance`。F3 已修，但闸门未补——修的是这一次，
不是这一类。

### 为何现在不补

改 `quote-to-cash` 样例会一次性冲击 6+ 条断言与全部 golden：

- `runDeterminism` 3 处调用点
- `level2.normalize` / `level2.expand` / `level2.backend_projection` /
  `level2.frontend_projection` / `level2.diagnostics` 的 golden 比对
- 产物逐字节比对（README §4.6 要求逐行 diff 归因，加 pattern 会产生大量无法归因的差异）

按 README §4.6「golden 不直接全量刷新」，这需要一次独立的批次。

**F3 修复时已加针对性测试兜底**：`internal/compile/compile_test.go`（e2e 整树比对）
与 `internal/pass/documentflow_lower_test.go`（pass 层顺序断言）。
该路径**不再裸奔**——只是闸门本身仍有盲区。

### 何时必须关闭

T12a（验证分层机制）。届时应评估：

- 方案 1：新增一个**最小 conformance 样例**，只含 document-flow 线复制
  （**推荐**）。不动既有样例，无 golden 冲击。
- 方案 2：给 `runDeterminism` 增加第二个输入目录，指向新样例。改动小。

### 不修的后果

document-flow 相关的产物不确定性无闸门防线。F3 这类缺陷会再次静默通过。

### 相关

- `reports/S3-0-f3-determinism-fix.md` §6 — 原始分析
- `internal/conformance/runner.go:543` — `runDeterminism`
- 任务 `T12a` — 承接方

---

## GAP-004：`laravel-cap/overlays/columns/soft_deletes.php.jet` 是死文件

- **状态**：✅ **已关闭**（2026-10-18，代码复核）。**文件已不在树里**：
  `find templates -name 'soft_deletes*'` 零命中；`git ls-tree -r HEAD --name-only | grep -i soft_delete`
  亦零命中。删除提交 `5a6c19b`（S3d batch B：删除 v1 管线）—— 该文件随 `laravel-cap` 的 v1
  `columns` 闭集一并移除，因此「模板存在但 registry 无对应键」这一冗余形态**不再存在**；
  `templates/` 与 `patterns/` 全树对 `soft_deletes` 亦零命中。
- **登记日期**：2026-10-03
- **来源**：R2 修复时发现

> ⚠️ 下方「事实/为何现在不删」是**关闭前的记录**。S3b 对该文件的处置问题（是否让
> `soft_deletes` 成为合法列类型）随文件消失而失去对象：当前软删除列由
> `templates/{laravel,laravel-cap}/overlays/migration.php.jet:14-16` 在建表闭包内直接产出，
> 不经过 `columns` 闭集。

### 事实

`templates/laravel-cap/overlays/columns/soft_deletes.php.jet` 存在，
但 `templates/laravel-cap/overlays/registry.yaml` 的 `columns:` 下**无对应键**
（已用脚本二次验证，避免 BSD grep 的 `\|` 静默错误）。

即：模板存在但永远不会被 `Resolve("columns", ...)` 命中。

### 影响

纯冗余。风险有二：

1. 未来有人看到 `laravel` 补了 soft_delete 模板，把这个也补进 `registry.yaml`，
   误以为它该被消费——而实际上 `columns` 闭集里没有 `soft_deletes` 这个列类型；
2. R2 修复时若有人以「laravel-cap 有 soft_deletes 列模板」为依据
   推断 soft_delete 已被完整支持，会被误导。

### 为何现在不删

纯删除，无行为影响。但 R2 修复时**刻意未删**——删除依据不足：
需先确认 `soft_deletes` 是否计划成为合法列类型（若是，则该文件是待接线的资产）。
这属 S3b 的 target 词汇表范围。

### 何时可以关闭

S3b 决定 `columns` 闭集是否包含 soft_delete 列类型时：

- 若包含 → 把该文件接进 registry（或确认不需要独立片段）
- 若不包含 → 删文件

### 不修的后果

低。仅是仓库冗余与后续误解风险。

### 相关

- `reports/S2b-r2-soft-delete-fix.md` §「发现」F2 — 原始发现
- 任务 `S3b` — 承接方

---

## GAP-005：`LineFieldMap` 与 `LineFieldColumns` 表达冗余

- **状态**：✅ **已关闭**（2026-10-18，代码复核）。两份表示**已合并为一份有序列表**：
  - 类型：`internal/capir/documentflow.go:5-19` —— `DeriveMapping{SourceEntity, TargetEntity, Fields []DeriveFieldMapping}`，`Fields` 是唯一载体，无第二个 map 字段。
  - 产出：`internal/pass/documentflow_contract.go:50-65` —— `lineFieldMap` 得到的键**先 `sort.Strings(keys)`**，再按序 append 进 `m.Fields`；外层 `out` 在 `:71-76` 再按 `(SourceEntity, TargetEntity)` 排序。
  - 消费：`internal/lower/documentflow.go:161` 遍历 `l.cap.InputContract.DeriveMappings`（`internal/capir/input_contract.go:28`）。
  - 反证：`git grep -n "LineFieldMap\|LineFieldColumns"` 在 `internal/` 的 Go 代码中**仅剩 `internal/compile/compile_test.go` 两处注释文本**，无类型定义、无字段、无消费点。
- **登记日期**：2026-10-03
- **来源**：F3 修复时发现

> ⚠️ 下方「事实」两行是**关闭前的记录**。现在的形态即该节「何时可以关闭」所设想的
> 「只留结构化序列」；`LineFieldMap` 未作为推导中间态保留在 IR 上，它只在
> `documentflow_contract.go:50` 的局部变量里短暂存在。

### 事实

`internal/pass/documentflow_lower.go` 对同一语义维护两份表示：

| 字段 | 类型 | 位置 |
|---|---|---|
| `LineFieldMap` | `map[string]string` | 原始 map（源字段名 → 目标字段名） |
| `LineFieldColumns` | `[]LineFieldCopy` | 解析后的列名序列 |

F3 修复只需给 `LineFieldColumns` 排序即可（`LineFieldMap` 本身是无序 map，
不直接进产物）。但两份表示意味着**同一事实有两个可能失同步的来源**。

### 影响

当前无实际缺陷（已修）。潜在风险：未来改动若只更新其中之一，会产生不一致
——`LineFieldMap` 看起来对、`LineFieldColumns` 错。

### 为何现在不重构

F3 修复要求「改动紧贴根因，别外扩」。合并两份表示是重构，
且属 S3a「CapIR 输入契约」范围——v2 TIR 形状要一并考虑。

### 何时可以关闭

S3a 确定性 TIR 骨架设计时。若 v2 TIR 决定只保留一份表示（如只留结构化序列
并把 map 作为推导中间态），则自然消解。

### 不修的后果

低。维护时的双份同步负担。

### 相关

- `reports/S3-0-f3-determinism-fix.md` §「发现」— 原始发现
- `internal/pass/documentflow_lower.go` — 代码位置

---

## GAP-006：`lifecycle` 的 `terminal` 是「只声明不生效」的

- **状态**：**v2 侧已闭合**（2026-10-05，S3a-2）。v2 lowering 将 TerminalStates 投影为端点结构化 guard（`tir2.Endpoint.Guards`，kind `terminal_state_deny`，拒 update/delete），突变验证通过（删 `params.terminal` 后 v2 产物必变，guard 消失）；FieldRules 执行语义同批落地（端点 StateRules + 页面 lifecycle 切片）。关闭方式与证据见 [`reports/S3a-2.md`](docs/planning/integrate-sc-mini/reports/S3a-2.md) §1.2–1.3、§5。**v1 侧缺口保留原样**（v1 管线冻结，随 S3d 删除，见报告 §8.3）。
- **登记日期**：2026-10-04
- **来源**：lifecycle fixture 重建时做突变验证时暴露（`reports/lifecycle-fixture-rebuild.md` §8 发现 1）

### 事实

`patterns/registry/lifecycle.yaml` 三处声明了终态护栏：

| 位置 | 内容 |
|---|---|
| `:65` | 「crud.update/delete **are denied by default** on terminal states」 |
| `:99` | `terminal_states_deny_update_delete_by_default` 列为**强制规则**（rules 段） |
| `internal/pattern/lifecycle.go:136-138` | 注释称「project a constraint that update/delete on the host are denied… This is an interaction rule — rendered by the Target as guards」 |

**但实现不存在**（lead 独立复核）：

```
grep -rn "TerminalState" internal/pass/ internal/render/ templates/   → 0 命中
grep -rn "terminal_states_deny_update_delete_by_default" --include=*.go   → 仅 lifecycle.go:136 的注释
```

`capir.Lifecycle.TerminalState` / `TerminalStates`（`internal/capir/types.go:386-387`）
在 pass / render / templates **零读取点**。

**额外发现**：`lifecycle.go:143` 的 `guardedActions` 函数**只有定义、无调用点**——
即注释描述的「interaction rule → Target guards」机制**整体未实现**，
不止终态一处。这是**两处缺口**（终态护栏 + transition guard 投影）。

### 实测证据（突变验证）

删除新样例 `params.terminal` 整行后：

| 产物 | 是否变化 |
|---|---|
| `capability.ir.yaml` | **变化**（被 golden 抓到） |
| `business.ir.normalized.yaml` | **变化** |
| `backend.ir.yaml` | **逐字节不变** |
| `frontend.ir.yaml` | **逐字节不变** |

即 `terminal` 只进了 CapIR，**对最终产物零影响**——没有任何护栏被投影出来。

### 影响

**业务侧写了 `terminal` 会以为终态拒绝 update/delete，生成物里没有任何终态护栏。**

更严重的是 `conformance/level-2/COVERAGE.md` 的 `L2-LIFE-001` 声称覆盖
"Lifecycle validation and **projection**"，而 projection 侧对终态是空的
⇒ **文档承诺 > 实现**。

这类缺口比编译失败危险：编译失败会被发现，而「少了一层护栏」要到生产环境
数据被错误修改时才会暴露。

### 为何现在不修

需改 `internal/pass/lower.go`（把 `TerminalStates` 投影为 update/delete 的 guard）
或 `internal/bir/validate.go`。属**编译器语义变更**，且 lifecycle fixture 重建任务
明令禁改编译器代码。

### 何时必须关闭

**S3a 之前**。理由：S3a 验收会新增 conformance 样例，届时若不先补齐，
新样例也会继承这个「声明了但不生效」的性质——把已知缺口固化成新的 golden。

**具体归入**：S3b（Pattern 能力落地的同一批，因为需要 `PatternInteraction`
的 `add_guard` 机制——那正是 S3d 前的 P1 项）。

### 不修的后果

- lifecycle 的 `terminal` 语义形同虚设，且**无任何诊断提示**
- `COVERAGE.md` 的 `L2-LIFE-001` 继续超额承诺
- 与 GAP-002（软删除 trait 缺失）同类：**声明的能力未真正落地**，
  两者叠加说明「Pattern 声明了 ≠ 产物有了」这一类缺口尚未系统清理

### 相关

- `patterns/registry/lifecycle.yaml:65,99` — 规则声明
- `internal/pattern/lifecycle.go:136-138` — 描述实现意图的注释（其下无代码）
- `internal/capir/types.go:386-387` — 零消费的字段
- `reports/lifecycle-fixture-rebuild.md` §8 发现 1 — 原始发现与突变验证
- `conformance/level-2/lifecycle/` — 暴露该缺口的样例

---

## 关闭记录

| GAP | 关闭日期 | 关闭方式 | 提交 |
|---|---|---|---|
| GAP-001 | 2026-10-04 | **部分关闭**：建 `scripts/acceptance.sh` + `scripts/lib/acceptance-env.sh` + `scripts/Dockerfile.acceptance` 执行入口。`crm` 后端链路（`artisan test` **4 passed / 29 assertions**，exit 0）与 `crm`/`quote-to-cash` 前端三步实测通过，退出码 0/1/2 语义逐项验证，**skipped 为零**。**未完全关闭**——`quote-to-cash` 后端因残余缺口 R1（模板缺 Model 工厂，`GeneratedMasterDetailTest` 3 用例失败）报失败。R1 属**产物缺陷**而非执行入口缺失，另立修复 | `b40292f`（+ `4480255` 补交 lib） |
| GAP-006 | 2026-10-05 | **v2 侧闭合**：S3a-2 将 CapIR TerminalStates 投影为 `tir2.Endpoint.Guards` 的 `terminal_state_deny` 结构化 guard（拒 update/delete），lifecycle FieldRules 执行语义同批落地（端点 `StateRules` + `PageLifecycle.FieldRules`）。突变验证双通道通过：测试 fixture 与 checked-in 样例 `conformance/level-2/lifecycle` 删 `params.terminal` 后 v2 产物必变、guard 消失——v1 时代「删 terminal 后 backend/frontend IR 逐字节不变」的不变量在 v2 反转。v1 侧缺口随 S3d 删除 v1 管线。证据：`reports/S3a-2.md` §1.2–1.3、§5 | （本批提交） |
| GAP-002 | 2026-10-18 | **代码复核关闭**：`internal/lower/fields.go:52-55` 置 `tir.Entity.SoftDelete`；`templates/{laravel,laravel-cap}/overlays/model.php.jet:8-16` 输出 `use SoftDeletes;`；`migration.php.jet:14-16` 输出 `$table->softDeletes()`。详见本条「状态」 | （文档批次，未提交） |
| GAP-003 | 2026-10-18 | **闸门缺口关闭**：`internal/compile/compile_test.go:211` `TestDocumentFlowCompileIsDeterministic` 编译含 `document-flow` 的 `examples/led-erp-full`，断言线复制列序 + 两跑整树逐字节相同。残余：conformance 输入侧仍无 document-flow 样例（`level-3/quote-to-cash` 只有 `manifest.yaml`，且在 `internal/conformance/*.go`／`scripts/` 零引用） | （文档批次，未提交） |
| GAP-004 | 2026-10-18 | **代码复核关闭**：`templates/laravel-cap/overlays/columns/soft_deletes.php.jet` **已不在树**（`find templates -name 'soft_deletes*'` 与 `git ls-tree HEAD` 均零命中），随 `5a6c19b` 的 v1 管线删除一并移除；`templates/`+`patterns/` 全树 `soft_deletes` 零命中 | `5a6c19b`（删除） |
| GAP-005 | 2026-10-18 | **代码复核关闭**：两份表示合并为 `capir.DeriveMapping.Fields []DeriveFieldMapping`（`internal/capir/documentflow.go:5-19`），在 `internal/pass/documentflow_contract.go:51-65` 排序后写入单一列表，`internal/lower/documentflow.go:161` 消费；`LineFieldMap`/`LineFieldColumns` 在 Go 代码中零命中（仅 `compile_test.go` 注释） | （文档批次，未提交） |
| GAP-009 | 2026-10-18 | **代码复核关闭**：`internal/render/v2/target.go` 的 `Target.Slot` 在 `:587` 调 `render.NormalizeOutputPath`（定义 `internal/render/overlay_registry.go:104`），与 v1 `once` 声明同一校验；注释 `:566-573` 点名 GAP-009 | （文档批次，未提交） |
| GAP-011 | 2026-10-18 | **代码 + golden 复核关闭**：`internal/conformance/runner.go:777/:791/:794/:796` 使 `x6.frontend_projection` 比对 v2 golden（`runV2Sample` 走 `PipelineV2`，`:1303`；常量 `conformance-presentation-x6`，`:1246`），且 `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.yaml` 内 compose / emphasis / label 覆盖 / 表单序 / blocks **五类全可检出** | （文档批次，未提交） |
| GAP-013 | 2026-10-18 | **代码复核关闭**：`internal/conformance/runner.go:921` `runPresentationNegativeCases` 以 `Pipeline: compile.PipelineV2`（`:963`）跑 10 例，`:922-934` 逐例断言具体 `PRES-*` 码，`:970` 用 `hasDiagnosticCode`（error 级）判定，另断言不发布产物。残余：`restricted-field` 期望码为 v2 的 `PRES-002`（v1 曾为 `PRES-PROJ-001`，`:882`/`:920`） | （文档批次，未提交） |

### GAP-001 残余缺口

**唯一表在 GAP-001 正文「残余缺口（入口建成后被暴露的产物缺陷，非入口问题）」**——
那里的 R1–R5 是逐条实测的，且已由我本人复跑核对（`led-erp` / `led-erp-full` / `procurement`
三例的报错信息与该表逐字一致）。本节不重复列，避免两处 R 编号打架。

**这正是 GAP-001 的价值**：闸门此前一直是绿的但 blind——R1 那份 master-detail 验收
从写下来那天起就无法通过，只因没有执行入口而从未暴露。

⚠️ **已撤销的一条误报**：`quote-to-cash` 前端 `npm run build` 曾记为失败
（`Could not resolve "./components/creditcard-off.js"`），**复验后不成立**——
环境恢复后 `npm ci` / `typecheck` / `build` 三步全通过。真因是容器运行时
文件代理退化时 `node_modules` 缺文件，非产物缺陷，故不列入残余缺口。
教训：**运行时降级期观察到的失败不可直接归因于产物**，须在环境恢复后复验再入档。

⚠️ 另一处**已修正的事实**：GAP-001 原「建议实现」与 `conformance/level-2/COVERAGE.md`
都称需要 MySQL 8，实测**不需要**——骨架 `templates/laravel/skeleton/phpunit.xml:26-27`
已固定 `DB_CONNECTION=sqlite` + `DB_DATABASE=:memory:`，注入测试用 `RefreshDatabase`，
整条 `artisan test` 走内存 SQLite。见报告 §2.2。

⚠️ 另一处**已修正的事实**：原「建议实现」未提扩展，而实测**没有任何官方 PHP 镜像能直接跑通**
（`php:8.4-cli` 缺 composer/bcmath/intl/zip；`composer:2` 是 PHP 8.5；`laravelsail/php84-composer` 缺 intl）。
故新增 `scripts/Dockerfile.acceptance`，见报告 §2.1。

---

## 追加：2026-10-04 owner 裁决的落地状态

owner 于 2026-10-04 对 S2a 遗留的 5 项作出裁决。当前落地状态：

| # | 裁决 | 状态 |
|---|---|---|
| ① | `PAT-ATT-*` 统一（短形式） | ⏳ **未落地，且不是「一次改名」**。两侧**同名号对应的条件不是同一件事**（S3b 已记录）：Go 侧 `PAT-ATT-002` = 「storage_backend 不在允许的 provider 内」（`internal/pattern/attachment.go:63-69`），而 registry 侧 `PAT-ATTC-002` = 「upload MIME type not allowed」（`patterns/registry/attachment.yaml:305` 的 `mime_type_allowed`；`internal/diagnostic/codes.go:124` 的 meaning 亦如此）⇒ 直接替换号位会把**两种不同拒绝**并成一个码。另：`codes.go:114-119` 明写这是 drift，两套拼写**同时**注册为 active（`:120-127`，`PAT-ATT-001/002/003` 是编译器今天实际发出的，`PAT-ATTC-001/002/003/004` + `PAT-ATTC-WARN-001` 是 registry 拼写），因此重命名会改动**可观测诊断**。缺口还有实现面：`PAT-ATTC-004`（storage adapter 缺失）与 `PAT-ATTC-WARN-001`（access inheritance 无父实体）在 `internal/` 内**零 emit 点**（`attachment.go` 只发 001/002/003）。归 S3b，需先逐码对齐语义再改名 |
| ② | crud+search 合并 | ✅ **已提 RFC-0016**（`docs/rfcs/RFC-0016-endpoint-identity-key.md`）。Endpoint identity key 从 `resource` 改为 `(resource, path)`。待人审批准后实施 |
| ③ | `freeze-fieldlock` / `merge` **不作为 pattern** | ✅ **已落地**（`6fa589dd`）。`registry_test.go` 的 `want` 删去这两项，测试转绿 |
| ④ | `ACT-*` / `CAP-*` 预留号按 S2a 建议 | ✅ **已落地**。`code-mapping.md` 为唯一权威，S5 引用它而非另选 |
| ⑤ | spec 条款号统一为 `SPEC-AUTH*` 风格 | ⏳ **未落地，且需先评估**。见下 |

### ⑤ 的评估要点（未派发，待 owner 决定）

`PROC-TRACE-001` 现行是 `spec/06-processing-and-diagnostics.md` §7.1 的**规范条款号**，
被 `spec/level-1-profile.md`、`spec/level-2-profile.md`、`spec/appendix-a-traceability.md` 引用，
并由 `internal/conformance/spec_quality_test.go` 断言其出现在 COVERAGE.md 中。

改前缀会**波及这四处**，且 `internal/conformance/spec_quality_test.go` 会失败——该测试
断言「release clause 出现在规范来源 + COVERAGE.md」。这不是一次纯文本替换。

⚠️ 与诊断码的格式混淆**已经**由 S2a 的锁步测试 `TestNoSpecClauseIsRegistered` 兜住
（它把 `L1-*`/`L2-*`/`PROC-TRACE-001` 与真诊断码区分开）。所以改前缀属于**整洁性诉求**，
不是正确性缺陷。

**建议**：若仅为消除视觉混淆，可在码表文档加一句「spec 条款号不在 `SPEC-*` 命名空间内，
勿与诊断码混淆」，零改动达成目的。若确要改前缀，应作为独立 RFC（连带 spec 修订）。

## GAP-007：`vue` / `vue-cap` 的 `numeric.rounding` 是「已声明但当前无需消费」

- **状态**：**已裁决为「按需启用」**（owner 2026-10-04）。**当前不修，且不是缺陷**——
  但**触发条件已定义**，满足时必须实现消费点。
- **来源**：RFC-0017 批次 2 发现项 B7（`reports/RFC-0017-batch2-impl.md:428`）

### 事实

`templates/vue{,-cap}/target.yaml` 均声明 `numeric.rounding: half_up`
（`Numeric.Rounding` 字段在 `internal/render/pipeline/manifest.go:29,40`），
schema 的 `required` 亦含 `numeric`（`schemas/target.manifest.schema.yaml`）。
但前端**无任何数值计算与格式化消费点**（lead 实测：`templates/vue/overlays/`
无 `*` `/` `sum` `reduce` 等运算，无 `format` 模板）⇒ **对产物零影响**。

**与 GAP-006 的区别**：GAP-006 是「承诺了但实现缺失」；
**本条是「机制齐备、当前无适用场景」**——形态同构（声明在、消费方缺），性质不同。

### Owner 裁决（2026-10-04）

> **前端不做舍入，除非做了计算。**

⇒ **判据是「是否发生计算」，不是「是否有金额字段」**——
金额字段本身不触发舍入，**运算才触发**。

### 触发条件（满足任一即须实现消费点）

| # | 触发 | 说明 |
|---|---|---|
| 1 | 前端引入**行内计算**（如数量 × 单价 = 金额的即时预览） | 运算结果需按 `rounding` 收窄 |
| 2 | 前端引入**聚合**（合计、平均、差值） | 同上 |
| 3 | 决定**前端输入的金额是「分」还是「元」** | 若前端接收「元」，输入端需 `÷ 10^scale` 的收窄 |

⚠️ **触发时必须避免双重舍入**：后端 `FormRequest::prepareForValidation()`
已按 `rounding` 收窄（批次 2 实测：`StoreProductRequest` / `UpdateProductRequest`）
⇒ **前端只应对「展示用中间量」收窄，不得对将提交的值再舍一次**。

### 关闭条件

前端引入上述任一计算/聚合/输入契约时，**同批次**实现消费点，
并加突变验证（改 `rounding` → 前端产物**必须**逐字节变化，仿照
`internal/render/pipeline/numeric_rounding_test.go` 的红/绿双向做法）。

**不因「看起来该有」而提前实现**——那会造出第五例「声明了无消费方」。

---

## GAP-008：`crm-gin` 的 T2 完全不执行，而该条目声明 `required: true`

- **状态**：open（**已登记，不阻断 S3d**；见下方「裁决点 4 的归类」与「不修的后果」）
- **🔁 复核（2026-10-18，代码）**：`conformance/targets.yaml:71-78` 的 `crm-gin` 条目**仍是**
  `scenarios: false`（`:76`）＋ `required: true`（`:78`）。⇒ 本条**维持开放**，且按 owner 2026-10-15
  的归档裁决**不阻断删除**；不要把它读成「已修」。
- **🔴 已归档（owner 裁决 2026-10-15）**：**登记为已知缺口，不阻断删除**（原述保留于上，⛔ 不改写、不改编号）。归档证据：`docs/planning/integrate-sc-mini/PROGRESS.md` **§86.7**（「更正：GAP-008 仍为 hollow（实跑证据推翻 §86.6 的静态误判）」）＋ **§86.8(f)**（「GAP-008 归档（crm-gin T2 hollow，已登记不阻断）」）；版本锚点 `86dbe01c68e7e5cb3f36e13ef8b8691e2ec6f109`（⛔ 不写裸行号，小节号随版本漂移）。实证：实跑 `scc conformance --extension targets.x6` 中 `t2.behavior.crm-gin` 命中 **0**（§86.7）；即「已注册条目（`required: true`）的 T2 从未执行」这一空洞**不再阻断 S3d/v1 删除**（v1 管线已于 `5a6c19b` 删除）。
- **登记日期**：2026-10-11
- **来源**：`docs/planning/integrate-sc-mini/PROGRESS.md` §16.3 新发现的第五个裁决点
- **性质**：**闸门绿而空**（第三例同型）。前两例：S3D-PROGRESS §4.2 的 cap 分区盲区、§8.6 的 terminal 盲区。
- **对应材料**：`conformance/targets.yaml` 的 `crm-gin` 注释（三条 reset 修法对照见
  [`reports/S3d-gin-t2.md`](docs/planning/integrate-sc-mini/reports/S3d-gin-t2.md)）

### 事实

`conformance/targets.yaml` 的 `crm-gin` 条目同时声明 `scenarios: false` 与 `required: true`。
`internal/conformance/targetlayer.go:180` 是 `if entry.Scenarios { runEntryScenarios(...) }`
⇒ **`scenarios: false` 时整个 T2 块不执行**，既不 `recordPass` 也不 `recordSkip`
⇒ `targets.x6` 的 T2 计数里 gin **一项都不占**：数字漂亮，行为层覆盖为零。

任务书 `tasks/S3d-pipeline-cutover.md:19` 要求「T12a 的 T1/T2 在 laravel/vue-tdesign、
laravel-cap/vue-cap 两组产物上全部实际执行……必需项 skipped 为零」，而 gin 是**第四套 target**
（S7c 新增的第二后端，`templates/gin.v2`）—— 该要求按字面只点名两组产物，gin 是第四套，
**这正是它能一直挂在字面之外的原因**。

T2 跑不起来有**两个互相独立**的原因，修好一个不解除另一个：

| # | 原因 | 证据 |
|---|---|---|
| **a** | **reset 删掉的是运行中服务正持有的文件**。`templates/gin.v2/target.v2.yaml:314-316` 声明 `rm -f app.db`；而 `templates/gin.v2/skeleton/scc/db.go:30-35` 用 `sql.Open` + `SetMaxOpenConns(1)` 在启动时打开该路径并**在整个进程生命周期持有连接**，`overlays/main.go.jet:34,47,59` 把它存进进程级 `appDB`。`rm` 只移除目录项，运行中的服务继续读写**旧 inode** ⇒ 第 2 个场景起断言的是第 1 个场景的行。**只有 gin 中招**：两个 laravel target 的 reset 是 `php artisan migrate:fresh`（`laravel.v2/target.v2.yaml:486-487`、`laravel-cap.v2/target.v2.yaml:473-474`），它在**服务已打开的同一个 inode 内部**重建 schema，不换文件 |  |
| **b** | **造数步骤没有 gin 等价物**。`examples/crm/scenarios/metrics.yaml:20-42` 与 `export.yaml:19-30` 用 `php artisan tinker` 造数，gin 需要 Go/sqlite3 种子程序。`internal/render/v2/target.go:248-268` 的 `RuntimeStep.Targets` 过滤机制（提交 `6786858` + `0b939c7`）**只能按 target 跳过某条已存在的步骤，无法凭空造一条没有任何 target 声明过的步骤** |  |

四个场景里另两个（`crud_flow.yaml`、`smoke.yaml` 派生的冒烟场景）**本身与 target 无关**
（纯 HTTP，无 prepare 造数），所以 b 只挡住一半；**a 挡住全部**。

### 影响

- **gin 的行为层覆盖为零，而 `targets.x6` 的 T2 数字看不出这一点**——这是本条最坏的地方：
  它不是红，是**看不见的空**。S3d 切换时若以「T2 全绿、skipped 为零」为依据，
  会得到一个不成立的等价性结论。
- **与「第二后端」这一决策的意义相悖**。`targets.yaml:29-33` 自己写着第二后端的意义是
  「one TIR, one L4 contract, two engines」；而 T2 从不跑，恰恰是「同一契约在第二个引擎上
  是否真的成立」唯一能回答的检查。
- **owner 若据此批准 S3d 切换，删除 v1 管线后将失去在 gin 上做行为回归的能力**
  （删除后连「想补跑」都要先重新引入 v1 才能比对）。

### 何时必须关闭

**S3d 切换动作本体之前**，或与切换同批。最迟不得晚于 S3d 完成——因为 S3d 的删除不可逆，
删完之后再想验证 gin 的行为等价性，已删的 v1 管线无法作为比对基线
（`S0-worktree.md` §7 只论证了代码可由 Git 快照恢复，**产物等价性不能在删除后重建**）。

关闭的前置顺序（三步，缺一不可）：

1. 给 gin 一个运行中进程**看得见**的 reset（三条候选修法与风险对照见
   [`reports/S3d-gin-t2.md`](docs/planning/integrate-sc-mini/reports/S3d-gin-t2.md)）；
2. 为 `metrics.yaml` / `export.yaml` 声明 gin 的造数步骤（Go 种子程序或 sqlite3 语句），
   使这两个场景在 gin 上**有拼写**而不是被跳过；
3. 然后才把 `scenarios: false` 翻成 `true`。

### 为何现在不修

**⛔ 不得先改 `internal/conformance/targetlayer.go` 把这个空洞变成 required skipped。**
那会让 `targets.x6` 的「必需项 skipped 为零」**立刻变红**，而在 a 修好之前**无法转绿**
⇒ 制造一条**永久红闸门**。本项目明令忌讳的两种坏闸门（绿而空 / 永久红）它会一次占全。

可见化的写法与时机**由 owner 决定**。本条只提供材料：
`targets.yaml` 的注释（为什么是 `false`、解封需要什么）与本条登记，加上
`reports/S3d-gin-t2.md` 的修法对照。

### 不修的后果

- S3d 的 T2 等价性结论对 gin **不成立且不可见**；切换后若 gin 产物有行为回归，无闸门可拦。
- 与 GAP-002（软删除 trait 缺失）、GAP-006（terminal 只声明不生效）同型：
  **「声明了 ≠ 产物有了 / 跑了」这一类缺口尚未系统清理**，本条是第三例实证。
- 每次新增 target 时，这个失败模式会**再复现一次**：新增 target 时把 `scenarios` 留成 `false`
  是阻力最小的写法，而闸门不会因此报警。

### 裁决点 4 的归类：Z01–Z13 `pattern:*` pending **不阻断 S3d**

同一批次一并登记，避免下批重新讨论：

`internal/compile/capabilities_probe_test.go:37-53` 的 `wantProbePending` 共 **15 项**，
其中 **11 项是 `pattern:*`**（approval / assignment / attachment / audit-log / ledger /
notification / permission-propagation / sequence / snapshot / stakeholder / webhook），
另 4 项是 `dp:l1`、`dp:l4`、`field-security:storage`、`validation:legacy-expressions`。

**归类：Z01–Z13 属「S5b/S6a 承接的新增能力」，按任务书 `S3d-pipeline-cutover.md:31`
「矩阵 pending 的既有行为阻断切换；S4/S5b/S7 新增能力 pending 不阻断既有能力切换」
⇒ 不阻断 S3d。**此归类成立**，依据三条：

1. **它们不是 v1 既有行为**。`reports/S3a-5.md:21,34,36` 逐项记载：v1 与 v2 **均无**
   订阅/接收者解析/投递消费者、无传播规则运行时载体、无传播图环/互斥/动作词汇。
   「v1 从未实现 ⇒ 切不切都不改变既有行为」——与裁决点 2 的复核结论同型。
2. **它们被探针锁住，不会静默漂移**。`capabilities_probe_test.go:75-76` 断言 pending
   **精确等于**那 15 项 ⇒ 任何一项被悄悄实现或悄悄消失，测试即红。
   「pending 且可见」与 GAP-008 的「pending 且不可见」是相反的两种状态。
3. **已交付能力的回归仍必须阻断**。同任务书 `:36`「不等待 S4/S5b/T12b 新能力；未交付能力
   列为 pending，**已交付能力的回归仍阻断**」——S3d 的闸门不为 Z01–Z13 放宽，
   只是不把它们算作回归。

⚠️ 但请注意 GAP-008 **不属于这一类**：它不是「新增能力尚未实现」，
而是**已注册条目（`required: true`）的 T2 从未执行**。二者判据不同，不可混为一谈——
这正是 owner 需要单独拍板的原因。

### 相关

- `conformance/targets.yaml` — `crm-gin` 条目及其解封条件注释
- `internal/conformance/targetlayer.go:180` — `if entry.Scenarios`，空洞的成因
- `internal/conformance/targetruntime.go:242-253` — `reset()` 只跑声明的步骤，不重启进程
- `templates/gin.v2/target.v2.yaml:286-317` — gin 的 runtime 声明（reset 就在 `:314-316`）
- `templates/gin.v2/skeleton/scc/db.go:30-45` — `sql.Open` + `SetMaxOpenConns(1)`
- `templates/gin.v2/overlays/main.go.jet:34,47,59` — 进程级 `appDB` 句柄
- `examples/crm/scenarios/{metrics,export}.yaml` — 用 `php artisan tinker` 造数
- `internal/render/v2/target.go:248-268` — `RuntimeStep.Targets` 过滤（只能跳过，不能新增）
- `internal/compile/capabilities_probe_test.go:37-53` — pending 精确集合（裁决点 4 的依据）
- `docs/planning/integrate-sc-mini/PROGRESS.md` §16.3 / §16.5 — 原始发现与待 owner 拍板项
- [`reports/S3d-gin-t2.md`](docs/planning/integrate-sc-mini/reports/S3d-gin-t2.md) — 三条 reset 修法对照


---

## GAP-009：v2 的 once 声明路径缺少越界校验（当前无可利用面）

- **状态**：✅ **已关闭**（2026-10-18，代码复核）。拦截**已存在**：
  `internal/render/v2/target.go:574-594` 的 `Target.Slot` 在展开 slot 模板后，把结果送进
  `render.NormalizeOutputPath`（`:587`，定义在 `internal/render/overlay_registry.go:104`）——
  即 v1 `once` 声明所走的**同一条**校验规则。`target.go:566-573` 的注释逐字点名
  「a `paths` entry that expands to an absolute path or escapes the target's root is rejected
  instead of written outside the output tree … without this check the v2 format would be a way
  around a guard v1 already enforces (GAP-009)」。
- **登记日期**：2026-10-11
- **来源**：`docs/planning/integrate-sc-mini/reports/R7-explicit-contract.md`（R7-4 自报，lead 复核属实）
- **性质（关闭前）**：**缺一道校验**，而非闸门盲区。与 GAP-006/008 不同——那两条是「闸门绿而空」，
  这条是「闸门绿且当前正确，但少了一道本该存在的拒绝」。**该拒绝已由上述 `NormalizeOutputPath` 补上。**

> ⚠️ 下方「事实」是**关闭前的记录**（`Slot()` 展开结果未再校验）。本条关闭的正是
> 该节要求的「必须落在输出目录内」这道拒绝；原「关联」里「B 批删 v1 时需确认 v2 是否补上等价拦截」
> 的待办**已由本实现回答**。

### 事实

v1 对 once 声明做**越界拒绝**：字面量路径 `/etc/passwd`、`../outside.php`
被 `manifest_test.go:448` 断言必须编译失败（`TestOnceDeclarationValidation` 4 个子用例）。

v2 的 `paths` 表**没有可承载字面量的槽位**——路径由 `Slot()` 展开产出，
展开结果**未再校验「必须落在输出目录内」**。

### 为什么现在不阻断

两条理由，都是实测的：

1. **当前无可利用面**：模板拼不出 `../`（v2 的路径来源受控）⇒ 构造不出触发该缺口的输入。
   这与「构造不出等价输入 ⇒ 不是缺口而是形态不同」的判据一致。
2. **R7-4 补 `PipelineV1` 后该测试族转绿**，不是靠登记 skip 掩盖。

### 为什么仍要登记

若将来允许模板或声明参与路径拼接，将**没有任何拦截**。那时补的成本远高于现在登记的成本。
⚠️ 与 `templates/gin.v2` 的 reset inode 缺陷同类：**已定位、无当前影响面、
但修法属于 target 声明层决策**，不适合在实现里顺手补（会与 owner 的声明层裁决分叉）。

### 关联

- B 批删 v1 时，v1 的越界校验随`manifest` 校验一并删除 ⇒ **需确认 v2 是否补上等价拦截**
- `internal/conformance/runner.go:809` 补 `PipelineV1` 后 level-1/level-2 两族亦固定 v1，
  B 批须一并回访

---

## GAP-010：`I18N-010`/`I18N-011` 动态轨 target 校验仅在后端 renderer 存在时运行

- **状态**：open（**已登记，不阻断**；只请求前端 target 时存在静默放过面）
- **🔁 复核（2026-10-18，代码）**：**HEAD 上仍成立，但工作区已有未提交的修复**——
  ① **HEAD `fa84f8b`**：唯一调用点 `internal/compile/compile.go:436-441` 是
  `if backendRenderer != nil { … checkI18NTarget(backend, backendRenderer.Target) … }`
  ⇒ 无 backend renderer 时不执行；对照 `checkI18NTargetCatalog`（HEAD `:454`）位于对
  `[]*render2.Renderer{backendRenderer, frontendRenderer}` 的循环内，**分别**判断、`nil` 才跳过。
  ② **工作区（未提交）**：该调用已改成同一形态的循环 ——
  `internal/compile/compile.go:444` 的 `for _, r := range []*render2.Renderer{backendRenderer, frontendRenderer}`，
  `:448` 调用 `checkI18NTarget(backend, r.Target)`，`HasErrors` 留在循环内（首个拒绝者即停）。
  配套：`internal/compile/i18n_target_frontend_test.go`（新增 3 条）、
  `docs/planning/integrate-sc-mini/reports/GAP-010.md`。
  ⇒ **本条按 HEAD 保持 open**（判定口径 = committed）；工作区那批合入后应改为关闭，
  并把下方「事实」与「不修的后果」按报告 §「对 gap.md 措辞的更正」重写
  （缺口真实形态是「诊断不运行 + 后果由下游偶然机制代偿」，不是「静默编译通过」）。
- **登记日期**：2026-10-17
- **来源**：[`reports/R72-i18n013.md`](docs/planning/integrate-sc-mini/reports/R72-i18n013.md) §发现 #3（本批未修，原仅留在批次报告）

### 事实

`checkI18NTarget`（`I18N-010`/`I18N-011`：target 是否声明 `storage.i18n` 以承载 `localized_string`）在 `internal/compile/compile.go:436-441` **仅当** `backendRenderer != nil` 时调用。只请求 `--frontend`、不请求 `--backend` 的 v2 构建路径上，含 `localized_string` 的应用**不会**触发上述诊断。

（对照：`checkI18NTargetCatalog` / `I18N-013` 在声明 `locales:` 时对前后端 renderer **分别**判断，见 `:449-454`。）

### 不修的后果

前端-only 编译可**静默**通过，产物侧可能缺少动态 i18n 存储契约，直到运行期才暴露 —— 与「构建期拒绝」的 RFC-0007 意图不一致。

### 关闭判据

- **必须**：仅 `--frontend`（无 backend）且输入含 `localized_string` 字段时，`scc compile` **exit 非 0**，且至少一条 **`I18N-010` 或 `I18N-011`**（severity error），location 指向所请求前端 target 的 `storage.i18n`（或等价槽位）。
- **必须**：现有「laravel + vue-tdesign 双端」路径行为不变（仍可在 backend 路径上先看到 `I18N-010/011`，catalog 路径仍见 `I18N-013`）。
- **建议**：负例夹具 + `go test` 锁步（frontend-only 构建），避免回归。

### 关联

- `internal/compile/i18n_target.go` — `checkI18NTarget`
- S6b 相 3：`storage.i18n` 仍无 target 声明（D-45）—— 本 gap 是 **校验覆盖面**，不是相 3 交付本身

---

## GAP-011：`presentation.x6` 的前端投影（compose / emphasis / label 覆盖 / 表单顺序 / blocks）在 v2 无等价断言

- **状态**：✅ **已关闭**（2026-10-18，代码 + golden 复核）。`x6.frontend_projection` 现在比对的是
  **v2 golden**，且该 golden 内**五类 PS 语义全部可检出**：
  - 比对入口：`internal/conformance/runner.go:777` 先用 `runV2Sample(inputDir, v2GoldenDir(opts, v2GoldenPresentationX6))`
    产出 v2 样本（`runV2Sample` 以 `compile.PipelineV2` 编译，`:1303`），`:791` 执行
    `backendSample.compare("frontend.ir.yaml")`，`:794/:796` 是 `x6.frontend_projection` 的报错与 `recordPass`；
    常量 `v2GoldenPresentationX6 = "conformance-presentation-x6"`（`:1246`）。
  - golden：`internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.yaml`
    （91 行）内 compose 列 `type: compose` + `format: '{name} · {tier}'` + `parts: [name, tier]` + `cell_expr`；
    `emphasis: primary` / `emphasis: secondary`；`name` 列 label 为「客户名称」（覆盖 BIR 的「名称」）；
    表单字段序 `[tier, name]`（PS 序）；`blocks: [{id: main, type: field-group, fields: [tier, name]}]`。
  - 收窄佐证：同一 golden 的 `pending:` 只剩 `ps:interaction` / `ps:overlay` 两项（原 7 项）。
- **登记日期**：2026-10-12
- **来源**：`docs/planning/integrate-sc-mini/reports/R11-presentation-gamma.md`
- **性质（关闭前）**：**载体缺失**，不是「未接线」。与 GAP-009（缺一道校验）不同——这条是
  **IR 里根本没有能放这个东西的字段**。**载体已由 `tir2.PageCol` / `tir2.Page` 补齐，故本条关闭。**

### 事实（实测）

`x6.frontend_projection` 的 v1 golden（`conformance/extensions/presentation.x6/expected/frontend.ir.yaml`）
携带 5 类 PS 语义：

| PS 语义 | golden 中的证据 | v2 载体 |
|---|---|---|
| compose 列 | `type: compose` + `format: '{name} · {tier}'` + `parts: [name, tier]` + `cell_expr: row.name + ' · ' + row.tier` | ❌ `tir2.PageCol` 只有 `Name/Label/Type` |
| emphasis | `emphasis: primary` / `emphasis: secondary` | ❌ `internal/tir2/` 全树零命中 |
| label 覆盖 | `name` 列 label 由 BIR 的「名称」改为「客户名称」 | ⚠️ `PageCol.Label` 字段在，但 `lowerFrontend` 只从 BIR 填，PS 无覆盖路径 |
| 表单字段顺序 | `fields: [tier, name]`（PS 声明序，非 BIR 序） | ⚠️ `Page.Fields` 是有序切片，但无人按 PS 重排 |
| blocks | `blocks: [{id: main, type: field-group, fields: [tier, name]}]` | ❌ `tir2.Page` 无 `Blocks` 字段 |

**该断言因此保留在 v1**（`internal/conformance/runner.go` 的 `x6.frontend_projection`），
代码注释已写明「切到 v2 会拿一个完全不谈 PS 的 golden 去比对一个从不读 PS 的编译器——
绿，且空」。

### 当前后果

- v2 侧对上述 5 类语义**零断言**。v1 在位期间由 v1 断言兜住；v1 删除后这 5 类语义
  在 conformance 层**完全没有闸门**。
- `internal/lower/lower.go` 的 PS pending 清单已按能力拆为 7 项
  （`ps:blocks` / `ps:compose` / `ps:emphasis` / `ps:form-order` / `ps:interaction` /
  `ps:label` / `ps:overlay`），且经探针锁定 **frontend/backend 非对称**
  （`ps:` 只进 `Frontend.Pending`；backend 出现 `ps:` 项即为伪 pending）。
  ⇒ **本缺口在 lower 层是显式登记的**，不是隐形缺失。

### 🔴 补齐的前置条件

1. `tir2.PageCol` 增 `Emphasis` / `Format` / `Parts` / `CellExpr`，
   `tir2.Page` 增 `Blocks`（4 个字段，`compose` 的 kind 需能表达）。
2. 写 **tir2 版**的 PS 投影。⚠️ **不能复用 `presentation.Project`**：
   其签名为 `func Project(frontend *tir.FrontendIR, spec *Spec)`，吃 v1 的
   `*tir.FrontendIR`，与 `*tir2.Frontend` **类型不兼容，照搬编译不过**。
   （此点修正了 R9 报告 §2 表格里「α 改动最小」的误判。）
3. 前端模板消费：`templates/vue.v2/` 对 `emphasis` / `cell_expr` / `compose` /
   `blocks` **当前零命中**。
4. `runV2` 接入 `LoadFromDir`。

### 关闭判据

`x6.frontend_projection` 切到 v2 golden，且该 golden 中可检出 compose / emphasis /
label 覆盖 / 表单顺序 / blocks **全部 5 类**语义；`internal/lower` 的 7 项 PS pending
相应减少，且精确集合断言同步更新。

> ✅ **关闭判据已满足（2026-10-18）**：`x6.frontend_projection` 已切 v2 golden 且 5 类语义可在
> 该 golden 中检出（见本条目「状态」）；frontend pending 的**精确集合断言**已同步收窄为
> `ps:interaction` / `ps:overlay`（`internal/compile/v2_ir_test.go:162`、
> `internal/conformance/v2_conformance_golden_test.go:185`；个别样例另含 `ps:label`，
> 见同两文件的 `:179` / `:195`）。上方「事实」表的「v2 载体」一列（全为 ❌/⚠️）是关闭前记录。

---

## GAP-012：v2 的 DP L2 读形状是「输入契约基线」，v1 是「PS 授予并集」——两者语义不同，不是新旧实现

- **状态**：✅ **已解决**（2026-10-12，owner 裁决后由 R12 接线完成）
  - **裁决**：v2 的 L2 **取「PS 授予并集」（窄）**。核心准则：**BIR 是业务基石，PS 是产品设计；
    PS 决定页面呈现什么，也就是由需求决定 API 应该返回什么。**
  - **实装**：`projection.DeriveV2FromPS` + `runV2` 接线（提交 `a2362ed` / `86b87c3`）。
    无 PS 时回退 `projection.DeriveV2`（宽基线），对应 sc-mini
    *"an API surface that outlives its screens keeps its shape"*。
  - ⚠️ **下方「事实」一节的 v1/v2 对比表是裁决前的记录，保留供追溯**；
    其中「语义不同，不是新旧实现」的早期结论**已被上述裁决取代**：
    现在 v2 采用的就是 v1 那套「授予并集」语义。
  - ⚠️ 语义差异**仍然存在**（v1 `[name,tier]` vs v2 `[id,name,tier,created_at,updated_at]`），
    但**不再是待裁决项** —— 它是「有无 PS 声明」两种情况的预期差别。
- **登记日期**：2026-10-12
- **来源**：`docs/planning/integrate-sc-mini/reports/R11-presentation-gamma.md`

### 事实（实测产物对比）

同一个输入（`presentation.x6/input`），v1 与 v2 的 `data.projection.yaml` L2：

| | L2 `list_keys` | 语义来源 |
|---|---|---|
| **v1** | `[name, tier]` | **PS 视图授予的并集**（窄）。`internal/projection/entities.go:220-223` 明写「L2 由 L1 派生，**不是**实体全字段 —— 否则答案就从『页面要什么』变成『API 返回什么』」 |
| **v2** | `[id, name, tier, created_at, updated_at]` | **输入契约基线**（宽）。`internal/projection/baseline.go:42` `DeriveV2`，其注释明写「v2 管线尚未消费 PS，所以读契约是 lowering 一直在服务的同一个显式基线」 |

v2 产物另有 `views: []`（空），正是因为它没有 PS 可授予。

### 🔴 为什么这条必须单独登记

**这两者不能互相比对，也不能说「v2 实现了 v1 的 DP」。** 它们是两套读形状策略，
不是同一物的两个版本。R9 报告 §1.3 已给出同一结论；本批把它升级为具名条目，
是因为它决定了 `x6.data_projection` 这个断言点**到底在断言什么**。

⇒ 现在的做法：该断言点已切到 v2 golden
（`v2ir/conformance-presentation-x6/data.projection.yaml`），
但**代码注释明确声明该 golden 断言的是「v2 实际发出的基线形状 + auth_trimmed 裁剪」，
不是「复现 v1 的 L2」**。`views: []` 出现在 golden 里是**分叉的证据**，不是 golden 的遗漏。

**丢失的断言**：v1 曾证明「PS 视图的授予集能到达 L2」。v2 下**无法提供任何等价证明**，
因为该映射尚不存在。

### 当前后果

- 若将来有人把 v2 的 L2 当成 v1 L2 的「宽版等价物」来依赖，会得到一个**静默的过度返回**：
  v2 会返回 `id` / `created_at` / `updated_at`，而按 PS 语义这些键本不该出现在列表响应里。
- conformance 层现在**锁住了** v2 的基线形状，因此这个行为是**被记录的**而非隐形的；
  但**没有任何断言说它不该是这样**。

### 补齐的前置条件

1. 先裁决：**L2 到底取 PS 授予并集，还是取输入契约基线？** 这是 owner 的语义决策，
   不是实现细节。两条路都有代价：取 PS 并集需要 PS 进 v2（GAP-011 的前置）；
   取基线则需**明确接受**「列表响应包含页面用不到的键」。
2. 若裁决取 PS 并集 ⇒ 需要 GAP-011 的载体 + 一份 tir2 版投影接线。
3. 若裁决取基线 ⇒ 应补一条**显式断言**说明这是有意的，并在 PS 视图要求窄于基线时
   指明差异从何处观察。

### 关闭判据

owner 裁决落地，且 `x6.data_projection` 的断言**名字与内容一致**
（若最终确认基线为正确语义，则断言应改名或在注释中把「基线」写进断言契约，
避免下一个维护者误以为它在验证 PS 授予语义）。

---

## GAP-013：10 个 `x6.negative.*` 负例是 v1 PS 闸门，v2 下无被测对象

- **状态**：✅ **已关闭**（2026-10-18，代码复核）。10 个负例**已跑在 v2 上并断言具体诊断码**：
  - 驱动：`internal/conformance/runner.go:921` `runPresentationNegativeCases`；每个用例以
    `compile.Options{Pipeline: compile.PipelineV2}` 编译（`:963`），**不是** `LowerOnly`。
  - 断言：`:922-934` 的 `cases := []struct{ name, code string }` 逐例给出**具体码**
    （`PRES-001` / `PRES-002` / `PRES-003`），`:970` 用 `hasDiagnosticCode(diagnostics, tc.code)`
    要求「error 严重度 + 该码存在」，随后 `runInvalidInputNoPublish` 另断言**不发布产物**。
  - 反证：`:900-919` 的注释明确写着「⛔ NOT DONE, DELIBERATELY」——**没有**改写成「v2 无诊断」。
- **残余（不是本条缺口，随码族附带）**：`restricted-field` 在 v2 报 `PRES-002`，v1 时代报
  `PRES-PROJ-001`（`:882` 的对照表、`:920` 的「residual PRES-PROJ-001 code-family mismatch」）。
  ⇒ 该用例的**期望码已按 v2 更新**（`:930`）；「v2 是否该复用 `PRES-PROJ-001` 号位」未裁，
  按 GAP-013 残余保留，不影响「负例在 v2 上有被测对象」这一结论。
- **登记日期**：2026-10-12
- **来源**：`docs/planning/integrate-sc-mini/reports/R11-presentation-gamma.md`

### 事实（10/10 实测）

10 个负例期望码全是 `PRES-*`（`runner.go` 内联表），
在 **v2 下全部 exit 0、零诊断、并发布输出**（101 个文件）。
逐例实测表见 `R11-presentation-gamma.md` §3。

码的来源**全部**是 PS 载入 / 结构校验 / 符号校验
（`spec.go` 的 `KnownFields` + `validateStructure` + `Project`，
以及 `projection.Derive` 的授权裁剪），**没有一条来自渲染期**
⇒ v2 连读都不读，自然全静默。

### 当前处置（本批已做）

**保留在 v1，不改写、不删除、不进 `excluded:`。** 三种「看起来合理」的做法都做了评估，
只有一种站得住：

| 做法 | 判定 | 理由 |
|---|---|---|
| 改写成「断言 v2 不报错」 | ⛔ **绝不做** | 这正是本仓库已付出过代价的「闸门变绿但变空」。断言「无诊断」对一个**本就该被拒绝**的输入，会让**一个把 PS 校验器整个删掉的编译器**通过全部 10 例，而 suite 报告比前一天多 10 个检查 |
| 移入 `manifest.yaml` 的 `excluded:` | ⛔ **无效** | **该键是死 YAML**：`extensionManifest`（`internal/conformance/negativepatch.go:132-135`）只声明 `extension` 与 `tests`；全树无 `yaml:"excluded"` 结构体标签。且这 10 例是 Go 内联字面量表，**不由 manifest 驱动**。写进去只会被下个维护者误读为「已登记的显式豁免」 |
| **保留为红**（v1 删除后自然变红） | ✅ **当前采用** | 今日它们是**真的绿且真的在拦**（v1 闸门在位）。删 v1 的那一刻它们变红，是**正确信号**，不是待掩盖的缺陷 |

### 🔴 补齐的前置条件

v1 删除（B 批）时二选一，**且必须显式**：
1. 把 `PRES-001/002/003` / `PRES-PROJ-001/002` 接入 v2 的 PS 载入与投影，
   使 10 个负例在 v2 下重新变红；或
2. 迁到一个**真正生效**的排除机制。⚠️ 若仍想用 `excluded:`，
   **必须先让 `extensionManifest` 真正解析它**，否则又是一条只给人看的登记。

### 关闭判据

10 个负例在 v2 下**重新变红**（码逐个核对），或 `excluded:` 已被证明生效
（判据：把一个**已知应被排除**的 id 填进去，计数确实变化）。
⚛️ 在此之前，**任何人不得以「让 B 批变绿」为由改写这 10 例的断言**。

> ✅ **关闭判据已满足（2026-10-18）**：第 1 条路径达成——10 例在 v2 下逐例变红、码逐个核对
> （见本条目「状态」）。上方「当前处置（本批已做）」是 2026-10-12 的记录（当时 v1 仍在位），
> 其「保留为红、v1 删除后自然变红」的结论已被本批取代；且 10 例**未**被改写成「v2 无诊断」，
> 符合该节禁令。

---

## GAP-014：🔴 即便 S6a 全部完成，`presentation.x6` 的 6 个 `generated_target` 断言仍无 v2 等价物

- **状态**：open（**已登记，不阻断**；但这是**排期陷阱**，必须让 owner 知情）
- **🔁 复核（2026-10-18，代码）**：**前提已变，本轮不关闭**。
  - 那 6 个 `generated_target` 条目**已从 manifest 删除**：`conformance/extensions/presentation.x6/manifest.yaml:22-24`
    原文「The 6 `generated_target` entries were REMOVED earlier (GAP-014): `testTypeGeneratedTarget`
    has no consumer in the runner, so they never produced a check.」⇒ 本条担心的
    「manifest 写着 pass、Go 侧断言被删」这一形式**已不存在**（现在是 manifest 侧也没了）。
  - PS→v2 的覆盖现在落在两处：`internal/conformance/presentation_x6_ps_independence_test.go:56`
    的 `TestPresentationX6V2ReadsPS`（同一输入 with / without `presentation.yaml` 两次编译，
    断言 frontend **必须不同**，是突变式对照），以及已关闭的 GAP-011 那条
    `x6.frontend_projection`（比 v2 golden，且 golden 内含 compose/emphasis/label 覆盖/表单序/blocks）。
  - ⚠️ **未重核**：原 6 个 id（compose_column / emphasis / form_order / form_groups /
    data_projection.derived / data_projection.backend_crop）是否**逐条**都有等价断言，本轮未逐条对表
    ⇒ 因此维持 open，但请按「覆盖清单待核对」读，不要按「闸门消失但账面全绿」读。
- **登记日期**：2026-10-12
- **来源**：`docs/planning/integrate-sc-mini/reports/R11-presentation-gamma.md`
  （核实自 `docs/planning/integrate-sc-mini/tasks/S6a-presentation-interaction.md`）

### 事实

S6a 是「PS 接入 v2」的规划批次，天然被当作 GAP-011 的关闭手段。但**核对 S6a 的
任务书原文后，这个假设不成立**：

S6a 的 PS 增量是 **interact / layout / blocks**（三批代码：
interact → layout → blocks），
**不含 compose / emphasis / label 覆盖**。

而 `presentation.x6/manifest.yaml` 声明的 **6 个 `generated_target`** 断言恰好是：

| manifest id | 依赖的 PS 语义 | S6a 是否覆盖 |
|---|---|---|
| `presentation.compose_column` | compose（format/parts/cell_expr） | ❌ 不含 |
| `presentation.emphasis` | emphasis + label 覆盖 | ❌ 不含 |
| `presentation.form_order` | 表单字段重排 | ⚠️ 部分（layout 批次可能触及，但任务书未列 form-order） |
| `presentation.form_groups` | blocks | ✅ blocks 批次 |
| `data_projection.derived` | PS 授予并集 → L2 | ⚠️ **已由 R12 接线实现**（`DeriveV2FromPS`），但 v1 侧断言仍指向 v1 golden ⇒ B-3 删 v1 时需回填 |
| `data_projection.backend_crop` | field-security 裁剪 | ✅ 已由本批切 v2 golden 覆盖 |

⇒ **S6a 全做完，这 6 个断言里仍有 3 个（compose / emphasis / data_projection.derived）
在 v2 侧无等价物。** 换言之，**「等 S6a 就能关掉 GAP-011」是一个会误导排期的假设。**

### 当前后果

- 若 B-3（删 v1）以「S6a 会接手」为前提推进，删除 v1 的那一刻
  compose / emphasis / PS→L2 授予**三处语义将无任何闸门**，且**不会变红**——
  因为它们的 manifest 条目是 `status: pass`，删除的是 Go 侧断言，不是 manifest 条目。
  ⇒ **这是本项目最危险的那种形态：闸门消失但账面全绿。**
- 这也是本批**不删除** `x6.frontend_projection` 的第二个理由
  （第一个理由是它今天真的绿且真的在拦）。

### 🔴 补齐的前置条件

S6a 之外**另开一个批次**，范围至少含 compose / emphasis / label 覆盖，
并与 GAP-012 的结论挂钩（owner 已裁决「L2 取 PS 授予并集」，R12 已实装）。S6a 的三批代码与人审门**不能覆盖它**。

### 关闭判据

存在一个**已合入**的批次，其 golden 中可检出 compose 与 emphasis；
且该批次在 B-3 删 v1 之前完成，或 v1 删除被显式推迟到它完成之后。
⚛️ 关闭本条**不能**以「S6a 已完成」为理由。
