
# 字段类型系统 v1：decimal / money / address / quantity（BIR 0.3 + Spec 0.3.0）

## Summary

补齐 BIR 缺失的数值与复合字段类型，解决当前"金额只能建模成 `string`"的痛点（quote-to-cash 的 `list_price`/`grand_total` 现状）。走完整规范路线：RFC-0015 规范化 4 个 Kernel 新类型 → Spec 0.3.0（MINOR，新类型成为 0.3 核心，Level 2 核心保持冻结）→ BIR 0.3 版本门控 → 编译器全链路实现 → 新增独立采购样例验收。`date`/`percent` 不在本批。

**四个新类型（BIR 语法与物理形态）：**

| 类型 | BIR 参数 | 物理列（Lower 展开） | 行业对齐 |
|------|---------|---------------------|---------|
| `decimal` | `scale`（0–8，缺省 2） | `<name> decimal(19, scale)` | 所有 ERP 的数值基座 |
| `money` | `currency`（ISO 4217 3 位大写码，必填）+ `scale`（缺省 2） | `<name> decimal(19, scale)` + `<name>_currency char(3)`（常量，系统维护） | SAP 金额+币种键、Salesforce 组织币种 |
| `quantity` | `unit`（码字符串，`^[A-Za-z0-9]{1,16}$`，必填）+ `scale`（缺省 2） | `<name> decimal(19, scale)` + `<name>_unit varchar(16)` | SAP UoM / ISO 80000 码 |
| `address` | 无参数 | 6 个标准子字段列：`<name>_{line1,line2,city,region,country,postal_code}`（均 string 255） | Salesforce Address / SAP BP 地址六方收敛 |

## 规范层（先于代码）

- 新 RFC `docs/rfcs/RFC-0015-field-type-system.md`（draft），按 `spec/08` §4.2 全章节：Summary / Motivation（quote-to-cash 金额=string 实证）/ Corpus evidence（OD-02、DL-07、PD-06、EN-02、SF-02、SN-02 六方收敛，不得声称完备）/ Alternatives（首选：第一类类型 vs 备选 A 通用 struct 复合字段 vs 备选 B 纯基元组合，写明 trade-off 与"为什么不是 Pattern"）/ Spec impact / Conformance impact / Migration / Test plan。登记进 `docs/rfcs/README.md` 索引与 `spec/appendix-b-open-decisions.md`。
- `spec/02-kernel.md`：§2.1 `FieldType` grammar 增补 4 类型；§2.4 表中 `money`/`address`/`decimal` 由 Unspecified 改 **Specified**（标注 0.3.0 + RFC-0015），新增 `quantity` 行；定义类型专属参数校验规则（复用 `KERN-009` 语义：`currency` 码格式、`scale` 区间、`values`/`target` 禁配、v1 禁止 `computed`）。
- `spec/level-2-profile.md`：新增"字段类型系统（0.3.0 起）"版本门控章节（含 lowering 语义：复合展开规则、`required` 传播规则——field 必填 → 仅 `line1` 必填、卫星列系统维护常量），并在 L2-SCOPE-001 的排除清单注明 money/decimal 已于 0.3.0 规范化；`spec/07-conformance.md` 将"字段类型扩展"从"后续版本候选"移入已规范清单。
- 版本基线：BM Spec `0.2.0-rc.1` → `0.3.0-rc.1`（`conformance.yaml` `spec_version` 同步）；BIR 版本 grammar 新增 `"0.3"`。

## 编译器核心（Go）

- `internal/bir/`：`types.go` Field 增加 `Currency`/`Unit`/`Scale`（omitempty）；`validate.go` 的 `allowedFieldTypes` 增 4 类型 + 版本门控（0.1/0.2 文档使用 → `PROC-001`）+ 类型专属参数校验。`validate.go` 已 805 行，类型专属参数校验抽到新文件 `internal/bir/field_types.go`（满足 500 行纪律）。
- `schemas/business.ir.schema.yaml`（design contract，手工同步）：`version` enum 增 `"0.3"`；field `type` enum 增 4 类型；按 enum/reference 的 `allOf` 模式补 4 组条件规则（money 必填 currency 等）；同步 `internal/bir/schema_consistency_test.go` 的 `runtimeVersions`。
- `internal/pass/lower.go`（566 行，新增展开逻辑抽到新文件 `internal/pass/field_expand.go`，`buildTable` 与 `buildResource` 共用单一展开助手保证 DRY）：
  - 表列：4 类型按上表展开（money/quantity 各 2 列、address 6 列、decimal 1 列）；卫星列 `Nullable: false`。
  - 资源字段：投影为**平铺**资源字段——主部分用业务字段名（`total_amount`，type `decimal`），卫星部分用列名（`total_amount_currency`）；REST 载荷即平铺键。
  - 约束（`fieldConstraints`）：主部分 → 新增 `numeric` 约束 kind；卫星列 → 复用现有 `enum` kind（values=[常量]）；address 子字段 → 现有 `string` kind，`required` 仅传 `line1`。
  - 前端投影：`PageField.Type` 保留逻辑类型（4 新类型之一），money/quantity 的 `Currency`/`Unit` 透传（`internal/tir/types.go` PageField 增两个 omitempty 字段）；`PageCol` 类型直通。
- `internal/tir/types.go` + `schemas/backend.ir.schema.yaml`：Column 增 `Scale`（omitempty）；schema 列 type enum 增 `decimal`。`schemas/frontend.ir.schema.yaml` 字段 type enum 增 4 类型。
- Normalize/Expand pass 不动（新类型直通；`scale` 缺省在 Lower 落地，不写回 BIR——守住"物理/缺省不进规范化 BIR"边界）。

## 模板与渲染

- Laravel：新 `templates/laravel/overlays/columns/decimal.php.jet`（`$table->decimal(name, 19, scale)`）+ `registry.yaml` `columns.decimal`；新 `constraints/numeric.rule.jet` + `constraints.numeric`。`internal/render/pipeline/crud_backend_vm.go` `toMigTable` 增 `case "decimal"`（Preflight 已保证未登记类型编译失败）；Model 的 `booted()` 填充卫星常量列（model 碎片 + VM 小改，无新类型时生成物不变）。
- Vue：`templates/vue/overlays/fields/` 新增 `decimal`/`money`/`quantity`/`address` 四个目录（各含 form_item/init/setup/mount 4 碎片）：decimal=数字输入；money=数字输入+币种后缀（init 阶段按常量自动回填载荷）；quantity=数字输入+单位后缀；address=6 输入的组合卡片（单一 form-item 标签）。`registry.yaml` 四组映射各增 4 条目；`internal/render/pipeline/crud_frontend.go` 的 Preflight 机制天然覆盖，无需改逻辑。
- 列表列（list.vue.jet）v1 保持裸值显示，不做格式化——格式化属 Presentation Spec（X6 pending），不越界。

## 样例与验收（新增，不动现有套件）

- 新样例 `examples/procurement/`（BIR 0.3）：`Supplier`（`address` + `credit_limit` money CNY）、`Product`（`list_price` money CNY + `stock_level` quantity ea）、`PurchaseOrder`（supplier reference + `order_total` money + `delivery_address` address + lifecycle）、`PurchaseOrderLine`（master-detail，`qty` quantity + `unit_price` money）。
- 注入式验收 `examples/procurement/acceptance/GeneratedProcurementTest.php`：money 创建时币种缺省回填 + 错误币种被 FormRequest 拒绝；quantity/address 往返；decimal 精度。按 AGENTS-01.md §7 用白名单镜像 `scc-acceptance-php:8.4` 容器 + `mysql:8.0` 跑通。若 `.github/workflows/ci.yml` 显式枚举验收目录，补 procurement 一条。
- quote-to-cash 与 crm **一律不动**（golden、GeneratedCRMTest/GeneratedLevel2Test 零回归）。

## Test Plan

- Go：`go vet ./...`、`go test -count=1 -race ./...`；新增单测——bir（0.3 正例含 4 类型；负例：0.2 文档用 money→PROC-001、非法 currency 码、computed 配 money→KERN-009、缺 unit）；lower（列展开/资源平铺/约束形状）；render（registry preflight 缺碎片即失败）。
- Golden：现有 `testdata/` 与 `conformance/level-1|2` 既有 golden 不变（样例未用新类型）；新增 `conformance/level-2/procurement/`（input + 期望 IR golden + manifest 条目 `kernel.field_types.*`）与 `conformance/level-2/negative/` 反例（版本门控、参数非法）。`scc conformance --level all` 全绿。

> ⚠️ **上句「全绿」曾长期掩盖一个事实（2026-10-05 补记，保留此段以免重蹈）**：
> 这句话**本身为真**，但写下时 `conformance/level-2/procurement/` **从未被任何 runner 读取**——
> 即上文刚承诺「新增」的那个目录，其 golden 一次都没被执行过。
> 所以「conformance 全绿」**不构成「新增 golden 已生效」的证据**，二者在当时是脱节的。
> 该目录的 golden 停在 2026-09-02（`fd31109`）而 `search_fields` 于 2026-09-10
> （`775b4db`）进入编译器，因为不会变红所以从未刷新。
> 已于 `84660b7` 接线为 `level2.procurement` 检查（conformance 50/50，x6 77/77）。
> **教训**：验收里写「全绿」时，若同时声称新增了 golden，必须另行确认那个 golden 被读到；
> 「全绿」只能证明**被执行过的检查**是绿的，不能证明**没被执行的检查**背后是绿的。
- 文档同步：`agent.md` §2 已实现状态、`docs/mvp/ir-mvp.md` 字段类型表、`docs/extension-mechanism.md` 相关表述；`scc validate`/`scc version` 输出核对。

## Assumptions（v1 边界，RFC 中写明）

- 每字段币种/单位为**固定常量**；"每行币种可变"走基元组合（`decimal` + `enum` 币种码）或后续 RFC 参数扩展。
- v1 禁止在 4 新类型上声明 `computed`（结构化诊断拒绝）；CEL 类型系统扩展（money 乘积等）留后续。
- address 子字段集合为规范常量（6 项），v1 不支持自定义子字段；通用 struct 复合字段作为 RFC Alternatives 记录，不进本批。
- 本批不含 `date`/`datetime`/`percent`/`journal`（同为 §2.4 Unspecified，列 0.4 候选）。
- integer 前端控件维持现状（文本输入），不顺带升级。
