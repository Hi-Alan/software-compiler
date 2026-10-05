# bigint 支持：backend 列类型与 Laravel overlay

**任务**：打通 `bigint` 在 backend 渲染链路的可用性（RFC-0017 §4.4.1 记录的 F1 前置缺口）。
**性质**：**类型可用性**，**不是** D2 / RFC-0017 批次 2 的实施。
**日期**：2026-10-04 · 分支 `integrate/sc-mini`

---

## 1. 结论摘要

| 落点 | 处理 | 文件 |
|---|---|---|
| ① schema 类型枚举缺 `bigint` | ✅ 增补 | `schemas/backend.ir.schema.yaml:31` |
| ② `laravel` registry `columns:` 缺 `bigint` | ✅ 增补 1 行 | `templates/laravel/overlays/registry.yaml:26` |
| ③ `laravel` 无 `bigint.php.jet` | ✅ 新建 | `templates/laravel/overlays/columns/bigint.php.jet` |
| ④ `toMigTable` switch 缺 `bigint`（default 静默降级） | ✅ 增补 `case` | `internal/render/pipeline/crud_backend_vm.go:299-300` |
| ⑤ `fieldColType` 白名单 | ⏭️ **判定无需改**（见 §3） | — |
| ⑥ `laravel-cap` 需同步 | ✅ 增补 1 行 + 新建碎片 | `templates/laravel-cap/overlays/{registry.yaml,columns/bigint.php.jet}` |
| ⑦ `field_expand.go` / `lower.go` | ⏭️ **本任务不改**（见 §5） | — |
| ⑧ BIR 侧 `bigint` 痕迹 | ✅ 作为必要性证据（见 §2） | 只读引用，未改 `internal/pattern/` |

**改动量**：`crud_backend_vm.go` **+2 行**；两个 registry 各 **+1 行**；两个新碎片各 1 行；一个测试文件；本报告。
**产物变化**：**零**（§6）。
**未新增诊断码** · **未改** `spec/` · `theory/` · `schemas/business.ir.schema.yaml`。

---

## 2. 必要性证据链：`bigint` 缺的是 backend 支持，不是 BIR 认知

这是本任务存在的前提，值得完整记录，因为它决定了改动该落在哪一层。

`internal/pattern/crud_behaviors.go:98-108`（乐观锁版本字段校验）把 `bigint` 当作**合法字段类型**：

```go
validVersionTypes := map[string]bool{
    "integer": true, "big_int": true, "bigInteger": true,
    "integer_bigint": true, "bigint": true,
    "varchar": true, "string": true,
    ...
}
```

即 **BIR 层已承认 `bigint` 存在**。但同一概念在 backend 列层完全缺失：schema 枚举无它、overlay 无碎片、`toMigTable` 无分支。

**两侧对同一概念的认知不一致** —— 这正是缺口的定位：
不是「要引入一个新概念」，而是「概念已在上层存在，底层渲染链没接住」。
所以正确的修法是**补齐 backend 侧**（本任务），而不是去质疑 BIR 侧或加诊断报错。

实测确认（探针，改动前）：

```
name=id          type="id"
name=amount_minor type="string"   ← bigint 被静默降级
name=note         type="string"
```

---

## 3. `toMigTable` 的 default 静默降级：本任务最危险的一环

`internal/render/pipeline/crud_backend_vm.go:290-317`（改动前）：

```go
switch c.Type {
case "id":       mc.Type = "id"
case "integer":  mc.Type = "integer"
case "decimal":  mc.Type = "decimal"
case "reference": ...
case "enum":     mc.Type = "enum"
case "timestamp": mc.Type = "timestamp"
default:
    mc.Type = "string"      // ← 未知类型静默降为 varchar
}
```

**为什么这是最危险的一环**：

若只改 schema 枚举与 overlay 碎片、漏改此处，则一个 `Type: "bigint"` 的列会走 `default`，
**不报任何错**，生成 `$table->string('amount_minor', 255)`。

危险在于三重叠加：
1. **静默** —— 无 diagnostics、无非零退出，编译「成功」。
2. **产物看着正常** —— migration 文件语法合法、缩进正确、列名正确，人工 review 极易漏看。
3. **错的不是「不够好」而是「类型彻底错」** —— 金额以最小单位存整数会变成字符串字段。
   即便退而用 `integer`（MySQL `INT`），上限也只有 **2147483647**（约 2147 万元），
   正是 bigint 要避开的那个天花板；而静默的 varchar 连「数字」都不是。

因此本任务的测试**必须**断言产物里出现 `bigInteger`、且**显式断言**不含
`$table->string('amount_minor'` / `$table->integer('amount_minor'`——只断言「有 bigInteger」
不足以排除降级（理论上可以同时存在两种列）。

### ⑤ `fieldColType`（`:554`）——判定：无需改

要求是「读上下文判断，不要盲加」。读了上下文，结论是**语义上不需要加**：

```go
// fieldColType maps a TIR resource field type to its list query semantics.
// Non-filterable/sortable field types return "".
func fieldColType(f tir.ResourceField) string {
    switch f.Type {
    case "string", "enum", "reference", "integer", "boolean":
        return f.Type          // 与 default 完全相同
    case "id":
        return ""              // 唯一真正特殊的分支
    default:
        return f.Type          // ← bigint 走这里，已正确返回 "bigint"
    }
}
```

`case` 列表与 `default` **行为完全一致**（都 `return f.Type`），
该列表是「已知可过滤类型」的**文档性白名单**，不是过滤逻辑本身。
`bigint` 落 `default` 已得到 `f.Type == "bigint"`，即**可过滤/可排序**——语义正确。

再加进去是**纯冗余**（与 default 分支等价），不改变任何输出。
另核实了唯一的消费点 `crud_backend_vm.go:490` → `fieldColVM.Type`，
以及 `FilterableMap` 的唯一模板消费点 `laravel-cap/overlays/methods/list.php.jet:24`
—— 那里只用 `Name => Column` 映射，**完全不读 `Type`**，故未知类型不会引发模板问题。

**故本任务不改此处。**（若将来该 case 列表被赋予真实语义，例如「不在列表内则不生成
filterable 白名单项」，届时需同步；届时会有测试失败作为信号。）

---

## 4. 测试如何证明 `bigint` 真能走通（非仅枚举多一个值）

新增 `internal/render/pipeline/bigint_test.go`：
`TestOfficialBackendTargetsRenderBigintColumn`。

**为什么断言渲染产物而不是 switch 语句**：只测 `toMigTable` 的返回值，
或只测「schema 枚举里有 bigint」，都太弱——它们各自只覆盖链路的一环。
断言最终 migration 文件的**字节内容**，一次覆盖三件事：
① `toMigTable` 映射正确 ② registry 键存在 ③ 碎片内容正确。

**测试设计**（照 `soft_delete_test.go` 的成熟范式）：
- 遍历 `templates/*/target.yaml`，筛出 `KindBackend`，**两个 target 都跑**——
  不是只测 `laravel`，因此 `laravel-cap` 漏改也会被捕获。
- 构造最小 BackendIR，含**非空** bigint（`amount_minor`）与**可空** bigint（`fx_minor`），
  可空分支同时验证 `->nullable()` 透传。
- 断言 3 类：`$table->bigInteger('amount_minor')` 存在、
  `$table->bigInteger('fx_minor')->nullable()` 存在、
  **且**不含 `$table->string('amount_minor'` / `$table->integer('amount_minor'`。

### 变异测试：证明测试真的有牙齿

「测试通过」本身不足以证明测试有效。逐项撤掉修复，确认测试**变红**：

| 变异 | 结果 |
|---|---|
| 撤掉 `toMigTable` 的 `case "bigint"` | ✅ FAIL，报 `contains "$table->string('amount_minor'" — bigint was downgraded` |
| 撤掉 `laravel` registry 的 `bigint` 键 | ✅ FAIL，报 `columns.bigint: not registered in .../laravel/overlays/registry.yaml` |
| 撤掉 `laravel-cap` registry 的 `bigint` 键 | ✅ FAIL，报 `columns.bigint: not registered in .../laravel-cap/...` |
| 把 `bigint.php.jet` 内容改成 `string('...', 255)` | ✅ FAIL，报 missing `$table->bigInteger('amount_minor')` |

第 2、3 行同时**实测确认了落点 ⑥ 的判断**：`laravel-cap` 若不同步，
`reg.Preflight("columns", keys)`（`crud_backend.go:141`）会直接让整个编译失败。
第 1 行的报错信息正是静默降级被捕获的证据——若只写「有 bigInteger」一条断言，
这一变异不会被捕获（因为其它列仍会渲染 bigInteger）。所有变异均已还原并复跑通过。

---

## 5. `field_expand.go` 的取舍：是否留下「有类型无产生点」

**明确回答：本任务不改 `field_expand.go`，因此确实留下了「有类型无产生点」，
且这是刻意的、已知的、有归属的缺口，不是疏漏。**

**为什么不改**：改它等于实施 D2（`money` 由 `decimal(19,2)` 改为整数存储），
那是 RFC-0017 批次 2 的内容，超出「打通类型可用性」的范围。
且 D2 已由 owner 批准——**正因为已批准，才更需要先把前置缺口（F1）补上**，
否则批次 2 一旦实施就会在 render 阶段失败。顺序不能颠倒。

**现状实测**（临时样例，`mktemp -d`，输出目录在输入目录之外，已清理）：

```yaml
- name: amount   type: money     currency: CNY
- name: qty      type: quantity  unit: pcs
```
两个 target 产物：
```php
$table->decimal('amount', 19, 2);
$table->decimal('qty', 19, 2)->nullable();
```
→ 仍走 decimal，**无 bigInteger**。与预期一致。

**「有类型无产生点」的性质**——与 GAP-006 并不等同，需要区分：

| | GAP-006 类缺口 | 本任务的「无产生点」 |
|---|---|---|
| 消费点 | **不存在** | **存在且已就绪**（toMigTable + overlay + 测试） |
| 谁阻塞 | 声明了没人用 | 没人声明，但**一旦有人声明就能用** |
| 风险 | 死代码，可能误导 | 未来 `field_expand.go` 只需改**一处**（`Type: "decimal"` → `"bigint"`） |

即：这是**前置依赖已备齐、只待启用**的状态，而非悬空声明。
风险可控且方向明确。

**但必须留痕**（不能默默留着）——已在 §7 记为未完成项 F-2，并在此显式标注：
`field_expand.go:37/:43/:54`（`decimal` / `money` / `quantity` 三个 case 产出的
`Type: "decimal"`）是批次 2 的**唯一**改动点。批次 2 开工时，**本测试即为其验收闸门**：
若只改 `field_expand.go` 而忘了 backend 侧，本测试会立刻失败——
**这正是本任务要在批次 2 之前存在的主要价值**。

### ⑦ `lower.go:256` / `:477` —— 无需改

已读两处上下文：`:256` 是 BIR 字段类型 → `tir.Column.Type` 的转换，
`:477` 是约束生成。两者都按 **BIR 字段类型**（`string`/`enum`/`integer`/…）分派，
而非 backend 列类型。`bigint` 目前不是 BIR 字段类型
（`schemas/business.ir.schema.yaml:147` 的 field type 枚举无它，且本任务禁止改该文件），
故两处都不会遇到 `bigint`，**改了反而是死代码**。批次 2 若引入 BIR `bigint` 字段类型，
此处才需同步——同样由本测试把关。

---

## 6. 两个 target 的验证方式与产物归因

### 验证方式

1. **测试层**：`TestOfficialBackendTargetsRenderBigintColumn` 自动遍历两个 target，
   均 PASS（`laravel`、`laravel-cap`）。
2. **CLI 层**：临时样例经真实 `scc compile --backend laravel|laravel-cap` 跑通（§5），
   确认无模板层/注册层异常。

### 产物归因：**零变化**

编译全部 6 个样例 × 2 个 target，改动前后逐字节 diff：

```
$ diff -r /tmp/bi-base /tmp/bi-after
>>> 零变化：1809 个文件逐字节一致
```

**这正是预期结果，且它本身是一项证据**：

- 基线产物中 `bigInteger` 出现 **0** 次，改动后仍为 **0** 次。
- 因为 `field_expand.go` 未改，**没有任何样例会产出 `bigint` 列**——
  新增的类型只扩展了「可表达范围」，不改变任何既有映射。
- 若产物**出现**变化，反而说明有既有映射被误改，那才是问题。

**逐行归因**：无需——`diff -r` 递归比对 1809 个文件，无任何输出。

---

## 7. 硬闸门结果

| 闸门 | 结果 |
|---|---|
| `go build -o /tmp/scc-bi ./cmd/scc` | ✅ OK |
| `/tmp/scc-bi conformance` | ✅ **44/44**，exit **0**，0 个 ✗ |
| `go test ./...` | ✅ **14 包 ok，0 处失败**（与基线一致） |
| `gofmt -l`（我新增/改动的 Go 文件） | ✅ 见下 |

**gofmt 的诚实说明**：`gofmt -l` 对 `crud_backend_vm.go` **有输出**，但**不是我引入的**。
已用 `git show HEAD:` 取基线版本逐项比对核实：HEAD 版本同样被 gofmt 标记，
且两者的 `gofmt -d` 差异**除文件名与行号偏移（+2 行）外完全相同**——
问题在 `deriveVM` 结构体的字段对齐（第 117 行附近），与本次改动的第 299 行无关。

全仓共 **44 个** Go 文件 gofmt 不干净（含整个 `internal/pattern/`），
属仓库预先状态。**未顺手格式化**：`gofmt -w` 该文件会改动 20 行与本任务无关的空白，
违反「不要顺手重构」。**新增的 `bigint_test.go` 已 `gofmt -w`，`gofmt -l` 无输出。**

`internal/pattern/` 改动数：**0**（已核验）。

---

## 8. 发现（范围外，未处理）

1. **`crud_backend_vm.go` 的 `deriveVM` gofmt 不干净** —— 预先存在，与本任务无关。
   建议单独开一个「仓库 gofmt 归一」任务处理这 44 个文件，
   **不要**混进功能提交（本任务已刻意避免）。
2. **backend schema 无运行时守卫** —— `internal/bir/schema_consistency_test.go:23`
   的 `TestSchemaContractMatchesRuntimeEnforcer` **只覆盖 `business.ir.schema.yaml`**。
   `backend.ir.schema.yaml:31` 的 `type` 枚举是**纯设计契约**，无任何测试比对其与
   `toMigTable` 的 switch 是否一致。
   这意味着**同类漂移会再次静默发生**：往 schema 枚举加一个后端不认的类型，
   不会有任何测试变红。
   本任务新增的测试**部分**缓解（覆盖 bigint 一条），但根治需要给 backend 列类型
   也加一个「schema 枚举 ⊆ toMigTable switch 分支」的单向守卫。
   超出本任务范围，未实施。
3. **落点 ⑤ 的白名单是死代码** —— `fieldColType` 的 `case` 列表与 `default` 等价（第 3 节）。
   无害，但会误导读者以为它是过滤逻辑。建议将来要么删除、要么赋予真实语义。
   本任务按「不加冗余」处理。

---

## 9. 未完成项（移交）

| ID | 内容 | 归属 |
|---|---|---|
| **F-1** | `internal/pass/field_expand.go:37/:43/:54` 的 `decimal`/`money`/`quantity` 三处 `Type: "decimal"` → `"bigint"` | **RFC-0017 批次 2**（D2 已批准）。改动点唯一；`TestOfficialBackendTargetsRenderBigintColumn` 即其验收闸门 |
| **F-2** | 「有类型无产生点」的登记 | 本报告 §5 已显式留痕。批次 2 完成后自动消解 |
| **F-3** | backend 列类型的 schema↔switch 一致性守卫（§8.2） | 未排期，建议开新任务 |
| **F-4** | 仓库 gofmt 归一（44 文件，§8.1） | 未排期，刻意与本提交隔离 |

**停止条件均未触发**：未改 `spec/` 正文、未改 `schemas/business.ir.schema.yaml`、
未新增诊断码、未改 `internal/pass/field_expand.go`、
`laravel-cap` 与 `laravel` registry 完全同构（可平行加项）、
产物零变化（无不可归因变化）。

---

## 10. 改动清单

```
schemas/backend.ir.schema.yaml                          | 1 +-
internal/render/pipeline/crud_backend_vm.go             | 2 ++
internal/render/pipeline/bigint_test.go                 | 新增
templates/laravel/overlays/registry.yaml                | 1 +
templates/laravel/overlays/columns/bigint.php.jet       | 新增
templates/laravel-cap/overlays/registry.yaml            | 1 +
templates/laravel-cap/overlays/columns/bigint.php.jet   | 新增
docs/planning/integrate-sc-mini/reports/bigint-support.md | 新增
```

`bigint.php.jet` 内容（与 `integer.php.jet` 逐字节同构，仅方法名不同——已 `diff` 验证）：

```
            $table->bigInteger('{{ .Name }}'){{ if .Nullable }}->nullable(){{ end }};
```

Laravel 的 `bigInteger` 对应 MySQL `BIGINT`（64 位有符号，±9223372036854775807），
不设宽度/小数参数，故不需要 `.Scale`。
