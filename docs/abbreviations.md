# 简写释义表（Abbreviations）

> Status: Informative  
> 本文件只解释**缩写如何展开**。概念的精确定义以 [theory/README.md §4](../theory/README.md) 与 [BM Spec](../spec/README.md) 正文为准。  
> 写作纪律见 [spec/00-conventions.md](../spec/00-conventions.md)「简写与可读性」。

---

## 与术语表的分工

| 文件 | 回答什么 |
|------|----------|
| 本表 | `Q2C` 三个字母展开成什么？链到哪篇文档？ |
| [theory/README.md §4](../theory/README.md) | Business IR、Pattern 等**概念**是什么？ |
| [spec/00-conventions.md §3](../spec/00-conventions.md) | BM Spec 视角下的核心术语与写作 MUST |

新增文档简写时：**先在本表登记，再在正文使用**。

---

## 简写表（按字母序）

| 简写 | 英文全称 | 中文习惯 | 一句释义 | 权威链接 |
|------|----------|----------|----------|----------|
| <a id="aac"></a>**AAC** | AI-Augmented Compiler | AI 增强编译器 | 学派协作层：AI 提议、编译器裁决 | [theory/AAC.md](../theory/AAC.md) |
| <a id="bct"></a>**BCT** | Business Compiler Theory | 业务编译理论 | 学派机制层：DSL / IR / Pass / Renderer | [theory/BCT.md](../theory/BCT.md) |
| <a id="bir"></a>**BIR** | Business IR（Business Intermediate Representation） | 业务中间表示 | Business Model 的规范化、技术无关机器表示 | [theory/README.md §4](../theory/README.md)；[spec/01-scope-and-model.md](../spec/01-scope-and-model.md) |
| <a id="bm-spec"></a>**BM Spec** | Business Model Specification | 业务模型规范 | Business Model 的正式规范正文（normative） | [spec/README.md](../spec/README.md) |
| <a id="bose"></a>**BOSE** | Business-Oriented Software Engineering | 业务导向软件工程 | 学派价值层：业务即源代码 | [theory/BOSE.md](../theory/BOSE.md) |
| <a id="capir"></a>**CapIR** | Capability IR | 能力中间表示 | Pattern 展开后承载权限/能力等语义的 IR 层（文档中的能力向 IR） | [spec/05-actions-and-capabilities.md](../spec/05-actions-and-capabilities.md) |
| <a id="claim"></a>**claim** | claim（动作名） | 认领 | 执行者把自己写入受派/属主槽（自助接单）；assignment 扩展动作 | [docs/patterns/assignment.md](patterns/assignment.md#认领-claim-与职责分离-sod) |
| <a id="dl"></a>**DL-*** | Dolibarr 语料条目 | Dolibarr 证据编号 | `corpus/systems/dolibarr.md` 中的机制编号 | [corpus/systems/dolibarr.md](../corpus/systems/dolibarr.md) |
| <a id="en"></a>**EN-*** | ERPNext 语料条目 | ERPNext 证据编号 | `corpus/systems/erpnext.md` 中的机制编号 | [corpus/systems/erpnext.md](../corpus/systems/erpnext.md) |
| <a id="fls"></a>**FLS** | Field-Level Security | 字段级安全 | 对象/记录允许之后仍可限制字段读/写 | [docs/patterns/field-security.md](patterns/field-security.md) |
| <a id="od"></a>**OD-*** | Odoo 语料条目 | Odoo 证据编号 | `corpus/systems/odoo.md` 中的机制编号 | [corpus/systems/odoo.md](../corpus/systems/odoo.md) |
| <a id="pd"></a>**PD-*** | Pipedrive 语料条目 | Pipedrive 证据编号 | `corpus/systems/pipedrive.md` 中的机制编号 | [corpus/systems/pipedrive.md](../corpus/systems/pipedrive.md) |
| <a id="poea"></a>**POEA** | Pattern-Oriented Enterprise Architecture | 模式导向企业架构 | 学派资产层：可执行 Business Pattern | [theory/POEA.md](../theory/POEA.md) |
| <a id="ps"></a>**PS** | Presentation Spec | 呈现规格 | 与 BIR 并列的呈现输入：视图、列序、强调等 | [theory/PRESENTATION.md](../theory/PRESENTATION.md) |
| <a id="q2c"></a>**Q2C** | Quote-to-Cash | 报价到回款 | 仓库 golden 业务样例：报价→订单→开票闭环 | [examples/quote-to-cash/README.md](../examples/quote-to-cash/README.md) |
| <a id="sa"></a>**SA-*** | Saleor 语料条目 | Saleor 证据编号 | `corpus/systems/saleor.md` 中的机制编号（如认领相关 SA-26） | [corpus/systems/saleor.md](../corpus/systems/saleor.md) |
| <a id="sf"></a>**SF-*** | Salesforce 语料条目 | Salesforce 证据编号 | `corpus/systems/salesforce.md` 中的机制编号 | [corpus/systems/salesforce.md](../corpus/systems/salesforce.md) |
| <a id="sn"></a>**SN-*** | ServiceNow 语料条目 | ServiceNow 证据编号 | `corpus/systems/servicenow.md` 中的机制编号 | [corpus/systems/servicenow.md](../corpus/systems/servicenow.md) |
| <a id="sod"></a>**SoD** | Segregation of Duties（亦作 Separation of Duties） | 职责分离 | 合规约束：同一人不得兼任互斥职责（如自审自批、自创自领） | [docs/patterns/approval.md](patterns/approval.md)；WD-24 |
| <a id="sra"></a>**SRA** | Stakeholder-Relational Authorization | 干系人关系型授权 | 系统境 × 对象干系人 × 关联传导的授权模型（观察命名 / Target 蓝本；**不是**单一 BIR Pattern） | [theory/SRA.md](../theory/SRA.md)；分解见 [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`）、[`stakeholder`](../docs/patterns/stakeholder.md)、[`permission-propagation`](../docs/patterns/permission-propagation.md) |
| <a id="tir"></a>**TIR** | Target IR | 目标平台中间表示 | 面向一类平台的可移植技术表示（如 Backend/Frontend IR） | [theory/README.md §4](../theory/README.md)；[theory/BCT.md](../theory/BCT.md) |
| <a id="wd"></a>**WD-*** | Workday 语料条目 | Workday 证据编号 | `corpus/systems/workday.md` 中的机制编号 | [corpus/systems/workday.md](../corpus/systems/workday.md) |

---

## 使用提示

- 正文标题与**首次出现**：写 `Quote-to-Cash（Q2C）` 这类「全称（简写）」，必要时链到本表锚点（如 [`Q2C`](abbreviations.md#q2c)）。
- 同一节内已展开过的简写可以复用；避免同一段堆叠多个未解释缩写。
- 代码标识符、YAML 键、Pattern 名、目录名（如 `quote-to-cash`、`field-security`）**保持原样**，不在标识符里硬展开。
