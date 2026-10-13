# Target 通用性审计报告 A（核心层）

- 审计对象：`internal/{bir,capir,tir,tir2,pass,compile,lower,expression,analytics,naming,diagnostic,projection,presentation,prespec,sra,trace,buildinfo,patternref}`
- 不含：`internal/pattern`、`internal/render`（v1+v2）、`templates/`、`internal/conformance`（另由 audit-pattern / audit-render 负责）
- 判据：owner 2026-10-13 三原则 + AGENTS-01.md §3（换 target 会变吗 / 机制还是约定；分层禁令；Renderer 只读 Target IR）
- 日期：2026-10-13

## ① 口径与取样方法

**仓库状态**：HEAD=`fd94a77`（integrate/sc-mini）。工作区有未提交在途改动（另一会话 R31）：`internal/analytics/compile.go`、`internal/analytics/sqlgen.go`、`internal/conformance/*`、`conformance/extensions/analytics.x6/*` 为已修改；`internal/analytics/window_paramlayout_test.go`、`docs/planning/integrate-sc-mini/reports/R31-*.md` 为未跟踪。**本报告审计工作区当前内容**；凡结论依赖在途文件的均已标注。审计过程未创建/修改/删除任何仓库文件（本报告除外），未执行任何 git 写操作。

**取样方法**（检索均为 Grep 工具 / ripgrep PCRE2，范围 `internal/`，含测试文件，除非另注）：

1. 词法扫描：`\b(laravel|php|vue|tdesign|mysql|sqlite|eloquent|blade|gin|react|artisan|pdo|javascript|typescript|tailwind|inertia|livewire)\b`（大小写不敏感，`*.go`）。
2. 语言字面量：`<\?php|<\?=|<template|export default|namespace App|use Illuminate|\.jet`。
3. 路径/前缀：`"/api`、`base\s*\+\s*"`、`Path\s*\+\s*"`、`"(/|api|routes|stats|export|commands|transitions|breakdowns)[a-z_/]*"`。
4. 文件布局：`app/Http|Controllers|routes/|resources/|database/migrations|Models/|blade`。
5. target 身份分支：`(Target|target|Backend|Frontend)\s*(==|!=)\s*"(laravel|gin|vue|mysql|sqlite|php)"`。
6. SQL 方言：`SELECT|INSERT|CREATE TABLE|VARCHAR|strftime|date\(|CAST\(|COALESCE|IFNULL|NOW\(\)|INTEGER`（范围 `internal/analytics`）。
7. 框架架构假设：`middleware|ORM|session|SPA|router|migration|csrf|sanctum|passport|jwt|oauth`。

每条发现均用 Read 工具打开该文件核对「文件:行号」与代码片段；grep 仅用于定位。对注释声称的所有权线，均回到代码验证是否守住。

**穷举性说明**：模式 1/5/7 在审计目录全集上为穷举（无目录豁免）；模式 2/3/4/6 为定向扫描，命中已全部人工判读。结论中的「均/没有」仅对上述模式与范围成立。

## ② 发现总表

| ID | 文件:行号 | 类别 | 三态 | 严重程度 | 修复方向 |
|---|---|---|---|---|---|
| F1 | internal/projection/wire/wire.go:610,634,668,727 | A2 路径/前缀 | **违例** | **阻塞** | 前缀从已声明的 frontend API base 推导（Wire 作用域内已有 baseByAPI/baseByEntity），删掉 4 处硬编码 |
| F2 | internal/analytics/window.go:121-124（消费点 sqlgen.go:509-511、113-114） | A5 方言/语言字面量 | **违例** | **重要** | layout 拼写移交 target 词汇表（或因 Kind 已足够而删除 Layout 字段） |
| F3 | internal/pass/lower.go:32-37；internal/compile/compile.go:105-110,573 | A6 target 身份（默认值） | **违例** | 次要 | v1 管道按 v2 既有裁决改为显式选择，或标注为 legacy shim |
| F4 | internal/analytics/sqlgen.go:45-51,355 | A5（已知集） | **存疑** | 次要 | 待 owner 裁决：emitted dialect 集合是否应由 target 声明 |
| F5 | internal/projection/requests.go:18-21,59 | 注释失真（非 target 轴） | **违例**（文档性） | 次要 | 修正注释引用：20 来自 crud.yaml:60，100 来自 search.yaml:91，mode token 与注册表不一致（page vs offset） |

计数：违例 4（阻塞 1 / 重要 1 / 次要 2），存疑 1。

## ③ 逐条证据

### F1（违例 / 阻塞 / A2）— wire.go 硬编码 `/api` 传输前缀

`internal/projection/wire/wire.go` 四处把 `/api` 当作常量拼装/裁剪：

```go
// reportingRouteMatches，wire.go:610
rest := strings.Trim(strings.TrimPrefix(src.Path, "/api"), "/")
// attachReporting，wire.go:634
statsPath := "/api/" + rep.Stats.Path
// attachReporting，wire.go:668
bp := "/api/" + b.Path
// routeMatches，wire.go:727
rest := strings.TrimPrefix(src.Path, "/api")
```

同文件注释的所有权线（wire.go:628-630、717-721）声称「the /api prefix is transport lexicon the frontend bases carry」——即前缀属于 frontend base 这份**数据**。代码事实是：核心层写了第二份硬编码，与数据源（pattern 层 `internal/pattern/crud.go:156` `Base: "/api/" + path`、`search.go` 同形）各持一份。lowering 侧守住了这条线（`internal/lower/reporting.go:86-87`、`internal/tir2/reporting.go:48-50` 均注明「no leading slash … the /api prefix is transport lexicon the frontend bases carry」，backend 路径确实不带前缀）；wire.go 是核心内唯一破防点。

影响面（为何是阻塞）：`wire.Wire` 在 target 无关的 v2 主管线运行（`internal/compile/compile.go:339`），其 WIRE-001 为 SeverityError 且直接失败构建（compile.go:353-354；wire001 定义见 wire.go:332-339）。因此：

- 任何 frontend base 不以恰 `/api` 开头的 target/pattern，交叉检查会误报 WIRE-001 而构建失败。仓库内已有反例形态：`internal/pattern/registry_merge_test.go` 出现 `Base: "/api/v2/quotes"` 的合并场景——`TrimPrefix("/api")` 会留下 `/v2/quotes`，与 backend `ep.Path`（如 `quotes`，见 lower/endpoint.go:50）比对失败。
- `attachReporting` 对 reporting 路径无条件拼 `/api/`：若宿主实体声明的 base 是别的前缀，产出的 stats/breakdown endpoint 与任何 frontend base 都不一致。

修复方向（含「谁读它」检查）：前缀改为从数据推导——`Wire` 函数体内已构建 `baseByAPI`/`baseByEntity`（wire.go:235-240），`routeMatches`/`reportingRouteMatches` 可改为按声明的 base 裁剪；`attachReporting`（wire.go:631）目前只收 `(views, backend)`，需把宿主 base 传入（`listViewById` 已定位视图，base 就在 `Wire` 作用域内）。不新建文件/目录，改动全在 wire 包内；随附更新钉住旧行为的测试（wire_test.go、reporting_test.go、actions_test.go 的 `/api/...` fixture 与断言）。

### F2（违例 / 重要 / A5）— window.go 用 Go 参考时间拼写承载 manifest layout

`internal/analytics/window.go:121-124`：

```go
const (
	LayoutDate     = "2006-01-02"
	LayoutDateTime = "2006-01-02 15:04:05"
)
```

上方注释（window.go:117-120）声称这是「the storage format the executor uses … not a language spelling」。代码事实：`2006-01-02 15:04:05` 是 **Go 的参考时间日期格式词法**。该值经 `paramLayout`（window.go:128-133）写入 manifest 的 `SQLParam.Layout`（sqlgen.go:113-114, 509-511），由 target 侧执行器消费——非 Go 执行器（如 PHP）必须自带一张 Go-layout→本语言格式的翻译表，否则按字面量读取即错。且 `Kind` 字段已承载 date/datetime 语义（sqlgen.go:503-512），Layout 与 Kind 信息重复。

为何是「重要」而非「阻塞」：当前实际消费者是 Go conformance harness（`internal/conformance/analytics_artifacts.go:96`，范围外），能工作；但换成非 Go target 时翻译负担落在 target 侧，违背「方言拼写属 target 词汇表」的所有权线。修复方向：或删除 Layout（Kind 足够），或把格式拼写移入 target 的 storage 词汇表（与 `storage.key_cast` 同机制），消费点即 sqlgen.go:509-511。注意：`window_paramlayout_test.go`（未跟踪，R31 在途）正在钉住这两个常量，修复需与该会话协调。

### F3（违例 / 次要 / A6）— 核心层 silent target 默认值

`internal/pass/lower.go:32-37`（v1 LowerOptions 默认 `laravel`/`vue-tdesign`）、`internal/compile/compile.go:105-110`（v1 Run 同样默认）、`internal/compile/compile.go:573`（`LowerOnly` 硬编码两者，doc 自述 "for tests"）。

这些只是**默认值**并被原样盖印进 IR（pass/lower.go:59,64 `Target: opts.BackendTarget`），不构成分支；但按判据「换 target 会变吗」，默认选谁是 target 身份决策。仓库自己的裁决方向已在 v2 落地：compile.go:240-247 明确记录「the previous silent "laravel" default broke the T0-layer IR golden tests」，v2 改为无显式 target 不渲染。v1 管道保留 silent default 属遗留。修复方向：v1 按 v2 先例改为显式要求，或在注释中标注 legacy shim 及退役条件。

### F4（存疑 / 次要 / A5）— analytics 的 dialect 已知集在 Go 侧闭集

`internal/analytics/sqlgen.go:45-51` 定义 `DialectSQLite`/`DialectMySQL`/`Dialects`，发射循环（sqlgen.go:355 `for _, dialect := range Dialects`）对每个 query 无条件发射两种方言的语句，与 target 实际声明无关。同一已知集在 `internal/render/v2/target.go:587-594`（范围外，target loader 校验）还有一份。注释（sqlgen.go:41-44）自称「PDO driver names … so a target that declares reporting's storage tables serves this package without a second spelling axis」——但发射集并非 target 声明驱动。不构成框架词法泄漏（sqlite/mysql 是存储引擎而非应用框架，且无按 target 分支），记存疑：新增存储引擎需改两处 Go；owner 需裁决「emitted dialect 集合是否应由 target 声明（如只声明 sqlite 的 target 不应产出 mysql 文件）」。

### F5（违例-文档性 / 次要）— 注释声称与注册表事实不一致

`internal/projection/requests.go:18-21` 注释称「The pagination baseline (page mode, default 20, max 100) is the crud pattern's declared baseline (patterns/registry/search.yaml pagination note)」，代码（requests.go:59）硬编码 `RequestPagination{Mode: "page", DefaultSize: 20, MaxSize: 100}`。注册表事实：`patterns/registry/crud.yaml:60` 声明 `{ mode: offset, default_page_size: 20, max_page_size: 500 }`；`patterns/registry/search.yaml:72,91` 声明 `pagination_mode` 默认 `offset`、`max_page_size` 默认 `100`。即：20 可追到 crud.yaml，100 可追到 search.yaml，但注释把两者混为一谈；mode token（page vs offset）核心与注册表不一致；crud.yaml 的 max 500 与核心的 100 不同。非 target 通用性违例（分页是 delivery 契约），按「注释声称 vs 代码事实」纪律记录；注释同段已诚实说明「no pattern projects capir.DefaultPageSize yet」的回退逻辑。修复：修正注释引用与 mode token 映射说明。

## ④ 正面案例

1. **analytics SQLVocabulary 注入（范式级）**：`internal/analytics/sqlgen.go:53-76` 以消费者侧接口声明方言需求，`*render/v2.Target` 结构化满足；聚合/CAST/分桶拼写全部来自 target（sqlgen.go:536-537,657,673,687）。头部声明「spells NO SQL type name and NO engine-specific word」经代码核实**成立**（仅拼 SQL 结构词：SELECT/FROM/LEFT JOIN/WHERE/GROUP BY/ORDER BY/LIMIT/EXISTS/CASE WHEN，见 sqlgen.go:593-641；无 strftime/date()/CAST 硬编码）。执行机制双测试：`TestSQLGenSpellsNoSQLTypeName`（sqlgen_test.go:209-219，读源文禁止 " AS CHAR"/" AS TEXT"/" AS VARCHAR"/"CAST("）与 `TestBothDialectsComeFromTheTargetVocabulary`（sqlgen_test.go:229+）。**未发现绕过词汇表的后门**；唯一相邻问题是 F2（另一文件）与 F4（闭集归属）。
2. **tir2 拼写禁令**：`internal/tir2/spelling_test.go:19-58` 在 struct tag 级禁止语言拼写；`internal/tir2/service.go:9-16` 的所有权线（不携带文件路径，target 的 paths 表拥有输出槽位）经代码核实成立——Service 结构体无路径字段。
3. **expression 保留 CEL 原文**：`internal/expression/expression.go:1-8,56-57` 不做 target 代码生成；文中 laravel/cel-php 仅为所有权注释，代码与声称一致。
4. **lowering 侧 /api 所有权线**：`internal/lower/reporting.go:86-87`、`internal/tir2/reporting.go:48-50` 注释与代码一致（backend 路径不带前缀）；唯一破防点在 F1。
5. **naming 包**：`internal/naming/naming.go:1-13` 明示 snake/plural/FK/ResourcePath 为跨 target 模块级约定（S3-0 §7.1.3），非单一 backend 词法。
6. **compile 输出机制 target 无关**：`internal/compile/manifest.go`（写日志/staging/原子发布）与 `output.go`（目录安全）不含 target 词法；once 路径来自 target overlay registry（compile.go:674-685 `DeclaredOnceOutputs`）；`backend`/`frontend` 暂存目录（compile.go:172-173）是编译器自身的产物组织，非 target 布局。
7. **L4 路由形态为文档化编译器约定**：`internal/projection/wire/actions.go:266-290`（`/:id`、`/transitions/`、`/commands/`、`/export`，注释声明 RFC-0020 §4.3「no override surface」）、`internal/lower/export.go:93`、`internal/lower/reporting.go:92,340,344` 均从数据推导 base，只固定段形；段形属编译器级命名约定（与 naming 包同族），未见 target 词法。

## ⑤ 存疑与未覆盖区域

1. **路由参数拼写的三种形态（存疑，建议 render/template 审计员跟进）**：wire 合同用 `:id`（wire.go:511,519 等）、pattern 的 `routeParam` 产 snake 全名（pattern/crud.go:100,150 → `EndpointCap.Parameter`）、conformance T2 场景层用 `{id}`（conformance/derived.go，范围外）。三者各有文档依据，但 gin target 的 template 是否完成 `:id`→Go 路由形态的翻译，超出我的范围，需 audit-render 确认。
2. **`/api` 上游归属**：前缀的发射源在 `internal/pattern/crud.go:156` 与 `search.go`（范围外）。本报告只追至「影响核心」为止；pattern 层是否应把前缀改为可声明（target 词汇表/pattern 参数），属 audit-pattern 报告议题。
3. **F4 dialect 闭集**：待 owner 裁决（见上）。
4. **A8 业务知识泄漏**：以词法扫描 + 通读 projection/lower/analytics 主要文件取样，未发现核心写死业务规则；系统字段 `created_at`/`updated_at`（analytics/compile.go:389 SystemDateAnchor、pattern.IsSystemDateField）为文档化系统约定。A8 的穷举需要业务规则抽样策略，超出 grep 能力，建议如需闭环由 owner 定义抽样集。
5. **范围外**：`internal/render`（v1 pipeline 与 v2）、`templates/`、`internal/pattern`、`internal/conformance` 全部未审计；其中 render/v2/target.go:587-594 的 dialect 闭集与 pattern/crud.go:156 的 `/api` 发射点仅作跨引用确认，未按其判据审计。
6. **在途改动**：F2 的测试钉住文件 `internal/analytics/window_paramlayout_test.go` 为未跟踪文件（R31 会话）；`internal/analytics/sqlgen.go`/`compile.go` 有未提交修改，本报告以其工作区内容为准。
