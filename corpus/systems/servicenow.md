# ServiceNow 语料清点

- **样本定位**：商业 SaaS ITSM/工作流平台，**语料库第一个 CRM/ERP 域外样本**（工单/事件/变更管理域），直接检验 [README §3 命题 3](../../theory/README.md)（Pattern 收敛）的域外推广。平台形态与 Salesforce 同属「元数据驱动 + 声明式分层 + 受控脚本扩展」，但贡献了两个现有语料没有的机制：**表继承**（task 层级）与**字典覆盖**。
- **考察范围**：sys_db_object/sys_dictionary 元模型、task 表继承层级、字典覆盖、ACL 求值模型、Business Rule 执行序、Flow Designer、SLA 引擎、reference qualifier、UI/Data Policy、update set。
- **主要证据**：[Data Dictionary Tables](https://github.com/ServiceNow/ServiceNowDocs/blob/australia/markdown/platform-administration/table-administration-and-data-management/c_DataDictionaryTables.md)、[Task Table](https://github.com/ServiceNow/ServiceNowDocs/blob/australia/markdown/platform-administration/table-administration-and-data-management/c_TaskTable.md)、[Access Analyzer（ACL 求值序）](https://github.com/ServiceNow/ServiceNowDocs/blob/australia/markdown/platform-security/access-control/access-analyzer-logs.md)、[执行序（BR/引擎/Flow）](https://www.servicenow.com/community/workflow-automation-articles/servicenow-101-business-rule-workflow-and-flow-designer/ta-p/3111476)、[Reference Qualifiers](https://www.servicenow.com/docs/r/platform-administration/ai-platform-administration/c_ReferenceQualifiers.html)、[Update Sets](https://www.servicenow.com/docs/r/application-development/system-update-sets/customizations-tracked-update-sets.html)。

## 1. 结构层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SN-01 | 全平台元模型：每张表在 sys_db_object 有记录、每个字段在 sys_dictionary 有记录，均可经 REST 查询 | Kernel | Entity 元模型 + 元数据自省 | 第三个「模型即数据」样本（与 EN-01、SF-01 收敛）；自省 API（G11）第三证 |
| SN-02 | 字段类型含业务复合类型：Reference、Choice、**Journal**（追加式备注流，work_notes/comments）、Duration、Currency、Date/Time | Kernel | Field type 枚举 | 六方收敛（OD/DL/PD/EN/SF/SN）；Journal 是新形态——「评论流作为字段类型」而非独立实体，comment Pattern 的第二种实现形态 |
| SN-03 | **表继承**：incident/problem/change_request 都 extends task，子表继承父表全部字段、业务规则、ACL、UI 策略；查询 task 可横跨全部子表 | **Gap** | 实体继承（新 Gap G13） | 现有语料首个一等继承机制。与 G3（多角色/子类型）相邻但更强：子类型有独立表、独立字段、独立扩展。「查父表得全体子表记录」是继承独有的查询语义 |
| SN-04 | Dictionary Override：子表可覆盖继承字段的部分属性（必填、默认值、只读），不影响父表与兄弟表 | **Gap** | G13 的配套机制 | 继承引入后必然需要 per-子类型覆盖——G13 裁决必须连带回答 |
| SN-05 | 自定义表/字段（u_ 前缀）与 Scoped App（x_ 前缀）：运行时建表建字段，与出厂表同等参与 ACL/BR/报表 | Gap | 运行时自定义字段（G1） | 第五个样本，且给出**命名空间隔离**形态：前缀区分出厂/客户/应用商店三方来源（对照 EN-08 的 custom 标志、SF-05 的 __c 后缀） |
| SN-06 | Reference Qualifier：引用字段的候选集过滤，三级形态——简单条件 / 动态过滤器（复用的存储过滤）/ 高级（encoded query 或 JavaScript） | Expression + Escape | lookup Pattern 的谓词参数 | 「引用候选集需要按上下文过滤」与 OD-07 domain 收敛；三级形态本身是「声明式→脚本」递进谱的又一实例 |
| SN-07 | 多对多经中间表（如 sys_user_grmember），平台提供 m2m 表生成器 | Kernel | many-many 关系 | 与 OD-03、EN-05 收敛 |
| SN-08 | 每表可配自动编号（前缀 + 递增，如 INC0001234） | Pattern | 编号器 | 第四个样本（OD-27、DL-21、EN-07）→ 编号器候选升为定论级 |

## 2. 表单行为与校验

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SN-10 | UI Policy：声明式「条件 → 字段必填/只读/可见」，客户端生效；Data Policy：同一结构在服务端强制（含 API 写入） | Pattern + Expression | per-state 字段约束（G7） | G7 第四证；且给出新不变量：**同一条约束需要客户端（体验）与服务端（强制）双投影**——正是编译器「一次声明多端生成」的用武之地 |
| SN-11 | 统一条件语言：condition builder / encoded query 复用于 ACL 条件、BR 条件、UI/Data Policy、SLA 启停、报表过滤、reference qualifier | Expression | 统一受限谓词语言 | OD-41、SF-11 之后第三个「单一条件语言全栈复用」重量级样本——设计定论再加固 |
| SN-12 | Client Script（表单 JavaScript）：条件语言覆盖不了的联动逻辑 | Escape | 命名扩展点（UI 侧） | 与 EN-40 Client Script 同构 |

## 3. 权限层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SN-20 | ACL 模型：按「表.字段 × 操作」定义；单条 ACL 内 Role → 安全属性 → 条件 → 脚本顺序求值；多条 ACL 间**任一通过即通过**（OR）；字段级先于表级；继承 ACL 先于通配 ACL | Kernel（组合语义）+ Pattern | 权限组合代数 + rbac + field-security | 第三种组合语义样本：SF「底线+单调放开」、OD「全局 AND 组 OR」、SN「ACL 间 OR」。三大厂三种代数——**不定死组合语义则 Target 口径必然漂移**的最终确认 |
| SN-21 | Before-query Business Rule：查询前改写 query 实现行级过滤（如只看本组工单） | Pattern + Escape | org-scope（查询重写实现形态） | 行级权限的「查询改写」实现与 OD ir.rule 同构；但 SN 用脚本表达，声明性弱于 Odoo 的 domain |
| SN-22 | Domain Separation：数据库级租户分区，policy/BR 可 per-domain 差异化 | Pattern | multi-company | 与 OD-34、DL-34 收敛，multi-company 升为定论级；「配置也随域分层」是新参数维度 |
| SN-23 | ACL 内嵌脚本：声明式判据不够时直接写 JavaScript | Escape | 权限受控扩展 | 权限层自己的模型外扩展形态；Access Analyzer 对含脚本 ACL 标警——「脚本不可分析」被产品自己承认 |

## 4. 流程与自动化

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SN-30 | Business Rule：before/after/async/display 四挂点 + order 数值排序 + 条件 + 脚本体；与十余个内建引擎按固定执行序交错 | Escape + Gap | G2 声明式副作用动作 | 第六个「触发-条件-动作」样本。**反面教训**：BR、引擎、Flow 的执行序表长达十一层，排序靠魔数（order<1000）——副作用动作若无编排语义，复杂度全部转嫁给用户心智 |
| SN-31 | Flow Designer：声明式触发+条件+动作编排（含循环、子流程），取代旧 Workflow 引擎 | Gap→Pattern 边界 | G2 | 与 SF-31 完全同构：又一个大厂两代产品做同一件事；含循环 → 可分析性损失的第二个商业级验证（对照 SF-32） |
| SN-32 | Assignment Rule / assignment_group：按条件自动派单到组或人 | Pattern | assignment | 与 EN-25、DL-33 收敛；「组作为受派对象」与 SF-06 队列互证 |
| SN-33 | **SLA 引擎**：声明式定义「适用条件 + 时限 + 启动/暂停/停止条件 + 分级升级动作」，运行时挂计时器 | **Pattern 候选** | sla-escalation（新候选） | 现有 POEA 分类没有的形态：**带时限承诺的升级机制**。工单域核心需求，与 G4（时间触发）相邻但结构更完整（暂停/恢复语义、违约升级链） |
| SN-34 | Approval 引擎：sysapproval_approver 经 sysapproval 字段可挂到任意 task 子表 | Pattern | approval × polymorphic | approval 第五证（定论级）；审批单与业务单的关联用多态引用实现——polymorphic 第二个生产样本（对照 EN-06） |
| SN-35 | 通知规则：事件 + 条件 + 收件人 + 模板 | Pattern | notification | 与 EN-25 逐项同构 |

## 5. 平台观察

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SN-40 | Update Set：把运行时配置变更打包在实例间迁移；不追踪表删除、跳过致数据丢失的类型变更、遗漏依赖是常见事故源 | 反面教训 | BM「可 diff」押注的证据 | 模型即运行时数据的代价表：为了迁移/diff 配置，平台被迫发明整套变更追踪机器且仍有漏洞——BM 的编译期文本模型天然免除此负担（与 EN-08 的 Frappe 教训互证） |
| SN-41 | 字段级审计（sys_audit）+ Journal 历史，开箱即用 | Pattern | audit-log | 第六证，定论级 |

## 6. 小结（供 inventory 汇总）

- **归类计数**：Kernel 4 / Pattern 9 / Expression 2 / Escape 4 / Gap 4（+2 条反面教训）。
- **域外检验结果**：ITSM 域的机制几乎全部落入既有 Pattern 词汇（assignment/lifecycle/approval/audit/notification…），仅新增 sla-escalation 一个候选——收敛命题在第一个域外样本上成立。
- **新 Gap**：G13 实体继承（SN-03/04）——首个一等继承样本，且「查父表得全体子表」的查询语义与「字典覆盖」的配套机制使它无法归约为 G3 多角色。
- **教训密度最高的样本**：执行序魔数（SN-30）、update set（SN-40）、ACL 脚本标警（SN-23）三条反面教训都指向同一结论——运行时配置驱动的平台在「可分析、可迁移、可推理」上持续付费。
