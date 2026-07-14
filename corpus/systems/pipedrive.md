# Pipedrive 语料清点

- **样本定位**：商业 SaaS 纯 CRM（销售管道垂直）。与前两者不同，用户不接触任何「模型定义」——实体集合是厂商定死的（deals/persons/organizations/leads/activities/products/pipelines/stages），扩展全靠**运行时配置**（自定义字段、可见性组、自动化规则）。代表「配置即建模」路线，也是 BM 生成的 CRM 需要在产品体验上对标的对象。
- **考察范围**：核心实体与 API v2 对象模型、pipeline/stage 语义、自定义字段系统、三层访问控制（access rights / permission sets / visibility groups）、Automations 与 Insights。
- **主要证据**：[Pipedrive API 实体清单](https://github.com/api-evangelist/pipedrive)、[API v2 迁移指南](https://pipedrive.readme.io/docs/pipedrive-api-v2-migration-guide)、[Deals API](https://developers.pipedrive.com/docs/api/v1/Deals)、[Custom fields 概念](https://pipedrive.readme.io/docs/core-api-concepts-custom-fields)、知识库（[visibility groups](https://support.pipedrive.com/en/article/visibility-groups)、[permission sets](https://support.pipedrive.com/en/article/permission-sets)、[global user management](https://support.pipedrive.com/en/article/global-user-management)、[pipeline visibility](https://support.pipedrive.com/en/article/pipeline-visibility)、[Insights 权限](https://support.pipedrive.com/en/article/insights-visibility-permissions)）。

## 1. 结构层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| PD-01 | 固定实体集：Deal / Person / Organization / Lead / Activity / Product / Pipeline / Stage / Note / File / User | Kernel | Entity 清单（一个 CRM Business Model 的参考实体表） | 一个成熟纯 CRM 只需约 10 个核心实体——BM 表达一个 Pipedrive 级 CRM 的结构规模有了具体锚点 |
| PD-02 | Deal 必须处于某个 stage、有货币金额、有 owner、可被多用户 follow | Kernel + Pattern | 必填 reference / Money 类型 / ownership / follow（notification 变体） | 一条实体定义压进四种机制，好的复杂度密度样本 |
| PD-03 | Person ↔ Organization 多对一；Deal 同时挂 person 与 organization | Kernel | Relation | 标准 reference |
| PD-04 | Deal participants：一个 Deal 关联多个 Person 且带参与角色 | Gap | 带角色的关联 | 与 DL-02 同构（第二个独立样本）|
| PD-05 | Lead 与 Deal 是两个实体，lead 可转化为 deal（Odoo 是单实体双形态） | Gap | 实体转化语义 | 同一业务语义（线索→商机）两种建模：单实体状态切换 vs 双实体转化。BM 应能表达其一并给出指南，「转化」（数据迁移+溯源）本身当前无着落 |
| PD-06 | 16 种自定义字段类型（varchar/text/double/monetary/enum/set/date/daterange/time/timerange/address/phone/person/organization/user/…），运行时创建，API 以 hash key 访问 | Gap | 运行时自定义字段 | 与 DL-10 同构（第二个独立样本）；类型清单本身是 Kernel 字段类型系统的经验输入——monetary、address、daterange 都是复合类型 |
| PD-07 | 自定义字段的元数据 API（dealFields 等五套端点）：字段定义本身可 CRUD | Gap | 元数据自省 | SaaS 生态（集成、报表）依赖「查询模型定义」的能力；BM 编译产物是否暴露模型元数据 API，值得进规范讨论 |
| PD-08 | Products 可挂到 Deal 形成带数量单价的行项目 | Pattern | master-detail | 与 OD-06 / DL-04 同构（第三个独立样本）|
| PD-09 | 实体合并（merge deals / persons）：重复数据归并、关联记录重挂 | Gap | 合并语义 | CRM 高频运维需求，四层皆无着落；合并规则（哪边字段胜出、关联怎么迁）是可声明的 |

## 2. 流程层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| PD-20 | Pipeline = 有序 Stage 容器；Deal 沿 stage 推进；每 stage 带 probability，加权计算预测金额 | Pattern | lifecycle（用户可配阶段 + 阶段属性） | 与 OD-22 同构；stage 带业务属性（probability）说明 lifecycle 的状态可携带数据，POEA 定义需覆盖 |
| PD-21 | Deal 终态三分：open / won / lost，与 stage 正交；won/lost 记录时间与原因 | Pattern | lifecycle（双轨状态） | 「粗粒度状态 + 细粒度阶段」双轨并存是 CRM 惯例，lifecycle Pattern 的参数形态输入 |
| PD-22 | 多 pipeline：不同业务线各自流程，deal 可跨 pipeline 移动 | Pattern | lifecycle 参数（多实例） | 同一实体多个并行状态机实例，超出单状态机假设 |
| PD-23 | Activity 围绕 deal/person/org 调度（call/meeting/task/deadline），有 done 状态与到期提醒 | Pattern | 任务/跟进（候选，comment+notification 邻域） | 「下一步行动」是 CRM 核心方法论；可归入协作族候选 Pattern（暂名 activity）|
| PD-24 | Automations：触发（实体事件）+ 条件 + 动作（改字段/建活动/发邮件/Slack）图形化配置 | 拆两条 | 条件 → Expression；动作 → Gap（声明式副作用） | 与 OD-25 完全同构（第二个独立样本），「触发-条件-动作」三段式是行业收敛形态 |
| PD-25 | 腐烂提醒（deal rotting）：在 stage 停留超 N 天标红 | Gap | 时间触发器 | 与 OD-26 同构（第二个独立样本）|

## 3. 权限层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| PD-30 | 三层访问控制：access rights（能进哪些功能区）/ permission sets（能做什么动作）/ visibility groups（能看什么数据） | Pattern | rbac + ownership/org-scope 的产品化分层 | 「功能开关 / 动作 / 数据」三分与 Odoo「menu group / ir.model.access / ir.rule」逐层对应——两家收敛出同一分层，权限族分类学的强证据 |
| PD-31 | Visibility group 层级：item owner 所在组决定可见范围；组可嵌套（子组） | Pattern | org-scope（含 tree 组合） | 与 OD-31 同构；组树 × 可见性 = org-scope 与 tree 的组合样本 |
| PD-32 | 条目级 visible-to 覆盖：单条 deal/contact 可单独指定可见范围，覆盖组缺省 | Gap | 实例级权限覆盖 | 声明式权限之外的「按记录例外」，Odoo 无对应物。BM 是否支持记录级 ACL 需要裁决（可能划出适用域）|
| PD-33 | Pipeline 级可见性：整条 pipeline 对某些组隐藏，deals admin 不受限 | Pattern | field/子集-security 的变体 | 「按业务维度切数据可见性」而非按行谓词；可用 org-scope 谓词表达（pipeline_id in allowed）|
| PD-34 | 动作级细粒度权限：删除、导出、合并、批量编辑、看统计、改可见性各自独立开关 | Pattern | rbac（动作枚举可扩展） | 与 DL-30 呼应：动作清单远超 CRUD 四位；crud Pattern 展开出的动作应自动进入权限词汇 |
| PD-35 | Insights 可见性继承数据可见性：看不见的 deal 不进报表 | Pattern | 分析族与权限族的组合规则 | dashboard/report Pattern 必须继承数据权限，这是不变量（Invariant）的好样本 |

## 4. SaaS 形态观察（供论证引用）

1. **无模型层的天花板**：Pipedrive 靠自定义字段+自动化覆盖长尾需求，但实体集合、关系拓扑不可改——需要新实体（如「项目」「合同」）只能等厂商发版。BM 路线的差异化正在于此：模型层对用户开放。
2. **运行时配置是产品竞争力**：管道拖拽、字段自助添加、自动化图形配置——BM 编译出的 CRM 若一切变更都要重编译部署，体验上输给 SaaS。**「哪些留给运行时配置、哪些进编译期模型」是 BM-SPEC 必须划的一条线**（对应 DL-10/PD-06 的 Gap）。
3. **权限是卖钱功能**：可见性组数量、细粒度权限按订阅分级——权限族 Pattern 的商业价值佐证。

## 5. 小结（供 inventory 汇总）

- **归类计数**：Kernel 3 / Pattern 12 / Expression 1 / Escape 0 / Gap 7。
- **Escape 为 0 的原因**：SaaS 无代码扩展通道（API/webhook 在系统边界外），侧面说明 Escape 层是「自建软件」形态特有的需求。
- **独有贡献**：双轨状态（PD-21）、多 pipeline（PD-22）、实例级权限覆盖（PD-32）、实体合并（PD-09）、元数据自省（PD-07）、activity 跟进模式（PD-23）。
