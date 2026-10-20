# 能力审计 · impl-20 closeout（I18N 双向诊断闸门）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-7 / impl-20（I18N 闸门，族滚动收官）
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) 推荐 A；
  `spec/06` §5.3.2 D2/D3/D4、§5.3.4.1 闸门示例、§5.3.1 族登记（`I18N-001/007` reserved）
- **先例**：[`cap-audit-impl-18-closeout.md`](cap-audit-impl-18-closeout.md)（CAP 的 reserved 实跑 + 具体码守卫）
- **范围**：只做 status 双向闸门；`scc codes`（§5.3.2 D6）未在本单处理，见 §5 残余

## 1. 交付

| 项 | 说明 |
|----|------|
| Active 半 | `TestActiveI18NCodesHaveARaisingSite`（`status_consumer_test.go:244`） |
| Reserved 半 | `TestReservedI18NCodesHaveNoRaisingSite`（`status_consumer_test.go:254`） |
| naming-only allowlist | `i18nStatusNamingOnly` = `codes.go` + `status_consumer_test.go`（`status_consumer_test.go:59`） |
| 复用 | 两个测试均复用同一对 `assertActiveCodesHaveRaisingSite` / `assertReservedCodesHaveNoRaisingSite`，未复制断言逻辑 |
| D3 语义 | I18N 当日有 2 个 `reserved` 码，Reserved 半**实际执行**（PASS，未 skip）；空集改 `t.Fatal`，与 PROC-003/CAP 守卫同形 |
| 具体码守卫 | Reserved 半额外断言 `I18N-001`、`I18N-007` 仍在 reserved 集内；任一被 flip 而不更新本闸门即报错（防止集合静默缩小） |

## 2. I18N 码数

| 项 | 值 |
|----|----|
| `NamespaceI18N` 码总数 | **13**（`I18N-001`…`I18N-013`） |
| `active` | **11**：`I18N-002`…`006`、`008`…`013` |
| `reserved` | **2**：`I18N-001`、`I18N-007` |
| 码表 flip | **无**（Active 半全部有抛出点；Reserved 半零站点；`codes.go` 未改） |

Active 码的生产站点（闸门扫描所见，`codes.go` 与测试文件按 allowlist 排除，非 exhaust）：

| Code | 首个生产站点 |
|------|--------------|
| `I18N-002` | `internal/i18n/i18n.go:284` |
| `I18N-003` | `internal/i18n/i18n.go:265` |
| `I18N-004` | `internal/i18n/i18n.go:272` |
| `I18N-005` | `internal/i18n/i18n.go:390` |
| `I18N-006` | `internal/i18n/i18n.go:394` |
| `I18N-008` | `internal/bir/locales.go:92` |
| `I18N-009` | `internal/bir/locales.go:118` |
| `I18N-010` | `internal/compile/i18n_target.go:92` |
| `I18N-011` | `internal/compile/i18n_target.go:142` |
| `I18N-012` | `internal/bir/locales.go:47` |
| `I18N-013` | `internal/compile/i18n_target.go:50` |

Reserved 侧零站点证据：

```bash
rg '"I18N-001"|"I18N-007"' --glob '*.go'
# internal/diagnostic/codes.go:562   I18N-001 码表行
# internal/diagnostic/codes.go:572   I18N-007 码表行
# internal/diagnostic/status_consumer_test.go:259  本闸门的显式成员断言
```

除上述两处 allowlist 文件外，整个仓库没有任何 Go 字符串字面量命名 `I18N-001` / `I18N-007`。
`codes.go` 中另有行注释提到两个号位（`:21`、`:558`、`:568`），扫描器只认字符串字面量，
注释不构成抛出点。`spec/06` 与 RFC-0007 的文本引用不属于 Go 源，不参与判定。

## 3. 验证

```bash
go test ./internal/diagnostic/... -count=1 -run 'I18N' -v
```

```
=== RUN   TestActiveI18NCodesHaveARaisingSite
--- PASS: TestActiveI18NCodesHaveARaisingSite (0.09s)
=== RUN   TestReservedI18NCodesHaveNoRaisingSite
--- PASS: TestReservedI18NCodesHaveNoRaisingSite (0.06s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.736s
```

全包：

```bash
go test ./internal/diagnostic/... -count=1
# ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	1.077s
```

七族双向闸门（PRES 在 `analysis_codes_test.go`）：PAT ✅/✅ · KERN ✅/SKIP · PROC ✅/✅ ·
EXPR ✅/SKIP · CAP ✅/✅ · ACT ✅/SKIP · **I18N ✅/✅**。I18N reserved 半为实跑，不是 skip。

## 4. 文档

| 文件 | 改动 |
|------|------|
| `spec/06` §5.3.2 Informative | 闸门现状增 `I18N`，并写明「PAT/KERN/PROC/EXPR/CAP/ACT/I18N 已双向」；其余码族收窄为 `WIRE` 及 `PRES` 非分析码 |
| `spec/06` §5.3.4.1 | 闸门示例改为「PAT、KERN、PROC、EXPR、CAP、ACT、I18N 与 PRES」；I18N 与其余六族同指 `status_consumer_test.go`，PRES 仍指 `analysis_codes_test.go` |
| DECISION 表 GAP-INFRA-7 | 行内事实列改为「PAT/KERN/PROC/EXPR/CAP/ACT/I18N 已双向」；行下增脚注「I18N 已收口（impl-20）；status 闸门滚动完成」，下一批指向 **GAP-INFRA-2** 或 **STALE-KERN-TYPES-3**；「下一实现批」与「已收口」清单同步 |
| `cap-audit-impl-wave1-summary.md` §2 | I18N 行改为「✅ impl-20（11 active + 2 reserved D3，锁 001/007）」 |

## 5. 残余（未在本单处理）

1. **`scc codes` 覆盖（§5.3.2 D6）**：本单按派单边界只做 status 双向闸门，未改
   `internal/diagnostic/registry.go`，也未验证 `scc codes` 是否按命名空间白名单过滤。
   若 owner 要把 D6 列入实现，应单开 follow-up，不与闸门滚动混批。
2. **scanner 含测试文件**（CONF-INFRA-6 已知 false-negative 风险，与其余六族一致）：
   本单保持同形，不收紧扫描范围。实测 I18N 的 11 个 active 码均有非注释生产站点，
   当前不依赖测试文件兜底。
3. **`WIRE` / `PRES` 全族**：仍只有字面量登记闸门（`PRES` 仅分析码有双向闸门）。
   本单按派单边界未动；§5.3.2 Informative 已把它们列为「其余码族」。
4. **族滚动状态**：GAP-INFRA-7 的七族（PAT/KERN/PROC/EXPR/CAP/ACT/I18N）双向闸门至此滚动完成。
   DECISION 的下一批建议指向 GAP-INFRA-2 或 STALE-KERN-TYPES-3。

## 6. 边界遵守

未 regen golden · 未跑全量 `targets.x6` · 未 commit · 未写 `.workbuddy/memory/**` ·
未改 `codes.go`（无 flip）· 未改 `registry.go` · 本单未做 WIRE/PRES 全族。
改动的非 `.go` 文件仅 `spec/06`、DECISION 报告、wave1 汇总与本 closeout。
