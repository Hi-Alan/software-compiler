# Target 通用性审计报告 C：render + templates 层

- 审计代理：audit-render（只读）
- 日期：2026-10-13
- 范围：`internal/render/`（全部：engine/registry/overlay_registry/pipeline v1/v2）与 `templates/`（全部 9 个 target 目录：gin.v2、laravel、laravel-cap、laravel-cap.v2、laravel.v2、vue、vue-cap、vue-cap.v2、vue.v2）
- 不含：`internal/pattern`、`internal/analytics`、`internal/tir*`（另由 audit-core / audit-pattern 负责；仅在判据需要时引用其结论）
- 判据来源：owner 2026-10-13 三条判据 + AGENTS-01 §3（Renderer 只读 Target IR，绝不回读 Business IR）/ §8（新增 Target = Renderer + 注册 + templates 目录；扩展 action/字段类型/约束不改 Go 渲染逻辑，只改 Jet overlay + registry.yaml）

---

## ① 口径与取样方法

**仓库状态口径**

- HEAD = `ddd4fef`（lead 消息中的 fd94a77 已过期，以实际为准）。
- 工作区在途改动仅 `internal/conformance/*` 与 `conformance/extensions/analytics.x6/*`，属另一会话 R31，未触碰、未纳入审计判读。
- 本审计全程只读：未创建/修改/删除任何仓库文件（本报告是唯一写入物，且写在 reports/ 目录而非源码树）。

**管线口径**

- v1 = `internal/render/pipeline/`（tir.BackendIR/FrontendIR + Jet overlays + registry.yaml + target.yaml steps/driver），opt-in 遗留路径。
- v2 = `internal/render/v2/`（tir2 Target IR + target.v2.yaml 词汇表 + overlays/registry.yaml + scope/slot/once/abi），`compile.Run` 默认 PipelineV2（compile.go:88-90）。
- 「v1/v2」两轨的所有对比结论均基于上述实际代码路径，不基于文档声称。

**检索方法**

- 所有命中用 Grep 工具检索（本机 shell grep 为 toybox shim，会假阴性，未使用）。
- 每条发现均已用 Read 打开「文件:行号」核对属实；报告只写读过的行。
- 检索模式包括：target 名/身份分支（`gin|laravel|vue|tdesign` 在 internal/render 的 Go 文件内）、目标语言字面量（`'` 拼接、`$table->`、`hasMany`、`=>`、`${`、PHP/Jet 关键字）、Business IR 回读（render 包内 tir/业务类型引用）、模板继承/公用函数机制、Jet 全局 helper 使用面。
- 测试文件（`_test.go`）纳入 C7（golden/测试焊死）判读；生产代码与测试分开标注。

**三态定义**

- 违例：违反 owner 判据或 AGENTS-01 §3/§8，或使「换 target」必须改 Go。
- 按设计：与判据一致、或文档登记的有意边界。
- 存疑：证据不足以定论，或依赖仓库外决策（退役时间表、设计裁定）。

**严重程度定义**

- 阻塞：直接破坏「换 target 只改 templates/」的核心承诺，且在当前默认管线（v2）仍然成立，或 v1 中同类问题规模最大。
- 重要：明确的策略外置缺口，换 target 需改 Go，但有明确修复方向。
- 次要：卫生问题、死代码、双轨痕迹、测试焊死，不阻塞换 target 但侵蚀机制纯度。

---

## ② 发现总表

共 42 条：违例 31（阻塞 3 / 重要 14 / 次要 14）、按设计 8、存疑 3。
按严重程度分组；类别：C1 引擎通用性 / C2 机制vs策略 / C3 Go 拼目标语言 / C4 回读 Business IR / C5 模板策略能力 / C6 双轨重复 / C7 测试焊死。

### 阻塞（3）

| ID | 文件:行号 | 类别 | 三态 | 修复方向 |
|----|-----------|------|------|----------|
| R-01 | internal/render/pipeline/crud_backend.go:272-281 | C3/C7 | 违例 | current_subject 发射改为 target.yaml 路径声明 + 泛名模板；v2 已按此修复 |
| R-16 | internal/render/pipeline/crud_backend_vm.go:671-704 | C2/C3 | 违例 | 舍入模式→PHP 表达式移入 target 词汇表；v2 已按此修复 |
| R-18 | internal/render/pipeline/crud_backend_vm.go:341-385 | C3 | 违例 | 列类型→Blueprint 词移入 target 词汇表（storage.column_types）；v2 已按此修复 |

### 重要（14）

| ID | 文件:行号 | 类别 | 三态 | 修复方向 |
|----|-----------|------|------|----------|
| R-02 | internal/render/pipeline/crud_backend.go:35-45 | C1/C2 | 违例 | Laravel 路径默认值移入 laravel/target.yaml（laravel.v2 已全量声明 paths 槽位） |
| R-06 | internal/render/v2/context.go:308,500（+context_export.go:89、context_reporting.go:515） | C2 | 违例 | `Controller`/`Resource` 后缀命名改 target 词汇条目（如 naming.controller_suffix） |
| R-07 | internal/render/v2/context_service.go:83,105-115 | C2 | 违例 | `Contract` 后缀 + 参数排序改 target 词汇；排序属 PHP ABI 规则应外置 |
| R-08 | internal/render/v2/context_frontend.go:264-270、context_frontend_action.go:425-430 | C2 | 违例 | 客户端函数名配方（fetchXStats 等）移 templates 侧或词汇表 |
| R-14 | internal/render/pipeline/crud_backend_vm.go:190-203 | C3 | 违例 | PHP 数组字面量改模板 range 拼装；v2 已按此修复（controller.php.jet:115-119） |
| R-15 | internal/render/pipeline/crud_backend_vm.go:614-635 | C3 | 违例 | 同上；v2 已按此修复（laravel-cap.v2/methods/list.php.jet:27,43） |
| R-17 | internal/render/pipeline/crud_backend_vm.go:750-760 | C3 | 违例 | PHP 数组字面量改模板侧 |
| R-19 | internal/render/pipeline/crud_backend_vm.go:419-436 | C3 | 违例 | hasMany/belongsTo 改 target 词汇（relation 词表） |
| R-20 | internal/render/pipeline/crud_backend.go:347 | C3 | 违例 | `'nullable'` 字面量随列模板走 fragment |
| R-21 | internal/render/v2/context_frontend_action.go:313-366 | C2/C3 | 违例 | frontDisabledAtom 谓词→JS 编译需设计 target 侧钩子（见 R-42） |
| R-22 | internal/render/v2/context_frontend.go:137-139、context_frontend_action.go:262,267 | C3 | 违例 | `:id`→`${id}`、`[row.id]`/`row.` 等 JS 语法拼装移模板侧或词汇表 |
| R-23 | internal/render/v2/context_reporting.go:245-491 | C1/C2 | 违例（附文档裁定） | SQL 骨架拼装；文件头 10-17 记录 sc-mini 裁定「range×metric 矩阵只有 Go 同时持有两者」——违反判据但属已登记裁定，处置见存疑 R-41 |
| R-27 | templates/*（v2 target.v2.yaml 词汇盘点） | C5 | 违例 | 策略钩子缺口清单：命名策略、JS 谓词编译、前端函数命名均无 target 钩子 |
| R-31 | internal/render/v2/actiongate.go（vs templates/laravel.v2/overlays/action_controller.php.jet:39-46） | C6 | 违例 | 六环规格 Go/模板双轨无机械联动；唯一消费者是 actiongate_test.go |

### 次要（14）

| ID | 文件:行号 | 类别 | 三态 | 修复方向 |
|----|-----------|------|------|----------|
| R-03 | crud_backend.go:175-277、crud_frontend.go:132,146,166,173,176 | C3 | 违例 | 硬编码 `*.php.jet`/`*.vue.jet` 模板名改 registry/overlay 查找 |
| R-04 | internal/render/engine.go:172-176 | C1 | 违例 | TargetPaths 全仓无调用者（死代码），删 |
| R-09 | internal/render/v2/context.go:523 | C2 | 违例 | `_invariant` 键名约定移模板侧 |
| R-10 | internal/render/v2/onceabi.go:159 | C2 | 违例 | `Method:"execute", Returns:"array"` 移 target 词汇或 IR |
| R-11 | internal/render/v2/target.go:585-599 | C1 | 违例 | 方言闭集 sqlite\|mysql 硬编码在 Go；新方言必须改 Go |
| R-12 | crud_backend_vm.go:442,659-669,737 | C2 | 违例 | v1 类名策略（Controller/Request/Resource 后缀）同 R-06 |
| R-24 | internal/render/pipeline/globals.go:9-27,29-35,62-73 | C3/C5 | 违例 | php/vue 二值 helper 集按 manifest 键选择；quoteList/jsStringArray 即目标语言字面量 |
| R-28 | internal/render/v2/pipeline.go:67-73 | C5 | 违例 | Jet 无模板内自定义函数机制，新增公用函数必须改 Go 注册 |
| R-30 | templates/{laravel,vue,laravel-cap}/…/list.php.jet:11 等 | C5 | 违例 | v1 无 pagination 词汇（硬编码 `paginate(20)`）；v2 已有 pagination 词汇（正面对照） |
| R-32 | pipeline/paths.go + crud_backend.go:57-58 | C2 | 违例 | v1 路径双轨：Go 默认值 + target.yaml 可覆盖，laravel target.yaml 未全量声明 |
| R-33 | internal/render/v2/context_frontend.go:836-850 | C6 | 违例 | formPayloadKeys 与 lowering compositeKeys 双轨（文档自认临时态） |
| R-35 | internal/render/pipeline/bigint_test.go:68-105 | C7 | 违例 | 跨 target 循环断言 Laravel 路径+`$table->bigInteger`，新增 target 即红 |
| R-36 | internal/render/pipeline/prohibited_test.go:98-101 | C7 | 违例 | 跨 target 循环断言 Laravel 路径；v2 版 prohibited_target_test.go:152-168 已改 HasSlot 条件断言（正面修复范式） |
| R-37 | internal/render/pipeline/numeric_rounding_test.go:127-181 | C7 | 违例 | 跨 target 循环断言 PHP 舍入片段，把 v1 R-16 违例焊进测试 |

### 按设计（8）

| ID | 文件:行号 | 类别 | 说明 |
|----|-----------|------|------|
| R-05 | internal/render/engine.go（全文）、registry.go、overlay_registry.go | C1 | 引擎核心（CopyDir/ParseOverlays/ExecuteTemplate/ComposeFragments）与注册表零 target 身份分支；KnownKeys/Resolve/Preflight 纯机制 |
| R-13 | internal/render/v2/registry.go | C1 | LoadRegistry 加载期校验、resolveFragment 闭集解析——IR/契约闭集在 Go 是机制不是策略 |
| R-25 | internal/render/v2/php.go、go.go、js.go（pipeline.go:67-73 注册） | C3 | 纯转义器，文档登记的唯一词汇边界 |
| R-26 | internal/render/ 全目录 Grep | C4 | render 包零处回读 Business IR（§3 合规）；Renderer 只读 Target IR |
| R-29 | templates/{laravel,vue,laravel-cap}/registry.yaml + pattern_contract_test.go | C5 | v1 registry 覆盖 actions/columns/constraints/widgets/field_*/icons，护栏测试把守，符合 §8 |
| R-34 | templates/laravel.v2/overlays/form_request_store.php.jet + numeric_input.php.jet | C2 | v2 rounding 单轨：语义串传模板，narrow() PHP 类由模板生成（R-16 的修复态） |
| R-38 | internal/render/v2/pipeline_test.go:16-113 | C7 | 合成 fixture target 测通用性；target 专属断言归 target 专属测试，分工正确 |
| R-39 | templates/laravel.v2/overlays/action_controller.php.jet:267-440 + templates/gin.v2/overlays/routes.go.jet:27-35 + gin.v2/target.v2.yaml:284-293 | C5 | 六环在 laravel 模板真实实装（历史 ring1-5 `return null` 桩已修复）；gin 未实现能力以 SCC_UNSUPPORTED 显式声明且被 T1 检查把守 |

### 存疑（3）

| ID | 主题 | 说明 |
|----|------|------|
| R-40 | v1 退役时间表 | v1 违例（R-01/02/03/12/14/15/16/17/18/19/20/24/30/32/35/36/37）修复优先级取决于 v1 何时退役；仓库内未找到退役计划文档 |
| R-41 | reporting SQL 骨架能否模板侧表达 | R-23 附 sc-mini 裁定文档依据（context_reporting.go:10-17），但「矩阵只有 Go 同时持有两者」未做模板侧可行性实验；判据说「template 可写公用函数做策略选择」与该裁定冲突，需 owner 裁决 |
| R-42 | frontDisabledAtom 外置设计 | R-21 的修复需先设计「谓词→目标语言表达式」的 target 词汇形态（闭集谓词 + 每 target 一组拼写），Jet 无布尔代数是既成事实，设计成本未知 |

---

## ③ 逐条证据

### 阻塞

**R-01** crud_backend.go:272-281——通用 backend recipe 内硬编码 laravel 模板名与 laravel 路径：

```go
if vm.HasPermissions {
    if err := render.ExecuteTemplate(tmpls, "current_subject.php.jet",
        filepath.Join(outDir, "app/Contracts/CurrentSubject.php"), vm); err != nil {
```

消费点：`current_subject.php.jet` / `laravel_current_subject.php.jet`（laravel target overlays）+ 路径 `app/Contracts/CurrentSubject.php`、`app/Auth/LaravelCurrentSubject.php`。任何非 laravel backend target 走此 recipe 即产出 laravel 命名的文件。v2 已修（paths 槽位 + target 侧命名配方）。

**R-16** crud_backend_vm.go:683-704——七种舍入语义在此绑定 PHP：

```go
func phpRoundingExpr(mode, scaled string) string {
	switch mode {
	case "half_up":
		return fmt.Sprintf("(int) round(%s, 0, PHP_ROUND_HALF_UP)", scaled)
	case "away_from_zero":
		return fmt.Sprintf("(int) (%s < 0 ? floor(%s) : ceil(%s))", scaled, scaled, scaled)
```

消费点：`templates/laravel/overlays/form_request.php.jet:27`（×2）的 `{{ .Expr }}`。换 gin target 时此函数无法表达 Go 语义——v2 修复态见 R-34（模板侧 narrow()）。

**R-18** crud_backend_vm.go:341-357——TIR 列类型在此绑定 Laravel Blueprint 词：

```go
case "bigint":
    mc.Type = "bigint"
case "reference":
    mc.Type = "foreignId"
    mc.FKTable = c.RefTable
```

消费点：laravel migration 模板。v2 修复态：`storage.column_types` 词汇表（target.go ColumnType 查找，缺项即败）。

### 重要

**R-02** crud_backend.go:35-44——Go 内的 Laravel 路径默认值：

```go
func defaultBackendCRUDPaths() BackendCRUDPaths {
	return BackendCRUDPaths{
		Migration:   "database/migrations/{{timestamp}}_{{index}}_create_{{table}}_table.php",
		Model:       "app/Models/{{model}}.php",
		Controller:  "app/Http/Controllers/Api/{{controller}}.php",
```

`laravel/target.yaml` 未声明 soft_deletes_migration（laravel-cap 只补 policy）；默认值即 laravel 约定，新 backend target 要么 inherits 要么逐个覆盖。v2 对照：`laravel.v2/target.v2.yaml` paths 全槽位（含 `Store{{ .Entity.Name }}Request` 命名配方在 target 侧表达）。

**R-06** context.go:308 与 500——`Controller` 后缀命名策略在 Go：

```go
rv := RouteView{
    ...
    Controller:    ep.Resource + "Controller",
```
```go
c := ControllerView{
    Name:            ep.Resource + "Controller",
```

同类：context_export.go:89、context_reporting.go:515 的 `+"Resource"`。消费点：laravel.v2 routes/controller 模板、laravel-cap.v2。换 react/gin 时后缀规则不同则必须改 Go。target.v2.yaml 无命名词汇条目。

**R-07** context_service.go:83,105-115——`Contract` 后缀 + PHP 参数排序策略：

```go
ContractClass: class + "Contract",
```
```go
// This is the target's
// spelling decision: PHP treats a required parameter after an optional one as
// implicitly optional (a deprecation, and a broken contract)...
func sortParamsRequiredFirst(params []ServiceParamView) {
```

注释自认「target 的拼写决定」却实现在 Go——正是 C2 定义判据（PHP→gin 时能否只改 templates/）的反例。消费点：laravel-cap.v2 service 模板。

**R-08** context_frontend.go:264-270 + context_frontend_action.go:425-430——客户端函数名配方在 Go：

```go
func statsFetchName(entity string) string {
	return "fetch" + entity + "Stats"
}
```

同类：`breakdownFetchName`（fetchXBreakdownY）、`frontActionName`。注释称「page context 与 api context 派生同名故 import 与调用一致」——一致性论证成立，但命名配方本身是 target 策略（vue 用 fetchX，别的前端栈未必）。

**R-14** crud_backend_vm.go:193-203——PHP 数组字面量拼装（lead 已知线索）：

```go
func phpParamMap(params map[string]string) string {
	...
		parts = append(parts, fmt.Sprintf("'%s' => '%s'", name, typ))
```

消费点：`templates/laravel/overlays/controller.php.jet:108,112` 的 `[{{ .Params }}]`。v2 修复态：`templates/laravel.v2/overlays/controller.php.jet:115-119` 模板 range 拼装（见 R-34 证据）。

**R-15** crud_backend_vm.go:616-634——`phpAssocMap`（`'a' => 'b'` 有序字面量）：

```go
		sb.WriteString("'")
		sb.WriteString(p[0])
		sb.WriteString("' => '")
		sb.WriteString(p[1])
		sb.WriteString("'")
```

消费点：`templates/laravel-cap/overlays/methods/list.php.jet:24,40`。v2 修复态：`laravel-cap.v2/methods/list.php.jet:27,43`。

**R-17** crud_backend_vm.go:754-759——`phpStrList`：

```go
	quoted[i] = "'" + phpStr(s) + "'"
...
return "[" + strings.Join(quoted, ", ") + "]"
```

消费点：`templates/laravel/overlays/resource.php.jet:17`（roles 数组）。

**R-19** crud_backend_vm.go:419-435——Eloquent 关系词在 Go：

```go
	case "collection":
		m.Relations = append(m.Relations, modelRelationVM{
			Name:  rel.Name,
			Type:  "hasMany",
```

`belongsTo` 同（431）。消费点：`templates/laravel/overlays/model.php.jet:42-54`。

**R-20** crud_backend.go:347——`'nullable'` 字面量直出（列修饰词拼装在 Go，未经 columns fragment 词汇）。

**R-21** context_frontend_action.go:313-366——v2 仅存的大型目标语言生成，target 侧无钩子：

```go
	case "is_empty":
		return "String(" + read + " ?? '') !== ''", nil
...
	case "one_of":
		...
		return "![" + strings.Join(quoted, ", ") + "].includes(String(" + read + " ?? ''))", nil
...
	case "greater_than", "less_than":
		...
		return "!(Number(" + read + ") " + sign + " " + strconv.FormatFloat(bound, 'f', -1, 64) + ")", nil
```

闭集谓词（is_empty/equals/one_of/greater_than/…）→ JS 表达式全在 Go；注释自认「Jet 无布尔代数故挪 Go」（B-5 §8.5）。消费点：`templates/vue.v2/overlays/list.vue.jet:65` 的 `:disabled`。这是 v2 中违反判据②的最大单块：换前端 target 需改 Go。设计缺口见 R-42。

**R-22** context_frontend.go:137-139 + context_frontend_action.go:262,267——JS 语法拼装：

```go
func tsPath(path string) string {
	return strings.ReplaceAll(path, ":id", "${id}")
}
```
```go
		case "selection":
			out = append(out, FrontPayloadEntry{Key: b.Param, Expr: "[row.id]"})
		case "body":
			...
			out = append(out, FrontPayloadEntry{Key: b.Param, Expr: "row." + b.Field})
```

`:id`→`${id}` 是 JS 模板字符串语法；`row.` 前缀是 JS 属性访问。均为 Go 内目标语言拼写。

**R-23** context_reporting.go:245-491——SQL 骨架（SELECT/WHERE/GROUP BY/IN/CASE WHEN/1=1）在 Go 拼装。文件头 10-17 明记裁定：

```
// Like every context builder
// it is generic — it names no target and no dialect. The SQL composition
// lives here, in Go, not in the templates (the sc-mini ruling that the
// range × metric matrix is the intersection of two independent choices and
// only Go holds both at once)...
```

方言词汇（aggregates/buckets/key_cast）已外置到 target.v2.yaml（正面），但骨架本身违反「target 具体实现完全由 render+template 完成」——附文档依据故记违例+存疑双标（R-41）。

**R-27** 策略钩子缺口清单（C5 盘点结论）：v2 target.v2.yaml 词汇表覆盖 language.types、storage.column_types、storage.aggregates、storage.buckets、storage.key_cast、action.model_class/cel_types、pagination、paths、verify(T1)/runtime(T2)（gin.v2/laravel.v2 实证）；**未覆盖**：命名策略（Controller/Contract/Resource 后缀、客户端函数名——R-06/07/08）、JS 谓词编译（R-21）、JS 路径/属性语法（R-22）、方言集合本身（R-11）。Jet 无模板内自定义函数机制（R-28），故这些缺口当前只能靠改 Go 闭合——与 §8「只改 Jet overlay + registry.yaml」直接冲突。

**R-31** actiongate.go:3-9 自述与 templates/laravel.v2/overlays/action_controller.php.jet:39-46,267-440 双轨：

```
// This is the single source of truth for
// the gate's *semantics* in the v2 pipeline... The laravel endpoint
// template (overlays/action_controller.php.jet) mirrors this ordering
// exactly; the Go evaluator is what the unit tests prove...
```

Grep 证实 `EvaluateActionGate`/`RunAction`/`NewActionGateContract` 在非测试代码零调用——产物真相在模板，Go 侧规格唯一消费者是 actiongate_test.go。改 laravel 模板六环顺序不会破坏任何 Go 侧检查（双轨无机械联动）。

### 次要

**R-03** crud_backend.go:175-277 与 crud_frontend.go:132,146,166,173,176：recipe 内硬编码模板名（`scc_api.php.jet`、`*.php.jet`、`*.vue.jet`），未经 registry 查找。

**R-04** engine.go:172-176：

```go
// TargetPaths returns skeleton and overlays dirs for a target under templatesRoot.
func TargetPaths(templatesRoot, target string) (skeleton, overlays string) {
```

全仓无调用者（Grep 证实），死代码。

**R-09** context.go:523 `key = "_invariant"`：无字段约束的键名约定在 Go。

**R-10** onceabi.go:159 `sig := &ServiceSignature{Method: "execute", Returns: "array"}`：once ABI 的方法名与返回类型硬编码。

**R-11** target.go:585-594：

```go
	switch dialect {
	case "sqlite":
		v = spelling.SQLite
	case "mysql":
		v = spelling.MySQL
	default:
		return "", fmt.Errorf("target %s: storage dialect %q is outside the known set (sqlite|mysql)", ...)
```

方言闭集硬编码在 Go——新增 postgres 必须改 target.go。词汇表数据外置了，但集合本身没有。

**R-12** crud_backend_vm.go:442（`ep.Resource + "Controller"`）、659-669（Store/Update+Request）、737（+Resource）：v1 类名策略，同 R-06。

**R-24** globals.go:13-25：Jet helper 集按 manifest globals 键 `"php"`/`"vue"` 二值选择，quoteList（29-35）/jsStringArray（62-73）本身即 PHP/JS 字面量拼装——helper 集是 target 身份分支的轻量版。

**R-28** pipeline.go:67-73：v2 Jet 全局仅 join/phpStr/jsStr/goStr/pascal；Jet 引擎无模板内自定义函数机制，模板需要新公用函数时必须改 Go 注册——策略表达能力受引擎限制。

**R-30** v1 三 target 的 list 模板硬编码 `paginate(20)`；v2 已有 pagination 词汇（target.v2.yaml + context.go:619-649 buildPager 消费，正面对照）。

**R-32** paths.go BackendCRUDPaths/FrontendCRUDPaths 可被 target.yaml steps.paths 覆盖（机制正确），但 Go 侧默认值即 laravel/vue 约定（R-02/R-08 同类），且 laravel target.yaml 未全量声明——「可覆盖」与「默认即某 target」双轨。

**R-33** context_frontend.go:836-850 formPayloadKeys 与 lowering compositeKeys 各算一份键集合，注释/文档自认临时态；lowering 在 internal/pattern（audit-pattern 范围），此处登记双轨事实。

**R-35** bigint_test.go:78-105：`filepath.Glob("*", "target.yaml")` 跨 v1 target 循环，断言 Laravel 专属路径与词：

```go
		rel := "database/migrations/20000101000000_01_create_ledger_entries_table.php"
		...
		for _, want := range []string{
			"$table->bigInteger('amount_minor')",
```

新 v1 target（非 laravel）加入即红——把 R-02/R-18 焊进测试。

**R-36** prohibited_test.go:98-101：同类跨 target 循环断言 Laravel 路径。正面修复范式：v2 `prohibited_target_test.go:152-168` 已改为 HasSlot 条件断言（有槽位才断言路径），新 target 无槽位不红。

**R-37** numeric_rounding_test.go:127-181：跨 target 循环断言 PHP 舍入片段（`round(`/`floor(`/`ceil(`），把 R-16 焊进测试。

### 按设计（证据摘要）

- **R-05** engine.go 全文 176 行：CopyDir/ParseOverlays/ExecuteTemplate/ComposeFragments/ExecuteToString 零 target 分支；registry.go（KnownKeys/Resolve/Preflight/MapActionMethods）与 overlay_registry.go 纯机制。
- **R-13** registry.go：LoadRegistry 加载期校验（缺模板/未声明槽位即败）、resolveFragment 闭集。
- **R-25** v2/php.go、go.go、js.go：纯转义器（`phpStr`/`jsStr`/`goStr`），文档登记的唯一词汇边界；pipeline.go:67-73 注册。
- **R-26** render 全目录 Grep：零处引用 Business IR 类型/文档；Renderer 持有 Target + Registry + Wire + Contracts（pipeline.go:47-57），无 tir.Business* 回读路径。§3 合规。
- **R-29** v1 registry.yaml（laravel/vue/laravel-cap）覆盖 actions/columns/constraints/widgets/field_*/icons；pattern_contract_test.go 护栏。§8 合规。
- **R-34** laravel.v2/overlays/form_request_store.php.jet + numeric_input.php.jet：模板侧生成 narrow() PHP 类，消费 `{{ root.Rounding }}` 语义串——R-16 的修复态，rounding 单轨。
- **R-38** v2/pipeline_test.go:16-113：合成 fixture target（内存/临时目录）验证通用性；target 专属细节归 target 专属测试。
- **R-39** action_controller.php.jet:267-440 六环真实实装（GATE 常量 39-46）；gin.v2 routes.go.jet:27-35 SCC_UNSUPPORTED 诚实声明 + gin.v2/target.v2.yaml:284-293 T1 检查 `action_contract_is_declared_not_silently_dropped` 把守。

---

## ④ 正面案例与词汇表机制覆盖度盘点

**正面范式（v2 target 即数据）**

1. `templates/gin.v2/target.v2.yaml` + `overlays/registry.yaml` + `routes.go.jet`/`validation.go.jet`/`model.go.jet`：全词汇表声明；SCC_UNSUPPORTED 诚实声明（routes.go.jet:27-35）且被 T1 把守（target.v2.yaml:284-293）；舍入以语义串传给 `scc.NumericRule` 而非 Go 拼 Go 代码。
2. `templates/laravel.v2/target.v2.yaml`：paths 全槽位（命名配方如 `Store{{ .Entity.Name }}Request` 在 target 侧表达）；action.model_class `App\Models\{entity}`；cel_types；pagination；verify/runtime。
3. `templates/laravel.v2/overlays/form_request_store.php.jet` + `numeric_input.php.jet`：R-16 修复态（模板侧 narrow()）。
4. `templates/laravel.v2/overlays/controller.php.jet:115-119`：R-14 修复态：

```
{{- range i, p := .Params }}{{ if i > 0 }}, {{ end }}'{{ p.Key }}' => '{{ p.Value }}'{{ end }}
```

5. `templates/laravel-cap.v2/overlays/methods/list.php.jet:27,43`：R-15 修复态。
6. v2 管线本身（pipeline.go/emit.go/discover.go）：Renderer 按 scope 走 overlays，never branches on target name——注释与代码一致（Read 核对）。
7. `context_reporting.go` 方言词汇外置：aggregates/buckets/key_cast 查 target.v2.yaml，缺项即败（target.go AggregateExpr/BucketExpr/KeyCastExpr）——SQL 之外的部分是正面范式。

**v2 词汇表覆盖度盘点（templates/*.v2/target.v2.yaml）**

| 词汇域 | 状态 | 证据 |
|--------|------|------|
| language.types | 已覆盖 | target.go TypeOf；gin.v2/laravel.v2 均声明 |
| storage.column_types | 已覆盖 | target.go ColumnType；R-18 修复态 |
| storage.aggregates | 已覆盖 | target.go AggregateExpr |
| storage.buckets | 已覆盖 | target.go BucketExpr |
| storage.key_cast | 已覆盖（集合闭集在 Go，R-11） | target.go KeyCastExpr/dialectSpelling |
| action.model_class / cel_types | 已覆盖 | laravel.v2 target.v2.yaml |
| pagination | 已覆盖 | context.go:619-649 buildPager |
| paths（含命名配方） | 已覆盖 | laravel.v2 target.v2.yaml 全槽位 |
| verify(T1)/runtime(T2) | 已覆盖 | gin.v2 target.v2.yaml:284-293 |
| **命名策略（Controller/Contract/Resource 后缀、fetchXStats 等）** | **缺口** | R-06/07/08 |
| **JS 谓词→表达式编译** | **缺口** | R-21 |
| **JS 路径/属性语法（${id}、row.）** | **缺口** | R-22 |
| **方言集合扩展点** | **缺口** | R-11 |
| **模板内公用函数机制** | **引擎级缺口** | R-28 |

---

## ⑤ 存疑与未覆盖区域

**存疑**

- **R-40** v1 退役时间表未知：v1 违例共 16 条（R-01/02/03/12/14/15/16/17/18/19/20/24/30/32/35/36/37），若 v1 已排期退役，修复优先级应降为「退役前不新增」；仓库内未找到退役计划文档（R8-v1-deletion-closure.md 存在但未给出时间表——未深入审计，仅登记）。
- **R-41** R-23 的裁定冲突：sc-mini 裁定（context_reporting.go:10-17）称 SQL 骨架必须留 Go；owner 判据②称 target 实现完全由 render+template 完成且 template 可写公用函数。二者未实验对撞。若模板侧可用词汇+range 表达矩阵，R-23 应升级为必修；若不能，需 owner 修订判据②的适用范围。
- **R-42** R-21 外置设计：frontDisabledAtom 移 target 需先定义「闭集谓词 × 每 target 一组表达式拼写」的词汇形态；Jet 无布尔代数是既成事实，替代方案（词汇表谓词拼写 / 预编译中间表示）未设计。

**未覆盖区域**

- `templates/` 下 skeleton/ 目录内容（各 target 的静态骨架）未逐文件审计——skeleton 是 target 数据不是机制，仅抽查 gin.v2 routes.go.jet 对 scc.APIMount 的引用（正面：mount 在 skeleton 不在编译器）。
- v1 target.yaml 的 steps/driver 完整语义（renderer.go/ops.go 步进驱动）仅审计至「无 target 身份分支」层面，未逐 target 验证 steps 覆盖度。
- once-ABI 消费端（T12a once 机制的下游）只在 onceabi.go 硬编码处登记（R-10），未追下游模板。
- golden/测试仅审计 render 包内测试；conformance/ 与 acceptance 套件属另一会话在途改动（R31），未纳入。
- `internal/render/v2/context_export.go`、`context_documentflow.go`、`context_query.go`、`context_composite.go` 仅按 R-06/R-33 相关行抽查，未全文通读（通读范围内未发现新违例模式，但不能排除）。

**结论强度声明**：本报告全部行号证据经 Read 核对；「全仓无调用者」「零命中」类结论基于 Grep 工具检索（模式见①），受检索模式覆盖面限制；v1 违例的「v2 已修」判断均以 v2 对应文件 Read 核实为准，未验证修复的运行时行为（无构建/测试执行——只读纪律）。
