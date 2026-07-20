# ShopeX OMS（ONEX OMS）语料清点

- **样本定位**：商派开源的企业级**全渠道订单管理系统**（PHP，Apache-2.0）。侧重自营/多平台订单统一履约：接单、审单、分仓分物流、多仓库存、仓储出入库、售后四型（及扩展）。代表国内「OMS 中台」形态——交易前台可在淘宝/京东/私域，本系统持履约意图与库存口径。
- **考察范围**：订单生命周期、库存多桶、商品（基础物料 vs 销售物料）、仓配调度、售后、权限与审计、WMS/平台集成边界。证据以官方 README 与公开文档为主（非逐文件源码审计）；机制描述按产品能力清点，实现细节不入库。
- **主要证据**：[ShopeX/OMS README](https://github.com/shopex/oms)、[文档中心 / 开发者指南](https://doc.shopex.cn/oms/100.rule/1.code.html)、[部署指南](https://doc.shopex.cn/oms/200.install-deploy/deployment-guide.html)。业界同构旁证（非本样本编号）：[OMS 履约流程梳理](https://www.woshipm.com/pd/6056157.html)（预分仓/拆单/促销分摊）。

引用前缀：`SX-xx`。

## 1. 结构层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SX-01 | 全渠道订单汇聚：私域 + 淘宝/京东/拼多多/抖音等平台单进入统一订单模型 | Gap / Escape | 集成契约 + 主数据映射（非业务 Pattern） | 「多前端一 OMS」是集成拓扑；订单实体本身仍是 Kernel Entity |
| SX-02 | 多仓库 / 多门店统一库存与调拨 | Pattern | multi-company（仓/店维度）+ ledger 切片 | 与 MD-04、SA-05、EP-13 Site 同构 |
| SX-03 | 商品档案二分：**基础物料**（仓作业最小单位，含赠品等）vs **销售物料**（前端可售、由基础物料组成） | Pattern / Kernel | master-detail（销售→基础）；物料角色 | 与 MD-07 Inventory Kit、制造 BOM 弱同形；「可售投影 vs 履约物料」是电商主数据关键切割 |
| SX-04 | 订单头行；发货单/出入库单头行 | Pattern | master-detail | 与 MD-06、SA-04、OD-06 同构 |
| SX-05 | 销售物料由基础物料组成（组套/组合发货） | Pattern | master-detail 扩展 | 见 SX-03；履约按基础物料拣货 |
| SX-06 | 组织架构多级 | Pattern | tree + org-scope | 与权限继承联动（SX-30） |

## 2. 库存（ledger 加压——OMS 核心证据）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SX-10 | 库存状态分桶：**实际、可用、锁定/预占、在途、次品**；销售/退仓/调拨共用口径 | Pattern | ledger（桶集合扩展） | 与 OD-ST/EN-ST **强同构**；次品桶是退货质检后的显式扩展，应进 canonical buckets 讨论 |
| SX-11 | 下单/审单环节锁定或预占，防止超卖；规则引擎参与分配计算 | Pattern + Escape | ledger `reserve`；分配算法 → Declared Service / Expression | 与 MD-11、SA-10 同构；「智能」部分勿黑盒入库 |
| SX-12 | 行上金额、优惠分摊、成本进入订单财务视角 | Pattern + Expression | snapshot（成交口径）；Σ/分摊 → Expression | 拆单时促销按金额比例分摊——业界同构旁证，见履约文；本样本 README 强调订单财务 |
| SX-13 | 库存上下限预警、缺货提醒 | Pattern | notification + 阈值（近 G4 / sla 邻域） | 与 IN-14、OD-26 同形 |
| SX-14 | 多平台库存同步与回写 | Escape | Declared Service / 集成 | 最终一致与冲突策略在集成层 |
| SX-15 | 采购入库、销售出库、调拨、盘点 | Pattern | ledger 硬事件（receive/issue/transfer/adjust） | 与 OD-ST 事件目录对齐 |

## 3. 流程层（履约 / 拆单 / 售后）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SX-20 | 订单全生命周期：创建 → 审核 → 调度 → 发货 → 售后 | Pattern | lifecycle | 节点比纯交易引擎更密（含审单/调度） |
| SX-21 | 平台/私域订单进入 OMS 后派生履约与仓储单据并保留溯源 | Pattern | document-flow | 与 MD-21、SA-21、DL-03 同形 |
| SX-22 | 智能调度：自动分配仓库、匹配物流；异常单（缺货等）识别 | Pattern / Escape | fulfillment-routing（候选）；异常分支 → lifecycle / Escape | 策略可参数化部分进 Pattern，寻优算法外置 |
| SX-23 | 拆单需求（按仓/品类/物流条件等）隐含于多仓调度与批量发货 | Pattern | order-split（候选） | README 未单列「拆单规则引擎」，但多仓发货 + 业界 OMS 定论级机制；**入库前建议对照源码或产品文档补强编号证据** |
| SX-24 | 售后类型封闭词汇：**仅退款、退货退款、换货、补发**；扩展维修/服务单/赔付单 | Pattern | lifecycle + document-flow | **OMS 独有高密度证据**；换货=换入+换出，可校验「换入完成后再换出」——组合不变量好样本 |
| SX-25 | 退货入库：按良/不良质检分别入**正品/次品**库存，更新在途/可用，再触发退款或二次销售 | Pattern | ledger 事件（质检分流）+ document-flow | 与 SA-23「人工审后再回库」同问题域；桶语义更明确 |
| SX-26 | 补发：不退货，生成新正向履约订单 | Pattern | document-flow（派生新单） | |
| SX-27 | 批量审核 / 批量发货 / 批量打印 | Pattern | crud 批量动作 + rbac 动作词汇 | 动作进权限矩阵（近 PD-34） |
| SX-28 | 与 WMS（如奇门）、快递面单、开票、POS 对接 | Escape | Declared Service | OMS 持意图、WMS 持物理——composable 边界实证 |

## 4. 权限与分析

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SX-30 | 多角色、细粒度权限 + 组织权限继承 | Pattern | rbac + org-scope + tree | 与 OD/WD 权限族同构 |
| SX-31 | 操作日志完整审计 | Pattern | audit-log | 定论级 |
| SX-32 | 订单收入/成本/利润、物流费用、财务报表 | Pattern | report / dashboard | 须继承数据权限（PD-35 精神） |

## 5. 小结（供 inventory 汇总）

- **归类计数（约）**：Kernel 1 / Pattern 20 / Expression 1 / Escape 4 / Gap 1。
- **最有价值的正面证据**：SX-10（五桶库存含次品）、SX-24/25（售后类型 + 质检分流）、SX-03（基础物料 vs 销售物料）、SX-28（OMS↔WMS 边界）。
- **证据局限**：拆单规则、促销行分摊等在 README 为能力级描述；`order-split` 正交性证明建议后续补产品文档或源码路径后再升「定论级」。
- **对收敛命题**：国内 OMS **没有**推翻 POEA 六族；加压点与 Medusa/Saleor 一致并补齐履约中台侧——`ledger` 桶扩展、`order-split`、售后封闭词汇、`fulfillment-routing`。
- **与交易引擎对照**：Medusa/Saleor 证明前台 Channel/Checkout/预占；本样本证明审单后仓配与逆向闭环。完整自营链路需两者组合理解。
