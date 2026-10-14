# R41 · T-F5 —— `requires` / 窗口锚点的授权面补齐（`rejectField` 检查 + `grantsFor` 登记）

**任务**：`T-F5`（team `_auto_249d72b5-736e-4c2d-8bea-0b99449d95df`，teammate `r41-tf5-authz-line`）
**状态**：完成（三处缺口闭合 + E1/E2/E3 可证伪实验 + fail-closed 反证 + 两次数值验收）
**仓库（可写）**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（分支 `integrate/sc-mini`）
**实测 HEAD**：`2321094`（任务书写 `7810932`；其上是 lead 的一个 docs 提交 `2321094`，**仅改 docs**，源码树与 `7810932` 一致——本次改动点 `compile.go` 在 `7810932` 处 sha256 = `00e76236…`，与我在 §4 复核到的改前哈希一致）
**只读参照**：`/Users/edo/Projects/sc-mini`（未触碰）
**二进制**：`/tmp/scc-tf5/scc`（`SCC_CACHE=/tmp/scc-tf5`）；改前对照二进制 `/tmp/scc-tf5-pre/scc`

---

## 0. 结论摘要

`T-F4` 报告（`R40-TF4-per-grant.md` §5）登记的同族三处缺口**全部成立**，本轮全部闭合，且改动**只在 `internal/analytics/compile.go` 的授权/登记面**，未触碰 lowering 与任何既有判定：

1. `compileRequire` 从未对 `r.Correlate` / `r.DateField` 做 `rejectField` → 在**调用点**（`compileQuery` 的 `for i := range q.Requires` 循环）补两条检查；
2. `q.DateField` 只登记、不检查 → 补一条检查（**只对显式锚点**，跳过被归一化的系统锚点）；
3. `grantsFor` 完全没有 `q.Requires` 的登记 → 补一个 `q.Requires` 循环。

**未破坏任何既有行为**：`go test ./...` = **ok 20 / FAIL 0**；六口径 conformance 数值与改前**逐个不变**（`analytics.x6` 仍 **115**）；改动面 = **2 个文件、+309 行、-1 行**，**无 golden 变动**（`git status` 仅两个 `.go` 文件被改）。

**一条额外发现（本轮不改，属另一族）**：`compileRequire` 有一条**可达的 fail-open** —— 参考字段的 target 实体未声明时，require 被静默丢弃且**无任何诊断**（`Failed()==false`）。经查它**在正常前链路不可达**（`internal/bir/validate.go:366-369` 的 KERN-003 保证参考 target 必声明），但对手工构造 snapshot（如单测）可达。详见 §1-Q1-S4 与 §6-①。

---

## 1. 第一步取证（Q1–Q3）

### Q2 —— `r.DateField` 在哪个实体上解析？（**本轮最易错点**）

**答案：在 require 自己的实体 `r.Entity` 上解析，因此授权集合必须取 `snap.QueryableFields(r.Entity, subject)`。**

证据（两处，互相印证）：

| # | `文件:行号` | 事实 |
|---|---|---|
| 1 | `internal/analytics/compile.go:504` | `reqEnt, ok := snap.Entity(r.Entity)` —— require 实体解析成 `reqEnt` |
| 2 | `internal/analytics/compile.go:536` | `out.DateFieldKind = dateFieldKind(reqEnt, out.DateField)` —— 锚点类型**用 `reqEnt` 查**，注释 `:534-535` 明写「against the require's OWN entity: the anchor column lives on the require's table, not the query's」 |

对照查询侧：`out.DateFieldKind = dateFieldKind(ent, out.DateField)`（`compile.go:314`）用的是**查询实体 `ent`**。两侧宿主不同 ⇒ 授权集合必须分别取宿主实体。

**同族先例（host-correct）**：via dimension 在 `compile.go:387-388` 用 `host := dimensionHost(...)` + `snap.QueryableFields(host, subject)`，正因「字段在链落到的实体上 ⇒ 用那个实体的 allowed」。我按同一范式为本轮 require 锚点取 `reqEnt` 的 allowed。

### Q3 —— `snap` 上「某实体某 subject 可读字段集合」的 API 与 `allowed` / `hostAllowed`

**答案：API 真实存在，名字就是 `QueryableFields`（复核通过，非转抄）：**

```
internal/analytics/snapshot.go:313  func (s *Snapshot) QueryableFields(entity, subject string) (map[string]FieldView, []Rejection)
```

单一字段版：`internal/analytics/snapshot.go:366  func (s *Snapshot) FieldVisibilityOf(entity, field, subject string) (FieldVisibility, string)`（`rejectField` 的 reason 来源，`compile.go:711`）。

`compileQuery` 内现成的两个集合同名但要分清：

| 变量 | 构造点 | 含义 |
|---|---|---|
| `allowed` | `internal/analytics/compile.go:292` `allowed, _ := snap.QueryableFields(ent.Name, subject)` | **查询实体 `ent`** 的可读字段集 |
| `hostAllowed` | `internal/analytics/compile.go:388` `hostAllowed, _ := snap.QueryableFields(host, subject)` | via chain **落点实体 `host`** 的可读字段集（host-correct） |

我新增处用到的第三个集合 `reqAllowed` = `snap.QueryableFields(reqEnt.Name, subject)`（`compile.go:369`），即 require 宿主实体的可读集。

复核命令（证明 API 名真实、且三处调用点）：

```
$ /usr/bin/grep -n "func (s \*Snapshot) QueryableFields\|QueryableFields(" internal/analytics/*.go
internal/analytics/snapshot.go:313:func (s *Snapshot) QueryableFields(entity, subject string) (map[string]FieldView, []Rejection) {
internal/analytics/compile.go:292:	allowed, _ := snap.QueryableFields(ent.Name, subject)
internal/analytics/compile.go:369:			reqAllowed, _ := snap.QueryableFields(reqEnt.Name, subject)
internal/analytics/compile.go:388:		hostAllowed, _ := snap.QueryableFields(host, subject)
```

### Q1 —— `compileRequire` 返回 `false` 时静默跳过该 require，这条路径今天可达吗？是否 fail-open？

**结论分两半：**

**（A）三条命名路径（`entity` / `correlate` / `date_field`）不可达 fail-open。** `compileRequire` 共 3 个 `return RequireIR{}, false`（`:506` `:514` `:517`），其中：

| `compileRequire` 的 false 条件 | 校验保证（`文件:行号`） | 保证的性质 |
|---|---|---|
| `snap.Entity(r.Entity)` 失败（`:505`） | `internal/analytics/validate.go:284-293`（PRES-034） | `req.Entity` 非空且已声明 |
| `ent.Field(r.Correlate)` 失败 / `Target==""`（`:512-515`） | `internal/analytics/validate.go:377-398`（validateCorrelate，PRES-061，在 `:333` 调用） | correlate 在**查询实体与 require 实体两侧**都已声明、均为 reference、且**同指向一个非空 target** |
| `snap.Entity(ref.Target)` 失败（`:516-518`） | **无人校验**（见 (B)） | — |

`date_field` 不参与 `compileRequire` 的 false 分支（`dateFieldKind` 对未声明锚点返回 `""` 而不失败），但 `internal/analytics/validate.go:311-332`（PRES-062）已保证其非空、已声明、时态。

**关键：即便 require 被跳过，`Compile` 也一定失败。** `Compile` 在 `compile.go:236` 无条件 `append(result.Diagnostics, Validate(doc, snap)...)`，而 `Failed()`（`compile.go:275-277`）= `diagnostic.HasErrors(Diagnostics) || len(Rejected) > 0`。上表每个 false 条件都伴随一条 `SeverityError` 的 PRES 诊断（`pres()` 在 `validate.go:593-603`：编码未注册时**默认 SeverityError**）⇒ **静默跳过 ≠ 静默错误结果**，编译期仍判失败。

**实验复验（手段②，实测）**：临时探针（构造三实体 snapshot，已跑完即删）输出：

```
S1 undeclared require entity:        diags=1 rejected=0 failed=true requires=0
S2 non-reference correlate:          diags=1 rejected=0 failed=true requires=0
S3 undeclared require date_field:    diags=1 rejected=0 failed=true requires=1
S4 dangling reference target:        diags=0 rejected=0 failed=false requires=0   ← 见 (B)
```

**手段①（静态）** 已如上逐条映射；**手段②（实验）** 为上面四行探针。两种手段一致 ⇒ 命名三路径**非 fail-open**，本轮**不需要**为它们额外处置。

**（B）🔴 额外发现：`snap.Entity(ref.Target)` 失败这条路径是一条可达的 fail-open（属另一族）。**

- **现象**：若参考字段的 `Target` 指向的实体**未在 snapshot 声明**，`validateCorrelate`（`validate.go:377-398`）**只**比较 `outer.Target == inner.Target`，**不检查该 target 实体是否声明**；于是无诊断、`Rejected` 为空、`Failed()==false`，而 `compileRequire` 在 `:516-518` 返回 `false` ⇒ **require 被静默丢弃，编译报成功**（探针 S4：`diags=0 rejected=0 failed=false requires=0`）。
- **为什么正常前链路不可达**：`internal/bir/validate.go:363-379` 对每个实体每个字段断言 `reference target %q not found`（KERN-003），且 `internal/bir/load.go:78` 在解析 BIR 时执行 `ValidateDiagnostics` ⇒ 任何**从磁盘加载**的 BIR 都保证参考 target 已声明。因此本条只在**绕过 BIR 校验手工构造 snapshot**（如单测）时可达。
- **处置**：属「resolution 失败」而非「授权」，且任务书 §1-Q1 明示「属另一族问题，本轮按 Q1 结论决定是否一并处置」。**本轮不改**（改它需要动 `validate.go` 或 `compileRequire` 的失败语义，会扩到本轮范围外）。已如实登记于 §6-①。

---

## 2. 改动面

```
$ git diff --numstat
63	1	internal/analytics/compile.go
246	0	internal/analytics/compile_test.go
```

- `internal/analytics/compile.go`：**+63 / -1**（`-1` 是旧的 require 调用行被替换）
  - `compile.go:315-326`：`q.DateField` 授权检查（只对**显式**锚点，跳过系统锚点）；
  - `compile.go:344-376`：`for i := range q.Requires` 循环内补 `r.Correlate`（查询实体 `ent` 侧，`compile.go:351-356`）与 `r.DateField`（require 宿主实体 `reqEnt` 侧，`compile.go:366-374`）两条 `rejectField`；
  - `compile.go:729-742`：`grantsFor` 补 `q.Requires` 的 `consumed` 登记（`r.Correlate` 恒登记；`r.DateField` 仅在 `r.Entity == ent.Name` 时登记，见下）。
- `internal/analytics/compile_test.go`：**+246 / -0**（新增 1 个 fixture helper + 1 个编译 helper + **5 个测试**）。

**⛔ 未触碰**：`internal/analytics/sqlgen.go`（lowering）、`conformance/extensions/**`、任何既有判定逻辑与断言、任何 golden。`git status --porcelain` 仅两个 `.go` 文件（外加一个既有的、与本次无关的未跟踪 `scc-lowcost-regress.zip`）。

### 2.1 落点约束的遵守

`compileRequire`（`compile.go:503`）签名**保持不动**（不含 `allowed`/`subject`），三条检查**全部落在调用点** `compile.go:344-376`（在 `compileQuery` 作用域，有 `allowed`/`subject`）。未为改签名而改更多文件。

### 2.2 两处需要说明的设计决定

1. **`grantsFor` 的登记加了 `r.Entity == ent.Name` 守卫**（`compile.go:739`）。`grantsFor(ent, ...)` 只为**查询实体**产出一张 grant list；`r.DateField` 属 require 宿主实体。任务的末循环 `for _, name := range ent.FieldNames()`（`compile.go:743`）本就会把不属于 `ent` 的名字过滤掉，但若 `ent` 恰好有同名字段，就会给「本实体一个从未发生的读取」记一笔授权。守卫使登记与「谁读它」严格一致。
2. **require 被拒时不 append 该 `RequireIR`**（`continue`，照 `:344`/`:353` 的 measure 范式）。对被拒 require 停止构造 IR，与 measure 分支一致；失败编译本就不会落 artifact（`sqlgen.go:303-306` 拒绝从失败编译出 SQL）。

### 2.3 改动 diff（`internal/analytics/compile.go`）

```diff
@@ -312,6 +312,19 @@ func compileQuery(...)
 	out.DateFieldKind = dateFieldKind(ent, out.DateField)
+	// The query's own window anchor is a field the statement READS — it is the
+	// column the window predicate bounds — so it goes through the same
+	// authorization question as a dimension key. Only an EXPLICIT date_field is
+	// a real field: the normalized default (out.DateField == SystemDateAnchor)
+	// is a managed column carrying no declared field, and checking it would
+	// refuse a query that declared no anchor at all. ...
+	if q.DateField != "" && !pattern.IsSystemDateField(q.DateField) && !isAllowed(allowed, q.DateField) {
+		rejections = append(rejections, rejectField(snap, ent.Name, q.DateField, subject,
+			fmt.Sprintf("query %s windows on %s.%s", q.ID, ent.Name, q.DateField)))
+	}
@@ -329,7 +342,39 @@
 	for i := range q.Requires {
-		if req, ok := compileRequire(&q.Requires[i], ent, snap, out.Window); ok {
+		r := &q.Requires[i]
+		// A require's correlate is a reference field the correlated EXISTS
+		// reads on the QUERY entity's own table ...
+		if r.Correlate != "" && !isAllowed(allowed, r.Correlate) {
+			rejections = append(rejections, rejectField(snap, ent.Name, r.Correlate, subject,
+				fmt.Sprintf("requires[%d] correlates %s.%s", i, ent.Name, r.Correlate)))
+			continue
+		}
+		// The require's own window anchor is resolved against the require's OWN
+		// entity (compileRequire: reqEnt, dateFieldKind(reqEnt, ...)), not the
+		// query's, so its authorization set is THAT entity's — the same
+		// host-correct rule a via dimension applies (dimensionHost). ...
+		if r.DateField != "" && !pattern.IsSystemDateField(r.DateField) {
+			if reqEnt, ok := snap.Entity(r.Entity); ok {
+				reqAllowed, _ := snap.QueryableFields(reqEnt.Name, subject)
+				if !isAllowed(reqAllowed, r.DateField) {
+					rejections = append(rejections, rejectField(snap, reqEnt.Name, r.DateField, subject,
+						fmt.Sprintf("requires[%d] windows on %s.%s", i, reqEnt.Name, r.DateField)))
+					continue
+				}
+			}
+		}
+		if req, ok := compileRequire(r, ent, snap, out.Window); ok {
 			out.Requires = append(out.Requires, req)
 		}
 	}
@@ -681,6 +726,23 @@ func grantsFor(...)
 	if q.DateField != "" {
 		consumed[q.DateField] = true
 	}
+	// A require reads its correlate on the query entity's table (the ON
+	// condition) and its own window anchor on the require entity's table. ...
+	for i := range q.Requires {
+		r := &q.Requires[i]
+		if r.Correlate != "" {
+			consumed[r.Correlate] = true
+		}
+		if r.DateField != "" && !pattern.IsSystemDateField(r.DateField) && r.Entity == ent.Name {
+			consumed[r.DateField] = true
+		}
+	}
```

`gofmt -l` 对两文件均无输出（干净）。

### 2.4 新增测试（`internal/analytics/compile_test.go`）

| 测试 | 作用 |
|---|---|
| `requireAuthzSnapshot`（helper，`:423`） | 三实体 fixture（Customer/Visit/Deal），受控对照：`secret_owner`（reference, sensitive）是 `customer` 的唯一差别对照；`secret_day`（date, sensitive）是 `visited_on` 的唯一差别对照 |
| `TestRequireCorrelateOnForbiddenReferenceIsRefused`（`:479`） | **E1-correlate**：`requires.correlate` 指向 sensitive reference ⇒ 必须被拒（`HiddenSensitive`） |
| `TestRequireWindowAnchorIsCheckedAgainstTheRequireEntity`（`:509`） | **E1-date_field + Q2 宿主判别**：require 实体=Visit、查询实体=Deal，锚点 `Visit.secret_day` ⇒ 断言 `Entity=="Visit"` 且 `HiddenSensitive` |
| `TestQueryWindowAnchorOnForbiddenFieldIsRefused`（`:539`） | **item-3**：`q.DateField` 指向 sensitive ⇒ 必须被拒 |
| `TestRequiresAndAnchorOnAllowedFieldsKeepCompiling`（`:571`） | **fail-closed 反证 + host-correct 判别**：require 实体=Visit 锚 `Visit.visited_on`（Deal 未声明）⇒ 必须编译通过 |
| `TestGrantListRecordsRequiresFields`（`:610`） | **E3**：require 的 `correlate`/`date_field` 必须出现在 `IR.Queries[].Fields` |

---

## 3. 三组必须能变红的实验（逐字命令与输出）

### E1 ——「越权字段」必须被拒（带具体原因）

```
$ go test -count=1 -v \
  -run 'TestRequireCorrelateOnForbiddenReferenceIsRefused|TestRequireWindowAnchorIsCheckedAgainstTheRequireEntity|TestQueryWindowAnchorOnForbiddenFieldIsRefused' \
  ./internal/analytics/
--- PASS: TestRequireCorrelateOnForbiddenReferenceIsRefused (0.00s)
--- PASS: TestRequireWindowAnchorIsCheckedAgainstTheRequireEntity (0.00s)
--- PASS: TestQueryWindowAnchorOnForbiddenFieldIsRefused (0.00s)
PASS
```

断言的是**具体原因**（`Reason == HiddenSensitive`）而非「有拒绝即可」；`TestRequireWindowAnchorIsCheckedAgainstTheRequireEntity` 还断言 `r.Entity == "Visit"`（宿主判别，见 E2 说明）。

### E2 —— 判别力：把新增 `rejectField` 改为必然通过

注入：在三处新增守卫前置 `false &&`（`q.DateField` 守卫、`r.Correlate` 守卫、`reqAllowed` 守卫各一处），**未动** `grantsFor` 的登记。

```
$ go test -count=1 -v -run '<上面三个 + 反证 + E3>' ./internal/analytics/
--- FAIL: TestRequireCorrelateOnForbiddenReferenceIsRefused (0.00s)
--- FAIL: TestRequireWindowAnchorIsCheckedAgainstTheRequireEntity (0.00s)
--- FAIL: TestQueryWindowAnchorOnForbiddenFieldIsRefused (0.00s)
--- PASS: TestRequiresAndAnchorOnAllowedFieldsKeepCompiling (0.00s)
--- PASS: TestGrantListRecordsRequiresFields (0.00s)
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.447s
```

注入下 E1 的具体失败原因（证明是「真 fail-open」而非断言挑刺）：

```
compile_test.go:495: subject "finance": requires correlate Visit.secret_owner must be refused; rejected=[]
```

即：**无守卫时越权 correlate 编译通过、`rejected=[]`**。

**fail-closed 反证的价值**：注入让三条 E1 断言**变红**的同时，`TestRequiresAndAnchorOnAllowedFieldsKeepCompiling` **仍绿**——两条断言互补：单靠任一条，劣质实现（如「拒绝所有 require」）都能骗过；两条合起来才钉死。（与 `T-F4` 观察一致：反证在注入下仍绿正是它的价值。）

**还原 + sha256 复原 + 复绿**：

```
$ cp /tmp/tf5_compile_saved.go internal/analytics/compile.go
$ shasum -a 256 internal/analytics/compile.go
0070549133a1d9bcb8ad80da0f57b0f31e25046c757fee3084206339671c9e06  internal/analytics/compile.go
$ cat /tmp/tf5_compile_before.sha
0070549133a1d9bcb8ad80da0f57b0f31e25046c757fee3084206339671c9e06  internal/analytics/compile.go
$ go test -count=1 -run 'TestRequire|TestQuery|TestGrantListRecordsRequiresFields' ./internal/analytics/
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.254s
```

改前/注入前/还原后 sha256 三者相同 ⇒ 逐字节复原。

### E3 —— 登记的判别力

**判据①（单测，`QueryIR.Fields` 无 artifact golden）**：把 `q.Requires` 的两条登记各前置 `false &&` 移除：

```
$ go test -count=1 -v -run 'TestGrantListRecordsRequiresFields' ./internal/analytics/
    compile_test.go:631: the require's correlate must appear in the grant list; got []
    compile_test.go:634: the require's anchor must appear in the grant list; got []
--- FAIL: TestGrantListRecordsRequiresFields (0.00s)
FAIL
```

**判据②（`analytics.ir.json` 端到端 diff）**：改前二进制 `/tmp/scc-tf5-pre/scc`（源码 `git checkout HEAD -- compile.go` 构建，随后还原）与改后 `/tmp/scc-tf5/scc` 各跑一次 `scc analytics <analytics.x6/input> -o <out> --subject finance --backend laravel`，对整个 `analytics.ir.json` 做 diff：

```
$ diff <(python3 -m json.tool /tmp/tf5-ir-pre/analytics.ir.json) \
       <(python3 -m json.tool /tmp/tf5-ir-post/analytics.ir.json)
279a280,283
>                     "field": "customer",
>                     "basis": "unrestricted"
>                 },
>                 {
```

全文件**唯一差异**是 `visits_linked_prior` 的 grant list 多了 `customer`（改前 `[('visited_on', 'unrestricted')]` → 改后 `[('customer', 'unrestricted'), ('visited_on', 'unrestricted')]`）——正是 require 的 correlate 被登记。两判据都实测能变红/变差异 ⇒ 登记真实生效。

---

## 4. 常态验收（改前 → 改后，逐字口径）

**口径**：测于 HEAD `2321094`；`go test` = 单跑全量 `go test -count=1 ./...`；conformance = 单跑、带 `--level all`；二进制 `/tmp/scc-tf5/scc`（独立 `SCC_CACHE=/tmp/scc-tf5`）。改前二进制 `/tmp/scc-tf5-pre/scc`（源码 = HEAD 的 `compile.go`，sha256 `00e76236…`）。

| 项 | 命令 | 改前 | 改后 |
|---|---|---|---|
| `go test ./...` | `go test -count=1 ./...` | **ok 20 / FAIL 0** | **ok 20 / FAIL 0** |
| 裸跑 conformance | `scc conformance --level all` | **50** | **50** |
| `analytics.x6` | `scc conformance --level all --extension analytics.x6` | **115** | **115** |
| `presentation.x6` | 同上 `--extension presentation.x6` | **77** | **77** |
| `wire.x6` | 同上 `--extension wire.x6` | **51** | **51** |
| `reporting.x6` | 同上 `--extension reporting.x6` | **79** | **79** |
| `service.x6` | 同上 `--extension service.x6` | **67** | **67** |
| `actions.x6` | — | **未执行**（见 §6-②） | **未执行** |

- `analytics.x6` **逐字未变 = 115**，**符合预期且已归因**：全仓 `requires:` 声明**仅 1 处**（`conformance/extensions/analytics.x6/input/analysis.yaml:106-109`，`correlate: customer` / `date_field: visited_on`），且 `catalog.json` golden 证明 `customer`/`visited_on`/`amount`/`status`… **全部 `unrestricted`**（`conformance/extensions/analytics.x6/expected/catalog.json`，basis 均为 `unrestricted`）⇒ 新守卫**不命中**。另：`analytics.x6` 的 artifact 比对器只比 `sql/**` + `analytics.json` + `catalog.json`（`internal/conformance/analytics_artifacts.go:103-123`），**不读** `analytics.ir.json` ⇒ `grantsFor` 登记的变化不会扰动它。
- 我实测抽样复核了语料侧的授权声明：全语料唯一授权相关字段是 `Visit.remark`(sensitive)/`Visit.internal_token`(write_only)，且**没有任何 query 消费它们**（`business.ir.yaml:55-56`）。
- **未执行 `actions.x6`**：任务书 §4 明确本机该扩展反复 137（T1 容器层 composer 阶段被 SIGKILL），要求**跳过并如实登记**。本轮遵从，未为让它绿而改任何东西。

---

## 5. `T-F3`（`duration`）落点是否有更新

**任务书 §8-⑤ 要求复核 `R40` §5 清单是否有误。结论：§5 的落点**方向正确，但有一处与 T-F5 的处置不一致，需 lead 裁定**：

1. **`from.date_field` 宿主 = `fromEnt`（require/from 侧实体）** —— 与我在 **Q2** 独立复核的 require 锚点宿主（`reqEnt`）**一致**。§5 正确。✅
2. **`m.Duration.ToField` 在量测分支 + `grantsFor` 的 measures 循环** —— 与既有 `m.Field`/`m.Per` 同 lane，方向正确。✅
3. **`grantsFor` 需新增 `q.Requires`/duration 循环** —— 我已新增 `q.Requires` 循环（`compile.go:729-742`）；**`duration` 的 `from.correlate`/`from.date_field` 登记加在同一循环即可**（`compile.go:737` 处，紧邻 `q.Requires`）。✅ 落点已被本轮实现钉定。
4. **⚠️ 不一致点（建议 lead 裁定）**：`R40` §5 认为 `from.correlate` 应**在两侧检查**（查询实体 `ent` **与** `from.entity` 对应实体）；而本任务书 §3-item-1 要求 `requires.correlate` **只在查询实体 `ent` 上检查**。物理上确实两侧都读该 FK 列：`compileRequire` 的 `On`（`compile.go:526-527`）读的 `reqEnt` 侧列名由 `naming.FKName(ref.Target)` 导出，而 `validateCorrelate` 保证两侧同 target ⇒ `reqEnt.correlate` 语义上被读。**我按任务书 §3-item-1 只查了 `ent` 侧**（未擅自扩域）。⇒ **建议**：T-F3 落地时，若要按 §5 对 `duration.from.correlate` 做两侧检查，则应同步复核 `requires.correlate` 是否需要补 `reqEnt` 侧（§5 与 §3-item-1 的差异）。本轮**如实登记、不擅自处置**。
5. 附带更正：`R40` §5 表内的行号（如 `compile.go:337-375`、`:651-667`、`:668`）是 **`2ce90e5`（T-F4 后）** 的行号；经 T-F5 改动后已整体下移（量测分支现约 `:350-388`、`grantsFor` measures 循环约 `:694-712`、dimensions 循环约 `:712-723`）。落点**语义**不变，仅行号需刷新。

---

## 6. 未完成 / 不确定项（如实登记）

1. **🔴 `compileRequire` 的一条可达 fail-open（属另一族，本轮不改）**：参考字段 target 实体未声明时（`compile.go:516-518`），require 被静默丢弃且 `Failed()==false`（探针 S4：`diags=0 rejected=0 failed=false requires=0`）。正常前链路不可达（`internal/bir/validate.go:366-369` KERN-003 + `internal/bir/load.go:78`），但手工构造 snapshot 可达。**建议另一族任务处置**（如给 `validateCorrelate` 补 target 实体声明检查）。已显著标注于 §1-Q1-(B)。
2. **`actions.x6` 未执行**：任务书 §4 明示本机 137（环境问题），跳过。**非本轮引入、非本轮验证**。
3. **`requires.correlate` 仅查 `ent` 侧**：按任务书 §3-item-1 执行；与 `R40` §5 对 `duration.from.correlate` 的「两侧」要求存在差异，已登记于 §5-4，**待 lead 裁定是否补 `reqEnt` 侧**。
4. **`q.DateField` 检查在「未声明锚点」时的副作用**：若 `q.DateField` 显式声明了一个**未声明**的字段，`validateDateField` 已报 PRES-039；我的新守卫会**额外**产出一条 `HiddenUnknownField` 的 `Rejection`。二者只共同出现在**已失败**编译上，判决不变；无任何既有测试/语料命中该组合（`analytics.x6` 仍 115）。
5. **`QueryIR.Fields` 无 artifact golden** 是项目既有事实（非本轮引入），故 E3 判据用「单测 + `analytics.ir.json` 端到端 diff」替代 golden（同 `R40` §3-E3 先例）。
6. 本报告全部数值的 HEAD 为 `2321094`；`go test` 为**单跑全量**口径；conformance 为**单跑 + `--level all`** 口径。
