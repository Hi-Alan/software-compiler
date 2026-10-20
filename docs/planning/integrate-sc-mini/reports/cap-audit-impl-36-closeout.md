# 能力审计 · impl-36 closeout（GAP-INFRA-7 残余：WIRE + PRES 全族 status 双向闸门）

- **日期**：2026-10-19
- **批次**：波次 4 / impl-36（WIRE + PRES status 闸门，M 面）
- **依据**：[`tasks/capability-audit-wave4.md`](../tasks/capability-audit-wave4.md) 第 36 行；
  `spec/06-processing-and-diagnostics.md` §5.3.2 D4 / §5.3.4.1（informative 闸门列表）
- **范围**：只补诊断状态闸门与 spec Informative 现状描述；未改码表状态、未 regen golden、未跑全量 x6、未 commit、未写 memory

## 1. 事实基线（改动前）

| 码族 | Active | Reserved | 证据 |
|------|--------|----------|------|
| `WIRE` | 2：`WIRE-001`、`WIRE-007` | 1：`WIRE-014` | `internal/diagnostic/codes.go:428,539,548` |
| `PRES`（全族，含 `PRES-PROJ-*`） | 50 | 4：`PRES-040`、`PRES-PROJ-005`、`PRES-PROJ-006`、`PRES-PROJ-007` | `internal/diagnostic/codes.go:282-452` |

改动前 `status_consumer_test.go` 已覆盖 PAT / KERN / PROC / EXPR / CAP / ACT / I18N；
`analysis_codes_test.go` 只覆盖 PRES 分析轨（`PRES-033..047/061..066`）与 `WIRE-014` 的
Reserved 半，WIRE 与 PRES 非分析码没有族级双向闸门。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 四个族级测试 | `internal/diagnostic/status_consumer_test.go` | `TestActiveWireCodesHaveARaisingSite` / `TestReservedWireCodesHaveNoRaisingSite`；`TestActivePresentationCodesHaveARaisingSite` / `TestReservedPresentationCodesHaveNoRaisingSite`。复用 `codesByStatus` 与两个 `assert*` 助手 |
| WIRE allowlist | 同上 | `codes.go` + `status_consumer_test.go` + `analysis_codes_test.go`。第三项是 `const wire014` 的命名点（PRES mapping-table lockstep 用它），不是抛出点 |
| PRES allowlist | 同上 | 同 PAT：`codes.go` + `status_consumer_test.go` |
| 分析轨 reserved 闸门对接 | `internal/diagnostic/analysis_codes_test.go` | 把 `status_consumer_test.go` 加入 reserved 站的排除列表：该文件在 pinned 期望列表里命名 `WIRE-014` / `PRES-040`，不是抛出点 |
| spec Informative | `spec/06-processing-and-diagnostics.md` §5.3.2、§5.3.4.1 | 闸门现状改为 `PAT/KERN/PROC/EXPR/CAP/ACT/I18N/WIRE/PRES（全族）` 均已双向；PRES 分析码另记 mapping-table lockstep |

## 3. Reserved 半：实际执行 D3，不是 vacuous skip

两个族当天都有 Reserved 码，因此测试走断言分支而非 `t.Skip`：

- `WIRE-014`：Reserved，除 `codes.go`、`analysis_codes_test.go` 与 `status_consumer_test.go`
  的命名点外，全树无抛出点。
- `PRES-040`、`PRES-PROJ-005/006/007`：Reserved，只在 `codes.go` 与
  `status_consumer_test.go` 的 pinned 列表出现，无抛出点。
- 两个测试都加了空集 `t.Fatal` 与 pinned 码检查：若未来这些码被 flip，会先要求 closeout
  记录，而不是静默缩小闸门。

## 4. Active 半：零抛出点清单

**无。** 全部 2 个 Active WIRE 码与 50 个 Active PRES 码都存在至少一个非命名点的 Go
字符串字面量站：

- `WIRE-001`：`internal/projection/wire/wire.go:362` 等。
- `WIRE-007`：`internal/projection/requests.go:24,160`、`internal/lower/export.go:87` 等。
- `PRES` 全族：`internal/presentation`、`internal/projection`、`internal/analytics` 等生产
  文件均有抛出点；本批未 flip 任何码表状态。

## 5. 验收

```bash
go test ./internal/diagnostic/... -count=1
# ok github.com/Alan/SoftwareCompiler/internal/diagnostic 1.359s

go test ./internal/diagnostic/... -count=1 -v
# PASS TestActiveWireCodesHaveARaisingSite
# PASS TestReservedWireCodesHaveNoRaisingSite
# PASS TestActivePresentationCodesHaveARaisingSite
# PASS TestReservedPresentationCodesHaveNoRaisingSite
# （WIRE/PRES reserved 两项均为 PASS，不是 SKIP）
```

未执行：golden regen、全量 x6。本批不触及 golden 与运行期行为。

## 6. 残余

1. **扫描器固有的假阴性**：`scanCodeLiterals` 把任意包的非 lockstep `_test.go` 也计入抛出点，
   因此闸门只能证明「号码已接线」，不能证明「生产调用点抛出」。与 PAT 等既有族同风险，
   本批不扩大扫描器语义。
2. **`PRES-PROJ-007` 与 `PRES-PROJ-008` 语义重叠**仍在 `codes.go` 注释中记录；本批只做
   状态方向校验，不裁决合并/拆分。
3. **新增码族**仍应同步补同形状闸门；spec 已把这条写成 SHOULD，闸门缺位不放宽 D2/D3。

## 7. 边界遵守

- 未改 `codes.go` 的任何 `Status` 值。
- 未 regen golden、未跑全量 x6、未 commit。
- 未写入 `.workbuddy/memory/**`。
- 改动仅：`internal/diagnostic/status_consumer_test.go`、
  `internal/diagnostic/analysis_codes_test.go`、`spec/06-processing-and-diagnostics.md`、
  `PROGRESS.md`、本 closeout。
