# Target 通用性整改台账（2026-10-20）

- 日期：2026-10-20（B0 纯文档批）
- 基线：`820a067`（开工时 `git rev-parse HEAD` 已核；本台账的状态列以该提交的**已提交内容**为准）
- 输入：
  - 计划 `/Users/edo/.workbuddy/plans/cosmic-pulse-turing-an1IbIl-.md`（149 行，下称「计划」）
  - 总报告 `target-genericity-audit-2026-10-13.md`；分报告 `…-A-core.md` / `…-B-pattern.md` / `…-C-render-template.md`
  - 42 条口径的权威账 `R47-audit-tagging.md`（§1.2–§1.3、§3.1、§3.3）
- 复核方法：42 条**逐条**用 Read / Grep 回到 `820a067` 的代码重验；状态不抄 10-13。凡 10-13 之后已被 `5a6c19b`（v1 退役）、`7ee9ce3`（前缀/成员槽/wire 语义外移）、`8e02deb`（命名 DRY）改变的，按现状重判并注明提交。
- ⚠️ **时效与口径**：**以 820a067 工作区实际代码为准；报告日期 2026-10-13，状态可能已漂移**。本文件是 2026-10-20 的快照，不是对 10-13 报告的追认。
- ⚠️ **并发改动**：本会话期间工作区出现另一会话未提交的 B5 改动（`patterns/registry/{crud,search}.yaml` + 两个新测试）。B0 未触碰它们；本台账以 HEAD 判定状态，另在 §2.4 单列工作区现状。

---

## 1. 总账

| 口径 | 数量 | 说明 |
|---|---:|---|
| 审计条目 | **42** | A-F1/F2/F3 + B-P-01…08 + C 域 31 条；A-F4 并入 C-R-11，A-F5 不计（非 target 轴） |
| 严重度 | **6 / 18 / 18** | 阻塞 / 重要 / 次要 |
| T1（v1 管线） | **18** | 全部随 `5a6c19b`（2026-10-14 删 v1）闭合 |
| T2（v2 / 跨层） | **24** | 本轮整改对象；计划记「13 open + 2 partial」与本表一致 |
| `closed` | **26** | 18 条 v1 退役 + 8 条在 `820a067` 已修 |
| `open` | **13** | 见 §1.1 |
| `partially-closed` | **2** | B-P-08、R-23 |
| `by-design` | **1** | R-11（`spec/12:156-158` 立法只发两方言） |

### 1.1 13 条 `open` 的批次归属

| 归属 | 条目 | 备注 |
|---|---|---|
| B2 | R-06、R-07、R-08、R-09 | A2 的 5 个 naming 键 + search 前缀单一化 + `_invariant` 具名常量 |
| B3a | B-P-02 | `:id` 冒号形态进 `RoutePath` 载体；wire 匹配表是必改点 |
| B3b | R-22（半） | 只覆盖 `tsPath`；`rowPayload` 的 `[row.id]`/`row.` 未排期 |
| B1 + B2 + B3b | R-27（分摊） | 词汇钩子盘点项；JS 谓词编译钩子无批次承接 |
| B4 | A-F2、R-10、R-31 | 死常量 / once ABI / 六环 |
| **未覆盖** | B-P-04（词汇残余）、R-21、R-28 | 需 lead 裁：并入 B2/B4，或登记为后续批 |

> B-P-04 的 DRY 半边已由 `8e02deb` 闭合（`internal/pattern/naming.go` 删除、pattern 改用 `internal/naming`）；**资源命名（pluralize/snake_case）仍无 target 覆盖口子**，A2 的 5 个键不含它。
>
> R-21 与 R-28 是同一机制缺口的两面：Jet 无模板内函数（`pipeline.go:80-87` 仅 6 个 global），谓词→JS 的编译与新增公用函数都只能改 Go。B1–B5 没有承接「target 侧谓词拼写」的批次。

### 1.2 两条 `partially-closed`

- **B-P-08**：`/api` 已从 registry 移除（`crud.yaml:144` `api_base: "/{resource_path}"`），`snance_case` 拼写已修（`search.yaml:290`）；残余是 `crud.yaml:191` 的 `:id/edit` 与 `search.yaml:296` 的 `saved_views_route`，归 B5。
- **R-23**：SQL 骨架已由 `spec/12:160-161` 合法化（结构词不属方言词汇），不再需要「搬不搬模板」的裁决；残余是布尔分组硬编码 `CASE WHEN`（`context_reporting.go:443`）与 fail-loud，**无批次承接**。

### 1.3 8 条在 `820a067` 已闭合（`7ee9ce3`，2026-10-17）

A-F1、B-P-01、B-P-03、B-P-05、B-P-06、B-P-07、R-04、R-33。该提交同时改了 `schemas/`、`internal/pattern/{crud,search,masterdetail}.go`、`internal/render/engine.go`、五份 `target.yaml` 与 `internal/render/v2/context_frontend.go`，与本组逐条对得上。

### 1.4 18 条 T1 已闭合（`5a6c19b`，2026-10-14）

A-F3、R-01、R-02、R-03、R-12、R-14、R-15、R-16、R-17、R-18、R-19、R-20、R-24、R-30、R-32、R-35、R-36、R-37。v1 的 `internal/pass/lower.go` 管线段、`internal/render/pipeline`、以及旧 `templates/` 下的 v1 overlay/skeleton 已整批删除（`internal/pass` 包本身仍有 v2 共享 pass 文件）；**不要再按 10-13 的地址去修**。

---

## 2. 八项订正（相对 10-13 报告与计划初稿）

### 2.1 规范级冲突一：`spec/10:58` 要求的能力，`TransportDesc` 没有

`spec/10:58`（MUST 级）：「**路由语法**（`:id` vs `:customer`）由 target 在 `transport` 词汇中声明映射规则」。而 `internal/render/v2/target.go:289-294` 的 `TransportDesc` 只有 `APIPrefix`；`schemas/target.manifest.schema.yaml:119-123` 的 `transport` 也只允许 `api_prefix`。⇒ 规范描述了一个**当前无法声明的键**；不是「实现落后」，是「规范与加载器互斥」。A1 选择推翻该条，而不是补键。

### 2.2 规范级冲突二：给 `transport` 加键会直接加载失败

`schema:121` 对 `transport` 设 `additionalProperties: false`，`LoadTarget` 又用 `dec.KnownFields(true)`（`target.go:448`）。计划 §5 若照字面「加一个成员槽键」，**五份 target.yaml 会在加载期全红**。A1 因此明确「不加键」；B3b 的负例正是「向 `transport:` 塞成员槽键 ⇒ 加载红」。

### 2.3 规范级冲突三：`spec/10:53` 的一致性断言不存在

`spec/10:53` 称页大小默认值唯一落点是「Pattern registry `crud` 文档位 + **conformance 一致性断言**」。全仓 `internal/conformance` 没有该断言：`onceabi_test.go:49-50` 只是夹具文本，`v2_conformance_golden_test.go:580` 只断言 endpoint 分页字段。⇒ 该句描述了一个**不存在的守卫**。A3 要求先补 `internal/pattern` 一致性断言，再把条文改成真实落点。

### 2.4 最深违例：`wire.go` 把路由语法当 map 键与匹配谓词

计划新抓到的点属实，且比发射端更严重：

- `internal/projection/wire/wire.go:632-638`：`routeActions` 的键是 `":id"`；
- `wire.go:788-790`：`strings.HasSuffix(rest, "/:id")` 直接按冒号形态匹配。

只把 pattern 发射端的 `:id` 换掉而不动这里，WIRE-001 交叉检查会立刻失效。**B3a 的必改点**；这也是 A1「词汇表不承载路由语法」的最强证据。

> 落盘记录：B5 已把 `search.yaml:296` 的 `saved_views_route` 删除并改 `route_prefix: search_route`，并把 `crud.yaml` 的 `:id/edit` 改为 `{id}/edit`；B5 随 `28a765b` 提交，B-P-08 转 `closed`（见 §6）。

### 2.5 计划 §3 自纠一：R-23 不再需要 owner 裁决

`spec/12:160-161` 已立法「`SELECT/FROM/WHERE/GROUP BY/ORDER BY/CASE WHEN` 是 SQL 结构词，不属方言词汇」。⇒ 骨架留生成器合法；R-23 从「需裁决搬不搬」降为「补 fail-loud + 外置布尔分组 `CASE WHEN`（`context_reporting.go:443`）」。**但计划没有给这个残余分配批次**（见 §5.3）。

### 2.6 计划 §3 自纠二：页大小不是「三份真值」，是一个键混装两个事实

`target.pagination.max_size` 另有活消费者：前端 reference 选项页大小 `OptionPageSize`（`context_frontend.go:1457-1460`，缺失即构建失败）。⇒ 不能把它当死字段直接删；A3 拆成「列表 caps（DP 唯一真值）」与「`pagination.options_size`（vue/vue-cap）」两个事实。

### 2.7 计划 §3 自纠三：`buildPager` 的 target 回落走不到

带 `list` 的端点 DP 必填 caps（`internal/lower/endpoint.go:115-121`，缺 surface 直接报错），所以 `context.go:903-928` 的 target 回落只影响手搓 IR 的测试。B1 的负例必须证明「IP 无 caps ⇒ 显式失败」，而不是静默 20/100。

### 2.8 性质纠正：`saved_views_route` 是矛盾值，不是双真值

`search.yaml:296` 声明 `/{resource_path}/saved-views`，实现（`wire/actions.go:337-345` 的 `searchBase + "/saved-views"`）服务的是 `/<resource>/search/saved-views`。补消费者会**改变线上路由**，牵动 wire/前端/conformance ⇒ 应删 yaml、Go 为唯一真值，并以 wire↔renderer 一致性断言代替（B5）。

---

## 3. 42 条逐条台账（基线 `820a067`）

状态词：`open` / `partially-closed` / `closed` / `by-design` / `not-scheduled`。归属批次里的「—」表示无需再派。B-P-04、R-21、R-22、R-23、R-27、R-28 六行已按 §6.6 改为裁决后终态，证据列同步为工作区地址。

| ID | 严重度 | 文件:行（10-13 原址） | 状态 | 归属批次 | 复核证据（2026-10-20，基线 820a067；§6.6 六行为工作区） |
|---|---|---|---|---|---|
| A-F1 | 阻塞 | `wire.go:610,634,668,727` | `closed` | —（`7ee9ce3`） | 生产 Go 已无 `"/api"` 字面量；前缀只由 `TransportDesc.APIPrefix` + `TransportURL`（`target.go:289-299`）提供，wire 的命中仅在注释与测试 |
| A-F2 | 重要 | `analytics/window.go:121-124`（消费 `sqlgen.go:509-511,113-114`） | `open` | B4 | 常量仍在 `window.go:122-123`；生产调用者已消失（`paramLayout` 无外部引用，`SQLParam` 已无 `Layout` 字段）；残留是死常量 + `spec/level-2-profile.md:227-228` 仍以其为权威 |
| A-F3 | 次要 | `pass/lower.go:32-37`；`compile.go:105-110,573` | `closed` | —（v1 退役） | `internal/pass/lower.go` 已随 `5a6c19b` 删除；`compile.go` 现以 `BackendTarget == ""` 表示不渲染（109-112），无 silent target 默认值 |
| B-P-01 | 阻塞 | `pattern/crud.go:156`；`search.go:164` | `closed` | —（`7ee9ce3`） | 当前 `Base: "/" + path`（`crud.go:157`；`search.go:165`），前缀由 render 按 target 声明拼 |
| B-P-02 | 阻塞 | `crud.go:136`；`attachment.go:109,116` | `open` | B3a | `crud.go:137`、`attachment.go:111/118` 仍写 `:id`；wire 匹配表仍以 `/:id` 为键（`wire.go:634-637,788`） |
| B-P-03 | 重要 | `crud.go:149` vs `search.go:138`；CapIR golden:12-38 | `closed` | —（`7ee9ce3`） | `search.go:139` 已改 `Path: path`；`conformance/level-2/crud-search` 的 endpoint 只剩 `invoices`(14) 与 `invoices/search`(24)，无 `/invoices` 第二张脸 |
| B-P-04 | 重要 | `pattern/naming.go:44-50`；`naming/naming.go:59-71` | `by-design` | —（§6.6） | `internal/pattern/naming.go` 已删（`8e02deb`），pattern 改用 `internal/naming`；资源路径与表名是 DB/后端路由/前端调用/分析 SQL 的共享契约，target 化会致同一资源 URL 漂移 ⇒ 必须 target-invariant；若要改复数化，入口在领域输入（显式资源名） |
| B-P-05 | 重要 | `schemas/capability.ir.schema.yaml:105-110` | `closed` | —（`7ee9ce3`） | schema 内 `php` 零命中；`expression_rule.required` 仅 `[kind, expression]` |
| B-P-06 | 次要 | `schemas/backend.ir.schema.yaml:72,117,122`；`tir/types.go:112` | `closed` | —（`7ee9ce3`） | schema 无 `php`；`internal/tir/types.go` 已不存在（tir 拆分），全包无 PHP 字段 |
| B-P-07 | 次要 | `pattern/masterdetail.go:101` | `closed` | —（`7ee9ce3`） | 注释已改为 target 中立语（`masterdetail.go:95-97`「the target's foreign-key column overlay renders」） |
| B-P-08 | 次要 | `crud.yaml:141,188,278,301`；`search.yaml:286-292` | `partially-closed` | B5 | `api_base` 已去 `/api`（`crud.yaml:144`）、`snance_case` 已修（`search.yaml:290`）；仍余 `crud.yaml:191` `:id/edit` 与 `search.yaml:296` `saved_views_route` |
| R-01 | 阻塞 | `render/pipeline/crud_backend.go:272-281` | `closed` | —（v1 退役） | v1 包已删；v2 走 `paths` 槽 + target 命名配方 |
| R-02 | 重要 | `pipeline/crud_backend.go:35-45` | `closed` | —（v1 退役） | 同上 |
| R-03 | 次要 | `crud_backend.go:175-277`；`crud_frontend.go:132,146,166,173,176` | `closed` | —（v1 退役） | 同上 |
| R-04 | 次要 | `render/engine.go:172-176` | `closed` | —（`7ee9ce3`） | `TargetPaths` 全仓零命中 |
| R-06 | 重要 | `v2/context.go:308,500`；`context_export.go:89`；`context_reporting.go:515` | `open` | B2 | 三处仍 `ep.Resource + "Controller"`（`context.go:421/506/737`、`context_export.go:89`、`context_reporting.go:515`）；五份 `target.yaml` 无 `controller_suffix` |
| R-07 | 重要 | `context_service.go:83,105-115` | `open` | B2 | `ContractClass: class + "Contract"`（83）仍硬编码；参数排序已 target 化（98 读 `SortRequiredParamsFirst`），残余是后缀 |
| R-08 | 重要 | `context_frontend.go:264-270`；`context_frontend_action.go:425-430` | `open` | B2 | 三个函数名仍在 Go（`context_frontend.go:706/710/720`）；五份 `target.yaml` 无 `stats_fetch`/`breakdown_fetch`/`related_fetch` |
| R-09 | 次要 | `v2/context.go:523` | `open` | B2 | `_invariant` 仍在 Go（`context.go:778`）；A2 决定**留 Go**，提为具名常量并补「同 IR 两后端 422 键集相等」断言 |
| R-10 | 次要 | `v2/onceabi.go:159` | `open` | B4 | `Method: "execute", Returns: "array"` 仍硬编码；overlay registry 只有 `"*"` |
| R-11 | 次要 | `v2/target.go:585-599` | `by-design` | 不排期 | 现 `dialectSpelling`（`target.go:719-728`）仍闭集 `sqlite` / `mysql`；`spec/12:156-158` 明文「只发出 sqlite 与 mysql」⇒ 已是立法上限，不按违例处理 |
| R-12 | 次要 | `crud_backend_vm.go:442,659-669,737` | `closed` | —（v1 退役） | v1 删 |
| R-14 | 重要 | `crud_backend_vm.go:190-203` | `closed` | —（v1 退役） | v1 删；v2 由模板 range |
| R-15 | 重要 | `crud_backend_vm.go:614-635` | `closed` | —（v1 退役） | 同上 |
| R-16 | 阻塞 | `crud_backend_vm.go:671-704` | `closed` | —（v1 退役） | v1 删；v2 舍入由模板侧 `narrow()` 承担 |
| R-17 | 重要 | `crud_backend_vm.go:750-760` | `closed` | —（v1 退役） | v1 删 |
| R-18 | 阻塞 | `crud_backend_vm.go:341-385` | `closed` | —（v1 退役） | v1 删；列类型走 `storage.column_types` |
| R-19 | 重要 | `crud_backend_vm.go:419-436` | `closed` | —（v1 退役） | v1 删 |
| R-20 | 重要 | `crud_backend.go:347` | `closed` | —（v1 退役） | v1 删 |
| R-21 | 重要 | `context_frontend_action.go:313-366` | `closed` | —（D-49） | A5/D-49 已把 10 个闭集谓词、`row`/`form` 访问器与析取拼写迁入两份前端 `target.yaml` 的 `action.*`；`frontDisabledAtom`（`context_frontend_action.go:380`）只解析+代入；加载期 `validateActionPredicates`（`target.go:724`）+ 使用期 `PredicateExpr`/`AccessorExpr`（`target.go:906/918`）fail-loud；测试 `context_frontend_predicates_test.go` |
| R-22 | 重要 | `context_frontend.go:137-139`；`context_frontend_action.go:262,267` | `closed` | —（§6.6） | B3b 已移 `tsPath`；第二轮把 `FrontPayloadEntry` 改为 `{Key, Selection, Field}`（`context_frontend_action.go:90`），`list.vue.jet:150` 拼 `[row.id]`/`row.<field>`；测试 `TestRowPayloadCarriesRowFactsNotExpressions`（`context_frontend_action_test.go:985`）；产物逐字节不变 |
| R-23 | 重要 | `context_reporting.go:245-491` | `by-design` | —（§6.6） | 字段类型闭集在 `internal/bir/validate.go:226-228` 上游校验，未知 `GroupType` 到不了渲染器（`internal/lower/reporting.go:253/262/319` 只复制 BIR 类型）；`CASE WHEN` 是 `spec/12:160-161` 合法化的 SQL 结构词，`'true'/'false'` 是跨 target API 字符串键契约；外置两行片段只加面不加能力 |
| R-24 | 次要 | `pipeline/globals.go:9-27,29-35,62-73` | `closed` | —（v1 退役） | v1 删 |
| R-27 | 重要 | `templates/*` 的 v2 词汇盘点 | `closed` | —（D-49） | 与 R-21 同一机制缺口，随 A5/D-49 收口：B2 已落命名/页大小键，B3a/B3b 落路由标点，A5 落前端谓词/访问器/析取（两份 `target.yaml` 的 `action.*`）；「五份 yaml 零命中」不再成立 |
| R-28 | 次要 | `v2/pipeline.go:67-73` | `by-design` | —（§6.6） | Jet globals 仍仅 6 个（`pipeline.go:80-87`）；通用模板函数 API 会把 target 从数据变成 Go 插件（版本/命名冲突/沙箱面），A5 已用数据满足唯一具体需求；重开条件=出现占位符词汇无法表达的具体需求 |
| R-30 | 次要 | `templates/{laravel,vue,laravel-cap}/…/list.php.jet:11` | `closed` | —（v1 退役） | v1 模板随 `5a6c19b` 删除；现行 laravel `methods/list.php.jet:63` 用 `.Pager.SizeKey/DefaultSize/MaxSize`，已无 `paginate(20)` |
| R-31 | 重要 | `v2/actiongate.go` vs `laravel/…/action_controller.php.jet:39-46` | `open` | B4 | `SixRingSpec`（`actiongate.go:63-79`）仍无生产消费者；laravel 与 laravel-cap 模板各写一份 `private const GATE`（39-46，245 range） |
| R-32 | 次要 | `pipeline/paths.go` + `crud_backend.go:57-58` | `closed` | —（v1 退役） | v1 删 |
| R-33 | 次要 | `v2/context_frontend.go:836-850` | `closed` | —（`7ee9ce3`） | `formPayloadKeys` 仅测试/注释残留；lowering 侧单轨 |
| R-35 | 次要 | `pipeline/bigint_test.go:68-105` | `closed` | —（v1 退役） | v1 测试删 |
| R-36 | 次要 | `pipeline/prohibited_test.go:98-101` | `closed` | —（v1 退役） | v1 测试删 |
| R-37 | 次要 | `pipeline/numeric_rounding_test.go:127-181` | `closed` | —（v1 退役） | v1 测试删 |

> 表内行号是 2026-10-13 的**原址**（便于回查旧报告）；「复核证据」列除 §6.6 的六行（工作区地址）外，给的是 `820a067` 的现状地址。两者不一致时以证据列为准。

---

## 4. A1–A4 摘要与可证伪实验

完整草案（七字段：现状 / 裁决 / 理由三条 / 实验 / 规范落点 / 影响批次 / 重开条件）见
[DECISION-2026-10-20-target-genericity-architecture.md](DECISION-2026-10-20-target-genericity-architecture.md)。

### A1 路由语法属模板，不设 `transport` 词汇键

- **裁决**：IR/CapIR 只携**逻辑成员槽名**与**成员位标记**；路由标点（gin `:`、laravel/vue `{}`）由各 target 模板拼写；`transport` 只保留 `api_prefix`。
- **推翻**：`spec/10:58` 第二条与 §2 表格「成员槽语法」四字。
- **可证伪**：把 gin 模板的 `:{{ .Slot }}` 改成 `{{ "{" }}…{{ "}" }}` ⇒ gin 全部路由改变，而 `internal/` 与五份 `target.yaml` **一字不动**。若必须改 Go，A1 错。

### A2 命名词汇只要 5 个键，其余四类各归其位

- **裁决**：`naming:` = `controller_suffix` / `service_contract_suffix` / `stats_fetch` / `breakdown_fetch` / `related_fetch`（值 = 今日字面量，产物零 diff）。once ABI 进 overlay registry 的 `abi.service_signature`；`_invariant` 留 Go；六个 search 前缀改读 `OverlayRegistry.ActionMethod`；`ActionController` 留模板。
- **可证伪**：gin 改 `controller_suffix: Handler` ⇒ gin 类名/文件名/import 同变、laravel 产物逐字节不变；`naming` 下加 `typo_key` ⇒ schema 与 loader 双红；删 vue 的 `related_fetch` 且 fixture 含 related ⇒ 构建红。

### A3 页大小拆成「列表 caps」与「选项页大小」

- **裁决**：列表 caps 唯一真值 = DP（`projection/requests.go:59`）；删 `PaginationDesc.DefaultSize/MaxSize`、五份 yaml 两行、schema 两行；`buildPager` 缺 caps ⇒ 报 producer 违约；新增 `pagination.options_size`（vue/vue-cap = 100）供 `OptionPageSize`。
- **可证伪**：`pagination.default_size` 塞回任一 `target.yaml` ⇒ `LoadTarget` 红；`crud.yaml` 默认值 20→21 ⇒ 新断言红；手搓无 caps 的 `tir.Pagination` ⇒ 显式报错，而非静默 20/100。

### A4 六环接回视图模型，删模板两份 `GATE`

- **裁决**：环序/码/状态进 `ActionGateView`，模板 `range`；删 laravel 与 laravel-cap 的 `private const GATE`；gin 维持 `SCC_UNSUPPORTED`，不新造六环。
- **可证伪**：从 `SixRingSpec` 删一行 ⇒ 两份生成物的 `GATE` 数组各少一环且测试红；改动前删 Go 行**无任何生成物变化**（证明双轨）。

---

## 5. 批次图与每批负例

### 5.1 波次（计划 §5；真实并行度 2，不是 3）

```
wave1: B0(docs) ∥ B5(docs/tests)
wave2: B1(v2)   ∥ B5
wave3: B2(v2)   ∥ B3a(projection)
wave4: B3b(v2)  ∥ (B5 收尾)
wave5: B4(v2)
```

共享热点是 `internal/render/v2` 与 `schemas/`；`projection/wire` 与 `render/v2` 在 wave3/4 才真正分开。

### 5.2 每批必须带的负例（计划原文，B0 只登记）

- **B1**：`pagination.default_size` 塞回任一 `target.yaml` ⇒ `LoadTarget` 红；`crud.yaml` 默认值改 21 ⇒ 新断言红；手搓无 caps 的 `tir.Pagination` ⇒ 显式报错而非静默 20/100。
- **B2**：gin 改 `controller_suffix: Handler` ⇒ gin 类名/文件名/import 同变、laravel 不变；`naming` 下加 `typo_key` ⇒ schema 与 loader 双红；删 vue 的 `related_fetch` 且 fixture 含 related ⇒ 构建红灯。
- **B3a**：`grep '"/:id"' internal/projection`（排除测试）= 0；goldens 的 `path:` 行逐字节不变（只允许载体字段变）。
- **B3b**：五 target 路由串逐字节不变；`grep '"/:id"' internal/render/v2`（排除测试）= 0；向 `transport:` 塞成员槽键 ⇒ 加载红。
- **B4**：生成物 `GATE` 数组逐字节不变；Go 环表删一行 ⇒ 生成物少一环且测试红。
- **B5**：把 `:id` 塞回 `crud.yaml:191` ⇒ 元数据测试红；yaml 声明 `/x/saved-views` 而实现 `/x/search/saved-views` ⇒ 一致性断言红。

### 5.3 计划未覆盖的缺口（需 lead 裁）

| 缺口 | 现状 | 建议 |
|---|---|---|
| B-P-04 资源命名 | pluralize/snake_case 仍是编译器内置，A2 的 5 键不含它 | 并入 B2 增第 6 键（`resource_naming`），或明确「本代不做」 |
| R-21 JS 谓词编译 | `frontDisabledAtom` 直接拼 JS | 先做词汇形态设计（闭集谓词 + 每 target 一组拼写），单列 B4.5 |
| R-28 Jet 函数机制 | 新增公用函数必须改 Go | 与 R-21 同批；否则 R-21 只能继续留在 Go |
| R-23 残余 | 布尔 `CASE WHEN` + fail-loud | 并入 B3b 或 B4 的顺手项 |
| R-22 `rowPayload` 半 | `[row.id]`/`row.` 仍是 Go 拼 JS | 与 R-21 同一设计面 |
| A-F2 删常量后的规范引用 | `spec/level-2-profile.md:227-228` 仍点名两个常量 | B4 的允许改清单需加该文件 |

---

## 6. 批次收口（2026-10-20；B0–B5 `28a765b`，第二轮 `b78a687`）

> §1/§3 是 `820a067` 的基线快照；本节是 B0–B5 落盘后的**实测状态**，§6.6 追加第二轮（裁决后）并给出最终口径。证据均为文件内容与实跑结果；两轮提交号见 §6.5。

### 6.1 状态重算

> 中段三列是 B0–B5 落盘时的快照（历史）；末列是 §6.6 裁决后的最终口径。

| 状态 | 基线（§1） | 收口后（B0–B5） | 变化 | 裁决后（§6.6） |
|---|---:|---:|---|---:|
| `closed` | 26 | **35** | +9：B-P-02、B-P-08、R-06、R-07、R-08、R-09、A-F2、R-10、R-31 | **38** |
| `partially-closed` | 2 | **3** | B-P-08 → closed；R-22、R-27 由 open 转 partial；R-23 保持 | **0** |
| `open` | 13 | **3** | 余 B-P-04、R-21、R-28（§6.3） | **0** |
| `by-design` | 1 | 1 | R-11 不变 | **4**（R-11、R-23、B-P-04、R-28） |

### 6.2 批次交付与负例

| 批 | 交付 | 对应条目 | 机械证据 |
|---|---|---|---|
| B0 | A1–A4 裁决、42 条台账、D-48、原报告指针、`PROGRESS` 解冻登记 | — | 纯文档；`DECISION-JOURNAL.md` D-48 |
| B1 | `PaginationDesc` 只余 `size_key`/`page_key`/`options_size`；列表 caps 唯一真源 = DP L3；缺 caps 显式失败；`spec/10 §4` 改写 | R-27（部分） | `target_schema_test.go:TestTargetSchemaPaginationMatchesLoader`（`default_size`/`max_size` 回归红）；`context_frontend_pager_test.go` 零 caps 报 `DP producer`；`options_size` 缺失红；`pattern/pagination_defaults_test.go` 钉 DP 基线 |
| B2 | `naming` 闭集 5 键；Controller/Contract/stats-breakdown-related 全走配方；search 调用名读 registry `action_methods`；`_invariant` 具名常量；`spec/10 §2/§3` | R-06/07/08/09 | `naming_test.go`（typo 键、缺键、malformed、`controller_suffix: Handler` 视图翻转）；`search_registry_test.go`；五份 `target.yaml` 的 naming 块逐字一致；产物标识符零 diff |
| B3a | `RoutePath{Base,Member,Slot,Suffix}` 进 CapIR/TIR/pattern；wire 匹配改载体；`crud/search/attachment` 不再拼 `:id` | B-P-02 | `routepath`/`capir`/`pattern`/`wire` 的 `route_carrier_test.go`；goldens 的 `path:` 行零 diff；生产 `"/:id"` 零命中 |
| B3b | `SpellJSPath` 成为 JS 标点唯一拼写点；删 `tsPath`/`tsPathOf`；`RowAddressed` 读载体；`spec/10 §5` 落 A1 | R-22（半：`tsPath` 闭，`rowPayload` 留） | `route_spelling_test.go`（表驱动 + 生产源码 `":id"` 扫描）；新增 `transport` 成员槽键负例（`member_slot`/`path_param_style`/`route_syntax` 均加载红）；模板与 goldens 零 diff；conformance PASS |
| B4 | 六环表由 `SixRingSpec` 投影（`SixRingSpecRow`/`ActionGateRingView`）；laravel/laravel-cap 模板硬编码 GATE 删除；once ABI 对象化 `{services,method,returns}`；`window.go` 死常量删除；`spec/level-2-profile.md` 去符号引用 | A-F2、R-10、R-31 | `TestActionControllerGateTableIsDerivedFromSixRingSpec`（6 行逐项匹配 spec + 模板无码字面量）；`onceabi_test.go` 三负例 + 声明值提取正例；`grep LayoutDate/paramLayout` 零命中；once-ABI goldens 零 diff |
| B5 | `search.yaml` 删 `saved_views_route`；`crud.yaml` 改 `{id}/edit`；占位符元数据测试；wire↔renderer saved-view 路由一致断言 | B-P-08 | `registry_placeholder_test.go` 三测试；`search_wire_route_test.go` 正负例 |

### 6.3 仍未排期（需 owner / 后续批裁决）

> 本节是 B0–B5 落盘时的快照；表内 5 项已于同日全部裁决（R-21、R-22 → closed，B-P-04、R-23、R-28 → by-design），终态见 §6.6。

| 缺口 | 为什么本轮不做 | 建议 |
|---|---|---|
| B-P-04 资源命名（pluralize/snake_case） | A2 明确只要 5 个命名键；资源路径命名影响所有 target 的 URL，属独立设计面 | 单独立项；若做，加 `resource_naming` 闭集并补五 target 一致断言 |
| R-21 JS 谓词编译 | 需要「闭集谓词 × 每 target 拼写」的词汇设计；B1–B5 无承接 | 与 R-28 同批设计（谓词拼写钩子），先出 DECISION 再落码 |
| R-28 Jet 自定义函数机制 | 新增公用函数目前只能改 Go；与 R-21 是同一机制缺口 | 同上 |
| R-23 残余（布尔 `CASE WHEN` + fail-loud） | `spec/12` 已合法化 SQL 结构词；残余是报告层局部硬编码 | 小批顺手项：外置布尔分组 + 缺键 fail-loud |
| R-22 `rowPayload` 半 | `[row.id]`/`row.` 仍由 Go 拼 JS；与 R-21 同一设计面 | 并入 R-21 批 |

### 6.4 停止条件与偏差

- B1/B2 标识符与页大小：产物零 diff（goldens 空 diff；B2 调用名逐项比对一致）。
- B3a：goldens 的 `path:` 行零 diff；生产 `"/:id"` 零命中（注释除外）。
- B3b：五 target 路由串零 diff（模板未改）；`internal/render/v2` 生产 `":id"` 字面量零命中；`transport` 负例红。
- B4：**唯一偏差**——生成物 GATE 数组的**值与顺序不变**，但 `parameters_invalid` 一行的列对齐由历史 2 空格规范为 3 空格（模板原表的一处手工对齐不一致）。`CodePad` 统一按最宽 code 计算，不复制该异常；若必须逐字节复刻，需在 Go 里编码一行特例，判定为不可接受的第二真值。
- B3b 附带把 `spec/10 §2` 的 `transport` 单元格从「API 前缀、成员槽语法」改为「API 前缀」——这是 A1 落盘文本的必然结果，非扩权。
- 全量验证：`regress.sh all` → 8 个变更包 PASS + `conformance (all extensions)` PASS，0 失败；`git diff -- conformance/goldens internal/compile/testdata` 空。

### 6.5 提交

B0–B5 已提交为 `28a765b`（`refactor(target): make routes, naming, pagination and gates target-owned`），第二轮（R-22 + A5/D-49）已提交为 `b78a687`（`refactor(frontend): make payload and predicate spelling target-owned`）。两次提交均排除与整改无关的既有改动：`.workbuddy/memory/**`、`.workbuddy/skills/*.zip`、`docs/planning/realsee-blind-audit/`、`reports/cap-audit-impl-wave1-review-2026-10-20.md`、`tasks/capability-audit-wb-prompt-impl-59.txt`。

第二轮（R-22 + A5/D-49）的提交范围：新文件 `reports/DECISION-2026-10-20-a5-frontend-predicates.md`、`internal/render/v2/context_frontend_predicates_test.go`；改动 `internal/render/v2/{context_frontend.go,context_frontend_action.go,context_frontend_action_test.go,target.go}`、`schemas/target.manifest.schema.yaml`、`templates/{vue,vue-cap}/target.yaml`、`templates/vue/overlays/list.vue.jet`、`spec/10-target-vocabulary.md`、`DECISION-JOURNAL.md`（D-49）。上述排除项不变。

### 6.6 裁决后收口（2026-10-20 第二轮）

> owner 采纳 §6.3 的建议后，两批代码在**同一工作日**落盘：R-22 把行 payload 结构化，A5（D-49）把前端谓词/访问器/析取拼写外移到 target 数据；R-21 与 R-27 随之关闭。本节是 42 条的**最终口径**。

#### 6.6.1 已关闭（3 条）

| 条目 | 交付 | 证据 |
|---|---|---|
| R-22 | `FrontPayloadEntry` 改为 `{Key, Selection, Field}`；JS 拼写归模板 | `internal/render/v2/context_frontend_action.go:90`（结构体）、`:315-328`（`rowPayload` 只填行事实）；`templates/vue/overlays/list.vue.jet:150` 拼 `[row.id]` / `row.<field>`；`TestRowPayloadCarriesRowFactsNotExpressions`（`internal/render/v2/context_frontend_action_test.go:985`）；生成物逐字节不变 |
| A5 / R-21 | 10 个闭集谓词、`row`/`form` 访问器、析取分隔与包裹迁入 target 数据 | `templates/vue/target.yaml:94-111`、`templates/vue-cap/target.yaml:107-124` 的 `action.predicates`/`accessors`/`disjunction`；`schemas/target.manifest.schema.yaml:113-125`；加载期 `validateActionPredicates`（`internal/render/v2/target.go:724`），使用期 `PredicateExpr`/`AccessorExpr`（`target.go:906/918`）缺键 fail-loud；`frontDisabledAtom`（`context_frontend_action.go:380`）只解析+代入；测试 `internal/render/v2/context_frontend_predicates_test.go`（含 `TestPredicateCompilerCarriesNoJavaScript`）；裁决 `reports/DECISION-2026-10-20-a5-frontend-predicates.md`、D-49 |
| R-27 | 词汇盘点项随 A5 收口 | 路由标点（B3a/B3b）、命名键（B2）与前端谓词（A5/D-49）均有 target 落点；`target.yaml` 不再是「谓词无钩子」状态 |

三项的生成物与 goldens **零 diff**（`git diff -- conformance/goldens internal/compile/testdata` 空）。

#### 6.6.2 by-design（3 条，加原有 R-11）

- **B-P-04（资源命名 pluralize/snake_case）**：资源路径与表名是 DB、后端路由、前端调用与分析 SQL 的**共享契约**。target 作用域命名会让 gin 与 vue 对同一资源 URL 产生契约漂移，因此必须 target-invariant。若将来需要非默认复数化，入口在**领域输入**（显式资源名），不在 `target.yaml`。**重开条件**：出现「按输入指定资源命名策略」的需求。
- **R-28（通用 Jet 函数机制）**：按 YAGNI 驳回。通用模板函数 API 会把 target 从数据变成 Go 插件，并引入版本、命名冲突与沙箱面。A5 已用数据满足唯一具体需求，target 保持为数据。**重开条件**：出现占位符词汇无法表达的具体需求（先扩占位符，再谈函数 API）。
- **R-23（布尔分组 `CASE WHEN` + fail-loud）**：字段类型闭集在 `internal/bir/validate.go:226-228` 上游校验，未知 `GroupType` 到不了渲染器（`GroupType` 由 `internal/lower/reporting.go:253/262/319` 从 BIR 字段类型复制）；`CASE WHEN` 是 `spec/12:160-161` 合法化的 SQL 结构词；`'true'/'false'` 是跨 target API 的字符串键契约，不是方言词汇。外置两行片段只加面不加能力。**重开条件**：某 target 必须发非文本分组键，或第二种 SQL 方言要求不同结构。

#### 6.6.3 最终状态

| 状态 | 数量 |
|---|---:|
| `closed` | **38** |
| `partially-closed` | **0** |
| `open` | **0** |
| `by-design` | **4**（R-11、R-23、B-P-04、R-28） |
| 合计 | **42** |

#### 6.6.4 机械证据与提交状态

- `go test ./internal/render/v2 -count=1` → ok。
- `bash .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh all` → 2 个 PASS：`./internal/render` 与 `conformance (all extensions)`；0 failing。
- goldens / fixtures 无变更（该命令的 diff 为空）。
- 第二轮全部改动（代码、schema、spec、模板、两份 `target.yaml`、D-49 与本台账）已提交为 `b78a687`；提交范围见 §6.5。
