# S3c：DP 的 L3 请求限定、L4 WireContract 和 CrossCheck

- **依赖**：S3a（第一批），S1
- **性质**：代码（Go）
- **规模**：L

## 背景

按 §2 和 §6，WireContract 是 DP 的 L4，在 Lower 之后由 `projection.Wire(dp, backendTIR, frontendTIR)` 产出，只读、不回流。L3 是父项目 DP 计划的 Phase 4（WIRE-007，也就是 query 面的闭包），要在 v2 TIR 上实现。sc-mini 有完整的参考实现。

## 必读

- `../00-decisions.md` §2、§6
- `WT/docs/planning/2026-10-02-data-projection-two-layer-plan.md`：§5（可吸收与不可吸收的不变量）、Phase 4
- `SC/internal/pass/wire.go`（386 行）、`wire_rowfields.go`、`crosscheck.go`（794 行）、`wire_stats_test.go`、`wire_sources_test.go`
- `SC/internal/tir/frontend.go`：第 306–405 行附近的 `WireContract / ViewShape / Source / StatsShape / Cell / PaginationShape`
- `SC/docs/wire-presentation.md`：Wire 回答的三个问题，以及 CrossCheck 码族
- `WT/internal/capir/types.go`：`QueryIntents`、`DefaultPageSize`、`MaxPageSize`、`StableSortColumn`（目前零消费）
- `WT/patterns/registry/search.yaml`：filterable 和 sortable
- `reports/S2a` 的映射表：WIRE 码的新编号

## 目标

1. **L3**：在 projection 包里，从 CapIR 的 `QueryIntents`、search Pattern 和 reporting 的 filters、sort_fields、max_page_size，派生每个读端点的 `FilterKeys / QueryKeys / Sortable / Pagination`。顺带修正 `capir/types.go:94` 中"defaults to 100"的注释与模板实际使用的 20 不一致的问题：以模板为准，或者统一改为由 CapIR 驱动，并在报告中说明选择。
2. **L4**：新增 `internal/projection/wire.go`。
   - 类型移植自 sc-mini；
   - `ReadShapes` **直接取 L2**，不移植 `wire_readshape.go`；
   - 产物写进 `data.projection.yaml` 的 `wire` 段。
3. **CrossCheck**：
   - 6 个形状一致性检查（WIRE-002、003、WRN-006、WIRE-004 的两条、PRES-WIRE-001、002）已经由 derive 在构造时保证。对每一条，二选一：删除，或改为一个回归测试。在报告里逐条写明选择和理由。审查纪律 §8.4 要求：同源函数的"自反检查"不能冒充不变量。
   - 其余检查（HTTP 词法、query 面、页面结构、pass 锁步）按 S2a 映射表的新码号实现。
4. **模板只读 L4**：v2 的 vue 和 vue-cap API 客户端，以及 Laravel 的 API Resource、路由，都改为从 L4 读取 path 和键集，不再自行重算。这一步要修改 S3b 的模板。
5. **G4 的遗留问题**：`findResField` 静默丢弃搜索列的行为，改为显式诊断。

## 不做

- stats 和 breakdown 的 StatsShape 数据来源（S4 接通，本任务只保留类型）。
- command 和 export 的 Source（S5、S5b 补齐）。

## 验收

- `rg -n "wire_readshape|ReadShape\(" WT/internal` 的结果中，ReadShape 只有一个构造点，位于 projection 包内。
- 负例：保留下来的每个 WIRE 码都有一个 `negative_patch` 用例。
- 单向性：用 `go list -deps` 检查，`internal/lower` 不依赖 projection 的 Wire 部分。若两者在同一个包里，改用一个不导出 Wire 的子包来证明。
- `data.projection.yaml` 的 golden 包含 `views`、`entities`、`wire` 三段。
- v2 编译出的 `examples/crm`，Vue 侧的 API 客户端里不再出现硬编码的 path 模板，用 `rg` 检查。
- conformance 全绿。

## 交付物

- 代码、golden、`reports/S3c.md`（含 CrossCheck 逐条处置表）
