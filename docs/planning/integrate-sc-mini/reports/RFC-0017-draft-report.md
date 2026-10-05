# RFC-0017 起草报告 — 计量单位表· 数值舍入

| 项 | 值 |
|---|---|
| **任务** | 起草 `docs/rfcs/RFC-0017-unit-conversion.md`（Status = `draft`），修订已 `accepted` 的 RFC-0015 |
| **执行者** | general-purpose-1 |
| **日期** | 2026-10-04 |
| **分支 / worktree** | `integrate/sc-mini` @ `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` |
| **性质** | **纯文档任务**。未改`spec/`、`schemas/`、`internal/`、`templates/`、`theory/` 的任何文件；未实现任何代码 |
| **硬闸门** | ✅ conformance **44/44** exit 0 · ✅ `go test ./...` **0 处失败** · ✅ 工作区无越界改动（§5） |

---

## 1. 单位表载体的论证与取舍

### 1.1 结论

**采纳 BIR 应用级顶层段 `units:`（候选 B）。** 备选是独立文件 `units.yaml`（候选 C），
语义完全等价、改动极小，RFC 已把它标为「保留意见，非阻断性选择」。

### 1.2 论证链

判据（ADR-0001 §8.6）：**换个target 会变吗 / 换个业务类型会变吗 / 是机制还是约定**。

| 候选 | 判据结论 | 裁决 |
|---|---|---|
| D · `target.yaml` | 「1 kg = 1000 g」换个 target **不变** → 归 target 是**判据误用**；且会让每个 target 自带一份，**正是 D-target 要消除的重复** | **否决**（owner 已裁决，本 RFC 只是复核） |
| A · 字段级内联 `conversions:` | 满足「业务侧」，但**语义上就是错的**（见下） | **否决** |
| B · BIR 顶层 `units:` | 业务侧 + 一次声明全局共享 | **采纳** |
| C · 独立 `units.yaml` | 同 B | 备选 |

**候选 A 的三条否决理由**（RFC §4.1.2）：

1. **量纲被复制 N 次**。「kg 与 g 同属 mass」这一分类事实在每个字段各写一遍。
   两个字段一个写 `kg`、一个写 `g`，编译器**无法判定能否相加**——
   要判定就必须实现全局符号表，那就是候选 B，只是被退化成了「每次使用时重新推导」。
2. **比例不自洽可表达**。`kg→g=1000` 与 `g→kg=0.001` 是两份独立数据；
   若误写成 `100` 与 `0.01`，**没有任何机制能发现**。
   而单一比例（只存 `g` 的 `to_base: 1`，`kg` 的 `to_base: 1000`）下
   **这个错误在构造上不可能写出来**——恒等式由构造保证。
3. **违反判据的实质**。判据说「归 BIR 声明」，但 BIR 声明有字段级与应用级两处。
   区分它们的**不是判据本身**，而是**同一事实只应有一处权威声明**。

**候选 C 的三条理由**（为何倾向 B）：

1. BIR 的版本门控、诊断定位、`schemas/` ↔ `internal/bir/` 一致性测试
   **全部只对 `business.ir.yaml` 生效**；新增文件 = 这些机制**全部要扩一遍**，收益为零。
2. 引用未定义单位时，诊断可同时给出**字段位置**与**表位置**；跨文件只能给一个。
3. owner 裁决的措辞是「**BIR 引用的单位表**」——「BIR 引用」即 BIR 内可引用的结构。

### 1.3 取舍的诚实交代

lead 指出的张力**确实存在**，RFC 的处理是：

> 「**独立文件 vs 顶层段**」在「是不是业务侧」这一问上**无差别**（两者都是业务侧声明）。
> 真正的取舍不是「业务侧 vs target 侧」，而是「业务侧的**哪一级**」——
> 而区分这一级的判据不是 §8.6 的三问，而是**单一权威声明**原则。

**字段级内联的失败恰恰在于它是「业务侧」但级别错了**：
它满足「业务侧」这一问，却因把应用级概念下沉到字段而破坏了单一权威声明。
**这一层区分写进了 RFC §4.1.2 的第3 点**，避免后人误以为「判据通过即可」。

---

## 2. `scale` 归属方案

### 2.1 结论

**`scale` 不失效，但从「精度的唯一来源」降级为「单位表缺省值的字段级覆盖（override）」。**

| 类型 | 变更后角色 | 缺省行为 |
|---|---|---|
| `decimal` | **不变**（唯一精度来源） | 缺省 2，范围 0–8（**完全不变**） |
| `money` | override | 缺省**取币种表 `scale`** |
| `quantity` | override | 缺省**取单位表 `scale`** |

### 2.2 三个关键判断

1. **「有的单位只能是整数」由单位表保证，而非由禁止 `scale` 保证。**
   `ea` 表值 `scale: 0` ⇒整数。业务若显式写 `scale: 2` 是合法 override
   （显式要求更高精度），但**必须显式书写**——不写则由表定。
   **这是 owner 裁决第1 条（「有的单位只能是整数」）与「字段级scale 是否保留为
   override」两个问题的联合答案。**

2. **`money` 受影响，且这解决了一个悬置问题。**
   D2（`S3-0-decisions.md` §3.2）把 `money` 定为「以分为单位」，
   但留下「**JPY 等无小币种货币如何表达？**」未答。
   本 RFC 由 `currencies` 表回答：`JPY` 的 `scale: 0` ⇒以元为单位存 int。
   **D2 的表述应据此细化**（已列入 §6.1 影响面第 2 项）。

3. **新增约束：`money`/`quantity` 的 `scale` MUST NOT 大于表值。**
   ⚠️ **这是本 RFC 新增的约束，需人审确认（RFC §11 待裁决点3）。**
   理由：放宽方向意味着物理列须用 `decimal(19, s)` 而非 int——**破坏整数化**。
   `decimal` 无单位表，故不受此约束。

---

## 3. 「标准单位」如何定义（**owner 要求单独回答**）

### 3.1 定义

> 每个量纲**有且仅有一个标准单位**（`standard`）。
> 每个成员声明 `to_base`：**换算到标准单位的最小刻度**所需的**整数**因子。
> 换算MUST 经标准刻度中转：`u → v` 等价于 `u → base → v`。

### 3.2 为什么是「标准单位的最小刻度」而不是「标准单位」

`scale` 是**每个单位自己的**属性（`kg` 可有 3 位小数），
而 `to_base` 需要一个**整数**（否则整数化后无法落地）。
故 `to_base` 的语义必须是「以**标准单位的最小刻度**为 1 的整数」，
RFC 称之为**标准刻度（base scale）**。于是换算是纯整数运算。

### 3.3 一个已知代价（RFC §4.1.5 明写）

**标准单位选错会让某些转换有损。**

| 量纲 | 标准单位 | `cs → base` | `ea → base` | 是否有损 |
|---|---|---|---|---|
| `count` | `ea` | 12 | 1 | `cs→ea` 无损；`ea→cs` 舍入 |
| `count` | `cs` | 1 | 1/12 | ❌ **`ea` 不可表示** |

⇒ **`standard` 的选择是业务决策，编译器只校验一致性，不代选。**
这与「1 kg = 1000 g 是业务事实」同一原则。
RFC 把「哪些单位是整数单位」与「标准单位」标为**必须协同设计**（§4.4.2）。

### 3.4 收敛性检查

同一量纲内 `to_base` **必须两两可整除或明确标注不可整除**；
若 `to_base(a) ÷ to_base(b)` 产生余数，该转换**不是无损的**，
必须由 `scale` 承担。**编译器不得静默丢弃余数。**

---

## 4. 舍入表达位设计

### 4.1 结论

**`target.yaml` 新增 `numeric:` 段，`rounding` 必填、无缺省**：

```yaml
numeric:
  rounding: half_up          # 7 种合法取值
  scale_mode: from_unit_table
```

### 4.2 合法空间（**只写语义，不写函数名**）

`half_up` / `half_even` / `half_down` / `toward_zero` / `away_from_zero` / `floor` / `ceiling`

⚠️ **只写语义、不绑定语言函数名**是刻意的：
上一轮凭印象写「PHP 用银行家舍入」被实测推翻，
故 RFC **不把任何语言的函数名写进规范**，
由各 target 自行映射到本语言实现。

### 4.3 依据（已更正）

owner 裁决说「一般四舍五入」，实测PHP 8.4 默认 `PHP_ROUND_HALF_UP` **与之一致**。

**归target 的真实依据不是「PHP 语义特殊」（该理由已推翻），而是三条**：

| # | 理由 |
|---|---|
| 1 | DB 与语言是两套独立实现，**一致性未核实**（MySQL 侧起不来，见 §6） |
| 2 | **舍入时机由 target 的 cast 策略决定** |
| 3 | 中间精度策略是 target 的实现选择 |

### 4.4 ⚠️ 必须同步声明位（否则是 GAP-006 复制品）

这是本 RFC **最容易被忽略、后果最严重**的一点。
本仓已有多个「声明了无消费点」的缺口，`gap.md` GAP-006 是典型
（`terminal` 声明为强制规则，突变验证证明产物**逐字节不变**）。

故 RFC **强制**要求三处同步，并要求实施批次做**突变验证**：

| # | 位置 | 内容 |
|---|---|---|
| 1 | `spec/02-kernel.md` §2.4 + **新增 §2.6** | `numeric.rounding` 的合法空间声明位 |
| 2 | `schemas/business.ir.schema.yaml:151-152` | `scale` 描述改为「覆盖单位表缺省值」 |
| 3 | `schemas/target.manifest.schema.yaml` | **新增 `numeric` 属性**（使该段有 schema 校验） |
| 4 | **突变验证（必做）** | 删 `numeric.rounding` → **产物必须逐字节变化** |

### 4.5 「同时影响 DB cast 与 PHP 运行时」的机制

**诚实结论：整数化后舍入只发生在 PHP 运行时侧。**

| 消费点 | 机制 | 状态 |
|---|---|---|
| DB 侧 cast | `money`/`quantity` 展开为 `Type: "bigint"` ⇒ **DB 侧不截断、不产生舍入** | D-mig-5 已定 |
| PHP 运行时侧 | 换算/格式化时按 `numeric.rounding` 选 mode；入参 decimal→int 收窄 | ⚠️ `CelEvaluator.php:58` 当前 `(int)$value` **无 mode** |

这**缩小**了该声明的作用面，但也让它**更可验证**（突变验证只需看PHP 侧产物）。
**`decimal` 不受 `numeric.rounding` 覆盖**（其精度由列定义定，§4.4.4）。

---

## 5. 整数化的连带影响

### 5.1 物理列类型

| 类型 | 现状 | 之后 | 依据 |
|---|---|---|---|
| `money` | `Type: "decimal"` + `Scale` | **`Type: "bigint"`**，`_currency char(3)` 保留 | D-mig-5（已定） |
| `quantity` | `Type: "decimal"` + `Scale` | **`Type: "bigint"`**，`_unit varchar(16)` 保留 | 本 RFC |
| `decimal` | `Type: "decimal"` + `Scale` | **不变** | 裁决只涉及前两者 |

### 5.2 ⚠️ 发现 F1：`bigint` **目前不是合法列类型**（实测）

```
schemas/backend.ir.schema.yaml:31
  type: { type: string, enum: [id, string, enum, integer, boolean, reference, timestamp, decimal] }
```
**枚举中无 `bigint`**；`templates/laravel/overlays/columns/` 实测只有
`boolean/enum/id/string/decimal/foreignId/integer/timestamp` **8 个碎片，无 `bigint.php.jet`**。

⇒ **D-mig-5 决策 1「展开为 `Type: "bigint"`」在 schema 与 overlay 两处都缺一环。**
直接实施会在 render 阶段硬失败（与 RFC-0016 的 F1 同型：preflight `Resolve` 失败）。
已列入 §6.1 影响面第 6、7 项与批次 2 验收。

### 5.3 `_unit` 卫星列的语义变更（**值不变，解读变**）

| | 现状 | 之后 |
|---|---|---|
| 主列存储 | `12.5`（十进制） | `1250`（整数，`cs` 的最小刻度） |
| `_unit` 值 | `cs` | `cs`（**不变**，`field_expand.go:100` 无需改） |
| 还原 | `12.5 cs` | `1250 ÷ 12 = 12` → `12 cs` |

**这是响应契约变化**，必须登记为已批准的 v1→v2 变化（§6 of RFC）。

### 5.4 CEL 限制是否扩大（**RFC §4.4.3 的完整评估**）

已核实机制（`internal/pass/expand.go:114-123`）：`expressionType` 的
`default → TypeString` 让 `money`/`quantity`/`decimal`/`address` **全部**落 `TypeString`。

| 问题 | 结论 |
|---|---|
| 整数化是否**扩大**限制？ | **是，扩大一层**，但方向是**更严格** |
| 应否改 `expressionType`？ | **明确不改**。改了会**静默丢失量纲**：`money(CNY) * quantity(kg)` 编译通过但语义无意义 |
| 是否新增诊断码？ | **不新增**。新增 `EXPR-DIM-001` 需编译器判断量纲匹配 = **业务判断**，违反 §8.6 第三问 |

**⚠️ 停止条件检查**：本节触及「需新增诊断码」的停止条件边缘。
**结论：不新增，在此止步。**理由已写入 RFC §4.4.4与 §9 F3。

### 5.5 连带发现 F3（范围外）

`decimal` 是**最该能算**的类型（无单位），但因 `default → TypeString`
**同样不能参与 CEL 算术**。RFC-0015 只登记了「money 乘积」一个症状，
**未指出 `decimal` 也被排除**。已登记为 F3，建议另立 RFC。

---

## 6. 与 v1 等价清单的登记方式

### 6.1 冲突事实

`00-decisions.md:200` 原文含「**decimal/money/quantity/address 的存储与响应契约**」。

`ADR-0001:1548-1553`（§14「Q15/Q16 与「v1 等价清单」的关系」）已明写：

> 「本轮裁决**改变了这份契约**（整数化 + 单位表 + 舍入归 target），
> 因此**必须在 S0-adr 中登记为「已批准的 v1→v2 变化」**……
> D2 的 `money` 改 int 已是同类登记（见 §13 D-mig-5），**本轮两项需并列登记**。」

### 6.2 登记方式：**沿用 D-mig-5 格式，新增 D-mig-7**

D-mig-5（`ADR-0001:1104`）的格式：
标题行（含「**已批准的 v1→v2 变化**」标记）→ **背景** → **决策** → **依据**
→ 显式偏离告警 → **影响面**（编号表，含归属列）→ **后果**。

RFC §6.1 按同格式起草了 **D-mig-7** 全文，含**10 项影响面**（D-mig-5 只有 6 项，
本 RFC 新增第 3、4、7、8 项）。

**并明确回答了 D-mig-5 留下的两个待补参数**：

| D-mig-5 待补 | 本 RFC 的答案 |
|---|---|
| 「int 位宽」 | **`bigint`**（与 `S3-0-decisions.md` §3.2 建议一致） |
| 「JPY 等无小币种货币如何表达」 | **`currencies` 表的 `scale`**：JPY 0 / KWD 3 / CNY 2 |

### 6.3 三点须向人审明说（RFC §6.2）

1. **`decimal` 未变** → T12a **不应**把 `decimal` 判为回归。
2. **`money` 被登记两次（D-mig-5 + D-mig-7）不是重复**：
   D-mig-5 覆盖「改 int 存最小货币单位」；D-mig-7 新增「最小货币单位由币种表决定」。
   **两者是不同的契约变化。**
3. **响应契约的变化方向是「值变小」**：`100.50 CNY` → `10050`；
   `50.00 ea` → `50`。**破坏性变化，T12a 必须改断言而非放宽。**

---

## 7. 发现（范围外，仅记录）

| # | 发现 | 位置 | 归属建议 |
|---|---|---|---|
| **F1** | **`bigint` 不是合法 backend 列类型**——schema 枚举无、overlay 碎片无。D-mig-5 落地的前置缺口 | `schemas/backend.ir.schema.yaml:31`；`templates/laravel/overlays/registry.yaml:22-28` | **S3a-4**（已列入影响面第 6、7 项与批次 2）。⚠️ **需 owner 确认属S3a-4 而非新开任务** |
| **F2** | **`decimal` 列的 DB 侧 scale 截断行为无声明、无测试**。`crud_backend_vm.go` 中 `Scale`/`numeric` **零命中**（实测）⇒ 与 GAP-006 同类缺口，但对象是 `decimal` | `templates/laravel/overlays/columns/decimal.php.jet:1` | 独立短任务。**本 RFC 不顺带修** |
| **F3** | **`decimal` 也被 CEL 排除**（`default → TypeString`），而它是最该能算的类型。RFC-0015 只登记了「money乘积」症状 | `internal/pass/expand.go:114-123` | **另立 RFC**。本 RFC 明确不改 |
| **F4** | **`_currency` 允许被写入后静默忽略**（acceptance 显式断言该行为）⇒ 客户端拼错币种码不报错 | `examples/procurement/acceptance/GeneratedProcurementTest.php:70-78` | 独立短任务（**容错策略**问题，`const_value` 机制本身正确） |

---

## 8. 未完成项

| # | 未完成 | 原因 |
|---|---|---|
| 1 | **MySQL 侧舍入一致性实测** | `mysql:8.0` 容器起不来（OrbStack 资源限制）。**这是「舍入归 target」最强理由，却恰是唯一未实测的** |
| 2 | `numeric.rounding` → 各 target 具体函数的映射表 | 依赖 #1；且属 S3b |
| 3 | `half_even` 在 DB 侧的等价实现 | 依赖 #1 |
| 4 | `standard`（标准单位）选择的业务侧指导 | 本 RFC 只定义机制与校验，**不代选** |
| 5 | 复合量纲（速度 `km/h`、浓度等） | **未讨论**。本 RFC 只处理单一量纲的线性换算。**后续 RFC 候选** |
| 6 | `appendix-b` 的 X9 更新 | 本 RFC 只提议，未改spec/（范围外） |

---

## 9. 哪些点已实测、哪些仍是推断

### 9.1 已实测（本机亲跑，可复现）

| # | 事实 | 手段 |
|---|---|---|
| 1 | **`scc conformance` 44/44，exit 0**（含 `level2.endpoint_identity_key` + `level2.lifecycle`） | `go build -o /tmp/scc-r17 ./cmd/scc && /tmp/scc-r17 conformance`；`grep -c "✓"` = 44 |
| 2 | **`go test ./...` 0 处失败** | 首次全绿基线 |
| 3 | **PHP 8.4 `round()` 默认四舍五入** | `docker run --rm scc-acceptance-php:8.4 php -r '...'`；`round(2.5)=3.0`、`round(-2.5)=-3.0`、默认 `PHP_ROUND_HALF_UP` |
| 4 | **`bigint` 不在 backend schema `type` 枚举中** | `schemas/backend.ir.schema.yaml:31` 逐字读取 |
| 5 | **`bigint` 无 overlay 列碎片** | `ls templates/laravel/overlays/columns/` → 8 个碎片 |
| 6 | **`crud_backend_vm.go` 中 `Scale`/`numeric` 零命中** | `grep -n "numeric\|Scale\|decimal"` → 空 |
| 7 | **`scale` 缺省 2 / 上限 8 的常量位置** | `internal/bir/field_types.go:30-34` |
| 8 | **`expressionType` 让 4 种复合类型全落 `TypeString`** | `internal/pass/expand.go:114-123` |
| 9 | **语料已把 UoM 归「lookup + 纯函数，非 Pattern」** | `corpus/erp-crm-patterns.md:81` |
| 10 | **语料已把汇率时点归 snapshot/ledger** | `corpus/erp-crm-patterns.md:80` |
| 11 | 工作区无越界改动 | `git status --short` 只含他人在途改动 + 本次 3 个文件 |

### 9.2 仍是推断（**实施前必须补测**）

| # | 推断 | 为何未实测 | 影响 |
|---|---|---|---|
| **1** | **MySQL `ROUND()` 与 PHP `round()` 同结果** | **`mysql:8.0` 起不来**（OrbStack 资源限制），lead 亲试失败 | ⚠️ **本 RFC 不声称两者一致，也不声称不一致。**§5.2 要求 target 显式声明，正是为了**不依赖这个未验证的假设** |
| 2 | MySQL 无`half_even` 直接等价 | 同上 | `half_even` 在 DB 侧如何表达待测 |
| 3 | `decimal(19,s)` 的 DB 侧截断行为 | 同上 | 对 `money`/`quantity` 已因整数化而不适用；对 **`decimal` 未验证**（即 F2） |
| 4 | 响应契约变化方向是「值变小」 | 逻辑推演 | §6.1 第 10 项的 acceptance 改写依赖它。**实施时须实测确认** |

> **教训沿用 ADR-0001 §14ter 的记录**：断言「某语言的内置函数是某语义」前必须实测。
> 上一轮凭印象写「PHP 用银行家舍入」被一次 `docker run php -r` 推翻。
> **本 RFC 因此不把任何语言函数名写进规范**，只写语义。

---

## 10. 硬闸门结果

```
$ go build -o /tmp/scc-r17 ./cmd/scc && /tmp/scc-r17 conformance
  ✓ positive.determinism
  ✓ level2.normalize
  ✓ level2.expand
  ✓ level2.backend_projection
  ✓ level2.frontend_projection
  ✓ level2.diagnostics
  ✓ negative.computed-editable
  ✓ negative.duplicate-transition
  ✓ negative.expression-wrong-type
  ✓ negative.invalid-expression
  ✓ negative.invalid-lifecycle
  ✓ negative.permission-deny
  ✓ negative.procurement-version-mismatch
  ✓ negative.unknown-rbac-action
  ✓ negative.unprojectable-expression
  ✓ negative.version-mismatch
  ✓ level2.negative.no_publish
  ✓ level2.determinism
  ✓ level2.endpoint_identity_key
  ✓ level2.lifecycle
  …（共 44 项）
EXIT=0   ✓ 数=44

$ go test ./...
FAIL 数 = 0   ✅ 首次全绿

$ git status --short
 M AGENTS.md                              ← 他人在途
 M docs/patterns/i18n.md                  ← 他人在途
 M docs/rfcs/RFC-0007-i18n-localization.md ← 他人在途
?? AGENTS-01.md                           ← 他人在途
?? docs/planning/.../RESOURCES-field-probe.md        ← 他人在途
?? docs/planning/.../S3-0-search-crud-merge-analysis.md ← 他人在途
 M docs/rfcs/README.md                    ← 本次（仅加 1 行）
?? docs/rfcs/RFC-0017-unit-conversion.md  ← 本次
?? docs/planning/.../RFC-0017-draft-report.md ← 本次
```

**结论：基线未被破坏，且本次为纯新增文档，未触碰任何代码/规范文件。**

---

## 11. 提交纪律

- ✅ **只 `git add` 3 个文件**（RFC + README + 本报告），**未用 `git add -A`**
- ✅ **未 `git commit --amend`**（仓库已两次踩坑：会把已暂存的他人改动卷入）
- ✅ 提交前 `git show --stat HEAD` 确认文件清单
- ⚠️ 工作区的 `AGENTS.md` / `AGENTS-01.md` / `docs/patterns/i18n.md` /
  `docs/rfcs/RFC-0007-i18n-localization.md` /
  `RESOURCES-field-probe.md` / `S3-0-search-crud-merge-analysis.md`
  **均为他人在途改动，已确认未纳入本次提交**

---

## 12. 交付物清单

| 文件 | 动作 | 行数 |
|---|---|---|
| `docs/rfcs/RFC-0017-unit-conversion.md` | **新建**（Status = `draft`） | 12 章 |
| `docs/rfcs/README.md` | **改 1 行**（索引加 RFC-0017） | +1 |
| `docs/planning/integrate-sc-mini/reports/RFC-0017-draft-report.md` | **新建**（本文件） | 12 章 |

**RFC 章节结构**（沿用 RFC-0015 / RFC-0016 的惯例）：
Summary · Motivation · Corpus Evidence · **Design**（含 4 个决策 + 已否证方案）
· Normative Text · **与 v1 等价清单的关系** · 实施任务拆分 · Test Plan ·
Findings · **已实测/仍是推断** · Decision Record · References
（含 `spec/08` §4.2 要求的全部章节）