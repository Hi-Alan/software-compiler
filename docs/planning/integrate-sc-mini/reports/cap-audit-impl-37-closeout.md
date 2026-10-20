# 能力审计 · impl-37 closeout（CONF-REL-04：validation 伪 CEL → 结构化谓词）

- **日期**：2026-10-19
- **批次**：波次 5 / impl-37（M 面）
- **依据**：`spec/04-expressions.md` §4.3；
  `reports/cap-audit-index-reconciliation-2026-10-19.md` P0 `CONF-REL-04`
- **范围**：只改 validation 生产侧、pending 判定、TIR 消费侧的识别与测试；
  未开新诊断号、未 regen golden、未跑全量 x6、未 commit、未写 memory

## 1. 事实基线（改动前）

| 位置 | 形状 |
|------|------|
| `internal/pattern/validation.go:85` | `has(resource.X) && resource.X is unique` |
| `:114` | `has(resource.X) && !resource.X.matchesRegex("…")` |
| `:126/132` | `(has(resource.A) && has(resource.B)) => condition` |
| `:146` | `has(resource.X) && resource.X in ["a", "b"]` |
| `internal/lower/lower.go:376` | 上述任一族都登记 `validation:legacy-expressions` pending |

伪 CEL 从未过 `expression.Check`，却被 `Endpoint.Constraints` 下游消费；
同一产物又被登记为 pending——这是审计点名的「假执行」样本。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 结构化生产者 | `internal/pattern/validation.go` | `buildExpressionRules` 返回 `([]capir.ExpressionRule, error)`；五类规则统一 `Kind="validation"`、`Expression=""`、语义全在 `Params` |
| 闭集键 | 同上 | `predicate=field_is_unique` + `field`；`field_matches_regex` + `field` + `pattern`；`field_range` + `field` + `min`/`max`（仅声明的界）；`field_enum` + `field` + `values`（逗号分隔）；`cross_field_implication` + `fields`（逗号分隔）+ `condition` |
| 跨字段条件检查 | 同上 | `expression.Check(condition, celFieldTypes(host), TypeBool)`；失败用既有 `PAT-VAL-001` 或 `expression.Error.Code`（`EXPR-TYPE-001` / `EXPR-REF-001`），经 `patternDiagnostic` 返回 |
| pending 判定 | `internal/lower/lower.go` | `hasLegacyValidationExpressions` 只在 `Expression != ""` 时判定；结构化形（空表达式 + `Params["predicate"]`）不再登记 `validation:legacy-expressions` |
| 合并去重 | `internal/pattern/merge.go` | 规则键加入闭集 Params；否则同字段的 unique 与 regex 会因 `(kind, field, expression="")` 相同被折叠 |
| 消费侧识别 | `internal/render/v2/context.go` | `structuredValidationPredicate`（`Kind=validation` ∧ `Expression==""` ∧ `Params["predicate"]≠""`）识别新形并按 §3 处理；`exprView` 不再收到空表达式规则 |
| 作者契约说明 | `patterns/registry/validation.yaml` | 澄清「与 kernel Constraint 等价」是表达力层面；Expand 产出结构化 `Params`，不生成伪 CEL |
| 生产侧测试 | `internal/pattern/validation_structured_test.go` | 五类键形状、无伪 CEL、跨字段类型检查三类失败码 |
| pending 测试 | `internal/lower/validation_legacy_test.go` | 结构化形不 pending；legacy 形仍 pending；判定函数矩阵 |
| 探针同步 | `internal/compile/capabilities_probe_test.go` | 期望 pending 去掉 `validation:legacy-expressions`；CapIR 断言改为 `predicate=field_is_unique` 且 `Expression==""` |

## 3. 消费侧决定：只进 TIR 422 规则，暂不渲染 CEL 字符串

结构化谓词**不**回退为伪 CEL，也不把空 `Expression` 交给渲染器：

- `buildControllerView` 跳过 `structuredValidationPredicate(rule)`。
  理由：Laravel/Cap 模板的 `CelEvaluator::assertConstraint` 接收 CEL 字符串，
  空串会在运行时解析失败；重新拼 `is unique` / `matchesRegex` / `=>` /
  `in [...]` 则违反 `spec/04` §4.3。
- 规则仍完整保留在 `tir.Endpoint.Constraints`（`lower/endpoint.go`
  `expressionRules` 原样复制 `Params`），供后续 target 的 422 渲染器消费。
- 因此本批的诚实边界是：**声明被携带、pending 不再撒谎、但 Laravel/Gin
  仍未执行这些谓词**。目标侧的原生渲染（`Rule::unique`、regex、range、
  enum、跨字段 422）是后续批次，不在本批伪造。

## 4. 验收

```bash
go test ./internal/pattern/... ./internal/lower/... -count=1
# ok github.com/Alan/SoftwareCompiler/internal/pattern
# ok github.com/Alan/SoftwareCompiler/internal/lower

# 追加验证消费侧与探针未破（非本批要求，但改动了这两处）
go test ./internal/compile/... ./internal/render/v2/... -count=1
# ok github.com/Alan/SoftwareCompiler/internal/compile
# ok github.com/Alan/SoftwareCompiler/internal/render/v2
```

生产侧 grep 只剩注释与 legacy 判定字面量，无新伪 CEL 生成：

```bash
rg -n 'is unique|matchesRegex|=>| in \[' internal/pattern/validation.go
# 仅注释
```

未执行：golden regen、全量 x6。

## 5. 残余

1. **目标执行面仍缺**：Laravel / laravel-cap / gin 尚无结构化谓词渲染器；
   `Endpoint.Constraints` 已携带，422 生成是下一批。
2. `validation:legacy-expressions` 通道**保留**：它现在只对真正残留伪 CEL
   的规则（例如旧序列化 CapIR 或手工 BIR）生效，不再是 Pattern 的正常产物。
3. Level 2 CEL 执法闸门仍是 `CONF-KERN-TYPES-6`（`expression.Check` 未禁
   `=>`、`.all`、列表/映射/调用）。本批只保证 Pattern 不再**生产**这些形状，
   不把闸门语义扩到通用表达式。

## 6. 边界遵守

- 未新增诊断号；跨字段失败复用 `PAT-VAL-001` / `EXPR-TYPE-001` /
  `EXPR-REF-001`。
- 未 regen golden、未跑全量 x6、未 commit。
- 未写入 `.workbuddy/memory/**`。
- 改动仅：`internal/pattern/{validation,merge}.go`、
  `internal/lower/lower.go`、`internal/render/v2/context.go`、
  `internal/compile/capabilities_probe_test.go`、两个新测试文件、
  `patterns/registry/validation.yaml`、本 closeout。
