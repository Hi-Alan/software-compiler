# S3a：新 TIR 与只读 CapIR 的 lowering（v2 管线）

- **依赖**：S3-0 报告已获批；S2a
- **性质**：代码（Go）。规模最大，**必须按 S3-0 批准的批次逐批派发**，每批单独验收
- **规模**：L（多批）

## 背景

按 D-base 决策，后半段改用 sc-mini 的 TIR 和 lowering 设计，但输入改为父项目的 CapIR。sc-mini 的 `LowerBackend(cap, doc, reg)` 和 `LowerFrontend(cap, doc, ps, reg, bag)` 同时读 BIR 和 CapIR；v2 只能读 CapIR、DP（L1–L3）和 PS。凡是现在从 BIR 读的信息，都要先确认它已经在 CapIR 里；不在的，由 Pattern 展开补进 CapIR，不能让 lowering 回头去读 BIR。

## 必读

- `reports/S3-0-estimate.md`：已批准的批次和差异表
- `../00-decisions.md` §1、§2、§8 中关于视图种类的部分
- `SC/internal/tir/*.go`、`SC/internal/pass/lower_backend.go`、`lower_frontend.go`、`lower_kinetics.go`
- `SC/docs/DESIGN.md`：双 IR，以及 TIR 不携带语言拼写的原则
- `WT/internal/capir/types.go`
- `WT/internal/projection/`：S1 之后的 DP，提供 L1/L2

## 架构约束（每批都适用）

1. **新旧并行**：
   - v2 的 TIR 放在新包里，包名在 S3-0 报告中确认，默认 `internal/tir2`；lowering 放在 `internal/lower`。
   - 旧的 `internal/tir` 和 `pass/lower.go` 在切换（S3d）之前**不改**。
   - `scc compile` 增加 `--pipeline v1|v2` 参数，默认 v1。
2. TIR 里不能出现任何语言拼写，例如 `go_type`、`php_type`、`varchar`。只携带声明的 BIR 类型名，拼写由 S3b 的 target 词汇表负责。
3. lowering 的输入只有 `capir.Document`、`projection.Projection`（L1–L3）和 PS。用 `go list -deps` 检查：`internal/lower` 不依赖 `internal/bir`。
4. 视图种类按 §8 扩为 `list|form|detail|dashboard`，加上 `mode: create|edit`；L2 的 GetKeys 从此与 ListKeys 分开。这个改动会影响 S1 的 F5/F6 前提，需要同步更新 projection 包里的聚合逻辑。
5. sc-mini 中"拼写闭集"（`render/pipeline/context_guard.go` 的 `goLiteral`、`context_helpers.go` 的 `jsComparisonLiteral`、`filter_sql.go` 的 `sqlLiteral`）**不放进 TIR**，留给 S3b。

## 每批的目标模板（具体内容以 S3-0 批准为准）

- 新 TIR 能承载本批 Pattern 的能力。
- v2 lowering 产出 `backend.ir.yaml` 和 `frontend.ir.yaml`。v2 的 IR 落盘文件名加后缀 `.v2`，避免和 v1 的 golden 冲突。
- 本批的 v2 IR golden 进入 T0 层。

## 不做

- 修改 v1 管线。
- 渲染（S3b）、L3/L4（S3c）。
- 迁移 sc-mini 中位于 BIR 的 Metrics、Services、Actions（S4/S5/S5b）。

## 验收（每批）

- `go list -deps ./internal/lower | rg "internal/bir$"` 无命中。
- `rg -n "go_type|php_type|sql_type" WT/internal/tir2` 无命中。
- v2 IR golden 已提交，并附"字段来源说明"：v2 TIR 的每个字段来自 CapIR、DP 或 PS 的哪一项。
- 闭集覆盖：本批新增的每个闭集都用 T0 的辅助函数注册，例如视图种类、mode。
- v1 的 conformance 照常全绿（证明 v1 没被改动）；`go test ./...` 的失败数不多于基线。

## 交付物

- 每批一份 `reports/S3a-<批次>.md`
