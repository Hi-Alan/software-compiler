# R52 — `generated` / `compare_of` 的跨仓消费点全图 + `cmd/agui-emit` 补齐消费者方案

- **批次**：`r52-agui-emit-compare-consumer`（**只读侦察+方案**；唯一写入物 = 本文件）
- **目标出处**：`docs/planning/integrate-sc-mini/PROGRESS.md` §71.6（owner 裁决：成文契约但无消费者 ⇒ **参考其他项目补齐消费者**，⛔ 不是删契约）
- **本报告行号锚点**：
  - **R1（本仓）** = `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，分支 `integrate/sc-mini`，**`HEAD = 45cdc4e`**（`feat(presentation)+test: R50 切片 B …`）。所有 R1 行号取自 **`git show HEAD:<file>`**（⛔ 不读工作区，避免兄弟会话在途改动漂移）。
  - **R2（兄弟仓）** = `/Users/edo/Projects/sc-mini`，分支 `phase-6-agent-analytics`，**`HEAD = 9cf80af`**。行号标注 **`sc-mini@9cf80af, 观察于 2026-10-14`**，取自工作区读取 + **实跑**（见 §1.5）。
  - **R3** = `/Users/edo/Projects/software-compiler`（主仓），分支 `main`，`HEAD = 8a08cc8`。
- **证据强度标注**：`[committed]` = committed 文件逐字；`[实跑]` = 亲跑命令输出；`[静态阅读]` = 亲读代码但未执行。
- **检索纪律**：全部命中由 Grep 工具或 **`/usr/bin/grep -E`** 产出；⛔ 未使用 toybox shim 的 `\|`/`\d`/`-P`。否定性结论均给**命中总数**。⚠️ 发现一处陷阱：`git grep -E '\bGenerated\b'` **静默返回 0**（`\b` 不被 git grep 支持）——凡 `\b` 结论已改无 `\b` 复验。

---

## 0. 一句话结论（供 owner 速览）

1. **跨两仓确实存在「真正的行为消费」——但只消费孪生标记（`generated` + `compare_of`），且只在 R2**：`sc-mini` 的
   `internal/analyticspublish/publish.go:78-80`（读 `Generated`，命中即报 `PRES-069`）+ `examples/agent-analytics/envelope.py:392/435/529-544`（读 `generated` 分支 + 用 `compare_of` 把孪生配对到主查询并断言维度键对齐）。`[committed]`+`[实跑]`
2. **主查询→孪生的「回指键」`compare:{kind,baseline_id}`（sc-mini `CompareLink`）在 R2 是「按构造即死」的**：`internal/pass/analytics.go:40-43` 在 `:32` 已经把 `qp` **按值 append 进 slice 之后**才给局部变量 `qp.Compare` 赋值 ⇒ 该值永不落进 IR/产物。**实跑** `normalize --ir analytics` 的输出与 committed golden **逐字节相同**，且两处都**没有** `compare`/`baseline_id` 键。⇒ **没有成熟回指消费者可移植**。
3. **R1（本仓）零行为消费**：27 条命中全属 (a) 定义 / (b) 赋值 / (c) 搬运，外加 `sqlgen_test.go:941-1001` 的**测试断言读**（非运行时消费者）。
4. **R3（主仓 `main`）完全没有 analytics/agui 设施**（无 `internal/analytics/`、无 `cmd/agui-emit/`），该族符号 **0 命中** — 无可对比。
5. **推荐方案**：只用本仓现有的**单向 `compare_of`**（零 schema 扩张，符合 `D-26 ①`），消费点 = 在 `cmd/agui-emit` 里**配对 + 失败即关（fail-closed）+ 注解进事件**。⚠️ 本仓**无产品级下游**，事件流的唯一读端是 `internal/conformance/agui_e2e_test.go`（与 `R36 §D2` 同型的「测试即唯一消费者」）⇒ **需 owner 先拍板**（见 §4）。

---

## §1 跨仓消费点全图

### 1.1 四类分类法

| 类 | 含义 |
|---|---|
| **(a) 类型定义** | struct 字段 / 类型声明 |
| **(b) 赋值/派生** | 写入该字段、产出孪生、组装回指 |
| **(c) 仅仅搬运** | 塞进结构体/JSON/模板变量，**但不读** |
| **(d) 真正的行为消费** | 读该值后**驱动输出/分支/报错/UI** |
| **(d-t) 测试断言读**（附注子类） | 只在 `*_test.go` 里读，用于断言产出侧标记；**不是**运行时消费者 |

### 1.2 命中全集（R1 本仓，HEAD=45cdc4e）

检索引：`git grep -nE 'CompareOf|compare_of|CompareLink|BaselineID|baseline_id' HEAD -- '*.go' '*.json' '*.yaml'` ⇒ **27 命中**（全集如下，无截断）。

| # | 位置 | 类 | 说明 | 证据 |
|---|---|---|---|---|
| 1 | `cmd/agui-emit/analytics.schema.json:69` | (a) | `compare_of` 键**声明**（`:65` 为 `generated`） | `[committed]` |
| 2 | `conformance/extensions/analytics.x6/expected/analytics.json:674` | (c) | golden manifest 里 `"compare_of": "visits_vs_prev"` | `[committed]` |
| 3 | `…/expected/analytics.json:757` | (c) | `"compare_of": "visits_year_ago"` | `[committed]` |
| 4 | `…/expected/analytics.json:839` | (c) | `"compare_of": "deals_year_ago"` | `[committed]` |
| 5 | `conformance/extensions/analytics.x6/input/analysis.yaml:263` | — | **注释**（说明孪生语义） | `[committed]` |
| 6 | `internal/analytics/compile.go:66` | (a) | `CompareOf` docstring | `[committed]` |
| 7 | `internal/analytics/compile.go:69` | (a) | docstring：明文「consumer resolves the two by the twin's compare_of」 | `[committed]` |
| 8 | `internal/analytics/compile.go:70` | (a) | docstring | `[committed]` |
| 9 | `internal/analytics/compile.go:71` | (a) | `CompareOf string \`json:"compare_of,omitempty"…\``（**QueryIR**） | `[committed]` |
| 10 | `internal/analytics/compile.go:503` | (a) | docstring | `[committed]` |
| 11 | `internal/analytics/compile.go:526` | **(b)** | `twin.CompareOf = main.ID`（孪生→主） | `[committed]` |
| 12 | `internal/analytics/sqlgen.go:238` | (a) | docstring | `[committed]` |
| 13 | `internal/analytics/sqlgen.go:239` | (a) | docstring | `[committed]` |
| 14 | `internal/analytics/sqlgen.go:245` | (a) | `CompareOf`（**SQLQuery**） | `[committed]` |
| 15 | `internal/analytics/sqlgen.go:353` | (a) | 注释 | `[committed]` |
| 16 | `internal/analytics/sqlgen.go:371` | **(c)** | `CompareOf: q.CompareOf`（IR→manifest 搬运） | `[committed]` |
| 17 | `internal/analytics/sqlgen_test.go:959` | **(d-t)** | 断言主查询**不**带标记 | `[committed]` |
| 18 | `…:960` | (d-t) | 同上（错误信息） | `[committed]` |
| 19 | `…:961` | (d-t) | 同上 | `[committed]` |
| 20 | `…:974` | (d-t) | 断言孪生 `generated && compare_of==main` | `[committed]` |
| 21 | `…:975` | (d-t) | 同上 | `[committed]` |
| 22 | `…:976` | (d-t) | 同上 | `[committed]` |
| 23 | `…:994` | (d-t) | 断言 **manifest** 条目带标记 | `[committed]` |
| 24 | `…:995` | (d-t) | 同上 | `[committed]` |
| 25 | `…:996` | (d-t) | 同上 | `[committed]` |
| 26 | `…:998` | (d-t) | 断言主 manifest 条目不带 | `[committed]` |
| 27 | `…:1000` | (d-t) | 同上 | `[committed]` |

补充（同族但不在上式检索式内的 `Generated`）：`git grep -nE 'Generated' HEAD -- '*.go' '*.json' '*.yaml'` ⇒ **45 命中**，其中与本契约相关的只有：`compile.go:59/65`（定义）、`:525`（赋值）、`sqlgen.go:237/244`（定义）、`:370`（搬运）、`sqlgen_test.go:959-1000`（d-t）；其余 38 条是无关的 `ModeGenerated` / `Generated/` 目录概念（如 `internal/compile/manifest.go:34`、`templates/**`）。

**R1 生产代码读者（非测试）**：`git grep -nE '\.Generated|\.CompareOf' HEAD -- '*.go' | grep -v _test.go` ⇒ **仅 4 条**，全部是 `twin.Generated = true`（`compile.go:525`）、`twin.CompareOf = main.ID`（`:526`）、`Generated: q.Generated`（`sqlgen.go:370`）、`CompareOf: q.CompareOf`（`:371`）。
⇒ **R1 生产侧读取点 = 0**（定义 2 + 赋值 2 + 搬运 2，其余为测试）。`[committed]`

另注：`internal/analytics/types.go:125` 的 `Compare *Compare`（`:228-230` `Compare{Kind}`）是**作者声明**的 compare 请求，**不是**派生标记；`compile.go:219-220` `CompareIR{Kind}` 同理。二者不在本次「孪生标记」范围内。

### 1.3 命中全集（R2 sc-mini@9cf80af，观察于 2026-10-14）

检索引 1：`/usr/bin/grep -rnE 'CompareOf|CompareLink|BaselineID|baseline_id|\.Generated\b' --include='*.go' . | grep -v /docs/` ⇒ **15 命中**（全集如下）。

| # | 位置 | 类 | 说明 |
|---|---|---|---|
| 1 | `internal/tir/analytics.go:40-41` | (a) | `CompareOf string \`json:"compare_of,omitempty"\``（`QueryPlan`） |
| 2 | `internal/tir/analytics.go:43` | (a) | `Compare *CompareLink \`json:"compare,omitempty"\`` |
| 3 | `internal/tir/analytics.go:68-71` | (a) | `type CompareLink struct { Kind string; BaselineID string }` |
| 4 | `internal/pass/analytics.go:36` | **(b)** | `twin.Generated = true` |
| 5 | `internal/pass/analytics.go:37` | **(b)** | `twin.CompareOf = q.ID`（孪生→主） |
| 6 | `internal/pass/analytics.go:40-42` | **(b)** | `qp.Compare = &tir.CompareLink{Kind:…, BaselineID: twin.ID}`（主→孪生） |
| 7 | `internal/render/pipeline/analytics.go:57` | (a) | `analyticsQueryContract.CompareOf` |
| 8 | `internal/render/pipeline/analytics.go:58` | (a) | `analyticsQueryContract.Compare *tir.CompareLink` |
| 9 | `internal/render/pipeline/analytics.go:190` | **(c)** | `Generated: q.Generated`（搬进契约 JSON） |
| 10 | `internal/render/pipeline/analytics.go:191` | **(c)** | `CompareOf: q.CompareOf` |
| 11 | `internal/render/pipeline/analytics.go:192` | **(c)** | `Compare: q.Compare` |
| 12 | `analyticsexec/contract.go:28` | (a) | 运行期 `Contract.Query.Generated` |
| 13 | `analyticsexec/contract.go:29` | (a) | `Contract.Query.CompareOf`（**声明后零读者**） |
| 14 | `internal/analyticspublish/publish.go:78` | **(d)** | `if q.Generated { … PRES-069 "publish query %q is a generated compare twin" }` |
| 15 | `internal/pass/analytics.go:33` | (b) | `if q.Compare != nil`（读作者请求，非派生标记） |

检索引 2：`/usr/bin/grep -rnE 'compare_of|"generated"|baseline_id|CompareLink' --include='*.py' --include='*.json' . | grep -v /docs/ | grep -v node_modules` ⇒ 相关命中（去掉 `.manifest.json` 的 `"mode":"generated"` 噪音后）：

| # | 位置 | 类 | 说明 |
|---|---|---|---|
| 1 | `examples/agent-analytics/envelope.py:392` | **(d)** | `is_generated = bool(q.get("generated"))` |
| 2 | `examples/agent-analytics/envelope.py:435` | **(d)** | `if not is_generated:` —— 孪生**跳过**「闭集 cancelled 全 measure=0」断言（真分支） |
| 3 | `examples/agent-analytics/envelope.py:529-530` | **(d)** | `if q.get("generated") and q.get("compare_of"): compare_pairs.append((compare_of, id))` |
| 4 | `examples/agent-analytics/envelope.py:532-544` | **(d)** | 逐对读主/孪生结果行，断言**维度键对齐**，发 `PASS/FAIL` |
| 5 | `examples/agent-analytics/golden/analytics.json:541-542` | (c) | golden 契约：孪生带 `generated/compare_of` |
| 6 | `examples/agent-analytics/golden/analytics.ir.json:616-617` | (c) | golden IR：同上 |

**R2 门控证据**：`envelope.py:529-544` 的 `compare` 配对断言由 `examples/agent-analytics/run.sh:337`（`step 3/6 执行信封`）实际驱动，`PASS/FAIL` 行计入 `assertions.baseline`（`run.sh:112-117`）⇒ **该 (d) 消费点是「上了闸门」的**，不是死脚本。

### 1.4 🔴 关键判定：是否存在真正的行为消费点？

**是，存在——但范围与形态都与 owner 的预设不同。**

- **存在**（R2 两处，均读**孪生标记**）：
  - `internal/analyticspublish/publish.go:78-80` 读 `Generated` 驱动 `PRES-069` 报错；由 `internal/analyticspublish/publish_test.go:12` `TestValidateRejectsGeneratedTwin`（`:20` 用 `visits_compare_state_prev`）门控。`[committed]`
  - `examples/agent-analytics/envelope.py:392/435/529-544` 读 `generated`+`compare_of` 驱动分支与配对断言。`[committed]`+`[实跑]`（`run.sh:337` 驱动）
- **不存在**（任何仓、任何形态）：
  - **主查询→孪生的回指键 `compare:{kind,baseline_id}` 无任何读端**；且它**连产出都没有**（见下）。
  - 本仓 R1：**0** 个生产行为消费点（27 命中里最接近的只有测试断言读）。
  - R3 主仓：整套设施都不存在（`internal/analytics`、`cmd/agui-emit` 均无；`Grep compare_of|CompareOf|CompareLink|baseline_id|BaselineID` ⇒ **0 文件**；`\bGenerated\b|\bCompareOf\b` in Go ⇒ **0 命中**）。`[静态阅读]`（`ls internal/ cmd/` 复核）

### 1.5 🔴 实跑反证：sc-mini 的回指键是「按构造即死」

> 这是本报告最重要的发现。证据 = committed golden + **亲跑**。

**(1) 静态阅读（构造缺陷）** — `sc-mini@9cf80af` `internal/pass/analytics.go:32-44`：

```go
out.Queries = append(out.Queries, qp)      // :32  按值 append（拷贝）
if q.Compare != nil {
    twin := cloneQueryPlan(qp)             // :34
    twin.Generated = true                  // :36
    twin.CompareOf = q.ID                  // :37
    twin.Compare = nil                     // :38
    applyCompareShift(&twin, …)            // :39
    qp.Compare = &tir.CompareLink{…}       // :40-43  ⚠️ 改的是"已拷贝走的局部变量"
    out.Queries = append(out.Queries, twin)
}
```

`qp` 在 `:32` 已按值复制进 slice；`:40` 再改局部 `qp.Compare` 不会回写已 append 的元素 ⇒ 主查询的 `Compare` **永不进入 IR**。

**(2) 实跑对照** `[实跑]`：

```
$ go run ./cmd/scc normalize --ir analytics examples/agent-analytics
492:      "id": "visits_compare_state"
555:      "id": "visits_compare_state_prev"
616:      "generated": true
617:      "compare_of": "visits_compare_state"
# ⚠️ 无任何 "compare" / "baseline_id" 行
$ diff <(git show HEAD:examples/agent-analytics/golden/analytics.ir.json) /tmp/scmini_ir_live.json
IR_GOLDEN_IDENTICAL
```

⇒ 实跑产物与 committed golden **逐字节相同**，且**都没有**回指键。辅证：`git log -S 'baseline_id' -- examples/agent-analytics/golden/` 与 `-S '"compare"' -- …/analytics.json` **均为空**（该键在 golden 史上从未出现）。`[实跑]`

**结论**：owner 派发信里「主查询挂 `CompareLink`（主→孪生回指）⇒ 双向可配对」在 sc-mini 的**产物层不成立**（只在源码层声明/赋值）。⇒ 我们要做的是**用现有单向 `compare_of` 首次实现消费者**（形式上对齐 sc-mini 的 `envelope.py`），**不是**移植一个成熟的双向消费者。

---

## §2 本仓（R1）的验收面

### 2.1 会门控该消费者的既有闸门与夹具

| 闸门/夹具 | 位置（R1, HEAD=45cdc4e） | 作用 | 是否涉及 `generated`/`compare_of` |
|---|---|---|---|
| **e2e 主闸门** | `internal/conformance/agui_e2e_test.go` | 编译器 corpus → manifest → 实跑 emitter → 断言 | **否**（不读两键） |
| ├ regen env | `:61` `aguiE2ERegenEnv = "AGUI_E2E_REGEN"` | 重写事件 golden（不比对） | — |
| ├ 夹具目录 | `:68` `aguiE2EFixtureDir = "testdata/agui-e2e"` | 结果/事件 golden 之家 | — |
| ├ emitter 子进程构建 | `:120-144` `aguiEmitBinary()` | 从仓库根 `go build ./cmd/agui-emit` | — |
| ├ 消费者结构断言 | `:292-443` `checkStubRules` | 移植自 `agui_stub.sh:37-127`：块序 `columns→row*→params`、`names[0]=analytics.columns`、`names[last]=analytics.params`、`from.bound` 存在 | **否** |
| ├ 契约断言 | `:455-482` `checkConsumerContractRules` | `role ∈ {dim,measure}`（挂 `analytics.schema.json:127`）+ 维度流须含 `dim` | **否** |
| ├ corpus 计数断言 | `:515` `if len(doc.Queries) != 17` | 17 = 11 声明 + **6 孪生**（注释 `:508-514` 记 `r45-tf7-compare` 由 11→17） | 间接（计数含孪生） |
| ├ 全量 golden | `:551` `assertGolden(t,"events_all.ndjson",got)` | 逐字节 | **否** |
| ├ 标量 golden | `:571` `events_scalar_customer_stats.ndjson` | 逐字节 | 否 |
| ├ 结果夹具钉死 | `:622-668` `TestAguiE2EResultsFixtureMatchesManifest` | 结果 JSON 必须覆盖 manifest 每条 query（`:641` 比对条数） | 间接 |
| ├ 反证（resident self-proof） | `:586-600` role 突变变红；`:604-617` bound 缺失变红；`:672-695` 结果突变变红 | 证明闸门非空 | — |
| **emitter 单测** | `cmd/agui-emit/emit_test.go` | golden 逐字节 + 判定力 | **否** |
| ├ 夹具 | `emit_test.go:29-32`：`testdata/contract.json` / `results.json` / `golden/` | 4 条 query | ⚠️ **契约夹具无孪生**（无 `generated`/`compare_of`）`[committed]` |
| ├ 三 golden | `:117-136`：`visits_by_state.ndjson` / `visits_total.ndjson` / `dual_query_pair.ndjson` | 逐字节 | 否 |
| **corpus manifest golden** | `conformance/extensions/analytics.x6/expected/analytics.json` | `RunAnalyticsArtifactCases` 遍历并**对孤儿文件报错**（见 `agui_e2e_test.go:63-67` 注释） | **是**：`:673-674/756-757/838-839` 三孪生带两键 |
| **schema** | `cmd/agui-emit/analytics.schema.json` | 见 §2.2 | 声明两键（`:65-72`） |

### 2.2 `analytics.schema.json` 是否被执行？

- **无任何 schema 校验器消费它**：
  - R1 `go.mod`（`[committed]` `git show HEAD:go.mod`）**无** `jsonschema`/`gojsonschema`/`santhosh` 类依赖；
  - `/usr/bin/grep -rnE 'jsonschema|schema\.Validate|gojsonschema|santhosh' --include='*.go' .` ⇒ **0 命中** `[静态阅读]`（与 `R33-TF1-link-days.md:442` 记录一致）。
- **被手工移植成可执行检查的只有 2 条规则**（`R36`/`PROGRESS:3748` 已记，本次复核）：
  1. `column.role ∈ {dim,measure}`（schema `:127`）→ `agui_e2e_test.go:455-482`；
  2. `param.required`（含 `layout`/`bound`，schema `:88`）→ `agui_e2e_test.go:292-443`（`from.bound` 规则）。
- ⚠️ **`generated`（`:65-68`）与 `compare_of`（`:69-72`）没有任何可执行检查**——它们只是**成文声明**。
- ⚠️ **schema 不是 emitter 的真实解码契约**：schema `query` 的 `required` 含 `file`/`date_column`（`:20`），但 `cmd/agui-emit/main.go` 的 `query` 结构（`:35-40`）**只有 `ID/Label/Params/Columns`**，连 `file`/`date_column` 都不读。这正是 `R25 §分歧` 记的「同名不同形」残留。

### 2.3 新增消费者后，哪些 golden / count 必然变化

| 若采用本报告 §3 推荐方案（**注解进既有事件**） | 是否变化 |
|---|---|
| `internal/conformance/testdata/agui-e2e/events_all.ndjson` | **必然变化**（3 孪生 + 其 3 主查询的 `analytics.columns` value 各加键）⇒ 用 `AGUI_E2E_REGEN=1` 重生成 |
| `internal/conformance/testdata/agui-e2e/events_scalar_customer_stats.ndjson` | **不变**（`customer_stats` 非 compare） |
| `cmd/agui-emit/testdata/golden/*.ndjson`（3 个） | **不变**（`contract.json` 无孪生） |
| `internal/conformance/agui_e2e_test.go:515` 的 **count 17** | **不变**（consumer 改动不动 corpus 基数） |
| `conformance/…/expected/analytics.json` | **不变**（改的是 consumer，不是编译器产出端） |
| `checkStubRules` / `checkConsumerContractRules` | **仍通过**（不新增事件名、不改事件序 ⇒ 块序规则不受影响） |
| **若改为新增专用事件名**（如 `analytics.compare`） | ⚠️ **会破** `checkStubRules`：`names[0]` 须 `analytics.columns`、`names[last]` 须 `analytics.params`、块起点须 `columns`（`agui_e2e_test.go:316-340`）⇒ 须同时改规则与 `agui-events.md`（**超出最小方案**） |
| **若给 `testdata/contract.json` 添孪生夹具** | 新增 1 组 golden + `results.json` 条目；count 类断言不动 |

---

## §3 补齐方案（本仓最小改动）

### 3.1 消费点落位（含「谁读它」）

**改动范围 = `cmd/agui-emit/main.go`（1 文件）+ 1 条 conformance 断言 + 1 次 golden 重生成。**

| 步 | 位置（R1, HEAD=45cdc4e） | 动作 |
|---|---|---|
| S1 | `cmd/agui-emit/main.go:35-40` `query` struct | 加字段：`Generated bool \`json:"generated"\``、`CompareOf string \`json:"compare_of"\``（schema 已声明两键，**零 schema 扩张**） |
| S2 | `main.go` 新增纯函数（建议紧邻 `parseQueryFilter:55-71`） | `func comparePairs(qs []query) (twinToMain, mainToTwin map[string]string, err error)`：**读** `Generated`/`CompareOf`，构造配对；**fail-closed**：① `Generated && CompareOf==""` ⇒ 错；② `CompareOf` 不是任何 query id ⇒ 错；③ `CompareOf == q.ID` ⇒ 错；④ 两个孪生指向同一主 ⇒ 错。 |
| S3 | `main.go:73-132` `emit` | 在 `:78-81` 解码后、`:95` 主循环前调用 `comparePairs`（错误即 `return`，使进程 exit≠0）；在 `:103-109` 写 `analytics.columns` 时，孪生 value 加 `"generated": true` + `"compareOf": q.CompareOf`；主查询 value 加 `"baselineOf": mainToTwin[q.ID]`（**由孪生的 `compare_of` 反推**——正是 `compile.go:68-70` docstring 说的良构消费方式） |
| S4 | `internal/conformance/agui_e2e_test.go:455-482` 旁 | 新增 `checkComparePairingRules(events, manifest)`：manifest 中每个 `generated:true` 的 query，其事件 `compareOf` == 该 query 的 `compare_of`，且被指向的主 id **在流里出现过**；主查询事件须带匹配的 `baselineOf` |
| S5 | golden 重生成 | `AGUI_E2E_REGEN=1 go test -run TestAguiE2EFullStream… ./internal/conformance/`（⛔ 不手写 golden，对齐 `:232-236` 机制） |

**「谁读它」的完整链（承重关键）**：
- **读入端**（真正读 `compare_of` 的代码）：`main.go` S2 `comparePairs`（驱动 fail-closed 退出码）+ S3 `emit`（驱动事件注解）。
- **读输出端**（本仓内唯一）：`internal/conformance/agui_e2e_test.go` 的 S4 断言 + `:551` golden 逐字节。
- ⚠️ **本仓无产品级下游**：`git grep 'agui-emit|aguiEmit|runAguiEmit'` 显示 emitter 只被 `internal/conformance/agui_e2e_test.go` 与 `cmd/agui-emit/emit_test.go` 调用 ⇒ 与 `R36 §D2` 同型的「造一个只有测试读的读者」。**须 owner 先认可「测试为唯一消费者」**（否则本方案只能记为「无法在本仓闭环」）。

### 3.2 形态取舍：单向 `compare_of` vs 照搬 sc-mini `compare:{kind,baseline_id}`

| 维度 | **方案 A：只用现存单向 `compare_of`** | 方案 B：照搬 sc-mini 回指 `compare:{kind,baseline_id}` |
|---|---|---|
| schema 扩张 | **零**（`analytics.schema.json:65-72` 已声明两键；`additionalProperties:false`（`:21`）不被触发） | **需扩 `query`**（`:21` 当前**拒绝** `compare` 键）⇒ 与 `D-26 ①`「零 schema 扩张」**直接冲突** |
| 与 `D-26` 裁决一致 | ✅ 逐字吻合（`DECISION-JOURNAL.md:923`） | ❌ 触发§65.3 故重开 |
| sc-mini 是否有**可用**先例 | ✅ `envelope.py:529-544` 用 `compare_of` 配对（成熟、上闸门） | ❌ 回指按构造即死（§1.5：`pass/analytics.go:40` 在 `:32` append 之后赋值；实跑产物无该键） |
| 双向可追溯 | 消费端**反推**（`compile.go:68-70` 明文设计如此） | 生产端带出；但**无读者**、**无产出** |
| R1 现契约形态 | 已是「主查询零回指」：`expected/analytics.json` 三孪生只有 `generated`+`compare_of` | 需改产出端（`sqlgen.go`/`compile.go`）+ 重生成 manifest + 扩 schema |
| 可证伪性 | 高（见 §3.3） | 低（先要修 sc-mini 级的构造缺陷，再谈消费者） |
| **推荐** | ✅ **A** | ❌ |

**补充**：本仓契约**没有 `kind`**（`compare_of` 只有主 id）。sc-mini 有 `CompareLink.Kind`（`tir/analytics.go:70`）。若宿主需区分 `previous`/`year_ago`，须另裁是否补 `compare_kind` ⇒ 那是**第二次 schema 扩张**，不并入本方案。

### 3.3 承重判据（「不是假接线」的可证伪断言）

> 判据设计对齐 `R36 §D3` 与既有 resident self-proof（`agui_e2e_test.go:586-617`）。**「`go test` 绿」本身不算活性证明**。

| 判据 | 具体断言 | 证伪方式 |
|---|---|---|
| **F1 读入端真读了输入** | 契约中孪生 `visits_vs_prev_prev` 的 `analytics.columns` 事件 value 必须含 `"compareOf":"visits_vs_prev"`；主 `visits_vs_prev` 必须含 `"baselineOf":"visits_vs_prev_prev"` | 塞垃圾：把 S2/S3 写成 `"GARBAGE"` ⇒ `events_all.ndjson` 逐字节失配，报 `first difference at line N` |
| **F2 行为 Δ（关键：证明「以前不读、现在读」）** | 拷贝契约、把某孪生 `compare_of` 改成不存在的 id ⇒ emitter **exit≠0** + stderr 命名该 id；⚠️ **改前基线**：同一个变异喂给**未改** emitter ⇒ **exit 0 且事件逐字节不变**（= R49 反证实验 B 的形态，`R49:65`） | 前后退出码/字节差分；若改后仍 exit 0 ⇒ 判据不成立 |
| **F3 输出端断言可红** | `checkComparePairingRules`（S4）在删/改 `compareOf` 时必须报 fail | 仿 `TestAguiE2EGateGoesRedOnRoleMutation:586` 加一条 resident proof |
| **F4 反空转** | 新增断言须与 `:551` golden 同时红；且 `checkStubRules`/`checkConsumerContractRules` 仍全绿（证明未破坏既有消费者契约） | 任一为假 ⇒ gate vacuous |
| **F5 主查询零标记不回退** | manifest 主查询**不带** `generated`/`compare_of`（`sqlgen_test.go:998-1000` 已钉）；consumer 对主查询的 `baselineOf` 必须由**孪生反推**而非假设 | 若 consumer 无脑假设 `id+"_prev"` 存在 ⇒ F1 在无双查询时会产假值 ⇒ 断言须覆盖「无双查询时主查询无 `baselineOf`」 |

### 3.4 不建议的做法

1. ❌ **只加字段不读**（把 `Generated`/`CompareOf` 放进 `query` struct 就算接通）——`json.Unmarshal` 对未用字段静默忽略，与今天**字节级等价**，是典型的假接线。
2. ❌ **新增专用事件名 `analytics.compare` 却不改 stub 规则**——会破 `agui_e2e_test.go:316-340` 的块序断言。
3. ❌ **照搬 `compare:{kind,baseline_id}`**——须扩 schema 违 `D-26 ①`，且 sc-mini 侧无可用先例（§1.5）。
4. ❌ **用「事件里带键」充当「消费者」而不做 F2 行为 Δ**——无法证明该键在改动前不被读。

---

## §4 风险与残留

### 4.1 需 owner 裁定的点（按优先级）

| # | 待裁点 | 依据 |
|---|---|---|
| **O1** | **是否接受「测试即唯一消费者」**？本仓是编译器仓，emitter 输出的唯一读端是 `internal/conformance/agui_e2e_test.go`（§2/§3.1）。若要求真实产品闭环，本方案只能记为「无法在本仓闭环」。 | 与 `R36 §D2` 同型；owner 曾在 §47.5(b) 以「没有读者的写者」否决 `link_days` |
| **O2** | **是否批准改 `cmd/agui-emit/main.go`（破 R25「逐字节移植自 sc-mini」不变量）**？`emit_test.go:10-12` 注明 main.go 是 `SC/cmd/agui-emit/main.go` 的 verbatim port。 | `R25 §1/§7.1` |
| **O3** | **「补齐消费者」是否需与编译器产出端一致性闸门绑定**？当前产出端（`compile.go:518-534`）与 schema 声明两键，但**无任何 schema 校验器**（§2.2）。是否要加「manifest 里 `generated`⇒必有 `compare_of`」的产出端闸门？ | 与 `O3`（PROGRESS:3536）同源 |
| **O4** | 宿主是否需要 **`kind`（`previous`/`year_ago`）**？本仓契约无该键；补它 = 第二次 schema 扩张。 | `D-26 ①` |
| **O5** | 本方案的注解键名（`compareOf`/`baselineOf`/`generated`）是否需进 `docs/plans/phase-6/agui-events.md` 的事件契约？ | 事件契约 vs analytics.json 契约分离 |

### 4.2 不确定点 / 未覆盖

- **`[静态阅读]`+`[实跑]` 的边界**：§1.5 的构造缺陷用「实跑 golden 全等」证伪了「回指键出现在产物」；但**未**逐步 trace Go 的 slice 拷贝语义（属语言常识，已由实跑闭环）。若 sc-mini 后续修了 `:32/:40` 的次序，回指键可能突然出现在产物里 ⇒ 本结论**绑定 `sc-mini@9cf80af`**。
- **未跑全量 `go test ./...`**（低本钱纪律，只做定点取证）。
- **`envelope.py:532-544` 的 compare 配对断言是否每次必 PASS**：其触发依赖主查询有 `dim`（`:536-538` 无 dim 则 `continue`）。已确认 `visits_compare_state` 有 `state` dim（golden `:427-460` 带 `"name":"state","role":"dim"`）⇒ 该 PASS 必然产生；但**未**逐条枚举其它孪生。`[静态阅读]`
- **本方案不覆盖**：R1 产出端（契约已含两键，无需改）；R25 §6 的长尾决策；`compare` 的 `kind` 语义；事件契约文档（`agui-events.md`）。
- **R39（sc-mini 部署物/前端）**：本次只搜 `sc-mini` 仓库内 `*.go/*.py/*.json/*.sh`，**未**查仓外部署物。若 owner 知道下游另有读端，§1.4 结论需复核。
- **证据强度自评**：§1.2/§1.3 为 `[committed]` 全集（无截断）；§1.5 为 `[实跑]`；§2.2「无校验器」为 `[静态阅读]`+ 依赖清单（未见校验器依赖）。
