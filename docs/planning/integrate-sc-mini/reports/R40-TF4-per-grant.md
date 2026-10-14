# R40 · T-F4 —— `per` 副字段的授权检查与 grant 登记

**任务**：`T-F4`（team `_auto_249d72b5`）· **状态**：完成（`per` 缺口已闭合 + E1/E2/E3 三组可证伪实验 + 两次数值验收）
**仓库（可写）**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（分支 `integrate/sc-mini`）
**实测 HEAD**：`2ce90e5130499d45e3bacad104d6f75835369f8a`（任务书写的 `625f088` 之上多一个 docs 提交 `2ce90e5`；本报告全部数值测于此 HEAD）
**只读参照**：`/Users/edo/Projects/sc-mini`（未改动）

---

## 0. 结论摘要

`T-F2` 打开 `per` lowering 后暴露的缺口已处置：`per` 字段**此前被读取**（进 `GROUP BY`）却**绕过授权检查**、且**不进** grant list。本轮：

1. 在 `compileQuery` 的量测分支补上 `per` 的 `rejectField` 授权检查（照 `m.Field` 范式）；
2. 在 `grantsFor` 的 `consumed` 集合补上 `m.Per`；
3. 用**三个单测**构造可证伪判据（E1/E2/E3），并在 `analytics.ir.json` 上做了端到端取证。

**未破坏任何既有行为**：`go test ./...` = ok 20 / FAIL 0；六扩展数值与改前**逐个不变**（`analytics.x6` 仍 **115**，`per_avg_amount` 的 `per: customer` 属有权字段，不受影响）。改动面 = **2 个文件、+158 行、0 删除**，**无 golden 变动**。

---

## 1. 第一步取证：谁读 `QueryIR.Fields`？（作答）

**答案：没有任何 golden 读它；唯一的「生产消费点」是把它序列化进 `analytics.ir.json` 的 writer，另有一个单测读它做审计断言。**

| # | 消费点 `文件:行号` | 性质 | 进了哪个 artifact | 是否有 golden |
|---|---|---|---|---|
| 1 | `cmd/scc/analytics.go:164-173` | **生产 writer**：`json.MarshalIndent(result.IR, ...)` 写 `analytics.ir.json`。它**整体**序列化 `IR`（含 `QueryIR.Fields`），**不分支**读其中单个值 | `analytics.ir.json` | ❌ **无 golden** |
| 2 | `internal/analytics/compile_test.go:152`（`TestGrantListRecordsTheAuthorizationBasis`） | **单测**：`for _, g := range res.IR.Queries[0].Fields` 断言 grant list 的 `Field`/`Basis` | 无（内存 IR） | — |
| 3 | `cmd/scc/analytics.go:151` | 仅打印一句话 `authorized fields per query are carried in the IR`，**不读值** | — | — |

**关键否证（golden 落点排查）**：

- `internal/conformance/analytics_artifacts.go:103-123` 是 `analytics.x6` 的 artifact 比对器；它构造的 `produced` map **只有** `sql/**`、`analytics.json`（`:107-111`）、`catalog.json`（`:119-123`）。**不含 `analytics.ir.json`**。
- `ls conformance/extensions/analytics.x6/expected/` = **仅** `analytics.json`、`catalog.json`、`sql/`（无 `analytics.ir.json`）。
- 全仓 `grep -rl 'analytics.ir'` 命中仅 `cmd/scc/*.go` 与 `docs/**`（无 test / 无 golden 比对）。
- `catalog.json` 的字段表**不**来自 `QueryIR.Fields`：`internal/analytics/catalog.go:160-201` 的 `BuildCatalog` 直接读 `snap`（`FieldVisibilityOf`），与 `QueryIR.Fields` 是两条独立路径。

**结论对 E3 的影响**：`QueryIR.Fields` **无 golden** ⇒ 不能用「改 golden」做判别力实验。按任务书 §4-E3 的「另一种可证伪判据」要求，采用 **① 单测断言 `QueryIR.Fields`** + **② `analytics.ir.json` 端到端 diff** 双重判据（见 §3-E3）。两判据都实测能变红。

---

## 2. 改动面

```
$ git diff --numstat
19	0	internal/analytics/compile.go
139	0	internal/analytics/compile_test.go
```

- `internal/analytics/compile.go`：**+19 / -0**
  - `compileQuery` 量测分支新增 `per` 授权检查（`compile.go:346-357`），照 `:341-345` 的 `m.Field` `rejectField` 范式；
  - `grantsFor` 的 `consumed` 新增 `m.Per`（`compile.go:656-662`）。
- `internal/analytics/compile_test.go`：**+139 / -0**（新增 3 个测试 + 1 个 fixture helper `perAuthzSnapshot`）：

| 测试 | 作用 |
|---|---|
| `TestPerOnForbiddenReferenceIsRefused` | **E1**：`per` 指向 sensitive reference ⇒ 必须被拒 |
| `TestPerOnAllowedReferenceKeepsCompiling` | fail-closed 反证：`per` 指向有权 reference ⇒ 仍须编译通过 |
| `TestGrantListRecordsThePerField` | **E3 判据①**：`per` 字段必须出现在 `IR.Queries[].Fields` |

**⛔ 未触碰**：`internal/analytics/sqlgen.go`（lowering）、任何既有断言/判定逻辑、任何 golden（`git status` 仅这两个 `.go` 文件被改）。二进制独立于 `/tmp/scc-tf4/scc`。

### 2.1 改动 diff（`internal/analytics/compile.go`）

```go
// compile.go:346-357  —— 授权检查（新增）
+		// `per` is a field this measure READS — it is the inner GROUP BY key of
+		// a per-reference average (PerColumn) — so it goes through the same
+		// authorization question as the aggregated field beside it. Validate
+		// has already proved Per names a declared reference field on this very
+		// entity (validateMeasurePer), so ent.Field(m.Per) exists and the
+		// rejection here can only come from the visibility rules, never from a
+		// resolution failure.
+		if m.Per != "" && !isAllowed(allowed, m.Per) {
+			rejections = append(rejections, rejectField(snap, ent.Name, m.Per, subject,
+				fmt.Sprintf("measure %s averages per %s.%s", m.Name, ent.Name, m.Per)))
+			continue
+		}
```

```go
// compile.go:656-662  —— grant 登记（新增）
+		// `per` is read (an inner GROUP BY key), so it is a consumed field and
+		// belongs on the grant list beside the measure's own field — otherwise
+		// a field the query actually reads would be missing from the auditable
+		// "authorization was applied" record.
+		if m.Per != "" {
+			consumed[m.Per] = true
+		}
```

**`ent.Field(m.Per)` 的存在性前提**（无需在此重复解析）：`internal/analytics/validate.go:471-493` 的 `validateMeasurePer` 已保证 `Per` 是本实体已声明、且类型为 `reference` 的字段；故 `rejectField(snap, ent.Name, m.Per, ...)` 的拒绝**只可能**来自 visibility 规则（sensitive / write_only / readable_by），不可能来自解析失败。

---

## 3. E1 / E2 / E3 —— 三组可证伪实验（逐字命令与输出）

> 全部在 HEAD `2ce90e5`、`internal/analytics/` 包内、`-count=1`。

### E1 —— `per` 指向越权 reference ⇒ 编译必须被拒绝（**绿**）

语料通道（`analytics.x6/input`）**不足以**构造「越权 reference」：`per_avg_amount` 的 `per: customer` 是无权限制字段；而唯一的 reference 是 `Visit.customer`（unrestricted）。故按任务书 §4-E1 允许的途径，用**单测**构造：`perAuthzSnapshot` 声明 `Visit.secret_owner`（`type: reference`、`sensitive: true`）——`sensitive` 是类型级事实，任何角色都读不到。

命令：

```
go test -count=1 -v -run 'TestPerOnForbiddenReferenceIsRefused|TestPerOnAllowedReferenceKeepsCompiling|TestGrantListRecordsThePerField' ./internal/analytics/
```

输出：

```
=== RUN   TestPerOnForbiddenReferenceIsRefused
--- PASS: TestPerOnForbiddenReferenceIsRefused (0.00s)
=== RUN   TestPerOnAllowedReferenceKeepsCompiling
--- PASS: TestPerOnAllowedReferenceKeepsCompiling (0.00s)
=== RUN   TestGrantListRecordsThePerField
--- PASS: TestGrantListRecordsThePerField (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.456s
```

E1 的**判别力前提**已验证：`validateMeasurePer` 只查「已声明 + 是 reference」，**不查 visibility** ⇒ 若无新守卫生效，该 spec 会**编译成功**（下方 E2 实测 `rejected=[]`），故 E1 变红**只**能由新守卫引起。

### E2 —— 判别力证明：删掉/短路新增守卫 ⇒ E1 必须变红（**红 → 复原 → 绿**）

把新守卫短路为恒不成立（临时改动，实验后还原）：

```go
-		if m.Per != "" && !isAllowed(allowed, m.Per) {
+		if false && m.Per != "" && !isAllowed(allowed, m.Per) { // E2 TEMP
```

命令与输出：

```
$ go test -count=1 -run 'TestPerOnForbiddenReferenceIsRefused' ./internal/analytics/
--- FAIL: TestPerOnForbiddenReferenceIsRefused (0.00s)
    compile_test.go:332: subject "finance": per field Visit.secret_owner must be refused; rejected=[]
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.443s
FAIL
```

还原后：

```
$ shasum -a 256 internal/analytics/compile.go
00e76236b1896a26d6160da4616e7e36d3461d81d753509b2e5231aa58247b70  internal/analytics/compile.go
$ go test -count=1 -run 'TestPerOnForbiddenReferenceIsRefused' ./internal/analytics/
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	0.232s
```

✅ 变红成立；还原后 `sha256 = 00e76236…7b70` 与改动后一致、复跑复绿。

### E3 —— grant 登记的判别力（无 golden ⇒ 替代判据）

如 §1 所述，`QueryIR.Fields` **无 golden**，故采用双重可证伪判据：

**判据①（单测，永久留仓）**：`TestGrantListRecordsThePerField` 断言 `per` 字段出现在 `res.IR.Queries[0].Fields`。
**判据②（端到端，artifact）**：`analytics.ir.json` 中 `per_avg_amount` 的 `fields` 是否含 `customer`。

**判据①的判别力实验**：把 `m.Per` 从 `consumed` 移除（临时短路）：

```go
-		if m.Per != "" {
+		if false && m.Per != "" { // E3 TEMP
			consumed[m.Per] = true
```

```
$ go test -count=1 -run 'TestGrantListRecordsThePerField' ./internal/analytics/
--- FAIL: TestGrantListRecordsThePerField (0.00s)
    compile_test.go:393: the per field must appear in the grant list; got [{Field:amount Basis:role:finance}]
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.471s
```

⇒ 移除登记后 grant list 只剩 `amount`（`customer` 消失）⇒ 断言变红。还原后 `sha256` 复原为 `00e76236…7b70`，复跑复绿。

**判据②的判别力实验（端到端，artifact 级）**：用**改前二进制**（`/tmp/scc-tf4/scc-actions-pre`）与**改后二进制**（`/tmp/scc-tf4/scc`）各跑一次，diff `analytics.ir.json`：

```
$ /tmp/scc-tf4/scc-actions-pre analytics conformance/extensions/analytics.x6/input -o /tmp/scc-tf4/ir-pre  --backend laravel    # 改前
$ /tmp/scc-tf4/scc           analytics conformance/extensions/analytics.x6/input -o /tmp/scc-tf4/ir-out  --backend laravel    # 改后

# per_avg_amount 的 grant list（改前 → 改后）：
< [{"field": "visited_on", "basis": "unrestricted"}, {"field": "amount", "basis": "unrestricted"}]
> [{"field": "customer",   "basis": "unrestricted"}, {"field": "visited_on", "basis": "unrestricted"}, {"field": "amount", "basis": "unrestricted"}]

# 整个 analytics.ir.json 的 diff（改前 vs 改后）：
$ diff /tmp/scc-tf4/ir-pre/analytics.ir.json /tmp/scc-tf4/ir-out/analytics.ir.json
307a308,311
>         {
>           "field": "customer",
>           "basis": "unrestricted"
>         },
```

⇒ 登记在 artifact 层**确实生效**：`customer`（`per` 字段）从缺失变为存在；且**全文件唯一 diff 就是这一处**——其余每个 query 的 IR 逐字节未变（无副作用）。

---

## 4. 常态验收（改前 → 改后，逐字命令）

**口径**：测于 HEAD `2ce90e5`；`go test` = 单跑全量 `go test -count=1 ./...`；conformance = 单跑，带 `--level all`；二进制 `/tmp/scc-tf4/scc`（`SCC_CACHE=/tmp/scc-tf4`，独立目录）。

| 项 | 命令 | 改前 | 改后 |
|---|---|---|---|
| `go test ./...` | `go test -count=1 ./...` | **ok 20 / FAIL 0** | **ok 20 / FAIL 0** |
| 裸跑 conformance | `scc conformance --level all` | **50** | **50** |
| `analytics.x6` | `scc conformance --level all --extension analytics.x6` | **115** | **115** |
| `presentation.x6` | 同上 `--extension presentation.x6` | **77** | **77** |
| `wire.x6` | 同上 `--extension wire.x6` | **51** | **51** |
| `reporting.x6` | 同上 `--extension reporting.x6` | **79** | **79** |
| `service.x6` | 同上 `--extension service.x6` | **67** | **67** |
| `actions.x6`（⚠️ **后台通道**） | 见下 | **83 / 3 / 13** | **83 / 3 / 13** |

- `analytics.x6` **逐字未变 = 115**：`per_avg_amount` 的 `per` 字段是 `customer`（`Visit.customer`，unrestricted）⇒ 属有权字段，新守卫不命中；`analytics.x6` 的 artifact 比对器也不读 `analytics.ir.json`（§1）⇒ 数值不变，符合任务书预期。
- **`actions.x6` 走后台通道**（前台 137 是不可比口径）：命令 `scc conformance --level all --extension actions.x6`，输出重定向至 `/tmp/scc-regress-actions-{pre,post}.log`：
  - 改前：`T0 compiler: 83 passed, 0 skipped` / `T1 target static: 3 passed` / `T2 behavior: 13 passed` / `EXIT=0`
  - 改后：同 **83 / 3 / 13** / `EXIT=0`

---

## 5. `duration`（T-F3）同一族落点清单

`duration` 声明形态（只读参照 `sc-mini/examples/agent-analytics/analysis.yaml:174-186`）：

```yaml
measures:
  - name: avg_decision_days
    agg: avg
    duration:
      from:
        entity: Visit            # from.entity
        correlate: customer      # from.correlate
        date_field: visited_on   # from.date_field
        pick: min
      to_field: closed_on        # m.Duration.ToField
```

`from.entity` 仅命名实体（用于选定 allowed 集合的来源实体），**不是字段** ⇒ 无 `rejectField`、无 grant 行；其余三个字段的**授权检查落点**与 **grant 登记落点**如下（行号均为本次改动后的 HEAD `2ce90e5`）：

| 字段 | 读在哪个实体 | 授权检查落点（`rejectField`，照 `compile.go:353-357` 的 `per` 范式） | grant 登记落点（`consumed`，照 `compile.go:660-662` 的 `per` 范式） |
|---|---|---|---|
| `m.Duration.ToField` | 查询实体 `ent`（`q.Entity`） | **`internal/analytics/compile.go:337-375`**（量测分支；与 `m.Field` `:341-345`、`m.Per` `:353-357` 同一条 lane） | **`internal/analytics/compile.go:651-667`**（`grantsFor` 的 measures 循环） |
| `from.correlate` | **两侧**：查询实体 `ent` 与 `from.entity` 的对应实体（sc-mini `validateCorrelatePair` 证明两侧同指向一个 target） | 查询实体侧照 **`compile.go:512`**（`ref, ok := ent.Field(r.Correlate)`）同一个主机解析；`from.entity` 侧的字段须对**该实体**的 allowed 集合检查（`snap.QueryableFields(fromEntity, subject)`，与 `compile.go:376` 的 `hostAllowed` 同法） | **`grantsFor` 尚无 `q.Requires`/duration 循环** ⇒ 需**新增**一个循环（就落在 `grantsFor` 内、`compile.go:668` 的 dimensions 循环之前或之后），逐条登记 `from.correlate` / `from.date_field` |
| `from.date_field` | `from.entity` 的实体（`fromEnt`） | 照 **`compile.go:504`**（`reqEnt, ok := snap.Entity(r.Entity)`，解析宿主实体）+ **`compile.go:536`**（`dateFieldKind(reqEnt, ...)`）的「按宿主实体解析」范式；`rejectField` 的 allowed 集合须取**宿主实体**（镜像 `dimensionHost` 在 `compile.go:386-396` 的 host-correct 做法），不可用查询实体的 allowed | 同上一行的**新增 `q.Requires`/duration 循环** |
| `from.entity` | —（实体名，非字段） | 照 **`compile.go:504`** 解析；仅用于选定上表各字段的 allowed 集合来源实体，本身无字段级授权 | 无 grant 行 |

> ⚠️ **同族既有缺口登记（⛔ 本轮不改，供 T-F3/后续）**：现 `grantsFor` **完全没有** `q.Requires` 的登记；`compileRequire`（`compile.go:503-557`）对 `r.Correlate`（`:512`）与 `r.DateField`（`:528`）**也没有** `rejectField` 授权检查。即 `requires` 的 correlate/date_field 与 `duration` 的 from 侧属**同一族**：`duration` 会一次性消费 4 个字段，会把该族的缺口放大四倍。T-F3 落地时须按上表在同一轮回补齐授权检查 + 登记。

---

## 6. 未完成 / 不确定项（如实登记）

1. **`QueryIR.Fields` 无 golden**——这是本项目既有事实，**非本轮引入**。故 E3 的判别力用「单测 + `analytics.ir.json` 端到端 diff」替代 golden；两者均实测可红（§3-E3）。若后续为 `analytics.ir.json` 建立 golden（`analytics_artifacts.go` 扩一条 `produced["analytics.ir.json"]`），则 E3 可直接升级为 golden 判据。
2. **`requires` / `duration` 同族缺口**：`grantsFor` 未登记 `q.Requires`，`compileRequire` 未对 `r.Correlate`/`r.DateField` 做 `rejectField`。本轮**按任务书 §5 只登记不改**（§5 已给落点）。
3. **`q.DateField` 只登记、未授权检查**（`compile.go:681-683` 加入 `consumed`，但 `compileQuery` 无对应 `rejectField`）：一个既有的、同族的**只登记不检查**缺口，同样**未在本轮改动**（超出 `per` 范围；改动会扩大面并可能扰动 conformance）。此处显式登记，避免被误认为已闭合。
4. E1 因语料通道不足以构造「越权 reference」而用**单测**构造（任务书 §4-E1 明许），并已在 §3-E1 论证其判别力（无守卫时 `rejected=[]`、编译成功）。
5. 本报告全部数值的 `analytics.x6 = 115` 与六扩展数值均实测于 HEAD `2ce90e5`；`go test` 为**单跑全量**口径。
