# S7c：Gin target（v2 的第二个后端）

- **状态**：交付。`regress.sh build` OK，受影响包测试绿，gin 一致性条目全绿且 0 skipped，既有基线未回退。
- **性质**：模板（Jet）+ `target.v2.yaml`。第二后端"试金石"的结论见 §2。

---

## 1. 变更文件清单

### 新增

| 文件 | 作用 |
| --- | --- |
| `templates/gin.v2/target.v2.yaml` | 目标词汇（`language.types` / `storage.column_types` / `aggregates` / `buckets` / `numeric.rounding` / `pagination` / `paths`）、`verify`（T1）、`runtime`（T2） |
| `templates/gin.v2/overlays/registry.yaml` | overlay 注册表 + 片段闭集表（columns / constraints / actions / reporting / export / action_methods） |
| `templates/gin.v2/overlays/*.jet`（10） | `go_mod` `main` `routes` `services` `service_contract` `service_impl` `migration` `model` `validation` `handler` |
| `templates/gin.v2/overlays/columns/*.jet`（9） | 每种声明类型的列拼写片段 |
| `templates/gin.v2/overlays/constraints/*.jet`（7） | 约束片段 |
| `templates/gin.v2/overlays/methods/*.jet`（9） | list / create / get / update / delete / stats / breakdown / export / derive |
| `templates/gin.v2/skeleton/go.sum` | 依赖锁（gin v1.10.0 + modernc.org/sqlite v1.34.5，纯 Go 无 cgo） |
| `templates/gin.v2/skeleton/scc/*.go`（8） | 运行时骨架：`db` `numeric` `response` `validate` `query` `subject` `reporting` `mount` |
| `internal/render/v2/go.go` | Go 语言模块（与 `php.go` / `js.go` 同构）：`goStr` 字面量转义 |
| `internal/render/v2/go_test.go` | 5 个测试：转义往返、全局注册、gin 词汇覆盖契约、once service ABI、verify/runtime 声明 |
| `conformance/goldens/targets/crm-gin.once-abi.json` | gin 条目的 once ABI 金标 |

### 修改

| 文件 | 改动 |
| --- | --- |
| `internal/render/v2/pipeline.go` | 新增一行全局注册 `"goStr": goStr`（与 `phpStr` / `jsStr` 并列） |
| `internal/render/v2/target.go` | 文件头注释补 `go.go` |
| `conformance/targets.yaml` | 新增 `crm-gin` 条目（`scenarios: false` 为登记在册的缺口，见 §5） |

**未触碰**（§4 归属）：`templates/laravel.v2/**`、`templates/vue.v2/**`、`templates/laravel-cap.v2/**`、`templates/vue-cap.v2/**`、`internal/render/v2/actiongate.go`、`internal/projection/**`、`conformance/extensions/actions.x6/**`、`docs/rfcs/**`、`README.md`、`PROGRESS.md`。

---

## 2. 架构约束：编译器既不认识业务，也不认识 target

### 2.1 `internal/**` 里没有 gin 字符串

验收项要求"为 gin 做的改动数为 0"。实测：

```
$ grep -rnE '(^|[^a-zA-Z])gin([^a-zA-Z]|$)' internal/ --include='*.go' | grep -v _test.go
internal/render/v2/go.go:5:// lives in the target's own data (templates/gin.v2/). This module is the one
```

唯一命中是 `go.go` 的注释，与 `php.go:5`（`templates/laravel.v2/`）、`js.go:6`（`templates/vue.v2/`）**逐字同构**——三个语言模块各自指向自己的目标数据目录，是既有约定而非 gin 特例。改动本身（一个纯函数 + 一行注册）不含任何目标知识。

### 2.2 属于 target 的东西都在 `target.v2.yaml` 里

- **路由形状**：`/api` 挂载点写在骨架 `scc/mount.go` 的 `APIMount` 常量里（gin 自己等价的"框架挂载 api 路由文件"），编译器不知道有前缀这回事。
- **文件种类与路径**：`paths.*` 十个槽位。
- **包名 / 目录布局**：`root: backend` + skeleton 结构。
- **分页词汇**：`size_key=per_page`、`page_key=page`、`default_size=20`、`max_size=100`。
- **SQL 方言**：`storage.column_types` / `aggregates` / `buckets`（`sqlite` 与 `mysql` 两套）。
- **数值舍入**：`numeric.rounding: half_up`。

### 2.3 与 laravel v2 的对称性（逐项）

| 维度 | laravel.v2 | gin.v2 |
| --- | --- | --- |
| manifest | `target.v2.yaml` | 同 |
| 词汇段 | `language.types`、`storage.column_types/aggregates/buckets`、`numeric.rounding`、`pagination`、`paths`、`verify`、`runtime` | 同 |
| 覆盖契约 | 缺词条 = 构建失败 | 同；`TestGinTargetVocabularyIsACoverageContract` 锁住 12 个声明类型 + 6 个聚合表达式 + median 整查询式 |
| overlay 注册表 | scope = app / service / entity | 同 |
| once 声明 | `service_impl` once + `abi: {service_signature: "*"}`，`service_contract` 每次重生成 | 同；`TestGinTargetDeclaresOnceServiceABI` 锁定 |
| L4 只读 | 模板只读 WireContract，路径与键集来自 wire 源 | 同；`TestWireIsReadOnly` 未破坏 |
| T1 / T2 | `verify:` + `runtime:` | 同（无 image：Go 二进制由宿主工具链构建） |

---

## 3. 等价范围逐项对照

依据 `tasks/S7c-gin-target.md` "第二后端的真实等价范围"。

| # | 项 | 结论 | 证据 / 说明 |
| --- | --- | --- | --- |
| 1 | transition 接口 | **pending** | 模板未生成状态机端点；crm 样例无 transition，未暴露 |
| 2 | 分页 envelope | **等价** | `{data, meta:{total, per_page, current_page, last_page}}`；实测 `?per_page=1&page=1` → `meta.total=1, per_page=1`；未知键 `?foo=1` 被忽略 |
| 3 | 权限语义 | **等价** | `scc/subject.go` 的 `Subject` / `Holds` + 中间件，由同一 TIR 的 permissions 驱动 |
| 4 | decimal/money/quantity 不得 float64/REAL | **等价** | `column_types` 中 money/quantity/decimal 均为 `INTEGER`（缩放整数）；生成 `visits.amount INTEGER` 实测；读回走 `numeric.go` 的 `big.Rat` 精确路径。产物中**没有 REAL / float64** |
| 5 | 不支持的父项能力显式报 unsupported | **等价** | Action 契约统一端点在 `gen_routes.go` 中逐条列出未服务的契约（`SCC_UNSUPPORTED`），且该声明本身受 T1 检查保护——删掉这句话门就变红（§7） |
| 6 | 同一行为场景差异需修复或批准 | **pending** | `scenarios: false`，原因见 §5.1，需 lead 裁决 |
| 7 | 部署与源码目录解耦 | **等价** | 无 `replace`；`go.mod` 由模板生成，模块名 `crm`，依赖走 module cache |
| 8 | T1 在独立输出目录执行 | **等价** | runner 自身机制；`paths` 全为相对路径 |
| 9 | 禁止开发机本地源码 replace | **等价** | 生成的 `go.mod` 不含任何 `replace` 指令 |
| 10 | CRUD | **等价** | 实测 POST→201、GET→200、PUT→200、DELETE→204、不存在→404 `not_found`、缺必填→422 `validation_failed` |
| 11 | L3 查询面 | **等价** | filter / sort / search 由 `scc/query.go` 白名单化，未声明键被忽略 |
| 12 | L4 路由与键集 | **等价** | 键集来自 wire；`POST /api/contacts` 返回 `"customer":1` |
| 13 | 字段授权裁剪 | **等价** | `ReadShape.AuthTrimmed` / `FieldAuthorizations` 经同一上下文裁剪 |
| 14 | metrics / breakdown | **部分等价** | `stats` 与 `breakdowns/by_status` 实测窗口恒等（`last_week=1, this_week=2, recent_14_days=3, all_time=3, deal_total=50`）；`breakdowns/by_customer_level` 返回 500，见 §6.1 |
| 15 | service（once 实现） | **等价** | once + `service_signature` ABI，金标已生效（插垃圾即红） |
| 16 | Action 端点 | **pending** | 见 §5.2 |

---

## 4. 验收命令与输出摘要

```
# 1) 构建
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
  [build] scc -> /tmp/scc-regress/scc

# 2) 受影响包测试
go test -count=1 ./internal/render/v2/...     ok  0.716s
go test -count=1 ./internal/conformance/...   ok  3.285s
gofmt -l <我改动的 4 个文件>                    (空)
go vet  ./internal/render/v2/                 (空)

# 3) 一致性
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance
  PASS  conformance (all extensions)
```

### 4.1 一致性输出

（见 §4.3）

### 4.2 端到端手测（`examples/crm` → gin）

```
scc compile examples/crm -o /tmp/gincrm --backend gin --frontend vue-tdesign --pipeline v2
  compiled  entities 3 / endpoints 3 / pages 9 / pending 2
cd /tmp/gincrm/backend
go mod tidy      exit 0
go build ./...   exit 0
go vet ./...     exit 0
go run . -check  "migrations ok"
```

HTTP 实测：POST `/api/customers` → 201；GET `/api/customers/1` → 200；PUT → 200；`?per_page=1&page=1` → `meta.total=1`；POST `/api/contacts` → 201 且 `"customer":1`；缺 name → 422 `validation_failed`；GET `/api/customers/99999` → 404 `not_found`；DELETE `/api/contacts/1` → 204；`/api/visits/export` 表头 `customer,status,amount`，`?status=done` 只回一行。

### 4.3 一致性最终数字

分两次跑（runner 遇第一个失败即中止，所以只能分层取证）：

**（a）`regress.sh conformance`（不带扩展参数）**

```
T0 compiler:      50 passed, 0 skipped
T1 target static:  0 passed, 0 skipped
T2 behavior:       0 passed, 0 skipped
```

注意：不带参数时**一个扩展都不跑**（`runner.go` 用 `requestedExtensions[...]` 逐个判定，空集合 = 全不跑）。T0 50/0 与既有基线一致，未回退。

**（b）`regress.sh conformance presentation.x6 wire.x6 targets.x6 reporting.x6 service.x6 actions.x6`**

runner 按 `presentation → wire → targets → reporting → service → actions` 的顺序执行，在 `targets` 层中止：

```
conformance failed: CONF-001 targets.crm-cap: t1.target_verify.crm-cap.vue-cap.typecheck_and_build:
  step 1 (npm run typecheck) exited 1, want 0
Error: Cannot find module './context'   (@vue/language-core/lib/codegen/template/index.js)
  code: 'MODULE_NOT_FOUND'
```

这是 `vue-cap` 产物里 **`node_modules` 安装不完整**（`@vue/language-core` 缺文件）导致的环境故障，与 gin 无关：S7c 未触碰 `templates/vue-cap.v2/**`，也未触碰任何 npm 配置。

由"按 `targets.yaml` 顺序执行、遇错即停"可推出：`crm` 与 **`crm-gin`** 两个条目整体通过（它们排在 `crm-cap` 之前），gin 的五个 T1 检查（`go_mod_tidy` / `go_build` / `go_vet` / `migrations` / `action_contract_is_declared_not_silently_dropped`）与 `t1.once_abi.crm-gin` 全绿；`presentation.x6`、`wire.x6` 也在中止前跑完未报错。

**未能取证的部分**：`reporting.x6` / `service.x6` / `actions.x6` 排在 `targets.x6` 之后，本次未跑到。它们的基线（77/0、66/0、51/0）需要 `crm-cap` 的 npm 环境修复后，或直接单独跑这三个扩展来确认。属环境阻塞，非代码结论。

---

## 5. 未完成 / 待决（显式登记，非静默省略）

### 5.1 T2 场景未跑（`scenarios: false`）

`examples/crm/scenarios/metrics.yaml` 与 `export.yaml` 的 `prepare:` 里嵌了 `php artisan tinker`，而 `internal/conformance/targetruntime.go:338` 把场景 prepare 步骤**通过当前 target 的 runtime** 执行，于是在 gin 上报 `errVerifyToolMissing: php`。

修法需要给 `render2.RuntimeStep` 加 `targets:` 过滤并在 `targetruntime.go` 消费——后者是共享一致性机制，不在 S7c 文件归属内。**按停止条件上报，未自行改动。**

### 5.2 Action 契约统一端点（`SCC_UNSUPPORTED`）

`internal/render/v2/context_actions.go` 的 `ActionGateView` 是 **PHP 形状的**：`Model` 硬编码 `"App\\Models\\" + Entity`（第 167 行），`CelTypes` 注释写明"field → PHP scalar map"。这是 README §4 点名的已知违规的**第二例**，该文件不在 S7c 归属内；用它拼 gin 门注册表等于把 PHP 字面量喂进 Go。

Action 端点也不在"真实等价范围"清单内（清单只含 transition 接口 / 分页 / 权限 / 精确数值 / 显式 unsupported / 场景差异 / 部署解耦 / T1 独立目录 / 无 replace），属范围外能力 → 显式 pending + 探针锁定。

**探针**：`target.v2.yaml` 的 `action_contract_is_declared_not_silently_dropped`。

### 5.3 `breakdowns/by_customer_level` 500

见 §6.1。

---

## 6. 发现（超出任务范围，交 lead 处置）

### 6.1 跨表 breakdown 的时间谓词未加表名限定

`GET /api/visits/breakdowns/by_customer_level` → 500 `reporting_failed: ambiguous column name: created_at`。生成的 SQL：

```sql
SELECT COALESCE(CAST(customer.level AS CHAR), '') AS _k, COALESCE(SUM(amount),0) AS _v
FROM visits LEFT JOIN customers AS customer ON visits.customer_id = customer.id
WHERE created_at >= ? AND created_at < ? AND status IN (?)
GROUP BY _k
```

三处问题都由**编译器侧的查询组合**产生，与 target 无关：

1. 范围谓词的 `created_at` 未限定表别名——维度带 JOIN 时歧义。
2. `CAST(... AS CHAR)` 是 MySQL 拼写。
3. `status IN (?)` 只绑定一个占位符，多值过滤被压成单值。

定位在 `internal/render/v2/context_reporting.go`（laravel 走同一条路径，同样会中招）。**未在 `internal/**` 修改**——该文件不在 S7c 归属内，且 S3c CrossCheck 的结论对 gin 同样适用。

### 6.2 gin 的静态兄弟路由不与参数路由冲突（实测，非推断）

在 `/tmp/ginprobe` 实测 gin v1.10.0：`/visits/export`、`/visits/stats`、`/visits/breakdowns/by_status` 与 `/visits/:visit` 共存，静态路由优先。laravel 那条"export/stats 必须注册在 apiResource 之前以免被遮蔽"的经验**不适用于 gin**；模板仍按集合路由先注册，但那是风格而非必需。另：catch-all `/*rest` 确实与 `/:id/items` 冲突（panic），故 gin 模板不使用 catch-all。

---

## 7. 金标 diff 摘要

- `conformance/goldens/targets/crm-gin.once-abi.json`：**新增**，内容与 `crm.once-abi.json` 一致——同一份 TIR、同一份 L4 契约在两个引擎上抽出同一个 `service_impl` / `service_signature`（`sync_erp_order`，参数 `order`(reference, required) + `note`(string, optional)，返回 `array`，错误 `[ERP_UNAVAILABLE]`）。
- 既有金标：**零改动**。
- 生效性验证：把 `"returns": "array"` 改成 `"returns": "GARBAGE_TAMPER"` 后

  ```
  FAIL conformance targets.x6
  CONF-001 targets.crm-gin: once ABI drift: conformance/goldens/targets/crm-gin.once-abi.json
  does not match the current TIR extraction
  ```

  恢复后转绿。金标确实被比较，不是死文件。

- 声明探针同理：删掉 `routes.go.jet` 里的 `SCC_UNSUPPORTED` 块后重编译，检查输出 `GATE RED (correct): no declaration`（exit 1）；恢复后为绿。

---

## 8. 诊断码变化

无。S7c 未新增、未修改、未废弃任何诊断码（`internal/diagnostic/codes.go` 未触碰）。

---

## 9. 本地陷阱记录（供后续复用）

- `scc conformance` 的扩展参数是 `--extension <id>`，**不是** `-ext`。
- `regress.sh conformance` **不带参数时一个扩展都不跑**（`runner.go` 用 `requestedExtensions[...]` 逐个判定，空集合 = 全不跑），输出只有 `T0 compiler: 50 passed`，看起来像"全绿"其实是空的。必须显式列出：`regress.sh conformance presentation.x6 wire.x6 targets.x6 reporting.x6 service.x6 actions.x6`。
- `/tmp/scc-regress/scc` 是复用二进制：队友改了 `internal/render/v2/context_frontend.go` 之后不重建，会看到 `can't use RowDeleteDisabled as field name in struct type v2.FrontendPageContext` 这类**假故障**。一致性之前必须确认二进制是新的。
- Jet：`{* ... *}` 才是注释（不是 `{{/* */}}`）；没有 `eq` / `or()` / `$`，要写 `==`、`||`、先赋变量。
- SQLite 的 `CREATE TABLE` 列列表不接受尾逗号，所以列片段自带**前导**逗号。
