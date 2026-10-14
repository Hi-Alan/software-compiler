# R53 侦察报告：`ps:compose` 在 v2 的落地候选形态

> **只读侦察报告。** 本报告不修改任何代码 / 测试 / golden / 模板 / 文档（仅新建本文件），不 `git add/commit`，不跑 `regen`。
> 结构：§0 元信息 → §A 根因复验 → §B 候选形态全集 → §C 连带拖拽面 → §D 未验证清单。

---

## §0 元信息与行号锚点

- worktree：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- 分支：`integrate/sc-mini`
- **实际 HEAD = `81bc088`**（`git rev-parse HEAD`，提交信息：`feat(presentation)+test: R53 —— S3d 前置切片 C，v2 前端投影接通 ps:blocks`）
- ⚠️ **任务书写的 `HEAD=619e94b` 与「切片 C 未提交」已过期**：`619e94b` 是 `81bc088` 的祖先（`git merge-base --is-ancestor` 通过）；切片 C（`ps:blocks`）**已经提交**在 `81bc088`。`git status --porcelain` 当前仅有 4 个已跟踪改动：`.workbuddy/memory/MEMORY.md`、`cmd/agui-emit/main.go`、`docs/planning/integrate-sc-mini/PROGRESS.md`、`internal/conformance/targetlayer.go`（兄弟会话在途），以及一个未跟踪的 `.workbuddy/skills/scc-lowcost-regress.zip`。
- **行号锚点声明**：本报告所有 `文件:行号` 均为**工作区当前内容**的行号；由于核心文件（`tir2` / `presentation` / `lower` / `projection` / `wire` / `render/v2` / 测试 / 模板）**不在上述 4 个改动之列**，其工作区行号 == 提交 `81bc088` 的行号。`internal/conformance/targetlayer.go` 是他人在途改动，**未用于任何结论**。

---

## §A 根因复验

逐条判定（证实 / 证伪 / 未能判定），并附 `文件:行号` 证据。

### A1. v1 的 compose 载体 —— **证实**
`internal/tir/types.go:336-347`：`PageCol` 含 `Format string`（:343）、`Parts []string`（:344）、`Emphasis string`（:345）、`CellExpr string`（:346），上方 `:342` 注释 "Presentation-spec projections (X6)"。与任务书描述一致（任务书写 337-347，实测结构体起始 :337、字段 :343-346）。

### A2. v1 的 compose 投影 —— **证实**
`internal/presentation/spec.go:431-444`（函数 `projectListColumns`，:425）：`if cs.Kind == "compose"` → `page.Columns = append(..., tir.PageCol{Name, Label, Type:"compose", Format, Parts, Emphasis, CellExpr: cellExpr(cs.Format, cs.Parts), Source: …})`（:432-444），随后 `continue`。任务书写 431-442，实测 append 块 :432-444。

### A3. v1 的 compose 校验 —— **证实（两处）**
- 结构校验：`internal/presentation/spec.go:181-188`（`validateColumns`）：`col.Kind == "compose"` 要求 `len(Parts)!=0 && Format!="" && sameStrings(placeholders, Parts)`（:182-185）；非 compose 列不得带 `Parts/Format`（:186-187）。任务书写 175-190，实测 :181-188。
- 交叉校验（页面 vs 实体）：`internal/presentation/spec.go:390-396`（在 `Project` 内）：`col.Kind=="compose"` 时逐 `part` 判 `fields[part]`，未知字段发 `PRES-002`（:392-395）；非 compose 列判 `fields[col.Name]`（:397-399）。
- 该结构校验在 **v1 与 v2 都会跑到**：`LoadFromDir`（:41）在 `:69` 调 `validateStructure`；v1 `runPasses` 于 `compile.go:632` 调用它，v2 `runV2` 于 `compile.go:303` 调用它并把诊断并入 gate（:307-310）。⇒ `format-parts-mismatch` 这类**结构非法**的 PS 在 v2 也会失败。
- ⛔ 但交叉校验（:390-396，compose parts 对实体字段的 PRES-002）在 **v2 无对应物**：`ProjectV2` 只为表单字段发 PRES-002（`spec_v2.go:124-132`），compose 列被整体跳过（见 A4）。

### A4. v2 现状：`ProjectV2` 显式跳过 compose；`tir2.PageCol` 无载体 —— **证实**
- 跳过：`internal/presentation/spec_v2.go:86-89`（`projectListColumnsV2` 循环内 `if cs.Kind == "compose" { continue }`）。任务书写约 `:64-68`/`:85`；实测跳过点 :87-89，`ProjectV2` 入口 :45-63。
- 无载体：`internal/tir2/frontend.go:81-90` 的 `PageCol` 仅 `Name`（:82）/`Label`（:83）/`Type`（:85）/`Emphasis`（:89）。无 `Format`/`Parts`/`CellExpr`。
- 文档化理由：`spec_v2.go:25-27`、`65-71` 明说 compose 需要 `Format/Parts/CellExpr`，tir2 未承载，留在前端 pending。

### A5. v2 的阻塞点假设：`listRowFields` 会因 compose 列名报错 —— **证实（静态）**
`internal/projection/wire/wire.go:385-445` 的 `listRowFields`：
- `:407` 遍历 `page.Columns`；`:408` `f, ok := fields[col.Name]`；未命中则进 `:410-425` 的「`dp.ListKeys` 前缀匹配」分支（`strings.HasPrefix(k, col.Name+"_")`，:415）；
- 无任何前缀命中 ⇒ `:423` 返回 `wire: page %s column %q matches no key the entity %q list row carries`。
- compose 列名（如 `identity`）既非存储字段（`fields` 无 `identity`），也不会有 `identity_*` 前缀键 ⇒ 会命中 `:423` 报错。
- ⚠️ 该分支**当前不可达**，因为 compose 列根本不出现在 `page.Columns` 里（A4）。A5 是「若强行追加则必撞」的静态推断，未在当前树上实跑（⛔ 不当作已观测事实；见 §D）。

### A6. 根因假设（最重要）：v1 不调用 `wire.Wire` —— **证实**

**v2 完整调用序列**（`internal/compile/compile.go:239` `runV2`）：
`Check`(:256) → `BuildInputContract`(:266) → `presentation.LoadFromDir`(:303) → `projection.DeriveV2FromPS`/`DeriveV2`(:313-317) → `lower.Lower`(:322) → `presentation.ProjectV2`(:348-353) → `lower.DeclaredButUnexecuted`(:359) → **`wire.Wire(proj, backend, frontend)`(:366)** → 写产物。

**v1 完整调用序列**（`internal/compile/compile.go:619` `runPasses`）：
`Check`(:620) → `presentation.LoadFromDir`(:632) → `deriveProjection`(:644) → `pass.LowerToTargetPass`(:655) → `presentation.Project`(:666) → 返回（:670/:676）。**函数体 :619-677 通读，无任何 `wire.` 调用。**

**compose 列在两侧各走到哪里、被谁消费**：

| | v1 (`runPasses`) | v2 (`runV2`) |
|---|---|---|
| 结构校验 | `LoadFromDir`→`validateStructure`（spec.go:69/181-188） | 同（compile.go:303→307-310 gate） |
| L2 键集 | `deriveProjection`→`projection.Derive`→`viewConsumptionSet`：compose 列贡献 **`Parts`**、不贡献列名（projection.go:286-291） | `DeriveV2FromPS`→同一 `viewConsumptionSet`（psdriven.go:132,211） |
| 前端列生成 | `pass.LowerToTargetPass` 生成普通列；随后 `presentation.Project`→`projectListColumns` **追加 compose 列**（spec.go:431-444） | `lower.Lower` 只按 L2 窄化生成普通列（frontend.go:67-86）；`ProjectV2` **跳过 compose**（spec_v2.go:87-89） |
| compose parts 交叉校验 | `Project` 发 PRES-002（spec.go:390-396） | **无** |
| 消费 list row 键推导 | **无**（不调 `wire.Wire`） | **`wire.Wire`→`listRowFields`**（wire.go:385-445） |
| 渲染 | `render/pipeline/crud_frontend.go:132` 直接把 `*tir.Page` 交给 `list.vue.jet`，模板渲染 `.CellExpr`（vue/overlays/list.vue.jet:13） | 仅显式 target 请求时渲染（compile.go:247-250）；`ListColumnView` 无 `CellExpr`（context_frontend.go:255-260/579） |

**否定性结论的两种独立复验**（连同命中总数，未截断）：
1. `wire\.Wire` 全仓 grep：非 `_test` 生产代码**仅** `internal/compile/compile.go` 一个文件命中（`grep -rl`，未截断），其中**调用点仅 :366 一处**（另一命中是 :333 的注释）。
2. 逐行通读 `runPasses`（:619-677）全文，无 `wire.` 调用。
3. `import "…/internal/projection/wire"` 的生产代码命中：`internal/compile/compile.go`、`internal/conformance/{derived,scenario,actions,targetruntime}.go`、`internal/render/v2/{context,pipeline,context_frontend*,context_actions}.go`。**`internal/lower` 不在其列，v1 的 `runPasses` 所在文件虽 import wire，但仅用于 `runV2`。**

⇒ **切片 D 必须自己决定 v2 该怎么办**：v1 的 compose 列从未进入任何 list-row 键推导，这是**历史事实（v1 无 wire 阶段）而非设计决策**。

**一处观察（登记，非本报告裁决范围）**：`docs/planning/integrate-sc-mini/00-decisions.md:175-181` 记录管线顺序为 `PS Load → Interaction Expand → DP Derive(L1–L3) → Lower → DP Wire(L4) → Render`，并写明「**PS 不再作为 Lower 之后的 overlay**」；而 R50 的 `ProjectV2` 落在 `lower.Lower` **之后**（compile.go:348，注释自陈 "Mirrors v1's presentation.Project … runs after Lower"）。两者存在张力。切片 D 若考虑把 compose 投影移到 Lower 之前 / 纳入 L2，需先由 owner 澄清 `§8` 这条是否仍有效。**本报告不裁决。**

---

## §B 候选形态全集（裁决核心）

三个形态。每个给出：描述 / 改动面 / 对 v1 等价性的影响 / 对 DP L4 的影响 / 可证伪判据 / 代价。

**v1 等价性的权威判据（原文引用）**：`docs/planning/integrate-sc-mini/00-decisions.md:224`——
> 「v1 等价包括生命周期独立 transition 路由、直接更新状态的拒绝规则、分页 envelope、CEL、关系、权限以及 decimal/money/quantity/address 的存储与响应契约；不得等 S5b 或 Gin 新增任务才处理。」

以及 `…/00-decisions.md:214`——
> 「v1 回归持续阻断；v2 已交付批次同样阻断，未迁移能力显式 pending。」

（`:200` 附近为「golden 和基线协议沿用 sc-mini 的纪律」，是 golden 纪律而非能力等价定义；能力等价的落点在 :214 与 :224。）

---

### 形态 ① 移植 v1 载体 + 扩展 `listRowFields` 按 `Parts` 解析

**描述**：`tir2.PageCol` 增 `Format/Parts/CellExpr`（`Type:"compose"`）；`ProjectV2` 追加 compose 列并补端口 v1 的 compose `Parts` PRES-002 校验；`wire.listRowFields` 在列名未命中存储字段后，**若该列是 compose（`Parts` 非空）则逐个 `add(part)`**；渲染侧（`ListColumnView` + 两个 v2 模板 + 目标 types/type 覆盖）补 `cell_expr` 渲染。

**改动面**（文件:行号 + 量级）：
| 文件 | 位置 | 量级 |
|---|---|---|
| `internal/tir2/frontend.go` | :81-90（PageCol 加 3 字段） | ~4 行 |
| `internal/presentation/spec_v2.go` | :87-89（去跳过）+ 新增 compose 追加分支 + `Parts` 的 PRES-002 | ~25-35 行 |
| `internal/projection/wire/wire.go` | :407-425（listRowFields 加 compose 分支） | ~8-12 行 |
| `internal/lower/lower.go` | :243-247（去掉 `"ps:compose"`） | 1 行 |
| `internal/render/v2/context_frontend.go` | :255-260（加 `CellExpr`）+ :575-580（type 覆盖对 compose 的处理） | ~6 行 |
| `templates/vue.v2/overlays/list.vue.jet` / `vue-cap.v2/overlays/list.vue.jet` | :23 / :19（加 `cell` 渲染） | 各 1 行 |
| `templates/vue.v2/target.v2.yaml`（及 cap 同类） | :40-56（见 §C：type 覆盖） | 0-2 行 |
| 测试名单 | `compile/v2_ir_test.go:102-110`、`conformance/v2_conformance_golden_test.go:183-186` | 各 1 行 |
| golden 重生成 | `S3A3_REGEN_V2IR`（crm）、`R9B1_REGEN_V2CONF`（3 例）、孤儿 golden 手工重建 | 由重生成驱动 |

**对 v1 等价性的影响**：把 v1 已有的 compose 能力（`format/parts/cell_expr/emphasis` + `Parts` 对实体的 PRES-002 + `cell` 渲染）在 v2 落地 ⇒ **关闭 `ps:compose` 缺口**，使 v2 前端不再弱于 v1。直接服务 :224「不得等 S5b 才处理」的等价要求。

**对 DP L4 的影响（`listRowFields`）**：按 `Parts` 派生键**与 v1 自身的 L2 推导同构**——v1 `projection.viewConsumptionSet` 对 compose 列正是「加入 `Parts`、不加列名」（projection.go:286-291），且该函数被 v1 `Derive` 与 v2 `DeriveV2FromPS` **共用**（psdriven.go:132,211）。因此「compose 列按其 `Parts` 派生 row 键」是本仓**唯一与既有 L2 语义自洽**的选择：它让 L4 `row_fields` 恒为「页面实际读到的键」的上确界，与 L2 grants 一致。

**可证伪判据（必须由一次运行证明接通，不接受「应该会通过」）**：
1. `internal/compile/testdata/v2ir/crm/frontend.ir.v2.yaml` 的 list `columns` 出现 `type: compose` 且带 `cell_expr`（当前只有 `name/phone/level`，见 §C）。
2. `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml:14-21` 的 list `columns` 出现 `identity`。
3. `TestV2NarrowsToTheDeclaredKeys`（`presentation_x6_ps_independence_test.go:197-255`）仍绿：其夹具的 compose `parts=[name]` 已被 `name` 覆盖，故 ① 与 ② 下 `list_keys` 不变（`wantList=[id name tier created_at updated_at]`，:205）。
4. `TestWireListRowCrossCheckStillFires`（`wire/list_row_crosscheck_test.go:25-73`）三个子测试仍绿——它是「检查未失效」的活体证明，① 不得把它变成空断言。

**代价**：`listRowFields` 多一条 compose 分支，需在注释里写清「compose 贡献 `Parts` 而非列名」，否则与「列名即键」的既有直觉冲突（一个未来的改动可能把两者又拆开）。改动面最大（跨 tir2/presentation/wire/lower/render/模板/目标 vocab 七处），是**风险最高但语义最正**的一刀。

---

### 形态 ② 移植 v1 载体 + DP 对 compose 列**显式跳过**（保持 wire fail-closed 的替代方案）

**描述**：`tir2.PageCol` 增载体、`ProjectV2` 追加 compose 列、渲染侧补 `cell_expr`（同 ① 的前半）；但 `listRowFields` 对 `Type=="compose"` 的列**直接 `continue`**（既不 `add` 任何键，也不报 `:423` 错误）。

**改动面**：同 ①，但 `internal/projection/wire/wire.go:407-425` 改为「跳过 compose」，量级 ~4-6 行。其余同 ①。

**对 v1 等价性的影响**：渲染面与 v1 对齐（compose 列会显示），但 **DP L4 与 L2 脱节**——见下。

**对 DP L4 的影响 / 代价（这是 ② 的核心代价）**：
- `listRowFields` 的语义是「后端 list row **实际必须携带**的键集」。若 compose 列被跳过，则**当某个 `Part` 不是任何可见列的键时**，`row_fields` 不包含该 `Part` ⇒ 前端 `cell_expr`（如 `row.name + ' · ' + row.tier`）读取一个**响应不保证存在**的键 ⇒ **静默为空**。这正是「一个不报错的错误」。
- v1 之所以不撞此坑，**不是因为它检查了**，而是因为 v1 的 L2 grants（`viewConsumptionSet`，projection.go:286-291）已把 `Parts` 纳入，且 v1 **没有任何 L4 row 键检查**（A6）——即 v1 用「L2 恰好含 parts」*顺带*覆盖了这件事。② 会在「L4 声明」与「L2 grants」之间制造唯一致命的分叉：L2 会含 `Part`，L4 却不会声明它。
- **失去保护的具体位置**：`list_row_crosscheck_test.go:25-73` 的负例都是**普通列**（`secret`/`note`），**不覆盖 compose**；`wire_test.go:213/220` 亦同。② 落地后，没有任何现存负例能证明「compose 的 part 缺失会被拒」——这层保护**当前不存在，② 也不补**。
- ⚠️ **重要边界（防止夸大差异）**：对树内三个 PS-bearing 夹具（x6、crm、`stageNarrowingInput`），compose 的 `Parts` **都恰好是**已声明的可见列（x6: `name,tier`；crm: `name,level`；narrowing: `name`），故 **① 与 ② 在这些夹具上产出相同的产物**。二者的差别**只在「compose part 未被任何列声明」的边界**上暴露，必须**新造夹具**才能证伪。

**可证伪判据（用来把 ① 和 ② 分开，必须实跑）**：构造一个 list 视图，**只**声明一个 compose 列、其 `parts=[a]`，且该页**没有** `a` 的独立列；编译后读 `data.projection.yaml` 的 `wire.views[].row_fields`：**① 含 `a`；② 不含 `a`**。或直接在 `wire_test.go` 喂一个 `Type:"compose", Parts:["a"]` 的 `tir2.PageCol`，断言 ① 通过 / ② 通过且不报错——两者在此输入上的**不同**即是可证伪点。

**代价小结**：② 表面上「更保守」（不发散 `row_fields`），实则**丢掉了「compose 读取的键必须在 row 里」这条本该 fail-closed 的约束**，把 v1 的顺带覆盖变成 v2 的永久空白。

---

### 形态 ③ 不移植（保持 pending，接受 v2 缺 compose 渲染）

**描述**：维持现状。`ps:compose` 永远在前端 pending（`lower.go:243-247` + `v2_ir_test.go:104` + `v2_conformance_golden_test.go:184`），v2 前端 IR 不含 compose 列、不渲染。

**改动面**：0（当前态）。

**对 v1 等价性的影响 —— 构成相对 v1 的回归，回归落在具体产物上**：
- 产物差异（**已存在、可逐字节指出**）：
  - v1 `conformance/extensions/presentation.x6/expected/frontend.ir.yaml:30-40` 的 list `columns` **含** `identity`（`type: compose`、`format: '{name} · {tier}'`、`parts: [name, tier]`、`emphasis: primary`、`cell_expr: row.name + ' · ' + row.tier`）。
  - v2 `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml:14-21` 的 list `columns` **仅** `name`/`tier`，**无 `identity`**。
- 渲染差异：v1 列表模板渲染 compose 单元格（`templates/vue/overlays/list.vue.jet:13` 的 `{{ if .CellExpr }} cell: …`；cap 版 `templates/vue-cap/overlays/list.vue.jet:19` 同）；v2 两个列表模板**只**特殊处理 `address`（`templates/vue.v2/overlays/list.vue.jet:23`、`templates/vue-cap.v2/overlays/list.vue.jet:19`），**无 `CellExpr` 渲染路径**。
- **是否为「静默缺失」**：否。按 `00-decisions.md:214` 的纪律，该缺口被**显式 pending** 登记，并有负向断言防止它消失（`v2_ir_test.go:107-109`「must declare pending」；`:124-126`「backend must not declare」）。⇒ 它是**已登记的回归**，不是静默遗漏。
- ⚠️ **代价落点**：v2 是 CLI 默认管线（`cmd/scc/main.go:79` 用 `PipelineV2`；`compile.go:299` 注释「the one pipeline that is the CLI default」）。因此**默认产出的前端列表页少一个 compose 列**；对带 compose 列的 crm 示例（`examples/crm/presentation.yaml:17-19`），v2 默认产物功能**弱于** v1。

**可证伪判据**：「保持现状」的判据是——`conformance-presentation-x6/frontend.ir.v2.yaml` 的 list `columns` 仍不含 `identity`，且 `Pending` 仍含 `ps:compose`。要证明「③ 何时不再可接受」，需在 **S3d 删 v1 之后** v2 仍满足 :224 的等价清单；届时 :214「未迁移能力显式 pending」不再能豁免 compose。

---

## §C 连带拖拽面（全仓清点，逐条给消费点）

若在 v2 追加 compose 列，连带影响如下。每条给 `文件:行号`；给不出者标「未验证」。

1. **pending 名单（必须同步收缩，否则「显式 pending」变成谎言）**
   - 源头：`internal/lower/lower.go:243-247`——`frontend.Pending = append(..., "ps:compose", "ps:interaction", "ps:overlay")`；`:182-184` 注释说明 `ps:compose` 因 tir2 无载体而 pending。**这是 pending 的唯一生产点**（`grep ps:compose *.go` 的生产命中仅此，其余是测试断言）。
   - 断言 A：`internal/compile/v2_ir_test.go:102-110`（前端必须含 `ps:compose`）；`:120-127`（后端必须不含）。
   - 断言 B：`internal/conformance/v2_conformance_golden_test.go:183-186`（`psPending` 含 `ps:compose`）；`:193-196`（`psFrontendSide` 含之，用于后端负向断言）。
   - ⇒ 追加 compose 后必须从 `lower.go:243-247` 与上述两处**前端正向列表**移除 `ps:compose`；后端负向列表（`v2_ir_test.go:120-127`、`v2_conformance_golden_test.go:193-196`）**保留**（该事实永远是前端侧）。

2. **四类 golden 重生成入口**
   - `S3A3_REGEN_V2IR`：`internal/compile/v2_ir_test.go:40`（迭代 `examples := [crm, led-erp, lookup-demo, quote-to-cash, procurement, led-erp-full]`，:41）。**crm 受影响**（其 PS 有 compose，见 :8）。
   - `R9B1_REGEN_V2CONF`：`internal/conformance/v2_conformance_golden_test.go:44`（样例 `r9b1Samples`，:57-61）。这三例只要 pending 名单收缩就会变化。
   - `R17_REGEN_PS_NARROW`：`internal/lower/ps_narrow_list_columns_golden_test.go:70`。**是否受影响未验证**——该 golden 是 `tir2.Frontend` 的前端列投影，取决于其夹具是否走 `ProjectV2`；见 §D。
   - （额外）`S3A0_REGEN_CONTRACT`：`internal/compile/input_contract_test.go:35`，与 compose 无直接关系，登记备查。
   - **孤儿 golden**：`internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml`。**复核结论：确为「未被任何测试比较」**——
     - `TestV2IRGolden`（`v2_ir_test.go:39-41`）只遍历 6 个 `examples/`，**不含** `conformance-presentation-x6`；
     - runner 的 x6 断言只比较 **backend** 与 **data.projection**：`internal/conformance/runner.go:729`（`runV2Sample(..., v2GoldenPresentationX6)`）→ `:733` `compare("backend.ir.v2.yaml")`、`:782` `compare("data.projection.yaml")`；`:738-746` 注释明说 `x6.frontend_projection` **仍走 v1**（`:747-753` 用 `compile.LowerOnly`），v2 前端 golden 会被判为「green, and empty」并登记为 **GAP-011**。
     - ⚠️ **更正一条既有文档**：`docs/planning/integrate-sc-mini/reports/R48-s3d-deletability.md:167` 称该前端 golden「由 `conformance/runner.go:1182-1187` 断言」——`:1187` 只是**常量** `v2GoldenPresentationX6 = "conformance-presentation-x6"`，其唯一用途在 `:729`，且 `:733/:782` 未比较 frontend 文件。该 golden **确实无门控**（与 `PROGRESS.md:87`、`reports/R53-sliceC-blocks.md:191` 一致）。
     - ⇒ 切片 D 改它能改，但**无任何测试会变红**，只能手工重建，属既有缺口 GAP-011，**不被本刀关闭**。

3. **`internal/compile/capabilities_probe_test.go` —— 不受影响（证实）**
   - 该测试断言的是 **`result.BackendV2.Pending`** 的精确集合（`:90` `got := result.BackendV2.Pending`；`wantProbePending`，:53-69，**无 `ps:*`**）。
   - 注释 `:37-52` 明说 `ps:*` 只挂在 `Frontend.Pending`，后端列表不变；且夹具 `internal/compile/testdata/v2capabilities/` **只有 `business.ir.yaml`（无 `presentation.yaml`）**（`ls` 实测）。⇒ 追加 compose 不改此后端集合。

4. **`conformance/extensions/presentation.x6/**`**
   - input 的 spec **确实声明了 compose 列**：`conformance/extensions/presentation.x6/input/presentation.yaml:13-19`（`name: identity`, `kind: compose`, `parts: [name, tier]`, `format: "{name} · {tier}"`, `emphasis: primary`）。
   - v2 输出里它**当前是「消失」形态**：既不在 `frontend.ir.v2.yaml`（`internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml:14-21` 无 `identity`），也不在 DP（`…/data.projection.yaml:69-72` 的 `row_fields: [id, name, tier]`——compose 的 `Parts` 恰好被两个普通列覆盖，故即使追加也不会改这三个键）。
   - manifest 的 `generated_target` 用例（`manifest.yaml:25-62`）由 runner 自行比对；`x6.frontend_projection` 走 v1（`runner.go:747-753`）。⇒ **切片 D 不改 v1 golden，故 x6 的 v1 断言不变**；v2 侧只有孤儿 golden 与 data.projection（若 parts 未被覆盖）会动。

5. **`internal/render/v2/**` 列表页视图模型**
   - `internal/render/v2/context_frontend.go:255-260`：`ListColumnView{Name, Label, Type, Emphasis}`——**无 `CellExpr`**。
   - `:575-580`：构造点 `ctx.Columns = append(..., ListColumnView{Name, Label, Type, Emphasis})`。
   - ⚠️ **同一循环 `:575-576` 对每列调 `r.Target.TypeOf(c.Type)`**；`TypeOf` 对未声明类型**返回错误**（`internal/render/v2/target.go:536-540`，注释「A missing entry is a build failure, never an empty string」）。而 `templates/vue.v2/target.v2.yaml:40-56` 的 `language.types` **无 `compose` 词条**。⇒ 若原样追加 `Type:"compose"` 的列并渲染 vue.v2，**会在此处构建失败**（除非跳过该列的类型覆盖，或给目标补一个 `compose` 拼写）。**这是 ① 必须一并处理的第二个隐式阻塞点**（第一个是 `listRowFields`）。cap 目标（`templates/vue-cap.v2/target.v2.yaml`）同类，**未逐字核对其 types 段**（见 §D）。

6. **v1 列表模板如何渲染 compose（对照）**
   - v1：`internal/render/pipeline/crud_frontend.go:132` 直接把 `*tir.Page` 作为模板数据传给 `list.vue.jet`（无独立视图模型），故模板里 `.CellExpr` 直接解析到 `tir.PageCol.CellExpr`；`templates/vue/overlays/list.vue.jet:13`（及 cap 版 `templates/vue-cap/overlays/list.vue.jet:19`）用 `{{ if .CellExpr }} cell: (h, {row}) => h('span', {{ .CellExpr }}){{ end }}` 渲染。
   - v2：两个列表模板（`templates/vue.v2/overlays/list.vue.jet:23`、`templates/vue-cap.v2/overlays/list.vue.jet:19`）**只有 `address` 的 `cell`**，**无 `CellExpr` 分支**。⇒ v2 渲染 compose **必须新增模板分支**。
   - **否定性结论的复验**：`grep -E 'CellExpr|cell_expr' templates/**/*.jet` 命中**仅 2 处**（均在 v1：`vue/` 与 `vue-cap/`）；`grep CellExpr|cell_expr *.go` 命中 8 处，**无一在 `internal/render/v2` 或 `internal/tir2`**（命中分布：`tir/types.go:346`、`presentation/spec.go:439`、`presentation/spec_v2.go:26,67`（注释）、`lower/lower.go:184`（注释）、`presentation/spec_test.go:87-88`、`compile/x6_test.go:43-44`）。未截断。

7. **v1 侧阴性**：切片 D **不触碰 v1 路径**（`runPasses` / `presentation.Project` / `internal/tir` / v1 模板），故 v1 golden、`x6.frontend_projection`（runner.go:747-753）、`TestPresentationX6V2ReadsPS` 的 v1 半段（`presentation_x6_ps_independence_test.go:138-154`）**不受影响**。

---

## §D 未验证清单

逐条「未验证 + 需要什么证据才能判」。⛔ 以下均**不是**结论。

1. **A5 的「会撞 `:423`」未实跑**。需要：一次真实的 v2 编译——在 `ProjectV2` 临时追加 compose 列（不改 `listRowFields`），观察 `wire.Wire` 是否返回 `column "identity" matches no key` 错误。当前仅静态推断（证据强度：强，但非观测）。
2. **`R17_REGEN_PS_NARROW` 是否被切片 D 波及**。需要：读 `internal/lower/ps_narrow_list_columns_golden_test.go` 的夹具与断言，确认其输入是否带 `presentation.yaml`、是否经 `ProjectV2`（我未读该 golden 的输入，故不能判）。
3. **`templates/vue-cap.v2/target.v2.yaml` 的 `language.types` 是否同样缺 `compose`**。需要：读该文件 types 段。vue.v2 已核实缺（§C.5）。
4. **v1 渲染是否存在「列类型覆盖」检查**（即须否为 compose 补类型词条）。我未在产品代码检索到 v1 对 list 列做 `TypeOf` 式覆盖（v1 直接传 IR 结构、模板不引用 `.Type`），但**未逐行通读 v1 前端渲染的全部路径**（含 `vue-cap` 专用路径），故只能判「倾向不存在」，不能判「不存在」。
5. **`conformance-presentation-x6/data.projection.yaml` 的 `row_fields` 在①②下是否真不变**。取决于 `name`/`tier` 是否已被普通列覆盖（静态看是），需要一次编译观测确认。
6. **`data.projection.p3_*` 等 v1 正向用例在新形态下是否全绿**。它们是 `pipeline: v1`（`manifest.yaml:249-351`），理论上与 v2 改动无关；未实跑。
7. **形态 ② 的「未被任何可见列声明」边界夹具**是否存在既有例。我未构造、也未搜到此类夹具；判 ①/② 差别**必须新造夹具**（见 §B ② 判据）。
8. **`internal/conformance/targetlayer.go`（兄弟会话在途 `M`）是否与本刀冲突**。按要求未读取其内容做结论；若切片 D 触及 v2 render/target 层，需与兄弟会话对账。

---

*报告结束。结论强度：A1–A6 为「证实」（含两种独立手段的否定性复验）；B 各形态的代价均落在代码事实上、判据均为可运行观测；C 每条「受影响」均附消费点 `文件:行号`；未能判定项集中在 §D。*
