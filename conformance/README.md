# Conformance Test Suite

> **Status:** Executable companion suite for `0.3.0-rc.1`（与根目录 `conformance.yaml` 一致）
> **Spec:** [spec/07-conformance.md](../spec/07-conformance.md)

本目录是 BM Spec 一致性测试套件的载体。规范文档说人话，**golden 测试才是仲裁者**（[theory/BM-SPEC.md §4.2](../theory/BM-SPEC.md)）。

## 目录结构

```
conformance/
├── README.md
├── level-1/
│   ├── quote-to-cash/          # L1 正例与 IR golden（可执行）
│   │   ├── input/business.ir.yaml
│   │   └── expected/
│   ├── negative/               # L1 反例与结构化 diagnostics
│   └── warnings/               # L1 可继续编译的 warning 案例
├── level-2/
│   ├── quote-to-cash/           # L2 positive + IR goldens
│   ├── negative/                # L2 diagnostic/no-publish cases
│   └── COVERAGE.md
├── extensions/
│   └── presentation.x6/         # independent Presentation v0.1 suite
└── level-3/
    └── quote-to-cash/
        └── manifest.yaml
```

Level 1/2 核心覆盖正反例、Capability/Target IR golden、诊断、provenance、no-publish 与确定性。Presentation 不计入核心检查数，只通过扩展 ID `presentation.x6` 显式执行。逐条规范映射见 [Level 1 Coverage](level-1/COVERAGE.md) 与 [Level 2 Coverage](level-2/COVERAGE.md)。

Quote-to-Cash 三层制品见 [examples/quote-to-cash/](../examples/quote-to-cash/README.md)：

| 文件 | 角色 |
|------|------|
| `business.model.yaml` | Business Model 语义参考 |
| `business.ir.yaml` | L1 可编译 BIR |
| `business.ir.normalized.yaml` | L2 七元组规范化 BIR |

## 运行 Level 1 / Level 2

```bash
# 推荐：执行正例、负例、warning、全部 golden 与完整编译确定性
go run ./cmd/scc conformance
go run ./cmd/scc conformance --level 1
go run ./cmd/scc conformance --level all
go run ./cmd/scc conformance --level all --extension presentation.x6

# 开发者回归
go test ./internal/conformance ./internal/compile -v
```

## 测试类型

| 类型 | Level 1 状态 | 说明 |
|------|-------------|------|
| Well-formedness | 正例 `diagnostics.json` + `negative/*` | 期望 error/warning 集合 |
| Normalize | `business.ir.normalized.yaml` | 缺省补全与规范化快照 |
| Projection | `backend.ir.yaml`, `frontend.ir.yaml` | Lower 后 Target IR 快照 |
| Expansion | `capability.ir.yaml` | `crud` Expand 快照 |
| Determinism | executable | 同一输入两次完整编译产物等价 |
| `generated_target` | manifest 声明 | 产物对 golden，声明式描述，检查由 runner 直接断言 |
| `negative` | `negative/*/input/` 目录 | 独立 fixture 目录，保留不删 |
| `negative_patch` | manifest 声明 | 基础样例 + 结构化补丁，见下节 |

## `negative_patch`：基础样例 + 补丁

`negative` 类型需要为每个反例复制一份完整的样例目录。样例一旦变大（十几个字段、
多层关系），复制出来的副本就会与正例脱节——正例改了字段，副本没跟着改，反例仍在
测一份没人再维护的输入。`negative_patch` 只声明**差异**：基础样例仍是正例用的那份，
补丁在内存里施加到副本上。

```yaml
- id: data_projection.pres_proj_001
  type: negative_patch
  base: input                 # 相对 manifest 所在目录
  patches:
    - file: presentation.yaml # business.ir.yaml 或 presentation.yaml
      op: add                 # add | replace | remove
      path: /views/-          # JSON Pointer（RFC 6901）
      value:
        id: customer.form.restricted
        entity: Customer
        kind: form
        fields: [name, ssn]
  expect_codes: [PRES-PROJ-001]
  expect_no_publish: true
```

要点：

- **`op` 是闭集**：`add` / `replace` / `remove`。写别的值直接报 manifest 错误，不会被静默忽略。
- **`path` 用 JSON Pointer**，不用 `sed` 正则。样例里插一行字段不会让补丁失去锚点。
- **按文件分组、组内按声明顺序施加**；补丁只改动目标节点，注释和未触及的键原样保留。
- **`expect_codes` 是包含关系**，不是全等：额外诊断不算失败。
- **`expect_no_publish: true`** 断言编译失败时没有写出产物目录。
- 编译产物写到临时目录，与样例副本不重叠——否则 `compile.Run` 的输出目录安全检查会
  抢先失败，把要测的诊断码掩盖成一条安全错误。

## 闭集覆盖

`internal/conformance.CheckClosedSetCoverage` 断言一个闭集的每个取值都会改变产物：
与基础样例不同，且与同集其他取值不同。它要抓的是**声明了但不起作用的取值**——编译器
接受它，下游却无法区分它和邻居：

```go
conformance.CheckClosedSetCoverage(baseDir, templatesDir, conformance.ClosedSet{
    Name:   "column-label",
    Values: []any{"客户名称", "客户", "名称"},
    Inject: func(value any) ([]conformance.Patch, error) { /* 注入该取值 */ },
})
```

后续任务引入新闭集时注册到自己的检查里。与 `negative_patch` 的区别：这里的基础样例
**必须仍能编译**，比的是产物差异而不是诊断码。

## 生成应用验收（注入式 acceptance）

本目录的一致性套件只验证**编译器产物**，不验证**产物能否真的跑起来**。
后者由注入式 acceptance 覆盖：把 `examples/<sample>/acceptance/*.php`
（checked-in 的验收源）注入到**生成产物的** `tests/Feature/`，再 `php artisan test`。

执行入口是 [`scripts/acceptance.sh`](../scripts/acceptance.sh)（GAP-001 的关闭方式）：

```bash
scripts/acceptance.sh --check-env          # 只做工具预检并打印报告
scripts/acceptance.sh                      # 跑全部带 acceptance 的样例
scripts/acceptance.sh crm                  # 只跑 crm（最小样例）
scripts/acceptance.sh crm quote-to-cash    # 跑指定样例
scripts/acceptance.sh --backend-only crm   # 只跑后端链路
scripts/acceptance.sh --frontend-only crm  # 只跑前端链路
scripts/acceptance.sh --keep crm           # 保留临时产物（调试）
```

### 退出码语义（重要）

| 码 | 含义 |
|---|---|
| `0` | 全部实际执行且通过 |
| `1` | 有失败（环境齐备但断言不通过，或链路执行出错） |
| `2` | 有 **skipped**（环境缺失，链路**未实际执行**） |

**skipped 不是通过。** 脚本在依赖缺失时一律报 `skipped` 并以 `2` 退出，
绝不静默通过、也不把跳过记作通过。理由：`docs/planning/integrate-sc-mini/README.md` §3
的切换规则要求 S3d 之前相关 target 必需链路**全部实际执行且 skipped 为零**；
一个「永远 skipped 因为没装 php」的脚本满足不了那道闸门——它只是把问题藏起来。

### 两条链路

| 链路 | 步骤 |
|---|---|
| 后端 | `scc compile` → 注入 acceptance 到 `tests/Feature/`（+ 按需注入 `shared/acceptance/`）→ `composer install` → `php artisan key:generate` → `php artisan migrate --force` → `php artisan test` |
| 前端 | `npm ci` → `npm run typecheck` → `npm run build` |

注入刻意排在 `composer install` **之前**：此刻产物树全是宿主用户属主，
`cp` 不会被容器留下的 root 属主文件挡住（容器以 `--user $(id -u):$(id -g)` 运行）。

注入目标是**产物内**的 `tests/Feature/`，绝不 `cp` 回 `examples/`——
后者是 checked-in 的验收源，被污染就分不清「源」与「产物」。
部分样例（`led-erp-full`）的测试 `use Tests\Acceptance\AcceptanceRunner`，
该 trait 与引擎/方言 checked-in 在 `shared/acceptance/` 但从未被拷进产物，
脚本按需注入（样例用到 `Tests\Acceptance\` 才注入）。

后端走 Docker（默认）或原生 php（`--no-docker`）。容器镜像 `scc-acceptance-php:8.4`
由 `scripts/Dockerfile.acceptance` 构建，脚本在镜像缺失时自动构建。
该镜像自带 PHP 8.4 + composer + `bcmath`/`intl`/`zip`——三个扩展都是
`composer.lock` 锁定依赖的真实要求（`carthage-software/cel-php` 等），
官方镜像各缺一半，故自建而非在脚本里堆 `--ignore-platform-req`。

**数据库不需要 MySQL。** 生成骨架的 `phpunit.xml` 已固定
`DB_CONNECTION=sqlite` + `DB_DATABASE=:memory:`，注入的测试用 `RefreshDatabase`，
所以 `php artisan test` 全程走内存 SQLite。`migrate --force` 显式用一个 SQLite 文件库，
避免为一个 migrate 引入 MySQL 容器依赖。

### 环境不齐时怎么补

`--check-env` 会打印工具/镜像可用性报告并给出指引。摘要：

- **后端**：`--check-env` 显示「后端链路执行后端: 无」时，任选其一：
  - 装 Docker 并启动守护进程（`docker info` 能出结果即可，macOS 用 OrbStack / Docker Desktop）；
    脚本会用 `scc-acceptance-php:8.4` 跑，无需本机装 php。
  - 装原生 PHP >= 8.4 + Composer，然后加 `--no-docker`
    （macOS：`brew install php@8.4 composer`，php@8.4 是 keg-only，需 `export PATH="$(brew --prefix php@8.4)/bin:$PATH"`）。
- **前端**：Node >= 22 + npm（骨架的 `vue-tsc` / `vite` 需要）。

### 当前实测状态

`crm` 后端链路与**全部样例的前端链路**实测通过。四个样例的后端 `php artisan test`
仍报失败，原因是它们暴露出的**产物缺陷**（模板缺 Model 工厂、迁移排序等），
不是入口问题——详见 [`gap.md` GAP-001 §残余缺口](../gap.md) 与交付报告。



- **Business Model：** `examples/quote-to-cash/business.model.yaml`
- **L1 BIR（可编译）：** `examples/quote-to-cash/business.ir.yaml`（与 level-1 input 同步）
- **L2 normalized BIR：** `examples/quote-to-cash/business.ir.normalized.yaml`

## RFCs in flight

| RFC | Closes | Status | Conformance hook |
|-----|--------|--------|------------------|
| [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) | X1 权限组合代数 | accepted | [permission-matrix.yaml](level-2/quote-to-cash/permission-matrix.yaml) |
| [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) | L3-P / L3-C / WSB / L2-D 落点 | accepted | `packages/sra-schema/golden/l3-propagation-parent.yaml`、`wsb-l2d-org-matrix.yaml`（informative） |

## 与 testdata/crm 的关系

`testdata/crm/` 保留为 CRM MVP golden（历史路径）。新案例统一放入 `conformance/level-N/`。
