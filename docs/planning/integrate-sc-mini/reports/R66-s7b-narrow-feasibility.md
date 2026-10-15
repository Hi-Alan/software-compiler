# R66｜S7b 阶段 B「窄版方案 ②」承重假设可行性（只读）

- **日期**：2026-10-15
- **路线权威**：`DECISION-JOURNAL.md` **D-36**（`:1105-1125`）。⛔ `reports/DECISION-R65-s7b-stage-b.md` 的 D4 方案 ① 已失效（D-36 明文 `:1111`）。
- **行号锚点**：**HEAD = `afff235`**（`git rev-parse HEAD` 实测）。除兄弟会话在途文件（`internal/conformance/targetlayer.go`、`AGENTS.md`、`AGENTS-03-engineering-discipline.md`、`.workbuddy/memory/**`）外，工作区与 HEAD 一致；本报告引用的 `.go` / `.yaml` / `.json` 均在 HEAD 核对。
- **性质**：**只读侦察**。本文件是本轮**唯一**新增文件；⛔ 未改任何代码 / schema / 模板 / PHP；⛔ 未 `git add` / `git commit`；⛔ 未碰在途脏文件。
- **证据等级**：全部为 🅒（亲读 committed 内容 + 文件:行号）。**未跑任何测试**（只读批）。凡「倾向 / 可能 / 未核实」已显式标注；**结论强度不超过证据强度**。

---

## ① 结论一句话

**部分成立。** 决定性的承重假设（问 3：`sra-laravel` 公开接口足以「用编译器别名套 Eloquent 查询并取出 WHERE」，**无需改公开接口**）**成立**；问 1（谓词孔）**部分成立**——单一 `{where}` 与 EXISTS 子查询内 `WHERE` 处**可直接留孔**，但「JOIN 的孔挂 `ON`」**今天不能表达，需改造 IR**；问 2（槽位清单 JSON 载体）**不成立为「已有」**——今天 analytics 产物里**无**任何占位记号/槽位清单，须新增。

⇒ **不触发 stage-0 停手**（停手条件 = 问 3 不可行）。问 4/5 继续展开。

---

## ② 逐问交付

### 问 1｜谓词孔的位置

**结论：今天的 `{where}` 是「整句模板的**单一** where」，不是「每个被扫描表一个」；它落在 median 模板的**内层**子查询 `WHERE`。判定 = 单一 `{where}` 与 EXISTS 内 `WHERE` **可直接留孔**；JOIN 的 `ON` **需改造**（今天不可表达）。**

**(a) 单一 where，非 per-table。**
`sqlBuilder.predicates(q)`（`internal/analytics/sqlgen.go:1031-1057`）返回**一个**`[]string`：先窗边（`:1033-1035`），再逐个 require 的 `EXISTS`（`:1036-1055`）。三个整句模板形态都在**套模板前**把它拼成一条：
- `buildWholeQuery`（median）：`sqlgen.go:680-688`——`preds := b.predicates(q)`，`strings.ReplaceAll(sql, "{where}", strings.Join(preds, " AND "))`（`:688`）。
- `buildPerAvg`：`sqlgen.go:730-746`（`:746` 同式）。
- `buildDuration`（median 整查询臂）：`sqlgen.go:800-808`（`:808` 同式）。
- 组合形态（无整句模板）：`buildComposed` 直接落 WHERE——`sqlgen.go:889`（取 preds）· `:894`（`"\nWHERE " + strings.Join(preds, " AND ")`）。

⇒ 没有「每个被扫描表各自的谓词表」这一结构；被扫描表的谓词全部汇入**一条**语句级 WHERE（`:894`）。

**(b) median 模板里 `{where}` 在内层。**
`templates/laravel/target.yaml:106-111` 的 median 整查询式：
```
SELECT COALESCE(AVG(_m._v),0) AS _v FROM (SELECT {column} AS _v, ... FROM {table}
WHERE ({where}) AND {column} IS NOT NULL) _m WHERE _m._rn >= ... AND _m._rn <= ...
```
⇒ `{where}` 落在**内层**子查询 `FROM {table} WHERE (...)` 内，**不是**外层。这与 D-36「套进 median 等整句模板之前放好…内层」的要求**相符**（`:1115`）。

**(c) 另一条 `{where}` 消费路径（须区分，⛔ 不混谈）。**
`internal/render/v2/context_reporting.go:381`（`reportingStatsSQL`，`:360-382`）是**reporting 轨**（`tir.Metric`）的 `{where}` 生产者，与 analytics 轨（`sqlgen.go` 的 `buildWholeQuery/buildPerAvg/buildDuration`）是**两条独立**路径，只是**共用同一** `target.yaml` 模板。D-36 说的是 **analytics 轨**。

**(d)「JOIN 的孔挂 `ON`、EXISTS 的孔挂子查询内 `WHERE`」今天能否表达：**

| 孔位 | 产出点（`文件:行号`） | 今天能否表达 |
|---|---|---|
| 主表 / 整句 `{where}` | `sqlgen.go:688` / `:746` / `:808` / `:894` | ✅ **可直接留孔**——`preds` 是一个切片，追加一个 auth 记号（如 `:__auth_0`）即落在模板内层 WHERE |
| `EXISTS` 子查询内 `WHERE` | `sqlgen.go:1053-1054`：`kw+" (SELECT 1 FROM "+r.Table+" AS "+r.Alias+" WHERE "+strings.Join(inner, " AND ")+")"` | ✅ **可直接留孔**——`inner` 就是该 require 自己的谓词切片（`:1041-1052`），追加一项即在子查询 WHERE 内 |
| `JOIN … ON` | `buildComposed` `sqlgen.go:880-888`（`:886` `" ON " + j.On`）；via 跳来源 `JoinIR.On`（`compile.go:113`）；duration join `sqlgen.go:823-829` | ❌ **今天不能表达**——`j.On` 是 IR 里**预先解析好的静态字符串**（`compile.go:106-114`），没有谓词表/孔位结构。要在 `ON` 上留孔，须改造 `JoinIR`（新增孔字段或把 `On` 拆成谓词表）与 `buildComposed` / `durationJoin` |

⚠️ 判别要点：`inner = append(inner, r.On)`（`:1052`）——EXISTS 的相关条件也是**并进内层 WHERE**，不是 `ON`。所以「EXISTS 的孔挂子查询内 WHERE」与现结构一致；「JOIN 的孔挂 ON」与现结构**不一致**。

---

### 问 2｜槽位清单 JSON 载体

**结论：今天 analytics 产物里「**无**」任何「占位记号 / 槽位 / 别名」清单。**

检索证据（两种手段，命中总数）：
- 手段 A（Grep 工具，全仓非测试）：`{where}` 命中 `internal/analytics/sqlgen.go` 3 处替换点 + `context_reporting.go:381` + `templates/*/target.yaml` 模板；**均为模板占位符，非产物清单**。
- 手段 B（`/usr/bin/grep` 于产物结构）：产物类型 `SqlManifest`（`sqlgen.go:248-257`）· `SQLQuery`（`:200-246`）字段为 `Columns/Params/Order/Limit/Rows/Files/Generated/CompareOf`——**无** slot/placeholder/记号字段。`SQLParam`（`:130-146`）只承载**绑定值**（`Kind/Layout/Bound/Value`），**不是** auth 槽位。

**别名**仅作为**完整编译 IR**（`analytics.ir.json`）的一部分存在，且非「槽位清单」：`JoinIR.Alias`（`compile.go:111`）· `RequireIR.Alias`（`compile.go:120`）· `DurationIR.JoinAlias`（`compile.go:155`）。它们没有「实体 / 记号 / 是否必需」语义，也**无运行时消费者契约**。

**要点（⛔ 不写实现方案，只登记缺口）**：
> 需要新增一个结构，承载 **实体 + 别名 + 记号（placeholder token）+ 是否必需（required）** 四类信息；其挂载点须与 SQL 产物同源产出（今天 `SQLFile`/`SQLQuery` 均无此面）。这与 D-36 第 3 条「JSON 只是槽位清单」是**待建项**，非现成物。

---

### 问 3｜🔴 `sra-laravel` 的 `WHERE` 抽取可行性（承重假设）

**结论：可行 —— 调用方可以用编译器给定的别名套一个 Eloquent 查询并取出其 `WHERE`，且「**无需**修改 `sra-laravel` 的公开接口」。**（🅒 静态阅读；未运行，理由见 §④-[自决]1）

**(a) `sra-laravel` 公开接口（已提供「对 Eloquent Builder 施加 WHERE」的入口）。**
- 契约 `Authorizer`：
  - `scopeVisible(mixed $user, mixed $query): mixed`——docblock 明写「Apply SQL-compiled read visibility to an Eloquent query (OR of grant scopes)」。（`packages/sra-laravel/src/Contracts/Authorizer.php:37`）
  - `scopeAbility(mixed $user, string $ability, mixed $query): mixed`（同文件 `:45`）。
- 实现 `SraAuthorizer`：`scopeVisible`（`src/SraAuthorizer.php:160`）· `scopeAbility`（`:182`）——二者**公开**，接受 `Illuminate\Database\Eloquent\Builder` 并**返回被变异的 Builder**。
- WHERE 的**产生处**：`ScopeCompiler::apply`（`src/Scope/ScopeCompiler.php:34-56`）用 `$query->where(closure)` / `orWhere` / **`whereRaw('0 = 1')`**（`:51`）往 Builder 上叠 WHERE。
  ⭐ **旁证**：`:51` 的 `whereRaw('0 = 1')` **正是** D-36「没有授权来源时，换进去的谓词是 `0 = 1`」的既有语义（`:1115`）。

**(b) 「用编译器给定的别名套一个 Eloquent 查询」。**
Laravel 12 公开 API 支持别名 FROM：`Illuminate\Database\Query\Builder::from($table, $as = null)`（`vendor/.../Query/Builder.php:541`，**本机已安装 laravel/framework v12.69.3**）；Eloquent `Builder::__call` 把 `from(...)` 转发给底层 query 并**返回 Eloquent Builder 自身**（`vendor/.../Eloquent/Builder.php:2240-2242`），故 `$model->newQuery()->from($table, $alias)` 仍是 `Builder`，可直接喂给 `scopeVisible`（后者要求 `instanceof Builder`，`SraAuthorizer.php:162`）。
⚠️ 注意 `scopeVisible` 读 `$query->getModel()::class`（`:166`）用于 `ControlledByParent` 查表——模型类仍须是宿主真实模型；别名经 `from` 施加，**不改接口即可**。

**(c) 「取出它的 WHERE」。** 全部走 Laravel 公开成员，**不经 `sra-laravel` 新方法**：
- `Illuminate\Database\Eloquent\Builder::getQuery()`（`vendor/.../Eloquent/Builder.php:1981`）→ 底层 `Query\Builder`。
- `Query\Builder::$wheres` 为 **public 属性**（`vendor/.../Query/Builder.php:143`）。
- `Query\Builder::getGrammar()`（`:4702`，public）→ `Grammar::compileWheres(Builder $query)`（`vendor/.../Query/Grammars/Grammar.php:226`，public）把 WHERE 编译成 SQL 文本；绑定经 `Query\Builder::getBindings()`（`:4531`，public）取。

⇒ 三步（别名 FROM → `scopeVisible`/`scopeAbility` 变异 → `$builder->getQuery()->wheres` + `Grammar::compileWheres`）**不触及 `sra-laravel` 公开接口**。

**(d) 两条保留（强度不超证据）。**
1. 「取出 WHERE」用的是 **Laravel 框架**的公开成员（`$wheres` 是 public 属性但属框架内部结构），**不是** `sra-laravel` 自带的方法。这是「不改 **sra-laravel** 公开接口」成立，但存在对**框架内部结构**的耦合（脆弱性，非接口变更）。
2. `packages/sra-laravel/vendor/` **未入库**（`.gitignore:1` `vendor/`），`composer.lock` **亦被 ignore**（`.gitignore:3`）⇒ 上述 vendor 行号是**本机 v12.69.3 的**，**非 commit 锚定**；所引公开成员（`$wheres` / `getQuery` / `from($table,$as)` / `compileWheres` / `getGrammar`）长期稳定，但仍建议实现批在**固定 `composer.lock`** 后复验。

⇒ **D-36 的 fallback（「这条若做不到，再回来裁要不要改 `sra-laravel` 的公开接口」，`:1115`）在静态阅读下未被触发。**

---

### 问 4｜投影载体与既有产物的形状差距

**结论：今天编译产出 4 类 analytics 产物；D-36 要求的「物理表列 + 方言词汇 + 字段授权 + 闭集词汇」投影**被拆散在 3 处且不完整**（方言词汇根本不进任何产物），须新增 `analytics.projection.json`。`cmd/agui-emit/analytics.schema.json` **已被占用**。**

**(a) 今天的 analytics 产物与 producer（`文件:行号`）**——均在 `cmd/scc/analytics.go`：

| 产物 | producer |
|---|---|
| `analytics.ir.json` | `cmd/scc/analytics.go:180-182`（`json.MarshalIndent(result.IR)`） |
| `sql/<id>.<dialect>.sql` | `cmd/scc/analytics.go:211-219`（`analytics.GenerateSQL`，`:193`） |
| `analytics.json` | `cmd/scc/analytics.go:224-227`（`SQLManifest`，`sqlgen.go:248-257`） |
| `catalog.json` | `cmd/scc/analytics.go:239-242`（`analytics.BuildCatalog`，`catalog.go:160-201`） |
| `SKILL.md`（per-app） | `cmd/scc/analytics.go:250+`（once 策略） |

**(b) D-36 投影四项 vs 现状（差多少）**：

| 投影要求（D-36 第 4 条 `:1116`） | 今天在哪里 | 差距 |
|---|---|---|
| **闭集词汇** | `catalog.json` 的 `SpecVocabulary`（`catalog.go:79-96`，读 `pattern.*` 单一来源 `:210-218`） | ✅ 已有（但在 `catalog.json`，而 D-36 要求投影**只给宿主、不进 catalog 响应**） |
| **字段授权** | `catalog.json` 的 `Fields[].Basis`（`catalog.go:63-74`）+ 按 `FieldVisibilityOf` 过滤（`:181`） | ✅ 已有（同上：在 catalog 里，须迁到宿主投影） |
| **物理表列** | **不在** `catalog.json`（**泄漏规则** `catalog.go:24-33`：只列可查询字段、连列名都不出）；在 `analytics.ir.json`：`QueryIR.Table`（`compile.go:41`）· `MeasureIR.Column`（`:187`）· `JoinIR.Table/On`（`:108-113`） | ⚠️ **部分**：物理名在**完整编译 IR**里，不是「投影」（IR 带 pattern/registry 相关面且非宿主投影契约） |
| **方言词汇** | **不在任何产物**——住在 `templates/laravel/target.yaml:93-191`（`aggregates`/`key_cast`/`buckets`/`link`/`per_avg`/date_diff），经 `SQLVocabulary` 接口（`sqlgen.go:62-101`）编译期消费 | ❌ **缺**：从未投影进任何产物 |

**(c) `cmd/agui-emit/analytics.schema.json` 是否被占用 ⇒ 是。**
文件存在（163 行），`$id` = `https://github.com/Alan/SoftwareCompiler/cmd/agui-emit/analytics.schema.json`（`:3`），是 `cmd/agui-emit -contract` 的**唯一输入契约**（`cmd/agui-emit/main.go:17,22`）。D-36 明令「不得使用已占用的 `cmd/agui-emit/analytics.schema.json`」（`:1116`）——**该禁令成立**。
另：全仓 `find` 未发现任何 `analytics.projection.json`（`*projection*` 命中均为 `data.projection.yaml` 等**无关**的数据投影接口文件）。

---

### 问 5｜第一片验收面逐项现状

**逐项「已有活闸门」或「无」。⚠️ 判定前已读比较函数源码，确认「断言属性 = 推理属性」。**

| # | 验收项（D-36 第 5 条 `:1117`） | 现状 | 闸门（`文件:行号`）/ 说明 |
|---|---|---|---|
| 1a | catalog 返回「业务可查询字段 ∩ 当前主体授权」 | **有闸门** | 字节金标 `catalog.json`：`internal/conformance/analytics_artifacts.go:113-123`（比较）+ `analytics_artifact_test.go:52`（正控，`:61` 断言 ≥13）+ `:78`（变异必红，点名文件+行）。断言属性 = **产物 bytes == 金标 bytes**；金标本身即「交集」——`input/business.ir.yaml:56-57` 声明 `remark`(sensitive) / `internal_token`(write_only)，`expected/catalog.json` 二者命中 **0**。⇒ 该闸门**确实在管**授权交集（强度是「字节相等」而非「集合属性断言」）。 |
| 1b | 越权字段**被拒绝** | **无 conformance 活闸门** | `analytics.x6/manifest.yaml` **47** 例（实测 `grep -c "^  - id:"`）中**无**字段授权负例；拒绝实现 = `snapshot.go:278-352`（`QueryableFields`/`Rejection`）· `compile.go:947-961`（`rejectField`）。**有 Go 单测**（非 conformance）：`internal/analytics/compile_test.go:118`（`TestUnauthorizedRoleFieldIsRefusedPerSubject`）· `:401` · `:460` · `authz_test.go:204`（`TestRejectionDetailNamesTheSubject`）。 |
| 2 | 补零 与 守恒 | **无** | 本仓**无 analytics 执行器**（补零/守恒是运行时行为）。全仓 grep `zeroFill/zerofill/补零/守恒/conservation` 命中仅 **reporting 轨**（`internal/lower/reporting.go`、`render/v2/*`）与 `catalog.go` 注释；`internal/conformance/*.go` **零命中**。 |
| 3 | 行级槽位 | **无** | `internal/analytics/**` grep `行级/row.level/rowLevel/row scope` **零命中**。行级 where 只在 `sra-laravel`：`Authorizer.php:37`（`scopeVisible`）· `SraAuthorizer.php:160`。⇒ 本仓（编译器侧）**无**行级槽位闸门。 |
| 4 | MySQL | **无执行闸门**（仅文本金标） | mysql SQL 只做**字节金标**：`conformance/extensions/analytics.x6/expected/sql/*.mysql.sql`（`analytics_artifacts.go:104-106` 逐文件比较）。`internal/conformance/*.go` grep `mysql` **零命中** ⇒ 本仓**从不执行** MySQL；value gate 仅 sqlite（见 #5）。 |
| 5 | median 按**真结果**验证 | **有闸门（sqlite）** | `internal/conformance/value_gate_test.go:437`（`TestValueGateCommittedSQLExecutesToCommittedResults`）——装载 committed schema/seed 到临时 sqlite，**执行** committed `sql/<id>.sqlite.sql`，逐行比对 committed `results.json`；`results.json:29` 含 `median_decision_days`。牙口自证：`:495`（改值必红）· `:536`（改语义 MIN→MAX / INNER→LEFT 必红）。⚠️ 三条限制：① 需 `sqlite3` 二进制，否则 **SKIP（第三态，非绿）**（`:190-200`）；② 只 sqlite，**不 mysql**；③ fixture 由 `testdata/agui-e2e/gen_results.py` **离线**生成后提交（`:9-15`）。 |

**汇总**：1a / 5 = **有**；1b / 2 / 3 / 4 = **无**（1b 仅有 Go 单测；4 仅文本金标）。

---

## ③ 待 owner 裁项（只登记，不代裁）

- **OC-1｜`sra-laravel` 公开接口是否可能需改**（D-36 fallback `:1115` 的触发项）。本报告静态判定为**不需要**；但问 3-(d) 的两条保留（WHERE 抽取耦合**框架内部结构**；`vendor/`+`composer.lock` **未入库、版本未 pin**）意味着实现批若在固定版本后复验失败，须回到这条。⛔ 本报告**不自行决定**改接口，也**不代裁**「是否需要新增返回 WHERE 的方法」。
- **OC-2｜「JOIN 的孔挂 `ON`」需改造 IR**（问 1-(d)）。今天 `JoinIR.On` 是静态字符串（`compile.go:113`），不改造则 D-36「`JOIN` 的孔挂 `ON`」（`:1115`）不可落地。是否接受该改造（`internal/analytics` 的 IR/`buildComposed`/`durationJoin`）属实现批范围，须 owner 裁。
- **OC-3｜槽位清单 JSON 的载体与形状**（问 2）。今天**无**；实体/别名/记号/是否必需四类的**载体文件与挂载点**须 owner 裁（D-36 只说了「JSON 是槽位清单」，未说挂在哪个产物）。
- **OC-4｜投影产物 `analytics.projection.json` 的完整形状**（问 4）。D-36 已定**文件名**（`:1116`）与**四项内容**，但「物理表列」如何从 IR 裁剪、方言词汇如何从 `templates/laravel/target.yaml:93-191` 投影、以及与 `catalog.json` 的字段授权如何分工（投影只给宿主 / catalog 响应不含表列名）——须 owner 裁。

---

## ④ 本轮 `[自决]` 清单

| # | 条目 | 依据条款 | 影响面 |
|---|---|---|---|
| 1 | 问 3 判为「可行」仅基于 **Laravel 12 框架源码 + `sra-laravel` 公开接口的静态阅读**；本机**无 PHP、无独立 `illuminate`**（`vendor/` 未入库、只有本机装的 `laravel/framework v12.69.3`），**未运行验证**。 | 结论强度不得超证据强度（🅒 亲读）；本机环境限制（`php not found`） | 若实现批复验失败 ⇒ 回退 OC-1（D-36 fallback） |
| 2 | 把「需 `sqlite3` 否则 SKIP」的 value gate（问 5-#5）仍计为「**有**闸门」，但显式标注第三态。 | `value_gate_test.go:53-58` 明写「Skip is a third state, not a pass」；`:190-200` 有可裁决 Reason | 若 CI 无 `sqlite3`，median 真结果**实际未被验证**——不得据此宣称已覆盖 |
| 3 | 把「有 Go 单测但无 conformance 用例」的越权拒绝（问 5-1b）登记为「**无** conformance 活闸门」，并**同时**列出单测。 | 任务要求逐项给「conformance 活闸门」或「无」；单测是另一层 | 避免把单测的绿误读为 conformance 覆盖 |

---

## 附：本报告「零命中」的两手段复验记录

| 检索目标 | 手段 A（Grep 工具） | 手段 B（`/usr/bin/grep`） | 命中总数 |
|---|---|---|---|
| 槽位/占位清单产物字段 | `SqlManifest`/`SQLQuery` 字段枚举（`sqlgen.go:200-257`） | 产物结构逐字段亲读 | **0**（无 slot 字段） |
| `analytics.projection.json` | `find -name '*projection*'` | — | **0**（仅无关的 `data.projection.yaml`） |
| 行级授权（编译器侧） | `grep '行级\|row.level\|scopeVisible'` in `internal/analytics/` | `packages/sra-laravel/src` 仅 `scopeVisible` | 编译器侧 **0** |
| MySQL 执行（conformance） | `grep -rln mysql internal/conformance/*.go` | — | **0** |
| 补零/守恒（conformance） | Grep `zeroFill\|补零\|守恒` 全仓 `*.go` | 命中仅 reporting 轨 + `catalog.go` 注释 | conformance **0** |

---

*本文件为唯一交付物；写完即停，等 lead/owner 裁。⛔ 未 `git add` / `commit`。*
