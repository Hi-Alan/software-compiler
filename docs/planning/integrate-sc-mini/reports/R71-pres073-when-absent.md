# R71 · `PRES-073` 反例：advisory 缺 `when`

只改 `conformance/extensions/interact.x6/manifest.yaml`：在 `advisory.when_outside_closed_set` 旁新增 `advisory.when_absent`，用 `op: remove` 删 `/views/2/interact/1/when`（即 `input/presentation.yaml` 里 `order.form.edit` 的 advisory read-only 谓词）。

**一行摘要**：`conformance interact.x6` PASS 12 条（原 11 +1），该例恰好 1 条 `PRES-073`，且已用单变量突变证明计数被真读。

## 证据（🅐 受控实验 · 🅑 实测）

| 步 | 动作 | 结果 |
|---|---|---|
| 1 | 加用例前跑基线 | PASS 11 条 ⇒ 原输入**不**产 `PRES-073` |
| 2 | 加用例（`exactly_codes {PRES-073: 1}`） | PASS 12 条，日志 `✓ …negative_patch.advisory.when_absent` |
| 3 | 单变量突变：`exactly_codes {PRES-073: 2}` | FAIL：`expected PRES-073: want 2, got 1 (all: EXPR-PROJ-002, EXPR-PROJ-002, PRES-073, PRES-070)` |
| 4 | 还原为 `1` 复跑 | PASS 12 条 |

「恰好一条」由步 3 的失败消息直接读出（`got 1`），不是从绿灯倒推。

## 两点说明

- 步 3 的 `all:` 里另有 `EXPR-PROJ-002`×2 与 `PRES-070`：两者是输入样本的常驻输出（正例 `t0.advisory_is_frontend_only` 就期望 `[EXPR-PROJ-002, PRES-070]`），非本条引入。`exactly_codes` 只钉 `PRES-073` 的计数。
- 未改 `internal/presentation/interact.go`：`interact.go:449-454` 的 `entry.When == nil` 分支已 `add(...)` 后 `return rel, false`，天然只出一条，无需改动。

## 自证

| 手段 | 结果 |
|---|---|
| `git status --short conformance/` | 只有 `manifest.yaml` 一项 |
| 测试通道 | skill 的 `regress.sh` 复制到仓库根运行，**已删除**；未用仓库根 `./scc` |
| 跑的口径 | `regress.sh conformance interact.x6`（脚本内 `--level all`），二进制 `/tmp/scc-regress/integrate-sc-mini-501/scc` |
| 未做 | 不改 `codes.go`、不放宽 `exactly_codes`、不新开号 |
