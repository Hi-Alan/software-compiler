# RFC-0017: Unit Table and Numeric Rounding (计量单位表 · 数值舍入)

| Field | Value |
|-------|-------|
| **Status** | `accepted`（owner 2026-10-04 批准，§11 五点全部定案） |
| **Created** | 2026-10-04 |
| **Closes** | [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §14ter Q15 补充裁决（计量单位表方向已定、载体未定）。**注意：不关闭 appendix-b X9 整体**——X9「字段类型扩展」的主 RFC 是 [RFC-0015](RFC-0015-field-type-system.md)（`accepted`），本 RFC 仅**修订其 `quantity` 分支与 `scale` 语义**，X9 仍为 `accepted` 状态 |
| **修订** | [RFC-0015](RFC-0015-field-type-system.md)（`accepted`）——修订其 `quantity` 行与 `scale` 语义 |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §2.1/§2.4/§7/§8；[level-2-profile.md](../../spec/level-2-profile.md) §8；[07-conformance.md](../../spec/07-conformance.md) |
| **Conformance** | Level 2；新增 `level2.unit_conversion`（`conformance/level-2/procurement/` 内扩或新套件，实施批次决定） |
| **Reference** | [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §14ter Q15 补充裁决 · §13 D-mig-5 · §8.6 判据；[S3-0-decisions.md](../planning/integrate-sc-mini/reports/S3-0-decisions.md) §3.2（D2） |
| **前置裁决** | owner 2026-10-04（单位表三要素 / 汇率不进编译器 / 舍入归target / `quantity` 用整数）。**本文只定载体与消费点，不推翻该裁决。** |

> **本 RFC 已于 2026-10-04 由 owner 批准，转 `accepted`。** §5 的规范变更**仍是提议**——
> 本 RFC 只**提议**改 `spec/`，**实施由另派的批次任务执行**（见 §7 批次划分）。
> 已完成的前置：**F1（`bigint` 缺 schema + overlay）已由提交 `2dae854` 关闭**，
> 故批次 2 的存储侧前置已就绪。
> **实施任务 MUST 单独派发**，不得在 S3a 里顺手实现
> （这是 [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §14ter 的原话：
> 「引入已 accepted 规范未定义的语义」）。

---

## 1. Summary

引入**一个计量单位表**（应用级声明），把 `quantity` 的 `unit` 从**不透明标签常量**
升级为**可换算的量纲引用**，并把 `quantity` 的物理存储从 `decimal(19, scale)`
改为**整数**（以该量纲的**标准单位**的**最小刻度**为单位）。

三处载体决策（本 RFC 的核心）：

| # | 决策 | 结论 | 依据 |
|---|---|---|---|
| 1 | **单位表的载体** | **BIR 应用级顶层段 `units:`**（独立文件亦可，但**不得**内联到字段、**不得**进 `target.yaml`） | §4.1 |
| 2 | **`scale` 的归属** | **降级为「单位表缺省值的字段级覆盖（override）」**；`quantity` 上不再由 `scale` 决定整数性 | §4.2 |
| 3 | **舍入的表达位** | **`target.yaml` 新增 `numeric:` 段**（含 `rounding`），且**必须同时在 `02-kernel.md` §2.4 留声明位** | §4.3 |

另登记两项与 v1 等价清单的关系（§6）。

---

## 2. Motivation

### 2.1 缺陷：`unit` 是标签，不是量纲

RFC-0015 定义的 `quantity` 只有三件事：`unit` 匹配 `^[A-Za-z0-9]{1,16}$`、必填、
物理展开为 `<name> decimal(19, scale)` + `<name>_unit varchar(16)`（常量）。

已核实的四处现状（**本RFC 的全部事实基础，逐条给出位置**）：

| # | 事实 | 位置 |
|---|---|---|
| 1 | `unit` 的 schema 描述明写 *"Unit-of-measure code, **fixed per field**"* | `schemas/business.ir.schema.yaml:151` |
| 2 | `unit` 的 pattern 是自由标签，**无任何量纲校验** | `schemas/business.ir.schema.yaml:151`；`internal/bir/field_types.go:27` |
| 3 | `quantity` 行列为 **Specified（0.3.0 + RFC-0015）**，参数为 `unit` + `scale`（缺省 2） | `spec/02-kernel.md:83` |
| 4 | 卫星列被实现显式标注为**常量** | `internal/pass/field_expand.go:9-16`（`currencySuffix` / `unitSuffix` 注释 "system-managed satellites"）；`:57-60`（`ConstValue: f.Unit`） |

**后果**：规范里**不存在任何两个单位之间可换算的机制**。
`kg` 与 `g` 是两个无关的字符串常量，编译器既不知道它们同属质量量纲，
也不知道 `1 kg = 1000 g`。RFC-0015 §3 引用的 SN-02证据
（*"Currency / Unit of Measure 表"*，`corpus/systems/servicenow.md:12`）
被读成了「存在一个 UoM **表**」，但 RFC-0015 只落了**表里的一列**。

### 2.2 缺陷：`scale` 缺省 2 与「有的单位只能是整数」冲突

`scale` 的缺省值 **2** 写在三处，且**范围上限 8**：

```
internal/bir/field_types.go:30-34
  // defaultScale is the fractional-digit default for decimal/money/quantity.
  const defaultScale = 2
  // maxScale bounds the decimal precision a business author may request.
  const maxScale = 8
```

`schemas/business.ir.schema.yaml:152` 同步写 `minimum: 0, maximum: 8` + `default 2`。

即**现行规范下每个 `quantity` 字段都默认可存 2 位小数**。而 owner 裁决
「有的单位只能是整数」（计数件 `ea`、件数 `pcs` 等——半台设备不是合法数量）。
**这两个规定直接冲突**，且RFC-0015 §4「缺点」已列过同一根源的问题：
> 「Kernel 语法增长（4 个新类型 + 3 个参数空间）。」

### 2.3 缺陷：舍入在现行规范中不存在

`quantity` 改整数后，「换算结果放不下怎么办」成为必答题。**现行规范没有任何舍入概念**：
`spec/` 全域无`rounding` 字样（`grep` 零命中），`schemas/` 无对应字段，
`02-kernel.md` §2.4 无对应行。

**若不显式登记**，实现者会各自默认：Go 侧用 `math.Round`，PHP 侧用 `round()`，
SQL 侧用 `ROUND()`——**三者对同一输入是否同结果从未核实**（§4.3.4）。

### 2.4 owner 裁决与现行规范的三处冲突（逐条已核实）

| # | 冲突 | 依据 |
|---|---|---|
| 1 | **「分类 + 换算比例」在规范中完全不存在** | §2.1 的四处事实 |
| 2 | **「有的单位只能是整数」与 `scale` 缺省 2 冲突** | §2.2 |
| 3 | **「舍入归target」是新的分层决定** | §2.3 |

---

## 3. Corpus Evidence

**本 RFC 不以语料驱动**（同 RFC-0016 §3 的理由）。规范缺陷的判定依据是
**owner 裁决与现行规范的冲突**（§2.4），语料只用于确认「单位表」这一形态在真实系统中存在。

| 观察 | 证据 | 强度 |
|---|---|---|
| 单位表是**独立于字段的表**，不是字段上的一个标签 | `corpus/systems/servicenow.md:12` SN-02：ServiceNow 有独立的 *Unit of Measure 表*（本仓语料中 RFC-0015 §3 引用的正是这条） | **convergent** |
| UoM 换算在成熟 ERP 中是「字典 + 纯函数」，**不是独立 Pattern** | `corpus/erp-crm-patterns.md:81`：*"UoM换算 \| lookup + Declared Function \|字典 + 纯函数，未必独立 Pattern"* | **convergent** |
| 金额与币种成对出现，币种是**独立参考数据** | OD-02（`corpus/systems/odoo.md:12`，Monetary = 金额+币种成对）、SF-02（`CurrencyIsoCode` 组织级常量）、SN-02 | **strong convergent**（RFC-0015 §3 已引六方） |
| 多币种汇率属**时点数据**，不进类型系统 | `corpus/erp-crm-patterns.md:80`：*"多币种 / 汇率时点 \| Kernel 类型（Money）+ snapshot \|类型在Kernel；「按哪天汇率」可进 snapshot / ledger 参数"* | **strong**（语料内证） |

**不得声称语料完备。** 未对任何外部系统的 UoM 表结构做形态统计。
本节的 4 条 strong/convergent 观察全部来自本仓 `corpus/` 已登记条目，
**未新增外部调研**。

> ⚠️ **`corpus/erp-crm-patterns.md:81` 是本 RFC 载体决策的关键证据**：
> 它把 UoM 归为「lookup + Declared Function」而非 Pattern，
> **与 §4.1「单位表不进 Pattern、只进 BIR 应用级声明」的结论一致**。

---

## 4. Design

### 4.1 决策一：单位表的载体

#### 4.1.1 候选与判据

按 [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §8.6 的判据
（**换个 target 会变吗/ 换个业务类型会变吗 / 是机制还是约定**）：

| 候选 | 载体 | 判据检验 | 结论 |
|---|---|---|---|
| **A** | **字段级内联** `conversions: {to: g, factor: 1000}` | 「1 kg = 1000 g」是**业务事实**，换个 target 不变 → 应归业务侧。字段级**满足**「业务侧」 |⚠️ 见下方致命缺陷 |
| **B** | **BIR 应用级顶层段 `units:`** | 同上，且**一次声明全局共享** | ✅ **采纳** |
| **C** | **独立 registry 文件**（如 `units.yaml`） | 同上 | ⚠️ 见§4.1.4 |
| **D** | **`target.yaml` 词汇表** | 「1 kg = 1000 g」**换个 target 不变** → 归 target 是**判据误用** | ❌ **否决**（§4.5） |

#### 4.1.2 为什么否决字段级内联（候选 A）——「量纲信息每字段重复」

字段级内联不只是啰嗦，它**在语义上就是错的**。设`Product.stock_level`
声明 `{unit: kg}`、`ProductLine.weight` 声明 `{unit: g}`，两字段内联各自的比例：

```yaml
#字段内联写法
- { name: stock_level, type: quantity, unit: kg, conversions: { g: 1000 } }
- { name: weight,      type: quantity, unit: g,  conversions: { kg: 0.001 } }
```

**三个问题**：

1. **量纲被复制 N 次**。「kg 与 g 同属mass」这一**分类事实**在每个字段各写一遍。
   两个字段若一个写`kg`、一个写`g`，编译器**无法判定它们可否相加**——
   要判定就必须做全局一致性检查，即**编译器被迫实现一个全局符号表**，
   那就是候选 B，只是被退化成了「每次使用时重新推导」。
2. **比例不自洽可表达**。上例中`kg→g = 1000` 而 `g→kg = 0.001` 是**两份独立数据**。
   若业务误写 `kg→g = 100`、`g→kg = 0.01`（不自洽），**没有任何机制能发现**。
   而单一比例（`g→kg = 0.001`）下这个错误**不可能写出来**——
   因为 kg 只需一条`to_base: 1000`，kg→g 由 g 的`to_base: 1` 反推，**恒等式由构造保证**。
3. **违反项目判据的「业务侧声明」之实质**。判据说「归 BIR 声明」，
   但 BIR 声明有两处：字段级与应用级。**判据不区分「哪一级的声明」**——
   区分这一点的不是判据本身，而是**同一事实只应有一处权威声明**（single source of truth）。

#### 4.1.3 采纳的语法

```yaml
# business.ir.yaml —— BIR 0.4（顶层新增 `units` 段）
version: "0.4"
app:
  name: procurement
  title: 采购管理

units:                      # ← 新增顶层段，应用级，可选（无 quantity 字段时可省略）
  mass:
    standard: g                       # 该量纲的标准单位（= to_base 为 1 的那个）
    members:
      - { unit: g,  to_base: 1,scale: 0 }        # 1 g   = 1 g
      - { unit: kg, to_base: 1000, scale: 0 }     # 1 kg  = 1000 g
      - { unit: t,  to_base: 1000000, scale: 0 }  # 1 t   = 1000000 g
  count:
    standard: ea
    members:
      - { unit: ea, to_base: 1, scale: 0 }        # 计数件：整数
      - { unit: cs, to_base: 12, scale: 0 }       # 1 cs（箱）= 12 ea

entities:
  - name: Product
    fields:
      - { name: stock_level, type: quantity, unit: kg }         # 不写 scale → 取单位表
      - { name: pieces,type: quantity, unit: cs, scale: 0 }     # 显式 override，与表一致
```

**字段侧语法不变**：`unit` 仍是 `^[A-Za-z0-9]{1,16}$` 的必填字符串。
**变的是它的语义**：从「不透明常量」变为「`units:` 中某个member 的 `unit` 键」。

#### 4.1.4 为什么不用独立 registry 文件（候选 C）

候选 C（`units.yaml`）与 B（顶层段）**语义完全等价**，差别只在物理位置。
**倾向B**，三条理由：

| # | 理由 | 说明 |
|---|---|---|
| 1 | **少一个必须同步的载体** | BIR 的版本门控、诊断定位、`schemas/` 与 `internal/bir/` 的一致性测试（`internal/bir/schema_consistency_test.go`）**全部只对 `business.ir.yaml` 生效**。新增文件 = 这些机制**全部要扩一遍**，而收益为零 |
| 2 | **诊断能给出单一位置** | 引用了未定义的单位时，诊断可同时给出「字段位置」与「表位置」。跨文件时只能给一个 |
| 3 | **owner 裁决的措辞是「BIR 引用的单位表」** | ADR §14ter 分层结论表的措辞是「**业务侧声明**（BIR 引用的单位表）」——「BIR 引用」指的就是BIR 内可引用的结构 |

**保留意见（人审需裁决）**：若人审倾向 C，则 §4.1.3 的 `units:` 段整体搬进
`units.yaml`，`business.ir.yaml` 加一个 `units_file: units.yaml` 指针即可，
**其余全部设计不变**。这不是阻断性选择。

#### 4.1.5 「标准单位」的定义（本 RFC 必须定案）

owner 说「以g 为标准单位则存 1000」，但**「标准单位」本身需要一个正确定义**，
否则「1 kg = 1000 g」这类换算无处落脚。

**采纳的定义**：

> 每个量纲（dimension）**有且仅有一个标准单位**（`standard`）。
> 每个成员（member）声明 `to_base`：把该单位换算成**标准单位的最小刻度**所需的整数因子。
> **换算一律通过标准单位中转**：`u → v` 等价于 `u → base → v`。

**为什么「标准单位的最小刻度」而不是「标准单位」**：
`scale` 是**每个单位自己的**属性（`kg` 可有 3 位小数），而 `to_base` 需要一个
**整数**（否则整数化后无法落地）。故 `to_base` 的语义必须是
「以**标准单位的最小刻度**为 1 的整数」，本RFC 称之为**标准刻度（base scale）**。

于是换算是纯整数运算，且**恒等式由构造保证**：

```
value_in_base(u) = value_in(u) × to_base(u)              // 正向
value_in(v)      = value_in_base(u) ÷ to_base(v)// 逆向，需舍入
value_in(v)      = value_in(u) × to_base(u) ÷ to_base(v)  // 合并
```

**收敛性检查（实施时必须校验）**：
同一量纲内`to_base` 的值必须**两两可整除或明确标注不可整除**。
若 `to_base(a) ÷ to_base(b)` 产生余数，**该转换不是无损的**，
必须由 `scale` 承担（见 §4.2）。**编译器不得静默丢弃余数。**

> ⚠️ **这个定义有一个已知代价**：选错标准单位会让某些转换变得有损。
> 例如 `count` 量纲若以 `ea` 为标准（`to_base:1`），则 `1 cs = 12 ea` 无损；
> 但若以 `cs` 为标准（`to_base:1`），则 `1 ea = 1/12 cs` **有损**。
> **故 `standard` 的选择是业务决策**，编译器只负责**校验其一致性**，
> 不代选。这与「1 kg = 1000 g 是业务事实」同一原则。

> **口径统一（D-04，Informative）：** 「`standard` 不代选」指编译器不替业务决定**哪个成员充当标准单位**；声明完成后，`to_base == 1` 的成员结构上已唯一（Kernel 规定它 MUST 恰好是 `standard`），故不存在「在多个 `to_base == 1` 成员之间代选」的空间。本代不扩字段级 `rounding` 覆盖位；同一 target 仍只有一个 `numeric.rounding`。

#### 4.1.6 `money` 的对应表（**不含汇率**）

owner 裁决第 2 条：`money` **类似**（走表 + 小数位数），但**汇率不进编译器**。
本 RFC 据此定义 `currencies` 段——它**比 `units` 少一个字段**，
这个少掉的字段就是汇率的缺席证明：

```yaml
currencies:                  # 与 units 平级的顶层段
  - { code: CNY, scale: 2 }  # 最小货币单位 = 分
  - { code: JPY, scale: 0 }  # 无小币种
  - { code: KWD, scale: 3 }  # 三位小数（ISO 4217）
```

| 项 | `units` | `currencies` | 说明 |
|---|---|---|---|
| 分组 | 按量纲嵌套 | **平铺** | 币种间**无量纲关系**（CNY 与 USD 无量纲比） |
| `to_base` | **必须** | **不存在** | **汇率字段的缺席即「编译器无法表达汇率」的结构性保证** |
| `standard` | 必须 | 不需要 | 币种的「标准单位」就是它自身的最小刻度 |
| 换算 | 支持 | **不支持** | 汇率随时点变（`corpus/erp-crm-patterns.md:80`），属snapshot / ledger |

> **⚠️ 这是本 RFC 的一个刻意设计，不是遗漏。**
> 若日后有人加`currencies[].to_base`，就等于把**固定汇率**写进编译器——
> 违反 owner 裁决第2 条。**建议在 `currencies` 的 schema 上加
> `additionalProperties: false` 并对此显式记���，使该回归不可能静默发生。**

### 4.2 决策二：`scale` 的归属变更

现状：`scale` 是**字段级参数，缺省 2，范围 0–8**（`internal/bir/field_types.go:30-34`）。
整数化后本 RFC 提议**降级它**：

| 类型 | 变更后 `scale` 的角色 | 有效值的来源 | 缺省行为 |
|---|---|---|---|
| `decimal` | **不变**（仍唯一决定精度的字段级参数） | 字段自身 | 缺省 2，范围 0–8（**不变**） |
| `money` |降级为 **override** | `currencies[code].scale` | 缺省**取币种表的 scale**（不再是无条件 2） |
| `quantity` | 降级为 **override** | `units[dim].members[unit].scale` | 缺省**取单位表的 scale**（不再是无条件 2） |

**三点须明��**：

1. **`scale` 对 `quantity` 不失效，但不再是「整数性的来源」。**
   `ea` 的单位表 `scale: 0` ⇒整数；业务若写 `scale: 2`，
   **这是合法的 override**（业务显式要求 `ea` 存 2 位小数），
   但**必须显式书写**——不写则由表决定为 0。
   → **「有的单位只能是整数」由单位表保证，而非由禁止 `scale` 保证。**
2. **override 不得超过表值？——本 RFC 提议可以，但建议报错而非静默。**
   放宽方向（`scale` 大于表值）意味着业务要存更高精度，
   物理列须用 `decimal(19, scale)` 而非 int——**这会破坏整数化**。
   **故本 RFC 提议：`money`/`quantity` 的 `scale` MUST NOT 大于表值，
   超过报`KERN-009`。** （与 `decimal` 不同，`decimal` 无单位表，故无此约束。）
3. **`money` 是否受影响：受影响，且这解决了一个悬而未决的问题。**
   D2（`S3-0-decisions.md` §3.2）把 `money` 定为「以分为单位」，
   但留下「**JPY 等无小币种货币如何表达？**」为待补参数。
   **本 RFC 由币种表回答它**：`JPY` 的 `scale: 0` ⇒ 该币种的 `money` 字段以元为单位存 int。
   **不是「所有 money 都以分为单位」，而是「以该币种的最小货币单位为单位」。**
   D2 的表述应据此细化（§7 批次 1）。

### 4.3 决策三：舍入的 target 表达位

#### 4.3.1 `target.yaml` 的 `numeric:` 段

```yaml
# templates/laravel/target.yaml
numeric:
  rounding: half_up          # 本target 的默认舍入模式
  scale_mode: from_unit_table # 整数化后scale 由表定；此键声明 target 是否尊重表值
```

`rounding` 的合法取值空间（**提议**，`half_up` 为各target 必填项）：

| 取值 | 含义 | 对应实现 |
|---|---|---|
| `half_up` | 四舍五入（0.5 → 1，**含负数**） | PHP `round($x)`（默认 `PHP_ROUND_HALF_UP`）；MySQL `ROUND()` |
| `half_even` | 银行家舍入（0.5 → 0，2.5 → 2） | PHP `round($x, 0, PHP_ROUND_HALF_EVEN)`；MySQL 无直接等价 |
| `half_down` | 五成向零| PHP `round($x, 0, PHP_ROUND_HALF_DOWN)` |
| `toward_zero` | 截断 | PHP `(int)` / MySQL `TRUNCATE()` |
| `away_from_zero` | 进位 | PHP `ceil()`/`floor()` 按符号；MySQL `CEIL()`/`FLOOR()` |
| `floor` / `ceiling` | 向下 / 向上取整 | PHP `floor()` / `ceil()` |

**依据（已实测，纠正此前文档的错误）**：

```
$ docker run --rm scc-acceptance-php:8.4 php -r '...'
round(0.5)  = 1.0    round(1.5)  = 2.0
round(2.5)  = 3.0    round(3.5)  = 4.0
round(-2.5) = -3.0   round(-1.5) = -2.0
PHP_ROUND_HALF_UP=1  PHP_ROUND_HALF_DOWN=2  PHP_ROUND_HALF_EVEN=3
```

**PHP 8.4 的 `round()` 默认就是 `PHP_ROUND_HALF_UP`（四舍五入，负数亦然）**，
与 owner 说的「一般四舍五入」**一致**。传 `PHP_ROUND_HALF_EVEN` 才是银行家舍入。

> ⚠️ **纠正一处此前文档的错误**：ADR-0001 §14ter 早期版本写
> 「PHP 5.3+ 起 `round()` 采用四舍六入五成双」——**这是错的，已实测推翻**。
> 本 RFC 不沿用该说法。
>
> ⚠️ **MySQL侧一致性未实测**：`mysql:8.0` 容器在本机起不来（OrbStack 资源限制）。
> **因此「MySQL `ROUND()` 与 PHP `round()` 对同一输入是否同结果」是推断，不是实测**。
> 见 §10未完成项。

**既然 PHP 默认已经是四舍五入，为什么还要归target？**
——理由**不是**「PHP 舍入语义特殊」（该理由已被推翻），而是三条：

| # | 真实理由 | 说明 |
|---|---|---|
| 1 | **DB 与语言是两套独立实现，一致性未核实** | 上面那项未完成的实测。**不能靠「PHP 恰好如此」当规范** |
| 2 | **舍入时机由 target 的 cast 策略决定** | `decimal(19,s)` 的 scale 在**列定义里**已固定截断行为；若 target 显式 cast，舍入发生在PHP 侧。**转换在哪一侧完成，取决于 target** |
| 3 | **中间精度策略是 target 的实现选择** | 乘除法中间结果是否保留更高精度、最终在哪一步舍入 |

#### 4.3.2 ⚠️ 必须同时补`02-kernel.md` 的声明位（否则是 GAP-006 复制品）

**这是本 RFC 最容易被忽略、后果最严重的一点。**

本仓已有多个「声明了但无消费点」的缺口，`gap.md` **GAP-006** 是其典型：
`lifecycle` 的 `terminal` 在 `patterns/registry/lifecycle.yaml:65/99` 声明为强制规则，
`internal/pattern/lifecycle.go:136-138` 的注释也说会投影成 guards，
但**突变验证证明产物逐字节不变**——声明了，对最终产物零影响。

**若本 RFC 只在 `target.yaml` 加 `numeric.rounding` 而不在 `spec/` 留声明位，
它将成为 GAP-006 的复制品。** 故本 RFC **强制**要求三处同步：

| # | 位置 | 必须新增的内容 |
|---|---|---|
| 1 | `spec/02-kernel.md` §2.4 表| 新增 `quantity` 行参数说明中的「舍入由 target 声明，见 §2.6」；新增 **§2.6 数值舍入**，声明 `numeric.rounding` 及其合法空间 |
| 2 | `schemas/business.ir.schema.yaml` | `quantity` 的 `scale` 描述改为「覆盖单位表缺省值，MUST NOT 大于表值」（**描述性**，非新字段） |
| 3 | `schemas/target.manifest.schema.yaml` | **新增 `numeric` 属性**（`rounding` 必填 + 枚举），使 `target.yaml` 的这一段**有 schema 校验** |

**并且**：按 GAP-006 的教训，实施批次**必须补一条突变验证**——
删除 `numeric.rounding` 后，**产物必须逐字节变化**；否则本节的三处声明仍是空的。

#### 4.3.3它如何「同时影响 DB cast 与 PHP 运行时」

这是本节的**机制**要求，不是要求 target 声明两个键，而是要求**一个声明有两个消费点**：

| 消费点 | 机制 | 当前状态 |
|---|---|---|
| **DB 侧cast** | `money`/`quantity` 展开为 `Type: "bigint"`（D-mig-5 §13 已定）→ **DB 侧无 scale，因而 DB 侧不产生舍入**；`decimal` 列仍由 `decimal(19, s)` 在**列定义层**截断 | `decimal.php.jet:1` `$table->decimal('{{ .Name }}', 19, {{ .Scale }})` |
| **PHP 运行时侧** | 换算/格式化时按 `numeric.rounding` 选`round()` 的mode 参数；请求入参的 decimal→int 收窄也在此侧 | ⚠️ **当前 `templates/laravel/skeleton/app/Services/CelEvaluator.php:58` 只有 `'int' => is_numeric($value) ? (int)$value : $value`，无 mode** |

**结论（重要）**：整数化后，**舍入只发生在 PHP 运行时侧**（DB 侧存 bigint，不截断）。
`numeric.rounding` 的**唯一实际消费点是 PHP 侧的收窄 cast**。
这**缩小**了该声明的作用面，但也让它**更可验证**（突变验证只需看 PHP 侧产物）。

> ⚠️ **`decimal` 不受整数化影响**，其 DB 侧截断仍在 `decimal(19,s)` 列定义里。
> `numeric.rounding` **不覆盖 `decimal`**——`decimal` 的精度由字段 `scale` 定，
> 舍入由 DB 列定义定。这是刻意的：owner 裁决只针对**单位换算**。

### 4.4 决策四：整数化的连带影响

#### 4.4.1 物理列类型变化

| 类型 | 现状（`internal/pass/field_expand.go:32-76`） | 本 RFC 之后 | 依据 |
|---|---|---|---|
| `money` | `Type: "decimal"` + `Scale` | **`Type: "bigint"`**，`Scale` 为 0；`_currency char(3)` **保留** | D-mig-5 表格第 1 行（已定） |
| `quantity` | `Type: "decimal"` + `Scale` | **`Type: "bigint"`**，`Scale` 为 0；`_unit varchar(16)` **语义变更**（见下） | 本 RFC 新增 |
| `decimal` | `Type: "decimal"` + `Scale` | **不变** | owner 裁决只涉及 `money`/`quantity` |

> ⚠️ **实施前必须核实的事实（本次起草已核实）**：
> **`bigint` 目前不是 backend IR 的合法 `type`。**
> ```
> schemas/backend.ir.schema.yaml:31
>   type: { type: string, enum: [id, string, enum, integer, boolean, reference, timestamp, decimal] }
> ```
> **枚举中无 `bigint`**，且 `templates/laravel/overlays/registry.yaml` 的
> `columns:` 段只注册了 `id/string/enum/integer/boolean/timestamp/decimal`——
> **无 `columns/bigint.php.jet` 碎片**。
> 这意味着 D-mig-5 的「展开为 `Type: "bigint"`」在backend schema 与 overlay 注册表上
> **都缺一环**。这是**范围外发现 F1**（§9），必须由实施批次补齐，
> 否则 money 整数化会**在 render 阶段硬失败**（与 RFC-0016 的 F1 同型）。

#### 4.4.2 `_unit` 卫星列的语义变更（本 RFC 必须交代）

现状：`_unit` 是**常量字符串**，值 = BIR 里写的 `unit`。
本 RFC 之后：值**仍然**是 BIR 里写的 `unit`（**这一点不变**，
`field_expand.go:100` 的 `ConstValue: f.Unit` 无需改）。

**变的是它的解读方式**：

| | 现状 | 本 RFC 之后 |
|---|---|---|
| 存储的值 | `12.5`（十进制，`decimal(19,2)`） | `1250`（整数，单位 `cs` 的最小刻度） |
| `_unit` 的值 | `cs` | `cs`（**不变**） |
| 还原为业务值 | `12.5 cs` | `1250 ÷ to_base(cs)=12` → `12 cs` |

**⚠️ 这是一个响应契约变化**（`00-decisions.md:200` 的 v1 等价清单恰好含
「quantity 的**存储与响应契约**」）——**必须登记**（§6）。

**⚠️「to_base(cs) = 12」意味着什么**：标准刻度若为 `ea`（`to_base(ea)=1`），
则 `1 cs = 12 ea` 不可逆；若标准刻度为 `cs`，则 `1 cs` 存 1、`1 ea` 存 `1/12`——**不可表示**。
**故「标准单位」的选择与「哪些单位是整数单位」必须协同设计**：
若某量纲含`cs`/`ea` 这类整倍数换算，标准单位应选**最小成员**，
使所有成员的 `to_base` 都是整数，且**逆向换算的舍入发生在业务边界而非存储层**。

#### 4.4.3 CEL 类型系统：`money` 乘积限制是否扩大

RFC-0015 §4「缺点」列了「v1 禁止 `computed`，CEL 类型系统暂不支持 `money` 乘积」。

**已核实的机制**（`internal/pass/expand.go:114-123`）：

```go
func expressionType(fieldType string) expression.Type {
    switch fieldType {
    case "integer", "reference":
        return expression.TypeInt
    case "boolean":
        return expression.TypeBool
    default:
        return expression.TypeString     // ← money / quantity / decimal / address 全落这里
    }
}
```

即**当前 `money`/`quantity` 字段在 CEL 里被当作 `string`**。
负例`negative.procurement_computed_rejected`
（`internal/bir/field_types_test.go:118-141`）断言的是
「`money` 字段声明 `computed` → `EXPR-TYPE-001`」，**因为期望类型是 string 而表达式产出非string**。

**本 RFC 的影响评估**：

| 问题 | 结论 | 理由 |
|---|---|---|
| 整数化是否**扩大**该限制？ | **是，扩大一层** | 整数化后 `money`/`quantity` 在物理层是 int，但**逻辑层仍是 `money`/`quantity`**，不是 `integer`。若把 `expressionType` 改为「整数化类型 → `TypeInt`」，则 `money` 字段**首次可参与 CEL 算术** ——这是**能力增加**，但**单位语义随即丢失**（`money(CNY) * quantity(kg)` 无意义） |
| 因此应否改 `expressionType`？ | **本 RFC 明确不改** | 改了会**静默丢失量纲**：`money * quantity` 编译通过但语义无意义。**保持 `TypeString` + `EXPR-TYPE-001` 是当前正确的选择** |
| 那限制是否「扩大」了？ | **是，但方向是「更严格」** | 整数化**没有**让 `money` 变得可算，而是**新增了一个必须解释的问题**：`money(CNY) + money(USD)` 在跨币种时无意义（同量纲不同币种）。**本 RFC 的 `currencies` 表无换算字段 ⇒ 该表达式 MUST 被拒**（理由：`EXPR-TYPE-001` 不够准确，但**不新增诊断码**——见 §11） |
| 是否需要新的诊断码？ | **不需要** | 同量纲同单位的 `money + money` 属业务逻辑，**编译器不做业务判断**；跨币种由 `currency` 常量列在业务侧约束。**沿用 `EXPR-TYPE-001`** |

**⚠️ 停止条件检查**：本节触及「需新增诊断码」的停止条件边缘。
**结论：不新增**。理由如上——新增 `EXPR-DIM-001` 会要求编译器判断量纲是否匹配，
那是**业务判断**，违反 §8.6 判据第三问（编译器不认识业务）。
**故本 RFC 在此止步，不越界。**

#### 4.4.4 与 `decimal` 的关系

`decimal` 是**无单位**的纯数值类型。它**不查`units` 表**、**不受整数化影响**、
`scale` 仍是唯一的字段级精度参数。

**这意味着 `decimal` 与 `quantity` 的边界需要说清**：
`decimal` 用于「无单位的连续量」（比率、系数），
`quantity` 用于「有单位的离散/可换算量」。
RFC-0015 §7 迁移指南第 4 步「库存/数量字段改 `quantity`」**继续适用**，
但**若该字段实际无单位（如百分比、系数），应保持 `decimal`**。

> **账本桶的加注（D-02，Informative）：** 无单位量纲的桶字段（比率、系数、纯计数余额）**可**保持 `decimal`；带单位或可换算量纲的桶**应**改用 `quantity` + `units` 表，或在该蓝本处显式登记「与 `units` 表的交互 defer」。本条只统一口径，不把 `decimal` 判为错侧，也不改任何蓝本的 Informative 状态。

### 4.5 已否证方案的记录（避免后人重复试错）

**不要重走以下四条**（前两条owner 已裁决，后两条本 RFC 已论证）：

| 方案 | 否证结论 | 依据 |
|---|---|---|
| **把汇率纳入编译器**（`currencies[].to_base` 或 `money.fx_rate`） | **owner 明示与编译器无关**。业务同时记录本币金额，按当时汇率计算 | ADR §14ter 裁决第 2 条；`corpus/erp-crm-patterns.md:80`「按哪天汇率可进 snapshot / ledger 参数」。**结构性保障**：§4.1.6 的 `currencies` schema 无 `to_base` 字段 |
| **把单位表放进 `target.yaml`** | **违反分层原则**。「1 kg = 1000 g」是**业务事实**，换个 target 不变。归 target 词汇表会让**每个 target 自带一份** ——**这正是 D-target 要消除的重复** | ADR §8.6 判据第一问；`00-decisions.md` §1 D-target |
| **字段级内联 `conversions:`** | 每字段重复量纲信息；比例可自相矛盾且无机制发现；等价于退化实现全局符号表 | §4.1.2 三条 |
| **把 `scale` 保留为唯一的整数性来源** | owner 已定「单位表带小数位数」。若 `scale` 仍是唯一来源，则 `ea`（整数单位）与 `kg`（可为小数）**无法区分**——`scale: 0` 既可表示「必须整数」也可表示「恰好不要小数」，语义重载 | ADR §14ter 裁决第 1 条 |

**补充否证（本 RFC 新增）**：

| 方案 | 否证结论 |
|---|---|
| **把 `units:` 段放进 `entity` 内**（每实体一份） | 量纲是**应用级**概念。同一应用内两个实体引用同量纲会得到两份独立副本，退化为候选 A 的问题 |
| **让 `standard`（标准单位）由编译器按「最小to_base」自动选** | 那是**代业务决策**。`count` 量纲选 `ea` 还是 `cs` 取决于业务是否需要按箱统计（§4.1.5）。编译器只校验一致性 |

---

## 5. Normative Text（历史提议；Informative — 已落地）

> **收口指针（D-47 Q1，2026-10-19）：** 本节提议文本已落地到 [02-kernel.md §2.4 / §2.4.1 / §2.4.2](../../spec/02-kernel.md) 与 [level-2-profile.md §8](../../spec/level-2-profile.md)。以下逐字提议为**历史档案（Informative）**，不得作为第二份 MUST；若与 `spec/` 正文不一致，以 `spec/` 为准。
> §5.1/§5.2 对应 `spec/02-kernel.md`；§5.3 对应 `schemas/`；§5.4 对应 `target.yaml`。

### 5.1 `spec/02-kernel.md` §2.4 表格行替换（`:83`）

**现文本（单行表格）：**

```
| `quantity` | `unit: String`（`^[A-Za-z0-9]{1,16}$`，必填），`scale`（缺省 2） | **Specified**（0.3.0 + [RFC-0015]）— 物理展开 `<name>` + `<name>_unit`（常量） |
```

**提议替换为：**

```
| `quantity` | `unit: String`（`^[A-Za-z0-9]{1,16}$`，必填，须为 `units` 表中某成员）；`scale`（**缺省取单位表的 scale**，MUST NOT 大于表值；BIR 0.4 + [RFC-0017](../docs/rfcs/RFC-0017-unit-conversion.md)） | **Specified**（0.4.0 + RFC-0015，**0.4.0 起由 RFC-0017 修订**）— 物理展开 `<name> bigint`（以标准刻度为单位）+ `<name>_unit`（常量） |
```

**同表`money` 行（`:82`）的 `scale` 说明需细化**（因币种表引入）：

```
| `money` | `currency: String`（ISO 4217 3 位大写，必填，须为 `currencies` 表中一项）；`scale`（**缺省取币种表的 scale**，MUST NOT 大于表值） | ... |
```

**表下新增一段说明（提议）：**

> `units` 与 `currencies` 是**应用级顶层声明**（BIR 0.4 新增，见 §2.4.1）。
> `unit` MUST 引用 `units` 中某量纲的某成员；引用未定义的单位 MUST 报 `KERN-009`。
> **每个量纲有且仅有一个标准单位**；成员声明 `to_base`（换算到标准刻度的整数因子）。
> 换算 MUST 经标准刻度中转：`u → v` 等价于 `u → base → v`。
>
> **`currencies` 表不含任何换算字段。** 汇率不是固定值，不得由编译器表达；
> 业务模型 SHOULD 同时记录本币金额并按当时汇率计算（快照 / ledger 机制）。

### 5.2 `spec/02-kernel.md` 新增 §2.6「数值舍入」（提议）

> **§2.6 数值舍入**
>
> **舍入规则是 target 的约定，不是编译器机制。** 编译器 MUST NOT 内建默认舍入模式。
>
> 每个 target MUST 在其 target 声明中给出 `numeric.rounding`，合法取值：
> `half_up` / `half_even` / `half_down` / `toward_zero` / `away_from_zero` / `floor` / `ceiling`。
> 缺省时 MUST 报 target 配置错误，MUST NOT 静默选取任一模式。
>
> 舍入的**执行侧由 target 的 cast 策略决定**：`money` / `quantity` 以整数存储时，
> DB 侧不产生舍入；舍入发生在运行时收窄 cast 处。
> `decimal` 的精度由列定义固定，**不受 `numeric.rounding` 影响**。
>
> **单位换算产生不可整除结果时**，MUST 按 `numeric.rounding` 处理，
> MUST NOT 静默截断或取整到最近整数以外的值。

### 5.3 `schemas/` 变更（提议）

**(a) `business.ir.schema.yaml` 新增两个顶层段**（与 `:151-152` 的 `unit`/`scale` 描述同步）：

```yaml
units:                      # 可选；无 quantity 字段时可省略
  type: object
  additionalProperties:      # 键为量纲名
    type: object
    required: [standard, members]
    properties:
      standard: { type: string }
      members:
        type: array
        minItems: 1
        items:
          type: object
          required: [unit, to_base, scale]
          properties:
            unit:    { type: string, pattern: "^[A-Za-z0-9]{1,16}$" }
            to_base: { type: integer, minimum: 1 }   # 到标准刻度的整数因子
            scale:   { type: integer, minimum: 0, maximum: 8 }
currencies:
  type: array
  items:
    type: object
    required: [code, scale]
    additionalProperties: false        # ← 汇率字段的缺席由此保证（§4.1.6）
    properties:
      code:  { type: string, pattern: "^[A-Z]{3}$" }
      scale: { type: integer, minimum: 0, maximum: 3 }
```

同时 `:151` 的 `unit` 描述由 *"Unit-of-measure code, fixed per field"*
改为 *"Quantity-only (BIR 0.4, RFC-0017). Unit-of-measure code; MUST be a member of a `units` dimension."*；
`:152` 的 `scale` 描述注明 *"...default: the unit table's scale (BIR 0.4+)"*。

**(b) `target.manifest.schema.yaml` 新增 `numeric` 属性**：

```yaml
numeric:
  type: object
  required: [rounding]
  properties:
    rounding:
      type: string
      enum: [half_up, half_even, half_down, toward_zero, away_from_zero, floor, ceiling]
    scale_mode:
      type: string
      enum: [from_unit_table, from_field]
```

### 5.4 `target.yaml` 变更（提议）

见 §4.3.1。`rounding` **必填**，无缺省（理由见 §5.2）。

---

## 6. 与 v1 等价清单的关系（**已批准的 v1→v2 变化**）

`00-decisions.md:200` 的 v1 等价清单原文：

> 「v1 等价包括生命周期独立 transition 路由、直接更新状态的拒绝规则、分页 envelope、CEL、关系、权限以及 **decimal/money/quantity/address 的存储与响应契约**；不得等 S5b 或 Gin 新增任务才处理。」

**本 RFC 改变了这份契约**（存储 + 响应 + 卫星列解读）。
ADR-0001 §14「Q15/Q16 与「v1 等价清单」的关系」（`:1548-1553`）已指出这一点：

> 「本轮裁决**改变了这份契约**（整数化 + 单位表 + 舍入归 target），
> 因此**必须在 S0-adr 中登记为「已批准的 v1→v2 变化」**……
> D2 的 `money` 改 int 已是同类登记（见 §13 D-mig-5），**本轮两项需并列登记**。」

### 6.1 沿用 D-mig-5 的格式（先例）

`ADR-0001` §13 **D-mig-5**（`:1104`）的格式为：标题行（含「**已批准的 v1→v2 变化**」标记）→
**背景** → **决策** → **依据** → 显式偏离告警 → **影响面**（编号表，含归属列）→ **后果**。

**本 RFC 提议按同格式新增 D-mig-7**（`ADR-0001` §13 内，编号待人审确认）：

> #### D-mig-7 D-unit：计量单位表 + `quantity` 整数化（**已批准的 v1→v2 变化**）
>
> **背景**：BIR 0.3 的 `quantity` 展开为 `decimal(19, scale)` + 单位常量列（RFC-0015）。
> owner 裁决改为整数存储 + 应用级计量单位表（含量纲、换算比例、小数位数），舍入归 target。
>
> **决策**：`quantity` 以**标准刻度**（标准单位的最小刻度）为单位的整数存储；
> 单位表为**应用级 `units:` 段**；`scale` 降级为覆盖单位表缺省值；
> `money` 同理走 `currencies:` 表（含小数位数，**不含汇率**）；
> 舍入规则由 target 的 `numeric.rounding` 声明。
>
> **依据**：owner 裁决 2026-10-04（ADR-0001 §14ter Q15 补充裁决）；分层判据 §8.6；
> D-mig-5（D2，`money` 改 int）。
>
> ⚠️ **这是对 `00-decisions.md` §12 的已批准偏离，必须显式登记。**
> §12 写「v1 等价包括 decimal/money/quantity/address 的**存储与响应契约**」，
> 而本裁决**改变了该契约**。**本节即为该登记。**
>
> **影响面**：

| # | 受影响处 | 现状 | 需改为 | 归属 |
|---|---|---|---|---|
| 1 | `schemas/business.ir.schema.yaml:151-152` | `unit` 自由标签、`scale` 缺省 2 | 加 `units:`/`currencies:` 段；`unit` 须引用表项 | S4 RFC 批次 1 |
| 2 | `spec/02-kernel.md:83` | `quantity` 列为 `decimal(19, scale)` | 改 `bigint` + 新增 §2.6 舍入声明位 | S4 RFC 批次 1 |
| 3 | `schemas/target.manifest.schema.yaml` | 无 `numeric` | 新增 `numeric` 属性（`rounding` 必填） | S4 RFC 批次 1 |
| 4 | `internal/bir/field_types.go:30-34` | `defaultScale = 2`、`maxScale = 8` | `quantity`/`money` 的缺省改为查表；校验 override ≤ 表值 | S3a-4 |
| 5 | `internal/pass/field_expand.go:32-76` | `money`/`quantity` 展开为 `Type: "decimal"` + `Scale` | 展开为 `Type: "bigint"` | S3a-4 |
| 6 | `schemas/backend.ir.schema.yaml:31` | `type` 枚举**无 `bigint`** | 增补 `bigint`（否则 render 硬失败，见 §9 F1） | S3a-4 |
| 7 | `templates/laravel/overlays/registry.yaml` | `columns:` 无 `bigint` | 新增 `columns/bigint.php.jet` | S3a-4 |
| 8 | `templates/laravel/skeleton/app/Services/CelEvaluator.php:58` | `(int)$value` 无舍入 mode | 按 `numeric.rounding` 传 mode | S3a-4 |
| 9 | `conformance/level-2/procurement/expected/` | golden 断言 `decimal(19,2)` | 改断言 `bigint` + 新增换算负例 | T12a |
| 10 | `examples/procurement/acceptance/GeneratedProcurementTest.php` | 断言 `100.50` / `50.00` 形态 | 断言 `10050` / `50`（`ea` 为整数单位）；**必然的断言改写** | T12a |

> **与 D-mig-5 的关系**：D-mig-5 只覆盖 `money` 改int（第 1、2、5 项）。
> 本 RFC **并列登记**，并**新增**第 3、4、7、8 项（单位表、`numeric` 段、
> `bigint` 片段、舍入 mode）。**D-mig-5 的第 2 项「需定 int 位宽」由本 RFC 回答为 `bigint`**
> （与 `S3-0-decisions.md` §3.2 的建议一致），**D-mig-5 的「JPY 如何表达」由 `currencies` 表回答**。

### 6.2 三点须向人审明说

| # | 事项 | 说明 |
|---|---|---|
| 1 | **`decimal` 未变** | v1 契约中 `decimal` 的部分**不受本 RFC 影响**。T12a 不应把 `decimal` 判为回归 |
| 2 | **`money` 的变化被登记两次**（D-mig-5 + 本 RFC），**不是重复登记** | D-mig-5 覆盖「改 int 存最小货币单位」；本 RFC 新增「最小货币单位由币种表决定」（JPY scale 0 / KWD scale 3）。**两者是不同的契约变化** |
| 3 | **响应契约的变化方向是「值变小」** | `100.50 CNY` → `10050`；`50.00 ea` → `50`。**这是契约破坏性变化**，T12a 必须改断言而非放宽 |

---

## 7. 实施任务拆分

**归属S4（规范）+ S3a-4（实现）**，分三批，每批可独立验收。

### 批次 1 — 规范变更（本 RFC 转 `accepted` 后）

| 项 | 内容 |
|---|---|
| 范围 | `spec/02-kernel.md` §2.4 表格行（`:82`/`:83`）+ 新增 §2.6；`schemas/business.ir.schema.yaml` 新增 `units`/`currencies` + `:151-152` 描述；`schemas/target.manifest.schema.yaml` 新增 `numeric` |
| 不含 | 任何 Go 代码；`internal/bir/field_types.go` |
| 验收 | ①`02-kernel.md` §2.4 与 §2.6 无矛盾；②`schemas/` 与 `internal/bir/schema_consistency_test.go` 的漂移守卫**仍通过**（新增字段须同步 Go 侧解析）；③**`bigint` 是否需进 `backend.ir.schema.yaml:31` 在本批次确认**（§4.4.1） |
| 回退 | revert 单个 commit |

### 批次 2 — 实现 + 配套测试

| 项 | 内容 |
|---|---|
| 范围 | `internal/bir/field_types.go`（查表 + override 校验）；`internal/pass/field_expand.go`（bigint 展开）；`schemas/backend.ir.schema.yaml` + `templates/laravel*/overlays/registry.yaml` +新增 `bigint.php.jet`；`CelEvaluator.php:58` 舍入 mode |
| 不含 | `expressionType`（`expand.go:114-123`）——**本 RFC 明确不改**（§4.4.3）；`decimal` 的任何路径 |
| 验收 | ①`go build ./...` 绿；②`scc conformance` **44/44**、exit 0；③`go test ./...` **0 处失败**；④**突变验证**：删除 `units:` 中一个成员 → 引用它的字段 MUST 报 `KERN-009`；⑤**突变验证**：删除 `numeric.rounding` → target 配置 MUST 报错；⑥删除 `numeric.rounding` → **产物 MUST 逐字节变化**（GAP-006 教训，§4.3.2） |
| 回退 | revert；因无 BIR 引用 `units:`/`currencies:`，revert 后 conformance仍 44/44 |

### 批次 3 — 负例与golden（T12a 范畴）

| 项 | 内容 |
|---|---|
| 范围 | `conformance/level-2/procurement/` 负例（未知单位 → `KERN-009`；`scale` 超表值 → `KERN-009`；跨量纲换算 → 拒绝）；golden 更新为 `bigint`；acceptance 断言改写（§6.1 第 9、10 项） |
| 验收 | 新增 `level2.unit_conversion` 检查名；**断言不得放宽**（`100.50` → `10050` 是改断言，不是删断言） |

---

## 8. Test Plan

| 阶段 | 测试 | 命令/文件 |
|---|---|---|
| **Bir 正例** | `units:` 声明后 `quantity` 引用合法单位 → 通过 | `internal/bir/field_types_test.go`（新增） |
| **Bir 负例** | `unit` 未在表中 → `KERN-009` | 同上（新增） |
| **Bir 负例** | `quantity` 的 `scale` > 表值 → `KERN-009` | 同上（新增） |
| **Bir 负例** | `currencies[].to_base`（汇率字段）→ MUST 被 schema 拒绝 | `schema_consistency_test.go` + schema 校验 |
| **负例** | 换算不可整除且 `scale` 不足以容纳 → MUST 按 `numeric.rounding`，MUST NOT静默 | 新增 |
| **突变验证** | 删 `units:` 成员 → 诊断变化 | 手工（同 GAP-006 方法） |
| **突变验证** | 删 `numeric.rounding` → **产物逐字节变化** | 手工（**GAP-006 教训，必做**） |
| **Lower 展开** | `money`/`quantity` → `bigint` + 卫星列 | `internal/pass/field_expand_test.go` |
| **Golden** | procurement backend IR：`decimal(19,2)` → `bigint` | `conformance/level-2/procurement/expected/` |
| **Target** | 缺 `numeric.rounding` → 编译失败 | `internal/render/pipeline/`（新增） |
| **端到端** | acceptance 断言整数形态 | `examples/procurement/acceptance/GeneratedProcurementTest.php` |

---

## 9. Findings（范围外，仅记录）

| # | 发现 | 位置 | 归属建议 |
|---|---|---|---|
| **F1** | **`bigint` 不是 backend IR 的合法列类型。** `schemas/backend.ir.schema.yaml:31` 的 `type` 枚举为 `[id, string, enum, integer, boolean, reference, timestamp, decimal]`，**无 `bigint`**；`templates/laravel/overlays/registry.yaml` 的 `columns:` 段同样只注册到 `decimal`，**无 `bigint.php.jet` 碎片**（目录实测只有 `boolean/enum/id/string/decimal/foreignId/integer/timestamp` 8 个）。⇒ **D-mig-5 决策 1「展开为 `Type: "bigint"`」在 schema 与 overlay 两处都缺一环**，直接实施会在 render 阶段硬失败（与 RFC-0016 的 F1 同型：preflight `Resolve` 失败） | `schemas/backend.ir.schema.yaml:31`；`templates/laravel/overlays/registry.yaml:22-28` | **S3a-4**（批次 2 范围内，已列入 §6.1 第 6、7 项）。**不属本 RFC 的规范变更，故只在 RFC 中登记为受影响处** |
| **F2** | **`decimal` 列的 scale 在 DB 侧被列定义固定，PHP 侧无对应消费点。** `templates/laravel/overlays/columns/decimal.php.jet:1` 是 `$table->decimal('{{ .Name }}', 19, {{ .Scale }})`，而 `internal/render/pipeline/crud_backend_vm.go` 中 **`Scale`/`numeric` 零命中**（本次实测）⇒ **DB 侧截断行为无人声明、无人测试**。这与 §4.3.2 的 GAP-006 是**同一类缺口**，但对象是 `decimal` 而非 `quantity` | `templates/laravel/overlays/columns/decimal.php.jet:1`；`crud_backend_vm.go`（零命中） | 独立短任务。**本 RFC 只处理 `money`/`quantity` 的舍入声明位，不顺带修 `decimal`**（§4.4.4） |
| **F3** | **`quantity` 的 CEL 限制由 `expressionType` 的 `default → TypeString` 实现，而非显式规则。** `internal/pass/expand.go:114-123` 让 `money`/`quantity`/`decimal`/`address` **全部**落`TypeString`。这意味着 **`decimal` 字段也不能参与 CEL 算术**——而 `decimal` 是最该能算的（无单位）。RFC-0015 只登记了「money 乘积」这一个症状，**未指出 `decimal` 同样被排除** | `internal/pass/expand.go:114-123`；`internal/bir/field_types_test.go:118-141` | **不属本 RFC**（本 RFC §4.4.3 明确不改 `expressionType`）。建议独立 RFC：`decimal` 应映射 `TypeDecimal`，`money`/`quantity` 保持受限 |
| **F4** | **`money` 的 `_currency` 卫星列在 v1 契约中允许被写入后被忽略。** `GeneratedProcurementTest.php:54-79` 显式断言「客户端传 `credit_limit_currency: 'XXX'` 被静默忽略」。**静默忽略输入**是可疑的契约：客户端拼错币种码不会报错 | `examples/procurement/acceptance/GeneratedProcurementTest.php:70-78` | 独立短任务。**本 RFC 不改**（卫星列的 `const_value` 机制是 RFC-0015 的正确设计，问题在**容错策略**） |

---

## 10. 已实测 / 仍是推断

**这一节是本 RFC 的诚实性清单。任何未实测项都不得在实施时当作已知事实。**

### 10.1 已实测（本机亲跑，可复现）

| # | 事实 | 手段 |
|---|---|---|
| 1 | **`scc conformance` 44/44 通过，exit 0** | `go build -o /tmp/scc-r17 ./cmd/scc && /tmp/scc-r17 conformance`；含 `level2.endpoint_identity_key` + `level2.lifecycle` |
| 2 | **`go test ./...` 0 处失败** | 同上工作区。**这是首次全绿基线** |
| 3 | **PHP 8.4 `round()` 默认四舍五入** | `docker run --rm scc-acceptance-php:8.4 php -r '...'`；`round(2.5)=3.0`、`round(-2.5)=-3.0`、默认 `PHP_ROUND_HALF_UP` |
| 4 | **`bigint` 不在 backend schema 的 `type` 枚举中** | `schemas/backend.ir.schema.yaml:31` 逐字读取 |
| 5 | **`bigint` 无 overlay 列碎片** | `ls templates/laravel/overlays/columns/` → 8 个碎片，无 `bigint` |
| 6 | **`CrudBackendVM` 中 `Scale`/`numeric` 零命中** | `grep -n "numeric\|Scale\|decimal" internal/render/pipeline/crud_backend_vm.go` → 空 |
| 7 | **`scale` 缺省 2、上限 8 的常量位置** | `internal/bir/field_types.go:30-34` 逐字读取 |
| 8 | **`expressionType` 让 4 种复合类型全落 `TypeString`** | `internal/pass/expand.go:114-123` 逐字读取 |
| 9 | **语料已把 UoM 归为「lookup + 纯函数，非 Pattern」** | `corpus/erp-crm-patterns.md:81` |
| 10 | **语料已把汇率时点归为 snapshot/ledger** | `corpus/erp-crm-patterns.md:80` |

### 10.2 仍是推断（**实施前必须补测**）

| # | 推断 | 为何未实测 | 影响 |
|---|---|---|---|
| **1** | **MySQL `ROUND()` 与 PHP `round()` 对同一输入同结果** | **`mysql:8.0` 容器在本机起不来**（OrbStack 资源限制，容器无法启动）。lead 亲试失败 | **这是「舍入归 target」最强的一条理由，却恰是唯一未实测的**。⚠️ **本 RFC 不声称两者一致，也不声称不一致**。§5.2 要求 target 显式声明，正是为了**不依赖这个未验证的假设** |
| **2** | MySQL 的 `half_even` 无直接等价 | 同上 | `numeric.rounding` 的 `half_even` 取值在 MySQL侧如何表达**待测** |
| **3** | `decimal(19, s)` 的 DB 侧截断行为 | 同上 | 关系到 §4.3.2「DB 侧不产生舍入」这一表述的准确性。⚠️ 整数化后 DB 侧存 bigint，该表述**对 `money`/`quantity` 成立**，但对 `decimal`（F2）**未验证** |
| **4** | 「int 存`cs` 这类 12 进 1 的单位，响应契约变化方向是值变小」 | 逻辑推演，非实测 | §6.1 第 10 项的 acceptance 改写依赖它。**推演依据**：`_unit` 值不变（`field_expand.go:100`），主列除以 `to_base`。**实施时须实测确认** |

> **教训（沿用 ADR-0001 §14ter 的记录）**：断言「某语言的内置函数是某语义」
> 前必须实测。上一轮凭印象写「PHP 用银行家舍入」被一次 `docker run php -r` 推翻。
> **本 RFC 的 `numeric.rounding` 合法空间因此不写死任何语言的具体函数名**——
> 只写**语义**（`half_up` / `half_even` / …），由各 target 自行映射到本语言实现。

### 10.3 未完成项

| # | 未完成 | 原因 |
|---|---|---|
| 1 | MySQL 侧舍入一致性实测 | `mysql:8.0` 起不来（OrbStack 资源限制） |
| 2 | `numeric.rounding` → 各 target 具体函数的映射表 | 依赖 #1；且属S3b（target 词汇表） |
| 3 | `standard`（标准单位）选择的业务侧指导 | 本 RFC 只定义机制与校验，**不代选**（§4.1.5） |
| 4 | `half_even` 在 DB 侧的等价实现 | 依赖 #1 |
| 5 | 单位表是否需要 `to_base` 之外的派生单位（如 `km/h` 的复合量纲） | **未讨论**。本 RFC 只处理单一量纲的线性换算。复合量纲（速度、浓度）是**后续 RFC 候选** |

---

## 11. Decision Record

### ✅ 已批准（owner，2026-10-04）

**五点全部定案**：

1. **单位表载体 = BIR 应用级顶层段 `units:`**（§4.1.3）——备选是独立文件
   `units.yaml`（§4.1.4，语义等价，改动极小）。
2. **「标准单位」定义 = 量纲内唯一 `standard` + 成员 `to_base`（到标准刻度的整数因子）**，
   换算 MUST 经标准刻度中转（§4.1.5）。
3. **`scale` 降级为 override，且 MUST NOT 大于表值**（§4.2）。
   ⚠️ 「大于时报错」这一条是**新增约束**（`decimal` 不受约束）——**已批准**。
4. **`target.yaml` 的 `numeric.rounding` 必填、无缺省**，且**必须同步在
   `02-kernel.md` 新增 §2.6 声明位**（§4.3.2）——否则是 GAP-006 复制品。
5. **不改 `expressionType`**，`money`/`quantity` 在 CEL 中保持 `TypeString` +
   `EXPR-TYPE-001`（§4.4.3）。**不新增诊断码**。

### 已由 owner 裁决、不再待议（2026-10-04，本 RFC 的前提）

- **计量单位表含三部分**：量纲分类 / 换算比例 / 小数位数（默认 2，**有的单位只能是整数**）。
- **汇率不进编译器**：业务同时记录本币金额，按当时汇率计算。
- **舍入归 target**（但依据是「舍入时机与执行侧由 cast 策略决定」，
  **不是**「PHP 舍入语义特殊」——后者已被实测推翻）。
- **`quantity` 用整数**。

### 范围外发现的处置（owner 2026-10-04）

| # | 发现 | 处置 |
|---|---|---|
| **F1** | `bigint` 缺 schema + overlay 碎片，阻塞 D-mig-5 | ✅ **已关闭**——提交 `2dae854`（`toMigTable` +2 行、两 target registry 与碎片、变异验证测试）。**批次 2 的存储侧前置已就绪** |
| **F3** | `decimal` 也被 CEL 排除（比 RFC-0015 登记的 money 乘积更根本） | 建议**另立 RFC**，本 RFC 不扩大范围 |
| **F2** | `decimal` 的 DB 侧截断无声明无测试 | 建议独立短任务 |
| **F4** | `_currency` 允许写入后静默忽略 | 建议独立短任务 |
| **F-3**（bigint 任务发现） | `backend.ir.schema.yaml` **无守卫测试**——往枚举加渲染器不认的类型无测试变红 | 建议独立短任务；**根治需加「schema 枚举 ⊆ switch 分支」单向守卫** |
| **F-4**（bigint 任务发现） | 全仓 44 个 Go 文件 gofmt 不干净 | 建议另开归一任务 |

### 仍需实施批次解决的前置

| 项 | 归属 |
|---|---|
| **MySQL `ROUND()` vs PHP `round()` 行为是否一致** | **未实测**（`mysql:8.0` 容器在本机起不来）。批次 2 或 3 须在能跑 MySQL 的环境补测；**本文既未声称一致也未声称不一致** |
| `rounding` 取值 → 各 target 语言函数的映射表 | 批次 2（`CelEvaluator.php:58`） |
| `half_even` 的 DB 侧实现 | 批次 2 |
| **复合量纲**（速度 = 距离/时间、浓度 = 质量/体积） | **本 RFC 未讨论**——只处理单一量纲线性换算，建议后续 RFC |


---

## 12. References

| 链接 | 说明 |
|---|---|
| [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §14ter Q15 补充裁决 | owner 裁决原文（单位表三要素 / 汇率 / 舍入） |
| [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §13 D-mig-5 | `money` 改 int 的 v1→v2 登记先例 |
| [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §8.6 | 分层判据（本 RFC §4.1 的依据） |
| [RFC-0015](RFC-0015-field-type-system.md) | 被本 RFC 修订的字段类型系统 |
| [02-kernel.md](../../spec/02-kernel.md) §2.4 | 字段类型表（`:83` 为 `quantity` 行） |
| [00-decisions.md](../planning/integrate-sc-mini/00-decisions.md) §12 | v1 等价清单（`:200`） |
| [S3-0-decisions.md](../planning/integrate-sc-mini/reports/S3-0-decisions.md) §3.2 | D2（`money` 改 int）及其两个待补参数 |
| [gap.md](../gap.md) GAP-006 | 「声明了无消费点」的缺口先例（§4.3.2 的依据） |
| [corpus/erp-crm-patterns.md](../corpus/erp-crm-patterns.md) §4 | UoM 归「lookup + 纯函数」；汇率归 snapshot |
| `internal/bir/field_types.go:30-34` | `defaultScale = 2` / `maxScale = 8` |
| `internal/pass/field_expand.go:32-76` | `money`/`quantity` 当前展开为 `decimal(19, scale)` |
| `internal/pass/expand.go:114-123` | `expressionType` 的 `default → TypeString` |
| `templates/laravel/overlays/columns/decimal.php.jet:1` | DB 侧 scale 固定点 |
| [起草报告](RFC-0017-draft-report.md) | 单位表载体论证 · 硬闸门结果 |