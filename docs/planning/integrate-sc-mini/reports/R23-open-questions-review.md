# R23 —— OPEN-QUESTIONS 四问「二次评审」（独立核实 + 对 R22 的修正）

**性质**：架构评审 + 引用核实 + 与既有评审 R22 的差异比对。**本批零代码**。
**日期**：2026-10-12 · **分支**：`integrate/sc-mini`
**评审对象**：`docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md`（Q1–Q4）
**前置文档**：`reports/R22-open-questions-review.md`（同日，已读，下面标出分歧）

> 说明：本文按 OPEN-QUESTIONS §6 的纪律——**结论强度不得超过证据强度**。凡是「静态阅读核实」的，注明已用 Grep/Read 复验；凡是「倾向/需实测」的，明确标为待探针，不写「必然」。

---

## §0 一句话结论

1. OPEN-QUESTIONS 的全部 `文件:行号` 引用**逐条属实**（与 R22 §1 一致，复验通过）。
2. 🔴 **但 R22 的核心前提有误**：它假设「PS 页面已经流入 `fe.Pages` / `merge.go`」。代码事实是——**PS 当前不生成任何 `PageCap` 或 `APICap`**。
   - `capir.PageCap{}` 字面量只出现在 `crud.go`（×3：`:104/:120/:131`）与 `search.go`（×1：`:175`）；
   - `capir.APICap{}` 只出现在 `crud.go:153` 与 `search.go:161`；
   - `prespec.View`（`internal/prespec/types.go:19-31`）**没有 `api` 字段**；
   - `DeriveV2FromPS`（`internal/projection/psdriven.go`）**只产出 L2 key 集**（ListKeys/GetKeys），不 emit 页面也不 emit API。
   ⇒ **R22 §0「Q2 与 Q4 的答案已存在于代码中」不成立**。Q1–Q4 是「尚无管线的功能」的设计问题，不是「改几行就闭合」的实现问题。
3. 这同时修正 OPEN-QUESTIONS §1.1 的措辞：「`mode` 已挂到页面」只对 **crud 生成的 `PageCap`**（`crud.go:122/133`）+ **wire 层**（`wire.go:552` 的 `isEditForm` 读 `page.Mode`）成立；**PS 的 `mode` 目前只喂给 L2 推导，从不进入页面**。

---

## §1 引用核实（独立复验）

| 文档/评审引用 | 核实结果 |
|---|---|
| `prespec/types.go:16` *"never from this spec"* | ✅ 属实（`:15-16` 同一注释块） |
| `context_frontend.go:314-317` `if p.Kind != "list" { continue }` | ✅ 属实 |
| `context_frontend.go:410` `strings.Contains(p.Path, "/create")` | ✅ 属实 |
| `scc_routes.ts.jet:9-13` 三条字面量路由 | ✅ 属实 |
| `crud.go:104/120/131` 两个 form `PageCap` | ✅ 属实 |
| `crud.go:153` `APICap{Name,Entity,Base}` | ✅ 属实（`capir/types.go:829-833`） |
| `lower.go:227-235` 七条 `ps:*` pending | ✅ 属实 |
| `lowerPage`（`frontend.go:50`）入参为 `capir.PageCap`，来源是 pattern 的 `ec.Pages` | ✅ 属实（见 §2，但**结论与 R22 相反**） |
| `wire.go:235-240` `baseByEntity[api.Entity] = api.Base` 静默覆盖 | ✅ **属实**（R22 R5 复验通过） |
| `merge.go:82-93` API 去重键 = `Name` | ✅ **属实**（R22 R5 复验通过） |

---

## §2 对 R22 的修正（本评审最关键的一点）

R22 把「**页面 lowered 的机制存在**」等同于「**PS 页面用了它**」。两者不等价：

- `lowerPage`（`frontend.go:50`）的入参是 **`capir.PageCap`**，调用方 `lowerFrontend`（`:13-32`）遍历的是 **`ec.Pages`**——即 pattern 产出的 CapIR 页面。
- 全仓 **不存在** `prespec.View → capir.PageCap` 的转换（Grep `PageCap{` 仅命中 crud/search/测试；Grep `prespec.View|ps.Views` 在 `lower/*.go` 零命中）。
- `DeriveV2FromPS` 只写 `proj.Entities[].ListKeys/GetKeys`，不碰页面与 API。

⇒ 推论：

| R22 的说法 | 实际情况 |
|---|---|
| Q4「去重键=Path 的规则已存在于 `merge.go:108-124`」 | 那是 **pattern 间 / 同产物多次 merge** 的规则；**PS 页面当前到不了它**（没有 PS→PageCap 生成器），所以「PS 页冲突已被处理」是**假结论** |
| Q2「哨兵解析点=`lowerPage`（已持有 `ec.APIs`）」 | `lowerPage` 只是把 **crud 生成的 APICap 透传**成 `tir2.API`；**PS 视图没有 `api` 字段可填**，谈不上「哨兵在 lowerPage 解析」 |
| §0「Q2 与 Q4 的答案已存在于代码中」 | **不成立**——管线缺失，答案不在代码里 |

**因此：在动手 Q1–Q4 之前，必须先建「PS→PageCap 生成器」+ 给 `prespec.View` 加 `api` 字段。否则 Q1–Q4 的讨论是空中楼阁。** 这是 R22 漏掉、也是 OPEN-QUESTIONS 自身低估的一步。

---

## §3 Q1 —— `context_frontend.go:410` 改读 `p.Mode`？

**结论：方向对，但 R22 指出的更深——单独改 `:410` 仍丢页，必须连同 `:413` 与 `:314` 一起改。**

### 理由
- `:410` 的 `strings.Contains(p.Path, "/create")` 是 **path 推断**；wire 层早已改用 `page.Mode`（`wire.go:552 isEditForm`），render 层统一到 Mode 是对的（消除第二处推断，符合 OPEN-QUESTIONS §4 第 7 条「改一层必须穷举消费点」）。
- **但根因不止 path 推断**：`:413` 的 `formSeen[p.Entity]` 按**实体**去重。owner 场景的两个 edit 表单（`/customers/:id/edit` 与 `/customers/:id/addressEdit`）**都是 edit**，改读 Mode 后 `:410` 会放过它们，但 `:413` 仍把第二个 `continue` 掉 ⇒ **「判定统一了、页面还是没了」**（R22 原话，确认成立）。
- **正解（与 R22 一致并细化）**：页面身份键 = **`Path`**；每个 form 页一个组件（按 Path 命名），`Mode` 退化为「是否预填读」单义。`:410` 的 path 判断改为 `p.Mode == ModeCreate` 仅用于 create/edit 语义分支，但**组件枚举必须按 Path**，`formSeen` 必须改为 Path 键（或删除）。
- **强前置**：每个 form 页（crud 生成 + PS 声明）都必须**显式带 `Mode`**；render 层遇空 Mode 应**报错**，⛔ 不要复用 L2 的「空=edit」兼容默认（`prespec.EffectiveMode` / `psdriven.go:38-43`）——那是 L2 的兼容选择，用在 render 选择层会变成又一种静默失败。

### 漏掉的风险（新）
`:410` 与 `:314`（`buildFrontendAppContext` 只把 `Kind=="list"` 收进 `ctx.Routes`）**连动**。即使 `:410` 修好，form 页从没进过 `ctx.Routes`，模板仍只展开 list 的三条字面量路由。⇒ **Q1 必须和 Q4 的「Routes 逐页枚举」捆绑实施**。

---

## §4 Q2 —— 「api 公用 ⇒ 简化声明」的形态

**结论：选 B（必填 + 枚举哨兵 `default`），但有个前置 R22 没点明——`prespec.View` 今天没有 `api` 字段，要先加。**

### 理由
- A（推导默认 api 名）要复刻 `resourcePath()` = `pluralize(toSnake(name))`（`crud.go:99`），而它在 `pattern` 包、PS 在 `prespec` 包——**PS 层拿不到 target 的资源命名约定**，与「编译器不认识 target / target 自决」最高原则（记忆 §1）冲突。即便「可推导」也不该沉默推导。
- 选 B 的哨兵 `default` 必须精确定义为「**= 该实体 crud 模式本应生成的 APICap（Name = `resourcePath(entity)`）**」，不是另起一套推导——否则与 `wire.go:258` 的 **WIRE-001**（page.API 解析不到已存在的 APICap 即报错）对不上。

### 漏掉的风险（新）
- **WIRE-001 已经免费提供了「PS 页面只能引用既有端点」这条约束**（`wire.go:258-265`）。所以 Q2 的 `default` 与 Q3 的「专用 api」本质是**同一个 `page.API` 字段的两种取值**，必须一起设计。
- Q2 不能独立于 Q3：若专用 api 由 DP mint，则 `default` 的解析点也跟着变（R22 §3 已提，确认）。

---

## §5 Q3 —— 「专用 api 由 DP 实现」= 补充，还是唯一来源？

**结论：A（补充），强烈反对 B。但 R22 把 A/B 叫「伪二选一」也对——因为无论 A/B，当前都**没有** DP mint APICap 的能力，都得新写。**

### 理由
1. B 把 `APICap` 产出从 `crud.go:153` 迁到 DP，是大改；且 `resourcePath` 含 `pluralize`（业务/目标命名约定），迁到 DP 与「target 自决」原则冲突。
2. `APICap` 只有 crud.go + search.go 两处产出，零 DP 产出；B 要新建+删旧，对默认场景零收益。
3. A 已满足 owner「crud 默认 + DP 额外专用」，且不动 WIRE-001。

### 🔴 必先做的前置修复（R22 R5，本次复验属实）
`wire.go:235-240`：
```go
baseByEntity[api.Entity] = api.Base   // ← 同实体、第二个 APICap（不同 Name）静默覆盖
```
而 `merge.go:82-93` 的 API 去重键是 `Name` ⇒ 第二个「同名不同实」的 APICap 会被 merger **接受**，再到 wire 层被 `baseByEntity` **静默覆盖**（消费点在 `formSources`，`wire.go` 跨实体 selector 查找）。
⇒ **DP 一旦 mint 第二个 APICap，这个 bug 必触发**。在 Q3 落地前，必须先把 `baseByEntity` 改为「按 (entity, 用途) 索引」或「拒绝同实体多 base」并加断言/诊断。

### 子问题「DP 是否已能表达一个页面用专用 api？」
**否。** 需新增：PS 视图 `api: <custom>` → capir 装配阶段为实体 `APIs` 追加 `APICap{Name:custom, Entity, Base:<派生>}`。且专用 api 还得配 `EndpointCap`（crud.go:146-152 产出 actions），否则 `formSources`（`wire.go`）找不到 source ⇒ **表单静默空**。这是真工作量，不在 APICap 结构体本身。

---

## §6 Q4 —— crud 页与 PS 页并存 + 重复声明

**结论：规则「去重键=Path、不同形报冲突 PAT-CONFLICT-001」作为 pattern 间规则已存在（`merge.go:108-124`），但 PS 页当前到不了它。真正要做的是把 PS 页接进同一条合并链。**

### 落地步骤（按依赖）
1. **建 PS→PageCap 生成器**（前置，见 §2）：每个 PS `form`/`list` 视图产出一个 `PageCap`，显式带 `Entity/Kind/Mode/Path/API`。
2. `buildFrontendAppContext`（`:314`）**必须收 form 页**：`Routes` 从「list 专属」改为「逐页枚举」，Route 视图带 `Path + 组件名`（按 Path 命名，而非每实体一个 `EntityForm`）。
3. 模板 `scc_routes.ts.jet` 从「展开 list→3 条字面量」改为「`range over ctx.Routes`，每页一个组件 import」——这才能出现 `/customers/:id/addressEdit`。
4. **模板两份 `.v2` 逐字节相同**（md5 `b4c378…`，本次复验 `vue.v2` 与 `vue-cap.v2`）⇒ 任何改动必须**同步两份**；最好把路由表抽成共享 include 或生成步骤，避免漂移（与记忆 §10 `action_controller.php.jet` 同构风险）。
5. **重复声明**：crud 播种基线页，PS 只加额外页（owner 第三问的「简化」= PS 不必重声明标准 create/edit）。若 PS 声明了 crud 也生成的页 ⇒ 走 `merge.go` 的 Path 去重/冲突；⛔ **不可「后写覆盖前写」**（静默失败，违纪 §4-1/§4-6）。建议结构规避：页面声明与投影视图用不同载体（如顶层 `pages:`），让「重复声明」在结构上不可能。

### 漏掉的风险（新）
- `LandingPath`（`:321`）= `ctx.Routes[0].Path`。Routes 混入 form 页后，LandingPath 选择必须仍按「第一个 `Kind==list`」过滤，否则 app 可能落到 form。
- 一个实体多 form 页时，建议**单个通用 `<EntityForm page="...">`** 组件由页面字段集参数化，而不是 N 个组件——模板改动更小、可扩展到 N 个 form。
- 「简化」的真实含义 = crud 播种、PS 只加额外页，这从结构上把碰撞面降到最低（与 §5 的「补充」一致）。

---

## §7 总体下一步（修正 R22 后的顺序）

| 步 | 内容 | 与 R22 的差异 |
|---|---|---|
| 0 | 🔴 **建 PS→PageCap 生成器 + 给 `prespec.View` 加 `api` 字段 + 每 PS form 页显式 `Mode`** | R22 漏了这步，直接假设管线存在 |
| 1 | 修 `wire.go:235-240` `baseByEntity` 静默覆盖（否则 Q3 一落地就炸） | 与 R22 R5 一致 |
| 2 | `:314` Routes 逐页枚举 + `:410/:413` 按 Path 组件化 + 模板枚举 | 与 R22 一致，细化到 Path 键 |
| 3 | **向 owner 澄清「专用 api 专在哪里」（字段集 vs 仅 Base path）** | 产品语义，代码解决不了；R22 §7 第2步，我同意且视为阻塞 |
| 4 | 探针：隔离副本改上述点，量 11 个 golden 的真实 diff | R22 R7 / 文档 R1，仍未实测 |

---

## §8 结论强度声明

- **已静态核实（非推断）**：PS 不生成页面/API；`prespec.View` 无 `api` 字段；`PageCap` 仅 crud+search 产出；`APICap` 仅 crud+search 产出；`baseByEntity` 静默覆盖；`merge.go` API 去重键=`Name`；`.v2` 模板两份逐字节相同。均经 Grep/Read 复验。
- **倾向/待探针（不写必然）**：改 `:410` 仍丢页（依赖 `:413` 去重）；模板改枚举后 golden diff 量级；专用 api 的 `EndpointCap` 配套是否完整。按纪律标为待探针，建议用隔离 worktree 实测（记忆 §11：禁用 stash+checkout，用 `git worktree add --detach`）。
