# R29-TD2 — 两前端字段控件注册 + `fields/date`（RFC-0023 实现批之二 · 前端半）

| 项 | 值 |
|---|---|
| 批次 | **T-D2**（RFC-0023 实现；两前端 target：`vue.v2` / `vue-cap.v2`） |
| 起始 HEAD | `42a7fd6`（分支 `integrate/sc-mini`） |
| 工作区 | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` |
| 上游 | RFC-0023 `accepted`；BIR 侧由 T-B（`9f2a6fe`）收口，本批**未动** `internal/bir/**` |
| 并行 | T-D1（`templates/**` 的 target 词汇 + 后端）+ T-C（`internal/pass`、`internal/lower`、`internal/render/pipeline`） |
| 基线口径 | 均**不带** `--level`；单跑 `--extension analytics.x6` = **T0 109 / 0 skipped**；裸跑 = **T0 50 / 0 skipped** |
| 纪律 | 未 `git add` / `git commit`；改动留工作区；`target.v2.yaml` / `internal/**` / gin·laravel 后端目录**均未改** |

---

## §1 结构对账表（改前）

### 1.1 `overlays/fields/` 目录（逐 target）

改前两 target 各有 **9 个目录**，每目录 **4 个文件**（「四件套」），文件名恒为
`form_item.vue.jet` · `init.vue.jet` · `mount.vue.jet` · `setup.vue.jet`：

| target | 目录（9） |
|---|---|
| `templates/vue.v2/overlays/fields/` | `address` `boolean` `decimal` `enum` `integer` `money` `quantity` `reference` `string` |
| `templates/vue-cap.v2/overlays/fields/` | 同上，逐字节相同 |

**对账手段**：`diff -r templates/vue.v2/overlays/fields templates/vue-cap.v2/overlays/fields` ⇒ 退出码 0、无输出 ⇒ **改前两目录逐字节相同**。

各类型四件套的字节大小（`vue.v2`；`vue-cap.v2` 同）：

| 类型 | form_item | init | setup | mount |
|---|---:|---:|---:|---:|
| address | 687 | 194 | 0 | 0 |
| boolean | 189 | 28 | 0 | 0 |
| decimal | 238 | 27 | 0 | 0 |
| enum | 319 | 87 | 0 | 0 |
| integer | 188 | 25 | 0 | 0 |
| money | 270 | 76 | 0 | 0 |
| quantity | 266 | 68 | 0 | 0 |
| reference | 534 | 27 | **911** | 27 |
| string | 188 | 25 | 0 | 0 |

⇒ 仅 `reference` 的 `setup`/`mount` 非空（选项加载器）；其余 `setup`/`mount` 为 **0 字节**。

### 1.2 `registry.yaml` 四张表（改前，`vue.v2` 行号）

`templates/vue.v2/overlays/registry.yaml`：

| 表 | 行号 | 键（10 个，按文件顺序） |
|---|---|---|
| `widgets` | `:34-44` | string, enum, reference, integer, boolean, decimal, money, quantity, address, **principal** |
| `field_init` | `:46-56` | 同上 10 键 |
| `field_setup` | `:58-68` | 同上 10 键 |
| `field_mount` | `:70-80` | 同上 10 键 |

**范式细节（实证）**：`widgets.integer` 与 `widgets.principal` 的值**复用 `fields/string/*`**（`:38`、`:44`），
四张表一致。⇒「每个类型一个独立目录」**不是唯一形态**，复用也是既有形态。

`vue-cap.v2/overlays/registry.yaml` 的四张表**同键、同行号**（`:34-80`）。

文件其余段：

| 段 | `vue.v2` | `vue-cap.v2` |
|---|---|---|
| `overlays`（`:19-29`） | 5 条（routes/menu/api/list_page/form_page） | 相同 |
| `icons`（`:83-84`） | `entity: user` | 相同 |
| `labels`（`:92-93`） | `export: 导出` | **无** |
| `action_mounts`（`:100-102`） | `[collection, row]` | **无** |

### 1.3 `vue.v2` ↔ `vue-cap.v2` 异同清单

- **相同**：`overlays/fields/` 全部 9 目录 × 4 文件（**逐字节相同**）；`registry.yaml` 前 84 行（含四张表、`overlays`、`icons`）**逐字节相同**。
- **有意不同 ①**：`vue.v2` 的 `registry.yaml` 多 `labels` + `action_mounts` 两段（`:85-102`）。这与 S6a 裁决一致（`docs/planning/.../S6a.md:97` 记录：vue-cap 曾因被要求声明 `labels` 而红，重构后不再被要求）——**vue-cap 不挂 role-only 动作入口**，故不欠该词汇。
- **有意不同 ②（相邻、非本批范围，实测）**：`overlays/form.vue.jet` 两者不同——`vue.v2` 用 `.TransitionActions`（`.Name/.Function/.Disabled`，`form.vue.jet:56-80`），`vue-cap.v2` 用 `.Lifecycle.Transitions`（`.Action`，`form.vue.jet:56-72`）。⇒ 两前端**并非**全树同步，改动须逐文件确认（本批我改的 `fields/` 与四表**恰好**是同步的）。

### 1.4 附带发现：`fields/integer/` 是**未被引用的重复目录**

`fields/integer/{form_item,init,setup,mount}.vue.jet` 与 `fields/string/*` **逐字节相同**（`diff` 退出码 0），
而四张表把 `integer` 映射到 `fields/string/*`（`registry.yaml:38/50/62/74`）。
⇒ `fields/integer/` 目录**没有任何 registry 引用**（全仓 `Grep fields/integer` 仅命中一处历史报告 `R6-cutover-B-prereq.md:233`）。它是 v1 迁移遗留，本批**未删**（不属本批范围，且删它会扩大 diff）。

---

## §2 🔴 闸门定位与活性证明

### 2.1 三问

**问题 1：load 期还是用期？**

⇒ **用期**（渲染到某个表单页的某字段时才查表）。

- `LoadRegistry`（`internal/render/v2/registry.go:157-245`）**只**校验 `overlays` 列表（模板文件存在 `:203-206`、槽位已声明 `:207-211`、scope/page_kind/abi 合法），**完全不校验四张片段表的完整性**。
- 四张表的查表发生在渲染期：`buildFormPageContext`（`internal/render/v2/context_frontend.go:661-672`）逐字段预检 + `composeFrontendFieldKind`（`:807-827`）逐字段取片段。
- **反证（实测）**：删掉 `widgets.money`（一个既有键）后，`LoadRegistry` 照常通过；只有编译到**真实含 money 字段的表单页**（`page /suppliers/create`）时才红。⇒ 缺键不因「表不完整」在加载期红，只因「用到了它」在渲染期红。

**问题 2：闭集是什么？**

⇒ 前端有**两道串联闸门**：

1. **`Target.TypeOf(f.Type)`**（`context_frontend.go:665` → `target.go:506-508`）：闭集是 `target.v2.yaml` 的 **`language.types` 键集**。缺失即 `lookup` 报错。
2. **`resolveFragment(kind, f.Type)`**（`context_frontend.go:668-672`，`registry.go:272-316`）：闭集是**该表已声明的键集**；`table[key]` 缺失即报（`:305-314`）。

关键：**这两道闸门并联的输入都是「IR 里实际出现在表单页上的字段类型集合」**，而非 `language.types` 的键集。
`TypeOf` 只是**额外**要求「这个类型也得在语言词汇里」。证据：注入错误文本报的是 `widgets.money is not registered`（表内缺键），
而 `money` **在** `language.types` 里（`templates/vue.v2/target.v2.yaml:47`）——若闭集是 `language.types`，money 不会红。

顺序：`TypeOf` 在前（`:665`），四表查表在后（`:668-672`）。

**问题 3：它真的会红吗？**

⇒ **会红**。失败原文见 §2.2（真实 target + 真实编译 + 真实含 money 的输入 `examples/procurement`）。

**补充证据（仓库既有单元级证明）**：`internal/render/v2/pipeline_frontend_test.go:278-287`
`TestRenderFrontendRejectsUnhandledWidgetType`：fixture 的 `language.types` **含** `decimal`（`pipeline_frontend_test.go:33`）
而 fixture 的 `widgets` 表**不含** `decimal`（`:52-57`），注入 `decimal` 字段后断言错误含 `widgets.decimal`。
这正是「`language.types` 有、四表无 ⇒ 红」的既有证明；我的 §2.2 是**真实 target** 级的独立复现。

### 2.2 变红实验（注入垃圾 + 真实编译）

输入：`examples/procurement`（含 7 个 `t-input-number` 表单控件）。二进制：`/tmp/scc-regress/integrate-sc-mini-501/scc`（本批重建）。
registry：`templates/vue.v2/overlays/registry.yaml`（**实验后已还原**，见 §3.4）。

**实验 A — 删掉既有键 `widgets.money`（第 41 行）**：

```
compile failed: v2 vue-tdesign render: page /suppliers/create: field credit_limit: overlays/registry.yaml:
widgets.money is not registered; add a widgets.money entry
(registered: address, boolean, decimal, enum, integer, principal, quantity, reference, string)
```

还原后同一命令 ⇒ **GREEN**（`compiled examples/procurement → …`）。

**实验 B — 把片段路径改成不存在的文件（`money: fields/money/NOPE.vue.jet`）**：

```
compile failed: v2 vue-tdesign render: page /suppliers/create:
widgets.money: get fields/money/NOPE.vue.jet: template /fields/money/NOPE.vue.jet could not be found
```

⇒ 结论：`resolveFragment` **只**查键在不在表里（`registry.go:305-314`），**不** `os.Stat` 文件；
文件是否存在由执行期 `execTemplate`/`GetTemplate`（`pipeline.go:357-371`）兜底，报错形态不同（`get …: template … could not be found`）。
⇒ 闸门是**两级**：① 键在表内（预检 + 组合期）；② 片段文件可被模板集找到（执行期）。

---

## §3 改动逐字 before/after + `文件:行号`

### 3.1 新增片段（16 个文件）

**`templates/vue.v2/overlays/fields/date/form_item.vue.jet`**（与 `vue-cap.v2` 同）：

```vue
      <t-form-item label="{{ jsStr(.Label) }}"{{ if .Required }} required{{ end }}>
        <t-date-picker v-model="form.{{ .Name }}" format="YYYY-MM-DD" value-type="YYYY-MM-DD"{{ if .Readonly }} disabled{{ end }} style="width:100%" />
      </t-form-item>
```

**`templates/vue.v2/overlays/fields/datetime/form_item.vue.jet`**（与 `vue-cap.v2` 同）：

```vue
      <t-form-item label="{{ jsStr(.Label) }}"{{ if .Required }} required{{ end }}>
        <t-date-picker v-model="form.{{ .Name }}" enable-time-picker format="YYYY-MM-DD HH:mm:ss" value-type="YYYY-MM-DD HH:mm:ss"{{ if .Readonly }} disabled{{ end }} style="width:100%" />
      </t-form-item>
```

**`fields/{date,datetime}/init.vue.jet`**（25 字节；与 `string/init.vue.jet:1` 同形）：

```
{{"  "}}{{ .Name }}: '',
```

**`fields/{date,datetime}/setup.vue.jet` · `mount.vue.jet`**：**0 字节**（与 `string/{setup,mount}.vue.jet` 同）。

清单（`git status`）：`templates/vue.v2/overlays/fields/date/`、`fields/datetime/`、`templates/vue-cap.v2/overlays/fields/date/`、`fields/datetime/`（4 个新目录 × 4 文件）。

### 3.2 `templates/vue.v2/overlays/registry.yaml`（四表各 +2 键）

```diff
 widgets:
   …                                                (未动)
   principal: fields/string/form_item.vue.jet
+  date: fields/date/form_item.vue.jet
+  datetime: fields/datetime/form_item.vue.jet
 
 field_init:
   …
   principal: fields/string/init.vue.jet
+  date: fields/date/init.vue.jet
+  datetime: fields/datetime/init.vue.jet
 
 field_setup:
   …
   principal: fields/string/setup.vue.jet
+  date: fields/date/setup.vue.jet
+  datetime: fields/datetime/setup.vue.jet
 
 field_mount:
   …
   principal: fields/string/mount.vue.jet
+  date: fields/date/mount.vue.jet
+  datetime: fields/datetime/mount.vue.jet
```

改后行号：`widgets:34-46` · `field_init:48-60` · `field_setup:62-74` · `field_mount:76-88`。
`vue-cap.v2/overlays/registry.yaml` 为**同样 8 行**（改后 `widgets:44-46`… 对应各自行号）。其余段**未动**。

### 3.3 为什么新增两个目录（而非复用）

- RFC-0023 §11.1 明确 D1 的代价：`date`/`datetime` 需要**两套前端控件**。
- 两者控件**不同**（`datetime` 多 `enable-time-picker` + 时刻 format），因此**不能**像 `integer→string` 那样复用同一片段（复用只在片段**逐字节相同**时成立）。
- 既有范式里 `decimal`/`money`/`quantity` 三个片段仅差一个属性也各占一目录 ⇒ 本批沿用「一类型一目录」。

### 3.4 实验的还原核验

`diff /tmp/registry.yaml.bak templates/vue.v2/overlays/registry.yaml` ⇒ 无输出（与实验前备份一致）；
`git status` 中 `registry.yaml` **仅**含 §3.2 的 8 行加性改动，无残留注入。根 `./scc` 未使用（用 `/tmp/scc-regress/...` 重建二进制）。

---

## §4 控件依据

### 4.1 组件库 = TDesign（实测，实读）

- `templates/vue.v2/skeleton/package.json:14` ⇒ `"tdesign-vue-next": "^1.13.0"`
- `templates/vue-cap.v2/skeleton/package.json:14` ⇒ 同上
- 既有控件片段全部用 `t-` 前缀 TDesign 组件：
  - `fields/string/form_item.vue.jet:2` ⇒ `<t-input …>`
  - `fields/boolean/form_item.vue.jet:2` ⇒ `<t-switch …>`
  - `fields/enum/form_item.vue.jet:2-6` ⇒ `<t-select>`/`<t-option>`
  - `fields/decimal/form_item.vue.jet:2` ⇒ `<t-input-number …>`
  - `fields/reference/form_item.vue.jet:2` ⇒ `<t-select>`

⇒ 「TDesign 是本 target 的组件库」= **实测**（实读 package.json + 既有片段）。

### 4.2 日期控件 = `<t-date-picker>`（**外网文档**依据，本机**未**验证）

- 组件名 `<t-date-picker>`、props `enableTimePicker` / `format` / `mode` / `placeholder` / `clearable` / `disabled` / `value`：
  来源为 TDesign 仓库自带文档 `examples/date-picker/date-picker.en-US.md`（经 web 搜索检索到的 `### DatePicker Props` 列表）。
  ⇒ 证据强度 = **倾向（外网文档）**，**非**本机验证。
- **本机无法验证的三条硬约束**（如实登记）：
  1. 两个 skeleton 的 `node_modules` **不存在**（`ls templates/vue.v2/skeleton/node_modules` 空）⇒ 无法查组件源码/d.ts。
  2. 前端 typecheck（`npm run typecheck` / `--level 2`）**禁止跑**（本机 npm/tdesign 间歇故障，项目已登记 4 次）。
  3. 全仓 `Grep` 未见任何 `t-date-picker` / `DatePicker` 使用先例（`session/…md:32` 仅泛提 “DatePicker” 一词，非代码）。

### 4.3 `format` / `value-type` 取值的依据与不确定性

- 取值意向来自 RFC-0023 §6.7 的**存储格式闭集**：`internal/analytics/window.go:122-123`
  ⇒ `LayoutDate = "2006-01-02"`、`LayoutDateTime = "2006-01-02 15:04:05"`（**Go layout** 字面量，实读）。
- 我把 Go layout 映射为 TDesign（dayjs 系）token `YYYY-MM-DD` / `YYYY-MM-DD HH:mm:ss`。
  ⇒ **此映射是推断，非实测**（TDesign 用 dayjs token 语法是通行认知，但未在本机核对）。
- `value-type` 的作用是让 `v-model` 绑定的值是**字符串**，与 `language.types: date|datetime → string`（T-D1 加，见 §5.2）一致，
  从而与 §6.7 的「时态列只接受编译器 layout」对齐。**但**该 prop 的确切语义与默认值**未在本机验证**。

> ⚠️ **必须明说**：本批给出的 `date`/`datetime` 控件是
> **「组件库 = TDesign（实测）＋ DatePicker 组件与 props（外网文档，倾向）＋ layout token 映射（推断）」** 的形态，
> **不是**「已按组件库约定、经本机 typecheck 验证过的实现」。若 T-D1/T-E 能在 CI 或本机跑通 `--level 2`，
> 应以那次的 typecheck 结果为准覆盖本节强度。

---

## §5 渲染验证结果

### 5.1 构造输入

`/tmp/td2-date-input/business.ir.yaml`：由 `examples/lookup-demo/business.ir.yaml` 派生
（`version: "0.5"`，`Ticket` 增 `closed_on: date`、`resolved_at: datetime`）。
未改仓库内任何 `examples/` / `conformance/`。

### 5.2 依赖现状（T-D1 已解一半）

`git diff templates/vue.v2/target.v2.yaml templates/vue-cap.v2/target.v2.yaml` ⇒ T-D1 **已**在两个前端的
`language.types` 加 `date: string` / `datetime: string`。⇒ §2.2 中「`TypeOf` 会先红」的依赖**已被 T-D1 解除**。
后端 `templates/laravel.v2/overlays/registry.yaml` 的 `columns` 表（`:52-62`）**仍无** `date`/`datetime`（T-D1 未完成）。
（T-D1 已加后端 `language.types`/`storage.column_types`/`action.cel_types`，见 `git diff templates/laravel.v2/target.v2.yaml`。）

### 5.3 结果

| 场景 | 命令要点 | 改前 | 改后 |
|---|---|---|---|
| 前端单独渲染（`vue.v2`） | `--backend "" --frontend vue-tdesign` | 红：`page /tickets/create: field closed_on: … widgets.date is not registered` | **GREEN** |
| 前端单独渲染（`vue-cap.v2`） | `--backend "" --frontend vue-cap` | （同型） | **GREEN** |
| 全量（后端+前端） | 默认 `--backend laravel` | 红：`columns.date`（后端） | 红：`columns.date`（**仍然后端**，非前端） |
| 全量（`templates` 副本补齐后端 `columns.date/datetime` 后） | `-templates /tmp/td2-templates` | — | **GREEN** |

**产物片段（`vue.v2` / `vue-cap.v2` 均同）**，`frontend/src/views/TicketForm.vue`：

```vue
  closed_on: '',
  resolved_at: '',
      …
      <t-form-item label="关闭日期">
        <t-date-picker v-model="form.closed_on" format="YYYY-MM-DD" value-type="YYYY-MM-DD" style="width:100%" />
      </t-form-item>

      <t-form-item label="解决时刻">
        <t-date-picker v-model="form.resolved_at" enable-time-picker format="YYYY-MM-DD HH:mm:ss" value-type="YYYY-MM-DD HH:mm:ss" style="width:100%" />
      </t-form-item>
```

`setup`/`mount` 体为空（与 string 一致），`init` 体两行如 `closed_on: ''`。`load()` 亦生成 `form.closed_on = data.closed_on`。

**副本全量 GREEN 的旁证**（证明「前端半完整、只差后端」）：
- migration：`backend/database/migrations/20000101000000_02_create_tickets_table.php:20` `$table->date('closed_on')->nullable();`、`:22` `$table->dateTime('resolved_at')->nullable();`
- Request：`StoreTicketRequest.php:27-28` 两个 `['nullable','string','max:255']`
- 前端：如上 `t-date-picker`

### 5.4 卡点与依赖（如实）

- 前端半：**已完成并实渲染通过**（`vue.v2` + `vue-cap.v2` 均 GREEN）。
- 真实**全量**端到端仍**红**，唯一红点是**后端** `templates/laravel.v2/overlays/registry.yaml` 的 `columns.date/datetime`（T-D1 域）。
  ⇒ 需 **T-D1** 在 3 个后端 target 补 `columns` 条目（+ 对应后端列片段文件），全量即可闭合。
- 我**未**改 `templates/*/target.v2.yaml`、后端目录、`internal/**`。

---

## §6 基线三要素 + 取样全集

### 6.1 基线三要素（均**不带** `--level`；二进制 = 本批重建）

| 口径 | 命令 | 改前 | 改后 |
|---|---|---|---|
| 单跑 | `scc conformance --extension analytics.x6` | T0 **109 passed / 0 skipped** | T0 **109 passed / 0 skipped** |
| 裸跑 | `scc conformance` | T0 **50 passed / 0 skipped** | T0 **50 passed / 0 skipped** |

⇒ 数字**未变**。（任务书裸跑写「50 passed」，实测含 `0 skipped`，一致。）

### 6.2 `go test ./...`

- **全绿**：`cmd/…`、`internal/analytics`、`internal/bir`、`internal/compile`、`internal/lower`、`internal/pass`、`internal/pattern`、`internal/presentation`、`internal/projection`、`internal/render`、`internal/render/pipeline`、**`internal/render/v2`**、`internal/tir2`、`internal/conformance` 之外的包…
- **2 红**（**非本批引入**），均在 `internal/conformance/closedset_v2_test.go`（该文件由并行批新增，`git status` 显示 modified）：

```
--- FAIL: TestV2FieldTypeTemporalClosedSet (closedset_v2_test.go:227)
    … value date: entity Item: field probe: overlays/registry.yaml: columns.date is not registered
    (registered: bigint, boolean, decimal, enum, id, integer, principal, reference, string, timestamp)
--- FAIL: TestV2FieldTypeTemporalRejectsOutOfSetValue (closedset_v2_test.go:249)
```

⇒ 红因是**后端** `columns.date`（T-D1 域），**不是**前端四表。`go test ./internal/render/...` **全绿**。
⇒ 这两条断言要转绿，需 **T-D1** 补后端 `columns.date/datetime`（此后才会走到我的前端表，而我的表已就绪，见 §5.3 副本实验）。

### 6.3 取样全集（我跑了什么、如何枚举）

- 扩展由目录枚举：`conformance/extensions/` 下有
  `actions.x6` · `service.x6` · `reporting.x6` · `analytics.x6` · `presentation.x6` · `wire.x6`（另 `targets.x6` 由 `cmd/scc/main.go:237` 列为可用 id）。
- 我**按基线口径**只跑了 **`analytics.x6`** 单跑 + 裸跑（覆盖 level-1 + level-2）。
- 其余扩展（`actions.x6` 等）我**尝试过**，但 `actions.x6` 那次被执行环境 **SIGTERM（exit 137）终止**（疑触发 npm/T1 前端检查），
  ⇒ **未取数**。本报告**不**声称其余扩展无回归。

---

## §7 我改了什么、我没改什么

### 7.1 改了（全部在工作区，未 commit）

1. `templates/vue.v2/overlays/registry.yaml` — 四表各 +`date`/`datetime`（共 8 行）。
2. `templates/vue-cap.v2/overlays/registry.yaml` — 同上 8 行。
3. 新增 `templates/vue.v2/overlays/fields/date/`、`fields/datetime/`（各 4 文件）。
4. 新增 `templates/vue-cap.v2/overlays/fields/date/`、`fields/datetime/`（各 4 文件）。
5. 本报告 `docs/planning/integrate-sc-mini/reports/R29-TD2-frontend-registry.md`。

### 7.2 没改（显式，含原因）

- **`templates/*/target.v2.yaml`**（含 `vue.v2` / `vue-cap.v2`）：属并行 **T-D1**；本批依赖它（`language.types`）但 T-D1 已代加。
- **`templates/gin.v2/**` · `laravel.v2/**` · `laravel-cap.v2/**`**：属 **T-D1**。
- **`internal/**`**：属 **T-C / T-D1**（`internal/render/v2/registry.go`、`context_frontend.go` 只读）。
- **v1 前端 target `templates/vue/` · `templates/vue-cap/`**：**未做**。理由：本批范围明写「两前端 = `vue.v2`/`vue-cap.v2`」；
  v1 为 legacy 管线（默认走 `PipelineV2`）。⚠️ **风险登记**：v1 也有 `widgets/field_init/field_setup/field_mount` 表
  （`templates/vue/overlays/registry.yaml`、`templates/vue-cap/overlays/registry.yaml`，`Grep ^widgets:` 命中），
  且 BIR 运行时现在接受 `date`/`datetime` ⇒ 若仍有路径走 v1 前端 + 声明日期字段，会在 v1 `Preflight`
  （`internal/render/pipeline/crud_frontend.go:94-98` → `internal/render/overlay_registry.go:189-205`）**红**（响亮失败，非静默）。
  **是否需补 v1，请 lead/owner 裁决。**
- **analytics 语料与 golden**（T-E）、**`duration` / `link_days` / `per` / `compare`**：全部另批。
- **`schemas/**`、`spec/**`、`conformance/**`、`examples/**`**：未动。

### 7.3 未做项

- 未跑 `--level 2`（typecheck）；未跑其余扩展；未做 v1 前端；未 `git add`/`commit`。

---

## §8 证据边界

**实测（可直接采信，附命令/实读）**：

- 结构对账（§1）：`ls` / `find` / `diff -r`（fields 目录逐字节相同）/ 逐文件实读。
- 闸门三问（§2.1）：实读 `registry.go:157-245/272-316`、`context_frontend.go:661-672/807-827`、`target.go:506-508`；
  `LoadRegistry` 不查四表（实读确认无该逻辑）。
- 变红实验（§2.2）：**真实 target + 真实编译**，删键与坏路径两式各得失败原文；还原后 GREEN。
- 既有单元级证明：`pipeline_frontend_test.go:278-287`（实读）。
- 组件库 = TDesign：实读两 `package.json:14` 与既有片段。
- 渲染验证（§5）：两前端单独渲染 GREEN + 产物片段实读；副本全量 GREEN + migration/Request 实读。
- 基线（§6.1/6.2）：实跑命令 + `go test ./...` 输出。

**静态阅读 / 外网（强度上限 = 倾向，不得写成「必然」）**：

- `<t-date-picker>` 及 `enable-time-picker` / `format` / `value-type` / `mode` 的确切语义与默认值：
  **外网文档**（TDesign 仓库自带 md），**本机未验证**（无 node_modules、未跑 typecheck、无仓库内先例）。
- Go layout → dayjs token 的映射（`2006-01-02`→`YYYY-MM-DD` 等）：**推断**。
- 「TDesign 1.13 是否支持 `value-type`」：**未验**。
- v1 前端若不补会红：**静态推断**（读 v1 Preflight 代码），**未**用 v1 管线实跑验证。

**结论强度纪律**：§4 的控件形态已按上表标注为「组件库依据 + 外网文档 + 推断」，**不是**本机验证过的实现；
§5 前端半为**实测 GREEN**；真实全量端到端**仍红在后端 `columns.date`（T-D1 域）**。
