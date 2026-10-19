# RFC-0015: Field Type System (decimal / money / quantity / address)

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Created** | 2026-09-02 |
| **Accepted** | 2026-09-02 |
| **Closes** | appendix-b §8.1 (money/decimal 长期 Unspecified) |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §2.1/§2.4/§7/§8；[level-2-profile.md](../../spec/level-2-profile.md) §8；[07-conformance.md](../../spec/07-conformance.md) |
| **Conformance** | Level 2 (字段类型系统 0.3.0 起) |
| **Reference case** | [examples/procurement](../examples/procurement/business.ir.yaml)；`conformance/level-2/procurement/` |

> **收口状态（D-47 Q1，2026-10-19，Informative）：** 本 RFC 的规范内容已落地到 [02-kernel.md §2.4](../../spec/02-kernel.md) 与 [level-2-profile.md §8](../../spec/level-2-profile.md)。自本注起，本文正文（含 §1 类型表、§5 Spec Impact、§6 Conformance Impact）为**决策档案（Informative）**；符合性以 `spec/` 正文为准，本文不构成第二份 MUST。

---

## 1. Summary

在 BIR Kernel 增加 **`decimal`**、**`money`**、**`quantity`**、**`address`** 四种复合字段类型。`decimal` 带精度的数值基座；`money` = `decimal` + ISO 4217 固定币种码；`quantity` = `decimal` + 固定计量单位码；`address` 收敛为 6 个标准字符串子字段。Lowering 时物理展开为数据库列 + 卫星常量列；REST 载荷保持平铺（flat）结构。BIR 版本 `0.3`，`0.1`/`0.2` 文档使用 → `PROC-001`。

| 类型 | BIR 参数 | 物理列（Lower 展开） | 行业对齐 |
|------|---------|---------------------|---------|
| `decimal` | `scale`（0–8，缺省 2） | `<name> decimal(19, scale)` | 所有 ERP 的数值基座 |
| `money` | `currency`（ISO 4217 3 位大写码，必填）+ `scale`（缺省 2） | `<name> decimal(19, scale)` + `<name>_currency char(3)`（常量） | SAP 金额+币种键、Salesforce 组织币种 |
| `quantity` | `unit`（`^[A-Za-z0-9]{1,16}$`，必填）+ `scale`（缺省 2） | `<name> decimal(19, scale)` + `<name>_unit varchar(16)`（常量） | SAP UoM / ISO 80000 码 |
| `address` | 无参数 | 6 个子字段：`<name>_{line1,line2,city,region,country,postal_code}`（均 string 255） | Salesforce Address / SAP BP 地址 |

> **BIR 0.4 修订（RFC-0017，Informative）：** 上表是 BIR 0.3 的物理展开。自 BIR 0.4 起，`money` / `quantity` 的物理列为 `<name> bigint`（币种最小单位 / 标准刻度）+ 卫星列；见 [level-2-profile.md §8](../../spec/level-2-profile.md) `L2-FTS-001a`。上表不得用于声称 BIR 0.4 的列类型。

---

## 2. Motivation

**Quote-to-cash 的 `list_price`/`grand_total` 当前只能建模成 `string`。** 这导致三个问题：

1. **物理列丧失类型安全。** `string` 列无精度约束，无法利用数据库的 `DECIMAL` 类型做范围校验。
2. **REST 载荷丢失语义。** 后端框架对 `string` 列不做数值格式化，前端必须额外解析。
3. **多系统证据收敛。** 主要 ERP/CRM 系统（SAP、Salesforce、Odoo、Dolibarr、NetSuite、浪潮）均有内建的金额/数量/地址类型；手写 `string` + 旁路校验是次优解。

本 RFC 走**第一类类型**路线：直接在 BIR Kernel `FieldType` 中声明 4 类型，而非在 Pattern 层以 `reference` + `enum` 的基元组合模拟。

---

## 3. Corpus Evidence

| 样本 | 系统 | 证据 | 简述 |
|------|------|------|------|
| **OD-02** | Odoo | strong | `decimal` 精度 + `currency_id` 外键；金额与数量是 QWeb 报表核心 |
| **DL-07** | Dolibarr | strong | `price decimal(19,6)` + `total` 自动计算；地址拆为 `address`/`city`/`country` |
| **PD-06** | PD [Sample] | strong | `Money` / `Quantity` 独立字段类型 |
| **EN-02** | Enori [Sample] | strong | 数值字段 + 币种关联 |
| **SF-02** | Salesforce | strong | `CurrencyIsoCode` 组织级常量 + `Amount decimal(16,2)`；Address 对象含 line1–postalCode |
| **SN-02** | ServiceNow | convergent | Currency / Unit of Measure 表 + Address 结构化字段 |

证据强度：**strong convergent** → 定论级需求「Kernel 需要金额/数量/地址类型」；不声称完备，仅作为选型依据。

---

## 4. Alternatives

### 首选：第一类类型（本 RFC）

直接在 `FieldType` 语法中声明 `decimal`/`money`/`quantity`/`address`。

**优点：**
- Lower 展开位置集中，`lower.go` 单一 `isComposite()` 分支覆盖表列+资源字段+约束。
- 前端 `PageField.Type` 保留逻辑类型，货币/单位直接透传。
- 方案最简洁，不产生中间 IR 层。
- 卫星常量列 `Nullable: false` + `ConstValue` 确保运行时不可篡改。

**缺点：**
- Kernel 语法增长（4 个新类型 + 3 个参数空间）。
- v1 禁止 `computed`，CEL 类型系统暂不支持 `money` 乘积。

### 备选 A：通用 struct 复合字段

引入 `composite` 类型 + 子字段列表，允许用户自定义子字段集合。

**缺点：**
- 要求扩展 CEL 类型系统（`struct` 成员访问）；
- 降低编译器确定性（子字段名自由）；
- 对 quote-to-cash 的 "金额=string" 问题依然可以用，但模板层需要为每个复合体编写 join logic。
- 超出 0.3 增量范围，属于 Level 3 候选。

**结论：** 不进本批，在 RFC Alternatives 中记录。

### 备选 B：纯基元组合

用 `decimal` + `enum(currency_code)` 模拟 `money`，用 `string` + `reference(Address)` 模拟 `address`。

**缺点：**
- 每行可变币种 → 违反 quote-to-cash "组织币种固定" 的实际约束；
- 地址重复建模 → 同一系统内地址格式不一致；
- 模板层额外处理 join logic 与常量填充。

**结论：** 次优解，不作为首选。

---

## 5. Spec Impact

| 文件 | 变更 |
|------|------|
| [02-kernel.md](../../spec/02-kernel.md) §2.1 | `FieldType` grammar 增补 `decimal | money | quantity | address` |
| [02-kernel.md](../../spec/02-kernel.md) §2.4 | `money`/`address`/`decimal` 由 Unspecified 改 **Specified（0.3.0 + RFC-0015）**；新增 `quantity` 行 |
| [02-kernel.md](../../spec/02-kernel.md) §7 (Conformance) | Conformance 表更新：`money`/`decimal` 从 Unspecified 改 Specified |
| [02-kernel.md](../../spec/02-kernel.md) §8 (Traceability) | 字段类型扩展追溯至 `RFC-0015` + `conformance/level-2/procurement/` |
| [level-2-profile.md](../../spec/level-2-profile.md) §1 | 排除清单移除 money/decimal/quantity/address；补充 date/datetime/percent/journal/integer（0.4 候选） |
| [level-2-profile.md](../../spec/level-2-profile.md) §8 | 新增"字段类型系统（0.3.0 起）"章节：L2-FTS-001 ~ L2-FTS-006（版本门控、lowering 语义、required 传播、卫星常量、computed 禁止、排除清单移除） |
| [07-conformance.md](../../spec/07-conformance.md) §3 | "字段类型扩展"从后续候选移入已规范清单 |

---

## 6. Conformance Impact（Informative — 已落地）

> **收口指针（D-47 Q1）：** 本文的 conformance 断言由 [level-2-profile.md §8](../../spec/level-2-profile.md) 与 `conformance/level-2/procurement/` 承载；本节为历史清单（Informative），不作为新增符合性要求的来源。

新增 conformance level-2 套件 `procurement/`：

| 断言 ID | 类型 | 判定 |
|---------|------|------|
| `kernel.field_types.decimal` | Expansion | `PurchaseOrderLine.seq`（decimal, scale=2）→ backend `decimal(19,2)` |
| `kernel.field_types.money` | Expansion | `Product.list_price`（money, CNY）→ backend `decimal(19,2)` + `list_price_currency char(3)`；后端 const_value = `CNY` |
| `kernel.field_types.quantity` | Expansion | `Product.stock_level`（quantity, ea）→ backend `decimal(19,2)` + `stock_level_unit varchar(16)` |
| `kernel.field_types.address` | Expansion | `Supplier.address`（address, required）→ 6 个子字段；仅 `line1` 继承 `required` |
| `kernel.field_types.procurement_golden` | Generated Target | 编译 procurement → 期望 IR golden 比对 |
| `negative.procurement_version_gate` | Negative | BIR `0.2` 文档用 `money` → `PROC-001` |
| `negative.procurement_missing_currency` | Negative | `money` 缺 `currency` → `KERN-009` |
| `negative.procurement_satellite_collision` | Negative | `total` (money) + `total_currency` (string) 冲突 → `KERN-009` |
| `negative.procurement_computed_rejected` | Negative | `money` + `computed` → `EXPR-TYPE-001` |

---

## 7. Migration

**BIR 0.2 → 0.3：**

- 0.3 是 0.2 的超集。`string`/`integer`/`enum`/`reference`/`principal` 不受影响；
- `computed` 字段对 4 新类型禁止（`EXPR-TYPE-001`），CEL 类型系统暂不支持 `money` 乘积；
- "每行币种可变" 场景可用 `decimal` + `enum` 币种码基元组合，或后续 RFC 扩展 `currency` 为动态值。

**迁移指南：**

1. 识别 BIR 中 `type: string` 的金额字段（名含 `price`/`total`/`amount`/`limit`）；
2. 改为 `type: money`，指定 `currency`；
3. 识别 `type: string` 的库存/数量字段（名含 `qty`/`stock`/`level`）；
4. 改为 `type: quantity`，指定 `unit`；
5. 运行 `scc compile` + `scc conformance --level all`。

---

## 8. Test Plan

>⚠️ **本表的存续状态（2026-10-05 核实）**：下表 7 行中**2 行的证据文件从不存在**
> （标注为 ❌ 失效）。**保留失效行而非删除**——「曾声称存在、实际不存在」本身是
> 需要留档的信息，删除会让人以为从未规划过。失效行的**行为**部分已被现存证据
> 覆盖（见括注），故它们不构成覆盖缺口，只构成**文档与仓库不符**。
> 核实方式：`grep -rl "func <TestName>" internal/` 与文件存在性检查。

| 阶段 | 测试 | 命令/文件 | 状态 |
|------|------|-----------|------|
| **Bir 正例** | 0.3 文档使用 4 类型 → 通过 | `internal/bir/field_types_test.go:TestFieldTypeSystemPositive` | ✅ 存活 |
| **Bir 负例** | 0.2 用 money → PROC-001；缺 currency/unit → KERN-009；computed 配 money → EXPR-TYPE-001 | `TestFieldTypeSystemVersionGate` / `TestFieldTypeSystemInvalidParams` / `TestFieldTypeSystemComputedRejected` | ✅ 存活 |
| **Bir 负例** | `total` (money) + `total_currency` (string) 冲突 → KERN-009 | `TestCompositeSatelliteNameCollision` | ✅ 存活 |
| **Lower 展开** | procurement → backend `decimal(19,2)` + `_currency` 卫星；address → 6 子字段 | ~~`internal/pass/field_expand_test.go`（新增）~~ | ❌ **失效**：该文件从未存在。`internal/pass/field_expand.go` 存在，但无同名测试。**行为现由 `level2.procurement` golden 覆盖**（address 六卫星自 `84660b7` 起被实际比对，见下方 Golden 行） |
| **渲染** | registry preflight 缺碎片 → 编译失败 | ~~`internal/render/pipeline/crud_backend_vm_test.go`（新增）~~ | ❌ **失效**：该文件从未存在。`internal/render/pipeline/crud_backend_vm.go` 存在，但 `internal/render/pipeline/` 下无对应测试，且全仓库无测试引用 `crudBackendVM`。**该行为目前无自动化覆盖** |
| **Golden** | procurement 产出 IR golden + 期望 manifest | `conformance/level-2/procurement/expected/` | ✅ 存活（**2026-10-05 `84660b7` 才真正接线**，此前目录存在但 runner 从未读取，见下） |
| **端到端** | 生成的后端 acceptance test → money 缺省回填 + 错误币种被拒绝 | `examples/procurement/acceptance/GeneratedProcurementTest.php` | ⚠️ 文件存在，但**无 CI 引用**（仓库无 `.github/workflows/`），可执行性未验证 |

**Golden 行的接线史（勿再误判为「已覆盖」）**：本行曾长期是**假声明**——
`conformance/level-2/procurement/` 自字段类型系统落地即存在，但 `runLevel2`
从未读取它，`scc conformance` 全绿与它无关。其 golden 停在 2026-09-02
（`fd31109`），而 `search_fields` 于 2026-09-10（`775b4db`）才进入编译器：
**未接线 ⇒ 不会变红 ⇒ golden 永远停在旧世界**。已在 `84660b7` 接线为
`level2.procurement` 检查。这是 `address` 六卫星展开在全仓库**唯一**的回归保护
（`address_*` 键仅存在于本目录的 backend/frontend golden 中）。
详见 `spec/02-kernel.md` §8 同名注记与
`docs/planning/integrate-sc-mini/reports/dead-fixture-wiring.md`。

---

## 9. Assumptions (v1 边界)

| 假设 | 理由 |
|------|------|
| 每字段币种/单位为**固定常量** | quote-to-cash 组织币种固定；"每行可变"走基元组合 |
| v1 禁止 `computed` 在 4 新类型上 | CEL 类型系统扩展（money 乘积等）留后续 |
| address 子字段集合为规范常量（6 项） | 六方收敛一致；通用 struct 复合字段留备选 A RFC |
| 不含 `date`/`datetime`/`percent`/`journal` | 同为 §2.4 Unspecified，列 0.4 候选 |
| integer 前端控件维持现状（文本输入） | 不顺带升级，专注本批范围 |
| 列表列（list.vue.jet）v1 保持裸值显示 | 格式化属 Presentation Spec（X6 pending），不越界 |

---

## 10. References

| 链接 | 说明 |
|------|------|
| [02-kernel.md §2.4](../../spec/02-kernel.md) | 字段类型表 |
| [level-2-profile.md §8](../../spec/level-2-profile.md) | 字段类型系统 L2 规则 |
| [examples/procurement/](../examples/procurement/) | BIR 0.3 采购管理样例 |
| [conformance/level-2/procurement/](../conformance/level-2/procurement/) | Conformance 套件 |
| `internal/bir/field_types.go` | 参数校验 + 卫星展开 |
| `internal/pass/field_expand.go` | Lower 展开逻辑 |
