# R60-a —— GAP-014 收口（清掉 6 条 `generated_target` 死条目）

> 批次 `r60-a-gap014-cleanup`，实现 + 仅读回归。产出 = 本报告 + 给 main 的摘要。

## 0. 纪律与范围

- 可改域（仅此）：`conformance/extensions/presentation.x6/manifest.yaml`。
- 禁改：任何 `.go`、`negativepatch.go`、runner.go、其他 manifest、v1 文件；**不动 conformance 计数**。
- owner 裁决已定：删 6 条死条目（或改指针），不补断言、不新增 `recordPass`。

## 1. 删除的 6 条目清单

| # | 删除的 id（`type: generated_target`） | 声称语义 → 今日承重方（R58-A §2 实测） |
|---|---|---|
| 1 | `presentation.compose_column` | v1+v2 frontend golden（`runner.go:761` / `v2_ir_test.go:104`） |
| 2 | `presentation.emphasis` | 同上 |
| 3 | `presentation.form_order` | 同上 |
| 4 | `presentation.form_groups` | 同上 |
| 5 | `data_projection.derived` | `positive_patch.data_projection.p3_l2_read_keys_and_view_modes`（`negativepatch.go:353/513`） |
| 6 | `data_projection.backend_crop` | v2 backend golden（`runner.go:733` / `v2_ir_test.go:104`） |

删除后列表连续、缩进合法（`tests:` 下首条现为 `data_projection.pres_proj_001`）。其余 `negative_patch` / `positive_patch` 条目**未动**。

## 2. 注释改写要点（顶部 line 18-30）

原注释「`generated_target` cases are NOT pinned … 6 unpinned entries are left alone」与事实相反（runner 从不消费这些条目）。改为：说明这 6 条**已被删除（GAP-014）**，理由 = `testTypeGeneratedTarget` 无消费者 ⇒ 0 命中；R58-A 突变实测 6/6 语义已由活闸门承重；保留只是「账面全绿、闸门从未建过」的假象。引用 `reports/R58-a-gap014-gap011.md` §2。

## 3. 回归数字

| 命令 | 结果 |
|---|---|
| `regress.sh build` | PASS（复用二进制，未重建） |
| `regress.sh conformance presentation.x6` | **PASS** |

计数：**`checks: 77`**， `T0 compiler: 77 passed, 0 skipped` —— **77/0 skipped 保持**，计数未移动（符合预期：runner 从不读这些条目）。

## 4. 提交

- sha：`93e1694`
- 路径限定：`git commit --only conformance/extensions/presentation.x6/manifest.yaml`
- 提交前核对暂存列**恰好仅此 1 文件**（`.workbuddy/memory/2026-10-14.md`、`internal/conformance/runner.go`、`internal/conformance/targetlayer.go` 等兄弟在途改动均未入暂存）。
- 1 file changed, 12 insertions(+), 43 deletions(-)。

## 5. 未完成 / 不确定项

1. 未跑 `targets.x6` / acceptance（需容器，按纪律回避；不影响本 manifest 改动）。
2. 未检视 `data_projection.derived` 的 `views:` 逐视图 `granted` 是否被单独钉住（R58-A §5.2 留项）；但 L2 活闸门已承重，删除无回归。
3. GAP-014 处置按 owner 裁决执行（删条目），未自作主张补断言。

## 6. 停止

manifest 合法 + 回归 77/0 skipped 保持 + 报告写完 + 已提交 ⇒ 停止，不深挖。
