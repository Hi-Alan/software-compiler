# S4 阶段 A 交付报告：RFC-0018（reporting / metrics / ranges / dimensions / breakdowns）

- **日期**：2026-10-05
- **任务**：[S4-reporting-metrics-breakdown](../tasks/S4-reporting-metrics-breakdown.md) 阶段 A（只写文档，不改任何代码）
- **性质**：RFC 写完即停，**等人审**；阶段 B 未启动

## 1. 结论摘要

[RFC-0018](../../../rfcs/RFC-0018-reporting-metrics-breakdown.md) 已交付，覆盖任务文件阶段 A 的全部 8 个必须裁决问题，每项含「决定 + 理由 + 拒绝的方案」。核心决定：

1. **metrics**：采用 sc-mini 结构 `{name, label, agg, field, date_field, unit, filter}`；agg 闭集 `count/count_distinct/sum/avg/median/min/max`；filter 用闭集谓词（排除 `ref_is_sentinel`）。
2. **median 拼写归属**：判据「换个 target 会不会变」——count/sum/avg/min/max 三方言拼写相同→编译器闭集；median 三方言拼写互不相同→进 target `storage.aggregates.median`（与 sc-mini 既有 `storage.buckets` 模板同构）。缺拼写报错，**不得 fallback**——这是 S3-0 实测 median→COUNT(*) 缺陷（根因 `SC/internal/render/pipeline/context_metrics.go:100-117` `aggInner` default 分支）的反向保证。
3. **ranges**：sc-mini Range 结构全收（calendar/rolling、period 闭集、window_days、offset 整窗平移）；跨宿主同名 range 逐字段一致否则编译期报错；**拒绝应用级 range 词汇**（违反薄 BIR、所有权不可判定、一致性诊断已是更便宜的机制）。
4. **dimensions**：via 深度 ≤4、仅 many-to-one（S6c 引用本文）；bucket 闭集 day|week|month|quarter|year；**删除 data_type**（分组行为由字段类型+via/bucket 推导）。
5. **breakdowns**：`{name, label, metric, group_by}` 仅同宿主引用；**只有闭集维度补零**；口径拆分/窗口偏移/守恒/via 守恒四组恒等式锁定为 T2 场景清单。
6. **expression 删除**：实测 8 处占用点逐一给出改写（详见 §3.1）；样例/fixtures 零处使用 reporting，无用户迁移；HAVING 不属本轮能力。
7. **诊断码**：PRES-PROJ-005/006 按预留语义转 active；其余按 S2a 映射表；**确认 MET-*→PAT-RPT-* 为唯一映射**，禁止另建编号体系。
8. **与 DP**：聚合字段授权裁剪报诊断归 L1；`filters/sort_fields/max_page_size` 归 L3（与 metric.filter 严格区分口径/请求限定两种「过滤」）；stats/breakdown 数据源路由归 L4，补全 S3c 明文留下的 StatsShape。

## 2. 八项裁决一览

| # | 问题 | 决定 | 拒绝的方案 |
|---|---|---|---|
| 1 | metrics 结构 / agg 闭集 / median 拼写 | 结构化 7 字段；闭集 7 值；median 拼写归 target storage 词汇 | 拼写进编译器；agg 语义进 target；保留 DSL |
| 2 | ranges | Range 结构全收；跨宿主同名一致诊断；offset 整窗平移语义保留 | 应用级 range 词汇 |
| 3 | dimensions | via≤4 仅 many-to-one；bucket 闭集；删 data_type | 保留 data_type；collection via |
| 4 | breakdowns | 仅同宿主引用；仅闭集维度补零；恒等式进 T2 | 全补零/全不补 |
| 5 | expression 迁移 | 8 处实测改写清单；无兼容层 | 兼容层 |
| 6 | 诊断码 | PRES-PROJ-005 预留语义使用；其余按映射 | 另选编号；改 warning |
| 7 | 与 DP 关系 | L1 授权诊断 / L3 请求限定 / L4 StatsShape 路由 | 检查放 L4；口径并入 L3 |
| 8 | 命名空间 | 确认唯一映射 + 两处改判 + 新号（落地时同步映射表） | 另建编号体系 |

## 3. 改动文件

| 文件 | 动作 |
|---|---|
| `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md` | **新增**（唯一实质交付物） |
| `docs/planning/integrate-sc-mini/reports/S4-A.md` | **新增**（本报告） |
| `docs/planning/integrate-sc-mini/README.md` | 状态表 S4 行更新（A 已交付待人审、B 待依赖） |

未改任何 Go 代码、模板、golden、spec。SC 与 PARENT 零写入。

## 4. 发现（任务外）

1. **任务必读清单的一处错位**：`SC/internal/pass/lower_kinetics.go` 实际是 **lifecycle transition 的 lowering**（状态机），与 metrics 无关；metrics 窗口 lowering 实测在 `SC/internal/pass/window_bounds*.go` 与 `SC/internal/render/pipeline/context_metrics.go`。按「以符号名为准」的纪律改读了后者，不影响结论。不算停止条件（非事实矛盾，是文件引用错位）。
2. **code-mapping.md 两处判定前提失效**（RFC §9.2/§10 已提议改判，落地时同步）：
   - `MET-001..007` 原判「暂不迁移→S7a」，理由是「父项目 reporting Pattern 无 ranges 声明」——S4 决定 ranges 归 S4 落地，理由失效；
   - `MET-017/018` 原判「由构造保证，删除」——ranges 引入后 offset-on-all 与 rolling+offset 重新可表达，构造保证不复存在。
   这两处是本 RFC 唯一对 S2a 产出的修改请求，按「变更须同步本表」的规则走，不算并行另定命名空间。
3. **median 缺陷的精确根因**：`aggInner` 的 `default: return "COUNT(*)"`。RFC 将「target 未声明 median 拼写必须报错、不得 fallback」写为硬约束，防止 v2 重现同类静默错答。
4. **reporting 是唯一用 `cfg.Host` 而非 `ctx.Entity.Name` 的 Pattern**（S3-0 F15 实测）。阶段 B 重写 Expand 时需显式处理 host 与 ctx.Entity 的关系，避免两套宿主来源。
5. **`FilterCap.Expression`（HAVING 式）同样无消费者**，与 MetricCap.Expression 一并删除；「对聚合结果的条件过滤」登记为 S7a/Declared Service 的候选议题。
6. **`unit` 与 RFC-0017 单位表无耦合**：metric.unit 是聚合结果的显示标签，不做换算；与聚合字段 quantity 单位的一致性不校验（YAGNI，RFC §4.1 登记）。
7. **sc-mini breakdown 的 `show_share`** 只在闭集维度 + 加性聚合下合法（PRES-031 实证），RFC §7.1 已收编该约束。

## 5. 停止条件核查

- 任务文件明文「RFC 写完停下等人审」→ **本报告交付后即停**，未触碰阶段 B。
- 必读文件与任务描述无事实矛盾（发现 1 为文件错位，已绕行）。
- 未改动任何「不做」清单内容。

## 6. 未完成项 / 移交

| 项 | 归属 |
|---|---|
| RFC-0018 人审 | owner |
| 阶段 B 全部代码（依赖：A 获批、S3c、T12a） | S4-B |
| code-mapping.md 的两处改判 + PAT-RPT-018/019/020..026/027 号位同步 | S4-B 落地时 |
| S6c 的 ViaChain RFC 引用本文的 via 深度 ≤4 | S6c |
| `docs/patterns/README.md` 的 reporting 实现进度行（S3-0 F6 遗留） | 文档 owner |
