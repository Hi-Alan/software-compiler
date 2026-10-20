# DECISION-2026-10-20 — A5：前端谓词与访问器拼写归 target 数据

- 状态：**owner 已授权，随 D-49 落盘生效**（2026-10-20）
- 日期：2026-10-20
- 基线：`28a765b`
- 授权：owner 2026-10-20 消息「好的，按照你的建议，合理派发任务给 subagent 执行」——接受本裁决，并明确 **R-28 不做**。
- 关联：整改台账 [target-genericity-remediation-2026-10-20.md](target-genericity-remediation-2026-10-20.md) §6.3；A1–A4 裁决 [DECISION-2026-10-20-target-genericity-architecture.md](DECISION-2026-10-20-target-genericity-architecture.md)。

> 本文件是 A5 的完整裁决。B3b 已确立「标点归模板」；A5 处理它的下一层：前端**谓词表达式**与**字段访问器**的拼写同样属于 target，而算子的语义闭集属于编译器。

---

## 1. 现状（file:line）

- 十个算子的闭集在 `internal/render/v2/context_frontend_action.go:115`（`frontPredicateOps`）。
- `frontDisabledAtom`（同文件 `:372`）把每个算子直接编译成 JavaScript 字符串：`String(...)`、`Number(...)`、`.includes(...)`、`??`、`===`/`!==`、`!`。
- 访问器 `row.`/`form.` 由 Go 在调用点拼接：`context_frontend_action.go:476`（列表行）、`context_frontend.go:1103/1106`（行更新/删除）、`context_frontend.go:1563`（表单）。
- 本仓 Jet 没有模板内函数（`internal/render/v2/pipeline.go:80-87` 仅 6 个 global），因此「把 JS 拼写搬进 `.jet`」不可行；R-28 提议的通用函数机制被本裁决否决。
- 已有同构范式：`storage.key_cast`（`target.go:206`，占位符 `{expr}`）、`storage.buckets`（`:198`，`{col}`）、`storage.link`（`:217`，`{inner}`/`{outer}`/`{days}`）。加载期校验与「缺键 fail-loud」的模式已在仓库跑通。

## 2. 裁决

1. **语义闭集仍归编译器。** 十个算子（`is_empty`、`is_not_empty`、`equals`、`not_equals`、`is_true`、`is_false`、`one_of`、`ref_is_sentinel`、`greater_than`、`less_than`）与集合外 fail-loud 不变。
2. **`action.predicates`**：target.yaml 新增映射，op → 禁用表达式模板。占位符闭集：
   - `{read}`：字段访问器的完整拼写；
   - `{value}`：单值算子的值。字符串按 JS 边界规则转义且**不带引号**（模板自带单引号），数值为十进制字面量；
   - `{terms}`：`one_of` 的项列表，已转义、已加单引号、以 `, ` 分隔。
3. **`action.accessors`**：target.yaml 新增映射，访问器种类 → 模板，占位符 `{field}`。当前两支：`row`、`form`。
4. **`action.disjunction`**：多个禁用原子的连接方式，`separator`（原子之间）与 `wrap`（占位符 `{terms}`，用于 >1 个原子）。当前值 `" || "` 与 `"({terms})"`。连接运算符同样是 target 拼写，Go 不拼 `||`。
5. **Go 只做四件事**：闭集校验、占位符校验、值准备（转义/数值格式化）、替换。谓词编译器 MUST NOT 再出现 JS 运算符或函数名。
6. **加载期校验**（`LoadTarget`）：
   - predicate 键必须在闭集内；
   - 每条模板必须含 `{read}`；`equals`/`not_equals`/`greater_than`/`less_than` 必须含 `{value}`；`one_of` 必须含 `{terms}`；
   - 模板中出现的 `{...}` 只能是上述三者的子集，其它一律加载失败（防 `{reed}` 静默漏替换）；
   - accessor 值必须含 `{field}`，且不得含其它占位符；
   - `disjunction.wrap` 必须含 `{terms}` 且不得含其它占位符；`disjunction.separator` 不得含占位符。
7. **使用期校验**：应用用到某算子而 target 未声明 → 渲染失败，错误命名 target 与 op；不回退、不借用其它 target 的拼写。访问器同理；多原子而 target 未声明 disjunction 同样失败。
8. **声明范围**：两个前端 target（`templates/vue`、`templates/vue-cap`）声明全部十项、两支访问器与 disjunction；非前端 target 可省略。

## 3. 理由

1. **表达力 / 灵活性**：新增前端方言 = 改数据，不改编译器；这是 A1 之后「换 target 会变吗」判据的直接应用。
2. **结构**：语义闭集与方言拼写分离；Go 只剩校验与替换，边界可用机械测试钉死（生产源码不得出现 JS 拼写）。
3. **能力**：`.includes` 与 `indexOf`、`String()` 与其它强制转换等差异成为 target 的事实，而不是编译器的特例。
4. **不为 R-28 开机制**：通用 Jet 函数 API 把 target 从数据变成代码插件，引入版本、命名冲突与沙箱面；当前唯一具体需求（R-21）已由本裁决以数据满足。

## 4. 可证伪实验

1. 把 vue 的 `one_of` 模板换成 `{read}.indexOf(...)` 变体 ⇒ 生成物只在该表达式处变化，**Go 一字不动**，测试绿。
2. 删除 vue `target.yaml` 的 `equals` 一项，用带 `equals` 谓词的夹具渲染 ⇒ 必须失败并报 `target ... action.predicates entry for "equals"`。
3. 把某模板的 `{read}` 改成 `{reed}` ⇒ `LoadTarget` 必须失败。
4. 保持现有拼写（见 §5 表）⇒ 全部 goldens **零 diff**。

## 5. 规范落点（`spec/10-target-vocabulary.md`）

- §2 表格 `action` 行改为：`` `cel_types`（后端 gate）/ `predicates`、`accessors`（前端谓词与访问器拼写） ``。
- §3 增加两条 coverage 行：`action.predicates` — 使用前端谓词时；`action.accessors` — 使用前端谓词时。
- 新增一节（或 §3 末段）说明：占位符闭集、缺键 fail-loud、语义归编译器 / 拼写归 target。
- `spec/10 §5` 不动。

基准拼写（vue / vue-cap 必须逐字使用，保证零 diff）：

| op | 模板 |
|---|---|
| `is_empty` | `String({read} ?? '') !== ''` |
| `is_not_empty` | `String({read} ?? '') === ''` |
| `equals` | `String({read} ?? '') !== '{value}'` |
| `not_equals` | `String({read} ?? '') === '{value}'` |
| `is_true` | `!{read}` |
| `is_false` | `!!{read}` |
| `one_of` | `![{terms}].includes(String({read} ?? ''))` |
| `ref_is_sentinel` | `Number({read} ?? 0) !== 0` |
| `greater_than` | `!(Number({read}) > {value})` |
| `less_than` | `!(Number({read}) < {value})` |

| accessor | 模板 |
|---|---|
| `row` | `row.{field}` |
| `form` | `form.{field}` |

| disjunction | 值 |
|---|---|
| `separator` | `" || "` |
| `wrap` | `"({terms})"` |

## 6. 影响批次

- **R-21（本批）**：上述落码 + 测试 + 两份 target.yaml + `spec/10` + D-49。
- **R-27**：与 R-21 同一机制缺口，随本批关闭。
- **R-28**：**不做**，登记 by-design（通用 Jet 函数机制）。
- R-23 / B-P-04：不受影响，另行 by-design 收口。

## 7. 重开条件

- 出现非 `receiver.field` 形态的访问器（例如函数调用 `get(row, field)`）⇒ 扩充 accessor 占位符，不开放 Jet 函数。
- 出现需要逐项不同拼写、单个 `{terms}` 无法表达的算子 ⇒ 先出新的词汇设计，再落码。
- 出现第二个前端语言且字符串转义规则与 JS 不同 ⇒ 把转义 helper 从 `js.go` 抽成 target 边界模块，本裁决的算子表不动。
