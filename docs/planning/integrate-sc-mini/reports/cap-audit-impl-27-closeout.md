# 能力审计 · impl-27 closeout（GAP-INFRA-5 + STALE-INFRA-1 · extension manifest 与 spec/07 §4.2）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-5 + STALE-INFRA-1 / impl-27（选项 A）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) 推荐 **A**；
  [`CAP-INFRA-DIAG-CONF-review.md`](sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md) §4 GAP-INFRA-5 / STALE-INFRA-1；
  [`cap-audit-batch4-8-closeout.md`](cap-audit-batch4-8-closeout.md) §3.7；
  `docs/rfcs/RFC-0032-layered-conformance.md` §5、§8

## 1. 事实基线（只读核对）

| 项 | 结论 | 证据 |
|----|------|------|
| extension 清单顶层 | 共同字段 `version`、`extension`、`tests`；`presentation.x6` 另有 `requires_bir` / `requires_spec` / `status` / `profile` / `manifest` 元数据，runner 不读取 | `internal/conformance/negativepatch.go:129-132`；8 份 `conformance/extensions/*/manifest.yaml` |
| 条目字段 | `id`、`type`、`status`、`description`、`pipeline`、`base`、`patches[]`（`file` / `op` / `path` / `value`） | 同上；`negativepatch.go:41-47,136-143` |
| 现行断言键 | 6 键有现行用例：`expect_codes`、`absent_codes`、`exactly_codes`、`expect_no_publish`、`expect_backend_artifact_contains`、`absent_backend_artifact_contains`；`expect_entity_read_keys`、`expect_projection_view_modes` 由 runner 支持但暂无清单使用 | `negativepatch.go:47-58,99-100,105-108`；清单实值统计（146 条用例） |
| `type` 闭集 | `generated_target` / `negative` / `negative_patch` / `positive_patch`；runner 只执行后两者 | `negativepatch.go:21-27`；`load*Cases` 的 `continue` |
| `op` 闭集 | `add` / `replace` / `remove`；未知值报错 | `negativepatch.go:30-36,821-823` |
| `pipeline` | 空值或 `v2`；其他值由 `compile.Run` 拒绝 | `internal/compile/compile.go:33-35,78-85` |
| `status` / `description` | `status` 解码但不读取；`description` 无解码字段；二者均无消费点 | `negativepatch.go:44`（`Status` 无读取点）；`manifestTest` 无 `Description` 字段 |
| 断言 severity | 负例的 `expect_codes` / `absent_codes` / `exactly_codes` 计 error 级；正例的 `expect_codes` / `absent_codes` 计任意 severity | `negativepatch.go:303-312`（正例）、`610-624`（负例）、`689-746` |
| level-2 清单 | 共同字段 `version / level / case / spec_version / status / profile / tests`；`lifecycle` 另有 `description` / `tags` / `categories` / `build` / `gate`，`quote-to-cash` / `procurement` 另有 `excluded`；均无 `source_model` / `source_ir` | `conformance/level-2/*/manifest.yaml`、`conformance/level-2/negative/procurement-version-mismatch/manifest.yaml` |
| `source_model` / `source_ir` | 只存在于 level-3 `status: pending` 清单 | `conformance/level-3/quote-to-cash/manifest.yaml:1-9` |
| level / status 取值 | `level` 实见 2、3；`status` 实见 `executable`、`pending` | `conformance/level-*/**/manifest.yaml` |
| level 清单消费 | 现行 conformance runner 不解析 level 清单；`excluded` 无消费点 | `internal/conformance/runner.go:932-940` |

## 2. 交付

| 项 | 路径 | 行号 | 说明 |
|----|------|------|------|
| §4.2 重写 | `spec/07-conformance.md` | `82-188` | 标题改为「测试套件结构与清单形态」；目录树按现行仓库布局；level 清单字段与闭集；STALE-INFRA-1 脚注；extension 清单示例；8 个断言键表；清单边界；计分与 RFC 指针 |
| DECISION 脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` | `43` | GAP-INFRA-5 收口（选项 A、字段与断言语义、指针 §5/§8、未改 Go） |
| DECISION 脚注 | 同上 | `70` | STALE-INFRA-1 收口（`source_model` / `source_ir` 仅在 level-3） |
| DECISION 下一批 | 同上 | `83` | GAP-INFRA-5 + STALE-INFRA-1 移入已收口；剩余 GAP-INFRA-8/9、STALE-INFRA-2 |
| PROGRESS | `docs/planning/integrate-sc-mini/PROGRESS.md` | `43` | 「下一步」同步至 impl-27 |
| 本报告 | `reports/cap-audit-impl-27-closeout.md` | — | — |

**未改动**：`internal/**`、`cmd/**`、`templates/**`、`conformance/**`（含 `targets.yaml`、manifest、golden）、`conformance.yaml`、`schemas/**`。未 regen golden，未 commit，未写 memory。

## 3. 关键判断

1. **以代码为准，不以 RFC 提案为准**（`AGENTS-02` §5 S1）。§4.2 写的是现行 runner 的实际判定：
   `type` 闭集保留四值，但只执行 `negative_patch` / `positive_patch`；`status` / `description`
   / `version` / `extension` 无消费点，明标不得作为符合性证据。
2. **正例的 severity 域与负例不同**。负例的三种 code 断言统一按 error 级计数；正例的
   `expect_codes` / `absent_codes` 使用任意 severity，因为 warning 也可能是正例的期望结果。
   该事实与 RFC-0032 §8 M6 的「现行补丁断言只计 error 级」不一致，见 §5 残余。
3. **level 清单是覆盖登记，不是 runner 输入**。所以 §4.2 只描述字段与取值闭集，并明确
   `excluded` 不产生 skip / `not_run`；不把该文件写成第二份执行真值。
4. **normative 边界留在 RFC**。断言的计分四态、severity 域与报告义务指针 RFC-0032 §5；
   清单的最小 MUST 指针 RFC-0032 §8。RFC 仍为 `draft` 时，§4.2 只描述现行执行边界，
   与 §4.4 对 RFC-0032 的处理一致。
5. **STALE-INFRA-1 就地脚注，不改历史叙述**。指出旧描述的错误与 `source_model` /
   `source_ir` 的真实落点（level-3 pending），避免下一轮把 section 级勘误误读成
   level-2 已有该字段。

## 4. 验收

```sh
grep -n "### 4.2\|脚注（STALE-INFRA-1）\|断言键\|计分与指针" spec/07-conformance.md
# 82:### 4.2 测试套件结构与清单形态
# 124:> **脚注（STALE-INFRA-1）**...
# 152:| 断言键 | 语义 | 现行消费范围 |
# 179:**计分与指针。**...

grep -c "source_model" spec/07-conformance.md
# 1（仅脚注）

grep -n "GAP-INFRA-5 已收口\|STALE-INFRA-1 已收口" \
  docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md
# 43 / 70

git status --short -- spec/07-conformance.md \
  docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md \
  docs/planning/integrate-sc-mini/PROGRESS.md \
  docs/planning/integrate-sc-mini/reports/cap-audit-impl-27-closeout.md
# M / M / M / ??
```

## 5. 残余（不在本单范围）

1. **RFC-0032 §8 M6 与实现不符**：M6 写「现行补丁断言只计 error 级」，但 `positive_patch`
   的 `expect_codes` / `absent_codes` 实际按任意 severity 计数
   （`negativepatch.go:303-312`）。RFC 升 `accepted` 前应改为「负例 error 级、正例任意
   severity」。
2. **RFC-0032 §8 M3 的未知 `type` 未被执行器拒绝**：两个 loader 对非目标 `type` 直接
   `continue`（`negativepatch.go:225,552`），不报清单错误。§4.2 只写「不产生检查」，
   未声称会被拒绝；若要落实 M3，需另派 runner 代码批。
3. **`version` / `extension` 未校验**：`extensionManifest` 只解码 `extension`，不校验它
   与目录名一致；`version` 根本不在结构体中。§4.2 已标「不参与判定」，未新增 MUST。
4. **v1 形状键仍留在解码器**：`absent_resource_fields`、`expect_field_authorizations`、
   `absent_field_authorizations`、`expect_page_columns`、`absent_page_columns`、
   `expect_write_rejected_fields`、`absent_write_rejected_fields` 有字段与拷贝，无比较点。
   §4.2 只写「新清单 SHOULD NOT 依赖」，未逐键列名；清理归后续代码批。
5. **level 清单无执行语义**：`level-2/*/manifest.yaml` 的 `tests[].type`（`expansion` /
   `generated_target` 等）没有 runner 消费。§4.2 已把该文件定位为覆盖登记；若要让其成为
   执行输入，属机制变更，需另裁。
