# R9-b2：presentation spec (PS) 接入 v2 的可行性评估

- **批次**：B-2（§21.2 三批拆解之二）
- **日期**：2026-10-11
- **基线**：`HEAD = fa48a3d`（`integrate/sc-mini`），`go build ./...` **绿**（exit 0，本机实测）
- **本批性质**：**只出报告**。未改任何 `.go` 文件、未改 conformance 产物、未 commit。唯一新增文件即本报告。

---

## 0. 结论一句话

> **PS 的「投影」能力（compose / emphasis / label 覆盖 / 表单重排 / blocks）在 v2 里既没有载体字段、也没有消费点，是真缺口；而「诊断与校验」能力（PRES-001/002/003、PRES-PROJ-001）同样是纯缺口 —— 10 个负例在 v2 下实测全部 exit 0 且发布 101 个文件，正是项目登记过的「变绿但变空」。**
> **建议选路径 γ（收窄断言面 + 显式登记 pending），不要选 α。**

---

## 1. Q1：v2 现在到底缺什么

### 1.1 `presentation.LoadFromDir` + `Project` 实际做了什么

| 步骤 | 位置 | 实际行为 |
|---|---|---|
| `LoadFromDir` | `internal/presentation/spec.go:35-65` | 读 `presentation.yaml`；`KnownFields(true)` 严格 YAML 解码（**未知字段 ⇒ PRES-001**，`:47-55`）；单文档约束（`:56-62`）；`validateStructure` 结构校验（`:63`） |
| `validateStructure` | `spec.go:67-154` | version/app/views 非空（`:72-80`）、view id 唯一（`:88-91`）、list/form 互斥（`:92-108`）、includes 结构（`:110-126`）、column 重复/kind/emphasis/compose 占位符一致性（`:127-151`） |
| `validateFormLayout` | `spec.go:156-226` | form 必须有 fields/groups/blocks 之一；group/block 内部 id 唯一、字段非空；fields 与 groups/blocks 字段集必须一致（`:217-225`） |
| `Project` | `spec.go:303-372` | app 名不匹配 ⇒ **PRES-003**（`:306-314`）；按 `entity+kind` 找 view，未命中 ⇒ **PRES-002**（`:332-337`）；字段/列引用不存在的 BIR 字段 ⇒ **PRES-002**（`:338-353`）；**有错则不投影**（`:355-357`） |
| `projectListColumns` | `spec.go:378-409` | ① `kind: compose` ⇒ **新增列**，写 `Type/Format/Parts/Emphasis/CellExpr` + Presentation 溯源（`:384-398`）；② 普通列 ⇒ **覆盖** 已有列的 `Label`/`Emphasis`（`:400-407`） |
| `projectForm` | `spec.go:411-437` | **按 PS 声明顺序重排** `page.Fields`（`:416-421`）；`MaterializeBlocks` ⇒ 写 `page.Blocks`（`:423-436`） |
| `cellExpr` | `spec.go:472-501` | `{name} · {tier}` ⇒ `row.name + ' · ' + row.tier`（模板串 ⇒ JS 表达式） |

**PS 产出的是 5 类语义**：compose 列、label 覆盖、emphasis、表单字段顺序、blocks。

### 1.2 `deriveProjection` 如何用 PS

`compile.go:615-626` → `projection.Derive(spec, auth, known)`（`internal/projection/projection.go:135`）：

- **L1（每视图消费集）**：`viewConsumptionSet`（`projection.go:256-274`）—— list 取列名 + compose 的 parts，form 取 `EffectiveFormFields`。
- **授权裁剪**：被 D2 静态裁掉的字段请求 ⇒ **PRES-PROJ-001**（`projection.go:196-207`）；符号不存在 ⇒ **PRES-PROJ-002**（`:181-190`）。
- **L2（每实体读键集）** = `AggregateViews`（`entities.go:237`）取各视图 `Granted` 的**并集**。
- 关键注释（`entities.go:220-223`）：「L2 由 L1 派生，**不是**实体全字段 —— 否则答案就从『页面要什么』变成『API 返回什么』」。

⇒ **PS 不只是「前端长什么样」，它还是 v1 后端读形状的输入。**

### 1.3 核心分辨：真缺口 vs 未接线

**方法**：两手段交叉验证。(a) `sed -n '239,456p' compile.go | grep -E -c 'presentation|prespec'` ⇒ **0**；(b) Grep 工具搜 `tir2.*(presentation|prespec)` 全仓 ⇒ **No matches**；(c) `grep -E -rn 'func Project'` 全仓只有 `spec.go:303` 一处，签名 `func Project(frontend *tir.FrontendIR, spec *Spec)`。

| PS 语义 | v2 是否有载体字段 | 判定 |
|---|---|---|
| compose 列（`Format`/`Parts`/`CellExpr`） | ❌ `tir2.PageCol` 只有 `Name/Label/Type`（`tir2/frontend.go:59-64`） | 🔴 **真缺口：需加字段** |
| emphasis | ❌ `tir2.PageCol` 无 `Emphasis`；`grep -E 'Emphasis' internal/tir2/` **零命中** | 🔴 **真缺口：需加字段** |
| label 覆盖 | ⚠️ `tir2.PageCol.Label` **存在**，但 `lowerFrontend` 用 BIR 标签填充，PS 无覆盖路径 | 🟡 **半缺口：字段在，缺覆盖接线** |
| 表单字段重排 | ✅ `tir2.Page.Fields` 是有序切片 | 🟡 **半缺口：载体在，缺重排接线** |
| blocks（field-group） | ❌ `tir2.Page` **无 `Blocks` 字段**（`tir2/frontend.go:22-46` 字段全集已列全） | 🔴 **真缺口：需加字段** |
| 渲染期消费 | ❌ `grep -E 'emphasis\|cell_expr\|compose\|blocks' templates/vue.v2/` ⇒ **零命中** | 🔴 **真缺口：模板也要改** |
| 诊断 PRES-001/002/003 | ❌ `runV2` 无 `LoadFromDir` 调用 | 🔴 **真缺口** |
| PRES-PROJ-001/002 | ❌ `runV2` 走 `projection.DeriveV2`（`compile.go:271`），该函数**不填 `Views`、不做 PS 符号校验** | 🔴 **真缺口** |
| L2 读键集来源 | 🟡 `DeriveV2` 用「输入契约基线」（`baseline.go:42-189`）**已实现且已接线** | 🟢 **v2 已有能力，只是语义不同** |

**最后一行是本报告最有价值的发现**：`DeriveV2` 不是没写，而是**故意换了一套 L2 语义**。`baseline.go:29-41` 原文写着「这是 PS 驱动的 `Derive` 的 v2 对应物……v2 管线尚未消费 PS，所以读契约是 lowering 一直在服务的同一个显式基线」。

⚠️ **⇒ 二者不是「同一物的新旧实现」，是两个不同的读形状策略**：
- v1：`list_keys = [name, tier]`（= PS 视图授予并集，**窄**）
- v2：`list_keys = [id, name, tier, created_at, updated_at]`（= 输入契约基线，**宽**）

这是**实跑产物实测**（`/tmp/psfeas-out/x6pos-v2/ir/data.projection.yaml` vs `conformance/extensions/presentation.x6/expected/data.projection.yaml`）。**接 PS 进 v2 不是「把 v1 的东西搬过去」，而是「在已有另一套语义之上再叠一层，并决定两者如何取舍」。**

---

## 2. Q2：三条路径的代价

| 维度 | **α**：`runV2` 调 `LoadFromDir`+`Project` | **β**：按 S6a 完整接入 | **γ**：收窄断言面 + 登记 pending |
|---|---|---|---|
| **能解决负例吗** | ❌ 不能。`Project` 签名要 `*tir.FrontendIR`，v2 给 `*tir2.Frontend` —— **类型不兼容，编译不过** | ✅ 能（但见下） | ✅ 负例显式标注「v2 不覆盖」 |
| **能解决 3 个断言点吗** | ❌ compose/emphasis/blocks 无载体字段 | ✅ | ⚠️ 改为断言 v2 能表达的部分 |
| **需要改 `tir2` IR** | ✅ 必须（4 个字段） | ✅ 必须 | ❌ 不改 |
| **需要改前端模板** | ✅ 必须 | ✅ 必须 | ❌ 不改 |
| **需要改 DP 语义** | 🔴 高风险：与 `DeriveV2` 基线冲突，须裁决 L2 取谁 | 🔴 同 | ❌ 不改 |
| **规模** | 中（≈ 1–2 批） | **L，且卡在人审** | 小（≈ 1 批） |
| **主要风险** | 🔴 **做出「半接线」**：诊断有了、渲染没有 ⇒ 负例变绿但前端无变化，比现状更坏 | 🔴 周期不可控 | 🟡 断言面缩小，但**如实登记**，非隐瞒 |

### 2.1 关于 β：不假设 S6a 规模

`docs/planning/integrate-sc-mini/tasks/S6a-presentation-interaction.md` 原文核实：

- `:4` **性质**：「先修订理论文档（**写完停下等人审**），获批后写代码」
- `:5` **规模**：**L**，代码分三批（interact → layout → blocks）
- `:15` 管线顺序改为 `PS Load → Interaction Expand → DP Derive → Lower → DP Wire → Render`
- `:42` 阶段 A 末尾再次明写「**写完后停下等人审**」
- `:67` 批次 3 依赖 S4（stat-bar/breakdown-table 由 L4 供数）

⇒ **S6a 的第一道门是人审，且至少 3 个代码批次 + 若干前置依赖。β 不能作为 B-3 的前置。**

⚠️ 另注：S6a 的 PS 增量是 **interact / layout / blocks**，**不含** compose / emphasis / label 覆盖 —— 也就是说**即便 S6a 全部完成，`presentation.x6` 的 6 个 `generated_target` 断言点仍无等价物**。这点任务书没写，是本次评估的新发现。

---

## 3. Q3：10 个负例会怎样

### 3.1 它们依赖 v1 的 PS 展开吗？—— 依赖，但走的是**另一条路**

`runner.go:761` 是循环，10 个用例（`:728-739`）。关键在 `:761`：

```go
_, _, lowerErr := compile.LowerOnly(caseDir)
```

`LowerOnly`（`compile.go:526-528`）→ `LowerOnlyWithTargets`（`:531-537`）→ **`runPasses`**（`:546`）= **v1 路径**。

⚠️ **重要修正**：这 10 个负例**当前根本不经过 `runV2`**，它们走 `runPasses` → `presentation.LoadFromDir`（`:559`）→ `deriveProjection`（`:571`）→ `pass.LowerToTargetPass` → `presentation.Project`（`:593`）。所以它们今天**不是**「v2 下变空」，而是「**一开始就钉死在 v1**」。

同时 `runner.go:823` 已显式钉 `Pipeline: compile.PipelineV1`，注释（`:815-822`）写明「runV2 完全不消费 presentation.yaml……删 v1 管线时一并删除」。

### 3.2 若改成 v2 会怎样 —— **实跑实测**

用 HEAD 编译的 `scc` 二进制，对 10 个负例输入分别跑 v1/v2（输出目录必须在输入目录之外，否则被 `validateOutputDir` 拒绝）：

| 负例 | 期望码 | v1 exit | v1 实际码 | **v2 exit** | **v2 实际码** | v2 是否发布 |
|---|---|---|---|---|---|---|
| unknown-field | PRES-001 | 1 | PRES-001 | **0** | **NONE** | ✅ 101 files |
| duplicate-view | PRES-001 | 1 | PRES-001 | **0** | **NONE** | ✅ 101 files |
| wrong-app | PRES-003 | 1 | PRES-003 | **0** | **NONE** | ✅ 101 files |
| wrong-entity | PRES-002 | 1 | PRES-002 | **0** | **NONE** | ✅ 101 files |
| wrong-bir-field | PRES-002 | 1 | PRES-002,PRES-PROJ-002 | **0** | **NONE** | ✅ 101 files |
| invalid-emphasis | PRES-001 | 1 | PRES-001 | **0** | **NONE** | ✅ 101 files |
| format-parts-mismatch | PRES-001 | 1 | PRES-001 | **0** | **NONE** | ✅ 101 files |
| restricted-field | PRES-PROJ-001 | 1 | PRES-PROJ-001 | **0** | **NONE** | ✅ 101 files |
| duplicate-group-field | PRES-001 | 1 | PRES-001 | **0** | **NONE** | ✅ 101 files |
| groups-fields-mismatch | PRES-001 | 1 | PRES-001 | **0** | **NONE** | ✅ 101 files |

**10/10 在 v2 下 exit 0、零诊断、且发布了 101 个文件。**

⇒ **`hasDiagnosticCode`（`runner.go:780-787`）全部返回 false ⇒ 10 个用例全部 FAIL（红）。**
同时 `runInvalidInputNoPublish`（`:802-832`）的 `compileErr == nil` ⇒ 额外抛「invalid input unexpectedly compiled」⇒ **每个用例报两次错**。

### 3.3 关于 lead 转达的疑问：「诊断可能来自渲染期而非 PS」

**该假设经实测不成立**。10 个负例的码全部由 **PS 载入/结构校验/符号校验**产生：
- PRES-001（6 个）⇒ `LoadFromDir` 的 `KnownFields` + `validateStructure`
- PRES-002/003（3 个）⇒ `Project` 的 app/entity/field 校验
- PRES-PROJ-001（1 个）⇒ `deriveProjection` → `Derive` 的授权裁剪

**没有一条来自渲染期。** 正因如此 v2 才全部静默 —— v2 连读都不读。

### 3.4 「变绿但变空」的具体形态

这里要精确区分两种失败：

| 失败形态 | 触发条件 | 本次是否会发生 |
|---|---|---|
| 🔴 **变红**（显式失败） | 负例被改成 v2 后仍断言诊断码 | ✅ **会发生**（10/10） |
| 🔴 **变绿但变空**（更危险） | 负例被改成「断言 v2 不报错」/ 被删除 | ⚠️ **若 owner 选 γ 而不登记，则会发生** |

`closedset_v2_mechanism_test.go:19-24` 的原文担心（"Deleting v1 without this file would leave the mechanism green and empty"）针对的是**第二种**。本批的 10 个负例今天处于**第一种（红）**，这是**好事** —— 它们会主动报警。**危险在于有人为了让 B-3 变绿而把它们改成恒真断言。**

⚠️ 因此 γ 的**强制配套**是：负例必须**保留为红**并附明确原因说明，或整体移入 `excluded:`（`manifest.yaml:420` 已有该字段），**绝不能改写成恒真断言**。

---

## 4. Q4：给 owner 的决策建议

### 推荐：**路径 γ**（三选一中的最优解）

**做法**：
1. `presentation.x6` 的 3 个 PS 专属断言点（`x6.frontend_projection` 的 compose/emphasis/blocks 部分、`x6.data_projection` 的 `views:` 段）**改为断言 v2 能表达的部分**；
2. 10 个负例**保留为红**或在 `manifest.yaml` 的 `excluded:` 中**显式列出并注明「v1 PS 闸门，随 v1 一并删除，接手方 = S6a + PS-v2 接线批」**；
3. `internal/lower/lower.go:171` 的 `ps:overlay` / `ps:interaction` pending **已是正确的显式登记，予以保留并扩展**（建议补 `ps:compose` / `ps:emphasis` / `ps:blocks`）。

**收益**：
- ✅ B-3（删 v1）**不被 S6a 的人审门阻塞**，可与 B-1 并行推进
- ✅ 不制造「半接线」：不会出现「诊断有了但渲染没有」的中间态
- ✅ **闸门缺口是显式登记的，不是隐形的** —— 符合本项目「变绿但变空」教训的正面写法
- ✅ 成本可控（≈ 1 批）

**代价**（必须让 owner 知情）：
- 🔴 **`presentation.x6` 的断言面在 S6a + PS-v2 接线完成前是缩小的**。这是**有意的、登记在案的**缩小，不是丢失。
- 🔴 **compose / emphasis / blocks 三个 PS 能力在 v2 侧仍无等价断言**，需要 owner 明确接受这个窗口期。

### 前置依赖
- 无外部依赖，可立即做。
- 需 owner 拍板的是「**接受窗口期**」这一条，不是技术问题。

### 不做会怎样
- 若选 **α**：会在 `tir2.PageCol`/`Page` 加字段、改模板，但 `Project` 的类型不兼容（`*tir.FrontendIR` vs `*tir2.Frontend`）意味着**必须新写一份投影函数** —— α 的「最小改动」是**误判**。半途而废的概率高，失败形态最坏。
- 若选 **β**：B-3 被 S6a 阶段 A 的人审无限期阻塞，且 S6a 完成后仍**不覆盖** compose/emphasis（见 §2.1 新发现），仍需另开接线批。
- 若**什么都不做**直接删 v1：`x6.frontend_projection` / `x6.data_projection` / `x6.normalize` 等断言点随 `LowerOnly`/`ProjectionOnly` 一起消失，10 个负例随 `runPresentationNegativeCases` 一起消失 ⇒ **正是 §19.1 说的「闸门整体消失」，且这次是无声的**（因为它们现在还是红的，不会提醒任何人）。

---

## 5. 证据清单（全部为本机实测）

| # | 结论 | 手段 | 结果 |
|---|---|---|---|
| 1 | `go build ./...` 基线绿 | shell | exit 0 |
| 2 | `presentation.x6` conformance 基线 77 passed | `scc conformance --extension presentation.x6` | T0 77 passed, 0 skipped |
| 3 | `runV2` 不读 PS（手段 a） | `sed -n '239,456p' compile.go \| grep -E -c` | **0** |
| 4 | `runV2` 不读 PS（手段 b） | Grep 工具全仓 `tir2.*(presentation\|prespec)` | **No matches** |
| 5 | 不存在 tir2 版 PS 投影 | `grep -E -rn 'func Project'` | 只有 `spec.go:303`，签名吃 `*tir.FrontendIR` |
| 6 | `tir2` 无 compose/emphasis/blocks 字段 | `grep -E 'Blocks\|Emphasis\|Compose\|CellExpr' internal/tir2/` | 零命中（`endpoint.go` 的 `Format`/`Compose` 是别的语义） |
| 7 | v2 前端模板不消费这些概念 | `grep -E -rn 'emphasis\|cell_expr\|compose\|blocks' templates/vue.v2/` | 零命中 |
| 8 | **10 负例在 v2 下全部 exit 0 + 发布 101 文件** | 逐例实跑 v1/v2 对比 | **10/10 静默通过** |
| 9 | v1/v2 的 `data.projection.yaml` 语义分叉 | 两份产物 diff | v1 `[name,tier]` vs v2 `[id,name,tier,created_at,updated_at]` |
| 10 | `runDeterminism` 已在跑 v2 | `runner.go:1041-1047` 未设 `Pipeline` | `compile.go:88-90` 默认 v2 |

### 取证过程的两处自我纠错（如实登记）
1. **首轮 10 负例实验无效**：误用 `--input` flag（该 CLI 用位置参数），10 个用例全部因 `unknown flag` 退出 1，若不复核会得出「v1/v2 都报错」的错误结论。已修正重跑。
2. **第二轮仍无效**：输出目录嵌在输入目录内，被 `validateOutputDir` 以「unsafe output directory」拒绝。修正后才是上表第 8 行的可信数据。

⇒ **若无这两处复核，本报告的 Q3 结论会完全相反。** 这正是「否定性结论必须复验」的实际价值。

---

## 6. 未完成项（如实登记）

| # | 未做 | 原因 |
|---|---|---|
| 1 | 未估算 α/β/γ 的**人日工时** | 无历史速率数据，任务书明令不得虚构工作量估计。表中只给相对规模（批次数）与依赖关系。 |
| 2 | 未验证「α 加完字段后负例是否真的变红」 | 受硬约束「不改任何 `.go` 文件」限制，无法写投影函数做实验。当前判断基于类型签名与字段缺失的静态证据。 |
| 3 | 未审计其余 5 个扩展是否真不依赖 PS | 任务书明确划给另一 agent，不越界。§21.2 的实测结论（仅 `presentation.x6` 有 `presentation.yaml`）本报告采信但未独立复核。 |
| 4 | 未复核 `manifest.yaml:20-23` 的「pinning 16 个与 pinning 10 个都绿」实测结论 | 属 B-1 agent 领地。⚠️ 但需提示：若 γ 方案改动 manifest，此结论需**重测**，不能沿用。 |
| 5 | `internal/compile/compile.go` 未做任何改动 | 硬约束 + 与另一 agent 的工作区冲突 |

---

## 7. 给 B-3 的验收判据补充建议

§21.2 已指出判据 1「`go build ./...` 绿」不够。基于本报告，建议 B-3 的判据改为**三条**：

1. `go build ./...` 绿；
2. `regress.sh conformance presentation.x6` 的**结果被显式解释**（不是「碰巧绿」），且 `internal/lower/lower.go:171` 的 pending 列表**含全部 PS 阶段**；
3. **PS 能力缺口在 `PROGRESS.md` 有具名条目**（compose / emphasis / label 覆盖 / 表单重排 / blocks / PRES 诊断族 / L2 读形状策略分叉），并指向接手批次。

第 3 条是本报告认为**最重要**的一条 —— 它把「缺口」从「某个人脑子里的知识」变成「仓库里的登记项」。
