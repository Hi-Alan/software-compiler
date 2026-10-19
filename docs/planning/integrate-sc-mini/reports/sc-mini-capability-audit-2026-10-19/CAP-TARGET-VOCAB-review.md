---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-TARGET-VOCAB
title: target 词汇表、渲染管线与模板
scope_files: [templates/{laravel,laravel-cap,vue,vue-cap,gin}/target.yaml, internal/render/v2/target.go, internal/render/v2/registry.go, internal/render/v2/context.go, internal/render/v2/context_frontend.go, internal/render/v2/actiongate.go, internal/naming/naming.go, internal/tir/endpoint.go, internal/projection/requests.go, schemas/target.manifest.schema.yaml, docs/extension-mechanism.md, docs/mvp/extending-targets.md, templates/*/overlays, templates/gin/skeleton/scc/response.go]
capabilities_enumerated: 24
verdict: conflicts-and-gaps
counts: {CONF: 3, GAP: 6, STALE: 4, OK: 9}
blocking: [CONF-CAP-TARGET-VOCAB-3, STALE-CAP-TARGET-VOCAB-1, GAP-CAP-TARGET-VOCAB-1]
decisions_checked: [D-target, D-met-5, D-t1, D-t2, D-39, D-45, S3-0-decisions#V1]
spec_checked: [spec/00-conventions.md#3.4, spec/01-scope-and-model.md#4.2, spec/02-kernel.md#2.4.2, spec/03-pattern-composition.md#2, spec/level-1-profile.md, spec/level-2-profile.md, spec/07-conformance.md, spec/08-versioning-and-evolution.md]
rfcs_checked: [ADR-0001, RFC-0016, RFC-0007, RFC-0018, RFC-0019, RFC-0020, RFC-0023, RFC-0017]
scmini_source_confirmed: high
evidence_confidence: high
---

# CAP-TARGET-VOCAB — target 词汇表、渲染管线与模板

## 1. 一句话结论

- **Q1（冲突）**：有三处冲突——`spec/02-kernel.md` §2.4.2 的「每个 target MUST 给出 `numeric.rounding`，缺省 MUST 报 target 配置错误」被两个前端 target 与无校验的 `LoadTarget` 同时违背；已裁定的「target 声明 `ItemsKey`」（D-met-5 / S3-0-decisions V1）从未落地，envelope 的条目键与总数键由模板与骨架单方面决定；成员槽（主键位）在 IR、前端模板、后端模板、conformance 四处各有一套拼写，无任何规范句子规定「上游用什么、target 怎么映射」。
- **Q2（空白）**：**本域最重的一条**——「target 词汇表机制」本身（顶层键闭集、必填集、缺声明的行为）**在 `spec/` 全目录零命中**（`grep -rn "target.yaml|api_prefix|column_types|size_key|cel_types|key_cast|buckets|DialectSpelling" spec/` 只命中 `spec/02-kernel.md:139` 一句 `numeric.rounding`）。事实来源是 `00-decisions.md:27`（D-target，只点名 3 个段）、ADR-0001:139、`docs/extension-mechanism.md`、`docs/mvp/extending-targets.md`、以及 Go 的 `KnownFields(true)` + 各表 lookup 报错；其中两份 docs 与 schema 还在立法一套**已被加载器拒绝**的旧形状。

## 2. 能力清单与立法映射

| # | 能力 | 作者面键 / 产物 / 符号 | 来源 | 立法落点 | 判定 |
|---|---|---|---|---|---|
| 1 | manifest 顶层键闭集（16 键：`name/kind/driver/root/skeleton/overlays/language/storage/numeric/action/pagination/transport/service/paths/verify/runtime`） | `Target` `internal/render/v2/target.go:65-118`；未知键拒载 `:448 dec.KnownFields(true)` | sc-mini 迁入并重设计 | **无**（仅 `00-decisions.md:27`、ADR-0001:139、`schemas/target.manifest.schema.yaml`） | GAP-1 |
| 2 | `language.types` 覆盖契约 | `Target.TypeOf` `target.go:607`，5 份 target.yaml | 迁入 | 无条款；行为只在 target.yaml 注释（`gin/target.yaml:36-45`） | GAP-2 |
| 3 | `storage.column_types` 覆盖契约 | `Target.ColumnType` `target.go:635` | 迁入 | RFC-0023 §11 D4 / RFC-0015 只裁取值，不裁表机制 | OK |
| 4 | `storage.aggregates`（`expr` / `query` / `per_avg`） | `AggregateExpr:642` `AggregateQuery:652` `PerAvgQuery:666` | 迁入重设计 | RFC-0018 §8（:118「target 未声明 median 拼写而声明了 median metric → 编译期报错，不得 fallback」） | OK |
| 5 | `storage.buckets` / `key_cast` / `link` / `date_diff_days` 方言对 | `BucketExpr:676` `KeyCastExpr:690` `LinkExpr:699` `DateDiffDaysExpr:713` | 迁入重设计 | RFC-0018 §8（buckets）；`link`/`date_diff_days` 无条款 | OK（buckets）/ GAP-2 |
| 6 | 方言闭集 `sqlite|mysql` | `DialectSpelling{SQLite,MySQL}` `target.go:276-277`；报错 `:727 "outside the known set (sqlite|mysql)"` | 迁入后收窄 | **无**（`spec/00-conventions.md:80` 禁止规范正文出现方言专名） | GAP-3 |
| 7 | `storage.i18n`（`strategy/column/column_type/searchable`） | `I18NStorageDesc` `target.go:176,241-252` | 迁入重设计 | RFC-0007 §11.6:416 + `I18N-010`:473（**五份 target.yaml 均未声明**） | GAP-4（不重开裁定） |
| 8 | `numeric.rounding` | `NumericDesc.Rounding` `target.go:43`；唯一检查点 `checkRounding` `context_composite.go:19` ← `context_fragments.go:205` | 迁入 | `spec/02-kernel.md:139,152-156`（MUST）；`spec/level-2-profile.md:134` | **CONF-1** |
| 9 | `action.model_class` + `action.cel_types` | `ActionModelClass:618` `CelScalar:630`；加载期单向校验 `target.go:523-532` | 迁入重设计 | RFC-0020 §11（判据句 :214「换个 target 会变 → 归 target 词汇表」）；词汇表本身无条款 | GAP-2 |
| 10 | `pagination.size_key/default_size/max_size/page_key` | `PaginationDesc` `target.go:313-323`；解析 `buildPager` `context.go:666-692`；消费方 `laravel/overlays/methods/list.php.jet:63`、`gin/overlays/methods/list.jet:40-41`、`vue(-cap)/overlays/list.vue.jet` | 迁入重设计 | 无条款；真值同时存在于 `patterns/registry/crud.yaml:60`、`internal/projection/requests.go:59`、`search.yaml:88`、5 份 target.yaml | GAP-2 |
| 11 | 响应 envelope 条目键 / 总数键（`data`、`meta.total`） | `vue-cap/overlays/list.vue.jet:43-44`、`gin/skeleton/scc/response.go:26-29`（`json:"data"`/`json:"meta"`）硬编码；sc-mini 有 `ItemsKey/TotalKey`（`sc-mini/internal/tir/frontend.go:386-389`） | 迁入时**丢失** | ADR-0001:458（须声明 `ItemsKey`）+ `S3-0-decisions.md:420` V1 已接受 | **CONF-2** |
| 12 | 分页 mode 闭集 | CapIR/Pattern 侧 `offset|cursor`（`internal/pattern/search.go:107`、`crud.yaml:60`、`search.yaml:315`）vs DP/TIR 侧 `page|cursor`（`requests.go:59`、`projection/entities.go:82-83`、`tir/endpoint.go:59`） | 迁入遗留 | 无条款收口两名 | GAP-5 |
| 13 | 成员槽（主键位）词法 | `tir.Endpoint.Parameter`（`crud.go:151` = `naming.ToSnake`）→ gin `handler.go.jet:125` `:{{ .Controller.Parameter }}`、laravel `scc_api.php.jet:28,31` `{…}`；另有字面量 `:id`（`presentation/spec_path_mode.go:15,25`、`context_frontend.go:362`、`context_frontend_action.go:182`、`conformance/actions.go:473`、`conformance/derived.go:212` `+"/{id}"`） | 迁入后重设计 | RFC-0020:149-150 写 `GET /{res}/{id}`；`spec/03-pattern-composition.md:69` 只把 `parameter` 当冲突面 | **CONF-3** |
| 14 | `transport.api_prefix` + 挂载 | `TransportDesc.APIPrefix:293`、`TransportURL:299-311`；gin `mount.go.jet:7` + `routes.go.jet:20`；laravel(-cap) `transport_mount.php.jet:13` ← `skeleton/bootstrap/app.php:20 apiPrefix:` | 迁入重设计（P1-prefix 收口） | RFC-0016 §8.6:444「target 在 `target.yaml` 声明如何映射到自己的 HTTP 形态（前缀、成员路径拼写）」 | OK |
| 15 | `paths.*` 输出槽 | `Paths map[string]string:118`、`HasSlot:558`、`Slot:573`；registry 未声明槽即拒载 `registry.go:219` | 迁入 | 无条款 | GAP-2 |
| 16 | overlay 注册条目机制 `scope/slot/once/optional/abi` | `registry.go:21-33`（app/entity/page/api/service/i18n 闭集）、`:185-189` 校验、`:210` `once+i18n` 互斥、`:226` abi 须 once | 迁入重设计 | **无**；`schemas/` 下无 registry schema；`RFC-0019:193` 明确「条目机制（scope/slot/optional）由 S3b 承接」 | **GAP-6** |
| 17 | `service.sort_required_params_first` | `ServiceDesc` `target.go:286`；消费 `context_service.go:98`；只 `laravel:271`/`laravel-cap:207` 声明 | 迁入重设计 | **全库零命中**（spec/ docs/rfcs/ docs/ patterns/） | GAP-2 |
| 18 | `verify:`（T1） | `VerifyCheck:419-436`；加载期校验 `target.go:461-478` | 迁入重设计 | ADR-0001 D-t1:817「`target.yaml` 新增 `verify:`，声明构建和静态检查命令」 | OK |
| 19 | `runtime:`（T2：prepare/start/ready_url/reset/stop/auth） | `RuntimeDesc:390-411`；`RuntimeStep.Targets` 白名单 `:354`；加载期校验 `target.go:479-505` | 迁入重设计 | ADR-0001 D-t2:831 | OK（机制本体归并行 agent） |
| 20 | 复数 / snake 命名唯一实现 | `internal/naming/naming.go`（`ToSnake`/`Pluralize`/`isVowel`）；`internal/pass/naming.go` 为薄转发 | 迁入后收口 | `P1-naming.md` §1-2：`internal/pattern/naming.go` **已删除**（文件不存在，已复核） | OK |
| 21 | generic driver 与 per-target 模板的边界 | `Driver` `target.go:67-69`「"generic" is the only live value」，加载期**不校验** `driver` 取值 | 迁入重设计 | schema `driver.enum: [generic]`（`target.manifest.schema.yaml:19-22`），但 schema 无执行者 | GAP-1 |
| 22 | Action gate 视图的结构位 | `actiongate.go:34-74` 六环闭集与状态码（结构性，不读 target 词汇；语言拼写来自 #9） | 迁入 | RFC-0020 §11（码表归并行 agent） | OK |
| 23 | 前端显式渲染 / target 发现注册 | `internal/render/v2/discover.go` | 迁入 | 未取证（见 §5） | — |
| 24 | manifest 文件名与 target ID 来源 | `manifestName`；`target.go:452-453`「name is required（ID 来自 manifest，不是目录名）」 | 迁入重设计 | target.yaml 头注释（5 份各写一遍）；无条款 | GAP-1 |

## 3. 冲突逐条（Q1）

### CONF-CAP-TARGET-VOCAB-1 ｜ major ｜ `numeric.rounding` 的必填与缺省报错从未落地

- **代码事实**：`internal/render/v2/target.go:82` `Numeric NumericDesc \`yaml:"numeric,omitempty"\``；`LoadTarget`（`target.go:440-535`）逐条校验 name/kind/root/verify/runtime/action，**对 numeric 无任何断言**。`templates/vue/target.yaml`、`templates/vue-cap/target.yaml` 全文无 `numeric:` 段且能正常加载。唯一的检查是**用时报错**：`checkRounding`（`internal/render/v2/context_composite.go:19-26`）只在 `context_fragments.go:205` 的组合片段路径上被调用。
- **规范原句**：`spec/02-kernel.md:139`「每个 target **必须**在其 target 声明中给出 `numeric.rounding`」；`:152`「target 缺省 `numeric.rounding` 时 **必须**报 target 配置错误；**禁止**静默选取任一模式」。`schemas/target.manifest.schema.yaml:5` 亦把 `numeric` 列入 `required`，`:48-52` 说明其目的正是「让『target 省略 numeric.rounding』成为 schema error 而不是 silent default」——但全库无任何 Go/脚本加载该 schema（`grep -rn "target.manifest.schema" --include='*.go'` 零命中）。
- **为何不是已裁定**：DECISION-JOURNAL 对 `rounding` / `numeric` 零命中（`grep -n "rounding\|numeric"` 只命中 D-45 的 `I18N-010` 无关条目）；`R29-TD1-target-vocab.md` §1 只裁过「前端不需要 `storage:`/`action:` 段」，未裁 `numeric`。
- **收敛方向**：**改文档优先**（一份定义原则）。前端 target 永不做 narrowing cast，把它纳入 MUST 属过宽。`spec/02-kernel.md` §2.4.2 应收窄为「**凡产生 narrowing cast 或单位换算的 target（即后端存储 target）**必须声明」，并把「缺省即配置错误」明确为**加载期**断言；同时把该必填集写进新 RFC（GAP-1），否则 `omitempty` 会继续只由 Go 单方面决定。

### CONF-CAP-TARGET-VOCAB-2 ｜ major ｜ envelope 的条目键与总数键未声明，由模板/骨架单方面定值

- **代码事实**：`PaginationDesc`（`internal/render/v2/target.go:313-323`）只有 `SizeKey/DefaultSize/MaxSize/PageKey`，**没有 `ItemsKey` / `TotalKey`**。响应键集写死在三处：`templates/vue-cap/overlays/list.vue.jet:43` `rows.value = payload.data ?? payload`、`:44` `total.value = Number(payload.meta?.total …)`；`templates/gin/skeleton/scc/response.go:26-29` `Data any \`json:"data"\`` / `Meta Meta \`json:"meta"\``；Laravel 侧由 `Resource::collection(…->paginate(…))`（`templates/laravel/overlays/methods/list.php.jet:62-63`）取框架默认 envelope。
- **规范原句**：`docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md:458`（D-met-5 后果段）「收窄到 L3 闭集是行为变更，**须在 S3b 由 target 声明 `PageKey`/`SizeKey`/`ItemsKey`**（V1，见下）」；`docs/planning/integrate-sc-mini/reports/S3-0-decisions.md:420` V1 行「**接受，但保留 `data` 为默认**｜target 声明 `ItemsKey` 是正确的可移植性方向；只要默认值仍是 `data`，现有断言不必改写」。
- **回查来源**：sc-mini 有此能力且落在 IR——`/Users/edo/Projects/sc-mini/internal/tir/frontend.go:386-389` `PageKey/SizeKey/TotalKey/ItemsKey`，取值 `internal/pass/wire.go:181-184`（`page`/`per_page`/`total`/`items`）。迁入时 `TotalKey`/`ItemsKey` 两键被丢弃，Size/Page 两键改归 target.yaml。
- **为何不是已裁定**：D-39 冻结的是 **T2 通用性 24 条**；V1 不在其列，且 V1 的裁定方向就是「声明 `ItemsKey`」，本条不是重开裁定，是登记裁定未落地。
- **收敛方向**：**改代码**（一份定义优先：键名只能有一处真值）。在 `PaginationDesc` 补 `items_key`（缺省 `data`，保持 V1 的「默认值不变则断言不必改写」）与 `total_key`（缺省 `meta.total`），并让 `list.vue.jet` / `NewEnvelope` 经 render context 取值，而不是各模板自拼。

### CONF-CAP-TARGET-VOCAB-3 ｜ blocking ｜ 成员槽（主键位）有两套互不换算的真值

- **代码事实**：后端绑定的是**实体蛇形名**——`tir.Endpoint.Parameter` 来自 `internal/pattern/crud.go:151` / `search.go:140-149`（`naming.ToSnake(entity)`）→ `templates/gin/overlays/handler.go.jet:125` `api.GET("/{{ ec.Endpoint.Path }}/:{{ ec.Controller.Parameter }}", …)`、`templates/laravel/overlays/scc_api.php.jet:28` `->parameters(['{{ .Path }}' => '{{ .Parameter }}'])` 与 `:31` `{ { .Parameter } }`。前端与 conformance 绑的是**字面量 `id`**——`internal/render/v2/context_frontend.go:362` `strings.ReplaceAll(path, ":id", "${id}")`、`context_frontend_action.go:182` `RowAddressed: strings.Contains(a.Path, ":id")`、`internal/conformance/actions.go:473` 同一替换、`internal/conformance/derived.go:212` `transport(resourcePath + "/{id}")`；而 presentation 侧把 `:id` 升格为规则：`internal/presentation/spec_path_mode.go:15`「edit: exactly one segment is `":id"`」。
- **规范原句**：`docs/rfcs/RFC-0020-action-contract.md:149`「list / get / create / update / delete | rest_resource 动词（`GET /{res}`、`GET /{res}/{id}`、…）」；`:150`「transition | `POST /{res}/{id}/transitions/{action}`｜**v1 等价硬要求**」。两处都以 `{id}` 为成员槽的规范拼写，与实现实际渲染的 `{customer}`/`:quote` 不同名。`spec/03-pattern-composition.md:69` 只把 `parameter` 列为 Endpoint 的**冲突面**（"`style` 或 `parameter` 不同"），并未规定「上游 IR 用什么形态、target 怎么映射到自己的路由语法」。
- **后果**：两套拼写今天恰好都能工作（`/api/customers/123` 对客户端是同一个值），因此没有一条测试会红。但一旦作者或 pattern 改 `Parameter`（`internal/pattern/attachment.go:104,111,118` 就写死 `Parameter: "id"`，与 crud 的蛇形名规则并存），前端 `${id}` 替换与 conformance 的 `/{id}` 拼接会静默失配——**产物的真值由 Go 单方面决定**，符合性无法声称。
- **为何不是已裁定**：`RFC-0016` 批次 3（§8.6，:444/:542-548）正是这一问题的处方，但其状态为「仍属 S3b，见 §8.6」（:20 实施状态段），S3b 落的是 `transport.api_prefix` 与 `paths.*`，`resource_path` / `member_path` 两键从未进入任何 manifest；DECISION-JOURNAL 对此零命中。
- **收敛方向**：**先改文档定规则、再按规则补声明**（一份定义优先）。新 RFC 必须写出「IR 只携带逻辑成员槽（名字 + 无花名占位），target 声明其路由语法」；代码侧随后把 `member_slot_syntax` 之类的词汇位补进 `TransportDesc`/`PaginationDesc` 同级位置（本审计不改代码）。

## 4. 规范空白与勘误逐条（Q2）

### STALE-CAP-TARGET-VOCAB-1 ｜ blocking ｜ schema 与 MVP 文档在立法一套加载器会拒绝的 manifest 形状

- **文档侧**：`schemas/target.manifest.schema.yaml:23-45` 定义 `globals: [php|vue]` 与顶层 `steps: [{op: copy_skeleton|backend_crud|frontend_crud, paths, icons}]`；`docs/mvp/extending-targets.md:44-68`「### `target.yaml` 形状」把同一形状作为**现行**写法给出，`:62`「封闭 op（MVP）」，`:96`「改 `target.yaml`：`name: nestjs`，调整 `paths` 与 `globals`」，`:102`「前端同理：改 `frontend_crud` 的 `paths` / `icons`」。
- **实现侧**：`Target`（`target.go:65-118`）**没有** `globals` / `steps` 字段；`LoadTarget:448` `dec.KnownFields(true)` ⇒ 按文档写的 manifest 直接 decode 失败。五份现行 `target.yaml` 无一使用两键。Go 里唯一存在 `Steps` 的位置是 `VerifyCheck.Steps`（`:426`），语义与 schema 的顶层 `steps` 无关。
- **勘误方向**：这两处是 S3d cutover（v1 pipeline 移除，见 `templates/gin/target.yaml:20-22`）之前的形状。`docs/mvp/extending-targets.md` 的「形状 / 封闭 op / 检查清单」三节 **必须**改写为 STALE 描述 → 现行 16 键形状；`schemas/target.manifest.schema.yaml` 要么重写为可执行契约（并在 `LoadTarget` 或 `scc conformance` 里真正跑一次校验），要么在文件头把 `(informative)` 升级为「非规范、且已知落后于实现」。建议随 GAP-1 的新 RFC 一起做，避免两份漂移源。

### STALE-CAP-TARGET-VOCAB-2 ｜ minor ｜ 五份 target.yaml 的头注释把 IR 包名写成 `internal/tir2`

- `templates/{gin,laravel,laravel-cap,vue,vue-cap}/target.yaml` 首段均写「over the v2 Target IR (internal/tir2)」，`templates/gin/target.yaml:102,149,172` 与 `templates/vue/target.yaml` 进一步引用 `tir2.Metric.Agg` / `tir2.Breakdown.Bucket` / `tir2.Endpoint.Pagination`；`templates/gin/overlays/registry.yaml:71` 引用 `tir2.Constraint.Kind`。实际包是 `internal/tir`（`internal/tir/endpoint.go:1 package tir`），`internal/tir2` 目录不存在。
- **勘误方向**：属词汇表**自述文件**的指针错误，无规范影响；登记以免新 target 作者照抄。建议随 GAP-1 落点一并修正（本审计不改模板）。

### GAP-CAP-TARGET-VOCAB-1 ｜ blocking ｜ 「target 必须声明哪些键、键的闭集、缺声明的行为」无任何条款

- **缺什么**：本域的核心机制本身。现状是四份局部真值并存：① `00-decisions.md:27`（D-target）只点名 `language.types` / `storage.*` / `paths` 三段与 `overlays/registry.yaml` 的 `scope/slot/once/optional`，**未点名** `numeric/action/pagination/transport/service/verify/runtime/root/driver/name/kind/skeleton/overlays`；② `ADR-0001:139` 同一段文字；③ `schemas/target.manifest.schema.yaml`（informative，且见 STALE-1）；④ Go 的 `LoadTarget` + `KnownFields(true)`（真正的闭集守门人，`target.go:448`）。`docs/extension-mechanism.md:100` 只是将读者指向那份 schema。
- **该写在哪**：新建 **`spec/06-target-vocabulary.md`**（`spec/` 现有 00/01/02/03/04/05/06-processing-and-diagnostics/07-conformance/08-versioning，故落点建议为 **`spec/09-target-vocabulary.md`**，紧随 08 之后作为「Target 侧规范」的开篇），并派生 **RFC-0024「Target Manifest Vocabulary: closed key set and missing-declaration semantics」**（现最大号为 RFC-0023）。规范正文不得出现框架/方言专名（`spec/00-conventions.md:80`），因此取值举例须放在 RFC 附表，spec 章只写规则。
- **最小 MUST 集合**：
  1. target manifest 的顶层键**必须**是一个封闭集；声明之外的键**禁止**被加载（现状由 Go 单方面决定，须写成规范）。
  2. `name` / `kind` / `root` / `language.types` / `paths` **必须**声明；`name` **应当**是 target 的唯一 ID，目录名**禁止**参与身份判定。
  3. 每张词汇表（`language.types`、`storage.column_types`、`action.cel_types`、`storage.aggregates`、`storage.buckets`、`storage.key_cast`、`pagination`、`paths`）**必须**标明它是「覆盖契约（缺条目即构建失败，禁止产空串）」还是「可缺省声明（缺省时行为须写定）」；二者不得由 Go 的实现细节推断。
  4. 后端 target 与前端 target 的必填子集**必须**分别列举（`storage:` / `action:` / `numeric:` 段属哪一侧）。
  5. 新增一个 target **禁止**要求修改 `internal/`；若某 IR 事实无法用词汇表拼出，**必须**先扩 IR 再补 target，并在报告里登记该扩点。
  6. `spec/` 章与 `schemas/target.manifest.schema.yaml`、`docs/mvp/extending-targets.md` **必须**单向生成或有 CI 一致性断言，**禁止**三份手写并存。

### GAP-CAP-TARGET-VOCAB-2 ｜ major ｜ 缺声明时的行为（静默降级 vs 显式诊断）没有规则表

- **缺什么**：行为目前逐表而异且只写在 Go 与 target.yaml 注释里。已有**显式诊断**：`buildPager` 三条（`internal/render/v2/context.go:671,681,687`）、`lookup:739` / `TypeOf:607` / `ColumnType:635` / `KeyCastExpr:690` 的覆盖契约报错、`registry.go:189`（scope 越界）、`:219`（槽未声明）、`target.go:524`（`model_class` 缺占位符）、`:529`（`cel_types` 拼了 `language.types` 没有的类型）。**静默缺省**：`numeric` 整段可缺（见 CONF-1）、`pagination.page_key` 缺省即「该 target 不发页码」（`target.go:318-322`，无诊断）、`service.sort_required_params_first` 缺省即不排序（`target.go:283-286` + `context_service.go:98`，注释自己承认「把可选参数视为隐式可选」）、`driver` 取值加载期完全不校验（`target.go:67-69`）。
- **该写在哪**：同上 `spec/09-target-vocabulary.md`；诊断码部分交并行 agent（CAP-DIAG-CODES），本条只立法「哪些表是覆盖契约、哪些可缺省、缺省时是失败还是行为分叉」。
- **最小 MUST 集合**：
  1. 覆盖契约表缺条目**必须**构建失败，**禁止**渲染空串。
  2. 布尔型词汇位（如 `service.sort_required_params_first`）**必须**写明 false 是「不启用该行为」还是「采用另一种拼写」，二者不得同义。
  3. 可缺省的词汇位**必须**在缺省时产生**一条可寻址的诊断或构建记录**，**禁止**无声改变产物形态。
  4. `driver` 的取值闭集**必须**在加载期校验（现只在 schema 里写 `enum: [generic]` 而无执行者）。
  5. 同一条默认值**禁止**在 `target.yaml`、`patterns/registry/*.yaml`、Go 常量三处各存一份（现状见 GAP-5）。

### GAP-CAP-TARGET-VOCAB-3 ｜ major ｜ SQL 方言名的闭集无处立法，且第三数据库必须改 Go

- **缺什么**：`DialectSpelling` 结构体只有两个字段（`internal/render/v2/target.go:276-277` `SQLite` / `MySQL`），`dialectSpelling`（`:719-738`）的错误句 `:727` 写死「outside the known set (sqlite|mysql)」。⇒ 新增 Postgres 之类不是「加一份 target.yaml」，而是改 Go 的两个 struct 字段 + 一处校验，与 D-target「编译器不绑定任何目标」（`00-decisions.md:27`）的方向相悖。
- **该写在哪**：`spec/09-target-vocabulary.md`（规则）+ RFC-0024 附表（方言名→拼写槽）。注意 `spec/00-conventions.md:80` 禁止 spec 正文出现方言专名，故正文**只能**写「方言名是一个可扩闭集、扩集是编译器变更还是词汇变更」这一层规则，具体名进 RFC/`docs/`。
- **最小 MUST 集合**：
  1. 方言拼写表**必须**是「方言名 → 表达式模板」的**开键映射**（每 target 自报其引擎名），**禁止**把方言对压成固定两字段。
  2. 一个 target **必须**只声明它自己引擎那一支的拼写；其余支缺省**禁止**回退借用（现 `gin/target.yaml:140-144` 反把两支都声明，注释理由为「让方言对保持一个闭集」——该理由须由条款背书或删除）。
  3. 声明了 metric/bucket 而对应方言臂缺失时**必须**编译期报错（RFC-0018:118 已就此有一句，应上移为通用规则）。
  4. 新增方言**应当**只改词汇表；若仍须改 Go，**必须**在 `ADR`/`00-decisions.md` 登记该例外。

### GAP-CAP-TARGET-VOCAB-4 ｜ minor ｜ `storage.i18n` 只有 RFC 层条款，且零 target 声明（不推翻裁定）

- **缺什么**：`RFC-0007:416` 是本域唯一一句成文规范：「target 的 `storage.i18n` 词汇段（与既有 `storage.column_types` / `storage.aggregates` / `storage.buckets` 同一节、同一**覆盖契约**：**缺条目即构建失败，不产空串**）」——它在 RFC 里，`spec/` 正文与两份 level Profile 均无对应落点（`grep -rn "storage.i18n" spec/` 零命中）。实现侧 `I18NStorageDesc`（`target.go:176,241-252`）可解析，**五份 target.yaml 无一声明**。
- **不推翻裁定**：owner 已把「`storage.i18n` 无 target 声明」裁为已知阻塞（BRIEF §2 明列），`D-45` 第 3 条亦限定不得改 `I18N-010` 的抛出条件。本条只登记立法空白。
- **该写在哪**：`spec/02-kernel.md` §2.4（`localized_string` 所在节）追加一小节「动态轨的物理存储形态属 target 词汇，其覆盖契约与缺策略诊断见 `spec/09-target-vocabulary.md`」，把 RFC-0007 §11.6 的该句**吸收**进正文。
- **最小 MUST 集合**：
  1. `storage.i18n.strategy` **必须**取自闭集 `{entity_json, per_field_json, translation_table, locale_columns}`，编译器**禁止**设默认。
  2. 声明了 `localized_string` 字段而 target 未声明 `storage.i18n` **必须**构建失败。
  3. 该表**必须**与 `storage.column_types` 同列为覆盖契约，**禁止**产空串。
  4. 换 strategy **必须**仍满足 RFC-0007 的 C1–C11，否则显式诊断；一致性断言**必须**以语义行为为准，**禁止**把某个物理布局写成跨 target 验收条件。

### GAP-CAP-TARGET-VOCAB-5 ｜ major ｜ 分页默认值与 mode 名在四处各存一份且已漂移

- **缺什么**：同一件事（纯 CRUD list 的默认页大小 / 上限 / mode 名）现在有四处定义：① `patterns/registry/crud.yaml:60` `default: "{ mode: offset, default_page_size: 20, max_page_size: 100 }"`，其描述自陈「本段是文档性默认值，没有 expansion 执行器；活缺省由 DP 的 `internal/projection/requests.go` DeriveRequests 应用」；② `internal/projection/requests.go:59` `RequestPagination{Mode: "page", DefaultSize: 20, MaxSize: 100}`（**活**真值，mode 名为 `page`）；③ `patterns/registry/search.yaml:88` `max_page_size: default 100`；④ 五份 `target.yaml` `pagination: default_size 20 / max_size 100`。20/100 数值当前**未漂移**（本次逐份复验：`gin:216-220`、`laravel:262-265`、`laravel-cap:198-201`、`vue:70-74`、`vue-cap:80-84`），但 **mode 名已漂移**：作者面 `offset`（`internal/pattern/search.go:107` 亦只接受 `{offset,cursor}`）vs IR/DP 面 `page`（`internal/projection/entities.go:82-83`「the mode closed set (page | cursor)」、`internal/tir/endpoint.go:59`）。另 `patterns/registry/reporting.yaml:92-96` 的 `max_page_size` 默认写成字符串 `"1000"`，与 list 侧 100 是**另一个概念**（报表结果行天花板），须由条款分清，避免后续被当成同一 MUST 的两份。
- **该写在哪**：`spec/09-target-vocabulary.md` 划清「页大小上限的归属」+ `spec/05-actions-and-capabilities.md`（或 `spec/03-pattern-composition.md`）为 list 分页基线与 mode 闭集定名；数值本体只留一处（建议 `patterns/registry/crud.yaml` 为作者面唯一声明位，DP 常量改为读它或由 conformance 断言二者一致）。
- **最小 MUST 集合**：
  1. 分页 mode 的闭集**必须**只有一个名字集；`offset` 与 `page` **禁止**在作者面 / IR 面各用其一。
  2. 默认页大小与上限**必须**只有一个规范定义点，其余位置**必须**以引用或一致性断言呈现，**禁止**四份手写。
  3. target 词汇位（`pagination.size_key`/`page_key`）**必须**只承载「HTTP 参数名」，**禁止**再承载页大小默认值（现同一 YAML 段混装两类事实：`target.go:313-323`）。
  4. IR 声明了 caps 时**必须**覆盖 target 声明，未覆盖时的优先级**必须**成文（现由 `buildPager:673-690` 单方面实现）。
  5. 报表 `max_page_size` 与 list `max_page_size` **必须**在条款中显式区分，**禁止**共用同一条款号。

### GAP-CAP-TARGET-VOCAB-6 ｜ major ｜ overlay 注册条目机制（scope/slot/once/optional/abi）无条款、无 schema

- **缺什么**：`D-target`（`00-decisions.md:27`）只说「`overlays/registry.yaml` 写 `scope/slot/once/optional`」，未定义取值闭集与相互约束。真正的闭集在 Go：`internal/render/v2/registry.go:21-33`（`app/entity/page/api/service/i18n`）、`:185-189`（越界拒载）、`:192`（`ScopePage` 专属过滤）、`:210`（`once` 与 `i18n` scope 互斥）、`:219`（槽必须在 `paths` 已声明）、`:226`（`abi` 必须与 `once` 同现）。`RFC-0019:193` 明确把该机制推给 S3b：「overlay 条目机制（scope/slot/optional）由 S3b 的…」；`RFC-0019:51`（F12）亦记录「`once:` 字段已可解析，但 `schemas/` 下无对应校验……归属 S3b（target 词汇表）或 S5」。**现状核对**：`ls schemas/` 只有 6 份（`backend.ir` / `business.ir` / `capability.ir` / `frontend.ir` / `presentation.spec` / `target.manifest`），**没有** `overlay.registry.schema.yaml`；S3b 已交付机制本体但未回补立法。
- **该写在哪**：`spec/09-target-vocabulary.md` 第二节（「Target 的渲染面」）+ RFC-0024 附表；once 发布路径的**机制**归并行 agent（CAP-ACT-SVC / T12a），本条只立「条目的词汇闭集与槽位约束」。
- **最小 MUST 集合**：
  1. `scope` **必须**是封闭集且逐值定义渲染基数（每 app / 每实体 / 每页 / 每 API / 每 service / 每 catalog）；新增 scope **必须**改条款，**禁止**只在 Go 里加常量。
  2. `slot` **必须**指向该 manifest `paths` 已声明的槽；未声明**必须**加载失败。
  3. `once` / `optional` / `abi` 三者与 `scope` 的组合合法性**必须**成文（现由 `registry.go:210,226` 逐条隐式决定）。
  4. registry 条目**必须**有 schema 或被 `scc conformance` 校验，**禁止**长期只靠 Go 注释与 target.yaml 注释（F12 的遗留须收口）。

## 5. 未取证与残余不确定性

- **未实跑**：按派发约束未跑 `targets.x6`、未起 Docker、未跑 `go test ./...`。本报告全部为**静态取证**；`/v1` 前缀端到端证据引自 `P1-prefix.md` §3 表（route:list 实测），本次未复现。
- **未逐份通读**：`templates/laravel/target.yaml`（587 行）与 `laravel-cap`（527 行）只读了 `numeric/action/pagination/transport/service/paths` 与 `storage` 段落（`:59-90`、`:140-253`、`:200-314`）；`language.types` 全表、`verify`/`runtime` 全文未逐键核对。**残余风险**：这两段可能另有未在 §2 列出的词汇子键。
- **未取证能力面 #23**：`--frontend` 显式渲染与 target 发现注册（`internal/render/v2/discover.go`）只确认文件存在，未读内容，故在 §2 标「—」，不计入 OK。
- **actiongate.go 只取结构性结论**：六环闭集与状态码表（`actiongate.go:34-74`）确认其**不读** target 词汇、语言拼写经 `action.*` 注入；码表本身归并行 agent，未审。
- **`internal/tir/` / `internal/capir/` 只定点读了** `Endpoint.Pagination`（`tir/endpoint.go:58-64,367-376`）、`Endpoint.Requests/QueryKeys`（`:35-57,357-362`）、`capir/types.go:818 Parameter`；未系统枚举两包中其余承载 target 词汇的字段。
- **判据较薄弱处**：
  - CONF-2 的规范强度来自 ADR 的「须在 S3b」措辞 + `S3-0-decisions.md` 的 V1 接受行，不是 `spec/` 正文的 MUST；若汇总轮判定「ADR 后果段的处方不构成规范陈述」，本条应降级为 GAP。
  - CONF-3 的 RFC-0020 `/{res}/{id}` 一句可能被解读为「示意性成员槽」而非字面拼写；即便如此，§8.6 处方未落地 + 四处两套拼写的事实不变，本条至多从 blocking 降为 major。
  - GAP-5 中 `reporting.yaml` 的 `"1000"`（字符串型 default）是否属类型写法缺陷，未与 CAP-REPORT-ANALYTICS 的裁定对齐（该域 `GAP-RPT-01` 已列 max_page_size 相关空白），此处仅登记差异、不重复立案。
- **cross_domain_pointers**（不重复立案）：诊断码表与 `unsupported 必须报错` 机制 → 并行 agent（诊断码域，`ADR-0001:1110`）；conformance/once-staging 发布机制本体 → CAP-ACT-SVC；`PAT-SRCH-*/PAT-RPT-*` 分页与报表条款 → CAP-REL-PATTERNS / CAP-REPORT-ANALYTICS；`storage.i18n` 缺失的产物侧后果（`I18N-010`）→ CAP-PRESENT；R31-TH 的 window 参数 layout/kind 属 analytics 域，本域仅确认其未新增 target 词汇位。

<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->
