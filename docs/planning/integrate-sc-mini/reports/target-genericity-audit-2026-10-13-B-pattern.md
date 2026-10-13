# Target 通用性审计报告 B（Pattern 层）

- 审计对象：`internal/pattern/`（全部 .go，71 文件）、`patterns/registry/`（全部 yaml，30 文件）、`schemas/`（5 个 IR/Presentation schema）
- 不含：`internal/render`（v1+v2）、`templates/`、`internal/{lower,projection,pass,tir,tir2,capir,compile,conformance,...}`（另由 audit-core / audit-render 负责；本报告仅以「消费者证据」身份引用，并标注）
- 判据：owner 2026-10-13 三原则 + AGENTS-01.md §3 分层表 + §8.1 三层+一索引纪律。核心提问：**换 target 会变吗？**（会变 ⇒ 属于 target 词汇表/template）；**target 侧今天有没有表达该决策的口子？**（没有 ⇒ B5 词汇表缺失型违例）
- 日期：2026-10-13

## ① 口径与取样方法

**仓库状态**：审计时工作区 HEAD=`ddd4fef`（integrate/sc-mini；任务简报所记 `fd94a77` 已前移）。未提交在途改动（另一会话 R31）：`internal/conformance/analytics.go`、`internal/conformance/negativepatch.go`、`internal/conformance/negativepatch_test.go`、`conformance/extensions/analytics.x6/manifest.yaml` 为已修改；`.workbuddy/skills/scc-lowcost-regress.zip` 未跟踪。**本报告审计工作区当前内容**；上述在途文件均不在本报告审计范围内，本报告范围（`internal/pattern/`、`patterns/registry/`、`schemas/`）`git status` 干净。审计过程未创建/修改/删除任何仓库文件（本报告除外），未执行任何 git 写操作；仅用 `go test` 跑过一次既有测试（只读）。

**取样方法**（检索均为 Grep 工具 / ripgrep PCRE2；每条发现均以 Read 打开该文件核对行号与片段）：

1. 路径/前缀构造点穷举（`internal/pattern/`，排除 `*_test.go`）：模式 `"(/[^"]*)"|Path:\s|Base:\s|path\s*:?=|base\s*:?=`、`Sprintf|"\+ |\+ "|Join\(`、`(?i)\bapi\b|endpoint|route`。三模式并集覆盖全部字符串拼接形态，命中已全部人工判读。
2. 框架词法（`internal/pattern/` 与 `patterns/registry/`，大小写不敏感）：`laravel|php|vue|tdesign|eloquent|blade|react|spring|flutter|django|rails|\bgin\b|mysql|sqlite|jet\b`（非测试与测试分两轮；测试文件另查负例断言）。
3. target 身份分支（`internal/pattern/` 非测试）：`(?i)target` 全量人工判读 + 结构性检查（`ExpandContext` 定义处 registry.go:55-59 无 target 字段）。
4. 命名约定调用链：`resourcePath|routeParam|toSnake|pluralize` 全仓。
5. `/api` 与 `:id` 流向追踪：`.Base\b`、`"/api"|/api/` 全仓（含消费侧 lower/pass/wire/render，作为消费者证据）。
6. registry yaml 机器形状：`render_touches:`（A8 上下文）、`api_base|resource_path|route_param|:id|/api|snake_case|pluralize|snance` 全覆盖。
7. schema 框架词法与死字段：`php:` 全仓 yaml、`\.PHP\b|PHP:` 全仓、`capability\.ir\.schema` 引用点。
8. 业务知识越界（B7，次要轴）：`(?i)erp|crm|finance|invoice|order|inventory|warehouse|accounting|ledger|payroll|procurement`（非测试）。
9. target 词汇表现状核对：Read `templates/{laravel,vue}/target.yaml`、`templates/{laravel.v2,vue.v2}/target.v2.yaml`、`schemas/target.manifest.schema.yaml`；grep `api_prefix|route_prefix|path_param|param_style|resource_naming|plural|snake|kebab`（templates/ 全域，仅命中 composer.lock 描述文本）。

**穷举性说明**：模式 1/2/3/4/6/7 在审计目录全集上为穷举（无目录豁免，`_test.go` 单独分组判读）；模式 5/8 为定向扫描，命中已全部人工判读；模式 9 的 grep 为存在性证明（证明"无此类词汇键"需配合 Read 两个 target.yaml 与两个 target.v2.yaml 全文）。结论中的"均/没有/零命中"仅对上述模式与范围成立。

**三态与严重程度定义**（遵循任务简报）：违例 / 按设计（引文档依据）/ 存疑（说明缺什么证据）；阻塞 = 换 target 必须改 pattern 层代码；重要 = target 约定散落在 pattern，能工作但违背原则；次要。

## ② 发现总表

| ID | 文件:行号 | 类别 | 三态 | 严重程度 | 修复方向 |
|---|---|---|---|---|---|
| B-P-01 | internal/pattern/crud.go:156；internal/pattern/search.go:164 | B1+B5 路径约定/词汇表缺失 | **违例** | **阻塞** | `/api` 传输前缀移入 target 词汇表（`templates/<target>/target.v2.yaml` 新 `transport:` 段），Pattern 只产无前缀语义 base；消费点 lower/frontend.go:18、pass/lower.go:150、wire.go:238-239 |
| B-P-02 | internal/pattern/crud.go:136；internal/pattern/attachment.go:109,116 | B1+B5 路径参数形态 | **违例** | **阻塞** | `:id` 冒号形态与"命名参数 vs 通用 id"双约定移入 target 词汇表（`path_param_style`）；CapIR 只带"行寻址参数"语义 + 逻辑名 |
| B-P-03 | internal/pattern/crud.go:149 vs search.go:138；conformance/level-2/crud-search/expected/capability.ir.yaml:12-38 | B1 斜杠形态不统一 | **违例** | **重要** | 统一 endpoint path 形态（取无前导斜杠，与 backend golden `path: orders` 一致）；同步 conformance golden 与 registry_test.go:421-429 失真注释 |
| B-P-04 | internal/pattern/naming.go:44-50；internal/naming/naming.go:59-71 | B1+B5 资源命名约定 | **违例** | **重要** | pluralize/snake_case 进 target 词汇表（`resource_naming`）或至少给 target 覆盖口子；两份拷贝合一（DRY） |
| B-P-05 | schemas/capability.ir.schema.yaml:105-110 | B3 框架词法进 Capability IR schema | **违例** | **重要** | 删除 `php` 属性与 required 项（Go 模型 capir.ExpressionRule 无该字段、无生产者） |
| B-P-06 | schemas/backend.ir.schema.yaml:72,117,122；internal/tir/types.go:112（跨范围线索） | B3 框架词法进 Target IR + 死字段 | **违例** | 次要 | 确认无生产者/消费者后删除 tir 字段与 schema 属性；消费点核查结论：全仓零赋值、零模板读取、零 golden |
| B-P-07 | internal/pattern/masterdetail.go:101 | B3 注释级框架词法 | **违例** | 次要 | 注释改述为 target 中立说法（"the target's foreign-key column overlay"） |
| B-P-08 | patterns/registry/crud.yaml:141,188,278,301；patterns/registry/search.yaml:286-292 | B6 registry 机器形状写死 target 约定 + 与 Go 漂移 | **违例** | 次要 | 随 B-P-01/02/03 决策同步修订；补 naming 段 ↔ Go 命名函数的机器断言（挂 registry_consistency_test.go:17） |
| B-P-09 | internal/pattern/attachment.go:41-45 | B5 存疑：厂商名封闭集 | **存疑** | 次要 | 待 owner 裁决：封闭集是否需 target 覆盖口子；当前无任何渲染消费者（attachment.go:131-137 自述） |
| B-P-10 | internal/pattern/ledger.go:46-56 | B7 业务词汇 | **按设计** | — | pattern 语义契约即编译器职责；已在 docs/patterns/ledger.md 登记 |
| 正面案例 P-01..P-10 | 见 ④ | — | 正面 | — | 作为修复范式保留 |

计数：**违例 8**（阻塞 2 / 重要 3 / 次要 3），存疑 1，按设计 1；另跨范围线索 1 条（B-P-06，计入次要则违例 9 / 次要 4）。

## ③ 逐条证据

### B-P-01（违例 / 阻塞 / B1+B5）— `/api/` 传输前缀硬编码在 pattern 层，target 侧无词汇口子

`internal/pattern/crud.go:153-157`：

```go
APIs: []capir.APICap{{
    Name:   apiName,
    Entity: e.Name,
    Base:   "/api/" + path,
}},
```

`internal/pattern/search.go:161-165` 同形（`Base: "/api/" + path`）。这是 golden 中 `base: /api/orders` 的**唯一上游来源**：`internal/lower/frontend.go:14-20` 与 `internal/pass/lower.go:146-152` 均原值透传（`Base: api.Base`）；golden 实证 `internal/lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml:110,113`（`base: /api/orders`、`base: /api/customers`）与 `golden/data.projection.yaml:92,150` 等。下游 `internal/projection/wire/wire.go:610,634,668,727` 再次硬编码 Trim/拼接 `/api`（该发现属 audit-core 报告 F1，此处作为"前缀知识被多份各持"的消费者证据）；`internal/render/v2/context_actions.go:49-55` 第三次剥离。

**target 侧口子核查（B5 判据）**：Read 全部四份 target 清单——`templates/laravel/target.yaml`（numeric/paths/icons）、`templates/vue/target.yaml`（numeric/paths/icons）、`templates/laravel.v2/target.v2.yaml`（language/storage/aggregates/key_cast/buckets/numeric/action/pagination/paths/verify）、`templates/vue.v2/target.v2.yaml`（language/pagination/paths）——**没有任何 api 前缀 / 路由前缀 / 路径参数形态 / 资源命名词汇**；`schemas/target.manifest.schema.yaml` 的 steps 仅覆盖文件布局。即：换一个 base 不叫 `/api` 的 target（`/api/v1`、无前缀、`/rest`），必须改 pattern 层 Go 代码 + 全部 golden + wire/render 的硬编码。

**修复方向（含谁读它）**：`templates/<target>/target.v2.yaml` 新增 `transport:` 段（如 `api_prefix: /api`、`path_param_style: colon`），由 render v2 的 target 加载器校验（该文件全文 load-time 校验，target.v2.yaml:5-8 自述）；Lower 侧消费点为 `internal/lower/frontend.go:18`（v2）与 `internal/pass/lower.go:150`（v1）——把"前缀拼接"从 pattern 移到这两个投影点（或 wire 的 `baseByAPI/baseByEntity`，wire.go:238-239）。不新建文件/目录；`numeric.rounding`（RFC-0017，target.yaml:9-18 注释明写 "Rounding is this target's convention, never a compiler built-in"）即本修复的既有范式。跨层协调：wire.go 的 4 处硬编码（audit-core F1）与本条是同一决策的两端，须同批消除。

### B-P-02（违例 / 阻塞 / B1+B5）— `:id` 冒号路径参数形态硬编码，且与命名参数双约定并存

`internal/pattern/crud.go:130-140`：

```go
if hasAction("update") {
    pages = append(pages, capir.PageCap{
        ...
        Path:       "/" + path + "/:id/edit",
```

`internal/pattern/attachment.go:106-119`：`Path: attachmentsPath + "/:id"`、`attachmentsPath + "/:id/preview"`。同一 IR 内另有第二套参数约定：`EndpointCap.Parameter` 被赋值为 snake_case 实体名（crud.go:100 `param := routeParam(e.Name)` → `parameter: invoice`），而路径里写的是通用 `:id`；attachment.go:103,110,117 又直接用 `"id"`。下游第三份硬编码在 `internal/projection/wire/actions.go:266-280`（`actionRoute` 拼 `base + "/:id"`、`base + "/:id/transitions/" + name`，consumer 证据），render v2 再把通用 `id` 翻译回命名参数（`internal/render/v2/context_actions.go:217-230`，`param == "id"` → `routeParam`）。

冒号形态是 Vue-router/Laravel 约定；换 target（`{id}`、`{order_id}`、`<id>`）必须改 pattern 三处 + wire + render。**修复方向**：参数形态（`colon|brace|angle`、通用 vs 命名）进 target 词汇表 `path_param_style`；CapIR 路径只承载"行寻址槽位"语义（如保留 `:id` 作为 IR 内规范占位但在 Lower 时按词汇表重写），或让 PageCap.Path 不带参数、由 Lower 按词汇表注入。消费点：crud.go:136、attachment.go:109,116（产）→ wire/actions.go:271-279、render/v2/context_actions.go:549-556（消费）。

### B-P-03（违例 / 重要 / B1）— 同一 resource 面三种斜杠形态并存，且被 conformance golden 固化

三处产出三种拼写：crud endpoint `Path: path`（crud.go:149，无前导斜杠，如 `invoices`）、search endpoint `Path: "/" + path`（search.go:138，如 `/invoices`）、api base `/api/` + path（crud.go:156）。`internal/pattern/merge.go:66-79` 的 endpoint 索引键是 `Resource + "|" + Path`，因此 crud+search 主机的两种拼写**不冲突也不合并**，静默产出重复 endpoint。这不是推论而是被固化的期望输出——`conformance/level-2/crud-search/expected/capability.ir.yaml:11-38`：

```yaml
endpoints:
    - resource: Invoice
      path: invoices        # crud 形态（无斜杠）
      actions: [list, create, get, update, delete]
    - resource: Invoice
      path: /invoices       # search 形态（带斜杠）—— 同一 resource 第二张脸
      actions: [list]
    - resource: Invoice
      path: /invoices/search
```

**注释声称 vs 代码事实**：`internal/pattern/registry_test.go:421-429` 自述这是 "Known pre-existing defect… crud and search also disagree on the leading slash (crud.go emits "invoices", search.go emits "/invoices")"，并称合并会以 PAT-CONFLICT-001 失败；事实是该测试今日通过（本报告实测 `go test ./internal/pattern/ -run TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` → ok）——merge 键自 Resource 改为 `Resource|Path` 后，硬冲突已变成静默重复，注释未更新。**修复方向**：统一为无前导斜杠（backend IR golden `internal/lower/testdata/ps-narrow-list-columns/golden/backend.ir.v2.yaml:137,209` 的 `path: orders/customers` 证明 Target IR 端点路径本就不带斜杠，crud 形态才是与下游一致的那个）；search.go:138 改与 crud 同形；同步更新 conformance golden 与 registry_test.go 注释。严重度定"重要"而非"阻塞"：当前唯一 target 能工作，但斜杠形态是换 target 会变的约定散落在两个 expander 且已被 golden 锁死。

### B-P-04（违例 / 重要 / B1+B5）— 资源命名约定（pluralize + snake_case）是编译器内置，target 不可改，且存在两份拷贝

`internal/pattern/naming.go:44-50`：

```go
func resourcePath(entityName string) string {
    return pluralize(toSnake(entityName))
}

func routeParam(entityName string) string {
    return toSnake(entityName)
}
```

调用点（穷举，非测试）：crud.go:99-100、search.go:87,139,148、attachment.go:54、webhook.go:148（`toSnake`）。同一约定在 `internal/naming/naming.go:59-71` 有**第二份独立实现**（`TableName`/`FKName`/`ResourcePath`，包注释自称 "cross-target by design"），`internal/pattern` 不 import 它（grep `internal/naming` 在 pattern 包零命中）——两份真相，DRY 破防。pluralize 对非英语名/不可数名词的不确定性是仓库自认问题：`docs/patterns/crud.md:64,72`（proposed `resource_name` 参数）、`docs/审查-pattern提案-2026-08-19/主报告.md:121`、`docs/planning/integrate-sc-mini/reports/R23-open-questions-review.md:82-96`（"resourcePath 含 pluralize（业务/目标命名约定）… 不该沉默推导"）——本发现与既有 RFC 结论一致，可引用为佐证。**修复方向**：命名约定（case 形态 + 是否复数化）进 target 词汇表 `resource_naming`，缺省保留现值以保持 golden 稳定；两份拷贝合并为一份（pattern 改用 `internal/naming` 或反之）。消费点：naming.go:44-50 的五个调用点 + internal/naming 的下游（lower/frontend.go:184、lower/reporting.go:96 等）。

### B-P-05（违例 / 重要 / B3）— Capability IR schema 出现 PHP 框架词法且必填，但是死字段

`schemas/capability.ir.schema.yaml:102-110`：

```yaml
expression_rule:
    type: object
    required: [kind, expression, php]
    properties:
      kind: { type: string, enum: [computed, validation, invariant] }
      field: { type: string }
      expression: { type: string }
      php: { type: string }
```

代码事实：Go 模型 `internal/capir/types.go:470-478` 的 `ExpressionRule` **没有 php 字段**（Kind/Field/Expression/Type/Params/Message/Source）；全仓 yaml 产物 grep `^\s*php:` 仅命中三个 schema 文件自身，零产物。即 schema 要求一个没有任何生产者能产出的必填框架字段。违反 AGENTS-01.md §3（Capability IR 禁框架词法）与 `theory/BCT.md:113`（"对 internal/bir/、internal/tir/、schemas/ 做词法扫描，出现任何框架专名即违规"）。**修复方向**：从 capability schema 删除 `php` 属性及 required 项。谁读它：无运行时加载器（三个 IR schema 均为 design contract，`internal/render/pipeline/backend_schema_guard_test.go:46` 明示 "pure DESIGN CONTRACT"），但它是新 target 作者的第一手契约面——留着会误导"CapIR 表达 PHP 表达式"。

### B-P-06（违例 / 次要 / B3，跨范围线索）— Target IR 的 `php` 字段是死框架词法

`internal/tir/types.go:112`（`ResourceField.PHP`，`yaml:"php,omitempty"`）+ `schemas/backend.ir.schema.yaml:72,117,122`。全仓核查：无任何非测试代码赋值 `.PHP`（grep `\.PHP\b` 在 internal/ 零命中，仅 `docs/审查-2026-07-28.md:111` 引用历史代码 `PHP: php, Source: ...`）、无模板读取（templates/ grep `.PHP` 零命中）、无 golden 产物。即 Target IR 里一个既无生产者也无消费者的 PHP 字段——AGENTS-01.md §3 禁 Target IR 出现 `fillable`/`foreignId` 等框架词法的同类违例。文件归属另一代理（internal/tir），此处作为跨代理线索移交：建议确认后删除 tir 字段 + schema 属性；若本意是"target 自行拼 PHP 表达式"，正确位置是 template 公用函数。

### B-P-07（违例 / 次要 / B3）— pattern 层注释含 Laravel/Eloquent 词法

`internal/pattern/masterdetail.go:99-101`：

```go
// RenderTouches declares the Target IR semantics this Pattern relies on.
// master-detail reuses crud's endpoints/pages; it adds cascade FK semantics on
// the backend resource relations, which Laravel renders via the foreignId overlay.
```

`foreignId` 是 AGENTS-01.md §3 明令禁止出现在 Target IR 的 Eloquent 词法；此处出现在 pattern 层注释。行为无影响，但 layer③ 注释是"执行真相"的说明文字。另：`patterns/registry/org-scope.yaml:236`、`patterns/registry/field-security.yaml:639` 引用本仓旁路运行时 `packages/sra-laravel`（描述性引用，非词法污染，随附记录）。**修复方向**：masterdetail.go:101 改述为 target 中立说法。

### B-P-08（违例 / 次要 / B6）— registry 机器形状写死 target 约定且与 Go 实现漂移

`patterns/registry/crud.yaml:135-141`（expansion.naming）与 crud.go 同构地写死约定，包括 `api_base: "/api/{resource_path}"`（:141）与 `path: "/{resource_path}/:id/edit"`（:188）、示例 `base: /api/customers`（:278）、`path: /customers/:id/edit`（:301）——B-P-01/02 的约定在 layer② 机器形状中同款存在，修复须三层同步（AGENTS-01.md §8.1）。另有两处 Go↔YAML 漂移：`patterns/registry/search.yaml:286` `resource_path: pluralize(snance_case(host.name))`——**拼写错误 `snance_case`**（Go 侧为 `toSnake`）；`search.yaml:289-292` 的 `saved_views_route: /{resource_path}/saved-views`（kebab-case）在 Go 实现中不存在（search.go 只产 `/{path}/search`，无 saved-views 路由）。`internal/pattern/registry_consistency_test.go:17-74` 只校验"YAML↔注册同步"，**不校验 expansion/naming 段与 Go 的一致性**，漂移无机器拦截。**修复方向**：随 B-P-01/02/03 同步修订 yaml；考虑在 registry_consistency_test.go 增加 naming 段 ↔ naming.go 派生函数的一致性断言（消费点即该测试文件，既有范式）。

### B-P-09（存疑 / 次要 / B5）— attachment 存储后端封闭集含云厂商名，且无消费者

`internal/pattern/attachment.go:41-45`：`allowedStorageBackends = {local, s3, oss}`——云厂商专名（AWS S3、阿里云 OSS）进入编译器封闭集，投影进 CapIR（`AttachmentCapabilities.StorageBackend`）。按设计的一面：这是 BIR 声明参数 + 编译期校验（业务声明意图），且 attachment.go:131-137 自述 "Nothing consumes the section for rendering yet"——今天无任何渲染消费者。存疑点：封闭集排除了其他 target 可能支持的存储（gcs/azure），且厂商词法落在 pattern 层；缺"第二个 target 的存储能力面"证据，无法判定是否必须给 target 覆盖口子。**修复方向**（待 owner 裁决）：保留封闭集但在 docs/patterns/attachment.md 明示"封闭集是声明词汇，target 无须全部支持"；或开放为自由字符串 + target 词汇表声明支持面。

### B-P-10（按设计 / B7）— ledger 规范业务词汇

`internal/pattern/ledger.go:46-56`：规范桶 `on_hand/reserved/inbound/available` 与硬/软事件矩阵。这是业务模式语义（pattern 层的存在意义即展开业务模式语义，与 crud 的 action 封闭集同理），已登记于 docs/patterns/ledger.md 语义契约；判据是 target 通用性而非业务通用性，故按设计。仅备注：这些词汇随语义契约/RFC 演进，不随 target 变。

## ④ 正面案例

- **P-01 图标语义键 + target 映射（范式样板）**：crud.go:161 / search.go:169 只产抽象键 `Icon: "entity"`，`templates/vue/target.yaml:28-29` 以 `icons: entity: user` 完成具体映射，`schemas/frontend.ir.schema.yaml:20` 注明 "Abstract icon key"。语义意图在编译器、策略在 target——B-P-01/02/04 的修复应复此形。
- **P-02 `numeric` target 词汇（RFC-0017）**：`templates/laravel/target.yaml:9-18` 声明 rounding，注释明写 "Rounding is this target's convention, never a compiler built-in: omitting it is a load error, not a silent default"——证明"target 约定进 target.yaml、缺省即加载失败"的机制在本仓已落地并可复用。
- **P-03 `pagination` target 词汇**：`templates/laravel.v2/target.v2.yaml:207-210`（`size_key: per_page`、default/max）——查询键名由 target 定，IR 只带语义 caps（tir2.Endpoint.Pagination），正是"前缀/参数形态"应走的路径。
- **P-04 action gate 词汇**：`templates/laravel.v2/target.v2.yaml:183-205`（model_class/cel_types 全 target 语言拼写）——target 拼写零泄漏进 IR。
- **P-05 RenderTouches 契约**：`internal/pattern/contract.go:8-26` 只声明语义键（actions/page_kinds），并明确要求按 key 组织 overlay 而非按 pattern 名目录——pattern→target 契约面保持语义级。
- **P-06 merge 代数**：`internal/pattern/merge.go:50-93` 的冲突检测与单调合并是编译器机制（PAT-CONFLICT/PAT-INV），不涉 target 约定。
- **P-07 参数面纪律**：`internal/pattern/params.go:9-20` `DisallowUnknownFields` + `registry_yaml_params_test.go` 登记表——Go 参数面与 registry yaml 双向机器断言（AGENTS-01.md §8.1 红线三）。
- **P-08 结构性无 target 分支**：`ExpandContext`（registry.go:55-59）只有 Entity/Params/Patterns——expander 在结构上不可能按 target 分支；配合模式 3 全量判读，B4 在本范围零违例。
- **P-09 backend IR 端点路径不带前缀**：`backend.ir.v2.yaml:137,209`（`path: orders`）证明 Target IR 端点路径本无前缀，`/api` 纯粹是前端传输词汇——它出现在 CapIR（B-P-01）没有层级理由。
- **P-10 registry 三层同步守卫**：`registry_consistency_test.go` + `status_index_test.go` 机器断言三层+一索引纪律（审的是内容越界，组织方式本身是资产）。

## ⑤ 存疑与未覆盖区域

1. **未覆盖（他代理范围）**：`internal/render`（v1+v2）、`templates/`、`internal/{lower,projection,pass,tir,tir2,capir,compile,conformance}`。本报告仅以消费者证据引用：lower/frontend.go:18、lower/endpoint.go:50-51、pass/lower.go:121-122,150、wire/wire.go:610,634,668,727、wire/actions.go:266-280、render/v2/context_actions.go:49-55,217-230,549-556。
2. **与 audit-core F1 的边界**：wire.go 四处 `/api` 硬编码（F1，阻塞）与本报告 B-P-01 是同一决策的上/下游：pattern 是数据源，wire 是第二份硬编码。修复必须同批，否则任一侧单独改动都会打破 WIRE-001 交叉检查。
3. **`theory/BCT.md:113` 的"机器可检查"是注释声称**：本工作树未找到对 `internal/bir/`、`internal/tir/`、`schemas/` 的词法扫描实现（scripts/ 无、internal/ 无词法扫描测试、`.github/` 目录不存在于本工作树）。B-P-05/06 因此漏网；建议将该扫描落地为测试（负例护栏可参照 `internal/projection/roles.go_test.go:151-158` 的注释级断言先例）。
4. **`internal/pattern/*_test.go` 中无框架词法负例断言**（模式 2 测试轮零命中）——与 projection 包的roles 测试相比，pattern 层缺一道"授权元数据不得含框架词法"式的护栏；现有 pattern 测试是正向 golden 断言（如 crud_test.go:291 钉 `/api/customers`），它们钉住的正是本报告的违例行为，修复时须同批更新。
5. **registry yaml 的 expansion 段无双向机器断言**：除 crud/search 外，其余 28 个 yaml 的 naming/operations 段未逐本核对（以模式 6 全覆盖 grep 替代；`render_touches` 段经模式 A8 判读均为语义键，未见 target 细节，唯一近似项 `master-detail.yaml:140` 的 `backend_ir.schema.tables[].foreign_keys[]` 是 Target IR 语义路径引用，属 render_touches 契约本意，判按设计）。
6. **第二 target 行为未实证**：AGENTS-01.md §2 明示 gin/react 未实现；所有"换 target 会变吗"的论证基于目标层词汇表现状 + 消费者拼装代码 + 仓库自有反例形态（`registry_merge_test.go:191` 的 `Base: "/api/v2/quotes"` 即一例：wire.go:610 的 `TrimPrefix("/api")` 会留下 `/v2/quotes`，见 audit-core F1）。
7. **B-P-09 的最终形态待 owner 裁决**：缺"第二个 target 的存储后端能力"证据，无法断定封闭集是否必须可覆盖。
8. **schema 与 Go 模型的漂移守卫缺口**：`internal/bir/schema_consistency_test.go` 只覆盖 business.ir schema；capability/backend/frontend 三个 schema 与各自 Go 模型（capir/tir/tir2）无漂移断言——B-P-05/06 即此缺口的产物。
