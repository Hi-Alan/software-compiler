# 待决事项汇总 —— 请第三方顾问评审

> **给外部顾问的说明**：本文档**自包含**，不要求读者了解本项目历史。
> 所有技术事实均标注 `文件:行号`，**可独立复核**。
> 若某条结论您认为与代码不符，**请直接指出** —— 本项目历史上 lead 的断言被 agent 实测推翻 **4 次**，
> 您的反驳会被认真对待（见 §6「本项目的纠错记录」）。

> **状态（2026-10-18，代码复核；行号锚点 = HEAD `fa84f8b`）** —— ⛔ **仍不是**「§2 四问已全部裁决」。
> ⚠️ **判定口径**：以 **committed 代码**为准。工作区存在**未提交的在途改动**（见本节末条），
> 该改动会改变 ① 与 ②，但**未入库**，故不计入下面的状态。
> - **① 仍成立：PS 不能声明新页面。** HEAD 的 `internal/prespec/types.go` **无 `path`/`api` 字段**
>   （`git show HEAD:internal/prespec/types.go | grep -n 'Path string'` 零命中；`:23` 原文 *"pages
>   derived from CapIR/Pattern, **never from this spec**"*）；`internal/presentation/spec_v2.go`
>   **无 `projectPagesV2`**；`internal/presentation/spec.go` 无 path/api 校验；schema 亦无该二键。
>   `capir.PageCap{` 的生产字面量只在 pattern：`internal/pattern/crud.go:105,121,132`、
>   `internal/pattern/search.go:176` ⇒ **无 PS→`PageCap` 管线**。
> - **② 仍成立：前端每实体一个 Form 组件。** `internal/render/v2/context_frontend.go:90` 的
>   `frontendPageComponent(t *Target, kind, entity string)` 签名**只吃 `kind`+`entity`（无 stem）**，
>   调用点 `:642` / `:795` / `:860` ⇒ 组件名由「实体 + 页类型」决定。`FrontRouteView`（`:73`）
>   本身已是逐页（`:35` 注释「ONE PER PAGE of the frontend IR」），但**组件仍是每实体一个**。
> - **③ 已变：路由模板逐页枚举，不再拼 `/create`。** `templates/vue/overlays/scc_routes.ts.jet`
>   （HEAD）为 `{{- range .Routes }} { path: '{{ .Path }}', component: {{ .Component }} }`，
>   `templates/vue-cap/overlays/scc_routes.ts.jet` 同形；渲染层的**按路径推断**已消失
>   （`strings.Contains(p.Path, "/create")` 在非测试 Go 中零命中），create/edit 改读页的 `Mode`
>   （`context_frontend.go:809,821,838`）。
>   ⚠️ 准确说：`/create` 与 `/:id/edit` 作为**页面自身的 path** 仍由 pattern 生成
>   （`internal/pattern/crud.go:126,137`）—— 那是「页面在哪」的定义处，不是渲染层「这页是 create 还是 edit」
>   的推断处；两者的区别正是 ③ 的变化点。
> - **仍开放**：**Q2**（`api` 能否省略/简化 —— HEAD 连 `path`/`api` 字段都没有，见上）；
>   **Q3**（DP 是否唯一产出 API：`capir.APICap{` 仍只在 `internal/pattern/crud.go:154`/`search.go:162`）；
>   **Q4**（crud 页能否由 PS 简化声明）。
> - **引用已漂移（正文行号勿盲信）**：Q1 正文的 `context_frontend.go:410` `Contains(..."/create")`
>   **已不存在**，判定改读 `p.Mode`；`prespec/types.go` 的 *never from this spec* 现为 `:23`
>   （旧文写的 `:16` 已偏）。R22/R23 为**评审**，R24 记 Q4 **owner 未裁** —— 勿与 S6a 的
>   Q1/Q4（D-37/D-44 → `PRES-070`/`023`）混号。
> - **owner 方向（PROGRESS §14–§16）**：PS 声明页面、只引用既有端点；`path`+`api` 双声明 +
>   简化形态 —— **HEAD 一项未实现**，§2 论证仍有效。
> - ⚠️ **在途未提交改动（不计入上述判定，但读者必读）**：`git diff --stat` 显示工作区已改
>   `internal/prespec/types.go`（+`path`/`api`）、`internal/presentation/{spec.go,spec_v2.go}`
>   （+`projectPagesV2` 附加页投影）、`internal/render/v2/context_frontend.go`（+`pageStems` 按页分配
>   组件）、`schemas/presentation.spec.schema.yaml`、`templates/vue{,-cap}/target.yaml`，并新增
>   `internal/compile/ps_extra_page_test.go`。**该批一旦合入，① 与 ② 都会翻转**（PS 可声明附加页、
>   组件按页而非按实体）。⇒ 合入后必须按新提交重核本节。
> - **§8 C2**：已合入主线 **`37c2d2b`**（`target.yaml`、模板去 `.v2`；现 `templates/` 仅
>   `gin laravel laravel-cap vue vue-cap`）；§8.0–§8.1 的「兄弟阻塞 C2」为**历史**，见 §8.1 末段。

---

## 0. 一页纸摘要

本项目是一个**编译器**：把业务描述（BIR）编译成后端/前端代码。有一层叫 **PS（Presentation Spec）**，
用于描述「页面长什么样、显示哪些字段」。

**当前卡在一个架构问题**：owner 发现业务上需要「一个实体有多个 form 页面」，
但当前设计**只允许每个实体固定两个 form 页**（create + edit）。

**根本障碍（HEAD `fa84f8b`）**：页面目前**只能由代码里的 pattern 生成，PS 不能声明页面**
（`internal/prespec/types.go:23` 原文：*"pages derived from CapIR/Pattern, **never from this spec**"*；
HEAD 的 `View` 结构体**没有 `path`/`api` 字段**）。

已裁定的方向是：**让 PS 能声明页面，但只允许引用既有端点**。
本文档列出**由此引出的 4 个待决问题**，每个都给出选项、代价与判据。

> ⚠️ 工作区已有一批**未提交**的附加页实现（`prespec` 加 `path`/`api`、`presentation/spec_v2.go` 加
> `projectPagesV2`、`context_frontend.go` 加 `pageStems`）。它**尚未入库**，所以本节与 §2 仍按 HEAD
> 描述；合入后 ① 与 ② 需要按新提交重核——见文首状态块的「在途未提交改动」。

⏳ **请重点评审 §2 的 Q2 与 Q3** —— 这两个决定后续所有形态（Q1 已按选项 A 落地，
见该节「现状」；Q4 待 owner 拍板）。

---

## 1. 背景：已经裁定的部分（无需重新讨论）

### 1.1 `mode`（form 的 create/edit 归属）已挂到页面 ✅

- **决定**：`mode` 是**页面级**属性，落在 `capir.PageCap.Mode` → `tir2.Page.Mode`
- **依据**：参考项目 sc-mini 就是这样做的（`~/Projects/sc-mini/internal/tir/frontend.go:43`
  的 `Page.Mode`，被 6+ 处消费），常量 `ModeCreate/ModeEdit` 定义在 `capir/types.go:27-28`
- **已实现**（提交 `308a7e1`）：20 个 golden 文件新增 168 行，**全部是 `mode: create|edit`**
- **一致性**：wire 层已改读 `page.Mode`（`internal/projection/wire/wire.go:553`），
  **停止按路径推断**

✅ **渲染层也已跟上（2026-10-18 复核，HEAD）**：`internal/render/v2/context_frontend.go:809` 的
种子页选取与 `:821`/`:838` 的 create/edit 筛选**都读 `p.Mode`**，`:890-893` 的 `samePageRendering`
按 `Path`+`Mode` 判同一组件；`strings.Contains(p.Path, "/create")` 这类**按路径推断**在非测试 Go 中
零命中（`/create` 仍作为页面自身 path 由 `internal/pattern/crud.go:126` 生成 —— 那是定义处，不是推断处）。
⇒ 原「渲染层还没跟上（`:410` 仍用 `strings.Contains(p.Path, "/create")`）」一条**已不成立**，见 §2 Q1。

### 1.2 验证规则分层 ✅（方向已定，具体设计待决）

owner 明确：**「假设 BIR 没有规定字段 a 必填，但在 form1 可以要求字段 a 必填；
即 PS 可以有更多约束，两者分层」**

⇒ **PS 的约束集 ⊇ BIR 的约束集**（对同一页面而言），**PS 只能加严，不能放松**。

✅ **好消息**：BIR 侧已有成熟约束载体可复用
（`internal/bir/types.go:260` 的 `Constraint`，其 `ConstraintPredicate`（`:274`）
含 10 个闭集算子：`is_empty/is_not_empty/equals/not_equals/is_true/is_false/
one_of/ref_is_sentinel/greater_than/less_than`）
⇒ **必填性 = `is_not_empty`，已有现成表达**。
⚠️ 但 **PS 视图层目前完全没有校验规则载体**（`prespec/types.go:19-31` 全文
`grep -iE 'valid|rule'` **零命中**）⇒ **需要新增**。

### 1.3 `GetKeys` 取并集 ✅（已论证）

多个 form 视图都贡献 `GetKeys` 时**取并集**，理由：
- `GetKeys` 的定义是**「item 响应携带的键」**（`internal/tir/tir.go:216` 原文：
  *"GetKeys the keys an **item response** carries"*；旧文引的 `internal/tir2/tir2.go:209`
  是 C1 改名前的路径，`internal/tir2/` **已不存在**）⇒ 它是 **API 响应契约**，
  而非「某个 form 的字段集」⇒ 取交集会让它降格为「所有 form 的公约数」
- **取交集会产生静默失败**：某字段只被一个 form 预填时 ⇒ detail 响应缺它
  ⇒ form 渲染空白且**无任何报错**（该失败形态在 `wire.go:504-507` 有原文描述）

---

## 2. ⏳ 待决问题（请评审）

### Q1 🔴 `path` 的语义归属：谁决定「这是 create 页还是 edit 页」？

**现状（2026-10-18，HEAD `fa84f8b`）**：⚠️ **下表列出的 `:410` 行已不存在**。create/edit 判定现在读
**页的 `Mode`**：`internal/render/v2/context_frontend.go:809`（`seed.Mode != "create" && p.Mode == "create"`
选种子页）、`:821`（`p.Kind != "form" || p.Mode != "create"`）、`:838`（`p.Kind != "form" || p.Mode != "edit"`）；
`:890-893` 的 `samePageRendering` 明确「Path 与 Mode 相同才算同一个组件」。
全仓非测试 Go 代码中**按路径推断 create/edit**的写法（`strings.Contains(p.Path, "/create")`）零命中；
`/create`/`/:id/edit` 作为**页面自身 path** 仍由 `internal/pattern/crud.go:126,137` 生成（定义处，非推断处）。
路由由 `FrontRouteView`（`:73`，注释 `:35`「ONE PER PAGE」）**逐页**产出。⇒ **本节 A/B 取舍已按 A
（改读 `p.Mode`）落地**，Q1 不再是开放项；下方表格保留为决策前记录。

**背景**：owner 说「`tir2.Page.Path` 会在构建前端路由时消费」——这**证实了 lead 之前
「Path 无消费方」的判断是错的**。

**当前状况（lead 已逐点核实）**：

| 消费点 | 位置 | 现状 |
|---|---|---|
| 路由生成 | `context_frontend.go:314-320` | `if p.Kind != "list" { continue }` ⇒ **只收 list 页** |
| 落地页 | `:321` | `LandingPath = ctx.Routes[0].Path` |
| 🔴 create/edit 判定 | `:410` | `strings.Contains(p.Path, "/create")` —— **仍按路径** |
| wire 契约反查 | `:537/570` | 据 `Path` 反查 |

⚠️ **问题**：随着 `mode` 已经挂到页面，`:410` 这处按路径判定**是否应改为读 `p.Mode`**？

| 选项 | 说明 | 代价 |
|---|---|---|
| **A** | `:410` 改读 `p.Mode`（与 wire 层统一） | 小改；但 ⚠️ 需确认 `:410` 的判定是否**只**为「选 create 页作组件模板」 |
| **B** | 保留按 path 判定 | 零改动；但 ⚠️ **留下第二处 mode 判定**（判据：同名不同源） |

**请评审**：A 与 B 的取舍。⚠️ 特别是——**如果 PS 将来能声明任意 path 的页面，
按路径判定 `"/create"` 这个约定是否还成立？**

---

### Q2 🔴 「api 公用 ⇒ 允许简化声明」的具体形态

**现状（2026-10-18，HEAD `fa84f8b`）**：⚠️ **Q2 在 HEAD 完全未实现** —— PS 的 `View` **没有
`path`/`api` 字段**（`git show HEAD:internal/prespec/types.go | grep -n 'Path string'` 零命中），
`internal/presentation/spec.go` 无相关校验，`schemas/presentation.spec.schema.yaml` 亦无该二键。
⇒ HEAD 上「api 公用能否简化」无从谈起：**先得有 `path`/`api`，才谈得上简化形态**。

⚠️ 工作区那批**未提交**实现选的是「显式成对、不推导」（`internal/presentation/spec.go:113-117`：
只写一个即报错，`api` 明确 *not inferred from the entity*，且只允许出现在 `kind: form`），
即下表 **C 的严格版**；owner 原话要的 **A（可省略、按 entity 推导）在该在途实现里同样未落地**。
⇒ 本条待裁对象（待该批合入后）：**是否要在「显式成对」之上再引入 A/B 的简化形态，
以及推导规则出错时如何被看见**。

**owner 原话**：「『PS 声明页面』时，`path` 和 `api` 应都声明，
**若 api 公用的，允许简化声明**；也可由 data projection 具体实现专用 api」

⚠️ **「简化」的具体形态未定**，这决定 schema 是否需要推导规则：

| 选项 | 形态 | 风险 |
|---|---|---|
| **A** | `api` 可省略，编译器按 `entity` 推导默认 api 名 | ⚠️ **引入隐式约定**（本项目对隐式约定敏感） |
| **B** | `api` 必填，但允许写枚举值（如 `default`）表示「用默认的」 | 显式，但多一层间接 |
| **C** | 不简化，一律显式写全 | 最简单；⚠️ 但 owner 明确要「允许简化」 |

**背景事实**：页面找端点靠 `page.API`（不是 path），且**未命中已经报 WIRE-001**
（`internal/projection/wire/wire.go:258-263`）
⇒ **「只许引用既有端点」这条约束本仓已实现**，无需新增校验。

**请评审**：A / B / C，以及**推导规则出错时如何被看见**。

---

### Q3 🔴🔴 「专用 api 由 DP 实现」= 补充，还是唯一来源？

**现状（2026-10-18，HEAD `fa84f8b`）**：⚠️ **仍未裁**。`capir.APICap{` 的生产字面量**全仓只有两处**，
且都在 pattern 层：`internal/pattern/crud.go:154`、`internal/pattern/search.go:162`；
`internal/projection/` 侧**零生产点**。⇒ 下表解读 **A（补充）是当前事实**，
「B（DP 唯一来源）」既未被采用、也未被否决。

**owner 原话**：「也可由 **data projection** 具体实现专用 api」

⚠️ **这是本轮最关键的歧义**，两种解读的改动面差一个数量级：

| 解读 | 含义 | 改动面 |
|---|---|---|
| **A. 补充** | crud pattern 继续生成默认 `APICap`；DP **额外**产出专用 api | 小；两套并存 |
| **B. 唯一来源** | 🔴 **`capir.APICap` 改由 DP 产出**，`crud` 不再生成 | **大**；须改 `internal/pattern/crud.go:153-157` |

⚠️ **B 的额外影响**：`APICap` 当前携带 `Name`/`Entity`/`Base` 三个字段，
由 crud 用 `resourcePath(e.Name)` 推导（`crud.go:99`）⇒ **改成 DP 产出意味着
资源路径推导规则要迁到 DP 层**。

**请评审**：A 还是 B？⚠️ 若 B，还需回答：**DP 侧是否已有能力表达「一个页面用专用 api」？**

---

### Q4 ⚠️ 「crud 生成的页面」要不要也让 PS 声明？

> 🔁 **2026-10-18 复核（HEAD）：下方「背景机制」图示已过期。** 当前事实是：
> `context_frontend.go:35` 的 `Routes` 注释为「ONE PER PAGE of the frontend IR」，`:657` 逐页 append
> `FrontRouteView`（组件名由 `frontendPageComponent(kind, entity)` 定，`:90`），
> 路由模板 `templates/{vue,vue-cap}/overlays/scc_routes.ts.jet` 只剩 **2 份**（`.v2` 目录随 C2 消失），
> 内容是 `{{- range .Routes }} { path: '{{ .Path }}', component: {{ .Component }} }` ——
> **没有 `/create`、`/:id/edit` 字面量**。⇒ 「模板从 list 页展开三条路由」这一步**已经不存在**；
> Q4 的剩余问题是「**同一实体多个 form 页时组件仍按实体去重**」（`:90` 无 stem 参数），
> 而不是「路由拼不出来」。下方图示与「三处写死」中第 2、3 处均属历史。

**背景机制（2026-10-12 记录，理解当时的代价；现状见上框）**：

```
context_frontend.go:314-317   if p.Kind != "list" { continue }   ⇒ .Routes 只收 list 页
        ↓
templates/vue.v2/overlays/scc_routes.ts.jet:9-12
        {{- range .Routes }}
          { path: '{{ .Path }}',          → List 组件 }
          { path: '{{ .Path }}/create',   → Form 组件 }
          { path: '{{ .Path }}/:id/edit', → Form 组件 }   ← 🔴 模板字面量
        {{- end }}
```

⚠️⇒ **模板从「一个 list 页」展开出「三条路由」，完全不读 form 页信息**
⇒ **模板层根本不知道 `/customers/:id/addressEdit` 这种页存在。**

⚠️⇒ **「每实体恰好两条 form 路由」被写死在三处**：
1. `internal/pattern/crud.go:118-138`（生成两页）
2. 🔴 `internal/render/v2/context_frontend.go:410-415`（按 entity 去重 + path 判定）
3. 🔴 `templates/vue.v2/overlays/scc_routes.ts.jet:11-12`（模板字面量）

⚠️⇒ **不改后两处 ⇒ 新页面「有组件、无路由」，而编译仍然成功**
⇒ **这是「一个不报错的错误」的完整形态**：用户拿到编译成功但功能缺失的产物。

⚠️ **模板副本**（**现状 2026-10-18：只剩 2 份** —— `templates/vue/overlays/` 与
`templates/vue-cap/overlays/`，`.v2` 目录已随 C2 删除）：原记录为
`templates/{vue,vue.v2,vue-cap,vue-cap.v2}/overlays/scc_routes.ts.jet` 共 4 份、两份 `.v2` 逐字节相同
⇒ 当时「改 v2 必须同步改两份」的约束**已随目录合并消失**。

**owner 第三问**：「crud 的相关页面，若没有特殊情况，是否允许 PS 简化的方式声明？」

**lead 的核实结论**：✅ **能且必须** —— 因为 PS 若要声明 `/addressEdit`，
**模板必须从「展开」改成「逐页枚举」** ⇒ **那时所有页面（含 crud 生成的）都必须能被表达**。
⇒ **「简化」的真实含义不是「PS 可以少写」，而是「crud 页由编译器补全、PS 只声明额外的」。**

⚠️ **但由此产生一个必须回答的问题**：

| 问题 | 选项 |
|---|---|
| **同一页面被声明两次怎么办？**（PS 声明了 crud 也生成的页） | ⛔ **不能靠「后写覆盖前写」**（那是静默失败）⇒ 需显式规则：报错？还是允许覆盖并要求显式标记？ |
| **`.Routes` 要不要收 form 页？** | 若模板改逐页枚举 ⇒ form 页的 path 必须进载体（现在被 `:314` 排除） |

**请评审**：crud 页与 PS 页**并存**的规则，以及重复声明的处理方式。

---

## 3. 我方已知的风险（请一并评审）

| # | 风险 | 依据 |
|---|---|---|
| R1 | ⚠️ **「既有产物变化」是静态推演，未实测** —— B1 批零实现代码、零测试运行。frontend IR 预期 0 页变，但**前端渲染 golden 会变多少未做探针** | `reports/B1-ps-page-design.md` D6 |
| R2 | 🔴 **`kind: api` 视图全仓 0 实例** —— 有代码（`psdriven.go:168`）、零 fixture、**零回归保护** | lead 实测 + B1 两段复证 |
| R3 | ⚠️ **`ps:*` 七条 pending 一条未删**（`lower.go:227-235`） | R16/R17 批次登记 |
| R4 | ⚠️ **`entities.go:271-275` 的「one set, two names」不变量随输入形态而变**（基线路径真、PS 驱动路径假） | R19 agent 指出，lead 已复核 |

---

## 4. 项目纪律（请据此评估我们的方案是否合规）

1. ⛔ **不得注册「永不 raise 的诊断码」** —— 登记了但永不触发的码，在 spec 里被列为证据 = **假证据**
2. ⛔ **不得削弱已有检查** —— 「一个不报错的错误更贵，它不需要维护者同意就能造成损害」
3. ⚠️ **登记「已覆盖」前必须塞垃圾** —— 闸门变红才算数；**绿而空的闸门比不交付更坏**
4. ⚠️ **⚠️ 结论强度不得超过证据强度** —— 不用「都必然/一定」，除非真的穷举过
5. ⚠️ **「没采到」≠「不存在」** —— 否定性结论要两段复审：①确认「确实没有」②**确认「检索手段本身有效」**
6. ⛔ **「观察到一个消费者丢弃了输入」≠「该输入非法」** —— 设计唯一性/合法性约束前**必须穷举消费者集合**
7. ⚠️ **只改一层不等于改全仓** —— 改「某字段的判定归属」时**必须穷举该字段在所有层的消费点**

---

## 5. 参考项目 sc-mini 的做法（若你们熟悉它）

本项目的基线来自 sc-mini（`~/Projects/sc-mini`）。几个关键事实：

| 事实 | 位置 |
|---|---|
| `mode` 挂在 `tir.Page`（**页面级**，非视图级） | `internal/tir/frontend.go:43` |
| 常量 `ModeCreate/ModeEdit` 定义在 **CapIR 层** | `internal/capir/types.go:27-28` |
| **视图 ID 本身 mode 化**：`viewID(entity,kind,mode)` | `internal/pass/expand.go:499-505` |
| **sc-mini 根本没有 `findView`**（grep 零命中） | ⇒ 它的**视图就是页面**，PS 从不参与页面选择 |
| wire 层按含 mode 的 `ViewID` 分流 | `internal/pass/wire_readshape.go:106` |

⚠️ **重要差异**：sc-mini **不支持**「一个 mode 下多个 form 视图」
（`viewID` 天然唯一）⇒ **owner 描述的场景是 sc-mini 没有的**，
本项目要么偏离基线，要么需要 sc-mini 未曾解决的问题的新设计。

---

## 6. 本项目的纠错记录（供您判断我们的结论可信度）

**lead 在本次会话中被 agent 实测推翻 4 次**，全部成立：

| # | lead 的断言 | 实测 |
|---|---|---|
| 1 | 闸门在 `wire_readshape.go` | **该文件不存在** |
| 2 | 「全仓 PS 输入只有 2 处」 | 实为 **11 处/7 文件** |
| 3 | 「`tir2.Page.Mode` 字段不存在」 | **早已存在**（注释 `Not emitted yet`） |
| 4 | 「R21 后 `Path` 几乎无消费方」 | **`context_frontend.go:410` 仍在消费** |

⇒ **本项目的经验是：静态阅读只能支持「可能/倾向」，不能支持「必然」。**
若您的评审与我们的文档冲突，**请以代码为准，并指出我们的推理链断在哪一步**。

---

## 7. 建议的回复格式

请针对 **Q1 / Q2 / Q3 / Q4** 分别回答：

1. **结论**：选哪个选项，或提出第四个选项
2. **理由**（1–3 句）
3. **您认为我们漏掉的风险**（如果有）

⚠️ 若您认为某个问题**不该由架构层决定**、而应由更下游（渲染层/运行时）决定，
**请直接说** —— 这本身就是有价值的评审意见。

---

**关联文档**（若需更多上下文，均在本仓库）：
- `docs/planning/integrate-sc-mini/PROGRESS.md` —— 执行进度与全部裁决记录（§3 是待裁决汇总）
- `docs/planning/integrate-sc-mini/reports/B1-ps-page-design.md` —— 本轮设计取证（604 行）
- `docs/planning/integrate-sc-mini/reports/R16-decision-dossier.md` —— `mode` 与 `GetKeys` 的决策证据

---

## 8. B 级攒批（不阻塞当前工作，待兄弟会话协调后派发）

> **级别声明**：本节各条均为 **B·攒批**（依据 `AGENTS-02` §4：需 owner 判断但**不阻塞当前批次**）。
> **C2 改名**：✅ 已于 **`37c2d2b`** 合入（见 [PROGRESS.md](PROGRESS.md) §0、`reports/C2-rename-target-v2.md`）。下列 §8.0–§8.1 保留为决策前论证。

### C2 — C 批改名第二部分：`target.v2.yaml` + 模板目录（✅ 已合入 `37c2d2b`；以下为历史）

### 8.0 C2 — 历史：曾 🔴 阻塞兄弟会话

**背景（自包含，不要求了解本轮历史）**：C 批 = 把 v2 资产从 `tir2`/`.v2` 命名洗回干净命名。第一部分 **C1**（包路径 `internal/tir2`→`internal/tir` + IR golden `*.ir.v2.yaml`→`*.ir.yaml`）已派发且**不碰兄弟在途文件**。第二部分 **C2** 涉及：`target.v2.yaml`→`target.yaml`、`templates/<name>.v2`→`templates/<name>`、`internal/render/v2/discover.go:29`（用 `.v2` 后缀发现模板目录）、`target.go:60`（`manifestName`）、`action_vocab.go` 的 `.v2` 拼接，以及 **`internal/conformance/targetlayer.go:27,155` 的 `target.v2.yaml` 引用**。

**阻塞点**：`targetlayer.go` 被**兄弟会话长期在途占用**（约 30 行未提交改动，属 conformance target-layer 工作，非本线产物）。C2 必须改该文件的 `.v2` 引用，但兄弟的其它在途改动不能丢 ⇒ **C2 在兄弟合入/释放 `targetlayer.go` 前无法独立完成**（侦察报告 T1 R3）。

**为何 B 级不升级**：不阻塞 T1/T2/C1；属排期/协调依赖，非不可逆或对外契约变更。

**请评审 / 解锁输入**：兄弟会话何时合入 `targetlayer.go`？合入后由 lead 派 C2（隔离 worktree，同 C1 流程；stage-0 门禁须含**真实模板渲染测试**兜底 R1/R2——`discover.go:29` 与 `target.go:60` 是「编译过但运行时全灭」陷阱）。

**依据**：`docs/planning/integrate-sc-mini/reports/T1-c-batch-rename-scope.md` §5.4 / §6 R1·R2·R3。

### 8.1 复核修正（2026-10-15 续）：阻塞强度降级

实测 `targetlayer.go` 仅 line 27 注释引用 `target.v2.yaml`（无 `:155`），兄弟在途 +30 行为 SIGKILL/OOM 处理、不触该注释。⇒ C2 与兄弟冲突面极小，由「硬阻塞」降为「弱协调」；仍建议兄弟合入后派发以免工作区噪声，但不再机制性阻塞。C1 已证明不碰 `targetlayer.go`，可先闭环。C2 解锁后仍须含真实模板渲染测试兜底 R1/R2（`discover.go:29` / `target.go:60` 是「编译过但运行时全灭」陷阱）。

---

### 8.2 SKILL.md 的 once 策略（S7a-2b 收尾项之一）

#### D1 要你判什么

裁定 `scc analytics` 产出的分析 skill 文件（`.agents/skills/*-analytics/SKILL.md`）是「**once 文件**」还是「**每次重写**」，并一并裁定是否把 `--subject` 编入 skill。

#### D2 现在什么状态

- S7a-2b 的 `catalog.json` 投影已交付，但 `SKILL.md` 生成**未做**；全仓 `.agents/` 目录**零条目**（【实测】`git ls-tree -r HEAD | grep -E '^\.agents/'` 计数 = 0）。
- 报告原文记：`SKILL.md` 每 app 一个文件，而 catalog 的字段表按 **subject** 分叉，故「once 还是每次重写」取决于是否把 `--subject` 编入 skill（【实测】`reports/R22-s7a2b-catalog.md:90`）。
- 报告倾向 skill 为 once（静态词汇 + 用法）、字段表不内联、运行期按 subject 取 catalog，并**明写「此判断需 owner 确认」**（【实测】`reports/R22-s7a2b-catalog.md:91`）。

#### D3 各条路通向哪

| 选项 | 具体做什么 | 代价 | 可逆性 |
|---|---|---|---|
| A once | skill 只写静态词汇与用法，字段表运行期由 catalog 按 subject 取 | 运行期多一次 catalog 读取；skill 不含字段表 | 生成器未落地，单点重生成 |
| B 每次重写 | 每次编译重写 skill 并内联当前 subject 字段表 | 产物随 subject 变动 ⇒ 破坏 once 契约；字段表出现第二份定义（skill 与 catalog） | 未提交，需改生成器 |

#### D4 我的推荐

A（once）—— 与项目「一份定义」（`AGENTS-02` §1）一致：字段表唯一真值留在 catalog，skill 只引用不复制。

#### D5 你不判会怎样

默认：我按 **A（once）** 推进，只落「静态词汇 + 用法」骨架并停在此，不内联字段表。
最迟：下一轮 S7a-2b 收尾批派发前；过了按默认走。

#### D6 什么现象算我选错了

若做法 B（每次重写）出现下述现象 ⇒ 说明 once 才对：同一 app 两次编译 skill 产物**逐字节不同**，或 skill 与 `catalog.json` 的字段表出现**分歧**（可观测：`diff` 非空 / 某 golden 变红）。

#### D7 回退需要什么

回滚点：`SKILL.md` 生成器尚未落地 ⇒ 回退 = 不合并该批（未提交）；代价：无需重跑闸门，仅重派。

#### 已裁（2026-10-15）

once 本体已在 `86dbe01` 落地。残留的版本戳 / `--force-skill` 由 **D-33** 闭合：不加。闭集变了，删掉该文件再编译。

---

### 8.3 catalog.json 字段表语义（S7a-2b 收尾项之二）

#### D1 要你判什么

裁定 `catalog.json` 的字段表采「**只列可查询字段**（连被拒字段名都不出现）」还是 sc-mini 的「**全列 + auth 标记**」。

#### D2 现在什么状态

- 本实现按「只列可查询字段」产出，已落 golden 并被 artifact 闸门钉住（【实测】`conformance/extensions/analytics.x6/expected/catalog.json` 存在；`git show --stat 21903f4` 含该 golden）。
- 报告记：该选择是 **agent 的解读**、非 owner 明确裁决；sc-mini 参考实现（`FormatCatalog`）反而**列出全部字段并加 auth 标记**，且改动很小（【实测】`reports/R22-s7a2b-catalog.md:94`）。
- 报告另记一处口径张力：`analytics.json` 的 `rejected_fields` **含**被拒字段名，而 `catalog.json` **完全不列**，两者口径不一致（【实测】`reports/R22-s7a2b-catalog.md:88`）。

#### D3 各条路通向哪

| 选项 | 具体做什么 | 代价 | 可逆性 |
|---|---|---|---|
| A 只列可查询（现状） | 维持现状：被拒字段连名字都不出现 | 编译诊断需从 `analytics.json.rejected_fields` 另取；须接受与 `analytics.json` 的口径差异 | 零改动 |
| B 全列 + 标记 | 列出全部字段，被拒者加 auth / basis 标记 | 改投影分支 `internal/analytics/catalog.go:181` + 重生成 golden + 重跑 `analytics.x6` | 单点改，可 revert 后重跑闸门 |

#### D4 我的推荐

A（只列可查询）—— 「不泄漏禁止字段」是 catalog 作为**授权面**交付物的硬要求；诊断留痕已由 `analytics.json` 承担。

#### D5 你不判会怎样

默认：我按 **A** 推进（维持现状），`catalog.json` 字段表不改。
最迟：下一轮 S7a-2b 收尾批派发前；过了按默认走。

#### D6 什么现象算我选错了

若出现下述现象 ⇒ 说明 B 才对：下游（skill / 运行时）为渲染「全字段视图」被迫回查 `analytics.json`，或出现「catalog 字段表缺字段导致运行期取数失败」的**可观测**错误。

#### D7 回退需要什么

回滚点：`internal/analytics/catalog.go` 未改动前 = 无副作用；若已改 B 则 revert 该分支 + 重跑 `analytics.x6`（当前 anchor 88/0）+ 重生成 golden。

#### 已裁（2026-10-15）

**A（只列可查询字段）**。代码与 golden 双向钉住，⛔ 不再按待决项处理：

- 代码：`internal/analytics/catalog.go:160` 的 `BuildCatalog` 对每个字段先取
  `snap.FieldVisibilityOf(entity, field, subject)`（`:181`），**非 `Visible` 直接 `continue`** ——
  被拒字段连名字都不进 `cat.Fields`（`:188` 才 append）。
- golden：`conformance/extensions/analytics.x6/expected/catalog.json` 即该形态（无被拒字段条目）。
- ⇒ 与 `analytics.json.rejected_fields` 的口径差异是**有意分工**（诊断留痕归 `analytics.json`，
  授权面不泄漏归 `catalog.json`），不是待修的不一致。
- 若将来改判为 B，改动点就是 `:181-183` 那处 `continue` + 重生成 golden，不涉及第二处定义。

---

## INDEX 机制 GAP（2026-10-19）

能力审计 INDEX §4.2 中 **GAP-INFRA-2…-10** 与 **STALE-INFRA/KERN/RPT**（17 条）已收成 owner 决策包，**未裁决**：

- **决策表**：[`reports/DECISION-2026-10-19-index-mechanism-gaps.md`](reports/DECISION-2026-10-19-index-mechanism-gaps.md)
- **已施工勿重复**：批 4.7（`spec/06` §5.3）· impl-9（PAT 双向闸门）· impl-8（`auth_trimmed`）
- **建议 owner 两枚章**：机制包（INFRA-2/3/6…） vs 陈旧包（STALE 映射/勘误）；见决策表 §3
- **closeout**：[`reports/cap-audit-impl-10-closeout.md`](reports/cap-audit-impl-10-closeout.md)
