# S3c：DP 的 L3 请求限定、L4 WireContract 和 CrossCheck

- **依赖**：S3a（第一批）、S1、S3b（本任务所需的 laravel、vue、vue-cap 模板已交付）
- **性质**：代码（Go）
- **规模**：L

## 背景

按 §2 和 §6，WireContract 是 DP 的 L4，在 Lower 之后由 `wire.Wire(dp, backendTIR, frontendTIR)` 产出，只读、不回流。L3 是父项目 DP 计划的 Phase 4（WIRE-007，也就是 query 面的闭包），要在 v2 TIR 上实现。sc-mini 提供参考机制；其 Wire 会回写前端类型、存在 full-model fallback，本任务不得照搬，须按 S3-0 契约保持单向推导。

## 必读

- `../00-decisions.md` §2、§6
- `WT/docs/planning/integrate-sc-mini/2026-10-02-data-projection-two-layer-plan.md`：§5（可吸收与不可吸收的不变量）、Phase 4
- `SC/internal/pass/wire.go`（386 行）、`wire_rowfields.go`、`crosscheck.go`（794 行）、`wire_stats_test.go`、`wire_sources_test.go`
- `SC/internal/tir/frontend.go`：第 306–405 行附近的 `WireContract / ViewShape / Source / StatsShape / Cell / PaginationShape`
- `SC/docs/wire-presentation.md`：Wire 回答的三个问题，以及 CrossCheck 码族
- `WT/internal/capir/types.go`：`QueryIntents`、`DefaultPageSize`、`MaxPageSize`、`StableSortColumn`（目前零消费）
- `WT/patterns/registry/search.yaml`：filterable 和 sortable
- `../code-mapping.md`（S2a 交付）：WIRE 码的新编号

## 目标

1. **L3**：在 projection 包里，从 CapIR 的 `QueryIntents` 和 search Pattern 派生每个读端点的 `FilterKeys / QueryKeys / Sortable / Pagination`。reporting 的 filters、sort_fields、max_page_size 在 S4 完成后接入同一机制；本任务不依赖尚未交付的 reporting 新参数。顺带修正 `capir/types.go:94` 中"defaults to 100"的注释与模板实际使用的 20 不一致的问题：以模板为准，或者统一改为由 CapIR 驱动，并在报告中说明选择。
2. **L4**：新增 `internal/projection/wire` 子包，导出编译调度入口；L1–L3 留在 projection，禁止反向依赖 Wire。
   - 类型移植自 sc-mini；
   - `ReadShapes` **直接取 L2**，不移植 `wire_readshape.go`；
   - 产物写进 `data.projection.yaml` 的 `wire` 段。
   - 列表/详情键、分页 envelope、lookup/关联来源与系统键按 S3-0 矩阵；无 PS API 使用已批准的显式基线读契约，不以隐式全模型 fallback 或空集改变行为。edit-prefill 校验可读预填子集，writable-only 不要求读回。
   - Wire 不回写 frontendTIR.Types；类型在 Lower 前后由 L2/接口契约单向确定，并以测试证明。
3. **CrossCheck**：
   - 6 个诊断码对应的 7 条形状一致性检查（WIRE-002、003、WRN-006、WIRE-004 的两条、PRES-WIRE-001、002）逐项验证能否由新 derive 保证；不能预先宣称全部可吸收。已证明的删除或改为回归护栏，未证明的保留独立 CrossCheck。在报告里逐条写明选择和理由。本任务禁止以同源函数的"自反检查"冒充独立不变量。
   - 其余检查（HTTP 词法、query 面、页面结构、pass 锁步）按 S2a 映射表的新码号实现。
4. **模板只读 L4**：v2 的 vue 和 vue-cap API 客户端，以及 Laravel 的 API Resource、路由，都改为从 L4 读取 path 和键集，不再自行重算。这一步要修改 S3b 的模板。
5. **G4 的遗留问题**：`findResField` 静默丢弃搜索列的行为，改为显式诊断。

## 不做

- stats 和 breakdown 的 StatsShape 数据来源（S4 接通，本任务只保留类型）。
- command 和 export 的 Source（S5、S5b 补齐）。

## 验收

- `rg -n "wire_readshape|ReadShape\(" WT/internal` 的结果中，ReadShape 只有一个构造点，位于 projection 包内。
- 负例：保留下来的每个 WIRE 码都有一个 `negative_patch` 用例。
- 单向性：用 `go list -deps` 检查，`internal/lower` 不依赖 projection 的 Wire 部分。包边界按 S3a 已交付方案执行；Wire 导出入口不影响单向性，不能以函数未导出代替依赖检查。
- `data.projection.yaml` 的 golden 包含 `views`、`entities`、`wire` 三段。
- v2 编译出的 `examples/crm`，Vue 侧的 API 客户端里不再出现硬编码的 path 模板，用 `rg` 检查。
- conformance 全绿。

## 交付物

- 代码、golden、`reports/S3c.md`（含 CrossCheck 逐条处置表）
