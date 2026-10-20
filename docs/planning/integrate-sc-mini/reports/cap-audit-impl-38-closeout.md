# 能力审计 · impl-38 closeout（CONF-KERN-TYPES-6：L2-EXPR-001 执法闸门）

- **日期**：2026-10-19
- **批次**：波次 5 / impl-38（M 面）
- **依据**：`spec/level-2-profile.md` L2-EXPR-001；
  `spec/04-expressions.md` EXPR-PROJ-001、§4.3；
  `reports/cap-audit-index-reconciliation-2026-10-19.md` P0 `CONF-KERN-TYPES-6`
- **范围**：只收口 `internal/expression.Check` 的投影闸门与其测试；
  未改 validation pattern 本体、未放宽 L2-EXPR-001 文本、未开新诊断号、
  未 regen golden、未跑全量 x6、未 commit、未写 memory

## 1. 事实基线（改动前）

`expression.Check` 只做 CEL 类型检查：`env.Compile` 成功后仅比较结果类型。
因此能通过类型检查、但属于 L2-EXPR-001 禁式的构造会被放行，例如：

| 源串 | 旧行为 |
|------|--------|
| `status in ["draft", "issued"]` | 通过（`in` + 列表字面量） |
| `["a", "b"].all(x, x != "")` | 通过（列表 + 宏展开为 comprehension） |
| `{"a": 1} == {"a": 1}` | 通过（映射字面量） |
| `flag ? qty > 0 : qty < 0` | 通过（条件运算符，不在允许集） |
| `code.size()` / `code.startsWith("SO")` | 通过（成员调用） |

伪 validation 旧串（`=>`、` is unique`、`.matchesRegex`、` in [`）在
Pattern 侧已由 impl-37 停止生产，但 `Check` 本身没有闸门，手工 BIR 或旧
CapIR 仍可回灌。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 投影闸门 | `internal/expression/expression.go:93` | 类型检查成功且结果为已知类型后、结果类型比较前，调用 `checkPortableProjection` |
| 禁式判定 | `expression.go:144` `checkPortableProjection` | 遍历 checked AST，命中即返回 `*expression.Error{Code:"EXPR-PROJ-001"}` |
| 节点规则 | `expression.go:163` `firstForbiddenConstruct` | `Select`（成员遍历）、`List`/`Map`/`Struct` 字面量、`Comprehension`（宏）、成员调用、非允许运算符一律拒绝 |
| 运算符闭集 | `expression.go:108` `portableOperators` | 仅 `!`、`&&`、`||`、比较、整数 `+ - * / %`（含一元负号 `-_`） |
| 报错措辞 | `expression.go:126` `operatorNames` | `in`/`?:`/`index` 等以作者语法呈现，不泄漏 cel-go 的 `@in` 内部拼写 |

### 2.1 判定顺序

1. `env.Compile` 失败 → 保持既有 `EXPR-TYPE-001` / `EXPR-REF-001`，
   并沿用 `describeCompileIssue` 的措辞脱敏。
2. 编译成功 → 投影闸门；禁式返回 `EXPR-PROJ-001`。
3. 闸门通过 → 结果类型比较，失败仍为 `EXPR-TYPE-001`。

这一顺序使 `name.foo`（标量上做字段选择）继续得到更具体的
`EXPR-TYPE-001`，而 `name.matchesRegex("…")` 因函数未声明继续得到
`EXPR-REF-001`；两者都被拒绝，只是错误码由更早、更具体的判定给出。
类型检查通过但不可投影的构造（列表/映射/宏/条件/`in`）才是本闸门的
`EXPR-PROJ-001` 命中面。

## 3. 测试

| 用例 | 断言 |
|------|------|
| `TestCheckRejectsPseudoValidationExpressions` | `=>`、`.matchesRegex`、` is unique`、` in [`、`.all(`、`.exists(` 六类旧串 MUST 失败 |
| `TestCheckReportsForbiddenConstructsAsProjectionErrors` | `in`+列表、`all`/`exists` 宏、映射字面量、条件运算符、动态值成员遍历 → `EXPR-PROJ-001` |
| `TestCheckAcceptsPortableSubset` | `qty > 0` 及 `! && || / 比较 / + - * / % / 一元负号 / 字面量` MUST 通过 |
| 既有用例 | 类型不符、未知引用、诊断措辞与错误码分类全部保持原样 |

## 4. 验收

```bash
go test ./internal/expression/... -count=1
# ok github.com/Alan/SoftwareCompiler/internal/expression

# 改动 Check 语义后受影响的调用方回归（非本批要求，但同批验证）
go test ./internal/pass/... ./internal/bir/... -count=1
go test ./internal/pattern/... ./internal/projection/... ./internal/compile/... ./internal/lower/... -count=1
# 全部 ok
```

回归时发现两处测试夹具使用了非 L2 CEL（`internal/pass/contract_test.go`）：
`computed: "code.size()"` 与 `precondition expression: 'code.startsWith("SO")'`。
两处夹具的目的分别是「computed 字段不进写投影」和「CEL 形 precondition 被
携带」，与字符串函数语义无关，已改用可移植表达式（`"0"`、`code != ""`）。

## 5. 残余

1. 闸门是**构造级**的：`+` 等算术运算符由 CEL 重载选择，字符串拼接
   （`name + name`）仍是同一个 `_+_` 节点，未被单独判为非整数运算。
2. `internal/pass` 外若有手工 CapIR / 旧 golden 依赖禁式表达式，会在
   `expression.Check` 处显式失败——这是预期行为，不是静默降级。
3. `go test ./internal/...` 仅 `internal/conformance` 失败：
   `TestAnalyticsArtifactRunnerPassesItsOwnGoldens` 的 3 个 median artifact
   仍含 `COALESCE(..., 0)`，是 batch3 改 median 后未 regen golden 的既有
   偏差（CONF-RPT-02），与 impl-38 无关；本批未 regen。
4. 全量 x6 未执行。

## 6. 边界遵守

- 未放宽 L2-EXPR-001 文本，未新增诊断号（复用 `EXPR-PROJ-001`）。
- 未改 `internal/pattern/validation.go` 本体。
- 未 commit、未写 memory、未 regen golden、未跑全量 x6。
- 改动仅：`internal/expression/expression.go`、
  `internal/expression/expression_test.go`、`internal/pass/contract_test.go`、
  本 closeout 与对账文档的 `CONF-KERN-TYPES-6` 行。
