# R27b — RFC-0023（BIR 时态类型 `date`/`datetime`）起草报告

| 项 | 值 |
|---|---|
| **任务** | 起草 `docs/rfcs/RFC-0023-bir-temporal-types.md`（Status = `draft`）＋ 更新 `docs/rfcs/README.md` 索引一行 |
| **批次** | `R27b` |
| **日期** | 2026-10-13 |
| **分支 / worktree** | `integrate/sc-mini` @ `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` |
| **证据来源** | `docs/planning/integrate-sc-mini/reports/R27-temporal-scope.md`（**已全文实读**） |
| **只读参照** | `/Users/edo/Projects/sc-mini`（被整合项目） |
| **性质** | **纯文档任务**。未改 `spec/**`、`schemas/**`、`internal/**`、`templates/**`、`conformance/**`、`cmd/**` 的任何文件；未实现任何代码 |
| **RFC 状态** | **`draft`**（起草，未 accepted） |

---

## 1. 交付物（3 个文件，均在允许文件域内）

| 文件 | 动作 | 说明 |
|---|---|---|
| `docs/rfcs/RFC-0023-bir-temporal-types.md` | **新增** | RFC 正文；含 `spec/08` §4.2 ＋ §6 要求的全部章节 |
| `docs/rfcs/README.md` | **改 1 行** | Index 表在 RFC-0017 行后新增 RFC-0023 行（`git diff` 实测：`1 file changed, 1 insertion(+)`） |
| `docs/planning/integrate-sc-mini/reports/R27b-RFC-0023-draft.md` | **新增** | 本报告 |

**未触碰**（已在 §7 复核）：`spec/**`、`schemas/**`、`internal/**`、`templates/**`、`conformance/**`、`cmd/**`；
未编辑 RFC-0015 或任何既有 RFC；未 `git add`/`commit`/`checkout`/`stash`。

---

## 2. 决策点总表（ruling 或 proposal ＋ 锚点）

**✅ DECIDED = 照 owner 裁决编码为规范后果；🟡 PROPOSED = 本文给建议，待 owner 批准。**

| # | 决策点 | R27b 结论 | 标记 | 锚点（本 worktree **实读**） |
|---|---|---|---|---|
| D1 | 要 date 还是同时要 datetime | 两者都要 | ✅ | `SC/internal/bir/field_types.go:41-42` |
| D2 | 时区语义 | 沿用既有裁决：IR 只记算术，时区归 target | 🟡 | `internal/lower/reporting.go:108-110` |
| D3 | date 物理列语义 | **date = 纯日期（无时刻）**（由 D1 **派生**，见 §2.1） | ✅（派生） | `SC/internal/bir/field_types.go:41-42` |
| D4 | 各 dialect 物理类型 | SQLite = `TEXT`（有先例 ＋ **R27c 实测**）；MySQL `date`→`DATE`、`datetime`→`DATETIME`（**已实测**）；**＋ §6.7 两条实测驱动要求**（存储格式闭集、半开区间比较） | 🟡 | `templates/gin.v2/target.v2.yaml:63-65`、`:81`；`SC/templates/sql/target.yaml:37-38`；layout `internal/analytics/window.go:122-123`；实测 [R27c](R27c-temporal-runtime-evidence.md) E1/E2/E3 |
| D5 | 是否允许 required / 默认值 | required 允许；默认 = NULL，**MUST NOT** 自动填充 | 🟡 | `internal/pass/lower.go:332`（`Nullable: !f.Required`，类型无关） |
| D6 | 与托管 created_at/updated_at 关系 | **并存（选项 a）** | 🟡 | `internal/lower/reporting.go:22`、`internal/pattern/reporting.go:125`；反例高危：`internal/pass/lower.go:356-357` |
| D7 | bucket 粒度是否同批解禁 | **同批解禁 5 粒度** | ✅ | `internal/lower/reporting.go:247-255`；`internal/pattern/reporting.go:121`；`templates/gin.v2/target.v2.yaml:141-156` |
| D8 | 版本号落点 | `0.5` | 🟡 | `internal/bir/validate.go:41-46`（0.4 已被 RFC-0017 占用）；`spec/08` §2.1 |
| D9 | duration/link_days 是否同批 | **全部推迟**；`per`/`compare` **非** temporal 工作 | ✅ | `internal/analytics/sqlgen.go:322-340`；`per` 要求 reference：`internal/analytics/validate.go:490-491` |

### 2.1 D3 的派生（**显式论证，已写入 RFC §11.1**）

因为 D1 决定**同时**引入两类型，D3 只能取「date = 纯日期」：
若 date 只是 datetime 的别名，则两类型语义相同 ⇒ 引入两个是冗余 ⇒ **与 D1 自相矛盾**。
代价已登记：两套前端控件 + 两套 SQL 映射，不能靠别名缩一半工作量。

### 2.2 D9 的**事实更正**（已写入 RFC §10.6）

`per` / `compare` **不是 temporal 门控**（由 R27 §8 U2 首登；本文承接为规范后果）：
- `per` = **reference 字段**上的子查询缺口（`internal/analytics/validate.go:490-491` 要求 `per` 是 reference）；
- `compare` = **窗口二绑定**缺口，锚可为 `created_at`；
- 二者与 `link_days`（缺 `date_diff` 词汇）同属**独立的 S7a-2 缺口**，解禁 temporal **不会**自动解除。

### 2.3 覆盖范围（DECIDED）

首个交付闭环覆盖**全部 5 个 target**：3 后端（`laravel.v2`/`laravel-cap.v2`/`gin.v2`）＋ 2 前端（`vue.v2`/`vue-cap.v2`）。
三后端 `storage.column_types` 现状均无 date/datetime 臂，已实读：
`templates/laravel.v2/target.v2.yaml:56-66`、`templates/laravel-cap.v2/target.v2.yaml:63-73`、`templates/gin.v2/target.v2.yaml:73-85`。

---

## 3. Spec before/after（供实现批次逐字应用）

RFC §6 含**四处** verbatim before/after，全部经实读现状文本：

| RFC 小节 | 目标位置 | 变更 |
|---|---|---|
| §6.1 | `spec/02-kernel.md:85` | 类型表行：Unspecified → **Specified**（0.5.0 + RFC-0023） |
| §6.2 | `spec/appendix-b-open-decisions.md:32` | G14 登记行：候选去向收窄为「字段类型部分已收口」，RFC 列 → RFC-0023 draft（部分） |
| §6.3 | `spec/appendix-b-open-decisions.md:149-163` | §5 正文：追加「部分裁决」段，明示 G14 **本体仍 pending** |
| §6.4 | `spec/level-2-profile.md:17-24` | §1 排除清单：移除 `date`/`datetime`，补「since 0.5.0」句 |

**关键立场（已写入 RFC 头部）：本文只提议文本，不动 `spec/**`。**
依仓库流程（`draft` → `accept` 无 spec/schema → `implementation` 一起动 spec 正文 + schemas + 报告），
这些文本在 RFC `accepted` **之后**才落 `spec/`。

`spec/02-kernel.md:68` 的 grammar（`FieldType ::= string | enum | reference | localized_string | ...`）
**无需改**——它用省略号，未逐类型枚举（decimal/money 也未列入）。

---

## 4. ⚠️ 本文的新发现（R27 未点明）：**版本门控陷阱**

**R27 §3 行①** 说类型参数校验「现会把 date 落到非 composite ⇒ 拒绝附带参数分支，**行为已基本正确**」。
该判断对**参数拒绝**那一半成立，但**漏掉另一半**：

- `internal/bir/field_types.go:258-274`：`validateFieldTypeParams` **先**判 `if !compositeFieldTypes[f.Type] { ...; return }`。
  date/datetime **不是** composite ⇒ 进**早退分支**（只查 `currency`/`unit`/`scale`），
  **永不执行** `:275` 的版本检查。
- `internal/bir/validate.go:187-191` 的旧门控**只在 `doc.Version == "0.1"`** 生效，且消息硬编码「requires version 0.2」。

**后果：** 实现批次若**只**把 `date`/`datetime` 加进 `allowedFieldTypes`（`:14-26`）而不加新门控，
则 `0.2`/`0.3`/`0.4` 文档**也能声明** `type: date`——**新类型不会被版本门控拦住**。

**要求（已写入 RFC §6.6 与 §9 T2）：** 新增门控——声明 date/datetime 的文档版本 MUST ≥ 0.5，否则 `PROC-001`
（复用码位，不新增码；与 RFC-0015 `TestFieldTypeSystemVersionGate` 同型）。

> 这是**增补**，不是与 R27 矛盾。R27 说「约定须与版本号一致」方向正确，但未指出既有门控**结构上漏过**非 composite 类型。

### 4.1 并入 R27c 的运行时实测（D4 / RFC §6.7）

起草期间，并行 teammate `r27c-runtime-evidence` 完成了运行时实测并交付
`docs/planning/integrate-sc-mini/reports/R27c-temporal-runtime-evidence.md`（SQLite 3.50.4 / MySQL 8.0.46 / PHP 8.4.26）。
其两条结论**直接改写**了 RFC 对 D4 的表述，已并入：

1. **「字典序 = 时间序」是有条件成立，不是无条件。** 反例：带时区偏移的 ISO 串（`+08:00` = 01:00Z 会排到 `02:00Z` 之后）；`date` 形操作数与 `datetime` 形操作数比较时，闭区间/相等比较（`<=` / `=` / `BETWEEN`）会**静默漏掉当日带时刻的行**，半开区间 `[d, d+1day)` 才正确。该**引擎层**行为在 **SQLite / MySQL / PHP 三引擎形态一致**。
   ⇒ 已写入 RFC **§6.7** 的两条 MUST 要求：**存储格式闭集**（只收 `2006-01-02[ 15:04:05]`，拒带偏移变体）与**比较一律半开区间**。
   ⚠️ **证据边界（经 r27c 提醒后已加固）**：R27c 实测的是「**若**异形串进入列 / **若**发生混合形状比较，引擎上会破序或漏行」；
   「编译器/Target 当前是否**产生**这类输入或比较形状」**未被测量**（R27c「仍未测」第 1 项）。
   故 RFC §6.7 的两条 MUST 均标注为**防御性规范约束（prevent）**，而非「对既有 bug 的修复」——
   已按 r27c 的措辞落实（§6.7 逐条写了证据边界 + 结尾「诚实交代」段）。
   > 说明：本 RFC 原稿**并未**引用那句「lexicographic」注释作无条件保证（只把 `timestamp: TEXT` 当作 `TEXT` 先例的锚），
   > 故 R27c 是**加固**而非推翻本稿；但 R27 §3 行⑤「date 可同法」的推理确实需要这一附加条件，现已补齐。
2. **MySQL 严格模式不把「DATETIME 值 → DATE 列」升级为错误**：只出 **Note 1292** 并**静默截断**（行仍插入；strict 只升级 Warning）。
   ⇒ 规范措辞 **MUST NOT** 写成「严格模式拒绝」，只能写「静默截断」。已写入 RFC §6.7 末段、§9 T11、§11 D4。
   同时实测证实：`DATETIME` 无 2038 上限；`TIMESTAMP` 上界 `2038-01-19 03:14:07`。

**核对**：R27c 引 `internal/analytics/window.go:122-123`（layout 常量）—— 我**独立复读** `window.go:117-124`
确认 `LayoutDate = "2006-01-02"`、`LayoutDateTime = "2006-01-02 15:04:05"` ✓（`paramLayout` 在 `:128-133`，仅 datetime 加宽）。

---

## 5. R27-temporal-scope.md 的核对结果（如实登记）

**结论：未发现 R27 的事实性错误。** 本次对 R27 的关键锚点做了**独立复读**，均成立：

| R27 断言 | 独立复核 | 结果 |
|---|---|---|
| `validate.go:14-26` 无 date/datetime | 实读 `:14-26` | ✅ |
| `spec/02-kernel.md:85` Unspecified | 实读 | ✅ |
| `internal/lower/reporting.go:108-110`（S3b/T2 UTC 裁决） | 实读 | ✅ |
| `internal/lower/reporting.go:22` / `internal/pattern/reporting.go:125` | 实读 | ✅ |
| `internal/pass/lower.go:356-357`（created_at → tir `timestamp`） | 实读 | ✅ |
| `templates/gin.v2/target.v2.yaml:63-65,81` / `:141-156` | 实读 | ✅ |
| `internal/pattern/reporting.go:115`（temporalFieldTypes） | 实读 | ✅ |
| `internal/analytics/snapshot.go:79-81`（IsTemporal） | 实读 | ✅ |
| `closedset_v2_test.go` 只注册 `v2.validation_constraint_kind` / `v2.relation_strength` | 实读 `:190,:228` | ✅ |
| `unsupported-field-type` 负例断言 `float` | 实读 `.../diagnostics.json:2` | ✅ |
| `SC/internal/bir/field_types.go:41-42` 首类时态 | 实读 | ✅ |
| sc-mini `examples/` 5 处 `type: date` | 本次**实跑** `grep … \| wc -l` = 5（3 文件） | ✅ |
| sc-mini `SC/templates/sql/target.yaml:37-38`（`date: TEXT`） | 实读 `:37-38` | ✅ |
| 本仓 `conformance/`+`examples/` 中 0 处 date 声明 | 本次实跑 `grep -rln …`（exit 1，无命中） | ✅ |

**唯一「欠说明」**：§4 的版本门控陷阱（R27 未点明，已由本文补）。
**一处 lead 前提的微小 off-by-one**：lead 任务书写 `internal/bir/validate.go:14-27`；实测 map 为 `:14-26`（闭 `}` 在第 26 行）。
R27 写的 `14-26` 是对的。

> 说明：R27 §6 D1–D9 的编号与本文一致；本文在此之上只做了「编码为 DECIDED / PROPOSED」的分流与 §4 的增补。
> **R27 无事实性错误**；唯一被**修正**的是 R27 §3 行⑤把「字典序=时间序」外推为「date 可同法」的**无条件**推理——
> 该外推已被 **R27c 实测**限定为「单列 + 单一 layout + 半开区间」下成立（§4.1，已并入 RFC §6.7）。

---

## 6. 未做事项 / 阻塞项

### 6.1 明确**未做**（整个实现侧）

- 未改 `spec/**` 正文（只在 RFC §6 内**提议**文本）、未改 `schemas/**`。
- 未改 `internal/bir/validate.go`（`allowedFieldTypes`）、`internal/bir/field_types.go`（版本门控）。
- 未改 `internal/pass/lower.go`、`internal/lower/endpoint.go`、`internal/render/pipeline/crud_backend_vm.go`。
- 未改任何 target：`templates/{laravel.v2,laravel-cap.v2,gin.v2}/target.v2.yaml` 的 `column_types`；
  `templates/{vue.v2,vue-cap.v2}/overlays/registry.yaml` 的 4 表；未新增 `fields/date/*` 片段。
- 未新增/修改任何 conformance 语料或 golden；未注册 field-type 闭集覆盖。
- 未实现 `duration`（`date_diff_days`）/ `link_days` / `per` / `compare`（D9 全部推迟）。
- 本任务**未自行**跑数据库（MySQL/SQLite/PHP 的运行时结论全部来自并行 teammate 的 **R27c** 报告，已按 §4.1 并入）。

### 6.2 现**阻塞在 owner 接受**的事项

| 阻塞项 | 说明 |
|---|---|
| RFC-0023 进入 `review` / `accepted` | 之后才会落 `spec/**` 与 `schemas/**`（implementation 批次一起动） |
| **D2 / D4 / D5 / D6 / D8** 五处 🟡 提案的批准 | 未批准前，其规范文本不应定稿 |
| §6.6 的版本门控形态 | 需 owner 确认「复用 `PROC-001`＋新门控」而非新增诊断码 |
| §6.7 的两条 MUST 要求（存储格式闭集 / 半开区间比较） | 随 D4；其中「拒绝带偏移 ISO 串」的**消费者落点**（BIR 校验 vs target 校验）需 owner/实现批次定 |
| U2（CEL 比较语义） | 未测；与 RFC-0022 §5.5 Q2 同域 |

> **已解除的阻塞**：~~MySQL 物理类型依赖并行实测~~ —— R27c 已完成（§4.1）。

---

## 7. 纪律自查

| 检查 | 结果 |
|---|---|
| 文件域（仅 3 个文件） | ✅ RFC（新增）＋ README（1 行）＋ 本报告（新增） |
| `git` 破坏性操作 | ✅ 未 `add`/`commit`/`checkout`/`stash`；改动留在工作区 |
| 安装依赖 | ✅ 未安装任何东西 |
| 大 `.md` reflow | ✅ README 用 python `assert s.count(old)==1` 单行替换；`git diff` 实测 `1 insertion(+)`，无 reflow |
| 绝对量词 | ✅ RFC 未使用「all/must/necessarily/every」式未经证实的断言；「MUST」仅用于规范提议 |
| 每条 `file:line` 实读 | ✅ 全部在本文第 5 节所列的实读/实跑范围内 |
| 「缺口证据」vs「修复形态」分离 | ✅ §2.3（缺口）与 §6（提议文本）分开；before/after 明示为**提议** |
| 目录/文件名有消费者 | ✅ `docs/planning/integrate-sc-mini/reports/` 由 lead 读（既有 100+ 报告同目录）；文件名沿用 `R27-*` → `R27b-*` 序列 |
| 不 loop | ✅ 无未决循环；未决项登记为 §6.2 / RFC §12 |

**文件名说明：** 本目录既有 `RFC-0016-draft-report.md` / `RFC-0017-draft-report.md` 的命名模式；
本次按 lead 指定用 `R27b-RFC-0023-draft.md`（与 `R27-temporal-scope.md` 同序列）。二者并存，未改名任何既有文件。

---

## 8. 与 lead 前提的对账

| lead 前提 | 核对 |
|---|---|
| `internal/bir/validate.go:14-27` allowedFieldTypes 无 date | ✅（精确为 `:14-26`，off-by-one） |
| `spec/02-kernel.md:85` Unspecified | ✅ |
| `spec/appendix-b:32` G14 pending；正文 `:149-163` | ✅ |
| RFC-0015 §9（`:176-186`）记 v1 边界、§5（`:104`）记 level-2-profile 计划 | ✅ |
| sc-mini `field_types.go:41-42` 首类 | ✅ |
| `spec/08` §4.1/§4.2/§6 的要求 | ✅（RFC 已按此齐备章节） |
| README Index 停在 RFC-0017（0018–0022 缺行） | ✅ **确认**（各 RFC 文件存在但 Index 无行）；**已按要求只加 RFC-0023 一行，未回填 0018–0022** |
| D9 中 per/compare 的正确归因 | ✅ 已在 RFC §10.6 正确表述 |

**阻塞项汇总：** 见 §6.2。
