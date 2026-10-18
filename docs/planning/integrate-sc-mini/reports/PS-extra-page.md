# PS-extra-page 执行报告（PS 额外页面的生产端）

- **日期**：2026-10-18
- **范围**：`presentation.yaml` 里带 `path` + `api` 的视图 → 产出为「该实体的一条额外页面」：自己的路由、自己的 `.vue`、自己的字段集。
- **状态**：未 commit（工作区仍有 P1/P2 未提交改动，本批未触碰它们的语义）。
- **行号口径**：本文行号来自**当前工作区（未提交）**，复核请按**符号名**。改前/已提交的文件行号不作引用。

> **后续（同日，第二批）**：本文 §5.1 / §6 表格第 4 行 / §7 第 1 条的「额外页只能 `mode: create`」**已失效**——那条「一实体一 edit 页」闸门是 P2-edit-path 自定规则，不是 owner 裁决，已在 `reports/PS-extra-edit-page.md` 里改为「列表入口取第一张 edit 页、后续 edit 页照常进路由并各有自己的文件」。本文其余结论（文件命名靠 `{{ .Stem }}`、成对必填、WIRE-001、无菜单项、`path` 仅 form 视图）仍然有效。

## 0. 结论摘要

1. **目标达成**：夹具 `internal/compile/testdata/pspage/extra-form-page` 的第三个 form 页编译后得到 `{ path: '/customers/import', component: CustomerImportForm }`，并写出 `src/views/CustomerImportForm.vue`；`CustomerForm.vue` 仍承载 create/edit 的字段集，未被覆盖。`pages: 4`。
2. **默认产物零变化**：crm 两轨（`laravel+vue-tdesign`、`laravel-cap+vue-cap`）的 `frontend/` 与 `ir/` 与改前**逐字节相同**（`diff -r` 无输出）。
3. **Stage 0 的答案**：卡点不在 Go 的组件计算，而在**目标声明**——`templates/vue/target.yaml:83` 与 `templates/vue-cap/target.yaml:94` 的 `paths.form: "src/views/{{ .Entity }}Form.vue"` 只读实体名，一个实体的所有 form 页必然落到同一个文件。解法是把「页面自己的那一份名字」（`Stem`）引入模板：默认页 `Stem=""`，文件名不变；形状不同的页 `Stem` 非空，拿到自己的工作文件。**没有改默认文件名，也没有改 crm 产物来迁就。**
4. **硬约束逐条落实**（详见 §2/§3）：route 与 api 成对必填、不实现「省略 api 后按实体推导」、端点存在性**只**由 WIRE-001 判、同一 path 二次出现**构建失败**、不拼 `{list}/create` 或 `{list}/:id/edit`、`CreatePath`/`EditPath`/逐页路由/`samePageRendering` 的语义未改。
5. **一条必须记录的边界**：第三个 form 页**只能声明 `mode: create`**。`mode: edit` 会撞上 P2 的「一个实体只能有一个 mode=edit 页」闸门（list 页只有一个编辑入口），该闸门按本批要求**未改语义**，因此拒绝保留（见 §5.1）。

## 1. 探针（改代码之前）

基线 = 本 session 开始时的工作区（含 P1/P2 未提交改动），二进制 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build` 产出：

```
scc compile examples/crm -o /tmp/psx-before-vue --backend laravel     --frontend vue-tdesign
scc compile examples/crm -o /tmp/psx-before-cap --backend laravel-cap --frontend vue-cap
```

改后同一命令输出到 `/tmp/psx-final-{vue,cap}`：

```
diff -r /tmp/psx-before-vue/frontend /tmp/psx-final-vue/frontend   → 无差异
diff -r /tmp/psx-before-vue/ir       /tmp/psx-final-vue/ir         → 无差异
diff -r /tmp/psx-before-cap/frontend /tmp/psx-final-cap/frontend   → 无差异
diff -r /tmp/psx-before-cap/ir       /tmp/psx-final-cap/ir         → 无差异
```

## 2. 改动

| 文件 | 符号 | 改动 |
|---|---|---|
| `internal/prespec/types.go` | `View.Path`(:49) / `View.API`(:52) | 两个新字段。带 `path` 的视图是**页面**而非叠加；`path`/`api` 成对；`api` 是 `APICap.Name`（客户端条目名，不是 URL）。类型注释同步改写（原文写「页面从不来自本 spec」，现在多了一个例外）。 |
| `internal/presentation/spec.go` | `validateStructure`（`pathOwner` :123） | 4 条结构规则：①`path`/`api` 必须成对（缺哪一半报哪一半，各自有独立文案）；②只允许 form 视图；③`path` 必须以 `/` 开头；④**同一 path 声明两次**→ 报 PRES-001 并点名两个 view id。 |
| 同上 | `viewForPage`(:388) 取代 `findView` | 按页解析声明：先精确匹配 `path`，再退到该 `(entity, kind)` 下**无 path** 的第一个视图。`spec` 里没有任何 `path` 时，第二段循环就是整个函数 ⇒ 与旧 `findView` **逐行为等价**。 |
| `internal/presentation/spec_v2.go` | `projectPagesV2`(:161)、`formPageFor`(:215) | 生产端。为每个带 `path` 的视图追加一个 `tir.Page`：从该实体**模式生成的** form 页克隆（label/lifecycle/derives 是实体的事实，不二次声明），只覆盖 4 项——`Path`、`API`、`Mode`、字段集与 blocks（走**同一个** `projectFormV2`）。若 path 已被模式页占用 → PRES-001 并点名占用者。 |
| 同上 | `ProjectV2` | PRES-002 的「未知 entity/kind 页面」检查跳过 path 视图（它们是页面，前置条件由 `projectPagesV2` 判）；叠加循环改用 `viewForPage`；追加页放在叠加之后（叠加只改写它落到的页）。 |
| `internal/presentation/interact_v2.go` / `layout_v2.go` | `ProjectRelations` / `ProjectLayouts` | `findView` → `viewForPage`，使额外页读**自己**视图的 relations，而不是被兄弟页的叠加视图再叠加一次。 |
| `internal/render/v2/context_frontend.go` | `pageSlotContext`(:88) / `frontendPageComponent`(:109) / `pageStems`(:151) / `pagePathStem`(:192) / `identifierToken`(:214) / `FrontendPageContext.Stem`(:367) | 组件文件名改为「从页面算」：`pageStems` 给每页一份 stem，`frontendPageComponent` 用与**写盘路径同名的四个字段**求槽位（`Kind/Entity/Path/Stem`），因此 import 与文件是同一个事实。 |
| `templates/vue/target.yaml` / `templates/vue-cap/target.yaml` | `paths.form` | `"src/views/{{ .Entity }}Form.vue"` → `"src/views/{{ .Entity }}{{ .Stem }}Form.vue"`（含注释说明）。默认页 `Stem=""` ⇒ 解析出的文件名不变。 |
| `schemas/presentation.spec.schema.yaml` | `path` / `api` 属性 + 一条 `allOf` 子句 | 与 Go 校验同义：成对、form-only、`^/`。另修正该文件里一处已过期的断言（「findView 取首个匹配，所以第二个 form 视图静默不可达」→ 现在带 `path` 的可达）。 |

生产端/消费端的分工没有混：路由与组件的**逐页枚举**是 P2 已落地的消费端（`buildFrontendAppContext`/`buildFrontendPageContexts`），本批**没有**改它们的遍历、去重、`CreatePath`/`EditPath` 计算，只换了「组件名怎么从页面算出」这一段的入参。

## 3. 语义保持的三条证明

1. **`findView → viewForPage` 是超集而非改写**：无 `path` 的 spec 下，精确匹配段不进入，第二段（`v.Path == ""`）在无 path 时等价于旧条件 ⇒ 三个调用点（`ProjectV2`、`ProjectRelations`、`ProjectLayouts`）对既有语料逐行为不变。
2. **`CreatePath`/`EditPath`/`samePageRendering` 源码未改**：额外页 `mode: create` 时，`createPath` 仍取 IR 顺序中的**第一个** create 页（模式页），所以 list 的「新建」按钮仍指向 `/customers/create`——见 `TestFrontendAdditionalPageGetsItsOwnFileAndRoute` 的断言。
3. **crm 两轨逐字节**（§1）。另加：7 个 vue 样例的路由数 = P2 报告记录的数字（21/33/39/12/27/12/6），`.vue` 文件数 = 2×实体数 ⇒ 没有任何默认页被拆出自己的文件。

## 4. 验证

### 4.1 夹具（目标形态）

新增 `internal/compile/testdata/pspage/extra-form-page/`：1 个 crud 实体（name/phone/level），`presentation.yaml` 三条视图——list 叠加、form 叠加（mode: edit，三字段）、form 额外页（`path: /customers/import`、`api: customers`、mode: create、两字段）。

```
$ scc compile internal/compile/testdata/pspage/extra-form-page -o /tmp/psx-report \
    --backend laravel --frontend vue-tdesign
  pages:     4 (v2)
  pending:   2 (v2)        ← 仍是 ps:overlay / ps:interaction，未新增 pending

frontend/src/views/: CustomerForm.vue  CustomerImportForm.vue  CustomerList.vue
frontend/src/router/scc_routes.ts:
  { path: '/', redirect: '/customers' },
  { path: '/customers', component: CustomerList },
  { path: '/customers/create', component: CustomerForm },
  { path: '/customers/:id/edit', component: CustomerForm },
  { path: '/customers/import', component: CustomerImportForm },
```

IR（`ir/frontend.ir.yaml`）第四个页面：`kind: form / mode: create / path: /customers/import / api: customers`，字段 `name, phone`。`CustomerImportForm.vue` 只含两字段，`CustomerForm.vue` 仍含 `level`。`vue-cap` 变体同样 `pages: 4`、路由相同。

### 4.2 拒绝面（4 条硬约束的实测输出）

| 注入 | 失败点 | 消息要点 |
|---|---|---|
| 同一 path 声明两次 | `PRES-001 at …views[3].path` | `duplicate page path "/customers/import": views "customer.form.import" and "customer.form.import2" both declare it` |
| 有 `path` 无 `api` | `PRES-001 at …views[2].api` | `a view that declares path must also declare api (…; it is not inferred from the entity)` |
| 额外页占用模式页的 path | `PRES-001 at customer.form.import` | `… /customers/create, which the form page the pattern emits for Customer already occupies` |
| `api` 指向不存在的条目 | `WIRE-001 at /customers/import` | `page /customers/import names API "vendors" which no frontend API entry declares`（**复用**既有 WIRE-001，无第二套检查） |
| 额外页声明 `mode: edit` | render 期拒绝 | `entity Customer has 2 mode=edit pages (…); keep exactly one mode=edit page per entity`（P2 语义原样保留） |

### 4.3 定向测试

```
regress.sh test ./internal/presentation ./internal/render/v2 ./internal/compile \
                ./internal/lower ./internal/pattern ./internal/projection/...
  PASS ×6
regress.sh test ./internal/conformance   PASS（含 v2 golden 与 value gate）
regress.sh build                         OK
```

新增测试 3 个文件（590 行）：`internal/presentation/spec_v2_extra_page_test.go`（结构规则 ×6 表、重复 path、按页解析 ×2 顺序、生产端、占用 path、无 form 面）、`internal/render/v2/context_frontend_extra_page_test.go`（stem 规则、端到端路由+文件+import==文件名、stem 碰撞）、`internal/compile/ps_extra_page_test.go`（夹具端到端、重复 path 编译失败）。

### 4.4 突变注入（均已还原，验证「闸门绿」不是因为没在管）

| 注入 | 变红的测试 |
|---|---|
| `pageStems` 直接返回全 `""`（关掉 stem） | `TestPageStems…`、`TestFrontendAdditionalPageGetsItsOwnFileAndRoute`、`TestFrontendStemCollisionFailsBuild` |
| 每页都取自身 stem（默认页也改名） | `TestPageStems…`、`TestFrontendAdditionalPageGetsItsOwnFileAndRoute`、`TestFrontendRoutesEnumerateEveryPage`、`TestRenderFrontendRowCommand…`（既有 `QuoteForm.vue` 断言） |
| 删 `validateStructure` 的重复 path 检查 | `TestValidateStructureRejectsDuplicatePagePath` |
| 删 `projectPagesV2` 的占用 path 检查 | `TestProjectV2RefusesOccupiedPath` |
| 删 `viewForPage` 的精确 path 匹配 | `TestViewForPageResolvesPerPage`（两种声明顺序都红） |
| `projectPagesV2` 不投影字段集 | `TestProjectV2MaterializesAdditionalPage`、`TestPSAdditionalPageReachesRouteAndOwnComponent` |
| 删 `samePageRendering` 内容相等校验 | `TestFrontendStemCollisionFailsBuild`、`TestFrontendSharedComponentRejectsDivergentPages` |

第 2 条同时是「默认文件名受保护」的**受控对照**：把规则改坏，既有断言（`QuoteForm.vue`/`CustomerForm.vue`）立刻红，说明 crm 的逐字节相同不是因为没人检查。

## 5. 边界（明确登记，不是漏做）

1. **额外页只能是 create 形态**。`mode: edit` 被 P2 的 edit 入口唯一性闸门拒绝。要放开需要先决定「list 的编辑入口指向哪一个 edit 页」（或让多 edit 页共用一个入口的选页规则），那是 `EditPath` 的语义变更——本批明令不改。
2. **额外页没有菜单项**。菜单来自 CapIR（`pattern` 侧），PS 不产菜单；该页只能按 URL 到达。若将来要导航，需要另一条「菜单来自哪里」的决定。
3. **`path` 只允许 form 视图**。`list` 需要「一个实体两条 list 页」的文件命名规则，而本批只给 form 槽位加了 stem 读取；schema 与 Go 校验都显式拒绝，不是静默忽略。
4. **额外页与 layout/relations**：`ProjectLayouts` 只写 list 页（既有范围）；`ProjectRelations` 经 `viewForPage` 落到额外页**自己的**视图。
5. **声明 locales 的应用**：额外页的字段会进入 `i18n.Derive` 的键集（它读 frontend 页），因此需要相应文案；夹具与 crm 都不声明 locales，未受影响。

## 6. 残留风险

1. `pagePathStem` 是**机械**规则：取路由最后一个字面段（`/customers/import` → `Import`）。两个额外页末段同名（`/customers/import` 与 `/customers/:id/import`）会解析到同一个组件文件，此时 `samePageRendering` 让构建**失败并点名两条 route**（`TestFrontendStemCollisionFailsBuild`）。这是有意的：碰撞要吵，不要静默覆盖。代价是作者必须给其中一条改路由名。
2. 该机械规则**不含**「默认页路径词汇」：它不认识 `create`/`edit`，也不从 list 路径拼接。默认页之所以保留原名，是因为它们是「与实体第一个 form 页渲染相同」的那一组（stem `""`），不是因为它们的路径长得像默认页。
3. 一个**不读** `Stem` 的 target（仓库内的测试夹具 `frontendFixtureManifest` 即如此）仍然只能一实体一个 form 文件：形状不同的第二页会在 `samePageRendering` 处失败。这是**向后兼容**而非漏检——`TestFrontendSharedComponentRejectsDivergentPages` 仍在守它。
4. 额外页克隆自模式页，因此它继承 `lifecycle`/`derives`。若将来出现「一个额外页不该带实体状态机」的需求，克隆面要再收。

## 7. 对 `P2-pages.md` §5 的更正（不改原文，按约定另记）

`P2-pages.md` §5 断言「PS 声明额外页面仍缺生产端」，并列出两个「允许路径之外」的阻塞点。本批的结论：

- 阻塞点一（`internal/presentation/spec_v2.go` + `prespec.View.Path/API`）：**已在允许路径内解决**，且「只许引用既有端点」确实复用了 `wire.Wire` 的 WIRE-001 —— 原文判断正确。
- 阻塞点二（`paths.form` 是一个实体一个文件）：**也已在允许路径内解决**，但方式不是「路径模板改读页面全貌」，而是给模板喂一份**页面级 stem**：默认页 `""`，非同形的页非空。原文说「路径模板必须能读页面」，方向正确；本批选择的最小手段是把「读页面」收敛到一个字段，而不是把整个 `tir.Page` 暴露给目标声明。
- 「把共用一个文件从假设改成受检的声明」（§5 末段）**保留并加强**：现在受检的是「解析到同一组件的页必须渲染相同内容」，且同形页自动共用、异形页自动分文件。
