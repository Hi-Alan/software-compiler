# Target 通用性审计报告（总报告）

- 日期：2026-10-13（09:19–09:50 PDT）
- 委托人：owner
- 执行：team-lead 派发三路只读审计代理（audit-core / audit-pattern / audit-render），lead 对写入本报告的每一条发现独立复验（Read 核对文件:行号与代码片段）
- 分报告（已落盘同目录）：
  - `target-genericity-audit-2026-10-13-A-core.md`（核心层，5 发现）
  - `target-genericity-audit-2026-10-13-B-pattern.md`（Pattern 层，8 违例 + 1 存疑 + 1 按设计）
  - `target-genericity-audit-2026-10-13-C-render-template.md`（render + templates，42 发现）

---

## 0. 结论（先行）

> 2026-10-20 指针：42 条逐条复验与整改批次见 [target-genericity-remediation-2026-10-20.md](target-genericity-remediation-2026-10-20.md)；A1–A4 裁决草案见 [DECISION-2026-10-20-target-genericity-architecture.md](DECISION-2026-10-20-target-genericity-architecture.md)。

**原则成立性判断：本项目编译器的 target 通用性处于「机制已通、策略半外置」状态。**

- v2 主管线（`internal/render/v2` + `templates/*.v2/target.v2.yaml`）已把类型拼写、列类型、聚合/CAST/分桶方言、分页键、路径槽位、验证/运行期声明外置为 target 数据，且 `gin.v2` 的 target 文件明言 "Nothing in internal/ knows that gin exists"——**目标形态已被第二个 target 部分实证**。
- 但**策略外置覆盖不全**：路由传输前缀（`/api`）、路径参数形态（`:id`）、资源命名（pluralize/snake_case）、类名/客户端函数名配方、谓词→目标语言编译、SQL 骨架、舍入/列类型的 v1 绑定， today 全部或部分留在 Go 里。**换 target 时这些决策必须改 Go 代码**——正是本次判据要抓的违例。
- 违例集中在两条轨迹：**v1 管道（`internal/render/pipeline`）是系统性违例区**（16/31 条 C 域违例在 v1，且都有 v2 修复态可抄）；**v2 管道剩余违例是「词汇表缺口型」**——target.v2.yaml 有机制、无条目（R-27 覆盖度盘点）。

**数量**（口径见 §1）：违例 **42 处代码点**（阻塞 6 / 重要 18 / 次要 18），存疑 4，按设计 9，正面范式约 12 项。

---

## 1. 审计口径与方法

### 1.1 判据（owner 2026-10-13 三原则）
1. 编译器本身不与具体某个 target 的技术栈、实现策略、系统架构绑定，应具有通用性；
2. target 的具体实现完全由 render + template 完成，template 中可编写公用函数完成该 target 的策略选择；
3. render 也应尽量保持通用性。

操作化判据（沿用本仓库架构记忆）：**换 target 会变吗？**（会变 ⇒ 属 target 词汇表/template）；**机制还是约定？**（约定→target，机制→编译器）；AGENTS-01.md §3 分层表（IR 禁框架词法；Renderer 只读 Target IR 不回读 Business IR）；§8（新增 Target = Renderer + 注册 + templates 目录；扩展 action/字段类型只改 Jet overlay + registry.yaml）。

### 1.2 分派与范围（三路互不越界）
| 代理 | 范围 | 违例 | 阻塞/重要/次要 | 存疑 | 按设计 |
|---|---|---|---|---|---|
| audit-core | internal/ 18 包（IR/Pass/Lower/Compile/Expression/Analytics/Projection/Presentation/…） | 4 | 1/1/2 | 1 | 正面 7 |
| audit-pattern | `internal/pattern`（71 文件）+ `patterns/registry`（30 yaml）+ `schemas/` | 8 | 2/3/3 | 1 | 1 + 正面 10 |
| audit-render | `internal/render`（engine/registry/overlay_registry/pipeline/v2）+ `templates/` 9 目录 | 31 | 3/14/14 | 3 | 8 |
| **合并去重** | A-F4 与 C-R-11 为同一发现的两侧（target.go:585-599 方言闭集） | **42** | **6/18/18** | **4** | 9 |

### 1.3 仓库状态口径（重要）
- 审计执行期间 HEAD 因另一会话的 R31/R32 提交从 `fd94a77` 前移至 `ddd4fef` 再至 `7935bf2`。**本报告全部 file:line 证据由 lead 在复验时对当期工作区重新读取确认**；分报告 ① 节各自记录了其审计时点。
- 在途未提交改动（另一会话 R31）：`internal/conformance/*`、`conformance/extensions/analytics.x6/*`。F2 的测试钉住文件 `internal/analytics/window_paramlayout_test.go`（未跟踪）与 F2 修复相关，已标注。
- 三个代理全程只读（git 零写操作）；本总报告与三份分报告是本次审计唯一写入物。

### 1.4 复验纪律
- 每条写入本报告的发现，lead 均以 Read/Grep 独立核对（非转述代理结论）；代理报告中的「注释声称」均回到代码事实。
- 「全仓无调用者 / 零命中」类结论均经两种检索手段核实（内容 grep + 文件名 Glob）。
- 结论强度不超证据强度：「v2 已修」指 v2 对应文件已读核实，**未经运行时验证**（只读纪律）；「换 target 必须改 Go」为静态判据结论，非第二 target 实测（gin 仅部分落地）。

---

## 2. 跨层主线（五个决策的多份拷贝）

违例不是散点，而是**同一个决策在多层各持一份**。修复必须按决策同批消除，只改一处会留下不一致。

### 主线 1：`/api` 传输前缀（阻塞，跨 A/B/C 三域）
| 角色 | 位置（lead 已实） | 性质 |
|---|---|---|
| 发射源 ×2 | `internal/pattern/crud.go:156`、`internal/pattern/search.go:164`（`Base: "/api/" + path`） | pattern 层写死，进入 Capability IR |
| 原样透传 ×2 | `internal/lower/frontend.go:18`、`internal/pass/lower.go:150` | 消费者（无判断） |
| 硬编码裁剪/拼接 ×4 | `internal/projection/wire/wire.go:610,634,668,727` | 第二份硬编码；WIRE-001 误报可致构建失败（compile.go:339/353-354） |
| **数据推导（正面范式）** | `internal/render/v2/context_actions.go:549-557`（`routePathOf` 按 `ep.Path` 定位剥离） | 正确形态已存在，wire 修复可直接复用 |
| golden 固化 | `frontend.ir.v2.yaml:110,113`（`base: /api/orders`）、`data.projection.yaml` 多处、conformance 期望 `capability.ir.yaml` | 修复须同批更新 |
| 测试钉住违例 | `internal/pattern/crud_test.go:291`（断言 `Base == "/api/customers"`） | 修复须同批更新 |
| target 侧口子 | **无**（四份 target 清单均无 api/route 前缀词汇；`numeric.rounding` 的「缺省即加载失败」范式可复用） | B5 词汇表缺失型 |

判定：阻塞——换 base 不叫 `/api` 的 target 必须改 pattern 层 Go + 全部 golden + wire/render。反例形态已在仓内：`registry_merge_test.go:191` 的 `Base: "/api/v2/quotes"` 会被 wire.go:610 的 `TrimPrefix("/api")` 剥成 `/v2/quotes` 而误报。

### 主线 2：`:id` 冒号路径参数形态（阻塞）
- 发射：`crud.go:136`（`"/" + path + "/:id/edit"`）、`attachment.go:109,116`（`+ "/:id"`、`+ "/:id/preview"`），且 `attachment.go:103,110,117` 直接用字面 `"id"` 与 `routeParam()` 命名参数双约定并存。
- 下游第三份：`internal/projection/wire/actions.go:271-279`（`base + "/:id"` 等）；render v2 把通用 `id` 回译命名参数（`context_actions.go:223-224`）。
- registry yaml 同款：`crud.yaml:188`。
- target 侧无 `path_param_style` 词汇。冒号形态是 Vue-router/Laravel 约定；换 `{id}`/`{order_id}` 形态必须改 Go。

### 主线 3：资源命名与类名/函数名配方（重要）
- 命名函数两份真相（DRY 破防）：`internal/pattern/naming.go:44-50`（`pluralize(toSnake)`）与 `internal/naming/naming.go:58-71`（`TableName/FKName/ResourcePath`，自称 cross-target），pattern 包不 import 后者（grep 实）。
- v2 后缀策略在 Go：`context.go:308/500`（`+"Controller"`）、`context_service.go:83`（`+"Contract"`）、`context_export.go:89`、`context_reporting.go:515`（`+"Resource"`）；客户端函数名：`context_frontend.go:264-270`（`fetchXStats`/`fetchXBreakdownY`）。
- v1 类名策略在 Go：`crud_backend_vm.go:442,659-669,737`。
- target.v2.yaml 无命名词汇条目；`context_service.go:105-115` 的 `sortParamsRequiredFirst` 注释自认「target 的拼写决定（PHP 可选参数规则）」却实现在 Go——C2 判据的教科书反例。（附带：`ServiceParamView` 的 `PHPName/PHPType` 字段名本身即 PHP 形态渗入共享 view。）

### 主线 4：Go 内拼装目标语言源码（重要，v1 系统性 + v2 残余）
v1（`internal/render/pipeline`，均有 v2 修复态可抄）：
- `crud_backend_vm.go:683-704` `phpRoundingExpr`——七种舍入模式绑定 PHP 表达式（`PHP_ROUND_HALF_UP`/`floor`/`ceil`/`(int)`）。
- `crud_backend_vm.go:341-357` `toMigTable`——TIR 列类型绑定 Laravel Blueprint 词（`foreignId`/`bigint`/`decimal`）。
- `crud_backend_vm.go:193-203/616-634/754-759`——PHP 数组/字符串字面量拼装（`phpParamMap`/`phpAssocMap`/`phpStrList`）。
- `crud_backend_vm.go:419-435`——Eloquent 关系词（`hasMany`/`belongsTo`）在 Go。
- `crud_backend.go:272-281`——通用 backend recipe 硬编码 laravel 模板名与 `app/Contracts/CurrentSubject.php` 路径；`crud_backend.go:35-45` Go 内 Laravel 路径默认值；`crud_backend.go:347` `'nullable'` 字面量。
v2 残余：
- `context_frontend_action.go:313-366` `frontDisabledAtom`——闭集谓词编译为 JS 表达式（v2 最大单块，target 侧无钩子，需先设计词汇形态）。
- `context_frontend.go:137-139` `tsPath`（`:id`→`${id}`）、`context_frontend_action.go:262,267`（`[row.id]`/`row.`）——JS 语法拼装。
- `context_reporting.go:245-491`——SQL 骨架拼装，文件头 10-17 记录了 sc-mini 裁定「range×metric 矩阵只有 Go 同时持有两者」（违例 + 已登记裁定双标，待 owner 对撞判据②）。

### 主线 5：方言集合闭集在 Go（次要/存疑）
- `internal/analytics/sqlgen.go:45-51`（`Dialects = [sqlite, mysql]` 无条件双发）+ `internal/render/v2/target.go:585-594`（loader 校验闭集）。
- **拼写数据已外置**（gin.v2 target.v2.yaml 的 aggregates/key_cast/buckets，且 gin 文件自述「generic driver composes the dialect pair as one closed set」），但**集合本身**新增引擎须改两处 Go。A 域记存疑、C 域记违例（次要）；lead 裁定记违例（次要）+ 归属待 owner 裁决。

---

## 3. 分层违例详表（阻塞/重要；次要见 §3.3 与分报告）

### 3.1 阻塞（6）
| # | 位置 | 违例 | 修复方向（含谁读它） |
|---|---|---|---|
| 1 | pattern/crud.go:156；search.go:164 | `/api` 进 CapIR | target.v2.yaml 增 `transport.api_prefix`；pattern 只产无前缀语义 base；消费点 lower/frontend.go:18、pass/lower.go:150 |
| 2 | wire/wire.go:610,634,668,727 | `/api` 第二份硬编码 | 改用 Wire 作用域内 `baseByAPI/baseByEntity`（wire.go:235-240）推导；`attachReporting` 传入宿主 base；同批更新 wire_test/actions_test fixture |
| 3 | pattern/crud.go:136；attachment.go:109,116 | `:id` 冒号形态 + 双参数约定 | `path_param_style` 词汇；CapIR 只带行寻址语义；同批改 wire/actions.go:271-279 与 render 回译点 |
| 4 | pipeline/crud_backend.go:272-281 | recipe 硬编码 laravel 模板名/路径 | 走 paths 槽位 + target 侧命名（laravel.v2 已全量声明，可抄） |
| 5 | pipeline/crud_backend_vm.go:683-704 | 舍入模式绑定 PHP | 语义串传模板，模板侧生成（v2 修复态：`laravel.v2/overlays/form_request_store.php.jet` + `numeric_input.php.jet`，lead 已读） |
| 6 | pipeline/crud_backend_vm.go:341-357 | 列类型绑定 Blueprint 词 | `storage.column_types` 词汇表（v2 已有，缺项即败） |

### 3.2 重要（18，按主题归并）
| 主题 | 代表位置 | 说明 |
|---|---|---|
| 斜杠形态双轨 | crud.go:149（`path`）vs search.go:138（`"/"+path`） | merge.go:67 键为 `Resource\|Path` ⇒ 静默重复 endpoint；已固化进 conformance 期望（`capability.ir.yaml:11-38` 三个 endpoint）；统一取无前导斜杠（backend golden `path: orders` 为证），同批更新 golden 与 registry_test.go:421-429 过期注释 |
| 命名约定内置 + 双拷贝 | naming.go:44-50；internal/naming/naming.go:58-71 | 进 `resource_naming` 词汇（缺省保值保 golden 稳定）；两份合一 |
| CapIR schema PHP 词法 | schemas/capability.ir.schema.yaml:105-110（`required: [kind, expression, php]`） | Go 模型 `capir.ExpressionRule`（types.go:470-478）无该字段、全仓零产物；违反 AGENTS-01 §3；同时暴露 schema↔Go 无漂移断言 |
| v1 路径/类名默认值 | crud_backend.go:35-45；crud_backend_vm.go:442,659-669,737 | laravel 约定即默认值；laravel/target.yaml 未全量声明（「可覆盖」与「默认即某 target」双轨） |
| v2 后缀/函数名配方 | context.go:308/500；context_service.go:83；context_export.go:89；context_reporting.go:515；context_frontend.go:264-270 | 命名策略无 target 钩子（R-27 缺口清单） |
| PHP 参数排序 | context_service.go:105-115 | 注释自认 target 决定却在 Go |
| v1 PHP 字面量 ×3 | crud_backend_vm.go:193-203/616-634/754-759 | v2 修复态：`laravel.v2/overlays/controller.php.jet:115-119`（lead 已读：模板 range 拼装）与 `laravel-cap.v2/methods/list.php.jet:27,43` |
| Eloquent 关系词 | crud_backend_vm.go:419-435 | 关系词表外置 |
| 'nullable' 字面量 | crud_backend.go:347 | 随列 fragment 走词汇 |
| JS 谓词编译 | context_frontend_action.go:313-366 | v2 最大单块；需先设计「闭集谓词 × 每 target 拼写」词汇形态（存疑 R-42） |
| JS 路径/属性语法 | context_frontend.go:137-139；context_frontend_action.go:262,267 | `${id}`/`row.` 拼装移模板侧或词汇 |
| SQL 骨架 | context_reporting.go:245-491 | 附 sc-mini 裁定；与判据②冲突待 owner 对撞（存疑 R-41） |
| 词汇表缺口盘点 | R-27（C 报告 ④） | 已覆盖 10 域；缺口：命名策略、JS 谓词编译、JS 语法、方言集合、模板内公用函数机制 |
| 六环双轨 | actiongate.go（SixRingSpec/EvaluateActionGate/RunAction）vs templates/laravel.v2/overlays/action_controller.php.jet:39-46 | Go 侧规格唯一消费者是 actiongate_test.go（lead grep 实）；改模板顺序无任何 Go 侧检查——双轨无机械联动 |
| window Layout 拼写 | analytics/window.go:121-124（Go 参考时间词法入 manifest） | 注释自称 "not a language spelling" 与代码事实相反；Kind 已承载语义，Layout 冗余；删字段或移 storage 词汇；注意 R31 在途测试钉住 |

### 3.3 次要（18，摘要）
- 注释/文档失真：requests.go:18-21（分页基线注释错引 search.yaml；事实：20 来自 crud.yaml:60、100 来自 search.yaml:91，且 mode token page 与注册表 offset 不一致）；masterdetail.go:101（Laravel/foreignId 词法）；registry_test.go:421-429（历史陈述未随 merge 键变更更新）；search.yaml:286（`snance_case` 笔误）+ saved_views_route 在 Go 不存在。
- registry yaml 写死 target 约定：crud.yaml:141（`api_base: "/api/{resource_path}"`）、:188（`:id/edit`）、:278/:301 示例。
- 死代码/死字段：engine.go:172-176 `TargetPaths`（全仓无调用者，lead grep 实）；tir/types.go:112 `PHP` 字段（无生产者/消费者）+ backend.ir.schema.yaml:72。
- target 身份分支轻量版：globals.go:9-35（php/vue 二值 helper 集）；onceabi.go:159（`Method:"execute", Returns:"array"` 硬编码）；context.go:523（`_invariant` 键名）。
- v1 无分页词汇（list.php.jet 硬编码 `paginate(20)`；v2 已有，正面对照）；formPayloadKeys 双轨（context_frontend.go:836-850）。
- 测试焊死（C7，修复须同批解）：bigint_test.go:78-105（跨 target 循环断言 Laravel 路径 + `$table->bigInteger`）；prohibited_test.go:98-101（同类；v2 `prohibited_target_test.go:152-168` 已改 HasSlot 条件断言——正面修复范式）；numeric_rounding_test.go:127-181（把 R-16 焊进测试）。

---

## 4. 正面范式（修复的着陆模板，均已 lead 读实）

1. **gin.v2 target.v2.yaml 全词汇表**：language.types / storage.column_types / aggregates / key_cast / buckets / numeric / action(model_class, cel_types) / pagination(size_key 等) / paths（含命名配方 `Store{{ .Entity.Name }}Request`）/ verify(T1) / runtime(T2)；「an IR fact this file cannot spell is a build failure rather than a silent gap」。
2. **numeric.rounding（RFC-0017）**：target.yaml:9-18 明写 "Rounding is this target's convention, never a compiler built-in: omitting it is a load error"——「约定进 target.yaml、缺省即败」机制已落地，`/api`/`:id`/命名修复复此形。
3. **pagination 词汇（laravel.v2）**：size_key/page_key/default/max 由 target 定，IR 只带语义 caps。
4. **SQLVocabulary 注入（analytics）**：方言经消费者侧接口 + `*render/v2.Target` 结构满足；双测试执行禁令（sqlgen_test.go:209+）；「spells NO SQL type name」经代码核实成立。
5. **routePathOf 数据推导**（context_actions.go:549-557）：前缀剥离按 endpoint 自身路径定位——主线 1 的 wire 修复直接复用。
6. **v2 模板侧修复态三例**：controller.php.jet:115-119（PHP 数组 range 拼装）、form_request_store.php.jet + numeric_input.php.jet（narrow() 模板生成）、laravel-cap.v2/methods/list.php.jet:27,43。
7. **结构性无 target 分支**：ExpandContext（registry.go:55-59）无 target 字段 ⇒ expander 结构上不可能按 target 分支；render engine.go/registry.go/overlay_registry.go 零 target 身份分支。
8. **Renderer 不回读 Business IR**：render 全目录 grep 零命中（§3 合规）。
9. **tir2 拼写禁令**（spelling_test.go:19-58，struct tag 级）+ lowering 侧 /api 所有权线守住（lower/reporting.go:86-87）。
10. **RenderTouches 语义键契约**（contract.go:8-26）+ 图标语义键→target 映射（crud.go:161 `Icon: "entity"` → vue/target.yaml `icons: entity: user`）。
11. **SCC_UNSUPPORTED 诚实声明 + T1 把守**（gin.v2 routes.go.jet:27-35 + target.v2.yaml:284-293）：未实现能力显式声明而非静默。
12. **v2 pipeline_test.go:16-113**：合成 fixture target 测通用性，target 专属断言归 target 专属测试。

---

## 5. 文档声称 vs 代码事实（漂移清单）

| 声称 | 位置 | 事实 |
|---|---|---|
| 「边界机器可检查：对 bir/tir/schemas 词法扫描」 | theory/BCT.md:113 | **未实现**（lead 双手段核实：内容 grep + 文件名 Glob；现存 4 道护栏测试均在 render/tir2/lower，bir/tir(v1)/schemas 无覆盖）——B-P-05/06 因此漏网 |
| 「前缀是 frontend bases 携带的 transport lexicon（数据所有）」 | wire.go:628-630 | 代码持第二份硬编码（610/634/668/727） |
| 「Layout 不是语言拼写」 | window.go:117-120 | `"2006-01-02 15:04:05"` 即 Go 参考时间词法 |
| 「分页基线是 crud 的声明基线（search.yaml）」 | requests.go:18-21 | 20 来自 crud.yaml:60、100 来自 search.yaml:91；mode token 与注册表 offset 不一致 |
| 「known pre-existing defect… merge aborts with PAT-CONFLICT-001」 | registry_test.go:421-429 | 失败分支内的历史陈述；现行 merge 键为 `Resource\|Path`，硬冲突已变静默重复（测试今日通过） |
| 「indexes endpoints by Resource alone」 | 同上 | 已改为 `Resource\|Path`（merge.go:67） |
| 「此为目标拼写决定」 | context_service.go:105-110 | 自认正确，但实现在 Go（应外置） |

---

## 6. 修复路线图（建议，按「同批消除」分组）

**P0-1 `/api` 决策移交（1 批）**：pattern 产无前缀 base → wire 4 处改推导（抄 routePathOf）→ 同批更新：crud_test.go:291、wire/actions 测试 fixture、frontend.ir/data.projection golden、conformance 期望 capability.ir.yaml。新增 `transport.api_prefix` 词汇（laravel 声明 `/api`、gin 声明空/按挂载）。
**P0-2 `:id` 形态移交（1 批）**：`path_param_style` 词汇 + wire/actions.go + render 回译点 + attachment.go 的 `"id"` 字面统一。
**P0-3 v1 三大块**：R-01/R-16/R-18 按 v2 修复态落 v1，或按 v1 退役时间表（存疑 R-40）标注 legacy 并不再新增——**需 owner 先裁退役时间表**。
**P1-4 斜杠统一**：search.go:138 改无前导斜杠；conformance golden + registry_test 注释同批。
**P1-5 命名外置 + DRY**：`resource_naming` + 后缀/函数名词汇；pattern 与 internal/naming 两份合一（注意 golden 稳定：缺省保值）。
**P1-6 schema 净化**：删 capability/backend schema 的 `php` 与 tir 死字段；补 schema↔Go 模型漂移断言（挂 bir/schema_consistency_test.go 既有范式）。
**P1-7 v2 目标语言编译外置设计**：frontDisabledAtom（R-42 设计先行：闭集谓词 × 每 target 拼写）、tsPath/row.、SQL 骨架（R-41 对撞判据②）。
**P1-8 window Layout**：删 Layout（Kind 足够）或移 storage 词汇；与 R31 会话协调 window_paramlayout_test.go。
**P2-9 注释/文档修正**（§5 全表）；**P2-10 死代码清除**（TargetPaths、PHP 字段）；**P2-11 测试焊死解除**（随对应修复同批）；**P2-12 词法扫描落地**（BCT.md:113 声称成真，负例范式参照 roles.go_test.go:151-158）；**P2-13 Jet 模板内公用函数机制**（引擎级缺口，需 RFC——判据②明言 template 可写公用函数，当前引擎不支持）。

---

## 7. 待 owner 裁决（存疑 4 + lead 新增 2）

| # | 议题 | 证据要点 |
|---|---|---|
| O1 | 分页 query-key 闭集归属：wire 轨硬编码 `page/page_size`（requests.go:66/70、wire.go:354-373，自称 "portable query intents"）vs gin 词汇 `size_key: per_page` | 两轨拼写不一致；「可移植协议」解读可辩护，但 gin 词汇表的存在说明项目意图是 target 所有；需裁 wire 轨闭集是否也进词汇表 |
| O2 | dialect 闭集归属（A-F4/C-R-11） | 数据已外置、集合在 Go；gin target 文件自述双方言为 generic driver 概念 |
| O3 | attachment 存储后端封闭集 `{local, s3, oss}`（B-P-09） | 厂商名进编译器封闭集但无渲染消费者；是否需 target 覆盖口子 |
| O4 | v1 退役时间表（C-R-40） | 决定 16 条 v1 违例是修还是标 legacy |
| O5 | reporting SQL 骨架 vs 判据②（C-R-41） | sc-mini 裁定（context_reporting.go:10-17）称矩阵只有 Go 同时持有两者；未做模板侧可行性实验 |
| O6 | 词汇表缺口是否阻塞第二 target（C-R-27/R-42） | gin 已部分工作说明缺口可绕行；但命名/谓词/JS 语法缺口意味着第三个 target 仍需改 Go |

---

## 8. 未覆盖区域（如实声明）

- `internal/conformance`：三路均未纳入（lead 抽查：其 laravel/vue 字样均为「一致性套件选择具体 target 执行 T1/T2」的测试设施选择，按设计；但**语义断言只在 laravel+vue 上跑过**这一覆盖度事实值得登记）。
- templates/ 各 target 的 skeleton/ 静态内容未逐文件审计；v1 steps/driver 语义仅审至「无 target 身份分支」层面。
- `internal/render/v2` 的 context_export/context_documentflow/context_query/context_composite 仅按相关行抽查，未全文通读。
- 「换 target 必须改 Go」均为静态判据结论；第二 target（gin）的行为实证超出本次只读审计范围。
- A8 业务知识泄漏轴仅抽样（词法 + 通读），未发现核心写死业务规则；穷举需 owner 定义抽样集。

---

## 9. 附录

- 分报告 A/B/C（同目录）：各自含完整取样方法（grep 模式 + 目录全集 + 穷举性声明）、逐条证据（代码片段）、正面案例、存疑与未覆盖。
- 本总报告引用的每个 `文件:行号` 均经 lead 复验读取；复验中发现并修正的代理表述：① registry_test.go:421-429 注释为失败分支内历史陈述而非当期事实（B-P-03 的「注释失真」实为「过期史料」，当期缺陷是静默双形态）；② `context_actions.go:549-557` 是数据推导而非第三份硬编码（B-P-01 的「第三次剥离」表述据此精确化）；③ A-F4 与 C-R-11 为同一发现两侧，合并计数。
