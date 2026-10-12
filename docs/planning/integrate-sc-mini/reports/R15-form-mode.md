# R15 — PS 声明 form 的 `mode`，只有 edit 计入 `GetKeys`

> 批次目标：让 PS 能声明 form 的 `mode`（create | edit），并让 **edit-only 才计入
> `GetKeys`**，对齐 sc-mini 的 `backendReadShapes`。
>
> owner 的原话（本批的起因，是一个**真实缺陷**）：
> 「应该区分 create Form 和 edit form，**很多时候业务上有很大不同**」。
> 贯穿本批的准则：**BIR 是业务基石，PS 是产品设计；PS 决定了页面呈现什么，
> 也就是由需求决定 API 应该返回什么。**

结论摘要：**已交付并已提交**（`8a85388`）。mode 缺省语义选 **edit**，
理由见 §1。既有 fixture 产物 **byte-identical**，无 golden 漂移，未做任何 regen。

---

## 1. ⭐ mode 缺省语义的选择与理由（本批最需要裁决的一点）

**选择：`mode` 缺省 = `edit`**（即只有显式写出 `mode: create` 的 form 才不计入
`GetKeys`）。

这是一个**有意与 sc-mini 的隐含读法相反**的兼容选择。三条依据，全部来自原文：

### 1.1 sc-mini 侧根本不存在「缺省」这个状态 —— 它强制要求 mode

`~/Projects/sc-mini/internal/presentation/validate.go:82-84`：

```go
if v.Kind == ViewForm && v.Mode == "" {
    bag.Errorf(diagnostics.PRES006, path+".mode", "a form view must declare mode: create|edit")
}
if v.Mode != "" && v.Mode != ModeCreate && v.Mode != ModeEdit {
    bag.Errorf(diagnostics.PRES006, path+".mode", "mode %q must be create|edit", v.Mode)
}
```

于是 `wire_readshape.go:106` 的 `if modeByID[v.ViewID] != capir.ModeEdit { continue }`
**永远遇不到空 mode** —— 那个 `continue` 只会为 `create` 服务。

⚠️ 因此 lead 转述的「sc-mini 是『非 edit 就 continue』⇒ 缺省 create」是一个
**推导，不是 sc-mini 的实际语义**。sc-mini 把这个状态变成了错误，而不是默认值。
我们若照抄那个推导，等于把一个 sc-mini 里**不可能发生**的状态当成了默认行为，
并让它对全部既有 PS 生效。

### 1.2 缺省 = create 会改动无人重新声明过的产物

树上两份 PS fixture 的 form 视图都**没有** mode：

| fixture | form 视图 | 授予字段 |
|---|---|---|
| `examples/crm/presentation.yaml` | `customer.form.default` | name, phone, level |
| `examples/crm/presentation.yaml` | `contact.form.default` | name, email, customer |
| `conformance/extensions/presentation.x6/input/presentation.yaml` | `customer.form.default` | tier, name |

缺省 = create ⇒ 这三个 form 全部不再计入 `GetKeys` ⇒ 两个 fixture 的
`data.projection.yaml` 全部改变。**这些声明的作者从未重新声明过它们**，
改掉它们等于让既有产物的含义被一个从未写过的字面量决定。

缺省 = edit ⇒ 每份既有声明的含义**一字不变**，本字段唯一能改变的就是
**显式写出 `mode: create`** 的 PS。这也让本批的影响面可证伪（§4、§5 都做到了）。

### 1.3 这个选择的代价（不隐瞒）

一个**本意是 create 却漏写 `mode`** 的 form，仍会被当作 edit 消费者，
继续撑宽 `GetKeys` —— 即 R14 登记的那个副作用会**活到有人补上声明为止**。
本字段不会自动识破漏写。

这条代价写进了三处，不是留白：

- `schemas/presentation.spec.schema.yaml` 头部注释
- `prespec.EffectiveMode()` 的 doc comment
- 本报告

### 1.4 若 owner 裁决改为「缺省 = create」或「mode 必填」

两条路都可行，改动面很小（`EffectiveMode` 一个函数 + schema 的
`required`/条件分支），但会**改变既有 fixture 的产物**，需要重新归因 golden。
本批未擅自选择，因为 lead 明确要求「若 mode 缺省语义的选择会破坏现有行为，
停下来报告，让 owner 裁决」—— 选 edit 不破坏任何东西，故按不破坏的方向交付并报告。

---

## 2. 形态选择：`mode` 是 form 视图的可选字段

| 决定 | 选择 | 理由 |
|---|---|---|
| 载体 | `prespec.View.Mode`（`yaml:"mode,omitempty"`） | 与 sc-mini 的 `presentation.View.Mode` 同名同义；加在 View 上而非嵌套结构里，因为 mode 与 view 是**一对一**的 |
| 可选性 | **可选**，enum `[create, edit]` | 见 §1 |
| list / api | **禁止**声明 mode | 见下 |
| 读取口 | `prespec.View.PrefillsEntity()` | 把「只有 edit form 消费 entity read」收在一个谓词里，L2 门控与将来的 wire/页面消费者共用同一判断 |

**不给 list / api 加 mode 语义**（lead 的要求，且我认为它是对的）：

- **list**：list 视图读的是 **list 端点**，没有 prefill。给它一个 mode 等于声明
  「这个视图不 prefill」——而它本来就不 prefill。
- **api**：api 表面**由它自己的声明寻址**（R14 的裁决：api 声明计入 L2 两端、
  没有页面）。给它 mode 会与「api 无页面」直接矛盾。

关键理由是一条判据：**一个被忽略的字面量比一个被拒绝的字面量危险**。
在 list 上写 `mode: create` 读起来像一句关于读契约的声明，实际什么都不做 ——
这正是本项目反复登记的「静默缺席」缺陷。schema 的 kind 条件分支对二者
`not: {required: [mode]}`，`validateStructure` 亦报 `PRES-001`。

---

## 3. 门控的位置：只有 GetKeys，不含 lookup

### 3.1 `GetKeys`（pass 1，`psdriven.go` 的 `case "form"`）

```go
case "form":
    if !v.PrefillsEntity() {
        continue
    }
    c.get = appendUnique(c.get, exp...)
```

依据：`wire_readshape.go:105-113` 的注释原文 ——
*"Edit mode is what makes a form a consumer of the entity read (prefill)"*。

⚠️ **与 sc-mini 的一处载体差异（已核实，非缺陷）**：sc-mini 从**页面**读 mode
（`modeByID`，由 `fe.Pages` 建映射，`:38-41`）；我们从 **PS 视图**读。
同一个事实，不同载体 —— 因为我方页面由 CapIR/Pattern 派生、**从不**由 PS 派生
（PS 一旦能覆盖页面 mode，页面就不再只由 BIR 决定，那是另一个批次的领域）。
读 PS 视图在这里是**更早的载体**，不是更弱的一个。

### 3.2 lookup（pass 2）**刻意不**按 mode 过滤

pass 2 处理「别的实体的 form 读了本 catalogue 的 list 端点」。**不改**：

- `mode: create` 的表单**照样渲染** reference 下拉控件，而下拉读的就是
  catalogue 的 list 端点。按 mode 过滤会**丢掉一个活着的 create 界面需要的键**。
- 与 sc-mini 一致：`internal/pass/wire.go:108` 对**每个** `capir.ViewForm` 都调
  `wireLookupSources(p)`（在 mode 判断**之外**）；`backendReadShapes:77-92` 的
  跨实体分支读 `v.Sources` 时也**无** mode 条件。

即：**只有 entity read 受门控，lookup 不受。**

### 3.3 顺带发现（未改，仅登记）：wire 的 edit 判定是**另一个载体**

`internal/projection/wire/wire.go:536` 的 `isEditForm(page)` 判定 create/edit
靠的是**页面路径**是否含 `:id`，不是 PS 的 `mode`。本批未触碰 wire（不在文件域），
因此存在两个载体：

| 载体 | 位置 | 判定 |
|---|---|---|
| PS `mode` | `prespec.View.PrefillsEntity` | 声明式，PS 说了什么 |
| 页面路径 | `wire.isEditForm` | 结构式，路由带不带 `:id` |

二者在本仓当前状态下**恒一致**（crud 的 edit 页面路径必带 `:id`，
`pattern/crud.go:134`），所以不构成缺陷；但一旦 PS 声明的 mode 与页面路由
可以分开（例如同一实体两个 form 视图），这就会成为需要裁决的一致性问题。
**登记在此，不在本批解决。**

---

## 4. 反向证（create / edit 对照）

### 4.1 fixture 的判别力设计

全部测试的成立只取决于**一个字段 `note`**：

- 它是普通声明字段（**非** write_only / sensitive / cropped / computed /
  enum / reference）⇒ `DeriveV2` 的**宽基线**一定携带它。
- 实体的 `FormFields` **刻意不含** `note` ⇒ `note` 进 `GetKeys` 的**唯一**
  通路就是命名它的那个 PS form 视图 —— 也就是被测的命题本身。

⇒ 门控一旦失效，`note` 会重新进入 `GetKeys`，**精确集合断言**必然失败，
而不是悄悄通过。（只断言「note 存在」是**无效**的：宽基线是二者的超集，
无法区分「授予生效」与「什么都没授予、回退兜底」。）

### 4.2 测试清单（`internal/projection/formmode_test.go`，11 个，全部 `-v` 核对实际 RUN 数）

| 测试 | 断言 |
|---|---|
| `TestCreateFormExcludedFromGetKeys` | create ⇒ GetKeys 回退基线 `[id code amount amount_currency created_at updated_at]`（note 缺席）；edit ⇒ 窄授予 `[id note created_at updated_at]` |
| `TestCreateAndEditFormsContrast` | 同一 fixture、同一授予，只差 mode 一个词；`note` 在 create 不在、在 edit 在，且断言 `inCreate != inEdit` |
| `TestModeLessFormBehavesAsEdit` | 缺省 form 的 L2 **与显式 edit 完全相等**（ListKeys + GetKeys 双 DeepEqual）—— 把 §1 的选择钉成断言 |
| `TestCreateFormLeavesListKeysAlone` | create form **不动** ListKeys（门控没泄漏到 GetKeys 之外） |
| `TestApiDeclarationStillCountsWhenNoEditFormExists` | R14 的裁决未被本批破坏：api 声明在无 edit form 时仍让 L2 保持**窄** |
| `TestEditAndCreateFormsUnion` | 门控过滤的是**贡献**而非替换聚合：两个 form 并存时 GetKeys 是 edit 授予的并集（`owner` 只被 create 命名故缺席） |
| `TestPrefillsEntityPredicate`（+5 子测试） | 谓词本身：list/api 即使带 mode 也不 prefill |

### 4.3 ⛔ 判别力注入（证明测试不是恒绿）

把门控改成 `if !v.PrefillsEntity() && false {` 后重跑：

```
--- FAIL: TestCreateFormExcludedFromGetKeys
--- FAIL: TestCreateAndEditFormsContrast
--- FAIL: TestApiDeclarationStillCountsWhenNoEditFormExists
--- FAIL: TestEditAndCreateFormsUnion
--- PASS: TestModeLessFormBehavesAsEdit          ← 预期：缺省=edit 与门控无关
--- PASS: TestCreateFormLeavesListKeysAlone      ← 预期：ListKeys 本就不受门控
--- PASS: TestPrefillsEntityPredicate            ← 预期：测谓词，不测门控
```

**红在预期位置**（判别字段 `note` / `owner`）：

```
formmode_test.go:146  create form must not widen the entity read
   got:  [id note created_at updated_at]
   want: [id code amount amount_currency created_at updated_at]
formmode_test.go:268  api grant must keep the read narrow
   got:  [id note owner created_at updated_at]
   want: [id owner created_at updated_at]
formmode_test.go:293  create form's grant must not join the edit form's union
   got:  [id owner note created_at updated_at]
   want: [id note created_at updated_at]
```

两个 PASS 有解释（不是漏网）：缺省=edit 的测试与门控**无关**（mode-less 本来就
走 edit 路径）；ListKeys 测试守的是**门控的作用域**。注入后已还原。

### 4.4 端到端（真实 `scc compile` 路径）

以 `examples/crm` 派生三份输入（form 只授予 `name` 子集，BIR 实体仍声明全部字段）：

| 输入 | Customer 的 `GetKeys` |
|---|---|
| `mode: create` | `[id, name, phone, level, created_at, updated_at]` ← 回退基线 |
| `mode: edit` | `[id, name, created_at, updated_at]` ← 窄授予 |
| 无 mode | `[id, name, created_at, updated_at]` ← 与 edit 相同 |

⚠️ **踩到了 lead 预告的 fail-fast**（`wire.go:397`，`return nil, err`）：
最初把 `note` 只放进 form 而 BIR `list_columns` 仍是全集时，编译直接失败于
`wire: page /customers reads key "note" which the entity "Customer" list row does not carry`，
**到不了 L2 断言**。按 R14 的办法收窄 BIR `list_columns` 后通过。
⚠️ 全程**没有**为了让测试通过而让 PS 授予全集 —— 那样验证不了窄规则。

---

## 5. 既有 fixture 影响面：零

| 检查 | 结果 |
|---|---|
| `examples/crm` 全产物（改动前后 `diff -r`） | **byte-identical** |
| `conformance/extensions/presentation.x6/input` 全产物 | **byte-identical** |
| `data_projection.p3_l2_read_keys_and_view_modes`（唯一钉 `get_keys` 的 conformance 用例） | PASS，未改 |

**为什么影响面必然是零**（不只是实测如此）：两份 fixture 的 form 视图都没有
`mode`，缺省 = edit ⇒ `PrefillsEntity()` 为 true ⇒ 走的还是原来那条
`c.get = appendUnique(...)`。改动只在 `mode` 显式为 `create` 时才生效。

---

## 6. 计数说明：与基线一致，无 golden 漂移

| 指标 | 基线 | 本批 | 结论 |
|---|---|---|---|
| `go build ./...` | 绿 | 绿 | ✅ |
| `go test ./...` ok 包数 | 19 | **19** | ✅ 0 FAIL |
| conformance T0（单跑 `scc conformance`） | 50 | **50 passed, 0 skipped** | ✅ |
| conformance T0（聚合 `--extension presentation.x6`） | 77 | **77 passed, 0 skipped** | ✅ |
| golden 改动 | — | **0** | ✅ 未 regen |

**逐项归因**：计数之所以未变，是因为 §5 的零影响面 —— mode 缺省为 edit，
而树上的 PS 声明一条 mode 都没有，于是 L2 语义在既有输入上**逐字节相同**。
「计数回到基线」在本批**不是**靠 regen 达成的，而是靠一个可证伪的设计选择
（§1）让既有声明保持原义。

回归纪律：全仓回归用 `go test ./...` 直跑（未用 `regress.sh test ./...`）；
日志留在 `/tmp/r15_*.log`，未把原始输出贴回上下文。

---

## 7. 文件域遵守

| 文件 | 动作 |
|---|---|
| `schemas/presentation.spec.schema.yaml` | 加 `mode`（enum + default + 说明）+ 两个 kind 条件分支 |
| `internal/prespec/types.go` | `View.Mode` 字段 + `ModeCreate/ModeEdit` 常量 + `EffectiveMode()` + `PrefillsEntity()` |
| `internal/presentation/spec.go` | 校验（form 的 mode 取值；list/api 禁带 mode）+ 包注释 |
| `internal/projection/psdriven.go` | GetKeys 门控 + pass 2 不门控的理由 + 更新已过时的文档注释 |
| `internal/presentation/spec_test.go` | 校验层测试 |
| `internal/projection/formmode_test.go` | 新增：反向证 |

⛔ **未触碰** `internal/pattern/crud.go`（页面列来源，另一批次领域）。
⛔ **未触碰** `internal/conformance/runner.go`。
⛔ **未触碰** `internal/projection/wire/wire.go`（见 §3.3，仅登记）。
⛔ 未用 `git add -A`（`.workbuddy/` 的 zip 正确地留在暂存区外）；
⛔ 未 `--amend`。提交 `8a85388` 只含上表 6 个文件。

⚠️ 一处**已知的越界修复**：`psdriven.go` 里 R14 遗留的 `switch` 缩进缺陷与
文件末尾缺换行（`gofmt -d` 可见）顺手修好，因为该文件本身在本批领域内。

---

## 8. 未完成 / 留给后续

| 项 | 状态 | 说明 |
|---|---|---|
| `tir2.Page.Mode` 的投影 | **未做（有意）** | 见下 |
| wire 的 edit 判定与 PS mode 的一致性 | **仅登记** | §3.3 |
| 「本意是 create 却漏写 mode」的漏写检测 | **未做** | §1.3 的代价；需要 owner 先裁决缺省语义 |
| sc-mini 的 detail/dashboard 视图种类 | 不在本批 | 我方 PS 无 `detail` kind |

### 8.1 为什么没有把 mode 投影到 `tir2.Page.Mode`

`internal/tir2/frontend.go:27` 的 `Mode` 字段确实存在（注释写 *"Not emitted yet"*），
lead 也要求投影到它。**未做，理由是它在当前架构下没有诚实的发射点**：

1. `tir2.Page` 由 `internal/lower/frontend.go` 的 `lowerPage` 从 **CapIR PageCap**
   派生，而 `capir.PageCap`（`capir/types.go:843`）**没有 Mode 字段**。
2. `internal/pattern/crud.go` 是 PageCap 的生产者，**本批明令禁止触碰**。
3. v2 路径（`runV2`）**根本不调用** `presentation.Project` —— 那是 v1 路径
   （`compile.go:641`）的事，且 `lower` 把 PS 侧能力登记为 `ps:overlay` pending。
   要让 PS 的 mode 进 `tir2.Page`，需要**新开一条 PS→v2 页面的投影通道**，
   那是「PS 决定页面呈现什么」那一整批的工作量。

⇒ 在本文件域内给 `tir2.Page.Mode` 赋值，只能靠**页面路径含 `:id`** 这类
结构性猜测 —— 那会造出一个**与 PS 声明同名但不同源**的 mode，正是本项目
已登记过的判据（同源≠同名，见 §3.3）。**宁可留空并登记，不造第二个载体。**

---

## 9. 给 owner 的三个决策点

1. **mode 缺省语义**：本批选 **edit**（零影响面、可证伪）。若 owner 更希望
   强制必填（sc-mini 的 PRES006 做法）或缺省 create，改动面很小
   （`EffectiveMode` 一个函数 + schema 一处 `required`），但**会改动既有
   fixture 产物**，需要重新归因 golden。**这是本批唯一需要裁决的点。**
2. **是否接受 §8.1 的结论**（不造 `tir2.Page.Mode` 的第二个载体），还是要求
   本批就把 PS→v2 页面的投影通道开出来。
3. **§3.3 的两个载体**是否需要在下一批合并为一个真相源。
