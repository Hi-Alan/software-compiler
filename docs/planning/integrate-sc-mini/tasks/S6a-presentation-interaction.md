# S6a：Presentation 与 Interaction Pattern（三分法、advisory 层、layout 五种模式、blocks）

- **依赖**：S3c、S5b（`on:` 与 Action Contract）
- **性质**：先修订理论文档（**写完停下等人审**），获批后写代码
- **规模**：L。代码部分分三批：interact → layout → blocks

## 背景

按 §8 决策：

- 呈现侧的跨槽关系分三类：规则绑定类、纯呈现类、归业务层；
- 规则因场景而异时用一条判据裁决：留在 BIR 并限定作用域，还是作为 PS 的 advisory；
- layout 的 5 种模式全部迁移；
- blocks 由 DP 供数；
- 管线顺序改为 `PS Load → Interaction Expand → DP Derive → Lower → DP Wire → Render`。

## 必读

- `../00-decisions.md` §8
- `WT/theory/INTERACTION.md`：尤其是 §2.3 和 §9
- `WT/docs/rfcs/RFC-0011-pattern-presentation-defaults-and-interaction.md`
- `WT/docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md`：X6 中 PS 的接线
- `WT/internal/presentation/spec.go`、`WT/internal/pattern/interaction.go`（`InteractionRule`，要改名）
- `SC/internal/presentation/types.go`、`validate.go`、`view_action.go`
- `SC/patterns/registry/`：interact、layout、related-list，以及 blocks 的条目
- `SC/internal/pass/layout_tree.go`、`SC/internal/layouttree/tree.go`、`block_builders.go`、`related_list.go`、`merge_views.go`
- `SC/docs/layout-showcase.md`、`SC/examples/layout-showcase/`（含 run.sh）
- `SC/templates/vue3/overlays/page_view*.vue.tmpl`

## 阶段 A：修订理论文档

修订 `WT/theory/INTERACTION.md` 的 §2.3 和 §9，必要时同时修订 RFC-0011：

1. 三分法，以及每一类允许的 effect 闭集和条件语言（见 §8）。
2. 规则绑定类：需要服务端执行的形态必须写 `binding: <BIR constraint>`；序关系不可投影（PRES-048）。
3. 场景化规则的判据："如果有人绕过这个页面直接调 API，结果算不算业务错误？"
   - 算：用 BIR 的三种作用域（lifecycle `field_rules`、`writable_by`、constraint `on:`）表达，各给一个例子；
   - 不算：用 advisory 层。advisory 的 4 条限制：只能收紧；不能隐藏 BIR 必填字段；`when` 只能用闭集谓词，且只能引用视图内字段；每条发一条 info 级诊断。
4. layout 与 split-pane 的分工。
5. 改名：`InteractionRule → PatternInteraction`（只是文档术语）。

写完后**停下等人审**。

## 阶段 B：代码

### 批次 1：interact

1. 代码改名：`InteractionRule → PatternInteraction`，全局修改，不改变行为。
2. PS 增加 interact 声明，三类分别校验：
   - 规则绑定类：`binding` 必须指向一个存在的 BIR constraint；
   - 纯呈现类：只能引用视图内的槽位；
   - 归业务层的写法：报错，并提示正确写法（例如 `derived` 应改为 CEL computed）。
3. advisory 层：实现 4 条限制，每条一个负例。
4. 管线顺序：PS Load → Interaction Expand 放在 DP 之前。在 `compile.go` 中调整，并补一个顺序测试。
5. v2 vue 产物：规则绑定类的前端拼写走闭集谓词；advisory 产生的约束在前端生效，服务端不产生对应校验（T0 断言后端 TIR 中没有它）。

### 批次 2：layout

1. 迁移 layout 的 registry 和 Expand：5 种 mode，arrange 支持 stack/row/grid，最大深度 3。
2. 迁移 layout-showcase 样例。它的 run.sh 段落按 T12a 的映射表迁入 T0/T1/T2。
3. v2 vue 模板实现 PageFrame 和各模式。

### 批次 3：blocks

1. stat-bar 和 breakdown-table 只引用 reporting 中的名字，由 L4 供数（依赖 S4）。
2. filter-bar：字段闭集来自 L3。
3. related-list：只声明展示；数据由 PS `includes` 声明进入 DP，默认独立请求。不迁移 sc-mini 的 related_list 自行取数逻辑。

## 不做

- `annotate` Pattern（YAGNI）。
- 新增 interact 的 effect 种类。
- i18n（S6b）。

## 验收

- 阶段 A：修订覆盖 5 点；三类关系各至少给一个正例和一个反例。
- 阶段 B：
  - `rg -n "InteractionRule" WT --type go` 无命中。
  - advisory 的 4 条限制各有一个 `negative_patch` 负例。
  - 有一个场景化规则样例，同时覆盖"算业务错误"（用 constraint `on:`，T2 中服务端返回 422）和"不算业务错误"（advisory，T0 中有 info 诊断，后端 TIR 中没有对应校验）。
  - layout-showcase 编译通过，5 种 mode 的 T0 golden 都存在；嵌套深度为 4 时报错。
  - blocks 的数据路径都来自 L4（`rg` 证明前端模板不自行拼 path）。
  - conformance 全绿。

## 交付物

- 文档修订、代码、`reports/S6a-A.md`、`reports/S6a-B<批次>.md`
