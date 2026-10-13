# R29 — T-C：lowering 层 temporal 类型静默降级（`default → string`）定位与收口

> **批次代号**：`T-C`（RFC-0023 实现批之二：lowering 贯通）
> **性质**：实现批（改 Go 源码 + 新增/改测试），**未**改 spec/schemas/templates/bir，**未** `git add`/`git commit`
> **As-of**：2026-10-13　**仓库**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（分支 `integrate/sc-mini`）
> **起始 HEAD**：`d9074e1`（task 给的 `42a7fd6` 之后又有 3 个提交；工作区另有并行 T-D1 的未提交改动）
> **上游**：T-B（`9f2a6fe`）已把 `date`/`datetime` 落进 BIR 闭集 + 0.5 门控；本批处理其**下游 lowering**
> **基线口径**：均**不带** `--level`；单跑 109 / 裸跑 50（见 §6）

---

## 0. TL;DR

- R27 §3 列的 **3 处**位置**全部属实**（行号也对），但**漏了第 4 处**：`internal/pass/lower.go` 的 v1 **约束构造器** `fieldConstraints`（`default → {string,max:255}`）。
- 4 处不是一条直线，而是 **2 条管线 × 2 类关切**：v1（`internal/pass`+`internal/render/pipeline`）与 v2（`internal/lower`）；「存储列类型」与「校验约束」。其中 v1 的存储两处（buildTable → toMigTable）是**同一条线**（生产者→消费者），另两处各自独立。
- `date`/`datetime` **真的会**走到这 4 处（逐个给了可达性证据，见 §1）。
- 修法：**不硬编码 target 物理类型**。存储侧改为**把声明的类型名透传**（移交 target 词汇表；未声明则**渲染期大声失败**）；约束侧对 date/datetime **显式发什么都没有**（D1 结构化谓词集无 temporal 成员，同 `boolean` 先例）。
- **闸门活性已证**：注入垃圾（还原成旧的 `default→string`）⇒ 3 个测试全红 + 端到端 IR 变红；还原 ⇒ 绿（§4）。
- **端到端**：真编译器跑真 BIR 0.5 文档，v2 IR 携带 `type: date`、校验约束为空；完整渲染**大声失败**（缺 target 片段，属 T-D1/T-D2）。**依赖缺口如实登记**（§5）。

---

## 1. 四处定位（`文件:行号` + 函数 + 控制流 + 可达性）

> 行号均为**亲自打开确认**。为对照 R27，`改动前` 行号一并给出。所有 `改动后` 行号见 §7。

### S1 — `internal/pass/lower.go:350-351`（改动前）／`:363`（改动后）

- **函数**：`buildTable(e bir.Entity, enr *Enrichment, searchField string, unitTables bir.UnitTable) tir.Table`（定义在 `:323`）
- **管线**：**v1 lowering**（`internal/pass` 包，`runPasses` → `LowerToTargetPass`，产出 `internal/tir`）。调用点：`lower.go:112`（`LowerToTargetPass` 内，`ec.EmitSchema` 时）。
- **控制流（改动前，前后各若干行）**：

```go
332	        col := tir.Column{Name: colName, Nullable: !f.Required, Field: f.Name, Source: ...}
333	        switch f.Type {
334	        case "string":   col.Type = "string"
336	        case "integer":  col.Type = "integer"
338	        case "enum":     col.Type = "enum"; col.EnumValues = f.Values
341	        case "boolean":  col.Type = "boolean"
343	        case "principal":col.Type = "string"          // 唯一非默认的 string 重写（有明确 case）
345	        case "reference":col.Type = "reference"; ...
350	        default:
351	            col.Type = "string"                        // ← 静默降级点
352	        }
```

- **命中输入**：`f.Type` 不在 `{string,integer,enum,boolean,principal,reference}` 且**非 composite**（composite 在 `:328` 提前 `continue` 走 `compositeColumns`）。BIR 闭集里满足此条件的**只有 `date`/`datetime`**（T-B 新增）。
- **可达性**：**可达**。证据（§4/§5）：改动后 v1 端到端编译 BIR 0.5 + `date` 报 `columns.date: not registered in templates/laravel/overlays/registry.yaml` —— 该报错**只能**由 `buildTable` 产出 `col.Type="date"` 才会出现（若仍降级成 `string`，渲染会静默成功）。反向证：把该 `default` 还原成 `"string"`，`TestBuildTableCarriesTemporalColumnType` 变红，报 `column "visited_on" lowered to type "string", want "date"`。

### S2 — `internal/lower/endpoint.go:302-318`（改动前）／date 分支 `:311`（改动后）

- **函数**：`(*lowering).fieldConstraints(ec *capir.EntityCapabilities, in *capir.EntityInput, f *capir.InputField) []tir2.Constraint`（定义在 `:290`）
- **管线**：**v2 lowering**（`internal/lower`，`runV2` → `lower.Lower`，产出 `internal/tir2`）。调用链：`lowerEndpoint`(`:25`) → `validation`(`:230`) → `fieldConstraints`(`:256`)。
- **控制流（改动前）**：

```go
302	        switch f.Type {
303	        case "string":   out = append(out, tir2.Constraint{Kind: "string", Max: 255})
305	        case "enum":     out = append(out, tir2.Constraint{Kind: "enum", Values: ...})
307	        case "integer":  out = append(out, tir2.Constraint{Kind: "integer"})
309	        case "boolean":  // 无类型专属约束（有意为之，见下）
311	        case "reference":out = append(out, {integer}, {exists,...})
316	        default:
317	            out = append(out, tir2.Constraint{Kind: "string", Max: 255})   // ← 静默降级点
318	        }
```

- **命中输入**：`f.Type` ∉ `{string,enum,integer,boolean,reference}` 且非 composite（composite 在 `:249` 提前 `continue`）。即 `date`/`datetime`（`principal` 在 `validation` 的 `:237` 已被 `continue` 跳过）。
- **可达性**：**可达**。`capir.InputField.Type` 由 `internal/pass/input_contract.go:73` **逐字复制** `f.Type`（无白名单过滤），故 BIR 的 `date` 原样到达此处。证据：端到端 IR-only 跑出来的 `backend.ir.v2.yaml`，改动后 `visited_on` 的 `constraints: []`；注入垃圾后变 `constraints: [{kind: string, max: 255}]`（§4）。

### S3 — `internal/render/pipeline/crud_backend_vm.go:369-370`（改动前）／`:380`（改动后）

- **函数**：`toMigTable(t tir.Table) migTable`（定义在 `:341`），**v1 渲染**（`internal/render/pipeline`，产出 laravel/… 迁移）。调用点：`crud_backend_vm.go:292`（`buildViewModel`）。
- **控制流（改动前）**：

```go
345	        switch c.Type {
346	        case "id":       mc.Type = "id"
348	        case "integer":  mc.Type = "integer"
350	        case "bigint":   mc.Type = "bigint"
352	        case "decimal":  mc.Type = "decimal"
354	        case "reference":mc.Type = "foreignId"; ...
358	        case "enum":     mc.Type = "enum"
360	        case "timestamp":mc.Type = "timestamp"
362	        case "boolean":  mc.Type = "boolean"   // 注释明写：曾因缺此臂静默变 text
369	        default:
370	            mc.Type = "string"                  // ← 静默降级点
371	        }
```

- **命中输入**：`c.Type` ∈ 迁移列类型中未被显式 `case` 命名的值。注意 `"string"` **本身也没有显式 case**，它走 `default`（`string→string` 恒等，正确）；`date`/`datetime` 同样落入 `default` → 被误判为 `string`。
- **可达性与「同一条路还是绕路」**：`c.Type` 由 **S1 产出**（`tir.Table.Columns[i].Type`）。改动前 S1 已把 date 压成 `string`，S3 的 `default` 因此只看到 `"string"`，**静默点被 S1 掩盖**。⇒ **S1 与 S3 是同一条 v1 线上的两端（生产者→消费者）**：只修 S1 会把静默点**下移到 S3**（`"date"` → `default` → `"string"`），故二者**必须同修**。证据：改动后 v1 端到端在 laravel 渲染期**大声失败**：`columns.date: not registered in templates/laravel/overlays/registry.yaml`（Preflight，见 `crud_backend.go:76`）。

### S4 — `internal/pass/lower.go:635-636`（改动前）／date 分支 `:640`（改动后）  ← **R27 未列**

- **函数**：`fieldConstraints(f bir.Field, enr *Enrichment, entityName string) []tir.Constraint`（定义在 `:619`，改动前 `:607`）
- **管线**：**v1 lowering**（同 S1 管线，但是**另一类关切**：校验约束，不是存储列类型）。调用链：`LowerToTargetPass:126` → `buildValidation:553` → `fieldConstraints`。
- **控制流（改动前）**：

```go
619	        switch f.Type {
620	        case "string":   {Kind: "string", Max: 255}
622	        case "enum":     {Kind: "enum", Values: ...}
624	        case "integer":  {Kind: "integer"}
626	        case "boolean":  // 无
628	        case "reference":{integer}, {exists,...}
633	        case "principal":{Kind: "string", Max: 191}
635	        default:
636	            out = append(out, tir.Constraint{Kind: "string", Max: 255})   // ← 静默降级点
637	        }
```

- **命中输入**：`f.Type` ∉ `{string,enum,integer,boolean,reference,principal}` 且非 composite（`:547` 已提前 `continue`）。`buildValidation` 逐字段读 **`bir.Entity.Fields` 本身**（`:525`），故 `date` 原样到达。
- **可达性**：**可达**（同 S2 的证据面）。证据：注入垃圾后 `TestFieldConstraintsTemporalEmitNoStringClaim` 报 `fieldConstraints(date) = {Kind:"string", Max:255}, want no constraint`。
- **这是 R27 §3 的漏项**（对照见 §2）。

### 1.5 汇总：同一条路，还是绕路？

| | 管线 | 关切 | 上下游 |
|---|---|---|---|
| **S1 → S3** | **v1**（`pass`→`render/pipeline`） | 存储列类型（生产者→消费者） | **同一条线**，必须同修 |
| **S4** | **v1**（`pass`） | 校验约束 | v1 上的**并列**关切，与 S1/S3 不同面 |
| **S2** | **v2**（`lower`） | 校验约束 | **独立管线**；S4 是它在 v1 的孪生 |

⚠️ **v1 管线正在被删**：`internal/conformance/runner.go:964-968` 注释明载「v1 pipeline deletion」在 B 批；`cmd/scc` 自 A 批起默认 v2（`main.go:33`）。⇒ S1/S3/S4 的修复**长期价值有限**（但仍正确、且在删除前消除静默）；**S2 是长期存续的那一处**。

---

## 2. 与 R27 §3 的对照

| R27 §3 条目 | R27 行号 | 实测 | 结论 |
|---|---|---|---|
| `internal/pass/lower.go`（列类型 switch，default→string） | `333-352` | `buildTable`，switch 333-352、default 350-351 | ✅ **位置对、行号对**（= 本报告 S1） |
| `internal/lower/endpoint.go`（default→string max 255） | `302-318` | `fieldConstraints`，switch 302-318、default 316-317 | ✅ **位置对、行号对**（= S2） |
| `internal/render/pipeline/crud_backend_vm.go`（`toMigTable`，default→string） | `341-375` | `toMigTable` 341-375、default 369-370 | ✅ **位置对、行号对**（= S3） |
| —— | —— | `internal/pass/lower.go` 的 **`fieldConstraints`**（default→string max 255） | ❌ **R27 漏列**（= S4） |

**记账**：R27 §3 列的 **3 处全对**（行号皆准）；**漏 1 处**（v1 的约束构造器 S4）。
另：R27 把 S2 定性为「**需决定** date 的约束形态」（决策点），而非断定缺陷 —— 这个措辞是准确的（本批把该决策落定为「不发类型专属约束」，见 §3）。

**为什么 S4 会被漏**：R27 §3 的 `internal/pass/lower.go` 行只登记了 `333-352`（列类型）与 `408-419/436-444`（ResourceField 透传），没有走到同文件 `:607`（改动前）的 `fieldConstraints`；而它在「类型 switch → default 造 string」这一族里与 S2 **完全同形**。这是「同一族缺陷按文件抽样、漏掉同文件的第二个 switch」的典型漏网。

---

## 3. 修法

### 3.1 采用方案

**存储侧（S1、S3）——「把决定移交 target 声明」+ 边界大声失败：**

- **S1**：`default: col.Type = "string"` → `default: col.Type = f.Type`。声明的 BIR 类型名**原样透传**进便携 IR；物理拼写是 target 词汇表的事。这与 v2 既有的 `lowerField`（`internal/lower/fields.go:204` `Type: f.Type` 逐字透传）**同构**，也与同文件 `buildResource`（`:415` 已逐字透传 `f.Type`）**一致**——即修复消除的是「table 列静默变 string，而 resource 字段早就带着 date」这一**内部不一致**。
- **S3**：`default: mc.Type = "string"` → `default: mc.Type = c.Type`。未命名的类型**保留其名**，随后 `crud_backend.go:76` 的 `Preflight("columns", …)` 对「无 `columns/<type>` 片段」**报错**（`overlay_registry.go:189`）⇒ **渲染期大声失败**，不再静默成 text 列。`"string"` 本身走 default 仍是恒等 `string→string`，此臂原有语义不变。

**约束侧（S2、S4）——「显式不宣称 string」：**

- 新增 `case "date", "datetime":`（不 append 任何类型专属约束），并把 `default` 注为**仅防御、对已校验输入不可达**。
- 理由：D1 结构化谓词闭集（`required|string|enum|integer|exists|unique|conditional_required`）**没有 temporal 成员**；为一个 date 字段发 `{Kind:"string"}` 是**编译器无权作出的类型断言**。类型事实由字段自身承载（`tir.ResourceField.Type` / `tir2.Field.Type`）。这与既有 `boolean` 分支「不 append 任何 kind」是**同一「accepted-but-inert」姿态**（该先例见 `internal/conformance/closedset_v2_test.go:147-151` 的注释）。

### 3.2 考虑过但**否决**的方案与理由

| # | 方案 | 否决理由 |
|---|---|---|
| a | `case "date": col.Type = "string"`（或维持 `default→string`） | 正是本批要消灭的静默：为一个换 target 就变的东西**编造**一个具体物理类别。task §2.2 明确点名的错误修法。 |
| b | Go 里硬编码 `case "date": col.Type = "DATE"`（MySQL）／`TEXT`（SQLite） | 违反「编译器不认识 target」：`DATE` vs `TEXT` 换 target 就变 ⇒ 属 target 词汇表，不由编译器硬编码。 |
| c | 在 S2/S4 发一个新 kind（如 `{Kind:"date"}` / `{Kind:"temporal"}`） | 需在 **T-D1 拥有的** `v2.validation_constraint_kind` 闭集里注册 + 各 target 新增 `constraints/date` 片段；越界且引入未注册闭集值。 |
| d | 把 S1/S2/S4 改成 `return error`（fail-closed 于 lowering） | 会让**每一个** date 字段在 lowering 即被拒，**杀掉** T-D1 正在为其铺 target 词汇的 RFC-0023 能力；且 v1 管线即将删除。既然正确范式（§2.2）允许「移交 target」，选移交而非一刀切失败。 |
| e | 在 `toMigTable` 加显式 `case "date": mc.Type = "date"` | 会让 `TestToMigTableEmittedTypesHaveColumnFragments` **变红**（缺 `templates/*/overlays/columns/date.php.jet`，而 templates 属 T-D1/T-D2）。故改 `default` 保留原名（该测试只遍历**显式臂**，不会误报）。 |
| f | 改 `schemas/backend.ir.schema.yaml` 列类型 enum 加 date/datetime | 会让 `TestBackendSchemaColumnTypesHaveMigrationArm`（schema⊆switch 单向）**要求显式臂** ⇒ 与 (e) 冲突。且 task 禁改 `schemas/**`。**未改**，作为合同缺口登记（§5）。 |

**禁改域遵守**：未触碰 `templates/**`、`internal/bir/**`、`internal/conformance/closedset_v2_test.go`、`schemas/**`、analytics 语料/golden、`duration`/`link_days`/`per`/`compare`。未 `git add`/`commit`。

---

## 4. 🔴 闸门活性证明（注入垃圾 → 变红 → 还原 → 变绿）

### 4.1 判据（3 个测试，新增）

| 测试 | 文件 | 断言的「不静默」性质 |
|---|---|---|
| `TestBuildTableCarriesTemporalColumnType` | `internal/pass/lower_temporal_test.go` | date/datetime 列类型 = 声明名，**非** `string` |
| `TestFieldConstraintsTemporalEmitNoStringClaim` | `internal/pass/lower_temporal_test.go` | v1：date/datetime 约束集为空、required 时恰为 `[required]`、string 仍 `[string]` |
| `TestV2FieldConstraintsTemporalEmitNoStringClaim` | `internal/lower/endpoint_temporal_test.go` | v2：同上 |
| `TestToMigTableCarriesTemporalColumnType` | `internal/render/pipeline/temporal_column_test.go` | 迁移列类型 = 声明名，**非** `string` |

（每个都带一个 **string 对照断言**，防止「把恒等映射也改坏」的假绿。）

### 4.2 注入垃圾的方式（还原成旧行为）

- S1：`col.Type = f.Type` → `col.Type = "string"`
- S4/S2：`case "date", "datetime":` → `case "dateX", "datetimeX":`（使 date 落回 `default`）
- S3：`mc.Type = c.Type` → `mc.Type = "string"`

### 4.3 失败原文（注入垃圾后 `go test` 输出，逐字）

```
    lower_temporal_test.go:39: column "visited_on" lowered to type "string", want "date" — a temporal type must not be silently degraded
    lower_temporal_test.go:39: column "checked_in_at" lowered to type "string", want "datetime" — a temporal type must not be silently degraded
--- FAIL: TestBuildTableCarriesTemporalColumnType (0.00s)
    lower_temporal_test.go:60: fieldConstraints(date) = []tir.Constraint{tir.Constraint{Kind:"string", Max:255, Values:[]string(nil), ...}}, want no constraint (a `string` predicate is a false type claim)
    lower_temporal_test.go:60: fieldConstraints(datetime) = []tir.Constraint{tir.Constraint{Kind:"string", Max:255, ...}}, want no constraint (a `string` predicate is a false type claim)
    lower_temporal_test.go:67: required date constraints = [.. {Kind:"required" ..}, .. {Kind:"string", Max:255} ..], want exactly [required]
--- FAIL: TestFieldConstraintsTemporalEmitNoStringClaim (0.00s)
FAIL	github.com/Alan/SoftwareCompiler/internal/pass	0.476s
    endpoint_temporal_test.go:26: v2 fieldConstraints(date) = []tir2.Constraint{tir2.Constraint{Kind:"string", Max:255, ...}}, want no constraint (a `string` predicate is a false type claim)
    endpoint_temporal_test.go:26: v2 fieldConstraints(datetime) = []tir2.Constraint{tir2.Constraint{Kind:"string", Max:255, ...}}, want no constraint (a `string` predicate is a false type claim)
--- FAIL: TestV2FieldConstraintsTemporalEmitNoStringClaim (0.00s)
FAIL	github.com/Alan/SoftwareCompiler/internal/lower	0.911s
    temporal_column_test.go:19: toMigTable("date") degraded the column to "string" — a declared temporal type must keep its name so an unmapped one fails at Preflight rather than silently becoming text
    temporal_column_test.go:22: toMigTable("date") = "string", want "date" (declared type carried through)
    temporal_column_test.go:19: toMigTable("datetime") degraded the column to "string" — ...
    temporal_column_test.go:22: toMigTable("datetime") = "string", want "datetime" (declared type carried through)
--- FAIL: TestToMigTableCarriesTemporalColumnType (0.00s)
FAIL	github.com/Alan/SoftwareCompiler/internal/render/pipeline	1.337s
RED   （`if go test …; then GREEN; else RED; fi` ⇒ 打印 RED）
```

### 4.4 端到端也变红（S2，IR 级）

同样注入 S2 垃圾后跑**真编译器**（IR-only，见 §5），`backend.ir.v2.yaml` 中：

```
220:            - field: visited_on
221-              constraints:
222-                - kind: string
223-                  max: 255
```

即 date 字段被**静默断言成 string**。还原后同一位置变为：

```
220:            - field: visited_on
221:              constraints: []
```

### 4.5 还原后变绿

`cp` 回修复版 → `go test` 三包 **PASS**，`grep dateX` 无残留（`no garbage markers`）；恢复出的文件与修复备份 `diff` **identical**。

---

## 5. 端到端探针结果（真编译器 + 真 BIR 文档）

**探针文档**（`/tmp/tc-e2e/business.ir.yaml`，未入库）：`version: "0.5"`，`Item` 含 `visited_on: date`、`checked_in_at: datetime`。二进制：`/tmp/scc-regress/integrate-sc-mini-501/scc`（**改后重建**）。

| 步骤 | 命令（要点） | 实测输出 |
|---|---|---|
| 0.4 + date（负例复证） | `scc compile <0.4副本>` | `PROC-001 … field type "date" requires Business IR version 0.5; … "datetime" requires … 0.5` |
| v2 IR-only（目标无关） | `scc compile /tmp/tc-e2e -o … --backend "" --frontend ""` | `compiled …`；`backend.ir.v2.yaml` 内 `type: date` / `type: datetime` 被**逐字携带**（storage 列、ListKeys、GetKeys 三处）；`validation` 段 `visited_on/checked_in_at: constraints: []` |
| v2 完整渲染 | （默认 backend） | **失败**：`entity Item: field visited_on: overlays/registry.yaml: columns.date is not registered; add a columns.date entry (registered: bigint, boolean, decimal, enum, id, integer, principal, reference, string, timestamp)` |
| v1 完整渲染 | `--pipeline v1` | **失败**：`laravel render: … scc overlay: columns.date: not registered in templates/laravel/overlays/registry.yaml; … ` （并 `columns.datetime`） |

**解读**：
- v2 IR 里 date/datetime **不再被当 string**（类型名原样、约束为空），且完整渲染**大声失败**而非静默产出文本列。
- v1 完整渲染的 `columns.date not registered` **恰好证明 S1 生效**：只有 `buildTable` 产出了 `col.Type="date"`，才会走到这个报错。
- ⚠️ **依赖缺口（如实登记）**：`date`/`datetime` 的 **target 词汇表尚未声明**（`templates/*/overlays/registry.yaml` 的 `columns.date` / `widgets.date` 及片段），属**并行 T-D1/T-D2**。**我没有**为此在 Go 里硬编码 target 词汇，也**没有**改 `templates/**`。⇒ 端到端要「跑通」依赖 T-D1 收口；本批交出的性质是**「date 不能被悄悄当成 string」**（fail-closed），而非「date 能跑通」。
- 附带发现：T-D1 当前工作区里 `TestV2FieldTypeTemporalClosedSet` / `…RejectsOutOfSetValue` **正红**，原文与我们探针同一根因（`columns.date is not registered`）；已通报 T-D1。
- 未能做到的一环：想单独跑 v1 的**后端**（避开前端 `widgets.date`）以展示存储层静默，但 CLI 传 `--frontend ""` 会被默认 `vue-tdesign` 顶替，**无法隔离**。故 v1 存储的红/绿只在**单元级**（§4.3 的 `TestBuildTableCarriesTemporalColumnType`）证到位，端到端只提供「修复后大声失败」这一侧。

---

## 6. 基线三要素 + 取样全集

- **单跑**：`scc conformance --extension analytics.x6` ⇒ **T0 109 passed / 0 skipped**（改前=改后）
- **裸跑**：`scc conformance` ⇒ **T0 50 passed / 0 skipped**（改前=改后）
- **是否带 level**：以上**均不带** `--level`。
- **取样全集**：跑了全部两级入口——`scc conformance`（无 `--extension`，即全量）与 `scc conformance --extension analytics.x6`（扩展轨）。未用 `regress.sh conformance`（其 `:265` 硬编码 `--level all`，数字不可比）；未用仓库根陈旧 `./scc`。
- **数字无变化**（50 / 109）⇒ 我的改动对现有语料**零影响**（现无任何语料声明 date/datetime，是**加性**改动）。
- **`go test ./...`**：改动后跑了两次。**除 T-D1 的 2 个测试外全绿**（含我新增的 3 个测试，以及 `internal/render/pipeline` 既有的 `TestBackendSchemaColumnTypesHaveMigrationArm` / `TestToMigTableEmittedTypesHaveColumnFragments` / `TestOfficialBackendTargetsRenderBigintColumn`）。

---

## 7. 我改了什么、我**没**改什么

### 改了什么（工作区，未提交）

| 文件 | 改动 |
|---|---|
| `internal/pass/lower.go` | `buildTable` 的 `default`：`col.Type = "string"` → `col.Type = f.Type`（**S1**，`:363`）；`fieldConstraints` 新增 `case "date","datetime"` 不发约束（**S4**，`:640`），并给 `default`（`:662`）加「防御/不可达」注释 |
| `internal/lower/endpoint.go` | `fieldConstraints` 新增 `case "date","datetime"` 不发约束（**S2**，`:311`），`default`（`:329`）加注释 |
| `internal/render/pipeline/crud_backend_vm.go` | `toMigTable` 的 `default`：`mc.Type = "string"` → `mc.Type = c.Type`（**S3**，`:380`） |
| `internal/render/pipeline/backend_schema_guard_test.go` | 只改**注释**：`documentedStringFallbacks` 的说明随 default 语义更新（原说明文字已失真） |
| `internal/pass/lower_temporal_test.go`（新） | 闸门：S1、S4 |
| `internal/lower/endpoint_temporal_test.go`（新） | 闸门：S2 |
| `internal/render/pipeline/temporal_column_test.go`（新） | 闸门：S3 |

`gofmt`：改动文件里 `crud_backend_vm.go` **本就** gofmt 不干净（`deriveVM` 结构体对齐等，**pre-existing**，`git show HEAD:` 版本同样不干净）；我只保证**自己新增的片段**对齐，未顺手重排无关文件。

### 没改什么（显式列出 + 原因）

| 未做项 | 原因 |
|---|---|
| `templates/**`（含 `columns.date`/`widgets.date` 片段） | 禁改域（T-D1/T-D2）；这是端到端跑通的**依赖缺口** |
| `schemas/backend.ir.schema.yaml` 列类型 enum 加 date/datetime | 禁改域；且会与 `TestBackendSchemaColumnTypesHaveMigrationArm` 单向性冲突（§3.2 f） |
| `internal/bir/**` | 禁改域（T-B 已收口） |
| `internal/conformance/closedset_v2_test.go` | 禁改域（T-D1）；我**未**为其新增约束 kind，故无需改它 |
| analytics 语料 / golden / analytics.x6 自注 | 属 T-E；本批未启动 |
| `duration` / `link_days` / `per` / `compare` | owner 已裁「另批」 |
| `git add` / `git commit` | 按派单，改动留工作区由 lead 代提 |
| v1 存储层的**端到端**红/绿 | CLI 无法隔离后端（`--frontend ""` 被默认值顶替），只能单元级证（§5） |

---

## 8. 证据边界

**实测（有命令/输出支撑）**：
- 4 处的位置、函数、控制流、命中条件（逐行打开确认）。
- S1/S2/S3/S4 的**可达性**（S1/S3 经 v1 端到端报错反推 + 单元红；S2 经 v2 IR-only 对比；S4 经单元红）。
- 3 个测试的 **红/绿双向**（§4.3）与端到端 IR 的红/绿（§4.4）。
- 基线数字（50 / 109）、`go test ./...` 结果、`scc` 默认 v2（`main.go:33`）、v1 待删（`runner.go:964-968`）。
- 端到端各步输出（§5），含依赖缺口。

**静态阅读（上限 = 「倾向」，未写成「必然」）**：
- 「BIR 闭集里能落进 S1/S4/S3 的 default 的**只有** date/datetime」——由 `allowedFieldTypes`（`internal/bir/validate.go:14-32`）+ 各 switch 的显式臂 + composite 提前分支**推得**；我没穷举每条输入路径实跑。
- 「S4 的 `case "principal"`（`:646`）从 `buildValidation` 不可达」——静态读到 `buildValidation:526` 先 `continue` 了 principal；未构造输入验证。
- R27 §3「S4 漏列」的定性——基于逐条比对 R27 文本与源码，非运行证据。

**未做/未验**：
- MySQL/SQLite 物理类型实测（无容器）；本批不涉及。
- v1 后端单独端到端（§5 末）。
- 未验证 `date` 在 CEL/前端控件等其它消费面的行为（属 T-D2 及其它批）。

**结论强度自检**：本报告未使用「都/全部/必然/一定/所有」这类超出证据的量化断言；「唯一/只有」字样处均给出判据（闭集 + 显式臂 + 提前分支），并标注为静态推断。
