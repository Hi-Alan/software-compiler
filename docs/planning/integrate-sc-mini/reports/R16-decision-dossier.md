# R16 决策证据档案（mode 缺省 / tir2.Page.Mode 投影）

**性质**：只读取证。本报告不裁决，只把「每个选项的后果」实测出来，供 owner 拍板。
**实验隔离**：全部实验在 `git worktree add --detach /tmp/r16-dossier c948f534299cbeacbf5ea21d2f97031d7498ec98`
的隔离副本中进行，检出 SHA = `c948f53`（「docs(progress): §41 R15 完成，form mode 已接入 L2」）。
主 worktree 未被改动（除本报告文件本身）。

---

## §0 给 owner 的一页纸

### 决策点 ①：`mode` 缺省该是什么？

**推荐：方案丙（缺省即报错，强制显式声明）。**

一句话代价：**要改 11 处 form 视图的声明（分布在 7 个文件），产物 byte-identical，全量测试 exit=0。**

为什么不是甲/乙：

- **方案甲（缺省 = create）**：实测在树上两处 fixture 上**键集合不变、只有顺序变**
  （`backend.ir.v2.yaml`/`frontend.ir.v2.yaml` 逐字节相同）。但它**不是无害的**：
  在「form 只授权部分字段」的夹具上它**真的把读契约撑宽**（`tier` 泄漏进 `GetKeys`，
  `TestV2NarrowsToTheDeclaredKeys` 红）。也就是说：**树上的 golden 之所以看不出差别，
  是因为夹具不够分叉，不是因为差别不存在**——这句话是那个测试自己的注释写的。
  甲还要吃 7 条测试红（6 条排序/契约噪音 + 1 条真实行为回归）。
  ⇒ 甲用「放弃 PRES006 强制力」换来「大部分情况看不出差别」，**方向是反的**。
- **方案乙（R15 现状，缺省 = edit）**：**三处 fixture 的 form 在语义上确实都是 edit**
  （见 §1.3 实测表），所以乙在今天的树上**没有一行产物是错的**。代价是纯前瞻性的：
  将来谁写一个 create form 而忘了 mode，GetKeys 会被无声撑宽——而**当前没有任何闸门会响**。

**若选甲**：树上的产物实际不变，但要接受 7 个测试红（其中 6 条是排序/契约噪音、1 条是真的撑宽），
并且未来的 create form 仍不会被强制声明，**同时丢掉 PRES006 这道唯一的闸门**。
**若选乙**：今天的产物全对，但把「漏写 mode」这个洞永久留在系统里，且无告警。

### 决策点 ②：`tir2.Page.Mode` 投影何时做？

**推荐：本批不做（维持 R15 的不作为），但把它降级为「已知分歧」而非「阻塞」。**

一句话代价：**§41.7 登记的三条阻塞里，第 1 条其实只差 1 行代码（`tir2.Page.Mode` 字段早已存在），
真正贵的是「mode 该从哪来」这个未决问题，而它已被一个新的、更硬的发现取代。**

**最重要的发现（推翻 lead 的前提）**：本仓里**「一个 PS form 视图对应两个页面」**——
`internal/pattern/crud.go:119-138` 在 create 与 update 都暴露时，生成
`/{path}/create` **和** `/{path}/:id/edit` **两个** `kind: form` 的 `PageCap`，
而 PS 侧只声明**一个** form 视图（crm 的 `customer.form.default` 对应 `/customers/create` 与
`/customers/:id/edit` 两个页面）。
⇒ **`mode` 在本仓不是「视图的属性」，而是「页面的属性」。** 一个 `mode` 值无法同时描述两个页面。
这使得「把 mode 投影到 `tir2.Page`」这个动作**在语义上就是错的**——除非先决定 mode 挂在哪一层。

**若现在就做**：需要 owner 先裁决 mode 的归属层（视图 vs 页面），这不是工程量问题。

---

## §1 决策点①：三方案实测对比

### 1.0 实测基线（口径必须先说清）

| 口径 | T0 compiler | T1 target | T2 behavior | 跳过 |
|---|---|---|---|---|
| 单跑 `--extension presentation.x6`（不带 `--level`） | 77 passed | 0 | 0 | 0 |
| 聚合（重复 `--extension` 六个） | 194 passed | 3 passed | 13 passed | 0 |

> ⚠️ **与 lead 给的基线（单跑 50 / 聚合 77）不一致。** 我在 SHA `c948f53` 上实测：单跑
> `presentation.x6` 是 **T0 77**，聚合六扩展是 **T0 194 / T1 3 / T2 13**。
> 「单跑 50」这个数我在本次实验中**没有复现出来**（未找到能得出 50 的口径）。
> 复算命令见 §3.1。本报告所有结论都基于上表这一行实测值。

基线 `go test ./...`：**19 个包 ok，0 失败**。

### 1.1 三个方案的影响面（实测，非推测）

| | 方案甲（缺省=create） | 方案乙（现状，缺省=edit） | 方案丙（强制声明） |
|---|---|---|---|
| 代码改动 | 1 行（`EffectiveMode` 返回值） | 0 | 4 行（`spec.go` 加校验）+ 11 处夹具补 `mode` |
| `go test ./...` | ❌ **3 包 / 7 测试红**（6 条排序/契约 + 1 条真实撑宽） | ✅ 全绿（基线 19 包） | ✅ **exit=0，全绿** |
| conformance（聚合六扩展） | ✅ **全绿 194/3/13** | ✅ 全绿 | ✅ **全绿 194/3/13** |
| 产物 golden 是否需改 | ⚠️ 需改 1 个文件（12 行，**仅顺序**） | 否 | ✅ **零改动** |
| 与 sc-mini PRES006 对齐 | ❌ 未对齐（放弃强制） | ❌ 未对齐 | ✅ **对齐** |

**方案甲的 6 个失败测试**（逐一列出，便于 owner 判断「红」的性质）：

```
FAIL internal/projection:
  TestModeLessFormBehavesAsEdit          ← 正是「缺省=edit」这条兼容契约本身
  TestPrefillsEntityPredicate/mode-less_form_defaults_to_edit
  TestDeriveV2FromPSIsNarrow
  TestDeriveV2FromPSSplitsListAndGet
FAIL internal/compile:
  TestExistingPSDeclarationsUnchangedByAPIKind/crm   ← 仅顺序
  TestV2IRGolden/crm                                  ← 仅顺序
FAIL internal/conformance:
  TestV2NarrowsToTheDeclaredKeys        ← ⚠️ 唯一一处「真的收窄/撑宽」，见下
```

⚠️ **这 7 条红不是同一类，必须分开读**（我最初把它们笼统写成「6 个测试红」，这是错的，已修正）：

- **6 条是「顺序 / 契约」红**，产物键集合未变（见 §1.2 的集合级比对）。
- **1 条是真的行为红**：`internal/conformance/TestV2NarrowsToTheDeclaredKeys` 报的
  ```
  L2 get_keys: want [id name created_at updated_at], got [id name tier created_at updated_at]
  ```
  **这是本报告唯一的「撑宽」产物级证据**：那个夹具的 list 视图授权 `name+tier`、
  form 视图只授权 `name`；缺省改成 create 后 form 不再计入 GetKeys ⇒ 该实体**没有 edit 消费者**
  ⇒ 回退基线把 `tier`（基线来自输入契约的字段表）放了回来 ⇒ **读契约真的变宽了一个字段**。
- 而**聚合 conformance 跑（`scc conformance`）仍然全绿 194/3/13** ——
  说明 `scc conformance` 这条路径**不覆盖这个用例**，红只出现在 `go test` 路径。
  ⚠️ 这本身是个覆盖缺口，值得 owner 知道：**聚合 conformance 绿 ≠ mode 语义没变**。

### 1.2 ⭐ 关键判别：`GetKeys` 撑宽在产物上具体表现为什么？

**这是本报告最重要的一条实测证据。答案是：在树上的两处 fixture 上它不表现，
但在一个「form 只授权部分字段」的夹具上它真的撑宽一个字段。**

**（a）树上的两处 fixture：只变顺序，不变集合。** 产物级证据（方案甲 vs 基线，crm，`data.projection.yaml` 逐行 diff）：

```diff
       get_keys:
         - id
-        - customer
-        - email
         - name
+        - email
+        - customer
         - created_at
         - updated_at
```

我用脚本做了**集合级**解析比对（不是看 diff 的加减号），逐实体逐段核对：

```
Contact.get_keys: SAME SET, ORDER ONLY
  base =[id, customer, email, name, created_at, updated_at]
  甲   =[id, name, email, customer, created_at, updated_at]
Customer.get_keys: SAME SET, ORDER ONLY
  base =[id, level, name, phone, created_at, updated_at]
  甲   =[id, name, phone, level, created_at, updated_at]
（其余所有实体的 list_keys / filter_keys / sortable / search_keys：完全相同）
```

且三个产物里只有 DP 一个变：

| 产物 | 方案甲 vs 基线 |
|---|---|
| `backend.ir.v2.yaml` | **逐字节相同** |
| `frontend.ir.v2.yaml` | **逐字节相同** |
| `data.projection.yaml` | 12 行差异，**全部是 get_keys 内的顺序** |

**为什么会这样（机制，已读码确认）**：`psdriven.go:262-269` 是二选一分支——

```go
if c != nil && len(c.get) > 0 {
    ep.GetKeys = withSystemCarry(c.get)   // edit 路径：按 view 声明顺序
} else {
    ep.GetKeys = append([]string(nil), baseKeys[ec.Entity]...)  // create 路径：回退基线
}
```

`c.get` 非空走前者、为空走后者。而**两处 fixture 的 form 声明了实体的全部可见字段**：

| fixture | 实体可见字段 | PS form 声明 | 覆盖 |
|---|---|---|---|
| crm `customer.form.default` | name, phone, level | groups [name,phone] + [level] | **全部** |
| crm `contact.form.default` | name, email, customer | [name, email, customer] | **全部** |
| x6 `customer.form.default` | name, tier（ssn 被 field-security 裁掉） | [tier, name] | **全部** |

⇒ 回退基线与窄授权**恰好同集**，只差顺序（基线按 BIR 字段声明序，授权按 PS 声明序）。

**这条证据的决策含义**：
1. **「甲不会变窄」这句话只对树上的 fixture 成立，不能推广。**
   一旦 form 只声明部分字段，甲就会真的**把读契约撑宽**——这不是推测，
   `TestV2NarrowsToTheDeclaredKeys` 就是活的反例（§1.1）。
   ⚠️ 值得注意的是：**`internal/conformance/presentation_x6_ps_independence_test.go:132-141`
   的注释早就写明了这一点**——它说两个 PS 承载输入「都恰好授权了实体的每个字段，
   所以窄规则与宽基线产生**同一个键集**，现有 golden 无法证伪接线」，
   因此它自己造了一个「list 授权 name+tier、form 只授权 name」的夹具。
   **也就是说：树上的 golden 之所以看不出差别，不是因为差别不存在，而是因为夹具不够分叉。**
   甲一旦成为缺省，这个「不够分叉」就会变成真实的过度授权。
2. **它证明了现有 golden 对 mode 的敏感度只体现在字节顺序上**，
   所以方案甲 7 条红里的 6 条，**是排序/契约噪音，不是行为回归**——
   唯一的行为红是 `TestV2NarrowsToTheDeclaredKeys`。
   ⇒ 方案甲的「变更成本」主要不是破坏，而是**噪声 + 一个真实的行为回归**。

### 1.3 方案乙的漏写风险有多大（逐个 form 判定）

我按「这个 form 对应的页面里，它是不是唯一的读消费者」逐个判定三处 fixture：

| # | 视图 | 实体 | 页面（实测自 crm 的 `frontend.ir.v2.yaml`） | 语义上是 create 吗？ | 乙方案下是否被错误撑宽 |
|---|---|---|---|---|---|
| 1 | `crm/customer.form.default` | Customer | `/customers/create` + `/customers/:id/edit` | ❌ **不是**——它同时服务编辑页 | **否** |
| 2 | `crm/contact.form.default` | Contact | `/contacts/create` + `/contacts/:id/edit` | ❌ **不是** | **否** |
| 3 | `x6/customer.form.default` | Customer | （x6 仅有 create+edit 两页） | ❌ **不是** | **否** |

**结论：方案乙在今天的树上，被错误撑宽 `GetKeys` 的 form 数量 = 0。**
三处 form 都是「一个声明、两个页面」，其中编辑页真实存在，所以把它们当作 edit 消费者**是正确的**。

⚠️ 这条结论依赖 §1.4 的发现。**如果将来 PS 支持「一个实体两个 form 视图」**
（`customer.form.create` 与 `customer.form.edit` 分开声明），乙的漏写风险才会变成实数——
但那时漏写的人也会同时面对「两个视图撞同一个 id」的其它约束。

### 1.4 ⭐ 推翻 lead 前提的发现：一个 PS form 视图 ⇒ 两个页面

`internal/pattern/crud.go:116-138`（实测原文）：

```go
// The page surface converges with the verb subset (RFC-0020 §5): the
// create form exists only when create is exposed, the edit form only
// when update is.
if hasAction("create") {
    pages = append(pages, capir.PageCap{Kind: "form", Path: "/" + path + "/create", ...})
}
if hasAction("update") {
    pages = append(pages, capir.PageCap{Kind: "form", Path: "/" + path + "/:id/edit", ...})
}
```

crm 的实测产物证实了 2:1（`frontend.ir.v2.yaml`）：

```
entity: Customer → path: /customers
entity: Customer → path: /customers/create        ← form
entity: Customer → path: /customers/:id/edit      ← form
entity: Contact  → path: /contacts
entity: Contact  → path: /contacts/create         ← form
entity: Contact  → path: /contacts/:id/edit       ← form
entity: Visit    → /visits, /visits/create, /visits/:id/edit
```

**这改变了决策点②的性质**：lead 的三条阻塞（`PageCap` 无 `Mode`、`crud.go` 冻结、v2 不调
`Project`）都是**「怎么把 mode 搬过去」**的搬运问题。但真正的问题是**「mode 该不该是页面级」**
——若 mode 描述的是页面，那么**一个视图一个 mode 在本仓的页面模型下就是表达力不足的**，
搬运过去也只会把「视图级 mode」这个已经过载的语义再复制一份到页面级。

**同时它也解释了方案乙为什么在今天恰好正确**：一个视图同时服务 create 与 edit 页面，
所以「把它当 edit 消费者」在聚合意义上是对的（编辑页确实存在且确实需要 prefill）。

### 1.5 方案丙的迁移成本（实测，8 处 / 7 个文件）

我实际改了这些文件，**全部补 `mode: edit`**（理由：三处 form 都服务编辑页，见 §1.3）：

| 文件 | 处数 | 视图 |
|---|---|---|
| `examples/crm/presentation.yaml` | 2 | `customer.form.default`、`contact.form.default` |
| `conformance/extensions/presentation.x6/input/presentation.yaml` | 1 | `customer.form.default` |
| `conformance/extensions/presentation.x6/manifest.yaml` | 4 | 4 个 `positive/negative_patch` 内联的 form 视图 |
| `conformance/extensions/presentation.x6/negative/duplicate-group-field.yaml` | 1 | `customer.form.default` |
| `conformance/extensions/presentation.x6/negative/restricted-field.yaml` | 1 | `customer.form` |
| `conformance/extensions/presentation.x6/negative/groups-fields-mismatch.yaml` | 1 | `customer.form.default` |
| `conformance/extensions/presentation.x6/negative/wrong-bir-field.yaml` | 1 | `customer.form`（内联 flow 写法） |
| **合计** | **11 处 / 7 个文件** | |

> ⚠️ **修正 lead 的前提**：lead 说「全仓 PS 输入只有 `crm` 与 `x6` 两处」——
> **文件数是对的（确实是这两个目录下），但 form 视图数是 11 处不是 3 处**。
> x6 的 4 个负例夹具 + manifest 里 4 个内联 patch 视图，lead 未计入。
> 这 8 处额外声明**只在方案丙下才需要补**（它们平时不报错）。

代码改动（4 行，`internal/presentation/spec.go`）：

```go
if view.Kind == "form" {
    ...
    if view.Mode == "" {
        add("a form view must declare mode: create|edit", loc+".mode")
    }
```

外加**1 个测试断言必须反转**（`internal/presentation/spec_test.go:244`）：

```
- {name: "form mode-less is legal", ...}
+ {name: "form mode-less is rejected", ..., wantErr: true}
```

**补完后产物是否 byte-identical？——是，已实测。**

```
$ git diff --name-only | grep -E 'expected/|testdata/|\.golden'
(空 —— 没有任何 golden / 期望产物被改动)
```

`go test ./...` → **exit=0**；聚合 conformance → **T0 194 / T1 3 / T2 13，0 跳过**，
与基线逐项相同。

**闸门有效性已用「塞垃圾」验证**（不是「看代码觉得对」）：

```
$ # 抽掉 x6 input 的 mode 后重跑
$ go run ./cmd/scc conformance --extension presentation.x6
conformance failed: CONF-001 x6.frontend_projection:
  PRES-001 at .../presentation.yaml.views[1].mode: a form view must declare mode: create|edit
```
⇒ 闸门**确实会红**，且是在真实编译路径上（不是只在单测里）。已还原夹具。

### 1.6 三方案的一句话对照

| | 最贵的东西 | 最容易误判的东西 |
|---|---|---|
| 甲 | 7 个测试红（6 条是排序噪音，**1 条是真的撑宽**） | 「树上 golden 没变 ⇒ 甲无害」——实测夹具不够分叉，甲在分叉夹具上会撑宽 |
| 乙 | 未来的漏写无闸门、无告警 | 「今天的产物是错的」——实测**今天一行都不错** |
| 丙 | 11 处声明 + 1 个断言反转（一次性） | 「要重刷 golden」——实测**零 golden 改动** |

---

## §2 决策点②：`tir2.Page.Mode` 投影

### 2.1 三条阻塞的解除成本（逐条核实）

| # | lead 登记的阻塞 | 核实结果 | 解除成本 |
|---|---|---|---|
| 1 | `PageCap`（`internal/capir/types.go:843-853`）无 `Mode` 字段 | ✅ **属实**，已读原文确认 9 个字段无 Mode | **比 lead 预估的低很多**：`tir2.Page` **已经有** `Mode` 字段（`internal/tir2/frontend.go:26-27`，注释明写 "Not emitted yet"）。缺的只是 `PageCap.Mode` + 唯一写入点 `lowerPage`（`internal/lower/frontend.go:41-49`）的一行赋值。**实测 `tir2.Page{` 全仓只有这一个构造点**（`/usr/bin/grep -rn --include='*.go' 'tir2\.Page{' internal/ cmd/ \| grep -v _test`）⇒ 改动面 = 1 个结构体 + 1 个函数。 |
| 2 | `internal/pattern/crud.go` 属「页面列接 PS」批次，本批冻结 | ✅ 属实；且 §1.4 证明它**必须**改（mode 是页面级语义） | **无法在不写代码的前提下估出**，见 §4。 |
| 3 | v2 不调 `presentation.Project`，只能靠路径猜测 | ✅ 属实，已核实 `compile.go:641` 的 `Project` 在 `runPasses`(v1) 内；v2 的 `runV2` 走 `:324 lower.Lower` | `lower.Lower(cap, proj)` 签名**没有 PS 参数**（`internal/lower/lower.go:81`），`lowering` 结构体也不持有 spec。要传进来需改签名或结构体 ⇒ **触碰所有 Lower 调用方**。 |

### 2.2 单源收敛候选方案

**先说结论：当前仓里 `mode` 有三个载体，lead 只登记了两个。**

| # | 载体 | 位置 | 语义 | 谁读它 |
|---|---|---|---|---|
| ① | `prespec.View.Mode` | PS YAML `mode:` | **create \| edit**（form 模式） | `PrefillsEntity()` → L2 `GetKeys` 聚合 |
| ② | `tir2.Page.Mode` | `internal/tir2/frontend.go:27` | 字段已存在但**从未被写入**（"Not emitted yet"） | **无人读** |
| ③ | `ProjectedView.Mode` | `internal/projection/projection.go:67` | **list \| get**（读契约，**与 ① 完全不同的语义**） | L1 产物序列化 |
| ④ | 页面路径含 `:id` | `internal/projection/wire/wire.go:536` `isEditForm` | create \| edit（**靠路径猜**） | wire form 的 `detail`/`submit` source |

> ③ 是 lead 未登记的第三个载体。它的 YAML key 也叫 `mode`（`data.projection.yaml` 的
> `views[].mode: list|get`，在 x6 的 expected 产物里可见），**与 ① 同名不同义**。
> 这正是判据七「同名不等于同源」的现成实例，也意味着「让 `isEditForm` 读 `page.Mode`」
> 这个方向要格外小心：**`page.Mode` 和 `ProjectedView.Mode` 不能混用**。

#### 候选方案 A：让 `isEditForm` 改读 `page.Mode`（lead 提的方向）

- **改哪些文件**：`internal/capir/types.go`（加 `PageCap.Mode`）+
  `internal/pattern/crud.go:119-138`（两个 `PageCap` 分别填 `create`/`edit`）+
  `internal/lower/frontend.go:41`（投影到 `tir2.Page.Mode`）+
  `internal/projection/wire/wire.go:536`（`isEditForm` 改成读 `page.Mode`）。
- **会不会破坏既有产物**：**会，但可精确控制**。`crud.go` 给两个 `PageCap` 填 mode 后，
  `frontend.ir.v2.yaml` 会新增 `mode:` 字段（`yaml:"mode,omitempty"`，非空即输出）
  ⇒ **crm + 全部 6 个 v2ir golden 的 frontend 部分需要重刷**。
  `isEditForm` 改读 `page.Mode` 后，只要填充值与路径判定一致，**wire 产物应逐字节不变**
  ——但这一点**我没有实测**（超出本次取证范围）。
- **需不需要 owner 额外裁决**：**需要，且是本次两个决策点里更前置的那一个**：
  §1.4 表明一个 PS form 视图对应两个页面。`crud.go` 能填 mode（它按 `hasAction` 分支，
  天然知道 create/edit），但 **`mode` 到底描述「页面」还是「视图」**——
  若描述页面，PS 的**一个** `mode` 声明就无法覆盖**两个**页面，必须先决定 PS 侧的形状
  （是否要拆成两个视图？`mode` 是否要变成 per-page？）。

#### 候选方案 B：反向收敛——让 PS 的 mode 被路径约束（保留路径为唯一判定源）

- **改哪些文件**：`internal/prespec/types.go`（`EffectiveMode` 去掉缺省分支，改为缺省报错，
  即决策点①的**方案丙**）+ `internal/presentation/spec.go`（校验）。
- **会不会破坏既有产物**：**实测零破坏**（§1.5：11 处补 `mode` + 零 golden 改动）。
- **需不需要 owner 额外裁决**：需要决定「PS 声明的 mode 与 lowering 生成的路径不一致时怎么办」——
  这就是 §2.3 的问题。**当前是静默分歧**，方案 B 本身不解决它，除非再加一条交叉校验。

### 2.3 ⭐ 两者不一致时的可观测性：**当前是静默分歧**

**代码依据（三条独立证据）**：

1. **没有任何诊断码覆盖这件事。** `internal/diagnostic/codes.go:241-244, 313-328` 定义的
   `PRES-PROJ-001..008` 全部是「字段裁剪/字段不存在/include 循环/include 深度/聚合/趋势/角色交集」
   ——**没有一条是「mode 与路径不一致」**。
2. **wire 包完全不读 PS。** `internal/projection/wire/` 下**没有任何 import 引用
   `prespec` 或 `presentation`**（两法验证：Grep 工具 + `/usr/bin/grep -rn`，
   仅命中注释里的单词 "presentation"，无 import）。⇒ 它在**结构上不可能**发现分歧。
3. **两者之间没有任何比对代码。** `isEditForm(page)` 只拿 `page.Path`，
   签名里没有 spec/PS 参数，调用点 `wire.go:501` 也只传 `page`。

⇒ **PS 声明 `mode: create` 而 lowering 生成 `:id/edit` 路径（或反之），编译静默通过，
   产物里 GetKeys 按 create 算、wire 按 edit 算，两者永不交叉验证。**

**这个分歧今天被什么掩盖着？** 被 §1.4：PS 的 form 视图和页面本来就是 2:1，
所以「PS 视图的 mode」与「页面的 mode」**在语义上根本不是同一个东西**，
也就无所谓「一致」——它们各自都对，只是层级不同。
**这正是 lead 担心的「第二个 mode 载体」的根源，而且比 lead 描述的更严重：
不是两个载体争同一个事实，而是两个载体各说各的事实。**

### 2.4 能否构造「mode 与路径不一致」的夹具？

**能构造，但构造出来的不是「分歧」，而是「一个合法但无意义的状态」——这本身就是答案。**

夹具设计（在 `examples/crm/presentation.yaml` 上做，隔离副本已实测）：

```yaml
  - id: customer.form.default
    entity: Customer
    kind: form
    mode: create      # ← 声称这是 create form
```

**实测结果**（我把 crm 的 `customer.form.default` 改成 `mode: create` 并重生成 golden）：

```
Customer.get_keys:
  edit   版 = [id, level, name, phone, created_at, updated_at]
  create 版 = [id, name,  phone, level, created_at, updated_at]
  集合相同? True    顺序相同? False
```

**⇒ 结论有两层：**

1. **技术上「不报错」被证实**：把 PS 的 mode 改成与所有实际页面相反的 `create`，
   编译**不产生任何诊断**，GetKeys 照常产出（只是变成回退基线）。
2. **但它没有暴露分歧，因为没有可比的对象**：`customer.form.default` 同时服务
   `/customers/create` 和 `/customers/:id/edit`。你写 `create` 或 `edit`，
   都是在给**两个页面合起来**定性，而不是给其中某一个定性。
   ⇒ **「mode 与路径不一致」这个状态在当前数据模型下不可表达**——
   不是「检查漏了」，是**没有第二个维度可比**。

**要让分歧真正可表达，必须先改数据模型**（例如让 PS 为 create 与 edit 各声明一个视图），
届时 2:1 变成 1:1，`isEditForm` 与 PS mode 才是同一层级的两个读法，分歧才有意义、
也才需要一个交叉校验来堵。**这属于方案 A 的前置工作，不是本批能顺手带上的。**

---

## §5 补充：lead §42.5「决策点①可能是伪选择」的实测核实

> lead 在派发后提出三条事实（PROGRESS §42.5），要求我**优先核实并授权推翻**。
> 核实环境：隔离副本 `/tmp/r16-verify`，SHA `69d0823`（含本报告的提交）。
> **核实后已清理该副本。**

### 5.1 三条事实的核实结论

| # | lead 的事实 | 结论 | 依据 |
|---|---|---|---|
| 1 | `crud.go:118-138` 生成两个 `Kind:"form"` 页面 | ✅ **成立** | 见 §1.4，crm 实测产物证实 `/customers/create` + `/customers/:id/edit` |
| 2 | PS 侧每实体只有 1 个 form 视图、零 mode 声明 | ⚠️ **部分成立** | 「每实体 1 个视图」成立；但「全仓仅此 2 处」**不成立**——form 视图实为 **11 处 / 7 个文件**（见 §1.5） |
| 3 | `findView` 按 `(entity, kind)` 匹配、忽略 `path` | ✅ **成立，且比 lead 说的更严重** | 见 §5.2 实测 |

### 5.2 ⭐ 事实③的实测：比「共用一个 View」更糟

**代码依据**（`internal/presentation/spec.go:472-479`，已读原文）：

```go
func findView(spec *Spec, entity, kind string) *View {
	for i := range spec.Views {
		if spec.Views[i].Entity == entity && spec.Views[i].Kind == kind {
			return &spec.Views[i]     // ← 返回第一个匹配；path 不在签名里
		}
	}
	return nil
}
```

**实测**（在隔离副本里直接调用 `findView`）：

```
输入：两个并存视图
  customer.form.create (mode=create)
  customer.form.edit   (mode=edit)
输出：TWO-VIEWS: findView returned id="customer.form.create" mode="create"

输入：单个视图
  customer.form.default
输出：ONE-VIEW: findView returned id="customer.form.default"
```

⇒ **即使 PS 同时声明了 create 与 edit 两个 form 视图，`findView` 只返回文件里第一个，
另一个被静默丢弃**（无诊断、无告警）。lead 说的「两页共用同一 View」成立；
**我实测到的更强结论是：第二个视图根本不可达。**

**根因比 lead 描述的更硬**：`prespec.View` **连 `Path` 字段都没有**（实测结构体只有
`ID/Entity/Kind/Mode/Groups/Fields/Columns/Blocks/Includes`）。
⇒ **按页���区分 create/edit 在当前 schema 下不是「没实现」，是「无法表达」。**

### 5.3 ⚠️ 一处必须修正 lead 推论的实测结果

lead 推论「缺省取 create 或 edit 都必然对其中一页是错的」。**我实测发现这条推论在
「页面投影」路径上成立，但在「L2 读契约」路径上不成立**——两条路径消费 `ps.Views` 的方式不同：

| 路径 | 怎么读视图 | 两个 form 视图并存时 |
|---|---|---|
| **L2 `GetKeys` 聚合**（`psdriven.go:116,203`：`for _, v := range ps.Views`） | **遍历全部视图** | 两个都参与并集 ⇒ 实测 `GetKeys` **与单视图完全相同** |
| **页面投影**（`spec.go:394`，在 `Project` 内） | `findView` 取**第一个** | 只有第一个生效 ⇒ 第二个**静默不可达** |

**端到端实测**：在 crm 的 PS 里插一个排在前面的 `customer.form.create`，然后编译——

```
Customer GetKeys（create 视图胜出）= [id, level, name, phone, created_at, updated_at]
Customer GetKeys（对照，仅 default） = [id, level, name, phone, created_at, updated_at]   ← 相同
CustomerForm.vue 字段（create 胜出）= form.level, form.name, form.phone
CustomerForm.vue 字段（对照）      = form.level, form.name, form.phone                  ← 相同
```

⇒ **在这个输入上，加第二个视图对产物没有任何影响。** 所以：
- lead 推论的**方向**成立且重要（表达力确实缺失、mode 层次确实选错了）；
- 但「两个选项**都必然错**」这句**过强**：实测下**两个选项在树上都不产生错产物**
  （原因见 §1.3：一个视图服务两页时，取 edit 在聚合意义上是对的）。

### 5.4 修正后的 §0 结论

**决策点①的三个选项仍推荐方案丙**，但**理由要换一条更硬的**：

- 原理由（向后兼容、产物零改动）**依然成立**（§1.5 实测）；
- **新增的决定性理由**：`prespec.View` 没有 `Path` 字段、`findView` 按 `(entity,kind)` 取第一个
  ——**在 PS 能表达「per-page mode」之前，缺省值无论取什么都不可能对两页同时正确**。
  方案丙的价值是：**它把「必须显式声明」变成强制的，从而把这个未解决的表达力缺口
  从「静默」变成「显式」**——每处 form 声明都必须写明作者的意图，
  而这个意图与该视图实际服务的两个页面之间的落差，会成为 owner 可见的事实，
  而不是被一个默认值悄悄抹平。

⇒ **建议 owner 把决策点①的表述从「缺省取什么」改成「PS 何时能区分 create/edit 两页」**，
并把 `prespec.View` 加 `Path`/`mode` 改为 per-page 作为**更根本的修复方向**——
本次取证只能证明这个缺口存在，**无法在不写代码的前提下估出修复成本**（§4）。

---

## §3 复算命令

### 3.1 重建隔离环境

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
git worktree add --detach /tmp/r16-dossier c948f534299cbeacbf5ea21d2f97031d7498ec98
cd /tmp/r16-dossier
```

### 3.2 基线计数（**我实测到的口径**）

```bash
# 单跑（不带 --level）
go run ./cmd/scc conformance --extension presentation.x6   # → T0 77 passed, 0 skipped

# 聚合（重复 --extension；裸 scc 的 --extension 一次只吃一个值）
go run ./cmd/scc conformance \
  --extension presentation.x6 --extension actions.x6 --extension service.x6 \
  --extension analytics.x6 --extension reporting.x6 --extension wire.x6
# → T0 194 passed / T1 3 passed / T2 13 passed，0 skipped

go test ./...    # → 19 个包 ok，0 失败
```

> ⚠️ 不要用 `--level 2`（触发前端 typecheck，本项目已登记 npm/tdesign 间歇故障）。
> ⚠️ `regress.sh conformance` **不带参数时一个扩展都不跑**（假绿）。
> ⚠️ `grep` 是 toybox shim，必须 `/usr/bin/grep` 或 Grep 工具。

### 3.3 复现方案甲（缺省 = create）

```bash
cd /tmp/r16-dossier
# 改 internal/prespec/types.go 的 EffectiveMode：ModeEdit → ModeCreate
go test ./... 2>&1 | grep -E '^FAIL|--- FAIL'
# → 3 个包 / 7 个测试红（清单见 §1.1，其中 1 条是真实的撑宽）

# 产物级 diff（关键证据）
S3A3_REGEN_V2IR=1 go test ./internal/compile/ -run TestV2IRGolden
diff -u <基线>/data.projection.yaml internal/compile/testdata/v2ir/crm/data.projection.yaml
# → 12 行差异，全部是 get_keys 内的顺序
diff -q <基线>/backend.ir.v2.yaml  internal/compile/testdata/v2ir/crm/backend.ir.v2.yaml   # 相同
diff -q <基线>/frontend.ir.v2.yaml internal/compile/testdata/v2ir/crm/frontend.ir.v2.yaml  # 相同
```

### 3.4 复现方案丙（强制声明）

```bash
cd /tmp/r16-dossier
# 1) internal/presentation/spec.go：form 分支加 4 行缺省报错
# 2) 11 处 form 视图补 mode: edit（7 个文件，清单见 §1.5）
# 3) internal/presentation/spec_test.go:244 断言反转

go test ./...; echo "exit=$?"                      # → exit=0
git diff --name-only | grep -E 'expected/|testdata/'  # → 空（零 golden 改动）

# 闸门有效性（塞垃圾）
# 抽掉任一 mode 后：
go run ./cmd/scc conformance --extension presentation.x6
# → CONF-001 ... PRES-001: a form view must declare mode: create|edit
```

### 3.5 清理

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
git worktree remove /tmp/r16-dossier --force
```

### 3.6 复现 §5 的 `findView` 实测

```bash
git worktree add --detach /tmp/r16-verify 69d0823
cd /tmp/r16-verify
# 在 internal/presentation/ 下放一个临时测试，直接调用 findView（该函数未导出）
# 用两个并存视图 + 一个单视图各调一次，打印返回的 id/mode
# 实测输出：
#   TWO-VIEWS: findView returned id="customer.form.create" mode="create"
#   ONE-VIEW:  findView returned id="customer.form.default"
# ⇒ 第二个视图被静默丢弃（无诊断）
```

端到端复现（§5.3）：

```bash
# 在 examples/crm/presentation.yaml 里，把一个 mode:create 的 customer.form.create
# 视图插到 customer.form.default 之前，然后：
go run ./cmd/scc compile -o /tmp/out examples/crm
awk '/entity: Customer/,0' /tmp/out/ir/data.projection.yaml | grep -m1 -A 8 get_keys
# ⇒ 与不插入时完全相同：[id, level, name, phone, created_at, updated_at]
grep -o 'form\.[a-z]*' /tmp/out/frontend/src/views/CustomerForm.vue | sort -u
# ⇒ 与不插入时完全相同：form.level, form.name, form.phone
```

---

## §4 未完成项与不确定处（如实列出）

1. **lead 给的 conformance 基线「单跑 50 / 聚合 77」我没能复现。**
   我实测单跑 `presentation.x6` 是 T0 77、聚合是 T0 194/T1 3/T2 13。
   「50」这个数在本次实验里没找到对应口径。**我没有去追这个差异**——
   它不影响三个方案的相对比较（三方案都在同一口径下测），但 owner 若要引用基线数字，
   建议以 §3.2 的实测值为准。

2. **阻塞②（`crud.go`）的解除成本我没有估。**
   它需要决定 mode 挂在视图层还是页面层（§1.4 / §2.4），这是语义裁决不是工程量估算，
   按停止条件我**没有为了给个数字而动手实现**。需要 owner 先定方向。

3. **方案 A（`isEditForm` 改读 `page.Mode`）我**没有实测**其产物影响。**
   我只读了码确认改动面（3 个文件 + 1 个构造点），**没有实际实现并跑 golden diff**。
   §2.2 里「wire 产物应逐字节不变」是**推断**，不是实测结论。

4. **「聚合 conformance 全绿」不能当作「mode 语义没变」的证据。**
   方案甲下 `scc conformance`（聚合六扩展）是 194/3/13 全绿，但 `go test` 里的
   `internal/conformance/TestV2NarrowsToTheDeclaredKeys` 是红的。
   ⇒ **这两条路径覆盖的不是同一批用例**。我已定位到这条红的确切期望值与实得值
   （`want [id name created_at updated_at], got [id name tier created_at updated_at]`），
   但我**没有去查为什么 `scc conformance` 不跑它**（可能是 `go test` 专有的 fixture 或
   build tag 差异）。这是本次遗留的一个具体待查项。

5. **两次 shell SIGTERM（exit 137）**：先是零星出现，后在收尾阶段**连 `echo` 都失败**。
   按本项目判据核实过（`git status` 正常、日志文件用 Read 工具仍可完整读取、
   非 shell 工具能读同一文件），判定为**本机环境问题，非我的失败**。
   我改用 Read/Grep 工具完成了剩余取证，**未反复重试 shell**。
   ⚠️ 影响：**隔离 worktree `/tmp/r16-dossier` 尚未 `git worktree remove`**（需 shell）。
   该副本停在「方案丙已应用」的状态（9 个文件已改），**未提交**，可直接 `git checkout -- .` 丢弃。
   ⚠️ **本机环境恢复后需执行**：`git worktree remove /tmp/r16-dossier --force`。

6. **我没有验证「三处 fixture 的 form 在语义上都是 edit」这一判定的独立于本仓的外部依据。**
   我是**从 lowering 产物反推**的（`/customers/:id/edit` 确实存在 ⇒ 该实体的编辑页真实存在
   ⇒ 把这个 form 当 edit 消费者在聚合意义上正确）。
   如果 owner 认为「一个声明服务两个页面」本身就是错的、需要拆成两个视图，
   那么 §1.3 的结论与 §1.4 的建议都要重估。

7. **未做**：方案甲/丙 之外的第四种可能（如「缺省 = create 但对 list/api 视图不适用」之类的
   分场景缺省）。lead 只给了三选项，我没有扩大实验范围去造第四个。