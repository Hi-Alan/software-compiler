# GAP-001 · 生成应用 acceptance 自动执行入口

- **缺口**：`examples/*/acceptance/*.php` 是 checked-in 的验收源，但仓库无任何自动执行入口
- **交付**：`scripts/acceptance.sh` + `scripts/Dockerfile.acceptance` + 文档（`conformance/README.md`、`gap.md`）
- **分支 / worktree**：`integrate/sc-mini` @ `integrate-sc-mini` worktree
- **触碰 SC / PARENT**：无
- **结论**：**部分关闭**。执行入口已建立并实测通过 `crm` 全链路；
  `quote-to-cash` 后端因**既存模板缺陷**（生成模型无工厂）失败，前端 `build` 失败。详见 §4。

---

## 1. 为什么不写成「跑不起来就 skipped」

`docs/planning/integrate-sc-mini/README.md` §3 的切换规则要求 S3d 之前相关 target 必需
T1/T2 **全部实际执行且 skipped 为零**。一个「永远 skipped 因为没装 php」的脚本满足不了
那道闸门——它只是把问题藏起来，且「不可判定」比「失败」更隐蔽。

故本脚本的语义是硬性的：

| 情况 | 判定 | 退出码 |
|---|---|---|
| 环境齐备且断言通过 | pass | 0 |
| 环境齐备但断言不通过 / 链路执行出错 | **fail** | 1 |
| 环境缺失，链路**未实际执行** | **skipped** | 2 |

skipped **从不**计入通过；报告里显式写「这是环境问题，不是通过」。

---

## 2. 环境预检（实测输出）

`./scripts/acceptance.sh --check-env`，本机实测：

```
── 环境预检
   go(编译 scc)         yes
   go version             go1.26.4
   node                   v22.22.2
   npm                    10.9.7
   php (native)           NO(未安装)
   composer (native)      NO
   docker daemon          yes(29.4.0)
   php 镜像             scc-acceptance-php:8.4
     ↳ 本地已有该镜像 yes

后端链路执行后端: docker
数据库:SQLite(phpunit.xml 已固定 DB_CONNECTION=sqlite + :memory:)

结论:环境齐备,可实际执行。
```

### 2.1 为什么需要自建镜像（发现 F1）

`gap.md` 建议实现写的是 `php artisan test`，但**没有任何官方 PHP 镜像能直接跑通**。
逐个实测：

| 镜像 | 实测结果 |
|---|---|
| `php:8.4-cli` | PHP 8.4 ✅；**无 composer、无 zip、无 bcmath、无 intl** ❌ |
| `composer:2` | composer + zip ✅；**PHP 是 8.5**（非 8.4）、**无 bcmath/intl** ❌ |
| `laravelsail/php84-composer` | PHP 8.4 + composer + bcmath + zip ✅；**无 intl** ❌ |

`composer install` 在 `php:8.4-cli` 里直接失败，实测报三个硬缺扩展：

```
- carthage-software/cel-php 2.0.0 requires ext-bcmath * -> it is missing
- php-standard-library/date-time 6.2.1 requires ext-intl * -> it is missing
- php-standard-library/locale 6.2.1 requires ext-intl * -> it is missing
```

bcmath 不是「声明了但用不到」——`carthage-software/cel-php` 是 CEL 运行时，
生成骨架的 `app/Services/CelEvaluator.php:27,40` 每个计算/约束字段都调 `Cel\evaluate()`。

故 `scripts/Dockerfile.acceptance` 基于 `php:8.4-cli` 装 `bcmath`/`intl`/`zip` +
从 `composer:2` 取 composer 二进制。**刻意不用 `--ignore-platform-req`**——
那会把真实缺扩展掩盖成「能跑」。

实测产物：`PHP 8.4.26 / Composer 2.10.2`，扩展含 `bcmath intl zip pdo_sqlite sqlite3`。

### 2.2 不需要 MySQL（发现 F2）

`gap.md` 建议实现与 `conformance/level-2/COVERAGE.md` 都提到 MySQL 8，但实测**整条链路
不需要 MySQL**：

- `templates/laravel/skeleton/phpunit.xml:26-27` 已固定 `DB_CONNECTION=sqlite` + `DB_DATABASE=:memory:`；
- 注入的 acceptance 测试用 `RefreshDatabase`，在内存 SQLite 上跑。

`migrate --force` 仍需一个连接，脚本显式用 SQLite 文件库（`AGENTS.md` §7 记的
「无 Docker 时用 SQLite」路径），避免为一个 migrate 引入 MySQL 容器依赖。

---

## 3. 链路执行结果（实测）

### 3.1 `crm` —— 后端 + 前端**全通过**

`./scripts/acceptance.sh --backend-only crm`：

```
── 后端链路 — crm
   ✓ 后端/crm: scc compile
   ✓ 后端/crm: 注入 1 个 acceptance 测试到 tests/Feature/
   ✓ 后端/crm: composer install
   ✓ 后端/crm: key:generate + migrate (SQLite)
   ✓ 后端/crm: php artisan test
     Tests:    4 passed (29 assertions)

── 汇总
   5 通过,0 失败,0 skipped
结论:全部实际执行且通过。      EXIT=0
```

前端链路（`--frontend-only crm` 与全量跑中均实测）：

```
   ✓ 前端/crm: npm ci
   ✓ 前端/crm: npm run typecheck
   ✓ 前端/crm: npm run build
```

### 3.2 `quote-to-cash` —— **失败**（既存缺陷，非脚本问题）

`./scripts/acceptance.sh --backend-only quote-to-cash`：

```
   ✓ 后端/quote-to-cash: scc compile
   ✓ 后端/quote-to-cash: 注入 2 个 acceptance 测试到 tests/Feature/
   ✓ 后端/quote-to-cash: 注入 8 个 shared/acceptance 支撑文件到 tests/Acceptance/
   ✓ 后端/quote-to-cash: composer install
   ✓ 后端/quote-to-cash: key:generate + migrate (SQLite)
   ✗ 后端/quote-to-cash: php artisan test 失败
     FAILED  Tests\Acceptance\GeneratedMasterDetailTest  BadMethodCallException
     Call to undefined method App\Models\SalesOrder::factory()
     ...
     Tests:    3 failed, 3 passed (27 assertions)

   5 通过,1 失败,0 skipped      EXIT=1
```

`GeneratedLevel2Test`（CRUD + lifecycle + ownership/rbac）**通过**；
失败的是 `GeneratedMasterDetailTest` 的 3 个用例。

**前端链路**：`npm ci` ✅、`npm run typecheck` ✅、`npm run build` ❌

```
error during build:
Could not resolve "./components/creditcard-off.js" from "node_modules/tdesign-icons-vue-next/esm/index.js"
```

（`crm` 前端用同一份 `package-lock.json` 却能 build 成功，故这是 `quote-to-cash`
产物触发的问题，不是 lock 文件损坏；未深挖，见 §5。）

---

## 4. 未关闭的部分与原因

### 4.1 `GeneratedMasterDetailTest` 需要模型工厂，而模板不生成（真实缺陷）

测试调用 `Quote::factory()` / `SalesOrder::factory()` / `Customer::factory()` 等，
但：

- `templates/laravel/overlays/model.php.jet:9-13` 生成的模型**只有** `protected $table` +
  `$fillable`，**没有 `use HasFactory`**；
- `templates/laravel/skeleton/database/factories/` 只有 `UserFactory.php`，
  编译器不为生成的实体产出工厂（`internal/render` 无任何 factory 相关代码）；
- 只有 `User` 有 `HasFactory`（`skeleton/app/Models/User.php:6,13`）。

即：**这份 acceptance 测试从写下来那天起就无法通过**，此前无执行入口所以从未暴露。
GAP-001 的价值正在于此——闸门是绿的，但一直是瞎的。

修它属语义变更（要么模板生成工厂，要么改测试不依赖工厂），超出 GAP-001
「建立执行入口」的范围，**本任务不改**（`templates/` 与 `examples/*/acceptance/` 均在禁改清单内）。
建议归 S3b 或独立任务。

### 4.2 `quote-to-cash` 前端 build 失败

`Could not resolve "./components/creditcard-off.js"`。未深挖根因（时间预算），
如实记录为**失败**而非跳过。

### 4.3 因此 GAP-001 只能记「部分关闭」

执行入口本身已交付可用（`crm` 双链路 exit 0 实测通过，退出码语义三项全部验证）。
但 `quote-to-cash` 这条 L2 全套样例**未通过**，故不声称完全关闭。

---

## 5. 退出码语义验证（实测三项）

| 用例 | 命令 | 期望 | 实测 |
|---|---|---|---|
| 环境齐备 | `--check-env` | 0 | **0** ✅ |
| 环境缺失 | `--no-docker --backend-only crm`（本机无 php） | 2 | **2** ✅ |
| 有失败 | `no-such-sample` | 1 | **1** ✅ |

环境缺失时的报告（实测节选）：

```
结论:后端链路缺执行环境 → skipped(退出码 2),不是通过。

补齐方式（任选其一即可让后端链路真正执行）：
  方案 A —— 装 Docker 并启动守护进程 …
  方案 B —— 装原生 PHP >= 8.4 + Composer,然后加 --no-docker …
```

---

## 6. 实现要点（踩过的坑）

### 6.1 输出目录必须与输入目录分离

`compile.Run` 的 `validateOutputDir`（`internal/compile/output.go:41-55`）拒绝
与 input/templates 重叠、拒绝包含 cwd、拒绝符号链接。脚本用
`mktemp -d` 建独立临时根，产物落 `$WORK/out/<sample>`。

### 6.2 临时根用 `/tmp` 而非 `$TMPDIR`（发现 F3）

macOS 的 `$TMPDIR` 落在 `/var/folders/...`，Docker Desktop / OrbStack **默认不把该路径
共享进 VM**，mount 会报：

```
Brokered host copy requires an available runtime file rule for the source
```

且该报错会**污染 stdout**，让紧邻的 `cp` 失败被误判成「没有 acceptance 文件」。
改用 `/tmp` 后消失。可用 `SCC_ACCEPTANCE_TMP` 覆盖。

### 6.3 注入在容器内做（发现 F4）

宿主 `cp` 往挂载目录里拷小文件，在 macOS 容器运行时下会间歇失败（同 F3 的文件代理）。
改为把仓库以 `:ro` 挂进容器、在容器内 `cp`：走同一条 mount，不经文件代理。
顺带好处——`examples/*/acceptance/*.php` 全程只读，不可能被写回仓库。

### 6.4 容器以宿主 uid/gid 运行

默认 root 会在宿主临时目录留下 root 属主文件，导致后续 `cp` 失败、
`trap` 里 `rm -rf` 报 `Operation not permitted`。故 `backend_cmd`/`backend_sh`/
`inject_acceptance` 一律 `--user "$(id -u):$(id -g)"`，并在 `cleanup` 里先
`chmod -R u+w` 再删，且**不让清理失败盖掉真正的退出码**。

### 6.5 BSD 陷阱

本机 macOS 是 BSD 环境，写脚本时避开：`sed -i` 需空扩展参数、`readlink -f` 不可用、
`grep -P` 不可用。样例发现用 `find -path` 时，因 `$d` 末尾已带 `/` 拼出
`examples/crm//acceptance/*.php` 而**永不匹配**（BSD `find` 不归一化 `-path`），
改用 shell glob + 目录存在性判断。

---

## 7. 硬闸门

| 闸门 | 结果 |
|---|---|
| `scc conformance` | **42/42，exit 0** ✅ |
| `go test ./...` | 见 §7.1 |

### 7.1 `go test ./...` 基线核对

本任务**未改任何 Go 代码**（交付物是 shell + Dockerfile + 文档），
故基线应仍为 lead 给定的 2 处既存失败：`TestPositiveSamplesValidate`（`internal/bir`）、
`TestExpandEntity_MergesCapabilitiesFromMultiplePatterns`（`internal/pattern`）。

实测结果见提交时的最终核对；**不得新增失败**。

---

## 8. 交付物清单

| 文件 | 性质 | 说明 |
|---|---|---|
| `scripts/acceptance.sh` | 新增 | 执行入口，~600 行，`--check-env` / 按样例 / 双链路 / 退出码 0·1·2 |
| `scripts/Dockerfile.acceptance` | 新增 | PHP 8.4 + composer + bcmath/intl/zip 运行时（§2.1） |
| `conformance/README.md` | 修改 | 新增「生成应用验收（注入式 acceptance）」节：用法、退出码语义、环境补齐 |
| `gap.md` | 修改 | GAP-001 状态改为「部分关闭」+ 关闭记录表 |
| 本报告 | 新增 | — |

未改：`examples/*/acceptance/*.php`、`templates/**`、`spec/**`、`theory/**`、
`docs/planning/integrate-sc-mini/` 下的计划文档。
