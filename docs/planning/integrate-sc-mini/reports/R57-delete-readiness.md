# R57 只读取证：「可以放心删除 v1」的判据清单

- **批次代号**：`r57-delete-readiness`（**只读取证**；除本文件外主 worktree 零写入、零提交生产代码）
- **HEAD（自取）**：`82ea505`（`docs(r56): close the v1/v2 parity round (§78) + record the GAP-014 generated_target finding`）
- **分支**：`integrate/sc-mini`
- **工作区在途**：`M internal/conformance/targetlayer.go`（**兄弟会话，非本线产物，全程未触碰、未提交**）+ `?? .workbuddy/skills/scc-lowcost-regress.zip`
- **本批写入物**：仅本文件。
- **纪律**：优先静态分析（Read / Grep / `/usr/bin/grep -E`）；本批**未跑** `targets.x6` / acceptance（遵纪律与 137 风险）——只登记缺口；本批**未跑** `regress.sh`。
- **owner 裁定（本批前提）**：「v1 不再投入完善/修改；等到可以放心删除 v1 时再删」。⇒ 本批**只定义「可以放心删除」的判据并给账目**，⛔ **不裁决放行**。

---

## 1. 结论先行

**一句话**：**删 v1 现在卡在「v2 侧要补的断言」上，共 4 项（GAP-014 的 6 条 `generated_target`、GAP-013 的 10 条负例、GAP-011 的 `x6.frontend_projection` golden 取舍、GAP-008 的 gin T2 空洞）；其中 3 项卡 owner 语义裁决（GAP-011 / GAP-013 / GAP-008 各含一条 owner 决策），1 项（GAP-014）卡可派发工程量但含 3 条「账面全绿而闸门从未建过」的不可回滚项。** v1 侧的删除本身（D1–D4 + 附加）结构上已就绪（R55 探针 `go build` 已确证），**拦路石不在「删得掉」，而在「删完之后哪些语义会无闸门且不变红」**。

> ⛔ 本报告不裁决「是否放行」。下列每一项只给「判据 / 今日状态 / 谁能闭合」。

---

## 2. Q1 —— 「切换必需验证」的 `recordPass` 三项判定审计（**核心表**）

> 三项判定（R56 §5/§78.4）：① `skipped=0` ② **每一项都能找到 `recordPass` 的 `文件:行号`** ③ 该比较点**确实断言了它声称断言的属性**。
> ⚠️ 本表**独立回到源码**逐项核（`recordPass(` / `recordSkip(` 实际调用点），**非转述 R56**。行号锚点 = **HEAD `82ea505`**；`targetlayer.go` 因兄弟会话 `M` 在 HEAD（未漂移行号）与工作区（+30 行）不同，**本表用 HEAD 行号并注明**。

### 2.1 明细表

| # | 切换必需验证 | `recordPass` 调用点（文件:行号） | 比较点（文件:行号，比较对象） | ①  | ②  | ③  |
|---|---|---|---|---|---|---|
| **A1** | T12a T1（四套 target 的 `verify:` 静态层） | `runner.go:178`（工作区）/ HEAD `targetlayer.go:177` `recordPass(id)`；`id = t1.target_verify.<entry>.<target>.<check>`（`:170`） | `targetlayer.go:171` `runVerifyCheck(check, workDir)` → `:287` 执行 target 声明的 `verify:` 命令序列，断言**命令退出码** | ⚠️ 未实跑 | ✅ | ✅ 断言「target 自己声明的工具链命令通过」 |
| **A2** | T12a T2（行为层 `t2.behavior.*`） | HEAD `targetlayer.go:277` `recordPass(id)`（在 `runEntryScenarios` 内，`id=t2.behavior.<entry>.<scenario>`） | `:275` `session.runScenario(scenario, contract)` → 断言 HTTP 响应码/键集（`targetruntime.go:435`）/`scenario.go` | ⚠️ 未实跑 | ✅（**仅对 `scenarios:true` 条目**） | ✅ 断言「场景在 target 上真的跑通」 |
| **A3** | T12a once-ABI（`t1.once_abi.*`） | `internal/conformance/onceabi.go:83` `recordPass(fmt.Sprintf("t1.once_abi.%s", entry.ID))` | onceabi.go 内比较 entry 的 golden `conformance/goldens/targets/<id>.once-abi.json`（`targetlayer.go:76-78` 注释记声明约定） | ⚠️ 未实跑 | ✅ | ✅ 断言「once-ABI 子集与 golden 一致」 |
| **A4** | `targets.x6`（扩展整体，必需项 skipped=0） | 同 A1/A2/A3 的调用点 | 同 A1/A2/A3 | ⚠️ 未实跑 | ✅ | ⚠️ 见 **D 行**：gin 的 T2 无记录 |
| **B** | S3-0 行为矩阵（每项须有 T12a 实跑证据） | **无**（矩阵在 `reports/S3-0-decisions.md` D7 `:401-409`，是**人审文档**，Go 侧无 `recordPass`） | **无比较点**——它要求「引用 T12a 实跑产出」 | ⚠️ 未实跑 | ❌ **无** | ❌ N/A（无断言载体） |
| **C** | acceptance（PHP/Vue 生成物） | **无 Go `recordPass`**——`scripts/acceptance.sh` 用退出码 0/1/2 表达（`gap.md:103`），**不进 conformance 报告** | 脚本内 artisan test / npm build 的退出码 | ⚠️ 未跑（依赖容器） | ❌ **无**（不在 Go conformance 计数里） | ✅（脚本层断言产物可跑） |
| **D** | **`crm-gin` 的 T2** | **无**——`targets.yaml:76` `scenarios:false` ⇒ `targetlayer.go:180` `if entry.Scenarios {` 整块**不进入**，既无 `recordPass` 也无 `recordSkip` | **无**——T2 块从不执行 | 数字上 =0（**因为根本不记录**） | ❌ **无** | ❌ N/A（无断言） |
| **E1** | `presentation.x6` `x6.normalize` | `runner.go:701` | `:698` `compareYAMLFile(expected/business.ir.normalized.yaml)` | ✅ 记为 pass | ✅ | ✅ |
| **E2** | `x6.expand` | `runner.go:710` | `:707` `compareYAMLFile(expected/capability.ir.yaml)` | ✅ | ✅ | ✅ |
| **E3** | `x6.backend_projection` | `runner.go:736` | `:733` `backendSample.compare("backend.ir.v2.yaml")`（v2 golden） | ✅ | ✅ | ✅ 断言 v2 后端 IR 字节一致（含 field-security 裁剪） |
| **E4** | `x6.frontend_projection` | `runner.go:764` | `:761` `compareYAMLFile(expected/frontend.ir.yaml, frontend)`，`frontend` 来自 `:757` `compile.LowerOnly`（**v1**） | ✅ | ✅ | ⚠️ **断言的是 v1 产物**；删 v1 后 `:757` 断链 ⇒ **变红**（非 skip） |
| **E5** | `x6.data_projection` | `runner.go:795` | `:792` `backendSample.compare("data.projection.yaml")`（v2 golden，`views: []`） | ✅ | ✅ | ⚠️ 断言 v2 **基线**形状，非 v1 的 PS 授予并集（GAP-012 语义分叉，注释 `:766-795` 自陈） |
| **E6** | `x6.diagnostics` | `runner.go:800` | `:797` `compareDiagnosticsFile(expected/diagnostics.json)` | ✅ | ✅ | ✅ |
| **E7** | `x6.determinism` | `runner.go:805` | `:802` `runDeterminism(inputDir, ...)` | ✅ | ✅ | ✅ |
| **E8** | `x6.negative_patch.*`（manifest 驱动） | `negativepatch.go:889`（`RunNegativePatchCases`），经 `runner.go:811-818` 以前缀 `x6.negative_patch` | `runNegativePatchCase` 内：断言 `expect_codes` 出现 + `expect_no_publish` | ✅ | ✅ | ✅ |
| **E9** | `x6.positive_patch.*`（manifest 驱动） | `negativepatch.go:219`（`RunPositivePatchCases`），经 `runner.go:823-830` | `runPositivePatchCase` 内：`expect_codes`/`absent_codes`/`expect_*` 形状断言 | ✅ | ✅ | ✅ |
| **F** | **`x6.negative.*` ×10**（Go 内联表） | `runner.go:923` `recordPass("x6.negative."+tc.name)`（循环 `:895`，10 条表 `:879-890`） | `:914` `lowerErr==nil \|\| !hasDiagnosticCode(...)`（期望 `PRES-001/002/003/PRES-PROJ-001`）；`:918` `runInvalidInputNoPublish` | ✅ 今日 0 skip | ✅ | ⚠️ 断言对象是 `:912` `compile.LowerOnly`（**v1 路径**）⇒ 删 v1 后**变红** |
| **G** | **6 条 `generated_target`**（`presentation.compose_column`/`emphasis`/`form_order`/`form_groups`/`data_projection.derived`/`backend_crop`） | **无**——`manifest.yaml:25/33/39/43/49/56` 的 `type: generated_target` **不被任何 Go 消费者处理**：`loadPositivePatchCases:236` 只筛 `positive_patch`，`RunNegativePatchCases` 只筛 `negative_patch`（`negativepatch.go`），`testTypeGeneratedTarget`（`negativepatch.go:25`）**全仓仅定义、零使用** | **无比较点** | 数字上 =0（**因为根本不记录**） | ❌ **无** | ❌ N/A（**闸门从未建过**） |

### 2.2 汇总

- **②（有 `recordPass`）为「无」的项**：**B（S3-0 矩阵）、C（acceptance 不在 Go 计数）、D（`crm-gin` T2）、G（6 条 `generated_target`）**——共 **4 处**。
- **「数字上满足 skipped=0 但断言不存在」的项**：**D 与 G**（两处同型，「绿而空」）。B/C 是「不在该计数体系内」，性质不同。
- **「删 v1 后变红」的项**：**E4（`x6.frontend_projection`）与 F（`x6.negative.*`×10）**。变红是正确信号，但**不是 skipped=0 意义上的闭合**。
- **③（比较点真的断言声称属性）存疑的项**：**E4**（断言对象是 v1 产物）、**E5**（断言的是 v2 基线而非 v1 PS 并集）——两项今日的绿**不能**被读作「v2 复现了 v1 语义」。
- ✅ 完全通过三项（在「今日实跑成立」前提下）的项：**E1/E2/E3/E6/E7/E8/E9** 与 **A1/A3**。A2/A4 的 T2 部分受 **D** 拖累。

> **核心结论（本批独立复验，非转述 R56）**：`skipped=0` 只统计**被显式 `recordSkip` 的检查**。**D 与 G 对该指标贡献恒为 0** ⇒ 它们「满足 skipped=0」而**断言根本不存在**。**`skipped=0` 是必要非充分条件**——**且仅凭它无法区分「全部执行且通过」与「部分从未执行」**。

---

## 3. Q2 —— GAP-014 的 4 个处置方案 + 代价表（⛔ 不裁）

**对象**：`conformance/extensions/presentation.x6/manifest.yaml:25/33/39/43/49/56` 的 6 条 `type: generated_target` + `status: pass`。
**今日事实（本批两手段复验）**：`testTypeGeneratedTarget` 仅 `internal/conformance/negativepatch.go:25` 定义、全仓零使用；6 个 id 中 **5 个在 `*.go` 零命中**，仅 `presentation.compose_column` 命中 1 处（`negativepatch_test.go:391`，manifest 加载器**夹具字符串**，非断言）。
**6 条对应的 v2 golden 今日实况**（`internal/compile/testdata/v2ir/conformance-presentation-x6/`）：
- `frontend.ir.v2.yaml`：`emphasis: secondary`(:18) / `type: compose`(:24)+`emphasis: primary`(:25)+`format`(:26)+`parts`(:27-29)+`cell_expr`(:30) / `fields:` 声明序(:37-46) / `blocks`(:48,:72) ⇒ **compose / emphasis / form_order / form_groups 四类语义已在 v2 golden 内**。
- `data.projection.yaml`：`list_keys`(:4)/`get_keys`(:10)/`auth_trimmed: [ssn]`(:16-17)/顶层 `views: []`(:42) ⇒ **backend_crop 已在 golden 内**；**`data_projection.derived` 是基线形状 + 空 views（分叉）**。

| 方案 | 具体做法 | 可补条数 / 依赖 | 代价 | 风险 | 可回滚性 |
|---|---|---|---|---|---|
| **① 补具名断言** | 在 `runPresentationX6` 或 `TestV2IRGolden` 里对这 6 个 id 各加一条**具名 `recordPass`**，比较点指向已存在的 v2 golden | **compose_column / emphasis / form_order / form_groups / backend_crop 五条可补**（golden 已含对应语义）；**`data_projection.derived` 不可直接补**（golden 是分叉的基线形状，补它 = 断言一个 owner 尚未定的语义） | **小—中**：5 条为「加断言 + 指向已有 golden」，无新载体、无 golden 变更；`data_projection.derived` 需先解 GAP-012 的 golden 语义（卡 owner）；另需**决定放在 Go 单测还是 conformance `recordPass`**（后者会**移动 conformance 计数**，下游会读成回归——见 `runner.go:176-179` 同类忌讳） | ⚠️ 若把 `data_projection.derived` 硬指向基线 golden，会把「闸门从未建过」升级为「闸门建错语义」——**比现状更坏** | ✅ 加断言可 `git revert`；⚠️ 若改 golden 则不可逆（需快照） |
| **② 降级 `status`** | 把 6 条 `status: pass` 改成 `pending`/`declared`/`n/a` 等 | 无 | **小**（纯 YAML 文本） | ⚠️ **先核 `status` 有无机器消费者**：`manifestTest.Status`（`negativepatch.go:45` `Status string \`yaml:"status"\``）**全仓无读取点**——手段 a：`/usr/bin/grep -rnE '\.Status\b' internal/` 无 `manifestTest` 读取者（命中的 `targetruntime.go:435`/`scenario.go:124`/`diagnostic` 均无关）；手段 b：`yaml:"status"` 仅 `negativepatch.go:45` 一处。⇒ **改 `status` 对任何消费者零影响**（纯文档），**降级它不会让账目变诚实**（无机器读它） | ✅ 纯文本可回滚 |
| **③ 显式 `excluded:`** | 把这 6 个 id 写进 `manifest.yaml` 的 `excluded:` | 0（**无实际排除效果**） | **小**（纯 YAML），**但收益为 0** | ⚠️ **先核该键是否被解析**——手段 a：`extensionManifest`（`negativepatch.go:138-141`）**只声明 `Extension`/`Tests` 两字段**，无 `Excluded`；手段 b：全树 **无 `yaml:"excluded"` 结构体标签**（grep 全仓 → `excluded:` 仅出现在 manifest **数据值** `manifest.yaml:424` `excluded: []` 及各 sample 配置，**无 Go 结构体标签**）。⇒ **写进去是死 YAML**，只会被下个维护者读成「已登记的显式豁免」；**且**这 6 条是 `type: generated_target`，两个加载器按类型过滤**本就不处理**，即便 `excluded:` 生效也不改变它们 | ✅ 纯文本可回滚（但**制造误解**风险） |
| **④ 保留现状 + 只修 stale 注释** | 修 `manifest.yaml:20-23` 的逐字声称「the runner asserts them against goldens it compiles itself」（**今日为假**——无任何 Go 消费者把 `generated_target` 映射到 golden） | 0 | **最小**（一段注释） | ⚠️ **账目仍是「闸门消失而 manifest 全绿」**——只把陈述改正确，**不闭合缺口**；后续维护者若只读 manifest 仍会误以为有断言 | ✅ 纯文本可回滚 |

> ⛔ 本批**不推荐排序、不裁决**。以上仅给代价 / 风险 / 可回滚性。
> **⚠️ 跨方案事实**：方案②③④都**不改变**「6 条 `generated_target` 无 Go 消费者」这一事实；**只有方案①真正让闸门存在**。而 `data_projection.derived` 一条的语义取舍**属 owner**（GAP-012），方案①无法单方闭合它。

---

## 4. Q3 —— 「可以放心删除 v1」的完整判据 checklist（本轮主交付）

> 来源合并：R55 §B-1/B-2/B-3 · R56 §78.4 三项判定 · `r57-neg-v2-probe`（并行批，**未完成 ⇒ 标「待回填」**）· GAP-008/011/013/014 各自关闭判据 · `targets.x6`/acceptance 今日实跑缺口 · `render/pipeline` 与 `templates` 的「未逐条比对」· `baselines/` 零消费者 · `ps:interaction`/`ps:overlay`。
> **三类**：`v1 侧要删的` / `v2 侧要补的` / `两边都欠的（不构成删 v1 的拦路石）`。
> 「谁能闭合」= `owner 裁决` / `可派发工程量` / `已闭合`。

### 4.1 第一类：v1 侧要删的（结构就绪性）

| # | 项 | 判据（可执行命令 / 断言） | 今日状态 | 谁能闭合 |
|---|---|---|---|---|
| V1 | D1 `internal/render/pipeline/`（22 文件） | `git rm` 后 `go build ./...` exit 0（断点仅 `compile.go:23`，v1 路径） | ✅ 探针已证（R55 §Q2，`D1_EXIT=1` 断点全在 v1） | **可派发工程量**（B 批） |
| V2 | D2 `internal/pass/` **8 文件**（`lower.go`/`documentflow_lower.go`/`field_expand.go`/`multicompany_lower.go` + 4 `_test.go`） | 同上；**⛔ 用 R45/R48 的 8 文件清单，非 `S3d-cutover-plan.md §3.1` 的 24 文件**（后者会破 v2，见 R55 §Q2 探针 `PASSALL_EXIT=1`） | ✅ 探针已证 | **可派发工程量**（B 批）；⚠️ **先修正计划 §3.1 的错误清单** |
| V3 | D3 `internal/tir/`（`types.go`） | `go build`；首断点 `pass/documentflow_lower.go:8` | ✅ 探针已证（级联） | **可派发工程量** |
| V4 | D4 v1 模板 4 目录（319 文件） | `rm -rf templates/{laravel,laravel-cap,vue,vue-cap}` 后 `go build` = **0 输出** | ✅ 探针已证（`D4_EXIT=0`） | **可派发工程量** |
| V5 | `internal/render/registry.go` + `registry_test.go`（v1 `Renderer`，import tir） | 删 D1/D3 后随之悬空；`go build` | ✅ 结构上已定（R55 §B-1） | **可派发工程量** |
| V6 | `internal/conformance/closedset.go` 的 v1 入口 `CheckClosedSetCoverage` + `closedset_test.go` | 删 v1 入口；v2 入口 `closedset.go:53` 的机制级负例**已移植**（`closedset_v2_mechanism_test.go:38/67/93/115`） | ✅ **已闭合**（R55 §Q1 #1，`47e5d25` 为 HEAD 祖先） | **已闭合** |
| V7 | `internal/pass/naming.go` 内的 v1-only 包装符号 | 删 D2 后 `ToSnake`/`ResourcePath` 变死、`Pluralize`/`Ensure` 本就零消费（**见 Q4**） | ⚠️ **未处置**（8 文件清单不覆盖） | **可派发工程量**（小：四行删除） |
| V8 | B-2 引用点修复（`compile.go`/`presentation/spec.go`/`cmd/scc/main.go`/`runner.go`/`negativepatch.go`…） | `go build` + `go vet` exit 0、无悬空 import；⚠️ `cmd/scc/analytics.go:15` 用**共享** `BuildInputContract`，**无需改**（计划 §3.2 误诊） | ⚠️ 结构已定，未有今日实端 | **可派发工程量** |
| V9 | B-3 验收：删前快照 vs 删后 v2 产物**逐字节一致** | `diff -r`（`S3d-cutover-plan.md` §4.3）；`go test -count=1 ./...` 无新增失败（对照 S0 测试名清单） | ⚠️ **未跑** | **可派发工程量**（B 批动手时）；⚠️ 需先做 §4.2 快照 |

### 4.2 第二类：v2 侧要补的（**真正的拦路石**）

| # | 项 | 判据（可执行命令 / 断言） | 今日状态 | 谁能闭合 |
|---|---|---|---|---|
| W1 | **GAP-014** 6 条 `generated_target` | 存在一个**已合入**的批次，其 golden 可检出 compose 与 emphasis，且**有具名 `recordPass`**；且**先于** B 批删 v1 完成 | 🔴 **open**（Q1 §2.1 G 行：无 `recordPass`、闸门从未建过） | **可派发工程量（5 条）+ owner（`data_projection.derived` 的 golden 语义，GAP-012）** |
| W2 | **GAP-013** 10 个 `x6.negative.*` | 10 例在 v2 下**重新变红**（码逐个核对），或 `excluded:` **已被证明生效**（判据：填一个已知应排除的 id，计数确实变化） | 🔴 **open**（Q1 §2.1 F 行：今日 0 skip，删 v1 后**变红**） | **owner 裁决（二选一）+ 可派发工程量**（接入 v2 PS 载入 / 或先让 `extensionManifest` 真解析 `excluded:`） |
| W3 | **GAP-011** `x6.frontend_projection` 切 v2 golden | 切到 v2 golden，且该 golden 可检出 compose/emphasis/label 覆盖/表单顺序/blocks **全部 5 类**；`internal/lower` 的 PS pending 相应减少 + `capabilities_probe_test.go` 精确集合同步 | ⚠️ **「载体缺失」半已闭合**（切片 A–D，5 类语义已到 v2 IR，被 `TestV2IRGolden` 比较）；**「golden 取舍」半卡 owner**（`runner.go:738-756` 明写「留 v1 是选哪个 golden 的未决选择」） | **owner 裁决**（选哪个 golden）+ **可派发工程量**（切断言） |
| W4 | **GAP-008** `crm-gin` T2 空洞 | `targets.yaml:76` `scenarios:false` 翻 `true`，且 gin 的 reset 被运行中进程观察 + `metrics.yaml`/`export.yaml` 有 gin 造数步骤（三步，见 `gap.md:598-604`） | 🔴 **open**（Q1 §2.1 D 行） | **owner 裁决**（是否把「`required:true` 但 T2 永不执行」作为已接受登记）+ **可派发工程量**（gin reset/seed） |
| W5 | **GAP-012** `x6.data_projection` 断言名实一致 | 断言名字与内容一致（若确认基线为正确语义，则改名或把「基线」写进断言契约） | ⚠️ owner 已裁「L2 取 PS 授予并集」且 `DeriveV2FromPS` 已接线，但 **x6 golden 仍为基线 + `views: []`** ⇒ **注释与 golden 张力未实跑核对** | **owner 裁决**（golden 语义）+ 实跑核对 |
| W6 | `render/pipeline` vs `render/v2` 的**逐条渲染分支比对** | 未做——本批**未做**；判据 = 一份逐分支对照报告 | ⚠️ **未逐条比对**（R56 §2.3 明确声明） | **可派发工程量**（大） |
| W7 | 4 套 v1 target vs 5 套 v2 target 的**词条/能力逐条比对** | 未做；已知反例：**migration 关键词索引**（`templates/laravel-cap` 有、v2 缺；`PROGRESS.md:63`「⏳ 待派发」） | ⚠️ **未逐条比对** + 一条已知缺口 | **可派发工程量**（migration 索引）+ 逐条比对（大） |
| W8 | `r57-neg-v2-probe` 并行批结论 | ⛔ **待回填**（该批在 `/tmp` 隔离副本做 conformance 探针，**本批完成时未收其结论**） | ⏳ **并行批产出，待回填** | **并行批** |

### 4.3 第三类：两边都欠的（**不构成删 v1 的拦路石**）

| # | 项 | 判据 | 今日状态 | 谁能闭合 |
|---|---|---|---|---|
| X1 | `ps:interaction` / `ps:overlay` | 是否纳入「切换必需」 | ⚠️ **未裁决**（`PROGRESS.md:36`/`:875`；`lower.go:258-261` 仅 append 这两项） | **owner 裁决**（但**不阻断**——它们是「新增能力 pending」） |
| X2 | `baselines/`（D5，v1 手写基线） | 是否随 v1 删除 | ⚠️ 今日**零 Go/脚本消费者**（唯一引用是 `shared/acceptance/led-erp-otc.yaml:92` 一句注释）；R44 §5 决策 3 称其「v1 参照物」**今日无机器消费证据** | **owner 裁决**（删则丧失双轨对照；留则与目标部分冲突） |
| X3 | `targets.x6` / acceptance **今日实跑证据** | R55 §Q1 #3/#5 的「今日」实跑 | ⚠️ **未跑**（本批遵纪律未跑）；最近有档 `7a9b00a`（2026-10-13，0 skipped），**距 HEAD 多个提交、切片 A–D 已改 v2 前端投影 ⇒ 当时绿 ≠ 今日绿** | **可派发工程量**（~1h18m + 容器） |
| X4 | `KERN-023/024/025` 号位 drift 残留 | `code-mapping.md:79` 三行待 owner 定调 | ⚠️ **未处置**（R44 §1.3；**与 S3d 无因果**） | **owner 裁决**（0 代码） |
| X5 | R55 §Q1 六前置门 | #1/#6 已闭合；#2（gin T2 裁决）/ #3/#5（实跑）/ #4（S3b 缺口 + 豁免） | ⚠️ **已闭合 2 / 仍未闭合 4**（R55 结论，本批复核未变） | 混合（见 W4/X3 + owner） |
| X6 | §60.4 four `duration` 缺口（analytics） | 与 S3d 无因果 | ⚠️ open | 可派发 / 不阻断 |

---

## 5. Q4 —— `internal/pass` 的 18 个共享文件孤儿复核

**问题**（R55 §77.4 #5）：8 文件清单只保证「构建不断」，**不保证「v1 全清」**（Go 不报包内无引用）。
**方法**：对 18 个共享文件（26 − 8 删除 = 18）逐文件找**导出符号的外部消费者**，并判该消费者是否只在 v1 路径（`runPasses`/`compile.LowerOnly`/被删的 D2 文件）。
**两种独立手段**：手段 A = 导出符号消费者搜索（`pass.<Sym>` 全仓）；手段 B = 无导出符号的文件改追**包内私有函数的调用点**。

### 5.1 18 个共享文件清单与判定

| # | 文件 | 导出符号 | 外部/内部消费者（`文件:行号`） | 消费者是否 v1-only | 判定 |
|---|---|---|---|---|---|
| 1 | `actions.go` | 无（私有 `checkActionReferences:70`/`derivedActionKinds:39`） | `checkActionReferences` ← `expand.go:90`（**共享**）；`derivedActionKinds` ← `actions.go:82`（同文件） | 否（经 `ExpandPass`→`Check`→`runV2`） | ✅ 保留 |
| 2 | `bridge_bir.go` | 无（`integerStored:23`/`lineFieldMap:35`/`findField:63`） | `integerStored` ← `input_contract.go:90`（**共享**）；`lineFieldMap`/`findField` ← `documentflow_contract.go:50/57`（**共享**） | 否 | ✅ 保留 |
| 3 | `contract.go` | `DeriveActionContracts:67` | `expand.go:98`（**共享**） | 否 | ✅ 保留 |
| 4 | `documentflow_contract.go` | 无（`documentFlowMappings:14`） | `input_contract.go:62`（**共享**，`BuildInputContract` 在 `runV2`） | 否 | ✅ 保留 |
| 5 | `expand.go` | `ExpandPass:15` | `compile.go:562`（`Check`，v2 也走） | 否 | ✅ 保留 |
| 6 | `input_contract.go` | `BuildInputContract:24` | `compile.go:266`（**`runV2` 内**）+ analytics/conformance 多处 | 否 | ✅ 保留 |
| 7 | `naming.go` | `ToSnake:16`・`Pluralize:19`・`TableName:22`・`FKName:25`・`ResourcePath:28`・`Ensure:31` | 见 §5.2 | **部分 v1-only** | ⚠️ **部分孤儿** |
| 8 | `normalize.go` | `Enrichment:6`(+方法)，`NormalizePass:44` | `NormalizePass` ← `compile.go:597`（`Normalize`，v2 也走）+ `runner.go:140` | 否 | ✅ 保留 |
| 9 | `relation.go` | `RelationPass:13`，且**内部消费** `TableName`/`FKName` | `compile.go:556`（`Check`，v2 也走） | 否 | ✅ 保留 |
| 10 | `reporting.go` | 无（`checkReportingRanges:22`） | `expand.go:105`（**共享**） | 否 | ✅ 保留 |
| 11 | `service.go` | 无（`projectServices:19`） | `expand.go:29`（**共享**） | 否 | ✅ 保留 |
| 12-18 | 7 个 `_test.go`（`actions_test`/`contract_test`/`documentflow_contract_test`/`expand_composition_test`/`expand_test`/`input_contract_composite_test`/`normalize_test`） | — | 测试共享符号，随保留文件有效 | 否 | ✅ 保留 |

### 5.2 `internal/pass/naming.go` —— 唯一的孤儿面（细节）

`naming.go` 是**共享文件**（**不在** 8 文件删除清单），但含 6 个薄包装函数，其中 **4 个只被 v1 消费或根本无消费者**：

| 符号 | 定义 | 全部消费者 | 判定 |
|---|---|---|---|
| `ToSnake` | `naming.go:16` | **仅** `documentflow_lower.go:255,275`（**D2 删除文件**） | 🔴 删 v1 后**变孤儿** |
| `ResourcePath` | `naming.go:28` | **仅** `lower.go:254`（**D2 删除文件**） | 🔴 删 v1 后**变孤儿** |
| `Pluralize` | `naming.go:19` | **零**（全仓无调用；真实实现在 `internal/naming/naming.go:37`） | 🔴 **今日已死** |
| `Ensure` | `naming.go:31` | **零**（全仓无调用） | 🔴 **今日已死** |
| `TableName` | `naming.go:22` | `relation.go:24`・`normalize.go:35,40`（**均共享文件**） | ✅ 保留 |
| `FKName` | `naming.go:25` | `relation.go:29,63,88`（**共享文件**） | ✅ 保留 |

**手段 B（私有函数复核）**：其余 5 个「无导出符号」文件（`actions`/`bridge_bir`/`documentflow_contract`/`reporting`/`service`）的私有函数**均有至少一个共享路径调用点**（`expand.go`/`input_contract.go`），**无整文件孤儿**。

> **Q4 结论**：
> - **整文件孤儿：0 个**（18 个共享文件无一整体只被 v1 消费）。两种独立手段（A：导出符号消费者；B：私有函数调用点）**结论一致**。
> - **孤儿符号：4 个**，全部在 `internal/pass/naming.go`（`ToSnake`、`ResourcePath` 删 v1 后变死；`Pluralize`、`Ensure` 今日已死）。⇒ **R55 §77.4 #5 的担忧成立**：8 文件清单**不保证 v1 全清**，`naming.go` 会有残留死代码（Go 不报包内无引用，且 `go vet` 亦不报）。
> - ⚠️ **命中总数**：手段 A 对 10 个非测试共享文件的导出符号（共 11 个：`DeriveActionContracts`/`ExpandPass`/`BuildInputContract`/`ToSnake`/`Pluralize`/`TableName`/`FKName`/`ResourcePath`/`Ensure`/`NormalizePass`/`RelationPass`）逐符号搜索；`pass.*` 外部消费者命中 **12 处**（`BuildInputContract`×9、`NormalizePass`×2、`RelationPass`×1、`ExpandPass`×1）。**未做 `head`/`-m` 截断**（遵纪律）。

---

## 6. 未完成 / 不可判定项（如实声明，⛔ 不得写成已达成）

1. **Q1 的 ①`skipped=0` 与多数 ③ 判定为静态结论**：本批**未跑** `targets.x6`/acceptance（遵纪律）。⇒ 凡标「⚠️ 未实跑」的项，其「今日绿」**无本批实跑背书**；「最近有档」的绿（`7a9b00a`）**不构成今日的绿**（其间切片 A–D 改了 v2 前端投影）。
2. **Q2 方案①的 `data_projection.derived` 语义未定**：其可补性依赖 GAP-012 的 golden 语义裁决（卡 owner）；本批**不裁**。
3. **Q4 未穷举 `internal/pass` 之外的 v1 残留**：本批只核 `internal/pass`（R55 §77.4 #5 的范围）；`internal/render`/`internal/conformance` 等处的同类「包内无引用」未系统清扫。
4. **`r57-neg-v2-probe` 并行批结论未回填**（Q3 W8）——该批若产出对「v2 侧要补的」判据有修正，须回填本节。
5. **`internal/conformance/targetlayer.go` 兄弟会话在途改动**：本批只读其 HEAD 与工作区差异（+30 行，`if entry.Scenarios` 由 `:180`→`:181`），**未触碰、未提交、未评估**其对 Q1 A/D 行的影响。
6. **W6/W7（渲染分支逐条比对 / target 词条逐条比对）未做**——R56 已明确声明「未逐条比对」，本批复核**未推翻**该声明，**不作能力等价外推**。
7. **`baselines/` 完整引用面未穷举**（只得「今日零 Go/脚本消费者」）。

---

## 7. 锚点

- **HEAD（本报告撰写基线）**：`82ea505`（`docs(r56): close the v1/v2 parity round (§78) + record the GAP-014 generated_target finding`）。
- **关键 `文件:行号` 版本锚点表**（均 @`82ea505`；`targetlayer.go` 另注工作区）：
  - **Q1 核心调用点**：`internal/conformance/runner.go:178/277`（工作区，= HEAD targetlayer.go `:177`/`:277`）· `onceabi.go:83` · `runner.go:701/710/736/764/795/800/805/923` · `negativepatch.go:219/889` · `runner.go:912/914/918`
  - **`if entry.Scenarios`**：HEAD `internal/conformance/targetlayer.go:180`；工作区 `:181`（兄弟会话 +30 行）
  - **GAP-014 事实**：`negativepatch.go:25`（`testTypeGeneratedTarget` 仅定义）·`:45`（`Status` 字段，无读取者）·`:138-141`（`extensionManifest` 只 `Extension`/`Tests`）·`:236`（只筛 `positive_patch`）· `negativepatch_test.go:391`（`presentation.compose_column` 夹具）
  - **`presentation.x6/manifest.yaml`**：`:20-23`（stale 注释）·`:25/33/39/43/49/56`（6 条 `generated_target`）·`:424`（`excluded: []`）
  - **x6 v2 golden**：`internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml:18/24-30/37-46/48/72` · `data.projection.yaml:4/10/16-17/42`
  - **Q1 E/F 比较点**：`runner.go:698/707/733/761/792/797/802`
  - **Q4**：`internal/pass/naming.go:16/19/22/25/28/31` · `documentflow_lower.go:255,275` · `lower.go:254` · `relation.go:24,29,63,88` · `normalize.go:35,40` · `expand.go:29/90/98/105` · `input_contract.go:62/90` · `contract.go:67`
  - **GAP 登记**：`gap.md:550`（GAP-008）·`:706`（GAP-011）·`:826`（GAP-013）·`:870`（GAP-014）
  - **判据来源**：`00-decisions.md:215/224` · `S3d-cutover-plan.md:114-206/273-282` · `conformance/targets.yaml:23/27/76/78/93/95`
  - **引用报告**：`reports/R56-v1v2-parity.md` §3/§4/§5 · `reports/R55-delete-prec.md` §Q1/§Q2/§B-1/§B-2/§B-3 · `reports/R44-s3d-gate-dossier.md` §2.2/§5
- **对照实验生命周期**：本批**无隔离副本**（纯静态阅读 + 只读 `git show`/`git grep`/`grep` 工具）；主 worktree **零破坏性操作**；`targetlayer.go` 全程未触碰。
- **本批写入物**：本文件（`docs/planning/integrate-sc-mini/reports/R57-delete-readiness.md`）——唯一。
