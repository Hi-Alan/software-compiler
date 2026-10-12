# R7-1 `pass-split-plan` — `internal/pass` 拆分保留的可执行搬移清单

- **批次**：R7-1（`pass-split-plan`），只出方案与证据，**未在主 worktree 执行任何搬移**
- **基线**：`e746b1e`（分支 `integrate/sc-mini`）
- **隔离实验路径**：`/tmp/r7-1-split`（`git worktree add --detach /tmp/r7-1-split HEAD`）
- **隔离副本检出 SHA**：`e746b1ef8c3466948efed3b392010666edd234e3`（与主 worktree 一致）
- **主 worktree 状态**：全程只读。收尾复核 `git status --short` 仅 3 条 `.workbuddy/` 未跟踪项（进入前即存在），HEAD 仍为 `e746b1e`

> **一句话结论**：`internal/pass` 必须拆分保留——但**保留集比 R6-3 给出的 7 文件 389 行大得多**。
> 实测真实最小保留集是 **11 个生产文件、1370 行**（+3 个测试文件）。
> **R6-3 漏掉的是一整条传递依赖**：`runV2` 不直接调 `ExpandPass`，但它调 `Check()`，
> 而 `Check()` 调 `pass.ExpandPass` / `pass.RelationPass`。R6-3 §2.1 的「函数体内扫符号」方法**结构上查不到这一层**。

---

## 0. 证据口径

| 手段 | 说明 |
|---|---|
| 隔离纪律 | 全部实验在 `/tmp/r7-1-split`。⛔ 未在主 worktree 做任何「改动前/后」对照（只用只读的 `go run ... -o /tmp/...` 取基线产物） |
| 否定性结论复验 | 凡「某符号无人使用」「某文件不 import tir」，均用 shell `grep -E` + Grep 工具**各查一遍**（本轮实际踩中并救回 1 次，见 §2.4） |
| 行为等价 | 拆分前后 v2 IR 产物 `diff -r` 逐字节比对（3 个样例），非「测试绿即等价」 |
| 回归 | 一律走 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`，只读 `PASS`/`FAIL` 摘要行 |
| 本机陷阱复现 | BSD grep 的 `\b` 确实静默返回空（§2.1 实录） |

---

## 1. 判据 1：真实最小保留集（复现 + 修正 R6-3）

### 1.1 起点与 R6-3 一致的部分

在 `/tmp/r7-1-split` 把 `internal/pass` 裁到 R6-3 的 7 文件候选集后，`go vet ./internal/pass/` **第一轮**报出的缺失符号与 R6-3 §2.5 **完全一致**：

```
internal/pass/documentflow_contract.go:50:15: undefined: lineFieldMap
internal/pass/documentflow_contract.go:57:10: undefined: findField
internal/pass/input_contract.go:90:6:      undefined: integerStored
```

补进 `bridge_bir.go` 后 `go vet ./internal/pass/` **exit 0**。
⇒ **R6-3 对「包内自洽」的结论是对的。**

### 1.2 R6-3 的验证方法有盲区：`go vet ./internal/pass/` 只证明**这个包自己**自洽

紧接着跑 `go build ./...`（R6-3 未跑）：

```
# github.com/Alan/SoftwareCompiler/internal/compile
internal/compile/compile.go:130:87: undefined: pass.LowerOptions
internal/compile/compile.go:477:26: undefined: pass.RelationPass
internal/compile/compile.go:483:26: undefined: pass.ExpandPass
internal/compile/compile.go:532:65: undefined: pass.LowerOptions
internal/compile/compile.go:542:55: undefined: pass.LowerOptions
internal/compile/compile.go:546:43: undefined: pass.LowerOptions
internal/compile/compile.go:582:33: undefined: pass.LowerToTargetPass
```

其中 **`compile.go:477`（`pass.RelationPass`）与 `compile.go:483`（`pass.ExpandPass`）是 v2 路径的硬依赖**。

### 1.3 漏项的根因：`runV2` → `Check()` 这条传递边

R6-3 §2.1 的方法是「在 `runV2` 函数体（239–458）内扫 `pass.` 前缀」。
该方法**结构上不可能**发现经由 `Check()` 的传递依赖：

```
runV2 (compile.go:239)
  └─ :256  check, err := Check(opts.InputDir)      ← 区间内，但这一行没有 pass. 前缀
       ├─ :471  Normalize(inputDir)
       │        └─ :518  pass.NormalizePass(doc)     ← 依赖 #1
       ├─ :477  pass.RelationPass(result.Business)  ← 依赖 #2（漏）
       └─ :483  pass.ExpandPass(result.Business, …) ← 依赖 #3（漏）
:266  pass.BuildInputContract(...)                  ← 依赖 #4（唯一被 R6-3 找到的）
```

两种独立检索手段均确认 `Check()` 在 `runV2` 区间内被调用：

| 手段 | 结果 |
|---|---|
| shell `grep -rnE '(compile\.Check\(|[^.A-Za-z_]Check\()'` | `internal/compile/compile.go:256: check, err := Check(opts.InputDir)` |
| Grep 工具 `\bCheck\(` | 同上，另 18 个包外调用点 |

⇒ **推广（本项目第 N 次同型）**：
**「在函数体内扫符号」只能回答直接依赖，不能回答传递依赖。**
依赖面必须以**调用图闭包**为准，而闭包的边界是「被 v2 入口可达的任意深度」。

### 1.4 真实的最小保留集（逐个验证）

把 `ExpandPass`/`RelationPass` 的依赖补齐后再次逐个剔除，暴露出的缺失符号与真实定义位置：

| 缺失符号 | 真实定义位置 | 是否用 `tir` | 归属 |
|---|---|---|---|
| `projectServices` | `service.go:19` | ❌ | ExpandPass 闭包 |
| `checkActionReferences` | `actions.go:70` | ❌ | ExpandPass 闭包 |
| `DeriveActionContracts` | `contract.go:67` | ❌ | ExpandPass 闭包 |
| `checkReportingRanges` | `reporting.go:22` | ❌ | ExpandPass 闭包 |
| `documentFlowMappings` | `documentflow_contract.go:14` | ❌ | BuildInputContract |
| `lineFieldMap` | **`documentflow_lower.go:258`** | ❌ | 桥接 |
| `findField` | **`lower.go:738`** | ❌ | 桥接 |
| `integerStored` | **`field_expand.go:36`** | ❌ | 桥接 |
| `TableName` / `FKName` | `naming.go:22` / `:25` | ❌ | `relation.go:24,29,63` 需要 |

**实测最小保留集 = 11 个生产文件 / 1370 行**（vs R6-3 的 7 文件 / 389 行）：

| # | 文件 | 行数 | 为什么 v2 需要 |
|---|---|---|---|
| 1 | `input_contract.go` | 157 | `BuildInputContract`，v2 直接调（`compile.go:266`） |
| 2 | `documentflow_contract.go` | 78 | `input_contract.go:62` 调 `documentFlowMappings` |
| 3 | `bridge_bir.go`（**新建**） | 57 | 3 个纯 BIR 辅助函数（见 §2） |
| 4 | `normalize.go` | 63 | `NormalizePass`（v2 经 `Check`→`Normalize`） |
| 5 | `expand.go` | 169 | `ExpandPass`（v2 经 `Check`） |
| 6 | `actions.go` | 141 | `ExpandPass:90` 调 `checkActionReferences` |
| 7 | `contract.go` | 411 | `ExpandPass:98` 调 `DeriveActionContracts` |
| 8 | `reporting.go` | 66 | `ExpandPass:105` 调 `checkReportingRanges` |
| 9 | `service.go` | 47 | `ExpandPass:29` 调 `projectServices` |
| 10 | `relation.go` | 145 | `RelationPass`（v2 经 `Check`）+ 产出 `Enrichment` |
| 11 | `naming.go` | 36 | `relation.go` 调 `TableName`/`FKName` |

外加 3 个测试文件（随主体）：`normalize_test.go`(48) / `documentflow_contract_test.go`(33) / `input_contract_composite_test.go`(42)。

**可删的 7 个文件**（实测剪掉后 `internal/pass` 与全仓均绿）：
`lower.go` / `field_expand.go` / `documentflow_lower.go` / `multicompany_lower.go`
+ `lower_order_test.go` / `documentflow_lower_test.go` / `multicompany_lower_test.go`
+ 7 个 v1 测试（`contract_test.go` / `actions_test.go` / `expand_test.go` / `expand_composition_test.go` / `normalize_test.go` 保留 / `multicompany_lower_test.go`）。

> ⚠️ **对 R6-3 §5.1 删除清单的修正**：R6-3 写「删 18 留 7」，且把 `expand.go` / `relation.go` /
> `actions.go` / `contract.go` / `reporting.go` / `service.go` **6 个文件划入「v1 遗产，删」**。
> **这 6 个文件的划分是错的** —— 它们是 v2 经 `Check()` 的硬依赖，删掉 `go build ./...` 立刻红。

---

## 2. 判据 2：3 个桥接函数的性质确认

### 2.1 逐个读函数体

| 函数 | 源位置 | 函数体实际做什么 | 用 `tir`？ |
|---|---|---|---|
| `lineFieldMap` | `documentflow_lower.go:258-284` | 遍历 `sourceLine/targetLine.Fields`，按 `Computed != ""` 过滤，构造 `map[string]string`；两个兜底：`qty→shipped_qty`、空集时返回 `{product:product, qty:shipped_qty}` | ❌ 全程只有 `bir.Entity` / `bir.Field` 字段访问 |
| `findField` | `lower.go:738-745` | 在 `e.Fields` 里按 `Name` 线性查找，返回 `*bir.Field` | ❌ 4 行，纯 `bir` |
| `integerStored` | `field_expand.go:36-46` | 按 `f.Type` 分派，查 `tables.CurrencyScale` / `tables.Member`，返回 `bool` | ❌ 只有 `bir.Field` + `bir.UnitTable` 查询 |

**裁决：R6-3 §2.5 的判断成立** —— 三者逻辑上都是纯 BIR 辅助函数，物理上住在待删的 v1 文件里。

### 2.2 同文件里「用 tir 的邻居」证明它们是可选摘出而非整文件保留

`field_expand.go` 的**其余部分重度依赖 `tir`**：`compositeColumns()`（`:57`）返回 `[]tir.Column`、
`isComposite`/常量块服务于 v1 物理列展开。⇒ 同文件内 `integerStored`（纯 BIR）与
`compositeColumns`（tir）**物理相邻但逻辑独立**，这正是「删文件不搬函数 ⇒ v2 编译失败」的成因。

### 2.3 搬到哪里（判据 5 的建议，详见 §6）

三函数逻辑同族（都是「遍历 BIR 取一个事实」），建议**合并为一个新文件**，而非 R6-3 建议的两个（`bridge.go` + `bridge2.go`）。
R6-3 自己也注明「B 批可合并为单个 `bridge_bir.go`」—— **建议采纳合并版**：同族逻辑拆两文件没有收益，
而两文件会让 reviewer 多查一次。

---

## 3. 判据 3：切 `tir` 的硬证据

裁剪后（保留集 = §1.4 的 11 文件 + 3 测试）：

```
$ go list -deps ./internal/pass | grep 'SoftwareCompiler/internal/tir$'
（无输出）

tir 命中数 = 0
```

**两种独立手段复验**：

| 手段 | 结果 |
|---|---|
| shell `go list -deps \| grep -c 'SoftwareCompiler/internal/tir$'` | `0` |
| Grep 工具搜 `internal/tir"`（在 `internal/pass/` 下） | `No matches found` |

**保留子集的完整依赖列表**（`go list -deps ./internal/pass | grep 'SoftwareCompiler/'`）：

```
internal/trace
internal/diagnostic
internal/expression
internal/patternref
internal/bir
internal/capir
internal/naming
internal/pattern
internal/pass
```

**与 R6-3 §2.5 的差异（重要）**：R6-3 声称保留子集「顺带切断了 `pattern` / `projection` / `prespec`」。
实测**只切断了 `projection` / `prespec`**；**`pattern` 仍在闭包内**——因为 `ExpandPass` 的
参数类型就是 `*pattern.Registry`，且内部调 `reg.ExpandEntity`（`expand.go:15,34`）。
这不是缺陷（`pattern` 不 import `tir`），但**说明 R6-3 的闭包描述基于不含 `expand.go` 的子集**，
与真实保留集不符。B 批若照抄「切断了 pattern」这句话会误判影响面。

---

## 4. 判据 4：`normalize.go` 再拆一刀

### 4.1 R6-3 §2.4 的判断：**部分成立，部分证伪**

| R6-3 的断言 | 实测裁决 | 证据 |
|---|---|---|
| `Enrichment` + `ColumnFor` + `TableFor` 是「纯 v1 遗产」 | ⛔ **部分证伪** | `Enrichment` **结构体**是 `relation.go:14` 的构造目标、`RelationPass:13` 的返回类型，而 `RelationPass` 在 v2 路径上（`compile.go:477`） |
| `ColumnFor` / `TableFor` 是纯 v1 | ✅ 成立 | 全仓零调用点。原始 v1 文件里 31 处调用**全部**在 `lower.go` / `documentflow_lower.go` / `multicompany_lower.go`（待删） |
| `NormalizePass`（`:42-63`）是 v2 必需 | ✅ 成立 | 见 §4.2 |

**实测：只保留 `NormalizePass`、删掉 `Enrichment` 结构体会让 `go vet` 变红**：

```
internal/pass/relation.go:13:40: undefined: Enrichment
internal/pass/relation.go:14:10: undefined: Enrichment
```

⇒ **正确的拆法是**：保留 `Enrichment` **结构体**（3 个 map 字段）+ `RelationPass`；
**只删 `ColumnFor`（`:17-30`）与 `TableFor`（`:32-41`）两个方法**。

### 4.2 为什么 `Enrichment` 结构体必须留（不是类型洁癖）

`RelationPass` 的**返回值在 v2 路径上被丢弃**（`runV2` 不读 `check.enrichment`），
但 `RelationPass` **本体必须在 v2 路径上执行**，因为它**产出 `KERN-011` 诊断**
（`relation.go:137-144`）：引用/集合互为反向的校验。

⇒ **v2 依赖的是 `RelationPass` 的诊断行为，不是它的返回值。**
这正是「以为覆盖等价」的典型陷阱：只看 `runV2` 里 `check.enrichment` 没被读，
就以为 `RelationPass` 及其类型可以删——**会静默丢掉 KERN-011 校验**。

### 4.3 `NormalizePass` 的精确行范围与自身依赖

| 项 | 值 |
|---|---|
| 文件 | `internal/pass/normalize.go` |
| 精确行范围 | **`:43-63`**（`:43` 是注释首行 `// NormalizePass fills…`，`:44` 是 `func`） |
| 自身依赖 | **仅 `github.com/Alan/SoftwareCompiler/internal/bir`**（`bir.Document` / `bir.Entity` / `bir.Field`）；无 tir、无 pattern、无 naming |
| 纯度 | 只填 `ListCols` / `FormFields` 两个 presentation hint，无返回值语义（恒 `return nil`） |
| v2 调用点 | `internal/conformance/runner.go:140`、`internal/compile/compile.go:518`（经 `Check`→`Normalize`） |

⇒ **`NormalizePass` 是一个零耦合叶子函数**，是本仓最容易安全搬移的符号。

---

## 5. 判据 6：反向证有牙（实测两种失败情形）

### 5.1 失败一：删掉 `integerStored` ⇒ `go build` 真的红

在隔离副本把 `integerStored` 改名（保留函数体，仅使符号名不匹配）：

```
$ go build ./internal/pass/
internal/pass/input_contract.go:90:6: undefined: integerStored
```

⇒ **闸门有牙**：桥接函数漏搬 ⇒ 立刻编译失败，不会静默。

### 5.2 失败二：删掉 `ExpandPass` 闭包 ⇒ 消费方真的红（**这条 R6-3 会漏**）

删除 `expand.go` / `actions.go` / `contract.go` / `reporting.go` / `service.go` 后跑 `go build ./...`：

```
internal/compile/compile.go:483:26: undefined: pass.ExpandPass
```

⇒ `compile.go:483` 在 `Check()` 内，而 `Check()` 在 `runV2:256` 被调
⇒ **这是 v2 主路径的编译错误，不是 v1 的**。任何按 R6-3 清单删这 6 个文件的 B 批会直接撞红。

### 5.3 失败三：把 `bridge_bir.go` 与原 v1 文件同时留着 ⇒ redeclared

恢复 `lower.go` + `field_expand.go` + `documentflow_lower.go` 但保留 `bridge_bir.go`：

```
internal/pass/documentflow_lower.go:258:6: lineFieldMap redeclared in this block
	internal/pass/bridge_bir.go:7:6: other declaration of lineFieldMap
internal/pass/field_expand.go:36:6: integerStored redeclared in this block
	internal/pass/bridge_bir.go:47:6: other declaration of integerStored
```

⇒ **证明 `bridge_bir.go` 确实完整承载了这 3 个函数**（编译器确认二者等价定义），
也提醒 B 批：搬移与删源文件**必须同一次提交**，中间态不可编译。

---

## 6. 判据 5：可执行搬移清单（核心交付物）

### 6.1 建议的目标包

项目原则：**编译器不认识 target**（`internal/lower` 不含任何 laravel/vue/gin 字样）。
按现有分层（`bir` ← `pattern` ← `capir` ← `pass` ← `lower` ← `render`），建议：

| 方案 | 内容 | 评价 |
|---|---|---|
| **A（推荐）** | 在 `internal/pass` 原地保留 11 文件，只删 7 个 v1 文件 + 7 个 v1 测试；`bridge_bir.go` 建于 `internal/pass` | ✅ 零 import 变更、零调用点变更、编译器不认识 target 的原则不受影响、风险最低 |
| B | 拆到 `internal/kernel` 或 `internal/contract` 等新包 | ⚠️ 需新建包、改 4 个生产调用点 + 5 个测试调用点；**收益仅是名字更好看**，但 `pass` 包删除后 `pass` 这个名字本就不该留 |
| C | 并入 `internal/capir` | ⛔ **不建议**：`capir` 是 IR 定义包，让它 import `bir`+`pattern` 会形成 `capir → bir` 的反向依赖，破坏分层 |

> **建议 B 批先执行 A**（把删除风险与搬移风险解耦），待 v1 全删、`internal/pass` 只剩 v2 语义后，
> 再按需重命名为方案 B。**理由**：B 批的真实阻塞是「删不掉」，不是「名字不好看」。

### 6.2 逐符号搬移清单（方案 A）

**若采纳方案 A，则下表的「目标文件」除 `bridge_bir.go` 外均为「原地不动」。**

| 源文件:行号 | 符号 | 目标文件 | import 变更 | 调用点（**全部**） |
|---|---|---|---|---|
| `documentflow_lower.go:258-284` | `lineFieldMap` | **`internal/pass/bridge_bir.go`（新建）** | 新增 `"…/internal/bir"` | 仅 `documentflow_contract.go:50`（同包，无需改） |
| `lower.go:738-745` | `findField` | **同上** | 同上 | 仅 `documentflow_contract.go:57`（同包 ×2） |
| `field_expand.go:36-46` | `integerStored` | **同上** | 同上 | 仅 `input_contract.go:90`（同包） |
| `input_contract.go:24` | `BuildInputContract` | 原地不动 | 无 | `compile.go:266`（**v2 主路径**）、`conformance/analytics.go:110`、`conformance/analytics_artifacts.go:211`、`cmd/scc/analytics.go:105`、`compile/input_contract_test.go:46,50`、`analytics/pipeline_test.go:97,157` |
| `normalize.go:44` | `NormalizePass` | 原地不动 | 无 | `conformance/runner.go:140`、`compile.go:518`、`normalize_test.go:27,42` |
| `normalize.go:6-15` | `Enrichment`（结构体） | **原地不动**（⚠️ 不可删，见 §4.2） | 无 | `relation.go:13,14`、`compile.go:76` |
| `normalize.go:18-30` | `ColumnFor` | **删除** | — | 删除后全仓零引用（实测） |
| `normalize.go:33-41` | `TableFor` | **删除** | — | 删除后全仓零引用（实测） |
| `expand.go:15` | `ExpandPass` | 原地不动（⚠️ R6-3 误判为可删） | 无 | `compile.go:483`（**v2 经 Check**） |
| `relation.go:13` | `RelationPass` | 原地不动（⚠️ R6-3 误判为可删） | 无 | `compile.go:477`（**v2 经 Check**） |
| `actions.go:70` | `checkActionReferences` | 原地不动 | 无 | `expand.go:90`（同包） |
| `contract.go:67` | `DeriveActionContracts` | 原地不动 | 无 | `expand.go:98`（同包） |
| `reporting.go:22` | `checkReportingRanges` | 原地不动 | 无 | `expand.go:105`（同包） |
| `service.go:19` | `projectServices` | 原地不动 | 无 | `expand.go:29`（同包） |
| `naming.go:22,25` | `TableName`/`FKName` | 原地不动 | 无 | `relation.go:24,29,63`（同包） |
| `naming.go:16` | `ToSnake` | **删除** | — | 仅 `documentflow_lower.go:255,303`（随 v1 删） |
| `naming.go:19` | `Pluralize` | **删除** | — | **全仓零调用点**（实测，已死代码） |
| `naming.go:28` | `ResourcePath` | **删除** | — | 仅 `lower.go:254`（随 v1 删） |
| `naming.go:31` | `Ensure` | **删除** | — | **全仓零调用点**（实测，已死代码） |

**结论：方案 A 下 `bridge_bir.go` 是唯一的 import 变更点**（新增 `internal/bir`），
其余全部是「原地保留 / 删除」，**零调用点改动**。

### 6.3 ⚠️ `internal/lower/lower.go:86` 的错误文案

现状：

> `lower: capability IR carries no input contract; the v2 pipeline must build it (pass.BuildInputContract) before lowering`

含字面量 `pass.BuildInputContract`。

**建议：方案 A 下【不改文案】**，理由：

1. 方案 A 不改任何调用点，`pass.BuildInputContract` 仍然**字面正确**，改成 `pass.BuildInputContract` 的新名字反而是噪声。
2. R6-dispatch §3 已定过一条先例：`compile.go:100` 的 `unknown pipeline %q (allowed: v1, v2)` 文案**明确留到 B 批才收敛** ⇒ 本仓对「文案收敛」有既定节奏，不应抢跑。
3. 该文案是 `fmt.Errorf` 的**诊断文本**，若有 golden 断言其文本，改文案会引入**与搬移无关的 golden 漂移**，污染 B 批的 diff 判据。

**若 B 批最终采纳方案 B（重命名为新包）**，则必须改文案，且要同步检查是否有测试断言该字符串
（本次未查到断言，落地时需再确认一次）。

---

## 7. 判据 7：可能影响的行为面 + 验收命令

### 7.1 可能变化的行为面

| 行为面 | 风险 | 依据 |
|---|---|---|
| **v2 IR 产物**（`capability.ir.yaml` / `backend.ir.v2.yaml` / `frontend.ir.v2.yaml` / `data.projection.yaml` / `business.ir.normalized.yaml`） | 理论上可能 | `BuildInputContract` + `ExpandPass` + `RelationPass` 都在 v2 路径 |
| **v2 诊断集合** | ⚠️ **最容易被漏** | `RelationPass` 产 `KERN-011`；`ExpandPass` 产 `ACT-*`/`PAT-RPT-*`。若误按 R6-3 删 `relation.go`/`expand.go`，这些诊断**静默消失**（不是报错，是少报） |
| **document-flow 兼容映射**（`derive_mappings`） | 可能 | `lineFieldMap` 的 `qty→shipped_qty` 兜底 |
| **数值存储类型**（`bigint` vs `decimal`、`to_base`/`unit_scale`） | 可能 | `integerStored` |
| **v1 golden**（`testdata/`） | ✅ 预期零漂移 | v1 产物只由被删的 `lower.go`/`field_expand.go` 产生；保留集不参与 v1 渲染 |
| **性能** | 可忽略 | 无新增计算，只换文件位置 |

### 7.2 行为等价性已实测（拆分前后 `diff -r` 逐字节）

| 样例 | 覆盖点 | 结果 |
|---|---|---|
| `conformance/extensions/presentation.x6/input` | `prohibited` + PS 投影 | ✅ **逐字节一致** |
| `examples/led-erp-full` | document-flow + master-detail | ✅ **逐字节一致** |
| `examples/led-erp` | document-flow（`derive_mappings` 非空，**确认桥接函数真被走到**） | ✅ **逐字节一致** |

> ⚠️ 上面 3 个样例的对比是「裁剪 + 补齐桥接函数」vs「原始 HEAD」，属**拆分等价性**验证。
> 它**不覆盖**「彻底删掉 v1」后的产物（那需要 B 批真正执行）。

### 7.3 验收该怎么跑（B 批执行时）

```bash
# 0) 隔离纪律：先建隔离 worktree，不要在共享 worktree 做对照实验
git worktree add --detach /tmp/<batch>-verify HEAD

# 1) 编译门（本次的教训：不能只 vet 单包，必须 build ./...）
go build ./...
go vet ./internal/pass/

# 2) tir 切断硬证据（期望无命中）
go list -deps ./internal/pass | grep 'SoftwareCompiler/internal/tir$'   # 期望空
go list -deps ./internal/pass | grep 'SoftwareCompiler/'                 # 人工核对闭包

# 3) 六包回归（⛔ 勿手工 go test ./...）
.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test \
  ./internal/compile ./internal/lower ./internal/conformance \
  ./internal/pass ./internal/pattern ./internal/render/v2

# 4) v1 golden 零漂移（判据：输出必须为空）
git diff --stat -- testdata/ conformance/

# 5) v2 golden 零漂移
.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh regen v2ir
git diff --stat -- internal/compile/testdata/v2ir/
```

**⚠️ 判据 4 的特别提醒**：`regress.sh regen v2ir` 后若 `git diff` 非空，
**先查是不是 `derive_mappings` / `numeric.to_base` / `storage_type` 三处**——
这三处分别是 `lineFieldMap` / `findField` / `integerStored` 的唯一可观测出口。

---

## 8. 对 R6-3 报告的修正汇总（供 lead 裁决）

| # | R6-3 的结论 | 本轮实测裁决 | 严重度 |
|---|---|---|---|
| 1 | v2 主路径对 v1 包的依赖面**精确为 1 个符号** | ⛔ **错**。是 **4 个符号**（`BuildInputContract` / `NormalizePass` / `RelationPass` / `ExpandPass`），后者 3 个经 `Check()` 传递可达 | 🔴 阻塞 B 批 |
| 2 | 保留 7 文件 / 389 行 | ⛔ **不完整**。真实最小集 **11 文件 / 1370 行** | 🔴 阻塞 B 批 |
| 3 | `expand.go`/`relation.go`/`actions.go`/`contract.go`/`reporting.go`/`service.go` = v1 遗产，删 | ⛔ **错**。全部是 v2 经 `Check()` 的硬依赖 | 🔴 阻塞 B 批 |
| 4 | 保留子集「顺带切断了 pattern / projection / prespec」 | ⚠️ **半错**。只切断了 `projection`/`prespec`；`pattern` **仍在闭包内**（`ExpandPass` 的参数类型） | 🟡 影响面误判 |
| 5 | `Enrichment` + `ColumnFor` + `TableFor` 是纯 v1 遗产，全删 | ⚠️ **部分错**。`ColumnFor`/`TableFor` 可删；**`Enrichment` 结构体必须留**（`RelationPass` 的返回类型，且其诊断 `KERN-011` 在 v2 路径上生效） | 🔴 会静默丢诊断 |
| 6 | 3 个桥接函数是纯 BIR 辅助、物理住在 v1 文件 | ✅ **对** | — |
| 7 | `go vet ./internal/pass/` 通过 + `go list -deps` 无 tir | ✅ **对**（但方法不足：未跑 `go build ./...`） | 🟡 方法缺陷 |
| 8 | `BuildInputContract` 有 4 个生产调用点，删 analytics 无效 | ✅ **对** | — |

---

## 9. 未完成 / 如实声明

| 项 | 状态 | 原因 |
|---|---|---|
| 方案 B（拆到新包）的实测验证 | ⛔ **未做** | 本轮只实测了方案 A。方案 B 需改 9 处调用点 + 新建包，超出「出方案」授权；且方案 A 已足以解除 B 批阻塞 |
| `lower.go:86` 文案是否有测试断言 | ⚠️ **未逐字确认** | 本次只确认了文案现状与内容正确性，未穷举断言该字符串的测试。建议 B 批落地前 `grep` 一次 |
| v1 全删后的产物等价性 | ⛔ **未做** | 超出本批授权（不得删 v1）。本报告的等价性证据是**拆分等价性**，不是「删完后等价」 |
| 容器 / acceptance 实跑 | ⛔ **未做** | ⛔ hard 禁止：不得跑容器 |
| `internal/conformance/negativepatch.go` 对 `tir` 的依赖面 | ⛔ **未查** | 属 R6-3 §6 自报的未完成项，不在本批 7 条判据内，仍待 B4 落地前补 |

**本次未在主 worktree 产生任何代码改动**：唯一写入的文件是本报告。
已复核 `git status --short`：仅 3 条进入前即存在的 `.workbuddy/` 未跟踪项，HEAD 仍为 `e746b1e`。
隔离 worktree `/tmp/r7-1-split` 按指示保留未删。
