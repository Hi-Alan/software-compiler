# S2b-R2 修复报告：`soft_delete_migration.php.jet` 缺失导致 `laravel` 目标编译失败

- **执行日期**：2026-10-03
- **来源**：S3-0 盘点发现的 R2（`reports/S3-0-estimate.md` §8 F4 / `../README.md` 「另有 R2 需更正路径」）
- **性质**：模板（新增 1 个文件）+ 测试（新增 1 个文件）
- **结论**：✅ 完成。选**修法 A**（补齐缺失模板）。`examples/led-erp` + `laravel` 编译成功；
  其余样例产物不受影响；conformance 42/42；`go test ./...` 无新增失败。

---

## 1. 根因

### 1.1 缺陷本体（复验通过）

`internal/render/pipeline/crud_backend.go:43` 的 `defaultBackendCRUDPaths()` 默认开启软删除迁移 emit：

```go
SoftDeletesMigration: "database/migrations/{{timestamp}}_{{index}}_add_soft_deletes_to_{{table}}.php",
```

`crud_backend.go:241-259` 据此渲染 `soft_delete_migration.php.jet`，而该模板只存在于
`templates/laravel-cap/overlays/`，**在 `templates/laravel/overlays/` 缺失**：

```
$ diff -rq templates/laravel/overlays templates/laravel-cap/overlays
Only in templates/laravel-cap/overlays: soft_delete_migration.php.jet   ← 缺陷本体
Only in templates/laravel-cap/overlays/columns: soft_deletes.php.jet
Only in templates/laravel-cap/overlays: policy.php.jet
（另有 7 个同名模板内容有差异）
```

复现（输出目录在输入目录之外）：

```
$ /tmp/scc-fix compile examples/led-erp -o /tmp/x --backend laravel
compile failed: laravel render: target.yaml: steps[1].id=crud op=backend_crud:
  get soft_delete_migration.php.jet: template /soft_delete_migration.php.jet could not be found
```

### 1.2 对简报中「laravel-cap 为何不失败」的解释的**更正**

简报称「`laravel-cap` 走 `backendPathsFromStep` 覆盖分支，`paths.SoftDeletesMigration` 保持 `""`，
整个 if 块被跳过」。**此解释与代码和实测均不符**：

`backendPathsFromStep`（`ops.go:68-95`）以 `p := defaultBackendCRUDPaths()` 起手，只在
`s.Paths[key]` 为**非空字符串**时覆盖，且**没有** `soft_deletes_migration` 的覆盖分支。
因此 `SoftDeletesMigration` 对**所有** target 恒为默认非空值——`laravel-cap` 同样会进入
`crud_backend.go:242` 的 if 块。实测证实它确实渲染了：

```
$ find /tmp/r2-base/led-erp-laravel-cap -name "*soft*"
/tmp/r2-base/led-erp-laravel-cap/backend/database/migrations/20000101000000_01_add_soft_deletes_to_partners.php
```

**`laravel-cap` 之所以不失败，唯一原因是它有这个模板。** 该if 块在两个 target 上都执行；
差别只在模板文件的有无。此更正影响修法选择（见 §2）。

### 1.3 唯一触发样例（复验通过）

`delete_semantics: soft_delete` 全仓仅 1 处声明：

```
examples/led-erp/business.ir.yaml:47:          delete_semantics: soft_delete
```

其余 5 样例与 `conformance/level-2/*` 均无该键，故 `vm.SoftDeletes` 为空、循环体不执行，
模板缺失也不暴露——这是缺陷能长期潜伏的原因。

---

## 2. 修法选择与被排除的修法（核心结论）

### 选定：修法 A —— 补齐 `templates/laravel/overlays/soft_delete_migration.php.jet`

**判断依据（逐条自行核实，不采信简报）**：

**(1) `delete_semantics: soft_delete` 是已实现的能力，不是半成品。** 四层链路全部打通：

| 层 | 证据 |
|---|---|
| Pattern 校验 | `internal/pattern/crud_behaviors.go:65` 接受 `soft_delete`；缺失/非法值报 `PAT-001`/`PAT-002` |
| Lower 投影 | `internal/pass/lower.go:102-104` 写出 `DeleteSemantics` 与 `DeletedAtColumn` |
| TIR 承载 | `internal/tir/types.go:129-130` `DeleteSemantics` / `DeletedAtColumn` 字段齐备 |
| ViewModel | `internal/render/pipeline/crud_backend_vm.go:257-277` 收集进 `vm.SoftDeletes` |
| 渲染 | `crud_backend.go:241-259` 渲染迁移 |
| 模板 | `soft_delete_migration.php.jet` 在 `laravel-cap` 已存在且产出正确 PHP |

`softDeleteVM{Table, Model, DeletedAt, Timestamps, Index}`（`crud_backend_vm.go:26-32`）字段完备，
模板实际用到 `Table` / `DeletedAt` / `Index`，三者都有来源。**能力已实现，只差一个 target 的模板文件。**

**(2) 生成的 Laravel 软删除迁移「应该长什么样」有确定答案，且已存在。**
`laravel-cap` 的模板产出 `$table->softDeletes()` + `$table->index('deleted_at')`，
`down()` 为 `$table->dropSoftDeletes()`——这正是 Laravel 官方软删除的标准写法。
本仓 `model.php.jet` **未**写 `use SoftDeletes` trait（已grep 确认），
故软删除迁移是「列 + 索引」层面就位；trait缺失属另一议题，见 §5发现 F1，**不在本缺陷范围**。

**(3) `laravel-cap` 不是「有意关掉」，而是「从未拥有过这个 target 缺失的东西」。**
`laravel` 与 `laravel-cap` 的 overlays 关系是**严格超集**：`laravel-cap` 独有
`soft_delete_migration.php.jet`、`policy.php.jet`、`columns/soft_deletes.php.jet`，
另有 7 个同名模板内容更丰富。两者无任何一方「关掉」软删除的痕迹——
`laravel-cap` 的 `target.yaml` 只是没列 `soft_deletes_migration` 键，
而**列了也无效**（见 §1.2：非空才覆盖，列 `""` 不起作用）。
`git log` 显示该模板与 `crud_behaviors.go` 同批引入（`775b4db` 阶段性保存），
即软删除能力与 `laravel-cap` 同步落地，从未同步到 `laravel`。**这是遗漏，不是设计。**

**(4) 父项目 spec 明确承诺软删除。**
`/Users/edo/Projects/software-compiler/docs/patterns/crud.md:131`（**只读访问，未修改**）：

> | `soft_delete` | 标记删除（`deleted_at IS NULL`），可恢复 | 业务关键数据、合规要求保留记录 |

同文件 `:135` 进一步给出「默认思考 `soft_delete`」的决策建议。
`docs/patterns/lifecycle.md` 未涉及软删除（只谈状态机与终态deny），
软删除的规范承诺在 `crud.md` 的 `crud-behaviors` 章节。
**因此「关掉 emit」等于对已承诺能力静默回退**，与依据 (4) 冲突。

### 被排除的修法及理由

| 修法 | 排除理由 |
|---|---|
| **B**：`laravel/target.yaml` 显式声明 `soft_deletes_migration: ""` | ① **技术上无效**：`ops.go:88-93` 的覆盖模式是 `ok && v != ""`，声明空串不会覆盖默认值，`SoftDeletesMigration` 仍非空→ 缺陷依旧。要让它生效必须改`ops.go`，反而扩大改动面。② **语义上是能力回退**：依据 (4) spec 已承诺软删除，`laravel` 是**默认 backend target**（`lower.go:22`、`compile.go:66`、conformance 全线用它），关掉它等于让默认目标静默丢失已承诺能力，且会让 `laravel` 与 `laravel-cap` 产物不一致。 |
| **C**：`defaultBackendCRUDPaths()` 不再默认设该路径（改为 target 显式 opt-in） | ① 直接破坏 `laravel-cap` 现有产物：`laravel-cap` 的 `target.yaml` 未声明该键，改为默认空会**让已工作的 `laravel-cap` 退化为不 emit**，并违反验收标准 2（产物逐字节不变）。② 把「默认开的通用能力」降级为「每个 target 各自 opt-in」，与 KISS 相悖：唯一的 opt-in 语义需求本应用在**确实不支持**该能力的 target 上，而 `laravel` 并非不支持，只是漏了文件。 |
| **D**：在 `crud_backend.go:255` 加模板存在性检查并跳过 | 把「缺模板」这一**打包期即可确定**的错误降级为静默跳过，会让能力缺失更难发现；且需引入新诊断码（简报明令禁止，除非先说明）。 |

### 为何不新增诊断码

根因是「模板文件缺失」，非「缺诊断」。补齐文件后触发条件即消失，
新增诊断码只会增加 S3a/S3b 迁移期的噪音。**未新增任何诊断码。**

### 为何不「顺手统一两个 target」

`laravel-cap` 的 `columns/soft_deletes.php.jet` 是**死文件**（`registry.yaml` 未注册该列键，
已用 Python 二次验证，见 §5F2）。修法 A 只补**渲染路径上真正被引用**的那一个模板，
不扩散到无关的死文件。DRY 层面两个 target 的 overlays 本就是「各自独立目录 + 逐文件重复」
的既有约定（7 个同名模板本就重复），新增 1 个重复文件符合现状，不引入新的共享机制
（`templates/_shared` 目录不存在，强行引入属过度设计）。

---

## 3. 改动文件

| 路径 | 变更 | 内容 |
|---|---|---|
| `templates/laravel/overlays/soft_delete_migration.php.jet` | **新增**（32 行） | 与 `laravel-cap` 同名模板**逐字节相同**（`diff` 验证）。`up()` 加 `$table->softDeletes()` + 条件索引，`down()` 撤销。 |
| `internal/render/pipeline/soft_delete_test.go` | **新增**（90 行） | `TestOfficialBackendTargetsRenderSoftDeleteMigration`：遍历所有 backend target，喂含 `delete_semantics: soft_delete` 的最小 BackendIR，断言迁移文件产出且含 `$table->softDeletes()` 与正确表名。 |
| `docs/planning/integrate-sc-mini/reports/S2b-r2-soft-delete-fix.md` | **新增** | 本报告。 |

**未改动任何 Go 源码**（缺陷完全位于模板层）。未触碰 `internal/pattern/` 语义（属 S3a 范围）、
未触碰 `SC`、未对 `PARENT` 做任何写操作、未修改 `docs/planning/` 下任何计划文档。

### 测试有效性验证（非空测试）

临时移走新模板后重跑，测试**如实失败**并复现原始报错：

```
--- FAIL: TestOfficialBackendTargetsRenderSoftDeleteMigration/laravel
    RunBackend(laravel) with soft_delete entity: target.yaml: steps[1].id=crud
    op=backend_crud: get soft_delete_migration.php.jet: template
    /soft_delete_migration.php.jet could not be found
```

测试按 target 参数化，未来新增第三个 backend target 若忘带模板会直接失败。

---

## 4. 验收命令与输出摘要

| # | 验收项 | 命令 | 实测 | 判定 |
|---|---|---|---|---|
| 1 | led-erp + laravel 编译 | `/tmp/scc-fix compile examples/led-erp -o <外部目录> --backend laravel` | `compiled ... entities:11 tables:11 pages:33`，exit 0 | ✅ |
| 2 | 全部样例 × 2 后端 | 6 样例 × `laravel`/`laravel-cap` | **12/12 成功**（修复前 11/12） | ✅ |
| 3 | conformance | `/tmp/scc-fix conformance` | **42/42 全绿**，exit 0（`✓`计数 42、`✗` 0） | ✅ |
| 4 | go test 基线 | `go test ./...` | 失败集合与修复前**完全一致**，无新增 | ✅ |
| 5 | gofmt | `gofmt -l <改动文件>` | 无输出 | ✅ |
| 6 | go vet | `go vet ./internal/render/pipeline/` | 无输出 | ✅ |

### 验收 4 明细（按**测试名称**核对，非失败总数）

修复前后失败集合均为、且仅为：

| 包 | 测试 |
|---|---|
| `internal/bir` | `TestPositiveSamplesValidate` |
| `internal/pattern` | `TestDefaultRegistryHasExpectedPatterns` |
| `internal/pattern` | `TestExpandEntity_DuplicatePattern` |
| `internal/pattern` | `TestExpandEntity_MultiPatternMerge` |
| `internal/pattern` | `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` |

程序化对比：`NEW REGRESSIONS: []`、`RESOLVED: []`、`IDENTICAL SET: True`。5 处原因未变。

### 验收 2 明细：产物逐字节对比（`diff -r`）

| 样例 / 后端 | 文件数 | 结果 |
|---|---|---|
| crm / laravel·laravel-cap | 108 / 110 | **IDENTICAL** |
| quote-to-cash / laravel·laravel-cap | 154 / 157 | **IDENTICAL** |
| procurement / laravel·laravel-cap | 125 / 127 | **IDENTICAL** |
| lookup-demo / laravel·laravel-cap | 107 / 109 | **IDENTICAL** |
| led-erp / laravel | — | **修复前不存在**（此前编译失败），现成功产出 208 文件 |
| led-erp / laravel-cap | 198 | **IDENTICAL** |
| led-erp-full / laravel | 208 | 4 个文件差异 → 见下方专项 |
| led-erp-full / laravel-cap | 215 | 4 个文件差异 → 见下方专项 |

`conformance/level-2/{procurement,quote-to-cash}` × 2 后端 = 4/4 编译成功。
生成迁移内容与 `laravel-cap` 版本 `diff` **完全相同**。

### led-erp-full 差异归因：既存非确定性，与本修复无关

差异文件：`.scc-manifest.json`、`ir/backend.ir.yaml`、`ir/frontend.ir.yaml`、
`backend/app/Http/Controllers/Api/SalesOrderController.php`（仅 laravel-cap）。

差异内容为 `copy_scalar_columns` / `line_field_columns` 中
`tenant_id` / `product_id` 两行的**先后位置互换**。三项独立证据证明这是既存抖动：

1. **同一二进制**（`/tmp/scc-fix`，修复后）连续 6 次编译
   `SalesOrderController.php` → 出现 **3 个不同 md5**（4/1/1 分布）。若差异由修复引入，同一产物不可能自变。
2. **修复前二进制**（`/tmp/scc-nofix`，临时移走模板后现编）连续 8 次 → 出现 **2 个不同 md5**，
   且与修复后变体集**有交集**（`41c342f6…`、`db96ea81…` 同时出现在两侧）。**修复前就在抖。**
3. **根因定位**：`internal/pass/documentflow_lower.go:93`
   `for src, dst := range fieldMap {` —— 遍历 Go map，顺序随机。
   同一模式亦见 `crud_backend_vm.go:518` 附近对 map 的遍历。
   跨 16 次编译（修复前后各若干次）取该文件**排序后行集合**，哈希种类数 = **1**，
   即**内容恒定，仅行序抖动**。

结论：`led-erp-full` 的差异 100% 由既存 map 迭代顺序不确定导致，
**新增的模板文件不在该路径上**（模板只在 `vm.SoftDeletes` 非空时被读取，
而 `led-erp-full` 无 `soft_delete`）。已登记为 §5 发现 F3，**不在本任务范围**。

---

## 5. 发现（缺陷范围外，仅记录不处理）

| # | 发现 | 证据 | 建议归属 |
|---|---|---|---|
| **F1** | **软删除「列就位、trait 缺失」**：迁移生成 `$table->softDeletes()`，但 `model.php.jet` 不输出 `use SoftDeletes`，Eloquent 层不会软过滤，删除仍走 `$model->delete()` 硬删。 | `grep -rn "SoftDeletes" templates/` 仅命中 `soft_delete*` 文件名，无 trait；生成产物 `Partner.php` 无该 trait。`docs/examples/led-erp/realsee-mapping.md:54` 已登记「不渲染（生成端仍硬删除）」。 | 能力补全；涉及 `modelVM` 承载 SoftDeletes 标记，**属 S3a Pattern 语义范围**，本次不碰。 |
| **F2** | **`laravel-cap/overlays/columns/soft_deletes.php.jet` 是死文件**：文件存在但 `registry.yaml` 未注册 `soft_deletes` 列键，无任何代码路径引用。 | Python 二次验证 registry `columns:` 段含 id/string/enum/foreignId/integer/boolean/timestamp/decimal，**无** `soft_deletes`；全仓 `*.go`/`*.yaml` 无引用。 | 清理或补注册；与本缺陷无关，**故意不删**（避免范围外改动）。 |
| **F3** | **产物非确定性（`led-erp-full`）**：`documentflow_lower.go:93` 遍历 map 导致 `copy_scalar_columns` / `line_field_columns` 顺序随机，进而抖动 `backend.ir.yaml`、`frontend.ir.yaml`、`.scc-manifest.json`、`SalesOrderController.php`。 | 同一二进制 6 次编译得 3 个 md5；修复前二进制 8 次得 2 个且与修复后有交集；排序后行集合哈希种类 = 1。 | 独立缺陷。建议对 `lineFieldMap` / `CopyScalarColumns` 排序后输出。**注意 `conformance` 的 `level2.determinism` 用例当前通过**，说明该样例不含 document-flow 线复制，故此缺陷未被现有闸门覆盖。 |
| **F4** | **能力覆盖不均**：`laravel-cap` 有 `policy.php.jet` 而 `laravel` 没有；`laravel/target.yaml` 也不声明 `policy`。因 `defaultBackendCRUDPaths()` 的 `Policy` 默认为空，`laravel` 不 emit policy——**这一项是自洽的**（有权限的样例本就配 `laravel-cap`）。 | `crud_backend.go:229` `if paths.Policy != "" && ...`；两个 `target.yaml` 对比。 | 与 R3 相关，本次不处理。 |
| **F5** | 计划文档对 R2 的**根因描述有误**：`README.md:147` 与 `S3-0-estimate.md:689` 称根因含「`backendPathsFromStep` 漏覆盖分支」。实际该「漏覆盖」**不是根因**——正因为没有覆盖分支，`SoftDeletesMigration` 才恒为非空并触发渲染；真正根因仅是 `laravel` 少一个模板文件。 | §1.2 实测：缺覆盖分支是 emit 得以发生的前提，而非缺陷本身。 | 已在本报告更正；**计划文档由主 agent 统一维护，本次未修改**。 |

---

## 6. 未完成项

| # | 项 | 原因 |
|---|---|---|
| U1 | `php -l` 校验生成迁移 | 本机**无 PHP**（`which php php8 php8.3` 均无结果，homebrew 路径亦无）。替代证据：①模板与**已在生产编译路径上运行**的 `laravel-cap` 版本逐字节相同；② 10 项结构性检查全通过（PHP 开标签、花/圆括号配平、无未解析 `{{ }}` 占位符、匿名类 `new class extends Migration` 唯一、`up()`/`down()` 齐备、`softDeletes()`/`dropSoftDeletes()` 正确、表名单引号）；③ 生成产物与 `laravel-cap` 同名文件 `diff` 完全一致。判定：**PHP 语法成立**，但**未经真机 `php -l` 验证**，如实声明。 |
| U2 | 修复 F1（模型 `SoftDeletes` trait） | 需改 `modelVM` 承载，属 S3a Pattern 语义范围，本次授权明确排除。 |
| U3 | 修复 F3（map 迭代非确定性） | 独立缺陷，范围外；本次仅证明其与本修复无关。 |
| U4 | 更新 `README.md:147` / `S3-0-estimate.md:689` 的 R2 根因描述 | 计划文档由主 agent 统一维护，明令禁止修改。已在 §5F5 给出更正内容。 |

---

## 7. 复现命令汇总

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
go build -o /tmp/scc-fix ./cmd/scc        # 一律现编到 /tmp
/tmp/scc-fix conformance                  # 42/42, exit 0
go test ./...                             # 5 处既存失败，无新增
/tmp/scc-fix compile examples/led-erp -o /tmp/r2-check --backend laravel   # 修复前失败 → 现成功
gofmt -l internal/render/pipeline/soft_delete_test.go                      # 无输出
```

改动文件仅两个：新增模板 + 新增测试，**零Go 源码改动**。