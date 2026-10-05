# 诊断金样本比较收紧审计（`compareDiagnosticsFile`）

> **结论先说**：弱比较**属实**，但简报中的两处前提经实测**不成立**。
> 真正的缺陷比简报描述的更小（影响面更集中）、也更隐蔽（**45 条金样本条目全部未断言 message**）。
> 已按**候选 C** 收紧：**「省略」与「显式空串」不再混同**，且**未改动任何金样本**。

## 1. `compareDiagnosticsFile` 的实际实现

改动前（`internal/conformance/runner.go:752-786`，用 `sed` 直读，非 `grep` 推测）：

```go
type expectedDiagnostic struct {
	Code     string              `json:"code"`
	Severity diagnostic.Severity `json:"severity"`
	Message  string              `json:"message,omitempty"`
	Location string              `json:"location,omitempty"`
}

func compareDiagnosticsFile(path string, got []diagnostic.Diagnostic) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var expected []expectedDiagnostic
	if err := json.Unmarshal(body, &expected); err != nil {
		return err
	}
	if len(expected) != len(got) {              // ← 计数永远比较
		return fmt.Errorf("diagnostic count: want %d, got %d", len(expected), len(got))
	}
	for i := range expected {
		if expected[i].Code != got[i].Code || expected[i].Severity != got[i].Severity {
			return fmt.Errorf("diagnostic[%d]: want %s/%s, got %s/%s", ...)
		}
		if expected[i].Location != "" && expected[i].Location != got[i].Location { // ← 空串跳过
			return fmt.Errorf("diagnostic[%d] location: want %q, got %q", ...)
		}
		if expected[i].Message != "" && expected[i].Message != got[i].Message {   // ← 空串跳过
			return fmt.Errorf("diagnostic[%d] message: want %q, got %q", ...)
		}
	}
	return nil
}
```

**缺陷机制**：`Message`/`Location` 是**值类型 string**，`json:"...,omitempty"` 使「键不存在」与
「键存在但值为空串」解码后**无法区分**，都得到 `""`。于是 `!= ""` 这个守卫把两种截然不同的
作者意图混为一谈：

| 金样本写法 | 作者意图 | 实际行为 |
|---|---|---|
| `"location": ""` | **断言**编译器输出空 location | 被守卫跳过 ⇒ 不比较 |
| 键不存在 | 不关心该字段 | 跳过（碰巧正确） |

**这才是缺陷的本质：不是「省略被跳过」，而是「无法表达『期望为空』」。**

## 2. 空数组与非空数组清单

实测 33 个 `expected/diagnostics.json`（`for` 循环逐个统计，非抽样）。

### 6 个空数组（`[]`）

```
conformance/extensions/presentation.x6/expected/diagnostics.json
conformance/level-1/quote-to-cash/expected/diagnostics.json
conformance/level-2/lifecycle/expected/diagnostics.json
conformance/level-2/procurement/expected/diagnostics.json      ← 简报点名处
conformance/level-2/quote-to-cash/expected/diagnostics.json
conformance/level-2/unit-conversion/expected/diagnostics.json
```

### 27 个非空，共 **45 条**金样本条目

分布：`invalid-kernel` 8、`invalid-field-parameters` 4、`duplicate-edges`/`duplicate-members`/
`invalid-enum-values`/`missing-required`/`missing-target` 各 2，其余 22 个各 1。

### 断言强度差异 —— 简报此处判断反了

⚠️ **实测证伪**：空数组**并非**「弱比较完全不生效」。空数组下 `len(expected) != len(got)`
（`runner.go:768`）**无条件执行**，它是全套件中**最强**的一条断言——精确锁定「零诊断」。

探针实测（`[]` vs 实际 1 条诊断）：

```
PROBE4 empty-array golden vs 1 actual => err=diagnostic count: want 0, got 1
```

**空数组不会掩盖失败，反而是唯一可能失败的分支。** 简报担心的「将来写了 `[]` 而实际有诊断
⇒ 断言强度下降」不成立：那种情况**会让闸门变红**，而不是变松。

真正的弱点在**非空**金样本里，且不在计数上——见下节。

## 3. 弱比较是否有意设计？—— **否，历史遗留**

证据三条：

1. **单一提交引入**：`git log -L 776,783` 显示该守卫区段自
   `b5ec344 "规范驱动可执行验收的 MVP"`（2026-07-27）以来**从未改动**，且该提交信息无任何
   相关说明。
2. **零文档依据**：全库检索 `conformance/README.md`、`level-1/COVERAGE.md`、`spec/`、
   `docs/`，**未找到任何**将省略语义登记为宽松设计的说明。README 只在
   `negative_patch` 一节声明过 `expect_codes` 是包含关系，与此处无关。
3. **无显式空串**：全库检索确认**没有任何**金样本写`"message": ""` 或 `"location": ""`
   （`grep` 结果为空）。即**当前 45 条条目全部依赖「省略 ⇒ 不比较」**，从未有人表达过
   「期望为空」。

⚠️ 值得注意的反证：`compareYAMLFile`（`runner.go:788`）对IR 金样本用
`reflect.DeepEqual` 做**严格全等**比较。**同文件内两种金样本比较强度不一致**，
且 YAML 侧从未有人要求放宽——说明弱比较并非刻意的体系设计。

## 4. 是否掩盖了真实失败？—— **是，且已量化**

⚠️ **比简报描述的更严重**：简报认为风险集中在 `procurement` 的空数组；实测**全部45 条
金样本条目的 `message` 字段都没有被断言过**（含 message 的条目数 = **0**）。

插桩实测（临时导出 `expected` vs `got` 的四个字段，未提交）：

```
总条目 = 45（+扩展套件同批45，合计 90）
实际 message 非空 = 90/90
省略 message 的条目 = 45/45     ← 无一断言
省略 location 的条目 = 15（去重后 13 个文件）
其中实际 location 非空 = 12     ← 若收紧为「省略即期望空」，这12 处会变红
其中实际 location 为空 = 1（unknown-rbac-action）
```

逐条列出「**金样本省略 `location`、而编译器实际有非空 location**」的 12 处（若按候选 A
收紧将全部变红）：

```
level-1/negative/unknown-field                    gotLoc=.../input/business.ir.yaml
level-2/negative/computed-editable                gotLoc=entities[0].fields[1].editable
level-2/negative/cross-dimension                  gotLoc=units.mass.members[1].unit
level-2/negative/duplicate-transition             gotLoc=$
level-2/negative/invalid-lifecycle                 gotLoc=$
level-2/negative/permission-deny                  gotLoc=$
level-2/negative/procurement-version-mismatch     gotLoc=entities[0].fields[0].type
level-2/negative/scale-exceeds-unit               gotLoc=entities[0].fields[0].scale
level-2/negative/unknown-currency                 gotLoc=entities[0].fields[0].currency
level-2/negative/unknown-unit                gotLoc=entities[0].fields[0].unit
level-2/negative/unprojectable-expression         gotLoc=entities[0].fields[1].computed
level-2/negative/version-mismatch                 gotLoc=entities[0].fields[0].type
```

**被掩盖的具体失败**：把编译器任一条 `message` 改成空串、错字或任意错误文本，
50/50 **仍然全绿**。message 内容零覆盖。

⚠️ **这不等于 12 处location 是「假通过」**——它们金样本没写 location，
按「键不存在 ⇒ 不关心」解读是**诚实**的（详见第 6 节）。

## 5. 处置选择：**候选 C**

| 候选 | 判断 |
|---|---|
| A. 省略即期望为空 | ❌ **会变红**。且变红不是因为金样本「假通过」，而是 12 处 location 从未写入——A 会逼迫批量新增期望值，超出「收紧弱比较」的范围，且会把`gotLoc="$"` 这类粗粒度值**追认**为规范期望。 |
| B. 保持弱比较 + 登记 | ❌ 无依据。零文档、单提交引入、同文件 YAML 侧严格对比，三条证据均指向历史遗留。维持现状 = 继续让message 零覆盖。 |
| **C. 收紧到「省略即匹配空」** | ✅ **采纳**。让「省略」与「显式空串」**不再混同**，而非把省略强行解释成期望值。 |

**「省略」的确切语义（已写入代码注释）**：

- **键不存在**（`nil`）= 金样本**不钉该字段**，不比较。**保留为显式的作者选择**。
- **键存在（含 `""`）**= **精确比较**。`"message": ""` 现在断言「编译器输出空 message」，
  实际非空即失败。

**为何 C 能加严而不误伤**：`string` → `*string` 让解码层保留「键是否存在」的信息，
比较层从 `!= ""` 守卫改为 nil 判定。**收严的是「表达力」，不是「既有金样本的通过状态」。**

## 6. 受影响的金样本清单

| 场景 | 数量 | 结果 |
|---|---|---|
| 45 条省略 `message` 的条目 | 45 | ✅ **继续通过**。键不存在 ⇒ 仍不比较（显式 opt-out） |
| 12 处省略 `location` 但实际非空 | 12 | ✅ **继续通过**。同上，且**未追认** `$` 等粗粒度值为期望 |
| 1 处省略 `location` 且实际为空 | 1（`unknown-rbac-action`） | ✅ 继续通过 |
| 6 个空数组 | 6 | ✅ 继续通过，计数守卫未动 |
| **需要修改的金样本** | **0** | ✅ **未改动任何金样本** |

**实测验证**：`git status --short conformance/` 输出为 **0 行**。
50/50 与 77/77 在**未改任何期望值**的前提下保持全绿——闸门不是被放宽出来的。

⚠️ **诚实声明**：这12 处 location 与 45 条 message **仍然是「未钉」状态**，
C 解决的是「**无法表达期望空**」这个表达能力缺陷，**不是**「已把它们都钉上」。
详见第 8 节未完成项。

## 7. 变异验证证据

**变异 1：还原弱比较**（`*want != ""` 守卫）⇒ **测试必须红**

```
--- FAIL: TestDiagnosticsGoldenEmptyLocationIsAnAssertion
    golden location "" must reject a non-empty actual location
--- FAIL: TestDiagnosticsGoldenEmptyMessageIsAnAssertion
    golden message "" must reject a non-empty actual message
FAIL
```

还原后 ⇒ `ok`。

**变异 2：把省略也当作期望空**（候选 A 语义，`want == nil ⇒ return got == ""`）⇒ **测试必须红**

```
--- FAIL: TestDiagnosticsGoldenEmptyMessageIsAnAssertion
--- FAIL: TestDiagnosticsGoldenOmittedFieldsAssertNothing（panic: nil 解引用）
```

⚠️ 附带发现：候选 A 语义在现有错误消息路径上会**空指针 panic**（`*expected[i].Message`
在 nil 时解引用）——若日后有人采纳 A，必须同时处理错误格式化。

### 判据自证

| 判据 | 本次如何满足 |
|---|---|
| **「塞垃圾」的形态决定它能证明什么** | 夹具用**合法但错**的值（`"a legal but different message"`），不是无法解析的垃圾。解析失败只证明字段被**读**；合法错值才证明被**比较**。 |
| **测试夹具必须让「偷懒实现」失败** | 夹具的`"message": ""` 是**显式空串**（非省略）。偷懒实现（`!= ""` 守卫）会跳过 ⇒ 变异 1 已证明其**变红**。若夹具改用省略，弱比较与严格比较**都通过** ⇒ 测试是假的——已避开。 |
| **走真实路径** | 测试直接调用 `compareDiagnosticsFile`（真实比较函数），喂**真实 JSON 文件**（写入 temp 目录、由 `os.ReadFile`+`json.Unmarshal` 解析），非手搓结构体绕过解析层。同时硬闸门 `scc conformance` 走完整 50/50 真实编译路径。 |
| **计数断言按名钉住全部** | 空数组用例双向断言：非空实际**必须红**、空实际**必须绿**，防止把计数守卫改坏或改成永真。 |

## 8. 硬闸门（逐项实测）

| 闸门 | 结果 |
|---|---|
| `go build -o /tmp/scc-diag ./cmd/scc` |✅ OK |
| `/tmp/scc-diag conformance` | ✅ **50/50**，exit **0**（`checks: 50`，✓ 计50，无✗） |
| `/tmp/scc-diag conformance --extension presentation.x6` | ✅ **77/77**，exit **0**（`checks: 77`，✓ 计 77） |
| `go test ./...` | ✅ exit **0**，14 个包全ok |
| `go vet ./internal/...` | ✅ exit **0** |
| `gofmt -l internal/conformance/` | ✅ 空（改前已核实该目录干净；仅对我改过的文件执行 `gofmt`，其中新测试文件曾因缺尾换行被flag，已 `-w` 修正） |

## 9. 发现（范围外，未处置）

1. ⚠️ **45/45 条 message 零断言**（第 4 节）。补齐需要为每个样例写入期望文本，
   属**新增金样本内容**，超出「收紧比较器」范围。建议后续单独任务处理。
2. ⚠️ **`gotLoc="$"`（文档根指针）出现在 3 处**：duplicate-transition /
   invalid-lifecycle / permission-deny。这些诊断缺少字段级定位，
   而 `traceability_test.go:93 TestLocatableDiagnosticsHaveSourceRef` 只在
   `Location != ""` 时检查 `Source`，故 `$` 可通过。属**定位粒度缺陷**，
   不在 `internal/conformance/` 可修范围。
3. ⚠️ **同文件内两种金样本强度不一致**：`compareYAMLFile` 严格全等 vs
   `compareDiagnosticsFile` 宽松。收敛方式由团队定，本次仅统一 diagnostics 侧。
4. ⚠️ 简报提到工作区有在途改动 `internal/conformance/zz_probe_test.go`——
   **实测该文件不存在**（`ls` 与 `grep` 均无结果）。我的临时探针已用不同文件名
   并在提交前删除。

## 10. 未完成项

1. **45 条 message 与 12 处 location 仍未被钉住**。本次只修好表达能力
   （「期望空」现在可表达且被强制），**没有**把既有金样本补全为全字段断言。
2. 未统一 `compareYAMLFile` 与 `compareDiagnosticsFile` 的强度。
3. `$` 定位粒度问题未处置。

## 附：改动文件

| 文件 | 改动 |
|---|---|
| `internal/conformance/runner.go` | `expectedDiagnostic` 的 `Message`/`Location` 改 `*string`；新增 `compareOptional`；比较改为 nil 判定；补语义注释 |
| `internal/conformance/diagnostics_golden_test.go` | 新增，5 个用例 |

**未改动**：任何 `conformance/**/expected/diagnostics.json`、`packages/sra-laravel/**`。