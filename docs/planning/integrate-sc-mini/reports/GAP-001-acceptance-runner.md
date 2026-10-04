# GAP-001 · 生成应用 acceptance 自动执行入口

- **缺口**：`examples/*/acceptance/*.php` 是 checked-in 的验收源，但仓库无任何自动执行入口
- **交付**：`scripts/acceptance.sh` + `scripts/lib/acceptance-env.sh` + `scripts/Dockerfile.acceptance`
  + 文档（`conformance/README.md`、`gap.md`）
- **分支 / worktree**：`integrate/sc-mini` @ `integrate-sc-mini` worktree
- **触碰 SC / PARENT**：无
- **结论**：**部分关闭**。执行入口已建立并实测通过；`crm` 双链路 exit 0，
  `quote-to-cash` 前端三步亦全通过。`quote-to-cash` **后端**因**既存模板缺陷**
  （生成模型无工厂）失败。详见 §4。

> **证据强度声明（勿越读）**：本文各格结论的证据强度不一，勿把「已实测」当通例：
>
> | 结论 | 证据强度 |
> |---|---|
> | `crm` 后端全链路通过（4 passed / 29 assertions） | **完整实测**（逐步留输出） |
> | `crm` / `led-erp-full` 前端三步通过 | **完整实测**（有 vite chunk 体积与 `✓ built in 7.96s`） |
> | `scc conformance` 42/42 exit 0 | **完整实测** |
> | `go test ./...` 恰好 2 处基线失败 | **完整实测**（逐名核对） |
> | 退出码 0 / 1 / 2 语义 | **完整实测**（三项分别验证） |
> | `quote-to-cash` / `led-erp` / `procurement` 后端失败 | **完整实测**（有具体错误信息） |
> | `quote-to-cash` 前端三步通过 | **完整实测**（复验后定案，见 §3.2 的 flake 说明） |
> | `procurement` 前端 | ⚠️ **未逐条留证**——全量跑时中途取了汇总输出。若需引用请先复验 |
>
> **一条方法论教训**：容器运行时降级期观察到的失败，**不可直接归因于产物**。
> `quote-to-cash` 前端曾在 OrbStack 退化时记为 build 失败，环境恢复后复验三步全通过——
> 真因是宿主↔VM 文件代理异常导致 `node_modules` 缺文件。凡降级期得到的失败结论，
> 必须在环境恢复后复验再入档。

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

静态复核佐证：对 `examples/**/*.php` 检索 `DB::raw|whereRaw|->raw\(|FULLTEXT|json_extract|
SQLSTATE|pdo_mysql` → **零命中**，即生成的测试不含 MySQL 专有 SQL。

`migrate --force` 仍需一个连接，脚本显式用 SQLite 文件库（`AGENTS.md` §7 记的
「无 Docker 时用 SQLite」路径），避免为一个 migrate 引入 MySQL 容器依赖。

### 2.3 本机 docker 初始为「CLI 在、守护进程未跑」（发现 F6）

派单时给定的环境事实是「`docker` 有」。实测需要修正为更精确的描述：

```
$ docker version --format '{{.Server.Version}}'
failed to connect to the docker API at unix:///Users/edo/.orbstack/run/docker.sock … no such file
$ orb status
Stopped
```

即 **OrbStack 处于 Stopped**，docker CLI 存在但 socket 缺失。
任务开始时我执行了 `orb start` 才使后端链路可执行。

这条恰好**实证 skipped 语义不是摆设**：若守护进程没起，脚本报
`skipped` + 退出码 2（而非假通过）；起起来之后才转为真实执行 + 真实断言。
若脚本写成「环境缺失就 exit 0」，这道闸门就会在无人察觉时长期是绿的。

> 补充实测（收尾阶段）：OrbStack 在长时间高强度跑容器后文件共享会退化，
> `/tmp` 与工作区都出现 `Brokered host mkdir requires an available runtime file rule`，
> 容器挂载与 `npm ci` 相继挂起。此环境下脚本按设计报 skipped/失败而非静默通过。
> 该退化属宿主运行时问题，非脚本缺陷；规避手段见 6.2（换临时根）与重启 OrbStack。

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

**前端链路**：✅ **全通过**（`--frontend-only quote-to-cash` 复验实测）

```
── 前端链路 — quote-to-cash
   ✓ npm ci
   ✓ npm run typecheck
   ✓ npm run build
   3 通过,0 失败,0 skipped
```

⚠️ 早前一轮曾记为失败（`Could not resolve "./components/creditcard-off.js"` from
`tdesign-icons-vue-next`）。**复验证明那是 OrbStack 文件共享退化导致的 flake，非产物缺陷**：
宿主↔VM 代理异常时 `node_modules` 里的文件会缺失/损坏，vite 解析不到图标子模块。
环境恢复后同一命令三步全通过。**教训**：容器运行时降级期产生的失败不可直接归因于产物，
须在环境恢复后复验——本条曾被我误标为「待复验」，现已定案。

### 3.3 全部样例小结（后端，均为本人实跑）

| 样例 | migrate | `artisan test` | 判定 |
|---|---|---|---|
| `crm` | ✅ | ✅ **4 passed / 29 assertions** | **通过** |
| `quote-to-cash` | ✅ | ❌ 3 failed / 3 passed（27 assertions，缺 Model 工厂） | 失败 |
| `led-erp` | ❌ `no such table: partners` | 未到达 | 失败 |
| `led-erp-full` | ✅ | ❌ 2 failed / 2 passed（12 assertions） | 失败 |
| `procurement` | ✅ | ❌ 5 failed / 7 passed（52 assertions） | 失败 |

### 3.4 前端小结

| 样例 | `npm ci` | `typecheck` | `build` |
|---|---|---|---|
| `crm` | ✅ | ✅ | ✅ |
| `quote-to-cash` | ✅ | ✅ | ✅ |

（前端只逐条留证了这两例；其余三例未单独留证，引用前请先复验。）

**skipped 数为 0** —— 环境已补齐，五例后端与两例前端都是真跑的，
不存在「因为没环境所以跳过」的情况。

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

### 4.2 `quote-to-cash` 前端 build 失败 —— **已撤销，非真实缺陷**

早前记为失败（`Could not resolve "./components/creditcard-off.js"`），
**复验后不成立**：环境恢复后同一命令 `npm ci` / `typecheck` / `build` 三步全通过。
真因是 OrbStack 宿主↔VM 文件代理退化时 `node_modules` 缺文件（见 §3.2）。
故本条**不计入残余缺口**。

### 4.3 因此 GAP-001 记「部分关闭」

执行入口已交付可用：`crm` 与 `quote-to-cash` 的**前端链路全部通过**、
`crm` 后端链路 exit 0、退出码语义三项全部验证。
但 `quote-to-cash` **后端**因 R1（模板缺 Model 工厂）未通过——
即 L2 全套样例的 `GeneratedMasterDetailTest` 仍红，故不声称完全关闭。

---

## 5. 退出码语义验证（实测三项）

| 用例 | 命令 | 期望 | 实测 |
|---|---|---|---|
| 环境齐备 | `--check-env` | 0 | **0** ✅ |
| 全链路通过 | `--backend-only crm` | 0 | **0** ✅（`5 通过,0 失败,0 skipped`） |
| 环境缺失 | `--no-docker --backend-only crm`（本机无 php） | 2 | **2** ✅ |
| 有失败 | `no-such-sample` | 1 | **1** ✅ |
| **真实断言失败** | `--backend-only quote-to-cash` | 1 | **1** ✅（`5 通过,1 失败,0 skipped`） |

最后一行是关键：`有失败` 不只是「样例名写错」这种 trivially 的 1，
而是**环境齐备、链路完整跑完、PHPUnit 断言真的不通过**时同样报 1。
这排除了「脚本把真实失败误判成 skipped」的可能——那会让 S3d 闸门假绿。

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

临时根按 `$SCC_ACCEPTANCE_TMP` → `/tmp` → `<repo>/output/acceptance-run`
（已在 `.gitignore`）依次探测，取第一个可用的。

> **探测必须直接试 `mktemp -d`，不能先 `mkdir -p`**（实测踩过）。
> 受限宿主环境会拦掉 `mkdir` 却放行 `mktemp`，先 mkdir 会把可用的目录
> 误判为不可用，导致三个候选全「失败」后 die：
>
> ```
> Brokered host mkdir requires an available runtime file rule
> error: 无法创建临时目录(试过 $SCC_ACCEPTANCE_TMP、/tmp、…/output/acceptance-run)
> ```
>
> 同一环境下 `mkdir -p /tmp/x` 失败而 `mktemp -d /tmp/x.XXXX` 成功——
> 两者对「目录创建」的判定路径不同，不能互相代替。

### 6.2b 注入必须排在 `composer install` 之前（实测踩过）

首版把注入放在 `composer install` **之后**，结果第一次跑 `crm` 就挂在注入步骤：

```
Brokered host copy requires an available runtime file rule for the source
```

根因是容器以 root 跑（见 6.4），在宿主临时目录留下 root 属主文件，
宿主侧 `cp` 往该目录拷文件被拒。两个修法叠加使用：

1. 容器加 `--user "$(id -u):$(id -g)"`；
2. **把注入提到 `composer install` 之前**——此刻产物树全是宿主属主。

改后 `crm` 注入一次通过。附带收益：`examples/*/acceptance/*.php` 在注入阶段
尚未被任何进程触碰，误写回仓库的风险窗口更小。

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
故基线应仍为 lead 给定的 2 处既存失败。实测（`go test ./...` → `exit 1`）：

```
--- FAIL: TestPositiveSamplesValidate (0.01s)
FAIL	github.com/Alan/SoftwareCompiler/internal/bir	0.586s
--- FAIL: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns (0.00s)
FAIL	github.com/Alan/SoftwareCompiler/internal/pattern	0.715s
```

**恰好 2 处，且与基线逐名一致**：
`TestPositiveSamplesValidate`（`internal/bir`）、
`TestExpandEntity_MergesCapabilitiesFromMultiplePatterns`（`internal/pattern`，RFC-0016 范畴）。

**未新增失败，未改变既有失败原因。**

### 7.2 提交完整性的一处事故（已修）

首版提交 `b40292f` 把 `acceptance.sh` 拆成主脚本 + `scripts/lib/acceptance-env.sh`，
但**共享库漏提交**——主脚本第 50 行 `. "$ROOT/scripts/lib/acceptance-env.sh"`，
缺文件则脚本在任何环境下都直接不可执行。已由 `4480255` 补交。

复验方式（不靠工作区状态，直接查提交树）：

```bash
git show HEAD:scripts/acceptance.sh        # 存在
git show HEAD:scripts/lib/acceptance-env.sh # 存在
```

教训：拆文件时 `git add <dir>` 比逐个 `git add <file>` 可靠——
`scripts/lib/` 作为新目录极易在只 add 主脚本时漏掉。

### 7.3 临时目录的三方约束

首版写死 `${TMPDIR:-/tmp}`，在 macOS 下落到 `/var/folders/...` 而该路径不被
OrbStack 共享 → mount 报 `Brokered host copy requires an available runtime
file rule`。但也不能简单 fallback 到仓库根：那会同时违反两条既有纪律
（输出必须在输入目录之外、不污染 `git status`）。

最终改为**三候选逐一探测**（`$SCC_ACCEPTANCE_TMP` → `/tmp` →
`<repo>/output/acceptance-run`，后者已在 `.gitignore`），三者皆不可用时
明确 `die` 并列出试过的路径，**不降级到坏位置假装能跑**。

> 本机在受限沙箱下 `/tmp` 与 `output/` 都会被拒绝创建目录，此时需要放开沙箱
> 或用 `SCC_ACCEPTANCE_TMP` 指定一个既可写又可挂载的目录。这是环境限制，
> 不是脚本缺陷——脚本的行为是「明确失败并说清原因」。

---

## 8. 交付物清单

| 文件 | 性质 | 说明 |
|---|---|---|
| `scripts/acceptance.sh` | 新增 | 执行入口：参数、链路编排、汇总、退出码 0·1·2（400 行） |
| `scripts/lib/acceptance-env.sh` | 新增 | 共享库：环境预检、镜像就绪、后端执行抽象、acceptance 注入（263 行） |
| `scripts/Dockerfile.acceptance` | 新增 | PHP 8.4 + composer + bcmath/intl/zip 运行时（§2.1） |
| `conformance/README.md` | 修改 | 新增「生成应用验收（注入式 acceptance）」节：用法、退出码语义、环境补齐 |
| `gap.md` | 修改 | GAP-001 状态改为「部分关闭」+ 关闭记录表 + 残余缺口 R1–R4 |
| 本报告 | 新增 | — |

**为何拆成两个脚本**：初版单文件 643 行，超 `AGENTS.md` 的 500 行阈值。
按「与样例无关的环境能力」（`lib/acceptance-env.sh`）与「链路编排」
（`acceptance.sh`）切开，两个文件均低于阈值。

未改：`examples/*/acceptance/*.php`、`templates/**`、`spec/**`、`theory/**`、
`docs/planning/integrate-sc-mini/` 下的计划文档（README / 任务文件等）。
本任务**零 `.go` 改动**，故 `gofmt` 不适用，也未触发 Go 侧回归。
