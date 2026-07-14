# 跨系统清点总表

汇总 [odoo.md](systems/odoo.md)、[dolibarr.md](systems/dolibarr.md)、[pipedrive.md](systems/pipedrive.md)、[erpnext.md](systems/erpnext.md)、[salesforce.md](systems/salesforce.md) 五份清点，作为 BM-SPEC 规划的直接输入。引用格式：`OD-xx` / `DL-xx` / `PD-xx` / `EN-xx` / `SF-xx`。

**证据强度约定**：同一机制在 ≥2 个独立系统出现记为「收敛」，≥4 个记为「定论级」，仅 1 个系统出现记为「孤证」。收敛机制优先进入规范；孤证进入观察名单。

---

## 1. Kernel 概念候选（按证据强度排序）

| 概念 | 证据 | 状态 vs 当前 BIR schema |
|------|------|------------------------|
| Entity / Field / Relation 元模型 | OD-01/03、DL-02、PD-01/03、EN-01、SF-01（全体，定论级） | 已有 |
| 字段类型系统（含复合类型：Money、Address、DateRange、Percent） | OD-02、DL-07、PD-06、EN-02、SF-02（五方全收敛，定论级） | **缺**：现仅 string/enum/reference；Money 五系统全有，应最先补 |
| 统一受限谓词/表达式语言（一种 Expression 复用于权限、过滤、校验、守卫、路由） | OD-41 + SF-11（两大厂全栈复用）+ EN-23/25 | **设计定论**：Expression 层必须是单一语言，Kernel 预留挂点 |
| 多对多关系 | OD-03、DL-33、EN-05、PD-02(followers) | **缺** |
| 关系的属主强度（弱引用 vs 强属主：级联删除、权限随父、聚合门控） | SF-03（Lookup vs Master-Detail）、EN-04（child 依附父）、DL-04 | **缺**，新裁决项：BIR relation 需要属主语义位，Pattern 能力按此门控 |
| 唯一性约束（复合、可含租户维度） | DL-09、OD-10 | **缺** |
| 实体 display 字段声明 | OD-43（其余系统隐式为 name/title） | **缺**，投影 reference 到 UI 必需 |
| 权限规则组合语义（底线 + 单调放开 / AND-OR 合成） | OD-32、SF-20、PD-30 隐含 | **缺**：不定死则各 Target 口径漂移；SF「共享只加不减」的单调性模型是首选评估对象 |
| ownership 是否 Kernel 内建 | SF-06（记录必有 Owner 是平台公理；队列可为 owner） | 新裁决项：内建派 vs Pattern 派，需 RFC |
| 元数据自省（编译产物暴露模型定义） | SF-01、PD-07 | 属 Target 需求而非语言概念，转 Target 需求池（G11） |

## 2. Pattern 频次表（对照 POEA §3 分类学）

| Pattern | Odoo | Dolibarr | Pipedrive | ERPNext | Salesforce | 结论 |
|---------|------|----------|-----------|---------|------------|------|
| crud | ✓ | ✓ | ✓ | ✓ | ✓ | 已实现（MVP） |
| master-detail | OD-06 | DL-04 | PD-08 | EN-04 | SF-03 | **定论级**，Level 2 最高优先；EN-04 提示行有序（idx），SF-25 提示「权限随父」交互规则 |
| lookup | OD-07 | DL-06 | PD-06(enum) | Link 到主数据 | Picklist/主数据 | 定论级，实现成本低 |
| tree | OD-05 | 组织/类目 | PD-31(组树) | 组织树 | SF-21(角色层级) | 定论级 |
| polymorphic | 附件/消息 | — | — | EN-06(Dynamic Link) | — | 收敛（弱）；EN-06 是首个显式生产形态 |
| lifecycle | OD-20/22 | DL-20 | PD-20/21/22 | EN-20 | 状态字段+流程 | 定论级；draft→submitted→cancelled 三态是单据最小公约数（DL-20 ≈ EN-20） |
| approval | OD-24 | DL-25 | — | EN-23 | SF-30 | 4/5 收敛；纯 CRM 不需要，佐证按 Conformance Level 分级供给；「审批中锁记录」四次出现（OD-23、EN-21、SF-30） |
| ownership | OD-31 | DL-32/33 | PD-02/30 | EN-33 | SF-06 | 定论级；SF 提出 Kernel 内建裁决（§1） |
| org-scope | OD-31 | DL-34(近似) | PD-31 | EN-32 | SF-21 | 定论级；EN-32 贡献「维度值切片 + 沿 Link 传递」参数形态 |
| rbac | OD-30 | DL-30/31 | PD-30/34 | EN-30 | SF-24 | 定论级；**动作清单须可扩展**（validate/submit/cancel/amend/export/merge…），且应由 Pattern 展开自动注入权限词汇（DL-30、PD-34、EN-30 三方证据） |
| field-security | OD-33 | — | PD-33(近似) | EN-31(Permission Level) | SF-24(FLS) | 收敛；参数需容纳「单字段标注」与「字段分组授权」两形态 |
| audit-log | OD-13 | DL-24 | 变更历史 | 版本记录 | Field History | 定论级 |
| comment / notification | OD-13 | agenda | PD-23 | EN-25 | Chatter | 定论级 |
| assignment | crm 分配 | DL-33 | owner 转移 | EN-25(ToDo) | 队列/转移 | 定论级 |
| soft-delete / archive | OD-12 | — | archive | — | 回收站 | 收敛（形态：archive 多于 delete 标记） |
| snapshot | 订单行价格 | DL-05 | PD-08 行价格 | 单据行价格 | — | 收敛 |
| versioning | — | — | — | EN-22(cancel-amend 修订链) | — | 孤证但形态清晰：修订链是 versioning 的单据形态 |
| import-export | ✓ | ✓ | ✓ | ✓(Data Import) | ✓ | 定论级 |
| dashboard / report | OD-40 | 报表模块 | PD-35 | 报表/看板 | Report/Dashboard | 定论级；不变量：**必须继承数据权限**（PD-35） |
| workflow（自由编排） | ✓(企业版) | — | — | — | SF-31/32(Flow) | 2/5；SF-32 提供反面教训：编排引入循环即丧失可分析性——「第一个危险区」的商业级验证，Level 3 再议 |

**POEA 未收录、语料新发现的 Pattern 候选**：

| 候选 | 证据 | 说明 |
|------|------|------|
| 编号器（sequence） | OD-27、DL-21、EN-07（三方收敛） | 编号掩码 + 按期重置 + lifecycle 交互（validate 时取正式号）；EN-07 给出参数空间完整枚举（series/字段/prompt/格式），定义可直接取材 |
| document-flow（单据转换） | DL-03、Odoo SO→发票、EN-22(amend 链相邻) | A 单据派生 B 单据并保留溯源链 |
| multi-company（多组织/租户） | OD-34、DL-34 | 记录归属组织 + 字典全局共享（entity=0）形态 |
| activity（跟进/下一步行动） | PD-23、OD-13、DL-24 | CRM 方法论核心，协作族候选 |
| 可复用字段组（mixin） | DL-11、OD-13 | 「Pattern 向实体注入字段」机制需明确为一等用法 |

**收敛命题检验**：五系统合计识别 Pattern 约 25 个（含候选），仍在 POEA「20–30 收敛」预测区间；第四、五个样本（ERPNext、Salesforce）合计仅新增 1 个候选形态（versioning 修订链），主要贡献是既有 Pattern 的**参数形态与交互规则**——边际收敛显著，命题 3 进一步增强。但五个样本仍全部是 CRM/ERP 近亲，域外推广（OA、MES）待检验。

## 3. Expression 层需求样本

Salesforce 公式语言（SF-10~15）使本节从「需求清单」升格为「可逐条对照的设计蓝本」：

| 场景 | 证据 | 对语言设计的要求 |
|------|------|-----------------|
| 权限谓词（只看自己的/本部门的/按维度切片） | OD-31、PD-31、EN-32、SF-22 | 谓词含当前用户上下文；**SF-22 警示：权限谓词的字段可达性可能需比一般表达式更窄**（保证共享表增量重算） |
| 路径表达式（沿引用取远端字段） | OD-08、EN-03(fetch_from)、SF-10(父层遍历) | 静态可分析的字段路径；SF 限定「仅向父层」是可分析性的现成边界 |
| 聚合计算字段（头表合计=Σ行） | OD-09a、DL-08、SF-13 | 聚合函数（sum/count/min/max）over collection 必须进词汇；**SF-13 先例：聚合限定在 master-detail 强关系上**，保证增量维护可行 |
| 校验规则（谓词+错误消息+定位字段） | OD-10、SF-12 | constraint 三元组结构可照 SF-12 定义 |
| 条件路由（金额阈值审批） | OD-24、DL-25、EN-23(`grand_total > 100000`)、SF-30 | 数值比较 + 布尔组合 |
| 自动化条件 | OD-25、PD-24、EN-25、SF-31 | 与权限谓词同一语言 |
| 派生默认值 / 表单联动 | OD-42、SF-11(默认值) | 赋值表达式 |
| 状态守卫 | OD-23、DL-20、EN-23 | 谓词 + 状态上下文 |

**边界验证**：SF-10 的硬边界（无循环、无 I/O、同步、字符上限）与 BM-SPEC §2.3 三条约束逐条吻合，且从业共识是覆盖约 90% 公式工作——未发现必须放宽边界的反例。**溢出治理**：SF-14 的教训是边界划下后真实需求必然溢出（跨 lookup 聚合催生 DLRS/touch 技巧），BM 应从第一天给溢出指定正道（Declared Function），而非让用户发明工装。**Lint 判据**：SF-15 的从业分工线（>3 层嵌套、模拟迭代 → 下沉）可直接抄进 BM-SPEC §5 信号 3 的检测规则。

## 4. Gap 清单（BM-SPEC 规划的核心输入）

按证据强度与影响排序：

| # | Gap | 证据 | 建议去向 |
|---|-----|------|---------|
| G1 | **运行时自定义字段/实体**：编译期模型与运行时扩展如何共存 | DL-10、PD-06/07、EN-08、SF-05（四系统定论级；SF 且支持运行时建实体） | 必须专项 RFC，裁决覆盖字段级与实体级两档。可选路线：a) 编译期预留 extension slot；b) 划出适用域；c) 「重编译即配置」（EN-08 的 Frappe 形态是最激进参照——模型即数据，出厂与定制同机制靠 custom 标志隔离） |
| G2 | **声明式副作用动作**（触发-条件-动作） | OD-25、DL-23、PD-24、SF-31、EN-24（五系统定论级；SF 三代产品迭代同一件事） | 候选新构造：`on <event> when <expr> do <declared-action>`；动作词汇封闭，超出走 Declared Service。**事务语义有现成参照**：EN-24 的 sync（失败回滚变迁）/async（后台 Job）二分正对应 Capability Registry §3.1 |
| G3 | **实体多角色/子类型**（客户兼供应商；同对象分型配置） | OD-04、DL-01、SF-04（三系统收敛，三种实现形态：rank 字段 / 双编码 / Record Type） | 倾向 Pattern（role 参数化）而非 Kernel；RFC 素材已齐 |
| G4 | **时间触发器**（定时检查、超期提醒） | OD-26、PD-25、EN-41(scheduler_events) | 并入 G2 的事件形态（event = schedule） |
| G5 | **带角色的关联**（单据上的收单联系人/参与人角色） | DL-02、PD-04 | 候选：中间实体建模 + 指南（不动 Kernel） |
| G6 | **模块化扩展**：多模块对同一实体叠加字段/规则 | OD-11 | BM 的 import/overlay 机制，规范层问题 |
| G7 | **per-state 字段约束**（状态不同则必填性/可编辑性不同） | OD-21、EN-21(allow_on_submit)、SF-30(审批锁定) | 升级为收敛；lifecycle Pattern 参数扩展 |
| G8 | **实体转化**（lead→deal，含数据迁移与溯源） | PD-05、OD-21 | 候选 Pattern（document-flow 近亲） |
| G9 | **实体合并**（去重归并） | PD-09、SF(Account merge 亦有) | 收敛（弱）；可能是 crud 扩展动作 |
| G10 | **实例级权限覆盖**（单条记录例外授权） | PD-32、SF-23（manual sharing / Apex-managed sharing） | 从孤证升为双证，需正面裁决：候选形态是「共享表」机制（SF 的 share 对象），而非放弃声明式 |
| G11 | **元数据自省 API** | PD-07、SF-01（Describe 是 SF 生态基石） | 升级为收敛；编译产物特性，转 Target 需求池，优先级上调 |
| G12 | **实体的存储形态变体**（全局单例 settings、外部数据源虚拟实体） | EN-09（孤证） | 观察名单 |

## 5. 知识承载形态的横向结论

| | Odoo（元模型驱动） | ERPNext（模型即数据） | Dolibarr（代码驱动） | Pipedrive（配置驱动） | Salesforce（平台声明分层） |
|---|---|---|---|---|---|
| 业务知识存放 | ORM 元数据（代码定义、运行时可查） | DocType 文档（运行时可改） | PHP 类 + SQL | 厂商代码 + 租户配置 | SObject 元数据 + 声明式规则 + Apex |
| 表达力上限 | 高（任意 Python） | 高（Server Script） | 高（直接写代码） | 低（实体拓扑锁死） | 高（Apex，但受 governor limits 约束） |
| 可分析/可审计 | 部分 | 差（定制散在运行时数据里，难 diff） | 差 | 配置可查、语义在厂商 | **声明层好、Apex 层差**——分层清晰是其最大优点 |
| 一致性保障 | 框架部分保证 | 框架部分保证 | 人力 | 厂商 QA | 平台强制（limits、FLS 全栈生效） |
| 对 BM 的启示 | 「声明式骨架 + 受限谓词参数」生产可行二十年 | 运行时灵活性的代价表：失去可 diff/可静态分析（BM 反向押注的两项） | 无模型层的真实代价 | 运行时可配置性是产品底线（G1） | 分层谱系的完整参照：公式→汇总→审批→Flow→Apex 逐级递增表达力、递减可分析性——BM 四层的商业同构物 |

BM 路线的定位：**取 Odoo/ERPNext 的元模型可分析性、Salesforce 的分层纪律与统一表达式语言；把 Apex/Server Script 对应的部分收编进 Capability Registry 契约；避免 Dolibarr 的知识散失；对齐 Pipedrive/ERPNext 的运行时体验（G1 是关键裁决）。**

## 6. 对 BM-SPEC 规划的直接建议

1. **Conformance Level 2 的内容可以定了**（语料支撑）：字段类型系统扩展（含 Money、复合类型）+ 多对多 + 关系属主强度 + 唯一约束 + display 声明；Expression 层（含 master-detail 门控的聚合，照 SF-13 先例）；权限族 ownership/org-scope/rbac/field-security；lifecycle + master-detail + lookup + tree。
2. **Level 3 增补候选**：approval、编号器、document-flow、multi-company、polymorphic、G2 动作机制、Capability Registry（EN-24 的 sync/async 失败语义与 SF-33 的资源契约是 §3 设计的现成参照）。
3. **需要专项 RFC 的裁决**（每个附本语料证据，按 BM-SPEC §4.4）：G1（运行时扩展，定论级证据）、G2（副作用动作，定论级证据）、G3（多角色）、G10（实例级授权）、关系属主强度（SF-03）、ownership 是否 Kernel 内建（SF-06）、权限组合语义采用「单调放开」模型与否（SF-20 vs OD-32）。
4. **逃生舱占比初步观察**：五系统清点约 130 条，按条目计 Escape 约 11 条（~8%）；Gap 条目虽有 23 条（~18%），但跨系统收敛后仅 12 个主题，其中定论级的 G1/G2 都有明确的声明式去向（extension 机制、动作构造）而非落入手写代码。命题 1（逃生舱 < 20%）初步乐观，但清点粒度 ≠ 代码量占比，仍需 MVP 实测验证。
5. **Expression 层设计可以启动**：SF-10~15 + OD-41 已给出边界、复用面、聚合门控、溢出治理、lint 判据五项输入，§2.3 可从「参考对象罗列」进入逐条规格化。
