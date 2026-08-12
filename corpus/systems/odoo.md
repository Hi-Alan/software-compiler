# Odoo 语料清点

- **样本定位**：元模型驱动的开源 ERP+CRM。所有业务对象都是 ORM Model（`ir.model` 元数据可查询），权限、约束、视图都挂在元模型上。是 BM-SPEC §1 表格中「结构层可表达、高置信度」的两个存在性证明之一。
- **考察范围**：base（res.partner / res.users）、CRM（crm.lead / crm.stage）、Sales（sale.order）、Accounting（account.move）、安全层（ir.model.access / ir.rule）、自动化（base_automation / Studio）。
- **主要证据**：[Odoo ORM API 文档](https://www.odoo.com/documentation/master/developer/reference/backend/orm.html)、[Security 文档](https://www.odoo.com/documentation/19.0/developer/reference/backend/security.html)、[模型关系教程](https://www.odoo.com/documentation/saas-18.4/developer/tutorials/server_framework_101/07_relations.html)、[res.partner 解析](https://www.dasolo.ai/blog/odoo-data-api-5/odoo-res-partner-model-guide-154)、[crm.lead 解析](https://www.dasolo.ai/blog/odoo-data-api-5/odoo-crm-lead-model-guide-169)。

## 1. 结构层（实体 / 字段 / 关系）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| OD-01 | 一切业务对象是 Model：名称、字段集、继承链均为元数据（`ir.model` / `ir.model.fields` 运行时可查） | Kernel | Entity 元模型 | Odoo 证明「实体元模型」二十年生产可行；BIR 的 entities 即此 |
| OD-02 | 字段类型系统：Char/Text/Integer/Float/Monetary/Boolean/Date/Datetime/Selection/Binary/Html | Kernel | Field type 枚举 | 当前 BIR 仅 string/enum/reference，类型清单需按此扩展；Monetary（金额+币种成对）是复合类型的信号 |
| OD-03 | 关系字段三件套：Many2one / One2many / Many2many；One2many 是虚关系，必须有对侧 Many2one | Kernel | Relation（reference/collection + many-many） | BIR 已有 reference/collection，缺 many-many |
| OD-04 | `res.partner` 单实体多角色：同一条记录既可是客户又可是供应商（customer_rank / supplier_rank），公司与个人同表（is_company） | Gap | 「角色」概念未定 | 实体的多角色/子类型划分：是 Kernel 概念（entity role）还是建模风格？Dolibarr 用同一做法（DL-01），需跨样本裁决 |
| OD-05 | `res.partner.parent_id` 联系人层级：公司—员工—收货地址树 | Pattern | tree | POEA 结构族已收录 |
| OD-06 | 主从文档结构：sale.order → order_line、account.move → invoice_line_ids；行无独立生命周期，随头创建/删除 | Pattern | master-detail | POEA 结构族已收录；三系统均出现（DL-08、PD 产品行） |
| OD-07 | Selection 字段 + 独立字典模型并存（如 crm.stage 是表而非枚举，因为用户可运行时增删阶段） | Pattern | lookup | 「枚举 vs 字典表」的判据是：终端用户是否需要运行时维护取值。BM 需给建模者这条指南 |
| OD-08 | related / proxy 字段：沿 Many2one 链读取远端字段（`partner_id.country_id.code`），可选择物化存储 | Expression | 路径表达式 + 计算字段 | 静态可分析的字段路径，恰在 Expression 层能力内 |
| OD-09 | computed 字段：`@api.depends` 声明依赖、Python 函数求值 | 拆两条 | 见 OD-09a/b | 依赖声明与求值体分离，正是 BM-SPEC 的分层切口 |
| OD-09a | — 其中大多数是算术/条件/聚合（如 amount_total = Σ line.price_subtotal） | Expression | 计算字段 + 聚合函数 | 聚合（sum/count over collection）必须进 Expression 词汇，否则主从模式残废 |
| OD-09b | — 少数是任意 Python（调外部库、复杂算法） | Escape | Declared Function（pure） | 契约四要素恰好覆盖：签名 + pure + deterministic |
| OD-10 | SQL 约束（unique、check）+ Python `@api.constrains` 校验 | 拆两条 | unique/check → Kernel 约束；constrains 中可表达部分 → Expression；其余 → Escape | Odoo 自己也分了两层：能下沉数据库的下沉，不能的走代码——即 BM-SPEC §3.2 投影降级的现实版本 |
| OD-11 | `_inherit` 模块扩展：CRM 给 res.partner 加字段、Accounting 加信用字段，核心实体不改 | Gap | 模块化/扩展机制 | BM 尚无「多模块对同一实体叠加定义」的概念。企业软件按模块交付是常态，此 Gap 优先级高 |
| OD-12 | active 字段 + 归档语义：archive 而非删除，默认过滤 active=false | Pattern | soft-delete（变体：archive） | POEA 数据族 soft-delete 应含 archive 参数形态 |
| OD-13 | mail.thread 混入：任何实体可挂消息流、关注者、活动提醒 | Pattern | comment + notification（组合） | Odoo 用「混入继承」实现，POEA 用 Pattern 组合实现——同一语义两种机制的直接对照 |

## 2. 流程层（状态 / 审批 / 自动化）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| OD-20 | 文档状态机：sale.order state = draft → sent → sale → done/cancel，按钮触发变迁 | Pattern | lifecycle | 三系统全部出现，lifecycle 是频次最高的流程模式 |
| OD-21 | crm.lead 单模型双形态：type 字段区分 lead/opportunity，转化时 partner_id 从空到有 | Gap | lifecycle 的「阶段性字段要求」 | 状态不同则字段必填性不同（opportunity 需 expected_revenue）。lifecycle Pattern 需支持 per-state 字段约束，当前 POEA 定义未覆盖 |
| OD-22 | kanban 阶段（crm.stage）：用户自定义、可拖拽排序、带 probability | Pattern | lifecycle（用户可配阶段变体）| 与 PD-20 pipeline/stage 同构；「编译期定死状态集」还是「运行时可配」是 lifecycle 的关键参数 |
| OD-23 | 锁定语义：订单确认后行项目禁改（locked / 状态守卫写权限） | Pattern | lifecycle × crud 交互规则 | 正是 POEA §4 组合代数的显式交互样例：lifecycle 在特定状态收窄 crud 的 update |
| OD-24 | 审批：purchase 双级审批（金额阈值路由到经理）、studio approval rules | Pattern | approval | 金额阈值是 Expression 参数（`amount_total > 5000`），审批骨架是 Pattern |
| OD-25 | base_automation 自动化规则：触发器（创建/更新/定时）+ 条件（domain）+ 动作（改字段/发邮件/创建活动） | 拆两条 | 条件 → Expression（domain 即受限谓词）；动作 → Gap | 「声明式副作用动作」（状态变迁时发通知、建任务）BM 四层均无着落，是重要 Gap |
| OD-26 | 定时任务 ir.cron：过期商机自动标记、催款提醒 | Gap | 时间触发器 | 「时间驱动的业务规则」是独立触发形态，Expression 无法表达「每天检查」 |
| OD-27 | ir.sequence 单据编号：SO0001、按年重置、前缀含日期 | Pattern | 编号器（候选新 Pattern） | 三系统皆有（Dolibarr 编号掩码、Pipedrive 内部 id）。企业软件必备，POEA 分类学未收录，Pattern 候选 |

## 3. 权限层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| OD-30 | ir.model.access：组 × 模型 × CRUD 四位授权矩阵 | Pattern | rbac | POEA 权限族已收录 |
| OD-31 | ir.rule 记录规则：domain 谓词过滤行级可见性；「销售只看自己的 lead」= `[('user_id','=',user.id)]` | 拆两条 | ownership/org-scope Pattern；domain 本身 → Expression | Odoo 用「Pattern 语义 + 谓词参数」组合表达权限，与 BM 设计完全同构，是最强的正面证据 |
| OD-32 | 全局规则 AND、组规则 OR 的组合代数 | Kernel（候选） | 权限组合语义 | 多条权限规则如何合成必须在规范里定死，否则各 Target 实现口径漂移——这是组合语义，Pattern 自身表达不了 |
| OD-33 | 字段级 groups：成本价仅经理可见，未授权字段从视图和 API 响应中移除 | Pattern | field-security | POEA 权限族已收录 |
| OD-34 | 多公司 company_id + 公司规则：记录归属公司，用户跨公司切换 | Pattern | 多租户/多组织（候选新 Pattern，暂名 multi-company） | Dolibarr entity（**DL-34**）同构；POEA 未收录，Pattern 候选 |
| OD-44 | Studio / 运行时自定义字段与视图：租户可在元模型上叠加字段与简单 UI，与 ORM 模型共存 | Gap | 运行时自定义字段（G1） | 考察范围含 Studio；补 G1 九样本中的 Odoo 侧证据（字段级扩展；实体级仍弱于 SF-05） |
| OD-35 | 门户用户（portal）：客户本人只能看自己的订单/工单，内外身份同一套权限机制 | Pattern | ownership 的变体参数（identity=external） | 提示 ownership 的「所有者」不一定是内部员工 |
| OD-36 | sudo() 提权逃逸：代码内绕过全部权限 | Escape | 命名扩展点内允许，模型层禁止 | 权限体系的「后门」必须计入模型外扩展统计，否则权限可审计性失效 |

## 4. 界面意图与派生

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| OD-40 | 视图类型清单：list/form/kanban/calendar/pivot/graph/activity——由模型+视图定义推导 | Pattern | crud 的展示参数 + dashboard/report | Odoo 证明 UI 可从元模型推导（BCT 投影主张的存在性证明） |
| OD-41 | domain / context 贯穿全栈：同一谓词语言用于权限、过滤、动作条件、字段可见性 | Kernel（候选） | 统一 Expression 语言 | **单一受限谓词语言复用于全部条件场景**是 Odoo 架构最深的一课，直接支持 BM-SPEC §2.3 的单一 Expression 层设计 |
| OD-42 | 字段 onchange：表单内联动（选客户带出付款条款） | Expression | 派生默认值 | 可静态分析的赋值表达式即可覆盖大部分 onchange |
| OD-43 | 名称搜索 name_search / display_name：引用字段的人类可读表示 | Kernel | Entity 的 display 字段声明 | 每个实体需声明「用哪个字段代表自己」，reference 投影到 UI 全靠它 |

## 5. 小结（供 inventory 汇总）

- **归类计数**：Kernel 5（含候选 2）/ Pattern 15 / Expression 6 / Escape 3 / Gap 6（含 OD-44 G1）。
- **最有价值的正面证据**：OD-31/OD-41——「Pattern 骨架 + 统一受限谓词语言做参数」在 Odoo 生产验证了二十年。
- **暴露的 Gap**：实体多角色（OD-04）、模块化扩展（OD-11）、per-state 字段约束（OD-21）、声明式副作用动作（OD-25）、时间触发器（OD-26）。
- **库存专项加深**：本清点未覆盖 Inventory 细节；`ledger` Pattern 对照见 [ledger-odoo-erpnext.md](ledger-odoo-erpnext.md)（`OD-ST-*`）。
