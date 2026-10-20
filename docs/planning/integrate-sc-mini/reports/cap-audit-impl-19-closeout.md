# 能力审计 · impl-19 closeout（ACT 双向诊断闸门）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-7 / impl-19（ACT 闸门，族滚动第三站）
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) 推荐 A；
  `spec/06` §5.3.2 D2/D3/D4、§5.3.4.1 闸门示例、§5.3.1 族登记（`ACT` 2 active / 0 reserved）
- **先例**：[`cap-audit-impl-18-closeout.md`](cap-audit-impl-18-closeout.md)（CAP 闸门）、
  [`cap-audit-impl-17-closeout.md`](cap-audit-impl-17-closeout.md)（EXPR 的显式 skip 形态）

## 1. 交付

| 项 | 说明 |
|----|------|
| Active 半 | `TestActiveActionCodesHaveARaisingSite`（`status_consumer_test.go:217`） |
| Reserved 半 | `TestReservedActionCodesHaveNoRaisingSite`（`status_consumer_test.go:225`） |
| naming-only allowlist | `actionStatusNamingOnly` = `codes.go` + `status_consumer_test.go`（`status_consumer_test.go:51`） |
| 复用 | 两个测试均复用同一对 `assertActiveCodesHaveRaisingSite` / `assertReservedCodesHaveNoRaisingSite`，未复制断言逻辑 |
| D3 语义 | ACT 当日**无** `reserved` 码，Reserved 半按 KERN/EXPR 先例显式 `t.Skip` 并写明理由；不构成 vacuous pass，日后首次出现 reserved 码即自动开始执行 D3 |
| 具体码守卫 | 本族不设（无 reserved 码可锚定），与 KERN/EXPR 同形；不引入空集 `t.Fatal`（那会让「今日无 reserved」变成永久红灯） |

## 2. ACT 码数

| 项 | 值 |
|----|----|
| `NamespaceAction` 码总数 | **2**（`ACT-001`、`ACT-002`） |
| `active` | **2** |
| `reserved` | **0** |
| 码表 flip | **无**（两个 Active 码均有抛出点；`codes.go` 未改） |

Active 码的生产站点（闸门扫描所见，`codes.go` 与测试文件按 allowlist 排除）：

| Code | 生产站点 | 说明 |
|------|----------|------|
| `ACT-001` | `internal/pass/actions.go:106` | `checkActionReferences` 中命令与派生契约 id 冲突 |
| `ACT-002` | `internal/pass/contract.go:195` | 契约推导中非单调合并声明 |

其余命中均为注释或测试：`internal/pass/contract_test.go` 只在用例表里名字面量，
`internal/pass/{actions,expand,contract}.go` 的其余命中是行注释；这些都不被扫描器计为抛出点，
也不影响判定，因为上面的生产站点已经满足 D2。

## 3. 验证

```bash
go test ./internal/diagnostic/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	1.241s
```

六族双向闸门（PRES 闸门在 `analysis_codes_test.go`，不在此列）：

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
=== RUN   TestActiveActionCodesHaveARaisingSite
--- PASS: TestActiveActionCodesHaveARaisingSite (0.06s)
=== RUN   TestReservedActionCodesHaveNoRaisingSite
    status_consumer_test.go:228: no Reserved ACT codes: every ACT code is Active today (nothing for D3 to check)
--- SKIP: TestReservedActionCodesHaveNoRaisingSite (0.00s)
PASS
```

## 4. 文档

| 文件 | 改动 |
|------|------|
| `spec/06` §5.3.2 Informative | 闸门现状增 `ACT`，与 `PAT`、`KERN`、`PROC`、`EXPR`、`CAP`、`PRES` 并列 |
| `spec/06` §5.3.4.1 | 闸门示例改为「PAT、KERN、PROC、EXPR、CAP、ACT 与 PRES」；ACT 与其余五族同指 `status_consumer_test.go`，PRES 仍指 `analysis_codes_test.go` |
| DECISION 表 GAP-INFRA-7 | 行内事实列改为「PAT/KERN/PROC/EXPR/CAP/ACT 已双向；下一 I18N」；行下增脚注「ACT 双向闸门已收口（impl-19）」，下一族写明 **I18N**；「下一实现批」与「已收口」清单同步 |

## 5. 残余（未在本单处理）

1. **scanner 含测试文件**（CONF-INFRA-6 已知 false-negative 风险，与其余五族一致）：
   本单保持同形，不收紧扫描范围。实测 ACT 两个 active 码均有非注释生产站点，
   当前不依赖测试文件兜底。
2. **ACT 号位语义边界**：`ACT-*` 只承载 Action Contract 合并冲突（D-code-3）；
   历史 sc-mini 的 `ACT-001..010` 结构码已由 `CAP-001..010` 承接并在 `codes.go`
   注释中记录。本单不新增 ACT 码位，也不改 §5.3.1 的 2/0 计数。
3. **族滚动未完成**：`I18N` 仍只有字面量登记闸门；按 GAP-INFRA-7 推荐 A，
   **下一族为 I18N**（impl-20）。`WIRE` / `PRES` 全族本单未动。

## 6. 边界遵守

未 regen golden · 未跑全量 `targets.x6` · 未 commit · 未写 `.workbuddy/memory/**` ·
未改 `codes.go`（无 flip）· 本单未处理 I18N/WIRE/PRES。
改动的非 `.go` 文件仅 `spec/06`、DECISION 报告与本 closeout。
