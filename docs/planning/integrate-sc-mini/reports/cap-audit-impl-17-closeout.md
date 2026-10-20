# 能力审计 · impl-17 closeout（EXPR 双向诊断闸门）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-7 / impl-17（EXPR 闸门，族滚动第一站）
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) 推荐 A；
  `spec/06` §5.3.2 D2/D3/D4、§5.3.4.1 闸门示例、§5.3.1 EXPR 登记
- **先例**：[`cap-audit-impl-16-closeout.md`](cap-audit-impl-16-closeout.md)（PROC 闸门）、
  [`cap-audit-impl-15-closeout.md`](cap-audit-impl-15-closeout.md)（KERN 闸门）

## 1. 交付

| 项 | 说明 |
|----|------|
| Active 半 | `TestActiveExpressionCodesHaveARaisingSite`（`status_consumer_test.go:159`） |
| Reserved 半 | `TestReservedExpressionCodesHaveNoRaisingSite`（`status_consumer_test.go:167`） |
| naming-only allowlist | `expressionStatusNamingOnly` = `codes.go` + `status_consumer_test.go`（与 PAT/KERN/PROC 同） |
| 复用 | 两个测试均复用同一对 `assertActiveCodesHaveRaisingSite` / `assertReservedCodesHaveNoRaisingSite`，未复制断言逻辑 |
| D3 语义 | EXPR 当日无 `reserved` 码，Reserved 半按 KERN 先例以显式理由 `t.Skip`；空集不是静默通过，一旦登记首个 reserved EXPR 码即自动进入扫描 |

## 2. EXPR 码数

| 项 | 值 |
|----|----|
| `NamespaceExpression` 码总数 | **4** |
| `active` | **4**：`EXPR-TYPE-001`、`EXPR-REF-001`、`EXPR-PROJ-001`、`EXPR-PROJ-002` |
| `reserved` | **0** |
| 码表 flip | **无**（Active 半全部有抛出点；`codes.go` 未改） |

Active 码的生产抛出点（闸门扫描所见，非 exhaust）：

| Code | 站点 |
|------|------|
| `EXPR-TYPE-001` | `internal/bir/validate.go:653/787`、`internal/expression/expression.go:78/85/93` |
| `EXPR-REF-001` | `internal/expression/expression.go:87`（依 cel-go 报错措辞分类为 undeclared reference） |
| `EXPR-PROJ-001` | `internal/pattern/reporting.go:345`、`internal/lower/reporting.go:176` |
| `EXPR-PROJ-002` | `internal/bir/validate.go:747`、`internal/presentation/interact.go:214`、`internal/projection/wire/actions.go:240` |

说明：`EXPR-PROJ-001` 的站点以 message 文本携带码形 token，与 PROC-002 属同一类已知残余；
本闸门判据为「Go 字符串字面量站点」，故通过。收敛方向仍是 §5.3.4 S4（结构化载体），
属编译管线改造，本单不动。

## 3. 验证

```bash
go test ./internal/diagnostic/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.789s
```

六族闸门（含 KERN/EXPR 的既有 skip 语义）：

```
=== RUN   TestActivePatternCodesHaveARaisingSite
--- PASS: TestActivePatternCodesHaveARaisingSite (0.06s)
=== RUN   TestReservedPatternCodesHaveNoRaisingSite
--- PASS: TestReservedPatternCodesHaveNoRaisingSite (0.06s)
=== RUN   TestActiveKernelCodesHaveARaisingSite
--- PASS: TestActiveKernelCodesHaveARaisingSite (0.06s)
=== RUN   TestReservedKernelCodesHaveNoRaisingSite
--- SKIP: TestReservedKernelCodesHaveNoRaisingSite (0.00s)
=== RUN   TestActiveProcessingCodesHaveARaisingSite
--- PASS: TestActiveProcessingCodesHaveARaisingSite (0.06s)
=== RUN   TestReservedProcessingCodesHaveNoRaisingSite
--- PASS: TestReservedProcessingCodesHaveNoRaisingSite (0.06s)
=== RUN   TestActiveExpressionCodesHaveARaisingSite
--- PASS: TestActiveExpressionCodesHaveARaisingSite (0.06s)
=== RUN   TestReservedExpressionCodesHaveNoRaisingSite
--- SKIP: TestReservedExpressionCodesHaveNoRaisingSite (0.00s)
PASS
```

## 4. 文档

| 文件 | 改动 |
|------|------|
| `spec/06` §5.3.2 Informative | 闸门现状增 `EXPR`，与 `PAT`、`KERN`、`PROC`、`PRES` 并列 |
| `spec/06` §5.3.4.1 | 闸门示例改为「PAT、KERN、PROC、EXPR 与 PRES」；EXPR 指向 `status_consumer_test.go`，PRES 仍指 `analysis_codes_test.go` |
| DECISION 表 GAP-INFRA-7 | 行下增脚注「EXPR 双向闸门已收口（impl-17）」，下一族写明 **CAP**；事实列与「下一实现批」同步 |

## 5. 残余（未在本单处理）

1. **`EXPR-PROJ-001` 的文本通道**：`internal/pattern/reporting.go:345` 与 `internal/lower/reporting.go:176`
   以 message 文本携带码形 token，与 PROC-002 同类；收敛到结构化诊断属管线改造，见 §5.3.4 S4。
2. **scanner 含测试文件**（CONF-INFRA-6 已知 false-negative 风险，与 PAT/KERN/PROC/PRES 一致）：
   本单保持同形，不收紧扫描范围。
3. **族滚动未完成**：`CAP`、`ACT`、`I18N` 仍只有字面量登记闸门；按 GAP-INFRA-7 推荐 A，
   **下一族为 CAP**（impl-18）。

## 6. 边界遵守

未 regen golden · 未跑全量 `targets.x6` · 未 commit · 未写 `.workbuddy/memory/**` ·
未改 `codes.go`（无 flip）· 本单未处理 CAP/ACT/I18N。
改动的非 `.go` 文件仅 `spec/06`、DECISION 报告与本 closeout。
