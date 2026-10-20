# 能力审计 · impl-18 closeout（CAP 双向诊断闸门）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-7 / impl-18（CAP 闸门，族滚动第二站）
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) 推荐 A；
  `spec/06` §5.3.2 D2/D3/D4、§5.3.4.1 闸门示例、§5.3.1 `CAP` 登记（`CAP-008/009/010` reserved）
- **先例**：[`cap-audit-impl-17-closeout.md`](cap-audit-impl-17-closeout.md)（EXPR 闸门）、
  [`cap-audit-impl-16-closeout.md`](cap-audit-impl-16-closeout.md)（PROC 闸门与空集 `t.Fatal` 守卫）
- **审计输入**：`sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md` CONF-2
  （active 无 raiser 风险——本闸门即其暴露机制）

## 1. 交付

| 项 | 说明 |
|----|------|
| Active 半 | `TestActiveCapabilityCodesHaveARaisingSite`（`status_consumer_test.go:185`） |
| Reserved 半 | `TestReservedCapabilityCodesHaveNoRaisingSite`（`status_consumer_test.go:194`） |
| naming-only allowlist | `capabilityStatusNamingOnly` = `codes.go` + `status_consumer_test.go`（`status_consumer_test.go:43`） |
| 复用 | 两个测试均复用同一对 `assertActiveCodesHaveRaisingSite` / `assertReservedCodesHaveNoRaisingSite`，未复制断言逻辑 |
| D3 语义 | CAP 当日有 3 个 `reserved` 码，Reserved 半**实际执行**（未 skip）；空集改 `t.Fatal`，与 PROC-003 守卫同形 |
| 具体码守卫 | Reserved 半额外断言 `CAP-008/009/010` 仍在 reserved 集内；任一被 flip 而不更新本闸门即报错（防止集合静默缩小） |

## 2. CAP 码数

| 项 | 值 |
|----|----|
| `NamespaceCapability` 码总数 | **24**（`CAP-001`…`CAP-024`） |
| `active` | **21** |
| `reserved` | **3**：`CAP-008`、`CAP-009`、`CAP-010` |
| 码表 flip | **无**（Active 半全部有抛出点；Reserved 半零站点；`codes.go` 未改） |

Active 码的首个非注释生产站点（闸门扫描所见，非 exhaust）：

| Code | 首个站点 |
|------|----------|
| `CAP-001` | `internal/bir/actions.go:79` |
| `CAP-002` | `internal/bir/actions.go:181` |
| `CAP-003` | `internal/bir/actions.go:90` |
| `CAP-004` | `internal/bir/actions.go:83` |
| `CAP-005` | `internal/bir/actions.go:110` |
| `CAP-006` | `internal/bir/actions.go:127` |
| `CAP-007` | `internal/pass/actions.go:113` |
| `CAP-011` | `internal/bir/capabilities.go:63` |
| `CAP-012` | `internal/bir/capabilities.go:97` |
| `CAP-013` | `internal/bir/capabilities.go:67` |
| `CAP-014` | `internal/bir/capabilities.go:127` |
| `CAP-015` | `internal/pattern/importexport.go:145` |
| `CAP-016` | `internal/pattern/importexport.go:151` |
| `CAP-017` | `internal/bir/capabilities.go:59` |
| `CAP-018` | `internal/pass/contract.go:233` |
| `CAP-019` | `internal/bir/actions.go:101` |
| `CAP-020` | `internal/bir/capabilities.go:132` |
| `CAP-021` | `internal/bir/capabilities.go:72` |
| `CAP-022` | `internal/lower/export.go:134` |
| `CAP-023` | `internal/bir/actions.go:168` |
| `CAP-024` | `internal/bir/actions.go:222` |

Reserved 侧：`CAP-008/009/010` 在 Go 字符串字面量中零站点。`CAP-008` 仅有两处**行注释**
（`internal/bir/actions.go:12/198` 说明“constructed away”），扫描器只认字符串字面量，
不构成抛出点，符合 D3。`CAP-009/010` 无任何 Go 命中。

## 3. 验证

```bash
go test ./internal/diagnostic/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	1.129s
```

五族双向闸门（PRES 闸门在 `analysis_codes_test.go`，不在此列）：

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
=== RUN   TestActiveCapabilityCodesHaveARaisingSite
--- PASS: TestActiveCapabilityCodesHaveARaisingSite (0.06s)
=== RUN   TestReservedCapabilityCodesHaveNoRaisingSite
--- PASS: TestReservedCapabilityCodesHaveNoRaisingSite (0.06s)
PASS
```

## 4. 文档

| 文件 | 改动 |
|------|------|
| `spec/06` §5.3.2 Informative | 闸门现状增 `CAP`，与 `PAT`、`KERN`、`PROC`、`EXPR`、`PRES` 并列 |
| `spec/06` §5.3.4.1 | 闸门示例改为「PAT、KERN、PROC、EXPR、CAP 与 PRES」；CAP 与 EXPR/KERN/PROC 同指 `status_consumer_test.go`，PRES 仍指 `analysis_codes_test.go` |
| DECISION 表 GAP-INFRA-7 | 行内事实列改为「PAT/KERN/PROC/EXPR/CAP 已双向；下一 ACT/I18N」；行下增脚注「CAP 双向闸门已收口（impl-18）」，下一族写明 **ACT**；「下一实现批」与「已收口」清单同步 |

## 5. 残余（未在本单处理）

1. **scanner 含测试文件**（CONF-INFRA-6 已知 false-negative 风险，与 PAT/KERN/PROC/EXPR/PRES 一致）：
   本单保持同形，不收紧扫描范围。实测 CAP 的 21 个 active 码均有非注释生产站点，
   当前不依赖测试文件兜底。
2. **CONF-INFRA-2 的 18 个 PAT 码**与本族无关，未在本单复核；其处置仍归 PAT 族。
3. **族滚动未完成**：`ACT`、`I18N` 仍只有字面量登记闸门；按 GAP-INFRA-7 推荐 A，
   **下一族为 ACT**（impl-19）。

## 6. 边界遵守

未 regen golden · 未跑全量 `targets.x6` · 未 commit · 未写 `.workbuddy/memory/**` ·
未改 `codes.go`（无 flip）· 本单未处理 ACT/I18N/WIRE。
改动的非 `.go` 文件仅 `spec/06`、DECISION 报告与本 closeout。
