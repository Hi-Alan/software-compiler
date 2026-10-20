# 能力审计 · impl-11 closeout（GAP-INFRA-6 立法切片）

- **日期**：2026-10-19
- **范围**：severity × 符合性（S 面，纯 spec 文本）
- **执行**：WorkBuddy 主会话

## 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 新小节 | `spec/06-processing-and-diagnostics.md` §5.3.4.1 | 标题「severity × 符合性」，17 行；规则 S7–S9 |
| Profile 去重 | `spec/level-1-profile.md` §7 | 原「error MUST 停止 Lower/Render / warning 可继续」改为一句指针回 §5.3.4.1，保留 `ir/diagnostics.json` 义务 |
| 决策表脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` GAP-INFRA-6 | 推荐默认列补「spec 句已落地；测试另批」 |

## 立法要点

- **S7**：存在 `severity: error` 时，compile 与 check MUST 以失败结束。
- **S8**：`severity: warning` 单独存在时 MUST NOT 使 compile 或 check 失败。
- **S9**：warning 与 error 并存时失败归因于 error；warning MUST NOT 升级为 error，也 MUST NOT 被静默丢弃。
- 判定只依据 `severity` 字段，不从码形 / message / 退出码反推。
- 与参考实现一致（informative）：`compile.Check` 的 error 经 `diagnostic.Error` 返回；Expand 的 warning 并入 `CheckResult.Diagnostics` 后继续。
- 闸门示例（informative，SHOULD）：PAT / PRES 双向闸门，指向 `internal/diagnostic/status_consumer_test.go` 与 `analysis_codes_test.go`；未新增 normative 要求。

## 验证

```bash
rg -n 'severity.*符合性|warning MUST NOT' spec/06-processing-and-diagnostics.md
# 命中 §5.3.4.1 标题、导语与 S9

git diff --stat -- spec/06-processing-and-diagnostics.md spec/level-1-profile.md
```

## 未做

- 未改 Go 代码；未新增诊断号；未 regen golden；未 commit。
- 未给 KERN/PROC 等族补双向闸门（S7–S9 的测试另批，对应 GAP-INFRA-3/7）。
- 未把 §5.3.4.1 扩为 §7 条款；Level Profile 仅保留指针，不双表。
