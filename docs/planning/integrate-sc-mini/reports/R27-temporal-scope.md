# R27 — BIR temporal 类型（date/datetime）影响面与决策点取证

> **批次代号**：`r27-temporal-scope`　**性质**：纯取证（只新增本报告，未改任何代码/golden/既有文档）
> **As-of**：2026-10-13　**仓库**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（分支 `integrate/sc-mini`）
> **只读参照**：`/Users/edo/Projects/sc-mini`（sc-mini 源）与 `/Users/edo/Projects/software-compiler`（父项目 / v1 底座）
> **上游裁决**：`docs/planning/integrate-sc-mini/PROGRESS.md` §30.4（N2 = 引入 temporal）、§28.2、§28.5

---

## ⓪ 停止条件（先写，达成即停）

本批在**同时满足**下列全部条件时立即停止，不再深挖：

1. 五问（Q1–Q5）**全部有结论**，每条结论带 `文件:行号`；
2. 所有**否定性结论**（「v1 不支持 X」「本仓没有 Y」）用**两种独立手段**复验，报告内嵌两条命令与输出；
3. 影响面清单**成表**（层 → 要改什么 → `文件:行号` → 风险）；
4. 「已存在但不可达」清单成表；
5. **v1 等价性**结论单独醒目给出；
6. 决策点清单（可选项 + 代价）成表，供 owner 拍板；
7. 建议批次切分（并行/串行 + 每批可验证判据）成表；
8. 报告写完（本文件）。

**实际达成情况**：全部达成。存在 2 处与 lead 初始前提不完全一致之处（见 §5 逃生门、§8 U2），已如实登记，**未为自洽而弥合**。

---

## 1. 结论速览（TL;DR）

| # | 问题 | 结论 |
|---|------|------|
| **Q1** | 权威定义位置 / 是否必须走 RFC | **必须走 RFC**。权威定义在 `spec/02-kernel.md` §2.4（`date`/`datetime` 现为 **Unspecified（0.4 候选）**）；版本常量在 `internal/bir/validate.go:41-46` 与 `internal/bir/field_types.go:19-23`；`spec/08` §4.1 明文「Kernel 新概念 MUST 走 RFC」+「appendix-b 登记的开放决策 MUST 走 RFC」，而 **G14「时态数据模型」正是 appendix-b 的 pending 开放决策** |
| **Q2** | 逐层影响面 | 见 §2 表：**10 层**，其中 **前端控件（7）与 SQL 存储映射（5/6）是最大新增面**；`internal/pass` 列名解析、`tir2`、CEL 基本无需改 |
| **Q3** | 已写但不可达的代码 | 见 §3 表：**≥7 处**已写好、只因「BIR 无 temporal」而永不进入的分支/常量 |
| **Q4** | v1 是否支持声明日期字段 | 🔴 **v1（父项目）不支持**（`spec/02-kernel.md:85` Unspecified；父 `allowedFieldTypes` 无 date）⇒ 引入 temporal 是**新增能力**，须走 RFC。**但**被整合的 **sc-mini 支持** date/datetime（`internal/bir/field_types.go:41-42`）⇒ 对整合目标而言是**补齐 sc-mini 能力**，不是凭空新增 |
| **Q5** | 决策点 | 见 §5 表：**9 项**须 owner 拍板，最大项为 **①date/datetime 是否同时要**、**④各 dialect 物理类型（MySQL DATE/DATETIME vs SQLite TEXT）**、**⑥bucket 粒度是否同时解禁** |

---

## 2. Q1 — 规范与版本的权威位置；是否必须走 RFC

### 2.1 权威定义位置（字段类型系统）

| 事项 | 位置 | 内容 |
|------|------|------|
| **字段类型闭集权威** | `spec/02-kernel.md` §2.4（第 73–89 行） | 表格逐类型标注 Specified/Unspecified；**第 85 行**：``| `date` / `datetime` | — | **Unspecified**（0.4 候选） |`` |
| **字段类型 grammar** | `spec/02-kernel.md:68` | `FieldType ::= string | enum | reference | localized_string | ...` |
| **BIR 版本常量** | `internal/bir/validate.go:41-46`（`supportedVersions` = 0.1/0.2/0.3/0.4）；`internal/bir/field_types.go:19-23`（`BIRVersion03`/`BIRVersion04`） | 运行时权威 |
| **JSON schema 伴生物** | `schemas/business.ir.schema.yaml:240`（`type` 枚举） | schema 必须 ⊆ runtime（`internal/bir/schema_consistency_test.go:50-55` 断言单向包含） |
| **字段类型系统 RFC** | `docs/rfcs/RFC-0015-field-type-system.md`（Status `accepted`，2026-09-02） | 定义 decimal/money/quantity/address 四类型；**§9 明确排除 date/datetime/percent/journal（第 183 行）** |

### 2.2 引入 temporal **必须走 RFC** 的三条独立依据

1. **`spec/08-versioning-and-evolution.md` §4.1（第 69–78 行）**——「以下变更 **MUST 走 RFC**」的第 1 项即 **「Kernel 新概念（02-kernel）」**；第 6 项为 **「appendix-b 中登记的任何开放决策」**。
2. **`spec/appendix-b-open-decisions.md:32`——G14「时态数据模型」是 pending 开放决策**：
   > `| **G14** | 时态数据模型 | single (WD, 域公理) | Kernel 标记 vs temporal Pattern vs 域限制 | 02-kernel / 01-scope | pending | P1 (域相关) |`
   ⇒ 命中 §4.1 第 6 项。对照 X9（第 47 行）走 RFC-0015 的先例：字段类型扩展即走 RFC。
3. **`docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md:1315-1316`**（owner 关于 Q15 的裁决原文）：
   > **后果**：本裁决引入**已 accepted 规范未定义的语义**。落地前必须先立 RFC 修订 RFC-0015 与 `02-kernel.md` §2.4，不能在 S3a 里顺手实现。
   另见同文件 `:1135`「RFC-0015 已 `accepted`，改它需走 RFC 流程」。

### 2.3 补充：schema 不得领先正文

`spec/08-versioning-and-evolution.md:63`（§3.2）：
> Schema 变更 MUST 与 BM Spec 版本同步发布，且 **MUST NOT 领先于规范正文定义新语义**。

⇒ 任何实现批次**不得**先改 `allowedFieldTypes`/schema，再补 spec。**顺序必须是：先 RFC → 改 spec → 改 schema/runtime → 改下层**。

### 2.4 版本号落点

- 现最高版本 = `0.4`（`validate.go:45`，由 RFC-0017 的 units/currencies 占用）。
- 「0.4 候选」在 `02-kernel.md:85` 只是**当初的规划标注**，`0.4` 已被 RFC-0017 占用 ⇒ temporal 若引入应落在 **`0.5`**（MINOR，加性变更；依据 `spec/08` §2.1「MINOR = 向后兼容的功能增加」）。是否为 `0.5` 属 owner 决策（见 §5 D8）。

---

## 3. Q2 — 🔴 影响面逐层清单

> 判据：**要改什么 + `文件:行号` + 改了会不会弄坏现在能跑的**。
> 「风险」列的「低」= 加性改动，对现有语料**零影响**；「高」= 触及**闭集/golden/模板**或**新增文件**。

| # | 层 | 要改什么 | `文件:行号` | 风险 |
|---|----|---------|-----------|------|
| **①** | `internal/bir` 闭集 | `allowedFieldTypes` 增 `date`/`datetime` | `internal/bir/validate.go:14-26`（现 10 类型） | 低（加性）。但**必须同改** schema 枚举否则 `schema_consistency_test.go` 红 |
| | | schema 枚举增 2 值 | `schemas/business.ir.schema.yaml:240` | 低（`schema_consistency_test.go:50-55` 断言 schema⊆runtime） |
| | | 版本门控（新类型需 ≥ 新版本，否则 `PROC-001`） | `internal/bir/validate.go:187-191`（0.1 门控先例）、`internal/bir/field_types.go:275-279`（`compositeFieldTypes` 的 0.3 门控先例） | 低，但**约定须与版本号一致** |
| | | 类型参数校验（date 无 currency/unit/scale；是否允许 `required`/默认值） | `internal/bir/field_types.go:258-360`（`validateFieldTypeParams`；`!compositeFieldTypes[f.Type]` 分支已拒绝 cur/unit/scale） | 低。现会把 date 落到「非 composite ⇒ 拒绝附带参数」分支，**行为已基本正确** |
| | | capabilities 侧字段类型校验 | `internal/bir/capabilities.go:118`（`!allowedFieldTypes[p.Type]`） | 低（随 ① 自动生效） |
| | | 表达式/CEL 类型系统 | `internal/expression/expression.go:23-25`（仅 `TypeBool/TypeInt/TypeString`）；`internal/pass/expand.go:149-158`（`expressionType`，default → `TypeString`） | **无需改**：date 走 default→string，与 `created_at` 同 |
| | | 比较运算符是否适用日期 | 现无 date 专属运算符；ISO-8601 存储下字符串字典序 = 时间序（`templates/gin.v2/target.v2.yaml:63-65` 明写此约定） | 低：可复用字符串比较 |
| | | 字段物理列展开 | `internal/bir/field_types.go:232-250`（`FieldColumns`，default 返回 `{f.Name}`） | **无需改**：date 单列，映射自身 |
| **②** | enrichment / 列名解析 | 非引用字段映射到自身 | `internal/pass/relation.go:27-33`（`FieldColumn`，非 reference ⇒ `f.Name`） | **无需改**：date 走「映射自身」分支 |
| | | 复合字段多列展开 | `internal/pass/field_expand.go:21-27`（`isComposite` = decimal/money/quantity/address） | **无需改**：date 不是 composite；**但需确认这是有意决定**（date 不展开） |
| | | 默认表单/列表字段 | `internal/pass/normalize.go:44-63`（`NormalizePass`） | 低（date 自动进 listCols/formFields） |
| **③** | `internal/tir2` 类型承载 | 无需枚举改：Type 字段承载「声明的 BIR 类型名，spelling-free」 | `internal/tir2/tir2.go:13-15, 249-250, 273-275` | **无需改**（开放字符串）。但若前端/后端消费方按类型分派，需随之补分支 |
| **④** | `internal/lower`（v2 lowering） | 简单字段列类型映射：date/datetime **不要落到 default→"string"** | `internal/pass/lower.go:333-352`（switch；`default: col.Type = "string"`） | 中：**现会把 date 错映成 string 列**（静默降级），必须新增 case |
| | | ResourceField 类型透传 | `internal/pass/lower.go:408-419, 436-444`（直接用 `f.Type`） | 低（自动透传 BIR 类型名） |
| | | endpoint 约束集 | `internal/lower/endpoint.go:302-318`（switch；default→string max 255） | 中：现会落 default 得 string 约束；需决定 date 的约束形态 |
| | | 列类型的 SQL 存储映射（→ target 词汇表） | `internal/render/pipeline/crud_backend_vm.go:341-375`（`toMigTable`；`default: mc.Type = "string"`） | 中：date 需新增 arm，否则落 default 得 string |
| **⑤** | SQL 类型 per dialect | backend target 的 `storage.column_types` | `templates/laravel.v2/target.v2.yaml:56-66`、`templates/laravel-cap.v2/target.v2.yaml:63-73`、`templates/gin.v2/target.v2.yaml:73-85`（三处**均无** date/datetime） | 高（新增映射）；**有 `timestamp` 键先例**（见下） |
| | | **sqlite 无原生日期类型**：本仓既有先例 | `templates/gin.v2/target.v2.yaml:63-65, 81`——`timestamp: TEXT`「TEXT in the storage stamp format, whose lexicographic order is a chronological one」；`internal/pass/lower.go:356-357`（created_at/updated_at → tir type `timestamp`）；`internal/tir/types.go:44`（列类型闭集 `id|string|enum|reference|timestamp`） | 中：**现成先例 = TEXT**；date 可同法（`date: TEXT`），datetime 可复用 timestamp 形状。**sc-mini 的 sqlite 映射正是 `date: TEXT`**（`/Users/edo/Projects/sc-mini/templates/sql/target.yaml:37-38`） |
| | | MySQL 侧 | 无现成 date 先例；`timestamp: timestamp`（`laravel.v2/target.v2.yaml:64`） | 高（新映射，须决定 `date` vs `datetime`） |
| | | 分析轨 SQL 词汇（date_functions/buckets） | `templates/gin.v2/target.v2.yaml:125-156`（`key_cast`/`buckets` 的 sqlite+mysql 双臂）；`templates/laravel.v2/target.v2.yaml:108-135+` | 中：bucket 表达式已就绪（RFC-0018），**但缺 date_diff/duration 词汇**（见 §3 D6） |
| **⑥** | migration 模板 | laravel 迁移方法映射（`$table->date()`/`dateTime()`） | `templates/laravel.v2/overlays/migration.php.jet:11-13`（`{{ .ColumnsBody }}`，实体列体由 Go 预拼）；`internal/render/pipeline/crud_backend_vm.go:341-375`（`toMigTable`）与 `templates/*/overlays/columns/*.php.jet` | 中：需新增 date 的 migration arm + fragment。有 `TestBackendSchemaColumnTypesHaveMigrationArm` 守卫（`crud_backend_vm.go:363-367` 注释） |
| | | gin 迁移 | `templates/gin.v2/overlays/migration.sql.jet` | 中（同上） |
| **⑦** | 前端控件/格式化 | **本仓前端模板当前完全没有「日期」概念** | `templates/vue.v2/overlays/registry.yaml:34-80`（widgets/field_init/field_setup/field_mount **四表**，键 = 声明字段类型；**无 date/datetime**）；`templates/vue-cap.v2/overlays/registry.yaml:34-79` 同 | **高（最大新增面）**：需新增 `fields/date/*.vue.jet` 四件套 + 注册表 4 处 × 2 前端 target |
| | | 控件片段目录 | `templates/vue.v2/overlays/fields/`、`templates/vue-cap.v2/overlays/fields/`（现有 address/decimal/integer/quantity/string/boolean/enum/money/reference，**无 date**） | 高（新增目录） |
| | | 列表/表单渲染 | `templates/vue.v2/overlays/list.vue.jet`、`form.vue.jet`（**无 dayjs/日期格式化**） | 中（若要格式化需引入；`RFC-0015 §9` 曾将「列表格式化」判归 Presentation Spec） |
| **⑧** | `internal/analytics` 解禁条件 | `date_field` 声明 | `internal/analytics/snapshot.go:79-81`（`FieldView.IsTemporal()` = `date||datetime`）；`internal/analytics/validate.go:124-146`（`validateDateField`，`PRES-039` Active，`codes.go:274`） | **自动解禁**：类型进 BIR 后即达 |
| | | `bucket` 维度 | `internal/pattern/reporting.go:487-490`（`PAT-RPT-013`）；`internal/lower/reporting.go:247-255`（lowering 已就绪，`GroupType`/`Bucket`/`RuntimeSet`）；`internal/analytics/validate.go` `PRES-044`（`codes.go:279`） | **自动解禁**（lowering 与 SQL 词汇均已就绪） |
| | | `duration` 度量 | 语言层无该字段（§2 全局检索无 v2 duration 语义）；sc-mini 的 `date_diff_days` 词汇在 v2 **未移植** | 高（需 RFC 定义 + 新增词汇） |
| | | `link_days`（require.link 日跨度） | `internal/analytics/sqlgen.go:334-340`（lowering **直接 refuse**：「the day-span arithmetic has no storage.vocabulary entry … S7a-2 pending」；`validate.go:341-356` 校验 `PRES-065`，`codes.go:287` Active）；`internal/analytics/compile.go:501-502`（`LinkIR`） | **未完全自动解禁**：字段类型解禁后**仍缺 date_diff 词汇**（S7a-2） |
| | | `compare` 孪生 | `internal/analytics/sqlgen.go:329-333`（refuse：「a baseline twin needs a second window binding … S7a-2 pending」）；`internal/analytics/compile.go:305-306`（`CompareIR`）；`internal/analytics/compile.go:227`（每声明**只 append 一条** query，无孪生 append） | ⚠️ **与 temporal 弱相关**：compare 是「窗口二绑定」缺乏，锚可为 `created_at` ⇒ **不是严格 temporal 门控**（见 §8 U2） |
| | | `per` | `internal/analytics/sqlgen.go:322-328`（refuse：「a per-reference average needs its own subquery lowering … S7a-2 pending」）；`validate.go:469-491`（`PRES-064`，`codes.go:286` Active；`per` 必须是 **reference** 字段） | ⚠️ **与 temporal 无关**：`per` 是引用字段上的子查询，**不依赖 date**（见 §8 U2） |
| | | export `scope.range.field` | `internal/pattern/importexport.go:157-159`（「export scope.range.field %q is not a date/datetime field (BIR 0.3 has no date/datetime type; managed timestamps are accepted)」）；`patterns/registry/import-export.yaml:72` | **自动解禁** |
| **⑨** | conformance 语料与 golden | 现有 golden **是否被迫变化** | 见 §3.1 分析：**现有 golden 不应变**（无既有语料声明 date；唯一的 `unsupported-field-type` 负例用的是 `float`，见 `conformance/level-1/negative/unsupported-field-type/expected/diagnostics.json:2`） | 低（加性）。但**新增语料/新 golden 是必做项**（否则新能力零回归保护） |
| | | 语料自注需更新 | `conformance/extensions/analytics.x6/input/analysis.yaml:7-10`、`conformance/extensions/analytics.x6/input/business.ir.yaml:20-25`、`conformance/extensions/analytics.x6/manifest.yaml:20-29, 407`、`examples/crm/analysis.yaml:12-15` | 低（文档性；但这些注释是**「因不可达而豁免」的登记**，解禁后须重估 PRES-039/044/045 等是否补案例） |
| **⑩** | 其它 target | laravel / laravel-cap / gin 三 backend 都须加 column_types | `templates/laravel.v2/target.v2.yaml:56-66`、`templates/laravel-cap.v2/target.v2.yaml:63-73`、`templates/gin.v2/target.v2.yaml:73-85` | 高（三处新映射） |
| | | vue / vue-cap 两前端都须加控件 | `templates/vue.v2/overlays/registry.yaml:34-80`、`templates/vue-cap.v2/overlays/registry.yaml:34-79` | 高（新增片段 ×2） |

### 3.1 关于「哪些 golden 会被迫变化」的取证

- **现有 golden 不应变**：本仓现有语料无任何 `type: date/datetime` 声明（语料自注见 `analysis.yaml:7-10`）。允许集合是**加性扩展**，不改任何已声明输入 ⇒ 现有 v2 IR / backend / frontend golden 不变。
- **唯一的「类型不支持」负例与 date 无关**：`conformance/level-1/negative/unsupported-field-type/expected/diagnostics.json:2` 断言的是 `type: "float"` → `KERN-009`。新增 date/datetime 不动 `float` ⇒ **该负例仍成立**。（双手段复验见 §9 C2。）
- **风险点**：即便不改现有 golden，`spec/08 §4.1` 的闭集纪律要求**新类型值进 conformance 闭集覆盖机制**（「每个闭集取值都必须能到达产物并改变产物」）。当前 `internal/conformance/closedset_v2_test.go` **没有** field-type 覆盖注册（只注册了 `v2.validation_constraint_kind`/`v2.relation_strength`）。若 RFC 把 date/datetime 定为规范闭集成员，**应新增注册**——属新工作，非改旧 golden。

---

## 4. Q3 — 「已存在但不可达」的代码清单

引入 temporal 后会**复活**（现就写好、只因 BIR 无 temporal 而永不进入）的路径：

| # | 位置 | 内容 | 可达性判据（为何现在不可达） |
|---|------|------|------------------------------|
| **D1** | `internal/pattern/reporting.go:114-115` | `temporalFieldTypes = {date, datetime}` | 判据测的是 **BIR 永远声明不出的类型** ⇒ 使用它的四处分支均不可达 |
| **D2** | `internal/pattern/reporting.go:372-379` | `date_field` 锚必须是 temporal（`PAT-RPT-008`） | 同 D1（非系统字段永远非 temporal） |
| **D3** | `internal/pattern/reporting.go:410-415` | `greater_than`/`less_than` 允许 numeric 或 temporal | 同 D1 |
| **D4** | `internal/pattern/reporting.go:479-490` | `bucket` 维度必须落在 temporal（`PAT-RPT-013`） | 同 D1 |
| **D5** | `internal/analytics/snapshot.go:79-81` | `FieldView.IsTemporal()` = `date||datetime` | 第二份副本，同样不可达 |
| **D6** | `internal/analytics/validate.go:140-144` | `validateDateField` 的 `PRES-039`「has type %s; a time window needs a date or datetime field」 | 只能测出「非 temporal」这一面；正例（真 temporal）不可达 |
| **D7** | `internal/analytics/validate.go:267`、`:327-330`、`:517` | bucket / require.date_field / numeric-or-temporal 的三处 type 门 | 同 D5/D6 |
| **D8** | `internal/pattern/importexport.go:157-159` | export `scope.range.field` 必须是 date/datetime（消息自承「BIR 0.3 has no date/datetime type」） | 非系统字段永远非 temporal ⇒ 只有系统时间戳一面可达 |
| **D9** | `internal/lower/reporting.go:247-255` | breakdown 的 bucket 分支（已设 `GroupColumn/GroupType/Bucket/RuntimeSet`） | pattern 的 PAT-RPT-013 先挡，语料无从声明 ⇒ 分支未被行使 |
| **D10** | `internal/analytics/sqlgen.go:334-340` + `internal/analytics/compile.go:501-502` | require.link 的**日跨度** lowering（`LinkIR`，refuse 注明「no storage.vocabulary entry」） | 双向都缺：无 temporal 字段 + 无 `date_diff` 词汇 |
| **D11** | `internal/lower/reporting.go:206-220` | `dateColumn` 的「声明 date/datetime 字段的列」分支（else 分支） | 只有系统时间戳一面可达 |

> ⚠️ **对 lead 原始清单的两处校正**（详见 §8 U2）：
> - `per`（`sqlgen.go:322-328`；lead 记的 `249-255` 应为 `322-328`）**不是** temporal 门控 —— 它是 **reference 字段**上的子查询缺乏（`validate.go:490-491` 要求 `per` 是 reference）。
> - `compare`（`sqlgen.go:329-333`；lead 记的 `261-267` 应为 `329-333`）**不是** temporal 门控 —— 缺的是「窗口二绑定」；锚可为 `created_at`。
> 二者属 **S7a-2** 的**独立**缺口，解禁 temporal **不会**自动解除。

---

## 5. Q4 — 🔴 v1 等价性（最重要，单独醒目）

### 5.1 结论

> 🔴 **v1（父项目 / 底座）不支持声明日期字段。**
> 因此，**引入 temporal 相对 v1 是「新增能力」，不是「补齐既有能力」，按项目纪律 MUST 先立 RFC。**
>
> ⚠️ 但**被整合的 sc-mini 支持** date/datetime ⇒ 从「对齐 sc-mini 的分析轨能力」角度，这是**补齐 sc-mini 的能力**，不是凭空发明。**两个判断并存，不矛盾**，但**决定代价与流程的是 v1 那一面**。

### 5.2 「v1 = 父项目」的定性证据

- `docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md:1100`：`| SQLite SQL | **unsupported（当前轮）**——**父项目 v1** 只承诺 MySQL | S7c |` ⇒ **v1 ≡ 父项目**。
- `ADR-0001:1051-1058`（D-mig-3「v1 等价」的范围）逐项列举：生命周期独立 transition 路由、直接更新状态的拒绝规则、分页 envelope、CEL、关系、权限、`decimal/money/quantity/address` 的存储与响应契约。**清单中无 date/datetime**。
- `docs/planning/integrate-sc-mini/00-decisions.md:224`（§12 第 3 条）同义复述；`:215`「T12a 验证机制与 **v1 既有能力**等价」。

### 5.3 v1 不支持 date 的两条独立证据

| 手段 | 命令 | 输出 | 位置 |
|------|------|------|------|
| ① 运行时闭集 | `/usr/bin/grep -n -A14 "allowedFieldTypes = map" /Users/edo/Projects/software-compiler/internal/bir/validate.go` | 只见 `string/enum/reference/integer/boolean/principal/decimal/money/quantity/address`，**无 date/datetime** | 父 `internal/bir/validate.go:15-27` |
| ② 规范正文 | `/usr/bin/grep -n -E "date|datetime" /Users/edo/Projects/software-compiler/spec/02-kernel.md` | 唯一命中第 85 行 ``| `date` / `datetime` | — | **Unspecified**（0.4 候选） |`` | 父 `spec/02-kernel.md:85` |

**佐证（baseline 无日期列）**：`/usr/bin/grep -rn -E '\\\$table->date|->date\(|dateTime' baselines/` **零命中**；baseline 迁移只含 Laravel 默认 `$table->timestamps()` / `$table->timestamp(...)`（如 `baselines/led-erp-handwritten/database/migrations/0001_01_01_000000_create_users_table.php:18,27`）。⇒ v1 的手写基线里没有「声明出来的」date 列。
（**注意**：本仓 `baselines/` 只有 `led-erp-handwritten` 一份，与父项目同名同构；这是「v1 不含 date」的**佐证**，不是唯一判据。）

### 5.4 反证面：sc-mini（整合源）**确实**支持 date/datetime

- `/Users/edo/Projects/sc-mini/internal/bir/field_types.go:12-17`（注释）：**「Deviation from the source project, deliberate and documented (RFC-0002 §5): `date` and `datetime` are first-class here. The source project's Kernel has no temporal type …」**
- 同文件 `:41-42`：`"date"`/`"datetime"` 为 first-class（`Temporal: true`）；`:123-124`：系统字段 `created_at/updated_at` 类型即 `datetime`。
- 语料实证：`/Users/edo/Projects/sc-mini/examples/mini-crm/business.ir.yaml:157,189`（`visited_on`/`follow_up_on`，`type: date`）；`examples/agent-analytics/business.ir.yaml:96,148`；`examples/layout-showcase/business.ir.yaml:87`。
- sc-mini 的 sqlite 存储映射：`/Users/edo/Projects/sc-mini/templates/sql/target.yaml:37-38`（`date: TEXT`、`datetime: TEXT`），`:44-49` 有完整 `buckets` 与 `date_diff_days`（v2 **未移植**）。

### 5.5 逃生门（与 owner 前提的显式对账）

task 给的前提是「若 v1 支持而 v2 不支持 ⇒ 回归；若 v1 也不支持 ⇒ 新增」。**实测结论：v1（父项目）不支持 ⇒ 属「新增能力」分支 ⇒ 走 RFC。**
⚠️ 但请注意：**这不等于「sc-mini 也没支持」**。sc-mini 支持 date，且 sc-mini 的分析轨（compare/link/bucket/date_field）**大多锚在日期字段上**（PROGRESS §28.5）。所以本批的真实定位是：
- **流程上**：新增 Kernel 概念 ⇒ 走 RFC（§2.2 三条依据）；
- **动机上**：补齐 sc-mini 分析轨的**总前置**，不是无源之需。
**两句话都要写进 RFC 的 Motivation，否则会被误判为「凭空扩 Kernel」。**

---

## 6. Q5 — 决策点清单（给 owner 拍板）

| # | 决策点 | 可选项 | 代价 / 影响 |
|---|--------|--------|-------------|
| **D1** | 要 `date` 还是同时要 `datetime`？ | (a) 只要 `date`；(b) 只要 `datetime`；(c) 两者都要 | (c) 最完整但要求前端 2 套控件 + SQL 2 套映射。(b) 单独用可覆盖「窗口锚」场景但缺「业务日期」；(a) 缺「含时刻」。**sc-mini 两者都有一等支持**，若只做其一会偏离整合源 |
| **D2** | 时区语义 | (a) 一律 UTC（沿用 S3b/T2 UTC 裁决）；(b) date 无时区、datetime 带时区 | 本仓已有 UTC 裁决：`internal/lower/reporting.go:108-110`「Which timezone the anchor evaluates in … is the serving target's contract (the S3b/T2 UTC ruling)；the IR records only the arithmetic」。**建议沿此判据**：IR 只记算术，时区归 target |
| **D3** | `date` 的物理列语义（区分 date 与 datetime 的关键） | (a) date = 纯日期（无时刻）；(b) date = datetime 的别名 | 若 (b) 则两者可合并为一个类型，工作量减半；但丢失「纯日期」语义（bucket/相等比较会带时刻） |
| **D4** | 各 dialect 物理类型 | MySQL：`DATE` vs `DATETIME` vs `TIMESTAMP`；SQLite：`TEXT`（无原生日期类型） | **sqlite 先例已定 = TEXT**（`templates/gin.v2/target.v2.yaml:63-65,81`；sc-mini `templates/sql/target.yaml:37-38`）。MySQL 需新定：`DATE`/`DATETIME`；`TIMESTAMP` 有 2038 上限，一般不用。**三 backend target 都要改** |
| **D5** | 是否允许 `required` 与默认值？ | (a) 允许（同 string）；(b) 禁止 | 现 `internal/lower/endpoint.go:302-318` 的约束集对 date 会落 default→string；required 语义现由 `f.Required` 统一处理（`internal/bir/field_types.go` 参数校验分支已允许 required 走到行为层）。**默认值**：`EffectiveDefault` 类逻辑（sc-mini `field_types.go:91-106`）对 date 无零值 ⇒ 需明确定义 |
| **D6** | 与托管 `created_at`/`updated_at` 的关系 | (a) 保持两者为独立「系统时间戳」（不改）；(b) 把系统时间戳改声明为 `datetime` 字段 | (b) 会**改现有语义/golden**（现 `created_at` 是 tir 类型 `timestamp`，见 `internal/pass/lower.go:356-357`）⇒ 高风险。(a) 更稳：新增类型与系统时间戳**并存**，`systemDateColumns`（`internal/lower/reporting.go:22`）与 `systemDateFields`（`internal/pattern/reporting.go:125`）继续作为「隐式锚」 |
| **D7** | `bucket` 粒度是否同时解禁？ | (a) 同时解禁 day/week/month/quarter/year；(b) 先只解 day/month/year；(c) 不解禁 | bucket 的 **lowering 与 SQL 词汇已全部就绪**（`internal/lower/reporting.go:247-255`；`templates/gin.v2/target.v2.yaml:141-156` 双臂）。解禁的**边际成本≈0**，建议 (a)。但 `quarter` 的表达式较复杂，可作 (b) 的降级理由 |
| **D8** | 版本号落点 | `0.5`（新 MINOR）vs 复用 `0.4` | `0.4` 已被 RFC-0017（units/currencies）占用 ⇒ **只能新号**。`spec/08` §2.1：MINOR = 向后兼容的功能增加 ⇒ `0.5` |
| **D9** | 是否同时移植 sc-mini 的 `date_diff_days`（duration）与 `link_days`？ | (a) 本批一并；(b) 留 S7a-2 单批 | (a) 会让本批膨胀（新增 target 词汇 + lowering + 语料）。(b) 更契合「一次一个闭集」的纪律。**建议 (b)**：temporal 字段类型与「date 算术词汇」拆批 |

---

## 7. 建议的批次切分

> 原则：**先 RFC 后实现**（§2.3）；**先 BIR 后下层**；对**独立 target / 独立前端**可并行。

| 批次 | 内容 | 依赖 | 可并行？ | **可验证判据** |
|------|------|------|---------|----------------|
| **T-A** | **立 RFC**（建议 `RFC-0023-bir-temporal-types.md`），改 `spec/02-kernel.md` §2.4 + `appendix-b` G14 + `spec/level-2-profile.md`（其 §1 已把 date/datetime 列 0.4 候选，见 `RFC-0015:104`），从 Unspecified 改 Specified | 无 | — | RFC `accepted`；`spec` 正文与 `schemas` 不领先（`spec/08` §3.2） |
| **T-B** | BIR 层：`allowedFieldTypes` + schema 枚举 + 版本门控 + 参数校验 + `schema_consistency_test` | T-A | — | `go test ./internal/bir/...` 绿；`TestSchemaContractMatchesRuntimeEnforcer` 绿；正例 `type: date` 通过、负例（旧版本用 date）报 `PROC-001` |
| **T-C** | lowering 类型贯通：`internal/pass/lower.go`（列/resource 类型）+ `internal/lower/endpoint.go`（约束）+ `internal/render/pipeline/crud_backend_vm.go`（migration arm） | T-B | 与 T-D 并行 | `go test ./internal/lower/... ./internal/pass/...` 绿；date 列不再落 `default→string`；`TestBackendSchemaColumnTypesHaveMigrationArm` 绿 |
| **T-D1** | backend target 词汇：laravel.v2 / laravel-cap.v2 / gin.v2 的 `storage.column_types`（+ 若解禁 bucket 则复核 `buckets`/`key_cast`） | T-B | 与 T-C、T-E 并行 | 三 target 各含 date/datetime 臂；`unsupported` 不再触发；分析轨 `scc analytics` 出 SQL |
| **T-D2** | 前端 target：vue.v2 / vue-cap.v2 的 `fields/date/`（widgets/field_init/field_setup/field_mount 四件套）+ registry 4×2 处 | T-B | 与 T-C、T-E 并行 | 两 registry 含 date/datetime 键；渲染无「missing fragment」错；`go test ./internal/render/...` 绿 |
| **T-E** | analytics 轨解禁验证：`date_field`/`bucket` 的语料 + `PRES-039/044/045` 可达案例 | T-B（+ 若含 link 则 T-F） | 依赖 T-D1 | `conformance/extensions/analytics.x6` 新增可达案例通过；更新 `analysis.yaml:7-10`/`business.ir.yaml:20-25`/`manifest.yaml:20-29` 的自注 |
| **T-F** | （**建议另批**）date 算术词汇：`date_diff_days`（duration）+ `link_days` lowering（+ compare 孪生） | T-E | — | `internal/analytics/sqlgen.go:322-340` 的 refuse 分支被替换为真 lowering；新 golden |

**必须串行**：T-A → T-B（RFC 未定则不得动 `allowedFieldTypes`）。
**可并行**：T-C / T-D1 / T-D2 之间无相互依赖（均只依赖 T-B）；但 T-D1 与 T-E 有依赖。

**建议先做的最小闭环（若 owner 要求快速见效）**：仅 `date` + 仅 `bucket` 解禁 + 仅 gin.v2（SQLite）——因为 sqlite 侧 `TEXT` 先例现成、bucket 词汇现成、`internal/lower/reporting.go:247-255` 已就绪，**边际改动最小**。

---

## 8. 未完成 / 不确定项

| # | 项 | 说明 |
|---|----|------|
| **U1** | MySQL 侧 `DATE` vs `DATETIME` 的**行为实测** | 本批为静态阅读，未起 MySQL 容器实测（lead 在 ADR-0001:1394 亦记录 OrbStack 资源限制下 `mysql:8.0` 启动失败）⇒ MySQL 物理类型结论是**推断** |
| **U2** | lead 初始清单把 `per`/`compare` 归为「因 temporal 不可达」 | **实测不符**：`per` 是 reference 子查询缺口（`validate.go:490-491`），`compare` 是窗口二绑定缺口；二者属 **S7a-2**，解禁 temporal **不会**自动解除。已如实登记，未弥合 |
| **U3** | lead 给出的 `sqlgen.go:249-255 / 261-267` 行号 | **与现状不符**（该处现为 `safeQueryID` 与 `GenerateSQL`）。`per`/`compare`/`link` 的 refuse 实为 `sqlgen.go:322-328 / 329-333 / 334-340`。**已定位原因**：`git status` 显示 `internal/analytics/sqlgen.go`、`internal/analytics/compile.go`、`internal/analytics/sqlgen_test.go` 及 `conformance/extensions/analytics.x6/expected/sql/*.sql` 为**未提交修改**（应由并行 teammate `r26-fix-col` 造成）⇒ lead 的行号是**改动前**的快照，本批读到的是**改动后**的状态。**本批未触碰这些文件**（只读） |
| **U4** | `date` 是否应为「无时刻纯日期」 | 未找到 v2 侧的判定依据；sc-mini 把 date 与 datetime 分设两类型（`sc-mini/internal/bir/field_types.go:41-42`）⇒ 倾向两者分设，属 D3 决策 |
| **U5** | CEL 侧 date 比较语义 | 静态阅读显示 date 会走 `expressionType` 的 default→`TypeString`（`internal/pass/expand.go:149-158`），即**字符串比较**；未做端到端 CEL golden 验证 |
| **U6** | `RFC-0015 §9` 的「v1 边界」表述 | 其「不含 date/datetime」是 **0.3 那批的决定**（第 183 行），非永久排除；本批未追其后续是否已被其它 RFC 覆盖（未找到覆盖证据） |

---

## 9. 关键命令与输出（内嵌，勿只留 /tmp）

### 9.1 Q1 — RFC 流程与会话依据

```bash
$ /usr/bin/grep -n -E "date|datetime" /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/spec/02-kernel.md
85:| `date` / `datetime` | — | **Unspecified**（0.4 候选） |
86:| `percent` | — | **Unspecified**（0.4 候选） |
87:| `journal` | — | **Unspecified** — Evidence: SN-02（0.4 候选） |
```
```bash
$ /usr/bin/grep -n -E "Q15|立 RFC|RFC 流程" \
    /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md
1315:**后果**：本裁决引入**已 accepted 规范未定义的语义**。落地前必须先立 RFC 修订
1416:**必须先立 RFC** 修订 RFC-0015 与 `02-kernel.md` §2.4，再进 S3a。
1135:| 6 | `docs/rfcs/RFC-0015` 字段类型系统 | ... | **需出修订**（RFC-0015 已 `accepted`，改它需走 RFC 流程） | S4 RFC |
```
`spec/08 §4.1`（第 69–78 行）节选：
```
1. Kernel 新概念（02-kernel）；
...
6. [appendix-b-open-decisions.md](appendix-b-open-decisions.md) 中登记的任何开放决策。
```
`spec/appendix-b-open-decisions.md:32`：
```
| **G14** | 时态数据模型 | single (WD, 域公理) | Kernel 标记 vs temporal Pattern vs 域限制 | 02-kernel / 01-scope | pending | P1 (域相关) |
```

### 9.2 Q2 — 影响面锚点

```bash
$ /usr/bin/grep -n -E "column_types|timestamp|date" \
    /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/templates/gin.v2/target.v2.yaml | head
73:  column_types:
74:    id: INTEGER
...
81:    timestamp: TEXT
82:    decimal: INTEGER
...
141:  buckets:
```
```bash
$ /usr/bin/grep -n -E "^  (date|datetime|string|address):" templates/vue.v2/overlays/registry.yaml
（无输出 —— 前端控件表无 date/datetime）
```
```bash
$ ls templates/vue.v2/overlays/fields
address  boolean  decimal  enum  integer  money  quantity  reference  string
（无 date/datetime 目录）
```

### 9.3 Q4 — v1 不支持 date（双手段）

```bash
# 手段 1：运行时闭集
$ /usr/bin/grep -n -A14 "allowedFieldTypes = map" /Users/edo/Projects/software-compiler/internal/bir/validate.go
15:var allowedFieldTypes = map[string]bool{
16:	"string":    true,
...
24:	"quantity": true,
25:	"address":  true,
26:}          # ← 无 date/datetime

# 手段 2：规范正文
$ /usr/bin/grep -n -E "date|datetime" /Users/edo/Projects/software-compiler/spec/02-kernel.md
85:| `date` / `datetime` | — | **Unspecified**（0.4 候选） |
```
```bash
# 佐证：baseline 无声明型日期列
$ /usr/bin/grep -rn -E '\$table->date|->date\(|dateTime' \
    /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/baselines
（零命中）
```
```bash
# 反证面：sc-mini 支持 date
$ /usr/bin/grep -n -E "\"date\"|\"datetime\"" /Users/edo/Projects/sc-mini/internal/bir/field_types.go
41:	"date":      {Name: "date", JSON: "string", Temporal: true, Orderable: true, Widget: "date"},
42:	"datetime":  {Name: "datetime", JSON: "string", Temporal: true, Orderable: true, Widget: "datetime"},
$ /usr/bin/grep -rn --include='*.yaml' -E "type: *(date|datetime)" /Users/edo/Projects/sc-mini/examples
examples/mini-crm/business.ir.yaml:157:        type: date
examples/mini-crm/business.ir.yaml:189:        type: date
examples/agent-analytics/business.ir.yaml:96:        type: date
examples/agent-analytics/business.ir.yaml:148:        type: date
examples/layout-showcase/business.ir.yaml:87:        type: date
```

### 9.4 Q2⑨ / C2 — 现有 golden 不被破坏的佐证

```bash
$ /usr/bin/grep -rn -E "unsupported field type" \
    /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/conformance
conformance/level-1/negative/unsupported-field-type/expected/diagnostics.json:2:
  {"code": "KERN-009", ..., "message": "unsupported field type \"float\"", ...}
# ⇒ 唯一「类型不支持」负例断言的是 float，与 date/datetime 无关
```

### 9.5 不可达代码锚点

```bash
$ /usr/bin/grep -rn -E "temporalFieldTypes|systemDateFields" internal/pattern/*.go
internal/pattern/reporting.go:115:var temporalFieldTypes = map[string]bool{"date": true, "datetime": true}
internal/pattern/reporting.go:125:var systemDateFields = map[string]bool{"created_at": true, "updated_at": true}
internal/pattern/reporting.go:373:  if !temporalFieldTypes[af.Type] { ... }
internal/pattern/reporting.go:487:  if !temporalFieldTypes[f.Type] { ... }
internal/pattern/importexport.go:157:  if !temporalFieldTypes[hostFieldType(host, r.Field)] && !systemDateFields[r.Field] {
```
```bash
$ /usr/bin/grep -n -E "return nil, nil, fmt.Errorf" internal/analytics/sqlgen.go
322-328  # per  → refuse
329-333  # compare → refuse
334-340  # require.link → refuse
```

---

## 附：本报告的证据边界声明（结论强度）

- 本批为**静态阅读 + 定向检索**，未编译、未跑测试、未起数据库。凡涉及**运行时行为/跨引擎一致性**的结论，强度上限为「**倾向/推断**」。
- 所有「全仓唯一」「无 X」类断言均给出两条独立手段（见 §5.3、§9.3、§9.4）；**未采到 ≠ 不存在** 的告警已内建。
- 未执行 `git add` / `git commit`；未用 Edit 改写任何既有 markdown；本报告为**唯一新增文件**。
