# soft-delete 迁移文件名确定性修复报告

**分支**：`integrate/sc-mini`　**基线**：`edf64fe`（model casts 改排序切片）
**范围**：`internal/render/pipeline/crud_backend_vm.go` 的 `buildViewModel` + 新增一个回归测试文件

---

## 1. 缺陷复现的实测输出

### 1.1 代码结构复核

- `crud_backend_vm.go:288` 用 `softByName map[string]softDeleteVM` 收集软删实体（键为表名），
  `crud_backend_vm.go:306` 原为 `for _, sd := range softByName { vm.SoftDeletes = append(...) }`。
- `crud_backend.go:243-251` 的发射分支用切片下标 `i` 当文件名序号：
  `"index": fmt.Sprintf("%02d", i+1)`。
- 路径模板 `defaultBackendCRUDPaths()`（`crud_backend.go:43`）：
  `database/migrations/{{timestamp}}_{{index}}_add_soft_deletes_to_{{table}}.php`。

⇒ **Go map 的随机迭代序直接决定产物文件名。** 这一点与 `edf64fe` 修的 `Casts` 同源，
但后果更重：`Casts` 影响文件内行序（diff 可读性），此处影响**文件名**。

### 1.2 夹具

`mktemp -d` 造临时样例（`/tmp/sd-repro.XXXXXX/in/business.ir.yaml`），输出目录在输入目录之外。
**两个** `delete_semantics: soft_delete` 实体，**刻意非字典序声明**（`Zebra` 在前，`Alpha` 在后）：

```yaml
entities:
  - name: Zebra
    patterns: [crud, {name: crud-behaviors, params: {delete_semantics: soft_delete}}]
    fields: [{name: name, type: string, required: true}]
  - name: Alpha
    patterns: [crud, {name: crud-behaviors, params: {delete_semantics: soft_delete}}]
    fields: [{name: name, type: string, required: true}]
```

### 1.3 修复前连渲 40 次（`--backend laravel`）

```
=== 每个 run 的 (文件名) 分配 ===
run01: _01=..._01_add_soft_deletes_to_zebras.php  | _02=..._02_add_soft_deletes_to_alphas.php
run02: _01=..._01_add_soft_deletes_to_zebras.php  | _02=..._02_add_soft_deletes_to_alphas.php
run03: _01=..._01_add_soft_deletes_to_alphas.php  | _02=..._02_add_soft_deletes_to_zebras.php   ← 对调
...
run09: _01=..._01_add_soft_deletes_to_alphas.php  | _02=..._02_add_soft_deletes_to_zebras.php   ← 对调
...
run39: _01=..._01_add_soft_deletes_to_alphas.php  | _02=..._02_add_soft_deletes_to_zebras.php   ← 对调

=== 40 次的组合分布 ===
   6 20000101000000_01_add_soft_deletes_to_alphas.php
  34 20000101000000_01_add_soft_deletes_to_zebras.php
```

**两种分配都出现了**（6 / 34），文件名在多次编译间确实抖动。

`--backend laravel-cap` 同样连渲 20 次：

```
   2 20000101000000_01_add_soft_deletes_to_alphas.php
  18 20000101000000_01_add_soft_deletes_to_zebras.php
```

⇒ **两个 backend target 都受影响**，不是单 target 问题。

### 1.4 抖动波及 manifest

`diff -r` 两个不同序的 run，差异不限于迁移文件本身，`.scc-manifest.json` 的
`path` 与 `sha256` 列表也一并变：

```
diff -r run1/.scc-manifest.json run3/.scc-manifest.json
269c269
<       "path": "backend/database/migrations/20000101000000_01_add_soft_deletes_to_zebras.php",
>       "path": "backend/database/migrations/20000101000000_01_add_soft_deletes_to_alphas.php",
272c272
<       "sha256": "325253af...761c5"
>       "sha256": "60e04b5c...4ac"
Only in run1/.../migrations: 20000101000000_01_add_soft_deletes_to_zebras.php
Only in run3/.../migrations: 20000101000000_01_add_soft_deletes_to_alphas.php
```

### 1.5 为什么现在不可见（复核结论：成立）

`examples/led-erp` 是唯一声明 `soft_delete` 的样例，且只有 1 个实体：

```
$ ls .../led-erp-laravel/backend/database/migrations/ | grep add_soft
20000101000000_01_add_soft_deletes_to_partners.php
```

**单元素 map 的迭代序唯一 ⇒ 抖动不可见。出现第 2 个 soft-delete 实体即触发。**
这是潜伏缺陷，不是理论风险。

### 1.6 修复后同样连渲 40 次

```
=== 修复后 40 次的 _01 分配 ===
  40 20000101000000_01_add_soft_deletes_to_alphas.php
```

40/40 一致，且 `alphas`（字典序在前）拿 `_01`。
另：修复后 40 份产物两两 `diff -r`，`identical=39 differing=0`。

---

## 2. 修法选择与被排除的选项

### 选定：A —— 在 `buildViewModel` 收集处排序（改产生点）

```go
// Flatten the deduplicated keys in sorted table order. Go randomizes map
// iteration per range, so appending straight from softByName let the
// position of an entity inside SoftDeletes — and therefore the migration
// filename index derived from it — differ between identical compiles.
softTables := make([]string, 0, len(softByName))
for table := range softByName {
    softTables = append(softTables, table)
}
sort.Strings(softTables)
for _, table := range softTables {
    vm.SoftDeletes = append(vm.SoftDeletes, softByName[table])
}
```

**为什么是 A：**

1. **单一真相源**。`vm.SoftDeletes` 是发射端唯一的输入。让它自身有序，
   下标 `i+1` 就成了「有序列表中第 i 个」的同义反复——发射端不需要知道排序规则。
   与刚落地的 `edf64fe`（`Casts` → 排序 `[]castVM`）判断一致。
2. **map 的正当用途被保留**。`softByName` 仍负责去重（同一张表被多个 endpoint 声明时只发一份迁移），
   这与 `toModel` 里 `castTypes` 的角色完全相同。**去重是 map 的正当场景，顺序不是**——
   修复只把「顺序」这一职责从 map 手里拿走，两件事解耦。
3. **与同文件既有写法同构**。`toModel`（`crud_backend_vm.go:381-388`）已是
   「map 去重 → 取出键 → `sort.Strings` → 按序取值」的四步形状，
   本修复照抄该形状，不引入新范式。`sort` 已在 import 中。

### 排除 B：发射端排序

在 `crud_backend.go:243` 处 `sort.Slice(vm.SoftDeletes, ...)`。
**排除理由**：排序规则落在消费者，而数据本身仍是无序的——下一个消费者（或下一个人）
会重新踩同一个坑。`vm.SoftDeletes` 是 `viewModel` 的公开字段，
把「它是有序的」这个属性建立在产生点上，比建立在每个消费者身上更符合 SOLID 的
信息隐藏（把易变细节藏在产生它的模块内）。**属于把类型/数据结构该保证的不变量，
下放成每个调用点的纪律。**

### 排除 C：文件名改用表名派生（去掉 `{{index}}`）

**排除理由（决定性）**：改产物命名。本仓库内虽无 checked-in 产物受影响（见 §3），
但文件名模板 `{{timestamp}}_{{index}}_add_soft_deletes_to_{{table}}.php` 是
**target 契约的一部分**（`BackendCRUDPaths.SoftDeletesMigration`，`crud_backend.go:32`
的 yaml tag `soft_deletes_migration` 公开暴露给 target 作者）。
改它等于要求所有下游 target 同步改路径模板，而 A 已经把抖动完全消除。
**同样的确定性收益，不付这个兼容代价。**

---

## 3. 文件名是否变化及其影响面

### 文件名未变化

按 **表名字典序**分配序号。单 soft-delete 实体的样例里，`_01` 仍是 `_01`：

| 项 | 结论 |
|---|---|
| 产物文件名 | **不变**（单实体场景下下标恒为 `01`） |
| 产物内容 | **不变**（逐字节相同，见 §7） |
| checked-in 产物 | **不存在**，见下 |

### `examples/*/output/` 与 `baselines/` 的核实

team-lead 要求我自行核实，实测如下：

```
$ ls examples/*/     # 全部样例的顶层内容
crm/          → acceptance  business.ir.yaml  presentation.yaml
led-erp/      → README.md  acceptance  business.ir.yaml
led-erp-full/ → acceptance  business.ir.yaml
lookup-demo/  → business.ir.yaml
procurement/  → acceptance  business.ir.yaml
quote-to-cash/→ README.md  acceptance  business.ir.normalized.yaml ... (无 output/)

$ git ls-files | grep -E "_[0-9]{2}_(create|add_soft)"
（无输出 —— 仓库里没有任何 checked-in 的生成迁移）
```

⇒ **`examples/*/output/` 目录在本仓库根本不存在**，因此不存在「checked-in 且被引用」的情况。
`baselines/` 只有 `led-erp-handwritten`（手写 PHP 参考工程），
`grep -rn "baselines" --include="*.go"` **零命中**（与 team-lead 实测一致）。

⇒ **即便选 C 也不至于破坏本仓库的 checked-in 产物**，但仍会破坏 target 契约
（§2 排除 C 的决定性理由）。此处如实记录：**C 的影响面比简报预估的小，
但 A 仍然更优——因为 A 不需要任何下游配合。**

---

## 4. 测试的确定性断言设计

新增 `internal/render/pipeline/soft_delete_filename_determinism_test.go`
（仿照 `casts_determinism_test.go` 风格）。

### 4.1 为什么不只用「两次编译产物逐字节相同」

⚠️ **这是今天已踩两次的坑**（`65a360e` 与 `edf64fe`），必须避开。
本缺陷夹具只有 2 个实体 ⇒ 只有 2 种可能顺序 ⇒ **「两次相同」的偶然成立概率 = 1/2**。
用它做断言 ⇒ **flaky red**。因此本测试**完全不含** e2e 逐字节比较。

### 4.2 确定性断言：点名期望的文件名

```go
var wantSoftDeleteMigrations = map[string]string{
    "20000101000000_01_add_soft_deletes_to_alphas.php": "alphas",
    "20000101000000_02_add_soft_deletes_to_zebras.php": "zebras",
}
```

断言发射出的 soft-delete 迁移文件名集合 `slices.Equal` 于上表（排序后比较），
**任一种错误分配都必然失败**，无法靠运气通过。

额外断言**每个文件的 body 里的 `Schema::table('<table>')` 与其文件名中的表名一致**。
理由：下标与表名**同处一个文件名**，若二者配错，文件名*集合*仍可能正确，
只查集合会漏掉「内容与名字不符」这一类错误。

### 4.3 夹具为何用非字典序声明

夹具声明 `Zebra`（表 `zebras`）**在前**，`Alpha`（表 `alphas`）**在后**，
即「声明序 = 逆字典序」。

**若夹基本身已排序**，「原样透传不排序」也能满足同一断言 ⇒ 测试失去区分力。
用逆字典序声明后，「输出为字典序」只可能来自**一次真实的排序**，
透传实现必错。这就是 `edf64fe` 里 `enumCastBackendIR`（`zeta, mu, alpha, beta`）
用同一手法的原因，此处沿用。

### 4.4 两个测试

| 测试 | 覆盖范围 | 断言 |
|---|---|---|
| `TestOfficialBackendTargetsNumberSoftDeleteMigrationsByTableOrder` | 遍历 `templates/*/target.yaml`，`LoadManifest` 后按 `m.Kind != pipeline.KindBackend` 跳过 ⇒ 实测命中 **laravel + laravel-cap** | 期望文件名 + body 表名 |
| `TestSoftDeleteMigrationFilenamesAreStableAcrossRuns` | 两个 target 各连渲 **50 次** | 每次都断言同一份期望文件名 |

第一个测试额外统计 backend target 数量，`seen == 0` 时报错——
防止将来 `target.yaml` 改名导致 glob 落空、测试静默 vacuous pass。

第二个测试是**稳定性检查**：Go 对每条 range 独立随机化，
若到达发射端的仍是无序 map，50 次不可能全落同一序。

---

## 5. 变异验证的红/绿证据

**绿**（修复在位）：

```
=== RUN   TestOfficialBackendTargetsNumberSoftDeleteMigrationsByTableOrder
--- PASS: TestOfficialBackendTargetsNumberSoftDeleteMigrationsByTableOrder (0.04s)
    --- PASS: .../laravel (0.02s)
    --- PASS: .../laravel-cap (0.02s)
--- PASS: TestSoftDeleteMigrationFilenamesAreStableAcrossRuns (1.47s)
    --- PASS: .../laravel (0.72s)
    --- PASS: .../laravel-cap (0.75s)
--- PASS: TestOfficialBackendTargetsRenderSoftDeleteMigration (0.03s)   ← 既有测试，未放宽
ok  github.com/Alan/SoftwareCompiler/internal/render/pipeline  2.132s
```

**红**（`git stash` 撤掉修复，还原为直接 range map），连跑 **10 轮**：

```
round 1: RED (6 failing tests)
round 2: RED (6 failing tests)
round 3: RED (6 failing tests)
round 4: RED (6 failing tests)
round 5: RED (6 failing tests)
round 6: RED (6 failing tests)
round 7: RED (6 failing tests)
round 8: RED (6 failing tests)
round 9: RED (5 failing tests)   ← 少一个是因为该轮随机序恰好对 laravel 目标有利
round 10: RED (6 failing tests)
```

⇒ **10/10 变红，0 轮侥幸变绿。**（round 9 的 5 个失败说明：那一轮 `laravel-cap`
 恰好排到了期望序，但 `laravel` 仍失败 ⇒ 整轮仍红。这正是「按 target 独立判红」
  优于「只测一个 target」的价值。）

失败原文：

```
--- FAIL: TestOfficialBackendTargetsNumberSoftDeleteMigrationsByTableOrder (0.05s)
    --- FAIL: .../laravel (0.02s)
        soft_delete_filename_determinism_test.go:171: laravel: emitted soft-delete migrations
          [20000101000000_01_add_soft_deletes_to_zebras.php 20000101000000_02_add_soft_deletes_to_alphas.php],
          want [20000101000000_01_add_soft_deletes_to_alphas.php 20000101000000_02_add_soft_deletes_to_zebras.php]
    --- FAIL: .../laravel-cap (0.02s)
        （同上）
FAIL	github.com/Alan/SoftwareCompiler/internal/render/pipeline	0.370s
```

验证后已 `git stash pop` 恢复，并与修复版备份 `diff` 确认**逐字节一致**。

---

## 6. 两个 target 的情况

| 项 | `laravel` | `laravel-cap` |
|---|---|---|
| `target.yaml` 是否声明 `soft_deletes_migration` | ❌ 未声明（走 `defaultBackendCRUDPaths()` 默认值） | ❌ 未声明（同左） |
| `overlays/soft_delete_migration.php.jet` | ✅ 存在（`5a74c46` 补齐） | ✅ 存在 |
| 修复前是否抖动 | ✅ 20 次见 2 种分配 | ✅ 20 次见 2 种分配 |
| 修复后是否稳定 | ✅ 40/40 一致 | ✅ 50 次断言全绿 |
| 测试是否都覆盖 | ✅ 两个测试都含 | ✅ 两个测试都含 |

⚠️ 注意 `laravel` 与 `laravel-cap` 的 `target.yaml` 都**没有** `policy` 以外的差异影响本路径；
`backendPathsFromStep` 无 `SoftDeletesMigration` 覆盖分支，故两个 target 的
`paths.SoftDeletesMigration` 恒等于默认值（与 `soft_delete_test.go:46-50` 的既有记录一致）。
**这意味着该缺陷对任何 backend target 都成立，不是某个 target 的配置疏漏。**

---

## 7. 产物 diff 归因

修复前用 `/tmp/scc-sd`（HEAD 版）快照全部样例 × 2 target，
修复后重新编译并 `diff -r`：

```
led-erp/laravel:        diff lines = 0
led-erp-full/laravel:   diff lines = 0
crm/laravel:            diff lines = 0
quote-to-cash/laravel:  diff lines = 0
procurement/laravel:    diff lines = 0
lookup-demo/laravel:    diff lines = 0
led-erp/laravel-cap:        diff lines = 0
led-erp-full/laravel-cap:   diff lines = 0
crm/laravel-cap:            diff lines = 0
quote-to-cash/laravel-cap:  diff lines = 0
procurement/laravel-cap:    diff lines = 0
lookup-demo/laravel-cap:    diff lines = 0
--- 合计差异行数: 0 (0 = 产物逐字节不变) ---
```

⇒ **12 组产物全部逐字节不变**，**无任何差异需要归因**（不存在非顺序性差异）。
这与「文件名不变」的预期一致：单 soft-delete 实体的样例里下标恒为 `01`。

反向证据（抖动确实发生过、且修复后消失）：

```
修复前 run1 vs run3: 8 行差异（迁移文件名 + manifest 的 path/sha256）
修复后 run1 vs run3: 0 行差异
```

---

## 8. 硬闸门

| 闸门 | 结果 |
|---|---|
| `go build -o /tmp/scc-sd ./cmd/scc` | ✅ OK |
| `/tmp/scc-sd conformance` | ✅ **49/49**，exit **0** |
| `go test ./...` | ✅ **0 处失败**（`grep -c '^\(--- \)\?FAIL'` = **0**） |
| `go vet ./internal/...` | ✅ exit **0** |

**未新增失败**（基线同为 49/49 与 0 失败）。

### gofmt 纪律

`crud_backend_vm.go` 在 HEAD 上本就 gofmt 不干净，**未整体 `gofmt -w`**。
改前/改后对比：

```
改后 gofmt diff 的 hunk 头:  @@ -130,20 +130,20 @@   @@ -472,7 +472,7 @@
改前 gofmt diff 的 hunk 头:  @@ -130,20 +130,20 @@   @@ -463,7 +463,7 @@
行数对比:  before: 47  after: 47
```

**hunk 数量、位置性质、行数完全一致**（第二个 hunk 由 `:463` 移到 `:472`，
仅因我在其上方新增 9 行）。⇒ **本次改动未引入任何新的 gofmt 问题。**
新增测试文件 `gofmt -l` 输出为空。

---

## 9. 发现（范围外，未处理）

1. **`.scc-manifest.json` 会记录抖动**。抖动传导到 manifest 的 `path` + `sha256`
   列表（§1.4）。这意味着任何比对 manifest 的下游工具（缓存键、内容寻址构建）
   也会被影响。本修复消除了根因，故 manifest 自然稳定；但**未审计是否存在
   其它独立的顺序敏感字段**（未检查，超出本次范围）。

2. **`vm.Tables`（建表迁移）的序号来自 `backend.Schema.Tables` 切片下标**
   （`crud_backend.go:162-167`）。该切片来自前端 pass 的投影，
   本次**未审计**其顺序是否稳定。若某 pass 用 map 构造 `Schema.Tables`，
   建表迁移会有**同一个缺陷的孪生体**，且后果同样严重（建表迁移顺序决定外键依赖）。
   ⚠️ **建议作为下一个排查项**——同一类根因，同一处修复形状（产出点排序）可直接套用。
   本次**未验证也未修复**，不宣称其有或没有。

3. **`softByName` 的去重键是表名**（`crud_backend_vm.go:288`），
   而 `softDeleteVM` 同时存了 `Model`。理论上两个不同 model 映射到同一张表时，
   只有先到的那个 `Model` 会被保留，且「先到」取决于 endpoint 声明序。
   当前 BIR 投影下 model 与表一一对应，故不可触发；**未改**（YAGNI）。

---

## 10. 未完成项

- 全部完成，无遗留。
- §9.2 的孪生缺陷（`vm.Tables` 序号）**未排查**——明确划在范围外。

---

## 11. 提交文件清单

| 文件 | 变更 |
|---|---|
| `internal/render/pipeline/crud_backend_vm.go` | +11 −2：`buildViewModel` 收集处按表名排序 |
| `internal/render/pipeline/soft_delete_filename_determinism_test.go` | 新增 203 行 |
| `docs/planning/integrate-sc-mini/reports/soft-delete-filename-determinism.md` | 新增（本文件） |

**未触碰**：`spec/`、`theory/`、`internal/pattern/`、`internal/pass/`、
`templates/*`、既有测试断言、`examples/*`。
