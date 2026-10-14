# R45 只读取证：`internal/tir` 依赖面与 v1 可删面（批次代号 `r45-tir-dep`）

> 目的：销掉 `R44-s3d-gate-dossier.md` §6 自报的**头号未验证风险**（该报告 `:137` 与 `:305`）：
> 「`internal/presentation` / `internal/projection` 对 v1 `internal/tir` 的依赖是否为 v1 专属未验证。若它们依赖 v1 `tir` 类型，删除会波及 S3c 已交付结果。」
> 并顺带把「删 v1」的可删面做成精确清单。
>
> **纪律**：本批纯只读。行号一律以 `git show HEAD:<file>` 为版本锚点，不用工作区行号（同 worktree 有兄弟会话在途改 `PROGRESS.md` / `DECISION-JOURNAL.md` / `internal/conformance/targetlayer.go`）。

---

## §0 结论速览

| 问题 | 结论 | 证据强度 |
|---|---|---|
| **头号风险（`internal/projection` 是否依赖 v1 `tir`）** | **否。** `internal/projection`（含 `wire` 子包）**不 import `internal/tir`**，它依赖 **`internal/tir2` + `internal/prespec`**（v2 侧）。`R44-s3d-gate-dossier.md:137` 该句对 `projection` 的表述**为错**。 | **已确证**（两手段，命中总数 0） |
| **头号风险（`internal/presentation` 是否依赖 v1 `tir`）** | **部分是，但限 v1 专属子集。** `internal/presentation` 确 import `internal/tir`，但 `tir.` 用法**仅出现在 `Project`(`:341`) + `projectListColumns`(`:425`) + `projectForm`(`:458-477`)**；该函数族**只被 v1 `runPasses`(`compile.go:639`) 调用**（`PipelineV1` 路径）。v2 只调 `presentation.LoadFromDir`(`compile.go:303`)，**不碰 tir**。 | 已确证（调用链全读） |
| **`internal/presentation` 归属** | **两轨各有呈现链**：v1 链 = `pass.LowerToTargetPass`→`tir.FrontendIR`→`presentation.Project`；v2 链 = `lower.Lower`(`internal/lower/frontend.go`)→`tir2.Frontend`（X6 前端投影在 v2 侧仍 pending）。 | 已确证（v1/v2 各自链已读） |
| **§1 类型二分** | **(a) v1 专属 = 33 个（全部导出类型）**；**(b) 被 v2/S3c 用 = 0 个**。 | 已确证（逐类型消费者实测） |
| **`internal/tir` 能否整体删除** | **能**（就类型依赖而言）。前提：同批删除 **v1 专属消费者**（`presentation.Project` 家族、`pass` v1 4 文件、`render/pipeline`、`render/registry.go`、`compile.go` v1 路径及 `LowerOnly*`）。**无任何 v2/S3c 包引用 `internal/tir` 的任何导出类型**。 | 已确证 |
| **S3c 已交付结果是否受波及** | **否。** S3c 交付物（`projection.DeriveV2FromPS` / `DeriveV2` / `wire.Wire`）全部在 v2 侧，走 `tir2`，与 `internal/tir` 无依赖关系。 | 已确证 |

> ⚠️ **一处需 owner 注意但不是「tir 依赖」问题**：删除 v1 会删掉 `presentation.Project` —— 它**是当前唯一落地的 X6 前端投影器**（v2 侧的 `ps:blocks/ps:compose/ps:emphasis/ps:form-order/…` 七条仍 pending，`PROGRESS.md:73`、`PROGRESS.md:386`、`lower.go:227-235`）。这是**能力平价（capability parity）**问题，**不是**「删 tir 破坏 v2 代码」的类型依赖问题。详见 §6。

---

## §1 `internal/tir` 的类型二分

**实测命令**（版本锚点 `HEAD=443c493`）：
- 导出类型：`git show HEAD:internal/tir/types.go | grep -nE '^type [A-Z]'` → **33 个导出类型**（文件 397 行）。
- 消费者：`git grep -n 'tir\.<Type>' HEAD -- '*.go'`（逐类型）。

**判定方法**：对每个类型检索 `tir.<Type>` 的实际引用包，再判定引用包属 v1 还是 v2。**不靠命名推断**。

### (a) v1 专属类型 — 33 个（全部）

**后端 IR 组（26 个）** — 消费者全部落在 v1 包（`internal/pass` v1 文件、`internal/render/pipeline`、`internal/render/registry.go`、`internal/conformance/negativepatch.go`、`compile.go` v1 路径）：

| 类型 | `types.go` 行 | 代表消费者（v1） |
|---|---|---|
| `BackendIR` | :6 | pass/lower.go:31/57、pass/documentflow_lower.go:13/127、render/pipeline/engine.go:13、render/registry.go:13、compile.go:61/572 |
| `Schema` | :32 | render/pipeline/*_test.go:26 等（6 处，均在 v1 render 测试） |
| `Table` | :37 | pass/lower.go:323、render/pipeline 测试 |
| `Column` | :46 | pass/field_expand.go:38 |
| `Index` | :64 | （结构体字段，随 `Table`） |
| `Resource` | :78 | pass/lower.go:400 |
| `ResourceFieldAuthorization` | :95 | pass/lower.go:503 |
| `ResourceField` | :102 | pass/lower.go:503、pass/field_expand.go:112 |
| `ResourceRelation` | :117 | （结构体字段网，随 `Resource`） |
| `Endpoint` | :128 | pass/documentflow_lower_test.go:178 |
| `ScalarCopy` | :158 | （字段，随 `Endpoint`） |
| `LineFieldCopy` | :164 | （字段，随 `Endpoint`） |
| `DeriveAction` | :170 | pass/documentflow_lower.go:52 |
| `TransitionHook` | :195 | pass/documentflow_lower.go:126 |
| `ExpressionRule` | :210 | pass/lower.go:667 |
| `Lifecycle` | :220 | pass/lower.go:678 |
| `Transition` | :228 | （字段，随 `Lifecycle`/`Page`） |
| `PermissionPolicy` | :234 | pass/lower.go:694 |
| `MultiCompanyPolicy` | :242 | pass/multicompany_lower.go |
| `RoleGrant` | :251 | （字段） |
| `ActionGrant` | :256 | （字段） |
| `EndpointValidation` | :262 | pass/lower.go:532 |
| `FieldConstraints` | :268 | pass/field_expand.go:177 |
| `NumericNarrowing` | :286 | （字段） |
| `Constraint` | :299 | pass/lower.go:619 |
| `AppMeta` | :26 | pass/lower.go:60/65、render/pipeline/crud_backend_vm.go:12、render/pipeline 测试 |

**前端 IR / 呈现层组（7 个）** — 即任务书点名的「关键可疑群」。实测消费者：`pass/lower.go`（生产者）、`presentation/spec.go:Project` 家族、`render/pipeline/crud_frontend.go`（v1 渲染器）、`compile/x6_test.go`（v1 X6 测试）：

| 类型 | `types.go` 行 | 消费者（实测） | 判定 |
|---|---|---|---|
| `FrontendIR` | :16 | pass/lower.go:62、presentation/spec.go:341、render/pipeline/{engine,ops,renderer}.go、render/registry.go:19、compile.go:62/572/577/592、conformance/{negativepatch.go:454,traceability_test.go:192} | **v1**（`presentation.Project` 与 `render/pipeline` 均 v1，见 §2） |
| `Menu` | :312 | pass/lower.go:155、render/pipeline/crud_frontend.go:100 | v1 |
| `Page` | :320 | pass/lower.go:199/200、presentation/spec.go:425/458、render/pipeline/crud_frontend.go:108/114/115/183、compile/x6_test.go:19/47 | v1 |
| `PageCol` | :337 | pass/lower.go:222、presentation/spec.go:432、compile/x6_test.go:30 | v1 |
| `PageBlock` | :350 | presentation/spec.go:475/477（**唯一消费者**，属 v1 `Project` 家族） | v1 |
| `PageField` | :358 | pass/lower.go:237、pass/field_expand.go:234、presentation/spec.go:459/464、render/pipeline/crud_frontend.go:32/192/244/249/281 | v1 |
| `API` | :390 | pass/lower.go:147、render/pipeline/crud_frontend.go:47 | v1 |

**§1 小计：(a) = 33，(b) = 0。**

> 关键判定说明：`FrontendIR`/`Page*`/`Menu`/`API` 表面像「L3/L4 呈现类型」，但其**实际消费者**是 `presentation.Project`（v1 X6 改写器）与 `render/pipeline`（v1 渲染器）——两者都在 v1 侧。v2 的对应类型是 `internal/tir2` 的 `Frontend`/`Page`/`PageCol`/`PageField`/`Menu`/`API`（`internal/tir2/frontend.go:6/22/61/71/118/128`），与 `tir` 同名但**已并存于不同包**（见 §4 的 drift 说明）。因此 `tir` 的这 7 个类型**当前无任何 v2 消费者**。

---

## §2 `presentation.Project` 的调用链归属

### 2.1 `compile.go:639` 所在函数与完整调用链

- `compile.go:639` = `diagnostics = append(diagnostics, presentation.Project(frontend, spec)...)`。
- 所在函数：**`runPasses`**（`compile.go:592`）。
- `runPasses` 的全部调用点（`git grep -n 'runPasses('`）：
  - `compile.go:130` — 在 **`Run`**(`:87`) 内。
  - `compile.go:578` — `LowerOnlyWithTargets`(`:577`)。
  - `compile.go:588` — `ProjectionOnly`(`:587`)。
- **是否在 v2 路径上**：**否。** `Run`(`:87`) 是唯一分派点：
  - `compile.go:89-90`：`if opts.Pipeline == "" { opts.Pipeline = PipelineV2 }`（**默认即 v2**）。
  - `compile.go:92-93`：`case PipelineV2: return runV2(opts)` —— v2 直接返回，**不经过 `:130` 的 `runPasses`**。
  - `case PipelineV1`（`:91`）落到下方 v1 代码 → `:130` `runPasses`。
- `runV2`(`:239-504`) 实测**不含** `presentation.Project`、不含 `runPasses`、不含 `render/pipeline` 任何符号（`git show HEAD:internal/compile/compile.go | sed -n '239,505p' | grep -n 'pipeline\.'` = 空；`grep -n 'presentation\.'` 仅命中 `:303` `LoadFromDir`）。

**完整调用链（v1）**：
`Run:87`（`PipelineV1`）→ `runPasses:592` → `pass.LowerToTargetPass:628`（生产 `tir.FrontendIR`）→ `presentation.Project:639` → `spec.go:341`。

**v2 路径（对照）**：`Run:87`（默认/`PipelineV2`）→ `runV2:239` → `presentation.LoadFromDir:303`（**只解析，不投影**）→ `projection.DeriveV2FromPS:312` → `lower.Lower:321` → `wire.Wire`。

### 2.2 `tir.FrontendIR` 的生产者

- **生产者 = `pass.LowerToTargetPass`**（`internal/pass/lower.go:31`），其中 `frontend := &tir.FrontendIR{` 构造于 `internal/pass/lower.go:62`（`backend` 构造于 `:57`）。
- 另一生产者仅存在于**测试**：`presentation/spec_test.go:12-13` `sampleFrontend()`。
- `pass.LowerToTargetPass` 是 **v1 lowering 入口**（`internal/pass` 的 v1 文件，`lower.go` 属 D2，见 §5）。**属 v1**。

### 2.3 结论

**`internal/presentation` 是一个「混合包」，且 `tir` 依赖仅限其 v1 子集**：

| 函数 | `spec.go` 行 | `tir.` 依赖 | 调用方 | 归属 |
|---|---|---|---|---|
| `LoadFromDir` | :41 | **无** | `runV2`(`compile.go:303`)、`runPasses`(`:605`) | **v2 共用**（v2 只用它） |
| `validateStructure`/`validateFormLayout`/… | :73-335 | 无 | `LoadFromDir` 内 | 共用 |
| `Project` | :341 | **有**（`tir.FrontendIR`） | **仅** `runPasses`(`compile.go:639`) | **v1 专属** |
| `projectListColumns` | :425 | **有**（`tir.Page`/`tir.PageCol`） | `Project` | **v1 专属** |
| `projectForm` | :458 | **有**（`tir.Page`/`tir.PageField`/`tir.PageBlock`） | `Project` | **v1 专属** |

⇒ **两轨各有各自的呈现链**：
- **v1 链**：`pass.LowerToTargetPass`(`lower.go:31`) → `tir.FrontendIR` → `presentation.Project`(`spec.go:341`)。
- **v2 链**：`lower.Lower` → `internal/lower/frontend.go` 的 `lowerFrontend`（产 `tir2.Frontend`，`internal/lower/frontend.go:11`）→ PS 驱动在 v2 侧为 **pending**（`ps:*` 七条未删）。

---

## §3 `internal/projection` 的实况

### 3.1 两种独立手段复验「是否 import `internal/tir`」

**手段 A**（Grep 工具，ripgrep）：`pattern='tir\.'`，`path=internal/projection` → **No matches found**（命中总数 **0**）。

**手段 B**（`git grep`，独立引擎）：`git grep -cn 'tir\.' HEAD -- internal/projection` → **exit 1，命中总数 0**。

**手段 C**（import 路径正向检索，正交）：
`git grep -lnE '"github.com/[^"]*/internal/tir"' HEAD -- '*.go'` → 结果**不含** `internal/projection/**` 任何文件。

> ⚠️ **陷阱已在本次实测中触发并被排除**：直接 grep 字符串 `internal/tir` 会在 `internal/projection/wire/` 命中 **4 处**，但逐行核对（`git grep -n 'internal/tir' HEAD -- internal/projection`）显示它们**全部是 `internal/tir2`**（`internal/projection/wire/wire.go:28`、`wire_test.go:10`、`reporting_test.go:8`、`list_row_crosscheck_test.go:8`）——即 `internal/tir` 是 `internal/tir2` 的子串导致的**假阳性**。必须用词边界/精确 import 路径才能判准。

### 3.2 `R44-s3d-gate-dossier.md:137` 该句判定

该句逐字：「`internal/presentation/spec.go` 与 `internal/projection/psdriven.go` 引 `internal/tir`/`internal/pass`——这些是 S3c 已交付的 L3/L4 呈现链」。

- 对 **`internal/projection`**：**该表述为错**。`internal/projection/psdriven.go` 的 import 块（`:3-7`）实测为：
  ```go
  import (
      "github.com/Alan/SoftwareCompiler/internal/capir"
      "github.com/Alan/SoftwareCompiler/internal/diagnostic"
      presentation "github.com/Alan/SoftwareCompiler/internal/prespec"   // 注意：别名 presentation 指向 prespec
  )
  ```
  即它引的是 **`internal/prespec`**（v2 呈现规格），**不是** `internal/tir`，也不 import `internal/pass`。
- 对 **`internal/presentation/spec.go`**：import 确含 `internal/tir`（`spec.go:24`），**但**该依赖限 `Project` 家族（§2.3），属 v1 专属；`internal/presentation` 包整体**不是** S3c 交付物（S3c 交付物是 v2 的 DP/wire，见 §0）。

### 3.3 `internal/projection` 的实际内部依赖

`internal/projection` 全部内部包 import（实测：`git show HEAD:internal/projection/<f>.go` 逐文件 + `git grep`）：
- `internal/capir`、`internal/diagnostic`、`internal/prespec`、**`internal/tir2`**（`wire` 子包）、`internal/trace`（部分文件）。
- **不依赖**：`internal/tir`、`internal/pass`、`internal/render*`。

⇒ 结论：**删 v1 `internal/tir` 不影响 `internal/projection`**；`internal/projection` 属 **v2 侧（S3c 交付链）**，是安全的。

---

## §4 最小搬迁方案

**不适用** —— §1 判定 `internal/tir` 的 **33 个导出类型全部为 (a) v1 专属**，**(b) 被 v2/S3c 用 = 0**，故**不存在需要搬迁的「v2 共用类型」**。

**反证**（穷举性陈述的可核验依据）：
1. `internal/tir` 的 **28 个 importer**（`git grep -lnE '"…/internal/tir"' HEAD`，命中总数 28）逐个归属实测如下，**无一个属 v2 包**：

   | importer | 归属 | 依据 |
   |---|---|---|
   | `internal/pass/{lower,documentflow_lower,field_expand,multicompany_lower}.go`（+4 测试） | v1 | §5 D2；`LowerToTargetPass` 只被 `compile.go:628`（v1）调 |
   | `internal/render/pipeline/{crud_backend,crud_backend_vm,crud_frontend,engine,ops,renderer}.go` + 6 测试 | v1 | §5 D1；`runV2` 不含 `pipeline.` 符号 |
   | `internal/render/registry.go`(+test) | v1 | 只被 `Run`(v1, `compile.go:121/125`) 用；`runV2` 纯用 `render2` |
   | `internal/presentation/spec.go`(+test) | 混合，tir 用法限 v1 `Project` 家族 | §2.3 |
   | `internal/compile/compile.go`(+x6_test.go) | v1 路径引用（`Result`/`runPasses`/`LowerOnly*`） | §2.1 |
   | `internal/conformance/{negativepatch.go,traceability_test.go}` | v1（断言 v1 `tir.FrontendIR`/`BackendIR` 的 page/resource 面） | `negativepatch.go:454/660/765` |

2. **独立的正交检索**：`git grep -lnE '"…/internal/tir"' HEAD -- internal/lower internal/render/v2 internal/projection cmd` → **零命中**（v2 三大包 + projection + cmd 均不引 tir）。v2 侧引的是 `internal/tir2`（54 处引用，`git grep -c`）。

⇒ 因此**无需 `internal/tir2`→`internal/tir` 以外的搬迁**；S3d 只需**先删 v1 `internal/tir`（D3）**，再把 `internal/tir2` 并名到空出的 `internal/tir` 槽位（任务书原文「`tir2 → tir`」）。

**⚠️ drift 面（既有，非本方案引入）**：`internal/tir` 与 `internal/tir2` **当前已存在同名类型并存**（`FrontendIR`/`Frontend`、`Page`、`PageCol`、`PageField`、`Menu`、`API`）。删 v1 `tir` 后并名，**恰好消除**这组同名并存；不并名则同名并存会持续。

---

## §5 v1 可删面精确清单（D1–D4 逐项 HEAD 实测）

> 数据均取自 `HEAD=443c493`。文件数/行数用 `git ls-tree -r --name-only HEAD <dir>` + `git show HEAD:<f> | wc -l`；importer 用 `git grep -lnE '"…" ` 实测（不计自身与注释）。

| 项 | 路径 | 文件数 | 总行数 | importer 数（真实代码，非测试） | 其中**非 v1** importer | 可否直接删 |
|---|---|---|---|---|---|---|
| **D1** | `internal/render/pipeline/` | **22**（含测试） | **3545** | **1**：`internal/compile/compile.go:23` | **0** | ✅ 可（须同批清 `compile.go` v1 分支；`render/registry.go` 另计） |
| **D2** | `internal/pass` v1 附属（见下穷举） | **8**（4 非测试 + 4 测试） | **1803**（非测试 1346 / 测试 457） | **0**（唯一导出入口 `LowerToTargetPass` 仅被 `compile.go:628` v1 调） | **0** | ✅ 可 |
| **D3** | `internal/tir/`（仅 `types.go`） | **1** | **397** | **28**（14 非测试 + 14 测试） | **0** | ✅ 可（须同批删 `presentation.Project` 家族 + `compile.go` tir 引用 + D1/D2） |
| **D4** | v1 模板目录 `templates/{laravel,laravel-cap,vue,vue-cap}/` | **4 目录** | — | 1：`internal/render/pipeline/discover.go`(+ `cmd/scc/main.go` v1 分支) | **0** | ✅ 可 |

**D1 补充**：`internal/render/pipeline` 的**全部真实 importer**（`git grep -nE '"…/internal/render/pipeline"'`，命中 9 行）= `compile.go:23` + 其自身 8 个 `_test.go`。其余"提及"均为**注释**：`internal/pass/naming.go:11`、`internal/render/v2/discover.go:16`、`internal/render/v2/target.go:55`、`internal/naming/naming.go:5/7`、`internal/conformance/closedset_v2_mechanism_test.go:18`（`closedset_v2_mechanism_test.go:18` 逐字自述「S3d batch B deletes internal/tir + internal/pass + internal/render/pipeline」——**既有登记佐证**）。**另注**：`internal/render/registry.go`（定义 `tir.BackendIR/FrontendIR` 的 v1 `Renderer` 接口）**不在 D1 目录内**，但同为 v1（只被 `Run` v1 用），删 v1 时须一并处理。

### D2 穷举：`internal/pass/` 26 个文件的 v1 附属判定

方法：取 `internal/pass` 全部非测试文件的**顶层符号**，做**同包跨文件引用图**（`git grep -lnw <sym>`），判定每个文件被哪些文件引用；`v1 专属 = 仅被 v1 文件链引用`。**不是文件名猜测**。

**v1 专属（4 个非测试 + 4 个测试 = 8 文件，1803 行）**：

| 文件 | 行 | 跨文件引用者 | 判定 |
|---|---|---|---|
| `lower.go` | 769 | 仅 `lower_order_test.go`/`lower_temporal_test.go`（测试） | **v1 入口**（`LowerToTargetPass:31`），其 37 个顶层符号无被任何共享文件引用 |
| `documentflow_lower.go` | 276 | 仅 `lower.go` | **v1**（import tir） |
| `field_expand.go` | 255 | 仅 `lower.go` | **v1**（import tir） |
| `multicompany_lower.go` | 46 | 仅 `lower.go` | **v1**（import tir） |
| `documentflow_lower_test.go` | 228 | — | v1 测试 |
| `lower_order_test.go` | 81 | — | v1 测试（引用 `lower.go` 的 `orderTablesByFK`） |
| `lower_temporal_test.go` | 75 | — | v1 测试（引用 `lower.go` 的 `buildTable`/`fieldConstraints`） |
| `multicompany_lower_test.go` | 73 | — | v1 测试 |

**被判为「共享，保留」的文件（22 个，含测试）** — 关键反证：被**双管线共享前半段**引用，或仅被共享文件引用：

| 文件 | 引用它的人 | 归属依据 |
|---|---|---|
| `normalize.go` | `documentflow_lower.go`(v1)、`input_contract.go`、`lower.go`(v1)、`multicompany_lower.go`(v1)、测试 | **共享**（`Run`→`Normalize`→`NormalizePass`；`Enrichment` 定义于此 `:6`，被 relation/contract/input_contract 共享用） |
| `relation.go` | （无同包引用者；被 `compile.Check:523` `RelationPass` 调） | **共享前半段** |
| `expand.go` | `actions.go`、`contract.go`(+测试) | **共享前半段**（`compile.Check:529` `ExpandPass`） |
| `contract.go` | `expand.go` | **共享**（`DeriveActionContracts`） |
| `input_contract.go` | `contract.go` | **共享**（`BuildInputContract` 被 `lower/lower.go`、`compile.go:266`(v2)、conformance、analytics 大量引用） |
| `actions.go` | `contract.go`、`expand.go` | **共享** |
| `service.go` | `expand.go` | **共享** |
| `reporting.go` | `expand.go` | **共享** |
| `bridge_bir.go` | `documentflow_contract.go`、`documentflow_lower.go`(v1)、`field_expand.go`(v1)、`input_contract.go`、`lower.go`(v1) | **共享**（被两侧同时引用） |
| `documentflow_contract.go` | `input_contract.go` | **共享** |
| `naming.go` | `documentflow_lower.go`(v1)、`lower.go`(v1)、`normalize.go`、`relation.go` | **共享**（被共享 `normalize`/`relation` 引用） |
| 其余 `_test.go`（actions_test/contract_test/expand_*/normalize_test 等） | — | 测试共享能力，非 v1 专属 |

> **D2 关键点**：`LowerOptions` 类型定义在 **`lower.go:16`（v1 文件内）**，其引用者仅 `compile.go`(v1 `runPasses` 签名) 与 `lower.go` 自身 —— **删 `lower.go` 不触伤任何共享文件**。`Enrichment` 定义在共享的 `normalize.go:6`，**保留**。

### D3 补充：`internal/tir` 的 28 个 importer（14 非测试 + 14 测试）

**非测试（14）**：`compile/compile.go`、`conformance/negativepatch.go`、`pass/{documentflow_lower,field_expand,lower,multicompany_lower}.go`、`presentation/spec.go`、`render/pipeline/{crud_backend,crud_backend_vm,crud_frontend,engine,ops,renderer}.go`、`render/registry.go`。
**测试（14）**：`compile/x6_test.go`、`conformance/traceability_test.go`、`pass/{documentflow_lower,lower_order,multicompany_lower}_test.go`、`presentation/spec_test.go`、`render/pipeline/{backend_schema_guard,bigint,casts_determinism,numeric_rounding,prohibited,soft_delete_filename_determinism,soft_delete}_test.go`、`render/registry_test.go`。

其中 `internal/conformance/{negativepatch.go,traceability_test.go}` 是 **v1 conformance 基础设施**（断言 v1 IR 的 page/resource 面），删 tir 时须同批处理；它们**不属于 v1 生产路径**，也不在 D1–D4 四域内，**建议 S3d 一并登记**。

### D4 补充

`templates/` 实测 9 项：`.v2` 5 个（`gin.v2`/`laravel.v2`/`laravel-cap.v2`/`vue.v2`/`vue-cap.v2`）+ **v1 4 个**（`laravel`/`laravel-cap`/`vue`/`vue-cap`）。v1 目录发现逻辑在 `internal/render/pipeline/discover.go`（D1）+ `cmd/scc/main.go` 的 v1 分支。

---

## §6 未覆盖 / 不可判定项（如实声明，**不得写成已达成**）

1. **能力平价缺口（owner 需裁决，非类型依赖）**：删 v1 会删掉 **`presentation.Project`（X6 前端投影器）** —— 它**是当前唯一落地实现**。v2 侧的对应能力（`ps:blocks`/`ps:compose`/`ps:emphasis`/`ps:form-order`/`ps:interaction`/`ps:label`/`ps:overlay` **七条**）**仍 pending**（登记：`PROGRESS.md:73`、`PROGRESS.md:386`、`lower.go:227-235`）。⇒ 切到 v2 后，**X6 前端投影（列格式/强调/表单排序/分块）在 v2 上可能整段缺失**。本报告**不判定**这是否阻断 S3d —— 属 owner 裁决域。**这是倾向性提示，非「已确证阻断」**。

2. **`internal/prespec` vs `internal/presentation` 的职责边界未穷读**：本报告只确证「`Project` 家族触 tir、`LoadFromDir` 不触」；`internal/prespec`（`View`/`FieldGroup`/`BlockSpec`/`EffectiveFormFields` 等）的**完整 API 面未逐符号核对是否全部无 tir 依赖**（`spec.go:335/337` 把 `EffectiveFormFields`/`MaterializeBlocks` 转发给 prespec，未见 tir）。**倾向「prespec 不依赖 tir」**，但**未做全符号穷举**。

3. **`internal/presentation` 删 `Project` 后的可编译性未做构建取证**：报告判定「删 `Project`+`projectListColumns`+`projectForm` 后包仍可编译」，依据是 `tir.` 仅出现在这 3 处（`git show … | grep -n 'tir\.'` 命中 8 行，全在这 3 个函数体内）。**未跑构建验证**（本批禁用全量构建）。**倾向可编译**，非已确证。

4. **`internal/conformance` 中 v1 侧测试的完整清单未穷举**：本报告只定位了 `tir` 的直接消费者；`conformance` 内**间接**依赖 v1 管线（走 `compile.Run` v1 或 v1 夹具）的测试文件**未逐文件枚举**。

5. **`render/registry.go` / `internal/render/engine.go` / `overlay_registry.go` 的 v1/v2 归属未逐字节读全文**：本报告据「`runV2` 不含 `render.` 符号、纯 `render2.`」判定 `render/registry.go` 属 v1（倾向），但 `overlay_registry.go` 是否被 v2 共用**未核实**（属 R44 的 R3 关切域，非本批头号风险）。

6. **未运行任何 `go build`/`go test`/`scc conformance`**：本批纯静态阅读取证。所有「可否直接删」的判定为**静态可达性结论**，落地前建议按 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build` 做一次构建取证。

---

## §7 锚点

### 7.1 提交锚点
- **开工 HEAD**：`443c493108168a6b0b069d4d938d50e1f121a54f`（分支 `integrate/sc-mini`）。
- **收工 HEAD**：`443c493108168a6b0b069d4d938d50e1f121a54f`（本批纯只读，无新提交；工作区另有兄弟会话在途改动 `PROGRESS.md`/`DECISION-JOURNAL.md`/`internal/conformance/targetlayer.go`，本批**未触碰**）。
- `git status --porcelain` 开工快照：` M .workbuddy/memory/MEMORY.md`、` M docs/planning/integrate-sc-mini/{DECISION-JOURNAL,PROGRESS}.md`、` M internal/conformance/targetlayer.go`、`?? .workbuddy/memory/2026-10-14.md`、`?? .workbuddy/skills/scc-lowcost-regress.zip`。

### 7.2 被读取的关键文件版本锚点表（`文件:行号@443c493`）

| 文件:行 | 内容 |
|---|---|
| `internal/tir/types.go:6/16/26/32/37/46/64/78/128/312/320/337/350/358/390` | 33 个导出类型的关键行（`BackendIR`/`FrontendIR`/`AppMeta`/`Schema`/`Table`/`Column`/`Index`/`Resource`/`Endpoint`/`Menu`/`Page`/`PageCol`/`PageBlock`/`PageField`/`API`） |
| `internal/presentation/spec.go:24` | import `internal/tir` |
| `internal/presentation/spec.go:41` | `func LoadFromDir`（无 tir） |
| `internal/presentation/spec.go:341` | `func Project(frontend *tir.FrontendIR, …)` |
| `internal/presentation/spec.go:425` | `func projectListColumns(page *tir.Page, …)` |
| `internal/presentation/spec.go:458` | `func projectForm(page *tir.Page, …)` |
| `internal/projection/psdriven.go:3-7` | import 块：`capir`/`diagnostic`/`prespec`（别名 `presentation`），**无 tir** |
| `internal/projection/wire/wire.go:28` | import `internal/tir2`（非 `tir`） |
| `internal/compile/compile.go:87` | `func Run` |
| `internal/compile/compile.go:89-93` | 默认 `PipelineV2`；`case PipelineV2: return runV2` |
| `internal/compile/compile.go:121/125` | v1 `render.LookupBackend/Frontend` |
| `internal/compile/compile.go:239` | `func runV2` |
| `internal/compile/compile.go:303` | `presentation.LoadFromDir`（v2，仅解析） |
| `internal/compile/compile.go:312` | `projection.DeriveV2FromPS`（v2） |
| `internal/compile/compile.go:592` | `func runPasses`（v1） |
| `internal/compile/compile.go:628` | `pass.LowerToTargetPass`（v1 生产 `tir.FrontendIR`） |
| `internal/compile/compile.go:639` | `presentation.Project`（**唯一生产调用点**） |
| `internal/pass/lower.go:31` | `func LowerToTargetPass` |
| `internal/pass/lower.go:16` | `type LowerOptions`（v1 类型，删文件即消失） |
| `internal/pass/lower.go:57/62` | `tir.BackendIR` / `tir.FrontendIR` 构造点 |
| `internal/pass/normalize.go:6` | `type Enrichment`（共享，保留） |
| `internal/lower/frontend.go:11` | `func lowerFrontend(…, frontend *tir2.Frontend, …)`（v2 前端链） |
| `internal/tir2/frontend.go:6/22/61/71/118/128` | `tir2` 的 `Frontend`/`Page`/`PageCol`/`PageField`/`Menu`/`API`（与 `tir` 同名并存） |
| `internal/render/registry.go:13/19` | v1 `Renderer` 接口（`tir.BackendIR`/`tir.FrontendIR`） |
| `internal/conformance/negativepatch.go:454/660/765` | 断言 v1 `tir.FrontendIR`/`BackendIR` 面 |
| `docs/planning/integrate-sc-mini/reports/R44-s3d-gate-dossier.md:125-137` | §2.2 D1–D4 表 |
| `docs/planning/integrate-sc-mini/reports/R44-s3d-gate-dossier.md:137` | 被本报告推翻的那句（projection 部分） |
| `docs/planning/integrate-sc-mini/reports/R44-s3d-gate-dossier.md:305` | §6 头号风险登记 |
| `docs/planning/integrate-sc-mini/PROGRESS.md:73` | 「PS 接入 v2」已落地四批、`ps:*` 七条 pending |
| `docs/planning/integrate-sc-mini/PROGRESS.md:386` | 「v2 仍不过 `presentation.Project`」 |
| `docs/planning/integrate-sc-mini/PROGRESS.md:1140` | 「`presentation.Project` 是 v1 `tir.FrontendIR` 的改写器」 |
| `internal/conformance/closedset_v2_mechanism_test.go:18` | 自述「S3d batch B deletes internal/tir + internal/pass + internal/render/pipeline」 |

### 7.3 本批「有把握 / 存疑」边界（供最终汇报引用）

- **已确证（静态穷举过）**：① `internal/projection` 不依赖 `internal/tir`（两手段 0 命中）；② `internal/tir` 的 28 个 importer 无一属 v2 包；③ `presentation.Project` 唯一生产调用点 = `compile.go:639`（v1）；④ `runV2` 不含 `runPasses`/`Project`/`render/pipeline` 符号；⑤ `internal/pass` v1 专属 = 8 文件（跨文件引用图穷举）。
- **倾向（未穷举 / 未构建）**：① `presentation` 删 `Project` 家族后可编译（未跑 build）；② `prespec` 不依赖 tir（未全符号穷举）；③ `render/registry.go` 属 v1（`runV2` 无 `render.` 符号，但 `overlay_registry.go` 归属未核）；④ conformance 内间接 v1 测试清单未穷举。
- **不判定**：X6 前端投影在 v2 的 pending 是否**阻断** S3d（属 owner 裁决）。
