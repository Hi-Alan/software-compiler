---
audit: rfc-audit-2026-10-18
rfc: RFC-0017
title: "RFC-0017: Unit Table and Numeric Rounding (计量单位表 · 数值舍入)"
status_in_index: accepted
verdict: not-expressive
scores: {D1: 2, D2: 2, D3: 2, D4: 1, D5: 3, D6: 3}
blocking_gaps: [GAP-0017-1, GAP-0017-2, GAP-0017-3]
corpus_checked: [corpus/systems/servicenow.md, corpus/systems/erpnext.md, corpus/systems/odoo.md, corpus/systems/infor-epicor.md, corpus/systems/shopex-oms.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/workday.md, corpus/systems/ledger-odoo-erpnext.md, corpus/erp-crm-patterns.md]
spec_checked: [spec/02-kernel.md#2.4, spec/02-kernel.md#2.4.1, spec/02-kernel.md#2.4.2, spec/02-kernel.md#2.6, spec/level-2-profile.md#8, spec/00-conventions.md#1, patterns/registry/reporting.yaml, docs/rfcs/README.md]
cross_cutting_claims:
  - with: spec/level-2-profile.md
    topic: integer 化后 `quantity` 主列**计什么刻度**
    this_rfc_says: "「以该量纲的**标准单位的最小刻度**为单位」（`docs/rfcs/RFC-0017-unit-conversion.md:28`；换算式 `:231-234`；还原例 `:425-427`）"
    other_says: "「计该币种的最小货币单位或该量纲的**标准刻度**」（`spec/level-2-profile.md:127-128`）；而产物按**字段自身单位 × 10^scale** 存：`internal/render/v2/context_fragments.go:208-210`（`ScaleFactor` 只由 `Scale` 生成）、`templates/laravel/overlays/numeric_input.php.jet:12`「Unit conversion metadata is independent」"
    kind: duplicate-definition
  - with: spec/02-kernel.md
    topic: 舍入声明位的小节号与 money/quantity 物理列
    this_rfc_says: "§4.3.2/§5.2/§6.1/§7 四处要求在 `02-kernel.md` 新增 **§2.6 数值舍入**（`docs/rfcs/RFC-0017-unit-conversion.md:366`、`:542`、`:659`、`:694`），提议行文本含「物理展开 `<name> bigint`（以标准刻度为单位）」（`:523`）"
    other_says: "实际落地为 **§2.4.1 / §2.4.2**，`§2.6` 仍是既有的「约束 `Constraint`」（`spec/02-kernel.md:133` 为 §2.4.2、`:211` 才是 §2.6；`docs/planning/integrate-sc-mini/reports/RFC-0017-batch1-spec.md:22` 自记「编号偏离」）；落地的 §2.4 两行删掉 decimal 却未写 bigint（`spec/02-kernel.md:82-83`）"
    kind: terminology-drift
  - with: RFC-0015
    topic: money/quantity 存储类型（被修订方是否已改）
    this_rfc_says: "「本 RFC 仅修订其 `quantity` 分支与 `scale` 语义」（`docs/rfcs/RFC-0017-unit-conversion.md:7-8`），修订后为 bigint（`:398-399`）"
    other_says: "RFC-0015 的存储行未按 RFC-0017 修订：`docs/rfcs/RFC-0015-field-type-system.md:22-23` 仍写 `decimal(19, scale)`，`:118` 的断言仍是 `decimal(19,2)`（该文件 `:159` 另有独立批注，与修订无关）"
    kind: duplicate-definition
  - with: RFC-0018
    topic: 聚合结果上的单位由谁负责
    this_rfc_says: "全文无 metric / 报表聚合接缝；量纲检查被排除在编译器外（`docs/rfcs/RFC-0017-unit-conversion.md:467-474`）"
    other_says: "「`unit` 是结果呈现标签：**与 RFC-0017 的单位表无耦合**……不一致不校验（YAGNI）」（`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:87`；`patterns/registry/reporting.yaml:144-148`）"
    kind: boundary-overlap
  - with: RFC-0003
    topic: 桶增量与派生量的量纲
    this_rfc_says: "单位表只服务字段的 `unit`/`scale` 与换算（`docs/rfcs/RFC-0017-unit-conversion.md:174-195`、§5.1）"
    other_says: "「Money / 估值 / 批次若未来需要，另开 RFC，**不**并入本 RFC」，桶字段的类型与舍入全程未提（`docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:87`、`:127`）"
    kind: boundary-overlap
  - with: RFC-0023
    topic: 物理列类型由谁声明
    this_rfc_says: "Kernel/Profile 直接定死 `<name> bigint`（`docs/rfcs/RFC-0017-unit-conversion.md:398-399`、`:523`）"
    other_says: "「**物理列类型由 target 声明**（D4）」（`docs/rfcs/RFC-0023-bir-temporal-types.md:47`）"
    kind: ordering-conflict
  - with: corpus/systems/servicenow.md
    topic: 「存在独立 UoM 表」的唯一 convergent 证据
    this_rfc_says: "「ServiceNow 有独立的 *Unit of Measure 表*」（`docs/rfcs/RFC-0017-unit-conversion.md:109`，另见 `:61-62`）"
    other_says: "`corpus/systems/servicenow.md:12`（SN-02）原文只列 Reference/Choice/Journal/Duration/Currency/Date/Time 字段类型，**无 Unit of Measure**；全文件 `unit` 仅 1 次命中且是 URL 里的 `community` 子串，无独立词条"
    kind: terminology-drift
owner_escalations:
  - "舍入模式只有 **target 级单值**（`spec/02-kernel.md:139`、`docs/rfcs/RFC-0017-unit-conversion.md:306-311`）。owner「舍入归 target」裁决未被推翻，但该裁决并未要求「一个 target 只有一个模式」：装箱要 `ceiling`、金额要 `half_up` 是同一 target 内的共存需求。**不推翻裁定，只提风险**——请 owner 确认「归 target」是否排斥字段级/币种级覆盖位。"
  - "「`standard` 的选择是业务决策，编译器 MUST NOT 代选」（`docs/rfcs/RFC-0017-unit-conversion.md:241-245`）与已批准规则「`to_base == 1` 的成员恰是 `standard`」+「`to_base` 为 ≥1 整数」（`spec/02-kernel.md:124`、`schemas/business.ir.schema.yaml:75-81`）合起来等价于**编译器强制选最小成员**：RFC 自述的有损/无损两种选择在落地后只剩一种合法（`:434-436` 的建议已成硬事实）。**不推翻裁定，只提口径需统一**。"
  - "`to_base` 无产物级消费点已由批次 2 登记为「建议独立 RFC」（`docs/planning/integrate-sc-mini/reports/RFC-0017-batch2-impl.md:429`）。本审计不推翻该处置，但要 owner 拍板：`accepted` 的 RFC-0017 是否可在**标题能力（unit conversion）端到端不可用**的状态下继续留在台账（`docs/rfcs/README.md:31`、`:67`）。此判断需跨批次排期信息，subagent 不可自决。"
evidence_confidence: high
verified: {by: verify-g10, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 38, corrected: 23, verdict_changed: false}
---

# RFC-0017 生产表达力审计

## 1. 一句话结论

单位表作为**声明层**是合格的（应用级 `units:` / `currencies:` 两段 + 9 条 MUST 表规则（其中 4 条落 `KERN-009`）+ scale 由表驱动），但投产卡在两处：**(a)「换算」这件事本身没有落点**——`to_base` 被校验、被回显、进了 TIR/backend IR，却在模板层零消费，编译器不生成任何换算表达式（GAP-0017-3）；**(b) 存储口径存在两套互斥答案**（RFC 正文与 profile 说标准刻度，产物按字段自身单位 × 10^scale 存，RFC 自己的还原例 `1250 ÷ 12` 又与前者不自洽），且生产最必需的**按物料换算系数 / 包装层级**根本不在表达面内（GAP-0017-1、-2）。附带：本 RFC 853 行、内含两整份规范文本复述与多处失效锚点，体量本身即损害「常用需求快速清晰表达」。

**六维评分证据**（分数是定位工具，结论以 §4 缺口清单为准）：

| 维度 | 分 | 关键证据 |
|---|---|---|
| D1 常用需求覆盖 | 2 | 单字段单位表有默认路径（`conformance/level-2/unit-conversion/input/business.ir.yaml:25-40`）；但按物料系数（GAP-0017-1）、数量谓词（`internal/pass/expand.go:144,149-157`）、尾差分摊（`尾差` 全仓零命中；`分摊` 仅命中语料与 `docs/patterns/document-flow.md:313`）均无落点 |
| D2 表达简洁度 | 2 | 一个 `ea` 字段也必须写满整个量纲块且每成员重复 `scale`（`schemas/business.ir.schema.yaml:75`）；RFC 自身 §4 与 §5 两份复述（`RFC-0017:167-192` vs `:512-590`）、`§2.6` 错号 4 处（`:366,542,659,694`） |
| D3 个性化扩展力 | 2 | 非整数/仿射/复合因子结构上无处放（`schemas/business.ir.schema.yaml:78-81`）；派生量纲被推给「后续 RFC 候选」（`RFC-0017:785`）；语料给的「lookup + Declared Function」归宿未被接（`corpus/erp-crm-patterns.md:81`） |
| D4 一份定义 | 1 | ≥4 处、2 套答案的存储真值（`RFC-0017:28,231-234,425-427` / `spec/level-2-profile.md:127-128` / `spec/02-kernel.md:82-83` 空白 / 产物 `internal/render/v2/context_fragments.go:208-210`）；RFC §5 整节仍是「提议，尚未写入 spec/」（`:509`）而 spec 已落地（`spec/02-kernel.md:91-158`） |
| D5 双 IR 纯净 | 3 | 正面：单位表拒绝进 `target.yaml`、判据成立（`RFC-0017:138`、`:494`），`units:` 段是纯业务语义。反面：整数化的技术约束反灌业务模型——为迁就 `to_base` 整数而被迫选最小单位为标准（`:434-436`），以及 §4.4/§6.1 通篇以 `bigint`/`char(3)`/PHP 函数名叙述业务 |
| D6 失败可见性 | 3 | 正面：9 条 MUST 表规则（其中 4 条 `KERN-009`）、`PROC-001` 门控、舍入无缺省即报错、突变验证入验收（`spec/02-kernel.md:120-129,152-154`）。反面：最致命的一处静默——`to_base` 改了 TIR/backend IR 元数据但 PHP/前端产物不变、无诊断（`RFC-0017-batch2-impl.md:429` B8），vue/vue-cap 的 `target.yaml` 根本不声明 `numeric` 而 `spec/02-kernel.md:139` 仍写「每个 target MUST」（见 §6），跨量纲**换算**负例无法构造（`:441`） |

## 2. 常用需求走一遍

**取证锚点**（本报告结论可逐条复现，均为本次亲自读取，不引用旧报告）：

1. `grep -rn "to_base|ToBase"` 全仓 → 命中 schemas / `internal/{bir,capir,pass,tir,lower,conformance}` / `internal/compile/testdata/v2ir` 的 backend、frontend IR / 测试，**`templates/` 零命中（计数 0）**（⇒ GAP-0017-3）。
2. `internal/render/v2/context_fragments.go:203-212` → `ScaleFactor` 仅由 `Scale` 累乘 10，无 `to_base` 参与（⇒ GAP-0017-2）。
3. `templates/laravel/overlays/numeric_input.php.jet:12` 生成码原话："The lowering passes 10^Scale. Unit conversion metadata is independent."
4. `internal/compile/testdata/v2ir/conformance-level2-unit-conversion/backend.ir.yaml:13-16`（runner 现行比较的 v2 golden）→ `storage_type: bigint` + `numeric: {to_base, unit_scale}`：`to_base` **确已进 backend IR**，只是无模板消费；`conformance/level-2/unit-conversion/expected/backend.ir.yaml` 已无 Go 代码引用（v1 旧 golden，其 `numeric` 无 `to_base`），不能用作产物证据。
5. `spec/02-kernel.md:82-83` 与 `:91-158` → 批次 1 已落地，RFC §5 仍标「提议，尚未写入 spec/」（`RFC-0017:509`）。
6. `corpus/systems/servicenow.md:12` 原文与 `RFC-0017:109` 的引文比对（⇒ GAP-0017-8）。

**S1 · 按公斤记库存（g/kg 两档）** —— 顺畅，这是本 RFC 真正兑现的形态。字段与取值取自仓库现存 golden 输入 `conformance/level-2/unit-conversion/input/business.ir.yaml:25-40`（排版压成 flow 风格，非新造语法）：

```yaml
version: "0.4"
units:
  mass: { standard: g, members: [ {unit: g, to_base: 1, scale: 0}, {unit: kg, to_base: 1000, scale: 0} ] }
entities:
  - name: Product
    fields: [ { name: weight, type: quantity, unit: kg } ]
```

顺畅度评价：**6 行覆盖一个字段的全部语义**，量纲/因子/精度一望即知，符合 D2 的良好形态。代价：即便应用只有一个「件」字段，也必须写满一整个量纲块，且每个成员都得重复 `scale: 0`（`schemas/business.ir.schema.yaml:75` 把 `scale` 列为必填）；不写 `units:` 表则 `KERN-009`（`RFC-0017-batch2-impl.md` 负例 5）。

**S1b · 多币种精度（JPY 无小数 / KWD 三位）** —— 顺畅，且是本 RFC 最扎实的一半：`currencies:` 平铺 + `additionalProperties: false` 使「汇率」在结构上写不出来（`RFC-0017:254-270`、`schemas/business.ir.schema.yaml:86-94`），产物侧三档 scale 已被 golden 锁住（`conformance/level-2/unit-conversion/expected/backend.ir.yaml:200/213/226`）。它顺带回答了 RFC-0015 遗留的「JPY 如何表达」（`RFC-0017:295-299`）。**注意**：这一半之所以顺，是因为 money 的「标准刻度」恰等于 `10^scale`，与 GAP-0017-2 的口径冲突无关——冲突只在 quantity 侧显形。

**S2 · 采购按箱（cs）下单、库存按件（ea）扣减** —— **写不出来**。字段侧 `unit` 是单值常量且「字段侧语法不变」（`RFC-0017:194`）；既无换算消费点（GAP-0017-3），也无「本行按 cs 录入、落账按 ea」的声明位。更关键的是生产事实：**换算系数随物料变**（A 商品 1 箱 = 6 件、B 商品 1 箱 = 24 件），而 `units:` 是应用级单因子表（`:564-580`）。语料同形：`corpus/systems/shopex-oms.md:15`（SX-03 基础物料＝仓作业最小单位 vs 销售物料）、`:17`（SX-05 组套按基础物料拣货）。行业通用实践出处：ERPNext 把换算因子挂在 Item 的 `item_uom` 子表、`stock_uom` 才属 UOM 主数据——本仓 `corpus/systems/erpnext.md`（54 行）**全篇无 UoM 条目**，且自述未覆盖 Stock 细节（`corpus/systems/erpnext.md:54`）；`corpus/systems/odoo.md`（67 行）同样无 UoM 条目。故此需求在本仓证据表上为零，直接后果见 GAP-0017-8 的语料失效项。

**S3 · 「库存低于安全库存即告警」** —— **写不出来，且退化是静默的**。`quantity`/`money` 在 CEL 里映射为 `TypeString`（`internal/pass/expand.go:144,149-157`），字段以 `cel.StringType` 进环境（`internal/expression/expression.go:41-50`）；RFC 自己确认该现状（`RFC-0017:455-457`）并**明确决定不改**（`:467`）、拒绝新增诊断码（`:469-473`）。于是 `stock_level >= safety_stock` 这类规则要么被类型检查拒掉，要么按字符串字典序通过（推断，见 GAP-0017-4；cel-go `common/stdlib/standard.go:482-484` 确有 `GreaterEqualsString`）。同一需求的语料三证：`corpus/systems/infor-epicor.md:26`（IN-14 库存低于阈值告警）、`corpus/systems/shopex-oms.md:27`（SX-13 上下限预警）、`corpus/systems/medusa.md:30`（MD-13 数量阶梯 min/max cart quantity，属同域数量谓词）。

## 3. 个性化需求走一遍

**P1 · Projected Qty：跨桶跨单位的派生量**（`corpus/systems/ledger-odoo-erpnext.md:25`、`:181` EN-ST-06）。要写「在库 − 已占 + 在途 − 已请购」需要 (i) quantity 参与算术——被 §11 批准点 5 禁止（`RFC-0017:803-804`）；(ii) 桶字段带量纲——RFC-0003 从不定义桶的类型，并把 Money/估值整体外推（`docs/rfcs/RFC-0003:87`）。**扩展点检查**：Declared Function 路线没有登记的换算/派生函数契约；registry 路线上 `patterns/registry/reporting.yaml:144-148` 的 `unit` 只是显示标签。唯一可行绕法是退回 `decimal` + 人工约定——但 `RFC-0017:484-485` 只允许**无单位**字段留在 `decimal`，projected 有量纲（ea），该绕法本身违反本 RFC §4.4.4 的边界，等于退回它要修的 0.3 状态。

**P2 · 非整数 / 仿射 / 复合因子**（制造与物流常见）：`to_base` 类型是 `integer, minimum: 1` 且**无上限**（`schemas/business.ir.schema.yaml:78-81`，RFC 提议原文 `:579`）。后果：(a) `lb → g`（453.59237）写不出；(b) `°C ↔ °F` 属仿射（需 offset），结构上无处放；(c) 吨·公里 / m²·小时这类**派生量纲**被一句「后续 RFC 候选」推掉（`:785`），而 `units` 的两层形状（量纲→成员，`:564-580`）确实容不下乘积量纲；(d) `to_base` 无上限 × `bigint` 存储（`:398-399`）之间的乘积溢出，RFC 与 spec 全程无一句界定——RFC 自己的例子里 `t` 就是 `to_base: 1000000`（`:180`）。对照可学：RFC-0023 用「列类型由 target 声明 + 实测支撑」处理同类边界（`docs/rfcs/RFC-0023-bir-temporal-types.md:47`）。

## 4. 缺口清单

### GAP-0017-1 ｜ blocking

- **业务场景**：采购按箱下单、库存按件扣减；A 商品 1 箱 = 6 件、B 商品 1 箱 = 24 件（同一单位名在不同物料上因子不同）。
- **现状为何不行**：单位表是**应用级单因子**，`unit` 是字段级常量且「字段侧语法不变」（`docs/rfcs/RFC-0017-unit-conversion.md:194`）；schema 形状只允许「成员 → 因子」一对一（`schemas/business.ir.schema.yaml:75-81`）；profile 也只保证字段能查表（`spec/level-2-profile.md:127-129`）。没有任何「物料 × 单位 → 因子」的声明位。语料同形需求 `corpus/systems/shopex-oms.md:15,17`。
- **收敛建议（数据/模板/词汇表优先）**：新增一张应用级 `packaging:` 表（`item × unit → factor`）与 `units:` 分工——量纲与标准刻度留 `units:`，随物料变的系数走 lookup；或直接采用语料已给的归宿「UoM = lookup + Declared Function」（`corpus/erp-crm-patterns.md:81`）。禁止在编译器加「按物料特判」的 if。
- **影响文件**：`spec/02-kernel.md`（新增段）、`schemas/business.ir.schema.yaml`、`patterns/registry/lookup.yaml`。

### GAP-0017-2 ｜ blocking

- **业务场景**：任何 BIR 0.4 文档中 `quantity, unit: cs`（`to_base: 12, scale: 0`）的一行，DB 主列到底存 `2` 还是 `24`；下游读到的响应契约是哪一个。
- **现状为何不行**：两套互斥答案 + 一处空白。RFC 正文说「以该量纲的标准单位的最小刻度为单位」（`:28`）、换算式 `value_in_base = value × to_base`（`:231-234`），但 §4.4.2 还原例「`1250 ÷ to_base(cs)=12` → `12 cs`」（`:425-427`，该算式本身不自洽：`1250 ÷ 12 ≠ 12`，且 1250 只有按 `12.5 × 10^2` 才成立）与正文矛盾；profile 说「计该币种的最小货币单位或该量纲的标准刻度」（`spec/level-2-profile.md:127-128`）；Kernel 表把物理列类型整块删空（`spec/02-kernel.md:82-83` 既无 decimal 也无 bigint，与 RFC 提议的 `:523` 文本不一致）；产物实现按**字段自身单位 × 10^scale** 存（`internal/render/v2/context_fragments.go:208-210`，`templates/laravel/overlays/numeric_input.php.jet:12` 原话 "Unit conversion metadata is independent"）。按「一份定义」内核默认判错。
- **收敛建议**：收口成一句可核的口径——「主列 = 该单位自身的 10^scale 刻度；`to_base` 仅服务于换算表达式」，并同批修订 `RFC-0017:28/:231-234/:425-427`、`spec/level-2-profile.md:127`、`spec/02-kernel.md:82-83`（补回列类型）、`RFC-0015:22-23`。选一份权威（spec 正文），其余改指针。
- **影响文件**：`spec/02-kernel.md:82-83`、`spec/level-2-profile.md:122-123,127`、`docs/rfcs/RFC-0015-field-type-system.md:22-23,118`、`docs/rfcs/README.md:31,67`。

### GAP-0017-3 ｜ blocking

- **业务场景**：单据按 cs 录入、下游按 ea 汇总；把 `1 kg` 与 `1000 g` 相加；跨量纲换算被拒。
- **现状为何不行**：`to_base` 有校验（`internal/bir/field_types.go:209-240`）、进 in-memory TIR（`internal/tir/composite.go:4-8`）、进契约 schema（`schemas/capability.ir.schema.yaml:162-165`）与 v2 backend IR（`internal/compile/testdata/v2ir/conformance-level2-unit-conversion/backend.ir.yaml:13-16`），但 `templates/` 全量 grep `to_base` **零命中**，编译器不生成换算表达式；golden 输入自己写明「本输入不断言换算结果……『1 kg = 1000 g』这一层在产物里没有承载物」（`conformance/level-2/unit-conversion/input/business.ir.yaml:20-24`；同义记录 `internal/conformance/runner.go:468-472`、`RFC-0017-batch2-impl.md:429`）。跨量纲**换算**负例因此无法构造（`RFC-0017-batch2-impl.md:441`；现行 `negative/cross-dimension` 断言的是单位重名，不是换算）。讽刺处：本 RFC §4.3.2（`:354-373`）正是拿 GAP-006「声明了无消费点」立规矩，但 `:703` 五条验收里 ④ 只查表完整性、⑤⑥ 只针对 `numeric.rounding`，无一条要求改 `to_base` 使产物变化。
- **收敛建议**：按语料归宿补**唯一消费点**——声明式 `convert(value, from, to)` 走 Declared Function + lookup（`corpus/erp-crm-patterns.md:81`），不在编译器加换算分支；同时把 §7 批次 2 验收补一条与 ⑥ 对称的突变验证：改 `to_base` ⇒ 换算产物 MUST 逐字节变化。
- **影响文件**：`spec/02-kernel.md:120-129`、`conformance/level-2/unit-conversion/`、`docs/rfcs/RFC-0017-unit-conversion.md:703`。

### GAP-0017-4 ｜ major

- **业务场景**：库存阈值告警、按数量阶梯定价、行金额 = 数量 × 单价。
- **现状为何不行**：`quantity`/`money` 落 `TypeString`（`internal/pass/expand.go:144,149-157`），RFC 明知并决定不改、拒绝新增诊断码（`docs/rfcs/RFC-0017-unit-conversion.md:455-474`、`:803-804`）。风险点：CEL 对 string 的 `>=` 合法（`internal/expression/expression.go:41-50` 把 `TypeString` 映射为 `cel.StringType`；cel-go v0.30.0 `common/stdlib/standard.go:482-484` 定义 `GreaterEqualsString`），同量纲两字段比较可能**按字典序通过类型检查**（推断，未见负例；`RFC-0017:739` 的 F3 也承认 `decimal` 同样被排除却仍推给「另立 RFC」）。
- **收敛建议**：**不推翻 §11 批准点 5**（不改 `expressionType`、不加诊断码）；把「同量纲比较按字典序静默通过」作为**风险**交 owner 决定是否重开（本审计不自决，见 §6 复核记录），落地时至少补一条负例把该退化记录在案。
- **影响文件**：`docs/rfcs/RFC-0017-unit-conversion.md:803-804`（裁定本身）、`spec/04-expressions.md`（风险记录）、`internal/bir/field_types_test.go`（退化负例）。

### GAP-0017-5 ｜ minor

- **业务场景**：target 侧舍入声明的落点核对：3 个后端 target 已声明并消费 `numeric.rounding`；vue/vue-cap 的 `target.yaml` 不声明该键（前端不做计算即不需要舍入）。
- **现状为何不行**：`spec/02-kernel.md:139` 写「每个 target MUST 给出 `numeric.rounding`」，`schemas/target.manifest.schema.yaml:5,46-68` 亦把 `numeric` 列为根级 required，但 `templates/vue/target.yaml`、`templates/vue-cap/target.yaml` 均无 `numeric` 段，Go 侧 `numeric,omitempty`（`internal/render/v2/target.go:82`）且无代码读取该 schema ⇒ MUST 与两份 manifest 不符。**不构成产品缺口**（只是 spec/schema 与 manifest 的措辞漂移）：字段/币种级覆盖位与「舍入归 target」的分层方向相悖，已按 owner 裁决留在 `owner_escalations` 第 1 条（风险，不推翻）；`gap.md:576-598` GAP-007 亦裁定前端「按需启用」。
- **收敛建议**：一处收口——把 §2.4.2 的「每个 target MUST」限定为「产生收窄 cast 的 target MUST」，或把 schema 的 `numeric` 改为条件必填；只改文档/schema，不改编译逻辑。
- **影响文件**：`spec/02-kernel.md:139`、`schemas/target.manifest.schema.yaml:5,46-68`、`templates/vue{,-cap}/target.yaml`、`gap.md:576-598`。

### GAP-0017-6 ｜ major

- **业务场景**：发票各行四舍五入后合计与整单差 0.01，差额进最后一行还是按比例分摊。
- **现状为何不行**：`docs/rfcs`、`spec/`、`patterns/`、`docs/patterns/` 全域 grep `尾差|分摊` 仅命中 `docs/patterns/document-flow.md:313`（「税、币种、折扣分摊按目标重算」）；本 RFC 把舍入问题缩窄为「换算结果放不下怎么办」（`RFC-0017:85-87`），聚合/分摊层的尾差无人认领，落为「实现自己决定」。
- **收敛建议**：让位并留交叉引用——尾差策略归 document-flow 的重算参数（仓库已有该落点），本 RFC 只声明「换算/收窄层的舍入」边界。属改文档不改码。
- **影响文件**：`docs/patterns/document-flow.md:313`、`spec/02-kernel.md:133-158`。

### GAP-0017-7 ｜ major

- **业务场景**：报表把 kg 与 g 两个字段一起汇总；库存桶按量纲切片后求可用量。
- **现状为何不行**：本 RFC 无任何聚合接缝文字（`metric`/`aggregate` 在 `RFC-0017` 全文零命中）；RFC-0018 反向宣布 metric 的 `unit` 与单位表无耦合、不一致不校验（`docs/rfcs/RFC-0018:87`）；RFC-0003 把 Money/估值外推（`docs/rfcs/RFC-0003:87`）。三份文档各自免责 ⇒ 聚合路径无量纲责任方（boundary-overlap，本审计不裁决谁对）。
- **收敛建议**：一处收口——`metric.unit` 改为**引用 `units` 成员的受控词汇**（registry 词条级），并规定「agg 作用于 quantity 时按标准刻度聚合、结果按 target rounding 收窄」。
- **影响文件**：`patterns/registry/reporting.yaml:144-148`、`spec/02-kernel.md:120-129`、`docs/rfcs/RFC-0018:87`。

### GAP-0017-8 ｜ minor

- **业务场景**：后来者按本 RFC 定位规范落点、复核事实基础。
- **现状为何不行**：§5 整节仍标「以下为提议，尚未写入 `spec/`」（`:509`），而 spec 已落地（`spec/02-kernel.md:91-158`）；四处引用不存在的 `§2.6`（`:366,542,659,694`，落地为 §2.4.1/§2.4.2，`spec/02-kernel.md:211` 的 §2.6 是「约束」）；事实锚点失效——`internal/pass/field_expand.go` 已不存在（`:56,396,419,662,851` 五处引用），`schemas/business.ir.schema.yaml:151-152` 实为 `:266-268`（`:53-54,76,658`），「`bigint` 不在 backend schema 枚举」三处陈述（`:403-413,737,755-756`）已被 `2dae854` 推翻（`:818` 自认关闭但正文未订正），`:459` 引 `internal/bir/field_types_test.go:118-141` 现为时间类型负例（computed 负例在 `:244`）；唯一 UoM 语料证据与原文不符（`:109` 称 SN-02 有独立 UoM 表，`corpus/systems/servicenow.md:12` 无该字样）。
- **收敛建议**：一份定义——§5/§10 换成指向 spec 的指针（沿 `spec/08-versioning-and-evolution.md` 的收口路线），保留 §4.1.2/§4.5 的决策与否证记录（全篇最有价值部分），删复述文本与失效锚点；体量由 853 行压至约 300 行。
- **影响文件**：`docs/rfcs/RFC-0017-unit-conversion.md`、`docs/rfcs/README.md:31,67`、`corpus/systems/servicenow.md`。

## 5. 与相邻 RFC 的关系

只陈述 front matter 登记的交叠点，**不裁决**：

- **spec/level-2-profile.md / spec/02-kernel.md**：`quantity` 主列所计刻度有两份口径加一处空白（`RFC-0017:28,231-234,425-427` vs `spec/level-2-profile.md:127-128` vs `spec/02-kernel.md:82-83` vs 产物 `internal/render/v2/context_fragments.go:208-210`）；小节号 RFC 四处指 §2.6、落地为 §2.4.1/§2.4.2（`spec/02-kernel.md:91,133,211`；`RFC-0017-batch1-spec.md:22` 自记偏离）。
- **RFC-0015**：本 RFC 自称只修订 quantity 分支（`RFC-0017:7-8`），实际同时改 money 的 scale 缺省与存储（`RFC-0017:295-299,398`）；RFC-0015 正文与 conformance 断言均未更新（`RFC-0015:22-23,118`）；台账三处都把修订范围记为 quantity、未记 money 的变化（`docs/rfcs/README.md:31`、`:65`、`:67`），且 `:65/:67` 自认「双源，待收口」。
- **RFC-0018 / patterns/registry/reporting.yaml**：metric 的 `unit` 与单位表解耦、不一致不校验（`RFC-0018:87`；`reporting.yaml:144-148`）⇒ 聚合侧无量纲责任（GAP-0017-7）。
- **RFC-0003**：桶字段类型与舍入未定义，Money/估值明确外推（`RFC-0003:87`）；跨桶派生量（EN-ST-06）在两份 RFC 之间无归属。
- **RFC-0023**：物理列类型归属分歧——本 RFC 在 Kernel/Profile 定死 `bigint`（`:398-399,523`），RFC-0023 采「由 target 声明 + 实测」（`:47`）；另 RFC-0023 的 BIR 版本门控建立在「0.4 已被 RFC-0017 占用」之上（`DECISION-JOURNAL.md:293`）。
- **corpus/**：唯一「单位表真实存在」证据引文与条目不符（`RFC-0017:109` vs `corpus/systems/servicenow.md:12`）；其余三条核实无误（`corpus/erp-crm-patterns.md:80-81`、`corpus/systems/odoo.md:12`）。ERPNext / Odoo 的 UoM 主数据（含按物料系数）在本仓语料中**无条目**，故 GAP-0017-1 按 BRIEF §3.6 标为行业通用实践出处。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g10 · 基线提交 4fbfcf5 · 复核条目 38（front matter 10 / 缺口 8 / 抽样 20）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | cc-1 quantity 主列刻度 | 与 profile 冲突，产物按字段自身单位存 | 部分成立 | `spec/level-2-profile.md:127-128`「计该币种的最小货币单位或该量纲的标准刻度」与 `RFC-0017:28` 同口径；`internal/render/v2/context_fragments.go:208-210` 仅用 `Scale` 生成 factor | 已改论断（实为两套答案分落四处，非三份互斥真值） |
| 2 | cc-2 kernel §2.6 编号 | 四处指 §2.6，落地为 §2.4.1/§2.4.2 | 成立 | `spec/02-kernel.md:91` §2.4.1、`:133` §2.4.2、`:211` §2.6「约束」；`RFC-0017:366,542,659,694` 四处均写 §2.6 | 已补注 :133 属 §2.4.2 |
| 3 | cc-3 RFC-0015 未改 | 全文未改 | 部分成立 | `docs/rfcs/RFC-0015-field-type-system.md:22-23` 仍 `decimal(19, scale)`、`:118` 仍 `decimal(19,2)`；但 `:159` 有 2026-10-05 批注，非「全文」未动 | 已改措辞为「存储行未改」 |
| 4 | cc-4 RFC-0018 解耦 | unit 与单位表无耦合、不校验 | 成立 | `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:87` 原文；`patterns/registry/reporting.yaml:144-148`「Opaque label, no conversion semantics」 | 无改动 |
| 5 | cc-5 RFC-0003 外推 | 桶类型与舍入未提 | 成立 | `docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:87` 原文；全文 grep `quantity/decimal/rounding` 零命中 | 已改引用 :190-192 → :174-195（原引用是示例字段，不支撑「只服务 unit/scale」） |
| 6 | cc-6 RFC-0023 列类型归属 | 物理列类型由 target 声明 | 成立 | `docs/rfcs/RFC-0023-bir-temporal-types.md:47` 原文 | 无改动 |
| 7 | cc-7 ServiceNow UoM | 语料无独立 UoM 表 | 成立 | `corpus/systems/servicenow.md:12` SN-02 只列 Reference/Choice/Journal/Duration/Currency/Date/Time；`grep -i unit` 命中 1 次，是 URL 中 `community` 子串 | 已把「零命中」改为「1 次且为子串」 |
| 8 | esc-1 target 级单值舍入 | 只提风险，不推翻裁定 | 成立 | `spec/02-kernel.md:139`、`RFC-0017:306-311` | 无改动 |
| 9 | esc-2 standard 被迫选最小成员 | 合并后只剩一种合法选择 | 成立 | `spec/02-kernel.md:124`「to_base 为 1 的成员 MUST 恰好是 standard」+ `:109`「to_base: Int ≥1」；原引 `:125` 是 field.unit 规则 | 已改行号 :125 → :124 |
| 10 | esc-3 to_base 无消费点与台账 | 需 owner 拍板 | 成立 | `docs/planning/integrate-sc-mini/reports/RFC-0017-batch2-impl.md:429` B8；`docs/rfcs/README.md:31`、`:67` | 无改动 |
| 11 | GAP-0017-1 按物料换算系数 | blocking | 成立 | `schemas/business.ir.schema.yaml:75-81` 只有成员→因子；`RFC-0017:194` unit 为字段级单值；`corpus/systems/shopex-oms.md:15,17` | 已修 profile 引用范围（:127-129），blocking 保留 |
| 12 | GAP-0017-2 存储口径二义 | 三份互斥真值 + 一处空白 | 部分成立 | 两套答案：`RFC-0017:28`+`spec/level-2-profile.md:127` 说标准刻度，产物 factor=10^Scale；`RFC-0017:425-427` 的 1250 只有按 12.5×10^2 成立；`spec/02-kernel.md:82-83` 无列类型 | 已改论断，blocking 保留（二义真值成立） |
| 13 | GAP-0017-3 无换算消费点 | blocking，to_base 只在 normalized 回显 | 部分成立 | `templates/` grep `to_base` 计数 0 成立；但 `internal/compile/testdata/v2ir/conformance-level2-unit-conversion/backend.ir.yaml:13-16` 与 `frontend.ir.yaml:38-40` 均含 `numeric.to_base`，且 `internal/lower/composite.go:13` 透传 | 已改证据与「跨量纲换算负例」措辞，blocking 保留 |
| 14 | GAP-0017-4 数量谓词退化 | major，建议改 expressionType | 部分成立 | `internal/pass/expand.go:149-157` default→TypeString；cel-go v0.30.0 `common/stdlib/standard.go:482-484` 有 `GreaterEqualsString` | 已改收敛建议（不推翻 §11 批准点 5，转风险交 owner），major 保留 |
| 15 | GAP-0017-5 舍入字段级覆盖 | major 缺口 | 不成立 | 既定方向「舍入归 target」；`gap.md:576-598` GAP-007 已裁「前端不做舍入，除非做了计算」；`templates/vue/target.yaml` 全文无 `numeric`（B7 的「已声明」前提不成立） | 已改判 major → minor，重写为 target 声明一致性核对 |
| 16 | GAP-0017-6 尾差分摊 | major | 成立 | `尾差` 全仓 0 命中；`分摊` 在 `docs/rfcs`/`spec`/`patterns`/`docs/patterns` 仅 `docs/patterns/document-flow.md:313`；`RFC-0017:85-87` | 无改动 |
| 17 | GAP-0017-7 聚合无量纲责任 | major | 成立 | `RFC-0017` 全文 `metric/aggregate` 0 命中；`RFC-0018:87`；`reporting.yaml:144-148` | 无改动 |
| 18 | GAP-0017-8 体量与失效锚点 | minor | 成立 | `spec/02-kernel.md:211` 才是 §2.6；`internal/pass/field_expand.go` 不存在；`schemas/business.ir.schema.yaml:266-268` 为 unit/scale；`schemas/backend.ir.schema.yaml:31` 已含 `bigint`、`templates/laravel/overlays/columns/bigint.php.jet` 已存在 | 已补 `:459` 引 `field_types_test.go:118-141` 亦失效（现为时间类型负例） |
| 19 | RFC:28 标准刻度定义 | 原文引用 | 成立 | 「以该量纲的标准单位的最小刻度为单位」 | 无改动 |
| 20 | RFC:231-234 换算式 | 原文引用 | 成立 | `value_in_base(u) = value_in(u) × to_base(u)` | 无改动 |
| 21 | RFC:425-427 还原例 | 算式不自洽 | 成立 | 原文 `1250 ÷ to_base(cs)=12` → `12 cs`，`1250 ÷ 12 = 104.17` | 无改动 |
| 22 | RFC:509 §5 仍标提议 | 已落地 | 成立 | `spec/02-kernel.md:91-158` 已写 §2.4.1/§2.4.2 | 无改动 |
| 23 | RFC:703 验收④⑤⑥ | 「只给 numeric.rounding 配突变验证」 | 部分成立 | ④ 是删 `units` 成员报 `KERN-009`（表完整性），⑤⑥ 才针对 `numeric.rounding`；三条都未涉 `to_base` | 已改措辞 |
| 24 | RFC:484-485 退回 decimal | 「RFC 恰好这么建议」 | 不成立 | 原文只允许「实际无单位（百分比、系数）」字段留 `decimal`；projected 有量纲 ea | 已改论断（该绕法违反 §4.4.4 边界） |
| 25 | RFC:7-8 只修订 quantity | 原文引用 | 成立 | 引文在 `:7`（Closes 行），`:8` 是「修订」行 | 已改 :8 → :7-8 |
| 26 | RFC:803-804 批准点 5 | 原文引用 | 成立 | 「不改 expressionType…不新增诊断码」 | 无改动 |
| 27 | RFC:138/:494 单位表不进 target | 原文引用 | 成立 | 候选 D ❌ 否决；§4.5 否证表 | 无改动 |
| 28 | RFC:564-580/:579 units 形状 | 语法引用 | 成立 | `:579 to_base: { type: integer, minimum: 1 }`；`:564-580` 量纲→成员两层 | 无改动 |
| 29 | expression.go 行号 | `internal/expression/expression.go:31-40` | 不成立 | `:31-40` 是 `Error` 结构与 `celType` 注释；`cel.StringType` 在 `:48`（`celType` 为 `:41-50`） | 已改行号（正文与缺口各一处） |
| 30 | CEL 字符串 `>=` 合法 | 推断 | 成立（机制已证） | cel-go v0.30.0 `common/stdlib/standard.go:482-484` `GreaterEqualsString`，示例 `'b' >= 'a'` | 已补证据，仍标「未见负例」 |
| 31 | templates 内 to_base 零命中 | 零命中 | 成立 | `grep -rn to_base templates/` 与 `ToBase` 均计数 0 | 无改动 |
| 32 | normalized 是唯一含 to_base 的产物 | 唯一 | 不成立 | `internal/compile/testdata/v2ir/conformance-level2-unit-conversion/backend.ir.yaml:15,30,45,60,75` 与 `frontend.ir.yaml:39,47,55,63,71` 均含 `to_base`；`schemas/capability.ir.schema.yaml:162-166` 亦要求 | 已改证据（结论「无模板消费」不变） |
| 33 | expected/backend.ir.yaml 作产物证据 | 引用 | 不成立 | 全仓 Go 代码无引用该路径；runner 比较的是 `v2GoldenDir`（`internal/conformance/runner.go:500-515`） | 已改引 v2 golden |
| 34 | 「9 条 KERN-009」 | 9 条 | 不成立 | `spec/02-kernel.md:121-129` 共 9 条 MUST 规则，其中落 `KERN-009` 的是 `:122,125,126,127` 共 4 条 | 已改为「9 条 MUST 表规则（4 条落 KERN-009）」（两处） |
| 35 | target.manifest 46-60 | 只有 rounding + scale_mode | 成立 | `schemas/target.manifest.schema.yaml:46-68`，`additionalProperties: false` | 已把范围补到 46-68 |
| 36 | README 台账口径不一 | :31 vs :65,67 冲突 | 不成立 | `docs/rfcs/README.md:31`、`:65`、`:67` 均只记 quantity，无相互冲突 | 已改为「三处都未记 money 的变化」 |
| 37 | 语料 9 处行号 | 逐条引用 | 成立 | shopex:15/17/27、infor:26、medusa:30、ledger:25/181、erpnext:54、odoo:12、erp-crm:80-81 逐条比对无误 | 无改动 |
| 38 | S1 示例 | kg/g/t 三档、逐字取自 golden | 部分成立 | golden `input/business.ir.yaml:25-40` 只有 g/kg 两档，且原文为 block 风格 | 已改「两档」「排版压成 flow 风格」 |

附注（诊断码位核对）：本报告涉及的 `KERN-009`、`PROC-001`、`EXPR-TYPE-001` 均在 `internal/diagnostic/codes.go:63,71,239` 登记为 `StatusActive`（无 PAT-* 码）；但 `KERN-009` 的注册语义仍是「field type is outside the closed type set, or target is set on a non-reference」，未覆盖它在 §2.4.1 单位表上的实际用法（`internal/bir/field_types.go:190-242` 的单位表校验全部用它，共 10 处 `add("KERN-009"`）——属码表语义漂移，计入 D6 负面，不改变 3 分。

本节小结：成立 24 / 部分成立 7 / 不成立 7；verdict 保持 `not-expressive`——GAP-0017-2（二义真值）与 GAP-0017-3（换算无消费点，`templates/` 计数 0）经复核仍成立，GAP-0017-1 亦无可放置「物料×单位→因子」的声明位。系统性两点：其一，报告多处把「某 target 没有」写成「编译器没有」（`to_base` 已进 TIR/backend IR，只是无模板消费；vue 无 `numeric` 不等于 rounding 无落点）；其二，§2 的一条取证锚点引了无代码引用的 v1 旧 golden（`conformance/level-2/unit-conversion/expected/backend.ir.yaml`），使「产物里没有 to_base」被高估。属既定产品决策误判 1 条（GAP-0017-5，已改判 minor）。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
