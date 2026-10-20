# Appendix B — Open Decisions

> **Status:** Informative (registry)  
> **Version:** 0.3.0-rc.1

本附录是跨切裁决的 **登记册**：含仍开放的 Gap / 跨切项，以及已关闭项的 Decision Record。

- **开放项**（RFC `pending` / `draft` / `informed` 且规范未升格）：BM Spec 正文中为 **Unspecified in this version**；实现 MUST NOT 声称符合这些能力。
- **已裁决项**（如 X1 / X2，RFC `accepted`）：保留在表与专节中便于追溯；规范状态以对应 Spec 章节与 appendix-a 为准（Specified），**不得**因仍列于本附录而当作 Unspecified。

来源：[corpus/inventory.md §4](../corpus/inventory.md)。编号与语料 Gap 清单（G1–G15）对齐，并补充跨切裁决项。

---

## 1. Decision Registry

| ID | 主题 | 证据强度 | 候选去向 | 规范落点 | RFC | 优先级 |
|----|------|---------|---------|---------|-----|--------|
| **G1** | 运行时自定义字段/实体 | strong (8 systems) | extension slot / 重编译即配置 / 域限制 | 02-kernel, 08 | pending | P0 |
| **G2** | 声明式副作用动作（触发-条件-动作） | strong (8 systems) | `ActionRule` + sync/async 语义 | 05, 06 | pending | P0 |
| **G3** | 实体多角色/子类型 | convergent | Pattern(role 参数) | 03-patterns | pending | P1 |
| **G4** | 时间触发器 | convergent | G2 的 schedule 事件 | 05 | pending | P2 |
| **G5** | 带角色的关联 | convergent | 中间实体 + 指南 | 02-kernel (informative) | pending | P2 |
| **G6** | 模块化扩展（overlay） | single | import/overlay 机制 | 08, 01 | pending | P2 |
| **G7** | per-state 字段约束 | strong | lifecycle Pattern 参数 | 03-patterns | pending | P1 |
| **G8** | 实体转化 | convergent | document-flow Pattern | 03-patterns | pending | P2 |
| **G9** | 实体合并 | weak | crud 扩展动作 | 03-patterns | pending | P3 |
| **G10** | 实例级权限覆盖 | convergent | 共享表机制 | 03-patterns | [RFC-0009](../docs/rfcs/RFC-0009-instance-sharing-permission.md) `accepted` | P1 |
| **G11** | 元数据自省 API | convergent | Target 需求池 | — (out of scope) | pending | P2 |
| **G12** | 实体存储形态变体 | single | 观察名单 | 02-kernel | pending | P3 |
| **G13** | 实体继承 | single (SN, 大规模生态) | Kernel `extends` vs Pattern | 02-kernel | [RFC-0008](../docs/rfcs/RFC-0008-entity-inheritance.md) `draft` | P1 |
| **G14** | 时态数据模型 | single (WD, 域公理) | **字段类型部分已收口**（`date`/`datetime` 升 Specified）；effective-dating / 双时态 / correction-rescind 仍开放 | 02-kernel / 01-scope | [RFC-0023](../docs/rfcs/RFC-0023-bir-temporal-types.md) `accepted`（部分） | P1 (域相关) |
| **G15** | 过账序 / 倒签重算（Repost） | convergent（EN-ST-07；ledger 专项） | `posting_order` ∈ Pattern；Repost ∈ Target/Escape | 03-patterns（ledger） | [RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) `draft` | P1 |

### 跨切裁决（非 G 编号）

| ID | 主题 | 证据 | 规范落点 | RFC | 优先级 |
|----|------|------|---------|-----|--------|
| **X1** | 权限组合代数选型 | OD-32, SF-20, SN-20 | 03-patterns (权限族) | [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) `accepted` | P0 |
| **X2** | 关系属主强度（Lookup vs Master-Detail） | SF-03, EN-04, DL-04 | 02-kernel | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) `accepted` | P0 |
| **X3** | ownership 是否 Kernel 内建 | SF-06, SN-32 | 02-kernel vs 03 | pending | P1 |
| **X4** | Business DSL 具体语法 | BCT §6 | 01-scope | pending | P1 |
| **X5** | Enrichment 标准表示 | MVP 实践 | 02-kernel §4 | [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) `draft` | P2 |
| **X6** | Presentation Spec 接线与 conformance | [PRESENTATION.md](../theory/PRESENTATION.md)；产品呈现与业务 diff 分离 | BCT / Frontend IR；非 BM Kernel | [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) `scope-bounded` | P1 |
| **X7** | 配置分层：BIR 包络 vs 租户配置面（双姿态 product/embedded） | BM-SPEC §1.5；SRA 岗位可配；sra-laravel admin off/overlay | 01-scope；field-security 样板 | informed（原则+双姿态已立；`config_posture` RFC 可后补） | P0 |
| **X8** | i18n / localization 落点（横切，非 Pattern） | lookup.yaml `unspecified.localization`；EP-13 code+name | 内容 i18n → 02-kernel `localized_string` + `lookup.display_i18n`/`code_field`；结构标签 i18n → Presentation 层 | [RFC-0007](../docs/rfcs/RFC-0007-i18n-localization.md) `accepted`（§11 阶段 B 已交付；`storage.i18n` 策略仍 D-45 不做） | P1 |
| **X9** | 字段类型扩展：money/decimal/quantity/address | OD-02, DL-07, PD-06, EN-02, SF-02, SN-02 | 02-kernel `FieldType` | [RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md) `accepted` | P1 |
| **X10** | Endpoint 身份键：单一字段 vs 复合键 | `EndpointCap.Resource` 一身二职（§3.2 身份键与 §4.2 宿主归属压在同一字段）⇒ 一个实体在合法 CapIR 中最多 1 个 endpoint | 03-pattern-composition §3.2 / §4.1；§4.2 不变量保留不变 | [RFC-0016](../docs/rfcs/RFC-0016-endpoint-identity-key.md) `accepted` | P0 |

---

## 2. G1 — 运行时自定义字段/实体

**问题：** 编译期模型与运行时扩展如何共存？

**语料：** DL-10, PD-06/07, EN-08, SF-05, SN-05, WD-05, IN-03/04, EP-01

**关键对照：**

- Mongoose（IN）：原生元模型扩展，升级自动前移
- Epicor（EP）：后补 UD 层，类型安全沿扩展链丢失

**候选路线：**

1. 编译期预留 extension slot，运行时只填 slot；
2. 划出适用域，BM 不承诺通用运行时扩展；
3. 「重编译即配置」——扩展即 BIR 变更，靠 CI 部署。

**不属于当前规范。** Level 2 RFC 前不得实现为 conformance 要求。

---

## 2b. X7 — 配置分层：BIR 包络 vs 租户管理员配置面

**问题：** 哪些必须由产品/BIR 锁定（不变业务知识），哪些允许租户管理员在运行时 overlay（企业个性化）？如何与「规则写死进 BIR、编译最轻」的嵌入式交付兼容？

**与 G1 划界：** G1 专指**结构侧**运行时自定义字段/实体；X7 是总原则，覆盖授权矩阵、角色任命、目录数据等**配置面**。G6（模块 overlay）是另一类扩展机制，勿混。

**原则（已写入）：** [theory/BM-SPEC.md §1.5](../theory/BM-SPEC.md)（含**双姿态**）；Scope 对照 [01-scope-and-model.md §2.3](01-scope-and-model.md)。

```text
config_posture: product | embedded   # BIR 根或 Target 默认；BIR 显式优先

product  → 默认 admin: overlay
           readable_by / roles = recommend（+ 可选 floor/ceiling）
           effective = clamp(floor ∪ overlay ∪ recommend?, ceiling?)

embedded → 默认 admin: off
           readable_by / roles = 编译期封闭终态
           effective = BIR 列表；不发射 overlay 管道
```

项级 `admin: overlay|off` 可覆盖姿态默认。根字段正式 schema RFC 可后补；**本轮文档名锁定为 `config_posture`**。

**权限样板：** [`docs/patterns/field-security.md`](../docs/patterns/field-security.md)。  
**实现证明：** [`packages/sra-laravel/docs/USAGE.md`](../packages/sra-laravel/docs/USAGE.md) `admin: overlay|off`。  
**相关：** X1（权限组合代数）、G1（结构扩展）、G6（模块 overlay）、multi-company Pattern（[RFC-0006](../docs/rfcs/RFC-0006-multi-company-tenancy.md) 消费本双姿态：product 锁 partition、embedded 允许 overlay）。

**状态：** `informed` — 原则、双姿态与样板已立；完整根字段 RFC 可后补。

- **product：** 不得把「每租户 fork BIR 加角色」当作合规配置路径。
- **embedded：** 「改 BIR 再编译」为显式契约，不是 product 反模式。

---

## 2c. X8 — i18n / Localization 落点（横切，非 Pattern）

**问题：** 多语言（目录 display、code+name、实体/字段/枚举 label）应落在哪一层？是否该成为独立 Pattern？

**语料：** `lookup.yaml` `unspecified.localization: [display_i18n, code_plus_name]`（原 "No cross-system normative shape yet"）；EP-13（code+name 拆分）；OD-07（enum 封闭值）。

**裁决（[RFC-0007](../docs/rfcs/RFC-0007-i18n-localization.md) `accepted`，2026-10-15）：** i18n **不是**业务 Pattern（无业务不变量、不展开动作/页面），按「拆分」落点：

- **内容 i18n**（目录 display、code+name）进 **Kernel**：新增 `localized_string` 字段类型（[02-kernel.md §2.4](02-kernel.md)）；`lookup` 新增 proposed `display_i18n` / `code_field` 参数（[patterns/registry/lookup.yaml](../patterns/registry/lookup.yaml)）。
- **结构标签 i18n**（entity/field/enum `label`）进 **Presentation / Target 层**消息目录，不进 BIR——对齐 [02-kernel.md §3.3-3.4](02-kernel.md) 呈现提示 deprecated-toward-PS、Target 污染检查。

**协调矩阵（enum / lookup / reference × i18n）：** 见 RFC-0007 §6——`enum` 仅翻译选项 label（PS 层，values 封闭）；`reference` 透明继承目标 `display`（目标为 `localized_string` 时自动多语）；`lookup` 为内容 i18n 主载体（code+name 拆分）；结构标签归 PS。

**状态：** `accepted` — 核心落点已写入 [02-kernel.md §2.4](02-kernel.md) 与 [03-patterns.md](03-patterns.md)；RFC-0007 §11 静态轨（应用级 `locales:`、key 派生、I18N 诊断族）**阶段 B 已交付**（BIR 0.6）；动态轨 `storage.i18n` 仍待 target 声明（D-45）。

---

## 3. G2 — 声明式副作用动作

**问题：** `on <event> when <expr> do <action>` 的语义与事务边界？

**语料：** OD-25, DL-23, PD-24, SF-31, EN-24, SN-30/31, IN-11, EP-10/11

**定论级参照：** EN-24 / EP-11 的 sync（事务内，失败回滚）vs async（事务后，不回滚）二分。

**反面教训：** SN-30 十一层执行序魔数；EP-12 挂点试错——编排语义 MUST 显式，不得转嫁给用户。

**不属于当前规范。**

---

## 4. G13 — 实体继承

**问题：** 子类型独立表 + 独立字段 + 「查父得全体子表」是否进入 Kernel？

**语料：** SN-03（task 层级）, SN-04（dictionary override）

**与 G3 划界：** G3 是同一实体多角色；G13 是子类型有独立结构。

**裁决（草案，[RFC-0008](../docs/rfcs/RFC-0008-entity-inheritance.md) `draft`）：** 接受 Kernel 单继承 `extends`（字段级覆写 + 单表多态 + 查询「查父得全体子」）；语料 single（SN-03/04），建议评审后 `accepted`。规范落点见 02-kernel §2.2（提案性）。

---

## 5. G14 — 时态数据模型

**问题：** effective dating + 双时态 + correction/rescind 是否进入 BM？

**语料：** WD-02, WD-03, WD-04

**域声明：** HCM/财务域的入场券；CRM/ERP 主路径可声明不适用。

**候选路线：**

1. Kernel 字段级 `effective_dated` 标记；
2. temporal Pattern（生效段子表展开）；
3. 规范声明适用域，BM 不覆盖时态。

**部分裁决（[RFC-0023](../docs/rfcs/RFC-0023-bir-temporal-types.md) `accepted`）：** 字段**类型**层已收口——
`date` / `datetime` 由 Unspecified 升为 Specified（[02-kernel.md §2.4](02-kernel.md)），
域可声明时态字段，无需再靠 `created_at` 代偿。**但本条仍为开放**：effective dating（生效段）、
双时态、correction/rescind 三条路线**均未裁决**；RFC-0023 只解决「时态**类型**是否可得」，
不解决「时态**语义**如何建模」。故本条保持 `pending`。

**不属于当前规范**（effective dating / 双时态 / correction-rescind 部分）。

**D-17 显式 defer（D-47 附议包；pending，不闭合 G14 本体）** — 下列三项**本代无声明位**，
不得以 Target/Escape 手写反推为规范能力，也不因 RFC-0023 的字段类型收口而视为已裁：

| 议题 | 状态 | 现行落点 | 说明 |
|------|------|---------|------|
| **锁账 / 结账截止**（period close / lock date） | `pending` | 无声明位 | 无 BIR 字段表达「某期间后禁止过账」；本代靠 Target/Escape 手写 |
| **posting vs effective 双日期** | `pending` | 无声明位（`date`/`datetime` 仅是类型） | 过账日与业务生效日分离未建模；RFC-0003 亦不覆盖 |
| **`exchange_rate_policy` 声明位** | `pending` | 无声明位 | 汇率选取策略无字段/参数槽；不得由 target manifest 私设 |

---

## 5b. G15 — 过账序 / 倒签重算（ledger）

**问题：** 并发或倒签导致余额流水漂移时，重算策略进 Pattern 不变量还是 Target/Escape？

**语料：** EN-ST-07；[ledger-odoo-erpnext.md §7](../corpus/systems/ledger-odoo-erpnext.md)

**RFC 划界草案：** [RFC-0003 §6.6](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md)（`draft`）

| 层 | 规定 |
|----|------|
| BIR / Pattern | `posting_order`（默认 `by_posting_datetime`）；I1 可重放；漂移可检测 |
| Target / Escape | Repost / 倒签重算算法 |

**当前规范状态：** 仍为 Unspecified until RFC `accepted`。Pattern 草案见 [`docs/patterns/ledger.md`](../docs/patterns/ledger.md)。

---

## 6. X1 — 权限组合代数（Closed）

**Decision：** Level 2 默认采纳 SF 风格 **monotone relaxation + OR of grants**；拒绝 per-entity 可配置代数；State/WSB 只能收紧，与 grant OR 分层合取。

**Rationale（语料对照）：**

| 样本 | 模型 |
|------|------|
| Odoo (OD-32) | 全局 AND，组内 OR |
| Salesforce (SF-20) | 底线 + 单调放开（采纳） |
| ServiceNow (SN-20) | ACL 间 OR，字段先于表 |

**RFC：** [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md)（`accepted`）。

**试金石：** [examples/quote-to-cash](../examples/quote-to-cash/README.md) 规则 7/12/13/14；conformance 条目 `expr.permission.composition_algebra`。

**Spec 落点：** Specified（Level 2 MUST）— [03-patterns.md §3.2.1](03-patterns.md)。

---

## 6b. X2 — 关系属主强度（Closed）

**Decision：** Kernel `Relation.strength ∈ { lookup, master_detail }`（EdgeCarrier；`Field.type=reference` 与 `Relation.type=reference` 同型）；缺省 `lookup`；双端配对；强属主图像由 Pattern Expand 承担。拒绝「仅 Pattern、无 Kernel 位」与「L2 第三档及以上强度枚举」作为 Level 2 默认。

**Rationale（语料对照）：**

| 样本 | 模型 |
|------|------|
| Salesforce (SF-03) | Lookup（弱）vs Master-Detail（强：级联、权限随父、roll-up 门控） |
| ERPNext (EN-04) | Child DocType 依附父；`idx` 行序 |
| Dolibarr (DL-04) | 头行表对（如 commande / commandedet） |

**RFC：** [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md)（`accepted`）。

**试金石：** [examples/quote-to-cash](../examples/quote-to-cash/) normalized IR；conformance 条目 `kernel.relation.ownership_strength`。

**Spec 落点：** Specified（Level 2 MUST）— [02-kernel.md §2.5.1](02-kernel.md)。

---

## 7. X6 — Presentation Spec 接线与 conformance

**问题：** Presentation Spec 如何接入参考实现编译管线，并使 Frontend IR / golden / conformance 可检验？

**设计正文（已定）：** [theory/PRESENTATION.md](../theory/PRESENTATION.md)——PS 与 BIR 并列；只引用 BIR 符号；Lower overlay 进 Frontend Target IR；不进 BM Spec Kernel。

**已由 RFC-0010 收口（scope-bounded，PS 不进 Kernel MUST）：**

1. `scc compile` 加载 `presentation.yaml`（或约定路径）并 Validate；
2. Frontend Target IR 扩展 `compose` / `emphasis`（或等价可移植构造）；
3. Presentation Lower 与 BIR `list_columns` / `form_fields` 的优先规则（见 PRESENTATION §5）；
4. golden / conformance 样例（同 BIR、两份 PS → 两套 Frontend IR）；
5. 投影 = 消费集 ∩ 授权（诊断 `PRES-PROJ-001/002`）。

**接线状态：** 已接线完成——Derive Data Projection Pass（`internal/projection`）物化 `data.projection.yaml`，field-security `readable_by` 子集（`internal/pattern/field_security.go`）作为授权输入，裁剪 Backend `Resource.Fields`；conformance `presentation.x6` 含正例（compose/emphasis/form_order/后端裁剪）与 `PRES-PROJ-001` 负例。

**不属于 BM Spec 规范性范围。** 关闭本项不要求修改 Kernel MUST，除非迁移删除 hints。

---

## 8. RFC Submission Checklist

提交 RFC 关闭上表某项时，PR MUST：

- [ ] 更新本附录对应行的 `RFC` 与状态
- [ ] 更新 [appendix-a-traceability.md](appendix-a-traceability.md) 的 `spec_status`
- [ ] 填充对应规范章节（02–05）的 Abstract Syntax / Static Semantics
- [ ] 添加 conformance test 或 golden 样例
- [ ] 更新 [07-conformance.md](07-conformance.md) 的 Level 表（若影响分级）

---

## 9. Priority Guide

| 优先级 | 含义 | 建议顺序 |
|--------|------|---------|
| P0 | 阻塞 Level 2/3 语义定义 | X7, G1, G2 |
| P1 | Level 2 核心 / 管线扩展 | G7, G15, X3, X4（G10/G13/X6 已由 RFC-0009 / RFC-0008 / RFC-0010 收口） |
| P2 | Level 3 或 Target | G4–G6, G11, X5 |
| P3 | 观察/弱证据 | G9, G12 |

**已关闭（不再占用开放 P0）：** X1、X2 — 见 §6 / §6b。

**观察命名（非本表 Gap）：** [SRA 干系人关系型授权](../theory/SRA.md)——系统境 × 对象干系人 × 关联传导；与 X1/G10 相关。**不**升格为单一 Pattern；分解见 [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`；`stakeholder`、`permission-propagation`、master-detail `controlled_by_parent`、WSB 横切）。

此优先级为 informative，最终由 RFC review 调整。

---

## 10. 当前不可表达（D-47 Q5）

**性质：** Informative 登记。下列三型在**本代声明层写不出**，也不存在 Expand 执行落点。
登记用途是让「本代不开」可被检查：不得以下一轮的草案或实现把其中之一当作现行 MUST。

| 场景 | 本代为何不可表达 | 现行边界 | 需要的开口（未裁） |
|------|-----------------|---------|------------------|
| **按记录例外**（deny / except / revoke） | 权限组合只有「析取 grant + 合取收紧」，无否定算子 | Profile 禁令不变；不得以 `current_user` 扩字段代偿 | 新的权限算子形状 + Profile 演进 |
| **临时授权到期** | 无有效期字段、无时间窗谓词、无到期清理语义 | 授权为静态声明；`datetime` 类型不代表时间窗授权 | 授权有效期声明 + 生效/失效语义 |
| **按组共享** | 实例共享（RFC-0009）为 **Profile 外**；无组→实例的共享关系 Expand | 组属主 / 组共享不得编译为现行符合性要求 | 组模型 + 共享 relation 形状 + Profile 裁决 |

⛔ 以上三型**不是**「永远不做」，而是「本代无声明位」。若下一轮要做，MUST 走新裁决 +
新 Capability/Expand 形状 + Profile 演进，不得直接改 `current_user` 现行封闭集
（`{id, roles}`，见 [level-2-profile.md](level-2-profile.md)）。
