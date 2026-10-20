# 能力审计 · impl-32 closeout（RFC-0032 §8 M6 severity 域勘误）

- **日期**：2026-10-19
- **批次**：波次 3 / impl-32（RFC-0032 M6 与 runner 对齐，S 面）
- **依据**：[`cap-audit-impl-27-closeout.md`](cap-audit-impl-27-closeout.md) §5 残余第 1 条；
  [`tasks/capability-audit-wave3.md`](../tasks/capability-audit-wave3.md) 第 32 行；
  `spec/07` §4.2 断言键表（impl-27 已与实现对齐）
- **范围**：只改 RFC-0032 §8 的 M6（拆为 M6a/M6b）及其同源引用；未改 Go、未 regen golden、未 commit

## 1. 事实基线（只读核对）

| 项 | 结论 | 证据 |
|----|------|------|
| `negative_patch` 的 `expect_codes` | 按 **error** 级判定（`hasDiagnosticCode`） | `internal/conformance/negativepatch.go:610-614`；`internal/conformance/runner.go:1012-1019` |
| `negative_patch` 的 `absent_codes` | 按 **error** 级排除（同一谓词） | `internal/conformance/negativepatch.go:615-620,668-696` |
| `negative_patch` 的 `exactly_codes` | 只统计 `SeverityError` | `internal/conformance/negativepatch.go:730-747` |
| `positive_patch` 的 `expect_codes` | 按**任意 severity**判定（`hasDiagnostic`） | `internal/conformance/negativepatch.go:303-307`；`runner.go:1021-1032` |
| `positive_patch` 的 `absent_codes` | 按**任意 severity**排除 | `internal/conformance/negativepatch.go:308-312` |
| `positive_patch` 是否支持 `exactly_codes` | 否：正例 case 结构只拷贝 `expect` / `absent` | `internal/conformance/negativepatch.go:255-256` |
| 谓词为什么不同 | 负例须由点名的 error 满足，避免同码 warning 冒充；正例的期望结果本身可能是 warning | `internal/conformance/negativepatch.go:668-688` |

**改前 M6 的错误**：原文「每条断言 MUST 声明其计数的 severity 域。现行补丁断言只计 **error** 级」
把负例的口径推广到全部补丁用例，与 `positive_patch` 的任意 severity 行为相反。§5.2 S8 的
「补丁断言的现行口径是 **error 级**（见 §8.3）」重复同一错误，且 `§8.3` 是不存在的锚点。

## 2. 交付

| 项 | 路径 | 行号 | 说明 |
|----|------|------|------|
| M6 拆分与勘误 | `docs/rfcs/RFC-0032-layered-conformance.md` §8 | `315-316` | M6 → M6a（`negative_patch` 三个 code 断言按 error；同码 warning 不满足包含、不触发排除/计数）与 M6b（`positive_patch` 的 `expect` / `absent` 按任意 severity） |
| 分界说明 | 同上 §8 表后 | `321-327` | 明确 M5 只管语义、不管 severity；记录两个谓词不同及其理由；cross-ref `spec/07` §4.2 已与实现对齐、本 RFC 同口径 |
| S8 引用修正 | 同上 §5.2 | `207` | 删去「补丁断言只计 error（见 §8.3）」，改为按用例类型分列并指向 M6a/M6b |
| 证据行修正 | 同上 §11 F9 | `382` | 行描述与行号补上正例路径与两个谓词 |
| PROGRESS | `docs/planning/integrate-sc-mini/PROGRESS.md` | `43` | §0「下一步」指向 impl-33（M3/M9 runner），并登记本批已交付 |
| 本报告 | `reports/cap-audit-impl-32-closeout.md` | — | — |

M1–M5、M7–M9 未改。M5 与 M6 不构成重复：M5 只规定包含 / 排除 / 计数的语义，severity 域
原先由 M6 一处承载，现在按用例类型拆成两处。

## 3. 为什么这样拆

1. **一行一个判定域**。M6 原文把「声明 severity 域」的一般义务和「现行只计 error」的事实
   压在同一行，勘误时无法只改事实、不碰义务。拆成 M6a/M6b 后，两类的谓词各自可判定。
2. **保留 M6 前缀**。外部引用（impl-27 closeout、wave3 任务表、PROGRESS）都以「M6」指代
   这一条，拆成 M6a/M6b 不需要改号，也不会让既有引用指向不存在的条目。
3. **不把 `exactly_codes` 写进 M6b**。正例 runner 不消费该键（`negativepatch.go:255-256`），
   写进去会把提案误读成现行能力。
4. **S8 属于同一误读的传播点**。只修 M6 会在 §5.2 留下相反的断言与悬空锚点，故做最小修正
   （一行），不动 S1–S7。

## 4. 验收

```bash
# 1. M6 不再是「所有补丁断言只计 error」
rg -n '只计 \*\*error\*\* 级' docs/rfcs/RFC-0032-layered-conformance.md
# expect: 无输出

# 2. M6a/M6b 在位，M6 单独条目已消失
rg -n '^\| M6' docs/rfcs/RFC-0032-layered-conformance.md
# → 315 M6a / 316 M6b

# 3. 悬空锚点 §8.3 已消失
rg -n '§8\.3' docs/rfcs/RFC-0032-layered-conformance.md
# expect: 无输出

# 4. spec/07 §4.2 的既有口径未被改动
rg -n 'negative_patch` 按 error 级；`positive_patch` 按任意 severity' spec/07-conformance.md
# → 154
```

未执行 Go 测试：本批未改 Go，也不触及 golden；断言语义由 §1 的源码行核对。

## 5. 残余（不在本单范围）

1. **「每条补丁断言 MUST 声明其计数的 severity 域」尚无可声明字段**：现行 manifest 没有
   severity 键，域由用例类型隐式决定。M6a/M6b 已把域写死；若将来要求逐条可覆盖，需要新增
   清单字段，属机制变更。
2. **M3 未知 `type` 不被拒绝**：`tests[].type` 非目标值时两个 loader 直接 `continue`
   （`negativepatch.go:225,552`）。留给 impl-33。
3. **M8/M9 的清单校验**：`version` / `extension` 仍不校验，未知字段仍不拒绝；同属 runner 批。

## 6. 边界遵守

- 未改 Go（`internal/**`、`cmd/**` 零改动）。
- 未 regen golden，未改 `conformance/**`、`templates/**`、`conformance.yaml`。
- 未 commit；未写入 `.workbuddy/memory/**`。
- 改动仅：`docs/rfcs/RFC-0032-layered-conformance.md`、`PROGRESS.md`、本 closeout。
