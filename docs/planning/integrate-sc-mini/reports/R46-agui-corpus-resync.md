# R46 — agui-corpus 重同步（缺口修复）

批次代号：`r46-agui-corpus`。目标：修复 `internal/conformance` 因并发批 `r45-tf7-compare`
扩容语料（11 → 17 queries）而遗留的 fixture/golden/计数缺口，恢复全绿，**不放宽任何既有断言**。

---

## §0 与任务书的出入

| 任务书陈述 | 实测 | 判定 |
|---|---|---|
| `gen_results.py` 可能踩 `.parameter set` 陷阱 | **不适用**：`gen_results.py:120` 用 Python `sqlite3` 模块的 `conn.execute(sql, binds)` 做**真正的参数绑定**（字符串按 TEXT 绑定），根本不经过 sqlite3 CLI 的 `.parameter set`。踩坑的是 `value_gate_test.go:264-284`（走 CLI），而它**已经正确**用 `"'...'"` 包裹。 | `gen_results.py` 无需改；⛔ 未改 |
| 新增 compare 查询的 `year_ago` 窗口可能落到 seed 之外 ⇒ 返回 0 行 | **不成立**：`gen_results.py` 对所有 query 一律绑定**同一固定窗口** `WINDOW={"from":"2026-01-01","to":"2026-02-01"}`，与 query 自身的 `bound.anchor` 无关。6 条新增查询均返回 **1 行**（见 §5）。`bound.anchor`（months -1/-2、year）**未被 fixture 执行**——见 §5/§6 的诚实说明。 | 值层非空；但判别力有限 |
| 需按链条重生成 2 份 committed 产物 + 改 1 处计数断言 | 与实测一致 | 完成 |

无其它出入。

---

## §1 取证（链条与生成器）

**链条**（`internal/conformance/agui_e2e_test.go:15-23`，逐字）：
`corpus` → `compileAnalyticsArtifacts + GenerateSQL` → `analytics.json` →
`gen_results.py` 真执行 `sql/<id>.sqlite.sql` → `results.json` → `cmd/agui-emit` → NDJSON → 消费者断言。

**关键取证点**：
- `aguiE2ECompileManifest`（`agui_e2e_test.go:150-177`）在测试内**真编译** corpus 并 `GenerateSQL` 产出 manifest；`runAguiEmit`（`:180-207`）把 manifest+results 写临时文件后以**子进程**跑 `cmd/agui-emit`（`:120-143` 经 `go build ./cmd/agui-emit`）。
- `TestAguiE2EResultsFixtureMatchesManifest`（`:614-660`）要求 `len(rows)==len(manifest.Queries)`，且每条 query 的 cells 都是声明列、scalar 查询恰 1 行。
- `value_gate_test.go`（并发批 `r45-value-gate` 新增的**未提交**文件）是**独立第二条轴**：读 **committed** manifest + committed `sql/<id>.sqlite.sql` + committed `results.json`，用 CLI 真执行并**逐值（行集，含基数）比对**。其 `:383-393` 要求 `len(manifest.Queries)==len(results)`。它对 SQL 语义被改会变红（`:482-525` 的 MIN→MAX / INNER→LEFT 自证）。
- `gen_results.py`：seed 见 `:37-78`；绑定见 `:89-102`（`from`/`to` 取固定 `WINDOW`，其余取 manifest 的 `value`）；写出 `:125-127`（`indent=2, sort_keys=True`）。
- `.workbuddy/skills/scc-lowcost-regress/references/golden-conformance.md`：golden 落盘纪律——**实际产物**落盘后 `git diff` 核对，只 add 预期改动。本项目 golden 支持 `AGUI_E2E_REGEN` env（`agui_e2e_test.go:59-61`）一键重写。

**未改动**：`conformance/extensions/analytics.x6/**`（语料与其 golden，含 12 份新增 `expected/sql/*`）、`internal/analytics/**`、`cmd/**`、`templates/**`、`schemas/**`、`internal/conformance/targetlayer.go`。

---

## §2 产物清单

| 文件 | 变化 | 说明 |
|---|---|---|
| `internal/conformance/testdata/agui-e2e/results.json` | 11 → 17 条；**+30 行，0 删 0 改** | 由 `gen_results.py` 真执行产出（见 §3 命令）。既有 11 条**逐字节未变** |
| `internal/conformance/testdata/agui-e2e/events_all.ndjson` | +18 行（6 query × `columns`+`row`+`params`），17 blocks | 由**子进程 `cmd/agui-emit` 实际输出**经 `AGUI_E2E_REGEN=1` 落盘 |
| `internal/conformance/testdata/agui-e2e/events_scalar_customer_stats.ndjson` | **未变**（sha256 `c9666c11…`） | scalar 输入未变 |
| `internal/conformance/agui_e2e_test.go` | `:507-509` 计数 `11 → 17` + 注释留痕（+12 行 −2 行） | 测试函数内其余断言（from/to bound、role∈{dim,measure}）**一字未动** |

`results.json` 新旧比对（脚本逐条 `json.dumps(sort_keys=True)` 相等性 + `git diff` 仅 `+30` 插入）：
**既有 11 条 value-changed = `[]`**。

---

## §3 实验（E1/E2/E3 逐字）

**E1 塞垃圾（既有条目）** — 改 `customer_stats.customers 3 → 4`：
```
--- FAIL: TestAguiE2EFullStreamPassesConsumerAssertions (0.28s)
    agui_e2e_test.go:551: emitted stream differs from golden events_all.ndjson:
          golden: {..."cells":{"average":178,"customers":3}...,"queryId":"customer_stats"}
          actual: {..."cells":{"average":178,"customers":4}...,"queryId":"customer_stats"}
--- FAIL: TestValueGateCommittedSQLExecutesToCommittedResults (0.07s)
          customer_stats: row 0 differs
FAIL
```
→ **变红且点名 `customer_stats`**（双轴：golden + 值层）。还原后 `sha256=592151424b6b79ef…`、复绿。

**E2 塞垃圾（新增孪生）** — 改 `visits_vs_prev_prev.visit_count 5 → 6`：
```
--- FAIL: TestAguiE2EFullStreamPassesConsumerAssertions (0.27s)
          golden: {...{"visit_count":5}...,"queryId":"visits_vs_prev_prev"}
          actual: {...{"visit_count":6}...,"queryId":"visits_vs_prev_prev"}
--- FAIL: TestValueGateCommittedSQLExecutesToCommittedResults (0.07s)
          visits_vs_prev_prev: row 0 differs
FAIL
```
→ **变红且点名 `visits_vs_prev_prev`**。还原复绿。

**E3 删一条新条目** — 删 `deals_year_ago_prev`：
```
--- FAIL: TestAguiE2EFullStreamPassesConsumerAssertions (0.27s)
        stderr: agui-emit: results missing query "deals_year_ago_prev"
--- FAIL: TestAguiE2EResultsFixtureMatchesManifest (0.00s)
    agui_e2e_test.go:642: results fixture has 16 queries, manifest has 17
    agui_e2e_test.go:647: results fixture missing query deals_year_ago_prev
--- FAIL: TestValueGateCommittedSQLExecutesToCommittedResults (0.00s)
    value_gate_test.go:391: value gate: committed manifest has 17 queries but the results fixture has 16 entries
FAIL
```
→ **变红且点名 `deals_year_ago_prev`**。还原复绿。

三个实验均**达成**（变红 + 点名），未出现「不变红」。

**重生成命令**（`results.json`，真执行）：
```
python3 internal/conformance/testdata/agui-e2e/gen_results.py \
  conformance/extensions/analytics.x6/expected/analytics.json \
  conformance/extensions/analytics.x6/expected/sql \
  internal/conformance/testdata/agui-e2e/results.json
# stdout: {"visits_by_status":3,...,"visits_vs_prev":1,...,"deals_year_ago_prev":1}
git diff -- internal/conformance/testdata/agui-e2e/results.json   # 仅 +30 行
```
**重生成命令**（`events_all.ndjson`，实际输出落盘）：
```
AGUI_E2E_REGEN=1 go test ./internal/conformance \
  -run TestAguiE2EFullStreamPassesConsumerAssertions -count=1 -v
# [regen] AGUI_E2E_REGEN=1 wrote events_all.ndjson
```

---

## §4 验收

**`bash regress.sh test ./internal/conformance`**：
```
  [test] running 1 package(s) with -count=1 ...
  PASS  ./internal/conformance
```
**`bash regress.sh test ./internal/analytics`**：
```
  PASS  ./internal/analytics
```

**全包 `-v` 明细**（`go test ./internal/conformance -count=1 -v`，exit=0）：
- `--- PASS` 计数 = **112**，`--- FAIL` 计数 = **0**；
- `--- SKIP` 仅 **1** 条：`TestAguiE2EGateGoesRedOnPreShapeManifest`（默认 env-gated，**既有**，非本批新增）；
- **无新增 `t.Skip`**；
- 值层自证日志（resident）：`duration_by_stage executed 1 row(s), fixture 1`、`value mutation caught`、`MIN->MAX mutation caught`、`INNER->LEFT mutation caught: … 2 row(s), committed fixture has 1`。

**计数**（口径：`regress.sh build` 产出的 `/tmp/scc-regress/integrate-sc-mini-501/scc`；**单跑 `--level all --extension <ext>`**；工作区含 r46 在途改动）：

| 扩展 | 改前（r45 后，lead 复算） | 改后（本批） | 判定 |
|---|---|---|---|
| `analytics.x6` | 133 | **133**（`T0 compiler: 133 passed, 0 skipped`） | 不变 ✓ |
| `presentation.x6` | 77 | **77** | 不变 ✓ |
| `wire.x6` | 51 | **51** | 不变 ✓ |
| `reporting.x6` | 79 | **79** | 不变 ✓ |
| `service.x6` | 67 | **67** | 不变 ✓ |
| 裸跑（`--level all`） | 50 | **50** | 不变 ✓ |

---

## §5 新增 6 条语料的值层判别性判定

`gen_results.py` 对全部 query 绑定**同一固定窗口** `2026-01-01 .. 2026-02-01`（与 query 自身 `bound.anchor` 无关）。真执行结果：

| query id | 行数 | 是否非空 | 值 | 说明 |
|---|---|---|---|---|
| `visits_vs_prev` | 1 | **是** | `visit_count=5` | 窗口内 visits 5 行 |
| `visits_vs_prev_prev` | 1 | **是** | `visit_count=5` | **SQL 与 `visits_vs_prev` 逐字相同**（仅 `bound.anchor` 差 months −1/−2） |
| `visits_year_ago` | 1 | **是** | `visit_count=5` | 同上 |
| `visits_year_ago_prev` | 1 | **是** | `visit_count=5` | 同上 |
| `deals_year_ago` | 1 | **是** | `deal_count=4` | 窗口内 deals 4 行 |
| `deals_year_ago_prev` | 1 | **是** | `deal_count=4` | **SQL 与 `deals_year_ago` 逐字相同** |

**判定（如实）**：
1. **6 条均返回 1 行、非空** ⇒ 任务书担心的「窗口落到 seed 之外返回 0 行」**不成立**（此处 COUNT 也恒返回 1 行）。
2. ⚠️ **判别力有限，必须如实标注**：
   - 这 6 条是 `COUNT(*)`，**恒定返回 1 行**（即便窗口为空也返回 `count=0`）。因此「非空」并非窗口正确性的证据，真正携带判别力的是**值本身**（5 / 4）——值被改或被算错时，值层（`rowsDiffer`）与 golden 均会变红（见 §3 E1/E2）。
   - **孪生与其主查询 SQL 逐字相同**，故二者值**必然相等**（4×5、2×4）：值层**无法**在这对查询之间做交叉判别。
   - **`bound.anchor` 未被执行**：`gen_results.py` 绑定固定窗口，未按 anchor 计算 `months -1/-2/year` 的窗口。fixture 因此**不覆盖** compare 查询的锚点语义。这是语料/生成器的既有设计，**不在本批可改域内**（改它会改动 `gen_results.py` 语义并可能改变既有 11 条值），本批**未动**。
3. 结论强度：以上为**实测**（真执行）与**静态阅读**（SQL 文本比对）所得；未穷举所有可能的 SQL 语义变异，仅证「值可判别 + 计数为真」。

⛔ 本判定**不写作「已达成完整值层覆盖」**：补上了非空的 6 条值，但锚点维度未覆盖。

---

## §6 未完成 / 不确定项

1. **compare 锚点（`bound.anchor` months/year）未在值层被行使**。修法需要让 `gen_results.py` 按 anchor 计算窗口（并同步 `value_gate_test.go` 的 `valueGateBindings`），且很可能改变既有 11 条值 ⇒ **超出本批可改域/触碰已提交证据**。**留待 owner 裁决**，本批不做。
2. **孪生 SQL 与主查询逐字相同**：是否为编译器预期行为不在本批范围（`internal/analytics/**` 属禁改域）；本批仅如实记录其值层不可交叉判别。
3. 本机容器（T1）路线**未触发**：本任务全程只需 `python3` + `/usr/bin/sqlite3`，无容器依赖。
4. 未跑全量 `go test ./...`（遵任务书）。

---

## §7 锚点

- 开工 HEAD：`443c493108168a6b0b069d4d938d50e1f121a54f`（分支 `integrate/sc-mini`）
- 收工 HEAD：`443c493108168a6b0b069d4d938d50e1f121a54f`（**未 commit / 未 add**）
- 本批改动文件（`git diff --stat` 限定）：
  ```
   internal/conformance/agui_e2e_test.go                     | 12 +++++++--
   internal/conformance/testdata/agui-e2e/events_all.ndjson  | 18 +++++++++++++
   internal/conformance/testdata/agui-e2e/results.json       | 30 ++++++++++++++++++++++
   3 files changed, 58 insertions(+), 2 deletions(-)
  ```
- 越域自证：`internal/conformance/targetlayer.go` 在**开工前**即为 ` M`（兄弟会话在途），本批**从未打开其写句柄**；`conformance/extensions/**`、`internal/analytics/**`、`cmd/**` 等禁改域本批**零改动**（其 ` M`/`??` 条目均系 r45 在途）。
- `git status --porcelain`（收工）：
  ```
   M .workbuddy/memory/MEMORY.md
   M conformance/extensions/analytics.x6/expected/analytics.json      (r45 在途)
   M conformance/extensions/analytics.x6/input/analysis.yaml          (r45 在途)
   M docs/planning/integrate-sc-mini/DECISION-JOURNAL.md
   M docs/planning/integrate-sc-mini/PROGRESS.md
   M internal/analytics/compile.go                                    (r45 在途)
   M internal/analytics/sqlgen.go                                     (r45 在途)
   M internal/analytics/sqlgen_test.go                                (r45 在途)
   M internal/analytics/types.go                                      (r45 在途)
   M internal/analytics/validate.go                                   (r45 在途)
   M internal/conformance/agui_e2e_test.go                            ← 本批
   M internal/conformance/targetlayer.go                              (兄弟会话在途)
   M internal/conformance/testdata/agui-e2e/events_all.ndjson         ← 本批
   M internal/conformance/testdata/agui-e2e/results.json              ← 本批
  ?? .workbuddy/memory/2026-10-14.md
  ?? .workbuddy/skills/scc-lowcost-regress.zip
  ?? conformance/extensions/analytics.x6/expected/sql/{visits_vs_prev,visits_vs_prev_prev,visits_year_ago,visits_year_ago_prev,deals_year_ago,deals_year_ago_prev}.{mysql,sqlite}.sql  (r45 在途)
  ?? docs/planning/integrate-sc-mini/reports/R45-{tf7-compare,tir-scope,value-gate}.md
  ?? internal/conformance/value_gate_test.go                         (r45-value-gate 在途)
  ?? docs/planning/integrate-sc-mini/reports/R46-agui-corpus-resync.md ← 本批
  ```
