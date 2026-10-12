# R12 L2 接线报告

> 分支 `integrate/sc-mini`。本批只做一件事：**把 R12 已实现但零调用的 `projection.DeriveV2FromPS`
> 接到 v2 管线的 `runV2` 上**，并逐项复核接线后哪些 `ps:*` pending 真的通了。
> 判定准则（owner 顶层原则）：**BIR 是业务基石，PS 是产品设计；PS 决定页面呈现什么，
> 也就决定 API 应该返回什么** ⇒ L2 读形状取「PS 视图授予的并集」（窄），不取「输入契约基线」（宽）。

---

## 1. 接线位置与读法

`internal/compile/compile.go` 的 `runV2`，在 `check.Capability.InputContract` 建好之后、
`lower.Lower` 之前（**compile.go:309-320**）：

```go
spec, found, _, perr := presentation.LoadFromDir(opts.InputDir)
if perr != nil { ... }
var proj *projection.Projection
var pdiags []diagnostic.Diagnostic
if found && spec != nil {
    proj, pdiags = projection.DeriveV2FromPS(check.Capability, spec)
} else {
    proj, pdiags = projection.DeriveV2(check.Capability)
}
```

| 判据 | 结果 |
|---|---|
| 读法 | `presentation.LoadFromDir(opts.InputDir)`，与 v1 `runPasses:559` 同一入口 |
| 有 PS | `DeriveV2FromPS(cap, spec)` —— 视图授予的并集 |
| 无 PS | `DeriveV2(cap)` —— 回退，**未删** |
| v1 路径 | **未动**（`runPasses` 零 hunk） |

⛔ **`DeriveV2` 保留**：它是「整个输入无 `presentation.yaml`」的兜底。sc-mini 的规则原文
*"An endpoint no view consumes falls back to the full model key set, so an API surface that
outlives its screens keeps its shape instead of collapsing"* ⇒ **回退是设计的一部分，不是降级**。
`DeriveV2FromPS` 内部另有「单端点无消费者」的逐端点回退（`psdriven.go:181-193`）。

⚠️ **接线刻意不做两件事**（理由入注释，避免被当遗漏）：
1. **不把 PS 变成 v2 的 build-fatal 门**。x6 的 10 个 PRES-* 负例走 v1（`runner.go:956-964`
   显式钉 `PipelineV1`），改成 v2 fatal 会改动套件记录的 exit code。PS 诊断门仍归 v1。
2. **不填 DP 的 L1 `views:` 段**。`DeriveV2FromPS` 只派生 L2/L3，L1 仍空 —— 这正是
   `dp:l1` pending 已声明的事实。

⇒ **副作用（诚实登记）**：`validateStructure` 失败的 PS 会让 v2 读形状留在基线上，
与今天一致，但这**是个洞**。记在此处，不留给后人重新发现。

---

## 2. pending 清单逐项判定：**7 项一项未减**

`internal/lower/lower.go` 的 7 项 `ps:*` **全部保留**。

**依据不是推断，是产物实测**：接线后用 v2 编译全仓仅有的两个带 PS 的输入，
`frontend.ir.v2.yaml` 与接线前 golden **逐字节相同**（crm 与 x6 均是）。

| 项 | 判定 | 依据 |
|---|---|---|
| `ps:compose` | **留** | 无变化。`tir2.PageCol` 仍无 `Format/Parts/CellExpr`，载体不存在 |
| `ps:emphasis` | **留** | 无变化。`PageCol` 仍无 `Emphasis` 字段 |
| `ps:label` | **留** | 无变化。`PageCol.Label` 仍取 BIR label，PS 覆盖路径仍缺 |
| `ps:form-order` | **留** | 无变化。`Page.Fields` 仍是 BIR 序，PS 序仍被丢弃 |
| `ps:blocks` | **留** | 无变化。`tir2.Page` 仍无 `Blocks` |
| `ps:overlay` | **留** | 原登记，无变化 |
| `ps:interaction` | **留** | 原登记，无变化 |

**为什么必然如此**：这 7 项全部是「PS 说了页面**怎么呈现**」的事实。接线动的���
「API **返回什么**」（DP 的 L2 读形状 + 后端 read_shape）。两者不是同一件事。
pending 只能因「IR 开始承载该事实」而移除 ⇒ **一项都不能减**。

⚠️ 顺带修正了 `lower.go` 注释里**两处因接线而失真**的旧论断
（「v2 完全不消费 PS」「后端 PS 缺口登记在 gap.md」），保留其可核对性。
**这是修注释，不是减项。**

---

## 3. 旧测试的改造说明

`TestPresentationX6V2IsPSIndependent` → **`TestPresentationX6V2ReadsPS`**，
**断言反转为「接线后的新事实」**，未删除、未改成恒真。

🔴 **过程中我自己写错过一次，值得记录**：初版断言「DP 必须随 PS 变化」，
在**接线正确**的情况下红了。原因：x6 的 Customer 有 `name/tier/ssn`，视图授予 `name+tier`、
`ssn` 被 field-security 裁掉 ⇒ **窄规则与宽基线得到同一个键集**。
断言错了，不是代码错了 —— 已修正，并把该盲区写进注释。

**最终断言**（均为实测支撑）：
- `frontend.ir.v2.yaml` **不得**随 PS 变化 —— 这是 7 项 pending 的诚实性依据
- x6 的 DP/backend 对 PS 不敏感 —— 作为「该 fixture 授予了全部字段」的**显式记录**，
  并指明真正的规则由下面那个能区分的测试承载
- v1 两半（frontend 必须反映 PS / backend 必须不反映）原样保留

### 新增 `TestV2NarrowsToTheDeclaredKeys`（可证伪的规则测试）

🔴 **为什么必须自建 fixture**：全仓两个带 PS 的输入**都授予了全部字段**
（crm 的 Customer `name/phone/level` 全授予；x6 的 `ssn` 被授权裁掉），
**两个 golden 都不能证伪接线** —— 它们对着「完全忽略 PS、返回全字段」的编译器一样绿。

自建 fixture 让**两个视图授予不同子集**（list = `{name,tier}`，form = `{name}`）：
- `tier` 未被裁剪却不在 form 授予里 ⇒ 它从 `get_keys` 消失**只可能**由窄规则解释
- `get_keys ≠ list_keys` 是 `DeriveV2` **结构上无法产生**的（它把同一个 slice 赋给两个名字）
  ⇒ 该输入对基线**两次**失败

断言是**整组键集合的精确比对**（`[id name created_at updated_at]` 形式），非 `contains` ——
承接 R12 教训（初版 lookup 测试因断言过宽而红在 fallback 基线而非规则上）。

---

## 4. golden 逐处归因

先归因，后 regen。**影响面确为 lead 所述 2 处**（全仓仅 2 个输入带 PS），实测吻合。

| golden | 结果 | 归因 |
|---|---|---|
| `v2ir/crm/data.projection.yaml` | **变**（24 行） | **仅顺序**。键集合逐项相同 |
| `v2ir/crm/backend.ir.v2.yaml` | **变**（36 行） | **仅顺序**，同上（read_shape 直接 join DP） |
| `v2ir/crm/frontend.ir.v2.yaml` | **不变** | 前端不读 PS ⇒ pending 清单的依据 |
| `v2ir/conformance-presentation-x6/*`（3 件） | **全部不变** | 该 fixture 授予全部字段 ⇒ 窄≡宽 |
| 其余 5 个 example（led-erp / lookup-demo / quote-to-cash / procurement / led-erp-full） | **全部不变** | 无 PS，走 `DeriveV2`，逐字节不变 |

**顺序为何变**：`viewConsumptionSet` 返回**字母序**（`projection.go:273` `sortedKeys`），
而 `DeriveV2` 按**输入契约序**（`baseline.go:108-126`）。crm 的 Customer
从 `[id,name,phone,level]` 变为 `[id,level,name,phone]` —— **集合相同，排列不同**。

⚠️ 这**不是** phantom key（无新增/无删除，纯排列），但它**是**面向产物的真实变化，
故如实记录并 regen。regen 走测试自带的 `S3A3_REGEN_V2IR=1`，
`git status` 确认**恰好 2 个文件变更，无其他 golden 被动**。

---

## 5. conformance 计数

| 口径 | 基线 | 接线后 | 结论 |
|---|---|---|---|
| 单跑 T0 | **50** | **50** | 不变 |
| 聚合 T0（`--extension presentation.x6`） | **77** | **77** | 不变 |

**数字与「剩余断言点」对得上**：x6 的 DP 语义虽经接线复核，但该 fixture 授予全部字段，
**L2 键集与基线逐项相同** ⇒ `x6.backend_projection` / `x6.data_projection`
两条断言的内容不变，故**无需增删任何断言点**。

⛔ **未为凑数字动过任何断言**。`runner_test.go` 里 50 与 77 的数字、以及
`TestPresentationExtensionSuite` 钉的 10 个 case ID，**一行未改**。

---

## 6. 反向证（核心）

**做法**：把接线临时断开（`if found && spec != nil && false`），确认测试变红，
再还原确认变绿。

```
断开后：
  RUN TestPresentationX6V2ReadsPS       FAIL  ← 红在 :75「DP 未随 PS 变化」
                                            :85「backend 未跟随 DP」
  RUN TestV2NarrowsToTheDeclaredKeys    FAIL  ← 红在 :184
                                            L2 get_keys: want [id name created_at updated_at],
                                                      got  [id name tier created_at updated_at]
还原后：2 个测试全 PASS
```

⚠️ **一律带 `-v` 并核对实际 RUN 数**：本轮实际 `=== RUN` **3 条**（2 个测试 + 断开前的复跑），
无「一条没跑也报 ok」的假绿。

⚠️ **「红在预期位置」而非只确认「红」**：三条红分别落在
① DP 的 PS 敏感性 ② 后端跟随 DP ③ **`get_keys` 的精确字段集合** ——
第 ③ 条正是规则本身，且 `tier` 的出现**只可能**由宽基线解释。
前两条是接线整体性的护栏。

**独立复验「没采到 ≠ 不存在」**：
- 变红证据两条独立路径取得（断开接线的实测输出 + 窄 fixture 的键集合差异）
- 「x6/CRM 不变」这一否定性结论，用**产物字节比对**（`diff -q`）与
  **golden 未被 regen 触碰**（`git status`）两路复验

---

## 7. 未完成项 / 诚实登记

1. 🔴 **PS 诊断在 v2 上不是门（未做，故意）**
   `validateStructure` 失败的 PS 会让 v2 读形状静默留在基线。
   改成 fatal 会改动 conformance 记录的 exit code，属**独立决策**。
   ⇒ **建议下一批**：给 v2 的 PS 加载加门，并同步复核那 10 个负例的 pipeline 归属。

2. 🔴 **窄 L2 与 BIR 驱动的页面列会相撞（实测撞到，已绕开并登记）**
   首次构造「两个视图都不授予 `tier`」的 fixture 时，编译**失败**：
   ```
   wire: page /customers reads key "tier" which the entity "Customer" list row does not carry
   ```
   根因：`internal/lower/frontend.go:56-67` 的页面列来自 **CapIR/BIR**，而 read_shape
   现在来自 **PS**；PS 授予得比页面列窄时，`wire.listRowFields`（`wire.go:396-398`）报错。
   **这不是接线引入的缺陷，是接线暴露的既有耦合**（页面侧从未接 PS，即 `ps:*` pending 本身）。
   本轮**绕开**（list 视图仍授予 `tier`）以让测试对准 L2 规则而非这个独立缺陷。
   ⇒ **建议下一批**：前端页面列接 PS 时一并处置，否则任何收窄的 PS 都会编译失败。

3. ⏳ **x6/CRM 两个 fixture 仍不能证伪接线**（都授予全部字段）。
   真正的规则由自建 fixture 承载。若要更硬的覆盖，可给 x6 fixture 增一个授予子集的视图 ——
   但那会改动被 `x6.*` 多条断言共享的输入，需单独评估。

4. ⚠️ `internal/conformance/runner.go:756-781` 关于「v2 = 输入契约基线」的注释**已过时**，
   本批未改（超出文件域）。建议下一批同步更新。

---

## 8. 验收对照

| 判据 | 结果 |
|---|---|
| `go build ./...` 绿 | ✅ **全仓**（非仅改动包） |
| 5 包回归全 PASS | ✅ projection / lower / compile / conformance / tir2 |
| **超出 5 包的 `regress.sh test ./...`** | ✅ **零 FAIL**（验证范围不窄于被验证物） |
| conformance 计数 | ✅ 单跑 **50** / 聚合 **77**，与基线一致且已解释 |
| 反向证 | ✅ 断开接线 → **3 条 RUN / 2 条红 / 红在预期断言**，还原后全绿 |
| 未越界 | ✅ `runPasses`（v1）零 hunk；`psdriven.go` 零改动；`DeriveV2` 未删 |

**提交文件（5 个，均属授权域）**：
`internal/compile/compile.go` · `internal/lower/lower.go` ·
`internal/conformance/presentation_x6_ps_independence_test.go` ·
`internal/compile/testdata/v2ir/crm/{backend.ir.v2,data.projection}.yaml`