# 能力审计 · impl-21 closeout（STALE-KERN-TYPES-3：`code-mapping.md` §4.2 映射 hygiene）

- **日期**：2026-10-19
- **范围**：`code-mapping.md` §2 统计、§3.1 号位台账、§4.2 六行（纯 planning 文档，S 面）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) STALE-KERN-TYPES-3 推荐 A（code-drift 批：改「暂不迁移」+ 理由）
- **同型先例**：[`code-drift-resolution.md`](code-drift-resolution.md)（KERN-015/016、PAT-WARN 族）

## 1. 事实基线（只读验收）

| 项 | 结论 | 证据 |
|----|------|------|
| `KERN-017` | **已注册**，语义为「capability 参数指向 v2 不执行的运行期行为」，与 `reveal_field` 无关 | `internal/diagnostic/codes.go:265`；抛出点 `internal/lower/lower.go:512-522`（`DeclaredButUnexecuted`），接线于 `internal/compile/compile.go:284` |
| `KERN-018`~`KERN-022` | **零注册**（码表无行，全仓无结构化抛出点） | `rg -n 'KERN-0(18\|19\|20\|21\|22)' internal/diagnostic/codes.go` → 零命中 |
| `max_length` | 作者面**不存在**：`bir.Field` 无该键，Field schema 不允许（`additionalProperties: false`） | `internal/bir/types.go:145-193`；`schemas/business.ir.schema.yaml:259-300` |
| 字段级 `default` | 作者面**不存在**：同上 | 同上 |
| 系统字段 | `id`/`created_at`/`updated_at` 由 Lower 无条件注入，`internal/bir/` 无保留名校验 | `internal/lower/fields.go:27,47-48`；`rg -n 'created_at\|updated_at' internal/bir/` 零命中，`SystemFields` 零命中 |
| `reveal_field` | 作者面**存在**；失配条件当前全部以 `KERN-009` 兜底 | `schemas/business.ir.schema.yaml:290`；`internal/bir/validate.go:961-983` |
| declared service 的 columns/filters | 作者面**不存在**（只有 name/title/usable_in/inputs/outputs/errors） | `internal/capir/service.go:13-21` |
| export 隐藏字段 | 列被 DP L1 读闭包静默剔除；filter 不在 `FilterKeys` 时由 `WIRE-007` 判 error | `internal/lower/export.go:39,61,86-90`；`internal/projection/requests.go:55-58` |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| §4.2 六行 | `docs/planning/integrate-sc-mini/code-mapping.md:149-152,158-159` | `BIR-022/023/024/025/031/032` 处置改「暂不迁移」，父项目码改 `—`，逐行注明理由 |
| §3.1 号位台账 | 同上 `:65` | 显式声明 `KERN-018`~`KERN-022` 从未注册、为未占用；`KERN-017` 已注册但异义 |
| §2 统计 | 同上 `:35-40` | 映射 211→205、暂不迁移 20→26、新分配 180→174；合计仍 233 |
| 决策表脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md:60` | STALE-KERN-TYPES-3 行下补「映射已 hygiene（impl-21）」并指向本报告 |
| 决策表收口清单 | 同上 `:69` | 「已收口」追加 impl-21；「下一实现批」移除 STALE-KERN-TYPES-3 |
| 本报告 | `reports/cap-audit-impl-21-closeout.md` | — |

**`code-drift-resolution.md` 未改**：该报告没有对应条目——`rg -n 'BIR-02[2-5]\|BIR-03[12]\|KERN-01[89]\|KERN-02[012]\|STALE-KERN'` 零命中。它记录的是 2026-10-11 两批（KERN-015/016、PAT-WARN 族）；本批属同一 drift 类型但不同号段，已在决策表脚注与本报告接续，不另改历史报告。

## 3. 逐行处置

| sc-mini 码 | 原映射 | 新处置 | 理由（一句话） |
|---|---|---|---|
| `BIR-022` | `KERN-017` | 暂不迁移 · `—` | `KERN-017` 已注册但语义是 capability param；专属号未分配，实现暂由 `KERN-009` 兜底（不是映射） |
| `BIR-023` | `KERN-018` | 暂不迁移 · `—` | `max_length` 键不存在，strict decoding 先以 `PROC-004` 拒绝，「非文本字段」条件不可写出 |
| `BIR-024` | `KERN-019` | 暂不迁移 · `—` | 字段级 `default` 键不存在，「不属 enum 取值」条件不可表达 |
| `BIR-025` | `KERN-020` | 暂不迁移 · `—` | 系统列由 Lower 注入，但 `internal/bir/` 无保留名校验；语义归 GAP-KERN-TYPES-4 的 RFC |
| `BIR-031` | `KERN-021` | 暂不迁移 · `—` | declared service 无导出列作者面；隐藏列在 L1 被静默裁剪，无诊断面 |
| `BIR-032` | `KERN-022` | 暂不迁移 · `—` | declared service 无 filters 作者面；同类 export filter 由既有 `WIRE-007` 判 error |

## 4. 为什么 `BIR-022` 不落在 `KERN-017`、也不改指 `KERN-009`

- **不能落 `KERN-017`**：该号已注册且含义明确是「capability 参数指向 v2 不执行的运行期行为」。把 `reveal_field` 的失配继续挂在它名下，会让同一号承载两种无关语义——正是本单禁止的 **silent 双义**。
- **不能改指 `KERN-009`**：这是当前实现事实（`internal/bir/validate.go:961-983` 三处 `add("KERN-009", ...)`），但 `codes.go` 对 `KERN-009` 的注册含义只覆盖「类型越出闭集 / 非 reference 却声明 target」，不含 `reveal_field`。要把它写成映射，必须同步扩 `KERN-009` 的 Meaning——而本单禁止改 Go。故只在说明里记录实现事实，不建立映射。
- **不注册新号**：本单明令禁止。审计 GAP-KERN-TYPES-3/5 已把专属号位（以及 `KERN-009` 的兜底治理）留给 RFC 裁决；裁决落地后按本表编号即可。

## 5. 验收 grep

```bash
# 1. 五个号在码表零注册（预期无输出）
rg -n 'KERN-0(18|19|20|21|22)' internal/diagnostic/codes.go

# 2. KERN-017 保持已注册且语义未变
rg -n 'KERN-017' internal/diagnostic/codes.go
# → :265 capability parameter ...

# 3. §4.2 六行已无「映射」到上述号
rg -n 'BIR-02[2-5]|BIR-03[12]' docs/planning/integrate-sc-mini/code-mapping.md
# → 六行均为「暂不迁移」+ `—`

# 4. 台账声明存在且唯一
rg -n 'STALE-KERN-TYPES-3 号位台账' docs/planning/integrate-sc-mini/code-mapping.md
# → :65

# 5. 作者面缺席（预期零命中）
rg -n 'max_length' schemas/ internal/bir/types.go
rg -n 'created_at|updated_at' internal/bir/
```

## 6. 闸门

| 闸门 | 结果 |
|------|------|
| `go test ./internal/diagnostic` | **PASS**（1.389s；未改 Go，确认码表/锁步测试未受影响） |
| 文档改动范围 | `code-mapping.md`、`DECISION-2026-10-19-index-mechanism-gaps.md`、本报告；无 Go/YAML/golden 改动 |

## 7. 未做

- 未注册任何 KERN 号；未改 `internal/diagnostic/codes.go` 或任何 Go 代码。
- 未 regen golden；未跑 conformance（本批为纯文档，不触及检查数）。
- 未 commit；未写入 `.workbuddy/memory/**`。
- 未改审计原文 `CAP-KERN-TYPES-review.md` 的历史取证句（`:45-46,163-165` 仍按原状保留）。
