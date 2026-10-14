# R57 探针实测：10 个 `x6.negative.*` 与 `x6.frontend_projection` 在 v2 下是否仍可断言

- **批次代号**：`r57-neg-v2-probe`（**探针实验**；主 worktree 除本文件外零写入、零提交生产代码）
- **HEAD（自取）**：`a05b7d05fff08776b616f06cafe1200484487312`（`docs(r57): record the owner ruling (v1 frozen; delete only when safe) + dispatch two batches (§79)`）
- **分支**：`integrate/sc-mini`
- **工作区在途**：`M internal/conformance/targetlayer.go`（**兄弟会话，非本线产物，全程未触碰、未提交**）+ `?? .workbuddy/skills/scc-lowcost-regress.zip`
- **隔离副本**：`git worktree add --detach HEAD /tmp/scc-r57-neg`（`a05b7d0`）——**所有实验改动只存在于此**，用完 `git worktree remove --force`。主 worktree `git status --short` 在实验前后一致。
- **本批写入物**：仅本文件。

---

## 1. 结论先行

**一句话**：**10 个负例里有 7 个在 v2 下仍产生期望码（可原样断言）**；**2 个（`wrong-app` / `wrong-entity`）在 v2 下静默通过（零诊断、不报错）**，**1 个（`restricted-field`）仍变红但码不同（v2 报 `PRES-002`，期望 `PRES-PROJ-001`）** ⇒ **把 `runner.go:912` 直接换成 v2 入口不会让 `presentation.x6` 变绿，会有 3/10 断言变红**。**`x6.frontend_projection` 切 v2 golden 可行且承重**（切后整套绿；禁用 v2 的 PS 投影后该断言必红）。

| 实验 | 判定 | 一句话依据 |
|---|---|---|
| **A：10 负例 v2 复现** | ⚠️ **7/10 可原样断言；3/10 不可** | 探针 + runner 两级实跑：`wrong-app`/`wrong-entity` 的码在 v2 **无生产者**（静默），`restricted-field` 的码只在 v1 `Derive` 里 |
| **B：`x6.frontend_projection` 切 v2 golden** | ✅ **可切** | 切后 `presentation.x6` 全绿；承重证明：禁用 `ProjectV2` ⇒ 该断言**红**（`v2 golden drifted for frontend.ir.v2.yaml`） |
| **`:912` 能否安全切 v2** | ⛔ **不能（今天）** | 见实验 A，3 例不满足期望码；需先把 `PRES-003` / 未知实体 / `PRES-PROJ-001` 接入 v2，或显式排除 |
| **`:757` 能否安全切 v2** | ✅ **能** | 见实验 B；载体（compose/emphasis/label 覆盖/表单顺序/blocks）已在 v2 golden 中可检出，且断言承重 |

> ⚠️ **R56 的旧前提已被实测推翻**：`runner.go:852-855` 的注释仍写「v2 静默是因为 `runV2 never opens presentation.yaml`」——**今日不成立**。`internal/compile/compile.go:303` 的 `presentation.LoadFromDir` 在 `runV2` 内运行，`:307-310` 令 PS 诊断**建构建致命**（R18 gate），`:355` 的 `ProjectV2` 还会做页面字段交叉校验。**这正是 7/10 负例恢复变红的原因，也是本批要实测的理由。**

---

## 2. 实验 A —— 10 个 `x6.negative.*` 在 v2 下逐例实测

**做法**：在隔离副本里，把驱动从 v1 入口 `compile.LowerOnly(caseDir)`（`runner.go:912`）改成 **v2 公开入口** `compile.Run(compile.Options{InputDir: caseDir, OutputDir: <tmp>, Pipeline: compile.PipelineV2})`。

**为什么用 `compile.Run` + `PipelineV2`**：`internal/compile` 没有「`LowerOnly` 的 v2 版」公开入口；`runV2` 是私有函数（`compile.go:239`）。`compile.Run` 是唯一对外的 v2 入口（`compile.go:87` 的 `switch opts.Pipeline` → `:98 return runV2(opts)`），且**不请求 target 时 v2 是 target-independent**（`compile.go:247`，不碰 `templates/`）。它把 PS 载入 + PS 校验 + `DeriveV2FromPS` + `ProjectV2` 全跑一遍，返回的诊断在 `Result.Diagnostics`（`compile.go:305/309/320/357`）。

**两级实跑**（都必须实跑，见纪律）：
1. **探针测试**（`/tmp/scc-r57-neg/internal/conformance/zz_r57_probe_test.go`，仅副本内）：逐例构造 `caseDir`，分别调 v1 `LowerOnly` 与 v2 `compile.Run`，打印两边的退出与错误码。
2. **runner 级**：把 `runner.go:912` 换成上述 v2 调用后跑 `regress.sh conformance presentation.x6`（因原循环 fail-fast，仅看到第一例失败；再在副本内把该循环临时改成**收集全部失败**以取全表，改动只在副本）。

### 2.1 实测表

| # | 输入（`negative/<name>.yaml`） | v1 期望码 | v2 实测：退出 | **v2 实测错误码** | **v2 是否产生期望码** |
|---|---|---|---|---|---|
| 1 | `unknown-field` | `PRES-001` | err | `PRES-001` | ✅ **是** |
| 2 | `duplicate-view` | `PRES-001` | err | `PRES-001` | ✅ **是** |
| 3 | `wrong-app` | `PRES-003` | **ok（0）** | **（无）** | ❌ **否（静默）** |
| 4 | `wrong-entity` | `PRES-002` | **ok（0）** | **（无）** | ❌ **否（静默）** |
| 5 | `wrong-bir-field` | `PRES-002` | err | `PRES-002`（另有 v1 才有的 `PRES-PROJ-002`） | ✅ **是** |
| 6 | `invalid-emphasis` | `PRES-001` | err | `PRES-001` | ✅ **是** |
| 7 | `format-parts-mismatch` | `PRES-001` | err | `PRES-001` | ✅ **是** |
| 8 | `restricted-field` | `PRES-PROJ-001` | err | **`PRES-002`** | ❌ **否（红但码不同）** |
| 9 | `duplicate-group-field` | `PRES-001` | err | `PRES-001` | ✅ **是** |
| 10 | `groups-fields-mismatch` | `PRES-001` | err | `PRES-001` | ✅ **是** |

**合计**：**7/10 产生期望码**；**2/10 静默**（v2 零诊断、编译成功、发布输出——正是 GAP-013 明禁的「绿而空」形态）；**1/10 红但码不同**。

**v2 诊断消息原文（节选，用于定位根因）**：
- `unknown-field` → `PRES-001: invalid presentation spec: yaml: unmarshal errors:`（`LoadFromDir` 的 `KnownFields(true)`）
- `duplicate-view` → `PRES-001: duplicate presentation view id "customer.list"`
- `invalid-emphasis` → `PRES-001: unsupported emphasis "loud"`
- `format-parts-mismatch` → `PRES-001: compose column requires non-empty parts and format placeholders exactly matching parts`
- `duplicate-group-field` → `PRES-001: form group fields must not repeat across groups`
- `groups-fields-mismatch` → `PRES-001: form fields and groups must declare the same field set`
- `wrong-bir-field` → `PRES-002: form view "customer.form" references unknown field "missing"`
- `restricted-field` → `PRES-002: form view "customer.form" references unknown field "ssn"`

**runner 级实测输出**（副本内，`presentation.x6`）：
```
CONF-001 x6.negative.v2_driver: cases not rejected with their expected code under v2:
[wrong-app(want=PRES-003,err=false,codes=[])
 wrong-entity(want=PRES-002,err=false,codes=[])
 restricted-field(want=PRES-PROJ-001,err=true,codes=[PRES-002])]
```

### 2.2 三例为何在 v2 下不产生期望码（逐例给 `文件:行号`）

**⛔ 下面不是「v2 通过」，是「v2 不报错 / 报错码不对」——按 gap.md GAP-013 不得写成通过。**

- **#3 `wrong-app`（期望 `PRES-003`）—— v2 **完全静默**。**
  `PRES-003` 全树**唯一生产者**是 `internal/presentation/spec.go:346`（v1 `Project`，比较 `spec.App` 与 `frontend.App.Name`）。复核（两种独立手段：Grep 工具 + `/usr/bin/grep -E`，非测试命中总数 = **1**）：`"PRES-003"` 仅在 `spec.go:346` 产生（另两处是 `spec_test.go:303` 夹具与 `diagnostic/codes.go:240` 码表登记）。v2 的 `ProjectV2`（`internal/presentation/spec_v2.go:49-85`）**无任何 app 名比较**；`runV2`（`internal/compile/compile.go:303-359`）亦无。⇒ 该码在 v2 **没有生产者**。

- **#4 `wrong-entity`（期望 `PRES-002`，view 指向不存在的实体 `Missing`）—— v2 **完全静默**。**
  v1 在 `spec.go:380-383` 用 `known[view.Entity]` / `pageKinds` 判定「未知实体/未知 kind」。v2 的 `ProjectV2` 反过来**遍历 `frontend.Pages`、对每个 page 调 `findView`**（`spec_v2.go:72-83`；`findView` 定义在 `spec.go:486`）：`Missing` 实体**没有任何 page**，循环根本不会访问它 ⇒ 该 view 从不被校验。⇒ v2 对「PS 指向一个不存在的实体」无拒绝路径。

- **#8 `restricted-field`（期望 `PRES-PROJ-001`）—— v2 **红但码是 `PRES-002`**。**
  `PRES-PROJ-001` 全树**唯一生产者**是 `internal/projection/projection.go:220`（v1 `Derive`，授权裁剪命中）。v2 的 `DeriveV2FromPS`（`internal/projection/psdriven.go:85-277`）**不产生 `PRES-PROJ-001`**——它自身的注释 `psdriven.go:133-136` 明写「The refusal is reported by `Derive` (PRES-PROJ-001)」，即 v2 只把被裁字段**静默移出 key 集**、不发诊断。v2 之所以仍变红，是另一条路径：`ssn` 被裁后从 v2 表单页表面消失，`ProjectV2` 的表单字段交叉校验（`spec_v2.go:183-184`，码 `PRES-002`）把它当「未知字段」拒掉。⇒ **同一非法输入，v1 报 `PRES-PROJ-001`，v2 报 `PRES-002`**；若断言仍写 `PRES-PROJ-001`，则 `hasDiagnosticCode` 为假 ⇒ 断言变红。

### 2.3 实验 A 的最小可行改动（逐字 diff，⛔ 未落盘到主 worktree）

把 `internal/conformance/runner.go:912-913` 替换为：

```diff
-		_, _, lowerErr := compile.LowerOnly(caseDir)
-		diagnostics := diagnostic.FromError(lowerErr)
+		v2Out, outErr := os.MkdirTemp("", "scc-x6-negative-out-")
+		if outErr != nil {
+			_ = os.RemoveAll(caseDir)
+			return confError("x6.negative."+tc.name, outErr)
+		}
+		res, lowerErr := compile.Run(compile.Options{
+			InputDir:  caseDir,
+			OutputDir: v2Out,
+			Pipeline:  compile.PipelineV2,
+		})
+		_ = os.RemoveAll(v2Out)
+		diagnostics := diagnostic.FromError(lowerErr)
+		if res != nil && len(res.Diagnostics) != 0 {
+			diagnostics = res.Diagnostics
+		}
```

- 其余（`:914` 的断言、`:918` 的 `runInvalidInputNoPublish`）不动。⚠️ 注意 `runInvalidInputNoPublish`（`runner.go:953`）自身在 `:979` **显式 pin `PipelineV1`**——换 v2 驱动后，它仍走 v1 对 `wrong-app`/`wrong-entity` 做拒绝，故这两例会卡在 `:914` 而**不到** `:918`。
- **实跑结果：NOT GREEN。** 上述 drop-in 改动在副本里跑 `presentation.x6`，原循环 fail-fast 时**首例即失败**：`CONF-001 x6.negative.wrong-app: expected PRES-003 compile error`；改成收集全部后得到 §2.1 的 3 例失败清单。⇒ **不存在一个只改 `:912` 就能让 10 例全绿的改动**；要全绿必须先给 v2 补上 `PRES-003`、未知实体、`PRES-PROJ-001` 三个生产者（或把这三例显式排除，且排除机制须真实生效——见 gap.md GAP-013 对 `excluded:` 是死 YAML 的判定）。

> ⚠️ 本批**不**替 owner 裁「该补生产者还是该排除」——属语义裁决（见 §5）。

---

## 3. 实验 B —— `x6.frontend_projection` 切 v2 golden + 承重证明

### 3.1 现状与载体复核

- 现状：`runner.go:757` `compile.LowerOnly(inputDir)` → `:761` 比 `conformance/extensions/presentation.x6/expected/frontend.ir.yaml`（**v1 golden**）。
- **载体已闭合（本批复核）**：v2 golden `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml` **五类 PS 语义全部可检出**：
  | PS 语义 | v2 golden 证据（行内容） |
  |---|---|
  | compose 列 | `type: compose` + `format: '{name} · {tier}'` + `parts: [name, tier]` + `cell_expr: row.name + ' · ' + row.tier` |
  | emphasis | `emphasis: secondary`（name 列）+ `emphasis: primary`（identity 列） |
  | label 覆盖 | name 列 `label: 客户名称`（BIR 原文是「名称」） |
  | 表单字段顺序 | form 页 `fields: [tier, name]`（PS 声明序，非 BIR 序） |
  | blocks | `blocks: [{id: main, type: field-group, title: 基本信息, fields: [tier, name]}]` |

### 3.2 切换实测

**做法**：在副本里把 `:757-763` 改为复用已算好的 v2 样本（`backendSample` 已在 `:729` 用 `runV2Sample(inputDir, v2GoldenDir(opts, v2GoldenPresentationX6))` 编译了同一输入并持有全部三个 v2 产物）。

**最小逐字 diff**：
```diff
-	_, frontend, err := compile.LowerOnly(inputDir)
-	if err != nil {
-		return confError("x6.frontend_projection", err)
-	}
-	if err := compareYAMLFile(filepath.Join(expectedDir, "frontend.ir.yaml"), frontend); err != nil {
+	if err := backendSample.compare("frontend.ir.v2.yaml"); err != nil {
 		return confError("x6.frontend_projection", err)
 	}
 	recordPass("x6.frontend_projection")
```
（`recordPass` 行不变。`expectedDir` / `compareYAMLFile` 仍被 `:797` 的 `x6.diagnostics` 使用，删除此行不产生未用符号。）

**实跑结果**：`SCC_CACHE=/tmp/scc-regress/r57-neg ./regress.sh conformance presentation.x6` → **`PASS conformance presentation.x6`**（整套绿）。

| 断言 | 切换前 | 切换后 |
|---|---|---|
| `x6.frontend_projection` | 比 v1 golden（`expected/frontend.ir.yaml`） | 比 v2 golden（`frontend.ir.v2.yaml`）→ **绿** |
| 其余 x6 断言 | 绿 | 绿（无变化） |

⇒ **该断言仍有区分力**：v2 golden 是**逐字节比较**（`v2Sample.compare`，`runner.go:1279-1289`），且 `runV2Sample` 连跑两次并断言确定性（`runner.go:1248-1272`）。

### 3.3 承重证明（必做）

**⛔ 只「换 golden 后变绿」不构成承重证明。** 本批做一次**语义突变**：

- **突变内容**：在副本 `internal/compile/compile.go:355` 把 `presentation.ProjectV2(frontend, spec)` 这一句用 `os.Getenv("R57_DISABLE_PROJECTV2")` 门控（设了环境变量则**跳过 v2 的 PS 投影**）。这**不是改 golden**，而是**让生产者少写投影**——即移除 `emphasis`/`label 覆盖`/`blocks`/`compose` 到 v2 frontend IR 的全部写入。
- **实跑**：`R57_DISABLE_PROJECTV2=1 SCC_CACHE=… ./regress.sh conformance presentation.x6` →
  ```
  CONF-001 x6.frontend_projection: v2 golden drifted for frontend.ir.v2.yaml
  (golden internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml)
  ```
- **变红的断言名**：**`x6.frontend_projection`**（正是被切的那条）。⇒ 该断言**确实依赖 v2 真的把 PS 语义投影出来**，不是「比一个从不读 PS 的编译器」的空绿。
- **对照**：同一副本、同一 golden、仅去掉 `R57_DISABLE_PROJECTV2` ⇒ 回到 `PASS`（见 §3.2）。红/绿双向可复现。
- **隔离性**：突变只存在于 `/tmp/scc-r57-neg/internal/compile/compile.go`；主 worktree 的 `compile.go` **全程未改**（实验前后 `git status --short` 一致，仅兄弟会话的 `targetlayer.go` 与 zip）。副本已用 `git worktree remove --force` 移除。

---

## 4. 未完成 / 不可判定项（如实声明，⛔ 不得写成已达成）

1. **不替 owner 裁「10 负例在 v2 下怎么处置」**。7/10 可直接断言、3/10 不可，两条路（补 v2 生产者 / 显式排除）各有代价，属语义裁决。本批只给实测。
2. **`wrong-app` / `wrong-entity` 的 v2 生产者缺失是本批新实测结论**，与 gap.md GAP-013 原文「10 例在 v2 下全部静默」**不同**：今日是「7 例已恢复、3 例未恢复」。⇒ GAP-013 的**事实描述已部分过时**（PS 现在被 v2 读取并成为构建致命门），其「补齐前置条件」与关闭判据应据本批更新（**本批不改 gap.md**，只登记）。
3. **`restricted-field` 的 v2 语义待裁**：v2 拒绝它（红）但不是用 `PRES-PROJ-001` 而是 `PRES-002`。这是「码族映射」问题，不是「没拦住」；但它使「10 例逐个核对码」这一关闭判据**当前不可满足**。
4. **未跑全量 `targets.x6` / acceptance**——本批只跑 T0 层 `presentation.x6`（无需容器）。`targets.x6` 的历史耗时与 137 风险按纪律回避。
5. **`runInvalidInputNoPublish`（`runner.go:979` pin `PipelineV1`）未评估其对 B 批的影响**：换 v2 驱动后它仍走 v1；删 v1 时它同样会编译失败。属「B 批须回访的 call site」，本批只登记。
6. **`x6.frontend_projection` 是否应「切」仍未裁**：本批证明**可切且承重**，但「切 or 保留 v1」是 owner 的取舍（R56 §4.2 / PROGRESS §74.8 记为未决选择）。⚠️ 注意：若切 v2，会**同时失去 v1 golden 里 `source:` 追溯轴的断言**（该轴在 v2 无等价物，见 R56 §3 #1 附注）——本批**未量化该损失面**。

---

## 5. 锚点

- **HEAD（本报告基线，改写自 `git rev-parse HEAD`）**：`a05b7d05fff08776b616f06cafe1200484487312`（`docs(r57): record the owner ruling (v1 frozen; delete only when safe) + dispatch two batches (§79)`）。
  - ⚠️ 本会话开始时主 worktree HEAD 为 `82ea505`，期间 `a05b7d0` 由 team-lead 合入（**仅 docs**）。本报告所有代码 `文件:行号` 在 `82ea505` 与 `a05b7d0` 之间**逐字一致**（两提交间无 `*.go` 变更）。
- **隔离副本生命周期**：`git worktree add --detach HEAD /tmp/scc-r57-neg`（解析到 `a05b7d0`）→ 实验 → `git worktree remove --force /tmp/scc-r57-neg`。主 worktree 除本报告外**零写入**；兄弟会话在途的 `internal/conformance/targetlayer.go` **全程未触碰**。
- **关键 `文件:行号` 版本锚点**（@`a05b7d0`，与 `82ea505` 逐字一致）：
  - `internal/conformance/runner.go:879-890`（10 例内联表）/`:895`（循环）/`:912`（v1 `compile.LowerOnly` 驱动）/`:914`（`hasDiagnosticCode` 断言）/`:918`（`runInvalidInputNoPublish`）/`:953-988`（同，内部 `:979` pin `PipelineV1`）
  - `internal/conformance/runner.go:757/761/764`（`x6.frontend_projection` v1 驱动 + v1 golden 比对）/`:729/733/736`（`x6.backend_projection` v2 样本）/`:1279-1289`（`v2Sample.compare` 逐字节）/`:1241-1274`（`runV2Sample`）/`:1197`（`v2GoldenPresentationX6`）
  - `internal/compile/compile.go:87-101`（`Run` 的 pipeline 分派）/`:239`（`runV2`）/`:247`（target-independent）/`:303`（`presentation.LoadFromDir`）/`:307-310`（PS 诊断建构建致命 = R18 gate）/`:314`（`DeriveV2FromPS`）/`:322`（`lower.Lower`）/`:355`（`ProjectV2` 调用）/`:605`（`LowerOnly` = v1）
  - `internal/presentation/spec.go:41`（`LoadFromDir`）/`:52`（`KnownFields(true)`）/`:73`（`validateStructure`，产 `PRES-001`）/`:346`（产 `PRES-003`，v1 `Project` 独有）/`:380-383`（未知实体 `PRES-002`，v1 独有）/`:486`（`findView`）
  - `internal/presentation/spec_v2.go:49-85`（`ProjectV2`，**无 app 名比较**）/`:72-83`（遍历 pages + `findView`，**不访问无 page 的实体**）/`:183-184`（表单未知字段 `PRES-002`）
  - `internal/projection/projection.go:220`（产 `PRES-PROJ-001`，v1 `Derive` 独有）/`internal/projection/psdriven.go:85-277`（`DeriveV2FromPS`，**不产 `PRES-PROJ-001`**；`:133-136` 注释自述）
  - `internal/diagnostic/codes.go:240`（`PRES-003` 码表）/`:241`（`PRES-PROJ-001` 码表）
  - `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml`（compose/emphasis/label 覆盖/表单顺序/blocks 五类齐备）
  - `conformance/extensions/presentation.x6/{input,negative,expected}`（fixture）
  - `gap.md` GAP-013（`:826-866`）/ GAP-011（`:706-758`）/ GAP-014（`:870-918`）；`reports/R56-v1v2-parity.md` §3/§4.2/§4.3
- **探针脚本（仅副本内，未落盘主 worktree）**：`/tmp/scc-r57-neg/internal/conformance/zz_r57_probe_test.go`（已随副本移除）；`regress.sh` 由主仓库 skill 目录 `cp` 入副本、用完删。
- **纪律执行**：`SCC_CACHE=/tmp/scc-regress/r57-neg`；日志落 `/tmp/scc-regress/r57-neg/log-*/conformance.log`，只读一行摘要；未用仓库根陈旧 `./scc`；否定性/计数均用非测试命中总数（`PRES-003`/`PRES-PROJ-001` 生产者各 1 处）。
