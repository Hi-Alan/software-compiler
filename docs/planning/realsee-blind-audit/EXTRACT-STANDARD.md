# 真实项目需求抽取标准（供 WorkBuddy 执行 · realsee → 平行项目）

> 配套：[PLAN.md](PLAN.md)（盲测主计划）· 版本锚：本仓 `47aa4ce` / realsee 实测 2026-10-20
> **产物用途**：抽取出的需求清单是**唯一输入**给本项目编译，生成一个与 realsee 功能等价的**平行项目**。
> 因此本标准的第一目标不是"写清楚"，而是**独立性**：清单必须在**没看过本编译器能表达什么**的前提下写成。

---

## 0. 平行项目的验收定义（先定终点再开工）

平行项目 ≠ 长得像 realsee。定义：**对本清单逐条 `assertion` 断言，生成项目通过率与 realsee 一致**。
所以每条需求点必须自带一个**可观测断言**（输入 → 预期结果 / 违反约束 → 预期被拒），否则不算抽到需求，只算抄了段代码。

- ✅ 「销售单在客户额度不足时不能被确认；确认后库存量减、生成一条额度占用记录」
- ⛔ 「`SaleOrderController@confirm` 调用 `OrderService::confirm()`」（实现细节，编译器不需要，且会诱导照抄）

---

## 1. 证据权威序（冲突时上位赢）

| 序 | 来源 | 用法 |
|---|---|---|
| 1 | `app/**` 代码、`database/migrations/**`、`routes/api.php` | **权威**，逐条 `文件:行` 引用 |
| 2 | `doc/*.d2`（`product-model.d2` / `tbl-define.d2`）、`doc/nestedset.md` | 结构交叉校验，与代码冲突时以代码为准并登记冲突 |
| 3 | `doc/需求.md`、`doc/需求说明`、`doc/订货流程.*` | **只作线索**，可能滞后或含未落地愿望；单独引用而无代码支撑 = 不合格条目 |

🔴 **禁读清单**（读了就污染独立性）：本仓 `spec/**`、`theory/**`、`patterns/registry/**`、`internal/**`、`docs/rfcs/**`、`templates/**`。
唯一例外：`docs/patterns/`… 也**不许读**。抽取阶段对本仓只有一件事可看：本标准和 §2 的 schema。

---

## 2. 记录 schema（`data/requirements.<batch>.jsonl`，一条一行）

| 字段 | 必填 | 说明 |
|---|---|---|
| `id` | ✓ | `REQ-<flow>-<NNN>`，flow ∈ `SO`销售 / `PO`采购 / `DL`发货 / `PT`伙伴与额度 / `PD`商品与规格 / `AU`自动编号 / `SEC`权限 |
| `flow` | ✓ | 同上业务流 |
| `kind` | ✓ | `entity` `field` `relation` `constraint` `rule` `action` `state` `permission` `presentation` |
| `source` | ✓ | `app/Models/SaleOrder.php:42`（可多条，逗号分） |
| `weight` | ✓ | 按 PLAN §3 权重表机械赋值，**不得自定** |
| `intent` | ✓ | 业务语言，一句，不含实现词与本仓术语 |
| `assertion` | ✓ | 可观测判据；无判据 ⇒ 该条降级为 `draft` 不进分母 |
| `oracle` | ✓ | 判据出处：代码行 / migration 约束 / d2 图；若为运行时行为，标 `needs-runtime` |
| `generality` | ✓ | `COMMON`（多数同类 ERP 都要）/ `LOCAL`（本项目特例）；`LOCAL` 必须附一句"为何别的项目不需要" |
| `status` | ✓ | `ok` \| `draft` \| `blocked`（代码本身读不懂/有歧义，写明歧义点） |

外加 `data/census.jsonl`：范围内每个模型/每个 Policy/每个 Request 一行，含 `requirement_count` 或 `na_reason`（见 §5）。

---

## 3. 什么进分母

**进**：改变业务结果的声明——字段及其类型/精度/可空、关系基数与删除行为、唯一性与索引约束、状态机及其迁移守卫、金额/数量计算规则、权限可见集、单据间派生（源单→目标单）、跨单据写入效应、附件与规格矩阵、多租户维度。

**不进（记 `kind: infra`，单列不计权重）**：Sanctum token 签发、Fortify 登录流程骨架、队列/缓存驱动、i18n 装载机制、路由分组中间件、composer 配置、`Controller` 基类 plumbing。
判据：**把它删掉，业务回答会不会变**？不会 ⇒ infra。

**冲突时**：同一规则在 realsee 里有两处不一致实现（常见于 Policy 与 FormRequest 各写一遍校验）⇒ 记 `status: blocked` 并列出两处行号，**不得自行择一**。这条很重要：本项目的已知死穴是"双真值"（28 条 CONF），抽取阶段就把源项目的双真值暴露出来，而不是替它抹平。

---

## 4. 词汇隔离（本标准的承重闸门）

`intent` / `assertion` 里**禁止出现**：

- 本仓 Pattern 名与 registry 键（`crud` `master-detail` `document_flow` `audit-log` `lifecycle.field_rules` `ownership` …）
- IR 层名与键（`BIR` `CapIR` `TargetIR` `data.projection` `presentation.x6` `usable_in` `caps{}` …）
- 诊断码与规范编号（`PRES-*` `KERN-*` `PAT-*` `RFC-00*` `L2-*` …）
- target 词汇（`api_prefix` `column_types` `cel_types` `key_cast` `buckets` …）
- 框架词法（`Eloquent` `BelongsTo` `FormRequest` `blade` `TDesign`——除非该框架行为本身就是要等价复现的业务后果）

**自检（交回前必须实跑，输出贴进 closeout）**：

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/realsee-blind-audit/data
grep -nE 'CapIR|BIR|presentation\.x6|document_flow|master-detail|audit-log|field_rules|usable_in|PRES-[0-9]|KERN-[0-9]|RFC-00|column_types|cel_types' requirements.*.jsonl
# 期望：零命中。命中即改条重跑。
```

*理由*：一旦用编译器词汇描述需求，需求就被语言驯化了——写不出来的那部分会被无意识地省略，盲测退化成自评，本计划的全部价值归零。

---

## 5. 完整性普查（防漏，不防错）

抽取前先做 census，**数字必须与代码实跑一致**（锚点，2026-10-20 实测）：
133 Models ｜ 123 migrations ｜ 30 Policies ｜ 117 `*Request.php` ｜ 75 Controllers ｜ `routes/api.php` 742 行 ｜ 44 Enum 文件。

规则：
1. 每批次先跑计数命令，与 `census.jsonl` 行数对齐；差 >0 ⇒ 批次不交。
2. 范围内每个模型必须有一行：有需求点数，或 `na_reason`（如「纯字典表，仅 5 个字段无规则」）。
3. 每个 Policy 方法、每个 Request 校验键、每个 Route 动作**逐条**登记，不许"等同类合并成一条"（合并会人为压低分母，虚高覆盖率）。
4. ⚠️ 追**生产 / 消费 / 门控**三点再下结论，不得止于按名字检索（本仓 R61 已因此误判过一次能力有无实现）。

---

## 6. 批次切分与入口法（控 token）

**入口法**：以 `routes/api.php` 为索引反查（ERP 的真实业务面就是路由表），从 Route → Controller → Request/Policy → Model/Migration 单向走。**禁止通读 `app/**`**（133 模型 53MB，通读必爆上下文且诱导抄实现）。

| 批次 | 范围 | 预估点数 | 备注 |
|---|---|---|---|
| `E1-AU` | AutoCodeRule/AutoCodeExpr + 单据号使用点 | ~40 | PLAN §4 硬覆盖 1 |
| `E1-PD` | Product/Category/Spec/Variant/SpecValuePrice | ~110 | 硬覆盖 2、3、5 |
| `E1-PT` | Partner/Tenant/PartnerBalance/TenantCredit + Policy | ~120 | 硬覆盖 4；注意 realsee `doc/` 明确区分 Partner≠Tenant、PartnerBalance≠TenantCredit，两个概念不得合并 |
| `E2-SO` | Quotation→SalesOrder→DeliveryOrder(Box/Sku)→Receipt(Detail) | ~180 | 硬覆盖 6、7、10 |
| `E2-PO` | PurchaseOrder 及入库 | ~120 | 与 SO 交叉校验 |
| `E2-SEC` | 30 Policy + Bouncer 用法 + 状态门禁 | ~100 | 硬覆盖 8、9 |

单批一会话，产出 ≤ 2 个文件，禁再派 subagent（防循环）。合计约 600–670 点，即分母量级。

---

## 7. 冻结与修订

- 批次交回经复核后即**冻结**。
- ⛔ 后续**为了让编译通过而改写需求描述**一律算作弊；确需更正（抽取本身错了）另开 `data/amendments.md` 一行：原 id、改了什么、错了的证据、谁批准。
- 冻结后新增的点只能来自 realsee 代码的新发现，不能来自编译器的失败信息。

---

## 8. 复核 gate（谁判合格）

| 检查 | 方法 | 不合格后果 |
|---|---|---|
| 词汇隔离 | §4 grep 零命中 | 整批退回 |
| 计数对齐 | §5 锚点 vs `census.jsonl` | 整批退回 |
| 判据可观测 | 抽 20 条，每条件问「不知道 realsee 实现的人能否据此写测试」 | 该批降级为 `draft` |
| 盲度复判 | 随机 10% 交另一会话独立重判（不给出第一批结果） | 分歧 >20% ⇒ 该批作废重抽 |
| 合并 | 各批 `requirements.*.jsonl` 拼成总表，跑一次 `jq`/脚本核对 id 唯一、kind 分布合理 | — |

---

## 9. 落点

只允许写这三处（PLAN §6 过程税上限）：
`docs/planning/realsee-blind-audit/data/requirements.<batch>.jsonl`
`docs/planning/realsee-blind-audit/data/census.<batch>.jsonl`
`docs/planning/realsee-blind-audit/wb-closeout.<batch>.md`（≤ 40 行：实跑证据 + 未完成项 + blocked 清单）

⛔ 不写 `docs/planning/integrate-sc-mini/reports/**`，⛔ 不写 `.workbuddy/memory/**`，⛔ 不碰本仓代码与模板（PLAN §2 红线 1）。

---

## 10. 修订（只追加，§0 至 §9 原文不改）

### 10.1 2026-11-24：首批 `E1-AU` 复核后的三项口径（owner 裁定）

**按 `kind` 取权重（六批统一）**

| `kind` | `weight` | 说明 |
|---|---|---|
| `entity` | 1 | 一个模型一条 |
| `field` | 1 | 一个字段一条；同一字段的校验键与列定义合并进这一条的 `source` |
| `relation` | 1 | 逐关系 |
| `constraint` | 1 | 逐约束 |
| `rule` | 2 | 从业务代码里抽出的行为规则，逐条 |
| `action` | 2 | 逐路由，**包括列表、详情、下拉等只读路由** |
| `state` | 2 | 逐状态 |
| `permission` | 2 | 逐方法 |
| `presentation` | 0 | 只登记，本轮不计 |
| `infra` | 0 | 只登记，判据见 §3 |

只读路由不是 infra。§3 的 infra 清单是闭集，不得类推。

**`blocked` 的定义收紧**

- 只在这种情况用 `blocked`：同一条规则在两处有实现，两处给出不同的业务结果。两处行号并列，不得择一。
- 下列情况不是 `blocked`，按代码的单一事实写成 `ok`：缺少约束（如没有唯一键）、缺少权限检查、没有调用方的死代码、校验了但不落库的字段。`assertion` 写代码实际表现出的结果。
- `blocked` 条目照常登记 `weight`，但**不进分母**。合并时单独统计它的条数与权重合计。
