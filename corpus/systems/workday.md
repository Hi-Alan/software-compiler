# Workday 语料清点

- **样本定位**：商业 SaaS HCM/财务套件，第二个域外样本（人力资本管理域）。独特价值有二：**双时态数据模型**（effective date + transaction time 是平台公理，现有六个样本都没有一等时态机制）与 **BPF 业务流程框架**（审批/流程做成平台内核而非附加模块，与安全、组织层级原生咬合）。对象模型是「内存对象图」而非关系表，代表与 Odoo/SN 都不同的第三种元模型承载形态。
- **考察范围**：业务对象模型、effective dating 与 correction/rescind、Calculated Field 表达式语言、Custom Object/Custom Field 租户扩展、BPF（步骤类型、条件规则、路由）、安全域与安全组、组织层级。
- **主要证据**：[BPF 官方数据表](https://www.workday.com/content/dam/web/en-us/documents/datasheets/workday-business-process-framework.pdf)、[BP 配置实务](https://peopletechguide.com/workday-business-process-configuration-guide/)、[BP 条件五型](https://loveforworkday.blogspot.com/2020/07/business-processes-all-types-of.html)、[Calculated Fields 实施指南](https://peopletechguide.com/workday-calculated-fields-complete-tenant-implementation-guide/)、[Calculated Fields 概览](https://samawds.com/insightblog/workday-calculated-fields/)、[非破坏性存储专利 US8767724](https://www.freepatentsonline.com/8767724.html)、[Custom Objects](https://docs.workato.com/connectors/workday/create-update-custom-objects.html)、[Effective Dating 实务](https://www.linkedin.com/pulse/mastering-effective-dating-workday-hcm-kalyani-ghule-sxafc)。

## 1. 结构层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| WD-01 | 业务对象元模型：Worker/Position/Organization 等对象带字段与关系，Report Writer / 集成 / 表达式统一按对象图寻址 | Kernel | Entity 元模型 | 第七个存在性证明；承载形态特殊——对象图常驻内存（OMS），非关系表 |
| WD-02 | **Effective Dating**：几乎所有业务数据按生效日期分段存储，变更可追溯可未来生效（入职、调薪、调岗都是「某日起生效」的事件） | **Gap** | 时态数据模型（新 Gap G14） | 现有语料完全没有的机制。HR/财务域的**公理级需求**：薪资计算必须用「当时生效」的税率与薪级。BIR 的字段值语义是「当前值」，无法表达「按日期分段的值序列」 |
| WD-03 | **双时态**：effective time（业务上何时生效）与 transaction time（系统里何时录入）分开记录，任意时点状态可重放审计 | Gap | G14 加强形态 | 专利 US8767724 明确二轴设计；「以 2024-01-01 视角看当时认为 3 月 1 日会生效的数据」——审计/合规刚需，audit-log Pattern 只覆盖 transaction 轴 |
| WD-04 | Correction vs Rescind vs 新增生效段三分：改错（覆盖历史段）/ 撤销（视同从未发生，解锁被阻塞的后续事件）/ 前瞻变更（追加新段）；更正回溯时需处理 Blocking Events | Gap | G14 的操作语义 | 时态模型引入后 CRUD 语义整体升维：update 分裂为三种意图不同的操作，且操作间有依赖冲突（阻塞事件）需要平台级协调 |
| WD-05 | Custom Object（单实例/多实例）与 Custom Field：租户运行时给标准对象挂自定义数据，可入报表与集成 | Gap | 运行时自定义字段（G1） | 第六个样本；「单实例 vs 多实例」（是否 1:N）是扩展实体的新参数维度 |
| WD-06 | 组织层级一等内建：Supervisory Organization 树是安全路由、审批路由、报表汇总的公共骨架 | Pattern | org-scope × tree | 与 SF-21、OD-31 收敛；「组织树同时服务权限与流程路由」提示 tree Pattern 是多个 Pattern 的共享依赖 |

## 2. 派生与校验

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| WD-10 | Calculated Field：挂在业务对象上的只读派生字段，函数式（Lookup/If/Format/日期算术/文本处理），无循环无副作用 | Expression | 受限表达式语言 | 与 SF-10 逐项同构的第二个商业样本：函数封闭集 + 只读 + 绑定单一业务对象。「Business Object 选定后不可改」印证表达式静态绑定实体上下文的设计 |
| WD-11 | 同一 Calculated Field 复用于：报表列、集成输出、BP 条件规则、资格规则（eligibility）、定时任务过滤 | Expression | 统一谓词/表达式语言 | 「单一表达式语言全栈复用」第四个重量级样本（OD-41、SF-11、SN-11 之后）——彻底定论 |
| WD-12 | 表达式可沿对象关系图取远端字段（Worker → Position → Organization），Related Object 遍历过多有性能警告 | Expression | 路径表达式 | 与 SF-10「仅向父层」对照：Workday 放开了图遍历但把代价还给使用者（性能）——支持 BM 采取 SF 式静态可分析边界 |
| WD-13 | 从业分工线：轻逻辑用 Calculated Field，改结构/重逻辑移出租户（XSLT/外部）| Expression/Escape 边界 | 健康度指标 | 与 SF-15 同构：表达式层写重逻辑被从业者视为反模式 |

## 3. 流程层（BPF——本样本核心贡献）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| WD-20 | Business Process 定义 = 步骤序列，步骤类型封闭枚举：Approval / Approval Chain / To-Do / Notification / Condition / Review / Integration / Service | Pattern | approval / workflow 的中间形态 | **关键设计样本**：BPF 表达力远超 approval Pattern 却不是自由编排——步骤类型封闭、结构线性（非任意图）。「封闭步骤词汇的流程模板」可能是 approval 与危险的自由 workflow 之间的安全中间层，直接挑战 POEA 对二者的二分 |
| WD-21 | 条件规则五型：Validation（校验拒绝）/ Entry（步骤准入）/ While Running（链内每级路由）/ Exit（链退出）/ Workday-owned（平台保留） | Pattern + Expression | approval 参数 + 统一谓词 | 条件挂点的完整枚举——approval Pattern 的谓词参数空间可直接取材；条件本身复用 Calculated Field 语言（WD-11） |
| WD-22 | 路由按「角色 × 组织上下文」解析（如「该 Worker 所在监督组织的 HR Partner」），运行时沿组织树求值 | Pattern | approval 路由参数 | 审批人不是写死的用户而是「组织相对角色」——OD-24/EN-23 也有角色路由，但 Workday 的「沿层级相对寻址」形态最完整 |
| WD-23 | BP 安全策略与路由正交：谁能发起/审批/查看/撤销由安全策略单独配置，路由到某人 ≠ 该人有权审批 | Pattern | approval × rbac 交互规则 | 新交互规则：流程动作词汇（initiate/approve/view/cancel/rescind）需进权限动作清单——与 EN-30（submit/cancel/amend 进权限矩阵）互证 |
| WD-24 | 职责分离（Segregation of Duties）：Exclude Initiator 等路由约束防止自审自批 | Pattern | approval 参数（合规族） | 合规级参数首次显式出现；审计视角的「不变量」（发起人 ∉ 审批人）适合声明式表达 |
| WD-25 | 每个 BP 事件全程留痕（谁在哪步做了什么），审计轨迹由框架自动生成 | Pattern | approval × audit-log 交互 | 「流程留痕自动化」与 SF-30、EN-23 收敛——Pattern 展开应自动注入事件审计，无需用户声明 |

## 4. 权限层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| WD-30 | 安全域（Security Domain）：把「可保护事项」（报表字段、任务、集成）分组，域策略授予安全组 view/modify | Pattern | rbac + field-security（域分组变体） | 与 EN-31（Permission Level 字段分组）同型：按「域」批量授权而非逐字段；field-security 参数需容纳「字段分组」形态的第二证 |
| WD-31 | 安全组类型化：Role-based（随岗位自动获得）/ User-based（点名）/ Segment-based（按数据切片）等 | Pattern | rbac + org-scope | 「角色随组织位置自动解析」（Role-based group 绑定组织树位置）是 rbac × tree 的新交互形态 |
| WD-32 | Calculated Field 本身受安全域管控（Custom Field Management 域），字段的可见性沿引用派生 | Pattern | field-security × Expression 交互 | 表达式引用了受限字段时结果字段的安全性如何派生——现有 BM 未回答的交互规则，SF FLS 全栈生效与此互证 |

## 5. 平台观察

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| WD-40 | 无租户级代码扩展：租户内只有配置（BP/计算字段/自定义对象），重逻辑一律出租户（Studio 集成、Extend 平台、外部系统经 API） | Escape（形态对照） | Declared Service | 与 SF（租户内 Apex）相反的极端：**把扩展实现整体外置**。代价是 WD-41；收益是租户内配置 100% 声明式可分析——BM「BIR 内零自由代码 + Capability Registry 外置实现」与 Workday 形态最接近 |
| WD-41 | 租户配置不可迁移：Custom Object/计算字段/BP 定制锁在租户里，跨租户/跨平台迁移困难，无版本化 diff 工具 | 反面教训 | BM「可 diff 文本模型」押注的证据 | 与 SN-40（update set）、EN-08 同一教训第三证：运行时配置驱动 = 放弃可迁移可 diff |

## 6. 小结（供 inventory 汇总）

- **归类计数**：Kernel 2 / Pattern 11 / Expression 4 / Escape 1 / Gap 4（+1 条反面教训）。
- **最大贡献是两个新 Gap 主题**：G14 时态数据模型（WD-02/03/04，effective dating + 双时态 + correction/rescind 操作语义）——HR/财务域公理，BM 若进军该域无法回避；以及 BPF 对「approval 与自由 workflow 之间的安全中间层」的存在性证明（WD-20）。
- **收敛加固**：统一表达式语言第四证（定论）；「流程动作进权限词汇」「流程自动留痕」「表达式安全性派生」三条交互规则入 POEA §4 候选。
- **形态光谱补全**：Workday 是「扩展实现整体外置」的极端样本，与 Salesforce（租户内受控扩展）、Dolibarr（无边界代码）构成完整光谱，BM 的 Capability Registry 定位最接近 Workday 端。
