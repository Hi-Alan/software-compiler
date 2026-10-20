# RFC-0026: Analysis Track — `analysis.yaml` 编译期契约、产物与宿主运行时接缝

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Created** | 2026-10-19 |
| **Task** | 能力审计批次 4.6（`capability-audit-wb-prompt-4.6.txt`） |
| **Closes** | `GAP-ANL-01`（分析轨整体无立法）、`GAP-ANL-02`（PHP 运行时授权孔契约无立法） |
| **Related** | [RFC-0018](RFC-0018-reporting-metrics-breakdown.md)（reporting Pattern，边界见 §3）；[RFC-0023](RFC-0023-bir-temporal-types.md)（时态字段）；[RFC-0027](RFC-0027-data-projection.md)（DP 字段授权）；[ADR-0001](ADR-0001-integrate-sc-mini-foundation.md)；DECISION-JOURNAL `D-26` / `D-36` / `D-41` / `D-42` |
| **Normative landing** | `accepted`；规范落点见 `spec/03` 分析轨小节 + `spec/07` 分析族定级（待阶段 B）；本 RFC 不修改 `spec/` 正文 |
| **Conformance** | 未定级。本 RFC 不增加 Level 1/2 的符合性要求；候选落点为 Level 3 数据/分析族 |
| **Source of truth** | 已实现：`internal/analytics/**`、`packages/analytics-laravel/**`、`conformance/extensions/analytics.x6`；D-36/D-41/D-42 是 planning 裁定，本 RFC 将其升格为可判定条款 |
| **Numbering note** | 审计建议的 `RFC-0024` 已被 [target 词汇](RFC-0024-target-manifest-vocabulary.md)占用；本 RFC 取 `0026`，不占用 `spec/10` |

> **本 RFC 的范围。** 只立法 **分析轨（analysis track）**：`analysis.yaml` 的作者面契约、
> `scc analytics` 的产物集与闸门、`scc-analytics-session` 协议、PHP 宿主的谓词孔契约。
> **不**重述 reporting Pattern 的 MUST（已由 4.2b 写入 `spec/03 §4.2`），**不**改
> `templates/*/target.yaml`，**不**改 Go / golden / 模板。

---

## 1. Summary

分析轨已经可被作者与宿主使用：`scc analytics` 编译 `analysis.yaml`，产出一套 SQL 与
五个 JSON；`scc-analytics-session` 在请求时把一条 query 编译成同字节的 SQL；
`packages/analytics-laravel` 只替换 `:scc_auth_<n>` 孔并执行。以上能力的唯一事实来源
目前是 DECISION-JOURNAL 的 planning 裁定与源码注释。

本 RFC 把这些事实写成条款：

1. `analysis.yaml` 的编译期契约：文档标识、query 形状、分析轨独有闭集、共享词表的单一出口、
   授权拒绝、失败即拒绝（fail-closed）。
2. 五种 JSON 产物的文件名、受众与写入闸门；外加 `sql/` 与 `SKILL.md (once)`。
3. `scc-analytics-session` 协议：恰一 query、禁 `compare`、与 build 字节同构、版本与拒绝码。
4. PHP 运行时孔契约：只替换不重写、Noop/Sra 的语义、无授权来源 `0 = 1`、
   未替换即拒绝、`visits` 内层无行级孔的已知缺口。

## 2. Motivation

能力审计的 blocking 结论有两条：

- `GAP-ANL-01`：分析轨的**作者面词汇、产物契约、session 协议**没有任何 RFC/spec 条款。
  `grep -rn "analytics" spec/ docs/rfcs/` 只命中 ADR-0001 的任务分解与 RFC-0022/0023
  的相邻条款；`analysis.yaml` 的键没有一条被定义。
- `GAP-ANL-02`：PHP 运行时如何填孔、何时拒绝、缺省谓词是什么、哪条查询没有行级覆盖，
  只写在 `packages/analytics-laravel/README.md` 与 PHP 注释里。README 不是规范落点。

后果不是「实现缺失」，而是**无法声称符合性**：作者依源码写 spec，宿主依 README 组装授权，
两者一旦漂移，没有一份文本能判定谁对。本 RFC 的目标是把已裁定的事实写成可检查的 MUST，
不是重新设计分析轨。

## 3. 与 RFC-0018（reporting）的边界

**reporting Pattern 与 metrics 归 RFC-0018 及 `spec/03 §4.2`。本 RFC 只立法 analytics 轨。**
两者共享**值域**，不共享**载体**：

| 主题 | 唯一立法落点 | 本 RFC 的角色 |
|------|--------------|---------------|
| `reporting` Pattern 的 `metrics / ranges / dimensions / breakdowns` 声明与展开 | [spec/03 §4.2](../../spec/03-patterns.md)（4.2b 已写）+ [level-2-profile §5.2](../../spec/level-2-profile.md) + [RFC-0018](RFC-0018-reporting-metrics-breakdown.md) | 只引用，不复制 |
| `agg / period / kind / bucket / filter op / via 深度` 闭集 | `internal/pattern` 的共享访问器（由 reporting 立法） | 要求分析轨**只读**这套词表 |
| `median` 空集语义、聚合组合门 | [RFC-0018 §4.2](RFC-0018-reporting-metrics-breakdown.md) | 指针（见 §9） |
| 补零与守恒 | [RFC-0018 §7.2/§7.3](RFC-0018-reporting-metrics-breakdown.md) | 指针（见 §8.6） |
| 字段级授权 / DP 四层 | [spec/09-data-projection.md](../../spec/09-data-projection.md) + [RFC-0027](RFC-0027-data-projection.md) | 只引用 L1 `QueryableFields` 的结果 |
| `analysis.yaml` 作者面、产物、session、运行时孔 | **本 RFC** | 立法 |

边界判据有三条：

1. **换了载体就换法律。** 同一个 `sum` 在 reporting 里是 Pattern 参数，在 `analysis.yaml`
   里是 query measure；语义相同，声明位置不同。前者归 0018，后者归本文。
2. **分析轨不得定义第二份闭集。** 任何 agg/period/bucket/filter-op 的值检查必须经
   `internal/pattern` 的导出访问器（`internal/analytics/types.go:11-24` 的包注释）。
   在 `internal/analytics` 内再列一份字面量即为 drift，MUST NOT。
3. **`catalog.json` 里的 reporting metrics 是投影，不是第二份定义。** 它按宿主实体投影
   已声明的 metric（`internal/analytics/catalog.go:54-56`），不新增、不改写 reporting 语义。

## 4. Decision record absorbed

| 决策 | 内容 | 本 RFC 落点 |
|------|------|-------------|
| D-36 #1 | SQL 由现有 Go 编译器生成，经按版本发布的编译专用程序交给 PHP；程序只做「会话 spec → SQL + 列清单」 | §7 |
| D-36 #2 | 方言是参数；本阶段只接受 `mysql` 与测试用 `sqlite`，其余拒绝 | §5.4、§6.3、§8.7 |
| D-36 #3 | 编译器在每张被扫描表的谓词表里留孔；PHP 只替换记号；记号未替换即拒绝；无授权来源填 `0 = 1`；JOIN 孔在 `ON`、EXISTS 孔在子查询 `WHERE`；孔在整句模板的内层 | §8.1–§8.5 |
| D-36 #4 | 宿主只读投影，不重跑业务 IR/registry；投影不进 catalog；文件名 `analytics.projection.json` | §6.5 |
| D-36 #5 | 第一片完成线：catalog 交集、越权拒绝、补零与守恒、行级槽位、MySQL、median 按真结果 | §6、§8、§16 |
| D-41 #2 | 投影允许多文件；宿主可读五个 JSON 与 `sql/`；不许重跑编译器 | §6.1、§8.6 |
| D-41 #3 | 非加性不定义补零；闭集维度补零只对加性度量；缺行不合成 | §8.6（指针 RFC-0018 §7.2） |
| D-41 #4 | 三条派生表照跑并声明行级缺口；不得宣称行级全覆盖 | §8.5 |
| D-42 | 两条 MySQL 形状在编译器侧修；不放宽 `sql_mode`；不改 PHP | §5.4、§6.3 |
| D-26 | `compare` 只发孪生（`generated` + `compare_of`），主查询不回落点；平移落孪生 `WindowIR.Offset` | §5.2、§7.5 |

## 5. Normative Text — `analysis.yaml` 编译期契约

> **状态。** 本节是 accepted RFC 的 Normative Text。阶段 B 应把它写入 `spec/03`，
> 并在 `spec/07` 给分析族定级。当前 `spec/` 尚无对应正文。

### 5.1 文档标识与解码

1. 文件名 MUST 为 `analysis.yaml`，位于应用目录根（`internal/analytics/types.go:36-37`）。
2. 文档根 MUST 携带 `version`；本代接受的值只有 `0.1`。其他值 MUST 以 `PROC-001` 拒绝
   （`internal/analytics/load.go:57-61`）。
3. `app` 可选。出现时 MUST 等于被编译应用的名称；不等 MUST 以 `PRES-001` 拒绝
   （`internal/analytics/validate.go:37-40`）。会话路径使用 `app_mismatch`（§7.4）。
4. 解码 MUST 严格：未知键 MUST 以 `PROC-004` 拒绝，不得静默忽略
   （`internal/analytics/load.go:38-56`）。这一条针对 LLM 作者最常见的失败模式：
   把 `metrics` 拼成 `metirc` 后，查询静默消失。
5. 文档 MUST 至少声明一条 query；零条 MUST 以 `PRES-041` 拒绝
   （`internal/analytics/validate.go:41-45`）。

### 5.2 Query 形状

一条 query 的键如下。未列出的键 MUST NOT 出现（严格解码）。

| 键 | 必填 | 语义 | 校验 |
|----|------|------|------|
| `id` | 是 | 查询标识；结果与产物按它索引 | 非空、同文档唯一；重复 `PRES-033` |
| `label` | 否 | 呈现标签；不参与语义 | — |
| `entity` | 是 | 被查询实体 | 未声明 `PRES-034` |
| `date_field` | 否 | 窗口锚点；缺省 `created_at` | 必须是 `date`/`datetime` 或系统锚点；否则 `PRES-039` |
| `window` | 否 | `{kind, period, window_days, offset}` | 组合规则见 §5.3 |
| `requires` | 否 | 相关 `EXISTS` 列表 | 见 §5.3 |
| `dimensions` | 否 | 分组键；**至多一条** | 超过一条 `PRES-046` |
| `measures` | 否 | 度量列表 | 见 §5.3 |
| `order` | 否 | `value_asc\|value_desc\|key_asc\|key_desc` | 闭集；非法值在 SQL 生成期失败 |
| `limit` | 否 | 整数；`nil` = 不限（声明意图 ≥1，见 §17-2） | `limit` 与 `compare` 互斥（`PRES-046`） |
| `compare` | 否 | `{kind: previous\|year_ago}` | 见 §5.3、§7.5 |

补充约束：

- `dimensions` 的三种模式互斥：普通字段（仅 enum/boolean）、`via` 链、`bucket`。
  `via` 与 `bucket` 同时出现 MUST 以 `PRES-046` 拒绝（`validate.go:167-171`）。
- `via` 链的每一跳 MUST 是 reference 字段，且 MUST 解析到已声明实体；
  深度 MUST ≤ 共享词表的 `MaxViaDepth`，超限 `PRES-047`（`validate.go:220-227`）。
- **可解析的 `via` 链当前仍 MUST 被拒绝**：这条查询需要 JOIN `ON` 上的行级孔，
  而本代生成器只放 `WHERE` 孔。拒绝码同样是 `PRES-047`（`validate.go:268-278`）。
  这是一条**失败即拒绝**的条款，不是实现缺陷的临时说明。
- `bucket` MUST 属于 reporting bucket 闭集，且 MUST 有有界窗口（`period != all`）；
  否则 `PRES-044/PRES-045`（`validate.go:283-308`）。

### 5.3 分析轨独有闭集

下列值只存在于分析轨，**由本 RFC 定义**：

| 词汇 | 闭集 | 非法值 |
|------|------|--------|
| `order` | `value_asc` `value_desc` `key_asc` `key_desc` | SQL 生成失败（`Order` 检查在 `sqlgen.go:1237-1255`） |
| `compare.kind` | `previous` `year_ago` | `PRES-046` |
| 孪生 id 后缀 | `_prev`（唯一常量 `TwinIDSuffix`） | 与已声明 id 冲突时 `PRES-033` |
| `requires.window` | 裸标量 `inherit`，或一个完整 `window` 对象；二者结构互斥 | 解码失败 / `PRES-063` |
| `requires.link.kind` | `within_days_before_close` | `PRES-065` |
| `requires.link.days` | `1..3650` | `PRES-065` |
| `measures[].duration.from.pick` | `min` | `PRES-066` |
| `measures[].duration.from.window` | `all` | `PRES-066` |

`compare` 的组合门（全部为 `PRES-046`，`validate.go:671-723`）：

- MUST 有有界窗口，且 `period != all`、`kind != rolling`；
- MUST NOT 与 `requires`、`limit`、`bucket` 维度同时出现；
- `year_ago` 只对 `period: month|year` 定义。

`requires` 的规则（`validate.go:313-437`）：

- `correlate` MUST 在 query 实体与 require 实体上都是 reference 字段，且两者 target 相同；
  否则 `PRES-061`。
- `date_field` MUST 是 `date`/`datetime` 或系统锚点；否则 `PRES-062`。
- 未声明自己的 window 时 MUST 继承 query 窗口，且 query 窗口 MUST 有界；否则 `PRES-063`。
- `not` 与 `link` MUST NOT 同时出现；`link` 与任何显式 window MUST NOT 同时出现；
  否则 `PRES-065`。

`measures` 的规则：

- 普通度量沿用 reporting 的 agg 闭集与类型门（`PRES-036`）。本 RFC **不重述**这些门，
  只要求实现经共享访问器读取（§3 判据 2）。
- `field`、`per`、`duration` 是三种互斥的「聚合什么」声明；冲突 `PRES-066` / `PRES-068`。
- `per` 只对 `agg: avg` 且无 dimensions 的查询成立；否则 `PRES-064`。
- `duration` 只对 `agg: avg|median` 成立；`from` 的 correlate 规则与 `requires` 相同
  （`PRES-061`），`to_field` MUST 是时态字段（`PRES-066`）。
- `filter` 的操作子 MUST 属于 reporting 的 metric filter 子集；非法 `PRES-037`。

### 5.4 共享词表与方言

1. `agg / period / kind / bucket / filter op / via 深度 / 系统日期字段` MUST 只从
   `internal/pattern` 的导出访问器读取。分析轨 MUST NOT 维护第二份字面量。
2. `SQLVocabulary` 是**消费侧接口**，实现由 target 的 `storage.*` 词表提供
   （`internal/analytics/sqlgen.go:55-102`）。缺一条拼写 MUST 使编译失败，
   **MUST NOT** fallback 到另一方言的拼写。
3. 生成器只发出 `sqlite` 与 `mysql` 两种方言的语句（`sqlgen.go:43-53`）。
   `scc analytics` 的 `--backend` MUST 指向一个声明了 `storage.aggregates` 的 target；
   templates 树中有多个 backend 而调用方未指定时 MUST 失败，不得按目录顺序挑选
   （`cmd/scc/analytics.go:334-371`）。
4. 生成器 MUST NOT 拼任何引擎的 SQL 类型名或方言词；`SELECT / FROM / LEFT JOIN /
   WHERE / GROUP BY / ORDER BY / LIMIT / EXISTS / CASE WHEN` 是 SQL 结构词，不属于方言词汇。
5. 时间窗口 MUST 发射为两个绑定参数 `:from` / `:to`；窗口算术 MUST NOT 依赖数据库时钟
   （`sqlgen.go:30-41`）。

### 5.5 字段授权

1. 分析 spec MAY 只引用 BIR/CapIR 已声明的实体与字段；MUST NOT 发明业务事实。
2. 每条 query 的**输出面**字段 MUST 通过 `Snapshot.QueryableFields(entity, subject)`
   （`internal/analytics/snapshot.go:297-313`）。规则按顺序：
   未声明字段拒绝；`sensitive` 与 `write_only` 对所有 subject 拒绝；
   有 `readable_by` 的字段只对列出的 subject 开放。
3. 被拒绝的字段 MUST 使编译失败，并 MUST 逐个点名 `entity.field`、原因与细节
   （`Rejection`，`snapshot.go:288-295`）。**MUST NOT** 降级为 warning 或静默裁剪。
4. 授权面只覆盖**进入结果集**的字段。`requires.correlate`、`requires.date_field`、
   `measures[].per`、`measures[].filter` 只做连接/门控，不进入输出，因此不进入授权面
   （`compile.go:414-430, 445-455`）。这是 Model O 的既定口径，不是遗漏。
5. `catalog.json` MUST 只列当前 subject 可读字段；被拒字段的名字本身也 MUST NOT 出现在
   catalog 中（`catalog.go:24-33`）。拒绝集只允许经 `analytics.json` 的
   `rejected_fields` 发布。

### 5.6 失败方向

- 一个声明只要触发 error 级诊断或任一授权拒绝，`scc analytics` MUST 以非零状态退出，
  且 MUST NOT 写出 SQL/manifest/catalog/slots/projection（`cmd/scc/analytics.go:134-151`）。
- 生成器遇到无法拼写的形状 MUST 返回 error，MUST NOT 产出「近似」语句
  （`GenerateArtifacts` 的契约，`sqlgen.go:325`）。
- 分析轨 MUST NOT 因 target 缺词汇而跳过某条 query；一条 query 的失败 MUST 是整次编译的失败。

### 5.7 诊断

本 RFC **不新开诊断号**。分析轨使用的全部号码已在 `internal/diagnostic/codes.go` 注册：

| 族 | 码 | 用途 |
|----|----|------|
| 处理 | `PROC-001` `PROC-004` `PROC-005` | spec 版本 / 严格解码 / 输入不可读 |
| 文档 | `PRES-001` `PRES-033` `PRES-041` | app 不符 / id 重复 / 零 query |
| 形状 | `PRES-034`–`PRES-047` | 实体、字段、agg、filter、窗口、via、bucket、compare 组合 |
| 分析独有 | `PRES-061`–`PRES-069` | correlate、时态、窗口继承、per、link、duration、孪生链接 |

`PRES-040` 仍为 `Reserved`，全仓无抛出点。`order`/`limit` 的形状门当前由 SQL 生成期承担，
见 §17 残余 2。

## 6. Normative Text — 产物集与闸门

### 6.1 产物清单

`scc analytics <app> -o <out>` MUST 产出下列文件。前五个是 JSON；后两组是语句与技能。

| # | 文件 | 受众 | 内容 | MUST NOT |
|---|------|------|------|----------|
| 1 | `analytics.ir.json` | 编译器/审计 | 编译后的分析 IR | 被当作消费者契约（不进 conformance 产物对比） |
| 2 | `analytics.json` | 执行器/消费者 | query manifest：columns、params、order、rows、rejected_fields、`generated`/`compare_of` | 携带 SQL 文本 |
| 3 | `catalog.json` | 作者/技能 | 当前 subject 可读字段、spec 闭集、reporting metrics 投影 | 出现物理表名或列名 |
| 4 | `analytics.slots.json` | 宿主 | 每条 query 的谓词孔清单 | 被当作 params 绑定 |
| 5 | `analytics.projection.json` | 宿主（仅） | 物理表列、方言词汇、字段授权、闭集词汇 | 进入 catalog 响应 |
| 6 | `sql/<id>.<dialect>.sql` | 执行器 | 每 query 每方言一条语句 | 被宿主改写（孔替换除外） |
| 7 | `.agents/skills/<app>-analytics/SKILL.md` | 作者/agent | 静态词表与用法；不点名任何字段 | 被重复构建覆盖 |

### 6.2 写入顺序与闸门

顺序是契约的一部分，因为每一步的失败决定「哪些文件可以存在」：

```
G0  前置编译 + 严格解码 + app 匹配
G1  Compile：语义诊断 + 字段授权            ── 失败：不写任何产物
G2  写 analytics.ir.json（可追溯）
G3  选择 target + 解析 storage 词汇          ── 失败：只有 analytics.ir.json 存在
G4  GenerateArtifacts（SQL + manifest + slots 一次调用）
G5  ValidateTwinLinks（PRES-069）             ── 失败：不写 SQL/manifest
G6  写 sql/*.sql 与 analytics.json
G7  BuildCatalog（只从 snapshot 投影）        ── 写 catalog.json
G8  写 analytics.slots.json
G9  BuildProjection                           ── 写 analytics.projection.json
G10 写 SKILL.md（once）
```

条款：

1. G1 失败 MUST NOT 留下任何产物。实现先在内存完成编译与授权，再进入写文件路径。
2. `analytics.ir.json` MUST 第一个写；它是「语句可被追溯回哪次降级」的唯一凭据
   （`cmd/scc/analytics.go:169-182`）。
3. SQL、manifest、slots MUST 由**同一次** `GenerateArtifacts` 调用产生。槽位记号只存在于
   语句文本内；从别处推导槽位清单会命名一个文本不存在的占位符，宿主无法检测
   （`cmd/scc/analytics.go:193-200`）。
4. `PRES-069` 孪生链接检查 MUST 在 SQL 与 manifest 落盘前完成：manifest 不得指向不存在的
   基线、两条孪生不得共享基线、非孪生不得带 `compare_of`（`cmd/scc/analytics.go:202-213`）。
   **准确保证是「不写 SQL/manifest」**；`analytics.ir.json` 已在前一步写出。
5. `catalog.json` MUST 从 snapshot 投影，MUST NOT 从某个呈现视图的 ReadShape 投影
   （`catalog.go:13-22`）。
6. 五个 JSON MUST 以 UTF-8、缩进 JSON、末尾换行写出，使两次相同编译逐字节相同。
7. `SKILL.md` MUST 经 `WriteOnce` 写出；已存在的文件 MUST 原样保留，构建结果 MUST 报告
   「保留」而非「写入」（`cmd/scc/analytics.go:280-309`）。

### 6.3 各产物的额外约束

- `analytics.json` 的 `subject` MUST 记录本次编译授权所用的角色。语句只对该角色正确：
  授权 pass 决定了哪些列存在。
- `analytics.json` 的 `rejected_fields` 是授权拒绝的发布面；非空时该次编译已经失败，
  因此成功的 manifest MUST 为空。
- `sql/` MUST 同时包含 `sqlite` 与 `mysql` 两个文件，除非 target 缺该方言的拼写；
  缺拼写是失败，不是少一个文件。
- `slots` 的 `required` MUST 为 true：每个孔都必须被填，缺省也必须填 `0 = 1`，
  MUST NOT 留空。
- `catalog.json` 的 `metrics` MUST 为空数组而不是 `null`（无 reporting Pattern 时）。

### 6.4 `analytics.ir.json` 的定位

它是**编译器侧**的可追溯产物，不是消费者契约。`internal/conformance/analytics_artifacts.go`
的 `produced` map 不包含它（D-13 段记录）。因此：

- 它 MUST NOT 被宿主读取；
- 它 MUST NOT 被当作符合性声明的一部分；
- 它的存在不改变 G2/G5 失败时「无 SQL/manifest」的保证。

## 7. Normative Text — `scc-analytics-session` 协议

### 7.1 接缝

D-36 #1 把运行时切成两半：

```
host (PHP)   路由 · SRA · 绑定 · 执行 · 补零 · 投影
program      session spec ──▶ SQL + 列清单 + 孔清单
```

程序 MUST 只做后者。它 MUST NOT 执行 SQL、MUST NOT 填孔、MUST NOT 接触数据库
（`internal/analytics/session.go:28-35`）。

### 7.2 请求

```json
{
  "version": "1",
  "subject": "finance",
  "dialect": "mysql",
  "spec": { "version": "0.1", "app": "crm", "queries": [ … ] }
}
```

| 成员 | 必填 | 语义 |
|------|------|------|
| `version` | 否 | 宿主↔程序协议版本；缺省视为当前版本（`"1"`） |
| `subject` | 是（可为空串） | 编译授权所用角色；空串表示「无角色授权」，即更严格的世界 |
| `dialect` | 是 | `mysql` 或 `sqlite`；其他值拒绝 |
| `spec` | 是 | 与 `analysis.yaml` **同一文档形状**，不是第二种声明语言 |

`spec` MUST 用与 build 相同的严格解码规则解码。未知键 MUST 拒绝，理由与 §5.1 相同。

### 7.3 成功响应

```json
{
  "protocol_version": "1",
  "app": "crm",
  "spec_version": "0.1",
  "subject": "finance",
  "dialect": "mysql",
  "statement": {
    "query": { … },
    "sql": "… :scc_auth_0 … :from … :to … ;",
    "slots": [ { "token": ":scc_auth_0", "entity": "Deal", "alias": "deals", "required": true } ],
    "scan_tables": [ { "entity": "Deal", "table": "deals" } ]
  }
}
```

- `statement.query` MUST 是 `analytics.json` 中该 query 的同一 manifest 记录，
  但 `file` 与 `files` MUST 为空。会话语句不写到路径，指向不存在文件的记录会误导宿主。
- `statement.sql` MUST 与 build 写出的 `sql/<id>.<dialect>.sql` **逐字节相同**，
  含生成横幅与结尾分号。两条路径都经 `Compile` + `GenerateArtifacts`，这是同构的实现基础
  （`session.go:37-41, 318-349`）。
- `statement.slots` MUST 是 SQL 中孔的声明顺序清单。
- `statement.scan_tables` MUST 覆盖该语句每个带孔关系（自身 FROM + 每个 requires），
  按扫描顺序去重。它存在的原因是：committed projection 只知道 build 扫过的实体，
  而 session query 可能扫到一个 build 从未触及的实体（`session.go:146-183, 390-412`）。
- `scan_tables` 出现在宿主响应中不构成泄漏：宿主已持有 projection 的物理名；
  `catalog.json` 仍不出现任何表名/列名。

### 7.4 拒绝

失败 MUST 返回 `{"error": {code, message, diagnostics?, rejected?}}`。`code` 是稳定令牌，
宿主按它映射 HTTP 状态；`message` 可改，`code` MUST NOT 改。

| code | 条件 | 类别 |
|------|------|------|
| `invalid_request` | 无 spec、无 dialect、请求不是该形状 | 请求错误 |
| `protocol_version_mismatch` | 请求声明了非当前协议版本 | 部署/版本偏差 |
| `spec_version_unsupported` | spec 版本不受支持（对应 `PROC-001`） | 声明错误 |
| `app_mismatch` | spec 的 `app` 与编译应用不符 | 声明错误 |
| `session_multi_query` | query 数 ≠ 1 | 形状拒绝 |
| `session_compare_unsupported` | 声明了 `compare` | 形状拒绝 |
| `dialect_not_supported` | 方言不在 `sqlite`/`mysql` 闭集 | 阶段闭集 |
| `spec_invalid` | 编译器以已注册诊断拒绝；`diagnostics` 原样携带 | 声明错误 |
| `unauthorized_field` | 字段授权拒绝；`rejected` 原样携带 | 授权拒绝 |
| `sql_generation_failed` | 词表拼不出语句 | 构建侧故障 |
| `app_compile_failed` | 应用本身编译失败 | 服务端故障 |

条款：

1. **恰一 query。** `len(queries) != 1` MUST 拒绝。一条 session 回答一个问题；
   多 query 是 build 路径的输入，必须由 `scc analytics` 编译并整体发布
   （`session.go:289-299`）。
2. **禁 `compare`。** `compare` 会降级成**兄弟 query**，一条回答要两条语句。
   运行端点不回答该形状，committed golden 也不覆盖它。MUST 拒绝，不得部分执行
   （`session.go:300-306`）。
3. **空协议版本视为当前版本。** 缺省成员不是「断言不匹配」；拒绝所有旧宿主会让版本
   无法加入而只能报错（`session.go:127-132`）。
4. 拒绝 MUST 以非零退出码（2）写出，成功 MUST 以 0 写出；判定以 stdout 的 `error` 成员为准。
   一个程序在写完拒绝后死亡，宿主仍应读到拒绝，而不是传输故障
   （`internal/analytics/cmd/scc-analytics-session/main.go:29-33`）。

### 7.5 与 build 的一致性

- 同一 `spec` + 同一 `subject` + 同一 `dialect` 下，session 语句 MUST 等于 build 语句。
  这是「一条降级服务两条路径」的可检查形式，也是 D-36 重开条件 1 的反向保证。
- `compare` 的 build 行为 MUST 是：主查询与孪生都发布，孪生带 `generated: true` 与
  `compare_of: <主 id>`，主查询不带回指（D-26）。session 路径 MUST 拒绝 `compare`，
  因为它无法在一次回答中返回两条语句。

## 8. Normative Text — PHP 运行时孔契约

### 8.1 记号与槽位

1. 编译器留下的行级谓词孔 MUST 形如 `:scc_auth_<n>`，`n` 从 0 起，按语句中出现顺序编号。
2. 每个孔 MUST 在槽位清单中有 `token`、`entity`、`alias`、`required=true`
   （`internal/analytics/slots.go:60-75`）。
3. `alias` MUST 是该次扫描的 SQL 别名：语句自身 FROM 关系用物理表名；`EXISTS` 内的
   require 用其别名。宿主 MUST 用这个别名构造探查查询。

### 8.2 只替换，不重写

宿主 MUST 只替换 `:scc_auth_<n>` 记号。宿主 MUST NOT 改写 `SELECT` / `JOIN` / `GROUP BY` /
`WHERE` 的结构，MUST NOT 重排子句，MUST NOT 在 median 等整句模板的**外层**放谓词。
孔必须已在编译器放置的位置：主表 `{where}`、`EXISTS` 子查询内部的 `WHERE`。
（D-36 #3；`SlotFiller.php:13-29`）

### 8.3 两种填法

| 模式 | 填入 | 用途 |
|------|------|------|
| `Noop` | `1 = 1` | 提交值闸门与生成器使用；**golden 路径，不是运行时路径** |
| `Sra` | 当前 subject 的行可见性谓词 | 运行时路径 |

`Sra` 的谓词 MUST 由 sra-laravel 的 `Authorizer` 经探查查询抽取，抽取结果 MUST 用与执行
语句相同的语法引用（`SlotFiller.php:119-149`）。

### 8.4 缺省与拒绝

1. 无授权来源时，落入语句的谓词 MUST 是 `0 = 1`（authorizer 的缺省 fallback），
   即拒绝所有行。MUST NOT 落 `1 = 1`。若宿主**根本没有配置** Authorizer，
   MUST 拒绝执行，同样 MUST NOT 落 `1 = 1`（`SlotFiller.php:129-133`）。
2. `Sra` 下，记号未被替换 MUST 拒绝执行。包括三种情况：槽位清单未声明该记号；抽出的谓词为空；
   替换后语句仍残留记号（`SlotFiller.php:80-117`）。
3. `Noop` 的 `1 = 1` MUST NOT 被宿主宣称为「行级授权已覆盖」；它只是无操作。

### 8.5 已知缺口：`visits` 内层无行级孔

`duration_by_stage`、`duration_decision_days`、`median_decision_days` 三条派生表查询
只有**外层** `Deal` 关系上的一个谓词孔。其内层 `visits` 聚合（相关 `MIN(visited_on)` 子查询）
没有孔记号。

条款：

1. 运行时 MUST NOT 宣称这三条查询具备行级全覆盖。
2. 宿主文档与响应 MUST NOT 把 `Noop`/`1 = 1` 产物描述为行级授权。
3. 关闭该缺口是编译器侧变更，MUST NOT 由 PHP 侧临时补谓词实现（D-41 #4）。

### 8.6 请求时流水线

宿主 MUST 按以下顺序处理（`QueryRunner.php:13-31`）：

```
取得语句（query id 或 session spec）
  → 校验形状与字段
  → 填行级孔
  → 绑定窗口参数
  → 执行（逐字节）
  → 补零
  → 投影请求字段
```

- 形状校验：query 必须在 manifest 中，且该方言有 SQL；请求字段 MUST 在
  「catalog 字段 ∪ 该 query 的 measure 列」内。
- 窗口绑定 MUST 用宿主配置的 `base_date` 解析锚点（month→月初、year→年初、day/week→基准日），
  再施加 offset。只绑定语句实际引用的记号；引用了但未声明的绑定 MUST 拒绝
  （`QueryRunner.php:167-184`）。
- 补零与守恒的语义归 RFC-0018 §7.2/§7.3，本 RFC 不重述。宿主 MUST 执行同一规则：
  只有闭集维度、只有加性度量（count/sum、无 filter）可补零；非加性度量不得合成缺行；
  bucket/via/reference 目标键集不得补零；闭集外的键丢弃（`ZeroFiller.php:7-20`）。
- `Noop` 的 `1 = 1`、真实谓词、`0 = 1` 三者 MUST 只在孔位置出现，不得进入 `params`。

### 8.7 方言与两个请求形状

- 宿主方言 MUST 限于 `mysql` / `sqlite`；其他值 MUST 在执行前拒绝
  （`QueryRunner.php:226-235`）。
- 运行端点接受两种请求体：`{"query": "<id>", ...}` 与 `{"spec": {…}, ...}`。
  两者同时出现 MUST 以 `ambiguous_request` 拒绝，不得按优先级择一
  （`RunController.php:39-52`）。
- 会话路径的孔清单与实体→物理表映射 MUST 取自编译器回答，而不是 committed
  `analytics.slots.json` / projection。其余步骤与预编译路径 MUST 是同一段代码
  （`QueryRunner.php:121-139`）。

## 9. 延后项：reporting 冲突与 median 模板

本节只登记**指针**。本 RFC 不改 `target.yaml`、不改 `spec/04`、不展开 reporting MUST。

| 项 | 事实 | 归属 / 处置 |
|----|------|-------------|
| `CONF-RPT-01` | `EXPR-PROJ-001` 在 `spec/04:156` 为 **info**，在 RFC-0018 §8.1 与代码中为 **error** | 文档收敛：改 `spec/04 §5` 表；`EXPR-PROJ-002` 的降级档位由 RFC-0020 §6 安排。**本 RFC 不裁。** |
| `CONF-RPT-02` | `templates/laravel/target.yaml` 与 `templates/gin/target.yaml` 的 `aggregates.median.query` 用 `COALESCE(AVG(...), 0)`，把空集读成 0，违反 RFC-0018 §4.2 的「空集必须 NULL/空」 | 实现批（templates）修拼写，消费端把 NULL 映射为空/缺值。**本 RFC 不裁，也不得以本 RFC 为依据接受 median=0。** |
| `CONF-RPT-03` | `PAT-RPT-028` 的阻断粒度在 RFC-0018（阻断视图）、registry（中止 metric）、代码（metric/dimension 级 error）三处不一 | 文档向代码收敛：一份定义，粒度写 metric/dimension。**本 RFC 不裁。** |
| `R14` / median 模板 | median 空集≠0 的模板批 | 与 `CONF-RPT-02` 同一批；本 RFC 只保留指针。 |

分析轨与这些项的接触面只有一处：`catalog.json` 投影 reporting metrics
（`catalog.go:54-56`）。该投影 MUST NOT 被读作「分析轨为 metric 语义作保」；
metric 的语义权威仍是 RFC-0018。

## 10. Corpus evidence

| 证据 | 内容 | 强度 |
|------|------|------|
| `conformance/extensions/analytics.x6` | 48 条负例；基础样例 13 条 query（compare 孪生使两种方言共 32 条语句）；37 个 expected golden，含 `sql/*.sql`、`analytics.json`、`catalog.json`、`analytics.slots.json`、`analytics.projection.json`、`SKILL.md` | 强（独立 runner + 逐字节产物对比） |
| `internal/conformance/analytics.go` | `RunAnalyticsNegativeCases`：声明必须失败且命中钉死的码 | 强 |
| `internal/conformance/analytics_artifacts.go` | `RunAnalyticsArtifactCases`：全部产物逐字节对比；orphan golden 也失败 | 强 |
| `packages/analytics-laravel/tests` | 值闸门、session 端点、补零与两条守恒、方言/形状门、golden emitter | 强 |
| `packages/analytics-laravel/scripts/analytics-mysql-gate.sh` | 真 mysql:8.0 执行 16 条语句 | 中（需容器） |
| 本批 | 静态取证；未跑全量 conformance / PHP / MySQL | — |

语料**不完备**：`analytics.x6` 不覆盖 `PRES-040`（reserved）、部分 duration 正例形状、
以及 session 协议的全部拒绝码。本文不声称语料完备。

## 11. Alternatives

| 方案 | 做法 | trade-off | 结论 |
|------|------|-----------|------|
| A. 并入 RFC-0018 | 把分析轨写成 reporting 的一章 | 一份文档两种受众：作者面 Pattern 与宿主运行时接缝；0018 已 accepted，改动会重开已收口边界 | rejected |
| B. 单一宿主 manifest | 把 catalog/slots/projection 合成一个文件 | 受众分离消失：作者面会看见物理表列，直接违反泄漏规则；host-only 与 authoring 无法同文件 | rejected |
| C. PHP 重实现 spec→SQL | 宿主直接生成 SQL | 第二份编译器；第一次任一侧改动就答不同问题（D-36 重开条件 1） | rejected |
| D. session 接受多 query / compare | 端点返回多条语句 | 一条回答变成多条语句；运行端点与 golden 都不覆盖；调用方无法分辨主/基线 | rejected |
| E. 本 RFC（采纳） | 把已实现事实写成一份 track-level RFC；reporting 只引用 | 需要阶段 B 才进 `spec/`；在此期间符合性只能按 RFC 决策档读 | accepted |

## 12. Pattern vs Kernel

分析轨**不是 Pattern**，也**不进 Kernel**：

- 它是应用级声明文件，由 `scc analytics` 读取，不进入 BIR 序列化，不参与 Pattern 组合。
- 业务事实（实体、字段、类型、授权）仍由 BIR/CapIR 决定；分析 spec 只决定「在哪些事实上
  投影哪些查询形状」。
- metric 的承载点仍是 reporting Pattern（ADR-0001 §5 D-met-1），本 RFC 不改这一点。
- 因此本 RFC 不需要「无法作为 Pattern」的论证：它根本不是 Pattern 候选。

## 13. Spec impact

阶段 B 的写入清单（本批不执行）：

| 落点 | 内容 |
|------|------|
| `spec/03-patterns.md` | 新增「分析轨」小节：§5 的文档/查询/闭集/授权/失败方向 |
| `spec/07-conformance.md` | 给「数据/分析族」定级；当前为 L3 Unspecified，本文不改变现行 Profile |
| `spec/06-processing-and-diagnostics.md §5.3` | `PRES-033…069` 的码表落点；批次 4.7 收口，本 RFC 不新开号 |
| `spec/03` 的 `reporting` 小节 | 已由 4.2b 写入；本 RFC 不改 |

不改变：BIR 序列化、BIR 版本、Kernel 概念、`templates/*/target.yaml`、任何 Level 1/2 的
现行 MUST。

## 14. Conformance impact

- **不增加 Level 1/2 符合性要求。** 分析轨当前不在 Level 1/2 Profile 内。
- `analytics.x6` 走独立 runner；`reporting.x6` 走共享 runner。两者互不替代。
- 候选定级为 Level 3 数据/分析族；在 `spec/07` 定级前，本 RFC 只能作为 RFC 决策档引用，
  **不得**声称分析轨符合某个 Level。
- 产物逐字节 golden 是分析轨的符合性核心：声明正确但语句错误，只有字节对比能发现。

## 15. Migration

- 现有 `analysis.yaml` 无需迁移：版本仍为 `0.1`，键不变。
- 现有 `scc analytics` 调用不变：`-o` 仍写出同一组文件。
- 现有宿主无需改动：session 协议版本仍为 `1`，五个 JSON 的名称与 `schema_version` 不变。
- 未来的不兼容变更 MUST 递增分析 spec 版本（`SupportedVersions`）或 session 协议版本
  （`SessionProtocolVersion`），二者 MUST NOT 混用：前者是声明词汇，后者是请求/响应形状。

## 16. Test plan

| # | 用例 | 期望 |
|---|------|------|
| T1 | `analysis.yaml` 写入未知键 | `PROC-004`，编译失败 |
| T2 | `version: "9.9"` | `PROC-001` |
| T3 | `app` 与输入不符（build / session） | `PRES-001` / `app_mismatch` |
| T4 | 零 query | `PRES-041` |
| T5 | session spec 两条 query / 带 `compare` | `session_multi_query` / `session_compare_unsupported` |
| T6 | 方言 `postgres` | `dialect_not_supported`（生成/宿主均拒绝） |
| T7 | target 缺 `storage.aggregates` 或某 agg 拼写 | 编译失败，无 SQL/manifest；无 fallback |
| T8 | 孪生 manifest 指向不存在基线 / 两孪生共享基线 / 非孪生带 `compare_of` | `PRES-069`，不写 SQL/manifest |
| T9 | 同一 spec 的 session 语句与 build 语句 | 逐字节相等 |
| T10 | 孔的槽位未声明 / 谓词为空 / 替换后仍残留记号 | 拒绝执行（`unreplaced_slot`） |
| T11 | 无授权来源的 `Sra` 填充 | 谓词为 `0 = 1`，结果零行 |
| T12 | `catalog.json` 扫描物理表名/列名 | 零命中（字段名与逻辑实体名除外） |
| T13 | 重复编译，第二次前手改 `SKILL.md` | 文件原样保留，输出报「保留」 |
| T14 | `duration_*` / `median_*` 的槽位清单 | 只有外层孔；无 `visits` 内层记号 |
| T15 | 闭集维度 + 非加性度量 | 不补零；缺行不合成（指针 RFC-0018 §7.2） |
| T16 | 两次相同编译的全部 JSON | 逐字节相同 |

## 17. Open items / residuals

1. **分析轨没有 spec 正文。** 本 RFC 已 accepted；阶段 B 写入 `spec/03` 前，作者只能按
   RFC 决策档阅读。**不得**宣称 Level 1/2 符合性。
2. **`PRES-040` 仍为 Reserved。** `order` 越界在 SQL 生成期失败（session 报
   `sql_generation_failed`），`limit < 1` 没有 active 门（`types.go:122-123` 的注释是
   声明意图，不是现行实现）。本 RFC 不新增号位，也不声称该门已存在。
3. **`analytics.ir.json` 不进入产物对比。** `RunAnalyticsArtifactCases` 的 `produced`
   map 不含它（D-13 段）。它只作追溯，不参与符合性。
4. **via 的 `ON` 孔缺失。** 当前所有可解析 via 链都被 `PRES-047` 拒绝。若未来给
   `JOIN … ON` 加孔，§5.2 的「必须拒绝」条款须重开，不能静默放宽。
5. **`visits` 内层无行级孔。** 这是 D-41 #4 明确接受的缺口；关闭它需要编译器侧改动。
   本 RFC 只把它写成「不得宣称全覆盖」。
6. **session 程序的快照成本。** 每次调用都重建 BIR→snapshot；D-41 记录的理由是
   「一次性程序没有可继承的世界」。常驻进程是后续部署选项，不改变协议。
7. **`cmd/scc/analytics.go:208-209` 的注释与顺序不完全一致。** 注释说 `PRES-069` 前
   「no artifact written」，但 `analytics.ir.json` 已先写。§6.2 采用准确口径
   （不写 SQL/manifest），未改代码与注释。
8. **reporting 三处冲突**见 §9，均不在本单修。

## 18. Traceability

| 条款 | 主要证据 |
|------|----------|
| §5.1 | `internal/analytics/types.go:33-37`；`load.go:38-62`；`validate.go:37-45` |
| §5.2 | `types.go:104-307`；`validate.go:84-308, 439-723` |
| §5.3 | `types.go:39-102, 219-307`；`validate.go:313-437, 671-723` |
| §5.4 | `internal/analytics/sqlgen.go:12-102`；`cmd/scc/analytics.go:334-371`；`internal/pattern` 访问器 |
| §5.5 | `internal/analytics/snapshot.go:288-313`；`compile.go:414-455`；`catalog.go:13-33` |
| §6.1–6.4 | `cmd/scc/analytics.go:162-309`；`sqlgen.go:105-240, 325`；`slots.go:30-75`；`projection.go:1-60`；`skill.go:1-63` |
| §7 | `internal/analytics/session.go:10-435`；`internal/analytics/cmd/scc-analytics-session/main.go:1-60` |
| §8 | `packages/analytics-laravel/src/Support/SlotFiller.php:13-282`；`SlotMode.php:7-23`；`QueryRunner.php:13-243`；`ZeroFiller.php:7-20`；`README.md:149-158` |
| §9 | `CAP-REPORT-ANALYTICS-review.md` §3/§4；`RFC-0018:106, 279, 314`；`spec/04:156`；`templates/{laravel,gin}/target.yaml` 的 median 条目 |
| §4 | `DECISION-JOURNAL.md:1117-1121, 1220-1224, 1245-1248`；D-26 `:933-951` |
