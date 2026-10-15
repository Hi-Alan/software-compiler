# R60-c — 退休 `ps:interaction` / `ps:overlay` pending（blast radius 评估 → 停报）

**批次**：`r60-c-ps-pending-retire` ｜ **日期**：2026-10-14
**裁决依据**：owner 已裁决退休这两条 pending（非真实能力，仅 `internal/lower/lower.go:258-261` 无条件 append）。
**结果**：枚举 blast radius 后触发 stage-0 阈值门禁（受影响 golden > 5），**未做任何修改**，建议改为 doc-only 退休。

---

## 1. Blast radius 枚举结果

### 1.1 golden 命中总数（两种独立手段复验，一致）
- 手段 A：`Grep` 工具 `glob=**/frontend.ir.v2.yaml` → **11 个文件**
- 手段 B：`/usr/bin/grep -rEl 'ps:interaction|ps:overlay' --include='frontend.ir.v2.yaml' .` → **11 个文件**（与 A 完全一致）

命中文件清单（全部确证 `pending:` 字段含两项）：
```
internal/compile/testdata/v2ir/conformance-level1-quote-to-cash/frontend.ir.v2.yaml
internal/compile/testdata/v2ir/conformance-level2-lifecycle/frontend.ir.v2.yaml
internal/compile/testdata/v2ir/conformance-level2-unit-conversion/frontend.ir.v2.yaml
internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml
internal/compile/testdata/v2ir/crm/frontend.ir.v2.yaml
internal/compile/testdata/v2ir/led-erp-full/frontend.ir.v2.yaml
internal/compile/testdata/v2ir/led-erp/frontend.ir.v2.yaml
internal/compile/testdata/v2ir/lookup-demo/frontend.ir.v2.yaml
internal/compile/testdata/v2ir/procurement/frontend.ir.v2.yaml
internal/compile/testdata/v2ir/quote-to-cash/frontend.ir.v2.yaml
internal/lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml
```

### 1.2 `.go` 引用点总数（8 处）
```
internal/lower/lower.go:259-260            ← 唯一真实写入点（append 本体）
internal/lower/lower.go:182-183            ← 注释（pre-existing registration）
internal/compile/v2_ir_test.go:144,161     ← 期望 Pending 正向名单（含两项）
internal/conformance/v2_conformance_golden_test.go:185,195 ← 期望 Pending 正向名单（含两项）
internal/compile/compile.go:337-338        ← 注释
internal/compile/capabilities_probe_test.go:41 ← 注释
internal/presentation/spec_v2.go:31        ← 注释
internal/tir2/tir2.go:89                   ← 注释
```
**关键纠正**：R59-b 报告称「`v2_ir_test.go`/`v2_conformance_golden_test.go` 未命中该字符串，可能是笔误」——实测两文件**确实引用**（正向期望名单）。若未来真施工，这两个测试文件也须同步改，不只是一处 lower.go。

---

## 2. 阈值裁决（stage-0 出口）
- 受影响 golden = **11 个** > 阈值 **5** ⇒ **立即停下，不擅自大规模重生 golden**。
- 依 owner 既定安全门，建议改走 **doc-only 退休**（仅在文档登记为未来 backlog），不改动代码与 golden。

---

## 3. 实际改动
- **无**。`lower.go:258-261` 未删；未重生任何 golden；未改任何测试。仓库状态保持 clean（未 `git commit`）。

---

## 4. golden 重生清单 / 回归数字
- 不适用（未进入施工阶段）。

---

## 5. 未完成项 / 待 owner 决策
1. **(阻塞)** 是否接受 doc-only 退休：仅在 `gap.md`/planning 文档登记 `ps:interaction`/`ps:overlay` 为「未来 backlog 待移除」，保留当前 append 行为。
2. 若 owner 坚持真施工：需重生 11 个 golden + 同步 `v2_ir_test.go:144/161`、`v2_conformance_golden_test.go:185/195` 的期望名单；属大规模变更，超出本批次 ≤5 阈值授权，须重新立项。
3. `lower.go:182-183` 注释届时一并清理（与代码事实保持一致）。

---
*本批次严格遵守域与禁区：枚举阶段未越界改文件；触发 >5 阈值后按 stage-0 门禁停止并上报。*
