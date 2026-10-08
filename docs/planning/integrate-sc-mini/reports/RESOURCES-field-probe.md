# RESOURCES-field-probe — `conformance/level-2/lifecycle` 的`resources` 顶层键根因判定

> **性质**：只读调研。不修改任何仓库文件（除本报告）。
> **日期**：2026-10-04
> **调研对象**：`PROC-004: field resources not found in type bir.Document`
> （`internal/bir/schema_consistency_test.go:90`，子用例 `TestPositiveSamplesValidate/lifecycle`）

---

## 1. 结论

### 判定：**A —— 样例写错了**。不是 Kernel 缺口。

且比team-lead 假设的更严重：**它不是「一个键名写错」，而是整个文件来自一套与本仓库不相容的
方言**。仅把 `resources:` 改成 `entities:` **不足以转绿**（已实测，见§5实验 1）。

### 决定性证据（四条独立成立）

| # | 证据 | 结论 |
|---|---|---|
| **1** | `git log -p --all -- internal/bir/` 中字符串 `Resources` 出现 **0 次**；`bir.Document` 自首个提交 `328aae6`(2026-07-14, MVP) 起结构恒为 `{Version, App, Entities []Entity}`，字段名恒为 `entities`，**从未存在过 `Resources`** | 不是「改名后的遗留写法」，Kernel 从未承诺过这个字段 |
| **2** | 全仓 38 个 `business.ir.yaml`，**37 个用 `entities:`，仅此1 个用 `resources:`**（`find … -exec grep -l` 实测，双工具复验） | 孤例，绝非既有约定 |
| **3** | `grep -rin resources spec/` → **0 命中**。`spec/02-kernel.md:26-32` 的 normative ABNF 明确：`BusinessIRDocument ::= { version, app, entities: Entity+, ... }`；`schemas/business.ir.schema.yaml:13-14` 为 `additionalProperties: false` + `required: [version, app, entities]` | **spec 与 schema 均无 `resources`**，B 不成立 |
| **4** | `resources` 在本仓库的真实语义是**Backend IR（Target IR）的键**，与 `schema.tables` / `endpoints` 并列（`schemas/backend.ir.schema.yaml:4,52`；`docs/mvp/ir-mvp.md:90`） | 该样例把**下游 Target IR 的结构**误写进了上游 Business IR |

**证据 4 是根因的来源解释**：`resources[]` 的元素含`table` / `fields[].column` / `computed` /
`expression` / `php` 等**物理表名列名**——这是 Lower 之后的产物形态。作者（或生成该fixture 的
上游工具）把 Backend IR 的 `resources` 顶层键与 BIR 的 `entities` 顶层键搞混了。

**旁证**：RFC-0016（Endpoint identity key，`resource` → `(resource, path)`）中的 `resource` 是
**Endpoint 的单个标量字段**（= 宿主 Entity 名），与本文的顶层 `resources:` 集合无关。
不要被这个词面相似误导。

**因此 S0 §8.4 第4 条的怀疑可以关闭**：这不是「5 处失败里唯一可能真bug」。
**5 处失败全部是样例/测试侧问题，Kernel 无缺失字段。** S2a §214 的措辞
（「属 BIR v0.3 schema 与样例不一致」）方向正确但归因不准——不是 v0.3 schema 的问题，
而是该样例根本不是 BIR。

---

## 2. 顶层键全量统计

命令（实测）：

```bash
find . -name business.ir.yaml -not -path "./.git/*" | wc -l# 38
find . -name business.ir.yaml -not -path "./.git/*" -exec grep -l "^resources:" {} \;
#   → ./conformance/level-2/lifecycle/business.ir.yaml      （唯一命中）
find . -name business.ir.yaml -not -path "./.git/*" -exec grep -l "^entities:" {} \; | wc -l
#   → 37
```

用 Grep 工具 `^[a-zA-Z_]+:` 独立复验，结论一致（37/1）。**两手段互证。**

| 顶层键 | 文件数 | 备注 |
|---|---|---|
| `entities:` | **37** | 唯一合法写法（spec + schema + Go 三方一致） |
| `resources:` | **1** | 仅 `conformance/level-2/lifecycle/business.ir.yaml:3` |
| `unknown_root:` | 1 | `level-1/negative/unknown-field`——**故意**的负例，不是遗留写法 |

### 全部 38 个样例的顶层键（按目录）

| 样例 | version | 顶层键 |
|---|---|---|
| conformance/level-1/quote-to-cash | 0.1 | entities |
| conformance/level-1/warnings/duplicate-hint | 0.1 | entities |
| conformance/level-1/warnings/unknown-hint | 0.1 | entities |
| conformance/level-1/negative/duplicate-edges | 0.1 | entities |
| conformance/level-1/negative/duplicate-entity | 0.1 | entities |
| conformance/level-1/negative/duplicate-members | 0.1 | entities |
| conformance/level-1/negative/duplicate-pattern | 0.1 | entities |
| conformance/level-1/negative/invalid-enum-values | 0.1 | entities |
| conformance/level-1/negative/invalid-field-parameters | 0.1 | entities |
| conformance/level-1/negative/invalid-kernel | 9.9 | entities |
| conformance/level-1/negative/missing-required | 0.1 | entities: [] |
| conformance/level-1/negative/missing-target | 0.1 | entities |
| conformance/level-1/negative/unknown-field | 0.1 | **unknown_root** + entities |
| conformance/level-1/negative/unpaired-collection | 0.1 | entities |
| conformance/level-1/negative/unpaired-reference | 0.1 | entities |
| conformance/level-1/negative/unsupported-field-type | 0.1 | entities |
| conformance/level-1/negative/unsupported-relation | 0.1 | entities |
| conformance/level-2/crud-search | 0.2 | entities |
| conformance/level-2/procurement | 0.3 | entities |
| conformance/level-2/quote-to-cash | 0.2 | entities |
| conformance/level-2/extensions… presentation.x6 | 0.2 | entities |
| conformance/level-2/negative/computed-editable | 0.2 | entities |
| conformance/level-2/negative/duplicate-transition | 0.2 | entities |
| conformance/level-2/negative/expression-wrong-type | 0.2 | entities |
| conformance/level-2/negative/invalid-expression | 0.2 | entities |
| conformance/level-2/negative/invalid-lifecycle | 0.2 | entities |
| conformance/level-2/negative/permission-deny | 0.2 | entities |
| conformance/level-2/negative/procurement-version-mismatch | 0.2 | entities |
| conformance/level-2/negative/unknown-rbac-action | 0.2 | entities |
| conformance/level-2/negative/unprojectable-expression | 0.2 | entities |
| conformance/level-2/negative/version-mismatch | 0.1 | entities |
| conformance/level-2/negative/version-mismatch (dup path) | — | entities |
| conformance/level-3/quote-to-cash | — | entities |
| **conformance/level-2/lifecycle** | **^0.2.0-skeleton** | **resources** ← 孤例 |
| examples/crm | 0.1 | entities |
| examples/led-erp | 0.2 | entities |
| examples/led-erp-full | 0.2 | entities |
| examples/lookup-demo | 0.2 | entities |
| examples/procurement | 0.3 | entities |
| examples/quote-to-cash | 0.2 | entities |

> 版本值同样离群：唯一用 `^0.2.0-skeleton`（caret range）的样例。合法值是
> `0.1 | 0.2 | 0.3`（`schemas/business.ir.schema.yaml:18`）。这与 `resources` 一起
> 印证「外来fixture」判断。

---

## 3. `load.go` 拒绝未知字段的实际代码与逻辑

`internal/bir/load.go:63-76`：

```go
func ParseWithDiagnostics(data []byte) (*Document, []diagnostic.Diagnostic, error) {
	var doc Document
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)                      // ← load.go:66
	if err := decoder.Decode(&doc); err != nil {
		diagnostics := []diagnostic.Diagnostic{{
			Code:     "PROC-004",
			Severity: diagnostic.SeverityError,
			Message:  "invalid Business IR serialization: " + err.Error(),
			Location: "$",
			Source:   trace.DocumentElement("business.ir.yaml"),
		}}
		return nil, diagnostics, &diagnostic.Error{Diagnostics: diagnostics}
	}
	// …随后拒绝多文档 YAML（load.go:77-90）
	diagnostics := ValidateDiagnostics(&doc)       // ← load.go:92，语义校验
	…
}
```

### 严格程度：**无条件、全局、递归地拒绝未知字段**

- `KnownFields(true)` 是 `yaml.v3` 的**全局严格模式**，作用于解码过程中的**每一层**
  结构体，不区分根节点还是嵌套层。
- 无任何 context/白名单豁免——没有「某些上下文允许未知字段」的分支。
- 因此报错信息携带**全部**违规项，一次列出（实测见 §5实验 3/4）。
- 额外严格：拒绝多文档 YAML（`load.go:77-90`）。

**这正是「严格设计」的正确行为**：`schema_consistency_test.go` 的意图是让每个checked-in
正样例都必须通过运行时校验器，防止样例腐化。`load.go` 履行了这个契约。
**问题在样例，不在校验器。**

### 两层校验的分工（关键）

| 层 | 位置 | 查什么 | 违规诊断码 |
|---|---|---|---|
| 反序列化 | `load.go:66`（`KnownFields`） | **键名**是否存在（含嵌套任意层） | `PROC-004` |
| 语义 | `load.go:92` → `validate.go` | 键名**值**是否合法（枚举白名单、正则、唯一性、引用完整性） | `KERN-xxx` / `PAT-xxx` |

实测区分（§5实验 5）：`type: currency` 不是键名违规，`KnownFields` 放行，
由语义层拦下→ `KERN-009 unsupported field type "currency"`。

---

## 4. git 考古

```bash
git log --follow --format='%h|%ad|%an|%s' --date=short \
  -- conformance/level-2/lifecycle/business.ir.yaml
# 6fccaa7|2026-09-11|Alan|example
```

**单次提交，从未修改。** 无body（commit message 仅一个词`example`）。

该提交是一次**巨型 dump**（`git show --stat 6fccaa7` 含数百文件：Laravel controllers、
models、migrations、baselines……），典型的「把手上的一批产物一次性倒进仓库」。
`business.ir.yaml` 是其中 2 个之一。

同期同地加入：`conformance/level-2/lifecycle/manifest.yaml`、
`conformance/level-2/lifecycle/acceptance/TestLifecycle.php`。

### 关键交叉验证

```bash
git log -p --all -- internal/bir/types.go | grep -n "Resources"   # → 0 命中
git log -p --all -- internal/bir/         | grep -c "Resources"   # → 0
git show 328aae6:internal/bir/types.go | head -6
#   type Document struct {
#       Version  string   `yaml:"version"`
#       App      App      `yaml:"app"`
#       Entities []Entity `yaml:"entities"`
#   }
```

**`bir.Document` 在整个git 历史（所有分支、所有提交）中从未有过 `Resources` 字段。**

而该 yaml 加入仓库的时间（2026-09-11）**晚于** `bir.Document` 的首次存在（2026-07-14）。
→作者写下 `resources:` 时，`bir.Document` 已经是现在这个样子了。
**不是「与结构变更同期、被落下的」，而是「从未对齐过」。**

### 补充考古：该fixture 未接入任何 runner

```bash
grep -rn "level-2/lifecycle" --include=*.go .   # → 0 命中
find conformance/level-2/lifecycle -type f
#   business.ir.yaml
#   acceptance/TestLifecycle.php
#   manifest.yaml                ← 无 expected/ 目录！
```

- `internal/conformance/runner.go` 的 `runLevel2()`（`runner.go:166-227`）只走
  `level-2/quote-to-cash`、`level-2/negative/*`、`level-2/crud-search`
  三个硬编码路径。**`level-2/lifecycle` 从未被 conformance runner 加载。**
- `manifest.yaml:24` 声明 `expected: expected/`，但该目录**不存在**。
  即便 runner 走到它也会立刻失败。
- 全仓Go 代码无任何位置引用 `level-2/lifecycle` 路径。

**结论**：这是一个**孤儿 fixture**——从未真正跑起来过，所以从未暴露。
`TestPositiveSamplesValidate`（用 `filepath.WalkDir` 全目录遍历，`schema_consistency_test.go:62-80`）
是唯一会发现它的检查，也因此把它暴露成了唯一的 `go test` 失败。

---

## 5. 试跑验证（全部在 `mktemp -d` 副本上，仓库零改动）

副本路径 `/tmp/scprobe.0y5B4r`（`rsync --exclude=.git` 全量拷贝，13M）。

### 实验 0 — 基线复现

`go test ./internal/bir/ -run TestPositiveSamplesValidate`：

```
--- FAIL: TestPositiveSamplesValidate/lifecycle
    schema_consistency_test.go:90: validation failed: PROC-004 at
    ../../conformance/level-2/lifecycle/business.ir.yaml: invalid Business IR
    serialization: yaml: unmarshal errors:
      line 3: field resources not found in type bir.Document
```

与 team-lead 提供的报错**逐字一致**，副本环境可信。

### 实验 1 — ⭐ 仅把 `resources:` 改成 `entities:`（关键否证实验）

```bash
python3 -c "…s.replace('\nresources:\n','\nentities:\n',1)…"
go test ./internal/bir/ -run TestPositiveSamplesValidate
```

结果：**仍然 FAIL**，且错误换了一层：

```
--- FAIL: TestPositiveSamplesValidate/lifecycle
      line 5: cannot unmarshal !!map into []bir.Entity
```

**这是本次调研最有价值的实测**：证明了「键名」只是**表层**症状。
`resources`/`entities` 下游是 **map**（`ProcurementOrder:` 作键），而 `bir.Document.Entities`
是 **`[]Entity` 切片**。spec `02-kernel.md:28` 的 `entities: Entity+` 也是列表。
**所以「改个键名」这条最省事的修法根本不成立**——它只是把失败推迟到下一层。

### 实验 2 — 完全重写为现代 BIR（可行性验证）

按 `conformance/level-2/procurement/input/business.ir.yaml` 的写法重写
（`app:`补全、entity 转列表、`behaviors` 转`patterns: - name: lifecycle / params`、
字段类型合法化、`version: "0.2"`）：

```
=== EXPERIMENT 2: full rewrite to modern BIR ===
ok  	github.com/Alan/SoftwareCompiler/internal/bir	1.057s
```

`go test ./...` **全绿**（逐一 `ok`，无 FAIL）：

```
ok  github.com/Alan/SoftwareCompiler/cmd/scc
ok  github.com/Alan/SoftwareCompiler/internal/bir        1.616s
ok  github.com/Alan/SoftwareCompiler/internal/buildinfo
ok  github.com/Alan/SoftwareCompiler/internal/compile
ok  github.com/Alan/SoftwareCompiler/internal/conformance 4.452s
ok  …（共 16 个包全 ok）
```

conformance：`/tmp/scc-probe-exp conformance` → 全部 43 项 `✓`，**exit 0**。

**→ 修法可行，且能同时让 `go test ./...` 达到 0 失败。**

### 实验 3 — 该样例的全量方言偏差清单

保留 `metadata:` / `behaviors:`，改成列表形状：

```
line 6:  field metadata not found in type bir.Entity
line 10: field behaviors not found in type bir.Entity
```

保留字段层偏差（`key` / `autoIncrement` / `length`）：

```
line 9:  field key not found in type bir.Field
line 10: field autoIncrement not found in type bir.Field
line 13: field length not found in type bir.Field
```

语义层（枚举值）：

```
KERN-009 at entities[0].fields[0].type: unsupported field type "currency"
```

### 偏差汇总（8 项独立偏离）

| # | 样例写法 | 合法写法 | 违规层 |
|---|---|---|---|
| 1 | `resources:` | `entities:` | 反序列化 |
| 2 | map（`ProcurementOrder:` 作键） | `[]Entity` 列表 | 反序列化（类型） |
| 3 | `metadata:` / `metadata.brief` | 无此字段（可改用 `label:`） | 反序列化 |
| 4 | `behaviors.lifecycle.{states,transitions}` | `patterns: [- name: lifecycle, params: {...}]` | 反序列化 |
| 5 | `key: true` / `autoIncrement: true` | 无（唯一性用 `unique:`，自增由 Lower 推导） | 反序列化 |
| 6 | `length: 128` | RFC-0015 的 `max:`（backend 列宽）/ 无 | 反序列化 |
| 7 | `type: bigInteger` / `type: currency` | 白名单 11 值（见下） | **语义** `KERN-009` |
| 8 | 无 `app:` 键 | `required: [version, app, entities]` | 语义 |
| — | `version: "^0.2.0-skeleton"` | `0.1 \| 0.2 \| 0.3` | 语义（caret range 非法） |

合法字段类型白名单（`internal/bir/validate.go:15-27`，11 值）：
`string, enum, reference, integer, boolean, principal, decimal, money, quantity, address`。
注意 `currency`→ 应为 `money`（+`currency: CNY`），`bigInteger` → **无对应**，应改`integer` 或 `decimal`。

### 额外发现：样例自身违反 L2-LIFE-001

`spec/level-2-profile.md:72-76` 要求 `(from, action)` MUST unique。
样例的 `reject` 从 `[submitted, under_review]` 两态出发 → `reject(submitted)` 与
`reject(under_review)` **重复**。合规写法必须拆成两条 transition（实验 2 已如此处理）。

另有 `total_amount` 语义为金额却无 `currency:` 参数——若用 `money` 会被RFC-0015 的
`required: [currency]` 约束拦下。

---

## 6.若为 B：`resources` 语义与阻塞面

**本节不适用**（结论为 A），但为完整性保留对B 的**排除论证**：

### 排除依据

1. **无 spec 支持**。`grep -rin resources spec/` = 0 命中。`02-kernel.md:26-32` 的
   normative ABNF 是闭集：`{version, app, entities: Entity+, ...}`。
   按 `spec/02-kernel.md:16` 的扩展准入（"任何新概念欲进入 Kernel，MUST 先通过 RFC 证明"），
   **没有 RFC、没有 spec 文本 ⇒ B 不成立**。
2. **无 RFC 支持**。RFC-0015（accepted，BIR 0.3 字段类型系统）**零次**提及 resource。
   该 RFC 只扩充 `Field` 的类型与参数（`currency`/`unit`/`scale`/`reveal_field`），
   **不触碰 Document 顶层**。
3. **`resources` 的既有语义与 BIR 无关**。它属于 **Backend IR**（Target IR），
   是 Lower 的**产物**而非**输入**。把产物结构放进输入元模型是范畴错误——
   编译器不能把下游派生结构反向声明为上游输入。

### 若硬要支持 B 会发生什么（反面推演，不建议）

`bir.Document` 加 `Resources []Resource` 将与三处直接冲突：

- `schemas/business.ir.schema.yaml:13` `additionalProperties: false` + `:14` required 列表
- `schemas/backend.ir.schema.yaml:52` 的 `resources` 是**另一个 IR 的另一个类型**
  （含 `table`/`column`/`php` 等物理名），同名会造成**跨 IR 语义混淆**
- Kernel 纯声明式封闭的定位（`02-kernel.md:14`）会被破坏

**阻塞面：零。** 该fixture 未接入 runner、无`expected/`、无Go 代码引用——
**没有任何功能依赖它**。它是死文件。

---

## 7. 修法建议与风险

### 明确建议：**重写样例，不要动Kernel**

分两个独立决策：

#### 决策 1（必须）：重写 `conformance/level-2/lifecycle/business.ir.yaml`

按 §5实验 2 的方式对齐现代 BIR。要点：

```yaml
version: "0.2"# 不是 "^0.2.0-skeleton"
app: { name: lifecycle, title: … }     # 必填
entities:                # 列表，不是 map
  - name: ProcurementOrder
    label: ProcurementOrder      # 必填
    fields:                    # 列表
      - { name: id, type: integer }
      - { name: title, type: string }
      - name: total_amount
        type: money
        currency: CNY          # money 必带 currency
      - name: status
        type: enum
        values: [draft, submitted, under_review, approved, ordered, received, rejected, cancelled]
    patterns:
      - name: lifecycle# lifecycle 是 pattern，不是 behaviors
        params:
          field: status
          states: [draft, submitted, under_review, approved, ordered, received, rejected, cancelled]
          initial: draft
          transitions:
            - { from: draft, to: submitted, action: submit }
            # … (from, action) 必须唯一 → reject 拆成两条
```

`bigInteger` 无合法对应，需人工决定落为 `integer` 还是 `decimal`。

#### 决策 2（强烈建议）：一并处理孤儿状态

`level-2/lifecycle` 目前是**从未运行的死fixture**（无 `expected/`、无 Go 引用）。
仅把 yaml 改绿会让 `go test` 通过，但**它依然测不到任何东西**——
`TestPositiveSamplesValidate` 只验「能加载且语义合法」，不验编译产物。

选项：

- **(a) 补齐为真用例**：生成 `expected/` golden + 在 `runner.go:runLevel2()` 注册
  `level2.lifecycle`。价值最高（补上 `COVERAGE.md:13` 的 `L2-LIFE-001` 缺口：
  "lifecycle goldens" 目前无golden）。
- **(b) 明确退役**：删除该目录 + 从测试遍历中排除，并在 COVERAGE 说明
  lifecycle 由 `level-2/negative/invalid-lifecycle`、
  `negative/duplicate-transition` + `examples/procurement` 覆盖。

**(a) 更值得做**——`COVERAGE.md:13` 声称 `L2-LIFE-001` 由 "lifecycle goldens" 覆盖，
但目前**没有任何 lifecycle golden**。这份fixture 若修好，正好填上这个洞。

#### 风险面

| 风险 | 评估 |
|---|---|
| 改样例会不会暴露新失败？ | **实测不会**（实验 2：`go test ./...` 全绿）。因为该fixture 不在任何 golden 比对路径上 |
| 会不会影响 conformance 43/43？ | **实测不会**（实验 2：43/43，exit 0）。runner 不加载此目录 |
| `bigInteger` 落哪个类型需要判断 | 低风险。仅影响这份非黄金样例 |
| 是否需要改 Kernel / schema / RFC | **不需要**。三条规范来源（spec ABNF / schema / Go 类型）已一致且无 `resources` |

### ⚠️ 对 S2a 清单的修正

S0 §8.4 第 4 条写「5 处失败里唯一一处**可能是真bug**」。**该判断现可否定**：

> **5 处失败全部是样例/测试期望侧问题，Kernel 无缺失字段。**
> 不存在「4 处测试期望过时 + 1 处代码缺失」的构成。修法全是数据/测试侧。

---

## 8. 执行自评

### 实测得出（可复现）

| 结论 | 手段 |
|---|---|
| `load.go` 用 `KnownFields(true)` 全局严格模式 | **Read** `internal/bir/load.go:63-76`（源码直读） |
| `bir.Document` 无 `Resources`，历史从未有 | **命令** `git log -p --all -- internal/bir/ \| grep -c Resources` → 0；`git show 328aae6:internal/bir/types.go`；**Read** `types.go:8-12` |
| 38 样例中 1 个用 `resources` | **命令** `find … -exec grep -l` + **Grep 工具** `^[a-zA-Z_]+:`，双手段互证 |
| spec 零命中 resources | **命令** `grep -rin resources spec/` → 0；**Read** `spec/02-kernel.md:26-32` |
| `resources` 属Backend IR | **Grep** `schemas/` 命中 `backend.ir.schema.yaml:4,52`；**Read** 该文件 1-80；**Read** `docs/mvp/ir-mvp.md:90` |
| RFC-0015 零命中 resource | **命令** `grep -in resource docs/rfcs/RFC-0015-*.md` → 0 |
| 单次提交 6fccaa7，从未修改 | **命令** `git log --follow` |
| fixture 未接入 runner | **命令** `grep -rn "level-2/lifecycle" --include=*.go .` → 0；**Read** `runner.go:166-227`；`find` 无 `expected/` |
| 仅改键名不转绿 | **实验 1 实测** → `cannot unmarshal !!map into []bir.Entity` |
| 完全重写可全绿 | **实验 2 实测** → `go test ./...` 16 包全 ok；conformance 43/43 exit 0 |
| 8 项方言偏差清单 | **实验 3/4/5 实测**，逐项触发对应诊断码 |
| 基线报错逐字一致 | **实验 0 实测** |

### 推断（非直接实测）

- 「作者把 Backend IR 的 `resources` 误当作 BIR 顶层键」——基于 `resources` 元素含
  `table`/`column`/`php` 等物理名 + 在 docs 中只以 Backend IR 语境出现。**推断，非实证**。
  commit message仅一个词 `example`，无直接证据。
- 「`level-2/lifecycle` 从生成起就从未成功运行过」——由「无 `expected/` + 无 Go 引用 +
  单一未修改提交」推断。
- 「优先选 (a) 补齐而非 (b) 退役」——**价值判断**，非实测。

### 未验证 / 超出范围

- `acceptance/TestLifecycle.php` 的内容与其是否可运行（未读）。
- 重写后 `scc compile` 该样例能否跑通完整 chain（实验 2 只验到`LoadFromDirWithDiagnostics`
  这一层，即测试所及范围；**未验** Lower/Render）。
- `bigInteger` 的「正确」归属类型——需产品/作者判断。

### 遇到的问题

-一次 `cp -R` 副本因工具链 broker 超时失败 → 改用 `rsync`成功（不影响结论）。
- `sed -i ''` 在 BSD/macOS 上因heredoc 混用报 `No such file or directory` → 改用
  `python3` 做替换。**未影响结论**。

### 硬闸门（结束确认，仓库未被破坏）

在**未改动的原仓库** `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` 实测：

```
$ git status --short
 M AGENTS.md
 M docs/patterns/i18n.md
 M docs/rfcs/RFC-0007-i18n-localization.md
?? AGENTS-01.md
?? docs/planning/integrate-sc-mini/reports/S3-0-search-crud-merge-analysis.md
```

**上述 `M`/`??` 均为本调研开始前既存**（与本任务无关的其他工作产物）。
本次调研**新增的唯一文件是本报告**。

```
$ /tmp/scc-probe conformance ; echo EXIT=$?
EXIT=0# 43/43 全✓
$ go test ./...
FAIL	github.com/Alan/SoftwareCompiler/internal/bir
    --- FAIL: TestPositiveSamplesValidate/lifecycle
        PROC-004 … field resources not found in type bir.Document
    （其余 16 包全 ok —— 恰好 1 处失败，与基线一致）
```

✅ 全部实验均在 `/tmp/scprobe.0y5B4r` 副本上进行，原仓库文件零改动。