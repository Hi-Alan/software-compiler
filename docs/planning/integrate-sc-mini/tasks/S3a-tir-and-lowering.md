# S3a：新 TIR 与只读 CapIR 的 lowering（v2 管线）

- **依赖**：S3-0 报告已获批；S1；S2a
- **性质**：代码（Go）。规模最大，**必须按 S3-0 批准的批次逐批派发**，每批单独验收
- **规模**：L（多批）

## 背景

按 D-base 决策，后半段改用 sc-mini 的 TIR 和 lowering 设计，但输入改为父项目的 CapIR。sc-mini 的 `LowerBackend(cap, doc, reg)` 和 `LowerFrontend(cap, doc, ps, reg, bag)` 同时读 BIR 和 CapIR；v2 只能读 CapIR、DP（L1–L3）和 PS。凡是现在从 BIR 读的信息，都要先确认它已经在 CapIR 里；不在的，按 S3-0 输入契约由前半段 Kernel 规范化或 Pattern 展开补进 CapIR，不能让 lowering 回头去读 BIR。

## 必读

- `../reports/S3-0-estimate.md`：已批准的批次和差异表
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
5. 编码前检查 `projection → presentation → tir` 的现有依赖，交付 PS 数据类型、L1–L3、v2 TIR、Wire 的包依赖图。Wire 放 `internal/projection/wire`，导出调度入口；lower 只能依赖 L1–L3，不能依赖 Wire。必要时拆分 PS 数据类型与旧 TIR overlay，拆分范围写入报告。`go list -deps ./internal/lower` 对 BIR、Wire 均无命中。
6. sc-mini 中"拼写闭集"（`render/pipeline/context_guard.go` 的 `goLiteral`、`context_helpers.go` 的 `jsComparisonLiteral`、`filter_sql.go` 的 `sqlLiteral`）**不放进 TIR**，留给 S3b。

## 每批的目标模板（具体内容以 S3-0 批准为准）

- 新 TIR 能承载本批 Pattern 的能力。
- v2 lowering 产出 `backend.ir.yaml` 和 `frontend.ir.yaml`。v2 的 IR 落盘文件名加后缀 `.v2`，避免和 v1 的 golden 冲突。
- 本批的 v2 IR golden 进入 T0 层；检查 ID 统一以 `v2.` 为前缀，独立于 v1 golden。未迁移能力显式 pending，已交付批次的任何检查失败必须阻断。

## 输入快照与既有行为兼容

- 第一批实现 S3-0 批准的 CapIR Kernel 语义快照，连同 schema、确定性 golden 与来源定位；完整保留精度、currency/unit、关系与默认/约束。新 lower 的所有输入可从序列化 CapIR/DP/PS 恢复，不引用 BIR 类型或 enrichment 的物理映射。
- 每批将既有行为矩阵映射到 TIR 及模板需求，保持 transition 独立路由及直接更新状态拒绝、分页 envelope、CEL、关系与权限。S5b 的新 Action Contract 不作为原生命周期等价的前置条件。
- decimal/money/quantity/address 以 RFC-0015 和采购 acceptance 为准；storage 精度、常量键、地址子键、输入验证和 JSON 类型均进入契约及 golden。
- 对专用 hook 实现获批的声明式来源；已知未接线能力单列，不用新增实现来冒充旧行为迁移。
- DP 向前推导须显式覆盖默认/无 PS API、lookup、detail、edit-prefill、系统键和复合字段；write-only 只进入写契约，预填只要求合法可读子集。Wire 不回写 Frontend TIR 类型；frontend 类型在 Lower 中由 L2 与接口契约确定。

## 不做

- 修改 v1 管线。
- 渲染（S3b）、L3/L4（S3c）。
- 迁移 sc-mini 中位于 BIR 的 Metrics、Services、Actions（S4/S5/S5b）。

## 验收（每批）

- `go list -deps ./internal/lower | rg "internal/(bir|projection/wire)$"` 无命中；附包依赖图及直接 import 证据。
- `rg -n "go_type|php_type|sql_type" WT/internal/tir2` 无命中。
- v2 IR golden 已提交，并附"字段来源说明"：v2 TIR 的每个字段来自 CapIR、DP 或 PS 的哪一项。
- 闭集覆盖：本批新增的每个闭集都用 T0 的辅助函数注册，例如视图种类、mode。
- v1 的 conformance 照常全绿（证明 v1 没被改动）；`go test ./...` 无新增失败或失败原因变化（按 S0 测试名称清单核对）。

## 交付物

- 每批一份 `reports/S3a-<批次>.md`

## S3a-5 盘点后的收尾范围（2026-10-05）

- [S3a-5 报告](../reports/S3a-5.md)逐项登记未消费能力及已批准 S4/S5/S5b 接线边界；延期项目保留，不因 pending 扩大本轮实现范围。
- S3a-5 文档登记与运行时能力交付分开计数；最小代码收尾批补 CapIR 探针、子能力 pending 及未支持强语义的阻断验证。validation 的 Constraints 已承载，Validatable 保留无消费；attachment 的通用端点不等于文件行为；permission-propagation 仅静态校验。
- **既有行为收尾子批必须迁移 document-flow**：含 scalar/line copy、source_gate、allow_rederive: once、目标初始状态和主体注入，并补 ADR 批准累计 hook 的声明来源。当前六批表遗漏该归属；它归 S3a、模板归 S3b、行为门槛归 T12a，不能推迟到 S5b 或以 pending 越过 S3d。
- 原 validation Pattern 五类表达式先核对是否合法及已运行；`is unique`、`=>`、`matchesRegex` 等生成文本不能仅因复制进 TIR 就计为合法 CEL。修复需明确源语义、诊断和 golden 影响；已有合法 CEL 校验必须保持。
