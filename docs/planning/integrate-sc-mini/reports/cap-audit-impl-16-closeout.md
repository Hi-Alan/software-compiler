# 能力审计 · impl-16 closeout（PROC 双向诊断闸门）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-3 / impl-16（M 面，PROC 闸门）
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) 推荐 A；
  `spec/06` §5.3.2 D2/D3/D4、§5.3.4.1 闸门示例、§5.3.5 PROC 码表
- **先例**：[`cap-audit-impl-15-closeout.md`](cap-audit-impl-15-closeout.md)（KERN 闸门）、
  [`cap-audit-impl-9-closeout.md`](cap-audit-impl-9-closeout.md)（PAT 闸门）

## 1. 交付

| 项 | 说明 |
|----|------|
| Active 半 | `TestActiveProcessingCodesHaveARaisingSite`（`status_consumer_test.go:132`） |
| Reserved 半 | `TestReservedProcessingCodesHaveNoRaisingSite`（`status_consumer_test.go:141`） |
| naming-only allowlist | `processingStatusNamingOnly` = `codes.go` + `status_consumer_test.go`（与 PAT/KERN 同） |
| 复用 | 两个测试均复用同一对 `assertActiveCodesHaveRaisingSite` / `assertReservedCodesHaveNoRaisingSite`，未复制断言逻辑 |
| D3 实际执行 | `PROC-003` 今日为 `reserved`，Reserved 半进入扫描并 PASS；空集守卫为 `t.Fatal`（不是 `t.Skip`），避免闸门在状态被误翻后静默失效 |

## 2. PROC 码数

| 项 | 值 |
|----|----|
| `NamespaceProcessing` 码总数 | **5** |
| `active` | **4**：`PROC-001`、`PROC-002`、`PROC-004`、`PROC-005` |
| `reserved` | **1**：`PROC-003` |
| 码表 flip | **无**（Active 半全部有抛出点；`PROC-003` 保持 `reserved`，未开新号；`codes.go` 未改） |

Active 码的生产抛出点（闸门扫描所见，非 exhaust）：

| Code | 站点 |
|------|------|
| `PROC-001` | `internal/bir/validate.go`、`internal/bir/field_types.go`、`internal/bir/locales.go` |
| `PROC-002` | `internal/compile/compile.go:583` |
| `PROC-004` | `internal/bir/load.go:97`、`internal/i18n/i18n.go:259`、`internal/analytics/load.go:50/54` |
| `PROC-005` | `internal/i18n/i18n.go:236` |

`PROC-003` 的保留理由不变（[`cap-audit-impl-2-closeout.md`](cap-audit-impl-2-closeout.md)）：
Normalize 没有 warning 申报通道；本单**未**将其 flip 为 `active`。

## 3. 验证

```bash
go test ./internal/diagnostic/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.718s
```

四道族闸门（含 KERN 的既有 skip 语义）：

```
=== RUN   TestActivePatternCodesHaveARaisingSite
--- PASS: TestActivePatternCodesHaveARaisingSite (0.09s)
=== RUN   TestReservedPatternCodesHaveNoRaisingSite
--- PASS: TestReservedPatternCodesHaveNoRaisingSite (0.06s)
=== RUN   TestActiveKernelCodesHaveARaisingSite
--- PASS: TestActiveKernelCodesHaveARaisingSite (0.06s)
=== RUN   TestReservedKernelCodesHaveNoRaisingSite
    status_consumer_test.go:125: no Reserved KERN codes: every KERN code is Active today (nothing for D3 to check)
--- SKIP: TestReservedKernelCodesHaveNoRaisingSite (0.00s)
=== RUN   TestActiveProcessingCodesHaveARaisingSite
--- PASS: TestActiveProcessingCodesHaveARaisingSite (0.06s)
=== RUN   TestReservedProcessingCodesHaveNoRaisingSite
--- PASS: TestReservedProcessingCodesHaveNoRaisingSite (0.06s)
PASS
```

## 4. 文档

| 文件 | 改动 |
|------|------|
| `spec/06` §5.3.2 Informative | 闸门现状改为 `PAT`、`KERN`、`PROC` 与 `PRES` 已有；删除「`PROC` 等族 SHOULD 补」，改为「其余码族 SHOULD 补」 |
| `spec/06` §5.3.4.1 | 闸门示例改为「PAT、KERN、PROC 与 PRES」；PAT/KERN/PROC 指 `status_consumer_test.go`，PRES 仍指 `analysis_codes_test.go` |
| `spec/06` §5.3.1 | PROC 计数由 `5 / —` 勘误为 `4 / 1`（impl-2 翻 `reserved` 时漏更），reserved 码位表补 `PROC-003` |
| DECISION 表 GAP-INFRA-3 | 行下脚注改为「KERN+PROC 双向闸门已收口（impl-15/16）」；事实列同步；「下一实现批」指向 GAP-INFRA-7 或 GAP-INFRA-2 |

## 5. 残余（未在本单处理）

1. **`PROC-002` 的 token 回退路径**：`internal/compile/compile.go:583` 先以 `PROC-002` 为默认，
   再用正则从 `err.Error()` 中提取 `(CODE)`。这满足本闸门的「字面量站点」判据，但提取路径依赖
   message 文本 token，与 PAT-SRCH-002 / `spec/06` §5.3.4 S4 的收敛方向不完全一致。是否收敛属
   编译管线改造，本单不动。
2. **scanner 含测试文件**（CONF-INFRA-6 已知 false-negative 风险，与 PAT/KERN/PRES 一致）：
   他包测试里的字面量也算站点。本单不收紧扫描范围，保持四族同形。
3. **其余码族无闸门**：`EXPR`、`CAP`、`ACT`、`I18N` 仍只有字面量登记闸门，按 §5.3.2 D4 的
   SHOULD 留待后续批次（GAP-INFRA-7 为候选）。

## 6. 边界遵守

未 regen golden · 未跑全量 `targets.x6` · 未 commit · 未写 `.workbuddy/memory/**` ·
未改 `templates/*/target.yaml` `cel_types` · 未将 `PROC-003` flip 为 `active`。
改动的非 `.go` 文件仅 `spec/06`、DECISION 报告与本 closeout。
