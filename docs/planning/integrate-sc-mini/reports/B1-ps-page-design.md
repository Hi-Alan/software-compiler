# B1 — PS 声明页面（只许引用既有端点）：设计与成本材料

**性质**：设计取证 + 成本估算。**本批零实现代码**——未改任何 `.go` / `.yaml` / `.schema.yaml`
（`git status --short` 见 §0.3）。
**日期**：2026-10-12 · **分支**：`integrate/sc-mini` · **基线 commit**：`8040858`

---

## §0 摘要与关键结论

### 0.1 一句话结论

**PS 声明页面在 v2 管线上不是「加一个字段」——它需要一条「新增页面」的全新产生路径
（`frontend.Pages` 的唯一产生者是 CapIR/Pattern，PS 前后都不参与建页），
**且必须同批改 2 处渲染层硬编码**：组件按实体去重（`context_frontend.go:413`）
与路由表模板字面量（`scc_routes.ts.jet`）——⛔ **不改这两处，需求会被静默丢弃而编译仍然成功**
（这正是本项目「为不存在的载体造检查 ⇒ 闸门空转」的完整形态）。
顺带纠正 lead 的事实 4：`page.Path` 在 v2 渲染层仍有两处活消费。**

### 0.1.1 ⚠️ 三处「每实体恰好两条 form 路由」硬编码（owner 需知的第一信息）

| # | 位置 | 形态 |
|---|---|---|
| 1 | `internal/pattern/crud.go:119-140` | 扩两个 `PageCap`（`/create`、`/:id/edit`） |
| 2 | `internal/render/v2/context_frontend.go:410` + `:413` | 组件去重：`!strings.Contains(p.Path,"/create")` 跳过 + `formSeen[p.Entity]` 跳过 |
| 3 | **`templates/vue.v2/overlays/scc_routes.ts.jet`** + **`vue-cap.v2/overlays/scc_routes.ts.jet`** | ⛔ **模板字面量**，不读 `tir2.Page` 的任何字段 |

⇒ owner 的需求「`customers/1/edit` 与 `customers/1/addressEdit` 是不同的页面」
在这三处都被写死为「不存在」。

### 0.2 ⚠️ 我推翻的 lead 前提（两条，均带自证）

| lead 前提 | 实测 | 依据 |
|---|---|---|
| **事实 4**：R21 后 `tir2.Page.Path` **几乎无消费方**，`path` 不参与任何判定就是装饰字段 | **不成立**。R21 只把 **wire 层**的 create/edit 判定从 `Path` 挪到了 `Mode`；**v2 渲染层的同一判定仍在读 `Path`** | `internal/render/v2/context_frontend.go:410` `if p.Path != "" && !strings.Contains(p.Path, "/create") { continue }` —— 这仍是「在消费者里重新推导生产者已陈述的事实」，正是 R21 在 wire 层删掉的那种反模式 |
| **事实 2**：`prespec.View` 无 `Path` 也无 `API` ⇒ 所以 PS 声明不了页面 | 字段缺失属实，但**推论不足**。真正的障碍不在字段层，在**建页路径层**（见 D2） | 见 §D2 |

### 0.3 工作区洁净性自证

```
$ git status --short
?? .workbuddy/skills/scc-lowcost-regress.zip
?? .workbuddy/skills/scc-lowcost-regress/SKILL.md
?? .workbuddy/skills/scc-lowcost-regress/references/
```
三条均为**本批开始前已存在的未跟踪 skill 目录**（非本 agent 产生）。
⛔ 本批**未新增/未修改任何 `.go` / `.yaml` / `.schema.yaml`**。

---

## §D1 `prespec.View` 要加什么字段？

### D1.0 先厘清一个被混淆的事实

lead 事实 2 的字段缺失属实。但**「PS 不能声明页面」不是字段问题，是建页路径问题**：

- `prespec.View` 加了 `path` + `api` 之后，`LoadFromDir` 能解析它、`validateStructure` 能校验它；
- 但**没有任何代码把这些值写进 `frontend.Pages` 或 `tir.Page`**——因为那两张表都是
  `for … range` 建出来的（`lower/frontend.go:30`、`pass/lower.go:163`），
  而 `presentation.Project` 是 `for i := range frontend.Pages` 的**改写器**（`presentation/spec.go:406`）。
- ⇒ **D1 的字段选择只在 D2 的路径确定之后才有意义。** 两个候选 schema 都假设 D2 落在
  「Lower 之后补页」或「Lower 之前注入 CapIR」之一。

### D1.1 候选 A：`api` 必填 + `path` 必填（两字段都声明）

**字段定义**（`internal/prespec/types.go:19-31` 追加）：

```go
type View struct {
    ID     string `yaml:"id"`
    Entity string `yaml:"entity"`
    Kind   string `yaml:"kind"` // list | form | api
    Mode   string `yaml:"mode,omitempty"`
    // ⛔ 以下两字段仅在「本视图声明一个新页面」时携带；既有视图不带即为
    //    「投影到既有页面」，语义不变（见下方兼容性）。
    Path   string `yaml:"path,omitempty"`
    API    string `yaml:"api,omitempty"`
    Columns  []ColSpec    `yaml:"columns,omitempty"`
    Fields   []string     `yaml:"fields,omitempty"`
    Groups   []FieldGroup `yaml:"groups,omitempty"`
    Blocks   []BlockSpec  `yaml:"blocks,omitempty"`
    Includes []IncludeEntry `yaml:"includes,omitempty"`
}
```

**YAML 示例**：

```yaml
views:
  # 既有形状（不带 path/api）：行为与今天逐字节相同
  - id: customer.list.default
    entity: Customer
    kind: list
    columns: [{name: name, label: 客户名称}]

  # 新形状：声明一个 edit 变体页面
  - id: customer.form.addressEdit
    entity: Customer
    kind: form
    mode: edit
    path: /customers/:id/addressEdit
    api: customers
    groups:
      - id: address
        fields: [street, city, zip]
```

**消费方**：
- `api` → `wire.go:258` `baseByAPI[page.API]` 查找。**已有等价物 WIRE-001**（`wire.go:260-263`）：
  未命中报 WIRE-001 + `continue`，不崩。
- `path` → `wire.go:268` `ViewID: page.Path`（即 **wire 契约视图的键就是 path**），
  以及渲染层 `context_frontend.go:537` `wireViewByID(r.Wire, p.Path)` 的反查。
  ⇒ **`path` 一旦进入 `tir2.Page`，立刻成为一个 join key，不存在「装饰字段」问题。**

**优缺点**：
- ✅ 满足 owner 的原话（`customers/1/edit` 与 `customers/1/addressEdit` 是不同的页面）。
- ✅ `path` 有真实消费方（wire ViewID + 渲染层反查），**不违反「不造装饰字段」铁律**。
- ✅ 「只许引用既有端点」**自动成立**：`api` 未命中即 WIRE-001，**不需要新校验**。
- ⚠️ **零向后兼容负担**：既有 3 个 PS fixture 全不带 `path`/`api`，`KnownFields(true)`
  的解码器（`presentation/spec.go:52`）不因新增可选字段而失败，语义按「投影到既有页面」解释。
- ⚠️ `path` 一旦可声明，就多一条 `duplicate path` 的可能 ⇒ 需一条去重校验（见 D3）。

### D1.2 候选 B：只声明 `api`，`path` 由编译器派生

**字段定义**：`View` 只加 `API string`，`path` 不出现在 PS 上。

**YAML 示例**：

```yaml
  - id: customer.form.addressEdit
    entity: Customer
    kind: form
    mode: edit
    api: customers
    # 无 path：编译器按 <entity>/<id>/<id 后缀> 派生
```

**消费方**：`api` 同 A。`path` 由编译器按约定生成。

**优缺点**：
- ✅ 字段最少，声明面最小。
- 🔴 **不满足 owner 原话**：`addressEdit` 的路由形状无法表达——除非再引入第二个
  「路由后缀」字段，那等于把 `path` 拆成两个装饰性字段，更差。
- 🔴 `path` 由编译器派生 ⇒ **多页面身份这件事根本没被表达**，只是「再造一个 form 页」，
  而 R21 的 `Mode` 已经承担了这个职责 ⇒ **与 `Mode` 重复**。
- ⛔ **我的判断：候选 B 应被否**。它在语义上是 `Mode` 的同义反复（都是「哪个 form」），
  却不给路由命名权，无法满足 owner 的原话。

### D1.3 ⚠️ 关于「装饰字段」的明确表态

- **`path` 不是装饰字段**（推翻 lead 事实 4 的直接后果）。依据：
  `wire.go:268` 把它设为 `ViewShape.ViewID`，`context_frontend.go:537` 与 `:570`
  拿它反查 wire 契约。⇒ **加 `path` 就有消费方。**
- **`api` 不是装饰字段**：`wire.go:258` 是它的活读点，且 miss 已有 WIRE-001。
- ⚠️ 但有一个**真正会变成装饰字段的候选**：`View.Path` 在**候选 A 的 v1 分支**上会没有消费方
  ——因为 v1 的 `tir.Page` 侧 `presentation.Project` 不建页（`spec.go:406` 只 `for i := range`）。
  ⇒ **若选候选 A，必须只接 v2（tir2），否则 `path` 在 v1 上就是纯装饰。**

### D1.4 D1 推荐（一句话）

**推荐候选 A（`path` + `api` 双字段，均可选、均 omitempty），且只接 v2；
候选 B 否决（与 `Mode` 语义重复且无法表达路由名）。**

---

## §D2 ⚠️ 页面如何被挂进现有的 `frontend.Pages`？（**决定改动量级**）

### D2.1 结论：**当前没有任何「新增页面」的路径——必须新增。这是 D2 的答案。**

**核实方式（三段，两段复审）**：

**① 建页点的全部位置**（穷举 `frontend.Pages = append`）：

```
internal/lower/frontend.go:30   frontend.Pages = append(frontend.Pages, l.lowerPage(ec, in, page, l.authz[ec.Entity]))
internal/pattern/merge.go:123   m.out.Pages = append(m.out.Pages, incoming)        ← CapIR 侧聚合
internal/pass/lower.go:163      frontend.Pages = append(frontend.Pages, projectPage(...))  ← v1
```
（检索用 Grep 工具 `pattern = frontend\.Pages\s*=|\.Pages = append`，`glob=*.go`。
**自证**：同一检索在 `internal/lower` 下额外命中 `frontend.go:157` 的
`frontend.Pending = pendingList(...)`，说明模式确实在扫这一族语句，不是空匹配；
且 `/usr/bin/grep -c` 的 `^    - kind:` 计数与 Go+yaml 解析器的页数逐文件一致，见 §D6.1。）

⇒ **三处全部以 `capir.PageCap` 为输入**，PS 不在任何一条上。

**② 「检索手段本身有效」复审**：
`lowerFrontend`（`internal/lower/frontend.go:13-32`）的循环体是
`for _, page := range ec.Pages { … lowerPage(…) }`——即**页数 ≡ CapIR PageCap 数**，
PS 无插入点。再核 `Lower`（`internal/lower/lower.go:81`）的签名：
`func Lower(cap *capir.Document, proj *projection.Projection)`——
⛔ **`Lower` 根本没有 `spec` 参数**，`lower` 包也**不 import `prespec`**
（`/usr/bin/grep -n prespec internal/lower/*.go` 只命中 `lower.go` 的注释文本，0 处 import）。
⇒ PS 到 `lower` 之间**连管道都不存在**。

**③ 既有改写器的形状**：
`presentation.Project(frontend *tir.FrontendIR, spec *Spec)`
（`internal/presentation/spec.go:341`）：
- 入参是 **v1 的 `tir.FrontendIR`**，不是 v2 的 `tir2.Frontend`；
- 唯一调用点是 `compile.go:639`，在 **`runPasses`（v1 路径）**内；
  `runV2`（`compile.go:239-502`）**从不调用它**。
- 函数体末尾 `for i := range frontend.Pages`（`spec.go:406`）**只改写已存在的页**，
  `findView`（`spec.go:486-493`）按 `(entity, kind)` 返回**第一个匹配**——
  ⇒ 即便填了 PS 字段，也是「改写既有页」，不是「新增页」。

### D2.2 🔴 落点分析：三条可选路径及其代价

| 路径 | 落点 | 改动面 | 阻塞点 |
|---|---|---|---|
| **① `Project` 内新增页** | `presentation/spec.go` 加一个 `ProjectV2(fe *tir2.Frontend, spec *Spec)` | 需新增 v2 版 Project + **复制 `projectListColumns`/`projectForm`**（v1 读 `tir.Page`，v2 读 `tir2.Page`，字段集不同：v1 `PageCol` 有 `Format/Parts/Emphasis/CellExpr`，v2 `PageCol` **只有 `Name/Label/Type`**，见 `tir2/frontend.go:61-66`） | ⛔ 需**新增一个 `presentation` → `tir2` 的依赖**，而 `presentation` 现在只依赖 `tir`(v1)。且 v2 的 7 条 `ps:*` pending（`lower.go:226-234`）会**被这个改动证伪**，必须逐条重裁 |
| **② `lowerPage` 侧** | `internal/lower/frontend.go` 让 `lowerFrontend` 额外遍历 PS | 需给 `Lower` 加 `spec *prespec.Spec` 参数（改签名，**所有调用点都要改**：`compile.go:322` + 测试若干） | ⛔ 但 `prespec` **已在 `lower` 的传递依赖里**（`go list -deps ./internal/lower` 含 `internal/prespec`，经 `projection` 引入），且 `prespec` **不带任何 IR 依赖**（`types.go` 只 import yaml tag，无 import 块）⇒ **依赖边界不破** |
| **③ CapIR 侧** | `pass.ExpandPass` 之后把 PS 页注入 `cap.Entities[i].Pages` | 需在 `runV2` 的 `Check` 与 `lower.Lower` 之间插一步 | 🔴 **会撞 `pattern.merge.go:637` 的 `PAT-INV-001` 校验**：`page.Path == "" \|\| page.Entity != entity` 必报错；且 `merge.go:109` 以 `key := incoming.Path` 做页面合并键 ⇒ **注入的页必须在 merger 之后**，否则语义不清 |

### D2.3 D2 的推荐落点

**推荐 ②（`lower` 侧，扩 `Lower` 签名）**，理由：

1. **`prespec` 已在 `lower` 的依赖闭包里**（`go list -deps` 实测），**不破 S3a 约束 3 的架构门**。
2. `lowerPage`（`lower/frontend.go:50`）是**唯一已经把 PS 需要的全部上游事实拿在手里**的地方
   （`capir.EntityInput` 给字段类型、`authz` 给裁剪集、`ec` 给 lifecycle）——
   PS 声明的新页要填 `tir2.PageField{Type, Required, Readonly, Values, Selector}`，
   **这些只能从 `in` + `authz` 拿**，别的层拿不到。
3. 路径 ① 要**重写** `projectListColumns`/`projectForm` 且丢失 7 条 pending 的诚实性；
   路径 ③ 要绕过 `PAT-INV-001` 校验并给 merger 加特例。

⚠️ **但必须如实指出**：`lower` **不能**反过来说「PS 声明了页面就由 PS 决定页面字段」——
因为 `Lower` 目前**不接收 `spec`**，改签名是**跨包的公开 API 变更**。
✅ **已实测：调用点只有 1 处**（`compile.go:322`，见 D5.1），
且 `internal/lower/*_test.go` **0 处**调 `Lower` ⇒ **签名变更的实际波及面很小**，
⛔ **不是**我在初稿里担心的「波及全部测试」。

### D2.4 🔴 一个必须先解决的前置冲突（否则方案无法编译）

`render/v2/context_frontend.go:410`：

```go
case "form":
    // One form component per entity, built from the create page (the v1 recipe)
    if p.Path != "" && !strings.Contains(p.Path, "/create") {
        continue                                    // ← edit 页在这里被跳过
    }
    if formSeen[p.Entity] {
        continue                                    // ← 同实体的第二个 form 页也在这里被跳过
    }
```

**⇒ `formSeen[p.Entity]`（`:413-416`）是一道「一个实体只渲染一个 form 组件」的闸门。**
PS 若声明第二个 edit form（如 `addressEdit`），它在这两处都会被 `continue` 掉——
**不是渲染错，是根本不渲染**。
⇒ **该处必须改成「按 path 建组件」而不是「按 entity 建组件」**，
否则 D2 的整个需求在渲染层被静默丢弃（**正是本项目已踩过的「闸门空转」的同构形态**）。

⚠️ 同理 `context_frontend.go:132-135` 的注释也写着
*"The v2 frontend IR has a create and an edit form page per entity with identical field sets;
the form context is built once per entity from the create page"*——
**这条注释本身声明了「同实体两 form 页字段集相同」的前提**，而 owner 的需求正是要打破它。
⇒ **这是一条必须显式改掉的设计假设，不是顺手能带过的。**

### D2.5 🔴🔴 第三处硬编码：路由表本身写死了「每实体两条 form 路由」

`templates/vue.v2/overlays/scc_routes.ts.jet`（全文）：

```jinja
{{- range .Routes }}
  { path: '{{ .Path }}', component: {{ .Entity }}List },
  { path: '{{ .Path }}/create', component: {{ .Entity }}Form },
  { path: '{{ .Path }}/:id/edit', component: {{ .Entity }}Form },
{{- end }}
```

而 `.Routes` 的构造是 **list 页专属**（`context_frontend.go:314-318`）：

```go
for _, p := range fe.Pages {
    if p.Kind != "list" { continue }
    ctx.Routes = append(ctx.Routes, FrontRouteView{Entity: p.Entity, Path: p.Path})
}
```

⇒ **「每实体恰好 create + edit 两条 form 路由」这个事实被写在三个地方**：
1. `pattern/crud.go:119-140`（扩两个 `PageCap`）；
2. `render/v2/context_frontend.go:410+413`（组件去重）；
3. **`templates/vue.v2/overlays/scc_routes.ts.jet`（路由表字面量）**。

⚠️ **第 3 处是最硬的**：它是**模板字面量**，⛔ 不读 `tir2.Page` 的任何字段。
⇒ 即使 PS 声明的 `addressEdit` 页成功进了 `frontend.Pages`，
**生成的 Vue 路由表里也不会有它**——组件被 `:410/:413` 丢掉，路由被模板丢掉。
⇒ **这正是「为不存在的载体造检查 ⇒ 闸门空转」的完整形态**：
若只做 D1/D3 而不改模板，**所有新校验都不会被触发**，且编译**成功**。

⇒ **D2.5 必须与 D2.4 一并纳入同一批。模板范围已穷举**：

```
$ ls -d templates/*.v2
gin.v2  laravel.v2  laravel-cap.v2  vue.v2  vue-cap.v2

$ /usr/bin/grep -rln ":id/edit" templates/
templates/vue.v2/overlays/scc_routes.ts.jet      ← v2
templates/vue-cap.v2/overlays/scc_routes.ts.jet  ← v2
templates/vue/overlays/scc_routes.ts.jet         ← v1（不在本批范围）
templates/vue-cap/overlays/scc_routes.ts.jet     ← v1（不在本批范围）

$ diff templates/vue.v2/overlays/scc_routes.ts.jet templates/vue-cap.v2/overlays/scc_routes.ts.jet
（无差异 — 两个 v2 前端目标的路由模板逐字节相同）
```

⇒ **v2 侧恰好 2 个 `.jet` 需同改**（`vue.v2` + `vue-cap.v2`），内容一致 ⇒ 改一次复制即可。
⚠️ `laravel.v2` / `gin.v2` / `laravel-cap.v2` 是**后端**目标，⛔ 不涉及前端路由表
（自证：`find templates -path "*.v2*" -name "*routes*"` 命中它们的是 `routes.go.jet` /
`skeleton/routes`，均为**后端**路由，见下）。

⚠️ **仍需注意**：`laravel.v2/skeleton/routes` 与 `gin.v2/overlays/routes.go.jet`
是**后端 HTTP 路由**，它们服务的是 `EndpointCap`（端点）而非页面
⇒ 本批「PS 只声明页面、不生成端点」（owner 裁）的形状下，**后端模板不动**。

---

## §D3 校验清单：哪些**已有等价物**（⛔ 不要造），哪些**真缺**

| 候选校验 | 状态 | 依据 |
|---|---|---|
| **PS 页面的 `api` 必须命中 `frontend.APIs`** | ✅ **已有等价物 — ⛔ 不要造** | `wire.go:258-266`：miss ⇒ WIRE-001 + `continue`。注释明写这是 *"a declarable input state — WIRE-001, not a crash"* |
| **PS 页面的 `entity` 必须在 CapIR 里** | ⚠️ **部分已有，但不在 v2** | v1 有 `presentation/spec.go:381` 的 `PRES-002`（`references unknown %s view for entity`）；⚠️ **v2 的 `runV2` 从不调 `Project`** ⇒ v2 上 PS 的 entity 无引用校验 |
| **PS 页面字段必须在实体上存在** | ✅ **已有等价物（另一码）** | v2 侧：`PRES-PROJ-002`（`projection.go:207` "consumes field %q not declared on entity %q"）。v1 侧另有 `PRES-002`。⛔ **不要为新字段再造一条** |
| **PS `path` 与既有页 `path` 重复** | 🔴 **真缺** | 全仓无 `path` 唯一性校验。`merge.go:109` 的 `key := incoming.Path` 只在 **pattern merger 内部**按 path 合并，**PS 侧无对应物** |
| **PS 页面 `mode` 与 `kind` 相容** | ✅ **已有等价物** | `spec.go:113-115`（list/api 禁 mode）、`:139-144`（form 必 mode 且值域 create\|edit）、schema `allOf` 三段条件（`presentation.spec.schema.yaml:158-231`） |
| **PS 页面 `path` 不得与 `/api` 前缀空间冲突** | ⚠️ **可能已有（以另一种形式）** | 页面 path 形态是 `/customers/...`，端点 base 是 `/api/customers`（`crud.go:156`），两者**不同命名空间** ⇒ **不需要新校验**，但也**不应假造一条** |
| **PS 页面 `path` 必须形如 `/x/:id/edit`** | 🔴 **不要造** | ⛔ 这正是 lead 事实 1 警告的**重复闸门**的反面：形态由 `Mode` 决定（`mode: edit` ⇒ `:id/edit`，`mode: create` ⇒ `/create`），**编译器可派生，无需作者声明** |

### D3 的净新增校验数

**只建议新增 1 条**：`PS 声明的 path 在本实体内唯一`（或全局唯一，取决于落点）。
其余全部已有等价物或应当避免。

---

## §D4 诊断码号位建议（⛔ 只建议，**不改 `codes.go`**）

### D4.1 现有号段分配实测（`internal/diagnostic/codes.go`）

| 号段 | 语义族 | 状态 |
|---|---|---|
| `PRES-001..003` | PS 结构 / 引用 / app 绑定 | Active |
| `PRES-033..047`、`PRES-061..069` | S7a analytics | 混合（Active + Reserved） |
| `PRES-PROJ-001..008` | DP 层投影 | 001/002/003/004/008 Active；005/006/007 Reserved |
| `WIRE-001`、`WIRE-007`、`WIRE-014` | wire 契约 | 001/007 Active，014 Reserved |
| `KERN-001..017` | Kernel | Active |

### D4.2 建议（**仅一条**，附 raise 点）

**建议 `PRES-004`** —— *a PS-declared page path duplicates another page path on the same entity*

- **为什么是 004**：`PRES-001/002/003` 已占，`PRES-004` 是该段**下一个自由号**
  （`PRES-033..047` 属 analytics 族，语义不同族，⛔ 不借用）。
- **raise 点**：`internal/presentation/spec.go` 的 `validateStructure`（`:73`）内，
  在 `seen[view.ID]` 那一段（`:94-97`）之后加一个 `seenPath[view.Path]` 判定。
  ⚠️ **前提**：只在 D1 选定候选 A 且 `path` 被声明时才有 raise 点；
  **不选候选 A ⇒ 这条码无 raise 点 ⇒ 按本项目纪律不得建议它。**
- **Severity**：`SeverityError`（与同段 001/002/003 一致；重复 id 已是 Error，见 `:94-96`）。

### D4.3 ⛔ 明确不建议的码

- ⛔ **不建议** `PRES-005`：若实现路径选 D2.3 ②（`lower` 侧建页），
  「页面 path 与既有 pattern 页冲突」应归 **`PAT-CONFLICT-001`**（`merge.go:568` 已在用，
  语义正是「两个来源声明同一能力且不一致」）⇒ **归 PAT 段，不占 PRES 号**。
- ⛔ **不建议**任何「path ↔ 端点 base 匹配」码：⛔ **那就是 lead 事实 1 明确点名的重复闸门**。

---

## §D5 改动文件清单 + 成本估算

### D5.1 ⛔ 速率声明

**本报告不提供速率（行/小时）。** 本项目已两次抓到 agent 虚构估算
（MEMORY「⛔ 不要虚构成本/速率」）。下表按 **「改几个文件 / 几处逻辑」** 描述，
**耗时需 owner 提供的速率基线**（建议基线命令见下）。

⚠️ **但调用点规模这一项本批实测到了**（此前列为「需 owner 提供 grep 命中数」，已补）：

```
$ /usr/bin/grep -rn "lower\.Lower(\|= Lower(" --include="*.go" .
./internal/compile/compile.go:322:	backend, frontend, err := lower.Lower(check.Capability, proj)
（命中 1 处）

$ /usr/bin/grep -rn "Lower(" internal/lower/*_test.go
（0 处 — lower 包自己的测试从不调 Lower，只调 lowerPage 等内部函数）
```
⇒ **`Lower` 签名变更只波及 1 个调用点**，⛔ **不是**我先前担心的「波及全部测试」。

### D5.2 若采纳「D1 候选 A + D2.3 ②（lower 侧）」的文件清单

| # | 文件 | 改什么 | 规模（处，非行） |
|---|---|---|---|
| 1 | `internal/prespec/types.go` | `View` 加 `Path`、`API` 两字段 + 语义注释 | 1 处 |
| 2 | `schemas/presentation.spec.schema.yaml` | `views.items.properties` 加两属性 + `allOf` 条件（path/api 仅 form 可带？或两者皆可 — **需 owner 裁**） | 2–3 处 |
| 3 | `internal/presentation/spec.go` | ① `validateStructure` 加 path 去重（`:73` 起）；② path/api 形态检查 | 2 处 |
| 4 | `internal/lower/frontend.go` | `lowerFrontend`（`:13`）增遍历 PS 页；`lowerPage`（`:50`）接受 PS 声明的字段集与 mode/path/api | 2 处 |
| 5 | `internal/lower/lower.go` | `Lower` 签名（`:81`）加 `spec *prespec.Spec`；新增 import | 2 处 |
| 6 | `internal/compile/compile.go` | `runV2` 的 `lower.Lower` 调用（`:322`）传 spec | 1 处 |
| 7 | ~~全部 `lower.Lower(` 调用点（**含测试**）~~ | **实测仅 1 处**：`compile.go:322` | **1 处**（已实测，见 D5.1） |
| 8 | `internal/render/v2/context_frontend.go` | 删 `:410` 的 `strings.Contains(p.Path,"/create")` 判定改读 `Mode`；把 `:413` `formSeen[p.Entity]` 改为按 path 建组件 | 2 处（**必改**，见 D2.4） |
| 8b | `templates/vue.v2/overlays/scc_routes.ts.jet` + `templates/vue-cap.v2/overlays/scc_routes.ts.jet` | 路由表从「每实体硬编码 create+edit 两条」改为遍历页面 | **2 文件**（**必改**，见 D2.5；两文件逐字节相同） |
| 9 | `internal/render/v2/context_frontend.go:132-135` | 注释里「同实体两 form 页字段集相同」的假设作废 | 1 处注释 |
| 10 | `internal/lower/lower.go:226-234` | 7 条 `ps:*` pending 需逐条重裁（页面声明落地会让 `ps:overlay` 等不再诚实） | ⛔ **owner 逐条裁，agent 不得代裁** |
| 11 | `internal/diagnostic/codes.go` | 注册 `PRES-004`（**与实现同批**，⛔ 不得先注册） | 1 处 |
| 12 | `conformance/extensions/presentation.x6/manifest.yaml` | 新增 D7 用例 | 2–3 条 |
| 13 | 测试：`internal/presentation/spec_test.go`、新建 v2 页面声明测试 | — | ⛔ 未估算 |

**合计**：**12–15 个文件 + 1 个调用点**，其中 **#8 与 #8b 是必改项**
（不改则需求在渲染层被静默丢弃，且**编译仍然成功**）。

---

## §D6 对既有产物的回归影响预估

### D6.1 既有产物规模实测（**自证**）

**方法**：先用 `/usr/bin/grep -cE "^    - kind: (list|form)"` 数每文件的页数，
再用**独立手段**（临时 Go 程序 + `gopkg.in/yaml.v3` 真正解析 `pages` 数组并按
`(kind, mode, derives)` 聚合）复核。

⚠️ **第一次尝试返回 0 条**——`filepath.Glob("internal/**/...")` 的 `**` 在 Go 里**不递归**，
这正是本项目记录过的「扫描器静默返回 0 条」。**换自写 `os.ReadDir` 递归后**：

```
FILES 11  TOTAL_PAGES 156
  kind=form mode="create" derives=false   50
  kind=form mode="create" derives=true     2
  kind=form mode="edit"   derives=false   50
  kind=form mode="edit"   derives=true     2
  kind=list mode=""        derives=false  52
```

⚠️ **⚠️ 注意两种数法不一致，且 YAML 解析器是对的**：`grep` 数出 `led-erp-full=37 / led-erp=31`，
YAML 解析器数出 `39 / 33`。
**原因**：`led-erp*` 有**带 `derives` 的页**，其 `kind:` 行**不以 `- ` 开头**
（lead 提示的「带 `derives` 的页 `kind:` 行无短横」陷阱，实测坐实）。
⇒ **156 是可信值，152 是漏计值。**

| 口径 | 数量 |
|---|---|
| v2 frontend golden 文件数 | **11**（全部在 `internal/**`，`output/` 下 0 个） |
| 总页数 | **156**（list 52 + form 104） |
| 其中 **form 页** | **104**（create 52 + edit 52，**完全对称**） |
| PS 声明页面机制落地后**新增**的页 | **0**（无 PS 声明新页的输入，新增即 0） |

### D6.2 回归影响：分三类

**类 1 — 既有 11 个 golden 的 frontend IR：预期 0 变化**（但**不是零风险**）
- 机制：PS 的 `path`/`api` 是 `omitempty`，既有 3 个 PS fixture
  （`conformance/extensions/presentation.x6/input/presentation.yaml`、
  `examples/crm/presentation.yaml`、`internal/lower/testdata/ps-narrow-list-columns/input/presentation.yaml`）
  全不带这两个字段 ⇒ **按「投影到既有页面」解释 ⇒ 零字节变化**。
- ⚠️ **但**：若 #8 把 `formSeen[p.Entity]` 改成「按 path 建组件」，
  **form 页会从 1 个组件变成 2 个组件（create + edit 各一）** ⇒
  **⚠️ 这是我判断的**最大回归风险点**，会改 frontend 渲染产物**而非仅 IR**。
- ⚠️ **同样的风险在 #8b 更大**：路由模板一旦改成「遍历页面」，
  **既有 11 个输入的路由表也会变**（从每实体 3 条固定 → 遍历出同样的 3 条，**但写法/顺序可能不同**）
  ⇒ **必然需要重新生成前端渲染 golden**。
  ⚠️ **本批无法给出「变几行」**——⛔ 未做探针，见 §8。
  ⇒ **可给出的机制说明**：若模板改成遍历 `fe.Pages` 中的 form 页，
  且既有 11 个输入的 form 页**仍是每实体 2 条**（create + edit），
  则**路由集合在语义上等价**，变化只可能来自写法与顺序；
  ⚠️ **「等价」是我的静态推演，不是实测**。

**类 2 — `data.projection.yaml`（v2）：预期 0 变化**
- `DeriveV2FromPS`（`psdriven.go:85`）遍历 `ps.Views` 做**并集**授予（`:116`、`:203`），
  **新增字段不进入 `viewConsumptionSet` 的任何分支**（`projection.go:278-296` 只读
  `Kind` / `EffectiveFormFields` / `Columns`）⇒ **零变化**。

**类 3 — diagnostics：预期 0 新码**
- 既有 3 个 PS fixture 不带 `path` ⇒ `PRES-004` 的 raise 条件永不成立 ⇒ 无新诊断。
- ⚠️ **未执行数声明**：本批**未运行任何测试**（⛔ 零实现代码，无可测之物）。
  上述「预期 0」全部是**静态代码路径推演**，⛔ **不是实测结论**。

### D6.3 与 R21 的对比

R21（`308a7e1`）改了 7 个文件、**每个 form 页多一行 `mode:`**。
本批若采纳推荐路径，**既有 11 个 golden / 156 个页中，
frontend IR 预期 0 页需要重新生成**（前提：`path`/`api` 为 omitempty）。
⚠️ **但前端渲染 golden 预计会变**（#8/#8b）——**变多少本批给不出**，⛔ 未做探针。

---

## §D7 `kind: api` 的 conformance 用例方案（事实 5 的补救）

### D7.1 事实核实（含两段复审）

**① 确认「确实没有」**：
```
$ /usr/bin/grep -rn "kind: api" conformance examples testdata patterns schemas templates corpus baselines
（无输出，exit=1）
$ /usr/bin/grep -rn 'kind: "api"' .
（无输出）
```
⇒ 排除 `docs/` 与 `.workbuddy/`（那里只有**报告文字**，非夹具）后，
**任何输入/夹具目录中零实例**，与 lead 事实 5 一致。

**② 确认「检索手段本身有效」**：
```
$ /usr/bin/grep -rn "kind: form" conformance/ | wc -l
97
```
⇒ 同一命令、同一目录树对 `form` 命中 97 条 ⇒ **检索手段有效**，
`kind: api` 的 0 条是**真 0**，不是假阴性。

**③ 代码支持存在**：`internal/projection/psdriven.go:168` `case "api":`
（`:169-183` 授予进 **list + get 两个集合**）；
`internal/presentation/spec.go:120-122` 强制 api 视图必须带 `columns`；
`spec.go:377-379` `Project` 里 api 视图被 `continue` 跳过（无页可投影）。

### D7.2 最小用例设计（**放 `conformance/extensions/presentation.x6/`，不新开扩展**）

⚠️ **理由**：`kind: api` 是**现有 schema 已有的枚举值**（`schema.yaml:72` `enum: [list, form, api]`），
开新扩展等于为一个已有枚举值另立门户。**用 `positive_patch` 加在既有 base 上**，
是本 extension 已在用的形态（`manifest.yaml:105-131` 有 8 个 positive_patch 先例）。

**用例 1（正例，钉住「api 视图授予进 BOTH 读契约」）**

```yaml
- id: data_projection.api_view_grants_both_read_contracts
  type: positive_patch
  pipeline: v2          # ⚠️ 见下方注意事项
  status: pass
  base: input
  patches:
    # ① 把既有 list 视图换成 api：不再有 list 声明
    - file: presentation.yaml
      op: replace
      path: /views/0/kind
      value: api
    # ② 加一个仅授予 ssn 的 api 视图（ssn 被 field-security 裁掉 ⇒ 用 name 更稳）
    - file: presentation.yaml
      op: add
      path: /views/-
      value:
        id: customer.api.thirdParty
        entity: Customer
        kind: api
        columns:
          - name: name
  expect_entity_read_keys:
    Customer: [name, tier, created_at]   # list 与 get 都被收窄；断言全集合，非 contains
  absent_codes: [PRES-002, PRES-001]
```

⚠️ **`pipeline` 的坑（必须知道）**：`presentation.x6/manifest.yaml:9-17` 明确记载
*"The Presentation Spec is a v1 surface: compile.go reaches `presentation.Project` and
`deriveProjection` only from `runPasses`, which `runV2` does not call"*。
⇒ **`expect_entity_read_keys` 在 v2 走 `DeriveV2FromPS`，在 v1 走 `Derive`；两者都读 api 视图，
但 `expect_projection_view_modes`（`negativepatch.go:111`）只在 v1 的 `ProjectedView` 上有意义。**
⇒ **本用例建议 `pipeline: v2`**（因为要钉的是 `psdriven.go:168` 那条 v2 分支），
**且必须不写 `expect_projection_view_modes`**（v2 无 L1 views，R12 已登记）。

**用例 2（负例，钉住「api 视图无 columns 是声明即空」）**

```yaml
- id: data_projection.api_view_without_columns
  type: negative_patch
  pipeline: v2
  status: pass
  base: input
  patches:
    - file: presentation.yaml
      op: add
      path: /views/-
      value: { id: customer.api.empty, entity: Customer, kind: api }
  expect_codes: [PRES-001]
  expect_no_publish: true
```
依据：`presentation/spec.go:120-122`（*"An api declaration with no columns grants nothing,
so it is not a declaration at all"*）+ schema `required: [columns]`（`:225`）。

### D7.3 它能否顺便覆盖 D1 的新字段？

**部分能，但需要一个独立用例。**

- ✅ 若 D1 选**候选 A**：`kind: api` 视图**必须禁 `path`**（它没有页面）⇒
  用例 2 之外再加一条 negative：`kind: api` + `path` ⇒ 新诊断码。
  ⚠️ 但这是 **D1 的校验，不是 D7 的用例**，两条要分开写。
- ⚠️ `kind: api` **天然覆盖不到 `path` 的去重校验**（api 无 path）
  ⇒ **D1 的 `PRES-004` 需要在 `kind: form` 的用例上写**，⛔ 不能靠 api 用例顺带覆盖。

---

## §8 未完成 / 未验证项（诚实声明）

| 项 | 状态 |
|---|---|
| ⛔ **任何测试未运行** | 本批零实现代码 ⇒ 无可测对象。§D6.2 的「预期 0 变化」**全部是静态推演** |
| ⚠️ ~~**`lower.Lower(` 全部调用点数量**~~ | ✅ **已实测 = 1 处**（`compile.go:322`），见 D5.1；已从「未完成」移出 |
| ⚠️ **#8 / #8b（组件去重 + 路由模板）对渲染产物的真实 diff** | **未做探针**。D6.2 类 1 把它们标为「最大风险点」但**无实测** |
| ⚠️ **D1 的 `path` 是否该只允许 `kind: form`** | **未裁**（D5.2 第 2 行标为 owner 决策点） |
| ⚠️ **`PRES-004` 的建议** | **仅在 D1 选候选 A 时成立**；选 B 则无 raise 点 ⇒ 依纪律不得建议（D4.2 已标注） |
| ⚠️ **`.jet` 模板改动是否波及 v1 侧的 4 个模板** | **已核**：`/usr/bin/grep -rln ":id/edit" templates/` 命中 4 个，
其中 `templates/vue/` 与 `templates/vue-cap/` 是 **v1**；本批按「只接 v2」的 D1.3 建议**不动 v1**。
⇒ **若 owner 决定 v1 也支持，则 v1 的 2 个模板 + `render/pipeline` 侧需另计** |

## §9 未推翻的 lead 前提（复核通过）

- **事实 1**（页面靠 `page.API` 找端点，未命中已报 WIRE-001）✅ 属实，见 `wire.go:235-266`。
- **事实 2**（`prespec.View` 无 `Path`/`API`）✅ 字段层属实（**但推论不足**，见 D1.0）。
- **事实 3**（页面 `path` 与端点 `base` 是两套东西）✅ 属实（`crud.go:125/136/156`）。
- **事实 5**（`kind: api` 全仓 0 实例）✅ 属实且已两段复证，见 D7.1。
- **事实 6**（crud 一次生成四样）✅ 属实，见 `crud.go:146/153/158/163`。
