# Infor CloudSuite / Epicor Kinetic 语料清点

- **样本定位**：两个商业**制造业 ERP**，作为一对样本合并清点（域高度重叠：离散制造的订单-生产-库存-财务闭环），第三个域外方向（MES 相邻的制造域）。互补价值：Infor CloudSuite Industrial（CSI）构建在 **Mongoose 元数据平台**上——「厂商自己也用同一套元模型建应用」的又一实例（对照 Salesforce/Frappe）；Epicor Kinetic 则是**传统代码架构 + 后补扩展层**的样本——BPM 目录（directive）、UD 字段、BAQ 都是在固定业务对象层上追加的扩展机制，暴露「扩展层不是原生元模型」的代价。前缀：Infor 记 `IN-xx`，Epicor 记 `EP-xx`。
- **考察范围**：Mongoose 元模型（IDO、UET、事件系统、design mode）、ION（BOD 消息、Workflow、Event Management）；Epicor 的 UD 字段与数据模型再生成、BPM Method/Data Directive、BAQ、菜单/字段安全、多公司多站点。
- **主要证据**：[CSI Guide to Technology](https://docs.infor.com/csi/9.01.x/en-us/useradminlist/csi_guide_to_technology90100_50536.pdf)、[Mongoose 扩展性](https://www.visualsouth.com/blog/mongoose-extensibility)、[UET 用户字段](https://docs.infor.com/ism/2025.x/en-us/ismolh/mgsdug_mg/lsm1454147727370.html)、[ION Development Guide](https://docs.infor.com/inforos/latest/en-us/useradminlib_cloud/ioncedg_cloud_osm/cover.html)、[ION BOD 动词](https://docs.infor.com/inforosltr/2024.x/en-us/useradminlib_onpremises/iondeskopug/aqh1703772007990.html)、[Epicor UD 字段与 BPM](https://www.epiusers.help/t/updating-user-defined-fields-through-bpm-method-directive/62994)、[BAQ Designer 指南](https://www.scribd.com/document/780186745/Kinetic-BAQDesignerUserGuide-2024-1)、[BAQ 产品页](https://prod.epicor.com/en/products/enterprise-resource-planning-erp/epicor-kinetic/tools-and-technology/business-activity-queries/)。

## 1. Infor CloudSuite（Mongoose + ION）

### 1.1 结构层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| IN-01 | Mongoose 元数据驱动：基础应用与客户扩展用同一套元模型工具构建，扩展存独立元数据层、升级自动前移 | Kernel | Entity 元模型 | 第八个存在性证明；「厂商 dogfood 自己的元模型」与 Frappe/Salesforce 收敛——元模型表达力足以承载完整 ERP 的又一商业验证 |
| IN-02 | IDO（Intelligent Data Object）：业务对象层封装表/校验/方法，UI 与集成都经 IDO 而非直接触表 | Kernel | Entity + 行为挂点 | 「实体定义携带行为挂点」与 EN-01 DocType 同型 |
| IN-03 | UET（User Extended Table）/ 用户自定义字段（Uf 前缀）：运行时给表加字段，可配 default/组/用户三级适用域 | Gap | 运行时自定义字段（G1） | 第七个样本；新参数维度：**扩展的适用域分级**（站点默认/组/个人）——G1 裁决需考虑扩展的可见性范围 |
| IN-04 | 扩展字段「随对象流动」：给 Item 表加的字段自动跟随物料穿过后续单据与画面，无需手工传播 | Gap | G1 派生需求 | 扩展字段与 document-flow 的交互：字段沿单据链传播是制造域的真实期望，G1 裁决的新输入 |

### 1.2 交互与流程

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| IN-10 | Design Mode 分级授权：同一环境内从个人化（挪字段）到全量开发（新画面新逻辑）按权限分档 | Pattern | rbac（配置权限维度） | 「谁能改模型」本身是权限问题——BM 语境下对应仓库写权限，属组织流程而非语言，但佐证「个性化 vs 开发」需要边界 |
| IN-11 | 应用事件系统：画面/数据事件上挂 event handler（无代码配置动作序列），标记为扩展、升级自动迁移 | Gap | G2 声明式副作用动作 | 第七个「触发-条件-动作」样本 |
| IN-12 | ION BOD 消息：应用间以标准化名词+动词（Sync/Process/Get/Update + Acknowledge/Show/Confirm）文档通信，数据属主应答制 | Escape | Declared Service（集成形态） | 「领域事件 + 属主应答 + 失败回执（ConfirmBOD 可重投）」给 Capability Registry 的异步失败语义提供成熟参照（与 EN-24、SF-34 互证） |
| IN-13 | ION Workflow：图形化流程（用户任务/通知/决策/并行/**循环回退**），与 Data Flow（纯文档路由，无用户）显式区分 | Gap→Pattern 边界 | G2 / workflow | 平台自己把「面向人的流程」与「面向数据的路由」分成两个模型——编排语义二分的又一佐证；含 loop backs，再次踩中可分析性红线（对照 SF-32、SN-31） |
| IN-14 | ION Event Management：业务规则监控（库存低于阈值、发运延迟、合同到期）→ 告警推送 | Pattern | notification + 时间触发（G4） | 「阈值监控告警」形态与 OD-26、PD-25 收敛，G4 第四证 |

## 2. Epicor Kinetic

### 2.1 结构与扩展层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| EP-01 | UD 字段（_c 后缀）落在配对 _UD 表，需**再生成数据模型**方可用；BO 契约固定，Method Directive 的 tt 表不随之再生，UD 字段只能经 `UDField<T>()`/索引器字符串访问 | Gap + 反面教训 | 运行时自定义字段（G1） | 第八个样本，且是**扩展层非原生**的代价样本：同一 UD 字段在 Data Directive 可见、在 Method Directive 要字符串寻址、忘了再生成则不可见——扩展字段的类型安全在扩展链路上层层丢失。G1 若走编译期路线，此教训是「重编译换类型安全」的正面论据 |
| EP-02 | 业务对象（BO）方法目录：每个 BO 暴露固定方法集（Update/GetNew/ReopenOrder…），全部客户端与集成共用此单一入口 | Kernel | 行为挂点（方法词汇） | 「实体的动作词汇可枚举」再证（对照 EN-30 动作清单）；BPM 能按方法挂 directive 正因方法集封闭 |
| EP-03 | BAQ：无代码查询设计器（连表/条件/计算字段/子查询链），供仪表盘、报表、下拉源复用 | Pattern + Expression | dashboard/report + 查询表达式 | report Pattern 第七证；「查询定义作为一等可复用工件」是 BM 尚未覆盖的声明面（BIR 无 query/view 概念）——观察项 |
| EP-04 | BAQ 权限盲区：能建 BAQ ≈ 能读全库，除非铺满字段安全；从业共识是 BAQ 开发只给最高信任级 | 反面教训 | report × 权限交互 | PD-35「报表必须继承数据权限」的反面印证：查询工具绕过对象层权限的真实事故面——BM 的 report 投影必须复用同一权限模型，不能留旁路 |

### 2.2 流程与自动化

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| EP-10 | BPM Method Directive：挂 BO 方法的 pre/base/post 处理，条件用可视化 widget 或 C# | Escape + Gap | G2 | 第八个「触发-条件-动作」样本；挂点按「方法」而非「数据事件」组织，与 SN-30（数据挂点）对照——G2 的挂点轴需要「方法/数据」两形态 |
| EP-11 | BPM Data Directive：挂表级数据变更，In-Transaction（事务内，可改数据）与 Standard（事务后异步）二分 | Escape + Gap | G2 事务语义 | 与 EN-24 sync/async 二分精确同构（第二证）：「事务内可改写、事务后只旁路」是 G2 动作机制事务语义的定论级参照 |
| EP-12 | 同一逻辑在 Method 与 Data Directive 间来回搬（UD 字段在 Method 链路丢失 → 社区共识改用 In-Trans Data Directive） | 反面教训 | G2 | 挂点语义不统一时用户以试错定位挂点——副作用机制若有多种挂点，其可见性/能力差异必须显式成文 |
| EP-13 | 多公司/多站点：Company × Site 两级，BAQ 显式区分 All Companies（定义可见性）与 Cross-Company（数据跨界，且仍受用户公司权限约束） | Pattern | multi-company（两级变体） | multi-company 第五证（定论级）；新形态：**制造域需要 Company 之下再分 Site**（库存/产线按站点），org-scope 维度可能多于一层；「定义共享」与「数据跨界」分两个开关是干净的设计 |
| EP-14 | 菜单/进程安全（security code 挂菜单项）+ 字段级安全 | Pattern | rbac + field-security | 第七证；「按菜单/进程授权」是 rbac 的 UI 面变体 |

## 3. 小结（供 inventory 汇总）

- **归类计数**：Infor：Kernel 2 / Pattern 2 / Escape 1 / Gap 4；Epicor：Kernel 1 / Pattern 3 / Escape 2 / Gap 2；反面教训合计 3 条。
- **制造域检验结果**：域核心对象（工单、BOM、产线排程）虽是新领域词汇，但其**机制**仍落入既有 Pattern（lifecycle/master-detail/multi-company/notification/report）——收敛命题在制造域继续成立；新增观察项仅「查询/视图作为一等声明工件」（EP-03）。
- **对比价值最大的一对教训**：同为运行时扩展，Mongoose（原生元模型层，扩展升级自动前移、字段随对象流动）与 Epicor（固定 BO 层 + 后补 UD 机制，类型安全沿扩展链路丢失）的体验差——**扩展机制是否原生于元模型**是 G1 裁决的核心变量，两个样本正好各占一端。
- **G2 证据再加固**：IN-11、EP-10/11 把「触发-条件-动作」样本推到八个；EP-11 与 EN-24 的 sync/async 事务二分互证使 G2 的事务语义有了定论级参照。
