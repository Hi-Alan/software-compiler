# LED-ERP 双轨对照 — 能力面矩阵与权重预标（capability-matrix.md）

> 归属：`docs/examples/led-erp-full/` ｜ 阶段：M1-0 ｜ 依据：方案 v2 §3.3
> **本矩阵是 M1 的「能力覆盖度分母」与「能力缺失 vs 工程实践差异」的唯一仲裁依据。写任何一轨代码之前已冻结。**
> 跨轨唯一强制对齐项 = 本矩阵所列业务能力；不在矩阵上的差异一律记为「工程实践差异」，不计入缺陷。

---

## 1. 能力面矩阵（18 项）

| # | 能力 | 业务含义 | Track A（realsee 实测） | Track B 现状（实测） | M1 目标 | 归属 | 入 M1 分母 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| C1 | 多字段关键词搜索 | 列表按多个字段模糊搜 | `ModelList::$searchFields[]` | 单列 `search`（`list.php.jet` 仅一处 `where like`） | **多字段**：Partner.name/code/contact | tier-A (search) | ✅ |
| C2 | 字段过滤 | 列表按字段 eq/in/范围过滤 | `allowFilter[]` + 算子（20+） | **无** | eq / in 子集（status/category/partner 维度） | tier-A (search) | ✅ |
| C3 | 白名单排序 | 列表排序受白名单约束 | `allowOrderBy[]` | **固定** `orderByDesc('id')` | 白名单：name/created_at/updated_at/id | tier-A (search) | ✅ |
| C4 | 可指定分页 | 客户端指定 pageSize | `allowPageSize[]`（1..200） | **固定 20** | 支持 size 且受上限约束（≤100） | tier-A (search) | ✅ |
| C5 | 关联预加载 | 列表带出关联对象 | `allowWith[]` | **无** | 白名单 with（Partner→linkmen / Quotation→lines） | tier-A (search) | ✅ |
| C6 | 字段投影 | 响应只含指定列 | `defaultColumns`/`allowColumns` | **无** | **可选（低优先）**，M1 不启用，登记 M2 | M2 | ⛔ |
| C7 | 状态机 | 实体生命周期状态流转 | `lifecycle` pattern | 已有（`lifecycle`） | 持平：Quotation/SalesOrder/Partner 状态 + 合法转移约束 | tier-A (lifecycle) | ✅ |
| C8 | 主子表 | 头行结构（报价/订单） | `master-detail` pattern | 已有 | 持平：Quotation+Line / SalesOrder+Line | tier-A (master-detail) | ✅ |
| C9 | 计算字段 | 行小计/头合计自动算 | `computed` | 已有 | 持平：line_total = qty×unit_price；total = Σ lines | tier-A (computed) | ✅ |
| C10 | 输入校验 | 写操作字段校验 | `validation` pattern | 已有 | 持平：必填/唯一/数字边界（Server 端 Rules） | tier-A (validation) | ✅ |
| C11 | 字典/枚举 | 引用可选值（分类等） | `lookup` extension | 已有 | 持平：ProductCategory 作为 Product 的 lookup 引用源 | tier-A (lookup) | ✅ |
| C12 | 角色×动作授权 | 谁能对实体做什么 | Bouncer + `abilityNames` | 内联 `ROLE_GRANTS` 常量 | **生成 Policy 类**，语义等价（role×action 矩阵） | tier-A (rbac) | ✅ |
| C13 | 声明式业务条件授权 | 按记录状态/字段授权 | `abilityLogic` 20+ 算子 | **无** | Policy 内算子子集：eq/in（如仅草稿可删/仅审核者可审） | tier-A (rbac) | ✅ |
| C14 | 归属/Owner 过滤 | 记录属主维度 | `ownership` pattern | 内联 `scopeRead()` | 持平：记录 owner_id 落库 + 读范围过滤 | tier-A (ownership) | ✅ |
| C15 | 认证 | 登录/会话/登出 | Fortify + Sanctum(cookie) | **无** | Sanctum（token 模式，与独立前端自洽） | tier-A | ✅ |
| C16 | 统一错误/401 拦截 | 前端统一处理错误 | `BaseService.ts` axios 拦截器 | **无** | skeleton 补 axios 统一拦截 + 401 跳登录 | tier-A | ✅ |
| C17 | 前端状态管理/i18n | 会话态 + 多语言 | Pinia + vue-i18n | **无** | skeleton 补 Pinia（auth store）+ i18n（zh_CN/en） | tier-A | ✅ |
| C18 | 路由守卫 | 未登录/无权限拦截 | 三级 requiresAuth/Ability/Owner | **无** | skeleton 补 requiresAuth + 能力守卫 | tier-A | ✅ |

## 2. M2/M3 才处理（不在 M1 分母内，先登记防止分母漂移）

| 能力 | 对应 pattern | 状态 |
| --- | --- | --- |
| 软删 | crud-behaviors | M2 |
| 树形（产品分类多级） | tree / nestedset | M2（M1 的 ProductCategory 为**扁平字典**，无 parent_id） |
| 审计日志 | audit-log | M2 |
| 审批流 | approval | M2 |
| 单据流（订货→发货 derive） | document-flow | **M2 已渲染**（SalesOrder→DeliveryOrder ship_from_order；OTC DF-02） |
| 收款累加订货已收 | transition_hooks（窄槽） | **M2 Track A/B**（Receipt complete → received_cents；OTC RC-02） |
| 导入导出 | import-export | M3 |
| 附件 | attachment | M3 |
| 报表 | reporting | M3 |
| 自动单号 | sequence | M3（Track A 的 AutoCode 属 A-only，登记模型外扩展分子） |
| 数据范围/多租户 | multi-company（M3 已渲染）+ org-scope（未渲染） | **M3 Track B**：`multi-company` Lower + laravel-cap 分区 scope/inject（TN-01~04）；Track A 等价于 ModelList tenant 分支 + store 注入；**供货方 cross_partition / PO→SO 双视角仍 M3+** |
| 授信额度 | TenantCredit | A-only 隔离（Track A 手写，计分子） |

## 3. 决策记录（本矩阵的派生决策）

| 决策 | 值 | 理由 |
| --- | --- | --- |
| M1-ProductCategory | 扁平字典，无 parent_id | tree 属 tier-B/M2；避免 M1 泄漏 tier-B |
| M1-金额 | integer（分），保留 computed | BIR 0.3 禁止 money/decimal 上 computed（D11） |
| M1-列表协议 | Track A：POST+`@body`；Track B：REST GET+query | 各轨自洽（D9），跨轨格式差异为工程实践差异 |
| M1-认证 | Track B 用 Sanctum token | 独立前端工程自洽；与 Track A cookie 模式差异属工程实践差异 |
| M1-响应信封 | Track A：`{code,message,data,meta}`；Track B：Laravel Resource 标准信封 | 各轨自洽 |
| M1-computed 范围 | QuotationLine/SalesOrder 头行合计用 computed | tier-A 已支持 |

## 4. 业务规则权重预标（M1，8 实体）

> 预标纪律（VALIDATION.md §1/§3）：权重只看**业务正确性代价**，与实现难度无关；在看实现之前标完。
> w3 = 核心业务正确性（金额/状态/闭环，出错直接造成钱或业务错乱）；w2 = 常见数据完整性与协作约束；w1 = 体验/便利级。
> 后续实现若某规则无法由 Kernel/Pattern/Expression 表达，将迁移至 `out-of-model-registry.yaml`（分子），权重沿用此处预标值。

| ID | 业务规则 | 实体 | 权重 | 期望表达方式 | 对应能力 |
| --- | --- | --- | --- | --- | --- |
| BR-01 | 订单行小计 = 数量 × 单价 | QuotationLine/OrderLine | 3 | computed | C9 |
| BR-02 | 订单头合计 = Σ 行小计 | Quotation/SalesOrder | 3 | computed（聚合） | C9 |
| BR-03 | 行数量必须 > 0 | QuotationLine/OrderLine | 3 | validation（gt:0） | C10 |
| BR-04 | 行单价 ≥ 0（允许赠品行 0 价） | QuotationLine/OrderLine | 3 | validation（gte:0） | C10 |
| BR-05 | 报价状态机：草稿→已确认→已取消（合法转移集） | Quotation | 3 | lifecycle | C7 |
| BR-06 | 订单状态机：草稿→已审核（仅审核者）→已取消 | SalesOrder | 3 | lifecycle + rbac | C7+C12 |
| BR-07 | 订单至少含 1 行 | SalesOrder | 3 | validation（头行一致）或模型外 | C10/C8 |
| BR-08 | 仅草稿态报价可改/可删 | Quotation | 3 | rbac 业务条件（C13 算子） | C13 |
| BR-09 | Partner 编码唯一 | Partner | 2 | validation（unique） | C10 |
| BR-10 | 联系人必挂经销商 | Linkman | 2 | reference + validation | C8/C10 |
| BR-11 | 订单必挂经销商；经销商须为「合作」态 | SalesOrder | 2 | validation（exists + 条件） | C10 |
| BR-12 | 创建者归属：报价/订单记录创建人 | Quotation/SalesOrder | 2 | ownership | C14 |
| BR-13 | 销售仅可维护本人创建记录；经理可审全部 | Quotation/SalesOrder | 2 | ownership + rbac | C12+C14 |
| BR-14 | 经销商多字段搜索（编码/名称/联系人） | Partner | 2 | search（多字段） | C1 |
| BR-15 | 列表可按状态过滤 | Partner/Quotation/SalesOrder | 1 | filter eq | C2 |
| BR-16 | 列表白名单排序（名称/创建时间） | 全部主实体 | 1 | sort 白名单 | C3 |
| BR-17 | 客户编号可自动生成（无则手填） | Partner | 1 | 手填 + unique；AutoCode 属 A-only | C10 |
| BR-18 | 报价行单价默认取产品单价（可改） | QuotationLine | 2 | 前端默认值 + Server 校验 | C10 |

**合计权重分母（M1 预标）**：Σ = 3×8 + 2×8 + 1×3 = 24+16+3 = **43**（BR-05/06/07/08 中 w3 共 5 条 =15… 修正：BR-01..08 中 w3 共 8 条 = 24；BR-09..14 中 w2 共 6 条 = 12；BR-15/16/17 中 w1 共 3 条 + BR-18 w2 1 条 = 12+1+3。重算：w3×8=24，w2×(BR-09,10,11,12,13,18)=6×2=12，w1×(BR-15,16,17)=3×1=3 → **总分 39**）。以 39 为 M1 分母基线；分子在 M1-9 依 `out-of-model-registry.yaml` 核算。

## 5. 附注

- C6（字段投影）明确降为 M2；若 M1 期间 Track B 顺手实现，不得计入分母加分（分母已冻结）。
- 本矩阵任何修订须走「修订记录」：日期 / 修订人 / 理由 / 对分母的影响。
