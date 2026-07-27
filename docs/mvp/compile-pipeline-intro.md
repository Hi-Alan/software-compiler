# 编译流水线入门：从业务 YAML 到可运行软件

> 面向 CS 入门读者。说明本仓库 MVP 的**具体实现手段**：步骤、输入、中间成果、最终成果。
> 权威实现细节见 [ir-mvp.md](ir-mvp.md)；Presentation 理论见 [theory/PRESENTATION.md](../../theory/PRESENTATION.md)。

---

## 0. 它像什么？

程序编译器：

```text
高级语言 → IR → 机器码
```

本系统：

```text
业务 YAML (+ 呈现规格) → Pass 链 → Target IR → 框架代码（Laravel / Vue）
```

入口：

```bash
go run ./cmd/scc compile examples/crm -o output
```

---

## 1. 总览图

```text
【输入 A】Business IR
  examples/crm/business.ir.yaml
  （实体、字段、关系、pattern）

【输入 B】Presentation Spec（设计已定；今日 scc 尚未读取）
  examples/crm/presentation.yaml
  （视图、列序、组合列、强调档位）

        │  Load + Validate BIR
        ▼
  Business IR（内存）
        │  Normalize（补 list_columns / form_fields）
        │  Relation（派生表名/FK + 关系成对校验）→ Enrichment
        ▼
        │  Expand（Pattern Registry 展开 `crud`）→ Capability IR
        │  Lower（BIR + Enrichment + Capability IR → Target IR）
        │
        │  【设计中】Validate PS + Presentation Lower
        │     用 PS overlay 覆盖/增强 Frontend IR 的 pages
        │     （可选：视图字段消费集参与 Backend 投影推导）
        ▼
【中间成果】
  output/ir/business.ir.normalized.yaml
  output/ir/diagnostics.json
  output/ir/conformance.yaml
  output/ir/capability.ir.yaml
  output/ir/backend.ir.yaml
  output/ir/frontend.ir.yaml

        │  Renderer（骨架 + Jet overlay；Frontend 见 §5）
        ▼
【最终成果】
  output/backend/    Laravel
  output/frontend/   Vue + TDesign
```

**今日诚实条款：** `scc compile` 只消费 BIR（含 `list_columns` / `form_fields` hints）。`presentation.yaml` 与 schema 已就位，但 **尚未接线**；下文章节按「设计目标 + 样例」讲解 Presentation，并标明与 MVP 现状的差异。

Pattern 与 Frontend 渲染的细讲见 **§4**、**§5**。

编排代码（已实现部分）在 `internal/compile/compile.go`：

```go
doc, _ := bir.LoadFromDir(opts.InputDir)
pass.NormalizePass(doc)
enr, _ := pass.RelationPass(doc)
cap, _ := pass.ExpandPass(doc, pattern.DefaultRegistry())
backend, frontend, _ := pass.LowerToTargetPass(doc, enr, cap, ...)
// 写出 output/ir/*.yaml
backendRenderer.Render(...)
frontendRenderer.Render(...)
```

---

## 2. 输入

### 2.1 输入 A：Business IR（业务源）

人手写 YAML，描述「有什么业务」，**不写** PHP/Vue：

```yaml
# examples/crm/business.ir.yaml（节选）
entities:
  - name: Customer
    label: 客户
    fields:
      - { name: name, type: string, required: true, label: 名称 }
      - { name: phone, type: string, label: 电话 }
      - { name: level, type: enum, values: [normal, vip], label: 等级 }
    relations:
      - { name: contacts, type: collection, target: Contact }
    patterns: [crud]

  - name: Contact
    label: 联系人
    fields:
      - { name: name, type: string, required: true }
      - { name: customer, type: reference, target: Customer }
    patterns: [crud]
```

| 概念 | 直觉 |
|------|------|
| `entities` / `fields` | 业务对象与属性 |
| `reference` / `collection` | 一对多关系的两端 |
| `patterns: [crud]` | 套用增删改查模式 |

读入后 `bir.Validate`：非法类型、重复实体名等直接编译失败。

过渡期：BIR 里还可写 `list_columns` / `form_fields`（呈现提示）。正式归属是 Presentation Spec；接线后 PS 优先。

### 2.2 输入 B：Presentation Spec（呈现源）

与 BIR **并列**的另一份 YAML，只回答「信息怎么展示」，**不改**业务规则、类型、权限：

```yaml
# examples/crm/presentation.yaml（节选）
version: "0.1"
app: crm

views:
  - id: customer.list.default
    entity: Customer
    kind: list
    columns:
      - name: identity
        label: 客户
        kind: compose
        parts: [name, level]
        format: "{name} · {level}"
        emphasis: primary
      - name: phone
        label: 电话

  - id: customer.form.default
    entity: Customer
    kind: form
    fields: [name, phone, level]
```

| PS 能说 | PS 不能说 |
|---------|-----------|
| 列表露出哪些列、顺序 | `required`、字段类型、谁能看（权限） |
| 组合列（姓名·等级）、强调档位 | CSS、像素、TDesign 组件名 |
| `kind: list \| form` 信息架构槽位 | 任意 JS、手写 DTO |

类比：BIR 像「数据库+业务规则说明书」；PS 像「产品经理的页面信息架构稿」——改列表列数不必动业务源。

校验规则（接线后）：`entity` / 字段必须引用 BIR 已声明符号；引用失效 = 编译错误。

---

## 3. 编译步骤与处理机制

### 步骤 1：Load + Validate BIR

- **输入：** `business.ir.yaml`
- **输出：** 内存中的 `*bir.Document`
- **手段：** YAML 反序列化 + 白名单校验

### 步骤 2：NormalizePass

- **手段：** 约定补全——若未写 `list_columns` / `form_fields`，默认 = 全部字段名
- **作用：** 在 PS 未接线时，仍能生成列表/表单页

```go
if len(e.ListCols) == 0 {
    e.ListCols = listCols // 全部字段
}
```

### 步骤 3：RelationPass → Enrichment

- **手段：** 派生物理名（不写回手写 YAML）+ 双向关系校验
- **中间结构：** `Enrichment`（`Customer`→`customers`；`customer`→`customer_id`）

### 步骤 4：LowerToTargetPass（业务默认投影）

对标注了 Pattern 的实体做展开（见下一节「模式如何起作用」），得到：

| 产出 | 内容 |
|------|------|
| Backend IR | tables / resources / endpoints（含结构化 validation） |
| Frontend IR 初稿 | menus / pages / apis |

`required: true` 会投影到：表列非空、后端约束、前端必填——三处同源。

### 步骤 5：Presentation 环节（设计目标；待接线）

```text
Validate PS（对照 BIR 符号表）
        │
        ▼
Presentation Lower：PS overlay → Frontend IR
  - list + columns  → pages[].columns（含 compose / emphasis）
  - form + fields   → pages[].fields 顺序与子集
  - 未覆盖的实体    → 保留步骤 4 的默认投影

（可选）视图字段消费集 → 参与 Backend 投影推导
  实际 API 形状 = 消费集 ∩ 授权可见集（权限真相在 BIR，不在 PS）
```

| | 今日 MVP | 接线后 |
|--|----------|--------|
| 谁决定列表列 | BIR `list_columns`（或 Normalize 默认） | PS `views` 优先 |
| `compose` / `emphasis` | 无 | 进入 Frontend IR，由 Renderer 映射主题 |
| `presentation.yaml` | 不被 `scc` 读取 | 与 BIR 并列输入 |

**为何独立一层：** 改「八列收成三列 / 姓名与等级合成一列」是产品呈现变更，不应污染长半衰期的业务 IR，也不该手改生成后的 Vue（重编译会丢）。

### 步骤 6：落盘 Target IR + Render

- 写出 `output/ir/backend.ir.yaml`、`frontend.ir.yaml`
- Backend / Frontend Renderer 各自消费对应 IR（Frontend 细节见 §5）
- **纪律：** 框架词法（Eloquent、TDesign）只允许出现在 Renderer

---

## 4. 模式（Pattern）具体如何起作用

### 4.1 直觉：一句话换一整套能力

你在实体上写：

```yaml
patterns: [crud]
```

意思不是「加一个标签做文档」，而是告诉编译器：

> 这个实体要有**标准增删改查**——表、API、校验、列表页、表单页，按固定语义一次性展开。

类比：像调用一个**宏**或**代码模板**，但展开结果先进 **Capability IR**（可审计的语义能力层），再经 Lower 投影到 **Target IR**，最后渲染成框架代码——不是直接往磁盘糊 PHP/Vue。

理论定义（[POEA](../../theory/POEA.md)）：Pattern = `(Name, Intent, Params, Requires, Expansion, Invariants)`。MVP 实现了 `crud` 的 L2 内置 Go Expand（[`internal/pattern/crud.go`](../../internal/pattern/crud.go)），经独立 Expand Pass 产出 Capability IR；L1 声明式 Registry YAML 仍 pending。

### 4.2 编译器里实际怎么处理

**① 白名单校验（Load 时）**

`bir.Validate` 只允许 Pattern Registry 中已注册的名字；未知名字直接报错：

```go
// pattern.DefaultRegistry().KnownNames() → ["crud"]
// 实体必须至少有一个 pattern；否则错误
```

**② Expand 时：Pattern Registry 展开为 Capability IR**

```go
// internal/pattern/crud.go
var crudActions = []string{"list", "create", "get", "update", "delete"}

cap, _ := pass.ExpandPass(doc, pattern.DefaultRegistry())
// → capability.ir.yaml：endpoints / pages / menus / apis（逻辑名，无物理列名）
```

**③ Lower 时：Capability IR + BIR + Enrichment → Target IR**

```go
for _, ec := range cap.Entities {
    if ec.EmitSchema {
        buildTable(...)   // 注入 Enrichment 物理表名/列名
        buildResource(...)
    }
    // 投影 endpoints / pages / menus / apis → backend.ir + frontend.ir
}
```

无有效 expansion 的实体不会出现在 Capability IR 中，Lower 亦跳过。

**④ `crud` 一次展开出什么（以 Customer 为例）**

| 层 | 展开产物 | 例子 |
|----|----------|------|
| Capability IR | endpoint / page / menu / api 意图 | `actions: [list, create, get, update, delete]`，`emit_schema: true` |
| Backend schema（Lower 投影） | 一张表 + id/时间戳列 | `customers` |
| Backend resource | 逻辑字段 ↔ 物理列 | `name` → `name` |
| Backend endpoint | REST + 5 个 actions + 结构化校验 | `path: customers` |
| Frontend api | 一个 API 描述 | `base: /api/customers` |
| Frontend menu | 侧栏一项 | 标题「客户」，路径 `/customers` |
| Frontend pages | 3 页 | list `/customers`；form `/customers/create`；form `/customers/:id/edit` |

列表列来自 `list_columns`（或 Normalize 默认）；表单字段来自 `form_fields`。字段上的 `required` / `enum` / `reference` 进入 endpoint validation 与 form page fields。

**⑤ 你没有手写的「动作清单」**

BIR 里**不会**逐条写「我要 list、create…」。写 `crud` 就等于认领这套封闭动作集。换 Pattern（未来如 `approval`）会展开另一套构造（状态机、审批记录等）——那是理论方向；今日仓库里只有 `crud`。

### 4.3 和「复制粘贴 CRUD 代码」的差别

| | 手写/脚手架 | Pattern `crud` |
|--|-------------|----------------|
| 复用对象 | PHP/Vue 文件 | **业务语义**（再编译即可换实现） |
| 改动作集 | 改很多文件 | 改 Pattern Expansion（`internal/pattern/`） |
| 可审计 | 难 diff「业务意图」 | 中间有 Capability IR + Target IR |
| 无 pattern 的实体 | — | Expand **跳过**，Lower 不生成 CRUD 面 |

### 4.4 小结（模式）

```text
YAML: patterns: [crud]
        │
        ▼  Validate：名字在 Registry？
        ▼  ExpandPass：crud → Capability IR
        ▼  Lower：CapIR + BIR + Enrichment → Target IR
        ▼
Backend IR（表+资源+端点） + Frontend IR（菜单+页+API）
        │
        ▼  Renderer
框架代码
```

---

## 5. `frontend.ir.yaml` 如何变成最终代码

Frontend Renderer（`vue-tdesign`）**只读** Frontend Target IR，不回读 Business IR。实现在 `internal/render/vue/render.go`，模板在 `templates/vue/`。

### 5.1 两步总流程

```text
1) 复制骨架
   templates/vue/skeleton/  →  output/frontend/
   （Vite、package.json、App.vue、http.ts、router/index.ts 等固定壳）

2) 用 Jet overlay 覆盖/生成 IR 相关文件
   templates/vue/overlays/*.jet  +  registry.yaml
        │  填入 Frontend IR 数据
        ▼
   output/frontend/src/views/*.vue
   output/frontend/src/api/*.ts
   output/frontend/src/router/scc_routes.ts
   output/frontend/src/config/scc_menu.ts
```

骨架里的 `router/index.ts` **手写入口**，只 `import { routes } from './scc_routes'`——生成物写在 `scc_routes.ts`，重编译可整文件覆盖，不伤入口。

### 5.2 Frontend IR 里有什么（输入形状）

```yaml
# output/ir/frontend.ir.yaml（结构示意）
target: vue-tdesign
menus:  [ { title, path, icon } ]
apis:   [ { name, entity, base } ]      # 如 name: customers, base: /api/customers
pages:
  - kind: list
    entity: Customer
    path: /customers
    api: customers
    columns: [ { name, label, type } ]
    search: name
  - kind: form
    entity: Customer
    path: /customers/create   # 以及 /:id/edit
    api: customers
    fields: [ { name, label, type, required, values?, target_api? } ]
```

注意：这里仍是**可移植语义**（`type: string|enum|reference`，`icon: entity`），没有 `t-input`、`t-select` 等控件名。

### 5.3 Renderer 按 IR 生成哪些文件

| IR 片段 | 生成文件 | 用的模板 |
|---------|----------|----------|
| 每个实体的 `kind: list` page | `src/views/{Entity}List.vue` | `list.vue.jet` |
| 每个实体的 `kind: form` page（create/edit 共用一个 Form 组件） | `src/views/{Entity}Form.vue` | `form.vue.jet` + 字段碎片 |
| 每个 `apis[]` | `src/api/{name}.ts` | `api.ts.jet` |
| 整个 Frontend IR | `src/router/scc_routes.ts` | `scc_routes.ts.jet` |
| `menus[]`（icon 会先映射成 TDesign 图标名） | `src/config/scc_menu.ts` | `scc_menu.ts.jet` |

Go 侧分组逻辑（简化）：

```go
// 按 entity 收集 pages → 找到 list 与 form
for entity, pages := range byEntity {
    // list → CustomerList.vue
    render.ExecuteTemplate(tmpls, "list.vue.jet", ".../CustomerList.vue", listPage)
    // form → CustomerForm.vue（先按字段类型拼 Init/Setup/Mount/Widgets）
    data := buildFormData(tmpls, reg, formPage)
    render.ExecuteTemplate(tmpls, "form.vue.jet", ".../CustomerForm.vue", data)
}
for _, api := range frontend.Apis {
    // customers.ts
    render.ExecuteTemplate(tmpls, "api.ts.jet", ".../api/customers.ts", api)
}
// 路由表、菜单表各写一份
```

### 5.4 列表页：IR → Vue 的直接填空

`list.vue.jet` 把 page 上的列打成 TDesign 表格列定义：

```jet
{{/* templates/vue/overlays/list.vue.jet 节选 */}}
const columns = [
{{- range .Columns }}
  { colKey: '{{ .Name }}', title: '{{ .Label }}' },
{{- end }}
  { colKey: 'ops', title: '操作', width: 160 },
]
```

同时用 `Entity` / `API` / `Path` 生成 `listCustomer`、跳转 `/customers/create` 等——**框架词法出现在这一步**。

### 5.5 表单页：registry 按字段类型拼碎片

表单不是一整块死模板，而是：

1. `form.vue.jet` 提供页面壳（reactive form、submit、load）
2. `registry.yaml` 把字段 `type` 映射到四类碎片：

```yaml
# templates/vue/overlays/registry.yaml
widgets:
  string: fields/string/form_item.vue.jet
  enum: fields/enum/form_item.vue.jet
  reference: fields/reference/form_item.vue.jet
field_init:   { string: ..., enum: ..., reference: ... }
field_setup:  { ... }
field_mount:  { ... }
```

3. Go 对每个字段 `Resolve(kind, f.Type)`，渲染碎片，拼成 `InitBody` / `WidgetsBody` 等，再塞进 `form.vue.jet`：

```go
// 每个字段按 type 查 registry → 执行对应 .jet → 字符串拼接
data.WidgetsBody = composeFieldKind(..., "widgets", form.Fields, "\n")
```

string 控件碎片示例（这里才出现 `t-input`）：

```jet
{{/* fields/string/form_item.vue.jet */}}
      <t-form-item label="{{ .Label }}"{{ if .Required }} required{{ end }}>
        <t-input v-model="form.{{ .Name }}" />
      </t-form-item>
```

**扩展新字段类型**：在 overlays 加碎片 + 改 `registry.yaml` 登记，通常**不必改 Lower**。Preflight 会检查 IR 里出现的每个 `type` 是否在 registry 有映射，缺了就编译失败。

### 5.6 API 与路由：把 IR 接到运行时

`api.ts.jet` 用 `apis[].base` 生成 axios 封装：

```ts
// 由 api: { entity: Customer, base: "/api/customers" } 生成
export function listCustomer(params?) { return http.get('/api/customers', { params }) }
export function createCustomer(data) { return http.post('/api/customers', data) }
// get / update / remove 同理
```

`scc_routes.ts.jet` 扫所有 list page，挂三条路由（列表 / 新建 / 编辑），并 import 对应 `*List.vue` / `*Form.vue`。

### 5.7 一张「IR → 文件」对照（CRM）

| Frontend IR | 最终文件 |
|-------------|----------|
| Customer list + form pages | `src/views/CustomerList.vue`, `CustomerForm.vue` |
| Contact list + form pages | `src/views/ContactList.vue`, `ContactForm.vue` |
| apis: customers, contacts | `src/api/customers.ts`, `contacts.ts` |
| pages 路径集合 | `src/router/scc_routes.ts` |
| menus | `src/config/scc_menu.ts` |
| （骨架，非 IR） | `package.json`, `App.vue`, `src/api/http.ts`, … |

### 5.8 为何中间要停一层 IR？

```text
BIR / PS  ──Lower──►  frontend.ir.yaml  ──Render──►  *.vue / *.ts
                         ▲
                         │ 可 golden 测试、可人工 diff
                         │ 换 React Renderer 时理论上重用同一份 IR
```

若模板直接读 Business IR，Vue 控件名会倒灌进业务管线，换前端栈就要改业务编译——双 IR 就是为了切断这一点。

---

## 6. 中间成果（IR 落盘）

| 产物 | 含义 |
|------|------|
| Enrichment（内存） | 表名、FK 列名等物理派生 |
| `output/ir/business.ir.normalized.yaml` | Level 1 Normalize 的可复核输出 |
| `output/ir/diagnostics.json` | 结构化编译诊断 |
| `output/ir/conformance.yaml` | 编译器 BM Spec 版本与 Level 声明 |
| `output/ir/capability.ir.yaml` | `crud` Pattern 展开后的可移植能力语义 |
| `output/ir/backend.ir.yaml` | 可移植后端语义（含 crud 展开的表/端点） |
| `output/ir/frontend.ir.yaml` | 可移植前端页面语义（Render 的直接输入；接线后含 PS overlay） |

Backend 片段（逻辑字段 → 物理列，类型仍是语义 `reference`）：

```yaml
- name: customer_id
  type: reference
  ref_table: customers
  field: customer
```

Frontend 片段（今日由 BIR hints；接线后可由 PS 写成 compose 列）：

```yaml
pages:
  - kind: list
    entity: Customer
    path: /customers
    columns:
      - { name: name, label: 名称, type: string }
```

接线后期望的列表列形态（来自 PS 设计）：`identity` 为 compose，`parts: [name, level]`，`emphasis: primary`——仍是可移植语义，不是 CSS。

回归锚点：`testdata/crm/*.ir.yaml`（同一输入应逐字节一致）。

---

## 7. 最终成果

```text
output/
├── ir/                 # 中间码（可审计）
├── backend/            # Laravel：Model / Migration / Controller / ...
└── frontend/           # Vue：列表、表单、路由、菜单（见 §5）
    ├── src/views/      # *List.vue / *Form.vue（由 pages 生成）
    ├── src/api/        # *.ts（由 apis 生成）
    ├── src/router/     # scc_routes.ts（由 pages 生成）
    └── src/config/     # scc_menu.ts（由 menus 生成）
```

运行（编译器之外）：

```bash
cd output/backend && composer install && php artisan migrate && php artisan serve
cd output/frontend && npm install && npm run dev
```

---

## 8. 一张表串起来

| 步骤 | 输入 | 输出 | 状态 |
|------|------|------|------|
| Load/Validate | `business.ir.yaml` | BIR | ✅ MVP |
| Normalize | BIR | 补全 hints | ✅ MVP |
| Relation | BIR | Enrichment | ✅ MVP |
| Lower（含 `crud` Expansion） | BIR + Enrichment | Dual Target IR | ✅ MVP（Expand 尚未独立成 Pass） |
| Presentation Validate/Lower | PS + BIR 符号表 + Frontend 初稿 | overlay 后的 Frontend IR（及可选投影需求） | 📄 设计就绪，❌ 未接线 |
| Dump IR | Target IR | `output/ir/*.yaml` | ✅ MVP |
| Render | Target IR + templates | `output/backend` + `output/frontend` | ✅ MVP |

---

## 9. 给入门读者的三句话

1. **业务怎么运作** → Business IR；**信息怎么摆** → Presentation Spec；**套哪套能力** → Pattern（如 `crud`）；**框架怎么实现** → Renderer。
2. Pattern 在 Lower 里展开成 Target IR；Frontend IR 再经「骨架复制 + Jet overlay + registry 字段碎片」变成 `*.vue` / `*.ts`。
3. 今天改呈现仍改 BIR hints 或等 PS 接线；改业务规则只动 `business.ir.yaml`，然后重新 `scc compile`。

进一步阅读：[ir-mvp.md](ir-mvp.md)、[theory/PRESENTATION.md](../../theory/PRESENTATION.md)、[theory/POEA.md](../../theory/POEA.md)、[theory/BCT.md](../../theory/BCT.md)。
