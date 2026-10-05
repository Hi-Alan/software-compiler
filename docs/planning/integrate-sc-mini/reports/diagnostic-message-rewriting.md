# 诊断文案改写：消除库原文与本机路径泄漏

任务：改写两处已实测确认的诊断文案泄漏，让三条 conformance 负例的
`message`（与 `location`）可被钉住。

结论先行：三处泄漏全部消除，三条负例已钉，**已实测** conformance 50/50、
`go test ./...` 0 失败、`go vet ./internal/...` 无输出。**新文案不含任何动态
内容**（无行号、无路径、无库内部标识符），故未触发停止条件。

---

## 1. 两处泄漏的新文案全文

### 1.1 `internal/bir/load.go` —— PROC-004（YAML 解码失败）

**旧**（透传 `err.Error()`）：

```
invalid Business IR serialization: yaml: unmarshal errors:
  line 5: field unknown_root not found in type bir.Document
```

**新**：按解码失败的实际形态分派，全部实测（yaml.v3 v0.30.0）：

| 输入形态 | 新文案 |
|---|---|
| 顶层未知字段 | `unknown field "unknown_root"` |
| 嵌套未知字段 | `unknown field "bogus"` |
| 多个未知字段 | `unknown fields "foo", "bar"` |
| 重复键 | `duplicate key "version"` |
| 值类型不符 | `value does not match the expected structure (line 5)` |
| YAML 语法错误 | `business.ir.yaml is not valid YAML: found character that cannot start any token (line 3)` |
| 多文档 | `business.ir.yaml must contain exactly one YAML document` |
| 空文档 | `business.ir.yaml could not be read` |

`unknown_field` 负例实测输出：

```
error PROC-004 at $: unknown field "unknown_root"
```

### 1.2 `internal/expression/expression.go` —— cel-go 编译失败

**旧**（整段透传 `issues.Err().Error()`）：

```
EXPR-TYPE-001: ERROR: <input>:1:5: found no matching overload for '_>_' applied to '(int, string)'
 | qty > "0"
 | ....^
```

**新**：

| cel-go 原文形态 | 新文案 |
|---|---|
| `found no matching overload for '_>_' applied to '(int, string)'` | `expression has no valid operation for operand types (int, string)` |
| `undeclared reference to 'missing' (in container '')` | `expression references undeclared name "missing"` |
| `expected type 'bool' but found 'int'` | `expression expected type "bool" but found "int"` |
| `type 'string' does not support field selection` | `expression cannot select a field of a "string" value` |
| `Syntax error: mismatched input '<EOF>' expecting {...}` | `expression is not valid syntax` |
| 任何未识别形态 | `expression could not be type-checked` |

两条负例实测输出：

```
error EXPR-TYPE-001 at entities[0].constraints[0].expression: EXPR-TYPE-001: expression has no valid operation for operand types (int, string)
error EXPR-REF-001 at entities[0].constraints[0].expression: EXPR-REF-001: expression references undeclared name "missing"
```

**未改动**：`internal/expression/expression.go:75-80` 编译器自拼的结果类型散文
（`expression result is bool, want int`）。派单明确要求只改 cel-go 透传那条
路径，已由 `TestCheckResultTypeMismatchIsUnchanged` 钉住不变。

---

## 2. 改写理由：哪些信息保留、哪些改写

### 判断依据

「不泄漏」与「不丢失定位能力」的对立，取决于**某种信息对用户是否真的可操作**。
逐类判断如下（全部实测验证，非推断）：

| 信息 | 处置 | 依据 |
|---|---|---|
| 用户写错的**标识符**（`unknown_root` / `missing`） | **保留** | 这是用户唯一的检索抓手。用户可以 grep 它，但无法 grep 一个 Go 类型名或行号——行号会随文件增长而漂移 |
| 用户写的**操作数类型**（`int, string`） | **保留** | 这是「为什么错」的唯一线索，且是用户自己写的字面量类型 |
| **行号**（yaml `line N`） | **仅在无标识符的两类保留** | yaml 行号是**用户自己 YAML 文件里**的真实位置，可操作；cel-go 行号是**表达式字符串内**的位置，用户在自己的 YAML 里根本找不到那個行 —— 报出来是误导 |
| Go 类型名（`bir.Document` / `bir.Entity` / `bir.Field`） | **删除** | 编译器私有结构体名。用户改不了它，也无从查起 |
| 库信封（`yaml:` / `unmarshal errors` / `ERROR:` / `line N:` 前缀） | **删除** | 描述的是库的内部格式，不是用户的文档 |
| cel-go 重载名（`'>_>'`） | **删除** | 这是 cel-go 对 `>` 的内部编码。`>` 用户自己写着 |
| `in container ''` / ANTLR token 表 | **删除** | 纯内部作用域跟踪与词法表 |
| cel-go 源码片段（`\| qty > "0"` + `^` 指引） | **删除** | 表达式原文就在诊断的 `Location` 指向处，重复且占多行 |

### 关键判断：cel-go 行号为什么删、yaml 行号为什么留

这是本次改写唯一的真正取舍，因此单列。两者都叫「行号」，但坐标系不同：

- **cel-go 的 `<input>:1:5`** 里的 `1:5` 是**表达式字符串**内的偏移。用户的
  YAML 第几十行写着 `qty > "0"`，表达式内部第 5 列在文件里没有任何对应。
  报出来会让用户去文件里找第 1 行第 5 列 —— 找不到。这不是「丢失定位能力」，
  是**提供假定位**，比不给更糟。
- **yaml 的 `line 5`** 就是用户文件第 5 行，真实存在，且是那一类错误
  （值类型不符 / 语法错误）**唯一**的抓手：这类错误没有可报告的标识符。

⇒ 结论：cel-go 行列号是**删除**（因其坐标系对用户无效），yaml 行列号是
**保留**（因其坐标系对用户有效）。两者都不是「一律保留」或「一律删除」，
而是按坐标系是否对用户可用来判断。

### 自查中发现并修掉的自身缺陷

首版 `describeDecodeError` 的兜底分支（原 `yamlSyntaxDetail`）会把**未识别的
解码器原文**原样转发。这与我自己声明的「未识别 ⇒ 静默」原则**自相矛盾**：
库一旦升级出一种新措辞，恰好会从这个分支泄漏。已改为**兜底只输出行号**
（`value does not match the expected structure (line N)`），
所有非已知形态一律降级为行号。

同时清掉了首版的重复正则匹配（`switch` 内先 `FindStringSubmatch`
再在 case 里重新 `FindStringSubmatch` 同一表达式），
改为 `MatchString` 判别 + `quoteField` 提取，并提为包级 `yamlEntryLine`
避免每次调用重新编译正则（DRY + 性能）。

⚠️ 重构后**重新实测全部 7 种形态**，文案与重构前**逐字节一致**，
且 5 个变异 + 全部闸门在最终代码上**重跑通过**（见 §5、§9）。

### 未识别形态的兜底

`describeDecodeError` 与 `describeCompileIssue` 都以静默兜底结尾
（`business.ir.yaml could not be read` / `expression could not be
type-checked`）。这不是偷懒的兜底，而是**方向性选择**：若未识别形态被原样
转发，则 yaml/cel-go 一次升级就能重新引入泄漏；兜底文案虽不精确，但保证
「不认识 ⇒ 不泄漏」。代价是未识别形态下诊断变模糊 —— 报告 §7 记为已知
局限，由 `TestDescribeDecodeErrorFallsBackWithoutVocabulary` 钉住该性质。

---

## 3. `Location` 覆写的实际来源与处理

### 来源核实（修正派单的前提）

派单称「本机实测就是绝对路径」。**实测结论：取决于调用方，不是固定绝对路径。**

```
$ scc validate conformance/level-1/negative/unknown-field/input
  error PROC-004 at conformance/.../business.ir.yaml: ...
        ↑ 相对路径（conformance runner 传相对的）

$ scc validate "$PWD/conformance/level-1/negative/unknown-field/input"
  error PROC-004 at /Users/edo/Projects/.../business.ir.yaml: ...
        ↑ 绝对路径（CLI 用户传绝对路径时）
```

链路：`cmd/scc/main.go:66 InputDir: input`（原样透传用户 argv）
→ `compile.Normalize` → `bir.LoadFromDirWithDiagnostics` →
`load.go:47 filepath.Join(dir, "business.ir.yaml")` → `load.go:30 Location = path`。

**⇒ 该在 `load.go` 修**：该参数语义就是「调用方给的目录」，调用方无法自保。

### 该循环的真实服务对象（grep 核实）

`load.go:28-32` 的覆写循环同时服务两类诊断，但只有一类会命中：

| 来源 | Location 形态 | 是否命中 `=="" \|\| =="$"` |
|---|---|---|
| `ValidateDiagnostics` 造的 KERN-*（`validate.go` 全部 72 个 `add(`） | `entities[0].fields[1].name` 等**结构路径** | **否**（唯一用 `"$"` 的 `validate.go:82` 是 `doc == nil`，在 load 路径上不可达） |
| `ParseWithDiagnostics` 造的 PROC-004（`load.go:72/86`） | `"$"` | **是** |

⇒ 该循环**对 validate 路径是死代码，对 PROC-004 是纯泄漏**。

### 处理：删掉循环，而非限制它

选择删除而非「只写 `filepath.Base(path)`」，理由：

1. **DRY** —— 文件名已在 `Source.Document`（`business.ir.yaml`）。Location 再带
   一次文件名是重复信息。
2. **语义正确** —— 其余全部诊断的 `Location` 都是**模型结构路径**。让 PROC-004
   单独携带一个文件系统路径，使该字段在两种量纲间混用，这本身就是缺陷的根源。
   删掉后 `Location` 全库统一为「文档内位置」。
3. **收敛而非扩散** —— 半修（保留循环、只改写 `Base`）仍留一个「诊断 Location
   可能来自调用方」的口子；删掉后该字段的值在产出点即已终局，后续 caller 无法
   再decorate 回去。

实测（绝对路径输入，泄漏已消除）：

```
$ scc validate "$PWD/conformance/level-1/negative/unknown-field/input"
  error PROC-004 at $: unknown field "unknown_root"
```

⇒ 行末的绝对路径是 CLI 回显用户自己传入的 argv（`main.go:96 fatal("invalid %s: ...")`），
**不是诊断内容**。诊断本身（code/message/location/source_ref）已无路径。

---

## 4. 三条负例的新期望值

全部取自真实 runner 路径（`compile.Check` → `result.Diagnostics`）实测输出，
非编造。

### `conformance/level-1/negative/unknown-field/expected/diagnostics.json`

```json
[
  {
    "code": "PROC-004",
    "severity": "error",
    "message": "unknown field \"unknown_root\"",
    "location": "$"
  }
]
```

### `conformance/level-2/negative/expression-wrong-type/expected/diagnostics.json`

```json
[
  {
    "code": "EXPR-TYPE-001",
    "severity": "error",
    "message": "EXPR-TYPE-001: expression has no valid operation for operand types (int, string)",
    "location": "entities[0].constraints[0].expression"
  }
]
```

### `conformance/level-2/negative/invalid-expression/expected/diagnostics.json`

```json
[
  {
    "code": "EXPR-REF-001",
    "severity": "error",
    "message": "EXPR-REF-001: expression references undeclared name \"missing\"",
    "location": "entities[0].constraints[0].expression"
  }
]
```

### `internal/conformance/diagnostics_message_pinning_test.go` 的相应调整

原测试把三条列为 `unpinnable`（豁免名单），断言 `pinned == 42`。现在三条已钉：

- 豁免名单**整体删除**；
- 断言改为 `pinned == 45`（全部 45 条 message 均已钉）；
- **新增**三条必须钉 `location` 的要求（`locationPinned`）——
  这三条的 Location 曾是调用方文件路径，若不钉则该泄漏可无声回归；
- **新增**一条通用断言：任何 golden 不得钉**绝对路径**（防机器依赖）。

⚠️ 我一度把「必须钉 location」写成对全部 45 条生效，实测发现另外 12 条
（来自 validate / pattern pass）本就不钉 location。那 12 条属既有状态、
不在本任务范围，**未放宽也未收紧**，故按目录精确列出这三条。
这 12 条的 location 未被断言，是**既有局限**，记入 §7。

---

## 5. 变异验证（每条都测，无抽样）

### 方法

改前先确认信号形态：conformance 失败时**退出码 1 + stderr 打印
`conformance failed: CONF-NNN <case>: ...`**，并不打印 `✗` 行。
（我最初的脚本 grep `✗`，因此误报「变异后仍绿」——是**脚本的错**，
不是断言无效；手工复核确认变异确实变红后才重写脚本。）

### 5.1 suite 层：每条负例独立证明「有断言在起作用」

| 变异 | 结果 |
|---|---|
| 基线（无变异） | 50 ✓ / 0 ✗ |
| **M1** `Message: describeDecodeError(err)` → `"invalid Business IR serialization: " + err.Error()` | `negative.unknown-field` **变红** ✅ |
| **M2** 恢复 `Location = path` 覆写循环 | `negative.unknown-field` **变红** ✅ |
| **M3** 仅回退 `EXPR-TYPE-001` 分支为 cel-go 原文 | `negative.expression-wrong-type` **变红** ✅ |
| **M4** 仅回退 `EXPR-REF-001` 分支为 cel-go 原文 | `negative.invalid-expression` **变红** ✅ |
| 恢复 | 50 ✓ / 0 ✗ |

**M3/M4 拆开是必要的**：两者若合并成一个变异，`invalid-expression` 只会
作为「顺便也红了」的乘客，无法排除它其实没被断言。拆开后两条各自独立证明。

### 5.2 collateral 层：变异是否只动自己那条

suite 是 fail-fast（只报第一个失败），故另用探针直接 dump 三条的实际诊断，
逐字节对比基线，**证明变异未误伤他条**：

| 变异 | 实际变化的负例 | 结果 |
|---|---|---|
| M1 bir message | `unknown-field` 单独 | ✅ |
| M2 Location=path | `unknown-field` 单独 | ✅ |
| M3 cel 透传（两分支） | `expression-wrong-type` + `invalid-expression` | ✅ |
| M4 仅 ref 分支 | `invalid-expression` 单独 | ✅ |
| M5 仅 type 分支 | `expression-wrong-type` 单独 | ✅ |
| 恢复 | 无（与基线逐字节一致） | ✅ |

### 5.3 新增单测的变异验证（证明它们不是恒真）

| 变异 | 新单测的反应 |
|---|---|
| bir 改回 yaml 透传 | `TestDiagnosticsCarryNoLibraryVocabulary` **失败**，9 个子用例报出 `yaml:` / `unmarshal errors` / `not found in type` / `bir.Document` / `bir.Field` |
| expression 改回 cel 透传 | `TestCheckErrorsCarryNoCelGoVocabulary` **失败**，报出 `in container` / `mismatched input` / `expecting {` / `Syntax error:` |

### 5.4 夹具设计：让「偷懒实现」失败

按「规则被记录但无用例走过」这条判据，两个测试都刻意包含**否定分支**：

- `TestDiagnosticsCarryNoLibraryVocabulary` 的每个子用例先断言
  `err != nil` 且 `len(diagnostics) > 0`。若某个输入其实能通过解析，
  该用例会因「未按预期被拒绝」而失败，**不会静默变成恒真**。
- `TestCheckErrorsCarryNoCelGoVocabulary` 每个子用例先断言 `err != nil`。
- 两个测试都包含**代码未识别**的兜底用例（`some entirely new decoder complaint` /
  `qty.matches(name)`），确保兜底路径真的被走到，而不是只测了已匹配分支。
- 8 个 yaml 形态与 8 个 cel 形态全部**逐条**测，非抽样。

---

## 6. 是否仍有动态内容

**三条已钉负例的 message 与 location 均无动态内容。** 实测两项：

1. **fixture 增长不变**：在 `unknown-field` 输入顶部插入 3 行注释，
   文案仍为 `unknown field "unknown_root"`（行号本会从 5 变 8）。
2. **换标识符跟随**：把未知字段改为 `totally_other_typo`，文案随之变为
   `unknown field "totally_other_typo"`。

⇒ 关于派单问的「字段名出现在 message 里是否让断言不可维护」：
**不会不可维护，但确实是 fixture-coupled 的**。这是**有意的取舍**：
`unknown-field` 这一条 fixture 本来就以「字段名 `unknown_root`」为测试内容，
其期望值随该 fixture 语义变化是正确行为——若断言改成与标识符无关
（如 `unknown field`),则真正写错字段名的实现也能过，**反而更弱**。

**其余 PROC-004 形态仍含动态内容**，如实报告（这些形态无 conformance
fixture，故不影响三条已钉负例）：

| 形态 | 动态部分 | 可否归一化 |
|---|---|---|
| 值类型不符 | `line 5` | **不可** —— 该形态无可报告的标识符，行号是唯一抓手 |
| YAML 语法错误 | `line 3` + 库语法描述 | **不可** —— 同上 |
| 未识别兜底 | 仅行号（已不转发原文，见 §2） | **可**，已如此实现 |

⇒ 派单的停止条件「新文案仍含动态内容 ⇒ 停下报告该条」：
**已钉的三条不含**，故无需停止；上述两形态的动态性**仅存在于无 fixture
覆盖的路径**，如实报告并说明其不可归一的原因。

---

## 7. 文案层面的其他发现（范围外，未改）

1. **`KERN-011` 的 `of Contact` 略含混**（派单已提及）。实测文案：
   `collection Customer.contacts of Contact requires a reciprocal reference
   field on Contact`。`*Target` 被渲染成裸实体名，未加定语，不易读。
   **未改** —— 属独立判断，且改它会动到两条已钉负例（`unpaired-collection` /
   `unpaired-reference`），超出本任务范围。
2. **诊断 message 里重复诊断码**。`addExpressionError`（`validate.go:680`）
   用 `err.Error()` 而非 `err.Message`，而 `expression.Error.Error()` 会
   加 `"CODE: "` 前缀，于是 message 变成 `EXPR-TYPE-001: <正文>`，
   与 `code` 字段重复。两条已钉负例的期望值含此前缀。
   **未改** —— 属独立判断；且既有 golden `unprojectable-expression` 早已
   含此前缀，改则须同时重刷多个 golden。
3. **12 条负例未钉 location**。来自 validate / pattern pass，本就不钉。
   本任务未收紧（不属范围），记为既有局限。
4. **`ProcessManifest` 另有同形泄漏**（范围外）。`docs/planning/.../S3b-vocabulary-fixes.md:134`
   记录 `yaml: unmarshal errors: line 32: field route not found in type
   pipeline.Manifest`。与本次修的 `bir.Document` 同形，但属
   `internal/render/pipeline`，不在授权范围，**未改**。建议后续照本次形态处理。
5. **未识别兜底的固有局限**。兜底文案 `expression could not be
   type-checked` / `business.ir.yaml could not be read` 不精确。
   这是在「宁可不精确也不泄漏」方向上的自觉取舍，非疏漏。

---

## 8. 已实测 vs 仍是推断

### 已实测（本次亲自执行并观察输出）

- 两处泄漏的原始文本形态：yaml 8 种、cel-go 13 种（探针遍历真实表达式/
  真实输入，逐条打印 `err` 的 Go 类型、`TypeError.Errors`、
  `issues.Errors()[i].Message` 与行列）
- `Location` 覆写的来源链路；相对 / 绝对两种输入下的实际输出
- `validate.go` 全部 72 个 `add(` 中仅 `validate.go:82` 用 `"$"`
- 三条负例经真实 runner 路径（`compile.Check`）的实际 code / severity /
  message / location / source_ref
- 8 个 yaml 形态 + 8 个 cel 形态的新文案实际输出
- 全部 5 个变异的结果（含 collateral 逐字节比对）
- 新增单测对旧代码的 2 处变异反应
- fixture 顶部插入 3 行后文案不变；换标识符后文案跟随
- 基线与终态的 conformance / x6 / `go test ./...` / `go vet` / `gofmt`
- `docs/planning/.../S3b-vocabulary-fixes.md:134` 记录的
  `pipeline.Manifest` 同形泄漏（**读文件核实**，未运行该路径）

### 仍是推断 / 未验证

- `compile.Normalize` 之外的 caller 是否还有别的传参形态 —— 我核实了
  `cmd/scc/main.go` 与 `internal/conformance/runner.go` 两条，
  未穷举 `internal/compile/*_test.go` 的全部调用
- `describeDecodeError` / `describeCompileIssue` 在**未来**库版本下的分支走向
  （兜底性质已由单测钉住，但具体落入哪个分支未预知）
- cel-go 剩余未探测形态（我探测 13 个表达式，非穷举 100+ 个内置函数）

---

## 9. 硬闸门（全部实测）

改前基线：`conformance` 50 ✓ / 0 ✗ · `gofmt -l` 对两个目标文件无输出。

| 闸门 | 结果 |
|---|---|
| `go build -o /tmp/scc-wd ./cmd/scc` | OK |
| `/tmp/scd conformance` | **50 ✓ / 0 ✗**（与基线一致） |
| `/tmp/scd conformance --extension presentation.x6` | 全绿，exit 0 |
| `go test ./...` | 全部 ok，**0 失败** |
| `go vet ./internal/...` | 无输出 |
| `gofmt -l`（本次 5 个 Go 文件） | 无输出 |

⚠️ `gofmt` 特别说明：改前先确认两个目标文件已格式化（无输出）。
改后 `internal/bir/load.go` 一度因**注释内出现连续两个单引号**被 gofmt
改成中文弯引号 `”`（gofmt 会重写注释里的 `''`）；已改写措辞避开。
`internal/expression/diagnostic_message_test.go` 曾缺文件末尾换行，
已补齐。**最终 5 个文件 gofmt 全部干净。**

---

## 10. 未完成项

1. **`KERN-011` 含混**、**message 重复诊断码**、**12 条未钉 location**、
   **`pipeline.Manifest` 同形泄漏** —— 四项均如实报告，**属独立判断或超出
   授权范围，本任务未改**。
2. **cel-go 行号的取舍**已按「坐标系是否对用户有效」判断并删除。
   若维护者认为应保留（例如期望用户自行换算），需重新评估——但那会重新
   引入「用户找不到的位置」这一害处。
3. 未穷举 cel-go 全部内置函数的错误形态；兜底性质已钉住，但具体文案
   可能在遇到未探测形态时不够精确。

---

## 附：改动文件清单

| 文件 | 性质 |
|---|---|
| `internal/bir/load.go` | 改：删除 Location 覆写循环；PROC-004 文案改写 |
| `internal/expression/expression.go` | 改：cel-go 透传 → `describeCompileIssue` |
| `internal/bir/diagnostic_message_test.go` | 新增：4 组，锁「不泄漏」与「仍可用」 |
| `internal/expression/diagnostic_message_test.go` | 新增：5 组，同上 |
| `internal/conformance/diagnostics_message_pinning_test.go` | 改：删豁免名单；42 → 45；新增 location 与绝对路径断言 |
| `conformance/level-1/negative/unknown-field/expected/diagnostics.json` | 改：纯增 `message` + `location` |
| `conformance/level-2/negative/expression-wrong-type/expected/diagnostics.json` | 同上 |
| `conformance/level-2/negative/invalid-expression/expected/diagnostics.json` | 同上 |

⚠️ 三份 golden 的 diff 经核实为**纯新增**（`git diff conformance/` 仅
`+` 行，无删除既有断言），42 条已钉 message 全部未受影响。

⚠️ 工作区他人在途改动（`AGENTS.md` · `docs/patterns/i18n.md` ·
`AGENTS-01.md` · `spec/03-rfc/` · 两份他人 report）**未卷入**。