# S7b 编译器侧小片：两条维度语句的 `GROUP BY` 形状修复 —— 交付报告

- **日期**：2026-10-15
- **基线（实测 `git rev-parse HEAD`）**：`a85db8457d63e23f509b5c430fed36adbeeaf0c9`（分支 `integrate/sc-mini`）
- **开工令**：**D-42**（`DECISION-JOURNAL.md` §2）—— 「两条 MySQL 形状按推荐，另开编译器侧一小片。不放宽 sql_mode，不改 PHP 包。S6a、S6b、T2 仍不派。」
- **上游**：PHP 第一片报告 [`S7b-B.md`](S7b-B.md) §4 的阻塞发现（MySQL 闸门 14/16，2 条被默认 `sql_mode` 拒）。
- **性质**：**编译器侧实现批报告**。改 `internal/analytics/sqlgen.go` 一处 + 重生成 8 个 committed golden。⛔ **未提交**（见 §7）。
- **结论强度**：§3–§6 每条均**本轮实跑**（Go 两套件 + conformance CLI + MySQL 容器闸门 + PHP 套件）。凡"未核实/转述"已显式标注。

---

## 0. 一句话结论

两条被 MySQL 8 默认 `sql_mode` 拒绝的语句，**根因是维度生成器让 `GROUP BY` 用原始表达式、选列用键转换表达式**；改成**两侧用同一键表达式**后，语句在 **MySQL 8 默认 `sql_mode`** 下执行并逐值匹配 `results.json`（**16/16**），且**所有查询的值完全不变**（`results.json` 重生成后 diff 为空）。**未放宽 `sql_mode`，未改 PHP 包，未动 `templates/**`。**

---

## 1. 根因（第一性原理）

`internal/analytics/sqlgen.go` 的 `dimension()` 过去返回**两个不同**的表达式：

- `GROUP BY` 用**原始分组表达式** `expr`（bucket 的 `DATE_FORMAT(…)` / boolean 的 `CASE WHEN … END` / 裸列）；
- `SELECT` 用**键转换** `key_cast(expr)`（`templates/laravel/target.yaml:122-124`：`COALESCE(CAST({expr} AS CHAR), '')` / sqlite 的 `… AS TEXT`）。

**MySQL 8 的 `ONLY_FULL_GROUP_BY`（默认 `sql_mode`）**判定规则是：选列表达式必须**函数依赖于 `GROUP BY`**。当 `GROUP BY` 是**裸列**时，`f(列)` 被认定为依赖（`visits_by_status` 因此通过）；但当 `GROUP BY` 是**表达式**（bucket / boolean CASE）时，选列的外层 `COALESCE(CAST(…))` 是"分组**表达式**的函数"而非"分组**列**的函数"，规则拒绝 ⇒ **`ERROR 1055`**。

这正是 `visits_by_priority` 与 `visits_by_month` 的失败形态；`duration_by_stage`、`visits_by_status` 同形但当时恰好未触发闸门（前者在被拒名单之外因值匹配且… 见下）——统一修复后四条都对齐。

> **证据**：PHP 片闸门的 `ERROR 1055` 原文逐字点名 `visits.is_priority` / `visits.visited_on`（`S7b-B.md` §4）；`relaxed` 模式下两条**值都 MATCH** ⇒ 纯形状，非算术。

---

## 2. 修法

**改动落点**：`internal/analytics/sqlgen.go` 的 `dimension()` 及其唯一调用点 `buildComposed()`。

- **`dimension()` 从"返回两表达式"改为"返回一个键表达式"**：`key_cast(expr)` —— 分组与选列**用同一个表达式**。
- **调用点**：`cols` 与 `b.groups` 都取该键表达式。
- **为什么不改 `templates/**`**：缺陷不在方言词汇（`key_cast` / `buckets` 本身正确），而在"分组用原始、选列用转换"这一**结构选择**。改词汇表是治错了地方。
- **为什么这是契约自己的语义、而非迁就引擎**：契约要求**上报的键就是被转换的键**。两侧一致后，一个原始 `NULL` 与它将上报的空键 `''` 落在**同一组**——旧写法会让 `NULL` 与 `''` 各自成组却上报同一个键（**一个键对应两个组**），新写法消除这一矛盾。

改动规模：`+28 / −13`（含新增说明注释）。

---

## 3. 先红证据（金标确实守住 `GROUP BY`）

改代码后、**重生成之前**，committed golden 比对**先红**，且**精确点名 8 个产物（4 查询 × 2 方言）**：

```
8 artifact(s) differ from their golden:
  sql/duration_by_stage.mysql.sql:12   GROUP BY deals.stage                     → GROUP BY COALESCE(CAST(deals.stage AS CHAR), '')
  sql/duration_by_stage.sqlite.sql:12  GROUP BY deals.stage                     → GROUP BY COALESCE(CAST(deals.stage AS TEXT), '')
  sql/visits_by_month.mysql.sql:7      GROUP BY DATE_FORMAT(…)                  → GROUP BY COALESCE(CAST(DATE_FORMAT(…) AS CHAR), '')
  sql/visits_by_month.sqlite.sql:7     GROUP BY strftime(…)                     → GROUP BY COALESCE(CAST(strftime(…) AS TEXT), '')
  sql/visits_by_priority.mysql.sql:7   GROUP BY CASE WHEN … END;               → GROUP BY COALESCE(CAST(CASE WHEN … END AS CHAR), '');
  sql/visits_by_priority.sqlite.sql:7  GROUP BY CASE WHEN … END;               → GROUP BY COALESCE(CAST(CASE WHEN … END AS TEXT), '');
  sql/visits_by_status.mysql.sql:7     GROUP BY visits.status                   → GROUP BY COALESCE(CAST(visits.status AS CHAR), '')
  sql/visits_by_status.sqlite.sql:7    GROUP BY visits.status                   → GROUP BY COALESCE(CAST(visits.status AS TEXT), '')
```

⇒ 差异**全部且仅在 `GROUP BY` 行**；`analytics.json` / `catalog.json` / `analytics.slots.json` / `analytics.projection.json` / skill **无一变化**。

---

## 4. committed golden 改动清单（重生成，⛔ 不手改）

- **重生成命令**：`S7A2_REGEN_SQL=1 <fresh-scc> conformance --extension analytics.x6`（写仓库真实 `expected/`）。
  ⚠️ **不能用 `go test` 触发 regen**：`analytics_artifact_test.go:34-36` 把扩展**复制到临时目录**再跑，regen 只会写临时副本。走 CLI 才对。
  ⚠️ **不能用仓库根 `./scc`**（陈旧二进制）；本轮用 `go build -o /tmp/s7bc-scc ./cmd/scc` 的产物。
- **实测写入**：`[regen] wrote 37 artifact(s)`；`git diff --stat` 显示**恰好 8 个文件变化、各 1 行**（`8 files changed, 8 insertions(+), 8 deletions(-)`）。
- **文件清单**：`conformance/extensions/analytics.x6/expected/sql/{duration_by_stage,visits_by_month,visits_by_priority,visits_by_status}.{sqlite,mysql}.sql`。

---

## 5. 值中性证明（D-42 判据 4）

`results.json` 由 committed `.sqlite.sql` **真执行**生成（`internal/conformance/testdata/agui-e2e/gen_results.py:197-202`）。用**修复后的** sqlite 语句重跑生成器：

```
python3 gen_results.py <expected/analytics.json> <expected/sql> <results.json>
→ {"visits_by_status":3,"scoped_total":1,"visits_by_priority":2,"visits_by_month":3, …（16 条）}

git diff --stat -- internal/conformance/testdata/agui-e2e/results.json
→（空）
```

⇒ **所有 16 条查询的行值完全不变**，修复是**形状中性的等价改写**。这也反向印证了 PHP 片闸门"relaxed 模式下值 MATCH"的判读。

---

## 6. 四门实跑结果

| 门 | 命令 | 结果 |
|---|---|---|
| Go 分析轨 | `go test ./internal/analytics/... -count=1` | **ok** |
| Go conformance | `go test ./internal/conformance/... -count=1` | **ok** |
| conformance CLI（T0） | `<fresh-scc> conformance --extension analytics.x6` | **conformant · checks: 135 · T0 135 passed / 0 skipped** |
| **MySQL 执行闸门** | `packages/analytics-laravel/scripts/analytics-mysql-gate.sh` | **16/16 执行并匹配 commit黄金；0 被拒；0 不匹配**（默认 `sql_mode`） |
| PHP 套件（对**新**产物） | `vendor/bin/phpunit`（容器 `scc-acceptance-php:8.4`） | **OK (56 tests, 490 assertions)** |
| 更广回归 | `go vet ./internal/analytics/` · `go test ./cmd/... -count=1` | 通过（`cmd/agui-emit`、`cmd/scc` ok） |
| 全仓回归 | `go test ./... -count=1` | **EXIT 0**（27 包 ok/no-test-files，**无 FAIL**） |

**MySQL 闸门关键行**（修复前 vs 后）：

```
之前：14/16 … 2 rejected by the engine (visits_by_priority, visits_by_month) → BLOCKING
之后：16/16 executed and matched the committed golden; 0 rejected; 0 mismatched → PASS
```

⇒ 两条先前阻塞的语句现已在 **MySQL 8 默认 `sql_mode`** 下通过，且闸门仍对"默认模式拒绝"记 FAILURE（**未放宽模式**）。

---

## 7. 边界（逐条对照 D-42）

1. **不放宽 `sql_mode`** ✅ —— 闸门未改判定，容器仍以 MySQL 8 默认模式执行；修复落在产物形状。
2. **不改 PHP 包** ✅ —— `packages/analytics-laravel/**` 本片**零编辑**（仅由 PHP 片创建，本轮未触碰）；PHP 侧只读新产物且套件仍全绿（§6）。
3. **不改 `templates/**`** ✅ —— `git status -- templates` 为空。
4. **禁改域核对**：本片改动仅 `internal/analytics/sqlgen.go` + 8 个 `conformance/extensions/analytics.x6/expected/sql/*` + `DECISION-JOURNAL.md`（D-42）。
   ⚠️ 工作区里 `internal/analytics/compile.go`、`internal/conformance/targetlayer.go` 的改动是**兄弟会话在途**（D-39 注释 + 第六次拆分），**非本片**。
5. **⛔ 未提交**：本片未获明确提交要求。若提交须**路径限定**，且不夹带兄弟会话在途改动。

---

## 8. 未派事项（承接 D-42 第 5 条，⛔ 不进本片）

- S6a 批次 1/2/3、S6b 阶段 B、T2 审计 24 条 —— **仍不派**。
- 会话 spec → SQL 专用程序、`internal/analytics/projection.go`、非加性补零、编译器侧行级孔 —— 仍按 D-41 §8 五项冻结。
