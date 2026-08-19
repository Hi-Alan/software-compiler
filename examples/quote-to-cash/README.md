# Quote-to-Cash — Business Model 参考案例

> **Status:** Informative reference case (v0.1)  
> **Also known as:** Quote-to-Cash（常简称 [Q2C](../../docs/abbreviations.md#q2c)）  
> **Spec version:** `0.1.0-skeleton`  
> **Conformance:** Level 1 见 [`business.ir.yaml`](business.ir.yaml)；L2 七元组见 [`business.ir.normalized.yaml`](business.ir.normalized.yaml)；语义参考见 [`business.model.yaml`](business.model.yaml)

本目录是 [BM Spec](../../spec/README.md) 的 **golden 参考样例**：规范正文说人话，本案例 + conformance 断言才是仲裁依据。设计依据见 [theory/BM-SPEC.md](../../theory/BM-SPEC.md) §4.2。

与 [`examples/crm/`](../crm/) 的关系：CRM 保留为 Level 1 最小基线；本案例自包含完整 Quote-to-Cash 拓扑，不修改 CRM 与 `testdata/crm/`。

---

## 1. 业务叙事

一家 B2B 企业销售团队的标准闭环：

```mermaid
flowchart LR
    subgraph master [主数据]
        Customer
        Product
        Contact
    end
    subgraph quote [报价阶段]
        Quote --> QuoteLine
    end
    subgraph order [订单阶段]
        SalesOrder --> OrderLine
    end
    subgraph invoice [开票阶段]
        Invoice --> InvoiceLine
    end
    Customer --> Quote
    Customer --> SalesOrder
    Quote -->|"document-flow: convert"| SalesOrder
    SalesOrder -->|"document-flow: generate"| Invoice
    Product --> QuoteLine
    Product --> OrderLine
```

### 业务规则清单（15 条）

| # | 规则 | 四层归类 | 语料 |
|---|------|---------|------|
| 1 | 报价/订单头行 master-detail；行金额 = qty × 单价；头合计 = Σ行金额 | Pattern + Expression | OD-06, SF-13 |
| 2 | 报价状态：草稿 → 已发送 → 已成交 / 已失效 | Pattern lifecycle | OD-20 |
| 3 | 报价转订单保留溯源链 | Pattern document-flow | DL-03 |
| 4 | 订单金额 > 50,000 需经理审批 | Pattern approval + Expression | DL-25, WD-21 |
| 5 | 订单行确认时快照单价 | Pattern snapshot | DL-05, MD-12 |
| 6 | 单据编号按年度重置 | Pattern sequence | EN-07 |
| 7 | 销售只能看自己负责的报价/订单 | Pattern ownership | SF-06 |
| 8 | 成本价仅财务可见 | Pattern field-security | SF-20 |
| 9 | 审批通过后异步发送合同短信 | Escape Service | BM-SPEC §3 |
| 10 | 授信校验调用外部征信 | Escape Function | SF-10 |
| 11 | 明细 qty > 0；行金额派生只读，不可手工修改 | Expression + G7 | OD-10, SN-10 |
| 12 | 部门经理可查看本部门所有报价/订单 | Pattern org-scope | OD-31, WD-31 |
| 13 | 销售助理可查看分享给自己的报价/订单 | Pattern sharing / G10 | PD-32, SF-23 |
| 14 | 总经理可查看本租户所有报价/订单 | Pattern rbac | EP-13 |
| 15 | 报价/订单提交审批后不可修改 | lifecycle × approval 交互 | SF-30, POEA §4.2 |

---

## 2. 四层语言架构归类

| 层 | 本案例内容 | 文件位置 |
|----|-----------|---------|
| **Kernel** | 11 实体、money/enum/reference 字段、master-detail 关系强度 | `business.model.yaml` / `business.ir.normalized.yaml` |
| **Pattern** | crud, master-detail, lifecycle, approval, ownership, org-scope, sharing, rbac, … | `entities[].patterns` |
| **Expression** | qty>0、line_total 派生、合计聚合、审批阈值、权限谓词 | `constraints`（normalized 顶层 C） |
| **Escape** | credit_score、send_contract_sms、generate_invoice_pdf | `capabilities`, `workflows`（normalized 顶层 W） |

机器可读追溯：[`traceability.yaml`](traceability.yaml)

---

## 3. 实体一览

> **层级说明：** 下表 Pattern 集合描述 **Business Model / L2+ 规划语义**（见 `business.model.yaml`、`business.ir.normalized.yaml`）。**Level 1 可编译子集**仅 MVP schema + `crud`（见 `business.ir.yaml` 与 [MVP.md](../../MVP.md)）；ownership / approval 等尚未被 `scc` Expand。

| 实体 | 角色 | 主要 Pattern |
|------|------|-------------|
| Customer | 客户主数据 | crud, ownership, org-scope, audit-log |
| Contact | 联系人 | crud（弱引用边 `strength: lookup`，不挂 Pattern lookup） |
| Product | 商品 | crud, field-security |
| Quote | 报价单头 | crud, master-detail, lifecycle, approval, ownership, org-scope, sharing, rbac, sequence, audit-log |
| QuoteLine | 报价明细 | master-detail 子实体；qty/line_total 约束 |
| SalesOrder | 销售订单头 | 同上 + snapshot, document-flow；credit_score 校验 |
| OrderLine | 订单明细 | master-detail + snapshot；qty/line_total 约束 |
| Invoice | 发票头 | crud, master-detail, lifecycle, sequence, document-flow |
| InvoiceLine | 发票明细 | master-detail 子实体 |
| RecordShare | 实例级共享（G10） | crud, audit-log |
| User | 用户（权限主体） | crud |

---

## 4. 权限模型

读访问由四条谓词 **OR 析取**（[RFC-0001](../../docs/rfcs/RFC-0001-permission-composition-algebra.md) 试金石；模型 `monotone_relaxation`）：

```mermaid
flowchart TD
    subgraph readAccess [读访问判定]
        O[ownership: owner == me]
        S[sharing: current_user.id in shared_with]
        D[org-scope: sales_org in managed_orgs]
        T[rbac: general_manager read all]
    end
    User[当前用户] --> O
    User --> S
    User --> D
    User --> T
    O --> Allow[允许读取]
    S --> Allow
    D --> Allow
    T --> Allow
```

| 角色 | 可见范围 | 机制 |
|------|---------|------|
| 销售（owner） | 自己负责的记录 | ownership |
| 销售助理 | 上述 + 被分享记录 | sharing / RecordShare |
| 部门经理 | 本部门全部 | org-scope |
| 总经理 | 本租户全部 | rbac |
| 财务 | 成本价字段 | field-security |

> **产品演示词汇，非租户角色宇宙。** 本蓝本为 **`config_posture: product`**。上表与 `User.role` 封闭枚举是 Q2C **蓝本角色码**；客户自建角色及其授权属管理员配置面。成本价 `readable_by: [finance, general_manager]` 为 **recommend** 种子，不是封闭终态。若为本公司定制、希望规则写死进 BIR 并编译最轻，用 **embedded** 姿态（列表即终态、默认 `admin: off`）。见 [BM-SPEC §1.5](../../theory/BM-SPEC.md) / [field-security](../../docs/patterns/field-security.md)。

### 审批冻结（规则 15）

| 状态 | 头表可编辑 | 明细 qty/unit_price | line_total | 允许动作 |
|------|-----------|---------------------|------------|---------|
| draft | 是 | 是 | 只读（派生） | crud.update, submit |
| pending_approval | 否 | 否 | 只读 | approval.approve, approval.reject |
| confirmed / sent / won | 否 | 否 | 只读 | 状态变迁 |

Quote 与 SalesOrder **对称**应用；`approval.freeze_on_submit: true` 提交即进入 `pending_approval` 并冻结。

---

## 5. 三层制品（Model / IR）

| 文件 | 角色 | 编译器 | Conformance |
|------|------|--------|-------------|
| [`business.model.yaml`](business.model.yaml) | **Business Model** — 语义参考，驱动 RFC | 不加载 | level-2/3 `source_model` |
| [`business.ir.yaml`](business.ir.yaml) | **Business IR (L1)** — MVP 可编译 | `scc compile` 读取 | level-1 golden |
| [`business.ir.normalized.yaml`](business.ir.normalized.yaml) | **Business IR (L2)** — 七元组 `(App,E,F,R,P,C,W)` 规范化布局 | 暂不可编译 | level-2/3 `source_ir` |
| [`traceability.yaml`](traceability.yaml) | concept_id → 语料 → 规范章节 | — | — |

```mermaid
flowchart LR
    Model[business.model.yaml]
    IR_L1[business.ir.yaml]
    IR_N[business.ir.normalized.yaml]
    Model -->|"Parse 目标"| IR_N
    IR_L1 --> Compile[scc compile]
    IR_N -->|"Expand 目标"| Expanded["business.ir.expanded.yaml 未来"]
```

**区分要点：** Model 是业务语义对象（含 Pattern 简写、内联 constraints）；IR 是机器表示。L1 IR 仅含 MVP 子集；L2 normalized IR 将 constraints / capabilities / workflows 提升到顶层，Pattern 均为 `{ name, params }` canonical 形式，**尚未 Expand**。

---

## 6. 语料追溯表

| 案例机制 | 语料 | 规范落点 | 状态 |
|---------|------|---------|------|
| 订单头行 master-detail | OD-06, DL-08, SF-03, EN-04 | 02-kernel, 03-patterns | unspecified |
| 报价→订单→发票链 | DL-03 | 03-patterns document-flow | unspecified |
| 金额阈值审批 | DL-25, WD-21 | 03-patterns approval | unspecified |
| 头表 Σ 行合计 | SF-13, OD-09a | 04-expressions | unspecified |
| 编号器 | EN-07, OD-27 | 03-patterns sequence | unspecified |
| 价格快照 | DL-05, MD-12 | 03-patterns snapshot | unspecified |
| 权限组合代数（OR / monotone） | SF-20, OD-32, SN-20 | [RFC-0001](../../docs/rfcs/RFC-0001-permission-composition-algebra.md) | accepted |
| 部门经理 org-scope 读 | OD-31, WD-31 | 03-patterns org-scope | unspecified |
| 销售助理实例共享 | PD-32, SF-23 | G10 / sharing | unspecified |
| 总经理租户级读 | EP-13 | 03-patterns rbac | unspecified |
| 明细 qty > 0 | OD-10, SF-12 | 04-expressions | unspecified |
| 行金额派生只读 | SF-11, SN-10 | 04-expressions + G7 | unspecified |
| 审批中禁止修改 | SF-30, POEA §4.2 | lifecycle×approval | unspecified |
| 字段级安全（成本价） | SF-20, WD-32 | 03-patterns field-security | unspecified |
| Capability Registry | BM-SPEC §3 | 05-actions | unspecified |

完整索引：[`traceability.yaml`](traceability.yaml)

---

## 7. 模型外扩展占比

| 类别 | 条目数 | 说明 |
|------|--------|------|
| Kernel + Pattern + Expression 规则 | ~58 | 实体、关系、状态、校验、权限、共享、派生字段 |
| Declared Function | 1 | `credit_score` |
| Declared Service | 2 | `send_contract_sms`, `generate_invoice_pdf` |
| **模型外扩展占比** | **~4.9%** (3/61) | 远低于 BOSE 20% 警戒线 |

---

## 8. 快速开始

```bash
# L1 BIR — 编译器读取 examples/quote-to-cash/business.ir.yaml
go run ./cmd/scc compile examples/quote-to-cash -o output/q2c

# 或通过 conformance input（与 business.ir.yaml 同步）
go run ./cmd/scc compile conformance/level-1/quote-to-cash/input -o output/q2c
```

Conformance golden：[`conformance/level-1/quote-to-cash/`](../../conformance/level-1/quote-to-cash/)

Level 2/3 待 RFC 后升级为可执行测试：[`conformance/level-2/quote-to-cash/`](../../conformance/level-2/quote-to-cash/manifest.yaml)

---

## 9. 相关文档

- [spec/README.md](../../spec/README.md) — BM Spec 正文
- [theory/BM-SPEC.md](../../theory/BM-SPEC.md) — 规范设计方法论
- [corpus/inventory.md](../../corpus/inventory.md) — 语料汇总
- [spec/appendix-a-traceability.md](../../spec/appendix-a-traceability.md) — 规范追溯矩阵
