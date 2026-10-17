# S6a 批次 2（layout）收口报告

日期：2026-10-16
工作区：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`

---

## 0. 结论摘要

lead 交办时给出的判断是「`mode.outside_closed_set` 与 `arrange.outside_closed_set` 的
失败是**负例数据不隔离**，不是实现缺陷」。**这个判断是错的**，本报告第 1 节给出反证。

实际发生的是三件彼此独立的事叠在一起：

| # | 性质 | 位置 |
|---|------|------|
| 1 | **实现缺陷**：未知 mode 连发三条诊断，其中两条是假话 | `internal/layouttree/tree.go:490` |
| 2 | **承重缺口（已存在）**：比较算子前端拼写无任何闸门比对 | `internal/render/v2/context_relation.go:194` |
| 3 | **fixture 未接线**：8 个 per-mode golden 从未生成、页路径拼错、regen 分支写反 | `internal/conformance/layout_x6.go` |

只有第 3 项才是「数据/夹具」问题。lead 定位的 #1 属实现缺陷，且**任何数据侧改动都修不掉**（第 1.2 节反证）。

另外发现一处 lead 未提及、但更基础的问题：**`regress.sh conformance`（全量聚合）
根本不进入任何 x6 extension**（第 4 节）。所以「全量聚合 PASS」这一条证据对 layout.x6
零信息量 —— 它是一条假绿。

---

## 1. 任务一：负例的 PRES-053 连带触发

### 1.1 根因（不是数据问题）

`Parse` 对未知 mode 的处理是「返回一个不带 slots 的裸节点」：

```go
// internal/layouttree/tree.go:226-231
if !known {
    // An unknown mode still yields a node carrying the name, so Validate can
    // report the mode against the right path and the IR never sees a tree
    // whose mode was quietly dropped.
    return n
}
```

于是 `ValidateDeclaration` 在同一个未知 mode 上连发三条：

1. `tree.go:490` 发 `PRES-051`（声明级，路径 `.layout.mode`）——**这条是对的**；
2. `tree.go:495` 的 `CountMain(n)` 数的是那个**裸节点**，得 0，发 `PRES-053`
   「必须恰好声明一个 $main，找到 0」——**这条是假的**，作者明明写了；
3. `tree.go:504` 继续走 `Validate(n, 1, ...)`，在 `tree.go:425` 对同一个节点再发一次
   `PRES-051` ——**重复计数**。

实测（`split-two`，三条全在）：

```
PRES-051 at ...layout.mode: layout mode "split-two" is outside the closed set (...)
PRES-053 at ...layout:       layout must declare exactly one $main marker, found 0: ...
PRES-051 at ...layout:       layout mode "split-two" is outside the closed set (...)
```

第 2 条尤其严重：它把作者**已经写好的** `$main` 报成缺失。这是「负例数据不隔离」这个
判断最关键的反面 —— 问题不在夹具，在实现。

### 1.2 反证：任何数据侧改动都修不掉

lead 给的修法是「补一个合法 `$main` 的 patch、或换一个本身合法的 base」。两种都试过，
都无效。把该 view 的 bottom slot 改成**最宽松的显式** `bottom: $main`（而不是原来的
arrange group），实测仍是三条：

```
$ go run ./cmd/scc compile /tmp/.../proof --pipeline v2
PRES-051 ... ; PRES-053 ... found 0 ... ; PRES-051 ...
```

原因很直接：`CountMain` 数的是 `Parse` 之后的**树**，而未知 mode 的树根本不含作者写的
slots。作者写什么 `$main` 都不会进入被数的那个结构。所以这是实现缺陷的判定性证据。

顺带确认 base 本身是干净的（排除「base 不满足 PRES-053」这一支）：

```
$ go run ./cmd/scc compile examples/layout-showcase --pipeline v2
compiled examples/layout-showcase → ...   # 无任何诊断，exit 0
```

`arrange.outside_closed_set` 单独跑只发一条 `PRES-051`，从一开始就没有连带问题；
它在聚合里「看起来也坏了」只是因为它排在 `mode.outside_closed_set` 后面，被前者的失败
挡住了（runner 首个失败即返回，`negativepatch.go:599-603`）。

### 1.3 修法

`tree.go:490` 未知 mode 报一次即 `return`，与**同函数内既有的先例**一致 —— `PRES-055`
在 `tree.go:470` 已经是这么做的，理由写在 `tree.go:456-459`：「两种 form 指向不同的树，
之后每一条发现都是在说一棵作者没写过的树」。未知 mode 是同一形状：没有树可说。

改动后实测两例各只发一条：

```
mode:    PRES-051 at ...layout.mode: layout mode "split-two" is outside the closed set (...)
arrange: PRES-051 at ...layout.slots.bottom.arrange: layout arrange "masonry" is outside the closed set (...)
```

**没有用放宽期望码消音**：`expect_codes` 仍是 `[PRES-051]`，`exactly_codes` 仍是
`{PRES-051: 1}`，`recordSkip` 未使用。

### 1.4 受控对照（证明负例仍有判别力）

第一次尝试「把期望码临时去掉」是**无效对照**：`loadNegativePatchCases` 在
`negativepatch.go:631` 拒绝 `expect_codes` 为空的条目，报的是
`declares no expect_codes` —— 闸门确实红了，但红在加载器而不是断言上，不算数。
改用**换成不相关码**（更严的对照）：

| 状态 | 命令 | 结果 |
|------|------|------|
| 期望码换成 `PRES-009` | `./regress.sh conformance layout.x6` | **exit 1** `expected PRES-009, got PRES-051` |
| 还原 | `./regress.sh conformance layout.x6` | **exit 0** PASS |

即：该负例认准 `PRES-051`，给什么都判红。判别力完整。

---

## 2. 任务二：深度闸门承重对照

### 2.1 闸门位置

**`internal/layouttree/tree.go:499`**

```go
if got := Depth(n); got > MaxDepth {          // MaxDepth = 3，见 tree.go:71
    add("PRES-054", path, ...)
    return
}
```

闸门**存在**，且 depth=4 确实报错。既有单测
`TestDepthThreeIsLegalAndDepthFourIsRefused`（`tree_test.go:241-247`）已经钉住
「depth 4 ⇒ PRES-054」。

### 2.2 突变对照

突变体（仍可编译）：

```go
if got := Depth(n); got > MaxDepth && false { // MUTATION-PROBE
```

| 状态 | 命令 | 结果 |
|------|------|------|
| 突变体 | `./regress.sh conformance layout.x6` | **exit 1** `depth.over_ceiling: expected PRES-054, got PRES-053` |
| 突变体 | `./regress.sh test ./internal/layouttree` | **FAIL** `a depth-4 tree must be PRES-054, got []` |
| 还原后 | `./regress.sh conformance layout.x6` | **exit 0** PASS |
| 还原后 | `./regress.sh test ./internal/layouttree` | **exit 0** PASS |

结论：深度闸门承重，两条独立路径都会红。**无需补实现。**

### 2.3 附带发现：manifest 引用了一个不存在的测试

`manifest.yaml:148` 与 `layout_x6.go:30` 都写着
「see the runner's **TestLayoutDepthCeilingGateBearsWeight**」，但：

```
$ grep -rn "func TestLayoutDepthCeilingGateBearsWeight" --include="*_test.go" .
（0 处定义）
```

**这个测试从来不存在。** 文档承诺的「受控突变证明闸门承重」在本仓库里是一句空头支票。
上面 2.2 的突变是我手工做的，做完就还原，**没有落成常驻测试**。第 5 节列为遗留缺口。

---

## 3. 任务三：比较算子前端拼写的承重缺口（lead 转交，已处理）

### 3.1 缺口确认

lead 的描述准确。`internal/render/v2/context_relation.go:194`：

```go
sign := ">"
if p.Op == "less_than" { sign = "<" }
```

对调后（仍可编译）实测：

| 命令 | 突变体结果 |
|------|-----------|
| `./regress.sh test ./internal/...` | **PASS** `./... (21 packages ok, 0 FAIL)` |
| `./regress.sh conformance interact.x6` | **PASS** |
| `./regress.sh conformance layout.x6` | **PASS** |
| `./regress.sh conformance`（聚合） | **PASS** |

原因：`frontRelationGuard` **此前零测试覆盖**；而 action 侧那个同类测试
（`TestFrontPreconditionsCoverTheOperatorClosedSet`，`context_frontend_action_test.go:328`）
只断言「各算子编译出的 guard 两两**互不相同**」。`>` 和 `<` 互不相同，所以对调幸存。

这是渲染缺陷最坏的形状：对调后**照样编译、照样渲染、照样像一条 guard**，只是把页面
门反了（`greater_than: 10000` 会放出作者明确排除的行），产物里没有任何线索表明它错了。

### 3.2 补闸门

新增 `internal/render/v2/context_relation_test.go`，断言的是**方向**而非存在性：

- `TestRelationComparisonOperatorsKeepTheirDirection` —— 逐算子比对**完整期望串**
  （`greater_than` ⇒ `Number(form.amount ?? 0) > 100`）；
- `TestRelationComparisonOperatorsAreMirrored` —— 两者必须互为镜像，防止「都在」但同向；
- `TestRelationComparisonRejectsANonNumericBound` —— 非数值界不得编译成 `> NaN`；
- `TestRelationPredicateOpsMatchActionOps` —— relation 侧与 action 侧十个算子同集
  （**`context_relation.go:27` 引用了这个测试名，它此前也不存在**）；
- `TestRelationPredicateOpsCoverTheClosedSet` —— 覆盖 + 两两互异。

### 3.3 承重验证

| 状态 | 命令 | 结果 |
|------|------|------|
| 突变体（对调符号） | `./regress.sh test ./internal/render/v2` | **FAIL** `greater_than compiled to "… < 100" want "… > 100"` 等 4 条 |
| 还原 | `./regress.sh test ./internal/render/v2` | **exit 0** PASS |
| 还原 | `./regress.sh test ./internal/...` | **exit 0** PASS `./... (21 packages ok, 0 FAIL)` |

即：3.1 里那个「全绿」的突变体，现在**明确变红**。缺口关闭。

---

## 4. 最基础的一条：全量聚合是假绿

lead 提供的证据里，「`./regress.sh conformance` → exit 0 PASS」被用作 layout.x6 的旁证。
实测这条证据**不成立**：

```
$ go run ./cmd/scc conformance --level all | grep -E "checks:|extension:"
  checks: 50
（无任何 extension 行）

$ go run ./cmd/scc conformance --level all | grep -cE "layout\.x6|interact\.x6"
0
```

`parseConformanceArgs`（`cmd/scc/main.go:289`）在不给 `--extension` 时返回空的
`extensions`，`Run` 的每个 extension 分支都是 `if requestedExtensions["…"]`
（`runner.go:220-294`），于是**一个都不进**。聚合跑的是 level-1/level-2 那 50 项。

所以：**「全量聚合 PASS」与 layout.x6 是否正确完全无关**。这条要写进记忆 ——
`./regress.sh conformance` 不带参数**不是** layout.x6 的验收命令，单跑才是。

---

## 5. 五种的 mode / T0 golden 比较点 / PageFrame 落点

### 5.1 五种的 mode

`internal/layouttree/tree.go:40-46`，闭集 5 个：

| mode | slots（渲染序） | MainSlot（默认 $main 的槽） | Nestable |
|------|-----------------|---------------------------|----------|
| `side-main` | side, main | main（默认 `side: end`，`tree.go:222-224`） | 是 |
| `dbl-side` | start, main, end | main | **否** |
| `stack-2` | top, bottom | **无**（必须显式写 `$main`） | 是 |
| `stack-3` | top, middle, bottom | middle | 是 |
| `nsew` | north, south, west, east, center | center | **否** |

arrange 闭集 3 个（`tree.go:58`）：`stack` | `row` | `grid`。
深度上限 `MaxDepth = 3`（`tree.go:71`，root 记 1）；legacy blocks 合成树**豁免**
（`tree.go:60-71`）。

### 5.2 T0 golden 的比较点 —— 逐条文件:行号

**整文档 golden**（唯一在修复前就真被读取的那个）：

| 比较点 | 说明 |
|--------|------|
| `internal/conformance/layout_x6.go:95` | `sample.compare("frontend.ir.yaml")`，记为 `layout.x6.frontend_projection` |

对应 golden 目录 `internal/compile/testdata/v2ir/layout-showcase/`（backend / frontend /
data.projection 三件）。实测该 golden 与当前输出**逐字节相同**。

**8 个 per-mode / per-view golden 的比较点**（`runLayoutModeGoldens`，逐个展开成
8 次比较 + 8 个 check ID，源码里刻意不写循环 —— `layout_x6.go:118-122` 记录了这个理由）：

| mode / view | 比较点（调用 `compareLayoutGolden` 的行） | 记录的 check ID | golden 文件 |
|-------------|--------------------------------------|----------------|------------|
| side-main | `layout_x6.go:114` | `layout.x6.golden.side-main` | `expected/side-main.layout.yaml` |
| dbl-side | `layout_x6.go:123` | `layout.x6.golden.dbl-side` | `expected/dbl-side.layout.yaml` |
| stack-2 | `layout_x6.go:132` | `layout.x6.golden.stack-2` | `expected/stack-2.layout.yaml` |
| stack-3 | `layout_x6.go:141` | `layout.x6.golden.stack-3` | `expected/stack-3.layout.yaml` |
| nsew | `layout_x6.go:150` | `layout.x6.golden.nsew` | `expected/nsew.layout.yaml` |
| legacy 合成 | `layout_x6.go:159` | `layout.x6.golden.legacy` | `expected/legacy-synthesis.layout.yaml` |
| arrange group | `layout_x6.go:168` | `layout.x6.golden.arrange` | `expected/arrange-group.layout.yaml` |
| nested template | `layout_x6.go:177` | `layout.x6.golden.nested` | `expected/nested-template.layout.yaml` |

**必须写明的一点：修复前这 8 条比较点全部读到「文件不存在」。**
`conformance/extensions/layout.x6/expected/` 是**空目录**，8 个 golden 从未生成；
而且页路径写错了（见 5.3），所以即使生成了也匹配不上。**「golden 存在」在本批次修复前
是不成立的**，五种的 mode 一条都没有被真正比对过。

另注：`layout-side-main-end` 与 `layout-side-main-start` 是**共用 side-main 的两个 view**，
只钉了 `end` 那一个（`layout_x6.go:59`）。

### 5.3 fixture 的三处错（本批次顺带修掉）

1. **页路径拼写全错**：8 处写成 `/layout-side-main-ends` 这类连字符；编译器实际发的是
   下划线（`layout-side-main-end` → `LayoutSideMainEnd` → `/layout_side_main_ends`，
   见产物 `frontend.ir.yaml`）。连字符是读者**期待**的形状，所以它活过了评审 ——
   因为没有任何东西比对过它。
2. **8 个 golden 从未生成**，`expected/` 空目录。
3. **regen 分支写反**：`compareLayoutGolden` 先 `os.ReadFile` 再判 `SCC_REGEN_LAYOUT`，
   导致 regen **无法创建它要创建的文件** —— 跑 regen 报的是和跑套件一样的
   `no such file`，所以这个错误从未暴露。已把 regen 分支移到 read 之前。

修完后 8 个 golden 已生成并**逐个人工审阅**（未盲信 regen）：每个都与 `examples/layout-showcase/presentation.yaml`
里对应 view 的声明语义一致（如 side-main golden 带 `side: end`，stack-2 的 bottom 是
`arrange: grid / columns: 2` 且 `$main` 在 group 内，legacy 树是 stack-2 → side-main →
stack-2 的三层合成）。

### 5.4 PageFrame 落在哪个模板

`templates/vue/skeleton/src/components/PageFrame.vue`（229 行，递归渲染 region 树，
经 `main` / `block` 两个 slot 逐层透传）。

挂载点：`templates/vue/overlays/list.vue.jet:253`（`import` 在 `:11`）——
**只有 list overlay 挂了 PageFrame，form overlay 没有**。

端到端实测（`--frontend vue-tdesign`）：

- 产物含 `frontend/src/components/PageFrame.vue` 与 `frontend/src/components/layout.ts`；
- `views/LayoutNsewList.vue:48` 发出
  `layoutNode = {"mode":"nsew","slots":{"center":{"type":"main"},…}}`，
  `:80` 以 `<PageFrame :node="layoutNode" :regions="layoutRegions">` 挂载。

即：`mode` / `side` / `arrange` / `columns` / `$main` 一路走到 Vue 产物，链条完整。

### 5.5 负例清单（12 条，全部 PASS）

`mode.outside_closed_set`(051)、`arrange.outside_closed_set`(051)、
`slot.outside_mode`(052)、`side.outside_start_end`(052)、`main.absent`(053)、
`main.duplicated`(053)、`depth.over_ceiling`(054)、`mode.non_nestable_nested`(054)、
`form.mixed_with_blocks`(055)、`legacy.position_outside_closed_set`(018)、
`view.layout_on_a_form`(019)、`block.kind_outside_closed_set`(009)。

顺带修掉一处**夹具 bug**：`main.duplicated` 原来只有一条
`replace /views/2/layout/slots/middle`，而 `middle` 在 base 里**不存在**（stack-3 的
main 槽有默认值，view 省略了它），patch 直接报 `key "middle" does not exist`。
即使改用 `add` 补上 `$main` 也**编译通过**（作者写的 `$main` 恰好就是 stack-3 默认
会放的那个槽，parseTemplate 见 `$main` 就不再补默认，计数恰好为 1）。真正的「重复」
需要在默认值够不到的另一个槽再放一个 ⇒ 现在是两个 patch：`replace top` + `add middle`，
实测 `found 2` ⇒ PRES-053。

---

## 6. 最终验证（还原后）

| 命令 | exit | 结果 |
|------|------|------|
| `./regress.sh test ./internal/...` | 0 | `PASS ./... (21 packages ok, 0 FAIL)` |
| `./regress.sh conformance layout.x6`（**单跑**） | 0 | `PASS conformance layout.x6` |
| `./regress.sh conformance`（聚合） | 0 | `PASS conformance (all extensions)` |
| `./regress.sh conformance presentation.x6` | 0 | PASS |
| `./regress.sh conformance wire.x6` | 0 | PASS |
| `./regress.sh conformance interact.x6` | 0 | PASS |
| `./regress.sh conformance reporting.x6` | 0 | PASS |
| `./regress.sh conformance service.x6` | 0 | PASS |
| `./regress.sh conformance analytics.x6` | 0 | PASS |
| `./regress.sh conformance targets.x6` | 137 | SIGTERM，见下 |
| `./regress.sh conformance actions.x6` | 137 | SIGTERM，见下 |

**targets.x6 / actions.x6 的 137**：连续 3 次 exit 137 / SIGTERM，按停止条件不再重试。
两者都是 T1/T2 目标渲染类 extension，且
`grep -i layout conformance/extensions/{actions,targets}.x6/manifest.yaml` **无命中**
—— 本次改动不触及 layout 路径，无法归因于此。判定为本机环境问题（exit 137 不计实现失败）。

---

## 7. 本批次改动清单

| 文件 | 改动 |
|------|------|
| `internal/layouttree/tree.go` | 未知 mode 报一次 `PRES-051` 即 return（消除假 `PRES-053` 与重复计数） |
| `internal/render/v2/context_relation_test.go` | **新增**：比较算子方向 / 镜像 / 非数值界 / 两侧算子同集 / 覆盖与互异 |
| `internal/conformance/layout_x6.go` | 8 处页路径改下划线；regen 分支移到 read 之前；删除两个从未被读取的表（死声明） |
| `conformance/extensions/layout.x6/manifest.yaml` | `main.duplicated` 改为两个 patch（原来那条根本 apply 不了） |
| `conformance/extensions/layout.x6/expected/*.yaml` | **新增 8 个** per-mode golden（生成后逐个人工审阅） |

删除的两张表（`layoutModeGoldens` / `layoutOtherPageGoldens`）是**死声明**：定义了但
8 个调用点全是字面量，从未被读取。它们承载的三个事实已改写进注释（页路径下划线、
side-main 两个孪生 view、三个非 mode view 的必要性）。

---

## 8. 遗留缺口（未做，需另立批次）

1. **`TestLayoutDepthCeilingGateBearsWeight` 不存在**。`manifest.yaml:148` 与
   `layout_x6.go:30` 都引用它。本报告 2.2 的突变是手工做的、做完即还原，**没有落成
   常驻测试** ⇒ 深度闸门目前只有 `tree_test.go:241` 那条单测在承重，conformance 侧的
   受控突变证据不存在。
2. **`TestRelationPredicateOpsMatchActionOps` 原本也不存在**，本批次已补（3.2）。
   同类问题说明「注释里引用的测试名」在本仓库**不能当作已存在的证据**，需逐个 grep 核对。
3. **`form.vue.jet` 不挂 PageFrame**。批次 2 的 layout 只在 list overlay 落地；
   带 layout 的 form view 会静默不渲染 region 树（是否属缺口取决于任务书范围，未决）。
4. **`targets.x6` / `actions.x6` 本次未跑到绿**（137），留待环境恢复后复跑。
5. **聚合不含 extension**（第 4 节）。这是既有设计（`--extension` 为空即全不跑），
   本批次未改；但它让「全量聚合 PASS」长期被误当作 x6 的验收证据，建议在
   `regress.sh` 里对无参数情形显式警告，或让 CI 显式列出 extension 列表。
