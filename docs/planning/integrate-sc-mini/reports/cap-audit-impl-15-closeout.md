# 能力审计 · impl-15 closeout（KERN 双向诊断闸门）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-3 / impl-15（M 面，KERN 闸门）
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) 推荐 A；
  `spec/06` §5.3.2 D4（SHOULD）与 §5.3.4.1 闸门示例
- **先例**：[`cap-audit-impl-9-closeout.md`](cap-audit-impl-9-closeout.md)（PAT 双向闸门）

## 1. 交付

| 项 | 说明 |
|----|------|
| 共享 helper | `internal/diagnostic/status_consumer_test.go` — `patternCodesByStatus` 泛化为 `codesByStatus(ns, status)`，PAT 两处调用改用 `diagnostic.NamespacePattern`；行为不变 |
| Active 半 | `TestActiveKernelCodesHaveARaisingSite`（`status_consumer_test.go:106`） |
| Reserved 半 | `TestReservedKernelCodesHaveNoRaisingSite`（`status_consumer_test.go:114`） |
| naming-only allowlist | `kernelStatusNamingOnly` = `codes.go` + `status_consumer_test.go`（与 PAT 同） |
| 复用 | 两个测试均复用 PAT 同一对 `assertActiveCodesHaveRaisingSite` / `assertReservedCodesHaveNoRaisingSite`，未复制断言逻辑 |

## 2. KERN 码数

| 项 | 值 |
|----|----|
| `NamespaceKernel` 码总数 | **16** |
| `active` | **16**（KERN-001…012、KERN-013、KERN-014、KERN-017、KERN-REL-001） |
| `reserved` | **0** |
| 码表 flip | **无**（无「active 无 raiser」的码，未开新号；`codes.go` 未改） |

`reserved` 半今日无检查对象，按任务要求以显式 `t.Skip` 说明，**不是** vacuous pass：

```
status_consumer_test.go:117: no Reserved KERN codes: every KERN code is Active today (nothing for D3 to check)
--- SKIP: TestReservedKernelCodesHaveNoRaisingSite (0.00s)
```

一旦有 KERN 码翻为 `reserved`，该测试自动进入 D3 检查。

## 3. 验证

```bash
go test ./internal/diagnostic/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.984s
```

四道状态闸门逐一：

```
=== RUN   TestActivePatternCodesHaveARaisingSite
--- PASS: TestActivePatternCodesHaveARaisingSite (0.09s)
=== RUN   TestReservedPatternCodesHaveNoRaisingSite
--- PASS: TestReservedPatternCodesHaveNoRaisingSite (0.06s)
=== RUN   TestActiveKernelCodesHaveARaisingSite
--- PASS: TestActiveKernelCodesHaveARaisingSite (0.06s)
=== RUN   TestReservedKernelCodesHaveNoRaisingSite
    status_consumer_test.go:117: no Reserved KERN codes: every KERN code is Active today (nothing for D3 to check)
--- SKIP: TestReservedKernelCodesHaveNoRaisingSite (0.00s)
PASS
```

## 4. 文档

| 文件 | 改动 |
|------|------|
| `spec/06` §5.3.4.1 | 闸门示例改为「PAT、KERN 与 PRES」：PAT 与 KERN 指 `status_consumer_test.go`，PRES 仍指 `analysis_codes_test.go` |
| `spec/06` §5.3.2 Informative | 现状句由「`PAT` 与 `PRES` 已有…`KERN` / `PROC` 等族 SHOULD 补」改为「`PAT`、`KERN` 与 `PRES` 已有…`PROC` 等族 SHOULD 补」（否则与新落地的闸门直接矛盾） |
| DECISION 表 GAP-INFRA-3 | 行下补脚注「KERN 双向闸门已收口（PROC 另批）」；事实列与「下一实现批」同步 |

## 5. 残余（未在本单处理）

1. **KERN-012 的结构化载体缺口仍在。** 闸门判据是「存在非 naming-only 的 Go 字符串字面量站点」，
   KERN-012 的唯一生产站点是 `internal/lower/reporting.go` 的 `fmt.Errorf("… (KERN-012)")` 文本，
   不是 §5.1 结构化诊断。故本闸门**机械通过**，但 D2 要求的「经结构化诊断载体发布」未满足。
   这正是审计 GAP-KERN-TYPES-6 的记录项；处置（补 `spec/02` §5 行，或按 D5 翻 `reserved` 并注明
   原因）属码表/规范决策，本单不动。
2. **scanner 含测试文件**（CONF-INFRA-6 已知 false-negative 风险，与 PAT/PRES 一致）：测试里的
   字面量也算站点。本单不收紧扫描范围，以免与 PRES 闸门不同形。
3. **PROC 闸门未做**，留给 impl-16。

## 6. 边界遵守

未 regen golden · 未跑全量 `targets.x6` · 未 commit · 未写 `.workbuddy/memory/**` ·
未改 `templates/*/target.yaml` `cel_types` · 未扩 PROC 闸门。改动的非 `.go` 文件仅
`spec/06` 与 DECISION 报告。
