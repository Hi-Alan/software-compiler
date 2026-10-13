# R16 — v2 前端 list 列改由 PS 派生

> 目标：让 v2 前端的 list 页面列由 PS（Presentation Spec）派生，而不是由 BIR 的 `list_columns`
> 派生，从而使 `wire.go` 的跨检**按构造通过**。
>
> 结论一句话：**做到了，且跨检没有被削弱**（判别力注入证明它仍然是活的 fail-fast 闸门）。
> 但过程中发现了**第二个独立的既有缺陷**（GetKeys 别名），必须一并修，否则同一个输入仍然编译失败。

---

## 0. 缺陷的实测复现（先证明问题存在，再动手）

在**未修改**的代码上，用 `examples/crm` 的副本改 PS：

| 探测 | PS 改法 | 原代码结果 |
|---|---|---|
| probe1 | `customer.list` 只留 compose 列（parts `[name, level]`），删掉 `phone` | ❌ `wire: page /customers reads key "phone" which the entity "Customer" list row does not carry` |
| probe3 | `customer.list` 换成 `kind: api` 只授予 `name` | ❌ 同上（`phone`） |
| probe2 | 删掉 `customer.list` 视图 | ✅ 通过（该实体退回 baseline，两边恰好一致） |

⇒ 缺陷**确实存在**，且有两种不同形态：list 视图授予不足、api 视图收窄而无 list 视图。

**根因**：`internal/lower/frontend.go` 的列取自 `page.ListColumns`（BIR），而 `read_shape` 的 L2 键集
取自 PS（R12 已接线）。两个来源问同一个问题，必然对不上。

---

## 1. 设计决策与备选方案对比

### 决策：**在 lowering 处按 L2 收窄**，而不是把 `Project` 接到 v2

lead 给的三条约束我逐条复核过：

| lead 的线索 | 我的复核结论 |
|---|---|
| `frontend.go:56-67` 是 BIR 驱动 | ✅ 属实，就是这里 |
| `projectListColumns` 只追加 compose、不删除未授予列 | ✅ 属实，这是 v1 的形态 |
| `projectForm` 用 `EffectiveFormFields` 重排并收窄 | ✅ 属实，**但那是 v1 的 `tir.Page`** |
| v2 不经过 `presentation.Project`（§41.7） | ✅ 属实，`runV2` 走 `:324` 的 `lower.Lower` |

| 方案 | 是否采纳 | 理由 |
|---|---|---|
| **A. 复用 `presentation.Project`** | ❌ 否 | `Project(frontend *tir.FrontendIR, ...)` 操作 `tir.Page`；v2 是 `tir2.Page`（`internal/tir2/frontend.go:58` 的 `PageCol` 是另一个类型，无 `Format`/`Parts`/`Emphasis`）。强行复用要么造第二套类型，要么给 `tir2.PageCol` 加字段——后者正是 lead 的停止条件。 |
| **B. 让 v2 走 `Project`**（新增 `ProjectV2`） | ❌ 否 | 需要把 PS 传进 v2 的 lowering 或加一个 v2 投影阶段。但 **`projectListColumns` 的形态本身就是缺陷的成因之一**（它只追加、不收窄）。沿用它等于把"BIR 列穿透"照抄一遍。 |
| **C. 在 lowering 处按 L2 收窄**（采纳） | ✅ 是 | 列与 `read_shape` 读**同一个载体**（`l.dp[entity].ListKeys`）。页面读什么、响应带什么，是同一个事实读一次，不是两次推导。这也让判据七（同名不等于同源）得到满足：没有第二套列来源。 |

### 关于「page.ListColumns 还有没有用」

保留。它仍是**列顺序**和**候选集**的来源——收窄是**过滤**，不是替换。理由：
- `projectForm` 的形态（PS 决定顺序与成员）对应的是 v1；v2 直接照搬需要改 `tir2.PageCol`。
- 列顺序不是本批要解决的问题；改动它会让 golden 变动而归因不清。

### 收窄的判定口径（关键设计点）

判定跑在 **`responseKeys(f)`**（`internal/lower/composite.go:55`）上，**不是**逻辑字段名上：

- 地址列 → 每个 subfield 键都必须被携带；
- money/quantity 列 → 字段键 **和** 卫星常量键都必须被携带。

理由：`wire.listRowFields`（`wire.go:407-443`）用的就是这套展开。若只测逻辑名，一个
**部分携带**的复合列会通过收窄、然后死在跨检上——那等于没修。测试
`TestListColumnAddressNeedsEverySubfieldKey` / `TestListColumnCompositeNeedsEveryWireKey`
钉住这一口径。

---

## 2. 改动的精确清单

| 文件 | 改动 |
|---|---|
| `internal/lower/frontend.go` | `lowerPage` 的 list 分支增加 `if !l.listColumnCarries(ec.Entity, f) { continue }`；新增 `listColumnCarries`；更新函数注释说明两条收窄规则是同一个判断 |
| `internal/lower/fields.go` | `readShape` 的 `GetKeys` 不再别名 `ListKeys`，改为对 `dp.GetKeys` 单独 join |
| `internal/lower/ps_list_columns_test.go` | 新增，8 个测试 |
| `internal/lower/get_keys_split_test.go` | 新增，3 个测试 |
| `internal/projection/wire/list_row_crosscheck_test.go` | 新增，3 个子测试（**只加测试，不碰检查逻辑**） |

**合计**：2 个源文件 +74/−3，3 个新测试文件。

### 禁改文件确认

```
git diff --name-only internal/projection/wire/ internal/conformance/runner.go \
                    internal/pattern/merge.go internal/pattern/crud.go
→ (空)
```

`wire.go` 的检查逻辑、`runner.go`、`merge.go`、`crud.go` **一个字节都没动**。
`wire.go:397` 的 `return fmt.Errorf(...)` 仍是 `return nil, err` 的 fail-fast。

---

## 3. 第二个缺陷：`GetKeys` 别名（**必须报告**）

修好列之后，probe1/probe3 不再死在 `wire.go:397`，而是**往下**死在：

```
entity Customer: wire key "phone" has no physical fact on the entity shape
    ← internal/render/v2/context.go:148 (joinWireKeys)
```

### 判定：**既有缺陷，非本批引入**

用 `git stash` 在**原代码**上验证：原代码 probe1 死在更早的 `wire.go:397`，所以这个缺陷
**一直被掩盖**。它只在跨检不再先报错时才暴露。

### 根因

`internal/lower/fields.go:146` 原为：
```go
GetKeys: append([]tir2.ReadKey(nil), joined...),   // joined 来自 dp.ListKeys
```

L2 契约还是 baseline 时 `GetKeys ≡ ListKeys`（S1 在 `projection.go:58-60` 就这么记的），
别名成立。**PS 驱动的派生第一次把两者拆开**：
- ListKeys = 各 list 视图授予 ∪ 他实体 form 的 lookup 键
- GetKeys = **仅 EDIT form** 的授予（create form 只写不 prefill）

于是一个 edit form 可以授予某个 list 视图没授予的字段，而实体读把它**静默丢掉**。

### 为什么不属于「需要停下报告」的范围

- 不在 lead 列出的三个停止条件里（不需要解冻 Pattern 层大改 / 不需要改 `runner.go` / 不需要新增 `PageCap` 字段）；
- 改动面是 `internal/lower/`，在 lead 给的主要改动面内；
- 判据是**确定性的**：`readShape` 自己的注释写着「the DP owns which keys exist and in what
  order」，而代码违反了它自己声明的规则。这不是 §41.10 那类需要人做语义裁决的选择题。

### 一个我**没有**擅自决定的点

`projection.go:58-60` 的 S1 注释「GetKeys ≡ ListKeys」现在已经**过时**（PS 派生下不再成立）。
我**没有**去改它——那是 DP 层的语义文档，且 `projection/**` 不在本批改动面内。
**建议后续批次同步该注释**，否则下一个人会按它重新引入这个别名。

---

## 4. 判别力注入结果

**纪律：只有能变红的东西才算接活。**

### 4.1 列收窄门控 → `&& false`

```
--- FAIL: TestListColumnsNarrowToTheL2ReadContract
    ps_list_columns_test.go:67: list columns = [name code note], want [name note]
--- FAIL: TestListColumnCompositeNeedsEveryWireKey/satellite_missing_drops_the_column
    ps_list_columns_test.go:114: columns = [name price], want [name]
--- FAIL: TestListColumnAddressNeedsEverySubfieldKey
    ps_list_columns_test.go:142: columns = [name addr], want [name]
--- FAIL: TestListColumnNoDPEntryKeepsNoColumns
    ps_list_columns_test.go:174: columns = [name code note], want none
--- FAIL: TestLowerPageColumnsAreWireSafe
    ps_list_columns_test.go:225: column "code" reads key "code" which the L2 list contract does not carry
```

5 个测试变红，且**红在预期行**。已还原。

### 4.2 GetKeys 门控 → 还原成别名

```
--- FAIL: TestReadShapeJoinsTheDPGetKeys
    get_keys_split_test.go:81: GetKeys = [id name created_at updated_at], want [id name note created_at updated_at]
--- FAIL: TestReadShapeKeepsTheTwoSetsIndependent
    get_keys_split_test.go:107: GetKeys = [id name created_at updated_at], want the get set to keep only its own grant
--- FAIL: TestReadShapeGetKeysUnresolvableIsAnError
    get_keys_split_test.go:124: an unresolvable DP get key must be an error, not a silent drop
```

3 个变红，红在预期行。已还原。

### 4.3 ★ 关键：**跨检本身没有被削弱**（lead 明确点名的风险）

把列收窄门控改成 `&& false`（模拟回归），再跑真实编译器：

```
$ go run ./cmd/scc compile -o /tmp/r16-inj1 /tmp/r16-probe
compile failed: wire: page /customers reads key "phone" which the entity "Customer" list row does not carry
```

**`wire.go:397` 照常报错**。这证明：
- 「跨检通过」是因为构造对了，**不是**因为检查被删了或降级了；
- 两条被否决的偷懒路径我都没走。

另加一个常驻测试 `TestWireListRowCrossCheckStillFires`，直接断言 `wire.Wire` 仍会拒绝
未携带的列（两个分支都覆盖：`column "secret" matches no key` 与 `reads key "note"`），
使得「通过」与「被删」从此在外部观察上不可混淆。

### 4.4 塞垃圾（golden 闸门）

往 `internal/compile/testdata/v2ir/crm/frontend.ir.v2.yaml` 的 Customer list 页塞
`junk_column_probe: true`：

```
--- FAIL: TestV2IRGolden/crm
    v2_ir_test.go:69: v2 IR golden drifted for crm/frontend.ir.v2.yaml
```

闸门变红，已还原（`git status` 确认 testdata 干净）。

---

## 5. golden 归因

**结论：无任何 golden 变化。**

```
$ git status --short internal/compile/testdata/ internal/conformance/
(空)
```

**为什么零变化**（先归因后落盘的原则）：
- 两个 PS 夹具（`examples/crm`、`conformance/extensions/presentation.x6`）的 PS 授予
  **覆盖了各自 BIR 的全部 list 列**，所以收窄是恒等变换；
- 我用脚本扫了全部 `internal/**/testdata/**/data.projection*.yaml`，确认
  **0 个实体**存在 `GetKeys ≠ ListKeys` ⇒ GetKeys 的 join 对所有已发布夹具都产出同样的字节。

⚠️ **踩过的坑（如实记录）**：我第一次扫描用的正则**截断了每个键集的最后一个键**，
导致误报 7 个文件「GetKeys ≠ ListKeys」。修正解析后是 **0**。
这是「没采到 ≠ 不存在」的镜像：**采到了 ≠ 采对了**。修正后才据此下「零 golden 变化」的结论。

---

## 6. conformance 计数（**写明口径**）

先确认 `--extension` 真的生效（用不存在的扩展名验证）：
```
$ scc conformance --extension no-such-ext
conformance failed: unknown conformance extension "no-such-ext"
```

| 口径 | 命令 | 基线（未修改代码） | 本批 | 差 |
|---|---|---|---|---|
| **单跑**（不带 `--level`） | `scc conformance --extension presentation.x6` | T0 **77** passed | T0 **77** passed | 0 |
| **聚合**（不带 `--extension`） | `scc conformance` | T0 **50** passed | T0 **50** passed | 0 |
| **聚合 + level** | `scc conformance --level all` | T0 **50** passed | T0 **50** passed | 0 |

T1/T2 三种口径下均为 `0 passed, 0 skipped`（未带 `--templates`，符合基线）。

> ⚠️ **lead 前提修正**：lead 给的基线是「单跑 50 / 聚合 77」，**实测是反的**：
> **单跑 = 77，聚合 = 50**。我在**未修改的代码**上用两个独立二进制各测三遍确认了这一点。
> 三个数字都与 lead 给的两个数字集合相同，只是归属被对调了。
> **结论不受影响**（三种口径下前后一致），但若按错误口径做对比会造出假回归。

---

## 7. 零回归硬证据

```
$ go build ./...                       → 绿
$ go test -count=1 ./...               → 19 packages ok / 0 FAIL / exit 0
$ git status --short internal/compile/testdata/  → (空，既有夹具产物 byte-identical)
```

`-count=1` 关闭缓存，避免「一个测试都没跑却 exit 0」的假绿。

**端到端**（真实编译器，非推断）：

| 输入 | 改前 | 改后 |
|---|---|---|
| probe1（PS list 授予不足） | ❌ wire 跨检失败 | ✅ `pages: 9 (v2)` |
| probe3（api 收窄、无 list 视图） | ❌ wire 跨检失败 | ✅ `pages: 9 (v2)` |
| `examples/crm`（PS 未改） | ✅ | ✅ `pages: 9 (v2)` |
| `conformance/extensions/presentation.x6` | ✅ | ✅ `pages: 3 (v2)` |

列确实变成了 PS 派生（实测产物）：

```
probe1: L2 ListKeys(Customer) = [id, level, name, created_at, updated_at]
        page columns          = [name, level]        ← phone 被丢掉（PS 未授予）
probe3: L2 ListKeys(Customer) = [id, name, created_at, updated_at]
        page columns          = [name]               ← 收窄到 api 授予
```

⚠️ 以上是 **IR 级编译**（`scc compile` 默认带 `--backend laravel`，故也走了渲染层）。
按纪律 7，**未**跑容器级 PHP/MySQL 验收——本批未触碰任何运行时行为或模板，
产物是 IR，证据即上表。

---

## 8. 未完成项（**如实写没做的事**）

1. **§41.7 未闭合**：v2 仍然**不经过** `presentation.Project`。本批是在 lowering 内部
   解决「列的成员与顺序」，**没有**接 PS 的 label/emphasis/compose/blocks/form-order。
   `ps:*` 那 7 条 pending **一条未删**——`tir2.PageCol` 仍无 `Format`/`Parts`/`Emphasis`，
   本批也没加字段（那是停止条件）。列的**顺序**与**Label 覆盖**仍是 BIR 的。
2. **`projection.go:58-60` 的 S1 注释已过时**（见 §3），未改，不在本批改动面内。
3. **无端到端 PS 夹具**：`testdata/v2ir/conformance-presentation-x6` 用的是
   `conformance/extensions/presentation.x6/input`，其 PS 授予恰好覆盖全部 BIR 列 ⇒
   **收窄在该夹具上是恒等变换**，所以 golden 不变。真正能证伪的形状（PS 授予少于 BIR 列）
   目前只存在于**报告里的 probe 输入**，**未固化成 testdata 夹具**。
   ⇒ **这是我最想后续补的一块**：把 probe1/probe3 变成常驻夹具，让「列由 PS 派生」
   在 CI 里有一条不依赖单元测试的证据链。
4. **`dp:l1` 未动**：DP 的 L1 `views:` 段仍空，与本批无关。
5. 未跑容器级 PHP/MySQL 验收（理由见 §7 末）。

---

## 9. 对 lead 前提的两点修正

1. **conformance 计数口径对调**（见 §6）：实测单跑 77 / 聚合 50，不是 50 / 77。
2. **「缺陷只在一处」不成立**：除了列，还有 `readShape` 的 GetKeys 别名，
   且它在原代码上**被 wire 跨检掩盖**。只修列不足以让 PS 输入编译通过。