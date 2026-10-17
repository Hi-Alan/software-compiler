# PROGRESS 归档：§94–§98（2026-10-15 至 2026-10-16）

> 从活页原样移出。章节号保留。新会话不要读本文件，除非要查这几节的原文。
> 活页索引在 `PROGRESS.md` §6。

## 94. 第六次拆分与 R67 补记（2026-10-15）

本轮只改进度文件和决策台账，不改编译器。

**已在主线、但本文件此前没写的事实**

- `c914bea`：S7b 编译器侧第一片。施工单 `tasks/S7b-compiler-slice1.md`。lead 复核记在该文件 §10：`analytics.x6` 为 `checks: 135`，T0 135 passed / 0 skipped。本轮没有重跑。
- 该片覆盖了 D-36 的「本轮不派实现批」，但只覆盖 Go 侧。PHP、`packages/analytics-laravel` 仍然没有。
- 已知缺口两条，已写在代码注释里：duration 派生表内部不加孔；投影不给 duration 的起止列造逻辑字段名。
- 另有一条待裁：via 降级路径在产物中不可达。见 §3 #22。

**D-38（补记，不是新裁决）**

owner 下令做这一片的原话已经写在施工单 §0，代码已经合入。台账此前没记，因为当时 `DECISION-JOURNAL.md` 有别的会话在写。本轮补上 D-38，避免下一会话把 D-36 第 6 条读成「编译器侧第一片不该存在」。

**本轮不做**

- 不派 S6a / S6b 阶段 B / S7b PHP。

**D-39（2026-10-15）已落地**

owner 原话：「§3 三项按推荐。下一刀只改注释和映射表，不派 PHP、不派 S6a、不派 S6b。」

- #22：`compile.go` 的 `viaJumps` 调用、`sqlgen.go` 的 `LEFT JOIN` 循环各加一段注释。代码路径保留。
- #20：`BIR-033/034/035` 改为暂不迁移。未注册 `KERN-023/024/025`。统计 映射 211 / 暂不迁移 20 / 删除 2，合计 233。
- #21：T2 24 条继续冻结，无代码。

---

## 95. D-40 与 D-41（2026-10-15）

D-40 只承认 `tasks/S7b-php-slice1.md`，不写 PHP，不裁 §8。

D-41 原话：「施工单 §8 五项按推荐。会话程序不进本片；投影允许多文件；非加性不定义补零；三条派生表照跑并声明行级缺口；按此开工写 PHP。S6a、S6b、T2 仍不派。」

本轮只记裁决。`packages/analytics-laravel` 尚未创建。S6a、S6b、T2 仍不派。

---

## 96. S7b PHP 第一片交付（2026-10-15）

**报告**：`reports/S7b-B.md`（交付报告，逐项闸门 + 变异矩阵 + MySQL 结论 + 行级孔声明）。**基线**：`a85db84`（施工单锚点）。
**包**：`packages/analytics-laravel`（47 文件不含 `vendor/`；非测试源码 1,314 行）。

### 96.1 四个闸门（本轮实跑）

| 闸门 | 命令 | 结果 |
|---|---|---|
| 单元/端点 | `vendor/bin/phpunit`（容器 `scc-acceptance-php:8.4`） | **OK (56 tests, 490 assertions)** |
| 变异矩阵 | `python3 scripts/mutation-verify.py` | **ALL 12 MUTATIONS CAUGHT** |
| MySQL 执行 | `bash scripts/analytics-mysql-gate.sh` | **14/16 匹配；2/16 被引擎拒绝；0 不匹配**（退出 1，BLOCKING） |
| 干净目录 | `bash scripts/clean-install-acceptance.sh` | **PASS**（173 文件、无 vendor 起装、56 tests 绿、9 条路由级执行） |

### 96.2 六项完成线（D-36 #5）逐项有闸门

catalog 交集（`CatalogEndpointTest`·M4）· 越权拒绝（`FieldAuthorizationTest` 5 条正负对）· 补零与守恒（`ZeroFillAndConservationTest` 8 条·M1）· 行级槽位（`RowLevelSlotTest` 5 条·M2/M3/M6/M10/M11/M12）· MySQL（`analytics-mysql-gate.sh`）· median 真结果（`GoldenValueGateTest`·M5）+ 未覆盖形状拒绝（`DialectAndShapeGateTest` 7 条·M7/M8）。

### 96.3 两处真实实现缺陷（闸门先红后修，非测试错）

1. `compileWheres` 契约含前导 `where` 关键字（`Grammar.php:267-269`）⇒ 抽出谓词后直接拼装出 `... AND where (0 = 1)` 语法错。修：`WhereExtractor` 剥 `where `，约定变更即抛错（M11 承重）。
2. 槽位 `?`→`:scc_w_N` 的**名字**计数器与 binding **本地索引**被我误用同一变量 ⇒ 第二槽错绑。修：分离 `$position`/`$next`（M12 承重）。

### 96.4 🔴 阻塞发现：2/16 committed MySQL 语句在主机 sql_mode 下被拒

`visits_by_priority`（GROUP BY 裸 `CASE`，SELECT 外包 `COALESCE(CAST(…))`）与 `visits_by_month`（`DATE_FORMAT` 同形）触发 **`ERROR 1055`**（`ONLY_FULL_GROUP_BY`）；relaxed 模式下**两条值都 MATCH** ⇒ 纯**形状**缺陷（非算术错）。修复落点 `internal/analytics/sqlgen.go` 与 committed conformance SQL **均在本片禁改域** ⇒ 按纪律报红，⛔ 未放宽引擎模式掩盖。**待 owner 裁处置（编译器侧切片修 → 重生成 golden）。**

### 96.5 🔴 行级孔声明（D-41 #4 / S0-4，⛔ 不得宣称全覆盖）

`duration_by_stage` / `duration_decision_days` / `median_decision_days` **各声明恰好一个槽位，位于外层 `Deal` 关系**（committed `analytics.slots.json` 实读：`[':scc_auth_0','Deal','deals',required]`）。**内层 `visits` 聚合不携带槽位记号 ⇒ 内层 visits 扫描没有行级孔。** 三条照跑、槽位填 `1 = 1`。⊘ 不宣称行级全覆盖；⊘ 不在本片加编译器孔；⊘ 不整条拒绝。编译器侧缺口 (a) 已登记于 `tasks/S7b-compiler-slice1.md` §10。

### 96.6 边界

- ⛔ 未改任何既有文件；禁改域（`internal/analytics/**`、`internal/conformance/**`、`templates/**`、`cmd/agui-emit/**`、`targetlayer.go`、`AGENTS*.md`、`sra-laravel` 公开接口）逐一未动。
- ⛔ **未提交**（S0-5）。若提交须路径限定。
- 未派：会话 spec 程序、`projection.go` 改动、非加性补零、编译器侧行级孔、S6a/S6b/T2（D-41 §8 五项）。
- 已知限制：PHP 镜像无 `pdo_mysql` ⇒ MySQL 闸门为「PHP 发射器 + `mysql:8.0` CLI」分工；字段授权在 Go conformance 侧仍无活闸门（本片只在 PHP 侧补正负对）。

---

## 97. D-42 编译器侧小片：两条维度语句 `GROUP BY` 形状修复（2026-10-15）

**报告**：`reports/S7b-C.md`。**开工令**：D-42。**基线**：`a85db84`。原话：「两条 MySQL 形状按推荐，另开编译器侧一小片。不放宽 sql_mode，不改 PHP 包。S6a、S6b、T2 仍不派。」

### 97.1 根因与修法

`internal/analytics/sqlgen.go` 的 `dimension()` 旧版返回**两个**表达式：`GROUP BY` 用**原始** `expr`，`SELECT` 用**键转换** `key_cast(expr)`（`templates/laravel/target.yaml:122-124`）。MySQL 8 `ONLY_FULL_GROUP_BY` 只认"选列函数依赖于 `GROUP BY`"：`GROUP BY` 是**裸列**时看得穿（`visits_by_status` 通过），是**表达式**（bucket / boolean CASE）时拒绝 ⇒ **`ERROR 1055`**。

**修法**：`dimension()` 改为返回**单个键表达式** = `key_cast(expr)`，`GROUP BY` 与 `SELECT` 用它**同一个**表达式。理由不只是迁就引擎——契约要求**上报的键就是被转换的键**；两侧一致后 `NULL` 与它上报的空键 `''` 落**同一组**（旧写法一个键对应两个组）。落点：`sqlgen.go` 的 `dimension()` + 唯一调用点 `buildComposed()`，`+28/−13`。**未改 `templates/**`**（词汇表本身正确）。

### 97.2 先红证据

改代码、**未重生成**时 committed golden **先红**，精确点名 **8 产物 = 4 查询 × 2 方言**（`duration_by_stage` / `visits_by_month` / `visits_by_priority` / `visits_by_status`），差异**全部且仅在 `GROUP BY` 行**；四份 JSON 与 skill **未变**。

### 97.3 golden 重生成（⛔ 不手改）

- `S7A2_REGEN_SQL=1 <fresh-scc> conformance --extension analytics.x6` ⇒ 写 37 产物，`git diff --stat` **恰好 8 文件各 1 行**。
- ⚠️ **不能用 `go test` 触发 regen**：`analytics_artifact_test.go:34-36` 把扩展复制到**临时目录**再跑，regen 只写临时副本 ⇒ 必须走 CLI。
- ⚠️ **不能用仓库根 `./scc`**（陈旧二进制）；本轮用 `go build -o /tmp/s7bc-scc ./cmd/scc`。

### 97.4 值中性（D-42 判据 4）

`gen_results.py`（执行 committed `.sqlite.sql`）对**修复后**语句重生成 `results.json` ⇒ `git diff` **为空**：16 条查询行值全不变。⇒ 形状中性的等价改写。

### 97.5 五门实跑

| 门 | 结果 |
|---|---|
| `go test ./internal/analytics/...` | ok |
| `go test ./internal/conformance/...` | ok |
| conformance CLI（`--extension analytics.x6`） | conformant · checks **135** · T0 **135 passed / 0 skipped** |
| **MySQL 闸门** | **16/16 执行并匹配；0 被拒；0 不匹配**（默认 `sql_mode`，⛔ 未放宽） |
| PHP 套件（对**新**产物） | **OK (56 tests, 490 assertions)** |
| 全仓 `go test ./...` | **EXIT 0**（27 包，无 FAIL） |

### 97.6 边界

- **不放宽 `sql_mode`**；**不改 PHP 包**（`packages/analytics-laravel/**` 零编辑）；**未动 `templates/**`**。
- 本片改动 = `internal/analytics/sqlgen.go` + 8 个 `expected/sql/*` + `DECISION-JOURNAL.md`（D-42）。工作区 `internal/analytics/compile.go`、`internal/conformance/targetlayer.go` 是**兄弟会话在途**（非本片）。
- ⛔ **未提交**。未派：S6a/S6b/T2、会话 spec 程序、`projection.go`、非加性补零、编译器侧行级孔。

---

## 98. R68 核对（2026-10-16）

`.workbuddy/memory/2026-10-15.md` 末尾已记四条核对通过：`dimension()` 两侧同一 `key_cast`；8 个 golden 的 GROUP BY 与 SELECT 键逐字相同；`packages/analytics-laravel/**` 与 `templates/**` 在 S7b-C 之后无新源码编辑；§0 与 README 已指向 §97。本轮零编辑，未提交。

下一步仍是不开新片。

