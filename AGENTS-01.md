# agent.md — Software Compiler 仓库工作指南

> 面向 AI 编码助手（Agent）的仓库上手与守则文档。
> 业务优先于技术栈；改代码之前先读本文与「分层边界」。

## 总体要求

- 客观思考和分析问题, 不要只是为了迎合或强化我的观点和猜测, 不能总是假设我非常清楚自己想要什么和该怎么得到。请保持审慎，从原始需求和问题出发，如果动机和目标不清晰，停下来和我讨论。如果目标清晰但是路径不是最短，告诉我，并且建议更好的办法
- 分析问题、架构、模块组合时，遵循「第一性原理」
- 编码时，遵循 DRY、KISS、SOLID、YAGNI 原则
- 单个类/函数/文件超过 500 行，识别、分解、分离
- 精准修改, 只碰非改不可的地方，先读懂上下文再下手，改动范围紧贴需求，别外扩


---

## 1. 这是什么

**Software Compiler** 是一个「把业务编译成软件」的编译器（Go 实现），不是 Low-Code，也不是模板代码生成器。核心主张：企业业务才是软件真正的源代码。

```text
Business IR(YAML)  →  Normalize / Relation / Expand / Lower  →  Target IR(YAML)
                                                                  →  Renderer  →  可运行软件
```

- 模块路径：`github.com/Alan/SoftwareCompiler`（Go 1.26.x）。
- 当前产出：**Laravel 12 (PHP `^8.4`) 后端 + Vue 3 / Vite / TDesign (`vue-tdesign`) 前端 + MySQL**。
- 理论体系见 `theory/`（`BOSE` / `BCT` / `POEA` / `AAC`），本仓库是其参考实现。

更完整的叙事见 `README.md`、`MVP.md`、`ARCHITECTURE.md`、`PHILOSOPHY.md`。

---

## 2. 当前实现状态（MVP / Level 2 Core 已达成）

以 `conformance.yaml`（`version: 0.3.0-rc.1`, `level: 2`, 扩展 `pattern.lookup` + `presentation.x6`）为准：

**已实现**
- 严格的 Business IR 解析（拒绝未知字段 / 不支持版本）。
- Pass 链：`Normalize` → `Relation`(enrichment) → `Expand`(Pattern→Capability IR) → `LowerToTarget`(→Target IR) → `Renderer`。
- 落盘中间产物：`business.ir.normalized.yaml`、`diagnostics.json`、`conformance.yaml`、`capability.ir.yaml`、`backend.ir.yaml`、`frontend.ir.yaml`。
- Pattern：可执行集以 `docs/patterns/README.md` 索引为准（机器断言于 `internal/pattern/status_index_test.go`）；`lookup` 为显式 extension（非 L2 MUST）。
- 标量 CEL 静态检查、校验与只读计算字段投影。
- 结构化 diagnostics、`scc validate/normalize/conformance/version`。
- 确定性 golden 测试 + Level 1/2 一致性套件。
- 编译产物安全输出目录 + staging 发布（危险或与 input/templates 重叠的输出目录会被拒绝）。
- BIR 0.3 字段类型系统（RFC-0015）：`decimal`/`money`/`quantity`/`address` 四种 Kernel 新类型，版本门控 `0.3`，Lower 展开为物理列 + 卫星常量列（货币/单位固定），address 六字段收敛；编译器全链路实现 + Laravel/Vue 模板 + 采购样例验收。

**Presentation v0 已接线**
- `presentation.x6` 扩展：`presentation.yaml` → Frontend overlay（`internal/presentation`）。
- Data Projection v0：`data.projection.yaml`、消费集 ∩ 授权裁剪 BackendIR（`internal/projection`）。

**明确不做 / 仍未做**
- Domain DSL / Parser（MVP 从手写 BIR 起步）。
- Permission / Workflow / Menu Pass，AI Pass。
- Interaction Pattern Expand、RFC-0011 呈现默认、DP includes 深度参数化（RFC-0016 候选）。
- `react` Target 尚未实现。第二个后端 Target `gin` 已存在（`templates/gin/target.yaml:26`；`conformance/targets.yaml` 的 `crm-gin` 条目），但该条目 `scenarios: false`，T2 行为场景不执行（见 `gap.md` GAP-008）。
- 编译器内权限：权限由旁路运行时 `packages/sra-laravel` 承担，与 Permission Pass 是不同轨道。

---

## 3. 架构与分层边界（最关键，Agent 必须严格遵守）

四层语义，互不污染。**任一层的代码都不得越界读写相邻层的“禁止项”。**

| 层 | 允许 | 禁止 |
|----|------|------|
| Business IR (`business.ir.yaml`) | 实体、字段、`reference`/`collection`、pattern、呈现提示 (`list_columns`/`form_fields`) | 表名、FK 列名、ORM、校验 DSL、框架名 |
| Capability IR | `endpoint`/`page`/`menu`/`api` 语义意图；逻辑实体名与字段名 | 物理表名/列名、框架词法 |
| Target IR | `schema`/`resource`/`endpoint`/`page`/`api`（语义类型） | `apiResource`、`fillable`、`exists:…`、`foreignId`、TDesign 控件名 |
| Renderer / templates | 框架 DSL、物理列映射、图标映射（**框架词法只在此出现**） | 回读 Business IR |

- `list_columns` / `form_fields` 仅是 BIR 上的 Convention 呈现提示，**不是** UI Target，且已 Deprecated 向 Presentation Spec。
- **Renderer 只读 Target IR，绝不回读 Business IR。**
- 扩展新 Target：实现 Renderer + 注册 + `templates/` 目录；仅当语义不足时扩展 TIR 形状。
- 扩展 action / 字段类型 / 约束 **不改 Go 渲染逻辑**，只改 `templates/` 下基于 Jet(`*.jet`) 的 overlay + `registry.yaml` 映射。

---

## 4. 仓库结构速查

```text
cmd/scc/             CLI 入口（compile/validate/normalize/conformance/version）
internal/
  bir/  tir/  capir/  三层 IR 的数据模型
  compile/            Pipeline 调度（compile.go / output staging）
  pass/               Normalize / Relation / Expand / LowerToTarget
  pattern/            Pattern Registry（30+ patterns：crud/master-detail/lifecycle/ownership/lookup/tree/approval/rbac/field-security/notification/org-scope/sharing/stakeholder/audit-log/sequence/snapshot/document-flow/import-export/ledger/multi-company/crud-behaviors/attachment/validation/webhook/reporting/search）
  render/             engine + registry + laravel/vue 渲染管线
  conformance/        BM Spec 一致性执行
  expression/         CEL 求值 / 标量校验
  sra/  diagnostic/  trace/  buildinfo/
templates/
  laravel/{skeleton,overlays}   overlays 用 Jet(*.jet)，registry.yaml 映射 IR 键→碎片；target.yaml driver: generic + backend_crud
  vue/{skeleton,overlays}      target.yaml driver: generic + frontend_crud
schemas/              IR / Presentation Spec schema（business/capability/backend/frontend/target）
examples/
  crm/                手写 Business IR（MVP 主样例）+ acceptance/ 验证测试
  quote-to-cash/      多 Pattern 规划样例（L1 仅 crud 子集；L2 master-detail/lifecycle/ownership/rbac）+ acceptance
  lookup-demo/        lookup 扩展 Pattern 样例
conformance/          BM Spec 一致性套件（level-1 / level-2）；permission-matrix.yaml 等 golden
testdata/             Target IR golden 文件
packages/sra-laravel/ 旁路授权运行时（非编译器权限 MVP）
docker-compose.yml    MySQL 8.0 服务
theory/ spec/ corpus/ docs/   理论、规范、语料、文档
```

---

## 5. 本地开发常用命令

```bash
# 编译 crm 样例到 output/
go run ./cmd/scc compile examples/crm -o output
# 可选：显式指定 target
go run ./cmd/scc compile examples/crm -o output --backend laravel --frontend vue-tdesign
# 指定模板目录
go run ./cmd/scc compile examples/crm -o output -templates templates

# 校验 / 规范化
go run ./cmd/scc validate examples/crm
go run ./cmd/scc normalize examples/crm -o /tmp/crm.normalized.yaml

# 一致性（Level 1 / 2 / all）
go run ./cmd/scc conformance --level all

# 版本与规范声明
go run ./cmd/scc version

# Go 侧测试（vet / 单测 / 竞态 / golden）
go vet ./...
go test -count=1 ./...
go test -race ./...
```

---

## 6. 测试与一致性约定

- **Go 单测 + golden**：Target IR / Capability IR 的确定性输出比对 `testdata/` 下 golden 文件，修 IR 形状必须同步更新 golden。
- **`scc conformance`**：对 `conformance/` 套件跑 BM Spec 一致性；新增/改动 Pattern 必须补对应 cases（L1 正例/负例 + L2 累计）。
- **生成应用验收（注入式）**：CI 把 `examples/crm/acceptance/GeneratedCRMTest.php` 与 `examples/quote-to-cash/acceptance/GeneratedLevel2Test.php` 注入到**生成的后端** `tests/Feature/`，再 `php artisan migrate` + `php artisan test`。改动生成模板后必须保证这些验收测试仍通过（CRUD、关系映射、搜索、输入校验、`master-detail`、`lifecycle`、`ownership/rbac`）。

---

## 7. 运行 / 验证生成的 Laravel + Vue 应用（Docker）

本机已安装 Docker。容器验证**只用白名单镜像**（owner 裁决）：`scc-acceptance-php:8.4`（PHP 8.4.26 + Composer 2.10.2 + bcmath/intl/zip）、`mysql:8.0`（8.0.46）。规则：禁止 `docker pull`/`docker build`、禁止 `latest` 或未固定 tag、`docker run` 一律带 `--pull=never`；镜像锁定规则与实测见 `docs/planning/integrate-sc-mini/reports/image-env-audit-2026-10-08.md`。

> ⚠️ **版本兼容性要点（务必注意）**：仓库生成的 Laravel 骨架 `templates/laravel/skeleton/composer.json` 要求 `php: ^8.4` + `laravel/framework: ^12.0`（CI 用 PHP 8.3，但 composer 约束为 8.4+）。本机历史遗留的 PHP 5.6 镜像**不在白名单**，且 PHP 5.6 无法运行 Laravel 12。容器化运行生成后端用白名单镜像 `scc-acceptance-php:8.4`（自带 Composer，无需容器内安装），数据库用 **MySQL 8**（`docker-compose.yml` 已内置 `mysql:8.0`）。

推荐做法（对照 CI `.github/workflows/ci.yml`）：

```bash
# 1) 编译
go run ./cmd/scc compile examples/crm -o output

# 2) 起 MySQL（已包含 mysql:8.0，端口 3306；凭据 root/root，库 crm，用户 crm/crm）
docker compose up -d

# 3) 后端（白名单镜像，自带 PHP 8.4 + Composer）：
docker run --rm -it --pull=never -v "$PWD/output/backend":/app -w /app scc-acceptance-php:8.4 bash
#   容器内：
#   cp .env.example .env
#   composer install --no-interaction --prefer-dist
#   php artisan key:generate
#   php artisan migrate --force
#   cp ../../../examples/crm/acceptance/GeneratedCRMTest.php tests/Feature/GeneratedCRMTest.php
#   php artisan test

# 4) 前端（另起容器，Node 22）：
#   cd output/frontend && npm ci && npm run typecheck && npm run build
```

无 Docker 时：后端可用 SQLite（`DB_CONNECTION=sqlite` + `touch database/database.sqlite`）。

---

## 8. 如何扩展（改动前先确认属于哪一类）

- **新增业务 Pattern**：在 `internal/pattern/` 注册，定义其 Expand → Capability IR 的产出；必要时扩展 Capability/Target IR schema 与 `schemas/`。**实现前必读 [`docs/patterns/pattern-implementation.md`](docs/patterns/pattern-implementation.md)（实现步骤清单 + 验收标准）与 `docs/patterns/README.md` 索引（确定完整展开还是 validation-only）**；新增/改动后同步 `internal/pattern/registry_yaml_params_test.go` 的登记表与豁免清单。2026-08 批次（search / reporting / crud-behaviors / notification / org-scope）曾实现但未注册，修复为 PAT-001 —— 新增时注意避免此遗漏。
- **新增 Target（如 React / Spring / Flutter）**：实现 Renderer + 注册到 `internal/render/registry`，新增 `templates/<target>/{skeleton,overlays}`；不要为某 Target 写一份互不兼容的 codegen 配置去当 IR。
- **新增字段类型 / action / 约束**：优先只改 `templates/` 下 Jet overlay + `registry.yaml`，避免改动 Go 渲染逻辑。
- **呈现（Presentation Spec / Interaction Pattern）**：当前未接线，改动请在 `theory/PRESENTATION.md`、`theory/INTERACTION.md` 与 `spec/appendix-b-open-decisions.md`(X6) 框架内讨论，不要擅自让 `scc` 消费。

### 8.1 Pattern 规范体系（涉及 internal/pattern 前必读）

Pattern 资产遵循「三层 + 一索引」纪律，改动前**先定位你动的是哪一层**：

| 层 | 位置 | 角色 | 写什么 |
|----|------|------|--------|
| ① 语义契约 | `docs/patterns/<name>.md` | 应当成立什么（目标语义） | 只写语义，不写实现进度 |
| ② 机器形状草案 | `patterns/registry/<name>.yaml` | 同契约的机器形状（params/requires/expansion/invariants/render_touches） | 与 ① 同一契约 |
| ③ 唯一执行真相 | `internal/pattern/<name>.go` | 当前实况（可执行展开器） | 真实现、真校验 |
| ④ 差值报告 | `docs/patterns/README.md` | 目标 vs 实况（已执行子集/已知缺口） | 全库只维护一份，机器断言 |

**任务路由（自动加载对应文档）：**

| 任务 | 先读 |
|------|------|
| 新增/修改业务 Pattern 实现 | `docs/patterns/pattern-implementation.md`（10 步清单 + Definition of Done）→ 该 `<name>.md` / `<name>.yaml` → README 索引行 |
| 只写语义契约或参数草案 | `docs/patterns/pattern-field-authoring.md`（七列纪律） |
| 查某 Pattern 当前实况 / 做完整展开还是 validation-only | `docs/patterns/README.md` 索引行（已执行子集/已知缺口列） |
| 选用诊断码 | `spec/03-patterns.md` §5 + pattern-implementation §3 速查表（**PAT-004 双义，禁止新增用法**） |
| 改参数面（Go struct 或 YAML） | 同步 `internal/pattern/registry_yaml_params_test.go` 的登记表与豁免清单 |

**三条红线（历史事故教训，LLM 高频违反）：**

1. 禁止「YAML 写全了假装已 Expand」——Go 才是执行真相；
2. 禁止只写 expander 不注册进 `DefaultRegistry()`——未注册 = BIR `PAT-001`；
3. 禁止 Go 接受未登记参数——先登记 YAML 或进豁免清单（豁免即债务，须写明理由）。

**机器断言（提交前必须全绿）：**

- `internal/pattern/status_index_test.go` —— README 索引 ↔ `DefaultRegistry` 双向；
- `internal/pattern/registry_yaml_params_test.go` —— registry YAML ↔ Go 参数面双向（注册完整性 + 词汇一致性）。

---

## 9. Agent 工作守则与常见陷阱

1. **先读入口文档**：动手前读 `README.md`、`MVP.md`、`ARCHITECTURE.md`、相关 `docs/mvp/*` 与本文。
2. **严守分层边界**（见 §3）：不要在 Business IR 里写表名/FK；不要在前端模板里写业务规则；不要越过层去读写。
3. **框架词法只在 Renderer/templates**：Eloquent、Laravel Validation、TDesign 控件名不得出现在 IR 或 `internal/bir`/`internal/tir`/`internal/capir`。
4. **改 IR 形状必同步 golden**：`testdata/` 与 `examples/*/acceptance` 测试会暴露回归。
5. **确定性优先**：编译必须可复现，避免引入随机性/时间依赖；新诊断用结构化 `diagnostic.Diagnostic`。
6. **不碰权限 MVP 边界**：权限逻辑走 `packages/sra-laravel`，不要把它和编译器的 Permission Pass 混为一谈。
7. **输出目录安全**：编译产物走 staging + replacement 发布，目标目录危险时会被拒绝，不要强行写。
8. **容器版本**：生成后端需要 PHP 8.4+，勿用 `php56-mysql`（PHP 5.6）直接跑（见 §7）。
9. **提交前**：跑 `go vet`、`go test -race`、对改动样例跑 `scc validate`/`scc conformance --level all`，并保证注入式验收测试通过。
10. **Pattern 改动三同步**：改动 `internal/pattern/*.go` 或 `patterns/registry/*.yaml` 后，必须同步 `docs/patterns/README.md` 索引、`internal/pattern/registry_yaml_params_test.go`（登记表/豁免）与 `status_index_test.go` 机器校验块；动手前先读 `docs/patterns/pattern-implementation.md`。

---

## 10. 文档导航

| 想了解 | 读 |
|--------|----|
| 一句话定位与快速开始 | `README.md`、`MVP.md` |
| 目标架构 / 双 IR 哲学 | `ARCHITECTURE.md`、`PHILOSOPHY.md` |
| IR ⇒ Code 切片细节 | `docs/mvp/ir-mvp.md`、`docs/mvp/compile-pipeline-intro.md` |
| 扩展机制 | `docs/extension-mechanism.md`、`docs/mvp/extending-targets.md` |
| Pattern 与理论 | `theory/`、`spec/`、`patterns/registry/`、`corpus/` |
| Pattern 规范体系（三层+一索引；实现/写作纪律；进度索引） | `docs/patterns/pattern-implementation.md`、`docs/patterns/pattern-field-authoring.md`、`docs/patterns/README.md` |
| 旁路权限运行时 | `packages/sra-laravel/README.md`、`packages/sra-laravel/docs/USAGE.md` |
| CI 真值 | `.github/workflows/ci.yml` |
| 开放决策（含 X6 呈现接线） | `spec/appendix-b-open-decisions.md` |
