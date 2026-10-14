# R45 · `T-F7`：`compare`（基线孪生查询）落地 lowering

- **批次**：`r45-tf7-compare`（`integrate-sc-mini`，分支 `integrate/sc-mini`）
- **裁决依据**：`DECISION-JOURNAL.md` **`D-26`**（逐字落地；⛔ 未改形态）
- **状态**：实现 + 单测 + 语料/golden + E1–E4 全部完成；`analytics.x6` 单跑 **121 → 133**（全绿）
- **唯一可改域**：`internal/analytics/**`、`cmd/scc/**`、`conformance/extensions/analytics.x6/**`、本报告
  - `cmd/scc/**` **未改动**（无需改：CLI 走的是 `analytics.Compile` → `analytics.GenerateSQL`，孪生在 compile 层已成形）
  - ⛔ 未触碰 `internal/conformance/**`、`cmd/agui-emit/**`、`templates/**`、`schemas/**`、`internal/diagnostic/**`、其余五扩展

---

## §0 与任务书的出入（含 10 条锚点事实的复核结果）

复核 `HEAD = 443c493`（亲读）。**10 条中 9 条逐字相符，1 条行号有 1 行偏移**：

| # | 任务书事实 | 实测 | 结论 |
|---|---|---|---|
| 1 | `type Compare struct { Kind string }`（无 Offset） | `types.go:219-222`「`type Compare struct {` / `Kind string` / `}`」 | ✅ 逐字相符 |
| 2 | `type Window struct { Kind, Period, WindowDays, Offset }` | `types.go:224-231` | ✅ 逐字相符 |
| 3 | `type CompareIR struct { Kind string }` | `compile.go:205-208` | ✅ 逐字相符 |
| 4 | 装配处 `if q.Compare != nil { out.Compare = &CompareIR{...} }` @ `compile.go:382-384` | **实际 `compile.go:383-385`**（块首 `if` 在 383，非 382） | ⚠️ **行号 +1 偏移**，代码内容逐字相符（仅锚点行号需更正） |
| 5 | `validateCompare`（`PRES-046` 七条 + `:671-679` year_ago 限 month/year + `:680-686` 预留孪生 id `q.ID+"_prev"`） | `validate.go:633-688`；year_ago `:671-679`；孪生 id `:680-686`（`twin := q.ID + "_prev"`） | ✅ 逐字相符 |
| 6 | `windowBounds` 两侧同移（含注释「shifts From and To ALIKE」） | `window.go:59-61`（注释）/ `:92-95`（同移） | ✅ 逐字相符 |
| 7 | `shiftBound`：day `+offset` / week `+7*offset` / month `Months+=offset` / year `Years+=offset` | `window.go:103-115` | ✅ 逐字相符（负 offset = 向过去） |
| 8 | compare 在 `TestUnloweredShapesAreRefusedNotSilentlyDropped` 被列为「必须拒」，用例在 `:693-701` | `sqlgen_test.go:687-711`，用例 `:693-701`（`{"compare baseline", …, "compare"}`） | ✅ 逐字相符（**已按任务移出，见 §2**） |
| 9 | 契约已声明 `generated` / `compare_of` | `cmd/agui-emit/analytics.schema.json:64-72`（逐字：「已观测于 compare 兄弟查询」/「该查询派生自哪条基础查询（compare 家族）」） | ✅ 逐字相符 |
| 10 | `go.mod` 无 sqlite 驱动；`/usr/bin/sqlite3` 存在 | `go.mod` 无 sqlite；`/usr/bin/sqlite3`（4632336 B，2026-08-12） | ✅ 逐字相符 |

**唯一需要 lead 更正的锚点**：事实 #4 的行号区间应为 `compile.go:383-385`（而非 382-384）。

**其它与任务书口径的补充/出入**：

- 任务书说「当前 compare 在装参时被显式拒绝」——**实测拒绝点在 `generateQuery`（`sqlgen.go:348-352`，HEAD）**，即渲染入口，而非 `windowPredicates` 装参处。措辞差异，实质一致（本批已移除，见 §2）。
- 计数口径复核：`--extension analytics.x6 --level all` 的 121 = **47** 个 `analytics.x6.negative_patch` + **24** 个 `analytics.x6.artifact`（11 查询 × 2 方言 + analytics.json + catalog.json）**+ 50** 个「裸跑也跑」的 level-1/level-2 基础检查。裸跑 = 50，故 `121 = 50 + 71`。**这解释了为何单跑数 ≠ 扩展自身检查数**。

---

## §1 取证：孪生查询的完整链路（逐跳 `文件:行号`，`HEAD=443c493`）

| 跳 | 载体 | 锚点 | 事实 |
|---|---|---|---|
| ① | `analysis.yaml` 的 `compare:` 声明 → `types.Compare` | `types.go:219-222` | `Compare{Kind string}`，**无 Offset**（基线平移量不在声明侧） |
| ② | `Compare` → `Query.Compare` | `types.go`（`Query` 结构，`yaml:"compare"`） | 声明期请求 |
| ③ | 装配 IR：`q.Compare` → `QueryIR.Compare` | `compile.go:383-385` | `out.Compare = &CompareIR{Kind: q.Compare.Kind}`，**只搬 Kind** |
| ④ | 校验：`validateCompare` | `validate.go:633-688` | 七条 `PRES-046` + year_ago 限 month/year（`:671-679`）+ **`:680-686` 预留孪生 id `q.ID+"_prev"`，与已声明 id 冲突报 `PRES-033`** |
| ⑤ | **孪生派生层** | **本批新增于 `compile.go`（compile 层）** | **HEAD 时孪生「无处派生」**：全仓 `grep '_prev|compare_of|generated'` 仅命中 `validate.go:681` 的**预留**与 `sqlgen.go` 的**拒绝**。判定见下 |
| ⑥ | SQL 产物 | `sqlgen.go:335-394`（`generateQuery`） | HEAD 下 `q.Compare != nil` ⇒ `:348-352` 直接 `return error`（**装参前拒绝**） |
| ⑦ | `analytics.json`（agui schema 的 `queries[]`） | `sqlgen.go:238-247`（`SQLManifest`）→ `internal/conformance/analytics_artifacts.go:107-111` `marshalAnalyticsManifest` → `expected/analytics.json` | 逐字节比对 |
| ⑧ | conformance 比对点 | `analytics_artifacts.go:73-189`（`RunAnalyticsArtifactCases`；`bytes` 比较 `:174`、差异命名 `firstDiff` `:287-303`、孤儿 golden 检查 `:148-158`）；调用点 `runner.go:268-275`（idPrefix `analytics.x6.artifact`） | SQL/json/catalog 全量逐字节 |
| ⑨ | 语料/清单 | `conformance/extensions/analytics.x6/{manifest.yaml, input/analysis.yaml, expected/**}` | manifest 只有 `negative_patch`；artifact 集合由 `input/analysis.yaml` 编译产物决定 |

### 孪生的**派生层判定：compile 层（`internal/analytics/compile.go`）**，依据：

1. **id 命名空间在 validate 期被检查**：`validate.go:680-686` 把 `q.ID+"_prev"` 与**已声明查询 id 集**（`seenID`）比对。孪生 id 与作者 id 共处**同一命名空间** ⇒ 它必须在「声明/编译」层诞生，不可能在渲染层临时拼接（渲染层看不到 `seenID`）。
2. **`GenerateSQL` 的契约要求只吃已解析 IR、不再派生**：`sqlgen.go:287-301` 逐字「the IR already carries the resolved tables, joins, keys and filters… a generator that also took the snapshot or the spec document would be free to re-derive a fact the compile already decided」。渲染层自造孪生 = 一个 IR 不承载的事实，违反该契约。
3. **平移落点在 `WindowIR.Offset`（IR 类型）**：`D-26 ②` 要求平移落在孪生的 `WindowIR.Offset`；`WindowIR` 属 IR（`compile.go:198-203`），`windowBounds` 消费它（`window.go:92-95`）。若在 `sqlgen` 派生，就得在渲染层构造 `WindowIR` 并预移位——与「渲染层不派生」相悖。
4. **sc-mini 原型的同层对应**：`R26-analytics-capability.md:95` 记录 sc-mini 在 **`internal/pass/analytics.go:33-45`**（pass/降层）派生孪生：`cloneQueryPlan` → `q.ID+"_prev"`、`Generated=true`、`CompareOf=q.ID`、`Compare=nil`、`applyCompareShift`。本仓的 engine 对应层即 `internal/analytics` 的 compile 层。

⇒ **结论**：孪生 = **compile 层派生的一条兄弟 `QueryIR`**，紧随主查询之后 append 进 `IR.Queries`。渲染层对孪生「无感知」（它只是一条普通查询）。

---

## §2 实现清单（逐文件：改了什么、为什么）

### `internal/analytics/compile.go`
- **`QueryIR` 新增两键**（`compile.go:57-70` 附近）：`Generated bool`（`json/yaml:"generated,omitempty"`）与 `CompareOf string`（`"compare_of,omitempty"`）。二者即 `cmd/agui-emit/analytics.schema.json:64-72` **已声明**的键，此处只是把 IR 的载体补齐（**零 schema 扩张**，符合 `D-26 ①`）。
- **`Compile` 主循环内派生孪生**（`compile.go` 的 `result.IR.Queries = append(..., query)` 之后）：`if twin, ok := compareTwin(query); ok { append 孪生 }`。紧随主查询之后 ⇒ manifest/产物顺序 = 主→基线，稳定可 golden。
- **新增 `compareTwin(main QueryIR) (QueryIR, bool)`**：
  - `ID = main.ID + TwinIDSuffix`；`Compare = nil`（孪生自身不再带 compare ⇒ 不会递归出 `_prev_prev`）；`Generated = true`；`CompareOf = main.ID`；
  - **`Window` 深拷贝**（`w := *main.Window`）后 `w.Offset += compareShift(kind, period)` —— **相加，不是覆盖**（`D-26 ②` 逐字；任务书「与主查询自身的 Offset 相加，⛔ 不是覆盖」）；
  - 其余切片（`Measure/Keys/Dims/Requires/Fields`）与主查询共享底层数组：IR 建成后只读，安全，且这正是「孪生 = 同一问题、仅窗口不同」的属性。
- **新增 `compareShift(kind, period string) int`**：`previous ⇒ -1`；`year_ago + month ⇒ -12`；`year_ago + year ⇒ -1`；其余返回 0（不可达，不臆造步长）。**单位 = 窗口自身周期单位**（month 窗口数月份、year 窗口数年），故与 `WindowIR.Offset` 同单位、与 `shiftBound` 解释一致。

### `internal/analytics/types.go`
- **新增 `const TwinIDSuffix = "_prev"`**，并让 `validate.go` 复用。**理由**：该后缀本批起成为**两处承重**（派生端 `compareTwin` + 预留端 `validateCompare`），字面量双写正是本仓警惕的 drift 面；同一语义收敛为一份声明。

### `internal/analytics/validate.go`
- `:681` `twin := q.ID + "_prev"` → `twin := q.ID + TwinIDSuffix`（**语义零变化**，仅去重字面量）。

### `internal/analytics/sqlgen.go`
- **删除装参前拒绝块**（HEAD `:348-352`），代之以注释说明：compare 已在 compile 层降为兄弟查询，渲染层无需也不得再移位（否则同一语义两处实现）。主查询的 `Compare` 在此**惰性**（`build()` 不读它）。
- **`SQLQuery` 新增 `Generated` / `CompareOf`**（`json:"generated,omitempty"` / `"compare_of,omitempty"`），并在 `generateQuery` 的 `entry` 初始化里从 `q.Generated/q.CompareOf` 逐字带入 ⇒ 主查询两键缺省（omitempty）⇒ **主查询 manifest 条目逐字节不变**（验收 E2 的 manifest 侧）。

### `internal/analytics/sqlgen_test.go`
- **移出** `TestUnloweredShapesAreRefusedNotSilentlyDropped` 的 `"compare baseline"` 用例（**⛔ 未删除该函数**；`"per beside another measure"` 原样保留），并在函数注释里**就地留痕**：说明 compare 已 lowered、其条目因断言方向相反而**移出而非放宽**，并指向新测试。
- **新增 `TestCompareBaselineIsLoweredThroughTheWholeQueryForm`**（仿 `T-F2`/`T-F3` 范式）：三分支表（`visits_vs_prev`/`last_year_month`/`last_year`），断言 ① IR：孪生存在、`Compare==nil`、`Generated/CompareOf` 正确、**twin.Offset == main.Offset + step**（`-2/-12/-1`，`-2` 即「相加非覆盖」的判别）；② 无 `_prev_prev` 递归；③ manifest 两键与 bound 参数（`from` 边 `months/years`）；④ 孪生 SQL banner 名 = 孪生 id；⑤ **E2 单元级**：同一 spec 去掉 `compare:` 后，主查询 SQL 逐字节不变。
- 新增两个小助手 `manifestQuery` / `fromBoundOffset`（测试内取 manifest 条目与 bound）。

### `conformance/extensions/analytics.x6/input/analysis.yaml`
- **追加 3 条 compare 查询**（末尾，⛔ 不动既有 11 条；因 `negative_patch` 用 `/queries/<n>` 索引寻址，且 `deleted-query` golden 测试以 `customer_stats` 为首孤儿）：
  - `visits_vs_prev`：`window {period: month, offset: -1}` + `compare {kind: previous}` ⇒ 孪生 `visits_vs_prev_prev`（offset **-2**，**判别「相加 vs 覆盖」**）；
  - `visits_year_ago`：`window {period: month}` + `compare {kind: year_ago}` ⇒ 孪生 `visits_year_ago_prev`（months **-12**）；
  - `deals_year_ago`：`Deal` / `window {period: year}` + `compare {kind: year_ago}` ⇒ 孪生 `deals_year_ago_prev`（years **-1**）。

### `conformance/extensions/analytics.x6/expected/**`（**该 `scc` 的实际产物**，非手改）
- `expected/sql/` 新增 **12** 个文件（3 主 + 3 孪生，各 sqlite/mysql）。
- `expected/analytics.json`：**纯新增 248 行**（`git diff` 显示 `248 insertions(+), 0 deletions(-)`），即 3 主 + 3 孪生的 manifest 条目；孪生条目带 `"generated": true` / `"compare_of": "<主id>"`，主条目**不带**这两键。
- `expected/catalog.json`：**无改动**。原因：`BuildCatalog`（`catalog.go:160+`）只投影 **snapshot**（授权视图）与 vocabulary，不读 `IR.Queries` ⇒ 加查询不动 catalog 字节（任务书「若相关」→ **实测不相关**）。
- 生成方式：`S7A2_REGEN_SQL=1 <scc> conformance --level all --extension analytics.x6`（`analytics_artifacts.go:65/101/133-141` 的既定 regen 开关），随后 `git diff` 逐条核对。

**主查询产物逐字节不变（E2 的实证）**：见 §3-E2。

---

## §3 实验（逐字命令与输出）

> 所有 `scc` 均来自 `SCC_CACHE=/tmp/scc-regress/tf7-501` 的 **regress 产出二进制**（`/tmp/scc-regress/tf7-501/scc`）；⛔ **未使用仓库根 `./scc`**（陈旧）。
> 目标 target：`laravel`（`analytics_artifacts.go:59` 的 `artifactTargetName`）。

### E1 语义突变（本批最关键的一层）—— **变红，且精确指到文件**

变异孪生 golden 的平移量（`month` 分支 `-2` → `-3`），SQL 文本不变（shift 落在 bound 参数），仅 `analytics.json` 语义不同：

```bash
# sha256 前
shasum -a 256 conformance/extensions/analytics.x6/expected/analytics.json
# 3f18f12920cfd4a877e10f5040cdabb796dbb6f13b3e72a1ea4139fbca450eba
cp conformance/extensions/analytics.x6/expected/analytics.json /tmp/tf7-analytics.json.bak
/usr/bin/sed -i '' '660s/"months": -2/"months": -3/' conformance/extensions/analytics.x6/expected/analytics.json

/tmp/scc-regress/tf7-501/scc conformance --level all --extension analytics.x6
```

输出（**红**）：

```
conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:
  first difference at analytics.json:660
  golden:                "months": -3
  generated:             "months": -2
```

还原 → sha256 复原 → 复绿：

```bash
cp /tmp/tf7-analytics.json.bak conformance/extensions/analytics.x6/expected/analytics.json
shasum -a 256 conformance/extensions/analytics.x6/expected/analytics.json
# 3f18f12920cfd4a877e10f5040cdabb796dbb6f13b3e72a1ea4139fbca450eba   ← 与变异前逐字节一致
/tmp/scc-regress/tf7-501/scc conformance --level all --extension analytics.x6   # → 133 passed, 0 skipped
```

**判别力说明**：`visits_vs_prev` 主查询自带 `offset: -1`，孪生落 **-2**。若实现把「相加」错成「覆盖」，孪生将落在 **-1**（= 主窗口原值），产出的 bound 与 golden **不同** ⇒ 闸门会红。故本语料对「相加 vs 覆盖」**具判别力**（`D-26` 重开条件 4 的判别面已被覆盖）。

### E2 主查询不变性 —— **既有主查询 golden 零改动**

```bash
git diff --stat -- conformance/extensions/analytics.x6/expected/sql/
# （空输出 —— 0 个 tracked sql golden 被修改）
git status --short -- conformance/extensions/analytics.x6/expected/sql/ | /usr/bin/grep '??'
# 12 个全部为新增（??）：
#   deals_year_ago.{mysql,sqlite}.sql
#   deals_year_ago_prev.{mysql,sqlite}.sql
#   visits_vs_prev.{mysql,sqlite}.sql
#   visits_vs_prev_prev.{mysql,sqlite}.sql
#   visits_year_ago.{mysql,sqlite}.sql
#   visits_year_ago_prev.{mysql,sqlite}.sql
```

逐条结论：既有 22 个 SQL golden **零修改**；新增 12 个。manifest 侧 `analytics.json` 为 `248 insertions(+), 0 deletions(-)`（纯新增）。另由单测 `TestCompareBaselineIsLoweredThroughTheWholeQueryForm` 的 E2 段**逐字节**断主查询 SQL 加 `compare` 前后相等。
（注：孪生 SQL 文本与主 SQL **仅 banner 行不同**——平移量落在 `:from/:to` 的 **bound 参数**里，见 `analytics.json`；这是绑定参数设计的必然，已在测试中显式断言 bound。）

### E3 反向实验（删臂）—— **变红**

- **变体 A（不产出孪生）**：把 `append` 短路为 `_ = twin`。单测红：

  ```
  --- FAIL: TestCompareBaselineIsLoweredThroughTheWholeQueryForm (0.00s)
      sqlgen_test.go:917: baseline twin "recent_prev" was not derived
  ```

  conformance 红：

  ```
  conformance failed: CONF-001 analytics.x6.artifact.sql/deals_year_ago_prev.mysql.sql: golden
  sql/deals_year_ago_prev.mysql.sql exists but this compile produced no such artifact; a stale
  golden would keep passing after the query it described was deleted
  ```

- **变体 B（不设平移）**：把 `w.Offset += compareShift(...)` 短路为 `+= 0`。单测红（三分支全中，IR 与 artifact 双层）：

  ```
  sqlgen_test.go:930: recent_prev: twin window offset = -1, want -2 (main -1 + step)
  sqlgen_test.go:952: recent_prev: bound from-edge = {months:-1 years:0}, want {months:-2 years:0} …
  sqlgen_test.go:930: last_year_month_prev: twin window offset = 0, want -12 (main 0 + step)
  sqlgen_test.go:930: last_year_prev: twin window offset = 0, want -1 (main 0 + step)
  ```

- 两变体均**还原**并复绿（单测 + `133 passed`）。**⛔ 短路代码未留在工作区**（已逐字还原）。

### E4 词汇臂 —— **不适用（本批零词汇改动）**

本批**未新增任何 target 词汇臂**：无新增 `SQLVocabulary` 方法、无新增 target 拼写、无新 target 词汇表条目。孪生经**与主查询完全相同的查询形式**渲染（count/avg/… 等既有 `storage` 词汇复用），平移经既有 `windowBounds`/`shiftBound`（`window.go`）落地。⇒ 按任务书要求**明确记「E4 不适用（本批零词汇改动）」**，⛔ 不虚报。

---

## §4 验收：「改前 → 改后」计数

**口径**：测于 `443c493` + 工作区改动（未 commit）；`scc conformance --level <X> --extension <ext>` **单跑**（`--level all`）；`scc` = `/tmp/scc-regress/tf7-501/scc`（regress 产出）。

| 命令 | 改前 | 改后 | 结论 |
|---|---|---|---|
| `conformance --extension analytics.x6 --level all` | **121** | **133** | +12（3 主 + 3 孪生，各 sqlite/mysql）；`exit 0` |
| `conformance --extension presentation.x6 --level all` | 77 | **77** | 不变 ✅ |
| `conformance --extension wire.x6 --level all` | 51 | **51** | 不变 ✅ |
| `conformance --extension reporting.x6 --level all` | 79 | **79** | 不变 ✅ |
| `conformance --extension service.x6 --level all` | 67 | **67** | 不变 ✅ |
| `conformance --level all`（裸跑） | 50 | **50** | 不变 ✅ |

`analytics.x6` 增量拆解：新增 **12** 个 artifact（`133 = 121 + 12`）。`--level 1` 与 `--level all` 未混用（本仓实测二者**不可混用**）。

**单测验收**：

```bash
.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/analytics
#   PASS  ./internal/analytics
go test -count=1 -run 'TestAnalytics' ./internal/conformance/     # 含 artifact golden 的证伪协议
# ok  github.com/Alan/SoftwareCompiler/internal/conformance
```

（⛔ 未跑全量 `./...`。）

---

## §5 未完成 / 不确定项（⛔ 不得读作已达成）

1. **`previous` 的 `day`/`week` 分支未被语料覆盖**：`validateCompare` 允许 `previous` 配 `day`/`week`（仅要求 bounded calendar，未限周期），`compareShift` 对它们返回 `-1`（1 day / 1 week），逻辑上与 `month` 分支同构，但**conformance 语料与单测只覆盖了 `previous`+`month`**。若要穷举，需再补 2 条语料——**本批未补**，故「三分支覆盖全部合法组合」这一说法**仅对 `year_ago` 成立**；`previous` 的周期覆盖**未穷举**。
2. **平移不在孪生 SQL 文本里可见**：孪生 `.sql` 与主 `.sql` 仅 banner 不同，平移量在 `analytics.json` 的 bound 参数（`:from/:bound.months`）。这是既有「绑定参数」设计的必然，**已由 E1 证明闸门确实在看该数值**；但若下游只取 `.sql` 文本而不读 `analytics.json`，就看不到平移——属**契约消费面**问题，非本批 lowering 缺陷。
3. **未验证 `cmd/agui-emit` 的 schema 校验器**：`D-26` 重开条件 3 提到「若宿主只认 `compare_link`」。本批按裁决**只发孪生 + generated/compare_of**，**未触碰 schema/校验器**；我**未运行** `cmd/agui-emit` 对该 `analytics.json` 的实机校验（其是否单独校验 analytics.json 未在本批取证范围）。⇒ 「契约一致性」**仅由 schema 文本已声明这两个键**支持（🅒 亲读），**未经消费者实机验证**。
4. **工作区含**他人**未提交改动**：`internal/conformance/targetlayer.go`（M）、`internal/conformance/value_gate_test.go`（??，并发批 `r45-value-gate`）、`docs/.../PROGRESS.md`、`DECISION-JOURNAL.md`、`.workbuddy/memory/*`。本报告所有计数**是在这些改动共存的工作区上测得**；⛔ 我未触碰它们，但理论上它们可能影响 conformance 行为（实测各扩展计数与本批预期一致）。
5. **未跑全量 `./...`**（按任务纪律），故**不能**声称除 `./internal/analytics` 与 `./internal/conformance` 的 analytics 测试外，无其它包回归。

---

## §6 锚点

- **开工 HEAD**：`443c493108168a6b0b069d4d938d50e1f121a54f`
- **收工 HEAD**：`443c493108168a6b0b069d4d938d50e1f121a54f`（**未 commit**；改动全部留在工作区，由 lead 代提）
- **本批改动清单**（均在唯一可改域内）：
  - `internal/analytics/compile.go`（+孪生派生/`compareTwin`/`compareShift`/`QueryIR` 两键）
  - `internal/analytics/sqlgen.go`（-拒绝块；`SQLQuery` 两键 + 带入）
  - `internal/analytics/types.go`（+`TwinIDSuffix`）
  - `internal/analytics/validate.go`（复用 `TwinIDSuffix`）
  - `internal/analytics/sqlgen_test.go`（移出 compare 用例 + 新增 lowered 测试）
  - `conformance/extensions/analytics.x6/input/analysis.yaml`（+3 compare 查询）
  - `conformance/extensions/analytics.x6/expected/analytics.json`（+248 行）
  - `conformance/extensions/analytics.x6/expected/sql/*`（+12 新增）
  - `docs/planning/integrate-sc-mini/reports/R45-tf7-compare.md`（本报告）
- **`git diff --stat`（本批文件）**：`7 files changed, 647 insertions(+), 29 deletions(-)` + 12 untracked SQL golden
