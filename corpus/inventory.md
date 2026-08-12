# 跨系统清点总表

汇总系统清点：[odoo.md](systems/odoo.md)、[dolibarr.md](systems/dolibarr.md)、[pipedrive.md](systems/pipedrive.md)、[erpnext.md](systems/erpnext.md)、[salesforce.md](systems/salesforce.md)，以及第二批域外扩样 [servicenow.md](systems/servicenow.md)（ITSM）、[workday.md](systems/workday.md)（HCM）、[infor-epicor.md](systems/infor-epicor.md)（制造 ERP，双系统合并清点）；第三批电商/OMS 扩样 [medusa.md](systems/medusa.md)、[saleor.md](systems/saleor.md)、[shopex-oms.md](systems/shopex-oms.md)；库存/账本专项对照见 [ledger-odoo-erpnext.md](systems/ledger-odoo-erpnext.md)（`OD-ST-*` / `EN-ST-*`）。作为 BM-SPEC 规划的直接输入。引用格式：`OD-xx` / `DL-xx` / `PD-xx` / `EN-xx` / `SF-xx` / `SN-xx` / `WD-xx` / `IN-xx` / `EP-xx` / `MD-xx` / `SA-xx` / `SX-xx` / `OD-ST-*` / `EN-ST-*`。

**电商/OMS 领域综述：** [ecommerce-patterns.md](ecommerce-patterns.md)（判据、候选、与 ERP 库存对照、纳入优先级）。本总表 §2 频次列尚未逐行并入 MD/SA/SX——以领域综述与各系统小结为准，合并进频次表可作为后续整理项。

**证据强度约定**：同一机制在 ≥2 个独立系统出现记为「收敛」，≥4 个记为「定论级」，仅 1 个系统出现记为「孤证」。收敛机制优先进入规范；孤证进入观察名单。

**口径说明：** §6「规划输入」描述语料支撑的规范方向，**不等于**编译器 / MVP 已实现（实现边界见 [MVP.md](../MVP.md)）。

---

## 1. Kernel 概念候选（按证据强度排序）

| 概念 | 证据 | 状态 vs 当前 BIR schema |
|------|------|------------------------|
| Entity / Field / Relation 元模型 | OD-01/03、DL-02、PD-01/03、EN-01、SF-01、SN-01、WD-01、IN-01/02（九系统全体，定论级） | 已有 |
| 字段类型系统（含复合类型：Money、Address、DateRange、Percent、Journal） | OD-02、DL-07、PD-06、EN-02、SF-02、SN-02（六方收敛，定论级） | **缺**：现仅 string/enum/reference；Money 全系统皆有，应最先补；SN-02 的 Journal（追加式备注流）是新形态 |
| 统一受限谓词/表达式语言（一种 Expression 复用于权限、过滤、校验、守卫、路由） | OD-41 + SF-11 + SN-11 + WD-11（四大厂全栈复用，定论级）+ EN-23/25 | **设计定论**：Expression 层必须是单一语言，Kernel 预留挂点 |
| 多对多关系 | OD-03、DL-33、EN-05、PD-02(followers)、SN-07 | **缺** |
| 关系的属主强度（弱引用 vs 强属主：级联删除、权限随父、聚合门控） | SF-03（Lookup vs Master-Detail）、EN-04（child 依附父）、DL-04 | **Specified**（[RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) `accepted`；[02-kernel §2.5.1](../spec/02-kernel.md)）；schema / implemented 波次仍 pending |
| 唯一性约束（复合、可含租户维度） | DL-09、OD-10 | **缺** |
| 实体 display 字段声明 | OD-43（其余系统隐式为 name/title） | **缺**，投影 reference 到 UI 必需 |
| 权限规则组合语义（组合代数必须显式定死） | OD-32（全局 AND、组 OR）、SF-20（底线+单调放开）、SN-20（ACL 间 OR、字段先于表、一过即过）、PD-30 隐含 | **Specified**（[RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) `accepted`：SF 单调 OR；[03-patterns §3.2.1](../spec/03-patterns.md)）；schema / Expand 机器化仍 pending |
| ownership 是否 Kernel 内建 | SF-06（记录必有 Owner 是平台公理；队列可为 owner）、SN-32（组作为受派对象） | 新裁决项：内建派 vs Pattern 派，需 RFC |
| 实体的行为/方法挂点（动作词汇可枚举） | EN-01、IN-02（IDO 封装方法）、EP-02（BO 方法目录封闭，BPM 依此挂接） | 观察升级：「方法集封闭」是扩展机制（BPM/directive）可行的前提，与 rbac 动作清单同源 |
| 元数据自省（编译产物暴露模型定义） | SF-01、PD-07、SN-01（第三证） | 属 Target 需求而非语言概念，转 Target 需求池（G11），优先级再上调 |

## 2. Pattern 频次表（对照 POEA §3 分类学）

原五样本（Odoo/Dolibarr/Pipedrive/ERPNext/Salesforce）证据见各行「首批」列；第二批扩样（ServiceNow/Workday/Infor+Epicor）单列。

| Pattern | 首批五样本 | ServiceNow | Workday | Infor/Epicor | 结论 |
|---------|-----------|------------|---------|--------------|------|
| crud | 5/5 | ✓ | ✓ | ✓ | 已实现（MVP） |
| master-detail | 5/5（OD-06、DL-04、PD-08、EN-04、SF-03） | task 子结构 | — | 单据头行 | **定论级**，Level 2 最高优先；EN-04 行有序（idx）、SF-25 权限随父 |
| lookup | 5/5 | SN-06（含候选集过滤三级形态） | ✓ | ✓ | 定论级；SN-06 把「引用候选集按上下文过滤」明确为谓词参数 |
| tree | 5/5 | 组/CI 层级 | WD-06（组织树为权限+路由公共骨架） | 组织/站点 | 定论级；WD-06 提示 tree 是多 Pattern 共享依赖 |
| polymorphic | 1/5（EN-06；Odoo 附件/消息未单独编号，见 OD-13 comment 组合） | SN-34（审批单挂任意 task 子表） | — | — | 收敛：EN-06 + SN-34（两系统）；勿将未编号的 Odoo 侧计入首批列 |
| lifecycle | 5/5 | incident/change 状态机 | BP 事件状态 | 单据状态 | 定论级；三态最小公约数不变 |
| approval | 4/5 | SN-34（第五证） | WD-20~25（**最完整生产形态**） | ION Workflow / BPM | **定论级**；WD 贡献条件五型、组织相对路由、SoD、流程动作进权限词汇、自动留痕五组参数/交互规则 |
| ownership | 5/5 | assigned_to/组 | Worker 主体 | ✓ | 定论级；SF 内建裁决未决 |
| org-scope | 5/5 | SN-21（查询改写形态）、SN-22 | WD-31（Segment-based 组） | EP-13（Company×Site 两级） | 定论级；EP-13 提示 scope 维度可能多于一层 |
| rbac | 5/5 | SN-20 | WD-30/31 | EP-14、IN-10 | 定论级；动作清单可扩展 + Pattern 自动注入权限词汇（新增 WD-23 流程动作证据） |
| field-security | 3/5 | SN-20（字段 ACL 先于表 ACL） | WD-30/32（安全域分组；表达式安全派生） | EP-14 | 定论级（升级）；「单字段标注」与「字段分组授权」两形态确认，新交互规则：表达式结果的安全性派生（WD-32） |
| audit-log | 5/5 | SN-41（sys_audit 开箱即用） | WD-03（双时态含审计轴）、WD-25 | ✓ | 定论级 |
| comment / notification | 5/5 | SN-02（Journal 字段形态）、SN-35 | BP 通知步骤 | IN-14 | 定论级；Journal 是 comment 的字段化新形态 |
| assignment | 5/5 | SN-32（条件派单到组） | BP 路由 | ✓ | 定论级 |
| soft-delete / archive | 3/5 | ✓ | rescind（时态形态，归 G14） | — | 收敛 |
| snapshot | 4/5 | — | — | 单据行价格 | 收敛 |
| versioning | 1/5（EN-22 修订链） | — | WD-02（effective 分段是另一形态，归 G14） | — | 孤证；但 G14 时态模型可能收编此需求 |
| import-export | 5/5 | ✓ | EIB | DMT | 定论级 |
| dashboard / report | 5/5 | 报表/PA | Report Writer | EP-03（BAQ）、EP-04（权限盲区教训） | 定论级；不变量「必须继承数据权限」获 EP-04 反面实证 |
| workflow（自由编排） | 2/5 | SN-31（Flow Designer，含循环） | WD-20（**封闭步骤词汇的中间层**） | IN-13（含 loop backs） | 4/9；三个新样本全部踩中「循环→不可分析」红线；**WD-20 的 BPF 提供了 approval 与自由编排之间的安全中间形态——Level 3 设计的关键输入** |
| sla-escalation（新增候选） | — | SN-33（适用条件+时限+启停+升级链） | — | IN-14 近似（阈值告警） | 新候选：带时限承诺的升级机制，工单域核心；与 G4 时间触发相邻但结构更完整 |

**POEA 未收录、语料新发现的 Pattern 候选**：

| 候选 | 证据 | 说明 |
|------|------|------|
| 编号器（sequence） | OD-27、DL-21、EN-07、SN-08（四方收敛，**定论级**） | 编号掩码 + 按期重置 + lifecycle 交互；EN-07 给出参数空间完整枚举 |
| document-flow（单据转换） | DL-03、Odoo SO→发票、EN-22、IN-04（扩展字段沿单据链流动） | A 单据派生 B 单据并保留溯源链；IN-04 新增「字段传播」交互 |
| multi-company（多组织/租户） | OD-34、DL-34、SN-22（domain separation）、EP-13（Company×Site） | 升为**定论级**；EP-13 贡献两级形态与「定义共享/数据跨界」双开关。**已升级为正式 Pattern 候选（数据切分轴）**：registry [`patterns/registry/multi-company.yaml`](patterns/registry/multi-company.yaml)、spec [`03-patterns.md` §3.3](spec/03-patterns.md)，提案 [RFC-0006](docs/rfcs/RFC-0006-multi-company-tenancy.md)（`draft`）；与访问轴 `org-scope`/`sharing`/`rbac` 按 RFC-0001 正交 |
| activity（跟进/下一步行动） | PD-23、OD-13、DL-24 | CRM 方法论核心，协作族候选 |
| 可复用字段组（mixin） | DL-11、OD-13 | 「Pattern 向实体注入字段」机制需明确为一等用法 |
| sla-escalation | SN-33 | 见频次表末行 |
| query/view 一等声明工件 | EP-03（BAQ 复用于仪表盘/报表/下拉源） | 观察项：BIR 尚无 query/view 概念，报表族设计时裁决 |
| ledger（账本/分桶余额） | **convergent**（OD-ST / EN-ST 双系统；见 [systems/ledger-odoo-erpnext.md](systems/ledger-odoo-erpnext.md)） | 数据族候选；[RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) `draft` + [`docs/patterns/ledger.md`](../docs/patterns/ledger.md) `proposal-draft`。硬流水→`on_hand` + 软事件→`reserved`/`inbound`；事件→桶矩阵与六元组已入库草案。**不是** Expression 主从 Σ、**不是** snapshot、**不是** audit-log。预算同构待第三证；G15 划界见 RFC-0003 |
| time-series-aggregate（时序聚合 / rolling-metrics） | 领域观察（传感器/遥测状态表；**待 IoT/MES 语料复核**） | 数据族或行业库候选。形状：观测流水 → 物化当前值 + 滑动窗口（如 5/15/30 分钟均值）+ 极值。与 ledger **同形不同机制**（统计窗口 / 乱序迟到 vs 事务分桶）。窗口算法重时允许先落 Declared Service，契约进模型。勿与 ledger 合并为一个「自动汇总」Pattern |

**与 Expression 主从聚合的划界**：头表 `amount_total = Σ line.*`（OD-09a、DL-08、SF-13）继续归 Expression × master-detail，**不**升格为上述候选。

**ERP/CRM 领域综述（判据、双侧对照、纳入优先级）：** [erp-crm-patterns.md](erp-crm-patterns.md)。  
**电商/OMS 领域综述：** [ecommerce-patterns.md](ecommerce-patterns.md)。

**收敛命题检验**：十二产品样本（跨 CRM/ERP/ITSM/HCM/制造/电商六个域向）合计识别 Pattern 约 27–30 个（含既有候选）；`ledger` 经 Odoo/ERPNext 专项对照已升为 **convergent**，并获 Medusa reservation（MD-10/11）、Saleor allocation（SA-10/14）、ShopeX 五桶（SX-10）电商侧加固；`time-series-aggregate` 仍为领域观察（待 IoT/MES 复核）。整体仍在 POEA「20–30 收敛」预测区间。**域外推广**：ServiceNow（ITSM）仅新增 sla-escalation；Workday/Infor 域机制落入既有词汇；**电商三角（Medusa/Saleor/ShopeX）同样未逼出新族**，加压在 `ledger` 参数、`order-split`、`pricing-stack`、`sales-channel`。真正的新东西仍多在 Kernel/Gap 层（继承 G13、时态 G14）与候选参数空间，符合预期：域差异体现在数据语义，不在业务模式。

## 3. Expression 层需求样本

Salesforce 公式语言（SF-10~15）+ Workday Calculated Field（WD-10~13）双商业蓝本，SN-11 补足条件语言全栈复用第三证：

| 场景 | 证据 | 对语言设计的要求 |
|------|------|-----------------|
| 权限谓词（只看自己的/本部门的/按维度切片） | OD-31、PD-31、EN-32、SF-22、SN-21 | 谓词含当前用户上下文；SF-22 警示权限谓词的字段可达性可能需更窄 |
| 路径表达式（沿引用取远端字段） | OD-08、EN-03、SF-10（仅向父层）、WD-12（放开图遍历但性能反噬） | SF/WD 对照实验：**静态可分析边界优于自由遍历**——WD 把代价还给使用者的做法反证 SF 式边界更优 |
| 聚合计算字段（头表合计=Σ行） | OD-09a、DL-08、SF-13 | 聚合限定在 master-detail 强关系上（SF-13 先例） |
| 校验规则（谓词+错误消息+定位字段） | OD-10、SF-12、WD-21（Validation 条件） | constraint 三元组结构可照 SF-12 定义 |
| 条件路由（金额阈值审批） | OD-24、DL-25、EN-23、SF-30、WD-21/22 | 数值比较 + 布尔组合；WD 新增「组织相对角色」解析函数需求 |
| 自动化条件 | OD-25、PD-24、EN-25、SF-31、SN-30/31、IN-11、EP-10 | 与权限谓词同一语言 |
| 派生默认值 / 表单联动 | OD-42、SF-11、SN-10（UI/Data Policy 双投影） | 赋值表达式；SN-10 确立「同一约束需客户端+服务端双投影」不变量 |
| 状态守卫 | OD-23、DL-20、EN-23 | 谓词 + 状态上下文 |
| 表达式的绑定与安全 | WD-10（静态绑定单一业务对象，选定不可改）、WD-32（结果字段安全性沿引用派生） | 表达式声明时绑定实体上下文；安全性派生规则需成文 |

**边界验证**：SF-10 与 WD-10 两个商业样本的硬边界（无循环、无 I/O、同步、函数封闭集）与 BM-SPEC §2.3 三条约束逐条吻合。**溢出治理**：SF-14（DLRS/touch 工装）与 WD-13（重逻辑出租户）互证——边界划下后必须给溢出指定正道。**Lint 判据**：SF-15 + WD-13 的从业分工线可直接抄进 BM-SPEC §5 信号 3。

## 4. Gap 清单（BM-SPEC 规划的核心输入）

按证据强度与影响排序：

| # | Gap | 证据 | 建议去向 |
|---|-----|------|---------|
| G1 | **运行时自定义字段/实体**：编译期模型与运行时扩展如何共存 | DL-10、PD-06/07、EN-08、SF-05、SN-05、WD-05、IN-03/04、EP-01、**OD-44**（**九系统样本全覆盖；语料库最强证据**） | 必须专项 RFC。新增裁决输入：命名空间隔离三方来源（SN-05）、扩展适用域分级（IN-03）、单实例/多实例（WD-05）、**扩展机制是否原生于元模型是核心变量**——Mongoose（原生，字段随对象流动）vs Epicor（后补，类型安全沿扩展链层层丢失，EP-01）正好各占一端；Odoo Studio（OD-44）补字段级扩展证据 |
| G2 | **声明式副作用动作**（触发-条件-动作） | OD-25、DL-23、PD-24、SF-31、EN-24、SN-30/31、IN-11、EP-10/11（**八系统**） | 候选构造不变：`on <event> when <expr> do <declared-action>`。**事务语义定论级参照**：EN-24 与 EP-11 的 sync（事务内，失败回滚）/async（事务后，不回滚）二分互证。**挂点轴新裁决**：方法挂点（EP-10）vs 数据挂点（SN-30）两形态；SN-30 的十一层执行序魔数与 EP-12 的挂点试错是「编排语义不显式则复杂度转嫁用户」的反面定论 |
| G3 | **实体多角色/子类型**（客户兼供应商；同对象分型配置） | OD-04、DL-01、SF-04 | 倾向 Pattern（role 参数化）；注意与 G13 继承划界：G3 是「同一实体多角色」，G13 是「子类型有独立结构」 |
| G4 | **时间触发器**（定时检查、超期提醒） | OD-26、PD-25、EN-41、IN-14 | 并入 G2 的事件形态（event = schedule）；SN-33 SLA 的启停/升级语义单独走 sla-escalation 候选 |
| G5 | **带角色的关联**（单据上的收单联系人/参与人角色） | DL-02、PD-04 | 候选：中间实体建模 + 指南（不动 Kernel） |
| G6 | **模块化扩展**：多模块对同一实体叠加字段/规则 | OD-11 | BM 的 import/overlay 机制，规范层问题 |
| G7 | **per-state 字段约束**（状态不同则必填性/可编辑性不同） | OD-21、EN-21、SF-30、SN-10（第四证） | 定论级；lifecycle Pattern 参数扩展 + **客户端/服务端双投影**不变量（SN-10） |
| G8 | **实体转化**（lead→deal，含数据迁移与溯源） | PD-05、OD-21 | 候选 Pattern（document-flow 近亲） |
| G9 | **实体合并**（去重归并） | PD-09、SF(Account merge) | 收敛（弱）；可能是 crud 扩展动作 |
| G10 | **实例级权限覆盖**（单条记录例外授权） | PD-32、SF-23 | 双证；候选形态是「共享表」机制 |
| G11 | **元数据自省 API** | PD-07、SF-01、SN-01（第三证） | 编译产物特性，转 Target 需求池，优先级上调 |
| G12 | **实体的存储形态变体**（全局单例 settings、外部数据源虚拟实体） | EN-09（孤证） | 观察名单 |
| G13 | **实体继承**（新）：子类型独立表+独立字段+独立扩展；查父表得全体子表记录；per-子类型属性覆盖 | SN-03/04（task 层级 + dictionary override） | 孤证但形态完整、生态规模大（整个 ITSM 建于其上）。裁决点：BIR 是否要 `extends` 语义；若不要，「查父得全体」的横向查询需求走什么正道。与 G3 划界后单独 RFC |
| G14 | **时态数据模型**（新）：effective dating 按生效日分段 + 双时态（effective/transaction 二轴）+ correction/rescind/前瞻变更三分操作语义 | WD-02/03/04（HR/财务域公理级）；EN-22 修订链、archive 语义是弱形态 | HCM/财务域的入场券：BM 若进军该域无法回避。候选路线：a) Kernel 字段级 `effective_dated` 标记；b) temporal Pattern（生效段子表展开）；c) 划出适用域不做。建议先 RFC 收集 payroll/合规场景再裁决 |
| G15 | **过账序 / 倒签重算**：并发或倒签导致余额流水漂移，需 Repost | EN-ST-07（ledger 专项）；[appendix-b G15](../spec/appendix-b-open-decisions.md)；[RFC-0003 §6.6](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) | **划界草案**：`posting_order` ∈ Pattern；Repost 算法 ∈ Target/Escape（RFC-0003 `draft`，accept 前仍 Unspecified） |

## 5. 知识承载形态的横向结论

| | Odoo（元模型驱动） | ERPNext（模型即数据） | Dolibarr（代码驱动） | Pipedrive（配置驱动） | Salesforce（平台声明分层） | ServiceNow（配置即数据 + 脚本） | Workday（纯配置、扩展实现外置） | Infor/Epicor（元模型平台 vs 代码+扩展层） |
|---|---|---|---|---|---|---|---|---|
| 业务知识存放 | ORM 元数据 | DocType 文档（运行时可改） | PHP 类 + SQL | 厂商代码 + 租户配置 | SObject 元数据 + 声明规则 + Apex | sys_dictionary + BR/ACL 脚本 | 租户配置（BP/计算字段），零租户代码 | Infor：Mongoose 元数据；Epicor：C# BO + BPM/UD 扩展层 |
| 表达力上限 | 高（任意 Python） | 高（Server Script） | 高（直接写代码） | 低（实体拓扑锁死） | 高（Apex + limits） | 高（JavaScript 全栈可挂） | 租户内低（表达力刻意封顶），出租户高 | 高（C#），但扩展链路能力不均（EP-01/12） |
| 可分析/可审计 | 部分 | 差 | 差 | 配置可查、语义在厂商 | 声明层好、Apex 层差 | 差：脚本散在 BR/ACL/qualifier，执行序靠魔数 | **租户内最好**（全声明式），代价是迁移性（WD-41） | Infor 声明层好；Epicor 扩展层类型安全丢失 |
| 一致性保障 | 框架部分保证 | 框架部分保证 | 人力 | 厂商 QA | 平台强制 | 平台部分强制（ACL 有脚本旁路） | 平台强制（配置封顶即约束） | Infor 框架保证；Epicor 靠再生成纪律 |
| 对 BM 的启示 | 声明式骨架生产可行二十年 | 运行时灵活性的代价表 | 无模型层的真实代价 | 运行时可配置性是产品底线（G1） | 分层谱系的完整参照 | 反面教训最密：执行序魔数、update set、ACL 脚本标警——运行时配置在可分析/可迁移/可推理上持续付费 | **与 BM 形态最近的商业同构物**：租户内零自由代码 + 重逻辑外置正是「BIR + Capability Registry」；其迁移性短板恰是 BM 文本模型要赢的点 | 同为 G1，「原生元模型扩展」与「后补扩展层」的代价差是 G1 裁决的决定性对照 |

BM 路线的定位（更新）：**取 Odoo/ERPNext 的元模型可分析性、Salesforce 的分层纪律与统一表达式语言、Workday 的「租户内零自由代码」形态与 BPF 的封闭步骤流程中间层；把 Apex/Server Script/BPM 对应的部分收编进 Capability Registry 契约；避免 Dolibarr 的知识散失、ServiceNow 的执行序魔数与配置迁移税、Epicor 的扩展层类型安全丢失；对齐 Pipedrive/ERPNext/全体新样本的运行时体验（G1 已是九系统定论级，是第一优先裁决）。**

## 6. 对 BM-SPEC 规划的直接建议

1. **Conformance Level 2 的内容可以定了**（语料支撑）：字段类型系统扩展（含 Money、复合类型、Journal 候选）+ 多对多 + 关系属主强度（**已 Specified**，RFC-0005）+ 唯一约束 + display 声明；Expression 层（含 master-detail 门控的聚合，照 SF-13 先例；静态可分析路径边界，照 SF-10 vs WD-12 对照）；权限族 ownership/org-scope/rbac/field-security（组合代数 **已 Specified**，RFC-0001）；lifecycle + master-detail + lookup + tree。
2. **Level 3 增补候选**：approval（以 WD-20~25 为最完整参数蓝本：条件五型、组织相对路由、SoD、动作进权限词汇、自动留痕）、编号器（已定论级）、document-flow、multi-company（已定论级，含 Company×Site 两级）、polymorphic、sla-escalation（新）、G2 动作机制、Capability Registry（EN-24+EP-11 事务二分、SF-33 资源契约、IN-12 BOD 应答/重投语义为 §3 设计的三组现成参照）。
3. **需要专项 RFC 的裁决**（每个附本语料证据）：G1（九系统定论级，含「原生 vs 后补」核心对照）、G2（八系统定论级，含挂点轴与事务语义）、G13（实体继承，新）、G14（时态数据模型，新，域扩张的前置裁决）、G15（过账序/倒签，ledger；[RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) `draft` 已划界）、G3（多角色，与 G13 划界）、G10（实例级授权）、ownership 内建与否（SF-06 / X3）。**已关闭：** 关系属主强度（[RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) `accepted`）、权限组合代数（[RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) `accepted`）。

**新增裁决（草案）：** `i18n` / localization 落点——非独立 Pattern，按拆分落点：内容 i18n 进 Kernel（`localized_string` 字段类型 + `lookup.display_i18n` / `code_field`），结构标签 i18n 进 Presentation / Target 层消息目录；与 `enum` / `lookup` / `reference` 协调矩阵见 [RFC-0007](../docs/rfcs/RFC-0007-i18n-localization.md) `draft`。`multi-company`（多组织/租户）由定论级候选升级为正式 Pattern 候选，与访问轴 `org-scope`/`sharing`/`rbac` 正交（RFC-0001）；提案见 [RFC-0006](../docs/rfcs/RFC-0006-multi-company-tenancy.md) `draft`。
4. **模型外扩展占比观察更新**：九系统 + ledger 专项合计约 **198** 条证据行；各系统小结 Escape 合计约 **17–19** 条（~9–10%；复合「Escape + Gap」行按口径不重复计入）。Gap 主题现含 G15；定论级的 G1/G2 都有明确声明式去向。命题 1（模型外扩展占比 < 20%）继续乐观；Workday 样本额外提供「租户内零代码商业可行」的存在性证明——BM 的封顶策略有大规模先例。
5. **Expression 层设计可以启动**（输入再加固）：SF-10~15 + WD-10~13 双商业蓝本 + SN-11 第三证，边界、复用面、聚合门控、溢出治理、lint 判据、绑定与安全派生六项输入齐备。
6. **流程族设计新输入**：自由 `workflow` **图不进 BIR**、不得与 `approval` 同级入库；人审用 `approval`，伴随副作用用 ActionRule（`actions:`），引擎实现属 Target——纪律见 [RFC-0004](../docs/rfcs/RFC-0004-workflow-bir-boundary.md)。WD-20 的 BPF（封闭步骤词汇 + 线性结构 + 条件路由）仍是安全中间层观察候选；SN-31/IN-13/SF-32 从反面圈出「图进模型」上界。已回写 [theory/POEA.md §3.2](../theory/POEA.md)。
