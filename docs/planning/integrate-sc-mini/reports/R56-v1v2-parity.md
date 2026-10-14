# R56 只读取证：v1/v2 功能平价矩阵（v1 是否已被 v2 涵盖/替代）

- **批次代号**：`r56-v1v2-parity`（**只读取证**；主 worktree 除本文件外零写入、零提交生产代码）
- **HEAD（自取）**：`f62a9171351efcba0f5a68d8004152846a020e0a`（`docs(r55): close R55 three-batch round (§77) + correct the A→B→C reading and the pass deletion list`）
- **分支**：`integrate/sc-mini`
- **工作区在途**：`M internal/conformance/targetlayer.go`（**兄弟会话，非本线产物，全程未触碰、未提交**）+ `?? .workbuddy/skills/scc-lowcost-regress.zip`
- **本批写入物**：仅本文件。
- **纪律**：优先静态阅读；本批**未跑** `targets.x6` / acceptance（历史 ~1h18m + 依赖容器 + 137 风险）——只登记缺口；本批**未跑** `regress.sh`（无需，纯取证）。
- ⚠️ 本报告所有 `文件:行号` 均落回 **HEAD `f62a917`** 的今日原文，逐条独立核实。

---

## 1. 结论先行

**一句话**：**结构/管线层面 v2 已严格替代 v1**（v1 专属代码可独立删、v2 不受影响）；**能力层面大部分已迁入 v2 且比 v1 更宽**，**但仍有 3 类明确缺口**（gin T2 空洞 / `ps:interaction`+`ps:overlay` 两项 pending / 一处"未逐条比对"），**不是「全部涵盖」**；**验证层面** R8 的 20 个断言点今日 **9 个已补 v2 等价物 / 11 个仍走 v1**，且 GAP-014 的 6 个 `generated_target` 今日**零 Go 消费者**——**存在「闸门消失而 manifest 仍绿」的形态**。

| 分层 | 判定 | 依据（一句话） |
|---|---|---|
| **① 结构/管线替代** | ✅ **成立** | 默认管线已翻 v2（`cmd/scc/main.go:33`）；v1 D1–D4 资产可独立删除且 `go build` 只在 v1 路径断开（R55 §Q2 探针，未漂移）；v2 的 `internal/lower` / `internal/tir2` / `internal/render/v2` / `internal/pattern` 是独立完整链 |
| **② 能力覆盖** | ⚠️ **大部分覆盖，非全部** | 见 §2 逐项：v1 4 个 pass 文件的 4 项语义**均已迁入 v2**；但 `crm-gin` 的 T2 行为面**从未执行**（GAP-008）、`ps:interaction`/`ps:overlay` **v2 侧仍 pending**（`internal/lower/lower.go:259-260`）、templates 词条面**未逐条比对** |
| **③ 验证覆盖** | ⚠️ **部分** | 20 断言点 **9 已补 / 11 仍走 v1**（§3）；10 个 `x6.negative.*` 与 `x6.frontend_projection` 仍钉 v1；6 个 `generated_target` 今日**无任何机器消费者**（§4、§5） |

> ⛔ **不得外推**：本报告**不裁决**「是否放行 S3d」——那属 owner。本报告只给「今天的账目」。

---

## 2. Q1 —— v1 功能面清单 × v2 对应物

> 判据：每个 v1 功能载体追到 **v2 消费点 `文件:行号`**（产物 / 模板 / 调用点），⛔ 不凭同名字段或注释下结论。
> 「已迁入」= 存在 v2 载体**且**该载体被消费；「无对应物」= 两种独立手段（Grep 工具 + `/usr/bin/grep -E`）均零命中**且**报命中总数。

### 2.1 (a) `internal/pass/` 的 v1 8 文件 ✅ **4 项语义均已迁入 v2**

| v1 文件（功能语义） | v2 对应物（载体） | 消费点 `文件:行号` | 判定 |
|---|---|---|---|
| `internal/pass/lower.go`（目标 lowering：BIR+Enrichment+CapIR → Target IR；`LowerToTargetPass:31`） | `internal/lower/lower.go`（`Lower`）、`internal/lower/fields.go`（`lowerEntity:16`/`readShape:118`/`lowerField:200`）、`internal/lower/endpoint.go` | `internal/compile/compile.go:321`（`runV2` 内 `lower.Lower`，R45 §2.1 记 v2 链）；产物 `ir/backend.ir.v2.yaml`/`frontend.ir.v2.yaml` | ✅ **已迁入** |
| `internal/pass/documentflow_lower.go`（document-flow 派生：`attachDocumentFlowDerives:12` / `buildDeriveAction:52` / `attachFrontendDerives:166`） | `internal/lower/documentflow.go`（`lowerDocumentFlows:13`）、类型 `internal/tir2/documentflow.go:6/26/33`（`DeriveAction`/`FieldCopy`/`LineCopy`）、`internal/render/v2/context_documentflow.go` | `internal/lower/documentflow.go:29`（产 `tir2.DeriveAction`）→ `:91`（挂端点 `Derives`）→ `:97-106`（挂 `APIs.DeriveActions` / form `Pages.Derives`，对 `attachFrontendDerives` 的内联等价）；模板 `templates/laravel.v2/overlays/`（derive 渲染，`T12a.md:118` 记 `derive.php.jet:29-32`） | ✅ **已迁入**（含行复制 `lineCopy:146`） |
| `internal/pass/field_expand.go`（复合字段展开：`compositeColumns:38` / `compositeResourceFields:112` / `compositeKeys:152` / `compositeFieldConstraints:177` / `projectCompositePageField:234`） | `internal/lower/composite.go`（`storageFields:19` / `responseKeys:55` / `satellite:45` / `compositeConstraints:78` / `expandedAuthorizations:108`）、`internal/tir2/composite.go:6`（`NumericSpec`）、`internal/lower/frontend.go:73-75,148-169`（页列按扁平 wire 键展开） | `internal/lower/composite.go` 的 5 个函数分别被 `lowerEntity`/`readShape`/`lowerField`（`internal/lower/fields.go`）调用；产物 `backend.ir.v2.yaml` 的实体字段表 | ✅ **已迁入** |
| `internal/pass/multicompany_lower.go`（多公司分区：`attachMultiCompanyPartitions:8`，读 CapIR `ec.MultiCompany` 产 `tir.MultiCompanyPolicy`） | 能力侧 `internal/pattern/multicompany.go`（`MultiCompanyPattern.Expand:30` 产 `capir.EntityCapabilities.MultiCompany`）；下调侧 `internal/lower/endpoint.go:78-81`（`attachMultiCompanyPartitions shape`）；类型 `internal/tir2/endpoint.go:275`（`PartitionPolicy`）、`:282`（`PrimaryPartitionColumn` 对应注释） | `internal/lower/endpoint.go:81`（`if mc := ec.MultiCompany;`）+ `internal/lower/lower.go:444`（`CrossPartition`）；产物 `backend.ir.v2.yaml` 端点 `Partition` | ✅ **已迁入** |

**🔴 本问核心结论**：R55 只证了「删这 8 个后构建不断」；本批复验 **① 4 项功能均已迁入 v2**，**② 未发现「会永久失去」的 v1 行为**。⚠️ 但见下 **2.2** 的 receipt hook（v1 在同批 `documentflow_lower.go` 内的一个**硬编码专用行为**——文件名相同但**不是**同一功能）。

**⚠️ 同名 ≠ 同载体（本批实测）**：`internal/pass/documentflow_lower.go`（**v1 lowering，D2 删除对象**）与 `internal/pass/documentflow_contract.go`（**被 v2 消费的共享文件**：`bridge_bir.go` 引用、`lowerDocumentFlows` 经 `l.cap.InputContract.DeriveMappings` 读其产物）是**两个不同文件**，本报告未混淆。

### 2.2 receipt hook —— v1 硬编码专用行为，**功能被 v2 声明式机制替代**

| 项 | v1 | v2 |
|---|---|---|
| 载体 | `internal/pass/documentflow_lower.go:126` `attachReceiptTransitionHooks`（硬编码 `Receipt`/`SalesOrder`/`received_cents`/`amount_cents`）→ `tir.TransitionHook`（`internal/tir/types.go:195`）→ `internal/render/pipeline/crud_backend_vm.go:528` | 声明式累计 effect（RFC-0021）：声明 `examples/led-erp-full/business.ir.yaml:510-512`（`effects: accumulate: target: {entity: SalesOrder, field: received_cents}`）→ 渲染 `internal/render/v2/context_actions.go:294-315`（产 `accumulate` effect）→ 模板 `templates/laravel.v2/overlays/action_controller.php.jet:89-90` |
| 判定 | **v1 的硬编码函数无 v2 同名载体**（`TransitionHook` 在 `internal/tir2/` 零命中；`increment_reference` 全仓仅 `internal/pass/documentflow_lower.go:150` 一处），**但其功能由 RFC-0021 声明式 accumulate effect 覆盖**（提交 `92fce5c`，`00-decisions §12:226` 要求的「声明来源」已具备） | ✅ **能力等效替代**（范围更宽：从硬编码单例变为任意 `via reference` 声明的跨记录累加） |

> 两种独立手段复验「无 v2 同名载体」：`/usr/bin/grep -rnE 'TransitionHook' --include='*.go' .` → 仅 `internal/tir/types.go:154/195` + `internal/pass/documentflow_lower.go:126/148/161` + `internal/pass/lower.go:169` + `internal/render/pipeline/crud_backend_vm.go:121/528`（**全部 v1**）；`Grep` 工具同 pattern 一致，`internal/tir2/`、`internal/lower/` 命中 **0**。

### 2.3 (b) `internal/render/pipeline/`（v1 渲染引擎 11 非测试文件）—— ⚠️ **结构覆盖，词条未逐条比对**

- v1 非测试 11 文件：`context.go`/`crud_backend.go`/`crud_backend_vm.go`/`crud_frontend.go`/`discover.go`/`engine.go`/`globals.go`/`manifest.go`/`ops.go`/`paths.go`/`renderer.go`（R55 §B-1 记 D1 共 22 文件，11 测试 + 11 非测试）。
- v2：`internal/render/v2/` 非测试文件 **≈20 个**（`pipeline.go`/`target.go`/`registry.go`/`emit.go`/`discover.go`/`onceabi.go`/`go.go`/`js.go`/`php.go` + 13 个 `context*.go`）。
- **判定**：v2 渲染器按**语言 emitter**（`go.go`/`js.go`/`php.go`）+ **上下文分解**（`context_*.go`）组织，**结构上是 v1 单体的超集**（v1 的 `crud_frontend`→v2 的 `context_frontend*.go`、`crud_backend`→`context_*.go`+`php.go`）。
- ⛔ **本批未做「v1 每个渲染分支 vs v2 对应分支」的逐条比对**——**明确写「未逐条比对」**，不作能力等价外推。
- ⚠️ 附加 v1 资产（R44 §2.1 / R45 §5.1）：`internal/render/registry.go` + `registry_test.go`（v1 `Renderer` 接口，import `internal/tir`）**不在 D1 目录内但同属 v1**，须随删。

### 2.4 (c) `internal/tir` 的 33 个 v1 专属类型 vs `internal/tir2` —— **分组判定**

R45 §1(a) 实测 `internal/tir/types.go` 33 个导出类型（**消费者全部落 v1 包**）。今日 `internal/tir2/` 导出类型分布见下表（两种独立手段核对：`/usr/bin/grep -rnE '^type [A-Z]' internal/tir2/*.go` + Grep 工具）：

| v1 `tir` 组（R45 §1(a)） | v2 `tir2` 对应物 `文件:行号` | 判定 |
|---|---|---|
| 后端 IR：`BackendIR`/`Schema`/`Table`/`Column`/`Index`/`AppMeta` | `tir2.Backend:58`/`App:96`/`Entity:104`/`Field:263`/`Index:256`/`CatalogMeta:184` | ✅ 分组覆盖（v2 改为 app/entities.fields 形状，非同名复刻） |
| `Resource`/`ResourceField`/`ResourceFieldAuthorization`/`ResourceRelation` | `tir2.ReadShape:208`/`FieldAuthorization:237`/`Ref:378`（实体+字段+授权分类） | ✅ 分组覆盖 |
| `Endpoint`/`ScalarCopy`/`LineFieldCopy`/`DeriveAction` | `tir2.Endpoint:5`/`FieldCopy:26`/`LineCopy:33`/`DeriveAction:6` | ✅ 覆盖（copy 类型合并为 `FieldCopy`/`LineCopy`） |
| **`TransitionHook`** | **无对应物**（见 §2.2，功能由 RFC-0021 accumulate effect 替代） | ⚠️ **无同名载体 / 功能已替代** |
| `ExpressionRule`/`Lifecycle`/`Transition` | `tir2.ExpressionRule:228`/`PageLifecycle:72`（`Transition` 未单列类型） | ✅ 覆盖 |
| `PermissionPolicy`/`RoleGrant`/`ActionGrant`/`MultiCompanyPolicy` | `tir2.PermissionPolicy:243`/`RoleGrant:338`/`ActionGrant:344`/`PartitionPolicy:275` | ✅ 覆盖 |
| `EndpointValidation`/`FieldConstraints`/`NumericNarrowing`/`Constraint` | `tir2.EndpointValidation:189`/`FieldConstraints:195`/`NumericSpec:6`/`Constraint:212` | ✅ 覆盖 |
| 前端/呈现组：`FrontendIR`/`Menu`/`Page`/`PageCol`/`PageBlock`/`PageField`/`API` | `tir2.Frontend:6`/`Menu:154`/`Page:22`/`PageCol:88`/`PageBlock:61`/`PageField:107`/`API:164` | ✅ 覆盖（R45 §1 已记同名并存于不同包） |

**判定**：33 个中 **32 个有 v2 分组对应物**，**1 个（`TransitionHook`）无同名载体但功能已由 RFC-0021 替代**。

### 2.5 (d) v1 4 套 target vs v2 5 套 —— ⛔ **未逐条比对**

| v1 | v2 | 结构判定 |
|---|---|---|
| `templates/laravel`（overlays 12 文件） | `templates/laravel.v2`（overlays **17** 文件，新增 `action_controller.php.jet`/`form_request_store/update.php.jet`/`numeric_input.php.jet`/`service_contract/impl/provider.php.jet`） | v2 overlay 集 **⊇** v1（结构） |
| `templates/laravel-cap` | `templates/laravel-cap.v2` | 同上（结构） |
| `templates/vue` | `templates/vue.v2` | 结构存在 |
| `templates/vue-cap` | `templates/vue-cap.v2` | 结构存在 |
| —（v1 无 gin） | `templates/gin.v2`（v2-only，S7c 第二后端） | v2 独有 |

- ⛔ **本批未做「v1 target 的每个词条/能力 vs v2 对应词条」的逐条比对**——**明确写「未逐条比对」**，不得外推「v2 严格覆盖 v1 能力面」。
- ⚠️ 已知的**能力面不等价**证据（今日）：`templates/laravel-cap` 的 migration 关键词索引在 v2 模板丢失（`PROGRESS.md:63`「⏳ 待派发：S3b 欠账：migration 关键词索引」，`reports/S3b-laravel-cap.md:35`）——**这是一条「v1 有、v2 缺」的模板能力**，属模板能力面而非结构面。

### 2.6 (e) CLI / 入口面

| v1 独有 | 今日状态 | v2 等价 |
|---|---|---|
| `--pipeline v1`（`cmd/scc/main.go:61-65`；帮助 `:227`） | **仍存在**，默认已是 v2（`cmd/scc/main.go:33` `pipeline := compile.PipelineV2`） | v2 是默认；`--pipeline v1` 属待删（B 批） |
| v1 IR 打印分支（`cmd/scc/main.go:99-102` `res.Backend.Schema.Tables`/`res.Frontend.Pages`/`Target`） | **仍存在**（读 `*tir.BackendIR/FrontendIR`，随 D3 删） | v2 打印在 `:91-96`（`res.BackendV2`/`res.FrontendV2`） |
| `render.BackendNames()`/`FrontendNames()`（`cmd/scc/main.go:221-222`，帮助文本） | **仍存在**（v1 registry 名，随 `render/registry.go` 删） | — |
| `scripts/acceptance.sh` + `scripts/lib/acceptance-env.sh` | **通用**（非 v1 专属）：注入的是 `shared/acceptance/*`（`scripts/lib/acceptance-env.sh:215/239`），**不是** v1 产物专属 | 判据：脚本引用 `shared/acceptance/`，`/usr/bin/grep -rn 'baselines' scripts/` **零命中** |
| `cmd/scc/analytics.go` | **通用**（非 v1 专属）：仅用共享 `pass.BuildInputContract`（`cmd/scc/analytics.go:105`），**无** `internal/tir`/`render/pipeline` import（R55 §Q2 同判） | 判据：`/usr/bin/grep -nE 'internal/(tir|render/pipeline)' cmd/scc/analytics.go` 零命中 |

### 2.7 (f) `baselines/`（R44 §5 决策 3 的 D5）

- 现存：`baselines/led-erp-handwritten/**`（PHP 手写参考工程，**非 golden**，`reports/S1-P1.md:136`）。
- **今日消费者核查**：Go 侧 `/usr/bin/grep -rl 'baselines' --include='*.go' .` → **零命中**（仅 `internal/conformance/runner.go:252` 注释里出现「baselines」一词，指"基准"，非路径）；脚本侧 `/usr/bin/grep -rn 'baselines' scripts/ shared/` → **仅 `shared/acceptance/led-erp-otc.yaml:92` 一句注释**提及「baselines 副本」。
- **判定**：**今日零 Go/脚本消费者**（唯一引用是注释）。⚠️ R44 §5 决策 3 说它是「acceptance 双轨对照的 v1 参照物」——该结论**今日无机器消费证据支撑**；是否删除**卡 owner**（R44 §5 / PROGRESS §3），本批不裁。

---

## 3. Q2 —— R8 的 20 个断言点今日逐点对账

> R8 §3.3 的 20 个 `recordPass` 断言点。今日行号见下表（**R8 锚点 `8159049` → 今日 `f62a917`，行号已漂移**）。
> 四态：`已补 v2 等价物` / `仍走 v1` / `已废弃` / `语义已分叉`。

| # | 断言点（R8） | R8 行 | **今日行号** | **今日状态** | 证据（消费点 `文件:行号`） |
|---|---|---|---|---|---|
| 1 | `positive.backend_projection` | :169 | **:183** | ✅ **已补 v2** | `runner.go:171` `runV2Sample(...v2GoldenLevel1QuoteToCash)` → `:180` 比 `backend.ir.v2.yaml`+`data.projection.yaml`。⚠️ **附注**：`runner.go:166-170` 自述 v1 golden 的 `source:` 追溯块（level-1 后端 198 处）「**无 v2 等价物可断言**」⇒ **追溯轴语义已分叉** |
| 2 | `positive.frontend_projection` | :173 | **:187** | ✅ **已补 v2** | `runner.go:184` 比 `frontend.ir.v2.yaml` |
| 3 | `level2.backend_projection` | :304 | **:325** | ✅ **已补 v2** | `runner.go:318` `runV2Sample(...v2GoldenLevel2QuoteToCash)` → `:322` 比 `backend.ir.v2.yaml`+`data.projection.yaml` |
| 4 | `level2.frontend_projection` | :308 | **:329** | ✅ **已补 v2** | `runner.go:326` 比 `frontend.ir.v2.yaml` |
| 5 | `level2.procurement` | :413 | **:442** | ✅ **已补 v2** | `runner.go:429` `runV2Sample(...procurement)` → `:433` 比 `v2Artifacts...`（`v2Artifacts` 见 `:1171`） |
| 6 | `level2.unit_conversion` | :477 | **:512** | ✅ **已补 v2** | `runner.go:499` `runV2Sample(...conformance-level2-unit-conversion)` → `:503` |
| 7 | `level2.lifecycle` | :538 | **:582** | ✅ **已补 v2** | `runner.go:569` `runV2Sample(...conformance-level2-lifecycle)` → `:573` |
| 8 | `x6.backend_projection` | :675 | **:736** | ✅ **已补 v2** | `runner.go:729` `runV2Sample(...v2GoldenPresentationX6)` → `:733` 比 `backend.ir.v2.yaml`（注释 `:722` 记「无覆盖损失」） |
| 9 | `x6.frontend_projection` | :679 | **:764** | 🔴 **仍走 v1** | `runner.go:757` `compile.LowerOnly(inputDir)` → `:761` 比 `expected/frontend.ir.yaml`。注释 `:738-756` 明写「载体缺口已闭合（R50/R53），留 v1 是**选哪个 golden 的未决选择**」（GAP-011 / PROGRESS §74.8） |
| 10 | `x6.data_projection` | :688 | **:795** | ⚠️ **已补 v2（语义分叉已登记）** | `runner.go:792` `backendSample.compare("data.projection.yaml")`（v2 golden）。注释 `:766-795` 声明 v1 L2=PS 授予并集、v2 golden=输入契约基线（GAP-012，gap.md 记「✅ 已解决」但本段注释**陈述的是分叉**） |
| 11–20 | `x6.negative.*`（10 case） | :728-739 | **:923**（循环 `:895`） | 🔴 **仍走 v1** | `runner.go:912` `compile.LowerOnly(caseDir)` + `:879-890` 内联 10 case 表（`PRES-001/002/003/PRES-PROJ-001`）；说明见 `:840-877`（GAP-013） |

### 汇总（今日）

> **「20 个里 9 个已补 v2 等价物 / 11 个仍走 v1（其中 10 个是 `x6.negative.*` 负例 + 1 个 `x6.frontend_projection`）」**。
> - 9 已补 = #1–#8 + #10（#1 的 source 追溯轴为唯一语义分叉点）。
> - 11 仍走 v1 = #9 + #11–#20。
> - **无「不可判定」项**——20 点今日均有确定归属。

---

## 4. Q3 —— GAP-011 / 013 / 014 今日重估（切片 A–D 之后）

### 4.1 Q3 前置：`internal/lower/lower.go` 的 PS pending **今日逐字原文**

`internal/lower/lower.go:174-261` 的注释 + `:258-261` 的代码**逐字**（今日）：

```
//   ps:overlay      — the pre-existing registration, kept.
//   ps:interaction  — the pre-existing registration, kept.
...
//   ps:label        — DROPPED. PageCol.Label exists and is now overwritten
//   ps:form-order   — DROPPED. Page.Fields is reordered to ...
//   ps:emphasis     — DROPPED by R50 slice B. ...
//   ps:blocks       — DROPPED by R50 slice C. Page.Blocks now exists ...
//   ps:compose      — DROPPED by R53 slice D. PageCol now carries Format/Parts/CellExpr ...
frontend.Pending = append(frontend.Pending,
	"ps:interaction",
	"ps:overlay",
)
```

**核实**：`internal/lower/lower.go:258-261` 今日确实只 append `ps:interaction` / `ps:overlay` **两项**；其余 **5 项（label/form-order/emphasis/blocks/compose）已 DROPPED**（`lower.go:188-220` 逐条带理由）。**与预期一致。**
**交叉核验（独立手段）**：`internal/compile/v2_ir_test.go:142-149` 断言 v2 frontend IR 必含 `dp:l1`/`dp:l4`/`ps:interaction`/`ps:overlay` 四条 pending；`:159-166` 断言 backend IR **不得**含 7 条 `ps:*`（含已 DROPPED 的 5 条）。

### 4.2 GAP-011 重估（`presentation.x6` 前端投影 5 类语义）

| 原登记（2026-10-12）子项 | 今日状态 | 判据（今日 `文件:行号`） |
|---|---|---|
| compose 列（format/parts/cell_expr） | ✅ **不再成立** | `tir2.PageCol` 今有 `Format`/`Parts`/`CellExpr`（`tir2/frontend.go:88` 附近），`presentation.ProjectV2` 写入（`compile.go:355`）；v2 golden `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml:24-30`（`type: compose` + `format` + `parts` + `cell_expr`）；lower 注释 `lower.go:208-220` |
| emphasis | ✅ **不再成立** | golden `:18`（`emphasis: secondary`）+`：25`（`emphasis: primary`）；`lower.go:195-199`（R50 slice B DROPPED） |
| label 覆盖 | ✅ **不再成立** | `lower.go:188-191`（DROPPED，`ProjectV2` 覆写 `PageCol.Label`） |
| 表单字段顺序 | ✅ **不再成立** | `lower.go:192-194`（DROPPED，`ProjectV2` 按 `EffectiveFormFields` 重排） |
| blocks | ✅ **不再成立** | golden `:48`/`:72`（`blocks:`）；`lower.go:201-206`（R50 slice C DROPPED） |
| **断言 `x6.frontend_projection` 切 v2 golden** | 🔴 **仍 open（卡 owner）** | `runner.go:757` 仍 `compile.LowerOnly`；`runner.go:738-756` 明写「载体缺口已闭合，留 v1 是 golden 选择未决」 |

**结论**：GAP-011 的**「载体缺失」半已闭合**（切片 A–D，5 类语义今日**均到达 v2 frontend IR**，且被 `internal/compile/v2_ir_test.go:61-169` 的 `TestV2IRGolden`（sample `:73`）**逐字节比较**——**golden 存在且被比较**，比较点 `v2_ir_test.go:86-107`）。**仍 open 的只是 conformance 断言点的 golden 取舍**（PROGRESS §3 #12，低优先级）。
⛔ 本批不裁「该切哪个 golden」。

### 4.3 GAP-013 重估（10 个 `x6.negative.*`）

- **今日仍完整**：`internal/conformance/runner.go:879-890` 内联表 **10 条**（`unknown-field`/`duplicate-view`/`wrong-app`/`wrong-entity`/`wrong-bir-field`/`invalid-emphasis`/`format-parts-mismatch`/`restricted-field`/`duplicate-group-field`/`groups-fields-mismatch`），期望码 `PRES-001/002/003/PRES-PROJ-001`。
- **今天是否真的在拦**：**是**。`runner.go:912` 调 `compile.LowerOnly(caseDir)`（v1 pass 路径），`:914` 断言 `lowerErr != nil && hasDiagnosticCode(...)` ⇒ 源码判据成立（v1 在位时这些负例真的绿且真的在拦）。
- **删 v1 后**：`:912` 的 `compile.LowerOnly` 被删 ⇒ **编译失败（红）**，不是 skipped（`runner.go:857-877` 明写「become RED when v1 is deleted」，并⛔ 拒绝改写成「断言 v2 不报错」）。**判定：仍成立**（GAP-013 open 的形态未变）。

### 4.4 GAP-014 重估（6 个 `generated_target`）

- **今日事实（两种独立手段复验）**：`conformance/extensions/presentation.x6/manifest.yaml:25/33/39/43/49/56` 的 6 条 `generated_target`（`presentation.compose_column`/`emphasis`/`form_order`/`form_groups`/`data_projection.derived`/`backend_crop`），**每条只声明 `id`/`type`/`status: pass`/`description`，无 `assert:` 块**。
- **消费者核查**：`internal/conformance/negativepatch.go:25` 定义了 `testTypeGeneratedTarget = "generated_target"`，**但全仓无任何使用点**（`/usr/bin/grep -rnE 'testTypeGeneratedTarget' internal/ --include='*.go'` → **仅定义行 1 命中**；6 个 id 字符串在 `*.go` 中**仅** `negativepatch_test.go:391` 出现一次——那是 manifest 加载器测试的夹具，非断言）。`loadPositivePatchCases:236` 只筛 `testTypePositivePatch`。
- **判定**：**6 个 `generated_target` 今日零机器消费者**（既非 `recordPass` 也非 `recordSkip`）。manifest 的 `status: pass` **无 Go 侧背书**。
- ⚠️ 与 GAP-014 原命题的**差异**：原命题「compose/emphasis/data_projection.derived 在 v2 无等价物」——**能力侧已被切片 A–D 消解**（§4.2，5 类语义到 v2 IR + `TestV2IRGolden` 比较）。**但断言侧今日仍成立**：这 6 条的**具名断言消费者从未存在**（含 v1 时代）——即它是 GAP-014 所说「**闸门消失但账面全绿**」形态的**更强版**：**账面全绿而闸门从未建过**。⛔ 本批不裁处置。

---

## 5. Q4 —— 「切换必需验证 skipped = 0」可执行判定清单

**判据来源**：`00-decisions.md:215`「切换必需验证 **skipped 必须为零**」；`tasks/S3d-pipeline-cutover.md:19-20`（T1/T2 四套产物全执行、必需项 skipped 为零）+ `:31`（S3-0 行为矩阵每项须有 T12a 实跑证据）。

### 5.1 skip 计数机制（今日源码）

- `SkippedCheck{Check, Reason, **Required** bool}`（`internal/conformance/action_vocab.go` 定义区；`action_vocab.go:105` 记 `Required: false`；`actions.go:279` 记 `Required: check.Required`）。
- 判据**只对 `Required` 检查**生效（`action_vocab.go:68-72`：「the S3d gate's criterion is 'required checks executed with zero skipped'」）。
- 🔴 **关键形态判据（我的判定，⛔ 不替 owner 裁）**：`skipped=0` 只统计**被显式 `recordSkip` 的检查**。一个**既不 `recordPass` 也不 `recordSkip`** 的检查（GAP-008 的 gin T2、GAP-014 的 6 个 `generated_target`）**对该指标贡献 0 ⇒ 数字上满足 skipped=0，但断言根本不存在**。⇒ **`skipped=0` 是必要条件，不是充分条件**；它**无法**区分「全部执行且通过」与「部分从未执行」。

### 5.2 「切换必需验证」清单（名称 + 载体 + 今日 skipped 数 + 有档证据）

| # | 验证 | 载体 | 今日 skipped 数 | 有档证据出处与锚点 |
|---|---|---|---|---|
| 1 | T12a T1/T2（四套 target 产物） | `conformance/targets.yaml` 的 `crm`(:23/:27) + `crm-cap`(:93/:95)；`targets.x6` Go 扩展（`runner.go:231`→`runTargetsLayer`） | **无今日实跑证据** | 最近有档：`7a9b00a`（2026-10-13，`DECISION-JOURNAL.md:188`：T0 50/T1 20/T2 15，**0 skipped**）——⚠️ 距 HEAD `f62a917` 已多个提交，期间切片 A–D 改了 v2 前端投影 ⇒ **当时的绿不构成今日的绿**（R55 §Q1 #3） |
| 2 | `targets.x6` 的必需项 skipped=0 | `internal/conformance/runner.go:231` | **未跑**（本批不跑） | R55 §Q1 #3/#5 记「缺今日实跑证据」 |
| 3 | S3-0 行为矩阵每项 T12a 实跑证据 | `reports/S3-0-decisions.md` D7（`:401-409`） | **未跑**（同上，与 #1 同源） | R55 §Q1 #5 |
| 4 | `crm-gin` T2 行为面 | `conformance/targets.yaml:71-78`（`:76 scenarios:false`/`:78 required:true`）；`targetlayer.go:180 if entry.Scenarios` | **不产生 skip**（整块不执行） | GAP-008（`gap.md:552`，open/不阻断）；R55 §Q1 #2 |
| 5 | acceptance（PHP/Vue 生成物） | `scripts/acceptance.sh` + `scripts/lib/acceptance-env.sh`（注入 `shared/acceptance/*`） | **未跑**（依赖容器） | GAP-001（`gap.md:12-151`） |
| 6 | `x6.negative.*` 10 负例 | `runner.go:879-890` + `:912` | 今日 **0 skipped**（全 `recordPass`，v1 在位） | 见 §3 #11–20 |

### 5.3 缺哪几项今日实跑证据（⛔ 本批不跑，只登记）

- **#1/#2/#3 的今日实跑证据全缺**：需 `regress.sh conformance targets.x6`（含真实 Laravel 构建），**历史耗时 ~1h18m**，依赖容器；本批**未跑**（并发环境有 SIGTERM/137 风险，遵停止条件）。
- **#5 acceptance 未跑**（依赖 Docker/PHP/Node）。
- **#4**：`crm-gin` 的 `scenarios:false` ⇒ 即便修好 reset 也无可测效果（`gap.md:564`），今日**不产生任何 skip 记录**。

### 5.4 GAP-013 / GAP-014 是否满足「skipped = 0」形态判定

| 形态 | 今日是否「满足 skipped=0」 | 判据（⛔ 不替 owner 裁） |
|---|---|---|
| **GAP-013**（10 负例，删 v1 后断言消失） | **今日满足（0 skip）；删 v1 后变红** | 今日：`:923` `recordPass`，0 skip。删 v1 后：`:912` `compile.LowerOnly` 被删 ⇒ **编译失败 / 检查红**，**不是 skip**。⇒ 它是**「删 v1 后变红」**，与「绿而空」不同类。**「变红」是否等于「skipped=0 未满足」→ 由 owner 定。** |
| **GAP-014**（6 个 `generated_target`，manifest `status: pass`） | **数字上满足（0 skip），但断言从未存在** | `testTypeGeneratedTarget` 无消费者（§4.4）⇒ 这 6 条**既不 `recordPass` 也不 `recordSkip`**。⇒ **「skipped=0」判定为「满足」但为「绿而空」**——与 GAP-008（gin T2）同型。⚠️ **本形态是否可接受，属 owner 语义裁决，本批不裁。** |

> ⚠️ 与 R55 §Q1 #4 一致：`ps:interaction`/`ps:overlay` 是否纳入「切换必需」**未裁决**（`PROGRESS.md:36`）；本批不裁。

---

## 6. 未完成 / 不可判定项（如实声明，⛔ 不得写成已达成）

1. **Q1(b) `internal/render/pipeline` 的逐分支能力比对未做**——只给结构对照（v2 按 emitter + context 分解，结构超集），**未逐条比对请求/响应/迁移/前端各渲染分支**。⇒ 「v2 覆盖 v1 全部渲染能力」**未确证**。
2. **Q1(d) 4 套 v1 target vs 5 套 v2 target 的词条/能力逐条比对未做**——只给 overlay 文件级结构对照。⇒ 「v2 严格覆盖 v1 能力面」**未确证**（且已知一条反例：migration 关键词索引，`PROGRESS.md:63`）。
3. **Q2 的 #1 `positive.backend_projection` / `#2 frontend_projection` 的 `source:` 追溯轴无 v2 等价物**——`runner.go:166-170` 自述，本批**未量化该轴的实际损失面**（R8 记 level-1 后端 golden 198 处 `source:`）。
4. **Q3 的 x6 `data_projection` v2 golden 与 R12（`DeriveV2FromPS`）的一致性未实跑核对**——`runner.go:766-795` 的注释（v2 L2=宽基线、`views: []`）与 `gap.md` GAP-012「✅ 已解决（取 PS 授予并集）」**文本互相张力**；本批据 golden 文件（`list_keys` 含 `created_at`/`updated_at`、顶层 `views: []`）判其为基线形状，但**该注释是否 stale 未实跑证**。
5. **Q4 的全部实跑证据缺口（§5.3）**：`targets.x6` / acceptance **未跑**（遵纪律与本机风险）。⇒ #1/#2/#3/#5 今日状态只能记「无今日证据」。
6. **`baselines/` 是否需要脚本消费者**未穷举（只证 Go 侧零命中 + 脚本仅注释引用）；是否删除**卡 owner**（R44 §5 决策 3）。
7. **`internal/conformance/targetlayer.go` 兄弟会话在途改动**：本批只读其存在（`M`），**未触碰、未提交、未评估**其对 §5.2 #4 的影响。

---

## 7. 锚点

- **HEAD（本报告撰写基线）**：`f62a9171351efcba0f5a68d8004152846a020e0a`（`docs(r55): close R55 three-batch round (§77) + correct the A→B→C reading and the pass deletion list`）。
- **关键 `文件:行号` 版本锚点表**（均 @`f62a917`）：
  - `cmd/scc/main.go:33`（默认 `PipelineV2`）/`:61-65`（`--pipeline`）/`:91-102`（v2 打印 :91-96 / v1 打印 :99-102）/`:221-222,227`（v1 registry 名 + 帮助）
  - `internal/compile/compile.go:303`（`presentation.LoadFromDir`）/`:314`（`projection.DeriveV2FromPS`）/`:321`（`lower.Lower`）/`:355`（`presentation.ProjectV2`）/`:672`（v1 `presentation.Project`）
  - `internal/lower/lower.go:174-261`（PS pending 逐字注释）/`:258-261`（仅 append `ps:interaction`/`ps:overlay`）/`:444`（`CrossPartition`）
  - `internal/lower/documentflow.go:13/29/91/97-106/146`（v2 document-flow）
  - `internal/lower/composite.go:19/45/55/78/108`（v2 复合字段）
  - `internal/lower/endpoint.go:78-81`（v2 多公司分区）
  - `internal/lower/fields.go:16/118/200`（v2 entity/readShape/field）
  - `internal/tir2/{frontend.go:6/22/61/72/88/107/154/164; tir2.go:58/96/104/256/263/208/237/378; endpoint.go:5/189/195/212/243/275/338/344; documentflow.go:6/26/33; composite.go:6}`（tir2 导出类型）
  - `internal/pass/documentflow_lower.go:12/52/126/148/150/166`（v1 docflow + receipt hook）/`internal/pass/lower.go:31/167-170`（v1 入口 + 三 hook 调用）/`internal/pass/field_expand.go:38/112/152/177/234`/`internal/pass/multicompany_lower.go:8`（v1 4 文件功能）
  - `internal/tir/types.go:154/195`（v1 `TransitionHook`，v2 零对应）
  - `internal/render/pipeline/crud_backend_vm.go:121/528`（v1 hook 渲染）
  - `internal/render/v2/context_actions.go:294-315`（v2 accumulate effect 渲染）/`templates/laravel.v2/overlays/action_controller.php.jet:89-90`
  - `examples/led-erp-full/business.ir.yaml:510-512`（RFC-0021 声明）
  - `internal/conformance/runner.go:171/180/183/184/187`（positive v2 门）/`:318/322/325/326/329`（level2 v2 门）/`:429/433/442`（procurement）/`:499/503/512`（unit_conversion）/`:569/573/582`（lifecycle）/`:729/733/736`（x6.backend）/`:757/761/764`（x6.frontend **v1**）/`:792/795`（x6.data）/`:879-890/912/923`（10 负例 v1）/`:1171`（`v2Artifacts`）/`:1229-1272`（`runV2Sample`）
  - `internal/conformance/negativepatch.go:25`（`testTypeGeneratedTarget` **仅定义，无使用**）/`:236`（只筛 `positive_patch`）
  - `conformance/extensions/presentation.x6/manifest.yaml:9-23`（pipeline 注释）/`:25/33/39/43/49/56`（6 个 `generated_target`）
  - `internal/compile/v2_ir_test.go:61-107/73/86/142-166/174-193`（`TestV2IRGolden` 比较 x6 三产物 + pending 断言）
  - `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml:18/24-30/48/72`（compose/emphasis/blocks 到 v2 golden）/`data.projection.yaml:4-9/42`
  - `internal/presentation/spec.go:341`（v1 `Project`）/`internal/render/registry.go`（v1 `Renderer`）
  - `cmd/scc/analytics.go:105`（共享 `pass.BuildInputContract`）
  - `scripts/lib/acceptance-env.sh:215/239`（注入 `shared/acceptance/*`）/`shared/acceptance/led-erp-otc.yaml:92`（唯一提及 baselines 的注释）
  - `00-decisions.md:214-215/224`；`PROGRESS.md:27-38/63`；`gap.md:706-918`（GAP-011/012/013/014）；`reports/R8-*.md` §3.3；`reports/R44-*.md` §2.1/§2.2/§5；`reports/R45-*.md` §1(a)/§5；`reports/R55-*.md` §Q1/§Q2
- **对照实验生命周期**：本批**无隔离副本**（纯静态阅读 + 只读 `git log`/`git grep`）；主 worktree **零破坏性操作**。
- **本批写入物**：本文件（`docs/planning/integrate-sc-mini/reports/R56-v1v2-parity.md`）——唯一。
