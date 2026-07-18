# ERPNext / Frappe 语料清点

- **样本定位**：第二个元模型驱动样本（Python，Frappe 框架）。与 Odoo 的关键差异：Odoo 的模型定义在 Python 代码里（元数据是派生物），Frappe 的 **DocType 定义本身就是数据**（存在 `tabDocType` 表，「A DocType is also a DocType」）——模型即文档，运行时可改。这使它成为检验「编译期模型 vs 运行时模型」张力（Gap G1）的最佳样本。
- **考察范围**：DocType 元模型与字段类型、child table、命名机制、docstatus 与 amend、Workflow、角色权限 / Permission Level / User Permissions、Server Script 与 hooks。
- **主要证据**：[DocType 文档](https://docs.frappe.io/framework/user/en/basics/doctypes.md)、[DocType 概念](https://frappe-frappe.mintlify.app/concepts/doctype)、[Field Types](https://docs.frappe.io/framework/user/en/basics/doctypes/fieldtypes)、[Child DocType](https://docs.frappe.io/framework-copy/user/en/basics/doctypes/child-doctype)、[DocStatus](https://docs.frappe.io/framework/user/en/basics/doctypes/frameworktatus)、[Workflows](https://docs.frappe.io/erpnext/workflows)、[Workflow Transition Tasks](https://docs.frappe.io/erpnext/workflow-transition-tasks)、[Role Based Permissions](https://docs.frappe.io/erpnext/role-based-permissions)。

## 1. 结构层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| EN-01 | DocType 元模型：字段、权限、命名、行为、UI 布局统一在一份元数据里，创建 DocType 即建表（`tabX`） | Kernel | Entity 元模型 | 第二个元模型驱动的存在性证明；且证明「一份实体定义携带权限+命名+展示」的单文件形态可行——与 BIR 的 entity 定义粒度一致 |
| EN-02 | 字段类型清单：Data/Text/Int/Float/**Currency**/Date/Datetime/Select/Check/Attach/Code/… | Kernel | Field type 枚举 | 与 OD-02、PD-06 三方收敛：Currency（货币）在所有样本中都是独立类型，Kernel 类型系统必须收录 |
| EN-03 | Link 字段 = 多对一引用；引用可 fetch 远端字段带入表单 | Kernel + Expression | reference + 路径表达式 | fetch_from 与 OD-08 related 字段同构 |
| EN-04 | Table 字段 + Child DocType：子表只能依附父文档存在，携带 parent/parenttype/parentfield/idx 四个系统字段 | Pattern | master-detail | 第四个独立样本；idx（行序）提示 master-detail 的行是**有序**的，Pattern 参数需覆盖 |
| EN-05 | Table MultiSelect：多对多的产品化形态 | Kernel | many-many 关系 | 与 OD-03 收敛 |
| EN-06 | Dynamic Link：一对「目标类型字段 + 目标 ID 字段」，可指向任意 DocType | Pattern | polymorphic | POEA 结构族 polymorphic 的首个生产样本（评论/附件挂任意实体正是靠它） |
| EN-07 | 命名机制四态：Naming Series（编号掩码 + 按期重置）/ 字段值 / Prompt / 格式化 | Pattern | 编号器 | 与 OD-27、DL-21 三方收敛，且给出参数空间的完整枚举——编号器 Pattern 候选的定义可直接从此取材 |
| EN-08 | Customize Form / Custom Field：管理员在**运行时**给标准 DocType 加字段、改属性，与产品升级共存（custom 标记区分出厂与定制） | Gap | 运行时自定义字段（G1） | 第三个独立样本。Frappe 的答案最激进：模型本来就是数据，出厂定义与租户定制同一机制、靠 custom 标志隔离——「重编译即配置」路线的直接参照 |
| EN-09 | Single DocType（全局单例，用于设置页）与 Virtual DocType（数据不落库，来自外部源） | Gap | 实体的存储形态变体 | 孤证观察名单：settings 单例是企业软件常见需求；Virtual 对应「外部数据源实体」，BM 尚无对应概念 |
| EN-10 | UI 布局进元模型：Section Break / Column Break / Tab Break 作为「字段」参与字段表 | 拆两条 | 布局意图 → 展示 hint；「布局即字段」的做法 → 反面教训 | BIR 用 list_columns/form_fields 分离展示 hint 是更干净的选择；Frappe 把布局混进字段序列导致字段语义与展示耦合 |

## 2. 流程层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| EN-20 | docstatus 三态内建：Draft(0) → Submitted(1) → Cancelled(2)；submittable 是 DocType 级开关 | Pattern | lifecycle（框架级最小形态） | 与 DL-20 几乎逐字对应（draft/validated/canceled）——「三态是单据生命周期的最小公约数」获得双重证据 |
| EN-21 | Submitted 后文档**不可编辑**，除非字段显式声明 allow_on_submit | Pattern | lifecycle × crud 交互 + per-state 字段可编辑性 | 与 OD-23（锁定）、G7（per-state 字段约束）同构：字段级「哪些状态下可改」需要进 lifecycle 参数 |
| EN-22 | Cancel 后 Amend：修订产生新文档（编号 -1、-2 递增），旧文档保留 | Pattern | versioning（修订链变体） | POEA 数据族 versioning 的生产形态：不是行级历史，而是「取消-修订」的显式文档链；与 DL-03 溯源链相邻 |
| EN-23 | Workflow：状态集 + 变迁规则（源状态、动作、目标状态、**允许角色**、**条件表达式**如 `grand_total > 100000`），可更新指定字段 | Pattern + Expression | approval / lifecycle；条件 → Expression | 审批 = 「状态机 + 角色守卫 + 谓词路由」的组装，第三个样本（OD-24、DL-25）完全收敛；且 Frappe 的 workflow 是纯声明式数据，证明 approval Pattern 可完全声明化 |
| EN-24 | Workflow Transition Task：变迁挂任务（Server Script / Webhook / app 动作），**同步任务失败则回滚变迁，异步任务不影响变迁**、跑后台 Job | Escape + Gap | Declared Service（G2 的证据） | 与 BM-SPEC §3.1 Service 语义精确对应：sync/async、失败模型影响编排语义。「同步失败回滚变迁」是 G2 动作机制必须回答的事务语义样本 |
| EN-25 | Assignment（ToDo 分派）、Email Alert / Notification 规则（条件 + 收件人 + 模板） | Pattern | assignment / notification | 通知规则的条件部分又是同一谓词语言——OD-41 结论第三次复现 |

## 3. 权限层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| EN-30 | 角色权限矩阵：角色 × DocType × 动作，动作含 read/write/create/delete/**submit/cancel/amend**/print/email/import/export/report | Pattern | rbac（动作清单可扩展） | 与 DL-30、PD-34 三方收敛：动作粒度远超 CRUD 四位，且 submit/cancel/amend 直接对应 lifecycle 变迁——**rbac 的动作词汇应由 Pattern 展开自动注入**的第三个证据 |
| EN-31 | Permission Level：字段分组编号 0–9，每组可配不同角色的读写 | Pattern | field-security（字段组变体） | 与 OD-33 同构但形态不同：Odoo 按组标注单字段，Frappe 给字段分级再对级授权。field-security 参数应容纳「字段组」形态 |
| EN-32 | User Permissions：把用户限定到某 DocType 的特定记录（如只看某 Territory），且**通过 Link 字段传递**——凡引用该 Territory 的单据一并被过滤 | Pattern | org-scope（按维度值 scoping 变体） | 重要变体：不是「本部门谓词」而是「按引用值切片，沿关系传播」。org-scope Pattern 的参数空间需要这个形态（维度字段 + 传递性） |
| EN-33 | If Owner 权限：仅当自己是 owner 时规则生效 | Pattern | ownership | 与 OD-31、DL-32 收敛 |

## 4. Escape 层观察

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| EN-40 | Server Script（存库的 Python 片段，挂 DocType 事件或 API）与 Client Script | Escape | 命名扩展点 | 脚本存数据库、运行时生效——扩展代码本身也是「数据」，与 EN-08 同一哲学；BM 走编译期路线，此处是路线分叉点而非可借鉴项 |
| EN-41 | hooks.py：应用级钩子清单（doc_events、workflow_methods、scheduler_events） | Escape | 命名扩展点 | 与 DL-22 triggers 同构：事件名清单框架给定、实现用户挂载；scheduler_events 又是时间触发器（G4）第三个样本 |

## 5. 小结（供 inventory 汇总）

- **归类计数**：Kernel 4 / Pattern 12 / Expression 3 / Escape 3 / Gap 3。
- **对 BM 最有价值的输入**：a) DocType 证明「实体定义携带权限/命名/生命周期」的单元粒度可行；b) Workflow Transition Task 的 sync/async 失败语义是 Capability Registry（Service）编排语义的现成参照；c) User Permissions 的「维度值切片 + 沿 Link 传递」是 org-scope 的重要参数形态。
- **路线分叉点**：Frappe 把「模型即数据」推到极致（定制、脚本全在运行时），换来灵活性、失去可 diff/可静态分析——恰是 BM 反向押注的两项。两条路线服务的目标不同，语料价值在于看清代价表。
- **库存专项加深**：本清点未覆盖 Stock 细节；`ledger` Pattern 对照见 [ledger-odoo-erpnext.md](ledger-odoo-erpnext.md)（`EN-ST-*`）。
