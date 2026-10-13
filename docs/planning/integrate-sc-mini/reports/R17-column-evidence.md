# R17 — 把「列由 PS 派生」从单元测试升格为 CI 级产物证据

> 目标：R16 把 v2 list 页的列改成由 PS（Presentation Spec）的 L2 读键集派生，但只在报告里留了两个 probe 输入，
> **未固化成常驻夹具**。本批把 probe 形状固化成 testdata 夹具 + golden，使「列由 PS 派生」有一条
> **不依赖单元测试、会因门控被破坏而变红**的证据链。
>
> 结论一句话：**做到了，且新夹具经 4 次塞垃圾实测全部变红**（含 1 次直接破坏收窄门控）。

---

## 0. lead 四条事实的复核结果（全部属实，但第 2 条有一处需要补正）

| lead 的事实 | 复核 | 说明 |
|---|---|---|
| ① 收窄实现在 `internal/lower/frontend.go` | ✅ 属实 | 门控是 `frontend.go:77` 的 `if !l.listColumnCarries(ec.Entity, f) { continue }`；判定函数 `listColumnCarries` 在 `:159`。R16 提交 `1c16e03` 另有一处 `internal/lower/fields.go:147` 的 `GetKeys` join（本批夹具也覆盖了它，见 §3.2）。 |
| ② BIR 列来源 `crud.go:113` | ⚠️ **属实但需补正** | `ListColumns: append([]string{}, e.ListCols...)` 属实。但 `e.ListCols` 来自 **实体级** `list_columns`（`internal/pass/expand.go:136` → `HostEntityFrom`），**不是** `crud` pattern 的 params。实体未声明 `list_columns` 时它为空 —— 这一点在设计夹具时必须知道，否则会误以为「crud 自动把全部 string/enum 字段当列」。 |
| ③ 已有单元测试 `ps_list_columns_test.go` | ✅ 属实 | 8 个测试，全部是 `lowerPage` 级的手工构造（`psColumnHost` 直接塞 `ListKeys`）。本批**没有重复**它们：那是局部断言，本批是走真实编译器的产物字节比对。 |
| ④ R16 报告含 probe1/probe3 定义 | ✅ 属实 | §0 表格 + §7 实测表。probe1 = list 视图授予是 BIR 列的严格子集；probe3 = 换成 `kind: api`。**本批夹具采 probe1 形状**（理由见 §2.2）。 |

---

## 1. 夹具设计：为什么「不敏感的反例」是必要的

### 1.1 问题的实质

R16 的规则是 `frontend.go:77` 的收窄门控：页面列取 `page.ListColumns`（BIR）与
`dp.ListKeys`（PS 派生 L2 读键集）的**交集**。

- 在**既有 6 个 x6/example 夹具**上，PS 授予恰好覆盖各自 BIR 的全部 list 列
  ⇒ 交集 = 原集合 ⇒ **恒等变换**。
- 恒等变换的后果不是「规则无影响」，而是**闸门是空的**：
  任何人把门控删掉 / 改回 BIR 驱动，**上述夹具一个都不会红**。

即：**绿而空的闸门比不交付更坏** —— 它让人误以为该规则被 CI 保护着。

### 1.2 本批的做法

造一个 **PS 授予严格窄于 BIR 列**的输入，使收窄**必然生效且产物可见地不同**。

| 实体 | BIR `list_columns` | PS 授予 | 收窄是否恒等 |
|---|---|---|---|
| `Order` | `[code, note, channel]` | `[code, note]` | ❌ **非恒等** —— `channel` 被丢弃 |
| `Customer` | `[name, phone]` | `[name, phone]` | ✅ 恒等（对照组） |

- **`channel` 是判别列**：一个普通 string BIR 列，PS 从未授予。
- **`Customer` 是必需的对照组**：只有 `Order` 的话，一个「把所有列都删掉」的实现也能满足夹具。
  加上它，**两半落在同一个产物里**：既要「该丢的丢掉」，也要「该留的留下」。

### 1.3 一个额外设计：让夹具覆盖 R16 的**第二处**改动

R16 报告 §3 记录了第二个缺陷：`readShape` 的 `GetKeys` 曾别名到 `ListKeys`。
本夹具让 `Order` 的 **edit form 授予 `channel`**（而 list 视图不授予），
于是 `GetKeys ≠ ListKeys`，**第二处改动也被产物证据覆盖**（见 §3.2）。

### 1.4 为什么采 probe1 而不采 probe3

R16 的两个 probe 是两种形状（§0 表格）：

- **probe1**：`customer.list` 保留 compose 列、删掉 `phone` ⇒ list 视图授予是 BIR 列的严格子集。
- **probe3**：把 `customer.list` 换成 `kind: api` 只授予 `name` ⇒ api 视图收窄、无 list 视图。

本批采 **probe1**，理由：

1. `probe1` 走的是**与生产页面同一条路径**（`kind: list` ⇒ 有页 ⇒ 列被收窄），
   测的正是 R16 规则作用的那条路径；`probe3` 的 api 声明**根本不产页**，
   页面仍然来自 BIR，收窄是**间接**发生的。
2. `probe3` 的判别力来自「api 视图收窄」这一**声明层**语义（R14 的产物），
   与本批要钉的「列派生自 L2」不是同一件事；混进来会让归因变糊。
3. `probe3` 需要 `kind: api` + 无 list 视图的组合，其 L2 走的是
   `psdriven.go:168` 的 api 分支（同时授予 list 与 get），覆盖面与 probe1 不同但**不是本批目标**。

⚠️ **未做**：probe3 形状的等价夹具仍**未固化**。这不影响本批目标（本批目标是「列派生」有产物证据），
但如实登记为未完成项（§6.1）。

---

## 2. 落盘清单

| 文件 | 内容 |
|---|---|
| `internal/lower/testdata/ps-narrow-list-columns/input/business.ir.yaml` | BIR：两个实体，实体级 `list_columns` |
| `internal/lower/testdata/ps-narrow-list-columns/input/presentation.yaml` | PS：两个 list 视图（授予为严格子集 / 全集）+ 一个 edit form |
| `internal/lower/testdata/ps-narrow-list-columns/golden/{backend,frontend}.ir.v2.yaml`、`data.projection.yaml` | 三份产物 golden（691 行） |
| `internal/lower/ps_narrow_list_columns_golden_test.go` | 3 个测试（`package lower_test`） |

⚠️ **为什么测试放在 `internal/lower` 而不是 `internal/compile`**：
要驱动真实编译器必须 import `internal/compile`，而 `internal/compile` **import `internal/lower`**
⇒ 同包测试会构成 import cycle。`package lower_test`（外部测试包）是 Go 允许的解法
（仓库内已有 9 个 `compile_test` 等先例）。改动面因此完全落在 lead 给的
`testdata/**` + `internal/lower/*_test.go` 内。

⚠️ **未新增 conformance 扩展**，故 conformance 计数不变（§5）。

### 2.1 实测产物（真实编译器，非推断）

```
$ go run ./cmd/scc compile -o /tmp/r17-ok internal/lower/testdata/ps-narrow-list-columns/input
compiled … → /tmp/r17-ok
  entities:  2 (v2 lowered)   endpoints: 2 (v2)   pages: 6 (v2)   pending: 2 (v2)
```

Order list 页（`golden/frontend.ir.v2.yaml:5-21`）：

```yaml
    - kind: list
      entity: Order
      path: /orders
      search: code
      search_fields: [code, note, channel]     ← 仍是 BIR 驱动的（见 §4.3）
      columns:
        - {name: code, …}
        - {name: note, …}                      ← channel 不在列里
```

L2 键集（`golden/data.projection.yaml:40-53`，`- entity: Order` 块）：

```yaml
    - entity: Order
      list_keys: [id, code, note, created_at, updated_at]        ← 无 channel
      get_keys:  [id, channel, code, note, created_at, updated_at] ← 有 channel（来自 edit form）
```

wire 契约（`golden/data.projection.yaml:109-112`，`view_id: /orders` 的 `row_fields`）：

```yaml
          row_fields: [id, code, note]          ← 与 columns 同源，故跨检按构造通过
```

**确定性**：连跑两次，三个产物 `diff -q` 全部 IDENTICAL。

---

## 3. 判别力注入（塞垃圾）—— 4 次，全部变红

纪律：**只有能变红的东西才算接活**。每次注入后都 `git diff` 确认已还原。

### 3.1 注入①：破坏收窄门控（`frontend.go:77` 加 `&& false`）

```go
if !l.listColumnCarries(ec.Entity, f) && false {   // 注入
```

```
--- FAIL: TestPSNarrowListColumnsGolden
    ps_narrow_list_columns_golden_test.go:71: v2 compile of testdata/ps-narrow-list-columns:
      wire: page /orders reads key "channel" which the entity "Order" list row does not carry
--- FAIL: TestPSNarrowListColumnsAreDerivedFromL2      (同上，同一行失败)
--- FAIL: TestPSNarrowFixtureStaysDiscriminating        (同上，同一行失败)
FAIL
```

用 CLI 复现同一现象：

```
$ go run ./cmd/scc compile -o /tmp/r17-inj internal/lower/testdata/ps-narrow-list-columns/input
compile failed: wire: page /orders reads key "channel" which the entity "Order" list row does not carry
```

✅ 红，且**红在预期处**。已还原（`git diff --exit-code internal/lower/frontend.go` 为空）。

### 3.2 注入②：把 `GetKeys` 别名回 `ListKeys`（`fields.go:147`，R16 的第二处改动）

```go
for _, name := range append([]string(nil), dp.ListKeys...) {   // 注入
```

```
--- FAIL: TestPSNarrowListColumnsGolden
    ps_narrow_list_columns_golden_test.go:93: v2 IR golden drifted for
      testdata/ps-narrow-list-columns/backend.ir.v2.yaml
```

CLI（走渲染层）给出更具体的错误：

```
compile failed: entity Order: wire key "channel" has no physical fact on the entity shape
```

✅ 红。**新夹具因此同时覆盖 R16 的两处改动**，而不只是列门控。已还原。

### 3.3 注入③：往 golden 塞垃圾行

```
$ printf 'junk_column_probe: true\n' >> golden/frontend.ir.v2.yaml
--- FAIL: TestPSNarrowListColumnsGolden
    ps_narrow_list_columns_golden_test.go:93: v2 IR golden drifted for …/frontend.ir.v2.yaml
        junk_column_probe: true
```

✅ 红。证明字节比对本身是活的。已还原。

### 3.4 注入④：把 PS 加宽到授予 `channel`（**夹具自身敏感性守卫**）

这是最有价值的一次：它模拟「有人日后把 PS 改宽 ⇒ 夹具重新变不敏感 ⇒ 闸门悄悄变空」。

```
--- FAIL: TestPSNarrowListColumnsGolden        (backend.ir.v2.yaml drifted)
--- FAIL: TestPSNarrowListColumnsAreDerivedFromL2
    Order list page columns = [code note channel], want [code note]
--- FAIL: TestPSNarrowFixtureStaysDiscriminating
    no entity in the fixture discriminates: every BIR list column reaches its page,
    so the L2 narrowing is the identity everywhere and the golden cannot tell it
    from BIR-driven columns — narrow a PS view's grants back
```

✅ 三条全红。已还原。

---

## 4. golden 逐行归因

### 4.1 `frontend.ir.v2.yaml`（119 行）

| 行段 | 归因规则 | 是否本批目标 |
|---|---|---|
| `app: name/title` | BIR app meta | — |
| list 页 `kind/entity/path/api` | `crud.go:105-114`（pattern 建页） | — |
| `search` / `search_fields` | `crudSearchFields`（`crud.go:179-204`），**BIR 驱动** | ❌ 见 §4.3 |
| **`Order` list 的 `columns: [code, note]`** | **`frontend.go:77` 的 `listColumnCarries` 收窄（R16）** | ✅ **本批钉的就是这 7 行** |
| `Customer` list 的 `columns: [name, phone]` | 同上门控 + BIR 全授予 ⇒ 恒等（对照组） | ✅ |
| create/edit form 的 `fields` | `page.FormFields`（BIR），**不受本门控收窄** | ❌ R16 规则只作用于 `out.Columns` |
| `menus` / `apis` | pattern 派生 | — |
| `pending: dp:l1, dp:l4, ps:compose, ps:label, ps:emphasis, ps:form-order, ps:interaction, ps:overlay` | v2 **不消费** PS 语义（R16 §8.1 未闭合项） | ⚠️ 见 §6.2 |

### 4.2 `data.projection.yaml`（308 行）

| 行段 | 归因规则 |
|---|---|
| `Order.list_keys: [id, code, note, created_at, updated_at]` | `DeriveV2FromPS`（`psdriven.go:147` list 分支）+ `withSystemCarry` |
| `Order.get_keys: [id, channel, code, note, …]` | `psdriven.go:164-167`（**EDIT** form 才授予）+ `withSystemCarry` |
| `Customer.list_keys ≡ get_keys` | 对照组：list 视图授予全部 ⇒ 两个集合恰好相同 |
| `filter_keys` / `sortable` / `search_keys` / `query_keys` / `pagination` | `DeriveRequests`（L3），未受本批影响 |
| `views: []` | `DeriveV2FromPS` 不填 L1（既定语义，非本批引入） |
| `wire.*.row_fields: [id, code, note]` | `wire.go:390-445` `listRowFields`，与页面列**同源** ⇒ 跨检按构造通过 |
| `wire.read_shapes` | 与 L2 同源（L4 段） |

### 4.3 ⚠️ 一条必须如实说明的**范围边界**（不是缺陷，但值得登记）

Order list 页的 `search_fields` 是 `[code, note, channel]`，**含 `channel`**；
而 `columns` 是 `[code, note]`，**不含**。

即：**R16 的收窄只作用于 `columns`，不作用于 `search_fields`。**

核对依据：
- `frontend.go:65` 的 `withoutCropped(out.SearchFields, authz.Cropped)` 只做
  **S3a-3 授权裁剪**，不做 L2 收窄；
- DP 的 `filter_keys` 含 `channel`，即 search 面与 DP 自洽；
- `wire.listRowFields` 只校验页面 **columns**，不校验 search 面。

⇒ 这与 R16 提交自述的定位一致（"This is a narrowing, not a replacement …
the page's column order is still the pattern's"），**不是回归**。
但它意味着「列由 PS 派生」这句话的**准确范围是 columns，不是整个页面读面**。
本夹具把这个边界**显式化**了（golden 里两处并排可见）。

---

## 5. conformance 计数（**写明口径**）

⛔ 未使用 `--level 2`（触发前端 typecheck，本项目已登记 4 次 npm/tdesign 间歇故障）。
⛔ 未跑仓库根的 `./scc`（陈旧二进制，早于 R14-R16，会假红）。
✅ 二进制来自 `regress.sh build`：`/tmp/scc-regress/integrate-sc-mini-501/scc`。

先确认 `--extension` 真的生效（用不存在的扩展名）：

```
$ scc conformance --extension no-such-ext
conformance failed: unknown conformance extension "no-such-ext"
```

| 口径 | 命令 | R16 基线 | 本批 | 差 |
|---|---|---|---|---|
| **单跑**（不带 `--level`） | `scc conformance --extension presentation.x6` | T0 **77** passed / 0 skipped | T0 **77** passed / 0 skipped | **0** |
| **聚合**（不带 `--extension`） | `scc conformance` | T0 **50** passed / 0 skipped | T0 **50** passed / 0 skipped | **0** |

T1/T2 三种口径下均为 `0 passed, 0 skipped`（未带 `--templates`，符合基线）。

**计数为何不变（逐条归因，非「没影响」）**：本批**未新增 conformance 扩展、未新增 conformance 断言、
未移动任何既有 golden**。新夹具是 Go 测试级 testdata（`internal/lower/testdata/**`），
由 `TestPSNarrowListColumnsGolden` 驱动，**不经过 `conformance.Run`**。
`git status --short internal/compile/testdata/ conformance/ examples/` 为**空**
⇒ 既有 6 个 v2ir golden 与 x6 扩展产物 byte-identical。

> ✅ **口径与 R16 基线一致，lead prompt 给的基线本批复核为真**：实测
> **单跑 = 77、聚合 = 50**，与 lead prompt 给的两个数、与 R16 报告 §6 的修正口径三方一致。
> ⛔ 未出现「单跑 50 / 聚合 77」那种对调（本项目历史上栽过一次）。

---

## 6. 零回归硬证据

```
$ go build ./...                        → exit 0
$ go test -count=1 ./...                → exit 0
    ok 包 = 19   FAIL 包 = 0   无测试包 = 7   总包 = 26   （19+7=26，与 `go list ./...` 交叉核对）
```

⚠️ **按纪律 3 给出未执行数**：26 个包中 **7 个包无测试文件**（`no test files`），
故「跑过断言」的包是 **19/26**，不是 26/26。
`-count=1` 关缓存，避免「一个测试都没跑却 exit 0」的假绿。

**既有夹具零漂移**：

```
$ git status --short internal/compile/testdata/ conformance/ examples/
(空)
```

**改动面自查**（`git show --stat HEAD`）：6 个文件，全部在 lead 给的改动面内
（`testdata/**` + `internal/lower/*_test.go`）。
⛔ 未碰 `internal/presentation/`、`internal/prespec/`、`internal/projection/psdriven.go`、`schemas/`、
`internal/conformance/runner.go`、`internal/pattern/{crud,merge}.go`、`internal/projection/wire/wire.go`。
⛔ 未给 PS 夹具加 `mode` 字段。
⛔ 提交带 pathspec，并行 agent 的 `internal/presentation/zz_probe_test.go` **未暂存、未提交**（已核验）。

**容器验收**：**未跑，也不需要**。本批只新增 IR 级 testdata 与测试，
未触碰任何运行时行为与模板，产物是 IR，证据即 §2.1 / §3 的实测输出。

---

## 7. 未完成项（如实写没做的事）

1. **probe3 形状未固化**（§1.4）。本批只做了 probe1（list 视图授予严格子集）。
   probe3（`kind: api` 视图收窄、无 list 视图）的等价夹具仍不存在。
   它测的是**声明层**的收窄，与本批目标不同，但 R16 报告的 probe 集合确实只覆盖了一半。
2. **`ps:compose` / `ps:label` / `ps:emphasis` 等 7 条 pending 一条未删**（沿用 R16 §8.1）。
   本夹具的 PS **故意**写了 `label` / `emphasis`，golden 的 `pending:` 段证明 v2 **没有**消费它们
   —— 这是既定的未闭合项，本批未动，也不应由本批关闭。
3. **收窄只作用于 `columns`，不作用于 `search_fields`**（§4.3）。如实登记为范围边界，
   未改代码（超出本批文件域，且 R16 自述该门控就是「narrowing, not a replacement」）。
4. **`projection.go:58-60` 的 S1 注释过时问题未处理**（R16 §8.2 登记，本批未动）。
5. **未跑容器级 PHP/MySQL 验收**（理由见 §6）。
6. **golden 的覆盖范围**：只比对 3 个 v2 产物，未比对渲染出的 `.vue` 等模板产物
   —— 因为本批未触碰渲染层。若日后有人质疑「列最终是否真的没出现在页面上」，
   需要的是渲染层证据，那是另一批的事。

---

## 8. 对 lead 前提的修正 / 补正

1. **事实②需补正**（§0）：`crud.go:113` 的 `e.ListCols` 来自**实体级** `list_columns`
   （`internal/pass/expand.go:136`），**不是** `crud` pattern 的 params。
   实体不声明 `list_columns` 时它为空 —— 设计夹具时踩过这个点。
2. **probe3 的地位**（§1.4）：lead 说「把 probe1/probe3 固化」，但两者测的不是同一件事。
   本批只固化 probe1，probe3 未做（§7.1）。若 lead 认为 probe3 也必须在 CI，
   那是一个独立的、测声明层收窄的夹具，本批未交付。
3. **「golden 变红」的实际形态**：破坏收窄门控时，新夹具**不是** golden 字节漂移，
   而是**编译在 wire 跨检处直接失败**（`t.Fatalf("v2 compile …")`）。
   这是结构性的、不是意外：收窄门控与 wire 跨检读**同一个载体** `dp.ListKeys`，
   所以「门控失效」必然表现为「跨检报错」而非「产物不同」。
   ⛔ 因此**不能**声称本夹具证明了「golden 会因门控回归而漂移」——
   它证明的是「**闸门会因门控回归而变红**」，且红在预期处。
   纯字节漂移的证据来自注入②（GetKeys 别名）与注入③（塞垃圾行）。