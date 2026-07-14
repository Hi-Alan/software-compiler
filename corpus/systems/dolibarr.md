# Dolibarr 语料清点

- **样本定位**：代码驱动的开源 ERP+CRM（PHP，[dolibarr.org](https://www.dolibarr.org/)，2026 年当前版本 v23，v24 冻结中）。与 Odoo 相反，**没有元模型层**：每个业务对象是一个手写 PHP 类 + 一组手写 SQL 表（`llx_` 前缀），业务规则散落在类方法、triggers 与页面代码里。它的价值是作为反面参照：同样的业务语义在无元模型系统里的存在形态与代价。
- **考察范围**：Third parties（llx_societe / llx_socpeople）、商业单据链（proposal → order → invoice）、权限系统（llx_rights_def）、multicompany entity、triggers 与 Module Builder。
- **主要证据**：[llx_societe.sql](https://github.com/Dolibarr/dolibarr/blob/d618a524/htdocs/install/mysql/tables/llx_societe.sql)、[llx_commande.sql](https://github.com/Dolibarr/dolibarr/blob/d618a524/htdocs/install/mysql/tables/llx_commande.sql)、[llx_facture.key.sql](https://github.com/Dolibarr/dolibarr/blob/d618a524/htdocs/install/mysql/tables/llx_facture.key.sql)、[Permission System（DeepWiki）](https://deepwiki.com/Dolibarr/dolibarr/9.5-permission-system)、[官网功能清单](https://www.dolibarr.org/)。

## 1. 结构层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| DL-01 | `llx_societe`（Third party）单表多角色：code_client 与 code_fournisseur 并存，一个第三方可同时是客户与供应商 | Gap | 实体多角色 | 与 OD-04 完全同构，两个独立演化的系统收敛到同一做法——「多角色实体」应认真考虑进规范 |
| DL-02 | 第三方 ↔ 联系人（llx_socpeople）一对多；联系人可再挂到单据上充当不同角色（收单人/跟进人，llx_element_contact） | 拆两条 | 一对多 → Kernel Relation；「带角色的关联」→ Gap | 关联本身带类型/角色（billing contact vs shipping contact）超出当前 reference 语义 |
| DL-03 | 商业单据链：proposal → order → invoice 逐级派生，fk_facture_source、llx_element_element 记录溯源 | Pattern | 单据转换（候选新 Pattern，暂名 document-flow） | 「从 A 单据生成 B 单据并保留链路」是 ERP 高频模式，POEA 未收录；Odoo 同有（SO→发票）|
| DL-04 | 订单/发票头行结构：llx_commande + llx_commandedet | Pattern | master-detail | 与 OD-06 同构 |
| DL-05 | 单据行快照：行上冗余存单价、税率、折扣，商品改价不影响历史单据 | Pattern | snapshot | POEA 数据族已收录；无元模型系统里靠「复制字段」手工实现，字段级为什么复制、哪些要复制全在开发者脑中——正是 BOSE 批评的知识散失 |
| DL-06 | 大量 `fk_*` 字典外键：fk_cond_reglement（付款条件）、fk_mode_reglement（付款方式）、fk_shipping_method 等，指向 `llx_c_*` 字典表 | Pattern | lookup | 与 OD-07 同构；字典表数量极多（国家、省份、币种、单位……），说明 lookup 是基础设施级 Pattern |
| DL-07 | 多币种字段组：multicurrency_code / _tx / _total_ht / _tva / _ttc 五字段一组在每张单据表重复 | Gap | 复合字段类型（Money/Multicurrency） | 无类型系统导致同一语义组合在几十张表复制粘贴。BM 的 Kernel 若有复合类型（金额=数值+币种+汇率时点），一个声明即可 |
| DL-08 | total_ht / total_tva / total_ttc 头表汇总字段，由行重算 | Expression | 聚合计算字段 | 与 OD-09a 同构；Dolibarr 靠 `update_price()` 手工调用重算，漏调即数据不一致——Expression 层自动维护派生值的价值证明 |
| DL-09 | ref 单号 + entity 复合唯一约束（uk_facture_ref） | Kernel | 唯一性约束（复合、可含租户维度） | 唯一约束需支持多字段与租户作用域 |
| DL-10 | extrafields 机制：每张主表配 `llx_*_extrafields` 影子表，管理员运行时加字段 | Gap | 运行时自定义字段 | 与 PD-10 同构。「编译期模型 + 运行时扩展字段」如何共存是 BM 必须回答的问题（Salesforce/Pipedrive 全是运行时字段）|
| DL-11 | note_private / note_public、import_key、extraparams(json) 等杂项字段在所有单据表重复出现 | Pattern | 可复用字段组（mixin 候选） | 「一组字段作为可复用单元挂到多个实体」——Odoo 用 mixin 继承（OD-13），BM 可用 Pattern 注入字段实现 |

## 2. 流程层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| DL-20 | 单据状态：draft(0) → validated(1) → closed/processed(2)，整型编码，变迁逻辑写在类方法（`valid()`、`cloture()`） | Pattern | lifecycle | 与 OD-20 同构；但状态语义全靠注释与惯例（statut 字段 tinyint），是「状态机未形式化」的反面标本 |
| DL-21 | 验证动作产生编号：draft 阶段 ref 为 (PROV...)，validate 时按编号掩码（如 FA{yy}{mm}-{0000}）分配正式号 | Pattern | 编号器 ×lifecycle 交互 | 与 OD-27 同构，且揭示编号器与状态机的交互规则：编号在特定变迁上触发 |
| DL-22 | triggers 机制：业务事件（ORDER_VALIDATE、BILL_PAYED…）广播，模块注册 run_trigger 挂钩 | Escape | 命名扩展点 | Dolibarr 的扩展主通道。BM 的 Escape 层「命名扩展点」可直接对标：事件名清单是编译器生成的，钩子实现是用户的 |
| DL-23 | 自动化跨单据联动：发票验证时自动建供应商发票（多实体互操作模块）、订单验证改变源报价单状态 | Gap | 声明式副作用动作 | 与 OD-25 动作部分同构 |
| DL-24 | agenda 自动动作记录：单据事件自动写入事件日志（llx_actioncomm） | Pattern | audit-log | POEA 协作族已收录 |
| DL-25 | 审批：vendor order 两级审批（金额阈值 + 二级批准人）；客户订单验证权与创建权可分离（advanced perms） | Pattern | approval | 与 OD-24 同构；Dolibarr 只对采购单内建审批，客户单需靠权限拆分模拟——说明 approval 作为通用 Pattern 的价值 |

## 3. 权限层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| DL-30 | 权限三级结构：module → perms → subperms（如 facture/creer、facture/valider），定义存 llx_rights_def，用户/组授权取并集（最宽松） | Pattern | rbac | 与 OD-30 同构但粒度是「动作」而非 CRUD 四位；提示 rbac Pattern 的操作清单应可扩展（validate、export 等动作级权限）|
| DL-31 | 高级权限开关（MAIN_USE_ADVANCED_PERMS）：创建与验证分离等更细动作 | Pattern | rbac 参数 | 动作级权限与 lifecycle 变迁绑定（谁能触发 validate 变迁）——权限族与流程族的交互点 |
| DL-32 | `subperms` 里的 own/all 区分：读自己的 vs 读全部 | Pattern | ownership | 与 OD-31 同构；Dolibarr 将 ownership 硬编码进权限枚举而非谓词，扩展性差——支持「谓词参数化 ownership」的反面证据 |
| DL-33 | 销售代表绑定：llx_societe_commerciaux 多对多，客户可有多个负责销售 | Pattern | assignment + ownership（多所有者变体） | ownership 的 owner 可以是多人，Pattern 参数需覆盖 |
| DL-34 | entity 多公司字段：几乎每表带 entity 列，0=全局共享；用户/组/权限均按 entity 隔离 | Pattern | multi-company | 与 OD-34 同构；「字典数据 entity=0 全局共享」是多租户 Pattern 的重要参数形态 |
| DL-35 | 外部用户（客户门户）与内部用户同表、按类型限权 | Pattern | ownership（identity=external） | 与 OD-35 同构 |

## 4. 无元模型的代价（反面观察，供论证引用）

这些不是逐条语料，而是 Dolibarr 作为反面参照给 BM-SPEC 论证提供的证据：

1. **知识不可查询**：Odoo 可以问「res.partner 有哪些字段、谁引用它」（ir.model 元数据）；Dolibarr 只能读 319 个 SQL 文件与 PHP 源码。业务知识存在，但只对读代码的人可见——BOSE「业务知识散落在实现里」的实体标本。
2. **一致性靠人力**：外键约束覆盖不全（[Issue #15483](https://github.com/Dolibarr/dolibarr/issues/15483)：llx_societe_commerciaux.fk_soc 无外键导致 12000 行脏数据）；汇总字段靠手工调用重算。BM 把约束与派生放进模型层后，这类缺陷在编译期消灭。
3. **同一语义无限复制**：多币种五字段组（DL-07）、note/import_key 杂项组（DL-11）在几十张表重复。没有 Pattern 层，复用只能靠复制粘贴。
4. **Module Builder 的启示**：Dolibarr 官方低代码工具从表单定义生成 PHP 类 + SQL——需求真实存在，但产物是一次性脚手架，改模型不能安全重生成。恰是 BCT「可重复编译 vs 一次性生成」批评的活例。

## 5. 小结（供 inventory 汇总）

- **归类计数**：Kernel 2 / Pattern 16 / Expression 1 / Escape 1 / Gap 5。
- **与 Odoo 的收敛点**：多角色实体、master-detail、lookup、lifecycle、approval、rbac、ownership、multi-company、编号器——两个独立系统的模式集合高度重叠，直接支持 POEA 收敛命题。
- **独有贡献**：单据转换链（DL-03）、编号器×lifecycle 交互（DL-21）、带角色的关联（DL-02）、动作级权限粒度（DL-30/31）。
