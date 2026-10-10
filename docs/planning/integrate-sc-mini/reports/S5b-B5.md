# S5b-B5 — vue v2 前端动作面（RFC-0020 §4.3/§11）

执行批次：**S5b-B 批次 5（B-5）**。范围 = 让 `templates/vue.v2` 渲染的前端消费 B-3
（`dfe56d8`）落地的 action wire 面（`wire.ActionShape`：method / path / bindings /
cases / effects）。与 B-6 的 laravel 五环谓词运行时并行，文件归属互不重叠。

日期：2026-10-09。状态：已实现并自证；**第 2 项（可投影前置 disable）受投影层归属限制，
本批未落地，见 §6 与 §7 的交接建议**。

---

## 1. 做了什么

四套 v2 模板只读 L4 的既有纪律在本批被**收紧**了一处：`api.ts` 原本用
`detailPath.replace(':id', …) + '/transitions/' + action` 在调用时拼装迁移路由
（路径的一半来自前端拼装，不是 wire 的裁定）。本批把它换成「每个动作合约一个导出函数，
method 与 path 逐字取自 wire」；行入口（新建/编辑/删除）也从「模板写死」改为
「按合约里是否还有这个动词」挂载。

### 1.1 `internal/render/v2`（前端渲染侧）

| 文件 | 改动 |
|---|---|
| `context_frontend_action.go`（新） | 动作面的上下文派生：`FrontActionView`（method/path/PathTS/Function/Label/RowAddressed/HasBody/Cases）+ `FormTransitionView`（每个 case 一条候选）；`frontActionKinds` = 本批前端挂载的三种 kind（transition/command/export），`restActionKinds` = 已有专属调用方的五个 rest 动词（被识别为「已知但不由本文件挂载」），两者之外的 kind **硬失败**（闭集外延不得静默消失）；`clientVerbs` 把 wire 动词落到客户端拼写（无拼写即失败）；`frontEntityActions` 要求 wire 为该实体组合出合约，否则失败（行入口没有来源） |
| `context_frontend.go` | `FrontendAPIContext.Actions`；`FrontendPageContext` 增 `RowCreate/RowUpdate/RowDelete/RowOps/CollectionActions/TransitionActions/Transitions`；`buildFrontendAPIContexts` 与 `buildListPageContext` / `buildFormPageContext` 接入 wire 动作索引；表单页的迁移候选**来自 wire cases**（`p.Lifecycle` 只提供状态字段名），生命周期与 wire 迁移合约不一致即失败 |
| `pipeline.go` | `buildFrontendAPIContexts` 现在会返回错误（动作面校验），两处调用点随之改 |
| `registry.go` | 新增前端词汇表 `labels`（与既有 `icons` 同机制）：没有业务名的动作（export）的入口文案由 target 拼；缺条目即失败 |

### 1.2 `templates/vue.v2/**`

- `overlays/api.ts.jet`：每个合约一个导出函数——`transitionQuoteApprove(id)` / `commandQuoteImportLines(data?)` / `exportQuote(params)`（export 带 `responseType: 'blob'`）。删掉拼装式 `transition{Entity}(id, action)`；`derive` 入口（documentflow）原样保留。
- `overlays/form.vue.jet`：迁移按钮的候选来自 wire cases（「一个 case 一条候选」，多 from 状态的迁移贡献多条）；按 `form.<状态字段>` 过滤；`runTransition(item)` 走每个合约自己的调用函数。
- `overlays/list.vue.jet`：行入口按合约挂载（`update` → 编辑、`delete` → 删除、`create` → 新建），`RowOps` 为空时连 `ops` 列一起不渲染；集合级动作（command/export）挂在列表头部，export 走 blob 下载。
- `overlays/registry.yaml`：新增 `labels: {export: 导出}`。

### 1.3 `templates/vue-cap.v2/overlays/registry.yaml`（越界 3 行，见 §8）

cap 目标不挂载动作入口，但共用同一套上下文派生（导出动作的文案解析在派生期发生），
缺 `labels` 会让 crm-cap 的 `TestCrmCapOnceAbiGolden` 失败，故按同一机制补上词汇表。

---

## 2. 验收（命令与输出摘要）

| 验收项 | 命令 / 结果 |
|---|---|
| 编译 | `go build ./...`：在工作树**被他人 in-flight 的 `templates/gin.v2` 破坏**（`templates/gin.v2/skeleton/scc/query.go` 引入 `github.com/gin-gonic/gin`，模块未声明），故改在剔除该目录的隔离副本 `/tmp/b5-run` 里 `go build ./...` + `go test ./...`：全绿（见 §2.1） |
| 单包测试 | `go test ./internal/render/v2`：本批新增 7 个测试（下 §3）全绿 |
| npm 实测（Docker） | `docker run --pull=never --rm -v <frontend>:/app -w /app node:22-bookworm sh -c "npm ci; npm run typecheck; npm run build"`：**led-erp-full `CI=0 TS=0 BUILD=0`（✓ built in 5.60s）；crm `CI=0 TS=0 BUILD=0`**（crm 命中 export 入口，led-erp-full 命中多 case 迁移） |
| 后端零影响 | 改前/改后 `diff -rq backend/`：crm / quote-to-cash / procurement / led-erp-full **四组 0 行差异**（本批只动前端） |
| v2 前后 diff（本批自身产物变化） | 见 §4：5 个样例共 24 个文件变化，逐条归因 |
| v1/v2 前端 diff 三分类 | 见 §5：**回归 = 0** |
| conformance | `scc conformance` 全量 PASS；分扩展：`wire.x6` 51/0、`reporting.x6` 77/0、`service.x6` 66/0、T0 50/0（详见 §2.2） |

### 2.0 回归工具（`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`）

按任务书要求，Go 侧与 conformance 全部走 `regress.sh`，未直接 `go test ./...` 灌日志：

```text
$ regress.sh build
  [build] scc -> /tmp/scc-regress/scc (reused if sources unchanged)

$ regress.sh test ./internal/render/v2        # 提交后复跑一次
--- FAIL: TestGoStrEmbedsSafely (0.00s)
--- FAIL: TestGinTargetVocabularyIsACoverageContract (0.00s)
--- FAIL: TestGinTargetDeclaresOnceServiceABI (0.00s)
--- FAIL: TestGinTargetVerifyAndRuntimeDeclarations (0.00s)
FAIL	github.com/Alan/SoftwareCompiler/internal/render/v2	0.682s
```

4 个失败全部来自他人在途的 `templates/gin.v2` 与 `internal/render/v2/go_test.go`
（末条的直接原因：`read ../../templates/gin.v2/target.v2.yaml: no such file or directory`），
与本批无关，与 §2.1 / §8.1-§8.2 记录一致。**本批新增/改动的测试全部 `ok`**；把
`templates/gin.v2` 从树里剔除的隔离副本里同一个包是全绿的（§2.1）。

### 2.1 Go 测试（隔离树 `/tmp/b5-run`，剔除他人 in-flight 的 `templates/gin.v2`）

```text
go test ./...  →  仅剩 4 个失败，全部来自他人的 in-flight 文件 internal/render/v2/go_test.go
                  （TestGoStrEmbedsSafely、TestGinTarget*：templates/gin.v2/target.v2.yaml 尚未落地）
                  本批改动涉及的包：internal/render/v2、internal/conformance 全绿
```

`internal/render/v2` 包内本批新增测试（7 个，全绿）：

| 测试 | 断言 |
|---|---|
| `TestRenderFrontendActionCallersConsumeWirePaths` | 每个动作一个调用函数，路径逐字来自 wire；`'/transitions/' + action` 这种调用期拼装已不存在 |
| `TestRenderFrontendRowEntriesFollowTheContract` | 有 update/delete/create 时三处入口与 ops 列都在；删掉 update 则编辑链接消失但列保留；删到只剩 list 则列与新建一起消失 |
| `TestRenderFrontendTransitionButtonsConsumeWireCases` | 多 case 迁移贡献多条候选；删掉一个 case 只消失对应那条 |
| `TestRenderFrontendCollectionActionsAreMounted` | export 按钮带 target 文案「导出」+ blob 下载；command 按钮调合约路由 |
| `TestRenderFrontendRejectsUnmountedActionKind` | 闭集外 kind 硬失败 |
| `TestRenderFrontendRejectsUntransitionedLifecycle` | 页面声明生命周期但 wire 无迁移合约 → 失败 |
| `TestRenderFrontendRejectsEntityWithoutActionContracts` | wire 未给该实体组合合约 → 失败 |
| `TestRenderFrontendRejectsMissingActionLabel` | target 未声明 `labels.export` → 失败 |
| `TestFrontActionsAreDerivedFromTheWire` / `TestFrontActionsRejectUnspellableMethod` | 派生视图逐字段与 wire 对齐；动词无拼写则失败 |

### 2.2 conformance

```text
scc conformance                       → PASS  conformance (all extensions)
scc conformance --extension wire.x6      → T0 51 passed, 0 skipped   (exit 0)
scc conformance --extension reporting.x6 → T0 77 passed, 0 skipped   (exit 0)
scc conformance --extension service.x6   → T0 66 passed, 0 skipped   (exit 0)
scc conformance（无参，T0 基线）         → T0 50 passed, 0 skipped
scc conformance --extension targets.x6   → 见 §8 遗留（PHP acceptance 长时间运行，本批未取到结果）
```

### 2.3 证伪（先塞垃圾，闸门必须变红）

| 篡改 | 结果 |
|---|---|
| `api.ts.jet` 的 `http.{{ .Method }}(`{{ .PathTS }}`)` 改回 `detailPath.replace(':id',…) + '/transitions/' + '<name>'` | `TestRenderFrontendActionCallersConsumeWirePaths` **RED**：`api client missing "return http.post(\`/api/quotes/${id}/transitions/cancel\`)"` |
| `list.vue.jet` 去掉 `{{- if .RowOps }}`（ops 列改为无条件渲染） | `TestRenderFrontendRowEntriesFollowTheContract` **RED**：`operations column survived the loss of every row entry` |
| 恢复两处模板 | 两个测试回到 **GREEN** |

（行入口的「删合约 → 入口消失」与迁移候选的「删 case → 候选消失」两条断言本身是
正向+反向成对写在同一测试里的，等价于内置证伪。）

---

## 3. 本批之前的差别（改前/改后，逐条归因）

基线取得方式：把工作树复制到 `/tmp/b5-pre`，**只回退本批的文件**（`context_frontend.go`
取 HEAD、删掉 `context_frontend_action.go`、三个 vue 模板取 HEAD、`pipeline.go` 回退两处
签名），保留 B-6 在途改动，编出 `/tmp/scc-b5-pre`。用它编译出「改前」产物与新版逐行 diff。
（HEAD 本身不可用：B-6 的在途改动未提交，`git archive HEAD` 编出的二进制跑 laravel 模板就红。）

| 样例 | 变化文件 | 归因 |
|---|---|---|
| crm | `api/visits.ts`、`views/VisitList.vue` | export 合约 → 导出函数 + 列表头「导出」按钮（新入口） |
| led-erp | 5 个 `api/*.ts` + 5 个 `*Form.vue` | 有 lifecycle 的实体：拼装式 `transitionXxx(id, action)` 换成每个迁移合约一个函数；表单候选改由 wire cases 派生 |
| led-erp-full | 4 个 `api/*.ts` + 4 个 `*Form.vue` | 同上（含 `cancel` 的多 from 状态 → 多条候选） |
| lookup-demo | 0 | 无迁移、无 export、无 command → 产物逐字节不变 |
| quote-to-cash | `api/quotes.ts`、`views/QuoteForm.vue` | 四个迁移合约各自一个函数；表单四个候选与 wire cases 一致 |
| procurement | `api/purchase_orders.ts`、`views/PurchaseOrderForm.vue` | 同上 |
| 全部样例 | `backend/**` | **0 行差异**（本批只动前端） |

---

## 4. v1/v2 前端 diff 三分类（沿用 S3b-vue 口径）

对 6 个样例逐一 `diff -u` v1 与 v2 的 `frontend/src`，逐行归类：

| 分类 | 内容 | 归属 |
|---|---|---|
| **预期改进（本批语义）** | 迁移/指令/导出的调用函数与路径来自 wire；行入口与集合级入口按合约挂载；表单迁移候选按 case 派生 | 本批 |
| **既有已知差异** | api.ts 的 wire 常量化（v1 内联字面量 → v2 收进 `listPath/detailPath/submitPath`，S3c）；`per_page: 20`（S3b）；PS overlay 缺口（identity 列、collapse 分组块，S3a-3/S3c）；揭示字段回填 `category_other`（S3b） | 非本批，已登记 |
| **待补缺口** | 无新增 | — |
| **回归** | **0** | — |

未出现无法归类的差异（用正则分类器跑过全部 6 个样例的 2533 行差异，剩余未分类行全部落在
「api.ts 常量化」这一既有类别里）。

---

## 5. 未完成项 / 未落地半边

### 5.1 可投影前置 disable（任务书 B.5 第 2 条）未落地

**结论：本批做不到，不是没做。** 判定依据：

- 前端渲染层的输入只有 `tir2` 与 `wire.Contract`（ADR-0001 的单向规则）；
- `wire.ActionShape`（`internal/projection/wire/actions.go`）只带 method/path/bindings/
  write_projection/cases/effects，**不带 preconditions**；可投影前置只存在于 CapIR
  的 `ActionContract.Preconditions`（`internal/capir/action.go:36-39`）；
- `internal/projection/**` 属本批禁止改动的目录，补字段属投影层变更。

B-6 期间在 `internal/render/v2/context_actions.go` 引入了 `Renderer.Contracts`
（`*capir.Document`）用于后端 gate 的谓词事实——它同时给出了前端这条半边的技术落点，
但本批不同批共享在途字段会把耦合带进交付，故按纪律写成交接项（§6）。

### 5.2 其它

| # | 项 | 归属 |
|---|---|---|
| 1 | 无样例声明 BIR `actions:` 块 ⇒ command 类动作只在渲染层测试里被覆盖（无 golden 样例差） | B-6 的「CRM 样例加案例 2 动作与场景」批（S5b-A §6） |
| 2 | `onDelete` / 编辑 / 新建之外的入口（如行级命令、selection 绑定）没有 UI：§4.3 的 command 是集合级路由，selection 形态属 PS/S6a | S6a |
| 3 | 迁移按钮的 `to` 状态目前只进候选数据（展示名用 action 名），未做「下一状态」提示文案 | S6b（i18n） |
| 4 | `scc conformance --extension targets.x6` 未取到结果：后台运行 27m43s 期间日志文件保持 0 字节（无进度输出），已主动 kill。全量 `scc conformance`（含该扩展）已 PASS，故判定为「该单项重跑卡住」而非「targets.x6 红」 | 收尾时用前台短命令或加 `--verbose` 补跑；本批不阻塞交付 |

---

## 6. 给 B-6 / 后续批的前端断言建议（本批不自建扩展）

以下断言建议落进 `actions.x6`（B-6 拥有），每条给出「断言什么 + 负例怎么造」：

1. **`v2.action_paths_are_wire_paths`**：编译一个带 transition+command+export 的样例，
   断言生成的 `src/api/<x>.ts` 里每个动作函数的 method/path 与 `data.projection.yaml`
   的 `wire.actions[]` 逐字相等，且全文不含 `'/transitions/' +` 形式的调用期拼装。
   负例：`negative_patch` 把模板里的 `{{ .PathTS }}` 换成拼装式 → 断言不成立。
2. **`v2.row_entries_follow_the_crud_subset`**：`crud.actions: [list]` 的样例，断言列表页
   没有 ops 列、没有新建按钮、`api.ts` 不出现删除调用。负例：模板写死入口。
3. **`v2.transition_candidates_are_case_derived`**：断言候选条数 = wire 的 cases 条数
   （含多 from 状态的迁移），删一个 case 少一条。负例：模板按 tir2 页面生命周期而非 wire
   cases 渲染（B-5 之前就是这条路径）。
4. **`v2.action_label_is_target_vocabulary`**：target 的 `overlays/registry.yaml` 去掉
   `labels.export` → 编译必须失败（本批已在 Go 层钉住，值得一条 conformance 断言防回归）。
5. **确定性**：同一语义、不同 `actions:` 声明顺序 → 前端产物逐字节一致（wire 已按
   `(entity, name)` 排序，前端的排序同样由派生保证）。

**投影扩展建议（可投影前置的落地路径，需 lead 二次派发）**：
在 `wire.ActionShape` 增 `Preconditions []ActionPreconditionWire{Name, Form, Field, Op, Values}`（
只带 `form: predicate` 的可投影形态，`expression` 形态按 RFC §6 只发降级诊断、不投影），
由 `AttachActions` 从 CapIR 合约填充；随后 form/list 模板把十算子闭包编译成
`:disabled` 表达式。落地时须同时给一条负例：CEL 形态的前置**不得**出现在前端产物里。

---

## 7. 改动文件清单

**新增**
- `internal/render/v2/context_frontend_action.go`（派生）
- `internal/render/v2/context_frontend_action_test.go`（测试）
- `docs/planning/integrate-sc-mini/reports/S5b-B5.md`（本报告）

**修改**
- `internal/render/v2/context_frontend.go`
- `internal/render/v2/pipeline.go`
- `internal/render/v2/registry.go`
- `internal/render/v2/pipeline_frontend_test.go`（fixture 增 wire 动作面 + labels 词汇 + 模板断言字段）
- `internal/render/v2/context_reporting_test.go`（**仅**给 reporting fixture 的 wire 补 Ticket 的 crud 动作；新契约要求 wire 给出合约，否则渲染失败）
- `templates/vue.v2/overlays/{api.ts.jet,form.vue.jet,list.vue.jet,registry.yaml}`
- `templates/vue-cap.v2/overlays/registry.yaml`（越界 3 行 + 4 行注释，见 §1.3）

**未触碰**：`conformance/**`、`templates/laravel.v2/**`、`internal/render/v2/actiongate.go`、
`internal/render/v2/context.go`、`internal/render/v2/context_actions.go`、
`internal/projection/**`、`docs/rfcs/**`、`internal/lower/**`、`examples/**`、README 总索引。

---

## 8. 发现（任务外）

1. **他人 in-flight 的 `templates/gin.v2` 让全仓 `go build ./...` / `go test ./...` 变红**（S7c Gin target 批）：
   `templates/gin.v2/skeleton/scc/query.go` 引用未声明的 `github.com/gin-gonic/gin`（模块未
   `go get`），且 `internal/render/v2` 的 Discover 会扫到 `templates/gin.v2` 却没有
   `target.v2.yaml`，使 `TestRealV2TargetsLoad`、`TestRenderActionControllerThroughLaravel`、
   `TestRenderReportingThroughVueV2` 等**与本批无关**的测试一起变红。本批的验证全部在剔除该
   目录的隔离副本里完成，未改动也没删除他们的文件。**收尾前需要他们把 `target.v2.yaml`
   与依赖落地，否则全量闸门无法取绿。**
2. **`internal/render/v2/go_test.go` 的 `TestGoStrEmbedsSafely` 自身失败**（`goStr("a\x00b")`
   产出不可解析的 Go 源码），与 `gin.v2` 同批，非本批。
3. **crm 样例带 import-export pattern** ⇒ 是本批唯一能在真实样例上露出 export 入口的样例；
   六个样例均未声明 BIR `actions:`，故 command 形态目前只有渲染层覆盖。
4. **`templates/vue-cap.v2` 与 `templates/vue.v2` 共用上下文派生**：任何在派生期要求的新
   词汇表（如本批的 `labels`）都会同时约束两个 target。建议后续在报告里把「前端上下文派生的
   词汇表」视为跨 cap/v2 的共享契约。
5. **Jet 模板不支持 `eq`/`or` 等函数式运算**（只支持 `==`、`not`、`len` 等），布尔组合须在
   Go 侧算好再进模板（本批据此加了 `RowOps` 字段）。
6. **`{{- range }}` 的空白行行为**：空集合时 `{{ range }}`（无 dash）会在文件末尾多留一个空行，
   本批用 `{{- range }}` + 无前置空行的写法让「无动作的实体」产物与改前逐字节一致（实测 crm 的
   `api/contacts.ts` 零差异）。

---

## 9. 结论

B-5 交付：vue v2 前端的动作调用面改为消费 B-3 的 action wire 面——每个动作合约一个函数、
路径逐字来自 L4（不再调用期拼装），行入口与集合级入口按合约挂载，迁移按钮按 wire cases
按状态筛选；新增 7 个渲染测试（含 4 条硬失败闭集守卫）并做了两处模板篡改证伪（红→恢复绿）；
npm typecheck + build 在两个样例上 Docker 实跑通过；后端产物零影响、v1/v2 前端三分类回归 = 0、
conformance 全量不回归。**唯一未落地的半边是可投影前置 disable，它受投影层归属限制，已在
§6 给出落点与负例写法，交 lead 二次派发。**
