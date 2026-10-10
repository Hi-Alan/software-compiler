# S5b-B-5b — 可投影前置 disable + 前端面接入 actions.x6（RFC-0020 §6/§11）

执行批次：**S5b-B 批次 5 收尾（B-5b）**。范围 = B-5 报告 §6 留的两条交接项：

1. 任务书 B.5 第 2 条——**可投影前置 disable**（B-5 因 `internal/projection/**` 归属限制未落地）；
2. B-6 报告 §7 指明的**前端扩展点**——`actions.x6` 只编译后端目标，vue.v2 自己声明的 `verify:` 从未跑过。

日期：2026-10-10。状态：**已实现并自证**；两条均落地，既有扩展零漂移。

---

## 1. 做了什么

### 1.1 投影层：只投影 `predicate` 形态（`internal/projection/wire/actions.go`）

| 改动 | 内容 |
|---|---|
| `ActionPreconditionWire`（新） | `{Name, Form, Field, Op, Values}`。**刻意不带 expression 槽位**：一个能装不可投影内容的字段就是边界上的洞 |
| `ActionShape.Preconditions` | `yaml:"preconditions,omitempty"` —— 无前置的动作序列化与加字段前逐字节一致 |
| `AttachActions` | 遍历 `ActionContract.Preconditions`：`form == predicate` 逐字投影；**其余一律不投影并发 `EXPR-PROJ-002`（info）**。判定写成 `p.Form != "predicate"` 而非 `== "expression"`，因为投影层不猜：任何不是可投影形态的东西都走降级分支 |
| `exprProj002` / `preconditionName`（新） | 诊断构造与命名（无名前置退回 `field op`，让诊断说得出降级了什么） |

### 1.2 渲染层：谓词闭包 → `:disabled`（`internal/render/v2/context_frontend{,_action}.go`）

| 改动 | 内容 |
|---|---|
| `FrontPrecondition{Field, Op, Values}` + `FrontActionView.Preconditions` | wire 的可投影前置在渲染侧的形态 |
| `frontPredicateOps` | 十算子闭集（RFC-0020 §6 / F18）。**闭集外算子硬失败**，不编译成"恒放行"的守卫 |
| `frontDisabledExpr` / `frontDisabledAtom` | 谓词 → JS「禁用时为真」的表达式。多前置取 `\|\|`（任一不满足即禁用）；空前置返回空串，页面按原样渲染 |
| `FormTransitionView.Disabled` | 每个迁移候选自带禁用事实，默认 `"false"`，候选形状不因有无前置而变 |
| `FrontendPageContext.RowUpdateDisabled` / `RowDeleteDisabled` | 行入口的禁用表达式（读 `row.<field>`），空串表示不门控 |
| `frontKindDisabled` / `rejectGatedKind` | 列表页按 kind 取禁用式；**`create` 与集合级动作（command/export）带可投影前置 → 渲染失败**（页面上没有可读记录的对象，编译出一个对不存在标识符求值的守卫比拒绝更糟） |

算子拼写（十算子各自产出不同表达式，闭集覆盖见 §4）：

| 算子 | 禁用表达式（读 `row.x` / `form.x`） |
|---|---|
| `is_empty` / `is_not_empty` | `String(x ?? '') !== ''` / `=== ''` |
| `equals` / `not_equals` | `String(x ?? '') !== 'v'` / `=== 'v'` |
| `is_true` / `is_false` | `!x` / `!!x`（后端 boolean 存 tinyint，JSON 是 0/1，故用真假值而非 `=== true`） |
| `one_of` | `!['a','b'].includes(String(x ?? ''))` |
| `ref_is_sentinel` | `Number(x ?? 0) !== 0` |
| `greater_than` / `less_than` | `!(Number(x) > 100)` / `< 100` |

### 1.3 模板（`templates/vue.v2/overlays/`）

- `form.vue.jet`：候选对象增 `disabled: <expr>`，`TransitionCandidate` 类型增 `disabled: boolean`，按钮增 `:disabled="item.disabled"`。
- `list.vue.jet`：删除链接增 `:disabled="…"`（仅门控时输出），`onDelete` 内增 `if (<expr>) return`；编辑链接门控时改走 `onEdit(row)`（同样带守卫）。**没有前置时两处标记与改前逐字节一致**——禁用控件是提示，不是栅栏，处理器自己也要拒。

### 1.4 一致性：前端面接入 actions.x6（`internal/conformance/actions.go`）

- `runActionsTargetLayers` 的 `compile.Options` 补 `FrontendTarget: "vue-tdesign"`；后端/前端 `verify:` 各自跑成 `t1.action_verify.actions.{laravel|vue-tdesign}.*`。
- 新增 `runActionFrontendChecks`：B-5 §6 的 5 条断言，ID 沿用 B-5 报告原名：

| 检查 ID | 断言 | 负例形态 |
|---|---|---|
| `v2.action_paths_are_wire_paths` | 每个挂载动作的 method/path 与 wire 逐字相等；产物全文不含 `'/transitions/' +` | 篡改 `api.ts.jet` 把 `{{ .PathTS }}` 换回拼装式 → 断言不成立 |
| `v2.row_entries_follow_the_crud_subset` | 全量 crud 有 ops 列/新建/编辑/删除；`actions: [list]`（连带 ownership、rbac 一起收窄）四者全消失 | 篡改 `list.vue.jet` 让 ops 列无条件渲染 |
| `v2.transition_candidates_are_case_derived` | 候选条数 == wire cases 条数，逐条 from/to/name 命中；删一条 transition 恰好少一条 | 篡改 `form.vue.jet` 硬编码一条幽灵候选 |
| `v2.action_label_is_target_vocabulary` | 变体加 `import-export[export]` → 列表头出现 `exportOrder` 与「导出」；**去掉 `labels.export` → 编译必须失败** | 篡改 `registry.yaml` 删 `labels:` 块（要求错误信息含 `labels.export`） |
| `v2.frontend_action_artifact_is_declaration_order_independent` | 同一拓扑换声明顺序 → 前端产物**逐字节一致** | 语义真变了（transition 改名 `send`）必须**不一致**，否则上面的比较是空比较 |

两条辅助机制：`compileSampleVariant`（复用既有 `materializePatchedSample` 做声明变体）与 `tamperTemplates` + `expectFrontendCheckRed`（复制 templates 树改一个文件，要求该检查在篡改下**必须变红**——篡改未命中原文直接报错，防止负例悄悄退化成第二个正例）。

---

## 2. 验收（命令与输出摘要）

| 验收项 | 结果 |
|---|---|
| `regress.sh conformance actions.x6` | **PASS（exit 0）**：T0 73/0、T1 3/0、T2 9/0，0 skipped（T0 = 基线 68 + 新增 5 条前端断言；T1 = laravel 2 + **vue-tdesign 1**） |
| `scc conformance --extension wire.x6` | T0 **51/0** |
| `scc conformance --extension reporting.x6` | T0 **77/0** |
| `scc conformance --extension service.x6` | T0 **66/0** |
| `scc conformance`（无参，基线） | T0 **50/0** |
| `go test ./internal/projection/...` | ok（含 3 个新增 wire 测试） |
| `go test ./internal/render/v2` | 本批新增/改动测试全 ok |
| `go test ./internal/conformance ./internal/compile` | ok |
| npm 实测（Docker `node:22-bookworm --pull=never`） | **crm `TS=0 BUILD=0`；led-erp-full `TS=0 BUILD=0`** |
| npm 实测（T1 vue-tdesign verify，actions.x6 产物） | `npm ci` / `npm run typecheck` / `npm run build` 三次全 0，`✓ built` |
| 后端零影响 | 六个样例 `diff -rq backend/`：**0 个文件差异** |

actions.x6 关键输出：

```text
  ✓ t1.action_verify.actions.vue-tdesign.typecheck_and_build
  ✓ v2.action_paths_are_wire_paths
  ✓ v2.row_entries_follow_the_crud_subset
  ✓ v2.transition_candidates_are_case_derived
  ✓ v2.action_label_is_target_vocabulary
  ✓ v2.frontend_action_artifact_is_declaration_order_independent
  T0 compiler: 73 passed, 0 skipped
  T1 target static: 3 passed, 0 skipped
  T2 behavior: 9 passed, 0 skipped
```

---

## 3. 本批之前的差别（逐条归因）

基线取法：`git archive HEAD | tar -x -C /tmp/b5b-pre`，在**该树里**编出 `/tmp/scc-b5b-pre`，用它编译六个样例的「改前」产物（HEAD 树已含 gin 等他人提交，故前后对比只剩本批模板/Go 的差异）。

| 样例 | 变化文件 | 变化行数 | 归因 |
|---|---|---|---|
| crm | — | **0** | 无 lifecycle 迁移 → 无候选，产物逐字节不变 |
| lookup-demo | — | **0** | 同上 |
| quote-to-cash | `views/QuoteForm.vue` | 14 | 4 条候选增 `disabled: false` + 类型与按钮 `:disabled` + 3 行注释 |
| procurement | `views/PurchaseOrderForm.vue` | 10 | 同上（候选数更少） |
| led-erp | 5 个 `*Form.vue` | 56 | 同上（5 个有 lifecycle 的实体） |
| led-erp-full | 4 个 `*Form.vue` | 46 | 同上 |
| 全部样例 | `backend/**` | **0** | 本批只动前端面 |
| 全部样例 | `*List.vue`、`api/*.ts` | **0** | 六个样例均未声明可投影前置 → 行入口与调用点不落任何门控 |

**没有任何样例声明 crud 动词上的 precondition**，所以 `:disabled` 的行入口形态目前只有渲染层测试覆盖，没有 golden 差——与 B-5 报告 §5.1 登记的「command 只有渲染层覆盖」同源。

---

## 4. 证伪记录（先塞垃圾，闸门必须变红）

| 篡改 | 结果 |
|---|---|
| wire 投影：`if p.Form != "predicate"` 改成 `if false && …`（即把 CEL 也投影出去） | `TestAttachActionsProjectsOnlyPredicatePreconditions` **RED**：`CEL precondition diagnostics = [], want one EXPR-PROJ-002` → 恢复后 GREEN |
| `templates/vue.v2/overlays/api.ts.jet` 拼装式路由 | `v2.action_paths_are_wire_paths` 必红（`expectFrontendCheckRed` 每次运行都跑一遍篡改树，篡改未命中原文直接报错） |
| `list.vue.jet` ops 列无条件渲染 | `v2.row_entries_follow_the_crud_subset` 必红 |
| `form.vue.jet` 硬编码幽灵候选 | `v2.transition_candidates_are_case_derived` 必红 |
| `registry.yaml` 删 `labels:` 块 | 编译必失败且错误信息含 `labels.export`（否则报错） |
| 十算子闭集 | `TestFrontPreconditionsCoverTheOperatorClosedSet`：10 个算子必须产出 10 个**互不相同**的非空表达式，重复即 dead value |
| 不可编译谓词 | `TestFrontPreconditionsRejectUncompilablePredicates`：闭集外算子 / 缺 value / 非数值上界 / 空 `one_of` 四类各一条硬失败 |

CEL 形态的**端到端负例**（手工实跑，非推断）：给 actions.x6 样例的 `approve` 再加一条 `expression` 前置后编译：

```text
info EXPR-PROJ-002 at entities[0].constraints[1].expression: …server-side only…
info EXPR-PROJ-002 at wire.actions[Order.approve].preconditions: action approve carries the
     expression-form precondition "vip_amount_gate", which executes server-side only…
grep -rn "vip_amount_gate|amount > 100" frontend/src/   →  无命中
OrderForm.vue: { from: 'pending', to: 'approved', name: 'approve', …, disabled: !form.lines_present }
```

即：CEL 前置**只留降级诊断**，前端产物里没有任何它派生的东西；同动作上的谓词形态照常投影。

---

## 5. golden 漂移核对

**零漂移。** `git status --short` 中无 `testdata/` `goldens/` `conformance/**/expected/` 条目；wire.x6 51/0、reporting.x6 77/0、service.x6 66/0、基线 T0 50/0 与派发前一致。

`ActionShape.Preconditions` 用 `omitempty`：无前置的动作（含全部六个样例与 actions.x6 除 `approve` 外的所有动作）序列化与加字段前**逐字节相同**，这是零漂移的构造性保证，不是测出来的巧合。

---

## 6. 改动文件清单

**新增**：无新文件（全部落在既有文件内）。

**修改（8 个，均在本批归属内）**
- `internal/projection/wire/actions.go`（投影规则 + `ActionPreconditionWire` + `exprProj002`）
- `internal/projection/wire/actions_test.go`（3 个测试：只投影谓词、CEL 降级、无前置不带字段）
- `internal/render/v2/context_frontend_action.go`（`FrontPrecondition`、`frontPredicateOps`、`frontDisabledExpr/Atom`、`frontPreconditions`、`frontKindDisabled`）
- `internal/render/v2/context_frontend.go`（`RowUpdate/DeleteDisabled`、`FormTransitionView.Disabled`、`rejectGatedKind`、两处接线）
- `internal/render/v2/context_frontend_action_test.go`（4 个新测试 + 候选断言随产物更新）
- `internal/conformance/actions.go`（`actionsFrontendTarget`、前端 verify、5 条前端断言与负例机制）
- `templates/vue.v2/overlays/form.vue.jet`
- `templates/vue.v2/overlays/list.vue.jet`
- 本报告 `docs/planning/integrate-sc-mini/reports/S5b-B5b.md`

**未触碰**：`internal/render/v2/target.go`（他人在飞的 `KeyCast`）、`internal/render/v2/context_reporting*.go`、`templates/gin.v2/**`、`templates/laravel*.v2/**`、`templates/vue-cap.v2/**`（B-5 已补 `labels`，无需再动）、`internal/projection/**` 中 wire 以外的部分、`docs/rfcs/**`、README/PROGRESS、其它 conformance 扩展的 manifest。

---

## 7. 发现（任务外，未修）

1. **EXPR-PROJ-002 现在是双发**：同一条 CEL 前置会在 BIR 层（`entities[i].constraints[j].expression`）与 wire 投影层（`wire.actions[E.N].preconditions`）各发一条。两层说的是两件事——「这条声明会降级」与「这份契约的客户端半边没有它」——但计数上是一条声明两条诊断。若后续有按码计数的断言，需按 location 去重。本批刻意保留，因为投影层静默丢弃正是要防的失效模式。
2. **集合级动作与 `create` 上的可投影前置会让渲染硬失败**（`rejectGatedKind` / `frontAction` 的拒绝分支）。这是"不许静默消失"的代价：目前没有页面上下文能承载它们（command/export 挂在列表头，没有记录；create 打开空表单）。真要支持需要先有 selection/草稿形态的求值对象——归 S6a/PS。
3. **`internal/render/v2` 有 4 条他人 in-flight 失败**：`TestBreakdownQueryOverJoinQualifiesItsColumns`、`TestStatsQueryQualifiesItsColumns`、`TestComposerSpellsNoSQLTypeName`、`TestEveryReportingTargetDeclaresTheKeyCast`，全部来自未跟踪的新文件 `context_reporting_join_test.go`（reporting-join 批），失败信息指向 `storage.key_cast` 尚未在各 target 声明。非本批引入，未修。
4. **六个样例无一声明 crud 动词上的 precondition**：行入口的 `:disabled` 因此没有 golden 差，只有渲染层覆盖（与 B-5 §5.1 的 command 情形同构）。若要 golden 覆盖，需在某个样例里加一条 `on: [delete]` 的谓词前置——属 B-6 遗留的「CRM 样例加案例 2 动作」批。
5. **`disabled` 是候选对象的常驻字段（无前置时为 `false`）**：这是为了让 `item.disabled` 在 TS 里是 `boolean` 而非 `boolean | undefined`（TDesign 的 `disabled` prop 不接受 undefined）。代价是四个有 lifecycle 的样例表单产物每行候选多出 `disabled: false`——已在 §3 逐条归因。

---

## 8. 未完成项

1. **UI 行为断言未入 `scenarios/*.yaml`**：场景运行器驱动的是 HTTP（`session.runScenario`），断言浏览器里按钮是否真的禁用需要浏览器运行时，本仓 harness 没有。服务端对应面已由 `t2…ring4_precondition_failed` 钉住（客户端绕过也要被 422）。登记为 N/A + 理由，不伪造覆盖。
2. **vue-cap 目标仍不挂动作入口**：`templates/vue-cap.v2` 共用同一套上下文派生，B-5 已补 `labels` 词汇，本批无需再动；挂载时机归 S6a。
3. **集合级/新建动作的前置求值对象**：见 §7.2。
4. **EXPR-PROJ-002 双发**：见 §7.1，待 owner 决定是否按 location 去重。

---

## 9. 结论

B-5 留下的两条交接项都已闭合。投影层现在只投影 `predicate` 形态、CEL 形态发降级诊断且不进前端产物（端到端负例实跑确认）；前端把十算子谓词闭包编译成 `:disabled`，行入口与迁移候选各自带自己的禁用事实；`actions.x6` 从"只编译后端"变成后端+前端双目标，vue.v2 自己声明的 `verify:` 第一次真正跑起来（`t1.action_verify.actions.vue-tdesign.typecheck_and_build`），B-5 §6 的 5 条断言全部落地且每条都配了能真正变红的负例（模板篡改 + 声明变体两类）。既有扩展 wire.x6 51/0、reporting.x6 77/0、service.x6 66/0、基线 T0 50/0 零漂移，后端产物零影响，npm typecheck/build 在两个真实样例上 Docker 实跑绿。
