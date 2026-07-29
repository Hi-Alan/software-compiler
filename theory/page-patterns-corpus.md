# 页面级交互模式语料（Page-Level Interaction Patterns Corpus）

> **性质**：经验性语料，**非规范**。用于 Presentation / Interaction Pattern 设计的参考素材，喂给 `INTERACTION.md` §8.8 的受控组合层评估与具体页壳选型。
>
> **调研来源**（详见文末「调研来源索引」）：
> - Oracle Alta UI Patterns · Page Types
> - SAP Fiori elements · Floorplans（List Report / Object Page / Analytical List Page / Overview Page）
> - Apple HIG（Split Views / Master-Detail / Tab Bar / 导航容器）
> - Dashboard Design Patterns（组件 + 组合模式目录）
> - Nielsen Norman Group · Design-Pattern Guidelines（表单 / 搜索 / 导航 / 向导）
>
> **读法**：每个模式家族给「特点 / 交互方式 / 应用场景 / 典型出处」，并附「↔ 本理论」——回指 `INTERACTION.md` 的原子壳（§3）、跨槽关系（§9）与受控组合候选（§8.5）。候选 ≠ 已入库 ≠ 已接线。

---

## 1. Master-Detail 主从页

**特点**
- 双栏（或三栏）同屏：主区常是列表/树，从区是选中项的详情或子表。
- 主从共享同一数据上下文，从区随主区选择实时刷新，无需整页跳转。
- 既可只读审视（browse），也可在主区/从区就地编辑（editor 变体）。

**交互方式**
- 主区行选中 → 从区加载对应详情（`master-selection`）。
- 从区可展开子表、就地编辑、触发业务动作。
- 窄屏降级为「先列表后详情」的两级路由（Renderer 策略）。

**应用场景**
- 邮件（文件夹/会话列表 ↔ 邮件正文）、通讯录、订单 ↔ 订单行项、CRM 客户 ↔ 其活动流。
- 企业后台的客服台、双栏单据、配置对象 ↔ 其规则列表。

**典型出处**：Apple HIG（Mail）、Oracle Alta、SAP Fiori（List Report → Object Page 是主从的跨页变体）、Outlook。

**↔ 本理论**：`split-pane` ⊕ `list-page` ⊕ `detail-page` + `master-selection` → 受控候选 `master-detail-browse`（§8.5）。

---

## 2. List Report 列表报表（含 Search Results）

**特点**
- 顶部筛选/搜索区 + 可排序/分页/配置的表格 + 行级动作入口。
- 筛选维度是一等公民；常带结果计数徽标与已选筛选条件回显。
- 行可下钻到对象页（见 §3）。

**交互方式**
- 多源筛选共同作用于表格（`filter-linkage`）；状态切换可带计数徽标（`badge-count`）。
- 列配置、排序、分页、行内动作（查看/编辑/删除）。
- 关键词搜索 + 结果列表后再筛选（`Search Results` 视其为本模式的子集）。

**应用场景**
- 事务型后台：订单、发票、员工、库存等主数据的检索与入口。
- 任何「集合需要被反复检索与操作」的实体。

**典型出处**：SAP Fiori List Report、Oracle Alta（List/Table）、各类 admin 模板。

**↔ 本理论**：`list-page` ⊕ `filter-bar` + `filter-linkage`/`badge-count` → 受控候选 `filtered-list-page`（§8.5）；`Search Results` 等同该候选。

---

## 3. Object Page 对象页

**特点**
- 单业务对象的审视/编辑面：头部（标题、关键事实、主行动作）+ 分段（sections/tabs）+ 行项表（line items）+ 关联对象。
- 头部常含状态、关键指标；分段用于把宽字段集切片，降低认知负担。
- 行项表自身可带子表合计（`derived`）。

**交互方式**
- 锚点/页签导航各分段；分段可按条件显隐（`conditional-reveal`）。
- 行项编辑 → 自动重算合计/汇总（`derived`）。
- 主行动作（编辑、提交、业务动作）挂在头部。

**应用场景**
- 产品、客户、报价单、合同等单实体的完整审视与编辑。
- 主从编辑场景的「从区」形态（master-detail-editor）。

**典型出处**：SAP Fiori Object Page。

**↔ 本理论**：`detail-page` ⊕ `tabs` ⊕ `inline-edit` + `conditional-reveal`/`derived` → 受控候选 `tabbed-form` / `master-detail-editor`（§8.5）。

---

## 4. Form 表单页（创建 / 编辑 / 单例配置）

**特点**
- 在单宿主内集中收集/编辑字段并提交；字段可有分组（sections）。
- 校验与提交时机明确；可见性/必填可由其他字段派生。
- 单例配置页是「只有一份」的表单变体（全局参数）。

**交互方式**
- 行内校验、分组折叠、提交/取消导航。
- 跨字段联动：`conditional-required`（选企业→信用代码必填）、`cascading-select`（省→市→区）、`range-gating`（起始 ≤ 结束）、`default-value`（选客户→默认币种）。
- 禁用/只读可随状态变化（`enable/disable`、`read-only`）。

**应用场景**
- 创建与全量编辑；字段集中、需统一校验的收集面。
- 系统/租户级配置（Settings / Preferences）。

**典型出处**：NN/g 表单四原则（structure / transparency / clarity / support）；所有设计系统的 Form 模式。

**↔ 本理论**：原子壳 `form-page`（§3.1）；联动由 §9 关系承载。单例配置为 `form-page`(single) 变体。

---

## 5. Wizard 分步向导

**特点**
- 按预定顺序分步收集信息；后续步骤可依赖前序输入（分支）。
- 显式步骤指示（进度/编号），每步可独立校验。
- 与一次性长表单的区别在于「步骤间有依赖或分步校验收益」。

**交互方式**
- 下一步/上一步线性推进；分支步骤按前序输入出现/跳过。
- 每步字段 ⊆ 视图消费集；完成动作在末步或明确阶段提交。

**应用场景**
- 复杂安装/开通、入职引导、多实体级联创建（如 报价→行项）。
- 认知上必须拆步、或合规要求分步确认的流程。

**典型出处**：NN/g《Wizards: Definition and Design Recommendations》。

**↔ 本理论**：`wizard` ⊕ `form-page` → 受控候选 `wizard-form`（§8.5）。

---

## 6. Split View 分栏对照

**特点**
- 两栏并列、互不强制跳转；栏内各自独立。
- 比 Master-Detail 更通用：两栏不一定有主从语义，可能都是工作区。

**交互方式**
- 栏间可独立滚动/操作；可带主从选择（`master-selection`）。
- 栏宽可拖拽（Renderer 行为，非页壳语义）。

**应用场景**
- 代码编辑器（文件树 ↔ 编辑器）、设计工具（画布 ↔ 属性）、对比双栏。

**典型出处**：Apple HIG Split Views、多数桌面 IDE。

**↔ 本理论**：原子壳 `split-pane`（§3.2）；是否带主从由是否声明 `master-selection` 决定。

---

## 7. Lookup / Picker 选择器

**特点**
- 在叠加层中检索一项（或多项）并回写宿主字段。
- 自带筛选/搜索；选中即关闭并回填。

**交互方式**
- 弹窗内 `list-page` ⊕ `filter-bar`；筛选作用于候选集（`filter-linkage`）。
- 选中行 → 启用确认/回写（`selection-action`）。

**应用场景**
- 选择客户、产品、负责人、标签等引用型字段的赋值。

**典型出处**：SAP Fiori Value Help、各设计系统的 Picker/Selector。

**↔ 本理论**：`modal` ⊕ `filter-bar` + `filter-linkage`/`selection-action` → 受控候选 `lookup-picker`（§8.5）。

---

## 8. Batch 批量操作页

**特点**
- 列表多选后，集合级动作条出现（删/导出/改状态）。
- 动作可用性绑定「是否至少选中一项」与权限。

**交互方式**
- 行多选 → 启用批量工具条（`selection-action`）。
- 批量动作须对应 BIR 可表达的集合级/循环授权语义，禁止前端假装。

**应用场景**
- 后台批量改状态、批量删除、批量导出。

**典型出处**：各 admin 框架的 Bulk Action Bar。

**↔ 本理论**：`list-page` ⊕ `batch-bar` + `selection-action` → 受控候选 `batch-list-page`（§8.5）。

---

## 9. Dashboard / Overview 概览工作台（含 Analytical / Personalized）

**特点**
- 以卡片聚合 KPI、图表、列表、快捷入口；一屏总览。
- 可带视觉筛选与下钻；高级变体支持用户重排/增删卡片（个性化）。
- **分析内容（图表语义、聚合口径）属业务/分析投影，不在交互壳内**。

**交互方式**
- 筛选聚焦（`filter-linkage`）、细节按需（tooltip/下钻，`conditional-reveal`）、个性化重排。
- 派生值显隐与聚合（`derived`），但聚合口径归 Expression/RFC-0005。

**应用场景**
- 管理者总览、应用首页、监控台。

**典型出处**：Dashboard Design Patterns（个体/派生/聚合值、筛选聚焦、细节按需、层级/并行结构）、SAP Fiori Overview Page / Analytical List Page。

**↔ 本理论**：页面壳可复用，但分析内容归 BIR/业务投影或 Escape（§3.4 刻意排除）；不入受控组合层，标记为观察。

---

## 10. Feed / Activity 动态流 & Card Grid 卡片墙

**特点**
- Feed：时间序事件流，向下无限加载。
- Card Grid：网格化预览/入口，每张卡片自包含。

**交互方式**
- 滚动加载、点击卡片进入详情；基本无跨槽联动。

**应用场景**
- 活动流、通知、商品/内容目录。

**典型出处**：社交/内容产品；各设计系统的 Card/List 变体。

**↔ 本理论**：`list-page` 的时间序/卡片变体（原子壳），不另立 Name。

---

## 11. Hierarchical Drill-down 层级下钻

**特点**
- 树/层级结构 → 逐层深入明细；父子语义驱动导航。

**交互方式**
- 树节点选中 → 右侧/下一级加载明细（`master-selection`）。
- 面包屑回退层级。

**应用场景**
- 组织架构、文件系统、商品类目、地区下钻。

**典型出处**：Oracle Alta、文件管理器、BI 下钻。

**↔ 本理论**：`split-pane`/`tree` ⊕ `detail` + `master-selection` → 归入 `master-detail-browse` 或 ad-hoc。

---

## 12. Comparison 对比视图

**特点**
- 多对象/多页并列比较；强调同维度对照。

**交互方式**
- 并行多页（Dashboard Design Patterns 的 Parallel 结构）；选中对象并排。

**应用场景**
- 套餐/方案对比、版本 diff、候选对比。

**典型出处**：Dashboard Design Patterns（Structure: Parallel）、电商对比。

**↔ 本理论**：ad-hoc / Escape；非高频正交整页形态，不立受控 Name。

---

## 13. Detail-on-demand 按需明细

**特点**
- 平时精简，用户请求（hover/点击）后展开细节；不占常驻空间。

**交互方式**
- 触发 → 显示/隐藏目标（`conditional-reveal`）；属关系层效应，非独立页壳。

**应用场景**
- 表格单元格 tooltip、地图标注展开、摘要→全文。

**典型出处**：Dashboard Design Patterns（Interactions: Detail-on-demand）。

**↔ 本理论**：跨槽关系 `conditional-reveal`（§9），不进页面壳库。

---

## 14. Tab Bar / 底部导航（应用导航壳）

**特点**
- 应用级一级切换，常驻；切换的是「整个功能域」而非页内分段。

**交互方式**
- 点击 tab → 切换到另一顶级视图；与页内 `tabs`（分段）语义不同。

**应用场景**
- 移动端 App 一级导航（首页/搜索/我的）。

**典型出处**：Apple HIG Tab Bar、Material 底部导航。

**↔ 本理论**：属应用级导航壳，归 Renderer / 导航层；**不进页面交互库**（页内分段用原子壳 `tabs`）。

---

## 15. Create Dialog 弹窗建单（ad-hoc）

**特点**
- 在叠加层内完成短表单创建，关闭即回到上下文。

**交互方式**
- `modal` ⊕ `form-page`；提交后回写列表。

**应用场景**
- 快速建单、轻量录入。

**典型出处**：各设计系统的 Modal Form。

**↔ 本理论**：ad-hoc `A ⊕ B`，**不立名**（§3.3 `drawer-edit` 同理由）；组合名不入原子层。

---

## 调研来源索引

| 来源 | 贡献的模式家族 | 备注 |
|------|----------------|------|
| **Oracle Alta UI Patterns · Page Types** | Master-Detail、List/Table、Form、Split、Dashboard | 企业级页面类型清单，偏结构壳 |
| **SAP Fiori elements · Floorplans** | List Report（#2）、Object Page（#3）、Analytical List Page、Overview Page（#9） | 事务型应用标杆，主从/对象页范式成熟 |
| **Apple HIG** | Split Views（#6）、Master-Detail（#1）、Tab Bar（#14）、导航容器 | 移动/桌面导航与双栏范式 |
| **Dashboard Design Patterns** | 组件（个体/派生/聚合值、筛选聚焦、细节按需）+ 组合（屏幕空间、结构、布局、颜色）；覆盖 #9/#11/#12/#13 | 最系统的「仪表板模式」目录 |
| **Nielsen Norman Group** | 表单四原则（#4）、向导定义（#5）、搜索/导航研究 | 以可用性与认知负荷为判据 |

**使用约定**
- 本语料仅供选型与受控层评估；是否升格为 `INTERACTION.md` §8.5 受控组合 Name，须过 §8.4 准入判据（高频、可由原子壳+关系完全表达、正交、有稳定默认参数）。
- 分析/图表语义（§9 #15–17）与导航壳（§14）按纪律排除于页面交互库之外；其**壳**可复用，内容归 BIR/业务投影或 Escape。
- 所有条目候选 ≠ 已入库 ≠ 已接线；当前 schema 与 Expand Pass 尚未支持，标记设计态。
