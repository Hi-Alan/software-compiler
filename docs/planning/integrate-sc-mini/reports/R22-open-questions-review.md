# R22 —— OPEN-QUESTIONS.md 四问评审（含逐条引用核实）

**性质**：架构评审 + 引用核实。**本批零代码**。
**日期**：2026-10-12 · **分支**：`integrate/sc-mini` · **基线 commit**：`fc9c384`
**评审对象**：`docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md`（Q1–Q4）

---

## §0 一句话结论

**Q1 与 Q3 的选项集本身不足以承载需求**（是选项缺失，不是取舍问题）；
**Q2 与 Q4 的答案已存在于代码中**，不必新造。

前提是一个文档未单独提出的上游问题：**「页面」的身份键是什么**。

---

## §1 引用核实结果（先验后答）

OPEN-QUESTIONS.md 引用的 `文件:行号` **逐条核对，全部准确**：

| 文档引用 | 核实 |
|---|---|
| `prespec/types.go:16` 原文 *"pages derived from CapIR/Pattern, never from this spec"* | ✅ 属实（实为 `:15-16`，同一注释块） |
| `context_frontend.go:314-320` `if p.Kind != "list" { continue }` | ✅ 属实（`:314-317`） |
| `context_frontend.go:410` `strings.Contains(p.Path, "/create")` | ✅ 属实 |
| `scc_routes.ts.jet:9-12` 三条字面量路由 | ✅ 属实（实为 `:9-13`） |
| `crud.go:104-140` 两个 `PageCap` | ✅ 属实（`:104` list、`:119-129` create、`:130-140` edit） |
| `crud.go:153-157` `APICap{Name,Entity,Base}` | ✅ 属实（定义在 `capir/types.go:829-833`） |
| `lower.go:227-235` 七条 `ps:*` pending | ✅ 属实 |

⚠️ 与 §6「lead 被推翻 4 次」不同：**本次核查是支持性结论**，未发现引用错误。

---

## §2 Q1 —— `context_frontend.go:410` 是否改读 `p.Mode`？

### 结论：**A 与 B 都不选。选项集缺第三个——改读 `Mode` 仍然丢页。**

### 理由

`EffectiveMode()` 只有 `create | edit` 两个值（`internal/prespec/types.go:37-40`：

```go
const (
	ModeCreate = "create"
	ModeEdit   = "edit"
)
```

owner 的场景是 `customers/:id/edit` 与 `customers/:id/addressEdit` —— **两个都是 edit**。
⇒ 改读 `Mode` 只会让 `:410` 放过它们，而 `:413` 的 `formSeen[p.Entity]` 仍会把第二个 edit 页
`continue` 掉。**A 得到的结果是「判定统一了、页面还是没了」。**

⇒ 正解：**页面身份改为 `Path`**。组件按 path 建（一页一组件），
`Mode` 退化为「该组件是否预填读」这一个语义。

### ⚠️ 附加风险

`:410` 与 `:413` 是**一对**。只改前者会得到「编译成功、产物缺功能」的形态 ——
正是本项目纪律 §4 第 2 条定义的「不报错的错误」。

---

## §3 Q2 —— 「api 公用 ⇒ 简化声明」的形态

### 结论：**选 B（必填 + 枚举哨兵）。否决 A 的理由比文档写的更硬。**

### 理由

文档说 A 的问题是「引入隐式约定」。**更根本的是架构方向错**：
推导默认 api 名必须复刻 `resourcePath()`（= `pluralize(toSnake(name))`，
`internal/pattern/crud.go:99`），而该函数在 `pattern` 包、PS 在 `prespec` 包。
**PS 层拿不到 target 的资源命名约定** —— 这与项目最高原则（业务层不认识 target 词表）冲突。

B 的哨兵值解析点唯一：`lowerPage`（`internal/lower/frontend.go:50`）已持有 `ec.APIs`。

### ⚠️ 附加风险

**Q2 不能独立于 Q3 定形。** 若 `APICap` 改由 DP 产出，哨兵值的解析者就从 `lower` 变成 DP ——
那时 B 的「显式」只是把隐式约定换了个位置。

---

## §4 Q3 —— 「专用 api 由 DP 实现」= 补充，还是唯一来源？

### 结论：**都不是。这是一个伪二选一 —— 先回答「专用 api 专在哪里」。**

### 理由

当前 DP 的读契约是 **per-entity**：`EntityProjection` 的唯一键就是 `Entity`
（`internal/projection/entities.go:65-68`），**没有 per-api 维度**。

| 「专用」的含义 | 结论 |
|---|---|
| 不同的**字段集** | DP 模型缺一个维度 ⇒ **这是新问题**，不是 A/B |
| 只是不同的 **Base path**（同字段同行为） | **不属于 DP**，是资源命名 ⇒ 应在 pattern params 或 target 声明层 |

### 🔴 附加风险（文档未列，阻塞级）

选 A（补充）会撞上 `internal/projection/wire/wire.go:235-240`：

```go
baseByAPI := map[string]string{}
baseByEntity := map[string]string{}
for _, api := range frontend.APIs {
	baseByAPI[api.Name] = api.Base
	baseByEntity[api.Entity] = api.Base     // ← 同实体两条 api 时静默覆盖
}
```

而 `internal/pattern/merge.go:82-93` 的 API 去重键是 **`Name`**（不是 Entity）：

```go
for _, incoming := range src.APIs {
	key := incoming.Name                                   // ← 键是 Name
	if idx, ok := m.apiIndex[key]; ok { ... }
```

⇒ **同实体、不同名的第二个 `APICap` 会被 merger 接受**（键不同），
然后在 wire 层被 `baseByEntity` **静默覆盖**。
`baseByEntity` 的消费点是 `wire.go:463`（`formSources` 的跨实体 selector 查找）。

⚠️ **结论强度声明**：以上为**静态阅读**结论，**未实测**。
按纪律 §4 第 4 条，它是「可能/倾向」，不是「必然」。
（R22-A / 后续批次可构造两 api 夹具实测。）

### ⚠️ 若选 B（唯一来源）

需把 `resourcePath` 推导迁到 DP 层，而 `resourcePath` 含 `pluralize`
（业务命名约定）⇒ **与「编译器不认识 target」原则冲突**，方向存疑。

---

## §5 Q4 —— crud 页与 PS 页并存的规则

### 结论：**这条规则已经在代码里了，⛔ 不要新造。去重键是 `Path`。**

### 理由

`internal/pattern/merge.go:108-124` 的既有 page 合并逻辑：

```go
for _, incoming := range src.Pages {
	key := incoming.Path
	if idx, ok := m.pageIndex[key]; ok {
		current := &m.out.Pages[idx]
		if !samePageShape(*current, incoming) {
			return m.conflict(origin, "pages["+key+"]", *current, incoming, m.pageOwner[key])
		}
		current.ListColumns = appendUnique(current.ListColumns, incoming.ListColumns...)
		current.FormFields = appendUnique(current.FormFields, incoming.FormFields...)
		continue
	}
```

即「**按 `Path` 去重 · 不同形报冲突（`PAT-CONFLICT-001`）· 同形容字段**」。

B1 §D4.3 自己也已指出：PS 页与既有 pattern 页的冲突应归 `PAT-CONFLICT-001`
（`merge.go:568`），**不占 PRES 号位**。⇒ 这是本题唯一零新代码的答案。

### ⚠️ 附加风险

文档把问题表述为「同一页面被声明两次怎么办」。更该问的是**该不该允许它被声明两次**。

若 PS 的「页面声明」与既有的「投影到既有页」共用同一个 `prespec.View` 载体，
就是**一载体两语义** —— 本项目最怕的「同名不同源」。
更干净的做法是给页面声明**单独一段**（如顶层 `pages:`），让 `views:` 保持纯投影语义
⇒「重复声明」在**结构上不可能发生**，而不是靠一条校验去抓它。

---

## §6 本次新发现的风险（OPEN-QUESTIONS §3 的 R1–R4 之外）

| # | 风险 | 依据 | 状态 |
|---|---|---|---|
| **R5** | 🔴 Q3 选 A 时 `baseByEntity` 静默覆盖，两套 api 并存必然触发 | `wire.go:236/239` + `merge.go:83` | **静态阅读，未实测** |
| **R6** | 路由模板有**两份逐字节相同**的副本（`vue.v2` + `vue-cap.v2`）⇒ 一旦有意分叉，传递覆盖失效。与记忆 §10 的 `action_controller.php.jet` 同构 | B1 §D2.5 已给 md5 一致 | 事实 |
| **R7** | Q1/Q4 都依赖 `.Routes` 从「list 专属」改为「逐页枚举」，而该改动的渲染 diff **仍未做探针** | B1 §D6.2 自认「最大风险点，无实测」 | **R22-A 正在测** |

---

## §7 建议的下一步（按顺序）

| 步 | 内容 | 状态 |
|---|---|---|
| 1 | **做探针**：隔离副本里改 `:410/:413` + 路由模板为逐页枚举，量出既有 11 个 golden 的真实 diff | 🔄 **R22-A 在飞** |
| 2 | **向 owner 澄清「专用 api 专在哪里」**（字段集 vs Base path） | ⏳ **需 owner** |
| 3 | Q2 的最终形态推迟到第 2 步之后 | ⏳ 依赖 2 |
| 4 | Q4 若采纳「拆载体」建议，需 owner 裁「页面声明是否另起一段」 | ⏳ 需 owner |

⚠️ **第 2 步是本次评审里唯一无法靠代码解决的问题** —— 它需要 owner 回答一个**产品语义**问题，
而不是架构问题。在它闭合前，Q3 的任何实现选择都可能方向错。
