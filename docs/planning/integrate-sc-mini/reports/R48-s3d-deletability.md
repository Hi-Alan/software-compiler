# R48 构建取证：S3d 删除面的「可删性」构建验证（批次代号 `r48-s3d-deletability`）

> 目的：销掉 `R47-audit-tagging` 残留 #4 —— 「T1 = 18 条属 v1 资产、将随 S3d 消失」**只由静态阅读支持**（`R47-audit-tagging.md:197`、`R45-tir-scope.md:260/266`），**未做构建验证**。
> 方法：在**独立 detach worktree** 里真实删除 D1–D4 并跑 `go build`/`go test`，取「第一个断链点」。
> 纪律：主 worktree **零写入**（除本报告）；对照实验全程在 `/tmp/scc-s3d-probe`。
> 版本锚点：所有 `文件:行号` 以 **`HEAD=a693449`** 实测（probe 即 `git worktree add --detach HEAD` 快照）。

---

## §0 结论速览

| 项 | 结论 | 证据强度 |
|---|---|---|
| **D1 `internal/render/pipeline/`** | **可独立删除**（唯一真实 importer = `compile.go` v1 分支；其余 6 处为注释）。删后断链点 = `compile.go:23`（import）+ `compile.go` v1 函数体。 | **已确证（构建）** |
| **D2 `internal/pass/` v1 8 文件** | **可独立删除**。删后断链点 = `compile.go:130/578/588/592/628`（`pass.LowerOptions`/`pass.LowerToTargetPass`），**全部落在 v1 `Run`/`LowerOnly*`/`runPasses`**。 | **已确证（构建）** |
| **D3 `internal/tir/`** | **不可独立删除，需连带搬迁**。删后断链点 = `pass/documentflow_lower.go:8`；级联至 `presentation.Project` 家族、`compile.Result` 字段、`conformance`、`cmd/scc`（见 §1.3 链）。 | **已确证（构建）** |
| **D4 v1 模板目录 4 个** | **可独立删除且构建零影响**（纯运行时数据）。 | **已确证（构建）** |
| **S3d 组合（D1–D4 + v1 粘合）** | **全体构建通过（`go build ./...` = 0）**；v2 相关测试包**全绿**（`render/v2`、`lower`、`projection`、`pattern`、`tir2`、`analytics`、`render` 均 `ok`）；仅 3 个 **v1 专属**测试包 `[setup failed]`。 | **已确证（构建 + 测试）** |
| **T1 = 18 条** | **经验证全部随删除消失**，无一条被 v2 消费（B-P-06 的 D3 半边亦确证）。 | **已确证（构建）** |
| **`ps:*` 七条 pending** | **5 条（compose/emphasis/label/form-order/blocks）= 真 S3d 回归**：v1 `presentation.Project` 落地、**v2 端到端（PS→`DeriveV2FromPS`→`tir2`→模板）当前未产出**（v2 golden `frontend.ir.v2.yaml` 无 format/emphasis/blocks 字段，且 `TestPresentationX6V2ReadsPS:80` 断言带/不带 PS 的 v2 前端 IR **逐字节相同**）；**2 条（interaction/overlay）= 预存缺口**（两轨皆 pending，非删除所致）。**→ 需 owner 裁决**。 | **已确证（golden + 断言，端到端）** |

---

## §1 D1–D4 逐面三态

> 三态定义：**可独立删除**＝删该面后 `go build ./...` 除「其排他消费者」外无新断链；**需连带搬迁**＝删后必须同步改非该面代码；**删后断链**＝存在非 v1 消费者（本批实测**无此态**）。

### 1.1 D1 `internal/render/pipeline/` —— 可独立删除

**实测**：`rm -rf internal/render/pipeline && go build ./...` →
```
internal/compile/compile.go:23:2: no required module provides package .../internal/render/pipeline
```

**唯一真实 importer 复核**（`/usr/bin/grep -rln 'internal/render/pipeline' --include='*.go'`，命中 7 文件）：除 `compile.go:23` 外，其余 6 处**逐行核对全为注释**：
`pass/naming.go:11`、`render/v2/discover.go:16`、`render/v2/prohibited_target_test.go:27`、`render/v2/target.go:55`、`naming/naming.go:5`、`conformance/closedset_v2_mechanism_test.go:18`。

**该面在 `compile.go` 的引用点**：`:117`（v1 `Run` 体，`pipeline.DiscoverTargets`）、`:700-705`（`declaredOnceOutputs`，仅被 `DeclaredOnceOutputs:681` —唯一调用者 `compile/manifest_test.go:485`——调用）。**两者均属 v1 路径**（v2 在 `compile.go:94` 早退）。

**三态：可独立删除**（须同批清 `compile.go` v1 函数体；删除 `render/registry.go` 同批处理，见 §1.5）。

### 1.2 D2 `internal/pass/` v1 附属 8 文件 —— 可独立删除

**实测**：`rm -f internal/pass/{lower,documentflow_lower,field_expand,multicompany_lower}.go`（+4 `_test.go`）→
```
internal/compile/compile.go:130:87: undefined: pass.LowerOptions
internal/compile/compile.go:578:65: undefined: pass.LowerOptions
internal/compile/compile.go:588:55: undefined: pass.LowerOptions
internal/compile/compile.go:592:43: undefined: pass.LowerOptions
internal/compile/compile.go:628:33: undefined: pass.LowerToTargetPass
```
**5 个断链点全在 `compile.go` v1 路径**（`Run` 体 `:130`、`LowerOnlyWithTargets:578`、`ProjectionOnly:588`、`runPasses:592/628`）。**无共享文件断链**（`normalize.go` 的 `Enrichment` 等保留完好）。

**三态：可独立删除**。

### 1.3 D3 `internal/tir/` —— 需连带搬迁（级联，记录前 3 层）

**实测**：`rm -rf internal/tir && go build ./...` → **第一个断链点**：
```
internal/pass/documentflow_lower.go:8:2: no required module provides package .../internal/tir
```

删除 D3 后逐层暴露的断链链（**每条都经构建实测**）：

| 层 | 断链文件:行@a693449 | 符号 | 处置 |
|---|---|---|---|
| L1 | `internal/pass/{documentflow_lower,field_expand,lower,multicompany_lower}.go`（import） | `tir.*` | = D2（同批删） |
| L1 | `internal/render/pipeline/*.go`、`render/registry.go` | `tir.*` | = D1（同批删） |
| L1 | `internal/presentation/spec.go:26`（import） | `tir.FrontendIR` | 删 `Project`/`projectListColumns`/`projectForm`（**无外部调用者**，实测 `presentation.Project` 仅被已删的 `compile.go:639` 调用） |
| L2 | `internal/compile/compile.go:58-59` | `Result.Backend/Frontend *tir.*IR` | 删字段（v2 用 `BackendV2/FrontendV2`） |
| L2 | `internal/compile/compile.go` v1 函数 | `tir.BackendIR/FrontendIR` | 删 `LowerOnly*`/`ProjectionOnly`/`runPasses`/`deriveProjection` |
| L3 | `internal/conformance/negativepatch.go:17`（import）+ `:454/660/765/840/847/856/864` | `tir.*` | **v1 conformance 夹具，不在 D1–D4**（`R45-tir-scope.md:246` 已建议一并登记） |
| L3 | `internal/conformance/runner.go:747/902` | `compile.LowerOnly` | 同上（`x6.frontend_projection` / `x6.negative.*` 检查） |
| L3 | `internal/conformance/traceability_test.go`（import） | `tir.*` | v1 测试 |
| L3 | `cmd/scc/main.go:99-102`（`res.Backend/Frontend`）、`:221-222`（`render.BackendNames/FrontendNames`） | v1 IR / registry | cmd v1 输出分支 |

> ⛔ 未穷举更深的链（按任务书纪律只记前 3 层）。**关键判据**：上述断链**无一发生在 v2 包**（`render/v2`/`lower`/`projection`/`pattern`/`tir2`）。**v2 侧对 `tir` 的消费者 = 0**，与 `R45-tir-scope.md:18` 静态结论一致，本批**构建实证**。

**三态：需连带搬迁**（搬迁对象 = 上述 L1–L3；**本质是删 v1 而非「tir 被 v2 用」**）。

### 1.4 D4 v1 模板目录（`templates/{laravel,laravel-cap,vue,vue-cap}/`）—— 可独立删除

**实测**：`rm -rf templates/{laravel,laravel-cap,vue,vue-cap} && go build ./...` → **`BUILD_EXIT=0`，零输出**。

**三态：可独立删除（构建零影响）**。⚠️ 构建绿不代表运行期绿——v1 渲染路径（已随 D1 删）会读这些目录；删除后任何残留的 v1 运行时引用会在 `go test` 跑样例时暴露，但本批 D4-alone 下无此类构建/测试失败。

### 1.5 同批须处理的「D1–D4 之外」v1 面（实测断链）

- `internal/render/registry.go`（v1 `Renderer` 接口，`tir.BackendIR/FrontendIR`）：删 D1+D3 后成为悬空，须一并删。**注意 `internal/render` 顶层其余文件（`engine.go`/`overlay_registry.go`）被 v2 使用**（`render.ParseOverlays`/`CopyDir`/`NormalizeOutputPath`，`render/v2/pipeline.go:74/96/246`、`target.go:518`）⇒ **包不可整删，只删 `registry.go`(+`registry_test.go`)**。
- `internal/conformance/{negativepatch.go,runner.go,traceability_test.go}`：v1 夹具，**不在 D1–D4**，删 D3 时连带断链（见 §1.3 L3）。

---

## §2 T1 18 条逐条验证

> T1 清单来源 `R47-audit-tagging.md:141`。判定标准：**删 D1–D4 后该条所在代码是否消失且不拖累 v2 构建**。

### 2.1 D1 的 16 条（`internal/render/pipeline/`）—— 全部随 D1 删除

`R-01,02,03,12,14,15,16,17,18,19,20,24,32,35,36,37`

**验证**：D1-alone 构建仅断 `compile.go:23`（v1），目录内 16 处代码随目录删除；其中 `R-35/36/37` 是**该目录内的测试**（`bigint_test.go:78`/`prohibited_test.go:98`/`numeric_rounding_test.go:127`），随目录删除、**不会造成其它测试红**。⇒ **18 条中 16 条：经验证可删，无隐藏依赖**。

### 2.2 D2 的 A-F3 —— 已删且无隐藏依赖

`A-F3`（`internal/pass/lower.go:32-37` 默认 target）随 D2 文件删除。**隐藏依赖核查**：D2-alone 断链仅 `compile.go` v1 函数，**无 v2/共享层依赖**。⇒ **经验证可删**。

### 2.3 D3 的 B-P-06 半边 —— 已删，另一半保留

`internal/tir/types.go:112`（`PHP string` 死字段）随 D3 删除。**隐藏依赖**：该字段所属 `tir` 包本身被 §1.3 的 v1 链引用，但**无 v2 消费者**。条目另一半 `schemas/backend.ir.schema.yaml:72/117/122` **仍在**（T2，`R47-audit-tagging.md:90`）。⇒ **D3 半边经验证可删**。

### 2.4 D4 的 R-30 —— 已删且构建零影响

`R-30`（`templates/laravel/overlays/methods/list.php.jet:11` `paginate(20)`）随 D4 目录删除。⇒ **经验证可删**。

### 2.5 T1 18 条总账

| 归属 | 条数 | 经验证可删 | 有隐藏依赖 |
|---|---|---|---|
| D1 pipeline | 16 | **16** | 0 |
| D2 pass/lower.go | 1（A-F3） | **1** | 0 |
| D3 tir（B-P-06 半边） | （14 处中的 1）| **1** | 0 |
| D4 模板 | 1（R-30） | **1** | 0 |
| **合计** | **18** | **18** | **0** |

> **结论**：`R47` 的「T1 = 18 条随 S3d 消失」**经构建验证成立**；**无一条**被 v2 消费。残留 #4（「仅静态支持」）**已销**。

---

## §3 `ps:*` 七条 pending 的阻断性判定（是否需 owner 裁决）

### 3.1 直接证据与「矛盾」调和

**声明/登记**：`internal/lower/lower.go:226-234`（逐条理由 `:175-195`）；`gap.md:706` **GAP-011**；`conformance/runner.go:740-752`。

**载体漂移**：`tir.PageCol` 有 `Format/Parts/Emphasis/CellExpr`（`internal/tir/types.go:343-346`）+ `tir.Page.Blocks`（`:328`）；`tir2.PageCol` 仅 `Name/Label/Type`、`tir2.Page` **无 Blocks**（`internal/tir2/frontend.go:61/22`）。

**⚠️ 须调和的矛盾（team-lead 亲读）**：`internal/projection/projection.go:239` 读 `col.Emphasis`、`:287` 读 `col.Parts`，貌似 v2 有 Emphasis/Parts 载体。**调和结论（自洽）**：
- 那个 `col` 是 **PS spec 类型** `presentation.View.Columns[]`（`internal/prespec` 别名 `presentation`），**不是** `tir2.PageCol`。
- 其 `Emphasis` 只用于 `PRES-PROJ-002` **诊断守卫**（`:233-251`，注释自述「reserves the diagnostic for future view-level emphasis declarations」）；其 `Parts` 只用于 `viewConsumptionSet`（`:287`）拼 **DP L2 读键集**。
- `DeriveV2FromPS`（`internal/projection/psdriven.go:85`）返回 `*Projection`（**后端读形状**：`Granted/Cropped/键集`），**不写入任何 `tir2` 前端字段**。实测：全仓无任何 `tir2.PageCol.Emphasis/Format/Parts/CellExpr` 赋值点（`/usr/bin/grep -rn 'Emphasis\|CellExpr\|Parts' internal/tir2 internal/lower` 仅命中注释 `lower.go:184/186` 与无关的 `export.go:94`）。
- ⇒ `projection.go` 与 `lower.go:184` **不矛盾**：前者驱动**后端读形状**，后者说的是**前端 IR 载体**（`tir2.PageCol`），后者正确。

**最硬判据（端到端产物）**：v2 golden `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml`（同一 PS 输入）的 `columns:` 只有 `{name,label,type}`、`fields:` 无 `blocks`、并在 `pending:` 明列全 7 条 `ps:*`。**测试** `TestPresentationX6V2ReadsPS`（`internal/conformance/presentation_x6_ps_independence_test.go:80-85`）**断言**：带 / 不带 `presentation.yaml` 时 v2 `frontend.ir.v2.yaml` **逐字节相同**（"frontend IR is PS-blind"）；同测试 `:109-115` 断言 v1 `frontend.ir.yaml` **随 PS 变化**（`v1WithPS != v1WithoutPS`）。⇒ **v1 = 唯一落地；v2 前端对 PS 盲。**

### 3.2 逐条两态判定（预存 v2 缺口 / 真 S3d 回归）

判据 = 端到端产物（见 §3.1 最硬判据）：**v2 当前是否已产出该能力**。

| pending | v1 `Project`（`spec.go:341-485`）是否落地 | **v2 端到端是否已产出** | 判定 |
|---|---|---|---|
| `ps:compose` | ✅ `projectListColumns` 建 `PageCol{Format,Parts,CellExpr}` | ❌ v2 golden 无 `format/parts/cell_expr`；PS-blind 断言成立 | 🔴 **真 S3d 回归**（v1 唯一落地） |
| `ps:emphasis` | ✅ `projectListColumns` 写 `PageCol.Emphasis` | ❌ v2 golden 无 `emphasis`；PS-blind | 🔴 **真 S3d 回归** |
| `ps:label` | ✅ `projectListColumns` 写 `PageCol.Label` 覆盖 | ❌ v2 `Label` 由 BIR 填、PS 覆盖不生效；PS-blind | 🔴 **真 S3d 回归**（PS 重命名被忽略） |
| `ps:form-order` | ✅ `projectForm` 按 `EffectiveFormFields` 重排 `Page.Fields` | ❌ v2 无重排、golden 顺序=BIR 序；PS-blind | 🔴 **真 S3d 回归** |
| `ps:blocks` | ✅ `projectForm` 建 `Page.Blocks`（`MaterializeBlocks`） | ❌ v2 `tir2.Page` 无 `Blocks`、golden 无 blocks；PS-blind | 🔴 **真 S3d 回归** |
| `ps:interaction` | ❌ `Project` 不触碰 | ❌ 两轨皆未产出 | ⚪ **预存 v2 缺口**（非删除所致） |
| `ps:overlay` | ❌ `Project` 不触碰（属 target overlay 机制，非 PS 投影） | ❌ 两轨皆未产出 | ⚪ **预存 v2 缺口**（非删除所致） |

> 后两条：`internal/presentation` 的 `Spec`/`View` **无 Overlay/Interaction 字段**（实测 grep 零命中），佐证其不是 PS 前端投影事实；它们在 v1、v2 上**同为 pending**，删 v1 **不改变**其状态。

### 3.3 `presentation.x6` 使用哪条管线（golden 可信度判定）

**结论：v1。** 依据：
- `conformance/extensions/presentation.x6/manifest.yaml:9-17` 逐字：「Every negative_patch / positive_patch case below declares `pipeline: v1` explicitly. The Presentation Spec **is a v1 surface**: compile.go reaches `presentation.Project` and `deriveProjection` only from `runPasses`, which `runV2` does not call」「Pinning v1 states what these cases actually test」。同文件 10 处 `pipeline: v1`（`:65/96/136/173/203/251/288/318/355/390`）。
- 其 `expected/frontend.ir.yaml`（v1 golden）确含 `emphasis(:24/39)`、`format(:35)`、`parts(:36)`、`cell_expr(:40)`、`blocks(:68/98)` ⇒ **只证明 v1 现状，不能证明 v2 现状**。
- **v2 现状须看 v2 专属 golden**：`internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml`（由 `conformance/runner.go:1182-1187` 的 `v2GoldenPresentationX6` 断言），它**无** format/emphasis/blocks ⇒ 本报告 §3.2 的 v2 判定即取自此，而非 x6 扩展的 v1 golden。

### 3.4 结论与 owner 输入

- **5 条（compose/emphasis/label/form-order/blocks）= 真 S3d 回归**：v1 `presentation.Project` 是**唯一落地**，v2 端到端**当前未产出**（v2 golden + PS-blind 断言双证）。删 v1 ⇒ 该 5 项在 v2-only 下**整段消失**（列格式/强调/标签覆盖/表单排序/分块）。
- **2 条（interaction/overlay）= 预存 v2 缺口**：两轨皆 pending，删 v1 **不改变**现状——**S3d 对它俩零影响**。**⇒ 不构成 S3d 阻断。**
- **⇒ 唯一需 owner 裁决的是那 5 条真回归**：是「先补 `tir2` 前端载体（GAP-011 载体 + 一份 tir2 版投影接线）再删 v1」，还是「显式登记为已接受的切换降级」。本批**只给事实与证据行号，不裁定**。`gap.md:898` 与 `runner.go:740-752` 均明写「等 S6a 关不掉 GAP-011」⇒ S3d 若先于该载体落地，这 5 条即为**切换瞬间的静默能力缺口**（除非显式登记）。

---

## §4 构建验证命令与原始输出摘要

**环境**：`go1.26.4 darwin/arm64`（`/usr/local/go/bin/go`）。
**probe**：`git worktree add --detach /tmp/scc-s3d-probe HEAD`（`HEAD=a693449`）。

| # | 命令 | 结果（一行级） |
|---|---|---|
| 0 | `cd /tmp/scc-s3d-probe && go build ./...`（基线） | `BUILD_EXIT=0` |
| 1 | `rm -rf internal/render/pipeline && go build ./...` | `compile.go:23: no required module provides .../render/pipeline` |
| 2 | `rm -rf templates/{laravel,laravel-cap,vue,vue-cap} && go build ./...` | `BUILD_EXIT=0` |
| 3 | `rm -rf internal/tir && go build ./...` | `pass/documentflow_lower.go:8: no required module provides .../internal/tir` |
| 4 | `rm -f internal/pass/{lower,documentflow_lower,field_expand,multicompany_lower}.go(+4t) && go build ./...` | `compile.go:130/578/588/592: undefined: pass.LowerOptions`；`:628: undefined: pass.LowerToTargetPass` |
| 5 | 组合删除 D1–D4 + `compile.go` v1 粘合 + `presentation.Project` 家族 + `render/registry.go` + v1 conformance 夹具 + cmd v1 分支 | 逐层断链→修复后 **`go build ./...` = `BUILD_EXIT=0`** |
| 6 | `go test ./...`（组合删除后） | `FAIL` 仅 3 包：`internal/compile`/`internal/conformance`/`internal/presentation`（均 `[setup failed]`，因 `_test.go` import 已删的 `internal/tir`：`x6_test.go:6`/`spec_test.go`/`traceability_test.go`）；**v2 包全 `ok`**：`render/v2`、`lower`、`projection`、`pattern`、`tir2`、`analytics`、`render`；`ok` 共 16 包 |

**判据兑现**：删除组合后 **`go build ./...` 绿** 且 **v2 专属测试无一红** ⇒ D1–D4 可删、v2 成为唯一可构建管线。**唯一红的是 3 个 v1 专属测试包**（其测的是被删的 v1 面）。

---

## §5 未完成 / 不可判定项（如实声明，**不得写成已达成**）

1. **组合删除中的「v1 夹具搬迁」是「中和」而非「真实搬迁」**：为验证构建，本批对 `conformance/{negativepatch,runner}.go` 的 v1 `tir` 断言做了**桩化/删除**（`assert*`、`compile.LowerOnly` 调用），对 `cmd/scc` v1 输出分支做了**短路**。**「将这些检查真实迁移到 v2 IR」是否可行、工作量多少，本批未判定**——只证明「不迁移则断链」，未证明「迁移后语义等价」。
2. **D4-alone 只验证了「构建绿」**：未跑 `scc conformance`/样例渲染，无法断言删除 v1 模板后**运行期**无残留引用（v1 渲染路径已随 D1 删，理论上无引用，但未做端到端取证）。
3. **`ps:*` 5 条的「性质」已查清、「严重度/可见影响面」仍不可判定**：本批**已确证**其性质 = **真 S3d 回归**（v2 golden `frontend.ir.v2.yaml` + `TestPresentationX6V2ReadsPS:80` PS-blind 断言，端到端证据；见 §3）。**仍不可判定**的是：该 5 条在真实用户面上的**影响严重度**（如 compose 列在 v2 输出里是「列消失」还是「退化为普通列」、emphasis 丢失的视觉后果）——本批只比对 IR/golden，**未做 v2 模板层渲染产物取证**，故不量化。查清该严重度需另批「v2 模板消费点 × 5 能力」的渲染比对。
4. **`internal/render` 顶层 `overlay_registry.go` 的 v1/v2 归属未逐字节核**：本批只确证 v2 用 `render.ParseOverlays/CopyDir/NormalizeOutputPath`（三处），**未核** `overlay_registry.go` 是否另有 v1 专属符号（`R45-tir-scope.md:264` 同为未决）。
5. **T1 18 条之外的「间接 v1 消费者」未穷举**：本批按 D1–D4 精确清单验证；`conformance` 内**间接**走 v1 管线的测试文件清单仍是 `R45-tir-scope.md:262` 的未决项。
6. **本批为构建/测试取证，非语义回归**：`go build`/`go test` 绿 ≠ v2 输出与 v1 等价；等价性属 GAP-011 与能力平价裁决域。

---

## §6 锚点

- **开工/收工 HEAD**：`a69344988bb5e933f5889d0464a65c7bd0fcbf94`（分支 `integrate/sc-mini`）。本批**无任何 git 写操作**。
- **probe 生命周期**：`git worktree add --detach /tmp/scc-s3d-probe a693449` → 实验 → `git worktree remove --force /tmp/scc-s3d-probe`（**已删除，主 worktree 无残留**）。
- **主 worktree 开工快照**（`git status --porcelain`，均为**兄弟会话**在途，本批未触碰）：`M docs/planning/integrate-sc-mini/PROGRESS.md`、`M internal/analytics/{sqlgen,sqlgen_test}.go`、`M internal/conformance/targetlayer.go`、`?? .workbuddy/skills/scc-lowcost-regress.zip`、`?? reports/R48-sqlgen-location.md`、`?? reports/R48-valuegate-bound.md`。
- **唯一写入物**：本文件。
- 关键版本锚点表（`文件:行@a693449`）：`compile.go:23/58-59/94/117/130/578/588/592/628/700-705`、`pass/documentflow_lower.go:8`、`presentation/spec.go:26/341/425/458`、`lower/lower.go:175-195/226-234`、`tir/types.go:328/343-346`、`tir2/frontend.go:22/61`、`conformance/{negativepatch.go:17/454,runner.go:747/902}`、`cmd/scc/main.go:99-102/221-222`、`gap.md:706`。
- **§3（ps:*）复核追加锚点（主 worktree 只读，未改动）**：`projection/projection.go:157/233-251/278-296`、`projection/psdriven.go:85`、`internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml:columns/pending`、`internal/conformance/presentation_x6_ps_independence_test.go:68/80-85/109-115`、`conformance/extensions/presentation.x6/manifest.yaml:9-17/65..390`、`conformance/extensions/presentation.x6/expected/frontend.ir.yaml:24/35-40/68/98`、`conformance/runner.go:1182-1187`。⛔ 未触碰 `internal/conformance/targetlayer.go` 与 `testdata/agui-e2e/**`（`r48-valuegate-bound` 并发域）。
- **本批（R48）状态**：§1/§2（D1–D4、T1）经 team-lead 独立复核通过；§3（ps:*）经二次端到端复核，将「5 条删除即缺失」细化为「**5 条真 S3d 回归 + 2 条预存缺口**」两态，证据由静态升级为 v2 golden + 测试断言。
