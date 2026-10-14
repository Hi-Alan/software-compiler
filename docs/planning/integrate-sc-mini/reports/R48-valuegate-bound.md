# R48 — `valuegate-bound` 批报告：compare 基线平移能否进值层闸门

- 批次代号：`r48-valuegate-bound`（实现批，分阶段）
- 仓库：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，分支 `integrate/sc-mini`
- 开工/收工锚点：`HEAD = a693449`（本批**未产生任何代码改动**，故收工同锚点）
- 目标缺口：PROGRESS §65.5 #2 / §65.6-2 —— **compare 基线平移目前只有 `analytics.json` 文本 golden 一条判别轴**

## 结论（先给答案）

| 阶段 | 判定 |
|---|---|
| **阶段 0（受控实验）** | 🔴 **不可行** —— 按每条查询自己的 `bound` 绑定 `:from`/`:to` **无法**让基线平移（孪生 `months: -2 → -3`）在值层变得可分辨。 |
| **阶段 1（实现）** | ⛔ **未做**（按任务书「阶段 0 不通过即停」，⛔ 未改任何代码） |

**根因**：committed seed 的时间跨度只有 **10 天**（`2025-12-31` … `2026-01-09`，见下证据）。孪生查询的正确窗口 `[2025-11-01, 2025-12-01)` 与平移后窗口 `[2025-10-01, 2025-12-01)` **都落在 seed 数据之外**，两者计数同为 **0**。平移量错一位改变的只是「两个月前的空窗」与「三个月前的空窗」之差 —— 空窗加空月仍是空窗，值层无从判别。

**附带发现（比原缺口更严重）**：该「最小修法」不仅不判别，还会**反向削弱值层**。当前 committed fixture 里孪生查询值为 `visit_count=5`（因固定窗口恰好落在 2026-01 有数据区）；一旦改成按 `bound` 绑定，孪生落到 2025-11 空窗 ⇒ fixture 变成 `0`。而 §65.2-2 赖以生效的注入（`COUNT(*) → COUNT(*) * 2`）在 0 上仍是 0 ⇒ **该注入也会随之失明**。即「修法」会把一条**非平凡**的值层判别点退化为**平凡零值**。

## 阶段 0 受控实验（原始证据）

### 方法
- 无 sqlite 驱动（`go.mod` 无依赖），用 **`/usr/bin/sqlite3` 3.51.0** 按 `gen_results.py:15-86` 的 SCHEMA + `SEED_*` **逐字建库**（6 visits / 4 deals / 4 customers）。
- 参考锚点：committed `WINDOW.from = 2026-01-01` 即 `anchor: month` 的月首；`months: N` ⇒ `2026-01-01 + N months`。
- 对 `visits_vs_prev` / `visits_vs_prev_prev` 的同一条 SQL 体
  `SELECT COUNT(*) AS visit_count FROM visits WHERE visited_on >= :from AND visited_on < :to;`
  分别按「固定窗口」与「该查询自己的 `bound` 窗口」绑定 `:from`/`:to` 执行。

### 原始输出（sqlite3 -json，原文）

```
== CURRENT fixed gate window [2026-01-01,2026-02-01):
fixed          : [{"visit_count":5}]
twin CORRECT   [2025-11-01,2025-12-01): [{"visit_count":0}]     <- bound[-2,-1) 正确绑定
twin SHIFTED   [2025-10-01,2025-12-01): [{"visit_count":0}]     <- E1 突变 -2->-3
main prev      [2025-12-01,2026-01-01): [{"visit_count":1}]     <- bound[-1,0) 正确绑定
yearago_prev   [2025-01-01,2025-02-01): [{"visit_count":0}]

== visits rows in [2025-10-01,2026-02-01) ==
[{"id":6,"visited_on":"2025-12-31"},
 {"id":1,"visited_on":"2026-01-05"},{"id":2,"visited_on":"2026-01-06"},
 {"id":3,"visited_on":"2026-01-07"},{"id":4,"visited_on":"2026-01-08"},
 {"id":5,"visited_on":"2026-01-09"}]

== deals closed in [2025-01-01,2026-01-01) ==     (空)

-- 补充：主查询平移同样不可分辨 --
visits_vs_prev  correct [-1..0) 2025-12-01..2026-01-01 : [{"visit_count":1}]
visits_vs_prev  shift   [-2..0) 2025-11-01..2026-01-01 : [{"visit_count":1}]
twin            correct [-2..-1) 2025-11-01..2025-12-01: [{"visit_count":0}]
twin            shift   [-3..-1) 2025-10-01..2025-12-01: [{"visit_count":0}]

-- seed 时间极值 --
[{"earliest":"2025-12-31","latest":"2026-01-09"}]
```

### 判定逻辑
- E1 突变 `-2 → -3` 改变的是 `from`：`2025-11-01 → 2025-10-01`；`to` 不变（`2025-12-01`）。
  被新增进窗口的差集月份是 **`[2025-10-01, 2025-11-01)`**（10 月）。seed 在 10 月**零** visits ⇒ 计数不变。
- 一般化：seed 的 visit 全在 `2026-01`，另有 1 条在 `2025-12-31`。**任何**落在 `≤2025-12-01` 或 `<2025-12-31` 的整月窗口都返回 0，`±1` 个月的平移无法移动计数。
- 这不限于孪生：`visits_vs_prev`（主，自带 `-1`）的 `-1 → -2` 平移同样 `1 == 1`；`visits_year_ago_prev`、`deals_year_ago_prev` 的正确窗口也分别是空窗（0）与空集（0），任何平移仍为 0 ⇒ **三条 compare 孪生语料在当前 seed 上整体对值层不可见**。

## 改动文件

**无。** 本批判定为阶段 0 不可行，按任务书 ⛔ 未改任何源码、语料或 fixture。
`git status` 中与本批相关的改动为 **0**（其余 `internal/analytics/sqlgen.go`、`sqlgen_test.go`、`internal/conformance/targetlayer.go`、`PROGRESS.md` 均为**兄弟会话在途修改**，不在本批域内，本批未触碰）。

## 未完成项 / 建议（供 lead / 后续批次裁决）

1. **销掉 §65.5 #2 需要先动 seed，而非闸门**。若要让基线平移进值层：须在 `gen_results.py`（及镜像它的 `value_gate_test.go` 的 `valueGateSeedSQL`）里给 seed **补上跨越平移差集月的 visit**（例如在 `2025-10-15`、`2025-11-15` 各补 1 条）。⚠️ 这会改变**所有** committed fixture 值并拖拽 `agui_e2e_test.go` 计数断言，属**语料/seed 扩容批**，须单独派批并逐条归因，⛔ 不宜塞进本批。
2. **不建议在当前 seed 上做「按 `bound` 绑定」的闸门改动**：如上「附带发现」，它会把孪生 fixture 由 `5` 退化为 `0`，反而削掉 §65.2-2 已有的值层判别点。若要落地，必须与 seed 扩容**同批**进行，否则是净回归。
3. 建议 lead 把本结论登记回 §65.5 #2：**「最小修法」的可行性前提（seed 计数可分辨）经实测不成立**，缺口 #2 的真实前置是 **seed 时空覆盖**，不是闸门绑定方式。

## 环境注记

`regress.sh test ./internal/conformance` 本次 **build failed**，错误为 `internal/analytics/sqlgen.go:573/593: undefined: measureSpecPath / too many arguments in call to unloweredRefusal`。经 `git status` 复核，`internal/analytics/sqlgen.go` 与 `sqlgen_test.go` 正被**兄弟会话 `r48-sqlgen-location` 在途编辑** ⇒ 该构建失败为**并发在途状态**，与本批无关（本批零改动）。待该兄弟会话落定后，conformance 基线应复绿（此前 §65 记载 `analytics.x6 = 133`）。

---

## §2 seed 扩容 + 按每条 `bound` 重绑定（阶段 0' + 阶段 1'，lead 续批授权）

> 本节为续批**追加**，⛔ 未改动上文正文。

### 结论
✅ **可行并落地。唯一成功判据达成**：突变 committed `analytics.json` 的孪生 `months: -2 → -3` 后，**值层闸门变红**（此前绿）。还原后 sha256 复原、`analytics.x6` 复绿 **133**。

### 阶段 0' 受控实验（改文件前 python 试算）
在**扩容后的 seed** 上按「每条查询自己的 `bound`」绑定同一条孪生 SQL：
- `visits_vs_prev_prev` 正确 `[-2,-1)`=[2025-11-01,2025-12-01) → `visit_count=1`（seed 行 7）
- `visits_vs_prev_prev` 平移 `[-3,-1)`=[2025-10-01,2025-12-01) → `visit_count=2`（seed 行 7+8）
⇒ **1 ≠ 2 可分辨**。另两条孪生同理：`visits_year_ago_prev` 1 vs 2（行 9/10）、`deals_year_ago_prev` 1 vs 2（deal 5/6）。

### 改动文件 + 关键行号
| 文件 | 改动 |
|---|---|
| `internal/conformance/testdata/agui-e2e/gen_results.py` | `:87` 新增 `BASE=2026-01-01`；`:132` 新增 `resolve_bound()`（anchor 语义）；`:153` 改写 `bindings()` 为**按 `bound` 解析**；`:52`/`:75-78`/`:110-111` 扩容 seed |
| `internal/conformance/value_gate_test.go` | `:90` `valueGateBase` 取代 `valueGateWindow*`；`:257` 新增 `valueGateResolveBound()`；`:281` 改写 `valueGateBindings()`；新增 `valueGateBound`/`valueGateParam` 类型；`:126`/`:137-140`/`:147-148` 同步 seed 逐字 lockstep |
| `internal/conformance/testdata/agui-e2e/results.json` | 重生成（`gen_results.py` **真执行** SQL）；sha256 `3f331881aa751638e51aae6dbda657c859d7ca0a1e12b5f9eb0033121b9c8761` |
| `internal/conformance/testdata/agui-e2e/events_all.ndjson` | 重生成（regen env `AGUI_E2E_REGEN=1`），随 results.json 值变化 |

### seed 新增行——逐行目的
| 行 | 客户 | 日期 | 目的（查询 / 窗口 / 期望计数） |
|---|---|---|---|
| customer 5 `Echo` | — | — | 承载 past-window 行；**不含任何 duration 窗口内的 deal**，故 R44 INNER-JOIN 判别签名不受扰动 |
| visit 7 | 5 | 2025-11-10 | `visits_vs_prev_prev` **正确**窗口 `[-2,-1)` → 计数 1 |
| visit 8 | 5 | 2025-10-10 | 其**平移**窗口 `[-3,-1)` 差集月 → 使平移后=2（可分辨） |
| visit 9 | 5 | 2025-01-15 | `visits_year_ago_prev` **正确** `[-12,-11)` → 1 |
| visit 10 | 5 | 2024-12-15 | 其**平移** `[-13,-11)` → 2 |
| deal 5 | 5 | 2025-06-01 | `deals_year_ago_prev` **正确** `[-1y,0y)`=[2025-01-01,2026-01-01) → 1 |
| deal 6 | 5 | 2024-06-01 | 其**平移** `[-2y,0y)` → 2 |

### `results.json` 逐条归因（5 条变化，全部可解释，⛔ 无「反正绿了」放过）
| 查询 | old → new | 归因 |
|---|---|---|
| `visits_vs_prev` | 5 → 1 | **修复错误绑定**：正确窗口 `[2025-12-01,2026-01-01)` 只含 visit 6（2025-12-31） |
| `visits_vs_prev_prev` | 5 → 1 | 修复绑定 + seed 行 7（2025-11-10） |
| `visits_year_ago_prev` | 5 → 1 | 修复绑定 + seed 行 9（2025-01-15） |
| `deals_year_ago_prev` | 4 → 1 | 修复绑定 + deal 5（2025-06-01） |
| `visits_by_month` | `[{2026-01:5}]` → `[{2025-10:1},{2025-11:1},{2025-12:1}]` | 修复绑定（窗口 `[2025-07-06,2026-01-02)`）+ seed 行 7/8/6；`to`=2026-01-02 排除了 1/5–1/9 的 2026-01 组 |

**未变 12 条**（含 `customer_stats`=178、`duration_by_stage`=18.33…**1 行**、`median_decision_days`=15、`scoped_total`、`per_avg_amount`、`visits_linked_prior`、`deals_year_ago` 等）⇒ R44 判别签名与既有覆盖面积**逐字未动**。

`events_all.ndjson` 的 diff **恰为上述 5 条**同值变化（`visits_by_month` 行 1→3），无其它漂移。

### E1 断言实验（原文）
- 突变前 sha256：`3f18f12920cfd4a877e10f5040cdabb796dbb6f13b3e72a1ea4139fbca450eba`
- 突变 `analytics.json:660` `"months": -2 → -3` 后，**值层闸门原文**（此前为 `ok`）：
```
--- FAIL: TestValueGateCommittedSQLExecutesToCommittedResults (0.07s)
    value_gate_test.go:485: value gate: 1 committed value(s) do not match what the committed SQL returns:
          visits_vs_prev_prev: row 0 differs
            executed: visit_count=2;
            fixture:  visit_count=1;
FAIL
```
- 文本 golden 同步红（原文）：`conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:`
- 还原后 sha256 = `3f18f12920cfd4a877e10f5040cdabb796dbb6f13b3e72a1ea4139fbca450eba`（**复原**）

### 门禁（强制低成本回归）
| 命令 | 结果 |
|---|---|
| `regress.sh build` | ✅ PASS |
| `regress.sh test ./internal/conformance` | ✅ `PASS ./internal/conformance`（含 `TestValueGate*` 全绿、`events_all.ndjson` golden 绿） |
| `regress.sh conformance analytics.x6` | ✅ `PASS`，日志 `checks: 133` / `133 passed` |

### 未完成项
- 值层仍只覆盖 **sqlite** 方言（§65.5 #4），本批未触及。
- `compare` 的 `previous` **day/week 分支**仍无语料（§65.5 #3）。
- seed 扩容只覆盖**月/年**平移的三条孪生；若未来引入 day/week 平移孪生，须再补对应窗口的 seed 行。

