# S3b 批次 1 交付报告：v2 渲染管线核心 + laravel v2 target

- **日期**：2026-10-05
- **分支**：`integrate/sc-mini`（WT）
- **依据**：S3b 任务文件（批次 1 = 渲染管线核心 + laravel；vue / laravel-cap / vue-cap 归后续批次）+ D-target / D-engine + S3-0 §2 旧 lowering 功能清单 + S3a-1 报告（v2 TIR 实际形状）
- **状态**：交付并自证。v1 产物 12 组逐字节不变、conformance 50/50、`go build ./...` 绿、`php artisan route:list` 实际执行通过

---

## 1. 做了什么

### 1.1 v2 渲染管线（新包 `internal/render/v2`，6 个源文件）

| 文件 | 职责 |
|---|---|
| `target.go` | v2 target 清单加载（`target.v2.yaml`，`KnownFields` 严格解析）+ 词汇表（`language.types` / `storage.column_types` / `pagination`）+ slot 路径模板（`missingkey=error`）。词汇表 lookup 缺条目即报错，不产空串 |
| `registry.go` | overlay 注册表加载（`overlays/registry.yaml`）：scope 闭集（本批 live 集 `app|entity`）、overlay `once`/`optional`、**T12a 的 `abi` 兼容扩展点**（`Abi map[string]any`，加载即接受、语义 T12a 实现）+ 三张片段表（`columns` / `constraints` / `actions` / `action_methods`）。加载期校验见 §2 |
| `context.go` | 从 `tir2.Backend` 构建渲染上下文（app / entity 两级 scope），全部通用代码：migration 列块组装、form-request 规则组装、controller 方法块组装、fillable/casts/relations/fieldMaps/pagination 派生。列块 / 规则 / 方法均经注册表片段解析——**闭集新值未处理即失败** |
| `pipeline.go` | Renderer：按 scope 遍历 overlay → Jet 渲染 → 写入；`OnceOutputs` 为 S2b preserve 步骤预展开 once 路径；optional overlay 渲染为空则跳过、required 为空则报错 |
| `emit.go` | S2b writer：`Write`（generated）/ `WriteOnce`（不存在才写，已存在则记 preserved） |
| `discover.go` | v2 target 发现：只扫 `templates/*.v2` 目录，**target ID 取清单的 `name`，不取目录名**；与 v1 发现完全隔离（见 §4 发现 1） |
| `php.go` | **语言模块（边界登记）**：`phpStr`——PHP 单引号字符串转义，是本包唯一的语言词法（`pipeline.go` 注册为全局）。通用驱动零语言词法、零 target 名（grep 实证见 §3.3） |

引擎复用 v1 包的通用函数 `render.ParseOverlays` / `render.CopyDir`（只 import 不修改）。

### 1.2 `templates/laravel.v2/`（新目录，旧 `templates/laravel/` 一字未动）

- `target.v2.yaml`：`name: laravel`、`kind: backend`、`root: backend`；词汇表（language.types / storage.column_types，8 个 live 类型：id、string、enum、reference、integer、boolean、principal、timestamp——与 v2 TIR 本批实际承载的字段类型闭集一致）；分页词汇（`size_key: per_page`、`default_size: 20`、`max_size: 100`——IR 声明的 caps 优先）；9 个 slot 路径（migration / model / form_request_store / form_request_update / api_resource / controller / routes / current_subject / laravel_current_subject）。
- `overlays/registry.yaml`：10 个 overlay（app×3 + entity×7，current_subject 对 optional）+ 片段表（columns 8 键 / constraints 7 键 = tir2.Constraint.Kind 的 live 闭集 / actions 5 键 + action_methods）。
- Jet 模板 19 个：主模板（migration / model / form_request×2 / resource / controller / scc_api / current_subject×2）+ methods 片段 5 + columns 片段 7 + constraints 片段 7。模板承担全部框架词法（`hasMany`/`belongsTo` 分支、`nullable` 前缀规则、PHP 数组字面量等），Go 侧零框架词法。
- `skeleton/`：与 v1 laravel skeleton 相同的静态内容复制（本批骨架零改动）。
- 模板只表达 S3a-1 已放进 v2 TIR 的内容：软删除（`Entity.SoftDelete` → trait + `$table->softDeletes()`）、lookup sentinel 保护（update 拒改 display 列 / destroy 拒删 sentinel 行）、conditional_required（`Rule::requiredIf` 查目录表哨兵列）、CEL computed/constraints（`CelEvaluator::evaluateComputed/assertConstraint` + `phpStr` 转义）、transition 独立路由（`POST {path}/{param}/transitions/{action}`）+ update 拒直接改状态、权限块（`ROLE_GRANTS` / `scopeRead` / `authorizeRecord`，仅当 TIR 携带 `Permissions`）、ownership 注入。TIR 未携带的（rbac/ownership 在 quote-to-cash 显式 pending 等）不渲染。

### 1.3 compile 接线（`internal/compile/compile.go` runV2 + `cmd/scc/main.go` usage 文本）

- runV2 在写出 `.v2` IR 后：v2 发现（`render2.DiscoverBackends`）→ 按 `--backend` 取 target（**缺失即硬错误，不回退 v1**）→ `render2.New`（加载期校验发生点）→ `OnceOutputs` 展开 → `preserveOnceFiles`（开发者字节先行入 staging）→ 渲染（once 写经 `WriteOnce`）→ `buildOutputManifest` / `writeOutputManifest` / `describeMissingOnceOutputs` / `publishStagingDir`——S2b 机制全程复用。
- frontend 显式 pending：stderr 打印 `v2 pipeline: frontend rendering is pending (S3b vue batch); only the backend target was rendered`，绝不静默。
- `BackendTarget`/`TemplatesDir` 空值默认与 v1 一致（`laravel` / `templates`）。
- `TestCompilePipelineFlag` 更新为新契约（v2 产出 `.v2` IR + `backend/` 树 + manifest；`frontend/` 与 v1 命名 IR 禁止出现；未知 backend 硬失败；未知 pipeline 拒绝）。

## 2. 加载期校验（三个反例单测齐备）

`internal/render/v2/pipeline_test.go`：

| 校验 | 测试 | 失败点 |
|---|---|---|
| overlay 引用模板文件不存在 | `TestLoadRegistryRejectsMissingTemplate` | `LoadRegistry`：`names template "nope.php.jet", which does not exist` |
| slot 未在 paths 声明 | `TestLoadRegistryRejectsUndeclaredSlot` | `LoadRegistry`：`names slot "unknown_slot", which target fixture does not declare` |
| 类型在 language.types / storage.column_types 缺失 | `TestRenderRejectsTypeMissingFromVocabulary`（两子案） | 渲染期逐字段查表：`declares no language.types entry for "enum"`；空串条目同判缺失 |

## 3. 验收自证

### 3.1 闸门

| 验收项 | 命令 | 结果 |
|---|---|---|
| 编译绿 | `go build ./...` | exit 0 |
| 测试 | `go test ./...` | v2 包 11 测试 ok；compile 包除 s3a2-impl 在途测试外全绿（见 §4 发现 3）；conformance 包 ok |
| conformance 不回退 | `/tmp/scc-s3b1 conformance` | **50/50 全绿**（✓×50、✗×0、exit 0），与基线一致 |
| v1 产物逐字节不变 | `git archive HEAD` 基线现编 `/tmp/scc-base`，与 `/tmp/scc-s3b1` 各编 6 样例 × 2 target（laravel/vue-tdesign、laravel-cap/vue-cap），`diff -rq` | **12 组全 IDENTICAL**（含 ir/、渲染码、manifest、退出码 12/12 一致） |
| 依赖隔离 | `go list -deps ./internal/render/v2 \| grep -E 'internal/(bir\|projection\|lower)'` | 无命中（渲染只读 tir2；不 import bir/projection/lower） |
| gofmt | `gofmt -l` 本批文件 | 无输出 |
| 通用驱动无 target 名 | `grep -rn -iE "laravel\|php\|eloquent" internal/render/v2 --include="*.go"`（本机无 rg，用 grep -E 等价执行） | 命中仅两类：① `php.go` 语言模块本体 + `pipeline.go` 注册 `phpStr` 一行（§1.1 边界登记）；② 注释（target.go/php.go 说明边界）。驱动代码零 target 名、零框架词法；`context.go`/`registry.go`/`emit.go`/`discover.go` 零命中 |

### 3.2 v2 渲染冒烟（CLI 实测，二进制现编 `/tmp/scc-s3b1`）

```
/tmp/scc-s3b1 compile examples/crm --pipeline v2 --backend laravel -o <mktemp 目录>
```

- crm / quote-to-cash / led-erp / lookup-demo / led-erp-full 五样例 v2 backend 渲染成功；
- **procurement 显式失败**：`entity Supplier: field address: target laravel declares no storage.column_types entry for "address"`——复合类型（address/quantity/decimal）lowering 归 S3a-4（lower 已 pending），渲染侧按「未支持类型明确诊断，禁止默认回退」拒绝，不产空串。符合任务方言边界，登记 §4 发现 2；
- 产物抽查：`CustomerController`（search/paginate/CRUD 五方法）、`Contact` 模型（belongsTo + fillable）、`ContactResource`（ReadShape 键集逐键投影）、`StoreContactRequest`（`required`/`string`/`max:255`/`exists:customers,id`）、`scc_api.php`（apiResource + parameters + only）；
- quote-to-cash：Quote 实体 transition 方法 + 独立路由（`POST quotes/{quote}/transitions/{action}`）、QuoteLine 的 CEL `applyRules`（`qty * unit_price` computed + `qty > 0` 约束，Params 按序拼 PHP 数组）、OrderLine/QuoteLine 的 `cascadeOnDelete()`（master_detail EffectiveOnDelete）；rbac/ownership 因 TIR 显式 pending 不渲染权限块；
- led-erp：Partner 软删除（`SoftDeletes` trait + migration `softDeletes()`）；ProductCategory sentinel 保护（destroy/update 422）；
- lookup-demo：`category_other` 的 `Rule::requiredIf(fn () => ... complaint_categories ... is_sentinel)`（conditional_required 服务端执行）。

### 3.3 T1 构建检查（任务允许时手动执行并记录）

镜像 `scc-acceptance-php:8.4` 就绪（Docker 可用），对 crm v2 backend 实际执行：

```
docker run --rm -v <out>/backend:/app -w /app scc-acceptance-php:8.4
  composer install --no-interaction   → COMPOSER_EXIT=0
  php artisan route:list              → ARTISAN_EXIT=0，15 条路由
                                       （api/contacts 与 api/customers 各
                                        index/store/show/update/destroy 全注册）
```

### 3.4 once 机制工作证明

- 单测 `TestOnceOverlaySeedsAndPreserves`（fixture target，once overlay）：`OnceOutputs` 先行展开路径 → 首轮渲染 `Seeded` → 开发者改写字节 → 次轮渲染 `Preserved` 且开发者字节逐字保留；与 compile 的 `preserveOnceFiles` → `WriteOnce` → manifest `written_once`/`preserved` 链路端到端打通；
- laravel.v2 注册表本批不声明 once（第一个真实 once 文件是 S5 的 Laravel service impl，README 速查表既定），声明即用（纯数据变更）。

### 3.5 v1/v2 产物目录级 diff（examples/crm，backend 侧；每处差异归三类）

| # | 差异 | 分类 | 说明 |
|---|---|---|---|
| 1 | 分页：`paginate(20)` → `paginate(min(max((int) $request->query('per_page', 20), 1), 100))` | **预期改进** | tir2.Pagination 携带的声明 caps（DefaultSize/MaxSize）+ target 词汇生效；默认值/上限与 v1 一致，envelope 不变（`data[]`）。v1 的 `per_page` 声明 caps 本就存在（v1 CapIR Paginated），此前被模板硬编码 |
| 2 | migration 缺 `$table->index(['name'])`（关键字搜索列索引） | **待补缺口** | 渲染侧已支持（migration 模板消费 `Entity.Indexes`）；根因在 lower 未填充该字段（S3a-1 骨架注释承诺、实现缺席）。`internal/lower` 本批只读（s3a2-impl 在改），已发协调消息，修复归 S3a 批次 |
| 3 | `frontend/` 树缺失 | **待补缺口（显式 pending）** | v2 frontend 归 vue 批次；runV2 stderr 显式登记，不静默 |
| 4 | `ir/backend.ir.yaml` → `ir/backend.ir.v2.yaml`（内容为 v2 IR）、`ir/capability.ir.yaml` 差异 | **预期（管线设计）** | 双管线并存期的既定形态（S3a-0 `.v2` 后缀隔离） |
| 5 | `ir/data.projection.yaml` / `ir/conformance.yaml` 缺失 | **待补缺口** | DP/PS 消费归 S3c（S3a-1 起 `dp:l1–l4` 显式 pending）；buildinfo 声明文件随 S3d 切换对齐 |
| 6 | `.scc-manifest.json` 差异 | **预期** | 记录树随产物集合变化 |
| 7 | **回归** | **0** | controller/model/resource/form_request/routes/skeleton 逐字节一致（除 #1/#2 两行语义差异） |

复杂样例差异同构：quote-to-cash 权限块缺失 = TIR 显式 pending（S3a-3），非渲染缺陷，不计回归。

## 4. 发现（任务外，仅记录）

1. **v1/v2 发现隔离与清单文件名**：v1 的 `pipeline.DiscoverTargets` 扫描所有 `templates/*/target.yaml` 且 `LoadManifest` 为 `KnownFields(true)` 严格解析并强制 `numeric.rounding`/`steps`——v2 词汇表格式的 `target.yaml` 会直接弄断 v1 发现（v1 编译全线失败，v1 逐字节闸门必破）。v1 发现/清单代码在不可改清单内。处置：v2 清单命名 `target.v2.yaml`，目录名 `laravel.v2`——v1 发现对含 `target.yaml` 的目录才生效，`laravel.v2` 天然不可见；v2 发现（本包 `Discover`）只认 `*.v2` 目录 + `target.v2.yaml`。**S3d 切换改名时需把 `target.v2.yaml` 一并落回 `target.yaml`**（届时 v1 发现已删除，无冲突）。若 owner 倾向保持 `target.yaml` 文件名，则需在 v1 `discoverManifests` 加一行 `*.v2` 目录跳过——属不可改清单，需明确授权。
2. **复合类型渲染显式失败（procurement）**：lower 把 address/quantity/decimal 字段留在 `Entity.Fields`（pended S3a-4），渲染词汇表无条目即构建失败。行为符合任务边界（显式诊断、不回退），但意味着 v2 在 S3a-4 前不能渲染 procurement/led-erp-full 类含复合类型样例的完整后端——后续批次交付时此限制自然解除（词汇表加条目 + lower 展开列）。另注意到本批 led-erp-full 实测 v2 渲染**成功**，说明其字段集本批未含复合类型。
3. **与 s3a2-impl 的测试耦合**：runV2 现在读取 TemplatesDir 并做 v2 target 发现（旧 runV2 从不读），s3a2-impl 在途的 `v2_relations_test.go` / `v2_ir_test.go` 用例未传有效 TemplatesDir，`go test ./internal/compile/` 因此出现 7 个失败。已两次发消息请其补 `TemplatesDir: "../../templates"`；文件归其所有，本批未改动。**其修复前，go test 全绿暂不能由本批单方达成**（v2 包、conformance 包、cmd 包均绿）。
4. **v1 CapIR 声明的 per_page caps 在 v1 渲染中零消费**（`paginate(20)` 硬编码）——S3-0 §2 row 19 早已登记；v2 侧已由 #1 差异（预期改进）闭合。
5. **Jet 双变量 range 不重绑 dot**（`{{ range i, p := .Params }}` 内 `.` 仍是外层上下文）：迁移 v1 text/template 直觉时踩到一次，已改用命名变量。对后续 vue 批次模板作者是有效的坑位提示。

## 5. 未完成项

| # | 项 | 归属 |
|---|---|---|
| 1 | vue / laravel-cap / vue-cap 的 v2 target（frontend 渲染 + cap 变体） | S3b 后续批次 |
| 2 | v2 TIR `Entity.Indexes` 的 lower 填充（恢复搜索列索引；渲染侧已就绪） | S3a-2（已协调） |
| 3 | 复合类型词汇表 + lower 展开（解锁 procurement 类样例的 v2 渲染） | S3a-4 |
| 4 | DP L1–L4 / PS 接入 v2 后的 `data.projection.yaml` / `conformance.yaml` 对齐 | S3c / S3d |
| 5 | `v2.*` 渲染层检查 ID 接入 conformance 套件（T0 测试层本批已建） | T12a 配对批次 |
| 6 | s3a2-impl 在途测试的 TemplatesDir 修复（其文件，本批不代改） | s3a2-impl |

## 6. 改动文件清单

**新建**：`internal/render/v2/{target,registry,context,pipeline,emit,discover,php}.go` + `pipeline_test.go`；`templates/laravel.v2/`（target.v2.yaml + overlays/registry.yaml + 19 模板 + skeleton 复制）

**修改**：`internal/compile/compile.go`（runV2 渲染接线 + 常量注释）、`internal/compile/compile_test.go`（TestCompilePipelineFlag 新契约）、`cmd/scc/main.go`（usage 文本）

**未触碰**：`internal/render` 既有文件、`internal/render/pipeline`、`templates/` 既有目录、`internal/lower`/`tir2`/`projection`/`conformance`（只读，s3a2-impl 在改）、SC/PARENT、他人未提交文件（README.md、RFC-0018/0019、AGENTS.md、AGENTS-01.md、docs/patterns/i18n.md、00-decision-*、spec/03-rfc/、.workbuddy/）。
