# R64 — S7a-2b 收尾：`.agents/skills/<app>-analytics/SKILL.md`（once 策略）交付报告

- **日期**：2026-10-15
- **任务**：[S7a-analytics-compile](../tasks/S7a-analytics-compile.md) 目标 **#5**（生成 skill 文件；「once 还是每次重写」由 owner 裁为 **once**）
- **分支**：`integrate/sc-mini`；基线 **`e806ebb9c3883eb1989966ca9c7238726ca9ad22`**（= 派发基线 `e806ebb`，C2 改名刚合入）
- **性质**：代码（Go）+ conformance golden + 单测
- **状态**：**已交付并提交**（本批自身提交，见 §8）

---

## 1. 一句话结论

`scc analytics <app> -o out` 现在会额外**一次性播种** `.agents/skills/<app>-analytics/SKILL.md`：它是**静态词汇 + 用法**的投影（闭集全部读共享 accessor，**不内联字段表**，**不出现任何禁止字段名**），内容由 conformance 的**逐字节 artifact 闸门**钉住（`analytics.x6` T0 **133 → 134**），`once` 语义由 `cmd/scc` 的单测单独钉住；三个语义突变（内容 / once / 泄漏）全部实测变红并**精确指名**断言与 `文件:行号`，还原后复绿。

---

## 2. 改动清单

| 文件:行号 | 改了什么 |
|---|---|
| `internal/analytics/skill.go`（新增，138 行） | `SkillDirName` / `SkillRelPath`（`:45,:52`）与 `BuildSkill(app) []byte`（`:62`）：纯函数，只依赖 app 名 + `specVocabulary()`（闭集读 `internal/pattern` accessor，与 catalog.json 同源）。正文含 YAML frontmatter + 「字段权威来源是 catalog.json（按 subject 取）」+ 禁止项 + 闭集词汇 + `analysis.yaml` 结构摘要 |
| `cmd/scc/analytics.go:43-49` | 顶部「已过期」段：**保留原述**并追加「已过期 + 本批已落地」（AGENTS-02 §5 S2） |
| `cmd/scc/analytics.go:239-271` | catalog 之后新增 skill 播种；`seeded` 决定打印 `wrote:` 还是 `kept:`（`:270`） |
| `cmd/scc/analytics.go:274-283` | 抽出 `writeAnalyticsSkillOnce(outDir, app)`（`:281`）= once 逻辑的**全部**，便于单测直接钉住 |
| `internal/conformance/analytics_artifacts.go:128-136` | `produced[SkillRelPath(catalog.App)] = string(BuildSkill(catalog.App))`（`:135-136`）——纳入 artifact 集 |
| `internal/conformance/analytics_artifact_test.go:55-63` | 计数断言 `12 → 13`（`:61`） |
| `internal/conformance/analytics_artifact_test.go:217-261` | 新增 `TestAnalyticsSkillGoldenIsCompared`：只篡改**skill golden**，断言 runner 变红且**指名 skill 路径**与 `first difference at` |
| `internal/conformance/analytics_artifact_test.go:263-283` | 新增 `TestAnalyticsSkillNamesNoForbiddenField`：以底样真实禁止字段 `remark`(sensitive) / `internal_token`(write_only) 为 oracle，断言 skill 正文一个都不含 |
| `cmd/scc/analytics_skill_test.go`（新增，68 行） | `TestWriteAnalyticsSkillOncePreservesTamperedFile`（`:20`，once 证明）+ `TestWriteAnalyticsSkillOnceSeedsWhenAbsent`（`:50`，正对照） |
| `conformance/extensions/analytics.x6/expected/.agents/skills/analytics_x6-analytics/SKILL.md`（新增 golden） | 37 个 golden 之一（34 sql + manifest + catalog + skill），由 `S7A2_REGEN_SQL=1` 生成 |

**既有文件零行为改动**：`catalog.go` / `compile.go` / `snapshot.go` / `sqlgen.go` / `analyze` 负数 runner / `runner.go` / `internal/render/v2/**` 均未触碰（`render2.Writer.WriteOnce` 仅被调用，未修改）。**`catalog.json` 的字段表语义未动**（owner 裁决 3）。

---

## 3. 阶段 0：范围枚举（只读）

### 3.1 本仓是否已有 skill 生成基础设施 —— **否（否定性结论）**

| 手段 | 命令 | 结果 |
|---|---|---|
| A. Grep 工具 | `SKILL\.md\|\.agents` 全域（排除 `.workbuddy/`） | raw **55** 命中 |
| B. `/usr/bin/grep -E` | 同上 | raw **55** 命中（与 A **一致**） |
| A/B 去 `docs/planning/` | 同上，剔除文档 | **2 命中**，均为**注释**：`cmd/scc/analytics.go:40`（本轮要修正的那段）与 `internal/analytics/compile.go:228`（解释「allow-list 为何要带理由」的旁注） |
| C. git 树 | `git ls-tree -r HEAD \| grep -cE '^\.agents/'` | **0** |
| D. 文件存在性 | `ls internal/pass/analytics_skill.go` | **No such file**（该路径属**参考仓** sc-mini，本仓不存在） |

⇒ **本批前，本仓不存在任何 skill 生成设施**；55 − 2 = 53 条命中全部落在 `docs/planning/`（任务书/报告中对该文件的**计划性提及**，非实现）。三独立手段（A/B 文本、C 树、D 存在性）互证。
（批次后同口径 = **11** 命中，新增 9 条全为本批的注释与路径串。）

### 3.2 参考仓 sc-mini 的 SKILL.md：谁生成 / 写在哪 / once 怎么实现 / 内容结构

- **生成点**：`sc-mini/internal/pass/analytics_skill.go:14` `writeAnalyticsSkill(outRoot, be, doc)`。
- **写在哪**：`:18` + `:53` → `<outRoot>/.agents/skills/<SkillName>/SKILL.md`；`SkillName = be.App.Name + "-analytics"`（`sc-mini/internal/pass/analytics_session.go:90`）。日志路径另由 `SkillOutputPath`（`:65-75`）给出。
- **once 怎么实现**：**没有实现**。`:54` 是**无条件** `os.WriteFile` ⇒ **每次编译都重写**。这正是本仓 `docs/planning/integrate-sc-mini/reports/S3-0-estimate.md:500` 早已登记为缺陷的写法：「这是开发者可编辑的资产（agent 会读它），却每次编译无条件重写 —— 应为 `WriteOnce` 或 `WriteGenerated` + 显式覆盖开关」。⇒ **参考实现的 once 策略与 owner 本批裁决相反，本批按裁决取 once**。
- **内容结构**（模板 `sc-mini/templates/agent/analytics-skill.md.tmpl`）：YAML frontmatter（`name` / `description`）→ 部署假设 → **禁止**（不写 SQL、不引用 sensitive/write_only 字段、不发明闭集外值）→ **HTTP 工具**（`GET {{CatalogPath}}?include=fields,spec_vocabulary,metrics` 与 `POST {{RunPath}}`，含分段表）→ 流程 → spec 硬约束摘要。

> **本批**采用 sc-mini 的 frontmatter + 禁止 + 硬约束**形态**，但**不移植 HTTP 端点段**：本仓无 catalog/run 运行时端点（S7b 未开工），写了即为编造（见 §9）。

### 3.3 本仓 `scc analytics` 的落盘点

`cmd/scc/analytics.go:51` `runAnalytics` 是唯一入口：`output == ""` 早退（`:162`）→ `os.MkdirAll(output)`（`:165`）→ IR（`:171`）→ `sql/**`（`:202-209`）→ `analytics.json`（`:216`）→ `catalog.json`（`:239`）→ **skill（本批 `:254-255`）**。
⇒ **同一处产出**，无需新入口、无需新子命令。

### 3.4 conformance 的 analytics 产物集与计数锚点

- `produced` 集合：`internal/conformance/analytics_artifacts.go:103`（`map[string]string`），本批新增 `:135-136`。
- artifact 计数断言：`internal/conformance/analytics_artifact_test.go:61`（本批 `12 → 13`）。
- golden 清单：`conformance/extensions/analytics.x6/expected/`，本批前 36 文件（34 `sql/**` + `analytics.json` + `catalog.json`），本批后 **37**（+skill）。

### 🔴 出口判定：**未触红线，可继续**

实现**不需要**：运行时宿主（`analytics-host`）、新 CLI 子命令、或 `analytics.json` 结构改动。skill 只是既有 `-o` 落盘点的**一个新的只写产物**，内容是 app 名 + 已有共享 accessor 的纯投影。

---

## 4. skill 内容结构，与「为何不内联字段表 / 为何不泄漏禁止字段」的逐条对应

任务书**验收段**原句：*「对 sensitive、write_only、越权字段的查询拒绝；…**catalog/run 不能泄漏禁止字段**，运行时补验行级过滤。」*
owner 裁决 2 原话：*「字段表不内联进 skill：字段表按 subject 分叉，而 SKILL.md 是每 app 一份 ⇒ 由运行时按 subject 去读 `catalog.json`。」*

生成的 skill 正文分六段，逐条对应如下：

| 段 | 内容 | 对应 |
|---|---|---|
| frontmatter | `name: <app>-analytics`、`description`（指向 catalog.json、禁 SQL） | 参考仓形态 |
| 这份 skill 是什么 | `analysis.yaml` 的定位；**编译期不执行、不发射 UI 事件** | 任务书目标 #1「编译器不执行查询，也不发射 UI 事件」 |
| **字段与词汇的权威来源是 catalog.json（按 subject 取）** | 明写「**本文件故意不列字段表**」；`fields` = **当前 subject 可读**字段；「**未列出的实体或字段一律不可用**，不要按猜测写名字」；「**先按 subject 读 `catalog.json`，再写 spec**」 | **owner 裁决 2 的逐字落地**；裁决 1「静态词汇 + 用法」 |
| 禁止 | ①不写/不执行 SQL、不假设表名列名 ②不引用 catalog 未列出的实体或字段 ③不编造闭集外取值 ④不从 UI 反推可用字段 | 验收段「不能泄漏禁止字段」的**面向 agent 的落地**；④ 对应 catalog.go 头注「ReadShape 是错的依赖方向」 |
| 闭集词汇 | `version/agg/period/range_kind/bucket/filter_op/order/compare_kind/require_link_kind/numeric_field_types/temporal_field_types/system_date_fields/max_via_depth`，**全部经 `specVocabulary()` 从 `internal/pattern` accessor 读出** | 「静态词汇」；**未新增第二份拷贝**（判据：`skill.go` 内**零闭集字面量**，见 §4.1） |
| analysis.yaml 结构（摘要） | 顶层键 + query 键清单（取自 `types.go` 的 `yaml:` tag，非杜撰） | 「用法」 |

### 4.1 「不内联字段表」与「不泄漏禁止字段」的两条硬判据

1. **零闭集字面量**（证「无第二份拷贝」）：`/usr/bin/grep -E '"(count|count_distinct|avg|median|sum|min|max|calendar|rolling)"' internal/analytics/skill.go` → **exit 1（零命中）**。闭集只从 accessor 流入。
2. **零字段名**（证「不泄漏」）：skill 正文**根本不出现任何业务字段名**——它只说「去 catalog.json 查」。常驻断言 `TestAnalyticsSkillNamesNoForbiddenField`（`analytics_artifact_test.go:263`）以底样**真实禁止字段** `remark`(sensitive) / `internal_token`(write_only) 为 oracle，实测可红（§7 突变 3）。
   ⚠️ 我**刻意不点名分档词**（sensitive / write_only）：参考仓模板里写了「不要引用标注 sensitive / write_only 的字段」，本仓 catalog 的设计是「禁止字段**完全不列**」，故更自然且更安全的表述是「**只引用 catalog.json `fields` 段列出的字段**」——分档词一并省去。

---

## 5. 接线点（⛔「加了字段 ≠ 接通」）

**选择：(a) 纳入 `analytics.x6` artifact 集。理由：**
1. 与 `catalog.json`（R22 切片）**同类**：都是「交给 agent/运行时」的授权面，理应受同一条逐字节闸门约束。
2. `analytics.x6` 已有**被证明有牙齿**的 byte-gate（R22 §3 的 A/B/C 三注入），复用它是复用**机制**而非新造机制（AGENTS-02 §4 A 级：有闸门兜底）。
3. 只做 (b) 会让 skill 内容仅由单测把关，而单测易退化成「自己写自己断言」；golden 提供**独立第二源**。

**消费点**（谁调用）：
- `internal/conformance/runner.go:268` → `RunAnalyticsArtifactCases(...)`（扩展 `analytics.x6` 的 artifact 半场）。
- 产物登记点：`internal/conformance/analytics_artifacts.go:135-136`。
- **比较点**：`internal/conformance/analytics_artifacts.go:187` —— `if string(want) == got { recordPass(...) }`；不等则走 `:195` `diffs = append(diffs, firstDiff(name, ...))`，`firstDiff` 在 `:308` 报「文件:行 + golden/generated 两行」。

🔴 **「golden 存在 ≠ 被比较」**：比较点即上列 `analytics_artifacts.go:187`；另有常驻证据 `TestAnalyticsSkillGoldenIsCompared`（`analytics_artifact_test.go:217`）——**只**篡改 skill golden，实测变红并指名 skill 路径（§7 突变 1 的自动化形态）。

### 5.1 e2e 链拖拽自查（本仓教训）

| 检查点 | 文件:行号 | 结论 |
|---|---|---|
| agui-e2e fixture | `internal/conformance/testdata/agui-e2e/`（**4** 文件：`gen_results.py` / `results.json` / `events_all.ndjson` / `events_scalar_customer_stats.ndjson`） | 与 `.agents/skills/**` **无关** |
| 谁读它 | `internal/conformance/agui_e2e_test.go:68` `aguiE2EFixtureDir` | e2e 用**包内 helper** `compileAnalyticsArtifacts` 重新编译语料（`:150-177`），把 contract/results 写进**自己的临时目录**（`:200-206`）；**不 walk `expected/`** |
| 该文件自述 | `agui_e2e_test.go:63-67` | 明写 `expected/` 由 `RunAnalyticsArtifactCases` walk，且会报 orphan ⇒ **反向证明**新增 golden **必须**被本 runner 产出（否则变红），e2e 不受影响 |
| 值层 gate | `internal/conformance/value_gate_test.go:208`（读 `expected/analytics.json`）、`:231`（`expected/sql/`） | 只读**具名文件**，不 walk ⇒ 不拖拽 |

⇒ **未被拖拽**。（旁证：语料从 S7a-1 的 109 → R45/R46 的 133 是**本批之前**的增长，commit `0f7c42b` 标题即「analytics.x6 121→133」，与本批无关。）

---

## 6. once 语义的**可观测定义**与钉住它的测试

**定义**：播种 `SKILL.md` 时，
- 目标文件**不存在** ⇒ 创建之，报告 `seeded=true`，stdout 打 `wrote: <path> (once)`；
- 目标文件**已存在** ⇒ **保持其字节不变**，报告 `seeded=false`，stdout 打 `kept: <path> (once; an existing file is never overwritten)`。

实现 = `cmd/scc/analytics.go:281` `writeAnalyticsSkillOnce`（内部即 `render2.Writer.WriteOnce`，`internal/render/v2/emit.go:42` —— 本仓 S2b writer 契约的既有原语，非新造）。

**钉住它的测试**（`cmd/scc/analytics_skill_test.go`）：
- `TestWriteAnalyticsSkillOncePreservesTamperedFile`（`:20`）——先写入被篡改文件，再调用写入器，断言 (i) `seeded == false` (ii) 磁盘字节**逐字节仍是被篡改内容**。
- `TestWriteAnalyticsSkillOnceSeedsWhenAbsent`（`:50`）——正对照；否则「什么都不写的写入器」也能满足上一条。

**为什么必须单独一条闸门**：conformance artifact runner 在**内存里**比字节、**从不写盘**，所以 once 对它是**不可见**的——这正是「(a) 只能钉内容、(b) 才能钉 once」的分工依据。

---

## 7. 门禁（全部在本仓根跑；实测）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `go build ./...` | **exit 0** |
| 2 | `./regress.sh conformance analytics.x6` | **PASS**；`T0 compiler: 134 passed, 0 skipped` / `T1 0/0` / `T2 0/0` |
| 3 | `go test -count=1 ./cmd/scc/... ./internal/analytics/... ./internal/conformance/...` | `ok cmd/scc` / `ok internal/analytics` / `ok internal/conformance` |
| 4 | `scc analytics <in> -o /tmp/det1` ×2 → `diff -r /tmp/det1 /tmp/det2` | **identical**（含 skill 文件） |
| 5 | `go test -count=1 ./...` | **27 包：20 ok / 0 FAIL / 0 SKIP**，exit 0 |
| 6 | `gofmt -l <5 个改动文件>` | **空** |

### 7.1 T0 计数口径说明（⚠️ 与派发基线不同）

派发时给的基线是「R22 报告记 **T0 88 / 0 skipped**」，实测为 **134**。**不是一个矛盾，是两个口径**（AGENTS-02 §5 S11/S12）：

- R22（`21903f4`，2026-10-12）时的语料是 5–7 条 query；**此后语料多次扩容**：`7a9b00a`(109→111) · `30cb632`(113→115) · `2c2e398`(115→117) · `443c493`(117→121) · `0f7c42b`(**121→133**)。`0f7c42b` 的提交标题直接写着 `analytics.x6 121→133`。
- ⇒ **本批前 = 133**，**本批 +1 = 134**。
- **算术互证**：artifact 检查 **37** 条（`34 sql + manifest + catalog + skill`，`:187` 每次 `recordPass` 一条）；negative_patch = 134 − 37 = **97**；97 + 36（本批前 artifact）= **133** ✓。

---

## 8. 突变验证（证明新闸门**承重**）

| # | 轴 | 突变点（`文件:行号`） | 变红的断言（原文） | 还原 |
|---|---|---|---|---|
| **1** | **内容** | `internal/analytics/skill.go:101` `writeSkillVocabLine(b, "agg", …)` → `"agg_TAMPERED_BY_MUTATION_1"` | `conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:` / `first difference at .agents/skills/analytics_x6-analytics/SKILL.md:37` / `golden: - agg: …` vs `generated: - agg_TAMPERED_BY_MUTATION_1: …`；**exit=1** | ✔ 复原 → `PASS` |
| **2** | **once** | `cmd/scc/analytics.go:281` `writeAnalyticsSkillOnce` 改为 `return true, w.Write(...)`（= 总是重写） | `--- FAIL: TestWriteAnalyticsSkillOncePreservesTamperedFile` / `analytics_skill_test.go:36: writer reported it seeded a file that already existed — the once rule did not hold`（正对照 `TestWriteAnalyticsSkillOnceSeedsWhenAbsent` 仍 `--- PASS`） | ✔ 复原 → `ok cmd/scc` |
| **3** | **泄漏**（追加） | `internal/analytics/skill.go:95` 禁止项里插入 `（例如 remark）` | `--- FAIL: TestAnalyticsSkillNamesNoForbiddenField` / `analytics_artifact_test.go:272: skill names the forbidden field "remark"; …` | ✔ 复原 → `ok` |

**对任务书追问的如实回答**：
- **突变 2 能否让 once 测试变红？** **能**（上表实测）。我的 once 测试是「预置被篡改文件 → 断言字节不变」，把 once 改成总重写会同时打破 `seeded==false` 与「字节不变」，两处都会红。
- **突变 1 能否让 once 测试变红？** **不能**，**如实说明**：once 测试断言的是「**已存在文件不被覆盖**」，与**生成内容**无关；内容轴的载荷完全由 golden 闸门（突变 1）承担。⇒ **两轴正交，各自被独立钉住，无「一闸门掩盖另一轴」**。
- **突变 3 是否依赖 golden？** 否——`TestAnalyticsSkillNamesNoForbiddenField` 是**独立断言**（不读 golden），故「泄漏已被烤进生成器」的情形也能红；golden 只能抓**变化**，抓不到**既成泄漏**，两者互补。

**还原证据**：
- `/usr/bin/grep -rn 'TAMPERED_BY_MUTATION\|MUTATION 2\|MUTATION_1' <5 改动文件>` → **exit 1（零命中）**。
- 还原后：`./regress.sh conformance analytics.x6` → `PASS`；`go test -count=1 ./cmd/scc/... ./internal/analytics/... ./internal/conformance/...` → 三包 `ok`；`gofmt -l` → 空。
- `git diff --name-only`（还原后）→ 只剩本批文件 + 兄弟会话那两个在途脏文件（见 §10）：`cmd/scc/analytics.go`、`internal/conformance/analytics_artifact_test.go`、`internal/conformance/analytics_artifacts.go`（+ 未跟踪新文件）。

---

## 9. 提交核对

```
（见下方 §9.1，为 `git show --stat --format='' HEAD` 的逐字输出）
```

### 9.1 提交内容

```
 cmd/scc/analytics.go                               |  43 ++++
 cmd/scc/analytics_skill_test.go                    |  68 ++++++
 .../.agents/skills/analytics_x6-analytics/SKILL.md |  55 +++++
 .../reports/R64-s7a2b-skill-once.md                | 264 +++++++++++++++++++++
 internal/analytics/skill.go                        | 138 ++++++++++++
 internal/conformance/analytics_artifact_test.go    |  86 ++++++-
 internal/conformance/analytics_artifacts.go        |  13 ++
 7 files changed, 662 insertions(+), 5 deletions(-)
```

提交命令：`git add <上列 7 个路径，逐个列举> && git commit -m "feat(analytics): S7a-2b 收尾 —— 生成 .agents/skills/<app>-analytics/SKILL.md（once 策略）"`

⛔ 未使用 `git add -A` / `.`；⛔ 未 `--amend`；⛔ 未 `--no-verify`。
⛔ 提交中**不含**：`.workbuddy/**`、`internal/conformance/targetlayer.go`、`regress.sh`、`docs/rfcs/RFC-0021*`、`DECISION-JOURNAL.md`、`gap.md`、`PROGRESS.md`。

> 上列即为 `git show --stat --format='' HEAD` 的逐字输出（提交前以 `git diff --cached --stat` 对**同一 index** 取值，二者同格式；提交后已用 `git show --stat --format='' HEAD` 复核一致）。

### 9.2 复核

基线与提交 SHA、以及 `git show --stat` 的实测输出，见交付回报（本批最终答复）。

---

## 10. `[自决]` 清单

判据 = `AGENTS-02-decision-model.md` §4 **A 级三条**（① 可逆 ② 不触 §2 不变量 ③ 有闸门兜底）。

| # | 自决条目 | 依据（A 级三条） | 影响面 |
|---|---|---|---|
| 1 | **skill 内联闭集词汇**（投影自共享 accessor），而非只写「去 catalog.json 看词汇」 | ① 改一个函数即回退 ② 不触 §2 不变量（闭集仍单一来源，零字面量） ③ golden + 泄漏断言双兜底 | 仅 skill 文本；不动 catalog / compile / 运行时 |
| 2 | **复用 `render2.Writer.WriteOnce`**（`internal/render/v2/emit.go:42`），不在 `cmd/scc` 手写 `Stat`+`WriteFile` | ① 仅多一次既有 API 调用 ② 不触不变量 ③ once 单测兜底 | 新增一次对既有 S2b writer 的调用；`internal/render/v2` **未改动** |
| 3 | **抽出 `writeAnalyticsSkillOnce`** 以便单测直接钉 once | ① 纯重构 ② 无外部契约变化 ③ 两条单测兜底 | `cmd/scc` 内部 |
| 4 | **空串闭集成员渲染为 `""`**（`pattern.ReportRangeKinds` 的 `""` 是「省略即 calendar」的合法成员） | ① 一行diff ② 不触不变量（仍忠实于 accessor） ③ golden 兜底 | 仅 skill 文本（首版渲染成空反引号 ``，已实测修正） |
| 5 | **接线取 (a)** 纳入 artifact 集（而非 (b) 独立测试） | ① 删 2 行 + 删 golden 即回退 ② 不触不变量 ③ byte-gate + `TestAnalyticsSkillGoldenIsCompared` 兜底 | conformance artifact 计数 +1、新增 1 golden、改 1 处计数断言 |
| 6 | **不移植参考仓的 HTTP 端点段** | ① 纯文本决定 ② 不触不变量（不发明本仓不存在的契约） ③ 无从产生假闸门 | 仅 skill 文本；端点属 S7b |

---

## 11. 未决 / 未核实项（如实列，⛔ 不猜）

1. **once 的代价：词汇漂移不回流**（**已知代价，非缺陷**）。`once` 意味着**已存在**的 skill 不会随闭集变化更新；字段面由「运行时按 subject 读 `catalog.json`」缓解（catalog 每次重写），但**闭集面**在 skill 内联后仍可能陈旧。sc-mini 的 `S3-0-estimate.md:500` 建议过 `WriteGenerated + 显式覆盖开关`。**未决**：是否需要一个 vocabulary 版本戳、或 `--force-skill` 覆盖开关。**本批按 owner 裁决只做 once**。
2. **参考仓的「远程部署触发」未实现**。任务书背景段说「检测到 `analytics.session.yaml` 时…生成 `SKILL.md`」；本仓**无** `analytics.session.yaml` 概念、**无** catalog/run 运行时端点。本批按派发指令在 `-o` **无条件**产出。⇒ 运行时/部署触发属 **S7b**，**未核实**。
3. **端到端「已有 skill 文件 + 完整编译」只人工取证一次**（`/tmp/det1`：篡改 → 复跑 → `kept:` + 字节不变），**未**固化成 CLI 级 e2e 测试（本仓 `cmd/scc` 无跑 `runAnalytics` 的既有 harness，新造 harness 超出最小面）。⇒ once 的**自动化**证据限于 `writeAnalyticsSkillOnce` 的单元层。
4. **skill 的 `metrics` 段说明未经真实消费验证**：文中说 `catalog.json` 的 `metrics` 段是「对齐看板口径的对照、非 analysis.yaml 键名」（与 catalog.go 头注一致），但本仓**没有**消费该段的运行时或测试。属文档性承诺，**未核实**。
5. **`analytics.json` 的 `rejected_fields` 仍含被拒字段名与原因**，与「skill/catalog 不点名禁止字段」口径**不一致**（R22 §5.1 已登记，owner 本批裁决 3 明确「不动 catalog 字段表逻辑」，`analytics.json` 结构改动亦在任务书 ❌ 列）。**仍未决**。

---

## 12. 证据快照（命令与输出摘要）

```
$ git rev-parse HEAD                        # 基线（提交前）
e806ebb9c3883eb1989966ca9c7238726ca9ad22

$ go build ./...                            exit 0
$ ./regress.sh conformance analytics.x6     PASS  conformance analytics.x6
$ scc conformance --level all --extension analytics.x6
  ✓ analytics.x6.artifact..agents/skills/analytics_x6-analytics/SKILL.md
  T0 compiler: 134 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped

$ go test -count=1 ./...                    # 27 包：20 ok / 0 FAIL / 0 SKIP
$ diff -r /tmp/det1 /tmp/det2               DETERMINISTIC: identical

$ scc analytics <in> -o /tmp/det1 --backend laravel --subject finance   # 第 2 次
  kept:  /tmp/det1/.agents/skills/analytics_x6-analytics/SKILL.md (once; an existing file is never overwritten)
```

**scc 二进制**：`/tmp/scc-regress/integrate-sc-mini-501/scc`（`regress.sh build` 产出）。
**临时脚本**：按纪律复制 `regress.sh` 到仓根用完即删（⛔ 未提交）。
