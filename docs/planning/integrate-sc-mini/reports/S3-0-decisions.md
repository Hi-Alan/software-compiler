# S3-0 人审裁决记录

- **裁决日期**：2026-10-03
- **裁决人**：项目所有者
- **记录人**：lead agent
- **依据**：[`S3-0-estimate.md`](S3-0-estimate.md) §10.1（D1–D10）、§7.3（V1–V7）、§10.4（lead 复核更正）
- **状态**：技术面已裁决，业务语义部分待补充

本文件是 S3-0 报告 §10.1 决策表的**裁决结果**。S0-adr 与 S3a 以此为准。

---

## 1. 裁决结果总表

| ID | 裁决 | 状态 |
|---|---|---|
| **D1** | 分层：CEL 表达式与结构化谓词**同时支持** | ✅ 已裁决 |
| **D2** | **`money` 用 int 存储**（以分为单位），前端用专门组件编辑与展示，无需 SQL 换算，且消除浮点运算问题 | ✅ 已裁决（实施约束见 §3.2） |
| **D4** | 同意报告建议：CapIR 保留完整 provenance，v2 TIR 层加可选旁挂 trace | ✅ 已裁决 |
| **D5** | 收款额累计进订单已收额 | ✅ 已裁决（范围见 §3.6） |
| **V1** | 令牌/密码类**业务内置不可输出**（与权限无关）；其余与运行时授权有关。**采纳显式标记，并采用 sc-mini 的两层可见性模型** | ✅ 已裁决（评估见 §3.3） |
| **V7** | 卫星常量键**需要输出** | ✅ 已裁决 |
| **D3** | `Validatable` **暂不删除** | ✅ 已裁决 |
| **D8** | 由 lead 给建议（见 §4） | ⏳ 待裁决 |
| **D7** | 后续实现，登记到 `gap.md` | ✅ 已裁决（转为 gap） |
| **D6 / V2 / V3** | 未单独裁决，归入 D8 打包（见 §4） | ⏳ 待裁决 |

**D7 已转为 gap 登记**，不再是 S3d 的前置阻塞——但 T12a 落地时必须补上执行入口（见 §3.5）。

**D5 的范围收窄（owner 纠正）**：owner 指出「业务类的决策与编译器无关，不应在目前决策并实现」。
据此本轮**移除**原 §5 中的退款/负数场景表——那是财务与产品决策，需在专门的业务专题中定。
编译器本轮只需保证 `received_cents` 这类累计字段**可表达、可累加**，
具体「退���如何处理」不进入本计划（见 §3.6）。


---

## 2. 已裁决项的实施约束

### 2.1 D1：CEL 与结构化谓词并存

裁决为「同时支持」，与 `00-decisions.md` §1 的 D-expr 判据一致：

| 判据 | 承载 |
|---|---|
| 只在一个运行时求值 | **CEL**（BIR 级 invariant、后端 422 校验） |
| 必须同时编译进多种语言（前端 + SQL + 后端 guard） | **结构化闭集谓词**（`tir.Guard`） |

**实施约束**：

1. TIR 需**同时**保留 CEL 字符串承载与结构化谓词承载两种形态，二者不可互相替代。
2. 走前端可见的那批（`validation`、`field-security.when`）**必须**走结构化谓词——
   CEL 无法编译到前端 disabled 态。这是 D1 分层的主要受益点。
3. CEL 用在需要前端可见的位置时，**必须**发投影降级诊断
   （`EXPR-PROJ-001` / `CAP-PROJ-001`），不得静默丢弃。
4. `crud_backend_vm.go:176-191` 的 `phpParamMap` 在 Go 里拼 PHP 数组字面量
   （`'name' => 'int'`），**违反 D-target 决策**「不在 Go 里拼 PHP 字面量」。
   迁到 S3b 时必须改为 target 词汇表声明。

> **待 S3a 首批确认**：「走前端可见」的具体清单。裁决给了原则，名单需在 S3a-0
> 盘点 `validation` / `field-security` 的每条约束后确定。

### 2.2 D4：provenance 分层承载

- **CapIR 层**：保留完整 provenance。
- **v2 TIR 层**：新增**可选**旁挂 trace 文件，不污染 TIR 本体。
- **依据**：`PROC-TRACE-001` 是 `spec/06-processing-and-diagnostics.md` §7.1 的
  Level 1 正式条款，且 `internal/conformance/traceability_test.go:23` 有
  `TestTraceabilityMandatory` 强制；`internal/tir/types.go` 现有 23 处 `Source` 字段。
- **约束**：旁挂方案**不得**削弱 `PROC-TRACE-001` 的可执行性。若 S3a 发现
  旁挂后 traceability 测试无法覆盖，等价性须重新论证。

---

## 3. 需要解释的三项

### 3.1 V7 解释：卫星常量键是什么，何时出现在响应中

**术语澄清**：「卫星常量键」是 S3-0 报告为 BIR 0.3 复合字段类型起的简称，
对应代码里的 `satellite`（见 `internal/pass/field_expand.go:29-31` 的注释
「the main column plus satellites」）。它不是「只读」的意思，而是**一个逻辑字段
在物理层拆成多列后，那些承载固定语义、不承载业务数值的附属列**。

#### 展开规则（`compositeColumns`，`field_expand.go:32-76`）

BIR 0.3 的四种复合类型展开为物理列：

| BIR 类型 | 物理列 | 说明 |
|---|---|---|
| `decimal` | `<name>` | 单列，无卫星 |
| `money` | `<name>` + `<name>_currency` | 主列存金额，`_currency` 存币种（`string`，宽 3） |
| `quantity` | `<name>` + `<name>_unit` | 主列存数量，`_unit` 存单位（`string`） |
| `address` | `<name>_line1` … 共 6 个 | 六子字段收敛，无「主列」 |

#### 何时出现在响应中

**只要 BIR 里声明了 `money` 或 `quantity` 字段，卫星键就无条件出现在 API 响应里**——
不是按角色、不是按请求、也不是按授权过滤。

机制：`compositeKeys`（`field_expand.go:117-123`）对 money 返回
`[f.Name, f.Name+"_currency"]`、对 quantity 返回 `[f.Name, f.Name+"_unit"]`；
`field_expand.go:121` 的注释明确这些是「the flat form keys a BIR 0.3 field
occupies in the frontend payload」。

**实测证据**（`conformance/level-2/procurement`，6 个卫星键全部在响应里）：

| 字段 | 主键 | 卫星键 |
|---|---|---|
| `Product.list_price` | `list_price` | `list_price_currency` |
| `Product.stock_level` | `stock_level` | `stock_level_unit` |
| `PurchaseOrderLine.qty` | `qty` | `qty_unit` |
| `PurchaseOrderLine.unit_price` | `unit_price` | `unit_price_currency` |
| `PurchaseOrder.order_total` | `order_total` | `order_total_currency` |
| `Supplier.credit_limit` | `credit_limit` | `credit_limit_currency` |

**同时它们也是物理列**——`currency` 出现在 migration 的建表语句里。
即：卫星键既是 API 响应键，也是数据库列。

#### 裁决

**卫星常量键需要输出**（owner，2026-10-03）。

与 BIR 0.3 的设计一致：`money` 语义上就包含币种，`quantity` 包含单位，
卫星键是类型定义的一部分，不是可裁剪的附加物。前端渲染金额必须知道币种。

**实施约束**：

1. 卫星键**无条件进入** `Resource.Fields` 与响应，**不进入** DP 的授权分拣
   ——它与 §3.3 的运行时授权无关，是类型的一部分。
2. 涉及 D2 的 int 存储后，`_currency` 列的类型与宽度需重新确认
   （当前 `field_expand.go:47` 声明 `string` + `Max: 3`，与 int 存储无冲突）。
3. 卫星键的**存储**仍是物理列（migration 里可见），这一点不变。

### 3.2 D2 解释与约束：「尽量不使用 decimal，金额用分为单位」

裁决已定，但**它与当前 BIR 0.3 的设计有张力**，实施前需明确约束。

#### 现状

BIR 0.3 有四种复合类型，其中 `decimal` 是**基础数值类型**，`money` 展开为
`decimal(19, scale)` + 币种列。`money` 底层就是 decimal——RFC-0015 定义的
`decimal(19, scale)`，scale 默认 2、上限 8（`internal/bir/field_types.go:31,132`）。

#### 裁决

**`money` 类型使用 int 存储，以分为单位**（owner，2026-10-03）。三条理由：

1. 前端编辑与展示使用**专门的金额组件**，无需在 SQL 层换算；
2. 彻底消除浮点运算问题（金额加总不再有精度漂移）；
3. `json_encode` 对整数的输出是确定的，规避了 S3-0 报告 F5 那个未实测的 JSON 序列化风险。

**这是一次存储契约变更**，不是补丁。影响面（需 S3a 逐项落地）：

| # | 受影响处 | 现状 | 需改为 |
|---|---|---|---|
| 1 | `internal/pass/field_expand.go:35-50` | `money` 展开为 `Type: "decimal"` + `Scale` | 展开为 `Type: "bigint"`，**币种列保留** |
| 2 | `internal/bir/field_types.go:31,132` | `FieldScale` 默认 2、上限 8 | int 存储下 scale 失去意义；但需定 int 位宽（见下） |
| 3 | `crud_backend_vm.go:332-334` 的 `casts` | 只对 `enum` 加 cast | **`money` 需显式声明为整数类型**，否则 PHP 侧会当字符串或浮点处理 |
| 4 | `crud_backend_vm.go:180` 的 `phpParamMap` | 把 CEL 变量映射到 `'decimal'` 等 | 映射到 `'int'`，否则 CelEvaluator 类型强转错误 |
| 5 | `examples/procurement` acceptance 断言 | 断言金额为 `123.45` 形态 | 断言 `12345`；**这是必然的断言改写** |
| 6 | `docs/rfcs/RFC-0015` 字段类型系统 | `money` → `decimal(19,scale)` + 币种 | 需出修订（RFC-0015 已 accepted，改它需走 RFC 流程） |

**需要你补充的两个参数**：

- **int 位宽**。当前 `decimal(19,2)` 可存 17 位整数部分。改 int 后需定：
  - `int`（MySQL `INT`，最大 2147483647）→ 最大约 **2147 万元**，不够；
  - `bigint`（最大 9223372036854775807）→ 最大约 **9223 万亿元**，够绝大多数场景。
  - **建议 `bigint`。**
- **非「分」单位怎么办**。`quantity`（数量）也用 int 吗？JPY 等无小币种的货币如何表达？
  若 BIR 仍要求 `money` 声明 scale，「以分为单位」是 scale=2 的特例；
  若放弃 scale，则 `money` 与 `int` 的差别只剩币种列。

> **与已定决策的关系**：`00-decisions.md` §12 写「父项目金额不退化为 float64/REAL」——
> 本裁决**符合**该约束（int 比 decimal 更远离 float）。但 §12 同时写
> 「v1 等价包括 decimal/money/quantity/address 的存储与响应契约」，
> **本裁决改变了该契约**，需在 S0-adr 中显式登记为「已批准的 v1→v2 变化」，
> 否则 T12a 的 v1 等价检查会把它判为回归。

### 3.3 V1 裁决：采用 sc-mini 的两层可见性模型

**owner 裁决**：显式标记。**并要求评估 sc-mini 的另一个标志。**

#### 评估结论：sc-mini 的设计比单一 `output: never` 更完整，建议整体采纳

sc-mini 在 `internal/bir/types.go:137-146` 定义了**两个**独立标志，
且源码注释（`:137-143`）已说明其设计意图：

```go
// WriteOnly / Sensitive are the two field-visibility tiers (2b-2). A
// write_only field is writable but never read back (passwords, tokens); a
// sensitive field is invisible to the whole API surface — forms, responses,
// client types — and is maintained by the server or by hand. Both trim the
// field out of the read closures; neither touches the storage schema. The
// distinction from NoList/NoForm is consequence, not mechanism: these two
// also silence the field's JSON key (`json:"-"`) and make any presentation
// reference a hard error (PRES-WIRE-001).
WriteOnly bool `yaml:"write_only" json:"write_only,omitempty"`
Sensitive bool `yaml:"sensitive" json:"sensitive,omitempty"`
```

| 标志 | 语义 | 典型用途 | 线缆表现 |
|---|---|---|---|
| `write_only` | **可写不可读** | 密码、令牌、一次性密钥 | 出现在写请求，**永不**出现在任何响应 |
| `sensitive` | **整个 API 面不可见**（表单、响应、客户端类型全无） | 由服务端或人工维护的字段 | 完全不出现在任何 API 形状 |

**关键：两者都只是「裁掉读闭包」，不改存储 schema**——数据库列仍在，迁移不受影响。

#### 为什么建议整体采纳而非只加 `output: never`

owner 的原始需求是「令牌、密码不可编辑、不可查看」，`write_only` 精确对应。
但 sc-mini 多出的 `sensitive` 覆盖了一个边界情况：

**「连表单都不出现」**。`write_only` 的字段在**编辑表单**里是可见的
（用户要填密码），只是不回显。而 `sensitive` 是表单里也不出现——
适用于「只有服务端知道」的字段（如内部对账码、签名密钥）。

若只加单一标志，这两种情况会被迫用同一个标记表达，
编译器无法区分「表单要显示但不回填」与「表单完全不显示」。

#### sc-mini 已想清楚的三条配套规则（值得直接沿用）

| 规则 | 实现位置 | 内容 |
|---|---|---|
| **互斥** | `validate.go:197-201`（`BIR-028`） | `write_only` 与 `sensitive` 不能同时声明——「both」没有第三种含义可回退 |
| **sensitive 不可 required** | `validate.go:207-210`（`BIR-030`） | 写路径永不接受 sensitive 字段，故 required 永远无法满足 |
| **读闭包的 `AuthTrimmed`** | `frontend.go:330-335` | 被裁掉的键名**记入 `AuthTrimmed`**，注释说明这是「授权裁剪的规范化可见痕迹，是未消费键告警永不误报的原因」 |

`AuthTrimmed` 这一条尤其值得注意——它解决了「字段被裁了，但某个检查问『这个键为什么
没被消费』」的困境。**父项目的 DP L2 已有 `AuthTrimmed` 字段**
（见 `00-decisions.md` §2 的 L2 定义），但当前无来源；接入这两层可见性后它才真正被填充。

#### 父项目现状（实测）

```
grep -n "WriteOnly\|Sensitive\|NoList\|NoForm" internal/bir/types.go   → 无输出
grep -n "readable_by\|ReadableBy"       internal/bir/types.go           → 无输出
```

即父项目**完全没有**这些字段。父项目的 `field-security` Pattern 走 `readable_by`
授权路径（与 `00-decisions.md` §2 的 DP L1 交集机制配合），**没有**「类型内置不可见」这一层。

#### 实施约束

1. **新增两个标志到 `internal/bir/types.go`**：`write_only`、`sensitive`。
2. **沿用 sc-mini 的三条配套规则**，但诊断码重新编号进父项目命名空间
   （sc-mini 的 `BIR-028` / `BIR-030` 按 `00-decisions.md` §10 需重新映射，**归 S2a**）。
3. **与 `readable_by` 授权路径的关系**：三者是**不同层**，不可互相替代——
   - `write_only` / `sensitive`：**类型定义**，编译期确定，与角色无关（owner 原话「与权限无关」）；
   - `readable_by`：**授权**，DP L1 与运行时 SRA 协作。
4. **与父项目既有裁剪逻辑并存**：父项目的 `field-security` 裁剪在 `internal/projection`
   （S3-0 报告 D3 列为「零消费但 v1 等价要求接线」）。本裁决新增的两层与之并行：
   类型层不可见者**根本不进入授权分拣**（§3.1 的卫星键同理）。
5. **必须改变产物**（README §4.5）：
   - `write_only` 字段不得出现在 `GetKeys` / `ListKeys`；
   - `sensitive` 字段不得出现在任何 `ReadShape`，**且不得出现在 `FormFields`**；
   - 两者均记入 `AuthTrimmed`；
   - **声明后仍输出 = 缺陷**，必须发诊断（码归 S2a）。
#### 这条裁决带来的两个后果

**后果 1：V4 的授权模型需要补一个前置分类。**
原 V4 只说「从『剔除受限字段』改成『按 ReadableBy 授权』」，覆盖的是**运行时授权**那一类。
你新增的「永不输出」类别**必须在此之前生效**，且不进入授权计算——
否则会出现「有角色就可见 token」的荒谬结果。

**后果 2：这是一个新的闭集取值，必须改变产物。**
按 README §4 纪律 5——「新增的闭集取值必须改变产物」。若 `token`/`password` 声明为
永不输出，则：

- 该字段**不得**出现在 `backend.ir.yaml` 的 `Resource.Fields`；
- 该字段**不得**出现在 `data.projection.yaml` 的任何视图/实体键集；
- **必须**发出一条诊断（码待 S2a 分配）——否则「声明了但不输出」与「忘了实现」无法区分。

#### 需要你补充的判定规则

「令牌、密码这一类」的**判定标准**是什么？三种可能的划法：

#### 裁决

**采纳 sc-mini 的两层模型**（`write_only` + `sensitive`），替代原先设想的单一 `output: never`。
评估与实施约束见 §3.3。

#### 附：三种划法对比（已按此裁决）

| 划法 | 规则 | 例子 |
|---|---|---|
| **按类型** | 字段类型属于 `{password, token, secret, ...}` 闭集 | 显式类型标记 |
| **按字段名** | 字段名匹配 `{password, token, api_key, secret, ...}` | 启发式，易漏 |
| **按显式标记** | 字段显式声明可见性档位 | ✅ **已裁决采纳** |

采纳显式标记的理由：前两种都是启发式——字段名会变、类型会复用
（`token` 既可能是登录令牌也可能是 CSRF token，语义完全不同）。
sc-mini 的 `write_only` / `sensitive` 是显式标记，且已在源码注释中说明设计意图，
可直接沿用（见 §3.3）。

⚠️ 这项**给 BIR 增加两个字段**，属于 S3a 的输入契约变更，
需在 S3-0 批准的 CapIR 输入契约中登记。

### 3.4 D3 解释与裁决：`Validatable` 是不是 Pattern

**直接回答：`Validatable` 不是 Pattern，是一个布尔标志位。**

#### 事实

- 定义：`internal/capir/types.go:98-99`
  ```go
  // Validatable gate: host declares data-validation rules via the validation pattern.
  Validatable bool `yaml:"validatable,omitempty"`
  ```
- 它是 `capir.EntityCapabilities` 结构体的一个字段，**不是** `DefaultRegistry()`
  里的一个 Pattern 条目。
- 唯一置 true 的地方：`internal/pattern/validation.go:167`，即
  `validation` Pattern 的 Expand 产出 `EntityCapabilities{..., Validatable: true}`。
- 合并规则：`internal/pattern/merge.go:460-463`——多 Pattern 合并时，
  任一来源为 true 则结果为 true；两来源都 true 但值不同则报冲突
  （`m.conflict(..., "validation")`）。

#### 它想表达什么

`validation` Pattern 让实体**声明自己的数据校验规则**（BIR 里的
`constraints:` 表达式列表）。`Validatable` 就是一个**「本实体有自定义校验规则」
的标记位**。

**类比**：如果 Pattern 是「能力插件」，`Validatable` 是插件挂载后留下的
「此处已装配」标志位。

#### 什么场景用

场景是**「该实体存在 BIR 层声明的自定义校验规则，需要在写路径执行它们」**。

举例：BIR 里有

```yaml
entities:
  - name: Quote
    constraints:
      - "qty * unit_price <= max_amount"
```

这类**跨字段**的规则无法用单字段约束（`required` / `enum` / `string`）表达，
需要 CEL 求值。`Validatable = true` 就是在说「这个实体有这类规则」。

#### S3-0 报告的「零消费」结论核实

报告称 `Validatable` 在 lower / render / templates **零消费**，建议列为
「待人审移除」。我核实了这个结论**成立**：

- `grep -rn "Validatable" internal/` 只命中 `types.go`（定义）、
  `merge.go`（合并）、`validation.go`（置位）——**没有消费点**。
- 实际生效的是 `validation.go:166` 的 `Constraints: expressionRules`
  那个字段，它被 lower 消费；`Validatable` 本身只是这个事实的**冗余标记**。

#### 裁决

**`Validatable` 暂不删除**（owner，2026-10-03）。与 lead 建议一致。

理由（保留）：

- `validation.yaml` 是**已注册的 Pattern**（`patterns/registry/validation.yaml`，
  `conformance_level: optional`），它会产出 `Constraints`。`Validatable` 与
  `Constraints` 是同一事实的两种表达；
- 若将来某个 target 需要**知道「此实体已装配校验器」**（而非「校验器有哪些规则」），
  `Validatable` 正是那个信号；
- 它也是 §3.3 那类「声明了 vs 实现了」诊断的天然检查点。

代价可接受：保留一个零消费字段的代价极低（几字节 IR），
删除则需同步改 `validation.go` / `merge.go` / capir schema / golden。

**实施约束**：在 S3a 的 CapIR 输入契约中登记 `Validatable` 为
「已声明但当前无消费点的扩展点」，**不实现消费逻辑，也不删除**。
若 S3a 发现它确实无用途，届时再单独裁决删除（避免现在为未来的判断买单）。

> 注意：`validation.yaml` 头部注释写「Candidate physical format for a Pattern
> Registry entry」，是草案格式，但 `DefaultRegistry()` 确实注册了它
> （S3-0 报告 §1.1 已用双向差集确认 28 ↔ 28 一致）。

### 3.6 D5 范围收窄：编译器只管可表达性

**owner 纠正**：「业务类的决策与编译器无关，不应在目前决策并实现」。

据此明确本轮范围：

| 项 | 归属 | 本轮状态 |
|---|---|---|
| `received_cents` 累计进订单已收额 | **已裁决** | S5 实现 |
| 收款额如何累加（触发时机、幂等） | 编译器：提供累加表达；业务：何时触发由 Pattern 定 | 部分 |
| 退款如何处理 | **业务决策** | ❌ 不在本计划，需专门业务专题 |
| 负数是否允许 | **业务决策** | ❌ 不在本计划 |
| 多币种 | **业务决策** | ❌ 已有专门的多币种专题任务 |

**编译器本轮的义务**（仅此三项）：

1. `received_cents` 这类**累计字段**必须可表达——需要一个「字段可被
   transition 累加」的载体（sc-mini 的 `ledger` Pattern 有 `on_transition`
   结构，父项目待评估，见 S3-0 报告 D5）；
2. 累加必须**类型正确**——按 D2 裁决，金额为 int 存储，累加不得引入浮点；
3. **不实现**任何具体的退款/负数/多币种业务规则。

> ⚠️ 边界提醒：若 S5 实现时需要「退款」概念，**停下等人审**，不要自行推断。
> 这与 GAP-002（软删除 trait 缺失）同理——属业务语义，不是编译器该替用户决定的事。

### 3.5 D7 处置：登记为 gap

裁决为「后续实现，写入 `gap.md`」。已按此登记（见 `gap.md` 的 GAP-001）。

**实施约束**（登记时一并记下，避免将来遗漏）：

- T12a 要求「四套 target 的必需 T1/T2 全部实际执行且 **skipped 为零**」——
  无执行入口则**该闸门不可判定**。
- 因此 GAP-001 **必须在 S3d 之前关闭**，不能顺延到 S3d 之后。
- 建议形态：先落本地脚本（`compile → composer install → php artisan migrate
  → php artisan test` + `npm ci && npm run typecheck && npm run build`），
  CI 化另议。

---

## 4. D8 建议（V1–V7 逐条）

| # | 变化 | 我的建议 | 理由 |
|---|---|---|---|
| **V1** | 分页 envelope 键名 `data` → target 声明的 `ItemsKey` | **接受，但保留 `data` 为默认** | target 声明 `ItemsKey` 是正确的可移植性方向；只要默认值仍是 `data`，现有断言不必改写 |
| **V2** | reference 响应多 label 键 | **接受** | 裸 id 对前端不友好（要再发一次请求取名称）。属响应**增**字段，不破坏既有读取 |
| **V3** | 读侧键集闭集化（`Resource.Fields` 全投影 → `ReadShape.GetKeys`） | **接受，但需分两步** | 这是 V7 讨论的基础。一步到位会同时改变所有实体；建议先让闭集**可声明**，默认仍为全投影，再逐步收窄 |
| **V4** | 字段授权语义反转 | **接受，需先落地 §3.3 的分类** | 你已明确分两类。必须先有「永不输出」的前置分类，否则授权模型会把 token 也算进去 |
| **V5** | ~~decimal 存储不变~~ → **变更为 int 存储** | **已由 D2 裁决** | owner 裁决 `money` 用 int 存储（以分为单位），理由见 §3.2。**这是 V1–V7 中唯一被裁决为「变化」的一条** |
| **V6** | transition 路由形态 | **无变化** | 已查实 v1 确实生成独立 transition 路由（`scc_api.php.jet:21-23`），S3a-2 需**复现**而非新建。见 `S3-0-estimate.md` §10.4 |
| **V7** | 卫星常量键是否在响应里 | ✅ **已裁决：需要输出** | owner 裁决。见 §3.1 |

**V1–V4 仍待你确认是否接受上述建议。** V5 已由 D2 裁决为「变化」，
V6 无变化，V7 已裁决。

⚠️ **V5 的连带影响**：D2 改 int 存储会让 `examples/procurement` 的 acceptance
断言从 `123.45` 形态改为 `12345`。这是**必然的断言改写**，且需在 S0-adr 中登记为
「已批准的 v1→v2 变化」，否则 T12a 的 v1 等价检查会把它判为回归。


**对既有断言的影响**（V1/V2/V3 会改写 CRM acceptance）：

- V1 若保留 `data` 默认值 → `data.0.id` 断言**不必改**
- V2 → `assertJsonPath('customer', $customerId)` 需改为同时接受 label 键
- V3 → 需新增「被裁字段不出现」的正向断言

---

## 5. 裁决后仍待确认的清单

D1 / D2 / D3 / D4 / D5 / D7 / V1 / V7 已裁决。剩余：

| 优先级 | 项 | 需要什么 |
|---|---|---|
| **高** | **D2 的 int 位宽**（§3.2） | 建议 `bigint`（最大约 9223 万亿元）。`int` 只到 2147 万元，不够 |
| **高** | **`quantity` 是否也用 int** + **JPY 等无小币种货币如何表达**（§3.2） | 决定 `money`/`quantity` 是否仍需 scale |
| **中** | **D6 Policy 边界** | 报告建议：Policy 保持编译产物，SRA 提供 `AuthzCompiler` 供其调用 |
| **中** | **D8：V1/V2/V3 是否接受 §4 建议** | V1 保留默认值可避免改写部分断言 |
| **中** | **D3 三档中另 14 个零消费能力**（§3.4 只裁决了 `Validatable`） | 接线 / 标 pending / 移除，需逐档确认 |

### 已移除的待裁决项（owner 纠正）

原清单中的「D5 退款与负数场景表」**已删除**。owner 指出「业务类的决策与编译器无关，
不应在目前决策并实现」——退款、负数、多币种均属财务与产品决策，需专门业务专题。
本计划只保证累计字段**可表达**（见 §3.6）。

> 教训记录：我在 owner 已裁决「多币种推迟」后，仍把退款/负数的场景表挂在待裁决清单里，
> 实际上是在要求用户替编译器做业务决定。**判据**：若某个问题的答案会因公司而异、
> 因财务制度而异，就不该出现在编译器的决策清单里。

---

## 6. 裁决对任务依赖的影响

S0-adr 依赖「S3-0 获批」。本记录即为该批准。

**高优先级的两项 D2 参数（int 位宽、quantity/scale）不影响 S0-adr 的编写**——
它们是 S3a-4 的实现细节，ADR 只需记录「money 用 int 存储」这个已定方向。
故 **S0-adr 现在即可编写**，随后解锁 S1 / S2a / S3a。

若要进一步并行：

| 可先派发 | 理由 |
|---|---|
| **S2a**（诊断码注册表） | 需为 `write_only`/`sensitive` 分配新码（sc-mini 的 `BIR-028`/`BIR-030` 需重映射），不依赖任何待定项 |
| **GAP-001**（acceptance 本地入口） | 纯环境建设，D7 已裁决为「后续实现」 |
| **GAP-002**（软删除 trait） | 需先裁决「v1 是否承诺软删除」，可与 S0-adr 并行推进 |

---

## 7. 变更登记

| 项 | 变化 | 归属 |
|---|---|---|
| BIR 新增 `write_only` / `sensitive` 两字段 | §3.3 已裁决 | S3a 的 CapIR 输入契约 |
| 诊断码：声明可见性但仍输出 | §3.3，sc-mini `BIR-028`/`BIR-030` 需重映射 | **S2a** |
| `money` 存储 decimal → int | §3.2 已裁决 | S3a-4 + S3b target 词汇表 + RFC-0015 修订 |
| `Validatable` 登记为无消费点的扩展点 | §3.4 已裁决（不删） | S3a 契约登记 |
| 累计字段的表达载体（transition 累加） | §3.6 | S5 |
| gap：acceptance 无执行入口 | §3.5 → `gap.md` GAP-001 | T12a 落地前必须关闭 |
| gap：软删除 trait 缺失 | `gap.md` GAP-002 | 需先裁决 v1 是否承诺软删除 |
| 诊断码：声明「永不输出」但仍输出 | §3.3，需新码 | S2a 分配 |
| `money` 存储类型（若选 B） | §3.2 | S3a-4 + S3b target 词汇表 |
| gap：acceptance 无执行入口 | §3.5 → `gap.md` GAP-001 | T12a 落地前必须关闭 |
