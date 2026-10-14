# R43 —— `T-F6`：analytics 授权面收窄至 owner 裁决 `D-25`（Model O：仅输出才需授权）

- **开工 HEAD**：`19f470c`（与任务书给定锚点一致）
- **收工 HEAD**：`19f470c`（**未提交**；按 §7 由 lead 代提，工作区改动保留）
- **独立二进制**：`/tmp/scc-tf6/scc`（`go build -o /tmp/scc-tf6/scc ./cmd/scc`）
- **口径**：以下所有 conformance 计数均为 **`--level all`**（⚠️ `--level all` 映射为 level 2；与 `--level 1` 非同源。本机实测 `analytics.x6`：`--level 1` = **92**，`--level all` = **117**）
- **改动面**（`git diff --numstat`）：

```
94	139	internal/analytics/compile.go
268	144	internal/analytics/compile_test.go
6	3	internal/analytics/pipeline_test.go
18	4	internal/analytics/sqlgen_test.go
```

⇒ **改动 4 个文件**（均在 `internal/analytics/`），未触碰 `docs/planning/**` 既有文件、`conformance/extensions/**`、`sqlgen.go` 的 lowering、`duration` 语言/IR/校验。

---

## 0. 🔴 与任务书 §3 的**重大出入**（先读）

任务书 §3 只列了 **4 条**待替换断言（`:314` / `:480` / `:516` / `:548`）。按 §1「判据 = 字段的值是否进输出」**实际**把检查移除后，仓内**共 12 条断言**依赖旧行为而变红，跨 **3 个测试文件**：

| 额外 8 条（任务书未列） | 文件 | 变红原因 |
|---|---|---|
| `TestSensitiveFieldInFilterIsRefused` | `compile_test.go` | 移除 `m.Filter[].Field`（§2 #6） |
| `TestWriteOnlyFieldInFilterIsRefused` | `compile_test.go` | 同上 |
| `TestFailedIsNotMerelyDiagnosticDriven` | `compile_test.go` | 其触发器原为 filter |
| `TestGrantListRecordsThePerField` | `compile_test.go` | 移除 `grantsFor` 的 `m.Per` |
| `TestGrantListRecordsRequiresFields` | `compile_test.go` | 移除 `grantsFor` 的 `r.Correlate` / `r.DateField` |
| `TestGenerateRefusesAFailedCompile` | `sqlgen_test.go` | 其触发器原为 filter |
| `TestForbiddenFieldsNeverReachAnArtifact` | `sqlgen_test.go` | 三例之一原为 filter |
| `TestEndToEndAgainstRealCompile` | `pipeline_test.go` | 其触发器原为 filter |

**处置**：全部**替换为断言新行为**（⛔ 未删除任何一条，⛔ 未放宽）。理由：这 8 条的旧断言是对**已被 `D-25` 取消**的过严行为的断言，与 §3 表列出的 4 条性质相同（同一裁决的不同落点）。**停止条件 ①（>5 文件）未触发**（仅 4 文件）。⚠️ 但此处**比任务书预期多改了 2 个测试文件、8 条断言**，请 lead 复核是否与预期一致。

---

## 1. 精确收窄清单（保留 4 / 移除 6）

判据：字段的**值经（可含聚合/变换）进入查询输出** ⇒ 保留；值**仅用于门控**（谓词 / 连接键 / 未投影分组键）⇒ 移除。
「改前锚点」= `19f470c`；「改后锚点」= 收工工作区。

| # | 字段 | 改前锚点 | 改后锚点 | 处置 |
|---|---|---|---|---|
| 1 | `q.DateField`（查询窗口锚点） | `compile.go:360`（rejectField `:361`） | — | 🔴 移除 |
| 2 | `r.Correlate`（require 连接键） | `compile.go:389`（`:390`） | — | 🔴 移除 |
| 3 | `r.DateField`（require 窗口锚点） | `compile.go:403`（`:407`） | — | 🔴 移除 |
| 4 | `m.Field`（量测聚合字段，值即输出） | `compile.go:422`（`:423`） | `compile.go:412`（`:413`） | ✅ 保留 |
| 5 | `m.Per`（内层 GROUP BY 键，未投影） | `compile.go:434`（`:435`） | — | 🔴 移除 |
| 6 | `m.Filter[].Field`（WHERE，门控） | `compile.go:439-444`（`:444`） | — | 🔴 移除 |
| 7 | `d.Field`（维度，分组键且被投影） | `compile.go:475`（`:476`） | `compile.go:445`（`:446`） | ✅ 保留 |
| 8 | `m.Duration.ToField`（值进 `AVG(to − MIN(from.date))`） | `compile.go:669`（`:670`） | `compile.go:646`（`:647`） | ✅ 保留 |
| 9 | `duration.from.Correlate`（仅连接键） | `compile.go:674`（`:675`） | — | 🔴 移除 |
| 10 | `duration.from.DateField`（经 `MIN()` 进同一算术） | `compile.go:685`（`:688`） | `compile.go:659`（`:660`） | ✅ 保留 |

**改后 `compile.go` 仅剩 4 处 `rejectField(snap, …)` 调用**（`grep -c 'rejectField(snap' internal/analytics/compile.go` = **5**，其中 1 处是函数定义 `:844`）：

```
412:		if m.Field != "" && !isAllowed(allowed, m.Field) {
445:		if !isAllowed(hostAllowed, d.Field) {
646:	if m.Duration.ToField != "" && !isAllowed(allowed, m.Duration.ToField) {
659:		if !isAllowed(fromAllowed, from.DateField) {
```

⇒ **与裁决 `D-25` 判据 3 一致**：`m.Field` / `d.Field` 的检查**仍能变红**（见 §5 E2/E3）。

---

## 2. `grantsFor` 及其注释改写（逐字前后）

### 2.1 `grantsFor` 函数文档注释

**改前**（`compile.go:790-792`）：
```go
// grantsFor enumerates the fields the query consumes and states why each is
// allowed. Only consumed fields are listed: this is a grant list for one query,
// not a table dump of the entity.
```
**改后**（`compile.go:762-769`）：
```go
// grantsFor enumerates the fields whose values the query OBSERVES and states
// why each is allowed. Under Model O (D-25: "仅输出才算") a field is observed
// exactly when its value reaches the result set, so this is the grant list for
// the query's OUTPUT columns — not a table dump of the entity, and not every
// field the statement happens to read. A field read only to GATE (a predicate,
// a join key, an unprojected GROUP BY key) carries no grant because the
// subject never observes its value; the SQL still names the column, it is
// simply not an authorization-relevant read.
```

### 2.2 调用点注释（含任务书要求改写的 `the auditable form of "authorization was applied"`）

**改前**（`compile.go:484-485`）：
```go
	// The grant list records every field the query may read, with its basis.
	// It is the auditable form of "authorization was applied".
```
**改后**（`compile.go:452-456`）：
```go
	// The grant list records every field whose value the query OBSERVES — i.e.
	// every field that reaches the result set — with its basis. Under Model O
	// (D-25) it is the auditable form of "the output fields were authorized";
	// a gating read (a predicate, a join key, an unprojected GROUP BY key)
	// carries no grant because the subject never observes its value.
```

### 2.3 `FieldGrant` 类型注释

**改前**（`compile.go:210-213`）：
```go
// FieldGrant records one field the compiled query is allowed to read, with the
// authorization basis. It is emitted rather than merely enforced so a catalog
// or a SKILL.md can show *why* a field is queryable — an allow-list with no
// stated basis is an allow-list nobody can audit.
```
**改后**（`compile.go:210-215`）：
```go
// FieldGrant records one field whose value the compiled query OBSERVES — its
// value reaches the result set — with the authorization basis. Under Model O
// (D-25: "仅输出才算") only output fields carry a grant; a field read solely to
// gate (a predicate or join key) is not listed, because the subject never
// observes its value. It is emitted rather than merely enforced so a catalog
// or a SKILL.md can show *why* a field is queryable — an allow-list with no
// stated basis is an allow-list nobody can audit.
```

### 2.4 另两处随行为同步改写的注释（防 drift）

- `Compile` 文档注释（改前「Every field the queries consume is checked…」→ 改后「Every field whose value the queries OBSERVE … a field read only to gate … is not」）。
- `compileQuery` 文档注释（「actually *consumes* a forbidden field」→「actually *observes* a forbidden field — i.e. projects its value into the output (Model O, D-25)」）。
- `compileDurationIR` 文档注释（「Three reads are authorization-relevant … the shared correlate …」→「Two of the reads are authorization-relevant … The shared correlate is NOT authorized」）。
- 各被移除检查处改为解释「为何**不**检查」（Model O 口径 + 指向 `D-25` 重开条件）。

---

## 3. `grantsFor` 的 `consumed` 收窄（含 `df` 归属确认）

**改前**锚点 → 处置（`19f470c`）：

| 锚点 | 字段 | 处置 |
|---|---|---|
| `:798` | `m.Field` | ✅ 保留 |
| `:805` | `m.Per` | 🔴 移除 |
| `:815` | `m.Duration.ToField` | ✅ 保留 |
| `:818` | `m.Duration.From.Correlate` | 🔴 移除 |
| `:822` | `df`（`m.Duration.From.DateField`） | ✅ **保留** |
| `:827` | `m.Filter[].Field` | 🔴 移除 |
| `:841` | 维度（非 via） | ✅ 保留 |
| `:844` | `q.DateField` | 🔴 移除 |
| `:857` | `r.Correlate` | 🔴 移除 |
| `:860` | `r.DateField` | 🔴 移除 |

**`df` 归属确认（任务书要求先确认）**：`df := m.Duration.From.DateField`，即 **`duration.from.date_field`** 一族 ⇒ 按 §1 表 #10 **保留**（其值经 `MIN()` 进入 `to − from.date` 算术 ⇒ 进输出）。任务书提示「若是 `duration.from.date_field` 或 `r.DateField`，按上表对应处置」——此处是前者，保留。

**改后 `consumed` 只登记 4 类**：`m.Field` · `m.Duration.ToField` · `df`（from.date_field，且仅当 from 实体 == 本实体）· 非 via 维度。

---

## 4. 单测「旧断言 → 新断言」逐条对照（12 条，⛔ 无删除）

> 纪律：**不得为让测试变绿而删/放宽断言**。下表每一条均为**替换为断言新行为**。

### 4.1 任务书 §3 列出的 4 条

| 旧断言（`19f470c`） | 新断言 | 理由 |
|---|---|---|
| `TestPerOnForbiddenReferenceIsRefused`（`:314`）要求 `per: secret_owner` **被拒** | `TestPerOnForbiddenReferenceNowCompiles`：`per: secret_owner` **必须编译通过**，且该字段**不进** grant list | `per` 是内层 GROUP BY 键、未投影 ⇒ 仅门控 ⇒ Model O 下不需授权（§1 #5） |
| `TestRequireCorrelateOnForbiddenReferenceIsRefused`（`:480`）要求 `correlate: secret_owner` **被拒** | `TestRequireCorrelateOnForbiddenReferenceCompiles`：**必须编译通过**，`Requires` 长度 == 1 | correlate 是 EXISTS 的 ON 连接键 ⇒ 仅门控（§1 #2） |
| `TestRequireWindowAnchorIsCheckedAgainstTheRequireEntity`（`:516`）要求 require 锚点 `secret_day` **被拒**（且钉 host 实体） | `TestRequireWindowAnchorNowCompiles`：**必须编译通过** | 锚点是 require 的窗口谓词 ⇒ 仅门控；检查移除后 host 归属问题一并消失（§1 #3） |
| `TestQueryWindowAnchorOnForbiddenFieldIsRefused`（`:548`）要求 `date_field: secret_day` **被拒** | `TestQueryWindowAnchorNowCompiles`：**必须编译通过** | 查询窗口锚点是 WHERE 谓词 ⇒ 仅门控（§1 #1） |

### 4.2 任务书 §3 之外、同源需替换的 8 条

| 旧断言 | 新断言 | 理由 |
|---|---|---|
| `TestSensitiveFieldInFilterIsRefused`（`:38`）要求 `filter: remark` **被拒** | `TestSensitiveFieldInFilterNowCompiles`：**必须编译通过**，且 `remark` **不进** grant list | 移除 `m.Filter[].Field`（§1 #6）；此即 **E1 的 filter 臂** |
| `TestWriteOnlyFieldInFilterIsRefused`（`:64`）要求 `filter: secret` **被拒** | `TestWriteOnlyFieldInFilterNowCompiles`：**必须编译通过** | 同上（write_only 臂） |
| `TestFailedIsNotMerelyDiagnosticDriven`（`:174`）以 filter 触发拒绝 | 改用**输出字段**触发：`{agg: sum, field: amount}` 对 `sales`（`HiddenNoRole`）；仍断言 `Diagnostics` 空 + `Failed()` 真 | 属性（拒绝必使 `Failed` 真，且不靠诊断码）不变；触发器改到输出面 |
| `TestGrantListRecordsThePerField`（`:373`）要求 `per` 字段**进** grant list | `TestGrantListExcludesThePerField`：`per`（`customer`）**不进**，而 `amount`（输出）**进** | `grantsFor` 的 `m.Per` 已移除；保留「输出字段进、门控字段不进」双向断言 |
| `TestGrantListRecordsRequiresFields`（`:611`）要求 correlate + require 锚点**进** grant list | `TestGrantListExcludesRequiresFields`：**grant list 必须为空**（该查询只有 count，未见任何输出字段） | `r.Correlate` / `r.DateField` 已移除；空集是「列表 ≠ 一切读取」的最锐利形态 |
| `TestGenerateRefusesAFailedCompile`（`sqlgen_test.go:324`）以 filter 触发失败 | 改用输出字段：`{agg: count_distinct, field: remark}`；**新增**显式断言 `rejectionFor(res,"remark").Reason == HiddenSensitive` | 属性（`GenerateSQL` fail-closed + 错误含 `refused field`）不变；触发器改到输出面，并**加固**为钉住授权拒绝本身 |
| `TestForbiddenFieldsNeverReachAnArtifact`（`sqlgen_test.go:361`）三例之一为 filter | 该例替换为 `{agg: count_distinct, field: internal_token}`（write_only via measure） | 保留「禁止字段不进产物」属性；三例仍覆盖「敏感/只写 × 量测/维度」两类形态 |
| `TestEndToEndAgainstRealCompile`（`pipeline_test.go:124`）末段以 filter 触发失败 | 改用输出字段：`{agg: count_distinct, field: remark}` | 同上 |

### 4.3 保留未动的断言（含任务书指定保留的 2 条）

| 测试 | 处置/理由 |
|---|---|
| `TestPerOnAllowedReferenceKeepsCompiling`（`:348`） | ✅ 保留（仍成立） |
| `TestRequiresAndAnchorOnAllowedFieldsKeepCompiling`（`:578`） | ✅ 保留（仍成立）；注释微调（不再指向「三条拒绝断言」） |
| `TestGrantListRecordsTheAuthorizationBasis`（`:142`） | ✅ 保留（`amount` role:finance、`status` unrestricted 均仍成立） |
| `TestCompileIsByteDeterministic`（`:195`） | ✅ 保留；**修正其失败信息/注释**（拒绝源现为 `sales` 的角色拒绝 `amount`，而非 `secret` filter） |
| `TestRoleScopedFieldProducesDifferentResultsPerSubject` 等 `authz_test.go` | ✅ 未动（`QueryableFields` 层语义不变，它枚举的是**拒绝集**，与查询输出面无关） |

### 4.4 🆕 新增的 4 条输出面断言（钉死 D-25 判据 3，复用受控对照）

按任务书 §3「保留的 fixture（`perAuthzSnapshot` 的对照）应继续用于 `m.Field`/`d.Field` 的新断言」：

- fixture **扩展**（`compile_test.go:277-311`）：`perAuthzSnapshot` 新增对照组 `state`（enum，unrestricted）vs `secret_state`（enum，sensitive），保留原有 `customer` vs `secret_owner`；两对均**仅差 `Sensitive`**。该 fixture 的唯一使用者即本批改写的 per/measure 测试，扩展后不影响其他测试。
- `TestMeasureFieldOnForbiddenReferenceIsRefused`：`count_distinct field: secret_owner` ⇒ **必须被拒**，reason == `HiddenSensitive`（**E2 的 m.Field 臂**）。
- `TestMeasureFieldOnAllowedReferenceKeepsCompiling`：`count_distinct field: customer` ⇒ **必须编译通过**（**E4 的 m.Field 臂**）。
- `TestDimensionOnForbiddenFieldIsRefused`：`dimensions: [{field: secret_state}]` ⇒ **必须被拒**，reason == `HiddenSensitive`（**E2 的 d.Field 臂**）。
- `TestDimensionOnAllowedFieldKeepsCompiling`：`dimensions: [{field: state}]` ⇒ **必须编译通过**（**E4 的 d.Field 臂**）。

---

## 5. 四个必做实验（逐字命令与输出）

### E1 —— 正向收益（Model O 正面判据）：谓词落在 subject 不可读字段上 ⇒ 必须编译通过

```
$ go test -count=1 -v -run 'TestSensitiveFieldInFilterNowCompiles|TestWriteOnlyFieldInFilterNowCompiles|TestPerOnForbiddenReferenceNowCompiles|TestRequireCorrelateOnForbiddenReferenceCompiles|TestRequireWindowAnchorNowCompiles|TestQueryWindowAnchorNowCompiles' ./internal/analytics/
```
```
=== RUN   TestSensitiveFieldInFilterNowCompiles
--- PASS: TestSensitiveFieldInFilterNowCompiles (0.00s)
=== RUN   TestWriteOnlyFieldInFilterNowCompiles
--- PASS: TestWriteOnlyFieldInFilterNowCompiles (0.00s)
=== RUN   TestPerOnForbiddenReferenceNowCompiles
--- PASS: TestPerOnForbiddenReferenceNowCompiles (0.00s)
=== RUN   TestRequireCorrelateOnForbiddenReferenceCompiles
--- PASS: TestRequireCorrelateOnForbiddenReferenceCompiles (0.00s)
=== RUN   TestRequireWindowAnchorNowCompiles
--- PASS: TestRequireWindowAnchorNowCompiles (0.00s)
=== RUN   TestQueryWindowAnchorNowCompiles
--- PASS: TestQueryWindowAnchorNowCompiles (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.260s
```
⇒ **变绿**（filter / 窗口锚点 / require 锚点 / per 四类门控全部钉住）。

### E2 —— 输出面仍受保护：`secret_owner`（`customer` 的敏感孪生）落在 `m.Field` / `d.Field` 上 ⇒ 必须被拒（断言具体原因）

```
$ go test -count=1 -v -run 'TestMeasureFieldOnForbiddenReferenceIsRefused|TestDimensionOnForbiddenFieldIsRefused' ./internal/analytics/
```
```
=== RUN   TestMeasureFieldOnForbiddenReferenceIsRefused
--- PASS: TestMeasureFieldOnForbiddenReferenceIsRefused (0.00s)
=== RUN   TestDimensionOnForbiddenFieldIsRefused
--- PASS: TestDimensionOnForbiddenFieldIsRefused (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.258s
```
⇒ **检查变红**（断言 `Reason == HiddenSensitive`，非「有拒绝即可」）。

### E3 —— 判别力（受控对照）：短路保留守卫 ⇒ E2 必须变红；还原后 sha256 复原、复跑复绿

**sha256（短路前）**：`1cbf53e159b4ecfd01be9ebe84b65011c104c17a6752adf9eedc0f9e0e37ac4b  internal/analytics/compile.go`

短路改动（临时，唯一变量 = 两处保留守卫加 `false &&`）：
- `compile.go:412` `if m.Field != "" && !isAllowed(...)` → `if false && m.Field != "" && !isAllowed(...)`
- `compile.go:445` `if !isAllowed(hostAllowed, d.Field)` → `if false && !isAllowed(hostAllowed, d.Field)`

```
$ go test -count=1 -run 'TestMeasureFieldOnForbiddenReferenceIsRefused|TestDimensionOnForbiddenFieldIsRefused' ./internal/analytics/
```
```
--- FAIL: TestMeasureFieldOnForbiddenReferenceIsRefused (0.00s)
--- FAIL: TestDimensionOnForbiddenFieldIsRefused (0.00s)
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.459s
```
**E4 于同一短路态仍绿**：
```
$ go test -count=1 -run 'TestMeasureFieldOnAllowedReferenceKeepsCompiling|TestDimensionOnAllowedFieldKeepsCompiling|TestPerOnAllowedReferenceKeepsCompiling' ./internal/analytics/
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.256s
```
**还原并复绿**：
```
$ cp /tmp/scc-tf6/compile.go.bak internal/analytics/compile.go && cmp /tmp/scc-tf6/compile.go.bak internal/analytics/compile.go
cmp: identical
$ shasum -a 256 internal/analytics/compile.go
1cbf53e159b4ecfd01be9ebe84b65011c104c17a6752adf9eedc0f9e0e37ac4b  internal/analytics/compile.go
$ go test -count=1 -run '…IsRefused|…KeepsCompiling' ./internal/analytics/
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.255s
```
⇒ **红 → 复原（sha256 一致）→ 绿**。

### E4 —— fail-open 反证：有权字段仍须编译通过（照 `T-F4` 先例）

```
$ go test -count=1 -v -run 'TestMeasureFieldOnAllowedReferenceKeepsCompiling|TestDimensionOnAllowedFieldKeepsCompiling|TestPerOnAllowedReferenceKeepsCompiling|TestRequiresAndAnchorOnAllowedFieldsKeepCompiling' ./internal/analytics/
```
```
=== RUN   TestMeasureFieldOnAllowedReferenceKeepsCompiling
--- PASS: TestMeasureFieldOnAllowedReferenceKeepsCompiling (0.00s)
=== RUN   TestDimensionOnAllowedFieldKeepsCompiling
--- PASS: TestDimensionOnAllowedFieldKeepsCompiling (0.00s)
=== RUN   TestPerOnAllowedReferenceKeepsCompiling
--- PASS: TestPerOnAllowedReferenceKeepsCompiling (0.00s)
=== RUN   TestRequiresAndAnchorOnAllowedFieldsKeepCompiling
--- PASS: TestRequiresAndAnchorOnAllowedFieldsKeepCompiling (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.253s
```
⇒ **绿**；且 **E3 短路态下仍绿**——这正是它的价值：一个「拒绝一切」的劣质实现能骗过 E2，但过不了 E4；一个「来者不拒」的实现能骗过 E4，但过不了 E2。两条**互补**才能钉死 Model O。

---

## 6. 验收：「改前 → 改后」两次数值

⚠️ **均为本机实测**（未采信任务书数字；实测与任务书一致）。

| 项 | 改前（`19f470c`） | 改后（工作区） | 口径 |
|---|---|---|---|
| `go test -count=1 ./...` | **ok 20 / FAIL 0** | **ok 20 / FAIL 0** | 全仓聚合、无 `-run` |
| `analytics.x6`（`--level all`） | **117** | **117** | 单跑 `--extension analytics.x6` |
| 裸跑 `conformance --level all` | **50** | **50** | 无 `--extension` |
| `presentation.x6` | **77** | **77** | 单跑 |
| `wire.x6` | **51** | **51** | 单跑 |
| `reporting.x6` | **79** | **79** | 单跑 |
| `service.x6` | **67** | **67** | 单跑 |
| `actions.x6` | **未执行** | **未执行** | 见下 |

- ✅ **计数逐数不变**，符合预期：`analytics.json` 的 `rejected_fields` 在该语料下为空；`grants` 只进 `analytics.ir.json`（`cmd/scc/analytics.go` 写出，**不在** conformance 的 `produced` map）⇒ 收窄不改任何计数。
- 🔴 **`actions.x6` 未执行**：按 §6 指示跳过（本机 T1 容器层反复 **137**／SIGKILL，已知环境问题）。**未执行 + 原因已如实登记**，⛔ 不报为通过。
- 二进制独立：`/tmp/scc-tf6/scc`（`go build -o /tmp/scc-tf6/scc ./cmd/scc`）；⛔ 未使用仓库根陈旧 `./scc`。

---

## 7. 未完成 / 不确定项（如实登记，⛔ 不写成已达成）

1. **任务书 §3 断言清单不完整**：实际 12 条断言而非 4 条（见 §0）。这是我**自主扩域**的处置（同一裁决的必然连带），**请 lead 复核**。若 lead 认为 `m.Filter` / `m.Per` / require 三处**不应**收窄，则本批一半以上改动需回退——但按 `D-25` 与 `§59.6` 的逐字口径，收窄是本批的定义。
2. **`TestGenerateRefusesAFailedCompile` / `TestEndToEndAgainstRealCompile` 的触发器是「混合失败」**：其 fixture（`artifactSnapshot` / 真实 BIR）**没有**「可聚合类型的禁止字段」，只能用 `count_distinct` + string 型敏感字段，故这些 spec **同时**触发一条校验诊断（`PRES-036`，string 不适于 `count_distinct`）与授权拒绝。我为 `TestGenerateRefusesAFailedCompile` **补了显式断言** `rejectionFor(res,"remark").Reason == HiddenSensitive` 以钉住授权路径；但**未能**构造「纯授权失败」的触发器。⇒ **fixture 表达能力缺口**，未借修改共享 fixture（`artifactSnapshot`）来绕开（降风险）。
3. **`d.Field` 的受控对照靠新增 fixture 字段**：`perAuthzSnapshot` 原有字段无「可分组（enum/boolean）的敏感字段」，故新增 `state`/`secret_state`。该 fixture 唯一使用者是本批改写的测试，**未影响他处**；但确是一处 fixture 变更，登记备查。
4. **`actions.x6` 未执行**（见 §6）。
5. **`--level all` 与 `--level 1` 非同源**：本报告一律用 `--level all`。本机对照：`analytics.x6` `--level 1` = **92** vs `--level all` = **117**。⛔ 不可混用。
6. **未提交**：工作区 4 个改动文件保留，交 lead 代提（§7 禁止 `git add`/`git commit`）。

---

## 8. HEAD 短哈希

- 开工：`19f470c`
- 收工：`19f470c`（**未提交**；工作区含上述 4 文件改动）
