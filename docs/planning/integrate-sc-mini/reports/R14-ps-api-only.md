# R14 — PS 的 API-only 声明形态（`kind: api`）

> 本批实现 owner 的四项裁决：BIR 是业务基石，PS 是产品设计；
> PS 决定 API 应该返回什么。
> 提交 `ba649c1`，仅 6 个文件，全部在批次文件域内。

## 0. 结论速览

| 项 | 结果 |
|---|---|
| 形态 | **方案 A**：`kind` 枚举加第三个值 `api` |
| L2 参与 | ✅ api 声明计入 `ListKeys` **与** `GetKeys`，实体不退回宽基线 |
| 页面参与 | ✅ **无需改动**（已双方法复验，见 §5） |
| 受众字段 | ✅ 未加（裁决 4 遵守） |
| `go build ./...` | ✅ 绿 |
| `go test ./...` | ✅ **19 包全 ok，0 FAIL** |
| 反向证 | ✅ **实测变红**，4 个测试红在预期断言 |
| conformance 计数 | ✅ **单跑 T0 50 / 聚合 T0 77，与基线一致（未变）** |
| 既有 PS 声明 | ✅ 零回归（`examples/crm` + x6 fixture，实测断言） |

⚠️ **本批未加 conformance manifest 用例**，理由见 §6 —— 这是主动选择而非遗漏。

---

## 1. 阶段 1：形态选择与理由

### 选方案 A（`kind: api`）

```yaml
views:
  - id: customer.api.thirdparty
    entity: Customer
    kind: api            # 无页面，仅字段授予
    columns:             # 该 API 授予的字段集
      - {name: name}
```

**为什么 `kind` 是正确的载体**

`kind` 的既有语义本就是「**这个声明是干什么用的**」，而不是「它渲染成什么」：

- `ReadMode(kind)`（`internal/projection/projection.go:83`）把 `list` 映到列表读契约，
  其余映到实体读契约；
- `viewConsumptionSet`（同文件 `:256`）按 `kind` 决定读 `Columns` 还是 `Fields`。

也就是说 `kind` 已经在回答「这个声明消费哪个读契约」，而 `api` 正是这个问题的
第三个合法答案。加第三个**值**不引入任何新概念。

**为什么不选方案 B（`page: false` 布尔）**

1. **它把一个正交问题塞进同一个字段**。`kind` 答「消费哪个读契约」，
   `page` 答「有没有页面」。两个正交维度让每一个 `switch v.Kind` 的读者
   都必须同时看两个字段才能判断对错 —— 这是把一个字段变成两个字段的负担。
2. **它有一个静默错误模式**。`findView(spec, entity, kind)`
   （`internal/presentation/spec.go:439`）按 `(entity, kind)` 找视图来投影页面。
   若同时存在 `kind: list, page: true` 与 `kind: list, page: false`，
   `findView` 会命中**第一个** —— `page: false` 的声明会被误投到真页面上，
   而这不会产生任何诊断。⚠️ 这是「声明不参与页面」这条要求**恰好踩中的**失败模式。
3. `page: false` 的默认值语义尴尬：`page` 缺省必须是 `true`（否则既有声明全部
   变成「无页面」），即默认值与直觉相反。

**为什么不选方案 C（顶层 `apis:`）**

会让「字段清单」出现**两种载体**：`columns`（list/api 共用）与新段落的字段名列表。
两套载体、两套校验、两处要同步漂移。而 api 声明与 list 声明在**授予**这件事上
完全同构（同实体、同字段集、同授权裁剪），复用 `columns` 是收敛而非重复。

### 对既有 `kind` 消费者的影响（已 grep 全部读取点）

先用 `Grep` 工具全仓检索 `.Kind`，再用 shell `grep -E` 独立复验
（⚠️ 两次都命中才采信；首轮 shell grep 曾返回空，属工具误采信，已重跑确认）。

| 读取点 | 影响 | 本批处理 |
|---|---|---|
| `viewConsumptionSet`（`projection.go:256`） | `api` 走 `else` 分支读 `Columns` | **语义正确，未改** |
| `validateStructure`（`presentation/spec.go:85`） | 拒绝非 `list\|form` | 放行 `api` + 加列存在性校验 |
| `Project`（同文件 `:332`） | `pageKinds[entity]["api"]` 为 false ⇒ PRES-002 | **api 跳过页面交叉检查** |
| `psdriven.go:113` 授予并集 | `switch v.Kind` 只认两值 | 新增 `case "api"` |
| `ReadMode`（`projection.go:83`） | 未识别 kind 落 `get` | **符合预期**，未改 |
| `psdriven.go:128` 查找键贡献 | `if v.Kind != "form"` | `api` 不参与，**正确** |

⚠️ 特别说明 `Project` 的跳过：`api` 声明的字段**不在页面的字段集合里校验**。
理由写在代码注释里 —— 页面列来自 CapIR 而非 PS，若拿页面列校验一个「没有页面」
的声明，就会让一个合法的 API 授予仅仅因为「没有屏幕恰好显示该字段」而报错。
`api` 声明的字段合法性由 DP Pass 按**实体声明字段**校验（PRES-PROJ-002），
那才是正确的来源。

---

## 2. 阶段 2：让 API-only 参与 L2、但不参与页面

### 参与 L2 —— 且刻意计入**两个**读契约

```go
case "api":
    c.list = appendUnique(c.list, exp...)
    c.get  = appendUnique(c.get, exp...)
```

⚠️ **这是本批最需要解释的一处判断。** 为什么不是只计入一个？

因为 `DeriveV2FromPS` 对每个端点各有一条「无消费者 ⇒ 退回宽基线」的兜底
（`psdriven.go:181-193`）。若 api 声明只计入 `ListKeys`，那么**没有任何 form
视图**的实体的 `GetKeys` 会退回**全字段基线** —— 一个「已声明的 API 表面」
实际返回了所有字段。这与裁决 1 的核心（「API-only 声明的 L2 仍是窄的」）
直接冲突。

`api` 没有页面，因此没有任何东西能说明它是列表端点还是记录端点；
唯一诚实的读法是「这个 API 返回这些字段」⇒ 实体的读形状就是这些字段。
计入两个读契约还保证它**只增不减**：与页面并集时不会移除任何页面已声明的字段
（有专门测试 `TestAPIOnlyDeclarationUnionsWithPages` 钉住）。

### 不参与页面 —— 已核实无需改动

lead 的事实（lower 不消费 PS）经**两种独立方法**复验：

1. `Grep` 工具查 `internal/lower` 的 `presentation|prespec` ⇒ 仅 3 处**注释**命中；
2. shell `grep -rnE "internal/(presentation|prespec)" --include="*.go" internal/lower/`
   ⇒ `EXIT=1`（零命中）。

⇒ 页面由 CapIR/Pattern 派生，`api` 声明不产生页面，**不需要碰 `internal/lower/`**。
✅ 也因此**未触碰** `internal/pattern/crud.go`（页面列来源，属「页面列接 PS」批次）。

---

## 3. 阶段 3：反向证

### ⚠️ wire.go fail-fast 的核实结果 —— lead 的陷阱**属实**

`internal/projection/wire/wire.go:396-397` 是 fail-fast：

```go
if !known[key] {
    return fmt.Errorf("wire: page %s reads key %q which the entity %q list row does not carry", ...)
}
```

**实测确认**（`/tmp/r14trap`：api 声明只授予 `name`，但页面列含 `name`+`tier`+`ssn`）：

```
compile failed: wire: page /customers reads key "tier" which the entity "Customer" list row does not carry
```

⇒ 若 fixture 让 PS 授予子集而页面列更宽，**会先撞上这个失败，根本到不了 L2 断言**。

### fixture 设计（避开该失败，且不牺牲窄化）

解法：**让 BIR 的 `list_columns` 与 api 声明的授予集一致**（都只有 `name`），
而实体仍声明 4 个字段。**没有**为了让测试通过而给 PS 授予全集 ——
`tier` 仍然**不在** api 声明里，仍然被证明要从 L2 掉出去。

实测（`/tmp/r14narrow`，含 api 声明）：

```yaml
list_keys: [id, name, created_at, updated_at]     # tier 掉了 = 窄
get_keys:  [id, name, created_at, updated_at]
```

对照（同一 BIR，**删掉** PS ⇒ 无 PS 宽基线）：

```yaml
list_keys: [id, name, tier, created_at, updated_at]   # tier 在 = 宽
```

⇒ 判别力成立：**宽答案过不了窄断言**。

### 反向证实测变红（不是假绿）

临时把 `case "api"` 改成不计入（`_ = exp`），实跑：

```
--- FAIL: TestAPIOnlyDeclarationNarrowsL2
--- FAIL: TestAPIOnlyDeclarationBeatsTheNoConsumerFallback
--- FAIL: TestAPIOnlyDeclarationUnionsWithPages
--- FAIL: TestAPIOnlyDeclarationStillCountsWhenUncalled
--- PASS: TestAPIOnlyDeclarationOverUnknownColumn
--- PASS: TestAPIOnlyDeclarationOverCroppedField
```

后两个 PASS 是**预期且正确**的：它们断言的是「不虚构未声明字段」与
「被裁剪字段不进 api 表面」—— 这两条在 api 分支存在与否时都应成立，
它们防的是「为新形态开一个绕过授权/防幻影键的口子」。

**红在预期位置**（非别的原因）：

```
psapionly_test.go:86:  Ledger ListKeys = [id code owner amount amount_currency note created_at updated_at],
                        want the api declaration's grant [id code owner created_at updated_at]
psapionly_test.go:133: Ledger ListKeys = the wide baseline [...]: the api declaration did not count
```

⚠️ 全部测试**一律带 `-v`** 并核对了实际 `=== RUN` 数（本批 6 个 + 回归 9 个），
未踩「`-run` 正则被 `/` 切分导致一条没跑也报 ok」的坑。

---

## 4. 既有 PS 声明零回归的证据

`internal/compile/psapionly_regression_test.go`，针对**两个真实输入**
（`examples/crm` 与 `conformance/extensions/presentation.x6/input`）：

| 断言 | 内容 |
|---|---|
| `TestExistingPSDeclarationsUnchangedByAPIKind` | 逐实体钉死 L2 两个键集 + `AuthTrimmed` |
| `TestExistingPSInputsStillCompile` | v2 管线端到端编译，且**列表页仍存在** |
| `TestAPIKindValidation` | 5 条结构规则逐条（含「未知 kind 仍被拒」） |
| `TestAPIKindAcceptedByValidation` | 合法 api 声明**必须不被拒** |

⚠️ **期望值不是抄运行结果**：我第一版把两个 fixture 的期望值混在一起写
（crm 无 `field-security`/`ssn`、x6 无 `Contact`），测试立刻红并指出差异；
随后逐条**回到 PS 声明与 BIR 手工核对**每个键集的来源（compose 列的
`parts`、form groups 的字段、no-consumer 兜底的实体字段），才写定期望值。

「列表页仍存在」这一条不是装饰：`api` 不产生页面，若新形态误吞了 `list`/`form`
页面，症状是**页面变少**而不是报错。

---

## 5. conformance 计数

| 口径 | 基线 | 本批后 | 判定 |
|---|---|---|---|
| 单跑 `conformance --level all` | T0 **50** | T0 **50** | ✅ 未变 |
| 聚合 `--extension presentation.x6` | T0 **77** | T0 **77** | ✅ 未变 |

**未变是正确信号**：本批没有删除任何负例，也没有新增 conformance 用例（§6）。
⛔ 未为「让数字好看」调整任何断言。

---

## 6. ⚠️ 未完成项：未加 conformance manifest 用例（主动选择，非遗漏）

我**写了一个** `positive_patch` 用例并实跑，随后**回退**了。理由如下，均已实测：

1. **v1 用例无法判别本批改动**。`DeriveV2FromPS`（本批唯一代码改动点）
   全仓**只被 `compile.go:316`（`runV2`）调用**（已 grep 确认）。
   而 x6 manifest 现有 11 个 case 全是 `pipeline: v1`，v1 走
   `deriveProjection` → `projection.Derive` —— 另一条路径。
   实测：v1 下 api-only 声明确实产出窄 L2，但那是 `AggregateViews`
   的**既有**行为，与本批改动无关 ⇒ 该用例**恒真**，是假绿。
2. **v2 用例会跳过断言**。`positive_patch` 的 v2 分支
   （`internal/conformance/negativepatch.go:318-323`）在
   `assertEntityReadKeys` **之前**就 `return assertBackendArtifact(...)`
   ⇒ 我写的 `expect_entity_read_keys` **根本不会被求值**，
   同样构成假绿。
3. **改 `assertBackendArtifact` 也不可行**：实测 v2 后端产物里 `tier`
   仍出现在 migration/Model/Request 中（物理 DDL 不受投影影响），
   故 `absent_backend_artifact_contains` 无法判别。

⇒ 任何 conformance 用例在这里都会**看起来通过而实际什么都没断言**。
按「⛔ 不要为了让数字好看而调整断言」与「假绿比不测更危险」，
**选择不加**，并把判别力放在能真正变红的
`internal/projection/psapionly_test.go`（§3 已实测变红）。

**若 owner 希望进 conformance 套件**，需要的最小前置是：
给 `positive_patch` 的 v2 分支补一次 `assertEntityReadKeys`
（`result.Projection` 在 v2 下由 `runV2` 填充，非 nil），
这属于 conformance runner 的改动，**超出本批文件域**，未擅自动手。

---

## 7. 未完成项（其他）

| # | 事项 | 性质 |
|---|---|---|
| 1 | **`mode`（create/edit form）仍未加** | 承接 R12 已登记的缺口；与本批无关，但 create form 会继续撑宽 `GetKeys` |
| 2 | **`kind: api` 未进 `data.projection.yaml` 的 L1 `views:`** | v2 下 L1 本就为空（R12 已登记），非本批引入 |
| 3 | **未改 `internal/pattern/crud.go`** | ⛔ 属「页面列接 PS」批次，按令未触碰 |
| 4 | **conformance 套件未覆盖本形态** | 见 §6，需先扩 runner |

---

## 8. 本机陷阱记录（供后续批次省 token）

- ⚠️ **`regress.sh test ./...` 是假绿**：它把 `./...` 当字面路径，
  报 `SKIP ./... (no test files)` 且退出 0。全仓测试须直接 `go test ./...`。
  ⇒ 「`regress.sh test ./...` 全 PASS」这句话**不能**当作全仓绿。
- ⚠️ 首轮 shell `grep -rn "spec\.Views\|ps\.Views" ... | head` 返回空，
  用 `Grep` 工具复跑却有命中 ⇒ 该次为空是**工具误采信**，不是「不存在」。
  本报告的每个否定性结论都用两种方法复验过。
- ⚠️ `go test -run` 一律带 `-v`，核对 `=== RUN` 数（本批 6 + 回归 9）。

---

## 9. 文件清单（提交 `ba649c1`，6 个文件）

| 文件 | 性质 |
|---|---|
| `schemas/presentation.spec.schema.yaml` | `kind` 枚举 + api 分支 + `allOf` 规则 |
| `internal/prespec/types.go` | 类型注释（`kind: list\|form\|api`） |
| `internal/presentation/spec.go` | 校验放行 + `Project` 跳过 |
| `internal/projection/psdriven.go` | 授予并集 + 文件头规则更新 |
| `internal/projection/psapionly_test.go` | **反向证**（6 个，实测变红） |
| `internal/compile/psapionly_regression_test.go` | 零回归 + 结构校验（9 个） |

⛔ 未改 `internal/compile/compile.go`（v1 `runPasses` 与 v2 `runV2` 均未动 ——
`DeriveV2FromPS` 的接线在 R12 已就位，本批不需要新接线）。
⛔ 未用 `git add -A`；新文件逐个显式 `git add`，提交用 `git commit -- <路径>`。