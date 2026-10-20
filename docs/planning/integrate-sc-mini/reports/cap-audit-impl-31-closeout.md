# 能力审计 · impl-31 closeout（GAP-INFRA-7 收官：D6 码表全量可见）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-7 / impl-31（D6 测试收口）
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) 推荐 A；
  `spec/06` §5.3.2 D6；impl-20 closeout §5 残余第 1 条
- **先例**：[`cap-audit-impl-20-closeout.md`](cap-audit-impl-20-closeout.md)（status 闸门滚动收官）
- **范围**：只补 D6 测试与文档；未改 `registry.go` / `codes.go`，未 regen golden

## 1. 交付

| 项 | 说明 |
|----|------|
| 新测试 | `TestCodeTableListsEveryRegisteredCode`（`internal/diagnostic/registry_test.go`） |
| 行数对齐 | `CodeTable()` 数据行数 = `len(AllCodes())` |
| 逐码对齐 | 每个 `AllCodes()` 码在表中恰好出现一次；反向不接受未注册码 |
| 逐字段校验 | 每行的 `severity` / `namespace` / `status` 与 registry 一致 |
| 命名空间覆盖 | 表中命名空间集合 = registry 命名空间集合（含 `I18N`），不按白名单过滤 |
| 管道符容忍 | `Meaning` 含字面 `|` 时只解析前五个单元格，避免误判行结构 |

## 2. 覆盖事实（当日快照）

| 命名空间 | 码数 |
|----------|------|
| `KERN` | 16 |
| `EXPR` | 4 |
| `PAT` | 73 |
| `CAP` | 24 |
| `ACT` | 2 |
| `PROC` | 5 |
| `PRES` | 54 |
| `WIRE` | 3 |
| `I18N` | 13 |
| **合计** | **194** |

`CodeTable()` 数据行 194 行，与 `AllCodes()` 等量；九个命名空间全部出现。
无码表 flip，无生产代码改动。

## 3. 验证

```bash
go test ./internal/diagnostic/... -count=1 -run 'TestCodeTableListsEveryRegisteredCode' -v
```

```
=== RUN   TestCodeTableListsEveryRegisteredCode
--- PASS: TestCodeTableListsEveryRegisteredCode (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.188s
```

全包：

```bash
go test ./internal/diagnostic/... -count=1
# ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	1.382s
```

## 4. 文档

| 文件 | 改动 |
|------|------|
| `spec/06` §5.3.2 Informative | 增一句：D6 由 `TestCodeTableListsEveryRegisteredCode` 守护，`CodeTable()` 覆盖 `AllCodes()` 全集（含 `I18N` 等全部命名空间）并逐行标 `status` |
| DECISION 文首 | 状态改为「17 条施工完成（2026-10-19 impl-21…31）；owner 两枚章仍待（治理）」 |
| DECISION 表 GAP-INFRA-7 | 事实列注明 D6 由 impl-31 测试守护 |
| DECISION 脚注 | 增「GAP-INFRA-7 收官（impl-31）」：status 滚动 + D6 测试已收口 |
| DECISION §3 | 下一批改为「施工完成，无下一实现批；仅余 owner 两枚章仍待（治理）」 |

## 5. 残余（非 D6，不阻塞收官）

1. **`WIRE` / `PRES` 非分析码的 status 双向闸门**：§5.3.2 D4 为 SHOULD、Informative 已列为
   「其余码族」；impl-20 起保持原状。D6 只要求机器产物全集可见，本测试已覆盖。
2. **scanner 含测试文件**：与 PAT/KERN/PROC/EXPR/CAP/ACT/I18N 同形，未在本科收紧。

## 6. 边界遵守

未 regen golden · 未跑全量 `targets.x6` · 未 commit · 未写 memory ·
未改 `registry.go` / `codes.go` · 未扩 WIRE/PRES 全族闸门。
改动的非 `.go` 文件仅 `spec/06`、DECISION 报告与本 closeout。
