# Corpus：Business Model 规范的语料库

> 规范建设从语料清点开始，而不是从写 schema 开始。 —— [BM-SPEC §4.1](../theory/BM-SPEC.md)

本目录是 [BM-SPEC §4.1 语料驱动设计（Corpus-driven）](../theory/BM-SPEC.md) 的落地：选取若干真实企业系统，把其业务机制**逐条清点**，强制归类到四层语言架构（Kernel / Pattern / Expression / Controlled Extension）之一，无法归类的记为**缺口（Gap）**。为兼容既有语料表，受控扩展的分类标识暂时保留为 `Escape`。

产出两个东西：

1. **Kernel 概念清单的经验依据**——规范的每个概念都应能指着语料说「因为这 N 条需求需要它」；
2. **覆盖率基线候选数据**——对应 [README §3 命题 1](../theory/README.md) 的证据输入；当前清点尚未形成满足实验协议的定量基线。

---

## 1. 系统选样

| 系统 | 类型 | 选取理由 | 清点文件 |
|------|------|---------|---------|
| Odoo | 开源 ERP+CRM（Python） | 元模型驱动的典范：ORM 模型层、ir.rule 权限、二十年生产验证，是 BM-SPEC §1「结构层存在性证明」的直接依据 | [systems/odoo.md](systems/odoo.md) |
| Dolibarr | 开源 ERP+CRM（PHP） | 反面参照：**无**元模型层、业务直接写进代码与 SQL 的传统形态，暴露「业务知识散落在实现里」的真实成本 | [systems/dolibarr.md](systems/dolibarr.md) |
| Pipedrive | 商业 SaaS CRM | 纯 CRM 垂直样本：pipeline/stage 语义、可见性组、运行时自定义字段，代表「配置即建模」的 SaaS 路线 | [systems/pipedrive.md](systems/pipedrive.md) |
| ERPNext / Frappe | 开源 ERP（Python） | 第二个元模型驱动样本，且把「模型即数据」推到极致（DocType 本身是文档、运行时可改）——检验编译期模型 vs 运行时模型张力的最佳样本 | [systems/erpnext.md](systems/erpnext.md) |
| Salesforce | 商业 SaaS 平台型 CRM | 声明式分层最完整的生产系统：公式语言是 Expression 层直接蓝本，OWD/角色层级/共享规则是权限组合语义参照，BM-SPEC 两处点名 | [systems/salesforce.md](systems/salesforce.md) |
| ServiceNow | 商业 SaaS ITSM/工作流平台 | **第一个域外样本**（工单/事件/变更域）：表继承（task 层级）与字典覆盖是现有语料没有的机制；执行序魔数、update set 等反面教训密度最高 | [systems/servicenow.md](systems/servicenow.md) |
| Workday | 商业 SaaS HCM/财务 | 第二个域外样本：双时态数据模型（effective dating）是平台公理级新 Gap；BPF 提供 approval 与自由 workflow 之间的封闭步骤中间层；「租户内零自由代码」与 BM 形态最近 | [systems/workday.md](systems/workday.md) |
| Infor CloudSuite / Epicor Kinetic | 商业制造 ERP（双系统合并清点） | 第三个域外方向（制造域）：Mongoose「原生元模型扩展」与 Epicor「代码 + 后补扩展层」正好构成 G1 裁决的两端对照；ION BOD/BPM directive 给 G2 事务与应答语义提供参照 | [systems/infor-epicor.md](systems/infor-epicor.md) |
| Odoo × ERPNext（ledger 专项） | 库存账本对照（非独立产品样本） | `ledger` Pattern 入库材料：事件→桶矩阵、六元组草案、与 snapshot/audit-log 划界 | [systems/ledger-odoo-erpnext.md](systems/ledger-odoo-erpnext.md) |
| Medusa | 开源 headless 电商（TypeScript） | **电商域**样本：模块化交易引擎；Inventory reservation、Sales Channel、PriceSet、Order return/exchange | [systems/medusa.md](systems/medusa.md) |
| Saleor | 开源 GraphQL commerce（Python） | **电商域**样本：Channel 一等上下文、Checkout=Cart、allocation strategy、一单多 Fulfillment | [systems/saleor.md](systems/saleor.md) |
| ShopeX OMS（ONEX） | 开源全渠道 OMS（PHP） | **自营履约中台**样本：五桶库存、售后四型、基础/销售物料、OMS↔WMS 边界 | [systems/shopex-oms.md](systems/shopex-oms.md) |

十二个产品样本（十一份系统清点）+ 一份 ledger 专项，覆盖五种知识承载形态与五个业务域（CRM/ERP、ITSM、HCM、制造、**电商/OMS**）：**元模型驱动（Odoo、ERPNext、Infor）→ 代码驱动（Dolibarr、Epicor、ShopeX）→ 模块化/headless（Medusa、Saleor）→ 运行时配置驱动（Pipedrive、ServiceNow）→ 平台化声明分层（Salesforce）→ 纯配置封顶、扩展实现外置（Workday）**。这个光谱本身就是语料结论的一部分（见 [inventory.md §5](inventory.md)）。

后续扩样候选：钉钉宜搭/简道云（国内表单驱动样本）、OA 或 MES 执行层样本（继续检验 Pattern 收敛命题的域外推广）。

## 2. 清点方法

每个系统文件按统一格式逐条清点，每条记录：

| 列 | 含义 |
|----|------|
| 编号 | `<系统前缀>-<序号>`，如 `OD-01`、`DL-07`、`PD-12`、`EN-04`、`SF-10`、`SN-03`、`WD-02`、`IN-01`、`EP-11`、`MD-01`、`SA-01`、`SX-01`，供 inventory.md 与后续 RFC 引用 |
| 机制/需求 | 该系统中真实存在的业务机制，尽量还原为业务语言 |
| 归类 | Kernel / Pattern / Expression / Escape（受控扩展）/ **Gap** 五选一（归类依据见下） |
| BM 映射 | 对应的 Kernel 概念、POEA Pattern 候选或 Declared Function 形态 |
| 备注 | 证据出处、归类争议、跨系统对照线索 |

### 归类判据（依 [BM-SPEC §2](../theory/BM-SPEC.md)）

- **Kernel**：实体/字段/关系/约束的元模型级概念。入选门槛最高——必须论证「无法作为 Pattern 表达」；
- **Pattern**：可参数化、可展开、带不变量的业务模式（对照 [POEA §3 六族分类](../theory/POEA.md)）;
- **Expression**：受限表达式可表达的条件/计算/守卫（无循环、无副作用、可静态分析）；
- **Escape（受控扩展）**：需要 Declared Function（契约声明 + 黑盒实现）或命名扩展点的部分；
- **Gap**：现有四层都放不下、或归属存疑的机制——这是最有价值的记录，直接驱动规范 RFC。

### 纪律

1. **只清点业务机制，不清点实现细节**。「Odoo 用 PostgreSQL」不是语料；「订单确认后行项目冻结」是语料。
2. **归类必须唯一**。一个机制若跨层（如审批 = Pattern 展开 + Expression 路由条件），拆成多条分别归类。
3. **诚实记录 Gap**。语料驱动的意义就在于暴露规范设计的盲区，把 Gap 归入最接近的层是自欺。
4. **标注证据**。每条尽量给出可核查出处（官方文档、源码路径、知识库文章）。

### 采样与证据元数据

当前 corpus 的采样快照为 **2026-08-03 / corpus-v0**。后续新增或复核记录 MUST 标注：采样日期或产品版本、证据类型、来源等级和复核状态。

- 来源等级 A：官方规范、官方文档或可定位源码；B：厂商知识库、正式发布说明或可复现实例；C：二手文章、推断或未复核描述。
- 证据类型：`document`、`source`、`runtime-observation`、`secondary`。
- 复核状态：`verified`、`single-source`、`unverified`。没有显式标注的历史记录一律视为 `unverified`，不能用于定量结论。
- 本语料是目的性取样，不是随机样本；同一产品中的多条机制不是相互独立的统计样本。当前 inventory 可以提出 Pattern 候选，不能直接证明 Pattern 已普遍收敛。

定量评估必须遵循 [理论实验协议](../theory/VALIDATION.md)，并冻结样本清单、判定人和去重规则后再计算。

## 3. 文件结构

```
corpus/
├── README.md               # 本文件：方法论与索引
├── systems/
│   ├── odoo.md             # Odoo 逐条清点
│   ├── dolibarr.md         # Dolibarr 逐条清点
│   ├── pipedrive.md        # Pipedrive 逐条清点
│   ├── erpnext.md          # ERPNext / Frappe 逐条清点
│   ├── salesforce.md       # Salesforce 逐条清点
│   ├── servicenow.md       # ServiceNow 逐条清点（ITSM 域外样本）
│   ├── workday.md          # Workday 逐条清点（HCM 域外样本）
│   ├── infor-epicor.md     # Infor CloudSuite + Epicor Kinetic 合并清点（制造域）
│   ├── ledger-odoo-erpnext.md # ledger Pattern：Odoo stock.move ↔ ERPNext SLE/Bin 对照
│   ├── medusa.md           # Medusa 逐条清点（电商 headless）
│   ├── saleor.md           # Saleor 逐条清点（电商 GraphQL）
│   └── shopex-oms.md       # ShopeX OMS 逐条清点（全渠道履约）
├── inventory.md            # 跨系统汇总：概念对照、Pattern 频次、Kernel 候选、Gap 清单
├── erp-crm-patterns.md     # ERP/CRM 领域 Pattern 景观（informative）
└── ecommerce-patterns.md   # 电商/自营 OMS 领域 Pattern 景观（informative）
```

阅读顺序：先看各系统清点，再看 `inventory.md` 的横向汇总——BM-SPEC 的规划应以 `inventory.md` 为直接输入；ERP/CRM 域见 [erp-crm-patterns.md](erp-crm-patterns.md)；电商/OMS 域见 [ecommerce-patterns.md](ecommerce-patterns.md)；`ledger` 事件→桶矩阵见 [systems/ledger-odoo-erpnext.md](systems/ledger-odoo-erpnext.md)；正式规范骨架见 [spec/README.md](../spec/README.md)。

**参考案例：** [examples/quote-to-cash/](../examples/quote-to-cash/README.md) — 将语料机制落地为完整 Business Model 样例，驱动 Level 2/3 RFC 与 conformance 套件。

## 4. 与理论文档的关系

| 语料产出 | 喂给 |
|---------|------|
| Kernel 概念候选 + 证据计数 | BM-SPEC §2.1 Kernel 设计、§4.4 RFC 流程 |
| Pattern 频次表 | POEA §3 分类学验证、[README §3 命题 3](../theory/README.md)（收敛命题） |
| ERP/CRM Pattern 景观 | [erp-crm-patterns.md](erp-crm-patterns.md) → POEA 入库优先级与行业库边界 |
| 电商/OMS Pattern 景观 | [ecommerce-patterns.md](ecommerce-patterns.md) → ledger/拆单/促销栈优先级与交易引擎↔OMS 划界 |
| Expression 需求样本 | BM-SPEC §2.3 表达式语言边界设计 |
| 模型外扩展占比估算 | BM-SPEC §5 健康度指标、BOSE §6 的 20% 警戒线 |
| Gap 清单 | 规范 RFC 的待办来源 |
