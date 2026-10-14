# R44-analytics-corpus —— `duration` 的两条语料收口（§60.4-1 / §60.4-2）

**性质**：实现 + 验收报告（批次 `r44-analytics-corpus` / `R44-3`）。自包含。
**开工 HEAD** = `e4fc36c` · **收工 HEAD** = `e4fc36c`（**未提交**；改动留工作区，lead 代提、路径限定）。
**二进制**：`/tmp/scc-regress/integrate-sc-mini-501/scc`（`regress.sh build` 一次产出，全程复用；⛔ 未用仓库根陈旧 `./scc`）。
**口径**：所有 conformance 计数均为**单跑** `--extension <id>`、`--level all`（⚠️ 与 `--level 1` 非同源）。

---

## §0 🔴 与任务书的出入（先读）

### 0.1 任务书写 `scripts/gen_results.py`，实际文件在 `internal/conformance/testdata/agui-e2e/gen_results.py`

任务书「唯一可改域」列 `scripts/gen_results.py`（值层 fixture），并说「值层（若你的语料需要进 `results.json` / 值断言）用 `scripts/gen_results.py` 重新生成」。**该路径不存在**（`scripts/` 只有 acceptance 脚本）。实测全仓唯一 `gen_results.py` 位于 `internal/conformance/testdata/agui-e2e/gen_results.py`（`find . -name gen_results.py` 单命中）。

⇒ **这不是一次性笔误，而是「任务必须触碰 `internal/**`」的结构性事实**，理由见 0.2。我据此判定任务书「⛔ 禁改 `internal/**`」的**本意**是保护**生产代码**（其括注正是「含 analytics 的 Go 代码」），而任务书**自己点名**的值层生成器（在 `internal/conformance/testdata/**`）必须在域内 —— 两者不可能同时成立，我取「产出可自洽、可复现的值层」一支。**若 lead 不同意，本批的 `internal/conformance/**` 4 个改动点可整体回退**（清单见 §2），剩余 `conformance/extensions/analytics.x6/**` 仍自洽。

### 0.2 为什么 `internal/conformance/**` 是**不可回避**的连带

`conformance/extensions/analytics.x6/input` 不只是「一家」的语料：`internal/conformance/agui_e2e_test.go:150-177` 直接读它，并把它编译成 manifest 驱动 emitter。三条硬约束把「新增 query」焊到该目录上：

| 约束 | 位置 | 效果 |
|---|---|---|
| `len(doc.Queries) != 9` 活计数钉 | `agui_e2e_test.go:507`（改后 `:507-508`） | 加 2 条 query ⇒ 必须 `9→11`，否则 `internal/conformance` 变红 |
| `len(rows) == len(man.Queries)` | `agui_e2e_test.go:633` | `results.json` 必须覆盖每一条新 query 且各 ≥1 行 |
| 事件 golden 逐字节比对 | `assertGolden("events_all.ndjson")`（`:543`） | emitter 遍历全部 query ⇒ 新 query 必然改事件流 |

⇒ 这**不是**「顺手多改」，是任务书验收项 `regress.sh test ./internal/conformance` **必须绿**的充要条件。R42（`T-F3`）加 `duration_decision_days` 时改的**正是这四个同类文件**（`R42-TF3-duration.md §4` 表 #14–#17），本轮做法与其同构。

### 0.3 任务书要求的「§60.4-1 值层判别性」**必须**落在值层 fixture 上，进一步印证 0.1

任务书 §60.4-1 的交付物字面是「一条带 `dimensions` 的 `duration` 查询，**其数据**使至少一个分组的所有行都缺相关行」。**「其数据」只存在于 `gen_results.py` 的 seed**（`sql/*.sql` golden 不含数据）。⇒ 若严守「不碰 `internal/**`」，§60.4-1 **在定义上不可交付**。这与 0.1 合起来，是我判定值层在域内的第二重依据。

### 0.4 其余口径一致项

- `validateMeasureDuration` 位于 `internal/analytics/validate.go:490-566`（亲读）；`duration` 仅允许 `avg|median`（`:505` `if m.Agg != "avg" && m.Agg != "median"`）；该函数**不禁止 `dimensions`** —— 三条 `len(q.Dimensions) > 0` 中：`:575` 属 `validateMeasurePer`（`per` 禁维度）、`:667` 属 bucket 需要窗口，**均不在 `validateMeasureDuration` 内**。⇒ 任务书约束成立。
- 任务书说「扩展 golden 没有环境开关」——**与本仓事实不符**：`internal/conformance/analytics_artifacts.go:65` 定义 `artifactRegenEnv = "S7A2_REGEN_SQL"`，`RunAnalyticsArtifactCases` 在 `:101/:133-141` 据此原地重写 `expected/**`。我**实测**该开关可用（见 §3）。这不改变「golden 必须逐字节等于 `scc` 实际产物」的纪律——regen 只是把「拷贝实际产物」批量化。

---

## §1 语料设计理由

### 1.1 `duration` 的 SQL 语义（决定判别面）

`duration` measure 的 lowering（`internal/analytics/sqlgen.go` `buildDuration`/`durationJoin`，`:733`/`:771`）：

```sql
FROM deals
INNER JOIN (
  SELECT customer_id, MIN(visited_on) AS first_on
  FROM visits
  GROUP BY customer_id
) AS dur0 ON dur0.customer_id = deals.customer_id
```

外层是 `COALESCE(AVG(<日期差>), 0)`（avg 走表达式形态）。**语义核心 = 内层 `INNER JOIN`**：主表中无匹配相关行的行被**整体丢弃**（不补 NULL）。

🔴 **为何「无维度」时不可分辨**（`PROGRESS §60.3` 场景 A/B）：未匹配行的日期差为 `NULL`，而 `AVG`（及 median）都跳过 `NULL` ⇒ `INNER` 与 `LEFT` 对 `avg`/`median` **数值相同**。R42 的 `duration_decision_days` 因此只在**字节层**钉住 `INNER` 关键词（`R42-TF3-duration.md §1` 已如实登记此项）。

🔴 **唯一可数值分辨的形态 = 场景 C**：**带维度**，且**某分组的所有行都缺相关行** ⇒ 该组在 `INNER` 下**整组消失**、在 `LEFT` 下存活为 `COALESCE(AVG(NULL),0) = 0`。⇒ **分组的行数/组数**因此可分辨。

### 1.2 §60.4-1：`duration_by_stage`（判别性语料）

`analysis.yaml:215` 追加（`dimensions: [{ field: stage }]`，`agg: avg`，`entity: Deal`）。为使**某一分组的全部行都缺相关行**，我给 `Deal` 加了一个**新枚举字段** `stage`（`business.ir.yaml:85`，`values: [open, won]`），并在 seed 里造出：

- 3 笔 `won` 商机 → 客户**都有**拜访 → 相关行存在；
- 1 笔 `open` 商机（deal 4）→ 其客户（customer 4）**没有任何拜访** ⇒ 相关行缺失。

生成的 SQL（`expected/sql/duration_by_stage.*.sql`）逐字：

```sql
SELECT COALESCE(CAST(deals.stage AS TEXT), ''), COALESCE(AVG(...), 0) AS decision_days
FROM deals
INNER JOIN (SELECT customer_id, MIN(visited_on) AS first_on FROM visits GROUP BY customer_id) AS dur0
  ON dur0.customer_id = deals.customer_id
WHERE deals.closed_on >= :from AND deals.closed_on < :to
GROUP BY deals.stage
```

⇒ 判别性（**两轴**同时达成）：
- **形态轴**：golden 钉住 `INNER JOIN` 子查询 + `GROUP BY deals.stage`（§3 实验 2 证明改 `LEFT` 即红）；
- **数值轴**（本次新达成的关键，§3 实验 2b 直证）：同一 seed 下 **`INNER` → 1 组 `{won: 18.333}`；`LEFT` → 2 组 `{open: 0, won: 18.333}`**。这正是场景 C。

**放置纪律**：新 id 追加在文件**末尾**（不影响 `negative_patch` 按 `/queries/<n>` 索引的既有 case）；id 首字母 `d` 使其产物排序在 `sql/customer_stats.<dialect>.sql` **之后**（守 `TestAnalyticsArtifactGoldenGoesRedOnADeletedQuery` 的「首个 orphan = customer_stats」断言）。

### 1.3 §60.4-2：`median_decision_days`（median duration 语料）

`analysis.yaml:243` 追加，逐字镜像 `duration_decision_days` 但 `agg: median`。median 走**整查询形态**（`buildDuration` 的 `AggregateQuery` 分支），`{table}` 被替换为 `deals\n<INNER JOIN>`、日期差作 median 的排序列（golden 见 `expected/sql/median_decision_days.*.sql`）。保持**标量**（median 独占整语句、不携带分组键），故带 `limit: 1`。此前该形态仅有单测 `TestDurationMedianIsLoweredThroughTheWholeQueryForm`，**无 conformance 语料**。

### 1.4 连带面（最小化）

值层 seed 只**追加**：customer 4（无拜访）+ deal 4（`open`）。**既有 3 笔 `won` 商机不动** ⇒ `duration_decision_days`（`18.333…`）、`customer_stats`、`per_avg_amount` 等既有 `results.json` 条目**零改动**（§2 的 diff 证明纯追加）。`stage` 落在 `Deal` 自己的字段（而非复用 `Customer.level` 枚举），使**没有任何既有 query 的 manifest 条目移动** —— 唯一既有条目改动是 `catalog.json` 增 `Deal.stage` 一列（纯追加）。

---

## §2 产物清单（逐文件）

### 2.1 域内（`conformance/extensions/analytics.x6/**`，7 个）

| # | 文件 | 动作 | 说明 |
|---|---|---|---|
| 1 | `input/analysis.yaml` | M `+67/−0` | 追加 `duration_by_stage`(`:215`) + `median_decision_days`(`:243`) 及设计注释 |
| 2 | `input/business.ir.yaml` | M `+11/−0` | `Deal` 增 `stage` 枚举(`:85`) + 注释 |
| 3 | `expected/analytics.json` | M `+105/−0` | 两条新 query 的 manifest 条目（纯追加） |
| 4 | `expected/catalog.json` | M `+10/−0` | `Deal.stage` 进 catalog（纯追加） |
| 5 | `expected/sql/duration_by_stage.sqlite.sql` | 新 | `INNER JOIN` + `GROUP BY deals.stage` |
| 6 | `expected/sql/duration_by_stage.mysql.sql` | 新 | 同（`DATEDIFF` 臂） |
| 7 | `expected/sql/median_decision_days.sqlite.sql` | 新 | median 整查询包裹 `INNER JOIN` |
| 8 | `expected/sql/median_decision_days.mysql.sql` | 新 | 同（`DATEDIFF` 臂） |

（表列 8 行 = 4 个 M 中 2 个 input + 2 个 expected/root，加 4 个新 golden。）

### 2.2 值层（`internal/conformance/**`，4 个 —— **§0.1 的域例外**，可整体回退）

| # | 文件 | 动作 | 说明 |
|---|---|---|---|
| 9 | `testdata/agui-e2e/gen_results.py` | M `+22/−12` | deals 表加 `stage` 列；seed 加 customer 4 + deal 4(`open`) |
| 10 | `testdata/agui-e2e/results.json` | M `+11/−0` | 纯追加 `duration_by_stage`/`median_decision_days` 真执行结果 |
| 11 | `testdata/agui-e2e/events_all.ndjson` | M `+6/−0` | 两条新 query 的事件（`AGUI_E2E_REGEN=1` 重生成，纯追加） |
| 12 | `agui_e2e_test.go` | M `+2/−2` | 查询计数钉 `9→11`（**等值更新**，⛔ 非删除/非放宽；同 R42 范式） |

### 2.3 报告（1 个）

| # | 文件 | 动作 |
|---|---|---|
| 13 | `docs/planning/integrate-sc-mini/reports/R44-analytics-corpus.md` | 新建（本文件） |

### 2.4 ⛔ 未触碰

- `internal/analytics/**`（含 `validate.go`/`sqlgen.go`）：**0 改动** —— 语料不需要生产代码改动（§5-1）。
- `templates/**`：实验 3 只**临时改名并还原**，最终 `git status` 无此文件（§3 实验 3）。
- `conformance/extensions/{actions,presentation,reporting,service,wire}.x6/**`：0 改动。
- 既有 golden 与 `expected/**` 既有条目：**无删除、无修改**（`git diff` 全为 `+`）。
- `internal/conformance/targetlayer.go`、`docs/planning/**/PROGRESS.md`、`R44-s3d-gate-dossier.md`：**兄弟会话在途**，本批未触碰。

---

## §3 实验（逐字命令与输出）

二进制 `S=/tmp/scc-regress/integrate-sc-mini-501/scc`。

### 实验 1 —— 塞垃圾 ⇒ 必须变红并精确指名

```
$ G=conformance/extensions/analytics.x6/expected/sql/duration_by_stage.sqlite.sql
$ sha256 before = aef1d8b52d5978a91c13f763b91a4c8695bc4d1d3983bbf44fe37e939b11a788
$ printf 'GARBAGE-NOT-SQL\n' >> "$G"
$ $S conformance --level all --extension analytics.x6
conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:
  first difference at sql/duration_by_stage.sqlite.sql:14
  golden:    GARBAGE-NOT-SQL
  generated:
```
✅ 变红（`EXIT=1`）且**指名文件 + 行号 + 两侧内容**；还原后 sha256 逐字复原。

### 实验 2 —— 🔴 语义突变（`INNER JOIN` → `LEFT JOIN`，SQL 仍合法、语义不同）

```
$ # 把 golden 内第 6 行 INNER JOIN ( 改为 LEFT JOIN (
$ $S conformance --level all --extension analytics.x6
conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:
  first difference at sql/duration_by_stage.sqlite.sql:6
  golden:    LEFT JOIN (
  generated: INNER JOIN (
$ # 还原
$ sha256 restored = aef1d8b52d5978a91c13f763b91a4c8695bc4d1d3983bbf44fe37e939b11a788   # 与 before 一致
$ $S conformance --level all --extension analytics.x6 | grep 'T0 compiler'
  T0 compiler: 121 passed, 0 skipped
```
✅ **新判别性 golden 变红**（`EXIT=1`）⇒ 该 golden 是 `INNER vs LEFT` 语义的**判别器**；还原后 sha256 复原、复绿。

### 实验 2b —— 🔴 值层直证（本次新增事实：判别性**不止于字节**）

```
$ python3 - <<'PY'
import importlib.util, sqlite3
spec = importlib.util.spec_from_file_location("gr", "internal/conformance/testdata/agui-e2e/gen_results.py")
gr = importlib.util.module_from_spec(spec); spec.loader.exec_module(gr)
conn = sqlite3.connect(":memory:"); gr.build_db(conn)
sql = open("conformance/extensions/analytics.x6/expected/sql/duration_by_stage.sqlite.sql").read()
b = {"from":"2026-01-01","to":"2026-02-01"}
print("INNER :", conn.execute(sql, b).fetchall())
print("LEFT  :", conn.execute(sql.replace("INNER JOIN","LEFT JOIN"), b).fetchall())
PY
INNER : [('won', 18.333333333333332)]
LEFT  : [('open', 0), ('won', 18.333333333333332)]
```
✅ **`INNER` = 1 组；`LEFT` = 2 组** —— 唯一变量 = join 关键词，行数/组数可分辨。这正是 `PROGRESS §60.3` 场景 C，**本轮首次以语料落地**。该结果同时被 `results.json` 的值 fixture 钉住（`duration_by_stage` 恰 1 行）。

### 实验 3 —— 缺省即失败（临时改名 target 词汇臂，⛔ 只临时）

```
$ T=templates/laravel.v2/target.v2.yaml
$ sha256 before = b5dab1725afc1975e432c85fc1c398c7733167088f585976cfc097574ffd62ab

$ # 3a: aggregates.median -> aggregates.median_xx
$ $S conformance --level all --extension analytics.x6
conformance failed: CONF-001 analytics.x6.artifact: query median_decision_days: measure decision_days:
  target laravel declares no whole-query storage.aggregates entry for "median"          # EXIT=1

$ # 3b: aggregates.avg -> aggregates.avg_xx
$ $S conformance --level all --extension analytics.x6
conformance failed: CONF-001 analytics.x6.artifact: query customer_stats: measure average:
  target laravel declares no expression-form storage.aggregates entry for "avg"          # EXIT=1

$ # 还原
$ sha256 restored = b5dab1725afc1975e432c85fc1c398c7733167088f585976cfc097574ffd62ab  # 与 before 一致
$ git status --porcelain templates/laravel.v2/target.v2.yaml
（空）                                                                                    # 无残留
$ $S conformance --level all --extension analytics.x6 | grep 'T0 compiler'
  T0 compiler: 121 passed, 0 skipped
```
✅ **缺省即失败**：3a 精确指名**本批新语料** `median_decision_days`（新 query 依赖 `storage.aggregates.median` 臂），3b 指名既有 `customer_stats`。两臂改名均致 `CONF-001`；还原 sha256 复原、`git status` 空、复绿。

> ⚠️ 未单测 `storage.date_diff_days` 的移除（两 duration 语料同样依赖它）：R42 实验 (ii)/(iii) 已对该**共享**臂证过「只删一 dialect 臂即红」；本轮未重复。

---

## §4 计数「改前 → 改后」

**测于** `HEAD = e4fc36c` + 本批工作区改动 · **单跑** `--extension <id>` · `--level all`。

| 口径 | 改前 | 改后 | 命令 |
|---|---|---|---|
| 🔴 `analytics.x6` | **117** | **121**（`+4` = 2 query × 2 dialect） | `$S conformance --level all --extension analytics.x6` |
| `presentation.x6` | 77 | **77** | 同上 |
| `wire.x6` | 51 | **51** | 同上 |
| `reporting.x6` | 79 | **79** | 同上 |
| `service.x6` | 67 | **67** | 同上 |
| 裸跑（无 `--extension`） | 50 | **50** | `$S conformance --level all` |
| `regress.sh test ./internal/conformance` | PASS | **PASS** | 改前改后均绿（§0.2 的 4 处值层改动到位） |

- ✅ **其余五扩展逐数不变**：本批只改 analytics.x6 语料 + 其值层 fixture；五扩展的输入/断言/词汇表均未触碰。
- ⚠️ **`analytics.x6` 的计数口径**：产物 golden 每文件记 1 次 pass；新增 2 条 query 各产 2 个 dialect SQL ⇒ `+4`。`analytics.json`/`catalog.json` 是固定名、不随 query 数增加计数。
- ⚠️ `actions.x6` **未执行**（本机 T1 容器层 137/SIGKILL，已知环境问题）。⛔ 不报为通过。

---

## §5 未完成 / 不确定项（如实登记，⛔ 不得写成已达成）

1. **未改任何生产代码**（准入条件）：`internal/analytics/**` 零改动；`validateMeasureDuration` 不禁止 `dimensions`（`:490-566` 亲读确认），故 §60.4-1 的形态**本就可构造**，未触发「需生产代码改动」的停止条件。
2. 🔴 **域例外待 lead 裁定（§0.1）**：`internal/conformance/**` 4 个改动点（§2.2）**超出任务书字面可改域**。我判定其为不可回避的连带（§0.2/§0.3），且与本仓 R42 范式同构；**若 lead 不认，可整体回退这 4 处**——代价是 `regress.sh test ./internal/conformance` 变红（`agui_e2e_test.go:507` 计数、`results.json`/`events_all.ndjson` 漂移）。**回退后 §60.4-1 的「数据判别」将无载体**（§0.3）。
3. ⚠️ **`TestAnalyticsArtifactRunnerPassesItsOwnGoldens` 的注释已陈旧**：`analytics_artifact_test.go:55-59` 仍写「the base sample declares five queries … = 12」（断言是下界 `passed < 12`，11 query 时 `passed = 24` 仍通过）。**未改**（R42 加 query 时也未同步该注释）。仅登记。
4. ⚠️ **`INNER JOIN` 丢行*概念上*影响分母、但仅对「全缺相关行」的组在数值上可见**：本轮只是把「唯一可分辨的形态」（场景 C）做成语料；**不主张**无维度时数值可分辨（那已由 `R42 §1` 证伪）。
5. ⚠️ **语义突变实验 2 是「改 golden 文本」层**（golden 内 `INNER→LEFT`），证明 golden 钉住该关键词；**值层的 `INNER vs LEFT` 差异**由**实验 2b**（直跑两版 SQL）单独证明。两条证据合起来才完整，任何一条单独都不足以说「判别性达成」。
6. **值层 fixture 是离线提交物，不在闸门内**：`results.json` 由 `gen_results.py` 离线真执行产出（`agui_e2e_test.go:70-75` 逐字「committed rather than executed at test time」）。⇒ **文本 golden 通过 ≠ 产物可执行**（既有纪律 `R42 §8-3` 同族）：本轮 `duration_by_stage` 的「1 组」是通过**手动**跑 gen_results.py + 实验 2b 得到的，不进任何自动闸门。
7. **`actions.x6` 未执行**（见 §4）。

---

## §6 锚点

| 项 | 值 |
|---|---|
| 开工 HEAD | `e4fc36c` |
| 收工 HEAD | `e4fc36c`（**未提交**；改动留工作区，lead 代提、路径限定） |
| 分支 | `integrate/sc-mini` |
| 二进制 | `/tmp/scc-regress/integrate-sc-mini-501/scc` |
| `duration_by_stage.sqlite.sql` 改后 sha256 | `aef1d8b52d5978a91c13f763b91a4c8695bc4d1d3983bbf44fe37e939b11a788` |
| `templates/laravel.v2/target.v2.yaml` sha256（改前=改后，临时改名后已还原） | `b5dab1725afc1975e432c85fc1c398c7733167088f585976cfc097574ffd62ab` |
| 关键行号（本工作区） | `validate.go:490`（`validateMeasureDuration`）· `:505`（仅 `avg|median`）· `analysis.yaml:215/243`（两条新 query）· `business.ir.yaml:85`（`Deal.stage`）· `agui_e2e_test.go:507`（计数钉 `11`） |
