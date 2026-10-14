# R38 · O2 只读取证：`reporting.x6` 的期望产物通道

- **仓库**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- **分支 / HEAD**：`integrate/sc-mini` / `70dea68f0e459eee107417ea9e4fec1e564da66a`
- **修订记录**：v2 — 按 lead 指令标注仓库归属（2026-10-13）
- **性质**：🔴 只读取证。本报告是本次任务**唯一新增文件**；未改动任何源码 / 语料 / golden / 既有文档，未 `git add` / `git commit`，未跑测试、未重建二进制。
- **锚点方法**：所有 `文件:行号` 均取自 `HEAD` 对象（`git show HEAD:<file>` / `git grep HEAD` / `git ls-tree HEAD`），不取工作区行号。取证期间 `git status --short` 全程只有一条未跟踪文件 `.workbuddy/skills/scc-lowcost-regress.zip`，无在途改动。
- **工具约束**：本机 `grep` 为 toybox shim（BRE 不支持 `\|`、假阴性），本报告一律用 `git grep`（ripgrep 语义）/ `/usr/bin/grep -E`。
- **仓库归属标注（v2 新增纪律）**：本报告出现的每个路径均标注所属仓库；凡**未**标注者一律为**本仓**（`integrate-sc-mini`）。标注为 **sc-mini 侧**者指 `/Users/edo/Projects/sc-mini`。

---

## 0. 结论速览（先给裁决）

| 问 | 结论 |
|---|---|
| **Q1** | ⛔「只有 `expect_codes`/`absent_codes` 负例断言」**不成立**。除负例外，`reporting.x6/manifest.yaml` 里还有 **2 条 `positive_patch`**，它们比对的是**编译产出的 backend artifact 的文本**（`expect_backend_artifact_contains` / `absent_backend_artifact_contains`），消费点是 `runner.go:649-654` → `negativepatch.go:287/391`。**不存在** `reporting.x6/expected/**`，也没有任何代码读它。 |
| **Q2** | `pattern/reporting.go:115` 的 `temporalFieldTypes` **可达**，且其「时态为正」臂**已在单测层被执行**（`internal/pattern/reporting_test.go:26/58/68/94`）。`PROGRESS.md:2210-2212` 登记的「本仓不可达」**在 HEAD 已被证伪**——BIR 0.5 已能声明 `date`/`datetime`（RFC-0023 已落地）。但**从 `reporting.x6` 的语料出发**（input 为 BIR 0.2、无时态字段），该时态正臂**不被触发**；负臂被 `rpt.008` 触发。 |
| **Q3** | 候选①（新建 `reporting.x6/expected/**`）**错误**：无任何消费者（analytics 的 `expected/` 是被一个**专属 runner** `analytics_artifacts.go:73` 读的，reporting 轨没有对应 runner）。候选③（本就无正例通道）**错误**：正例通道存在。正确落点家族 = **`conformance/extensions/reporting.x6/manifest.yaml` 的 `positive_patch` 条目**，消费者 = `runner.go:649-654` → `negativepatch.go:287/391 assertBackendArtifact`（读 `<out>/backend` 下的 `*.php/.go/.sql` 文本）。 |
| **给 owner 一句话** | `O2` 是**可派发的语料批次**（正例通道已存在且接线），**不是结构问题**；唯一前置是 `reporting.x6/input` 目前是 BIR **0.2**，声明时态字段须先升到 **0.5**（属语料改动）。 |

> ⚠️ **更正记录**：#1 / #3 更正 lead 简报前提（与 HEAD 不符）；#2 更正**本报告 v1 自身的举证错误**（按仓库归属重列）。
> 1. `reporting.x6/manifest.yaml:104-113` **不止一条负例**——整份 manifest 共 **29 条**（27 条 `negative_patch` + 2 条 `positive_patch`），104-116 只是其中 `rpt.008` 这一条。
> 2. 「全仓 `type: date` 真声明只有 2 处」——**口径需澄清，且我 v1 的举证有误**（v2 已按仓库归属重列）：
>    - **本仓**（`integrate-sc-mini`）真正的 **BIR 语料级**时态字段声明**只有 1 处**：`conformance/extensions/analytics.x6/input/business.ir.yaml:52`（`visited_on, type: date`）；同文件 `:31` 是**注释**，其正文 `examples/mini-crm/business.ir.yaml:155-158` 是 **sc-mini 侧**路径。
>    - **本仓** 另有两类命中，但**不是 BIR 字段声明**：单测 fixture `internal/bir/field_types_test.go:77/78/126/127/128/175/176`（+ 注释 `:94`）；pattern 注册表 `patterns/registry/sequence.yaml:164/168/172/176`（sequence **mask token 的类型标签**，属模式私有词汇，非 BIR 字段）。
>    - `examples/mini-crm/business.ir.yaml:157/189`、`examples/agent-analytics/business.ir.yaml:96/148`、`examples/layout-showcase/business.ir.yaml:87` **全部是 sc-mini 侧**（`/Users/edo/Projects/sc-mini/examples/`）。本仓 `examples/` 顶层只有 `crm`、`led-erp-full`、`led-erp`、`lookup-demo`、`procurement`、`quote-to-cash`，**无这三个目录**；它们在本仓仅以**转述文本**形式出现在 `docs/planning/integrate-sc-mini/reports/R27-temporal-scope.md:323-327` 的引用块与 `analytics.x6/input/business.ir.yaml:31` 的注释里。（v1 误把该文档的转述行当成了本仓 `git grep` 命中。）
>    - ⇒ **O2 的论证只依赖本仓**：`analytics.x6:52`（唯一的语料级时态字段）＋ `internal/bir/field_types_test.go` 的 fixture；sc-mini 路径对 O2 结论**无贡献**，仅保留作对照。
> 3. `temporalFieldTypes` 的「不可达」登记在 `PROGRESS.md` 的**真实行号是 2210-2212**（`N2` 复述在 `:2238`），不是 2235。

---

## Q1 · `reporting.x6` 的判据今天落在哪？

### Q1-答

执行 `scc conformance --extension reporting.x6` 时，**除 manifest 的 `expect_codes`/`absent_codes`（负例诊断）之外，还有一条正例判据**：

- 比对对象：**编译产出的 backend artifact 的文本**（生成出来的 `*.php` / `*.go` / `*.sql` 文件）；
- 判据字段：`manifest.yaml` 中 `positive_patch` 条目上的 `expect_backend_artifact_contains` 与 `absent_backend_artifact_contains`；
- 读它的代码：`internal/conformance/runner.go:649-654` → `internal/conformance/negativepatch.go:287`（`runPositivePatchCase`）→ `:329-334`（v2 分支）→ `:391`（`assertBackendArtifact`）。

**它不读任何 `expected/` 目录**；`reporting.x6` 也**没有** `expected/` 目录（§3 M1/M2）。

### Q1-证据（调度与实现）

`internal/conformance/runner.go:238-242`（`reporting.x6` 的调度入口）：

```
238	if requestedExtensions["reporting.x6"] {
239		if err := runReportingX6(opts, recordPass); err != nil {
```

`internal/conformance/runner.go:636-655`（`runReportingX6`，**负例 + 正例两半**）：

```
636 func runReportingX6(opts Options, recordPass func(string)) error {
637 	root := filepath.Join(opts.SuiteDir, "extensions", "reporting.x6")
638 	if err := RunNegativePatchCases(
639 		filepath.Join(root, "manifest.yaml"),
640 		opts.TemplatesDir,
641 		"reporting.x6.negative_patch",
642 		recordPass,
643 	); err != nil {
644 		return err
645 	}
646 	// The positive half (S7c follow-up). The negative half asserts the
647 	// pattern's diagnostics; these assert the artifact the compile emitted,
648 	// which is the only place the JOIN-shape defect is visible at all.
649 	return RunPositivePatchCases(
650 		filepath.Join(root, "manifest.yaml"),
651 		opts.TemplatesDir,
652 		"reporting.x6.positive_patch",
653 		recordPass,
654 	)
655 }
```

`internal/conformance/negativepatch.go:204-222`（正例 runner 的入口）与 `:287-334`（执行；v2 分支走 artifact）：

```
209 func RunPositivePatchCases(manifestPath, templatesDir, checkPrefix string, recordPass func(string)) error {
...
287 func runPositivePatchCase(tc positivePatchCase, templatesDir string) error {
...
326 	// The v2 pipeline lowers into its own carriers and renders real files; the
327 	// v1 shape assertions below read carriers it never populates, so a v2 case
328 	// asserts on the artifact it produced instead.
329 	if tc.pipeline == compile.PipelineV2 {
330 		if result == nil || result.BackendV2 == nil {
331 			return fmt.Errorf("positive case produced no v2 Backend IR")
332 		}
333 		return assertBackendArtifact(tc, filepath.Join(outputDir, "backend"))
334 	}
```

`internal/conformance/negativepatch.go:370-374` + `:391-445`（比对的就是「产出文件的文本」，按扩展名 `*.php/*.go/*.sql`，逐字符串 `strings.Contains`）：

```
370 var backendArtifactExtensions = map[string]bool{
371 	".php": true,
372 	".go":  true,
373 	".sql": true,
374 }
...
391 func assertBackendArtifact(tc positivePatchCase, backendDir string) error {
392 	if len(tc.expectBackendContains) == 0 && len(tc.absentBackendContains) == 0 {
393 		return nil
394 	}
...
420 		for _, want := range tc.expectBackendContains {
421 			if _, seen := present[want]; !seen && strings.Contains(text, want) {
...
425 		for _, forbid := range tc.absentBackendContains {
426 			if strings.Contains(text, forbid) {
```

`manifest` 的 `positive_patch` 是真的被读了（`negativepatch.go:236`）：

```
235 	for _, entry := range manifest.Tests {
236 		if entry.Type != testTypePositivePatch {
237 			continue
```

`reporting.x6/manifest.yaml` 里**实际存在的 2 条 `positive_patch`**（均 `pipeline: v2`、均断言 backend artifact 文本）：

```
407   - id: rpt.join_breakdown_qualifies_its_columns
408     type: positive_patch
409     status: pass
410     pipeline: v2
...
426     expect_backend_artifact_contains:
430       - "visits.created_at >= ?"
431       - "SUM(visits.amount)"
432       - "visits.status IN (?, ?)"
433       - "LEFT JOIN customers AS customer"
434     absent_backend_artifact_contains:
437       - "WHERE created_at"
...
443   - id: rpt.null_group_lands_on_the_empty_key
444     type: positive_patch
445     status: pass
446     pipeline: v2
...
462     expect_backend_artifact_contains:
463       - "COALESCE(CAST("
```

### Q1-旁证：负例通道只比诊断、不比 artifact

`internal/conformance/negativepatch.go:879-892` / `:935-987`：`RunNegativePatchCases` / `runNegativePatchCase` 只做三件事——断言编译失败、比对 `expect_codes`/`absent_codes`/`exactly_codes`（`:964-980`）、可选 `expect_no_publish`（`:981-985`）。**不读任何产出文件**。即：负例半是纯诊断层，正例半才是 artifact 层。

---

## Q2 · `pattern/reporting.go` 的 `temporalFieldTypes` 分支今天是否可达？

### Q2-定义与三条使用点

`internal/pattern/reporting.go:114-115`：

```
114 // temporalFieldTypes are the types a window anchor or a bucket may sit on.
115 var temporalFieldTypes = map[string]bool{"date": true, "datetime": true}
```

同文件共有 **3 处**使用：

| # | 行 | 语义 | 触发条件（进入该 `if` 的前置） |
|---|---|---|---|
| A | `reporting.go:373` | 窗口锚点 `date_field` 的类型校验（PAT-RPT-008） | `p_metrics` 处理任一 metric；先算 `anchor := m.DateField`，空则默认 `created_at`（`:368-371`）。仅当 `anchor` 是**已声明字段**（`:372 if af, ok := fields[anchor]`）才进 A；否则走 `:377 else if !systemDateFields[anchor]`。 |
| B | `reporting.go:411` | metric filter 的 `greater_than`/`less_than` 类型门槛（PAT-RPT-011） | 仅当某 metric 的 filter `op` ∈ {`greater_than`,`less_than`}（`:410`）。 |
| C | `reporting.go:487` | bucket 维度的类型门槛（PAT-RPT-013） | 仅当某 dimension 有 `bucket`，且**先通过** `:484 reportBuckets[d.Bucket]` 闭集校验。 |

对应代码（节选）：

```
368 		anchor := m.DateField
369 		if anchor == "" {
370 			anchor = "created_at"
371 		}
372 		if af, ok := fields[anchor]; ok {
373 			if !temporalFieldTypes[af.Type] {
374 				return nil, fmt.Errorf("... a time window needs a date or datetime field (PAT-RPT-008) ...")
...
410 	if f.Op == "greater_than" || f.Op == "less_than" {
411 		if !numericFieldTypes[fl.Type] && !temporalFieldTypes[fl.Type] {
...
479 		case d.Bucket != "":
...
484 			if !reportBuckets[d.Bucket] {
485 				return nil, fmt.Errorf("... bucket %q is outside the closed set ...")
486 			}
487 			if !temporalFieldTypes[f.Type] {
488 				return nil, fmt.Errorf("... bucket applies only to date or datetime fields (PAT-RPT-013) ...")
```

### Q2-调用链（从 `reporting.x6` 输入出发）

```
conformance/extensions/reporting.x6/input/business.ir.yaml   (version: "0.2")
  └─ manifest case `pipeline: v2`
      └─ internal/compile/compile.go:239   runV2
          └─ :256  Check
              └─ :529  pass.ExpandPass(result.Business, pattern.DefaultRegistry())
                  └─ internal/pass/expand.go:34      reg.ExpandEntity(host, e.Patterns)
                      └─ internal/pattern/registry.go:188  p.Expand(ctx)
                          └─ ReportingPattern.Expand   (internal/pattern/reporting.go:165)
                              ├─ p_metrics      (reporting.go:304) → 使用点 A (:368-379)
                              ├─ p_metricFilter (reporting.go:400) → 使用点 B (:410-414)
                              └─ p_dimensions   (reporting.go:449) → 使用点 C (:479-490)
```

`reporting` 模式的注册点：`internal/pattern/registry.go:117  r.Register(ReportingPattern{})`。

### Q2-判定：现有语料下是否被触发

**从 `reporting.x6` 的语料出发，时态「为正」的臂不被触发**：

- `reporting.x6/input/business.ir.yaml:1` 为 `version: "0.2"`；实体字段只有 `string`/`enum`/`reference`/`integer`（Customer: `name`/`level`；Visit: `customer`/`status`/`amount`/`secret_amount`/`note`）——**无 `date`/`datetime`**（双手段见 §3 M1）。
- ⇒ 使用点 A：base 输入里 metric 的 `date_field` 全为空 ⇒ `anchor="created_at"` ∉ `fields` ⇒ 走 `:377 else if !systemDateFields["created_at"]`（假）⇒ 通过；**从不进 `:372` 的 `if`**。
- ⇒ 使用点 A 的**错误臂**被 `rpt.008` 触发：`manifest.yaml:104-116` 把 `date_field` 打为 `status`（enum），`fields["status"]` 存在 ⇒ 进 `:372` ⇒ `!temporalFieldTypes["enum"]` 为真 ⇒ PAT-RPT-008。**即 A 的这个 `if` 是可达的，只是「时态为正」那一侧没被走到。**
- ⇒ 使用点 B：base 的 metric filter 只有 `status one_of`（input `:64-67`），**无 `greater_than`/`less_than`** ⇒ `:410` 不进。
- ⇒ 使用点 C：唯一 bucket 补丁是 `rpt.013`（`manifest.yaml:174-186` 给 `dimensions/0` 加 `bucket: fortnight`）⇒ 在 `:484` 就被闭集挡住，`temporalFieldTypes` 检查（`:487`）**不可达**。

**`PROGRESS.md:2210-2212` 登记的「本仓不可达」在 HEAD 已被证伪**（本条是「复核而非转述」的核心）：

- 登记原文（`PROGRESS.md:2210` / `:2212`）称 BIR 的 `allowedFieldTypes`（引 `bir/validate.go:14-27`）**无** `date`/`datetime`，故 `temporalFieldTypes` 测的是「BIR 永远声明不出的类型」⇒ 分支不可达。
- **HEAD 事实相反**：`internal/bir/validate.go:14-32` 的 `allowedFieldTypes` **含** `"date": true` / `"datetime": true`（`:30-31`，注释明确写「BIR 0.5 temporal types (RFC-0023)」）；`supportedVersions` 含 `"0.5"`（`:47-55`）；版本门在 `internal/bir/field_types.go:305-315`（`temporalFieldTypes[f.Type]` + `versionAtLeast(version, BIRVersion05)`）。⇒ 一份 BIR ≥ 0.5 的文档**可以**声明 `date`/`datetime`，并会以该 `Type` 抵达 `p_hostFields`（`reporting.go:153-159`）。
- 该登记引用的行号 `validate.go:14-27` 也已过期：`allowedFieldTypes` 现在是 `:14-32`。

**时态「为正」臂已在单测层被执行**（与语料层分离，独立证据）：

`internal/pattern/reporting_test.go`：

```
 13 // (is_priority), reference (customer), temporal (visited_on), plain text
 14 // (title). created_at is deliberately NOT declared: it is a system date
...
 26 			{Name: "visited_on", Type: "datetime"},
...
 58 			{"name": "median_amount", "agg": "median", "field": "amount", "date_field": "visited_on"},
...
 68 			{"name": "visit_week", "field": "visited_on", "bucket": "week"},
...
 94 	if m := r.Metrics[2]; m.DateField != "visited_on" {
 95 		t.Fatalf("explicit date_field lost: %+v", m)
 96 	}
```

—— 即：`date_field: visited_on`（`:58`）走通使用点 A 的**时态为正**臂（`:94-96` 断言保留）；`bucket: week` on `visited_on`（`:68`）走通使用点 C 的**时态为正**臂。另 `:205`（`date_field` 非时态→PAT-RPT-008）、`:308`（`bucket` on 非时态→PAT-RPT-013）覆盖负臂。`internal/pattern/vocabulary_test.go:111` 亦注明该 fixture 的存在正是为了触达「只在时态字段上可达」的路径。

### Q2-小结

- 「该分支不可达」**不成立**：结构上可达（BIR 0.5 可声明），且时态正臂已被 Go 单测覆盖。
- 就 `reporting.x6` 这一**一致性语料**而言：A 的 `if` 可达（被 `rpt.008` 的负臂走到），但 A/B/C 的**时态「为正」结果**在此语料下**未被触发**——因为 input 是 BIR 0.2 且无时态字段。

---

## Q3 · 给 reporting 轨加时态正例，正确的落点家族是哪一个？

### Q3-参照物：`analytics.x6` 的正例通道是怎么被消费的

analytics 的正例（artifact）通道是一条**专属 runner**，仅对 `analytics.x6` 接线：

- 调度：`internal/conformance/runner.go:248-276`（`if requestedExtensions["analytics.x6"]`），正例在 `:268 RunAnalyticsArtifactCases(...)`。
- 实现：`internal/conformance/analytics_artifacts.go:73-76`：

```
 73 func RunAnalyticsArtifactCases(manifestPath, templatesDir, idPrefix string, recordPass func(string)) error {
 74 	root := filepath.Dir(manifestPath)
 75 	inputDir := filepath.Join(root, "input")
 76 	expectedDir := filepath.Join(root, "expected")
```

- 机制：`analytics.GenerateSQL`（`:96`）产出 `files`（每条查询的 SQL，`f.FileName → f.SQL`，`:104-106`），再拼 `analytics.json`（`:111`）与 `catalog.json`（`:123`），构成 `produced` 集合；然后**逐文件字节比对** `expectedDir` 下的 golden（`:164-183`），并有**孤儿 golden 检查**（`:148-158`）。
- ⇒ `conformance/extensions/analytics.x6/expected/**` 的**唯一消费者**是 `RunAnalyticsArtifactCases`，而它只为 `analytics.x6` 接线。

### Q3-判定：三个候选逐一

| 候选 | 判定 | 依据 |
|---|---|---|
| ① 新建 `conformance/extensions/reporting.x6/expected/**` | ⛔ **错误（会被读成死文件）** | `reporting.x6/` 下不存在 `expected/`（§3 M2），且**全仓没有任何代码路径去读** `reporting.x6/expected`——`git grep "reporting.x6"` 的代码命中只有 `runner.go:238/637/641/652`（§3 M3），全部只读 `manifest.yaml`。analytics 的 `expected/` 之所以活，是因为有一支 `RunAnalyticsArtifactCases` **专门**接线；reporting 无对应 runner。 |
| ② `internal/compile/testdata/**`（文件式 golden） | ⛔ **错误（会被读成死文件）** | 该目录的 v2 golden 消费点是 `runV2Sample`/`v2GoldenDir`（`runner.go:1202-1207`）与 `internal/compile/v2_ir_test.go`，且它们各自绑定已具名的 conformance sample（`v2GoldenLevel1QuoteToCash` 等，`runner.go:1176-1188`）。**没有**任何 sample 名为 `reporting.x6` 被接进去；新增一份不会被任何 runner 读到。 |
| ③ reporting 轨本就无正例通道 | ⛔ **错误** | 正例通道**存在**：`manifest.yaml` 的 `positive_patch` + `expect_backend_artifact_contains`，消费点 `runner.go:649-654` → `negativepatch.go:287/391`（Q1 已证）。 |
| **（实际正确）** `conformance/extensions/reporting.x6/manifest.yaml` 的 `positive_patch` 条目 | ✅ **正例的既有通道** | 消费者 = `runner.go:649-654`（`RunPositivePatchCases(..., "reporting.x6.positive_patch", ...)`）→ `negativepatch.go:287 runPositivePatchCase` → `:391 assertBackendArtifact(tc, filepath.Join(outputDir, "backend"))`；比对对象 = 编译产出的 `<out>/backend` 下 `*.php/.go/.sql` 文本。 |

> **一句话**：`reporting.x6` 的**期望产物**＝「编译产出的 backend artifact 文本」，**不是**一份 `expected/**` golden 文件；它的入口写在 `manifest.yaml` 的 `positive_patch` 里。这与候选①给出的「比照 analytics 新建 `expected/**`」是**不同的机制**——analytics 走「专属 runner × expected/ 字节 golden」，reporting 走「manifest patch × emitted-artifact 文本断言」。

### Q3-补充事实（供 owner 判断可行性，非实现建议）

- 若正例要覆盖**时态**字段，`reporting.x6/input/business.ir.yaml` 当前是 `version: "0.2"`（`:1`），而 BIR 的 `date`/`datetime` 受 0.5 版本门约束（`internal/bir/field_types.go:305-315`：`!versionAtLeast(version, BIRVersion05)` ⇒ `PROC-001`）。即**在 0.2 下声明时态字段会被拒**；对照 `analytics.x6/input/business.ir.yaml:1` 已是 `version: "0.5"`。（此为事实陈述，具体形态选择留给 owner。）

---

## 3. 否定性结论的双手段复验（命令与输出）

### M1 — `reporting.x6` 无可声明的时态字段（两条独立手段）

**手段 1（`git grep` 正则，HEAD 对象）**：

```
$ git grep -nE "type:[[:space:]]*(date|datetime)([[:space:]]|$)" HEAD -- conformance/extensions/reporting.x6/
(无输出，exit=1)
```

**手段 2（整文件枚举字段类型）**：`reporting.x6/input/business.ir.yaml`（全 137 行已读）声明的字段类型只有 `string`/`enum`/`reference`/`integer`：

```
Customer.fields : name(string), level(enum)
Visit.fields    : customer(reference), status(enum), amount(integer), secret_amount(integer, write_only), note(string)
```

两手段一致：**0 处**时态声明。

### M2 — `reporting.x6` 无 `expected/` 目录（两条独立手段）

**手段 1（`git ls-tree -r`）**：

```
$ git ls-tree -r HEAD -- conformance/extensions/reporting.x6/
100644 blob 3aba7094...  conformance/extensions/reporting.x6/input/business.ir.yaml
100644 blob dbee97c5...  conformance/extensions/reporting.x6/manifest.yaml
```

**手段 2（`git ls-files`）**：

```
$ git ls-files conformance/extensions/reporting.x6/
conformance/extensions/reporting.x6/input/business.ir.yaml
conformance/extensions/reporting.x6/manifest.yaml
```

对照（`analytics.x6` 有 `expected/`）：

```
$ git ls-tree -r HEAD --name-only -- conformance/extensions/analytics.x6/expected | head
conformance/extensions/analytics.x6/expected/analytics.json
conformance/extensions/analytics.x6/expected/catalog.json
conformance/extensions/analytics.x6/expected/sql/customer_stats.mysql.sql
... (共 16 个文件)
```

两手段一致：`reporting.x6` 下**只有** `input/` + `manifest.yaml`，**无 `expected/`**。

### M3 — 全仓无代码读 `reporting.x6/expected`（`git grep`，排除 docs）

```
$ git grep -n "reporting.x6" HEAD | grep -v "^HEAD:docs/planning"
HEAD:internal/conformance/runner.go:104:  ... extension != "reporting.x6" ...
HEAD:internal/conformance/runner.go:238:  if requestedExtensions["reporting.x6"] {
HEAD:internal/conformance/runner.go:637:  root := filepath.Join(opts.SuiteDir, "extensions", "reporting.x6")
HEAD:internal/conformance/runner.go:641:  "reporting.x6.negative_patch",
HEAD:internal/conformance/runner.go:652:  "reporting.x6.positive_patch",
(其余命中均在 .workbuddy/memory 与 conformance/extensions/reporting.x6/ 自身文件内)
```

⇒ 唯一的代码消费者是 `runner.go`，且它只读 `manifest.yaml`（负/正 patch 两类条目）；**没有任何路径**指向 `reporting.x6/expected`。

### M4 — `temporalFieldTypes` 全仓引用点（确认只 3 处使用 + 2 处导出）

```
$ git grep -nE "temporalFieldTypes" HEAD -- internal/
HEAD:internal/bir/field_types.go:37:   var temporalFieldTypes = map[string]bool{   # BIR 0.5 侧同名变量（另一体系）
HEAD:internal/bir/field_types.go:306:  if temporalFieldTypes[f.Type] {
HEAD:internal/pattern/reporting.go:115: var temporalFieldTypes = map[string]bool{"date": true, "datetime": true}
HEAD:internal/pattern/reporting.go:373: if !temporalFieldTypes[af.Type] {
HEAD:internal/pattern/reporting.go:411: if !numericFieldTypes[fl.Type] && !temporalFieldTypes[fl.Type] {
HEAD:internal/pattern/reporting.go:487: if !temporalFieldTypes[f.Type] {
HEAD:internal/pattern/importexport.go:157: if !temporalFieldTypes[...] && !systemDateFields[...] {   # import-export 也复用该表
HEAD:internal/pattern/vocabulary.go:64/92: 导出包装
```

⇒ `pattern/reporting.go` 侧使用恰为 3 处（A/B/C），无遗漏。

---

## 4. 未完成 / 不确定项

1. **未执行**（本任务禁止）：未跑 `scc conformance --extension reporting.x6`，未重建二进制，未跑全量/局部测试。因此「`rpt.join_breakdown_qualifies_its_columns` / `rpt.null_group_lands_on_the_empty_key` 两条正例在 HEAD 二进制下确实为绿」是**静态推断**（基于 runner 接线与 manifest 声明），**未实测**。若 owner 需要「当前是否 live 且绿」的运行时证据，需另派一次实测。
2. **未追进**：`assertBackendArtifact` 对时态 SQL 片段（如 `visited_on >= ?`）能否稳定命中，取决于 lowering 的实际拼写（`internal/lower/reporting.go`、`internal/render/v2/context_reporting.go`）。本任务只判「通道是否存在、谁读它」，**未**评估某条具体时态断言串是否会命中——那是形态设计，属 owner。
3. **文案出入（已在校正段列出）**：lead 简报中「manifest 仅一条负例」「全仓 `type: date` 仅 2 处」「PROGRESS.md:2235」三处与 HEAD 不符；本报告以 HEAD 取证为准，未采信简报原话。
4. **未触碰**：`analytics.x6` 及其 `expected/**` 相关文件只读、未改；报告内引用 analytics 的行号（`analytics_artifacts.go:73-76` 等）来自 `HEAD`，与本任务并行 agent 对 `internal/analytics/**` 的改动无耦合（其改动目标是 `internal/analytics/*`，非 `internal/conformance/analytics_artifacts.go`）。

---

## 5. 给 owner 的一句话结论

**`O2` 是可派发的语料批次，不是结构问题**：`reporting.x6` 的正例通道已存在且已接线（`manifest.yaml` 的 `positive_patch` → `runner.go:649-654` → `negativepatch.go:391 assertBackendArtifact`，比对编译产出的 backend artifact 文本），并不存在「无正例通道」或「需要新建 `expected/**`」的结构缺口；唯一前置是 `reporting.x6/input` 现为 BIR **0.2**，需升到 **0.5** 才能声明时态字段（`internal/bir/field_types.go:305-315` 的版本门）。同时，`PROGRESS.md:2210-2212` 关于 `temporalFieldTypes`「不可达」的旧登记应在 owner 裁决时按 HEAD 事实更新（BIR 0.5 已可声明时态；时态正臂已由 `internal/pattern/reporting_test.go` 覆盖）。
