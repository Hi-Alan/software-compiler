# S3c — DP L3 请求限定、L4 WireContract、CrossCheck 逐项裁决

As-of: 2026-10-08 · 分支 `integrate/sc-mini` · 提交链 eafaa51 → e29410d → 5a3ea98 → 6671033 → a54416c → b5f313e → 88d4c67

## 0. 目标完成情况

| # | 目标 | 状态 |
|---|------|------|
| 1 | L3 补全 DeriveRequests 并接入编译调度；capir 分页注释修正 | 完成（eafaa51） |
| 2 | L4 `internal/projection/wire` 子包；产物 `data.projection.yaml` wire 段；单向性 | 完成（e29410d） |
| 3 | CrossCheck 7 条逐条裁决（构造保证 / 独立保留 / 延后记录） | 完成（6671033，见 §3） |
| 4 | 模板只读 L4：vue v2/vue-cap API 客户端、Laravel resource 从 L4 读 path 与键集 | 完成（b5f313e） |
| 5 | G4 遗留：`findResField` 静默丢弃搜索列 → 显式诊断 | 完成（88d4c67） |

不做（按计划）：StatsShape/BreakdownShape 数据来源（S4）、command/export Source（S5/S5b）——类型已备位，无生产者。

## 1. 架构落点

- **编译两段**：Lower 之前 `projection.DeriveV2` 产出 L1–L3 驱动 `lower.Lower(cap, proj)`（internal/compile/compile.go）；Lower 之后 `wire.Wire(dp, backendTIR, frontendTIR)` 产出 L4，诊断并入 `check.Diagnostics`，契约写入 `proj.Wire` → `data.projection.yaml` 的 `wire:` 段。
- **L3 接线模式**：DP 单源（键名 + 顺序）× lower 物理（Column/Type/Computed）join。`internal/lower/fields.go` 的 readShape 是纯 join：物理索引覆盖 DP 全部字段，键集成员与顺序完全归 DP；缺 DP 条目、键不可派生、AuthTrimmed 记录与 lowering 分类不一致均报错。护栏 = DP `AuthTrimmed` 集合与 lower `RuntimeFields` 判定集合相等校验（fields.go:130）。
- **list endpoint 请求面**：`internal/lower/endpoint.go` 从 DP L3 复制 `Requests`（Filter/Query/Sortable/SearchKeys）+ `Pagination`（mode/caps/StableSortKey）；无 DP 请求面报错。
- **L4 读侧唯一来源**：wire 的 ReadShapes 逐字取 DP L2（wire.go:234），不重派生；list sources 的 query intents 由 L2 收窄；list 行字段全键对 L2 校验（money/quantity 卫星键、复合前缀、reference 裸 id）；form sources 对 catalog L2 校验 lookup 键集 `[id, display, sentinel]`。
- **产物**：6 个 golden `internal/compile/testdata/v2ir/*/data.projection.yaml` 均为 `views:/entities:/wire:` 三段。

## 2. 分页基线选择归因（capir/types.go 修正）

原注释（types.go:94）称 "defaults to 100"，与实际行为矛盾。事实链（S3-0 §8 F7）：CapIR 分页 caps 目前**无 pattern 生产**（merge 携带、无 Expand 设置），全部 capability IR 上为零值 → 请求面由 target 词汇表声明的默认值驱动 → crud pattern 声明的基线 **default 20 / max 100**（patterns/registry/search.yaml pagination note）是当前唯一生效来源。types.go:96-104 注释已改写为这一因果链；tir2/endpoint.go 的 RequestSurface 注释同步（"caps come from DP L3, crud baseline 20/100"）。

## 3. CrossCheck 七条逐项处置表

| 检查 | 处置 | 机制 | 理由 |
|------|------|------|------|
| WIRE-002 source view ↔ read shape | **构造保证 + 回归护栏** | `listRowFields` 逐键对 L2 校验（wire.go），不可交付键直接报错；`TestWireRejectsUndeliverableKeys` | source 键集本身由 L2 收窄派生，不可能分叉；测试固化该保证 |
| WIRE-003 form submit keys ↔ entity write keys | **构造保证 + 回归护栏** | `formSources` submit 键 = POST/PUT intents 派生 | 同源派生，自反检查无增量信息，不保留 |
| WIRE-003 form lookup keys ↔ catalog shape | **构造保证 + 回归护栏** | `formSources` lookup 键对 catalog L2 校验 `[id, display, sentinel]` | 同上；`TestWireRejectsUndeliverableKeys` 覆盖 |
| WIRE-004 stats shape ↔ entity keys | **类型备位，延后至 S4** | StatsShape 已定义，无生产者 | 无数据来源即无分叉面；强行检查是空转 |
| WIRE-004 breakdown shape ↔ entity keys | **类型备位，延后至 S4** | 同上 | 同上 |
| WIRE-001 source (method, path) ↔ backend routes | **独立保留** | `checkSourcesAgainstRoutes`（wire.go），frontend faces × backend face 交叉验证；负例 `wire.x6.negative_patch.wire.lookup_without_route` | frontend 的 API faces 与 backend routes 是**可分叉的两个独立面**——这是验证而非假设。引入 PS 后 faces 会脱离 crud 1:1 模式，此检查届时是唯一防线。front (method, path) 表静态（routeActions map），backend 侧对 endpoints 验证（strip /api、item /:id、action 闭合），非同源函数自反 |
| WRN-006 pagination envelope ↔ target vocabulary | **延后记录** | PaginationShape 键名字段保留但 v2 留空 | envelope 键名归属 target 词汇表声明（S3b V1 裁决），PS 接入时启用 |

**诚实性声明**：WIRE-014/015（interaction 类）同样延后至 PS 接入。所有"构造保证"项保留测试作为回归护栏，但不伪装成独立检查——检查的独立性来自被验证的两侧可以独立演化，WIRE-001 满足，其余不满足。

**负例接入**：`internal/conformance/negativepatch.go` 增加 `Pipeline` 字段使 v2 专属码可入 conformance；`conformance/extensions/wire.x6/`：Category(crud)+Item(crud) 的负例把 Category patch 成 lookup pattern（display_field/sentinel_field），lookup 的 detail source 无 GET /:id 路由承载 → WIRE-001 触发，conformance 51/51。

## 4. 模板只读 L4

- **接线方式**：`render/v2/pipeline.go` 增 `Renderer.Wire` 字段 + `SetWire`（避免 ~20 处测试签名改动）；nil wire → 空键集 → required overlay 空输出报错，即天然强制。EntityContext 增 `WireListKeys/WireGetKeys`（按名 join 物理 ReadKey，缺失报错）；FrontendAPIContext 增 `WireList/WireDetail/WireSubmit`（`:id` → `${id}` 转换）。
- **laravel.v2 / laravel-cap.v2 `resource.php.jet`**：toArray 键序来自 `.WireListKeys`，键值 join 物理 ReadKey。
- **vue.v2 / vue-cap.v2 `api.ts.jet`**：list/detail/submit path 常量逐字来自 wire sources；`detailPath.replace(':id', String(id))` 服务 get/update/remove/transition/derive。
- **单向性证明**：`TestWireIsReadOnly`（wire_test.go）对 Wire 前后的 frontendTIR 深比较快照，证明 L4 不回写 frontendTIR.Types。
- **实证**：crm v2 编译产物 api.ts 中 path 均为 wire sources 字面值；resource toArray 键集与 wire read shape 一致；两模板 overlay 均 0 处硬编码 `/api/` 路径（grep -c 为 0）。

## 5. L2 基线扩展与 FA 语义收敛（golden 归因）

- **baseline.go 两处扩展**（均属"无 PS 时 CapIR 是消费代理"原则）：(a) catalog 实体 DisplayField/SentinelField 结构键补进 L2（v1 lookup 键集要求）；(b) CapIR list 页声明列聚合进实体 L2（led-erp `grand_total` 即来源）。扩展前 lookup-demo 曾出现"reference 加入 catalog display join"的越界派生，已按 S3-0 矩阵"reference 返回裸 id"删除。
- **FA 语义收敛**（led-erp data.projection.yaml 18 行 drift 归因）：`runtimeAuthorizations` 用 **D2 Reachable 子集**（与 lower 的 RuntimeFields 同判定，JudgeRoleIntersection）填 FieldAuthorizations；旧的 `NewProjection` D1 原始分类与 D2 可达分类并存且自相矛盾，收敛后以 D2 为准。属正确变化，非回归。

## 6. 边界与验收清单

- `go list -deps ./internal/lower | grep projection/wire` → **0**（lower 不依赖 wire）
- `go list -deps ./internal/projection/wire | grep internal/bir` → **0**；`./internal/lower | grep internal/bir` → **0**
- ReadShape 生产构造点 grep：仅 `internal/lower/fields.go:133`（tir2，join DP L2）与 `internal/projection/wire/wire.go:234`（wire，逐字 DP L2）两处，且均为 DP 驱动，无第三派生路径
- 硬闸门：`go build -o /tmp/scc-wt ./cmd/scc && /tmp/scc-wt conformance` → **50/50**；`--extension wire.x6` → **51/51**（含 `wire.x6.negative_patch.wire.lookup_without_route`）
- `go test -count=1 ./...` → 全绿（18 ok，无失败，无新增）
- golden：6 个 v2ir fixture 的 data.projection.yaml 均三段齐备；v2_ir_test 增三段断言 + pending 改为 `["dp:l1","dp:l4","ps:overlay","ps:interaction"]`

## 7. G4 修复（88d4c67）

v1 渲染层 `toController`（internal/render/pipeline/crud_backend_vm.go:427）原对搜索列白名单做 declare-and-drop：`findResField` 找不到即静默丢弃。渲染层无诊断 bag，故采用**显式 error**：endpoint 声明的搜索列必须可对实体 response shape 解析，否则编译失败；`crud_backend.go:93` 调用点错误传播。golden 无变化（x6 fixture 未声明 search_fields）。
