# 已定决策（执行时不得推翻）

**As-of：** 2026-10-03（执行计划修订）
**来源：** 与用户的设计讨论（逐条确认）。S0-adr 任务会把本文整理成父项目的正式 ADR。

本文是**为什么这样做**，各任务文件是**怎么做**。执行中如果发现本文与代码事实冲突，停下来报告，不要自行改决策。

---

## §0 被否决的路线

旧计划（`SC/docs/archive/plans/merge-sc-into-parent.md`，历史来源）主张"复制包 + 改写 import + 以 sc-mini 的 BIR 为准补进父项目"。它的三条前提经核实都不成立：

1. **"WireContract = 父项目的 Projection"不成立。** 父项目 `internal/projection` 是数据投影（PS 消费集 ∩ field-security 授权）。父项目根本没有 WireContract 和 CrossCheck。
2. **"诊断码冲突风险低"不成立。** 父项目内部定义与旧测试已经漂移：父项目旧测试把 `PAT-002` 用于重复 pattern；registry 定义的 `PAT-002` 实为参数格式错，宿主前置不满足是 `PAT-003`。应校准测试与规范，而不能沿用旧测试的命名；sc-mini 的 `ACT-001..010` 与父项目 spec 的 `ACT-001/002` 也撞号。
3. **"把 BIR 对齐到 sc-mini"违背父项目设计。** 父项目 BIR 只有 83 行，语义在 28 个 Go Pattern 里；sc-mini BIR 有 541 行，把 Actions/Services/Metrics/Scopes 都放在 BIR。

"新建第三个项目"也被否决：那会是第 5 份副本（本机已有 `software-compiler-pattern-composition`、`software-compiler-spec-rc1` 两个半途停下的分叉），两边各要迁一次，golden 和 conformance 基线也会断档。

## §1 底座与基础决策

| # | 决策 | 内容 |
|---|---|---|
| D-base | 底座 | 仓库用父项目。前半段（BIR、Pattern 与合并代数、CEL、spec/theory、conformance、SRA）保留父项目的；后半段吸收 sc-mini 的 TIR、DP/Wire、CrossCheck、target 及分析机制，按父项目契约重新落地。Renderer 只读 TIR 是可保留的边界；现有两仓 lowering 仍读 BIR，父项目 CapIR 不含完整字段信息，跨后端共享 helper 也尚未证明可移植。先由 S3-0 批准输入契约、行为矩阵和目标差异，再经 ADR 确认实现路线 |
| D-bir | 语义落点 | 薄 BIR；Kernel 字段和关系语义由编译前半段规范化进入 CapIR，业务能力由 Go Pattern 展开。sc-mini 放在 BIR 里的概念，改由 Pattern 参数、`capabilities` 注册表或 CEL/闭集谓词表达 |
| D-expr | 表达式 | CEL 与闭集谓词并存。判据：表达式只在一个运行时求值 → CEL；必须同时编译进多种语言（前端、SQL、后端 guard）→ 闭集谓词。CEL 用在需要前端可见的位置时，必须发投影降级诊断（spec §4.2 的 `EXPR-PROJ-001` / `CAP-PROJ-001`） |
| D-target | 目标 | 多目标，编译器不绑定任何目标。父项目 `render/pipeline/crud_backend.go` 把 Laravel 文件种类写死在 Go 里，`crud_backend_vm.go` 在 Go 里拼 PHP 字面量；这类写法要换成 sc-mini 的方式：`target.yaml` 写词汇表（`language.types`、`storage.*`、`paths`），`overlays/registry.yaml` 写 `scope/slot/once/optional` |
| D-engine | 模板引擎 | Jet（父项目现有）。sc-mini 的 `text/template` 模板改写成 Jet 语法 |
| D-output | 输出方式 | 渲染到 staging 并写 manifest（含 sha256），把旧输出中标为 `once` 的文件拷回 staging（标记 preserved），再原子发布。契约：不在 manifest 里、也不是 `once` 的文件，在发布时会被清掉 |
| D-dp | DP 与 Wire | WireContract 归入 DP，作为 DP 的 L4。DP 分四层，见 §2 |
| D-freeze | 环境 | PARENT 工作区冻结；迁移只在 worktree `integrate/sc-mini` 中进行 |
| D-verify | 验证 | sc-mini 的 run.sh 迁移，但不用 shell；按 T0/T1/T2 分层，扩展父项目的 Go `scc conformance`，见 §9 |

## §2 DP 统一模型

DP 回答：页面要呈现什么数据，编译器就编出供给它的 API；数据切片受业务规则、用户权限和请求限定的约束，因此不需要手写页面 API。

- **L1 每个视图的读写投影**：PS 消费集 ∩ 授权。读侧和写侧分开投影。来源：父项目 DP 两层计划的 Phase 1–2。
- **L2 每个实体的聚合（ReadShape）**：由 L1 派生，方向不可逆。字段沿用 sc-mini 命名 `ListKeys / GetKeys / AuthTrimmed`，再加上 `FieldAuthorizations`。来源：DP 计划 Phase 3。
  - 🔴 **口径裁决（owner，2026-10-12）**：**L2 取「PS 视图授予的并集」（窄）**，不取「输入契约基线」（宽）。
    核心准则：**BIR 是业务基石，PS 是产品设计；PS 决定页面呈现什么，也就是由需求决定 API 应该返回什么。**
    权威实现参照 `~/Projects/sc-mini/internal/pass/wire_readshape.go`（*"The sets are unions of what the
    views declare — a response shape nobody declared is how phantom keys and silent drift get in"*）。
    实装：`projection.DeriveV2FromPS`（有 PS 时）+ `projection.DeriveV2`（无 PS 时的兜底，对应 sc-mini
    *"an API surface that outlives its screens keeps its shape"*）。
  - 🔴 **三类输入（owner 裁决，2026-10-12）**：① PS 声明且配页面；② **PS 声明但无页面（仅 API，
    预留给第三方）—— 仍走 `DeriveV2FromPS`，L2 仍是窄的**；③ 无 PS 声明 —— 走宽基线兜底。
    ⚠️ 「预留第三方的 API」**也在 PS 中声明**，不引入受众/可见性概念：
    **无页面的 API 可对内也可对外，只要鉴权通过即可**（鉴权统一走 `AuthorizationFromCapIR`）。
- **L3 请求限定**：filter、sort、pagination 的闭集。来源：DP 计划 Phase 4（推迟到 S3c），以及 sc-mini 的 `tir.Source.QueryKeys / FilterKeys / Pagination`。
- **L4 线缆形状（WireContract）**：method、path、response、stats cells、block 结构。来源：sc-mini `tir/frontend.go` 中的 `WireContract / ViewShape / Source / StatsShape / Cell`。
- **编译期分两段**：
  - Lower 之前：`projection.Derive` 产出 L1–L3，驱动 Lower。
  - Lower 之后：`wire.Wire(dp, backendTIR, frontendTIR)`（由 `internal/projection/wire` 提供） 产出 L4。
  - L4 只读，**绝不回流到 Lower**。
- **产物**：`data.projection.yaml` 分三段：`views`（L1）、`entities`（L2，含 L3）、`wire`（L4）。
- **两条硬约束**：
  1. DP 语义只写在 `internal/projection`，lowering 只消费；
  2. L2 是 Wire 读侧的唯一来源，**不移植** sc-mini 的 `internal/pass/wire_readshape.go`。
     - ⚠️ **限定词（owner 澄清，2026-10-12）**：这条约束说的是**不搬代码**
       （DP 语义只写在 `internal/projection`），**不是「不采纳其语义」**。
       该文件已被 owner 指定为 **L2 口径的权威参照**，其规则已实装为
       `projection.DeriveV2FromPS`（见上方 `:39` 的口径裁决）。
       ⛔ 读本条时**不得**据此推断「sc-mini 的 L2 语义未被采纳」。
- **角色语义以父项目为准**：DP 计划的 D2（角色条件可读 → 编译期不裁，由运行时 SRA 按主体过滤）比 sc-mini 的静态 `write_only/sensitive` 裁剪更完整。
- **分析轨**独立声明消费集合，共用授权分拣规则，不复用 PS 的消费结果作为查询上限。catalog 和查询字段由业务可查询契约与当前主体授权相交；未显示在页面上的合法字段仍可查询，sensitive/write_only 和越权字段拒绝。运行时行级授权同时作用于聚合输入。

## §3 Service

依据：`PARENT/theory/BM-SPEC.md` §3，"读模型复用投影代数，写/事件/回调走 Declared Service"。

- **command（写，有副作用）**：
  - 声明放在 BM-Spec §3 的 `capabilities:` 注册表：`kind: service`，`usable_in: [action_effect]`。
  - 本轮只允许 Action effect 引用；computed / validation 留待后续 RFC，不进入本轮可解析闭集。通过 Action 挂到实体上。参数 `from: selection|input`，其中 `selection` 固定为 `[]id`。
  - CapIR 新增 `ServiceCap`（放在 `EntityCapabilities.Services`）；TIR 沿用 sc-mini 的 `tir.Service`（含 `ContractFile/ImplFile`）。
  - contract 每次编译都重写；impl 是 `once`，路径由 target 的 slot 决定（实现绑定属于 Target，不进 BIR）。
  - Laravel 产物：`app/Services/Generated/XxxContract.php` 和 `app/Services/Xxx.php`（once）。
  - 这补上了 `PARENT/theory/BCT.md` 中"手写代码如何在重编译中幸存，仍待机制设计"的缺口。
- **export（只读）**：
  - 归 DP 的导出投影。列取 L1 读投影（声明的列 ∩ 字段授权），过滤归 L3。
  - 能力声明扩展 `import-export` Pattern 的 `ImportExportCapabilities`，增加 `columns / filters / format / scope.range`。这个字段目前在 pass/render/templates 里零消费。
  - sc-mini 的手写 selection 钩子默认不迁移：改用 CEL 或闭集 scope 表达；本轮不为 export 引入独立 Service 引用位置；定制 Service 只能作为 S5b 的 Action effect 使用，其他接入留待后续 RFC。

## §4 Metrics

- 升级父项目的 `reporting` Pattern，**不在 BIR 里加 metrics 块**。现状：`patterns/registry/reporting.yaml` 是 `proposal-draft`，`MetricCap.Expression` 是一段自由 DSL 字符串，`Reporting` 在 CapIR 下游零消费，不能据此推断实现成本低；跨方言语义与结果验收由 S4 负责。
- `reporting.metrics` 采用 sc-mini 的结构 `{name, agg, field, date_field, unit, filter}`：
  - `agg` 是闭集：`count / count_distinct / sum / avg / median / min / max`；
  - `filter` 用闭集谓词；
  - 删除自由 DSL `expression`。理由：metric 要编译到多种 SQL 和 stats，属于多语言投影（D-expr）。
- `reporting.dimensions` 增加 `via`、`bucket`；删除 `data_type`，它可以由字段类型推导。
- `reporting.ranges` 采用 sc-mini 的 Range（`calendar/rolling`、`period`、`window_days`、`offset`）。待 RFC 决定：一个 stat-bar 跨多个实体时，各宿主上同名 range 的定义必须完全一致，否则报诊断（推荐）；另一选项是改成应用级词汇（会加厚 BIR，不推荐）。
- `filters / sort_fields / max_page_size` 在 DP 中归 L3。
- sc-mini 的 `MET-001..026` 按父项目命名空间重新编号（S2a）。

## §5 Breakdown

- 写法：`reporting.breakdowns: [{name, metric, group_by}]`。只引用同一宿主上的 metric 和 dimension，不重复写聚合，这样"卡片数字和表格数字不一致"在编译期就能查出。
- TIR 沿用 sc-mini 的 `tir.Breakdown`（`GroupColumn / Bucket / ViaJoin / RuntimeSet`）。
- PS 的 `breakdown-table` 区块引用 breakdown 名；DP L1 做授权检查（被聚合的字段若被裁掉，报诊断）；L4 生成数据源路由。
- 已预留的码：PS 引用了 reporting 中不存在的 metric，触发 `PRES-PROJ-005`（见 `reporting.yaml` 第 54/169/240 行、`docs/RFC-0XXX-data-projection-interface.md` 第 163–175 行）。

## §6 WireContract

见 §2 的 L4。补充：

- 包：`internal/projection/wire`，与 L1–L3 分包并导出编译调度入口；lower 不依赖 Wire。
- CrossCheck：
  - sc-mini 的 WIRE-002/003、WRN-006、WIRE-004（两条）、PRES-WIRE-001/002 这些形状一致性检查逐项验证能否由 DP 构造保证；已证明的删除或降为回归护栏，未证明的保留独立 CrossCheck，尤其不能要求 writable-only 读回预填。
  - 其余 WIRE 码（HTTP 词法、query 面、页面结构、pass 锁步、analytics）保留为 DP 码族的子段，前缀由 S0-adr 决定。
- 模板只读 L4：
  - vue / vue-cap 的 API 客户端直接从 `Sources` 取 path 和 keys；
  - Laravel 的 API Resource `toArray` 输出 ListKeys/GetKeys，再加上 SRA 运行时的 `visibleFields` 过滤。

## §7 Action

- 落在父项目已设计好、但还没实现的 Canonical Action Contract 上（`PARENT/docs/superpowers/plans/2026-08-13-palantir-ontology-action-roadmap.md` §3）：Pattern 是书写主视图，Action Contract 是派生出来的只读视图，**不新增 BIR 的"暴露声明"块**。
- 合并后的判定公式。服务端按固定顺序求值，保证错误码稳定：

  ```
  allowed = authorization ∧ parameters_valid ∧ case_allowed(lifecycle from + when)
          ∧ preconditions ∧ action_guards ∧ binding_complete
  UI 可见 = PS 场景 ∧ allowed 中可投影到前端的部分
  ```

- sc-mini `actions:` 各字段的去向：
  - `list|get|create|update|delete` → crud Pattern 新增 `actions` 子集参数，默认 5 个全开；catalog（lookup 宿主）同样默认 5 全开（Q1 裁决，2026-10-09：字典表需要支持后台维护，收紧走显式 `actions: [list]` 声明，sentinel/display 列保护不变）。
  - `filters/sorts` → search Pattern 的 filterable/sortable，在 DP 中归 L3。
  - `export` → §3。
  - `command` → 路线图 §3.1 的显式 Action enrichment，`effects` 引用 capabilities 中的 service。
  - `method/path` 覆盖 → 不迁移，由 L4 的命名约定统一生成。
- CapIR 新增 `ActionContract`：字段取路线图 §3.3 的最小集，再加上 sc-mini 的 `kind` 和 `bindings`。`EndpointCap.Actions` 降为派生出来的兼容字段。目前零消费的 `ActionGuard` 合取进对应的 Contract。
- preconditions 分两种：
  - 闭集谓词：前端 disabled，服务端 422；
  - CEL：只在服务端执行，并发投影降级诊断。
- 命名切片（scope）放在哪里由 RFC 决定。候选：search Pattern 的 `saved_views` 改为编译期声明；lifecycle 的每个 state 自动派生同名切片。
- 码：sc-mini 结构类的 `ACT-*` 改到 `PAT-*`（crud `actions` 参数）和 `CAP-*`（command/service）；`ACT-*` 留给 Action Contract 的合并冲突。

## §8 Presentation 与 Interaction Pattern

- 视图种类扩为 `list|form|detail|dashboard`，加上 `mode: create|edit`。这会推翻 DP 计划 F5/F6 的前提，所以放在 S3 做，届时 L2 的 GetKeys 与 ListKeys 正式分开。
  - ⚠️ **进度修正（2026-10-12）**：**S3 早已交付，但本项尚未落地** ——
    - `kind` 当前仍只有 `list|form`（`schemas/presentation.spec.schema.yaml:45`），
      **`detail` 与 `dashboard` 尚未纳入**
    - `mode: create|edit` 的载体 `tir2.Page.Mode` **已存在**（`internal/tir2/frontend.go:27`，
      注释 "Not emitted yet"），**缺的是生产者**（需 PS schema 先有该字段）
    - ⚠️ **「GetKeys 与 ListKeys 正式分开」仍未实现** ——
      `internal/projection/psdriven_test.go` 已把该不变量收窄为 v1 路径的适用范围，
      但 v2 尚未真正分开两套键集
    ⇒ 本项**不是「已做」也不是「未规划」，而是「计划覆盖了、实现未跟上」**
- **跨槽关系分三类**（用户已采纳，需要修订 `PARENT/theory/INTERACTION.md` §2.3 和 §9）：
  - **规则绑定类**：`conditional-reveal / enable-disable / read-only / conditional-required / range-gating`。
    - 需要服务端执行的形态，必须写 `binding: <BIR constraint>`，PS 里不写条件。
    - effect 是闭集 `disable / reveal / hide / require / confirm`。
    - 序关系不可投影（PRES-048）：range-gating 只由服务端执行，并发降级诊断。
  - **纯呈现类**：`filter-linkage / master-selection / selection-action / badge-count`。只能引用视图内已声明的槽位，条件只能用闭集谓词。
  - **归业务层**：`derived` 归 CEL computed，`cascading-select` 归 lookup 的 filter，`default-value` 归 BIR 默认值。
- **规则因场景而异时**，判据是："如果有人绕过这个页面直接调 API，结果算不算业务错误？"
  - **算**：规则留在 BIR，但限定作用域：
    - 按状态 → lifecycle `field_rules`（父项目已有）；
    - 按角色 → field-security `writable_by`；
    - 按业务操作 → 该场景就是一个独立 Action，constraint 加 `on: [action]`（sc-mini 只有 precondition 支持 `on`，需要扩展到 validation）；"不可改 x"写成 x 不在该 Action 的入参契约（L1 写投影）里，服务端返回 422。
  - **不算**：PS interact 允许写 `advisory: true` + `when`，限制如下：
    - 只能收紧（require / readonly / disable / confirm），不能隐藏 BIR 必填的字段，不能解除 BIR 约束，冲突时报 error；
    - `when` 只能用闭集谓词，只能引用视图内的字段；
    - 每条 advisory 发一条 info 级降级诊断"仅前端生效"。
- `layout`：5 种 mode **全部迁移**（side-main、dbl-side、stack-2、stack-3、nsew），arrange 支持 stack/row/grid，最大深度 3。layout 归原子壳的容器族；在 INTERACTION.md 中登记它与 split-pane 的分工：layout 只管几何分区，split-pane 带 master-selection 语义。layout-showcase 一并迁移，作为验收样例。
- blocks：
  - stat-bar、breakdown-table 只引用 reporting 中的名字，由 DP 供数；
  - filter-bar 对应 filter-bar 壳 + filter-linkage，字段闭集来自 L3；
  - related-list 只声明展示，数据由 PS `includes` 声明（DP），默认独立请求。
- `annotate` 不迁移（YAGNI）。
- 命名冲突：父项目 `internal/pattern/interaction.go` 的 `InteractionRule` 指 Pattern 之间的非单调交互，改名为 `PatternInteraction`；"Interaction Pattern"这个名字留给呈现侧。
- 呈现层 Pattern 和业务 Pattern 一样，用父项目的方式：registry YAML 加 Go Expand。
- 管线顺序：

  ```
  PS Load → Interaction Expand → DP Derive(L1–L3) → Lower → DP Wire(L4) → Render
  ```

  PS 不再作为 Lower 之后的 overlay。

## §9 验证分层（替代 run.sh）

- **T0 编译器层**（与 target 无关，硬闸门）：
  - IR golden（含 `data.projection.yaml`）；
  - manifest 声明的负例："基础样例 + YAML 补丁 + 期望码"，替代 sed；
  - 确定性；
  - 闭集覆盖；
  - 原来对前端产物的 grep 断言，改写为对 Frontend IR 和 L4 的断言。
- **T1 target 静态层**：
  - `target.yaml` 新增 `verify:`，声明构建和静态检查命令；
  - once ABI 拆两半：契约签名 golden 放在 TIR 层（与 target 无关），"手写实现在新契约下仍能编译"作为 T1 检查；
  - SQL 方言 golden 放在这一层。
- **T2 行为层**：
  - HTTP 场景写成 YAML，可以引用 L4（如 `keyset_equals: wire.read_shapes.<E>.list_keys`）；
  - `target.yaml` 新增 `runtime: {prepare, start, ready, reset, stop}`；
  - 一部分场景由 WireContract 自动派生（键集闭合、被裁字段不出现、缺参返回 422、selection 的数组/空数组/标量三种情况）；
  - 手写场景只保留业务语义：度量恒等式、窗口偏移、补零、守恒、生命周期、export bind。
- golden 和基线协议沿用 sc-mini 的纪律。父项目的 `examples.sh` 废弃。

## §10 已知的编号冲突（S2a 统一处理）

- `PRES-PROJ-005`：已被 `reporting.yaml` 和 RFC-0XXX 预留为"聚合了未声明的 metric"。DP 计划 D2 打算把它用作 warning，必须改用别的编号。
- `PAT-002/003`：父项目的 `TestExpandEntity_DuplicatePattern`、`TestExpandEntity_MultiPatternMerge` 与 registry 的语义定义不一致；另核对 `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` 的 fixture 失败原因。
- `ACT-001/002`：sc-mini 与父项目 spec §5 撞号。
- sc-mini 的码共 233 个，前缀包括 PRES、BIR、MET、WIRE、REG、REL、ACT、SVC、SCP、WRN、PAT、I18N、REN、SCM、PRES-WIRE、IR，全部按父项目命名空间（`spec/06-processing-and-diagnostics.md`）重新编号。

## §11 修订后的执行与验收边界

- S1 先建立授权元数据传递、Resource 运行时过滤和真实 HTTP 跨角色验证，再保留角色条件字段；DP 本身不是运行时安全边界。S1 的 L2 保留完整结构，阶段性 `GetKeys ≡ ListKeys`，S3a 引入 detail 后再拆分。
- S2b 负责 once 写入/保留，T12a 负责 `abi` 声明、TIR 子集提取和比较；S3b 的注册表加载兼容二者。
- S3a 在编码前给出 PS、L1–L3、TIR、Wire 的无环包依赖图；包可达性和直接 import 都须验证，不能以未导出函数代替依赖隔离。
- v1 回归持续阻断；v2 已交付批次同样阻断，未迁移能力显式 pending。测试按名称及失败原因比对 S0 基线，减少旧失败不能抵消新增失败。
- T12a 验证机制与 v1 既有能力等价；T12b 随 S4/S5b 迁移新增场景。S3d 只依赖 T12a，不等待新增能力；切换必需验证 skipped 必须为零。
- 主体条件字段的 HTTP 键集断言使用独立场景授权预期，静态 ReadShape 只是候选上界。无授权字段必须缺席；缺参场景先满足授权条件。
- S3d 前记录提交 SHA、v1/v2 产物快照与恢复方法，改名删除后的 v2 产物逐字节一致。代码删除可通过 Git 快照恢复，不宣称不可回退。
- 诊断码唯一映射由 S2a 维护，S4 RFC 引用并确认；变更同步映射表，不得并行另定命名空间。

## §12 跨项目实证后的迁移约束

- S3-0 提前于 ADR/S1，盘点 Kernel、Pattern、Lower 和模板的真实行为；本轮审查只提供发现，不代替完整报告审批。
- CapIR 必须承载 lowering 所需的可移植语义快照。普通字段、复合类型参数和关系语义由前半段规范化提供，不能强行归入 Pattern；不复制 sc-mini 含物理表名的 CapIR。
- v1 等价包括生命周期独立 transition 路由、直接更新状态的拒绝规则、分页 envelope、CEL、关系、权限以及 decimal/money/quantity/address 的存储与响应契约；不得等 S5b 或 Gin 新增任务才处理。
- target 机制拆分语言表达式和 SQL 方言能力，unsupported 必须报错；共享 Go helper 不能作为 Laravel 实现。父项目金额不退化为 float64/REAL。
- Receipt → SalesOrder 硬编码 hook 等现有专用行为必须有声明来源或经用户明确批准移除；当前缺陷与迁移回归分别登记。
- 聚合闭集接受不代表所有执行路径支持。metrics 的 median→COUNT(*) 实证必须作为迁移负向参照，S4/S7 按结果逐操作验收。
- 分析运行时成本按完整请求时编译依赖闭包估算，部署不依赖开发机绝对路径或本地源码 replace。
