# jet map 迭代顺序缺陷修复（model casts() 键序抖动）

- **缺陷**：Go map 迭代顺序直达 Laravel model 产物，`casts()` 键序每次编译可能不同
- **修复点**：`internal/render/pipeline/crud_backend_vm.go`（产生点，未在渲染/模板层掩盖）
- **分支 / worktree**：`integrate/sc-mini` @ `integrate-sc-mini` worktree
- **改动文件**：1 个源文件 + 2 个模板 + 1 个新测试 + 本报告
- **新增诊断码**：无
- **触碰 SC / PARENT**：无
- **`--presentation` flag**：该flag 不存在（`unknown conformance argument: --presentation`），故无 67/67 项

---

## 1. 复验：缺陷成立

用团队 lead 给的复现命令独立跑了一遍（改前二进制 `git show HEAD` 状态）：

```
$ for i in $(seq 1 12); do ... find "$O/out" -name "Receipt.php" -exec md5 -q {} \; ... done | sort | uniq -c
   11 0e0f18c4c590c8e3ed54ce80f8c0601c
    1 e2de7a31a754c6c3c2b7d00f33b71d12
```

12 次出2 种哈希 ⇒ 复现成立。`Receipt` 有 2 个 enum 字段（`method`、`state`）⇒ 恰好 2 种可能序，与观测一致。

### 1.1 根因（已在依赖源码中定位，非推测）

`templates/{laravel,laravel-cap}/overlays/model.php.jet:35` 用 `{{- range k, v := .Casts }}` 遍历
`modelVM.Casts map[string]string`。

**关键事实复核**：jet v6 **不会**像 `text/template`那样对 map key 排序。已在模块源码中定位到确切实现：

| 位置 | 内容 |
|---|---|
| `CloudyKit/jet/v6@v6.3.2/exec.go:30` | `SortedKeys()` 只服务于 `VarMap`（变量作用域），与map **值**的遍历无关 |
| `CloudyKit/jet/v6@v6.3.2/ranger.go:96-99` | `mapRanger.Setup` → `v.MapRange()`，即 `reflect.MapIter` |
| `CloudyKit/jet/v6@v6.3.2/ranger.go:101-109` | `Range()` 直接 `r.iter.Next()`，**全程无排序** |
| `CloudyKit/jet/v6@v6.3.2/ranger.go:75-84` | 对比：`sliceRanger` 按下标 `r.v.Index(r.i)` 走 ⇒ 有序 |

`reflect.MapIter` 就是 Go 运行时**故意随机化**的 map 迭代器。团队 lead 的判断成立。

### 1.2 「只有这一处」复核（独立枚举，未只搜单一模式）

枚举了 `templates/` 下**全部** 91 处 `{{ ... range }}`，逐一分类：

- **`range k, v := X`（双变量 ⇒ map 语义）**：仅 2 处，均为 `.Casts`（`laravel` 与 `laravel-cap` 的 `model.php.jet:35`）
- **其余全部为 slice 遍历**：`range .Columns` / `.Only` / `.EnumValues` / `.Defaults` / `.Relations` /
  `.Computed` / `.Constraints` / `.Transitions` / `.FieldMaps` / `.Roles` / `.Actions` / `.Indexes` /
  `.Fields` / `.Narrowing` / `.Rules` / `.Derives` / `.CopyScalars` / `.LineFieldMap` /
  `.TransitionHooks` / `.DeriveImports` / `.Pages` / `.Menus` / `.Values` / `.Blocks` /
  `.SearchFields` / `.Lifecycle.Transitions` / `.ReadonlyFields` / `.Keys`

⇒ 与团队 lead 的结论一致，**全仓无第二处map 遍历**。

---

## 2. 修法选择

### 选定：**A. 在 Go 侧产出有序数据**（`Casts` 从 `map[string]string` 改为排序后的 `[]castVM`）

```go
type modelVM struct {
	...
	Casts     []castVM   // 原 map[string]string
	...
}

// castVM 是model casts() 的一项：物理列名 + PHP cast 类型。
// 用切片元素而非 map 条目，是因为模板要 range 它：jet v6 不像 text/template
// 那样排序 map key（其 map ranger 走 reflect.MapIter，即Go 故意随机化的
// map 迭代顺序），map 会让同一输入的 casts() 键序在多次编译间漂移。
type castVM struct {
	Column string
	Type   string
}
```

`toModel` 里：enum 列先收进局部 `map[string]string`（**只为去重**），再按列名排序后展平：

```go
castTypes := map[string]string{}
...
castTypes[f.Column] = "string"
...
castColumns := make([]string, 0, len(castTypes))
for column := range castTypes {
	castColumns = append(castColumns, column)
}
sort.Strings(castColumns)
for _, column := range castColumns {
	m.Casts = append(m.Casts, castVM{Column: column, Type: castTypes[column]})
}
```

模板（两个target 同一处改动）：

```diff
-{{- range k, v := .Casts }}
-            '{{ k }}' => '{{ v }}',
+{{- range .Casts }}
+            '{{ .Column }}' => '{{ .Type }}',
```

### 2.1 选 A 而非 B 的理由（DRY / KISS）

| 判据 | A（改数据结构） | B（保留 map + 加已排序派生字段） |
|---|---|---|
| **DRY** | ✅ 单一真相源：模板只有一个可遍历的 cast 载体 | ❌ 两个字段并存，必须靠注释维持「二者关系」，任何新增消费点都可能挑错那个 |
| **KISS** | ✅ 删掉一个 map，净增 1 个 2 字段结构体 | ❌ map 与派生切片并存，等于把同一个事实存两份 |
| **防复发** | ✅ map 在类型上就不可能再被 `range` | ❌ map 仍留在结构体里，未来有人 `range` 它就静默复发 |
| **YAGNI** | ✅ 不为「将来可能有人读 map」预留字段 | ❌ 那个假想需求就是 YAGNI 禁止的 |
| 改动面 | 与消费点数相同（2 个模板 + 1 处构造） | 同样 2 个模板 + 1 处构造**再加**一处派生 |

选 A 的决定性理由：**唯一的消费者就是这两个模板，而它们要的本来就是「有序的键值对列表」**。
B 会保留一份没有任何合法用途的 map，只为了让未来可能出现的错误读法看起来无害——那不是防御，是把
类型系统该拦的错误挪进注释里。

### 2.2 被排除的选项

- **C. 在模板层排序**：团队 lead 不推荐，我同意，且理由比「不推荐」更强——
  jet v6 的模板层没有可用的排序构造（`SortedKeys` 是 `VarMap` 的方法，不是模板函数），
  要在模板里排序就得先在 Go 侧注册自定义函数，即**为同一个排序做两套机制**。
  更本质的问题：把「map 迭代无序」这一**数据层不变量违反**升级成渲染层问题，
  与 `65a360e` 确立的判断（修复落在产生点，不在下游掩盖）直接冲突。
- **在 Go 侧排序后仍以 map 传给模板**：这正是当前缺陷本身——模板仍会 `range` map，
  重新引入随机迭代顺序。等于什么都没做。
- **给 `Casts` 加 `sort` 但保留 map 类型**：同上，不成立。

### 2.3 排序键的选择（沿用 `65a360e` 的判据）

排 **列名**（原 map 的 key），不排 `Type`。理由与 `65a360e` 一致：map key 的唯一性由构造保证，
排序后即为全序，无需 tie-break；而 value 恒为 `"string"`（唯一写入点），排它没有信息量。

### 2.4 为何仍保留一个局部 map（不是「没改成 A」）

这是 `toModel` 内部的**局部变量**，不出函数、不进模板，因此不构成模板层的 map 遍历。
它承担的是**去重**职责：`ColumnFor`（`internal/pass/normalize.go:18-30`）在字段无声明列时
回退返回字段名，理论上两个字段可落到同一物理列；map 保证不输出重复 casts() 键。
先在 map 上取键、排序、再查值，去重语义与修复前**逐字节等价**，且排障时去重与排序两件事各自独立可读。

---

## 3. `Casts` 消费点完整清单（选 A，故必须穷举核实）

`grep` 全仓（`.go` + `.jet`，排除 `docs/`）得**全部** 5 个引用点，其中生产侧 3 处、消费侧 2 处：

| # | 位置 | 角色 |
|---|---|---|
| 1 | `internal/render/pipeline/crud_backend_vm.go:64` | 结构体字段声明（**唯一声明**） |
| 2 | `internal/render/pipeline/crud_backend_vm.go:348` | `toModel` 内 `Casts: map[string]string{}` 初始化 |
| 3 | `internal/render/pipeline/crud_backend_vm.go:360` | `m.Casts[f.Column] = "string"` 唯一写入点 |
| 4 | `templates/laravel/overlays/model.php.jet:30,35` | `len(.Casts)` + `range k, v := .Casts` |
| 5 | `templates/laravel-cap/overlays/model.php.jet:30,35` | 同上 |

**无其它消费方**，特别核实了：
- `findModelVM`（同文件 693 行）只按 `Name` 查模型，不碰 `Casts`
- 无 `castVM`/`.Casts` 的测试引用（新增测试除外）
- `narrowingCasts` / `narrowingVM` 是 FormRequest 的数值收窄，**与 model casts 无关**，同名易混，已排除
- 前端 target（`vue` / `vue-cap`）不消费 model VM，`casts()` 无前端对应物

⇒ 类型从 `map` 改为 `[]castVM` 是**闭合**改动，无需兼容层。

---

## 4. 两个 target 的受影响情况

**均受影响，且结构完全同构**，因此平行修复无障碍：

| target | `casts()` 的 model 数（`led-erp`） | 模板是否遍历 map |
|---|---|---|
| `laravel` | 8 | 是（`model.php.jet:35`） |
| `laravel-cap` | 8 | 是（`model.php.jet:35`） |

关键点：两个 target **共用同一个 `renderBackendCRUD` → `buildViewModel` → `toModel`**
（`crud_backend.go:60` 是唯一入口），且两个 `model.php.jet` 的 `casts()` 区域**逐字节相同**。
⇒ 一个 Go 侧改动 + 两处同形模板改动即可覆盖，无需为某个 target 单独处理。

**样例覆盖面**：全部 6 个样例都产 `casts()`（`laravel` target）：
`crm` 2 · `led-erp` 8 · `led-erp-full` 7 · `lookup-demo` 1 · `procurement` 2 · `quote-to-cash` 4。

---

## 5. 测试设计：确定性断言

新增 `internal/render/pipeline/casts_determinism_test.go`（`package pipeline_test`，与
`soft_delete_test.go` / `bigint_test.go` 同风格，用 `pipeline.RunBackend` + 遍历
`templates/*/target.yaml` 覆盖**所有** backend target，新增第三个 target 会自动纳入）。

### 5.1 关键设计：断言具体序，而非两次产物一致

**为什么不采用 e2e「两棵输出树逐字节相同」**——这正是 `65a360e` 踩过的坑：概率性缺陷下
flaky red 当不了闸门。本例中 `Receipt` 只有 2 个 cast 键，两次编译偶然同序的概率是 **1/2**；
测试夹具若用 2 键，两次比较式断言**有一半概率假绿**。

**因此断言的是「渲染出的键序逐项等于期望的字典序」**：

```go
wantEnumCastColumns = []string{"alpha", "beta", "mu", "zeta"}
```

这个断言在任何非字典序输出下都失败 ⇒ 不存在「靠运气通过」的路径。

**夹具刻意用非字典序声明**（`zeta, mu, alpha, beta`）：若夹具本身已按字典序声明，
一个「原样透传、不排序」的实现也能满足同一断言，测试就失去区分力。
声明序（zeta,mu,alpha,beta）≠ 期望序（alpha,beta,mu,zeta）⇒ 断言的是一个真实的转换。

### 5.2 两个测试

| 测试 | 作用 |
|---|---|
| `TestOfficialBackendTargetsRenderSortedModelCasts` | 对每个 backend target 渲染，逐项断言键序 == `want`。确定性断言，**变异必红** |
| `TestModelCastsOrderIsStableAcrossRuns` | 每个 target 连渲 50 次，每次逐项断言同一序。区分「排序」与「这次碰巧是排序」 |

第二个测试的依据：Go 对**每条 range 语句**独立随机化迭代起点，故若产物仍由 map 承载，
50 次不可能全落在同一个序上。

---

## 6. 变异验证：红/绿证据

### 变异体 1：只抽掉 `sort.Strings`（保留类型改动）

```
$ for i in $(seq 1 12); do go test ./internal/render/pipeline/ -run "Casts"; done
第 1..12 次: FAIL   ✅✅✅✅✅✅✅✅✅✅✅✅     （12/12 红）
```

失败信息**直接指认出错位置**：

```
casts_determinism_test.go:142: laravel:     casts() entry 2 = "zeta", want "mu"    (full: [alpha beta zeta mu])
casts_determinism_test.go:142: laravel-cap: casts() entry 0 = "mu",   want "alpha" (full: [mu alpha beta zeta])
```

⇒ 证明断言卡的是**顺序本身**，不是「两次恰好一样」。

### 变异体 2：完整回退到修复前（`git show HEAD:` 的 map 版本 + 原模板）

```
第 1..12 次: FAIL   ✅✅✅✅✅✅✅✅✅✅✅✅     （12/12 红）
```

⇒ 证明测试守的是**整条链路**（VM 类型 + 产生点 + 两个模板），而非某一行。

### 恢复后

```
$ go test ./internal/render/pipeline/ -run "Casts" -v
--- PASS: TestOfficialBackendTargetsRenderSortedModelCasts (0.04s)
    --- PASS: .../laravel (0.02s)
    --- PASS: .../laravel-cap (0.02s)
--- PASS: TestModelCastsOrderIsStableAcrossRuns (1.57s)
    --- PASS: .../laravel (0.79s)
    --- PASS: .../laravel-cap (0.77s)
ok
```

**两次变异、每个 12/12 红，恢复即绿——非概率红。**

---

## 7. 采样验证：哈希种数

修复后（`examples/led-erp`，`Receipt.php`）：

| 采样次数 | 哈希种数 |
|---|---|
| 12（修复前对照） | **2** |
| 20（修复后） | **1** |
| 30（最终，闸门复跑） | **1** |

扩大到**全部 6 样例 × 2 target 的整树指纹**，每个组合连编 12 次：

| 样例 | laravel | laravel-cap |
|---|---|---|
| led-erp | 1 | 1 |
| led-erp-full | 1 | 1 |
| crm | 1 | 1 |
| procurement | 1 | 1 |
| quote-to-cash | 1 | 1 |
| lookup-demo | 1 | 1 |

⇒ **12/12 组合均为 1 种哈希**。

---

## 8. 产物 diff逐行归因

### 8.1 方法

`base_snap2`（改前）用**改前二进制 + 从 HEAD 导出的原始模板**（`git archive HEAD templates`，
经 `-templates` 指定）生成；`new_snap`（改后）用改后二进制 + 工作树模板生成。
两者各 1809 个文件。

```
Only in base: 0
Only in new:  0
内容不同:     0
```

⇒ **逐树 diff 零差异**：无新增/丢失文件，无内容变化。

### 8.2 零差异不是「碰巧」，而是归因结论

单次快照全等可能是因为那一次采样恰好落在字典序上（2 键时概率 1/2）。因此另做两件事：

**(a) 证明基线确实抖动**：旧二进制 + 原始模板，对全部 12 个「样例 × target」组合各采样 **8 次**，
收集每个 model 文件观测到的 `casts()` 键序：

```
含 casts() 的 model 文件（样例×target 维度）: 48
基线 8 次采样中出现多种序的文件数: 4
   led-erp laravel     Lead.php    -> [('source','state'), ('state','source')]
   led-erp laravel     Receipt.php -> [('method','state'),  ('state','method')]
   led-erp laravel-cap Lead.php    -> [('source','state'), ('state','source')]
   led-erp laravel-cap Receipt.php -> [('method','state'),  ('state','method')]
```

（其余 44 个维度含 0 或 1 个 cast 键，1 键时序唯一，故本就不抖动——**这与
「12 次 2 种哈希」不矛盾**：只有 2 键的模型才会抖。）

**(b) 证明差异只在 `casts()` 块内、且只是行序**：对 48 个含 `casts()` 的文件，
把 `casts()` 数组体抠掉后取 MD5，与改前逐个比对：

```
检查 48 个文件：新序非字典序=0     casts 块外有差异=0
```

⇒ **归因结论**：修复对产物的影响**恰好且仅为** `casts()` 数组内键的行序，并使其固定为字典序。
`casts()` 块以外**逐字节相同**，文件集合**完全一致**，无任何其他差异。
（字典序下产物与改前「恰好同序」的那次采样相同，故 `diff -r` 表现为零差异——这正是
「只有行序变化、无其他差异」的期望形态。）

---

## 9. 硬闸门

| 闸门 | 结果 |
|---|---|
| `go build -o /tmp/scc-f1 ./cmd/scc` | OK |
| `/tmp/scc-f1 conformance` | **49/49**，exit **0** |
| `/tmp/scc-f1 conformance --presentation` | flag 不存在（`unknown conformance argument`），无 67/67 项 |
| `go test ./...` | **0 处失败**，14 个包全绿 |
| `go vet ./internal/...` | exit **0**，无输出 |
| `gofmt`（改动的源文件） | 状态与基线**完全一致**（见 §10） |

与基线对比：conformance 仍 49/49、`go test ./...` 仍 0 失败 ⇒ **未新增失败**。

---

## 10. gofmt 基线处理（按要求未整体 `-w`）

团队 lead 指出该文件在 HEAD 上本就 gofmt 不干净。**已先确认改前状态**：

```
$ git show HEAD:internal/render/pipeline/crud_backend_vm.go | gofmt -l /dev/stdin
/dev/stdin          ←确认改前即不干净
```

差异为 `deriveVM` 结构体字段对齐 + `RederiveOnce:` 一行，共 **2 个 hunk**。

**未执行 `gofmt -w`**，改后复核 gofmt 差异与基线**逐字节相同**：

```
$ diff <(gofmt -d /tmp/base_vm.go | grep -E '^[+-]' | grep -v '^[+-][+-]') \
       <(gofmt -d  .../crud_backend_vm.go | grep -E '^[+-]' | grep -v '^[+-][+-]')
（无输出）→ 未引入新的 gofmt 问题，基线的 20 行无关空白保持原样
```

新增测试文件本身 gofmt 干净（仅补了缺失的文件末换行，属本任务新建文件）。

---

## 11. 发现（范围外，未处理）

1. **ir/*.yaml 不受影响**。`Casts` 只存在于 model VM，`grep -rn "Casts" internal/tir/` 为空
   ⇒ 从不进入 BackendIR/FrontendIR 的 YAML 序列化路径。故本次抖动**仅限 PHP model 产物**，
   与 `65a360e`（那条曾波及 IR 产物）影响面不同。这缩小了本次修复的爆炸半径。
2. **⚠️ 同一缺陷的第二个实例，且是可实测复现的活bug（范围外，未修，建议独立短任务）**

   `buildViewModel` 里有第二处无序 map 遍历：`crud_backend_vm.go:275` 的 `softByName`
   （`map[string]softDeleteVM`），在 `crud_backend_vm.go:293` 被
   `for _, sd := range softByName` 展平进 `vm.SoftDeletes`。

   我最初以为它无害（以为两个 target 都没启用 soft-delete 迁移路径、模板也不遍历
   `SoftDeletes`）——**这个判断是错的**，实测推翻了它：

   - `defaultBackendCRUDPaths()`（`crud_backend.go:43`）**确实**默认设置了
     `SoftDeletesMigration`，且 `crud_backend.go:243` 的发射分支**确实**会执行；
   - `soft_delete_migration.php.jet` 不遍历 `SoftDeletes`，但发射端用
     **切片下标当文件名序号**：`crud_backend.go:244-248`
     `"index": fmt.Sprintf("%02d", i+1)`。⇒ **map 顺序直接变成文件名里的 `01`/`02`**。

   探针实测（构造 2 个 `soft_delete` 实体，各 target 连渲 40 次，
   统计「文件名+内容」组合数）：

   ```
   laravel:     40 次渲染得到 4 种组合
   laravel-cap: 40 次渲染得到 4 种组合
     ..._01_add_soft_deletes_to_alpha.php   /  ..._02_..._to_beta.php
     ..._01_add_soft_deletes_to_beta.php    /  ..._02_..._to_alpha.php
   ```

   ⇒ **`_01`/`_02` 前缀在 alpha/beta 之间随机对调**，同一输入产生不同**文件名**。
   这比本任务的 `casts()` 行序问题更严重：行序抖动只影响 diff 可读性，
   **文件名抖动会破坏迁移的执行顺序**（`0001_..._alpha` 与 `0001_..._beta` 互换了先后）。

   **当前 6 个样例不可见**，因为只有 `led-erp` 声明了 1 个 `soft_delete` 实体，
   而单元素 map 的迭代序唯一 ⇒ `{{index}}` 恒为 `01`。**一旦出现第2 个 soft-delete 实体即触发。**

   按「只碰非改不可的地方」与停止条件**未改动**，仅报告。
   修法与本任务同构（`buildViewModel` 里排序后再展平），但它会改产物文件名，
   属需要独立评估的变更。
3. **`conformance --presentation` flag 不存在**（见 §9），故 67/67 一项无法执行。

---

## 12. 未完成项

- 无。修法、两个 target、确定性测试、变异验证、采样验证、产物归因、硬闸门均已完成。
- §11.2 的 soft-delete 文件名抖动按范围约定未修。它是**实测可复现的活缺陷**
  （非潜伏），且涉及产物改名，建议作为独立任务评估。