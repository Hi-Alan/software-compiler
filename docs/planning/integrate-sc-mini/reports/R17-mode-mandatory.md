# R17 — `mode` 强制声明（owner 裁决①的前半）

## 结论（一句话）

`mode` 已改为 form 上**必填**（schema + 校验 + 全部夹具补齐，零 golden 变化）；
但裁决的**另一半「视图键扩为 `(entity,kind,mode)`」无法实施**——`tir.Page` **没有 mode 载体**，
且 lead 给的约束 A（三元组反向唯一）经实测**会禁用一条正确且已被测试的并集语义**，
已回退并在下面给出证据。**未提交任何半成品到主干语义。**

---

## 1. 已交付（可独立成立，与被阻塞部分解耦）

| # | 改动 | 文件 |
|---|---|---|
| 1 | `kind: form` 的 `mode` 进入 `required`；移除 `default: edit` | `schemas/presentation.spec.schema.yaml` |
| 2 | 保留 list/api 禁止带 `mode` 的两条 `not` 分支（R15 判断仍成立） | 同上 |
| 3 | 新增「form 缺 mode」报错（PRES-001，对齐 sc-mini PRES006 语义） | `internal/presentation/spec.go` |
| 4 | 既有测试 `form mode-less is legal` **反转**为 `is rejected`（保留断言位置，翻转不会被忽略） | `internal/presentation/spec_test.go` |
| 5 | 11 处 form 视图补 `mode`（取值依据见 §4） | x6 input/manifest/4 个负例 + examples/crm |

**未新注册任何诊断码**：复用 `PRES-001`（`codes.go:238`，StatusActive，meaning 已含 "duplicate view"）。
这符合本项目「不许注册永不 raise 的 Active 码」纪律。

### 为什么缺 mode 是错误而不是警告

R15 定的「absent = edit」不只是兼容选择，它本身就是缺陷来源：
**一个本意 `create` 的 form 写了空 mode，仍被当成 edit 消费者计入 `GetKeys`**，
过宽的读契约因此存活。强制声明消除的正是这一类**静默过授**——
不是把文档写严，是让编译器不再替作者猜一份契约。

---

## 2. ⛔ 阻塞：裁决的另一半无法实施

### 2.1 `findView` 的调用方拿不到 mode（lead 的停止条件第 3 条）

`spec.go:394` 调用 `findView(spec, page.Entity, page.Kind)`，手上是 `page *tir.Page`。

**`tir.Page`（`internal/tir/types.go:191-208`）没有 `Mode` 字段。**
实测全部字段：`Kind/Entity/Label/Path/API/Columns/Fields/Blocks/Search/SearchFields/Lifecycle/Derives/Source`。
`capir.PageCap`（`capir/types.go:843`）同样没有。

页面唯一能区分 create/edit 的是 **`Path`**（`crud.go:124` `/X/create`、`crud.go:134` `/X/:id/edit`）。

**我没有用 Path 推导 mode**，理由三条：

1. **判据七「同名不等于同源」**：URL 里的 `create` 字符串与 PS 声明的 `mode: create` 不是同一个事实，
   前者是路由命名约定，后者是读契约语义。从 Path 推 mode 等于**造第二个 mode 载体**——
   lead 明确禁止，且它会引入「视图声明的 mode 与页面推导的 mode 不一致」这一新的静默分歧。
2. **Path 不是全函数**：`internal/pattern/registry_merge_test.go` 存在 `Path: "/quotes/edit"`
   与 `Path: "/quotes"` 的 form 页，两者都不是 `/create` 也不是 `/:id/edit`。
   推不出 mode 时必须给缺省，而缺省正是本裁决要消灭的东西。
3. **正确解法在文件域外**：给 `capir.PageCap`/`tir.Page` 加 `Mode` 字段才是正解，
   但要改 `internal/pattern/crud.go`（lead 明令⛔不动）与 `internal/tir/types.go`。
   这正是 §43.4 的「mode 该挂哪一层」，**属 owner 决策**。

### 2.2 🔴 我推翻了 lead 的一个前提：约束 A 会禁用正确行为

lead 的约束 A 是「同一 `(entity,kind,mode)` 不得声明两个 view」。
我实现了，随后**实测发现它会让一条既有、正确、已被测试的用例变红**：

```
CONF-001 x6.negative_patch.data_projection.pres_proj_001: expected PRES-PROJ-001, got PRES-001
```

追到 `manifest.yaml` 的 `data_projection.p3_l2_read_keys_and_view_modes`（第 330 行起），
它**故意**在 base 之上再声明一个 `mode: edit` 的 form 视图，注释原文：

> "The second view exists to make the answer a **union** rather than a copy —
> an implementation that took the first view's set and stopped would emit
> `[level, name]` and fail."

**根因是 lead 的前提漏了一个消费者。PS 视图有两个语义不同的消费者：**

| 消费者 | 语义 | 对「同 key 两个视图」的态度 |
|---|---|---|
| `findView`（页面投影，`spec.go:472`） | **取第一个** | 确实丢弃一个 ⇒ 静默 |
| `DeriveV2FromPS`（L2 聚合，`psdriven.go:116/203`） | **对所有视图取并集** | 两个都是**合法输入**，被刻意消费 |

所以「同 `(entity,kind,mode)` 两个 view」在聚合侧**不是**「一个被丢弃的非法声明」，
而是**并集聚合的合法输入**，且已被 golden 级断言钉住。
约束 A 把这两个语义混为一谈，会**禁止 owner 之外没人禁止的正确行为**。

**已回退约束 A**（含其单测与 helper）。验证：关闭该检查后 conformance 全绿，
证明失败确由它引起、而非夹具取值错误。

⚠️ **我没有偷偷放宽**：`findView` 的「取第一个」**原样保留**，
我没有为它发明替代语义，也没有改 `psdriven.go` 的 lookup 分支（约束 B 已遵守）。

### 2.3 夹具「拆分」问题已被规避，但代价要说清

「补 `mode` 会否要求把 `.default` 拆成 create+edit 两个视图？」
**实测不需要**，且原因是裁决①本身：

每个既有 `.default` form 视图**服务两个页面**（`/X/create` 与 `/X/:id/edit`，crud 生成两个 form 页）。
但 mode 的**已实现语义只管 L2 读契约**（`PrefillsEntity`：edit 才计入 `GetKeys`），
`findView` 至今忽略 mode ⇒ **两个页面拿到的仍是同一份布局**（x6 golden 第 47-106 行可证）。

所以：
- 填 `mode: edit` = **忠实转写旧的有效值**（absent 本来就等于 edit），
  ⇒ L2 不变、投影不变、**golden 零变化**（已实测）。
- 填 `mode: create` = 改变读契约 ⇒ golden 会变 ⇒ 属夹具语义变更，需 owner 点头，**未做**。

**代价（必须记录）**：这些声明在 L2 意义上是诚实的（它们确实是 edit 消费者），
但在「页面归属」意义上只说对了一半——它们同时服务 create 页。
这个半截真相**只有 findView 按 mode 分流才能消解**，即 §2.1 被阻塞的那件事。

---

## 3. 判别力注入（两轮，均已还原）

| 注入 | 期望 | 实测 |
|---|---|---|
| 缺 mode 门控 `&& false`（首轮） | 红在 `TestValidateStructureFormMode/form_mode-less_is_rejected` | ✅ 正是该行 |
| 三元组唯一门控 `&& false`（首轮） | 红在 3 个 collide 子用例 | ✅ 正是该行 |
| 缺 mode 门控 `&& false`（**回退后复验**） | 红 | ✅ `TestValidateStructureFormMode` FAIL |

还原证据：`grep -c '&& false' internal/presentation/spec.go` = **0**。

⚠️ **塞垃圾自检**：全量测试一度红在 `TestPresentationExtensionSuite`。
我没有直接改断言了事，而是**先归因到 manifest 的具体用例**才发现是约束 A 误伤——
这正是「塞垃圾」纪律要抓的「闸门红了但原因不是你想的那个」。

### ⚠️ 覆盖缺口（如实登记）

回退约束 A 后，**新门控只有 Go 单测覆盖，conformance 覆盖为 0**：
最后那次注入里 `internal/conformance` 仍然 **ok**——把门控关掉它也不红。

原因：约束 A 的负例需要注册进 `internal/conformance/runner.go:869` 的字面量切片，
而该文件 lead 明令⛔不动。manifest 的 `negative_patch` 虽可驱动，但加新用例属「重构夹具结构」，也被禁止。

**我曾写好 `negative/duplicate-view-key.yaml`，发现无法接线后已删除**——
理由：留在 `negative/` 下但无人读取，会**看起来像闸门实际不是**，
正是本项目记忆里「闸门绿但覆盖不到」的同一形态。**留一个假闸门比留一个缺口更糟。**

---

## 4. 夹具取值依据（11 处，逐条）

判据不是「看起来像哪个页面」，而是**「旧的有效值是什么」**——`EffectiveMode` 缺省返回 `edit`，
所以填 `edit` 是**零语义变化**的转写。清单：

| 文件 | 视图 | 值 | 依据 |
|---|---|---|---|
| `examples/crm/presentation.yaml` | `customer.form.default` / `contact.form.default` | `edit` | 旧 absent≡edit；改动前后 L2 与投影均不变 |
| `x6/input/presentation.yaml` | `customer.form.default` | `edit` | 同上；golden `frontend.ir.yaml` 零 diff 已证 |
| `x6/manifest.yaml` ×4 | `customer.form.restricted` ×2 / `.ssn` / `.level` | `edit` | 同上；`.level` 用例断言 `read_keys=[level,name,tier]` 的**并集**，改 create 会丢 `level` 而变红 |
| `x6/negative/` ×4 | duplicate-group-field / groups-fields-mismatch / restricted-field / wrong-bir-field | `edit` | **不补会掩盖**：它们本来因各自原因报 PRES-001/002/PROJ-001，补 mode 后才「因自己的原因」红 |

⚠️ **扫描脚本自证**（本项目已实测「采到了 ≠ 采对了」）：
`find -name presentation.yaml` 证实 `LoadFromDir` 只读这一个文件名 ⇒ **3 份真规格**
（x6 input / examples/crm / lower 的 testdata），而非扫到的 10 个文件。
另**我第一版扫描脚本漏了单行流式写法**的 `wrong-bir-field.yaml`（`grep -rEn 'id:.*kind:\s*form'`
独立复现了这个漏报），已修正；`patterns/**` 的两处命中是**模式文档**（`usage_in_presentation:` 文本），
非 PS 规格，正确排除。

⚠️ **`testdata/` 未改（lead 禁止）**：`internal/lower/testdata/ps-narrow-list-columns/`
含一个无 mode 的 form 视图。它**仍然通过**——因为 v2 管线 `compile.go:309`
用 `_` **丢弃了** PS 校验诊断（既有缺口，代码注释已自陈）。
⇒ 我交付的门控**只在 v1 路径生效**。这是既有的不对称，非本批引入，但 owner 应知情。

---

## 5. golden 归因

**零 golden 变化。** `git status` 中无任何 `expected/` 或 golden 文件被修改。
逐条归因：11 处夹具补的 `mode: edit` 与旧 `EffectiveMode` 缺省**解析结果相同**，
故 `PrefillsEntity` 不变 ⇒ `GetKeys` 不变 ⇒ `data.projection.yaml` / `frontend.ir.yaml` / wire 均不变。

## 6. conformance 计数（口径写明）

用 `regress.sh build` 产出的 `/tmp/scc-regress/integrate-sc-mini-501/scc`
（⛔ 未跑仓库根的 `./scc` 陈旧二进制；⛔ 未用 `--level 2`）：

| 口径 | 命令 | 基线 | 实测 |
|---|---|---|---|
| **单跑** | `scc conformance --extension presentation.x6` | T0 77 | **T0 77 / T1 0 / T2 0** ✅ |
| **聚合（裸）** | `scc conformance` | T0 50 | **T0 50 / T1 0 / T2 0** ✅ |

零回归硬证据：`go build ./...` 绿 · `go test -count=1 ./...` **FAIL 计数 = 0**（带 `-count=1`）。

## 7. 未完成项 / 需 owner 决策

1. **🔴 `findView` 未改键（裁决②未实施）** — 阻塞于页面无 mode 载体（§2.1）。
   待裁决「mode 挂 CapIR/PageCap 还是继续只挂 PS 视图」。若挂页面，需授权改
   `internal/pattern/crud.go` 与 `internal/tir/types.go`。
2. **🔴 约束 A 未落地，且我建议不要按原样落地**（§2.2）— 它会禁用并集聚合语义。
   若仍要「同 key 唯一」，必须**先**把「页面投影取第一个」与「L2 聚合取并集」两个语义拆开表述。
3. **⚠️ 新门控的 conformance 覆盖为 0**，需授权改 `runner.go` 或允许新增 manifest 用例。
4. **⚠️ v2 管线丢弃 PS 校验诊断**（`compile.go:309`）— 既有问题，非本批引入；
   它使本门控在 `--pipeline v2` 下形同虚设。
5. **既有 `.default` 视图仍服务两个页面**（§2.3 半截真相），消解依赖第 1 项。