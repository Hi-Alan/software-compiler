# realsee 域映射与 CapIR 存活审计（examples/led-erp）

> 追溯文档：`examples/led-erp/business.ir.yaml`（BIR）↔ `/Users/edo/Projects/realsee/`（真实 LED 灯饰 B2B 分销 ERP）
> ↔ pattern 渲染边界 ↔ `output/led-erp/ir/capability.ir.yaml`（CapIR 投影存活）。
>
> 口径：演示样例**镜像 realsee 业务域**，不是逐表还原。所有 realsee 侧证据标注来源文件
> （`app/Models/*.php` 的 `$fillable`、`database/migrations/*`、`app/Http/Controllers/*`）。
> 凡 BIR 无法 1:1 表达处，用「≈ 近似」标注并在 §7 列明原因。

## 1. BIR 实体 → realsee 映射总表

| BIR 实体 | realsee 侧来源（证据） | 关键字段映射 | 渲染 pattern | tier-B 挂载 | 渲染边界 |
| --- | --- | --- | --- | --- | --- |
| Partner 经销商 | `Models/Partner.php`（fillable：name/full_name/contacts/addr/telephone/website/parent_id…）；`Models/DistributorLevel.php`（distributor_id/level/serial/discount）；迁移 `2024_06_20_230834_create_partner_table.php` | name→Partner.name；code→人工编码（realsee 用 ulid，BIR 无 ulid 概念）；level→DistributorLevel.level（值集近似）；phone≈telephone；region≈addr 地域近似 | crud | crud-behaviors（soft_delete） | tier-B 不渲染 |
| Linkman 联系人 | `Models/PartnerLinkman.php`（fillable：partner_id/name/tel/gender/position…）；`Controller/PartnerLinkmanController.php` | name→name；phone≈tel；partner→partner_id | crud | field-security（phone/email 限 sales/general_manager 读取） | tier-B 不渲染 |
| ProductCategory 分类 | `Models/ProductCategory.php`（fillable：name/serial/parent_id/usage_scope/cover_image…） | name→name；sort_order≈serial；parent/children→parent_id 自引用；is_sentinel 为 lookup 哨兵（realsee 无，BIR 补） | crud + lookup | tree | tier-B 不渲染（parent reference 字段本身会被 schema 渲染为 FK 列） |
| Product 产品 | `Models/Product.php`（fillable：name/category_id/public_price/settlement_price…） | category→category_id；sku≈name/编码近似；name→name；price→public_price（integer 基准价近似，realsee 多规格×价格矩阵无法表达）；status 为 BIR 补（active/archived） | crud + validation | — | — |
| Lead 销售线索 | `Models/Lead.php`（fillable：company_name/phone/email/stage/…）；迁移 `2026_04_15_000001_create_lead_table.php` | company→company_name；partner→客户化关联（近似）；owner→BIR principal（realsee 以 User/tenant 归属近似）；state→stage（值集近似） | crud + lifecycle + ownership + rbac | — | — |
| Quotation 报价单 | `Models/Quotation.php`（fillable：order_id/name/distributor_id/customer_id/purchaser_id/supplier_id/…）；`Controller/QuotationController.php` | partner→distributor_id（主交易对手，其余 party 角色简化）；quote_no≈name/单号 string（sequence 未接线）；owner→principal；state 为 BIR 审批状态机 | crud + master-detail + lifecycle + ownership + rbac | approval + audit-log | tier-B 不渲染 |
| QuotationLine 报价明细 | quotation 明细（realsee 侧以单据行形式存在） | quotation→头 FK（strength master_detail）；product/qty/unit_price→行字段近似；line_total→computed `qty*unit_price`；seq→行序 | crud + master-detail | — | — |
| SalesOrder 销售订单 | `Models/SalesOrder.php`（fillable：order_id/purchaser_order_id/distributor_id/…）；明细行迁移证据：`add_field_to_c_order_detail.php`、`add_field_to_order_detail.php` | partner→distributor_id；source_quote→Quotation 关联（realsee order_id/purchaser_order_id 表达单据派生链，近似）；owner/state 同上 | crud + master-detail + lifecycle + ownership + rbac | audit-log + document-flow | tier-B 不渲染（验收中 source_quote 由人工串联落库） |
| OrderLine 订单明细 | `c_order_detail` / `order_detail`（迁移 add_field 证据） | 同 QuotationLine 行字段 | crud + master-detail | — | — |
| DeliveryOrder 发货单 | `Models/DeliveryOrder.php`（fillable：order_id/quantity/full_box_qty/packing_time…）；`DeliveryOrderBox/Sku.php`、迁移 `create_delivery…` 系 | order→order_id；partner≈收货方近似；state 为 BIR 发货状态机；Box/Sku 行级发货在 BIR 简化为单层（remark 承载备注） | crud + lifecycle + rbac(warehouse) | — | — |
| Receipt 收款单 | `Models/Receipt.php`、`ReceiptDetail.php`（迁移 `add_field_to_receipt*`、`add_remark_to_receipt`）；另 realsee 有 `DeliveryReceipt`（发货回单），BIR 合并入收款语义 | order→order_id；amount→明细合计（ReceiptDetail 简化）；method→enum（transfer/cash/card）；state 为 BIR 确认状态机 | crud + lifecycle + rbac(finance) | — | — |

## 2. 角色词汇

`User.role`：`sales` / `general_manager`（各头表 `read: all_within_tenant`，跨记录总览必需）、`warehouse`（发货域）、`finance`（收款域）；`none` 仅用于 403 负例。

## 3. 单据状态机（lifecycle，已渲染）

| 单据 | states / initial | transitions（action） |
| --- | --- | --- |
| Lead | new→contacting→qualified→won\|lost，init=new | contact / qualify / mark_won / mark_lost |
| Quotation | draft→pending_approval→sent→won\|lost，init=draft | submit / approve / mark_won / mark_lost |
| SalesOrder | draft→confirmed→cancelled，init=draft | confirm / cancel |
| DeliveryOrder | draft→delivering→delivered，init=draft | start_delivery / complete_delivery |
| Receipt | draft→confirmed，init=draft | confirm |

## 4. 渲染边界（三分类）

| 分类 | 判定 | pattern |
| --- | --- | --- |
| A. 已渲染 + 验收硬断言 | 生成 Laravel 代码实际生效，`php artisan test` 断言 | crud（5 动作 + `?search=`）、master-detail（FK 级联 + hasMany/belongsTo + 删头清行）、lifecycle（transition 端点 + 直改 state 422）、ownership（owner 自动落库 + 读隔离 + 403）、rbac（ROLE_GRANTS 角色门禁）、lookup（哨兵禁删/禁改名 422）、computed（cel-php 只读计算）、validation（422） |
| B. tier-B 仅 CapIR 投影 | 编译零诊断、投影经 merge 后存活于 `capability.ir.yaml`，但**生成端不渲染** | crud-behaviors、field-security、tree、approval、audit-log、document-flow |
| C. 表达局限 / 排除 | BIR 无法表达或 pattern 运行时未接线，用近似字段或排除声明 | 见 §7 |

## 5. tier-B CapIR 存活审计（S3 结果）

逐项试挂（先 validate 零错误 → compile 零诊断 → grep `capability.ir.yaml` 存活键），保留 6/6，无摘除。证据行号以 `output/led-erp/ir/capability.ir.yaml`（2026-09-03 编译产物）为准。

| 实体 | tier-B pattern | BIR 参数要点 | CapIR 存活键 | 证据行 | 运行时 | 备注 |
| --- | --- | --- | --- | --- | --- | --- |
| Partner | crud-behaviors | `delete_semantics: soft_delete` | entity `delete_semantics: soft_delete` | :65 | 不渲染（生成端仍硬删除） | Go 枚举为 `soft_delete`（registry 草案 `soft-delete` 与 Go 分歧，以 Go 为准） |
| Linkman | field-security | `fields[{phone,email}].readable_by=[sales,general_manager]` | entity `field_grants[].readable_by` | :125 | 不渲染 | 与 rbac 正交的字段轴 |
| ProductCategory | tree | `parent_field: parent` + `root_mode: forest` + `on_delete_children: restrict` | relation `children{self_tree,parent_field,delete_behavior}` | :194 | 不渲染；parent reference 字段本身因是 BIR reference 被 schema 渲染为 `product_category_id` 自引用 FK（nullable） | `sibling_order_field` 参数 Go 未接线（已知缺口），行序交 lookup.sort_field |
| Quotation | approval | `approver:{kind:role,role:general_manager}` + `freeze_on_submit: true` | caps `approval.candidate_roles` + update 端点 `guards[{expression: state != 'pending_approval'}]` | :430/:561 | 不渲染 | Go 为 freeze 风格；registry when/approver/steps 与 Go 分叉（以 Go/测试为准） |
| Quotation | audit-log | `events=[create,update,delete,state_change]` + `include_actions=[submit,approve]` | caps `audit_log{events,include_actions}` | :552 | 不渲染 | state_change ⇒ 宿主有 lifecycle（PAT-003）通过 |
| SalesOrder | audit-log | `events=…` + `include_actions=[confirm,cancel]` | caps `audit_log` | :783 | 不渲染 | 同上 |
| SalesOrder | document-flow | `from: Quotation` + `action: convert` + `preserve:[partner]` + `trace_field: source_quote` + `allow_rederive: once` + `source_gate:{kind:state,name:won}` | caps `document_flow{source_entity,to,derive_action,copy_refs,trace_ref_field,allow_rederive,source_gate}` | :792 | 不渲染（验收人工串联 source_quote） | BIR 键→CapIR 键重命名（from→source_entity 等）；registry 草案键（source_entity/derive_action/…）与 Go 参数键（from/action/preserve/trace_field/source_gate）分歧，以 Go 为准 |

审计结论：6 项 tier-B 全部保留，CapIR 存活，无 merge 白名单丢失；`diagnostics.json = []`。

## 6. 文档级交叉校验通过项（compile 隐式执行）

- KERN-011 双向成对：4 处修正后全部成对（Partner↔Linkman/Lead/Quotation/SalesOrder/DeliveryOrder/Receipt；Product↔ProductCategory 等；ProductCategory 自环 parent↔children）。
- document-flow：`from=Quotation` 存在（PAT-003 ✓）；`preserve=[partner]` 源可解析且宿主同名承接 ✓；`source_gate.won ∈ Quotation.lifecycle.states` ✓。
- audit-log `state_change` 宿主有 lifecycle ✓（Quotation/SalesOrder 均挂）。

## 7. 表达局限与排除（BIR 表达边界）

| realsee 侧事实 | BIR 处理 | 原因 |
| --- | --- | --- |
| 自动单号 / AutoCodeRule（AutoCodeExpr/Rule 模型） | string 字段 `quote_no`/`order_no` 用户输入 | `sequence` pattern 单值能力字段 merge 白名单债务，投影丢，未接线 |
| 多规格×价格矩阵（ProductSpec/ProductVariant/SpecGroup/SpecValuePrice…） | Product 单行 integer 基准价 | BIR 无 money/json/嵌套规格类型，字段类型受限 |
| 金额（价格/应收） | integer（元/分近似） | 无 money 标记 target |
| 多租户 tenant_id（Partner/Quotation/SalesOrder 等均含） | 不建模 | org-scope/multi-company/ledger 为 schema 侵入型分区维度，排除 |
| 媒体/附件（Media/cover_image array） | 排除 | attachment/media 为 proposal 未接线 |
| 发货 Box/Sku 行级（DeliveryOrderBox/Sku） | 简化为单层发货单 + remark | BIR 单层单据演示 |
| ReceiptDetail 收款明细行 | Receipt 单 amount 汇总 | 同上 |
| 审批运行时（approve/reject 门禁、步骤路由） | tier-B 仅 CapIR 投影 | approval 运行时执行属 Phase 2 SRA 轨道 |
| lifecycle `field_rules`、表达式守卫 | 不用于本样例 | 延后特性 |
| 线索/单据的客户多 party 角色（customer/distributor/purchaser/supplier/project） | partner 单交易对手近似 | BIR 单 reference 每目标实体限制 + 演示简化 |

## 8. 复现命令

```bash
go run ./cmd/scc validate examples/led-erp        # 零错误
go run ./cmd/scc compile examples/led-erp -o output/led-erp   # diagnostics.json=[]
# 后端验收 / 前端 sanity / go 回归，见 examples/led-erp/README.md「编译与验收」。
```

## 9. 证据修订记录

| 日期 | 修订 |
| --- | --- |
| 2026-09-03 | 初版：S1 映射 + S3 tier-B 试挂与 CapIR 存活审计成文（6/6 保留） |
