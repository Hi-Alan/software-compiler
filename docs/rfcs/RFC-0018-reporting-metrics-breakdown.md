# RFC-0018: Reporting Pattern 承载 Metrics、Ranges、Dimensions、Breakdowns（报表度量 · 窗口 · 分组）

| Field | Value |
|-------|-------|
| **Status** | `accepted`（owner 裁决 2026-10-05，[裁决记录](../planning/integrate-sc-mini/00-decision-rfc0018-0019-review-2026-10-05.md)）；裁决五按 owner 终裁修订：删自由 DSL 照旧，表达能力出口改用 CEL（见 §8.1） |
| **Created** | 2026-10-05 |
| **任务** | [S4-reporting-metrics-breakdown](../planning/integrate-sc-mini/tasks/S4-reporting-metrics-breakdown.md) 阶段 A |
| **Closes** | [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §5 D-met-1..4 / D-bd-1..3 的细化裁决；§14 Q5（跨实体同名 range） |
| **Spec impact** | [patterns/registry/reporting.yaml](../../patterns/registry/reporting.yaml)（proposal-draft 重写）；`internal/capir/types.go` ReportCapabilities；`internal/pattern/reporting.go`。**本文只提议，实施归阶段 B** |
| **Conformance** | Level 2；新增 PAT-RPT 族负例（T0）与守恒/补零/窗口偏移 T2 场景（见 §11） |
| **Reference** | [00-decisions.md](../planning/integrate-sc-mini/00-decisions.md) §2/§4/§5/§8；[code-mapping.md](../planning/integrate-sc-mini/code-mapping.md) §4.9；[S2a 报告](../planning/integrate-sc-mini/reports/S2a.md)；SC 只读参照：`internal/bir/types.go`、`validate_measure.go`、`agg_rule.go`、`via_chain.go`、`internal/pass/window_bounds_test.go`、`internal/render/pipeline/context_metrics.go`、`templates/gin/overlays/metrics.go.tmpl`、`templates/vue3/overlays/stats.ts.tmpl`、`examples/mini-crm/run.sh` step 6/6.5/7.5 |
| **编号说明** | RFC-0016/0017 已被占用，本 RFC 按 README 顺序取 **RFC-0018** |

> **停止点**：本 RFC 是 S4 阶段 A 的全部交付物。按任务文件要求，写完即停，等人审；获批前不写任何 Go 代码、模板或 golden。

> **范围边界（D-47 / D-22）**：本 RFC 的 reporting 能力本代仅覆盖**运营统计面**
> （`metrics` / `ranges` / `dimensions` / `breakdowns` 的闭集结构）。
> **交叉表（cross-tab）、财年（fiscal year）、层级（hierarchy）**不在本代符合性范围，
> 登记为 **Level 3 候选 / S7a**，非当前 Level Profile 的符合性要求。
> 本节不为这三类能力增加 MUST，也不把它们写入 `reporting.yaml` 的现行闭集。

---

## 1. Summary

把 sc-mini 已验证的度量层迁移到父项目的 `reporting` Pattern，四个子结构全部落地为**结构化闭集**，删除自由 DSL：

| 子结构 | 决定 |
|---|---|
| `metrics` | `{name, label, agg, field, date_field, unit, filter}`；agg 闭集 `count / count_distinct / sum / avg / median / min / max` |
| `ranges` | `{name, label, kind: calendar\|rolling, period: day\|week\|month\|year\|all, window_days, offset}`；跨宿主同名 range 必须逐字段一致，否则报诊断 |
| `dimensions` | `{name, label, field, via, bucket}`；via 深度 ≤4 且只允许 many-to-one；bucket 闭集 `day\|week\|month\|quarter\|year`；删除 `data_type` |
| `breakdowns` | `{name, label, metric, group_by}`；只引用同一宿主上的 metric 与 dimension；只有闭集维度补零 |

median 的**语义**进编译器闭集，**拼写**进 target 的 `storage` 词汇——判据是「换个 target 会不会变」。自由 DSL `expression` 删除（§7 有实测迁移清单）。诊断码全部走 S2a 的 `MET-* → PAT-RPT-*` 唯一映射，不另建编号体系。

**参照实现的正确性声明**：sc-mini 参考实现**不视为闭集全部正确**。S3-0 实测：sc-mini 合法 `median` metric 编译为 `COUNT(*)`（根因在 `SC/internal/render/pipeline/context_metrics.go:100-117` 的 `aggInner` `default` 分支）。因此本文对每一项语义独立给出验收依据，凡引用 sc-mini 行为处均注明「实证位置」，阶段 B 按语义逐操作验收，不做整体对照。

---

## 2. 现状（事实基础，逐条给出位置）

| # | 事实 | 位置 |
|---|---|---|
| 1 | `reporting` Pattern 是 `proposal-draft`，`evidence_strength: weak` | `patterns/registry/reporting.yaml:13-19` |
| 2 | `MetricCap.Expression` 是自由 DSL 字符串（`"SUM(line_item.quantity * line_unit_price)"`）；`entity_field` 是隐式 `SUM(field)` 捷径 | `internal/capir/types.go:271-275`；`internal/pattern/reporting.go:63-72` |
| 3 | `FilterCap.Expression` 是 HAVING 式自由 DSL | `internal/capir/types.go:284-289` |
| 4 | 父项目聚合函数集是**大写 SQL 词法** `{SUM, COUNT, AVG, MIN, MAX}`，从 DSL 字符串里提取再回验 | `internal/pattern/reporting.go:50-52, 74-82` |
| 5 | `Reporting` 在 CapIR 下游**零消费**：lower/render/templates 均不读 `caps.Reporting` | 实测 grep 全仓，仅 `pattern/merge.go:487` 合并冲突处引用 |
| 6 | 实测 WT 的 `examples/`、`conformance/` fixtures **零处**声明 reporting Pattern | grep `pattern: reporting` / `name: reporting` 仅命中 registry 自身 |
| 7 | sc-mini 的 metrics 是**应用级顶层段**，metric/dimension 各自声明 `entity`；父项目 reporting 是**按宿主实体**的 Pattern | SC `internal/bir/types.go:317-348` vs `internal/pattern/reporting.go:22-29` |
| 8 | sc-mini 合法 median metric 编译为 `COUNT(*)`（静默错答，无诊断） | SC `context_metrics.go:100-117`（`aggInner` default 分支）；S3-0 报告 §12 实测 |
| 9 | sc-mini 的方言拼写机制：`storage.date_functions` / `storage.buckets` 等已在 target 词汇中 | SC `internal/render/lang.go:34-46` |
| 10 | S3c 明文把 StatsShape 的数据来源留给 S4 | [S3c 任务](../planning/integrate-sc-mini/tasks/S3c-dp-l3-l4-crosscheck.md)「不做」第 1 条：*stats 和 breakdown 的 StatsShape 数据来源（S4 接通，本任务只保留类型）* |

事实 5+6 决定了**改写成本为零用户迁移**：没有任何样例、fixture 或下游代码消费现行 DSL 结构，重写是纯替换（迁移清单见 §7）。

---

## 3. 总体落点（引用既有裁决，不重新裁决）

**升级父项目 `reporting` Pattern，不在 BIR 里加 metrics 块**——这是 ADR-0001 §5 D-met-1 的既定决策，本文不再讨论。

推论（由事实 7 引出，贯穿 §4/§5/§6）：

- sc-mini 的 `metrics:` 是应用级段，metric/dimension 各带 `entity` 字段；父项目的承载点是**按宿主实体**的 Pattern 参数。迁移后 `Metric.Entity` / `Dimension.Entity` **由宿主承担，不再声明**。
- 一个 stat-bar 跨多个实体（如 mini-crm 的 `customer_count` 在 Customer、`visit_count` 在 Visit），意味着这些实体各自声明 reporting Pattern、各自携带同名 range——这正是 §5 跨宿主一致性诊断存在的原因。
- sc-mini metric 上的 `Label` 随行保留（呈现层标签，L4 透传给 `Cell.Label`）。

---

## 4. 裁决一：metrics 结构与 agg 闭集

### 4.1 决定

```yaml
reporting:
  metrics:
    - name: visit_count          # ^[a-z][a-z0-9_]*$，宿主内唯一
      label: 拜访次数
      agg: count                 # 闭集，见 §4.2
      field: customer            # count 不允许；其余必填（PAT-RPT-007/001）
      date_field: visited_on     # 缺省 created_at；必须是宿主上的 date|datetime 字段（PAT-RPT-008）
      unit: 人                   # 可选不透明标签，L4 Cell.unit 透传，无换算语义
      filter:                    # 度量口径；多条 AND
        - {field: level, op: equals, values: [vip]}
```

各字段的语义与校验全部沿用 sc-mini 实证（`SC/internal/bir/validate_measure.go:75-150`），按 S2a 映射落 `PAT-RPT-*` 码（§9）。

**`filter` 用闭集谓词**（D-expr 判据：filter 要同时编译进 SQL WHERE 与前端/守卫语义，属多语言投影）。操作子取 sc-mini 的 `MetricFilterOps` 子集（`SC/internal/bir/types.go:475-478`）：`equals / not_equals / one_of / is_empty / is_not_empty / is_true / is_false / greater_than / less_than`。`ref_is_sentinel` **有意排除**——它驱动表单 reveal 行为，度量静默跳过 sentinel 行会成为「什么算数」的第二定义。比较 op 保留类型门（`greater_than` 作用于 text/enum 被拒，`SC/examples/mini-crm/run.sh` step 7.5 实证）。

**`unit` 是结果呈现标签**：与 RFC-0017 的单位表无耦合——单位表管 quantity 字段的量纲与换算，metric 的 `unit` 只声明聚合结果的显示单位（如「人」「元」），编译器不做任何换算。聚合字段本身是 quantity 时，作者可显式声明一致的 unit；不一致不校验（YAGNI，登记为后续议题）。

### 4.2 agg 闭集

```
count | count_distinct | sum | avg | median | min | max
```

组合合法性沿用 sc-mini 纯函数 `CheckAggField`（`SC/internal/bir/agg_rule.go:28-52`）：

| 规则 | 码 |
|---|---|
| `count` 不得命名 field（数行用 count，数列值用 count_distinct） | PAT-RPT-007 |
| 除 count 外必须声明 field | PAT-RPT-007 |
| `count_distinct` 仅对 reference/enum 有意义 | PAT-RPT-009 |
| `sum / avg / median` 要求数值字段 | PAT-RPT-010 |
| agg 越出闭集 | PAT-RPT-003 |
| min/max 不设类型门 | — |

空集聚合的拼写语义（阶段 B 验收条款）：`sum/avg/min/max` 结果空集补 0（sc-mini `aggExpr` 的 `COALESCE(..., 0)`，`context_metrics.go:88-96`）；**`median` 空集必须返回 NULL/空，不得 COALESCE 0**——「没有行的中位数是 0」是错答。此差异是 median 不能并入现有 COALESCE 包裹的原因之一。

### 4.3 median 的拼写归属：target `storage` 词汇

**判据（本项目统一判据）：换个 target 会不会变。**

- `count → COUNT(*)`、`sum → SUM(x)`、`avg → AVG(x)`、`min/max → MIN(x)/MAX(x)`：三个方言（MySQL / PostgreSQL / SQLite）拼写**完全相同**。不变 → 编译器闭集函数携带固定拼写即可。
- `median`：三方言拼写**互不相同**，且无一处是简单聚合：
  - **PostgreSQL**：`PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY x)`（有序集聚合）；
  - **MySQL**：无内建，需 `ROW_NUMBER()` 双层子查询或排序偏移拼写；
  - **SQLite**：无内建，需排序偏移子查询拼写。

  会变 → 拼写归 target 的 `storage` 词汇：`target.yaml` 的 `storage:` 段新增 `aggregates.median`（含 `{col}` 占位符的 SQL 表达式模板，与既有 `storage.buckets` 的 `{col}` 模板同构，SC `lang.go:41-43`）。target 未声明 median 拼写而声明了 median metric → **编译期报错，不得 fallback**（这正是 S3-0 实测缺陷的反向保证；`00-decisions.md` §12：「聚合闭集接受不代表所有执行路径支持」）。

**拒绝的方案**：

1. **拼写进编译器闭集函数**（编译器按方言 switch 拼 SQL 字符串）——违反 D-target「编译器不绑定任何目标」；每新增一个 target 都要改 Go 代码。sc-mini `aggInner` 把全部拼写写死在 Go 里，`default: return "COUNT(*)"` 就是这个方案的失效形态：新 agg 没接就静默错答。rejected。
2. **agg 语义本身进 target 词汇**（target 决定支持哪些聚合）——语义不是方言差异，`sum` 就是 `sum`；把语义下放 target 会让同一份 BIR 在不同 target 上「声明的度量集合」都不同，CapIR 失去可移植性。target 只声明**拼写**，不声明**语义**。rejected。
3. **沿用父项目现状**（大写 SQL 词法 `SUM(...)` DSL + `validAggFuncs` 回验）——DSL 从字符串里提取函数再校验自己，等于用词法当语义；且 `median` 根本不在词法集里。rejected（删除，见 §7）。

### 4.4 拒绝的方案（结构）

- **保留 `expression` DSL 与新结构并存**——任务「不做」明文禁止兼容层；DSL 无法编译进多方言（D-expr）；事实 5/6 证明零消费者。rejected。
- **`entity_field` 隐式 `SUM()` 捷径保留**——「有 expression 时覆盖、无 expression 时隐式 SUM」是两套事实源；新结构里 `sum` + `field` 已经是同一句话的显式拼法。rejected。

---

## 5. 裁决二：ranges

### 5.1 决定

`reporting.ranges` 采用 sc-mini 的 Range 结构（`SC/internal/bir/types.go:362-381`）：

```yaml
reporting:
  ranges:
    - {name: this_week,  label: 本周,   period: week}                       # kind 缺省 calendar
    - {name: last_month, label: 上月,   period: month, offset: -1}
    - {name: recent_14_days, label: 近14天, kind: rolling, period: day, window_days: 14}
```

| 字段 | 语义 |
|---|---|
| `kind` | 闭集 `calendar \| rolling`，缺省 calendar（越界 PAT-RPT 对应 MET-006 码） |
| `period` | 闭集 `day \| week \| month \| year \| all`（MET-005） |
| `window_days` | 仅 rolling；必须为正（MET-007） |
| `offset` | 整窗平移：**From 与 To 移动同一整期**。`period: month, offset: -1` 是「上月」= `[上月1日, 本月1日)`，**不是**「近两个月」。仅 calendar 且 `period ≠ all` 时合法（MET-017/018 语义保留为校验规则，见 §10 的映射调整） |

offset 语义的验收锚点直接沿用 sc-mini 单测 `SC/internal/pass/window_bounds_test.go`：`TestWindowBoundsOffsetShiftsBothSides`（四种 period 的 From/To 成对平移）、`TestWindowBoundsLastMonthIsNotLastTwo`、`TestWindowBoundsLastMonthCrossesFebruary`（跨短月往返）、`TestWindowBoundsIgnoresOffsetOnUnshiftableRanges`（lowering 不给非法声明即兴赋义）。窗口半开 `[from, to)`：边界时刻归属唯一区间，相邻区间可加和。

时间锚点词汇（day/week/month/year 起点）与「datetime 列边界转 UTC、date 列保留本地钟」的规则是 sc-mini 实证过的时区契约（`SC/internal/render/pipeline/stats_query_utc_test.go`、`context_metrics.go:139-151`），随机制迁移，不重新设计。T2 场景时区固定 UTC、固定时间注入（任务验收条款）。

### 5.2 跨实体同名 range 一致性诊断

**决定：报诊断（error），编译期阻断。**

stat-bar 跨多个宿主时（事实 7：各宿主各自声明 reporting），PS/DP 按 **range 名 + metric 名**引用格子。若 Customer 与 Visit 上的同名 `this_week` 定义漂移（一个 `period: week`、一个 `window_days: 7`），同一张「本周」卡片在不同数据源上窗口不同——「卡片和卡片不一致」这类错误在编译期可查、成本最低，这正是 §6「breakdown 只引用不重写」让「卡片数字和表格数字不一致」编译期可查的同一设计原则（`SC/internal/bir/types.go:310-316` 注释实证该原则）。

检查内容：同名 range 的 `kind / period / window_days / offset` 逐字段相等。检查位置：Pattern 展开后、Lower 之前的编译器层（range 声明是纯字面量，不引用任何字段，可全局判定）。诊断码：sc-mini 没有这个检查（它的 range 是应用级、单一定义，结构上不可能漂移），因此这是**新码**，提议 `PAT-RPT-027`（见 §10）。

### 5.3 拒绝「应用级 range 词汇」

sc-mini 的 `metrics.ranges` 就是应用级顶层段。迁移时不照搬，理由：

1. **违反薄 BIR / D-bir**：把 range 提为应用级段，就是在 BIR 顶层加语义块——这正是被否决的 sc-mini 541 行 BIR 的形态。ADR D-bir：sc-mini 放在 BIR 里的概念，改由 Pattern 参数表达。
2. **所有权不可判定**：应用级段的 range 若没有任何 reporting Pattern 引用，谁负责删？按宿主声明则所有权天然清晰（无引用的宿主声明由未使用检查兜住）。
3. **一致性诊断已零成本解决共享问题**：同名 + 逐字段相等检查给出了「跨宿主共享同一窗口」的全部保障，不需要引入第二套全局定义机制。加全局词汇是**用一个新机制解决一个已被更便宜机制解决的问题**。
4. **与真实形态吻合**：各宿主声明各自的窗口、编译器保证同名同义——这比「先在全局注册、宿主引用」少一层间接。

rejected：应用级 `ranges:` 顶层段。

---

## 6. 裁决三：dimensions

### 6.1 决定

```yaml
reporting:
  dimensions:
    - {name: visit_state, field: state, label: 拜访状态}            # 宿主上的 enum|boolean
    - {name: visit_day, field: visited_on, bucket: day, label: 拜访日}
    - {name: customer_source, via: customer, field: source, label: 客户来源}
```

`entity` 字段删除，由宿主承担（§3）。三种分组模式互斥（`via` 与 `bucket` 同时声明报错，`SC/internal/bir/validate_measure.go:181-185`）：

| 模式 | 约束 | 键集 |
|---|---|---|
| 自有字段 | 仅 `enum \| boolean`（`IsGroupingFieldType`，`SC/agg_rule.go:54-59`） | **声明期闭集**（可补零） |
| `bucket` | 字段必须是 date/datetime；闭集 `day \| week \| month \| quarter \| year`（`SC/types.go:338`） | runtime set |
| `via` | 每跳必须是 reference 字段；只允许 many-to-one；目标字段允许 enum/boolean/reference | runtime set（reference 目标）/ 闭集（enum 目标，但 JOIN 后仍按 runtime set 处理） |

### 6.2 via 深度上限：4，只允许 many-to-one

**决定：深度 ≤ 4（`ViaChain` 语义，标量与单元素序列同义，空序列非法——`SC/internal/bir/via_chain.go:28-54`）。**

- **many-to-one 硬性**：每跳沿外键 parent-ward，每行至多 join 到一行，聚合粒度不变（grain-preserving），metric 数的还是宿主行数（`via_chain.go:5-14` 注释实证）。collection 方向 fan out，行会被复制、聚合会翻倍，**不可表达**。
- **深度 4**：与 S6c 的 ViaChain 裁决保持一致（S6c 任务明文「深度 4，只允许 many-to-one」，且 S6c 依赖本 RFC 给出 via 深度——本文给出该值，S6c 引用）。>4 的 JOIN 链使授权裁剪传播（跨实体字段授权）与 JOIN 计划复杂度陡增，本轮不支持；需要时报诊断（沿用 MET-021→PAT-RPT-002 的 via 解析失败语义，深度越界单独点名）。

### 6.3 bucket 闭集

`day | week | month | quarter | year`。bucket 只作用于 temporal 字段（MET-022）。周界、季界的方言拼写归 target `storage.buckets`（SC 实证机制，`lang.go:41-43, 79-81`），与 §4.3 的 median 拼写同一判据：换个 target 会变的拼写不进编译器。

### 6.4 删除 `data_type`

**决定：删除。** 分组行为完全由字段类型 + via/bucket 推导（上表），`data_type` 不参与任何编译决策——现行 YAML 自己注明它只影响「render-time widget selection」（`reporting.yaml:132-138`）。

**拒绝保留的理由**：呈现词汇混进能力声明，会成为第二事实源——作者写 `data_type: numeric` 而字段实际是 enum 时，编译器听谁的？呈现层需要类型信息时从字段类型推导（PS 有自己的字段来源）。sc-mini 的 Dimension 结构里同样没有 `data_type`（`SC/types.go:328-335`），删除后与参照实现一致。rejected：保留为 render 提示。

---

## 7. 裁决四：breakdowns

### 7.1 决定

```yaml
reporting:
  breakdowns:
    - {name: visits_by_state, label: 拜访按状态分布, metric: visit_count, group_by: visit_state}
```

`metric` 与 `group_by` 是**引用，不是重述**：聚合留在 metric，分组留在 dimension。约束：

- 只引用**同一宿主**上的 metric 与 dimension——即声明 breakdown 的宿主 == metric 宿主 == dimension 宿主（via 维度的分组字段解析在 via 目标实体上，但 dimension 声明仍在宿主）。跨实体报 PAT-RPT-016（MET-025：*a breakdown's dimension and metric are declared on different entities*）。
- 引用不存在的 metric / dimension：PAT-RPT-014 / PAT-RPT-015（MET-023/024）。
- `show_share` 这类呈现选项只在维度键集为闭集且 metric 为加性聚合（不含 count_distinct）时允许——sc-mini PRES-031 实证（run.sh step 7.5：*show_share 用在非加性 metric（count_distinct）上被拒*；count_distinct 的分组「份额」没有守恒意义）。

### 7.2 补零规则：只有闭集维度补零

- **闭集维度**（自有 enum/boolean 字段）：响应**声明顺序**携带每键一行，每个已声明 range 零填充；「本月没有 cancelled 拜访」显示 0，**不是缺行**。GROUP BY 返回的、闭集之外的键被丢弃（响应形状是 Wire 契约）。sc-mini 实证：`SC/templates/gin/overlays/metrics.go.tmpl:101-158`、run.sh step 6.5 断言 C（`{"key":"cancelled","values":{...全 0...}}` 精确串）。
- **runtime set 维度**（bucket / via / reference 目标）：键集编译期未知，不补零；按查询返回的键排序输出（`RuntimeSet`，SC `tir/backend.go:363-368`）。

拒绝的方案：**全部补零**（runtime set 无从补起）与**全部不补**（闭集维度缺行会让前端「份额/占比」分母漂移，守恒恒等式失去闭包）。rejected。

### 7.3 守恒恒等式与口径拆分：T2 场景

迁移 sc-mini step 6 / 6.5 的业务语义断言为 T2 YAML 场景（机制归 T12a/S4-B，此处锁定**场景清单**）：

| 场景 | 恒等式 | sc-mini 出处 |
|---|---|---|
| 口径拆分（A） | 同一实体互补口径（equals + not_equals）之和 == 无口径总数，逐 range 成立 | run.sh:869-876 |
| 窗口偏移（B） | `last_week` 恰为上周记录（offset 平移而非扩窗）；`recent_14_days == last_week + this_week` | run.sh:878-885 |
| 守恒（D） | 无 filter 的 count metric，分组各值之和 == summary 同区间值 | run.sh:906-918 |
| via 守恒 | customer_source 分组和 == visit_count，且改 reference 后分布随之变化（JOIN 非快照） | run.sh:923-946 |

时区固定 UTC、测试数据固定时间注入、不依赖 `now()`（任务验收条款）。故意改错一个期望值，对应场景必须失败。

---

## 8. 裁决五：删除自由 DSL `expression` 的迁移清单（实测）

**决定：彻底删除，无兼容层**（任务「不做」第 3 条）。实测逐一列出全部占用点与改写方案：

| # | 占用点 | 现状 | 改写 |
|---|---|---|---|
| 1 | `patterns/registry/reporting.yaml:96-116` `metric_def`（`expression` + `entity_field` 捷径） | required: [name, expression] | 整个子 schema 重写为 §4.1 结构（name/label/agg/field/date_field/unit/filter） |
| 2 | `patterns/registry/reporting.yaml:140-159` `filter_def.expression`（HAVING 式） | 可选 DSL | 删除。**HAVING（对聚合结果过滤）不是本轮能力**：metric.filter 是 WHERE 级闭集谓词；对聚合输出的条件属分析轨（S7a）或 Declared Service，需要时按 D-expr 路由 |
| 3 | `internal/pattern/reporting.go:63-82` `resolveMetricExpression` / `extractAggFunc`；`:50-52` 大写 `validAggFuncs`；`:99-107, 128-141` DSL 回验 | 字符串进、字符串出 | 全部删除。agg 闭集校验改为枚举判定（§4.2 表） |
| 4 | `internal/capir/types.go:271-275` `MetricCap.Expression` / `.EntityField`；`:284-289` `FilterCap.Expression` | DSL 字符串字段 | 删除，替换为结构化字段（§4.1）。阶段 B 验收命令：`grep -n "Expression" internal/capir/types.go` 不得再出现 MetricCap/FilterCap 的 Expression |
| 5 | `internal/pattern/reporting_test.go` | 校验 DSL 行为的测试 | 阶段 B 按新闭集重写；负例改走 conformance `negative_patch`（README「已交付机制速查」） |
| 6 | `docs/RFC-0XXX-data-projection-interface.md:229-230` 的 DSL struct 示例 | 历史提案文档 | **不改**。该文档是历史来源（README §1 同判例）；其 PRES-PROJ-005 预留语义继续有效（§9），其余以本文为准 |
| 7 | `examples/`、`conformance/` fixtures | **零处**声明 reporting（§2 事实 6） | 无样例改写 |
| 8 | sc-mini 侧 | sc-mini 本就是结构化 `agg/field`，无 expression | 不涉及 |

**拒绝的方案**：保留 expression 只读兼容（解析后映射到新结构）——无用户（#7）、有维护成本、且「哪些 DSL 能映射、哪些不能」本身就需要一份新裁决。rejected。

### 8.1 裁决五修订（owner 2026-10-05）：删自由 DSL 照旧，表达能力出口改用 CEL

owner 人审裁决：「可以删除自由 DSL expression，**改用 CEL 表达式**」。本节迁移清单**原样执行**；表达能力缺口由 CEL 出口补足，设计如下（完整记录见[裁决记录 §2](../planning/integrate-sc-mini/00-decision-rfc0018-0019-review-2026-10-05.md)）：

1. **CEL 出口**：metric 增加表达式形态（`expression` 与 `agg/field` 互斥），表达式语言为 CEL。旧的大写 SQL DSL 与 `entity_field` 捷径不保留任何形态。
2. **实现边界**（实测依据：仓库有 `cel-go v0.30.0` + `internal/expression.Check` 类型校验，`EXPR-TYPE-001`/`EXPR-REF-001` 已 active；**CEL→SQL 投影器不存在**）：
   - S4-B 落地：CEL 语法/类型校验（复用 `internal/expression.Check`）；expression 引用字段必须在宿主 L1 读投影内（§10 的 L1 授权检查同样覆盖）；声明 expression metric 而当前无 SQL 投影能力 → **编译期显式 error，禁止静默、禁止 fallback**（`EXPR-PROJ-001` 按预留语义启用 metrics 场景，或与 S2a 确认独立号位）；
   - CEL→SQL 编译实现**显式 pending，归 S7a**；pending 期间上述 error 保证「声明了但零消费」不可能静默通过；
   - S7a 交付后，同一诊断码转为「CEL 结构无法投影到该 target 方言」的永久性检查。
3. **`FilterCap.Expression` 删除照旧**（上表 #2/#4）；HAVING 式需求将来按 D-expr 路由 CEL（S7a/Declared Service），不恢复 DSL。
4. 样例与 conformance 在 S7a 交付前**不得使用** expression 形态——声明即报错是设计行为。

---

## 9. 裁决六：诊断码——PRES-PROJ-005 与其余码

### 9.1 PRES-PROJ-005 / 006 按预留语义使用（码位保持 Reserved）

**决定：`PRES-PROJ-005` 与 `PRES-PROJ-006` 的码位维持 `StatusReserved`。** 两者的**目标语义**不变：

- `PRES-PROJ-005`：PS/DP 视图（stat-bar、breakdown-table 等）引用了 reporting Pattern 中**不存在**的 metric 名 → error、阻断投影、提示到 reporting Pattern 声明该 metric；
- `PRES-PROJ-006`：trend / time-series metric 进视图 → error，同为 reporting 路由诊断。

**归属：上述检查的实现、以及码位由 reserved 转 active，均归阶段 B。** 本 RFC 只固定号位与目标语义；阶段 B 落地前码表保持 reserved、全仓无 raiser。因此本节是「应当如此」的规范陈述，不是「编译器已经如此」的事实陈述——不得把 §9.1 读成「本能力落地后 005/006 已转 active」。

依据链：`reporting.yaml:54/169/240` 与 `docs/RFC-0XXX §4.2`（163–175 行）预留 → ADR-0001 §11 D-code-1 确认占用、DP 计划 D2 的 warning 用途改道 `PRES-PROJ-007`（已登记，`internal/diagnostic/codes.go:163-172`）→ 本文确认消费场景。阶段 B 落地时同步码表状态（reserved → active）并补 raiser，不改号。

> **勘误（2026-10-19，STALE-RPT-2）**：旧稿写「维持预留语义并在本能力落地时转 active」，在 accepted RFC 中会被读成「落地即已 active」的事实承诺。现按 normative 真值改写为「保留 Reserved + 目标语义 + 实现与转 active 归阶段 B」。见 [`reports/cap-audit-impl-13-closeout.md`](../planning/integrate-sc-mini/reports/cap-audit-impl-13-closeout.md)。

### 9.2 其余码：全部按 S2a 映射表

PAT-RPT 族在 `internal/diagnostic/codes.go:104-109` 已登记 001/002/003/WARN-001，作为 MET 落地段。§4/§5/§6/§7 引用的码与 [code-mapping.md](../planning/integrate-sc-mini/code-mapping.md) §4.9 一一对应（MET-008→004、MET-009→005、MET-010→006、MET-011→003、MET-012→007、MET-013→001、MET-014→008、MET-015→009、MET-016→010、MET-019→011、MET-020→012、MET-021→002、MET-022→013、MET-023→014、MET-024→015、MET-025→016、MET-026→017）。

**映射表的两处调整提议**（前提变化的后果，阶段 B 落地时同步 code-mapping.md，见 §10）：

1. **MET-001..007（ranges 族）**：原判「暂不迁移 → S7a」，理由是「父项目 reporting Pattern 无 ranges 声明」。本 RFC 决定 ranges 归 S4 落地，该理由失效 → 改判「映射」，分配 `PAT-RPT-020..026`。
2. **MET-017/018**：原判「由构造保证，删除」，前提是「父项目闭集里没有 period/offset 组合」。本 RFC 引入 range 声明后，`offset` on `period: all` 与 `rolling + offset` 重新**可表达**（作者真的会写出来），构造保证不复存在 → 改判「映射」，分配 `PAT-RPT-018/019`。

新增检查（sc-mini 无对应码）：跨宿主同名 range 不一致 → `PAT-RPT-027`（§5.2）。via 深度越界 >4 → 归入 PAT-RPT-002 的 via 解析失败语义、消息单独点名，不占新号（YAGNI；若阶段 B 实现需要独立码再按本节流程同步映射表）。

---

## 10. 裁决七：与 DP 的关系

管线顺序不变（`00-decisions.md` §8）：`PS Load → Interaction Expand → DP Derive(L1–L3) → Lower → DP Wire(L4) → Render`。本能力各部件的 DP 归属：

| 部件 | 归属 | 决定 |
|---|---|---|
| **聚合字段的授权裁剪** | **L1** | stat-bar/breakdown-table 引用 metric 时，metric 的 `field`、`date_field` 与 `filter` 字段必须落在该宿主 L1 读投影内；被字段授权裁掉 → **error 诊断**，阻断该视图的投影（不是静默降级、也不是空格子）。这是 §5 决策「PS 的 breakdown-table 引用 breakdown 名；DP L1 做授权检查（被聚合的字段若被裁掉，报诊断）」的落地 |
| **`filters` / `sort_fields` / `max_page_size`** | **L3** | 请求限定闭集（`00-decisions.md` §4 第 5 条原判）。**注意区分**：metric.filter 是度量口径（WHERE 级、随 metric 定义走、进 §4 的闭集谓词），**不是** L3 的请求侧过滤；两者同名异义，TIR 与文档中不得混写 |
| **stats / breakdown 数据源路由** | **L4** | 补全 S3c 留下的 StatsShape（S3c「不做」第 1 条明文留给 S4）。沿用 sc-mini 形状：`StatsShape {block_id, endpoint, ranges, metrics, cells, response_keys}`、`Cell {range, metric, json_path, label, unit}`、`BreakdownShape`（含 `Rows` 闭集、`RuntimeSet`、`ResponseKeys`）——SC `internal/tir/frontend.go:395-461`。vue 模板读 L4 的实证形态：`SC/templates/vue3/overlays/stats.ts.tmpl`（`cellValue` 按 `jsonPath` 读，不重新推导键名） |

**硬约束不变**：L2 是 Wire 读侧唯一来源，不移植 sc-mini 的 `wire_readshape.go`；L4 只读、绝不回流 Lower；DP 语义只写在 `internal/projection`，lowering 只消费。

**拒绝的方案**：

1. **授权检查放 L4**——L4 只读且在 Lower 之后，届时字段已被裁掉，检查无处安放；授权投影是 L1 的本职（DP 统一模型第一层）。rejected。
2. **metric.filter 并入 L3**——口径是「什么算数」的定义，作者声明；L3 是「这次请求问多少」的运行时约束。并进去会让同一 metric 在不同请求下口径漂移，守恒恒等式（§7.3）失去前提。rejected。
3. **模板自行拼 stats 路由/键名**——jsonPath 漂移会「悄悄清空一张卡片」（stats.ts.tmpl 头注实证这是设计要防的头号失效）；路由与键集必须由 L4 单方声明。rejected。

---

## 11. 裁决八：诊断码命名空间

**决定：确认并引用 S2a 的 `MET-* → PAT-RPT-*` 映射为本能力的唯一编号来源。**

- 唯一性依据：[code-mapping.md](../planning/integrate-sc-mini/code-mapping.md) §1 判定规则第 4 条（*「`MET-*` 全部落到 `PAT-RPT-*`……这是唯一映射，S4 RFC 引用并确认本表；变更须同步本表」*）与 `00-decisions.md` §11 第 8 条（*「诊断码唯一映射由 S2a 维护，S4 RFC 引用并确认；变更同步映射表，不得并行另定命名空间」*）。
- 本文的编号动作限于：**引用** §9.2 已映射的 17 个码；**提议**两处改判与三个新号（PAT-RPT-018/019/020..026/027，均落在 PAT-RPT 空号段）。全部变更在阶段 B 落地时同步 code-mapping.md 并更新 `internal/diagnostic/codes.go` 登记（reserved → active 随实现批次）。
- **禁止**：为 metrics/ranges/dimensions/breakdowns 另立 `RPT-*`、`S4-*` 或任何新前缀；不占用 `ACT-*`（留给 Action Contract 合并冲突）与 `CAP-*`（S5 的 command/service）；不与 `PRES-*` 族混号。

---

## 12. 阶段 B 概要（获批后执行，非本文规范）

按任务文件 §阶段 B，顺序：registry YAML + Go Expand + CapIR 类型重写（删 Expression）→ v2 lowering 产出 `tir.Metrics`/`tir.Breakdown`（`GroupColumn / Bucket / ViaJoin / RuntimeSet`，SC `tir/backend.go:343-369` 形状）→ DP L1 授权诊断 + L4 Source/StatsShape → laravel/vue 模板（SQL 方言走 S3b 机制）→ 样例（≥3 metric、2 range、1 breakdown）→ T0 负例（step 7.5 + 全部新码，`negative_patch` 形态）→ T2 场景（§7.3 清单）。

阶段 B 验收锚点（任务文件原文，此处登记不展开）：median 在 `[1,2,100]`/`[1,2,3,100]` 上分别为 2/2.5，覆盖 NULL/空集/重复值与 count_distinct；每个 agg 有支持矩阵，未支持明确报错不得 fallback；SQL 方言 golden 至少 SQLite + MySQL；T2 在 laravel v2 产物上通过且故意改错必失败；conformance 全绿。

---

## 13. 八项裁决速览

| # | 问题 | 决定 | 关键拒绝方案 |
|---|---|---|---|
| 1 | metrics 结构 / agg 闭集 / median 拼写 | `{name,label,agg,field,date_field,unit,filter}`；闭集 7 值；median 语义进编译器、拼写进 target `storage.aggregates.median`（判据：换个 target 会不会变） | 拼写进编译器（D-target 违背、S3-0 缺陷形态）；agg 语义进 target；保留 DSL/entity_field 捷径 |
| 2 | ranges | sc-mini Range 结构全收；offset 整窗平移；跨宿主同名 range 逐字段一致否则报错（新码 PAT-RPT-027） | 应用级 range 词汇（加厚 BIR、所有权不可判定、更便宜的机制已存在） |
| 3 | dimensions | via ≤4 仅 many-to-one（S6c 引用）；bucket 闭集 5 值；删 data_type | 保留 data_type（第二事实源）；collection 方向 via |
| 4 | breakdowns | `{name,label,metric,group_by}` 仅同宿主引用；仅闭集维度补零；守恒/口径/偏移恒等式为 T2 场景 | 全部补零 / 全部不补 |
| 5 | expression 删除迁移 | 8 处占用点实测列出（7 改 1 删，样例零处）；**owner 修订（2026-10-05）：删 DSL 照旧，出口改用 CEL（§8.1），CEL→SQL pending 归 S7a，pending 期声明即显式报错** | 兼容层；大写 SQL DSL 形态 |
| 6 | 诊断码 | PRES-PROJ-005/006 保持 Reserved（号位与目标语义固定，实现与转 active 归阶段 B）；其余按映射表 | 另选编号、改作 warning |
| 7 | 与 DP 关系 | 聚合字段授权裁剪报诊断归 L1；filters/sort_fields/max_page_size 归 L3（与 metric.filter 严格区分）；stats/breakdown 路由归 L4 补全 StatsShape | 检查放 L4；metric.filter 并入 L3；模板自拼路由 |
| 8 | 命名空间 | 确认 MET-*→PAT-RPT-* 唯一映射；两处改判（MET-001..007、MET-017/018）+ 新号 018/019/020..026/027，落地时同步映射表 | 另建编号体系 |

## 14. 停止点

本文交付即停止。阶段 B（代码、模板、golden、T0/T2）等待人审批准后另行派发；依赖 S3c（L4 类型与管线）与 T12a（T2 机制）就绪。
