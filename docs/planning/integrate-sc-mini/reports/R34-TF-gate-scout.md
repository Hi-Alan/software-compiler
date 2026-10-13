# R34-TF-gate-scout —— T-F3（`duration`）真实门 + `compare` 剩余缺口 + `PRES-069` 取证

> **批次代号**：`t-f-scout`　**性质**：**只读**取证（仅新增本报告一个文件；⛔ 未改任何代码 / 契约 / golden / 既有文档；⛔ 未 `git add`/`commit`）
> **工作树**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（分支 `integrate/sc-mini`）
> **版本锚点**：`HEAD = 46d73b5`（2026-10-13）。⚠️ 工作区**在途**：`t-f1-link-days` 正改 `internal/analytics/sqlgen.go`、`internal/render/v2/target.go`、`templates/laravel.v2/target.v2.yaml`、`conformance/.../analytics.json` 等（见 §5.4 的 `git status`）。**凡引 HEAD 未在途文件的行走工作区；凡引在途文件（`sqlgen.go`）的行一律用 `git show HEAD:<file>` 实测并显式标注。**
> **只读参照**：`/Users/edo/Projects/sc-mini`（sc-mini 源）
> **环境警告（已实测）**：`which grep` = `/Applications/WorkBuddy.app/.../shim/brokered-bin/grep`（shim）。`printf 'foo\nbar\n' | grep 'foo\|bar'` → **exit 1（BRE 不支持 `\|`，静默假阴性）**；`/usr/bin/grep -E 'foo|bar'` → 两行都中。⇒ 本报告所有内容检索均用 **Grep 工具（ripgrep）** 或 **`/usr/bin/grep -E`**。

---

## 0. 停止条件与结论强度

**三问均给出结论 + `文件:行号` + 内嵌命令与输出；否定性结论全部双手段复验（§5）。** 已达成。

**证据等级标注（全文遵守）**：
- **直证**：亲自读到的代码 / 亲自跑出的命令输出。
- **推断**：由直证推出，显式标注「**推断**」并给出推断依据。
- ⛔ 未做端到端编译（遵守任务书禁止项）；⛔ 未把推断写成事实。

---

## 1. TL;DR

| # | 问题 | 结论 |
|---|---|---|
| **A** | `duration` 是否**规范级**变更 ⇒ 必须先立 RFC？ | **否（按本仓已写明的一切规则）**。分析与 sc-mini 的「temporal 加 BIR 类型」**不是同一 artifact 类**：后者改的是 `spec/02-kernel.md §2.4` + G14（appendix-b pending）+ `schemas/business.ir.schema.yaml`（Kernel 概念，`spec/08 §4.1` 第 1/6 项 ⇒ **MUST 走 RFC**）；`duration` 只是**分析语言（`analysis.yaml`）的 measure 字段**，该语言**不在 `spec/`、不在 `schemas/`、不在 appendix-b、无任何 accepted RFC 定义**（§2.1/§5.1 双手段）。⇒ **RFC 不是 T-F3 的门**；真实门是 **D-19 的排期（duration = ③）+ D-20 的日期差词汇落点 + 分层实现面**（§2.4）。「`PRES-066/068` 转正」**确证不是门**（§2.3）。 |
| **B** | `compare` end-to-end 仍差哪几项？ | **5 项**：① 孪生组装/克隆（`QueryIR` 深拷贝可行，本仓无设施）；② `applyCompareShift` 落点 = `sqlgen.go` 的窗口参数构造处 + 复用已有 `shiftBound`；③ `SQLQuery` 需加 `generated`/`compare_of` 两字段（agui-emit schema 已要求、本仓 struct 无）；④ **主查询回指孪生**（sc-mini `CompareLink{BaselineID}`，本仓 `SQLQuery` 无对应键，且不在 agui-emit schema 里 —— 需 owner 裁形态）；⑤ `year_ago` 需按 period 分流。详见 §3。 |
| **C** | `PRES-069` 是否同受牵连？ | **否（不被 compare 牵连）**。`PRES-069` 的 raiser 属于 **publish 面**（sc-mini `internal/analyticspublish/publish.go:46-81`，校验 `analytics.publish.yaml`）——其 `generated` 分支是「**发布输入**里引用了一条编译期生成的孪生」；`compare` 产孪生是**编译输出**，不产生 publish 输入 ⇒ **不必然加 raiser**。⚠️ 另有**测试耦合**：`internal/conformance/analytics_test.go:99-120` 现以「PRES-069 无人 raise」为哨兵，谁将来实现 publish 面并翻 Active，须同批改该哨兵。 |

**对 team-lead 两处推断的判定**：
- **发现 1（`PRES-066/068`「转正」不是输入门，是实现强制输出）**：**成立，未推翻**。见 §2.3。
- **发现 2（`compare` 平移前提已落地：逐边 `Bound`+`shiftBound` 是活代码）**：**成立，未推翻**。见 §3.1/§3.2。

---

## 2. A —— `duration` 的真实门

### 2.1 measure / column shape 是否被 artifact 冻结（逐个给 `文件:行号`）

**判定口径：有没有一份「本仓的」artifact 定义/冻结 `analysis.yaml` 的 `Measure` 形状？**

| artifact 族 | 是否定义 analysis measure 形状 | 证据（`文件:行号`） |
|---|---|---|
| `schemas/**`（6 个） | **否** | 仅 `backend.ir` / `business.ir` / `capability.ir` / `frontend.ir` / `presentation.spec` / `target.manifest` 六个 schema（`ls schemas/` 直证）；**无任何 analysis/analytics schema**（§5.1 双手段）。 |
| `*.schema.json`（唯一 = `cmd/agui-emit/analytics.schema.json`） | **定义的是「输出契约」，不是输入语言** | 该文件头 `:5` 逐字：`本项目 scc analytics 当前产出的 analytics.json 是本文件的同名但不同形的 artifact`。它**已**建模 `query.generated`（`:65-68`）、`query.compare_of`（`:69-72`）、`column.duration`（`:146-149`）——**这几个键是消费者契约，already-ready**。 |
| `templates/**` | **否（除在途的 link 词汇）** | `/usr/bin/grep -rniE 'analysis\|measure\|duration\|share_above' templates/*/target.v2.yaml templates/*/overlays/*.yaml` 全部命中均为 §5.2 所列：R27c 时态注释 + **`templates/laravel.v2/target.v2.yaml:152-166` 的 `t-f1` 在途 `storage.link` 词汇**。**无** analysis measure 字段定义。 |
| `internal/analytics/catalog.go` 闭集声明 | **声明分析语言的闭集清单，但是「读取」而非「冻结」** | `SpecVocabulary` 结构 `:76-96`；`specVocabulary()` `:204-220` 逐个从 `internal/pattern` / `types.go` 常量读。**analysis-only** 的仅 `Order` / `CompareKind` / `RequireLinkKind`（`:83-85`）。若 `duration` 引入 `pick`/`window` 新闭集，按同一纪律应在此列出（**实现动作，非 RFC 门**）。 |
| `spec/**` 规范正文 | **否** | 全 `spec/` 对 `analysis\|analytics\|duration` **仅 1 命中**：`spec/level-2-profile.md:169`（一句提到 `internal/analytics/window.go` 的 `LayoutDate`，是**时态存储格式的旁引**，不定义测量语言）。§5.1 双手段。 |
| `docs/planning/.../` 规范/RFC 文档 | **否** | 见 §2.2 与 §5.1：`docs/rfcs/` 中只有 `ADR-0001`、`RFC-0018`、`RFC-0023` 提到 analytics，**无一以分析语言为对象**。 |

**⇒ 直证结论：`analysis.yaml` 的 `Measure` 形状**（`internal/analytics/types.go:236-242`）**没有被 `spec/`、`schemas/`、`templates/` 或任何 accepted RFC 冻结**；它由本包自持（`types.go:11-24` 逐字：「What this package DOES own is the analysis-only vocabulary … the query order keys, the compare kinds, and the require (correlated EXISTS) forms. Those are declared here because they exist only in `analysis.yaml`」）。**⇒ 推断**：给 `Measure` 加 `Duration` 字段属该「analysis-only vocabulary」的**同类扩充**（与既有 `Per`/`Compare`/`Require.Link` 同族），而非 Kernel/规范级新增。

### 2.2 先例（决定性）：规范级新增走的是哪条链

> ⚠️ **先更正一处归属**（不改变结论方向，但影响范式引用）：team-lead 记忆为「T-E 给 BIR 加 `date`/`datetime`，提交 `7a9b00a`」。**实测 `7a9b00a` 只改了语料，未碰 BIR runtime**——

```
$ git show --stat 7a9b00a
 feat(analytics): T-E 语料时态解禁 —— BIR 0.5 + Visit.visited_on 正例（visits_by_month）；单跑 109->111；e2e fixture 同步
 .../analytics.x6/expected/analytics.json          |  52 ++
 .../analytics.x6/expected/catalog.json            |   6 +
 .../expected/sql/visits_by_month.mysql.sql        |   8 +
 .../expected/sql/visits_by_month.sqlite.sql       |   8 +
 .../extensions/analytics.x6/input/analysis.yaml   |  27 +-
 .../extensions/analytics.x6/input/business.ir.yaml|  21 +-
 conformance/extensions/analytics.x6/manifest.yaml |  34 +-
 .../reports/R30-TE-analytics-unblock.md           | 277 ++++++++++
 internal/conformance/agui_e2e_test.go             |   4 +-
 .../conformance/testdata/agui-e2e/events_all.ndjson | 3 +
 .../conformance/testdata/agui-e2e/results.json    |   6 +
 internal/conformance/testdata/agui-e2e/gen_results.py | 20 +-
 12 files changed, 435 insertions(+), 31 deletions(-)
```

**真正给 BIR 加类型的是 `T-B = 9f2a6fe`**（`git show --stat 9f2a6fe` 实测）：

```
 .../invalid-kernel/expected/diagnostics.json       |   2 +-
 .../reports/R28-TB-implementation.md               | 384 +++++++++++++
 internal/bir/capabilities_test.go                  |   4 +-
 internal/bir/field_types.go                        |  75 ++-
 internal/bir/field_types_test.go                   | 126 +++++
 internal/bir/types.go                              |   3 +-
 internal/bir/validate.go                           |  11 +-
 schemas/business.ir.schema.yaml                    |  11 +-
 spec/02-kernel.md                                  |   2 +-
 spec/appendix-b-open-decisions.md                  |  10 +-
 spec/level-2-profile.md                            |  32 +-
 11 files changed, 640 insertions(+), 20 deletions(-)
```

**范式（既有流程，逐字取证）**——`RFC-0023` §6 头部 `:190-195`：

> 仓库流程（已由 lead 核实）是：`draft`（RFC 文件 + README + 报告）→ `accept`（RFC 状态 + README + 跨 RFC 更正，**无 spec、无 schema**）→ `implementation`（**spec 正文 + schemas + 报告，一起**）。

且 RFC-0023 的**触发依据**是「Kernel 新概念」——`RFC-0023 §2.1 :58-63` 逐字：「按 `spec/08-versioning-and-evolution.md` §4.1，这同时命中两项 MUST 走 RFC 的条件：第 1 项『Kernel 新概念（02-kernel）』与第 6 项『appendix-b 中登记的任何开放决策』。**因此本变更 MUST 走 RFC，不能顺手落在实现批次里。**」

**⇒ 范式反推**：走 RFC 的是「新增 **Kernel 字段类型**（`spec/02-kernel.md §2.4` 的类型表 + G14 appendix-b 开放决策 + `schemas/business.ir.schema.yaml`）」这一**类**变更。它改的 artifact 是 **`spec/**` + `schemas/**` + `internal/bir/**`**。**`duration` 不改任何一项**（§2.1 已逐个证否）⇒ **不在该范式覆盖范围内**。

**旁证（同族先例，无 RFC）**：`compare` kinds / `require`（correlated EXISTS）/ `order` keys 三项 analysis-only 词汇**已在本仓语言中存在**（`types.go:39-71`、`:97-98`、`:101-125`），且**全仓无任何 RFC 以它们为对象**（§5.1）。若「加 analysis 语言字段」需 RFC，它们早该有。

### 2.3 `PRES-066/068` 的「转正」确证不是门（复核 team-lead 发现 1）

**直证**：
- `internal/diagnostic/codes.go:288-289`：`PRES-066` / `PRES-068` 均 `Status: StatusReserved`。
- `internal/diagnostic/codes.go:259-267` 逐字：「`StatusActive = the code is raised somewhere; StatusReserved = the number is allocated and its meaning is fixed, but nothing raises it yet`」。
- `internal/diagnostic/analysis_codes_test.go:154-204`（`TestActiveAnalysisCodesHaveARaisingSite`）：`:184-200` 扫全仓非测试 Go 源码，Reserved 码**出现即 `t.Errorf`**，仅排除 `codes.go` 与 `analysis_codes_test.go` 自身两处「命名而非 raise」的合法点；`:155-160` 注释逐字：「What must not happen is a Reserved code gaining a raiser, because that is the drift PAT-RPT-028 exhibited」。

**⇒ 结论（与 team-lead 发现 1 一致，未推翻）**：`duration` 落地并 raise 这两码后，`Status` **必须**同提交改 `Active`，否则测试变红。「转正」是**实现的同批机械动作**，**不是独立裁决项、更不是输入门**。team-lead 的边界注（「不 validation、只 lowering」可让它们保持 Reserved）也成立：`PRES-066` 的含义就是 duration 值合法性校验，与 duration 落地是同一件事。

### 2.4 `duration` 的**真实门**：分层改动清单（`文件:行号`）

sc-mini 侧形状（只读参照）：`SC/internal/analytics/types.go:176-199` —— `Measure.Duration *MeasureDuration`(`:181`)、`Measure.ShareAbove *int`(`:182`)、`MeasureDuration{From DurationFrom; ToField string}`(`:186-190`)、`DurationFrom{Entity,Correlate,DateField,Pick,Window}`(`:192-199`)；闭集 `DurationPickMin="min"`/`DurationWindowAll="all"`(`:86-91`)。

| 层 | 要改什么 | 本仓落点 `文件:行号` | 性质 |
|---|---|---|---|
| **语言/结构** | `Measure` 加 `Duration *MeasureDuration`（+ `ShareAbove`）；新增 `MeasureDuration`/`DurationFrom`；新增 analysis-only 闭集 `pick`/`window` | `internal/analytics/types.go:236-242`(`Measure`)、`:39-71`(既有闭集常数范式) | 新增 analysis-only 词汇（**同类先例：`:97-98` `Compare`、`:101-125` `Require/Link`**） |
| **IR** | `MeasureIR` 加 `DurationIR` 等；在 measure 组装处填充 | `internal/analytics/compile.go:130-151`(`MeasureIR`)、填充 `:347-354` | 传输载体 |
| **校验** | `measure.Duration` 合法性 ⇒ raise **`PRES-066`**；与 `per`/`filter` 冲突 ⇒ **`PRES-068`**（并同批翻 `Active`） | `internal/analytics/validate.go:404`(`validateMeasures`，此处 `:437-461` 是 agg 分支)、`:471`(`validateMeasurePer` 范式) | 新增校验 + 机械翻状态 |
| **词法（跨层）** | date-diff（日期差）拼法——**本包不得自持引擎词法** | 接口 `internal/analytics/sqlgen.go`(**HEAD `:61-76`** `SQLVocabulary`)；实现 `internal/render/v2/target.go`；词汇表 `templates/laravel.v2/target.v2.yaml` 的 `storage:` 段 | **正是 D-20 已裁决的落点**（见下） |
| **渲染** | measure 表达式（`MIN(相关实体日期)` join + `AVG(日期差)`；median 内联；`share_above` 走 `AVG(CASE…)`）；输出列加 `duration:boolean` | 表达式 `internal/analytics/sqlgen.go`(**HEAD `:686`** `func (b *sqlBuilder) measure`)、`:565`(`buildWholeQuery`，median 单语句)；列投影 `columnsOf`(**HEAD `:384-407`**)、结构 `SQLColumn`(**HEAD `:153-179`**，**现无 `Duration` 字段**) | 新增 |

**D-20 落点的实证（在途 `t-f1` 已示范同型）**：`templates/laravel.v2/target.v2.yaml:152-166` 新增 `storage.link.within_days_before_close.{sqlite,mysql}`；`internal/render/v2/target.go`（`git diff` 实测）新增 `Target.LinkExpr(kind, dialect)` 方法——**缺 kind/缺 dialect 臂 = 构建失败**。`duration` 的日期差词汇应照此补 `storage.<date-diff>` + 对应接口方法（D-20 裁决原文：`DECISION-JOURNAL.md` D-20「接口加方法 + target 侧实现」）。

**⇒ 真实门的最终判定**：
1. **不是 RFC**（§2.1/§2.2 直证；无任何 written trigger 覆盖分析语言）。
2. **不是 owner 裁决**（§2.3）。
3. **是**：**D-19 排期（`duration` 排 ③，在 `link_days`、`per` 之后）+ D-20 的日期差词汇落点 + 上表五层的实现收敛**。
4. ⚠️ **诚实边界（推断）**：若 owner **主动选择**把分析语言当作规范面来治理，则 RFC 会是其载体；但**本仓已写明的规则**（`spec/08 §4.1` 六项触发、`ADR-0001:1315`「引入**已 accepted 规范**未定义的语义须先立 RFC」）**均不覆盖**它——分析语言**没有** accepted 规范。⇒ 「必须先立 RFC」这一前置，**在本仓事实下不成立**。

---

## 3. B —— `compare` 剩余缺口清单

### 3.0 已确证的前提（team-lead 发现 2，未推翻）

`internal/analytics/window.go` 由 **`r26-shape = 55978a7`（2026-10-13 03:26:10）** 引入（`git log --diff-filter=A -- internal/analytics/window.go` 唯一命中）。它提供：
- `window.go:33-40` `type Bound{Anchor,Years,Months,Days}`；
- `window.go:62-97` `windowBounds(w *WindowIR) (from, to Bound)`（逐边）；
- `window.go:103-115` `shiftBound(b Bound, period, offset)`（含 `b.Months += offset` / `b.Years += offset`，**正是 sc-mini `applyCompareShift` 所改字段**）；
- 活代码消费：`sqlgen.go`(**HEAD `:504`**) `from, to := windowBounds(win)` ⇒ 装入两个 `SQLParam.Bound`（**HEAD `:509-511`**）。

**R26 报告（`a626d7e`，2026-10-13 03:09:51）写「本仓无此结构」时为真，16 分钟后被 `r26-shape` 推翻**（§46.2 的依据在此确证）。

### 3.1 缺口①：孪生查询克隆（`QueryIR` 深拷贝可行性）

- **现状：本仓无任何孪生设施**（§5.3 双手段：Go 源码内 `Generated`/`CompareOf`/`compare_of` **零命中**；`_prev` 仅 `validate.go:582` 一条 id 冲突检查）。
- sc-mini 范式：`SC/internal/pass/analytics.go:33-44` 组装孪生（`twin := cloneQueryPlan(qp)` → `ID=id+"_prev"` → `Generated=true` → `CompareOf=q.ID` → `Compare=nil` → `applyCompareShift(&twin, kind, w)`）；`cloneQueryPlan` 在 `SC/internal/pass/analytics.go:562-573`，逐切片拷贝 `Select/GroupBy/Joins/Where/Requires/Order/Params/Rows`。
- **本仓可行性（直证）**：`QueryIR`（`compile.go:23-59`）的复合字段为切片（`Measure`/`Keys`/`Dims`/`Requires`/`Fields`）+ 指针（`Window`/`Compare`/`Limit`）；`DimensionIR`(`:62-90`) 含切片 `Via`/`Jumps`/`Keys`；`RequireIR`(`:104-120`) 含指针 `Window`/`Link`；`MeasureIR`(`:130-151`) 含切片 `Filter`。⇒ **与 sc-mini 同型，逐切片深拷贝即可**；`Compare` 置 nil、`Window` 无需改（平移在 SQL 参数层做，见 3.2）。
- **落点**：孪生若照 sc-mini 在**编译期**产出，则加在 `Compile`/`compileQuery` 循环（`compile.go:231-251` / `:282-382`）；`QueryIR` 需加 `Generated`/`CompareOf` 两字段（`compile.go:23-59`）。

### 3.2 缺口②：`applyCompareShift` 的落点

- sc-mini `SC/internal/pass/analytics.go:575-598`：遍历 twin 的 Params，对 `Name ∈ {from,to}` 的 `Bound` 做 —— `previous` ⇒ `shiftBound(b, w.Period, -1)`；`year_ago` ⇒ `period==month` 时 `b.Months -= 12`、`period==year` 时 `b.Years -= 1`。
- **本仓落点**：`sqlgen.go`(**HEAD `:503-516`** `func (b *sqlBuilder) windowPredicates`) —— 它在 `:504` 调 `windowBounds(win)` 拿到逐边 `Bound`，再在 `:509-511` 装入 `SQLParam`。**`shiftBound`（`window.go:103-115`）已具备所需全部算术**，compare 只需在装参前对 `from`/`to` 各调一次 `shiftBound`（`year_ago` 走 `shiftBound(b,"month",-12)` 或 `shiftBound(b,"year",-1)`，与 sc-mini 的字段级改法等价）。
- **替代路线（推断，需 owner 裁）**：`WindowIR.Offset` 已存在且 `windowBounds:92-95` 会对 `w.Offset` 调 `shiftBound` ⇒ 可给孪生一份 **Offset 平移后的 `WindowIR`**（`previous` ⇒ `Offset += -1`；`year_ago`+`period:month` ⇒ `Offset += -12`；`year_ago`+`period:year` ⇒ `Offset += -1`），**无需新函数**。两条路线都成立，**未替 owner 选**（`validateCompare` 已保证 compare 只配 calendar 且非 `all`，见 `validate.go:552-563`，故 offset 语义可用）。

### 3.3 缺口③：契约键 `generated` / `compare_of`

- **消费者契约已就绪**：`cmd/agui-emit/analytics.schema.json:65-72` 已定义 `query.generated`(boolean) 与 `query.compare_of`(string)。
- **本仓产出侧缺**：`SQLQuery`（**HEAD `sqlgen.go:180-211`**）**无**这两个字段 ⇒ 需加 `Generated bool \`json:"generated,omitempty"\`` / `CompareOf string \`json:"compare_of,omitempty"\``，并在 `GenerateSQL`/`generateQuery` 填充。⚠️ agui-emit schema 的 query 是 `additionalProperties:false`（`:21`）——不加这两个键，孪生查询就**表达不了它是孪生**；加键则**必须在 schema 允许集内**（已是）。

### 3.4 缺口④：主查询回指孪生（sc-mini `CompareLink`，**形态待裁**）

sc-mini 在主查询上挂 `qp.Compare = &tir.CompareLink{Kind, BaselineID: twin.ID}`（`SC/internal/pass/analytics.go:40-43`）。**本仓 `SQLQuery` 无对应键，且 `agui-emit` schema 也没有 `compare_link`/`baseline` 之类的键**。⇒ 这一项**不是纯 port**：要么本仓以其**有意超集**键发出（与 `files`/`subject`/`entity` 同族，见 R26-shape §5.3 的类别 ①），要么裁掉。**属 owner 形态裁决，非实现细节。**（现 `CompareIR{Kind}` = `compile.go:162-165`，`validateCompare` 已校验 `Kind`/窗口/limit/bucket 组合 = `validate.go:537-589`。）

### 3.5 缺口⑤：`year_ago` 的 period 分流

sc-mini `applyCompareShift` 对 `year_ago` **按 `w.Period` 分流**（month→-12M、year→-1Y）；`validateCompare:572-579` 已把 `year_ago` 限制到 `period ∈ {month,year}`。⇒ 平移函数必须同时拿到 `Kind` **和** `Period`（直接来自 `QueryIR.Window`）。**不是新缺口，是 3.2 的实现约束。**

### 3.6 自 R26 报告之后 `internal/analytics/` 的提交史（`git log --format` 实测）

```
a626d7e 2026-10-13 03:09:51  docs(reports): R26-analytics-capability … (R26 报告落库)
───────────────────────────  以下为 R26 报告之后的 internal/analytics 提交 ───────────────────────────
55978a7 2026-10-13 03:26:10  feat(analytics): 产出对齐 sc-mini 6-4 契约(形态1-8) … 窗口求值在 analytics 轨内自持(不依赖 lower)   ← 引入 window.go
b1e2d24 2026-10-13 03:52:20  fix(analytics): count_distinct/min/max 引用字段渲染物理外键列 …
9878c4c 2026-10-13 09:31:51  fix(analytics): T-H —— window 参数 kind/layout 按锚点 BIR 类型取 …
```

`window.go` 引入意图（文件头 `:5-19` 逐字）：是 reporting 轨 `reportingWindowBounds + shiftBound`（`internal/lower/reporting.go:115-166`）的**行为级移植**，**故意自持不 import**（服从「不跨轨 import」）。

---

## 4. C —— `PRES-069` 是否同受 compare 牵连

**直证（sc-mini 侧 raiser 的确切位置与语义）**：`SC/internal/analyticspublish/publish.go:46-81` 的 `Validate(doc *Document, …)` 校验的是 **`analytics.publish.yaml`**（publish 文档），其 `generated` 分支在 `:78-80` 逐字：

```
if q.Generated {
    bag.Errorf(diagnostics.PRES069, …,
        "publish query %q is a generated compare twin; omit or use the main query", id)
}
```

**⇒ 语义判定**：`PRES-069` = 「**publish 输入**里的一条查询 id 缺失/重复/是编译期生成的孪生/不在契约中」。它检查的是「**你要求发布哪条查询**」，**不是**「编译器产出了哪条查询」。compare 的孪生产出是**编译输出**（进入 `analytics.json` 的 `generated:true` 条目），**不构成 publish 输入**。

**⇒ 结论：`compare` 的实现不必然要给 `PRES-069` 加 raiser，故不同受发现 1 的强制约束。** `PRES-069` 的 raiser 属 **publish 面**（本仓尚未建；`catalog.go` 只是 S7a-2b 切片 1 的 `catalog.json` 投影，无 publish/run 校验；见 `tasks/S7a-analytics-compile.md:15` 的远程发布描述与 `PROGRESS.md` §24 的 `S7a-2b` 余项）。

**⚠️ 但有一条必须登记的耦合（无论谁做 publish）**：`internal/conformance/analytics_test.go:99-120` 用 `PRES-069` 作为「**无人 raise 的哨兵码**」（`:102` 注释逐字：`PRES-069 is registered but nothing raises it, so no case can expect it`）。将来**若**实现 publish 面并 raise/翻 Active `PRES-069`，该测试的哨兵必须同批换码，否则 `TestAnalyticsRunnerFailsOnTheWrongExpectedCode` 会假绿失败。**这属 publish 批的连带项，不属 compare。**

---

## 5. 否定性结论的双手段复验（命令与输出内嵌）

> 判据：「没采到 ≠ 不存在」。⛔ 不用 shim `grep`（BRE `\|` 假阴性，§0 已实测）。

### 5.1 本仓无「分析语言」规范/schema（两种独立检索）

```
① 手段 A —— Grep 工具（ripgrep）
   Grep(pattern="analys|analysis|duration", path="spec/", output_mode="content", -i)
   → 仅 1 命中：spec/level-2-profile.md:169（旁引 internal/analytics/window.go 的 layout 常量）

② 手段 B —— /usr/bin/grep -E
   $ /usr/bin/grep -rn -iE 'analysis|analytics|duration' spec/
   spec/level-2-profile.md:169:   constants at `internal/analytics/window.go`'s `LayoutDate` / `LayoutDateTime`).
   (rc=0)
```

```
① 手段 A —— find
   $ find . -path ./.git -prune -o -iname '*analysis*schema*' -print
   （无输出）

② 手段 B —— /usr/bin/grep -E
   $ /usr/bin/grep -rnE 'analysis\.schema|analysis_schema|AnalysisSpecSchema' --include='*.go' --include='*.yaml' --include='*.json' . | grep -v vendor
   （无输出）
```

**⇒ 一致：本仓无 analysis 输入 schema；`spec/` 不定义分析语言。**

### 5.2 `templates/**` 无 analysis measure 词汇

```
① 手段 A —— /usr/bin/grep -E
   $ /usr/bin/grep -rniE 'analysis|measure|duration|share_above' templates/*/target.v2.yaml templates/*/overlays/*.yaml
   templates/gin.v2/target.v2.yaml:90:    # … R27c measured that TEXT's lexicographic order …
   templates/laravel-cap.v2/target.v2.yaml:78:    # DATETIME. R27c measured both —
   templates/laravel.v2/target.v2.yaml:71:    # DATETIME. R27c measured both —
   templates/laravel.v2/target.v2.yaml:152:  # --- analysis row-relative link vocabulary ---   ← t-f1 在途
   templates/laravel.v2/target.v2.yaml:158/162: （同上注释续行）
   (rc=0)

② 手段 B —— 确认上述 152-166 是 t-f1 在途改动（非 HEAD）
   $ git diff --stat -- templates/laravel.v2/target.v2.yaml internal/analytics/sqlgen.go
    internal/analytics/sqlgen.go        | 58 ++++++++++++++++++++++-------
    templates/laravel.v2/target.v2.yaml | 18 ++++++++++++
    2 files changed, 65 insertions(+), 11 deletions(-)
```

**⇒ 除在途的 link 词汇外，`templates/**` 不含任何 analysis measure 字段定义。**

### 5.3 本仓无 `Generated`/`CompareOf`（孪生标记）

```
① 手段 A —— /usr/bin/grep -rnE
   $ /usr/bin/grep -rnE '\bGenerated\b|\bCompareOf\b' --include='*.go' internal/ cmd/
   internal/render/v2/action_controller_test.go:97: … "app/Http/Controllers/Generated/ActionController.php"
   internal/render/v2/context_service_test.go:18/91/106/110/111/124: （PHP 目录名 Generated/，与 analytics 无关）
   （无任何 internal/analytics 命中）

② 手段 B —— /usr/bin/grep -rnE
   $ /usr/bin/grep -rnE 'compare_of|CompareOf' --include='*.go' internal/ cmd/
   （无输出）
```

**⇒ 一致：Go 源码内无孪生标记设施。**

### 5.4 工作区在途改动（版本锚点的诚实交代）

```
$ git status --short
 M conformance/extensions/analytics.x6/expected/analytics.json
 M conformance/extensions/analytics.x6/input/analysis.yaml
 M internal/analytics/sqlgen.go
 M internal/analytics/sqlgen_test.go
 M internal/conformance/agui_e2e_test.go
 M internal/conformance/testdata/agui-e2e/events_all.ndjson
 M internal/conformance/testdata/agui-e2e/results.json
 M internal/render/v2/target.go
 M templates/laravel.v2/target.v2.yaml
?? .workbuddy/skills/scc-lowcost-regress.zip
?? conformance/extensions/analytics.x6/expected/sql/visits_linked_prior.mysql.sql
?? conformance/extensions/analytics.x6/expected/sql/visits_linked_prior.sqlite.sql
```

⇒ **`internal/analytics/sqlgen.go` 在途**（`t-f1` 加 `SQLVocabulary.LinkExpr` + 删 link 拒绝块）。**本报告对 `sqlgen.go` 的行号一律取 HEAD**（`git show HEAD:internal/analytics/sqlgen.go | grep -nE …` 实测）：

```
$ git show HEAD:internal/analytics/sqlgen.go | /usr/bin/grep -nE 'S7a-2 pending|if m\.Per|if q\.Compare|if r\.Link|windowBounds\(win\)|type SQLVocabulary|func \(b \*sqlBuilder\) measure'
61:type SQLVocabulary interface {
323:        if m.Per != "" {          # per 拒绝块 323-327
329:    if q.Compare != nil {          # compare 拒绝块 329-333
335:        if r.Link != nil {         # link 拒绝块 335-340
504:    from, to := windowBounds(win)
686:func (b *sqlBuilder) measure(m MeasureIR) (string, error) {
```

（与 team-lead §46.5 表一致：`compare` = `:329-333`、`link` = `:334-340`。`per` 块起始实测 `:323`。）

---

## 6. 对 team-lead 三问的直答（一段话版）

**T-F3（`duration`）的真实门**：**既不是「Reserved 码转正」（那是实现强制输出，`codes.go:259-267` + `analysis_codes_test.go:184-200` 确证），也不是「先立 RFC」**——分析语言（`analysis.yaml` 的 `Measure`，`internal/analytics/types.go:236-242`）不被 `spec/`、`schemas/`、`templates/`、`catalog.go` 闭集或任何 accepted RFC 冻结（双手段 §5.1；`spec/` 全库仅 `level-2-profile.md:169` 一处旁引）；RFC 覆盖的是 **Kernel 字段类型**这一类变更（`RFC-0023 §2.1` + `T-B 9f2a6fe` 改 `spec/02-kernel.md`+`schemas/business.ir.schema.yaml`），**`duration` 不属该类**。真实门 = **D-19 排期（duration = ③）+ D-20 的日期差词汇落点（`sqlgen.go` HEAD `:61-76` 接口加方法 + `templates/laravel.v2/target.v2.yaml` 的 `storage:` 段，照 `t-f1` 已示范的 `storage.link`/`LinkExpr` 同型）+ 五层实现面**（语言 `types.go:236-242` · IR `compile.go:130-151/347-354` · 校验 `validate.go:404` 且 raise `PRES-066/068` · 词法 `sqlgen.go:61-76`+target · 渲染 `sqlgen.go` HEAD `:686`/`:384-407`+`SQLColumn` 加 `duration`）。

**`compare` 还差的项**（点名文件）：① 孪生克隆设施（本仓无，`QueryIR` 深拷贝可行，`compile.go:23-59`/`:231-251`）；② `applyCompareShift` 落点（`sqlgen.go` HEAD `:503-516` 的窗口装参处，复用已存在的 `window.go:103-115` `shiftBound`，或走 `WindowIR.Offset` 替代路线）；③ `SQLQuery` 加 `generated`/`compare_of`（HEAD `:180-211`；`cmd/agui-emit/analytics.schema.json:65-72` 已要求）；④ 主查询回指孪生（sc-mini `CompareLink{BaselineID}` `SC/.../pass/analytics.go:40-43`，本仓与 agui-emit schema 均无，**形态待 owner 裁**）；⑤ `year_ago` 按 period 分流的实现约束（对应 `validate.go:572-579`）。且 **`compare` 的拒绝点 `sqlgen.go` HEAD `:329-333`（"needs a second window binding"）所缺之物，正是 §3.0 已确证的逐边 `Bound`** —— 前提已落地，未推翻你的发现 2。

**你对发现 1 / 发现 2 的推断**：**两条均成立，均未被推翻**。补充一条与发现 1 同族的实证：`PRES-069`（`codes.go:290`，含义含 `generated`）**不**被 compare 牵连——它的 raiser 属 publish 面（`SC/internal/analyticspublish/publish.go:46-81` 校验 `analytics.publish.yaml`，`generated` 分支在 `:78-80`），compare 产孪生是编译输出、不产生 publish 输入 ⇒ **不必然加 raiser**；仅当将来实现 publish 面时才需同批把我们仓库的哨兵测试 `internal/conformance/analytics_test.go:99-120` 换码。

---

## 7. 未完成 / 不确定项（如实登记）

1. **未端到端编译**（遵守禁止项）；§2.4/§3 的「落点」为静态阅读结论，**强度上限 = 倾向/推断**，非实现承诺。
2. **未替 owner 选路线**：§3.2 的「直接 shift Bound」vs「改 WindowIR.Offset」两条平移路线、§3.4 的「是否发出回指键」均**保留为选项**。
3. **`duration` 的渲染层细节**（median 内联的对齐规则、`share_above` 的 `AVG(CASE…)` 形态）**未逐行为核对**——属实现批的验收项，本报告只给落点。
4. **`compare` 的 `year_ago` 与既有 `offset` 共存语义**未被裁决：`validateCompare` 只保证 calendar/非-all，**主查询自带 offset 时孪生的合成为加法** —— 属实现约束，未测试。
