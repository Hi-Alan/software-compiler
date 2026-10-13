# R21 —— mode 挂页面（owner 裁决②落地）

> 分支 `integrate/sc-mini` · 代码提交 `308a7e1` · golden 提交 `69c9a02`
> 口径：全部命令在本 worktree 实跑，日志只取摘要。

## 1. 一句话结论

`mode` 作为页面事实挂到了 `capir.PageCap.Mode` 并贯通到 `tir2.Page.Mode`，
`wire.isEditForm` 改为读它、停止按路径反推；**20 个 golden 共 168 行新增、
0 行删除，每行都是 `mode:`（84 create / 84 edit），无一处取值与路径不符**；
`isEditForm` 判定**零翻转**，wire 产物与诊断逐字节不变。

---

## 2. 三步接线

| 步 | 文件 | 改动 |
|---|---|---|
| 1 | `internal/capir/types.go` | `PageCap`（`:863`）加 `Mode string \`yaml:"mode,omitempty"\``（位置紧跟 `Kind`，与 `tir2.Page` 同序）；新增 `ModeCreate` / `ModeEdit` 常量对（`:848-849`，对齐 sc-mini `internal/capir/types.go:27-28`） |
| 1 | `internal/pattern/crud.go:122,133` | `/create` 页 ⇒ `ModeCreate`；`/:id/edit` 页 ⇒ `ModeEdit`。list 页（`:104`）**不填** |
| 1 | `internal/pattern/search.go:175` | `Kind: "list"` ⇒ **不填**（判断依据见 §5） |
| 2 | `internal/lower/frontend.go:53` | `tir2.Page{...}` 加 `Mode: page.Mode`（全仓唯一构造点，只此一行） |
| 3 | `internal/projection/wire/wire.go:553` | `isEditForm` 由 `strings.Contains(page.Path, ":id")` 改为 `page.Mode == "edit"`，注释整段重写 |

**顺带修正的活误导**：`internal/tir2/frontend.go` 里 `Mode` 字段原注释写着
「Not emitted yet」——本批之后这句就是假的，已随字段改为陈述当前事实；
同段 `Page` 类型注释里「mode have no producer」一并删去。

---

## 3. golden 逐文件归因（最重要）

**总体**：20 个文件，**168 insertions / 0 deletions**。
全量 diff 行普查（`git diff -U0 | grep -E '^[+-]'`）显示**每一行都是 `+mode: ...`**，
无任何删除行、无任何其他内容的改动。

| golden | 层 | 页面条目 | form+mode | list 页带 mode | mode/path 不符 |
|---|---|---|---|---|---|
| `conformance/extensions/presentation.x6/expected/capability.ir.yaml` | CapIR | 3 | 2 | 0 | 0 |
| `conformance/level-1/quote-to-cash/expected/capability.ir.yaml` | CapIR | 21 | 14 | 0 | 0 |
| `conformance/level-2/crud-search/expected/capability.ir.yaml` | CapIR | 3 | 2 | 0 | 0 |
| `conformance/level-2/lifecycle/expected/capability.ir.yaml` | CapIR | 3 | 2 | 0 | 0 |
| `conformance/level-2/procurement/expected/capability.ir.yaml` | CapIR | 12 | 8 | 0 | 0 |
| `conformance/level-2/quote-to-cash/expected/capability.ir.yaml` | CapIR | 21 | 14 | 0 | 0 |
| `conformance/level-2/unit-conversion/expected/capability.ir.yaml` | CapIR | 3 | 2 | 0 | 0 |
| `examples/quote-to-cash/ir/capability.ir.yaml` | CapIR | 21 | 14 | 0 | 0 |
| `testdata/crm/capability.ir.yaml` | CapIR | 9 | 6 | 0 | 0 |
| `internal/compile/testdata/v2ir/conformance-level1-quote-to-cash/frontend.ir.v2.yaml` | v2 tir2 | 21 | 14 | 0 | 0 |
| `internal/compile/testdata/v2ir/conformance-level2-lifecycle/frontend.ir.v2.yaml` | v2 tir2 | 3 | 2 | 0 | 0 |
| `internal/compile/testdata/v2ir/conformance-level2-unit-conversion/frontend.ir.v2.yaml` | v2 tir2 | 3 | 2 | 0 | 0 |
| `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml` | v2 tir2 | 3 | 2 | 0 | 0 |
| `internal/compile/testdata/v2ir/crm/frontend.ir.v2.yaml` | v2 tir2 | 9 | 6 | 0 | 0 |
| `internal/compile/testdata/v2ir/led-erp/frontend.ir.v2.yaml` | v2 tir2 | 33 | 22 | 0 | 0 |
| `internal/compile/testdata/v2ir/led-erp-full/frontend.ir.v2.yaml` | v2 tir2 | 39 | 26 | 0 | 0 |
| `internal/compile/testdata/v2ir/lookup-demo/frontend.ir.v2.yaml` | v2 tir2 | 6 | 4 | 0 | 0 |
| `internal/compile/testdata/v2ir/procurement/frontend.ir.v2.yaml` | v2 tir2 | 12 | 8 | 0 | 0 |
| `internal/compile/testdata/v2ir/quote-to-cash/frontend.ir.v2.yaml` | v2 tir2 | 21 | 14 | 0 | 0 |
| `internal/lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml` | v2 tir2 | 6 | 4 | 0 | 0 |
| **合计** | | **252** | **168** | **0** | **0** |

### 3.1 归因方法与其自证

⚠️ 本项目的教训是「采到了 ≠ 采对了」。这里的扫描器**先自证、后使用**：

- **判据**：每个 form 页恰好多一行 `mode:`；取值与路径一致
  （`/create` ⇒ `create`，含 `:id` ⇒ `edit`）；list 页不得有 `mode`。
- **自证**：构造 4 份已知样本（原件 + 三种人为破坏），要求扫描器给出**四种互不相同**的结果：

  | 样本 | 期望 | 实测 |
  |---|---|---|
  | 原件 | `BAD=0` | `entries=33 form+mode=22 BAD=0` |
  | 交换一对 create/edit | 恰好 2 处不符 | `BAD:mode-path-disagree ×2` |
  | list 页加 mode | 恰好 1 处 `mode-on-non-form` | `BAD=1`（第 5 行） |
  | 删掉一个 form 的 mode | 恰好 1 处 `form-without-mode` | `BAD=1`（第 33 行） |

- ⚠️ **扫描器自身返工过 3 次**，每次都是被数据打脸而非被推理打脸，记录在此以免后人重蹈：
  1. 首版按 `- kind:` 定位 ⇒ `path=None` 全线失灵（字段缩进是 `dash+2`，我写成 `dash+4`）；
  2. 二版把页面缩进硬编码为 `base+2` ⇒ 在 `pages:` 顶格的 v2 文件上**采到 0 个页面**
     （**静默假阴性**：0 错误看起来像「通过」）；
  3. 三版 `- kind:` 定位在 `led-erp` 上**少算 2 个 form 页**——`tir2.Page` 首个字段是
     `Derives`，带 derives 的页以 `- derives:` 开头，其 `kind:` 行**没有短横**。
     改结构化定位（`pages:` 下同缩进的短横行）后，22 = `grep -c 'mode: create'`(11) + `mode: edit`(11)，与独立手段一致。
  ⇒ 最后一版另加 `entries==0 ⇒ 返回 2（FATAL）` 的自检，把「静默采到 0」变成硬失败。

- **双重对账**：每个文件「diff 新增行数」与「归因出的 form+mode 数」逐一相等，
  20 个文件全部对上；合计 168 = 168。

### 3.2 未被触碰的 golden（有意不改）

- **v1 `frontend.ir.yaml` 全部未动**（`testdata/crm/`、`conformance/level-1|2/*/expected/`、
  `examples/quote-to-cash/ir/`、`conformance/extensions/presentation.x6/expected/`）。
  依据：`internal/tir/types.go:320` 的 **v1 `tir.Page` 没有 `Mode` 字段**，
  本批的 `tir2.Page` 是另一层。已用两条独立手段确认：
  ① `git show --name-only 69c9a02` 中无任何 `frontend.ir.yaml`；
  ② 通读 `tir.Page` 定义确认无 `Mode`。
  ⇒ 扫描器最初把这 9 个文件报成「缺 mode」是**假阳性**，已排除。
- `internal/pattern/registry_merge_test.go` 里的 `PageCap` 夹具**未改**（按文件域纪律）。

---

## 4. `isEditForm` 判定翻转清单

### 🔴 我推翻 lead 的前提④：「`/create` 与 `/:id/edit` 两页原本都判为 edit」不成立

prompt 第4 条要求「明确报告哪些页的判定从 true 变成 false」。实测结果是：

> **168 个 form 页上，翻转数 = 0。**

| 项 | 值 |
|---|---|
| 受检 form 页 | 168 |
| 旧判定（路径含 `:id`）为 true | 84 |
| 新判定（`mode == "edit"`）为 true | 84 |
| **翻转（true→false 或 false→true）** | **0** |

分布实测为 `{(create, 路径无 :id): 84, (edit, 路径含 :id): 84}`，
两个载体在这 168 页上**恒一致**。

**为什么 lead 的前提不成立**：`strings.Contains("/customers/create", ":id")`
返回 **false** —— `/create` 路径本来就不含 `:id`，旧实现判它是 **create**。
旧实现从未把 `/create` 误判为 edit。

**该结论已双向复验**：
1. 换独立写法重算同一集合（两种遍历路径）⇒ 同样 168 / 0 翻转；
2. **反向对照**：把同一段判别逻辑跑在人为交换过的副本上 ⇒ 报出 2 处不符，
   证明该判别**有能力变红**，0 翻转不是判别失灵。

**对 golden / 诊断的影响**：**无**。`isEditForm` 的返回值逐页不变，
故 wire 的 `detail` / `submit` source 逐字节不变 —— 这一点也由
「`data.projection.yaml` 在本次 golden 提交中一行未改」独立佐证
（该文件承载 wire 契约，若判定有任何变化必然漂移）。

⚠️ **该佐证本身已反向验证有判别力**（否则「没变」可能只是闸门失灵）：
把 `isEditForm` 注成 `!=` 后，`TestV2IRGolden` 立刻报出 **6 个
`data.projection.yaml` 漂移**（crm / led-erp / led-erp-full / lookup-demo /
procurement / quote-to-cash）⇒ 这些 golden **确实**在守 wire 判定；
本批它们一行未改，故判定确未变。

⇒ 因此 prompt 的**停止条件「若 `/create` 页拿到 `edit`」未触发**：
取值方向正确（84 create 全在 `/create` 路由上，84 edit 全在 `:id` 路由上）。

---

## 5. `search.go` 的取值判断依据（改动前 `:171`，改动后 `:175`）

**结论：不填 mode（保持 unset）。**

依据：读 `internal/pattern/search.go:175-188`，该处构造的是
`Kind: "list"` 的**列表页**（`Path: "/" + path`、`ListColumns: ...`），
search pattern 只展开列表面、不产生任何 form 页。既然没有 create/edit 路由可记录，
`mode` 无从取值；且 `mode` 只对 `kind: form` 有意义，填了就是噪声。
已在该处留注释说明这一判断，避免后人误以为是漏填。

（对照：`crud.go` 的 list 页 `:104` 同样不填，理由相同。）

---

## 6. 空 `page.Mode` 的处理与理由

**处理**：空值判定为「非 edit」，即 `page.Mode == "edit"` 为 false。

**理由**：
1. **不静默当成 create 的风险是真实的**：`edit` 为真才会产生
   `detail`（edit 预填的 entity read）；把一个没声明 mode 的 form 静默当成
   edit 会凭空引入一个 GET `/api/x/:id` 消费者 —— 那才是掩盖问题。
2. **不静默当成 edit**（即保留旧路径判定）会让两个载体继续并存，
   与本批「收敛为单一来源」的目的相反。
3. **与现状对空路径的行为一致**：旧实现对一条不含 `:id` 的路径返回 false，
   所以「空 ⇒ 非 edit」不改变任何既有声明的含义。
4. **空值本不该出现**：crud pattern 的两个 form 页都声明了 mode
   （§3 的 168 页 0 例外可证）。若出现，只可能是尚未学会声明 mode 的新 pattern。

**为何不改成显式报错**：那是**行为变更**（把一类当前合法的输入变成硬失败），
按 prompt 的停止条件需 owner 裁决，本批不做。已在函数注释里写明这一点，
使后来者看到的是一个已知的、被登记的选择，而不是疏漏。

⚠️ 唯一真实触发该分支的地方是 `wire_test.go` 的夹具 —— 它手工构造
`tir2.Page` 而不走 Lower。已给它补上 `Mode: "create"` / `Mode: "edit"`
（与 Lower 现在产出的形状一致），**不是**为了让测试变绿而绕过空值逻辑：
不补的话测试本就该红，因为夹具没有它本该声明的事实。

---

## 7. 判别力注入结果（必须能变红才算接活）

| # | 注入点 | 注入内容 | 预期红处 | 实测 |
|---|---|---|---|---|
| 1 | `wire.isEditForm` | `==` 改为 `!=` | create 页误得 edit 语义 | 🔴 `wire_test.go:177`（create 的 POST submit 断言）；全量另有 6 处 golden 漂移 |
| 2 | `wire.isEditForm` | `&& false`（恒假） | edit 页失去预填 | 🔴 `wire_test.go:196`（**与注入1 不同的一行**：edit 的 detail 断言） |
| 3 | `pattern/crud.go`（**生产者侧**） | 交换 create/edit 取值 | `/create` 页拿到 `edit` | 🔴 4 个包变红：`compile`（TestLowerCRMGolden / TestLowerQuoteToCashGolden / TestMasterDetail×2 / TestV2IRGolden）+ `conformance` 三套 + `pass` |

注入1 与注入2 **红在不同行**，说明 create 与 edit 两条断言各自独立成立。
注入3 证明闸门在**生产者**侧也能拦住取值写反，不只是消费端。

三次注入全部还原，`git status` 确认 `crud.go` / `wire.go` 与 `HEAD` **零差异**，
还原后全量测试恢复 19 ok / 0 FAIL。

---

## 8. 零回归证据

| 检查 | 结果 |
|---|---|
| `go build ./...` | **exit 0** |
| `go vet`（6 个相关包） | **exit 0** |
| `go test -count=1 ./...` | **exit 0**；**19 ok / 0 FAIL** |
| 未执行数 | **7 个包无测试文件**（`cmd/sra-golden`、`capir`、`naming`、`patternref`、`prespec`、`tir`、`trace`）⇒ 26 个包 = 19 测 + 7 无测试文件 |
| conformance 单跑 `scc conformance --extension presentation.x6`（**不带 `--level`**） | **T0 77 passed, 0 skipped** = 基线 77，**未变** |
| conformance 聚合裸跑 `scc conformance` | **T0 50 passed, 0 skipped** = 基线 50，**未变** |
| 二进制来源 | `/tmp/scc-regress/integrate-sc-mini-501/scc`，**改动后于 21:29 重建**；⛔ 未跑仓库根 `./scc` |

⚠️ **口径**：T1 target static = 0 passed、T2 behavior = 0 passed（两次跑均如此，
与基线同形）。⛔ 未使用 `--level 2`。

**conformance 计数未变**，故无「多了/少了哪几条断言」需要归因。

**gofmt**：`capir/types.go` 与 `pattern/search.go` 改动前**本就不干净**
（前者是 `AttachmentCapabilities` 的既有对齐、后者是 `searchConfig` 的既有对齐），
本批**未新增**任何 gofmt 差异段（改前后 hunk 数均为 1，且 hunk 内容不含本次改动）。
`lower/frontend.go`、`wire.go`、`tir2/frontend.go`、`crud.go`、`wire_test.go` 全程干净。

---

## 9. 未完成项 / 本批有意未做

1. ⛔ **「一视图两页」未修**（按文件域）：`findView` 的 `(entity,kind)` 匹配、
   `internal/prespec/`、`internal/presentation/`、`schemas/` 一律未动。
   本仓仍存在 `crud` 一个实体生成两个 `Kind:"form"` 页而 PS 只有 1 个 form 视图的格局，
   **两页仍会命中同一视图** —— 这是另一次产品语义裁决，本批不碰。
2. ⛔ **空 `page.Mode` 未改为显式报错**（行为变更，见 §6，理由已登记在注释里）。
3. ⛔ `internal/compile/compile.go`、`internal/conformance/runner.go` 未改。
4. ⛔ 未加 `mode` 的**校验**（例如「form 页必须声明 mode」）。当前空值只靠注释约束，
   没有闸门。若要加，属于新增约束，需确认不会打脸测试夹具（`registry_merge_test.go`
   等按纪律未改的夹具里有无 mode 的 form 页）。
5. ⚠️ **`isEditForm` 未与其他载体做一致性断言**：本批证明了「当前一致」，
   但没有加一条测试把「mode 与路径必须一致」钉住 —— 这条断言会在
   「一视图两页」那批真正需要它（PS mode 与页面 route 可分开）时才成立。

## 10. 顺带修正的失真注释（登记，非本批范围扩大）

- `internal/tir2/frontend.go`：`Mode` 字段原注释「Not emitted yet (see Kind)」
  与 `Page` 类型注释「mode have no producer」在本批后成为假话，已随改动一并改写。
  （属本批字段接线的一部分，非顺手重构。）

## 11. 对 lead 前提的更正

| # | lead 前提 | 实测 | 处置 |
|---|---|---|---|
| 4 | 「`/create` 与 `/:id/edit` 两页原本都判为 edit，改动后 `/create` 判定翻转，**这本身是行为变更**」 | **不成立**。旧判定 `Contains(path,":id")` 对 `/create` 返回 false，168 个 form 页上翻转数 = **0** | 已按实测报告；未按「行为变更」处理，也未据此触发停止条件 |
| 3 | 「`capir.PageCap{}` 生产构造点共 4 处」，并自陈此前漏计 `search.go:171` | **正确**，4 处齐全（`crud.go` ×3 + `search.go` ×1），测试夹具中的若干处按纪律未动 | 已全部核实并赋值 |
| 1 | 「`omitempty` 不会救你，产物必变」 | **正确**：168 行新增 | 已在 §3 逐文件归因 |