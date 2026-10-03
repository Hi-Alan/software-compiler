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
| **D2** | 尽量不使用 decimal；金额可用「分」为单位 | ✅ 已裁决（约束见 §3.2） |
| **D4** | 同意报告建议：CapIR 保留完整 provenance，v2 TIR 层加可选旁挂 trace | ✅ 已裁决 |
| **D5** | 收款额**累计进订单已收额**；多币种暂不考虑（后续有专门专题任务）；退款与负数**待解释后决定** | ⚠️ 部分待定 |
| **V1** | 令牌、密码一类数据**业务内置不可编辑、不允许输出查看**，与权限无关；其他情况与运行时授权有关 | ⚠️ 新增规则，见 §3.3 |
| **V7** | 待解释（已解释，见 §3.1） | ⏳ 待裁决 |
| **D3** | 待解释（已解释，见 §3.4） | ⏳ 待裁决 |
| **D8** | 由 lead 给建议（见 §4） | ⏳ 待裁决 |
| **D7** | 后续实现，登记到 `gap.md` | ✅ 已裁决（转为 gap） |
| **D6 / V2 / V3 / V5** | 未单独裁决，归入 D8 打包（见 §4） | ⏳ 待裁决 |

**唯一阻塞项 D7 已转为 gap 登记**，不再是 S3d 的前置阻塞——但 T12a 落地时必须补上执行入口（见 §3.5）。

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

#### 需要你裁决的点

卫星键的**存在**是 BIR 0.3 复合类型的必然结果（`money` 语义上就包含币种）。
真正的问题是：**它该不该作为 API 响应的一部分暴露出去**？

| 选项 | 效果 | 代价 |
|---|---|---|
| **维持现状** | 响应含 `list_price_currency` | 客户端可见币种（多数场景无害，且前端需知道币种才能正确格式化） |
| **响应剔除** | 响应只含 `list_price` | 属**响应键集收窄**，是兼容性变化；前端失去币种信息 |

> ⚠️ 报告原文把这条写成「疑似 `Validatable` 式的死字段」是**误判**——卫星键有明确的
> 语义与实现在消费（`compositeKeys` / `compositeColumns`），不是死字段。
> 它是**设计决策待定**，不是缺陷。

**我的建议**：维持现状。理由：前端拿到金额若不知币种就无法正确渲染，
`crud_frontend.go` 已用 `pf.Keys` 声明双键，剔除会让前端拿不到币种。
但这是产品判断，你定。

### 3.2 D2 解释与约束：「尽量不使用 decimal，金额用分为单位」

裁决已定，但**它与当前 BIR 0.3 的设计有张力**，实施前需明确约束。

#### 现状

BIR 0.3 有四种复合类型，其中 `decimal` 是**基础数值类型**，`money` 展开为
`decimal(19, scale)` + 币种列。`money` 底层就是 decimal——RFC-0015 定义的
`decimal(19, scale)`，scale 默认 2、上限 8（`internal/bir/field_types.go:31,132`）。

#### 你的裁决在两个层面

1. **「尽量不使用 decimal」**：理解为**业务层不写裸 `decimal` 字段**，
   金额一律用 `money`（它内部仍是 decimal，但带币种语义）。
2. **「金额用分为单位」**：即以**整数分**存储（如 12345 表示 123.45 元），
   而非 DECIMAL(19,2)。

#### 需要你确认的张力点

「以分为单位」与「`money` 展开为 `DECIMAL(19,2)`」**不是同一件事**：

| 方案 | 存储 | 优点 | 代价 |
|---|---|---|---|
| **A. 保持 DECIMAL(19,2)** | `decimal(19,2)`，值 123.45 | 数据库层算术正确，报表/SQL 友好 | JSON 序列化行为需实测（PHP `json_encode` 对无 cast 的 decimal 输出字符串还是浮点**未验证**，即 S3-0 报告的 F5） |
| **B. 整数分存储** | `bigint`，值 12345 | 彻底避开浮点与 JSON 不确定性 | 金额 123.45 在 DB 里是 12345，**所有 SQL 汇总需除 100**；报表与对账易错；`money` 的 scale 语义失去意义 |

⚠️ 若选 B，影响面比 D2 本身大得多：它会改变**所有金额字段的存储契约**，
进而影响 migration、`FormRequest` 校验、CelEvaluator 的类型强转
（`phpParamMap` 目前把字段映射到 `'int'`/`'decimal'` 等标量类型）、
以及 `examples/procurement` 的 acceptance 断言。

**我的建议**：先选 A（保持 DECIMAL(19,2)），把 F5 的 JSON 行为**实测清楚**，
再决定是否需要 B。理由：B 解决的是「JSON 序列化不确定」这一个风险，
但引入「所有金额 SQL 需换算」的持续成本。若实测证明 A 的 JSON 行为可预测
（加 cast 即可），B 的必要性就不存在。

> 无论选 A 或 B，**sc-mini 的 `float64` / `REAL` 都已被 D-decision §12 明令禁止**，
> 不在任何选项内。

### 3.3 V1 解释与新增规则：不可编辑数据 vs 运行时授权

你的裁决包含**两类语义**,需要分开建模，否则会互相污染。

| 类别 | 你的表述 | 语义归属 | 正确落点 |
|---|---|---|---|
| **业务内置不可输出** | 令牌、密码等 | **与权限无关**——它是**类型定义**，不是授权结果 | 应建模为**字段类型或字段标记**（如 `sensitive: true` 但**不可见**，语义是「永不输出」），编译期直接从响应形状中剔除，**不进入 DP 授权分拣** |
| **其他数据** | 其余情况 | 与**运行时授权**有关 | 走 DP L1 授权 + SRA 运行时过滤（即 V4 的授权模型） |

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

| 划法 | 规则 | 例子 |
|---|---|---|
| **按类型** | 字段类型属于 `{password, token, secret, ...}` 闭集 | 显式类型标记 |
| **按字段名** | 字段名匹配 `{password, token, api_key, secret, ...}` | 启发式，易漏 |
| **按显式标记** | 字段显式写 `output: never` | 最明确，但需加厚 BIR |

**我的建议**：**显式标记**（第三种）。理由：前两种都是启发式——字段名会变、
类型会复用（`token` 既可能是登录令牌也可能是 CSRF token，语义完全不同）。
显式标记虽然让 BIR 稍厚，但语义无歧义，且编译器能对「声明了却漏实现」发诊断。

⚠️ 这项**会给 BIR 增加一个字段**，属于 S3a 的输入契约变更，
需在 S3-0 批准的 CapIR 输入契约中登记。

### 3.4 D3 解释：`Validatable` 是不是 Pattern，什么场景用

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

**但我的建议与报告不同：不建议删。**

理由：`validation.yaml` 是**已注册的 Pattern**（`patterns/registry/validation.yaml`，
`conformance_level: optional`），它会产出 `Constraints`。`Validatable` 与
`Constraints` 是同一事实的两种表达：

- 若将来某个 target 需要**知道「此实体已装配校验器」**（而非「校验器有哪些规则」），
  `Validatable` 正是那个信号；
- 它也是 §3.3 那类「声明了 vs 实现了」诊断的天然检查点。

**代价评估**：保留一个零消费字段的代价极低（几字节 IR），
删除则需同步改 `validation.go` / `merge.go` / capir schema / golden。
按 YAGNI 原则它该删，但按「保留扩展点」它该留。**这需要你定。**

> 注意：`validation.yaml` 头部注释写「Candidate physical format for a Pattern
> Registry entry」，是草案格式，但 `DefaultRegistry()` 确实注册了它
> （S3-0 报告 §1.1 已用双向差集确认 28 ↔ 28 一致）。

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
| **V5** | decimal 存储不变 | **取决于 D2** | 若按 §3.2 建议选 A（保持 DECIMAL(19,2)），则 V5 无变化；若选 B（整数分），V5 需重写为「变更为 bigint」 |
| **V6** | transition 路由形态 | **无变化** | 已查实 v1 确实生成独立 transition 路由（`scc_api.php.jet:21-23`），S3a-2 需**复现**而非新建。见 `S3-0-estimate.md` §10.4 |
| **V7** | 卫星常量键是否在响应里 | **维持现状** | 见 §3.1 解释。前端需知币种才能正确渲染金额；剔除属键集收窄，无收益 |

**若你接受 V1–V4、V6、V7 的上述建议，且 D2 选 A，则 V5 自动为「无变化」。**

**对既有断言的影响**（V1/V2/V3 会改写 CRM acceptance）：

- V1 若保留 `data` 默认值 → `data.0.id` 断言**不必改**
- V2 → `assertJsonPath('customer', $customerId)` 需改为同时接受 label 键
- V3 → 需新增「被裁字段不出现」的正向断言

---

## 5. 裁决后仍待你确认的清单

| 优先级 | 项 | 需要什么 |
|---|---|---|
| **高** | **D2 选 A 还是 B**（§3.2） | 整数分存储影响所有金额 SQL 与 acceptance；建议 A |
| **高** | **§3.3 的判定规则**：字段「永不输出」用哪种划法 | 建议显式标记 `output: never`；这会给 BIR 加字段 |
| **中** | **V7 卫星键**（§3.1） | 维持现状 or 剔除 |
| **中** | **D5 退款与负数** | 见下方说明 |
| **中** | **D3 的 `Validatable`**（§3.4） | 删 or 留；以及 D3 三档中「待人审移除」是否只含它 |
| **中** | **D6 Policy 边界** | 报告建议：Policy 保持编译产物，SRA 提供 `AuthzCompiler` 供其调用 |
| **低** | **V1/V2/V3** 是否接受 §4 建议 | 接受则可按 V1 保留默认值的方式避免改写部分断言 |

### 关于 D5 的退款与负数（你要求先解释场景）

已裁决部分：**收款额累计进订单已收额**。待定部分是「退款和负数怎么处理」。
以下是实际场景，请据此定：

| 场景 | 业务含义 | 需要你定的 |
|---|---|---|
| **全额退款** | 订单收款 1000 元，后全额退款 | 订单「已收额」归 0 还是保持 1000？（财务惯例通常是归 0，并留退款记录） |
| **部分退款** | 收款 1000 元，退 300 元 | 「已收额」变 700 元？还是引入独立的「已收额 / 已退款额」双字段？ |
| **退款超过收款** | 收 1000 元，退 1200 元 | 允许负数还是报错？这影响 DB 列的 nullable/unsigned 与校验规则 |
| **收款冲销**（非退款） | 银行回滚、支付撤销 | 与退款是同一处理还是另一条路径？ |
| **多币种收款** | 订单 100 USD，收 100 EUR | 你说暂不考虑——那么是否需要**拒绝**非订单币种的收款，还是先不管？ |

**我的建议**（若要最小可用）：
1. 引入**独立的退款累计字段**，而非让「已收额」可为负——
   `received_cents`（正）与 `refunded_cents`（正），已收净额 = 前者 − 后者。
   理由：财务上「已收」与「已退」是两个独立事实，合并成一个字段会丢失审计线索。
2. **退款超过收款时拒绝**（422），不做负数。
3. 多币种暂时**拒绝**非订单币种的收款，而不是静默忽略——
   静默忽略会导致账实不符，比报错危险。

⚠️ 若你选「让已收额可为负」，则 `received_cents` 字段需允许负数，
且 D2 的存储类型选择（§3.2）会受影响。

---

## 6. 裁决对任务依赖的影响

S0-adr 依赖「S3-0 获批」。本记录即为该批准，条件是 §5 的高优先级两项确定。

- **若 §5 高优先级两项已定** → 可编写 S0-adr，随后解锁 S1 / S2a / S3a。
- **若仍待定** → S3a-0 的 TIR 类型骨架无法定稿（D2 决定数值类型，
  §3.3 决定字段标记是否进 CapIR），建议至少先派发不依赖这两项的部分：
  S2a（诊断码注册表）、D7 的本地脚本（GAP-001）。

---

## 7. 变更登记

| 项 | 变化 | 归属 |
|---|---|---|
| BIR 新增「永不输出」字段标记 | §3.3，取决于判定规则 | S3a 的 CapIR 输入契约 |
| 诊断码：声明「永不输出」但仍输出 | §3.3，需新码 | S2a 分配 |
| `money` 存储类型（若选 B） | §3.2 | S3a-4 + S3b target 词汇表 |
| gap：acceptance 无执行入口 | §3.5 → `gap.md` GAP-001 | T12a 落地前必须关闭 |
