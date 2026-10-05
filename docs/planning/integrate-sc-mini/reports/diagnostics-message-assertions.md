# diagnostics `message` 断言补齐（0 → 42/45）

**分支** `integrate/sc-mini` · **基线提交** `3354e17`

## 结论一句话

`expected/diagnostics.json` 的 `message` 覆盖从 **0/45** 补到 **42/45**，
剩余 3 条**故意不钉**，原因是它们的编译器文本**含动态内容**且**含内部术语**
——按任务书的停止条件报告，不让 golden 固化缺陷。
补的 42 条**逐条用「合法但错」的值验证过会变红**，`location` 的 30 条覆盖
也**逐条验证是真断言**（不是恒真）。

---

## ① 45 条逐条补齐清单

消息文本**全部取自编译器实测输出**（临时探针驱动真实 `compile.Check` /
`compile.Run`，探针已删除），非人工编造。既有 `code` / `severity` /
`location` 一律未动，**未新增任何诊断码**，**未放宽任何既有断言**。

| # | 负例目录 | 码 | `message` 已钉 |
|---|---|---|---|
| 1 | `level-1/negative/duplicate-edges` | KERN-010 | ✅ |
| 2 | `level-1/negative/duplicate-edges` | KERN-010 | ✅ |
| 3 | `level-1/negative/duplicate-entity` | KERN-001 | ✅ |
| 4 | `level-1/negative/duplicate-members` | KERN-002 | ✅ |
| 5 | `level-1/negative/duplicate-members` | KERN-008 | ✅ |
| 6 | `level-1/negative/duplicate-pattern` | PAT-002 | ✅ |
| 7 | `level-1/negative/invalid-enum-values` | KERN-004 | ✅ |
| 8 | `level-1/negative/invalid-enum-values` | KERN-004 | ✅ |
| 9 | `level-1/negative/invalid-field-parameters` | KERN-004 | ✅ |
| 10 | `level-1/negative/invalid-field-parameters` | KERN-009 | ✅ |
| 11 | `level-1/negative/invalid-field-parameters` | KERN-009 | ✅ |
| 12 | `level-1/negative/invalid-field-parameters` | KERN-003 | ✅ |
| 13 | `level-1/negative/invalid-kernel` | PROC-001 | ✅ |
| 14 | `level-1/negative/invalid-kernel` | KERN-006 | ✅ |
| 15 | `level-1/negative/invalid-kernel` | KERN-007 | ✅ |
| 16 | `level-1/negative/invalid-kernel` | KERN-006 | ✅ |
| 17 | `level-1/negative/invalid-kernel` | PAT-001 | ✅ |
| 18 | `level-1/negative/invalid-kernel` | KERN-006 | ✅ |
| 19 | `level-1/negative/invalid-kernel` | KERN-004 | ✅ |
| 20 | `level-1/negative/invalid-kernel` | KERN-005 | ✅ |
| 21 | `level-1/negative/missing-required` | KERN-007 | ✅ |
| 22 | `level-1/negative/missing-required` | KERN-007 | ✅ |
| 23 | `level-1/negative/missing-target` | KERN-003 | ✅ |
| 24 | `level-1/negative/missing-target` | KERN-003 | ✅ |
| **25** | **`level-1/negative/unknown-field`** | **PROC-004** | **❌ 故意不钉** |
| 26 | `level-1/negative/unpaired-collection` | KERN-011 | ✅ |
| 27 | `level-1/negative/unpaired-reference` | KERN-011 | ✅ |
| 28 | `level-1/negative/unsupported-field-type` | KERN-009 | ✅ |
| 29 | `level-1/negative/unsupported-relation` | KERN-008 | ✅ |
| 30 | `level-1/warnings/duplicate-hint` | KERN-005 | ✅ |
| 31 | `level-1/warnings/unknown-hint` | KERN-005 | ✅ |
| 32 | `level-2/negative/computed-editable` | KERN-009 | ✅ |
| 33 | `level-2/negative/cross-dimension` | KERN-009 | ✅ |
| 34 | `level-2/negative/duplicate-transition` | PAT-CONFLICT-001 | ✅ |
| **35** | **`level-2/negative/expression-wrong-type`** | **EXPR-TYPE-001** | **❌ 故意不钉** |
| **36** | **`level-2/negative/invalid-expression`** | **EXPR-REF-001** | **❌ 故意不钉** |
| 37 | `level-2/negative/invalid-lifecycle` | PAT-002 | ✅ |
| 38 | `level-2/negative/permission-deny` | PAT-PERM-001 | ✅ |
| 39 | `level-2/negative/procurement-version-mismatch` | PROC-001 | ✅ |
| 40 | `level-2/negative/scale-exceeds-unit` | KERN-009 | ✅ |
| 41 | `level-2/negative/unknown-currency` | KERN-009 | ✅ |
| 42 | `level-2/negative/unknown-rbac-action` | PAT-003 | ✅ |
| 43 | `level-2/negative/unknown-unit` | KERN-009 | ✅ |
| 44 | `level-2/negative/unprojectable-expression` | EXPR-TYPE-001 | ✅ |
| 45 | `level-2/negative/version-mismatch` | PROC-001 | ✅ |

覆盖率：**`with_message` 0 → 42**（`with_location` 仍为 30，未动）。

**注意 #44**：`unprojectable-expression` 的消息是
`expression result is bool, want int`——编译器自己写的规整散文，**可以钉**。
它与 #35 同为 `EXPR-TYPE-001`，但文本来源不同（`internal/expression/expression.go:78`
自己拼装 vs. cel-go 原文），所以只有 #35 不可钉。

---

## ② 哪些含动态内容（3 条，停止条件命中）

### #25 `unknown-field` · PROC-004

```
invalid Business IR serialization: yaml: unmarshal errors:
  line 5: field unknown_root not found in type bir.Document
```

动态部分：`line 5` —— **输入文件加一行就变**。
缺陷部分：`bir.Document` 是 **Go 类型名**，`yaml: unmarshal errors` 是
**YAML 库的原生报错格式**，二者都进了面向用户的诊断文本。
来源 `internal/bir/load.go:71`：直接把 `err.Error()` 拼进 message。

⚠️ 附带发现：这条的 **`location` 是绝对路径**
（`/Users/edo/.../input/business.ir.yaml`，由 `internal/bir/load.go:29-31`
把 `"$"` 覆写成 `path`）。**这解释了为什么 golden 原本就不钉它的
`location`** —— 那是**诚实的**，不是遗漏。绝对路径随机器而变，钉了必假红。

### #35 `expression-wrong-type` · EXPR-TYPE-001

```
EXPR-TYPE-001: ERROR: <input>:1:5: found no matching overload for '_>_' applied to '(int, string)'
 | qty > "0"
 | ....^
```

动态部分：`<input>:1:5` —— **列号**随表达式改动而变。
缺陷部分：`'_>_'` 是 **cel-go 内部重载名**，用户写的是 `>`；
`<input>` 是**假文件名**。来源 `internal/expression/expression.go:68`
把 `issues.Err().Error()` 原文透传。

### #36 `invalid-expression` · EXPR-REF-001

```
EXPR-REF-001: ERROR: <input>:1:1: undeclared reference to 'missing' (in container '')
 | missing > 0
 | ^
```

动态部分：`<input>:1:1`（行:列）。
缺陷部分：`(in container '')` 是 **cel-go 内部措辞**，`''` 空容器名对用户无意义。

**这 3 条按任务书要求停下报告，不写通配符**（当前结构不支持通配，硬写必假红）。

**关于「授权元数据不含框架词法」**：全部 45 条消息中
**未出现** `JsonResource` / `Laravel` / `Request` / `Eloquent` / `json_resource`
——扫描器逐条断言过，**零命中**。任务书点名的框架词法要求**未被违反**。
泄漏的是 **Go / YAML / CEL 库自身的术语**（见上），属不同问题，见④。

---

## ③ `message` 稳定性验证（连渲 N 次逐字节一致）

用临时探针（已删除）对全部 36 个 golden **各渲 25 次**，
比对 `code + severity + location + message` 四元组的拼接字节：

```
rendered 36 goldens x 25 renders = 1125 diagnostic rows; unstable=0
```

**另外单独加压 4 个表达式相关负例各 400 次**，因为
`expression.Check` 遍历 **Go map** 构造 CEL 环境
（`internal/expression/expression.go:58-61`），而 Go 每次 range 都会随机化迭代序
——若错误消息枚举候选项就会翻。400 次覆盖足够暴露：

```
4 targets x 400 renders: all messages byte-identical
```

`PAT-001` 的 allowed 长名单（27 个 pattern）也是可疑点，实测稳定——
因为 `Registry.KnownNames()` 内部 `sort.Strings`（`internal/pattern/registry.go:182`），
且有 `TestRegistry_GeneralKnownNamesSorted` 守着。

**结论：45 条消息全部逐字节稳定，无 map 迭代序依赖。**

---

## ④ 是否发现 message 本身的问题（发现 2 类）

**均未修改实现，也未让 golden 固化**——只报告。

| 类别 | 位置 | 问题 |
|---|---|---|
| **库原文透传** | `internal/bir/load.go:71,85` | 把 `yaml` 库报错 + Go 类型名 `bir.Document` 直接拼进用户诊断；且含 `line N` |
| **库原文透传** | `internal/expression/expression.go:68` | 把 cel-go 报错整段透传，含 `<input>` 假文件名、`line:col`、内部重载名 `'>_>'`、`in container ''` |

补充观察（**未判定为缺陷**，仅记录）：`KERN-011` 的
`collection Customer.contacts of Contact requires a reciprocal reference field on Contact`
里 `of Contact` 读起来略含混（`Contact.contacts` 还是 `Customer.contacts`），
但两个实体名都出现在句中，且 `internal/pass/relation.go:128` 的
`%s.%s of %s` 与 :112 的同款句式一致，**语义可判定**，故照钉。
建议后续由作者确认，不在本任务改。

**框架词法专项**：`JsonResource` / `Laravel` / `Request` / `Eloquent` /
`json_resource` / `Php` / `artisan` / `migrate` —— **45 条全扫描，零命中**。

---

## ⑤ 变异验证证据（4 个负例，跨 3 个目录树、跨 2 个包）

用**合法但错**的文本（`"a legal but different message"`）改编译器，
每次只改一处、验证、立即还原：

| # | 负例 | 改动位置 | 结果 |
|---|---|---|---|
| 1 | `negative.duplicate-pattern` | `internal/bir/validate.go:137` | 🔴 `CONF-001 negative.duplicate-pattern: diagnostic[0] message: want "pattern \"crud\" is duplicated", got "a legal but different message: crud"` |
| 2 | `negative.unknown-unit` | `internal/bir/field_types.go:314` | 🔴 `CONF-001 negative.unknown-unit: diagnostic[0] message: want "unit \"lb\" is not a member of any dimension in the units table", got "..."` |
| 3 | `warnings.duplicate-hint` | `internal/bir/validate.go:307` | 🔴 `CONF-001 warnings.duplicate-hint: diagnostic[0] message: want "presentation hint repeats field \"name\"", got "..."` |
| 4 | `negative.unpaired-collection` | `internal/pass/relation.go:128` | 🔴 `CONF-001 negative.unpaired-collection: diagnostic[0] message: want "collection Customer.contacts of Contact requires ...", got "..."` |

覆盖 **3 个不同目录树**（`level-1/negative`、`level-1/warnings`、`level-2/negative`）
与 **2 个包**（`internal/bir`、`internal/pass`）——超出「3 个负例」的最低要求。

### 逐条全量塞垃圾（比变异更强）

不止测 4 条——**对全部 42 条**逐条塞 `"a legal but different message"`：

```
entries carrying a message key: 42
message junk-injection: red=42 green=0
```

**42/42 全部变红，零漏网。** 这排除了「某条断言恒真」的可能。
所有塞垃圾实验均在写完后还原，`git diff --stat` 复核为 27 文件 / 54 插入 / 36 删除。

---

## ⑥ `location` 30 条覆盖的塞垃圾验证

任务书要求核实这 30 条是否**真在断言**（此前从未验证）。方法同 ⑤：
逐条塞 `"entities[999].THIS-IS-A-LEGAL-BUT-WRONG-LOCATION"`：

```
entries carrying a location key: 30
location junk-injection: red=30 green=0
```

**30/30 全部变红。** `location` 覆盖是**真的**，不是摆设。
（无需停下报告。）

---

## ⑦ JSON 转义确认（比对解码后的值，非原始字节）

**读码确认**：`internal/conformance/runner.go`
- `expectedDiagnostic.Message` / `.Location` 是 `*string`（:772-773）
- `compareDiagnosticsFile` 先 `json.Unmarshal` 进结构体（:796）
- 再 `compareOptional(expected[i].Message, got[i].Message)`（:811）
- `compareOptional` 做 `*want == got`（:787）

⇒ 比对的是**解码后的 Go 字符串**，原始字节从不参与比较。

**实证确认**：45 条中 **26 条 message 含双引号**（JSON 里写作 `\"`）。
若比对原始字节，这 26 条会因转义差异**全部假红**——而闸门是绿的，
故已经证明走的是解码后值。另加一条专门测试双向钉住该契约：
`TestDiagnosticsGoldenComparesDecodedMessageNotRawBytes`
——验证 `he said \"hi\"` 解码为 `he said "hi"`、能匹配未转义的实际值，
且与 `he said "bye"` **仍失败**（排除「两边都被忽略所以通过」）。

---

## ⑧ 硬闸门（全部实测通过）

```
go build -o /tmp/scc-msg ./cmd/scc                BUILD_OK
/tmp/scc-msg conformance                           checks: 50   ✅
/tmp/scc-msg conformance --extension presentation.x6  checks: 77   ✅
go test ./...                                      FAIL 计数 = 0  ✅
go vet ./internal/...                              VET_OK ✅
```

**基线以实测为准**：改动前后**均为 50 / 77**——补断言不改变 check 计数，
只把 45 条里的 42 条从「不比较」变成「精确比较」。

---

## ⑨ 永久守卫（防回退）

新增 `internal/conformance/diagnostics_message_pinning_test.go`：
- `TestDiagnosticsGoldensPinEveryStableMessage` —— 遍历**全部 golden**，
  要求总数仍是 45、已钉仍是 42、且**那 3 条不可钉的仍未钉**
  （若有人给它们钉上 message，测试会报错「会把缺陷冻结」）。
- `TestDiagnosticsGoldenComparesDecodedMessageNotRawBytes` —— ⑦ 的契约。

**已验证守卫非恒真**：删掉 `duplicate-entity` 的 `message` 后，
测试**如实变红**并指名文件与条目：

```
level-1/negative/duplicate-entity/expected/diagnostics.json[0] (KERN-001) has no message; ...
pinned message count = 41, want 42
```

---

## ⑩ 已实测 vs 仍是推断（分列）

**已实测（有命令输出为证）**
- 45 条 / 36 文件 / 6 个空数组；`with_message` 0 → 42，`with_location` = 30
- 稳定性：25 次 × 36 golden = 1125 行，unstable=0；表达式类 400 次 × 4 = 1600 次全一致
- 变异 4 处（跨 3 目录树、2 包）全部变红，且每次已还原
- 全量塞垃圾：message 42/42 变红、location 30/30 变红
- 框架词法（`JsonResource`/`Laravel`/`Request` 等）45 条零命中
- 闸门 50 / 77、`go test ./...` 零失败、`go vet` 干净
- 守卫测试非恒真（删 message 后变红）

**仍是推断**
- 「用户会认为 `<input>` / `'>_>'` 是缺陷」——这是判断，非产品口径，需作者确认
- `KERN-011` 的 `of Contact` 措辞「略含混」——语义可判定，故照钉；是否改由作者定
- 3 条不可钉 message 在**上游修复后**能否补齐（取决于实现是否改写文案）

---

## ⑪ 发现（范围外，未动）

1. **`internal/bir/load.go:71,85`**：PROC-004 把 YAML 库原文 + Go 类型名
   `bir.Document` + `line N` 透传进用户诊断。建议改写为
   「字段 `unknown_root` 不被支持」而不带库格式与行号。
2. **`internal/expression/expression.go:68`**：cel-go 报错整段透传，
   含 `<input>` 假文件名、行:列、内部重载名。建议提取 `line:col` 放进
   `location`（那层已是结构化的），message 只留人话。
   ⚠️ 这属于「改诊断生成逻辑」，**超出本任务授权**，故只报告不改。
3. **`internal/bir/load.go:29-31`** 把 `"$"` 覆写成**绝对路径**，
   使 location 随机器而变 ⇒ 该类诊断**永远无法钉 location**。
   若希望这类也可钉，考虑改为相对 `business.ir.yaml` 的元素路径。

---

## ⑫ 未完成项

1. **3 条 message 仍不可钉**（#25 / #35 / #36）。解除条件是上游按⑪-1/⑪-2
   改写文案；届时本报告的 `unpinnable` 名单可直接删除，守卫测试会提示补齐。
2. **未改动任何 `location`**：45 条中 15 条仍无 `location` 键。
   其中 #25 是**绝对路径必须留白**（合理）；其余 14 条按任务书口径
   属「键不存在 ⇒ 不关心」的**诚实留白**，本任务未要求补，故未动。
3. **未跑容器实跑**——本任务全在编译器与 golden 的比较层，
   不涉框架行为，故不适用。