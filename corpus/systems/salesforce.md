# Salesforce 语料清点

- **样本定位**：商业 SaaS 平台型 CRM，BM-SPEC 两处点名的参照系：§1 用 SObject 元数据作「结构层存在性证明」，§2.3 用其公式语言作 Expression 层参考对象。它的独特价值：**声明式分层最完整的生产系统**——公式/校验规则/汇总字段/审批/Flow/Apex 恰好排成一条「表达力递增、可分析性递减」的谱，与 BM 四层架构可逐段对照。
- **考察范围**：SObject 元数据与字段类型、record types、公式语言与校验规则、roll-up summary、OWD/角色层级/共享规则三层记录访问、审批流程、Flow 与 Apex 的分工边界。
- **主要证据**：[sObject Describe API](https://developer.salesforce.com/docs/atlas.en-us.api_rest.meta/api_rest/dome_sobject_describe.htm)、[平台共享架构](https://architect.salesforce.com/docs/architect/fundamentals/guide/platform-sharing-architecture)、[公式函数与限制](https://salesforcedictionary.com/blogs/25-salesforce-formula-functions-every-admin-should-master)、[Roll-up vs Trigger 讨论](https://salesforce.stackexchange.com/questions/125838/roll-up-summary-or-workflow)、[OWD 与角色层级](https://www.phoneiq.co/blog/salesforce-permissions-in-a-nutshell-organization-wide-defaults-vs-role-hierarchy)。

## 1. 结构层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SF-01 | SObject 元数据：对象/字段/关系全部可经 Describe API 自省（name、type、updateable、childRelationships…） | Kernel | Entity 元模型 + 元数据自省 | 结构层存在性证明的商业侧支柱；同时是 PD-07（元数据 API）的最强样本——生态（报表、集成、AppExchange）全建在自省之上 |
| SF-02 | 字段类型含业务复合类型：Currency（多币种时含汇率换算）、Address（复合）、Phone、Email、Percent、Picklist、Geolocation | Kernel | Field type 枚举（复合类型） | 与 OD-02、DL-07、PD-06、EN-02 五方收敛：Money/Address 级复合类型是 Kernel 类型系统的定论级证据 |
| SF-03 | 两种关系强度：Lookup（弱引用，可空可跨）vs Master-Detail（强属主：级联删除、权限随父、汇总字段仅此可用） | Kernel + Pattern | reference 的属主性参数 / master-detail | **关系语义的关键裁决样本**：Salesforce 把「从属」做成关系的一种强度，且一系列能力（roll-up、权限继承）只在强关系上开放——BM 的 relation 需要 ownership 语义位，Pattern 能力可据此门控 |
| SF-04 | Record Type：同一对象按记录类型区分 picklist 取值、页面布局、业务流程 | Gap | 实体多角色/子类型（G3） | 与 OD-04、DL-01 收敛且给出第三种实现形态：Odoo 用 rank 字段、Dolibarr 用双编码字段、SF 用显式 Record Type + 每类型差异化配置。G3 的 RFC 素材齐了 |
| SF-05 | 自定义对象/字段（`__c` 后缀）：租户运行时建对象建字段，与标准对象同等参与权限/公式/报表 | Gap | 运行时自定义字段（G1） | 第四个样本，且是唯一支持运行时**建实体**的：G1 的裁决必须覆盖「字段级扩展」与「实体级扩展」两档 |
| SF-06 | 每条记录必须有唯一 Owner（用户或队列），Owner 是权限体系的锚点 | Pattern | ownership（Kernel 化候选） | 「记录必有属主」在 SF 是平台级公理而非可选 Pattern——ownership 到底是 Pattern 还是 Kernel 内建，此样本是「内建派」最强论据；队列作 owner 提示属主可以是「组」 |

## 2. 派生与校验（Expression 层的直接参照）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SF-10 | 公式语言：无循环、无 callout（I/O）、同步求值、5000 编译字符上限、仅可沿 Lookup 向父层遍历 | Expression | Expression 层设计的直接蓝本 | 硬边界与 BM-SPEC §2.3 三条约束逐条吻合，且在最大规模商业环境验证：**受限表达式覆盖「90% 的公式工作」**（从业者共识），剩余下沉 Apex——即 BM 的 Escape 下沉论 |
| SF-11 | 同一公式语言复用于：公式字段、校验规则、默认值、审批准入条件、Flow 公式、报表公式列 | Expression | 统一谓词/表达式语言 | OD-41「单一语言全栈复用」的第二个重量级样本，两大厂收敛 → 设计定论 |
| SF-12 | Validation Rule：布尔公式为真则拒绝保存并报错，错误信息可定位到字段 | Expression | 校验规则 + 诊断投影 | 校验规则 = 谓词 + 错误消息 + 定位字段三元组；BM 的 constraint 结构可照此定义 |
| SF-13 | Roll-up Summary：仅限 Master-Detail、COUNT/SUM/MIN/MAX、每对象 25 个、被聚合字段有类型限制 | Expression | 聚合计算字段 | 与 OD-09a、DL-08 收敛，并给出**边界的教训**：SF 把聚合限制在强关系上保证增量维护可行——BM 的聚合表达式限定在 master-detail collection 上是有先例的稳妥设计 |
| SF-14 | 聚合越界的生态补丁：跨 Lookup 聚合靠 DLRS 工具 / Flow「touch」哄骗重算 / Apex 手写 | Escape（教训） | — | 表达力边界划下后，真实需求会溢出并催生工装。BM 应从第一天给「受限聚合之外」指定正道（Declared Function），而不是让用户发明 touch 技巧 |
| SF-15 | 公式 vs Apex 的从业分工线：>3 层嵌套、需迭代related list、需单元测试 → 转 Apex | Expression/Escape 边界 | 健康度指标 §5.3 的经验阈值 | 「表达式里写程序」的具体判据（嵌套深度、模拟迭代）可直接抄进 BM 的 lint 规则 |

## 3. 权限层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SF-20 | 三层记录访问模型：OWD 定底线（Private/Public RO/Public RW/Controlled by Parent）→ 角色层级向上继承 → 共享规则横向放开；**共享只加不减** | Kernel（组合语义）+ Pattern | 权限组合代数 | 与 OD-32（全局 AND、组 OR）同构且更成体系：「底线收紧、规则单调放开」的单调性设计使权限可推理。BM 权限组合语义应认真评估此模型 |
| SF-21 | 角色层级：上级自动获得下级记录的同等访问（Grant Access Using Hierarchies 可关） | Pattern | org-scope × tree | 与 OD-31、PD-31 收敛；「沿组织树向上继承」是 org-scope 的标准参数 |
| SF-22 | 共享规则两型：owner-based（按属主的角色/组）与 criteria-based（按记录字段值谓词）；criteria 不能用 lookup/公式字段 | Pattern + Expression | ownership/org-scope 扩展 + 谓词参数 | 权限谓词的字段可达性被刻意限制（保证增量重算共享表可行）——Expression 用于权限时可能需要比一般计算更窄的子集，设计信号 |
| SF-23 | 手工共享 / Apex-managed sharing：记录级例外授权 | Gap | 实例级权限覆盖（G10） | 与 PD-32 收敛（第二个样本）：G10 从孤证升级，需正面裁决而非划出适用域 |
| SF-24 | Profile/Permission Set：对象级 CRUD + 字段级安全（FLS）与记录访问正交叠加 | Pattern | rbac + field-security | 与三系统收敛；SF 明确「对象/字段权限」与「记录共享」是两个正交轴，权限族分类学可采用此二轴表述 |
| SF-25 | Controlled by Parent：Detail 记录无独立权限，随 Master | Pattern | master-detail × 权限族交互规则 | 组合代数的现成样本：master-detail 展开时应可声明「权限随父」，POEA §4 交互规则清单 +1 |

## 4. 流程与自动化

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SF-30 | Approval Process：准入条件（公式）→ 多步审批（每步指定审批人策略）→ 通过/拒绝动作（改字段/发邮件/锁记录） | Pattern | approval | 第四个样本全收敛；「审批中锁记录」再次出现（OD-23、EN-21）——approval 与 crud 的交互规则是定论级需求 |
| SF-31 | Flow（record-triggered）：触发 + 条件 + 动作编排，替代旧 Workflow Rule/Process Builder | Gap→Pattern 边界 | G2 声明式副作用动作 | 第四个「触发-条件-动作」样本（OD-25、DL-23、PD-24），且 SF 二十年间三代产品（Workflow Rule → Process Builder → Flow）都在做同一件事——G2 是行业级刚需的最终确认 |
| SF-32 | Flow 可含循环与子流程，复杂 Flow 难测试难 diff 的抱怨在社区大量存在 | 反面教训 | BM-SPEC §2.3 的佐证 | 声明式编排一旦引入循环即滑向图形化编程语言，可分析性损失立现——「自由 workflow 是第一个危险区」的商业级验证 |
| SF-33 | Apex Trigger：全能逃生舱，平台以 governor limits（SOQL 次数、CPU 时间）强制约束 | Escape | 命名扩展点 + 资源契约 | 独特启示：逃生舱可以带**资源契约**（限额）而非全权放行；BM 的 Declared Service 契约（timeout/retry）已有此意，可加资源维度 |
| SF-34 | Platform Events / Change Data Capture：领域事件发布订阅 | Escape | Declared Service（async, effects） | BM-SPEC §3 已引为先例；事件形态与 EN-24 异步任务互证 |

## 5. 小结（供 inventory 汇总）

- **归类计数**：Kernel 4 / Pattern 10 / Expression 6 / Escape 4 / Gap 3（+2 条反面教训）。
- **Expression 层收获最大**：SF-10~15 给出受限表达式语言的完整边界、复用面、聚合门控与溢出治理，BM-SPEC §2.3 可从「参考对象」升格为逐条对照设计。
- **Gap 证据升级**：G1（运行时字段，第四样本+实体级扩展档）、G2（副作用动作，第四样本+三代产品佐证）、G3（多角色，Record Type 形态）、G10（实例级授权，从孤证升为双证）。
- **新增裁决项**：关系的属主强度（SF-03，Lookup vs Master-Detail）应否进 Kernel；ownership 应否 Kernel 内建（SF-06）。
