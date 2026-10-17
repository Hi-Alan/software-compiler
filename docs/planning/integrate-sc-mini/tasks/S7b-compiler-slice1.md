# S7b 编译器侧第一片（不写 PHP）— 施工单

- **日期**：2026-10-15
- **权威**：`DECISION-JOURNAL.md` **D-36**（路线）+ 本轮 **owner 指令**（四问四答，见 §0）
- **性质**：**实现批**（Go 侧）。⛔ 不写 PHP、⛔ 不新增 `packages/analytics-laravel`。
- **行号锚点**：本单全部 `文件:行号` 由 lead 在 **HEAD = `2383341`** 亲核；行号漂移须重新核对，⛔ 不凭本单数字下结论。
- **地位**：本单**冻结形状**（§2/§5 的 JSON 形状）。实现批按本单施工；偏离形状须先回来改本单。

---

## 0. owner 本轮指令（逐字）

> S7b 编译器侧第一片，不写 PHP：
> 新增只给宿主的 analytics.projection.json（物理表列、方言词汇、字段授权、闭集词汇）。catalog 响应里仍然没有表名和列名。
> 在主表 {where} 和 EXISTS 内部的 WHERE 留谓词孔，并和 SQL 一起输出槽位清单。
> 带 JOIN 的查询直接拒绝。
> 方言只接受 mysql 和测试用的 sqlite

**四问四答（冻结，⛔ 不得自行改判）**

| # | 问题 | owner 裁定 |
|---|---|---|
| 1 | 「带 JOIN 的查询直接拒绝」的边界 | **「需要在 join 条件上增加槽位 `{where}` 的暂时拒绝」** —— ⛔ **不是**字面拒绝所有含 JOIN 的查询 |
| 2 | 槽位清单载体 | **独立 `analytics.slots.json`**（与 SQL 同源产出，按 query id 索引） |
| 3 | JOIN 拒绝的诊断码 | **复用 `PRES-047`**；⛔ 不开新号位、不改映射表 |
| 4 | 方言「只接受 mysql + sqlite」 | **只钉闸门，不加 CLI 参数**（闭集已存在） |

---

## 1. D1｜谓词孔（两个孔位，**只有这两个**）

**要求**：编译器在**每个被扫描的主表的谓词表**里留一个记号；记号必须**在套进整句模板之前**放进谓词列表，因此它落在模板的**内层** `WHERE`。

**孔位 1 —— 主表 / 整句 `{where}`**（现有四处替换点，`:688` / `:746` / `:808` / `:894` of `internal/analytics/sqlgen.go`）
- 做法：`b.predicates(q)` 返回的切片**追加**本查询的记号项。
- `templates/laravel/target.yaml:106-111` 的 median 整句模板，`{where}` 已在**内层**子查询 ⇒ 追加即满足 D-36 §3「内层」。

**孔位 2 —— `EXISTS` 子查询内部的 `WHERE`**（`internal/analytics/sqlgen.go:1052-1054`）
- 做法：`inner` 切片（`:1041-1052`）追加该项自己的记号。
- ⚠️ 判别要点：`inner = append(inner, r.On)`（`:1052`）——EXISTS 的相关条件本来就并进内层 `WHERE`，所以此处留孔与现结构**一致**。

**⛔ 本片不做的孔位**
1. **`JOIN … ON`**：`j.On` 是 IR 里的静态串（`internal/analytics/compile.go:113`），无谓词表。⛔ 本片**不改造 IR** 去支持它 —— 改为**拒绝**（见 §3）。
2. **duration 派生表内部的 `WHERE`**（`internal/analytics/sqlgen.go:823-829` 的 `durationJoin`：`INNER JOIN (SELECT … FROM visits GROUP BY customer_id) dur0 ON …`）。owner 只要求「主表 `{where}` + EXISTS 内部 `WHERE`」两处 ⇒ **派生表不加孔**。此为本片**已知覆盖面缺口**，须在报告中显式登记（⛔ 不得静默）。

**记号形式（冻结）**
- 记号 = `:<name>` 形态的**命名参数**，与既有 `:from` / `:to` 同一词法类：`"scc_auth_" + <n>`，`n` 从 **0** 起，**按该查询内的出现顺序**编号。
- ⛔ 记号**必须方言无关**：同一查询的两个方言文件里出现**同一个**记号（`predicates` 的构造序在两个方言下相同）。
- ⛔ 记号**不得**进入 `analytics.json` 的 `params` 绑定列表（它是**待替换的 SQL 片段**，不是绑定值）。

## 2. D2｜`analytics.slots.json`（槽位清单，**形状冻结**）

**位置**：与 `sql/` 并列，写在 `-o` 输出目录。**producer**：与 `GenerateSQL` **同源**（`cmd/scc/analytics.go:193` 之后、写盘段）。

**形状**（字段名冻结；按 `query_id` 升序、槽位按出现序，保证字节可复现）

```json
{
  "app": "analytics_x6",
  "schema_version": 1,
  "queries": [
    {
      "query_id": "visits_by_priority",
      "dialects": ["sqlite", "mysql"],
      "slots": [
        { "token": ":scc_auth_0", "entity": "Visit", "alias": "visits", "required": true }
      ]
    }
  ]
}
```

- `token`：§1 冻结的记号（含前导 `:`）
- `entity` / `alias`：该孔所属**被扫描实体**与其 SQL 别名（主表别名为物理表名；EXISTS 内为 `RequireIR.Alias`）
- `required`：本片恒 `true`（有授权来源时替换为真实谓词，无来源时替换为 `0 = 1`）
- 文件以 `\n` 结尾（与既有产物一致）
- ⛔ 不得把 `sqlgen.go` 的 IR 内部结构直接序列化进本文件（本文件是**宿主契约**，不是 IR dump）

## 3. D3｜JOIN 拒绝（`PRES-047`）

**判据（冻结）**：查询包含 **via 链 hop**（`DimensionIR.Via` 非空 ⇒ 该维度 `Jumps []JoinIR` 非空，`internal/analytics/compile.go:594-604` / `:630-649`）⇒ **拒绝**。
**理由**：该 hop 扫描的是**另一个物理表**（例：`visits_by_customer_level` 的 `LEFT JOIN customers ON visits.customer_id = customers.id`，`conformance/extensions/analytics.x6/expected/sql/visits_by_customer_level.sqlite.sql`），其行级可见性**只能**落在 `ON` 上（落 `WHERE` 会把 `LEFT JOIN` 降级为 `INNER JOIN`）⇒ 本片不表达 `ON` 孔 ⇒ 拒绝。

**⛔ 不拒**：`median_decision_days` / `duration_decision_days` / `duration_by_stage` 的**编译器内部 `INNER JOIN` 派生表**（同族的 `durationJoin`）。它们的孔位需求落在派生表内部 `WHERE`，而本片**不为派生表留孔**（见 §1 ⛔2）⇒ 不触发本拒绝。**保持这三条查询可编译**。

**诊断**：`PRES-047`，`Location` **精确**指向违规维度（例：`analysis.yaml` 中该 query 的 `dimensions[i]` 路径）。⛔ `Location` 不得留空。
**时机**：在**编译期**（`internal/analytics` 的 IR 构建/校验路径）拒绝 ⇒ `scc analytics` 非零退出，**不写盘**。

**⚠️ 语料连带面（与本批同域，⛔ 不得留给下一批）**：`conformance/extensions/analytics.x6/input/analysis.yaml:45-52` 的 `visits_by_customer_level` 会转为**负例**：
- 删 `expected/sql/visits_by_customer_level.{mysql,sqlite}.sql`（2 文件）
- `expected/analytics.json`（manifest）去掉该 query 条目
- 新增 **`negative_patch`** 用例断言 `PRES-047` + 精确 `Location`
- ⚠️ 另须连带 **三处**（lead 纪律）：`internal/conformance/testdata/agui-e2e/{results.json,events_all.ndjson}` + `agui_e2e_test.go` 的 corpus 计数断言；`conformance/extensions/analytics.x6/manifest.yaml` 的用例计数

## 4. D4｜方言闸门

**现状**：`internal/analytics/sqlgen.go:47-52` 已是闭集 `DialectSQLite="sqlite"` / `DialectMySQL="mysql"`，`var Dialects = []string{DialectSQLite, DialectMySQL}`；`templates/laravel/target.yaml` 只有这两臂。
**本片动作（冻结）**：**不加 CLI 参数**。只用测试/golden 把「闭集恰为 `{sqlite, mysql}` 且顺序稳定」钉死（越界即红）。⛔ 不引入 `postgres`、⛔ 不新增方言。

## 5. D5｜`analytics.projection.json`（只给宿主，**形状冻结**）

**位置**：`-o` 输出目录，文件名 **`analytics.projection.json`**（D-36 §4 定名）。
**⛔ 禁令**：不得使用已占用的 `cmd/agui-emit/analytics.schema.json`（D-36 §4；该文件 `:3` 的 `$id` 证明它已是 `cmd/agui-emit` 的唯一输入契约）。
**⛔ 泄漏规则不变**：`catalog.json` **仍然不得出现表名或列名**（`internal/analytics/catalog.go:24-33`）；物理名**只**出现在本投影文件。

**形状**（字段名冻结）

```json
{
  "app": "analytics_x6",
  "subject": "finance",
  "schema_version": 1,
  "tables": [
    {
      "entity": "Visit",
      "table": "visits",
      "columns": [ { "field": "created_at", "column": "created_at" } ]
    }
  ],
  "queries": [
    { "query_id": "visits_by_priority", "tables": ["visits"] }
  ],
  "field_authorization": [
    { "entity": "Customer", "field": "name", "type": "string", "basis": "unrestricted" }
  ],
  "dialect_vocabulary": {
    "sqlite": { "aggregates": {}, "key_cast": "", "buckets": {}, "link": {}, "date_diff_days": "" },
    "mysql":  { "aggregates": {}, "key_cast": "",  "buckets": {}, "link": {}, "date_diff_days": "" }
  },
  "closed_sets": { "aggregates": [], "buckets": [], "periods": [], "anchors": [] }
}
```

**逐项来源（⛔ 不得自创第二套）**
- **物理表列** `tables[]`：实体 → 物理表名 + 该实体被查询引用的物理列。来源必须是**已有的解析路径**（IR 已解析的 `QueryIR.Table` / `MeasureIR.Column` / `DimensionIR` 列，`internal/analytics/compile.go:41` / `:187` / `:690` 注释「the RESOLVED physical column」）。**若今天不存在公开的 field→column 解析路径** ⇒ **stage-0 停手上报**，⛔ 不得在 analytics 里另写一份命名/复数列规则。
- **方言词汇** `dialect_vocabulary`：从**目标（`*render2.Target`）的 `Storage` 词汇**投影，只投 `sqlite` / `mysql` 两臂；⛔ 不得硬编码方言拼写（`internal/analytics/sqlgen.go:14-43` 的方言归属线）。
- **字段授权** `field_authorization`：沿用 catalog 的字段表来源（`catalog.go:63-74` 的 `Fields[].Basis`），同一授权判定（`FieldVisibilityOf`）。
- **闭集词汇** `closed_sets`：沿用 catalog 的 `SpecVocabulary` 单一来源（`catalog.go:79-96`、`:210-218`）。⛔ 不得抄第二份。

---

## 6. 可改域 / 禁改域（⛔ 越界即停手上报）

**可改**
- `internal/analytics/**`（含 `internal/analytics/testdata/**`）
- `cmd/scc/analytics.go`（仅新增产物写盘 + 输出行）
- `conformance/extensions/analytics.x6/**`
- `internal/conformance/**`（**仅** analytics 相关：`analytics_artifacts.go`、`analytics_artifact_test.go`、`value_gate_test.go` 的槽位替换、`testdata/agui-e2e/**`、`agui_e2e_test.go` 计数）

**禁改**
- `packages/**`（⛔ 不写 PHP）、`cmd/agui-emit/**`
- `templates/{vue,laravel-cap,vue-cap}/**`、`templates/laravel/target.yaml` 的**既有语义**（只读；若确实需要改，先停手上报）
- `internal/pattern/**`、`internal/bir/**`、`internal/capir/**`、`internal/pass/**`
- `docs/planning/integrate-sc-mini/DECISION-JOURNAL.md`、`PROGRESS.md`（⚠️ **兄弟会话在途**，⛔ 本批一律不碰）

## 7. 闸门与验收（必须逐条报数）

1. `regress.sh build`
2. `go test -count=1 ./...`（全量；⛔ 不得只跑变更包 —— `regress.sh test` 无参数只跑变更包）
3. `regress.sh conformance analytics.x6`（若该扩展名不在 regress.sh 的硬编码表内，用等价口径并**写明**）
4. **值闸门**：`internal/conformance/value_gate_test.go` —— 🔴 **槽位使 committed SQL 含 `:scc_auth_*`，sqlite CLI 无法绑定** ⇒ 必须**在闸门内把每个记号替换为一个 no-op 谓词后再执行**。
   - ⛔ 替换必须是**语义忠实**的（`1 = 1`，等价于「无限制」= 今天的既有行为），**不是**放宽断言。
   - 🔴 **必须证明闸门仍有牙口**：跑既有突变（`:495` 改值必红 / `:536` MIN→MAX 必红），并**新加一条**「槽位替换后仍能变红」的证据。
   - ⚠️ 已知覆盖面须连同声明：只 sqlite、需 `sqlite3` 否则 SKIP（第三态）。
5. **新闸门**：`analytics.slots.json` 与 `analytics.projection.json` 各进 `analytics.x6` 的字节 golden（`internal/conformance/analytics_artifacts.go` 现比较 `:113-123` 的 catalog；新增两者同式），并**提高** `analytics_artifact_test.go:61` 的计数下限（`passed < 13` ⇒ 按新增产物数上调），且保留 `:78` 的变异必红。
6. **负例**：`visits_by_customer_level` 的 `PRES-047` 断言（码 + `Location` 精确匹配）。

## 8. stage-0 出口（⛔ 不可行即停）

出现下列任一 ⇒ **立即停手，不提交，回报 lead**，⛔ 不得就地绕路或自创新规则：
1. field→column 的既有解析路径不存在（§5 物理表列）。
2. 方言词汇无法从目标词汇投影而不硬编码。
3. 值闸门的槽位替换无法在不放宽断言的前提下成立。
4. 需要改 `templates/laravel/target.yaml` 的既有语义。
5. 任何改动落到 §6 禁改域。

## 9. 交付回执（≤20 行）

一句话结论 / 五个交付物各自状态 / 全量测试与 conformance 的**数字** / 语料连带三处是否齐 / stage-0 是否触发 / 未完成项与理由 / 改动文件清单。

---

## 10. R67 收口登记（lead 复核后追加，⛔ 不含新决策）

**实现批**：`c914bea`（55 文件，+2728/−222）。**lead 独立复核通过**：`regress.sh build` rc=0 · 全量 `go test -count=1 ./...` = **20 包 ok / 0 FAIL** · `scc conformance --level all --extension analytics.x6` = **`checks: 135`，T0 135 passed / 0 skipped**（= 50 core + 48 negative_patch + 37 artifact）· 受控对照（把值闸门填装 `1 = 1` 改成 `1 = 0`）⇒ **3 条测试红**（含主闸门），已还原。

**已登记缺口（实现批写入代码注释）**
- (a) duration 派生表内部 `WHERE` 不加孔（本单 §1 ⛔2）。
- (b) `analytics.projection.json` 的 duration `to_column` / `from_date_column` 未列入（`DurationIR` 只有物理列、无 logical field 名；列出等于造名）。

**🔴 本单未登记、由 lead 补记的已知后果（待 owner 裁处置方式）**
> 「拒绝一切可解析 via 链」使 `Jumps` 降级路径**在已产物中不可达**：
> `compile.go:604` 的 `out.Jumps = viaJumps(...)`（守卫 `len(d.Via) > 0`）→ `sqlgen.go:984` 的 `LEFT JOIN … ON j.On` 循环。
> 因 `validateVia`（`validate.go:150` → `:173` → `:220`）对任何可解析 via 都返回 `PRES-047`，且 `cmd/scc` 在 `result.Failed()` 时**退出且不写盘**，故该循环**不会出现在任何产物里**；语料侧 `input/analysis.yaml` 的 `via:` 计数已为 **0**。
> ⚠️ 这是「暂时拒绝」（owner 语）的**预期后果**，不是本批缺陷 —— 但按本仓「记录而非删除」纪律须登记。**owner 三选一**：① 保留（未来切片重新启用，现状=短期死路径）；② 在 `sqlgen.go:984` 与 `compile.go:604` 加注释显式标注「当前不可达，S7b 后续切片恢复」；③ 删除降级路径与其测试（⛔ 与「暂时拒绝」矛盾，不推荐）。
> ⛔ 本单不代裁；在 owner 裁定前**不改代码**。
>
> 🔴 **2026-10-15 已裁（D-39，方案 ②）**：注释已加在 `compile.go` 的 `viaJumps` 调用处与 `sqlgen.go` 的 `LEFT JOIN` 循环处。路径保留，未删。
