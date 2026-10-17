# S7b PHP 第一片施工单（宿主运行时 `packages/analytics-laravel`）

- **日期**：2026-10-15
- **性质**：**施工单**。开工令是 **D-41**（2026-10-15）。本文件本身不含 PHP 源码；实现批按 §2–§6 与 §8 创建 `packages/analytics-laravel`。
- **权威**：`DECISION-JOURNAL.md` **D-36**（路线，第 1–5 条全文有效）· **D-38**（编译器侧第一片已合入 `c914bea`）· **D-40**（本文件获承认，当时仍不写 PHP）· **D-41**（§8 五项按推荐，并下令写 PHP）。S6a、S6b、T2 仍不派。
- **上游施工单**：`tasks/S7b-compiler-slice1.md`（编译器侧第一片，已合入；复核记录在该文件 §10）。
- **行号锚点**：**HEAD = `a85db84`**。本单每条 `文件:行号` 由 lead 在该提交亲核（Grep 工具 + `/usr/bin/grep -E` 两手段）。
  ⚠️ 工作区存在兄弟会话在途的注释改动（`internal/analytics/compile.go` +6 行、`sqlgen.go` +5 行，D-39 #22）。
  那些插入点在 `compile.go` 的 `viaJumps` 调用处与 `sqlgen.go` 的 `LEFT JOIN` 循环处 ⇒ **本单引用的所有行都在插入点之前，不受影响**；若日后有插入落在更早位置，**以符号名为准**。

---

## 0. 本片要什么（逐字冻结）

**owner 原话**：

> S7b 编译器侧第一片，不写 PHP …… 宿主只读 analytics.projection.json，槽位来自 analytics.slots.json，
> 记号没被换掉就拒绝执行，没有授权来源时换进去的谓词是 0 = 1。

**完成线 = D-36 第 5 条（`DECISION-JOURNAL.md:1117`，逐字）**：

> catalog 返回业务可查询字段与当前主体授权的交集、越权字段被拒绝、补零与守恒、行级槽位、MySQL、median 按真结果验证。
> Go 编译器已经会、但这片 golden 没有覆盖的形状，直接拒绝执行。

⇒ **六项完成线 + 两条宿主规则**（读投影 / 槽位来自 slots / 未替换即拒 / 无来源换 `0 = 1`）。本单不改这七条里的任何一个字。

**⚠️ 本片不含 D-36 第 1 条的「会话 spec → SQL 专用程序」**：那条讲的是「按版本发布的编译专用程序，spec 走标准输入」。
本单第 5 条完成线只讲**已编译产物**的执行（catalog 交集 / 越权拒绝 / 补零守恒 / 行级槽位 / MySQL / median 真结果）。
⇒ 会话级 spec 程序**不在本片**。D-41 已确认。见 §8 第 1 条。

---

## 1. 上游输入契约（宿主可读的全部文件）

producer 全在 `cmd/scc/analytics.go` 与 `internal/analytics/`；形状以 `conformance/extensions/analytics.x6/expected/` 的 committed 实物为准。

| 文件 | 形状定义（`文件:行号`） | 宿主用它做什么 |
|---|---|---|
| `analytics.json` | `SQLManifest` `internal/analytics/sqlgen.go:250-258`（`app` / `spec_version` / `subject` / `dialects` / `queries` / **`rejected_fields`**）；`SQLQuery` `:201-247`（`id` / `file` / `files` / `entity` / `table` / `subject` / `columns` / `params` / `order` / `limit` / `rows` / `compare_of`）；`SQLParam` `:131-146`（`name` / `kind` / `layout` / `bound` / `value`）；`SQLColumn` `:175-197`（`name` / `role` / `agg` / `bucket` / **`keys`** / `filter`） | 逐查询执行参数、列角色、**零填充闭包**、被拒字段 |
| `catalog.json` | `Catalog` `internal/analytics/catalog.go:47-53`；`CatalogField` `:63-73`（`entity` / `field` / `type` / `enum` / **`basis`**）；`SpecVocabulary` `:81-95` | catalog 端点**直接序列化**（不重算） |
| `analytics.slots.json` | `SlotsManifest` `internal/analytics/slots.go:40-44`；`QuerySlots` `:47-57`；`Slot` `:60-75`（`token` / `entity` / `alias` / `required`）；前缀常量 `:30` | 行级槽位清单 |
| `analytics.projection.json` | `Projection` `internal/analytics/projection.go:38-61`；`ProjectionTable` `:64-70`；`ProjectionDialect` `:97-112`；`ProjectionClosedSets` `:120+` | 物理表列 / 方言词汇 / 字段授权 / 闭集词汇（**取代**重跑业务 IR 与 pattern registry） |
| `sql/<id>.<dialect>.sql` | `internal/analytics/sqlgen.go:262-263` `SQLFileName` | 待执行的语句（含槽位记号） |

**harness 侧的可信度**：`internal/conformance/analytics_artifacts.go:96` 调 `analytics.GenerateArtifacts`，
`:111`/`:123`/`:141`/`:151` 把 `analytics.json` / `catalog.json` / `analytics.slots.json` / `analytics.projection.json`
四份产物**逐字节**与 golden 比较；计数下限 37 在 `internal/conformance/analytics_artifact_test.go:61`。
⇒ 宿主端契约的**唯一权威实物**就是这四份 + `sql/**`。

**⚠️「宿主只读投影」的准确读法 + 未决点**：D-36 第 4 条（`:1116`）说「请求时宿主只读这份投影，不重跑业务 IR 和 pattern registry」——
它约束的是**不许重跑编译器**，不是「只许打开一个文件」。今天投影**不含** per-query 的 `rows`/`keys`（零填充闭包）与 `params`，
那两项在 `analytics.json`。D-41 已裁：允许多文件，本片不改 `projection.go`。见 §8 第 2 条。

---

## 2. 完成线逐项（六项）

### 2.1 catalog 返回业务可查询字段 ∩ 当前主体授权

- **判据**：catalog 只列该主体**可读**字段，每条带 `basis`；**不出现表名或列名**（D-36 第 4 条；违反判据见 `:1124`）。
- **锚点**：交集由编译器在编译期定死 —— `internal/analytics/catalog.go:24-33`（泄漏规则：只列可读字段，拒绝集**不**枚举）、
  `:160`（`func BuildCatalog`，从 snapshot 投影）、`:63-73`（`Basis`）。
- **闸门（已有）**：字节 golden `internal/conformance/analytics_artifacts.go:113-123` + `analytics_artifact_test.go:52/:61/:78`
  （`:78` 变异必红，点名文件+行）。金标已验证敏感/只写字段命中 **0**。
- **PHP 侧做法**：catalog 端点读 `catalog.json` 直接输出；⛔ 不得按 `analytics.json.rejected_fields` 反推字段名（那是泄漏的另一半）。
- **⛔ 不许做的事**：不得为「方便宿主」把 `table`/`column` 写进 catalog 响应（D-36 第 4 条违反判据）。

### 2.2 越权字段被拒绝

- **判据**：请求里出现 catalog 交集之外的字段 ⇒ **拒绝**（非静默忽略、非返回 null）。
- **锚点**：拒绝实现 `internal/analytics/snapshot.go:288`（`type Rejection`）/ `:313`（`func (s *Snapshot) QueryableFields`）· `internal/analytics/compile.go:953`（`func rejectField`；调用点 `:442`/`:475`/`:756`/`:769`）；
  拒绝集落 `analytics.json` 的 `rejected_fields`（`sqlgen.go:257`）。
- **⚠️ 闸门现状（实测，R66 报告问 5-#1b）**：`conformance/extensions/analytics.x6/manifest.yaml` 的 **48** 条用例
  **全部是 `negative_patch`，无字段授权负例**；此项目前**只有 Go 单测**（`internal/analytics/compile_test.go:118` 等），**无 conformance 活闸门**。
- **PHP 侧做法**：负例先行（README §4 第 4 条）。至少两条：① 请求交集外字段 ⇒ 拒绝；② 请求交集内字段 ⇒ 通过。
  并以「改动后闸门变红」自证（塞垃圾）。
- **⛔**：不得用「返回空列」代替拒绝 —— 空列会让上游把越权当成「无数据」。

### 2.3 补零与守恒

- **补零的权威定义（本仓已有，⛔ 不新造）**：
  - 闭包载体 = `internal/analytics/compile.go:98`（`Keys` 是零填充契约枚举的**声明闭集**）、`:574`、`:585`（boolean 的闭包）；
  - 闭包随 manifest 传递 = `internal/analytics/sqlgen_test.go:426`（`TestZeroFillClosureTravelsWithTheManifest`）；
  - enum 值集即闭包 = `internal/analytics/catalog.go:61`；
  - 闭包必须**可枚举**：无界 bucket 序列没有终点 ⇒ 零填充闭包未定义 `internal/analytics/validate.go:282`；未声明值集同理 `internal/analytics/snapshot.go:85`。
- **守恒的权威定义（`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:241` §7.3）**，逐字口径：
  - `:249` **守恒（D）**：无 filter 的 count metric，**分组各值之和 == summary 同区间值**（参考 `run.sh:906-918`）；
  - `:250` **via 守恒**：分组和 == `visit_count`，且改 reference 后分布随之变化（JOIN 非快照）；
  - `:239` 被拒的两案：**全部补零**（runtime set 无从补起）与**全部不补**（闭集维度缺行会让份额分母漂移，守恒恒等式失去闭包）
    ⇒ **只有闭集维度才补零**；同口径见 `tasks/S4-reporting-metrics-breakdown.md:38`。
- **参考实现（SC 只读）**：`SC/analyticsexec/zerofill.go:7`（`zeroFillEnum`，按 `q.Rows` 闭集补）、`:34`（`zeroFillBucket`）。
  🔴 **⛔ 不得继承**其 `:26-28`/`:60-62`：它对**所有 `role=="measure"` 的列无条件填 `numericZero()`** —— 对 `avg`/`median` 是错的（空集均值不是 0）。
  这一条已有前科：`tasks/S4-reporting-metrics-breakdown.md:15` 实测「合法 median metric 被编译为 `COUNT(*)`」，
  且 `tasks/S7b-analytics-laravel-runtime.md:67` 明令「**不继承参考实现的静默 fallback**」。
- **🔴 守恒的适用前提（本单必须照写，⛔ 不得放宽）**：守恒恒等式**只对加性聚合成立**。同源旁注：
  `docs/archive/plans/phase-5/5-2-block-registry-and-grouping.md:68-69`（`count_distinct` 与带 filter 的 metric 各自走自己的守恒形式）。
- **PHP 侧做法**：只对**闭集维度**补零（闭包取自 `analytics.json` 的列 `keys` / `rows`）；把 `:249` 与 `:250` 两条恒等式各做成一个 T2 场景。
- **⛔ 本单不为「非加性 / 带 filter / `avg` / `median` 的补零」定义规则**。D-41：这些查询仍执行并与 `results.json` 比对，缺行不合成。见 §8 第 3 条。

### 2.4 行级槽位

- **槽位产物**：`internal/analytics/slots.go:40-75`；记号前缀 `:30`（`scc_auth_`）；记号形态 `:<name>`，与窗口参数 `:from`/`:to` 同类。
- **SQL 里的两个孔位（本片全部）**：主表/整句 `{where}` —— `internal/analytics/sqlgen.go:688`（median 整句）/ `:746`（per_avg）/ `:808`（duration）/ `:894`（composed）；
  `EXISTS` 子查询内层 `WHERE` —— `:1052-1054`。整句模板的孔落在**内层**子查询（`templates/laravel/target.yaml:106-111` 的 `{where}` 位置）。
- **宿主如何把行级可见性变成谓词（D-36 第 3 条的既有机制，⛔ 不改公开接口）**：
  用**编译器给定的别名**套一个 Eloquent 查询 → 交给 `scopeVisible` / `scopeAbility` 变异 → 取出它的 `WHERE`。
  锚点：契约 `packages/sra-laravel/src/Contracts/Authorizer.php:37`（`scopeVisible`）· `:45`（`scopeAbility`）；
  实现 `packages/sra-laravel/src/SraAuthorizer.php:160` · `:182`（`:162` 要求 `instanceof Builder`、`:166` 读 `getModel()::class`）；
  谓词产生处 `packages/sra-laravel/src/Scope/ScopeCompiler.php:34-56`。
- **无授权来源 ⇒ 换进去的谓词是 `0 = 1`**（D-36 第 3 条原话）：该语义在本包**已经存在** ——
  `ScopeCompiler.php:51` 的 `whereRaw('0 = 1')` 正是「没有任何来源命中」时的兜底 ⇒ 宿主直接复用，⛔ 不新造第二种表示。
- **记号没被换掉 ⇒ 拒绝执行**（D-36 第 3 条）：理由有两条独立证据 ——
  `internal/conformance/value_gate_test.go:337`（sqlite CLI 把未绑定参数绑成 NULL ⇒ `AND :scc_auth_0` 恒假 ⇒ **返回错答案且不报错**）；
  `internal/conformance/testdata/agui-e2e/gen_results.py:14-15`（python `sqlite3` 直接在未绑定参数上抛错）。
- **⚠️ 覆盖面缺口，本单不解决**：duration 的派生表内部**没有孔**（编译器侧已登记：`tasks/S7b-compiler-slice1.md` §10 缺口 (a)）。
  受影响的三条查询 `duration_by_stage` / `duration_decision_days` / `median_decision_days` 会扫描派生表里的 `visits`（见 `conformance/extensions/analytics.x6/expected/sql/duration_by_stage.sqlite.sql`）。
  ⇒ D-41：这三条照跑（槽位填 `1 = 1`），报告声明内层 `visits` 无行级孔。见 §8 第 4 条。

### 2.5 MySQL

- **方言闭集**：`internal/analytics/sqlgen.go:47-52`（`sqlite` / `mysql`）；manifest 声明 `dialects`（`sqlgen.go:254`）。
- **本片只接受 `mysql`**（SQLite 只用于测试）；其余拒绝（D-36 第 2 条，`:1114`；违反判据 `:1122`）。
- **⚠️ 现状：analytics 轨从无 MySQL 执行闸门** —— 只有字节 golden：产物收集在 `internal/conformance/analytics_artifacts.go:104-106`，**逐字节比较点在 `:205-215`**，陈旧 golden 检出在 `:189-199`。
  ⚠️ 该文件**不出现 `mysql` 字面量**；`.mysql.sql` 落在比较范围内是靠「按产物名遍历」推出来的（方言来自 `analytics.Dialects`）——⛔ 不得说成「文件名带 mysql 所以被管」。
  `internal/conformance/*.go` 对 `mysql` **零命中**（R66 报告问 5-#4）。⇒ 本片必须**新建**执行闸门。
- **可照抄的模型（本仓已有）**：`scripts/reporting-sql-acceptance.sh:1-19` —— 同一批编译器产物在 **SQLite 与 MySQL 8 双方言**上执行并比对（`median [1,2,100] -> 2` 等向量）；
  它声明依赖 `docker (mysql:8.0 image)`、端口 33099。MySQL 服务定义 `docker-compose.yml:2-15`（`mysql:8.0`，容器 `sc-crm-mysql`）。
- **纪律**：镜像白名单 `scc-acceptance-php:8.4` / `mysql:8.0`；**禁 pull / build**；`--pull=never`（`PROGRESS.md` §4）。
  PHP 侧镜像选择器见 `scripts/lib/acceptance-env.sh:43-46`。

### 2.6 median 按真结果验证

- **判据**：median 必须是**执行**出来的值，不是文本 golden 比对通过的印象。
- **已有闸门（只 sqlite）**：`internal/conformance/value_gate_test.go:437`（装 committed schema/seed 到临时 sqlite，执行 committed `sql/<id>.sqlite.sql`，逐行比对 committed `results.json`）；
  语料 `internal/conformance/testdata/agui-e2e/results.json`（**16** 条查询），`median_decision_days` 在其中。
- **槽位填装规则（⛔ 必须照抄，不得另行发明）**：填 `1 = 1` = 「无限制」的忠实 no-op；
  锚点 `internal/conformance/value_gate_test.go:343-345`（`valueGateFillSlots`）与 `gen_results.py:28`/`:202`（同一替换）。
  承重证明已存在：`value_gate_test.go:659`（未填 ⇒ 不匹配 / 填 `1 = 0` ⇒ 不匹配 / 填 `1 = 1` ⇒ 命中且 `AVG→SUM` 仍红）。
- **PHP 侧做法**：在 **MySQL** 上执行 `sql/<id>.mysql.sql`（槽位按上条填装），逐值比对 `results.json` 的同一查询。
  ⇒ 这一项与 §2.5 共用同一个新建闸门。
- **⛔**：不得对 median 走「文本相等即通过」；也不得在空集/全 NULL 窗口上返回 0 兜底（`scripts/reporting-sql-acceptance.sh:11-13` 声明 `NULLs dropped before ranking; empty set -> 0`
  是 median 的既定口径 —— 采用它必须与 `results.json` 对得上，对不上就是本片拒绝执行的那种形状）。

### 2.7 「golden 未覆盖的形状，直接拒绝执行」（D-36 第 5 条尾句）

- **判据**：宿主遇到本片闸门未覆盖的形状 ⇒ **拒绝执行**，⛔ 不得静默跑（违反判据 `DECISION-JOURNAL.md:1125`）。
- **本片「已覆盖」= `analytics.x6` 的 16 条 committed 查询**（`results.json` 键数 16；`expected/sql/` 32 文件 = 16 × 2 方言）。
- **做法**：宿主以 `analytics.json` 的 `queries[].id` 为白名单；不在白名单、或其 SQL 文件缺失、或方言不是 `mysql` ⇒ 拒绝。
- ⚠️ **不许把「白名单」当万能**：§2.4 的派生表无孔缺口**不是**「未覆盖形状」而是「覆盖不完整」。D-41 要求照跑并在报告里声明，不整条拒绝。见 §8 第 4 条。

---

## 3. 宿主架构与接口（冻结到可施工的粒度，不写实现）

- **包**：`packages/analytics-laravel`，结构与 `packages/sra-laravel` 对齐（`composer.json` / `src/` / `tests/` / `phpunit.xml`）。
  可照抄的具体锚点：`packages/sra-laravel/composer.json`（`psr-4` + `extra.laravel.providers`；`require-dev` 用 `orchestra/testbench ^9.0|^10.0`、`phpunit/phpunit ^11.0`）；
  `packages/sra-laravel/phpunit.xml:8-12`（testsuite 指向 `tests`）；测试分层见 `packages/sra-laravel/tests/`（`Phase0`…`Phase5`、`Facade`、`Support`、`TestCase.php`）。
  Provider 形态照 `packages/sra-laravel/src/SraServiceProvider.php:14-41`（`register` 绑单例、`boot` 做 `mergeConfigFrom`）。
- **两个端点**（沿用 `tasks/S7b-analytics-laravel-runtime.md:52` 的命名，⛔ 不另起名）：
  `GET <prefix>/session-analytics/catalog`、`POST <prefix>/session-analytics/run`。
- **配置**：产物目录（读 §1 的四份 JSON + `sql/`）、连接（`mysql`）、`prefix`。
- **组合 SRA**：行级 = §2.4；字段级 = §2.1/§2.2。两者都要有负例（`tasks/S7b-analytics-laravel-runtime.md:69`）。
- **⛔ 本片不改编译器/target**：target 侧「检测到 `analytics.session.yaml` 时引入本包」（`tasks/S7b-analytics-laravel-runtime.md:54` 第 2 条）
  **不在本片**（会触碰 `templates/**`，且 D-39 未放行）。本片交付**可独立安装、以 testbench 自测**的包；target 接线另立切片。

---

## 4. 跨语言 golden（本片的验收集）

- **来源就是既有语料，⛔ 不新建语料**：
  `conformance/extensions/analytics.x6/input/{analysis.yaml,business.ir.yaml}` + `expected/{analytics.json,catalog.json,analytics.slots.json,analytics.projection.json,sql/**}`；
  真结果 `internal/conformance/testdata/agui-e2e/results.json`（16 条）+ 其生成器 `gen_results.py`。
- **PHPUnit 读同一批数据**：SQL 规范化后比对 + 结果行逐值比对（`tasks/S7b-analytics-laravel-runtime.md:55`）。
- **⛔ 不得复制一份语料到 `packages/`**：第二份语料必然漂移（本仓已有同类禁令：`cmd/agui-emit/analytics.schema.json:5` 明写不复制闭集）。

---

## 5. 禁改域（本片施工时）

- ⛔ `internal/analytics/**`、`internal/conformance/**`（编译器侧第一片已冻结；改它们不是本片的事）
- ⛔ `templates/**`、`cmd/agui-emit/**`
- ⛔ `packages/sra-laravel/**` 的**公开接口**（D-36 第 3 条只允许「不改公开接口」的做法）
- ⛔ 不改 `internal/conformance/targetlayer.go`、`AGENTS.md`、`AGENTS-03-engineering-discipline.md`
- ⛔ 不删 `viaJumps`、不删 `sqlgen.go` 的 `LEFT JOIN` 循环（D-39 第 1 条）
- ⛔ 不为 S6a Q1/Q4 新开号位；不注册 `KERN-023/024/025`；不修 T2 审计 24 条；不派 S6a 批次 1/2/3、不派 S6b 阶段 B

---

## 6. 验收（本片）

1. **六项完成线逐项有闸门**，且每项**都在改动前先红过**（README §4 第 4 条：负例先行）。
2. catalog 交集：catalog 响应与 `expected/catalog.json` 语义等价，且**不含表名/列名**（用「应命中」检索断言，⛔ 不用会被玩具盒 grep 假阴性的裸 `grep`）。
3. 越权拒绝：交集外字段 ⇒ 拒绝（负例）。
4. 补零与守恒：闭集维度补零；`RFC-0018:249` 与 `:250` 两条恒等式各一个 T2 场景。
5. 行级槽位：`slots.json` 的每个 `token` 都能被替换；**未替换 ⇒ 拒绝**（负例）；无来源 ⇒ `0 = 1`（负例）。
6. MySQL：新建的执行闸门同时跑 `mysql`（模型照 `scripts/reporting-sql-acceptance.sh`）。
7. median：在 MySQL 上执行并按 `results.json` 逐值验证。
8. 未覆盖形状 ⇒ 拒绝（负例）。
9. 在不挂载 `SC`/`PARENT` 源码的干净目录里安装、启动并执行 catalog/run（`tasks/S7b-analytics-laravel-runtime.md:68`）；`composer test` 通过。
10. **不改** §5 任何禁改域；提交路径限定（⛔ 不用 `git add -A`）。

---

## 7. stage-0 停手条件（⛔ 不可行 / 无定义即停手，不得就地另造规则）

- **S0-1｜已由 D-41 闭合。** 会话级 spec → SQL 程序不进本片。实现批不得把它加进来。
- **S0-2｜已由 D-41 闭合。** 投影允许多文件（§1 的四份 JSON + `sql/`）。本片不改 `internal/analytics/projection.go`。
- **S0-3｜已由 D-41 闭合。** 不为 `avg` / `median` / `count_distinct` / 带 filter 的度量定义补零值。这些查询仍执行，并与 `results.json` 比对；缺行不合成。若某个形状必须合成非加性的行才能成立，按 §2.7 拒绝。
- **S0-4｜已由 D-41 闭合。** `duration_by_stage` / `duration_decision_days` / `median_decision_days` 照跑，槽位填 `1 = 1`。报告必须写明内层 `visits` 扫描没有行级孔。不得宣称行级全覆盖，不得在本片加编译器孔，不得整条拒绝这三条。
- **S0-5｜`sra-laravel` 取 WHERE 是否真的可行**。本单沿用 R66 侦察的结论（静态阅读可行，`reports/R66-s7b-narrow-feasibility.md` 问 3）。
  实现批若在**固定 `composer.lock`** 后复验失败 ⇒ 回到 D-36 第 3 条的 fallback：改 `sra-laravel` 公开接口须 owner 裁（`:1115`）。
- **S0-6｜任何改动落到 §5 禁改域** ⇒ 停下，回报。
- **S0-7｜同一失败尝试两次无新进展 / SIGTERM(137)** ⇒ 按 `PROGRESS.md` §5.10 三件套处置，⛔ 不反复重试 shell。

---

## 8. owner 已裁（D-41，2026-10-15）

原话：「施工单 §8 五项按推荐。会话程序不进本片；投影允许多文件；非加性不定义补零；三条派生表照跑并声明行级缺口；按此开工写 PHP。S6a、S6b、T2 仍不派。」

| # | 裁定 |
|---|---|
| 1 | 会话 spec → SQL 程序不进本片 |
| 2 | 投影允许多文件。宿主读 §1 的四份 JSON 与 `sql/`。不改 `projection.go` |
| 3 | 非加性不定义补零。查询照跑并比对 `results.json`；缺行不合成。必须合成非加性行才能成立的形状，按未覆盖拒绝 |
| 4 | `duration_by_stage` / `duration_decision_days` / `median_decision_days` 照跑，槽位填 `1 = 1`，报告声明内层 `visits` 无行级孔 |
| 5 | 按 §2–§6 与上四条写 PHP。S6a、S6b、T2 仍不派。S0-5（WHERE 抽取失败则停、不改公开接口）仍然有效 |

---

## 9. 本单的性质声明

本文件冻结范围与完成线。D-41 是开工令。PHP 源码不写在本文件里。
六项完成线逐字取自 D-36 第 5 条。§8 的四条范围裁定已闭合，实现批不得重开。S0-5、S0-6、S0-7 仍是停手条件。
