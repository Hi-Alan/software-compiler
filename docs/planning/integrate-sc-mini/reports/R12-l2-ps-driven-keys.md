# R12：L2 读形状改为 PS 视图驱动（窄基线）

> 提交 `a2362ed`（2 文件 +556 行，**纯新增，零修改**）。
> 验收：`go build ./...` 绿 · 五包全 PASS · conformance 计数 **50 / 77 未变** · 反向证 3/3 变红。

## 0. 一句话结论

**阶段 1 的结论是「载体已全部存在，不需要新建 view 载体」——这与 lead 的前提不同。**
⇒ 阶段 2 的窄派生在本批内完整实现并通过验收；
⛔ **但我没有把它接进 `runV2`**（那是另���批，见 §4），理由如实登记在 §4。

---

## 1. 🔴 阶段 1 结论：载体需求（放最前）

lead 的前提是「我方 `tir2` 完全没有 view 概念 ⇒ 本批工作量主要在先引入 view 载体」。
**前半句为真，后半句的推论为假。** 逐条核实如下。

### 1.1 lead 说对的部分

| 事实 | 核实方式 |
|---|---|
| `internal/tir2` 无 `ViewList/ViewDetail/ViewForm/ViewShape` | Grep 工具 + `internal/tir2/*.go` 全文枚举类型定义（`^type [A-Z]`）——**零命中** |
| `runV2` 完全不读 `presentation.yaml` | `internal/compile/compile.go:239-456` 逐行读过：只有 `Check()` → `DeriveV2` → `lower.Lower` → `wire.Wire`，**无 `presentation.LoadFromDir`** |

### 1.2 lead 推断错的部分：载体一直都在，只是名字不同

sc-mini 的 view 载体是 `tir.ViewShape`（`sc-mini/internal/tir/frontend.go:337-357`）。
**我方的等价载体是 `prespec.View` + `projection.ProjectedView`**，只是从未被 v2 路径调用：

| sc-mini 的字段 | 我方对应物 | 位置 |
|---|---|---|
| `ViewShape.ViewID` | `ProjectedView.ID` | `projection.go:63` |
| `ViewShape.Kind`（`list`/`form`/`detail`） | `ProjectedView.Kind` + `ReadMode()` | `projection.go:65,83` |
| `ViewShape.RowFields`（list 视图的键） | `ProjectedView.Granted`，按 `Kind=="list"` 取 | `projection.go:69` |
| `ViewShape.InputFields`（form 的键） | `ProjectedView.Granted`，按 `Kind=="form"` 取 | 同上 |
| `ViewShape.DetailFields` | **无**（我方 PS 无 `detail` 视图种类） | 见 §1.3 |
| 跨实体 lookup 的 `Sources[].LookupKeys` | `InputField.Reference.Target` + `CatalogMeta.DisplayField/SentinelField` | `capir/input_contract.go:102,115`；`capir/types.go:56-58` |
| `authTrimmedKeySet` | `Projection.CroppedSet` + `InputField.WriteOnly/Sensitive` | `entities.go:284` |
| `entityJSONKeys`（无消费者兜底） | `DeriveV2` 的基线键集 | `baseline.go:42` |
| `addSystemCarryKeys` | `id`/`created_at`/`updated_at` | `lower/fields.go:111-114` 已认定这三个键存在 |

⇒ **不需要在 `tir2` 新增任何结构。** 这也是本批能在预算内交付阶段 2 的原因。

### 1.3 两条 sc-mini 规则我方**无法**移植（载体不存在，非实现取巧）

| sc-mini 规则 | 我方缺口 | 证据 |
|---|---|---|
| **`mode=edit` 才算 entity read 的消费者** | 我方 PS **无 `mode` 字段** | `schemas/presentation.spec.schema.yaml:45` `kind: enum: [list, form]`；`prespec/types.go:12-21` 的 `View` 结构无 `Mode`。⇒ 本批把**所有 form** 视作消费者 |
| **`ViewDetail` 视图贡献 GetKeys** | 我方 PS **无 `detail` 视图种类** | 同上（`kind` 闭集只有 list/form）⇒ 本批 GetKeys 只来自 form |

⚠️ 这两条**写进了代码注释**（`psdriven.go` 文件头），不是静默省略。
⚠️ 后果要说清：一条 **create 表单**目前会**撑宽 GetKeys**，直到 PS schema 加 `mode`。
这是载体缺口导致的**已知偏差**，不是本批引入的缺陷。

### 1.4 与 `lower.Pending` 的 `ps:*` 协调

`ps:*` 现有 7 项（`lower/lower.go:204-212`），**全部是 frontend 侧**的
（compose/emphasis/label/form-order/blocks/overlay/interaction）。

**本批一个都没减**，理由：L2 读形状是 **backend 侧的 Data Projection 语义**，
其缺口按既有约定登记在 `gap.md` 而非 `lower.Pending`
（`lower.go:199-203` 原文如此，且 `internal/conformance/v2_conformance_golden_test.go`
断言这些键**不得**出现在 backend IR）。
⇒ 既然本批**没有接线到 `runV2`**，这些 pending 全部仍然属实。

---

## 2. 逐条移植清单

| # | sc-mini 规则（`wire_readshape.go`） | 本批状态 | 落点 |
|---|---|---|---|
| 1 | `ListKeys` = 每个 **list 视图** 的 `RowFields` | ✅ 实现 | `psdriven.go` pass 1 |
| 2 | `ListKeys` ∪ **其他实体 form 的 `LookupKeys`** | ✅ 实现（载体换成 `Reference.Target`） | pass 2 |
| 3 | `GetKeys` = 每个 **detail 视图** 的 `DetailFields` | ⛔ **无法移植**（无 detail 种类） | §1.3 |
| 4 | `GetKeys` ∪ **edit form 的 `InputFields`** | ⚠️ **部分**（所有 form，无 mode 判别） | §1.3 |
| 5 | 同实体 form **只**贡献 GetKeys（不贡献 ListKeys） | ✅ 实现 | pass 1 的 `switch v.Kind` |
| 6 | `authTrimmedKeySet` 在**派生期**剔除 | ✅ 实现 | `trimmedSet` + `responseKeyNames` 双重跳过 |
| 7 | `id` + 两个审计时间戳 = system-carry，豁免裁剪 | ✅ 实现 | `withSystemCarry` |
| 8 | 无消费者端点回退**全模型键集** | ✅ 实现 | 回退到 `DeriveV2` 的基线 |
| 9 | 键序稳定（`AuthTrimmed` 排序） | ✅ 实现 | 复用 `sortedSetKeys` |

⚠️ **第 8 项是刻意复用 `DeriveV2` 的输出而非二次派生**：
两次各自推导「基线」就是两件会漂移的东西。所以 `DeriveV2FromPS` 内部直接调一次
`DeriveV2` 取兜底答案（`psdriven.go:baseKeys`）。
⇒ 由 `TestDeriveV2FromPSPreservesDeriveV2` 守着（空 spec ⇒ 逐字段等于基线）。

---

## 3. S1 不变量的处置：**未改动**

`TestEntityProjectionGetKeysEquivListKeys`（`entities_test.go:121`）**保持原样、仍然绿**。

**查过依赖，结论是本批不需要动它**：
- 它断言的是 `AggregateViews` 的行为（`entities.go:237`），而本批**没有碰 `AggregateViews`**。
- 全仓 `ListKeys`/`GetKeys` 消费者已逐个 grep 过（`\.ListKeys|\.GetKeys|ListKeys:|GetKeys:`）：
  `lower/fields.go:126-146`、`wire/wire.go:303-304`、`conformance/scenario.go:444-446`、
  `negativepatch.go:523` —— **全部同时读两侧**，对「两侧相同」没有依赖。

⚠️ **适用范围变化（如实登记）**：不变量的**适用范围从「所有 L2 派生」收窄为
「`AggregateViews` 与 `DeriveV2` 两条路径」**。本批新增的 `DeriveV2FromPS`
**故意违反**它（`TestDeriveV2FromPSSplitsListAndGet` 钉住这个违反）。
⇒ 该不变量从此**不再**是对 `projection` 包的全局断言，只对这两条路径成立。
**这一点必须写进不变量自身的注释才算诚实**——⚠️ 见 §6「未完成」。

---

## 4. ⛔ 为什么没有接进 `runV2`（分批建议）

派单要求「⛔ 不改 `compile.go` 的 v1 路径（等 B-3）」。接线需要动的是 `runV2`，
严格说不是 v1 路径 —— 但**接线会连带三件事，都超出本批边界**：

1. **推翻一条已存在的、写得很好的测试。**
   `TestPresentationX6V2IsPSIndependent`
   （`internal/conformance/presentation_x6_ps_independence_test.go`）
   断言 **v2 三个产物与 PS 存在与否逐字节相同**。它的注释原文写着：
   *"If a future batch wires PS into runV2, every artifact would drift and the
   golden would fail — correctly."*
   ⇒ 接线会让它变红，而**那是它的设计意图**，不是 bug。但删/改它是一次裁决。
2. **golden 必须 regen。** 受影响的是 `conformance-presentation-x6` 与 `crm`
   （全仓仅 2 个输入带 `presentation.yaml`，已用 `find` 确认）。
   ⇒ 派单明确要求「不要为了让计数变回 50/77 而 regen 掩盖问题」，
   而接线的正确结果**就是**这两处 golden 语义漂移。这需要单独一批来解释每一处漂移。
3. **接线会让 `frontend.Pending` 的 7 项 `ps:*` 需要重新审计**（哪些因 L2 接线而失效）。

⇒ **分批建议**：
- **R12（本批，已交付）**：`DeriveV2FromPS` + 规则移植 + 反向证，**未接线**。
- **R13**：接线 `runV2`（`presentation.LoadFromDir` → 有 PS 走 `DeriveV2FromPS`，
  无 PS 走 `DeriveV2`），处置 `TestPresentationX6V2IsPSIndependent`，
  逐处解释 2 个 golden 的漂移，重审 7 项 `ps:*`。

⚠️ **本批交付物的状态是「已实现且已验证，但无人调用」。**
它是 `R13` 的全部前置条件，不是 R13 本身。如实登记，不假装 L2 已经变窄。

---

## 5. conformance 计数：**50 / 77 未变**，且这是正确的

| 判据 | 结果 | 依据 |
|---|---|---|
| `go build ./...` | ✅ 绿（**全仓**，非单包） | 亲跑 |
| 五包 regress | ✅ 5/5 PASS | `regress.sh test` |
| 单跑 T0 | ✅ **50** | `TestLevel2CumulativeSuite` 断言 `!= 50` 即失败，实跑 PASS |
| 聚合 | ✅ **77** | `TestPresentationExtensionSuite` 断言 `!= 77` 即失败，实跑 PASS |
| golden 漂移 | ✅ **零** | `git status internal/compile/testdata/` 空；`TestV2ConformanceSampleGoldens` 逐字节比对 PASS |

**为什么零漂移是预期而非侥幸**：`DeriveV2FromPS` **没有任何调用点**，
`runV2` 调的仍是 `DeriveV2`。产物不变 ⇒ golden 不变 ⇒ 计数不变。
派单说「若改变了 L2 语义，golden 会漂移」——**本批没有改变被观察的那条路径的语义**，
所以「不漂移」正是应有的结果。**没有 regen 任何 golden。**

---

## 6. 反向证过程（3/3 变红，**逐条确认红在预期位置**）

方法：备份 `psdriven.go` → 改一处语义 → `go test -run … -v` → 核对**实际 RUN 数**
（防 `-run` 正则被 `/` 切分的假绿）→ `cp` 还原 → **md5 比对**。

| # | 注入的缺陷 | 红在哪 | 判定 |
|---|---|---|---|
| 1 | 禁用窄派生（ListKeys 一律走宽基线） | `psdriven_test.go:87` `Customer ListKeys = [id name phone tier internal_note …], want [id name tier …]` | ✅ **红在预期位置**：`internal_note` 泄漏进 ListKeys，正是「未被任何视图声明却出现在响应里」 |
| 2 | 禁用跨实体 lookup 规则 | `psdriven_test.go:163` `Customer ListKeys = [… phone tier internal_note …], want the lookup key set [id name …]` | ✅ **红在预期位置** |
| 3 | 禁用可见性裁剪（`Sensitive` 不入 trimmed） | `psdriven_test.go:100` `AuthTrimmed = [], want [audit_token]` | ✅ **红在预期位置** |

⚠️ **第 2 次反向证第一次做错了，如实记录**：初版 lookup 测试用「成员断言」
（`containsKey`），禁用规则后它红在「phone 泄漏」上——**红在 fallback 基线上，
不是红在规则上**。已改为**精确集合比对**，重跑后红在规则断言本身。
⇒ 这正是「红不等于对」的具体实例。

还原校验：三次还原后 `md5 -q` 均为 `5bb82a72b9ee65cc2251db07b1f290d4`，与备份一致。

### 6.1 核心断言的**负对照**

`TestDeriveV2FromPSIsNarrow` 内置一条守卫：断言 `DeriveV2`（宽基线）
**仍然**携带 `internal_note`。
⇒ 若将来有人把 `DeriveV2` 也改窄，这条守卫会红并提示「窄/宽的对比已消失，
本测试不再能区分二者」——**防止本测试通过「把基线改窄」而假绿**。

⚠️ 这条守卫在开发中**真的红过一次**：我最初的 fixture 把 `internal_note`
放在 `FormFields` 之外，于是宽基线的 managed-field 通道也不携带它，
「宽基线携带它」的前提不成立。是守卫抓出了我 fixture 的错误，不是测试写错了。

---

## 7. 未完成 / 已知偏差

| 项 | 状态 | 归属 |
|---|---|---|
| `runV2` 接线 | ⛔ **未做** | R13（§4） |
| 2 个 golden 的漂移解释 | ⛔ 未做（因为没接线，无漂移） | R13 |
| `TestPresentationX6V2IsPSIndependent` 处置 | ⛔ 未做 | R13，需裁决 |
| 7 项 `ps:*` 重审 | ⛔ 未做（现状全部仍属实） | R13 |
| **S1 不变量注释更新** | ✅ **已做**（`entities.go` + `entities_test.go` 的注释，两处都写明适用范围收窄与「本测试绿≠两端点处处同形」） | 本批 |
| `mode=edit` 判别 | ⛔ 载体不存在 | PS schema 加 `mode` 之后 |
| `ViewDetail` 贡献 GetKeys | ⛔ 载体不存在 | 同上 |
| create 表单撑宽 GetKeys | ⚠️ **已知偏差**，注释已登记 | 随 `mode` 一并解决 |

**最要紧的一条**：无遗漏项。§3 的 S1 不变量注释已在 `entities.go` 与
`entities_test.go` 两处同步更新（纯注释，行为零变化，五包复验 PASS）。