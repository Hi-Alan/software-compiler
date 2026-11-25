# Realsee 盲测：表达能力 ↔ 生产可用性准入判定

> **计划代号**：`realsee-blind-audit` · 起于 HEAD `47aa4ce`（2026-10-20）
> **一句话**：拿一个真实 ERP 当输入，**全程禁止改编译器**，量化「这语言到底写不写得出来」，用数字回答「会不会因为表达力不足而失败」。
> **为什么现在做**：现有结论全部来自自评——26 份**自写** RFC 驱动的 `rfc-audit-2026-10-18`（`pass`=0、`not-expressive`=7、blocking 63）和 code→doc 的 `sc-mini-capability-audit-2026-10-19`。自评的缺口清单被**作者想象力**约束，是个闭集；不看真实项目，永远不知道清单外还有什么。

---

## 1. 与被否定的做法

| 备选 | 为何否掉 |
|---|---|
| 继续收 63 条 blocking | 收完仍是自封闭合，不产生外部有效性证据；且改文本级收口可把 verdict 刷绿 |
| 再补一份设计审计 | 仓库已有 4 份（10-13 genericity / 10-17 production / 10-18 rfc / 10-19 capability），再加一份只增加过程税 |
| 直接找客户试点 | 需外部配合与排期，且试点会**边做边改编译器**，改完就测不出语言上限 |

**本计划的唯一增量**：判据来自仓外真实代码，且**语言在测试期间冻结**。

---

## 2. 输入与被测物

**真实输入**：`/Users/edo/Projects/realsee`（LED B2B 分销 ERP，Laravel + Vue 3，owner 自有项目）。
实测规模（2026-10-20 量）：133 Models / 123 migrations / 30 Policies / 117 `*Request.php` / 75 Controllers / `routes/api.php` 742 行。
⚠️ 本仓 `examples/led-erp` 是它的**镜像 demo**，且当年**主动砍掉了 10 类真实特性**（见 [docs/examples/led-erp/realsee-mapping.md §7](file:///Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/examples/led-erp/realsee-mapping.md)）。**被砍掉的正是本轮的必测项**。

**被测物**：BIR + Presentation Spec + 28 个 Pattern registry + Laravel/Vue 模板。
**范围**：后端业务层（实体/关系/规则/动作）。呈现轨与 gin target **不在 wave 1**（gin 侧已知对 action/CEL 校验/分区/行级授权输出 `SCC_UNSUPPORTED`，10-17 审计 §:53）。

### 🔴 红线（破坏任何一条，本轮数据作废）

1. **禁止修改** `internal/**`、`patterns/registry/**`、`templates/**`、`spec/**`、`docs/rfcs/**`。
   唯一允许写入：`examples/realsee-blind/**`（手写的 BIR 输入）+ `docs/planning/realsee-blind-audit/data/**`（结果）。
   *理由*：允许改编译器，测的就是"我们的补洞速度"而不是"语言上限"，结论不可迁移。
2. **加权表在抽样前 freeze 并单独提交**（见 §3），提交后不得调整权重或改分桶口径。
3. **每条判定必须带证据**：`realsee 文件:行` + 编译器实测输出（`scc validate`/`compile` 的 `diagnostics.json` 片段 或 运行时断言结果）。禁止"应该能表达"。
4. 已知 `not-expressive` 的 7 个域（0006/0008/0009/0011/0012/0017/0019）**预登记为预期 U**，不计为"意外"；本轮的价值在于找出**自评没看见的** U/D。

---

## 3. 度量口径（ Bose §5 的落地）

分母 = **加权业务规则点数**，从 realsee 机械抽取，避免主观取舍：

| 来源 | 每点权重 | 抽样口径 |
|---|---|---|
| `*Request.php` 的 validation 键 | 1 | 逐键 |
| `Policy` 方法 | 2 | 逐方法（含 Bouncer 调用） |
| migration 结构约束（unique / index / FK / decimal 精度） | 1 | 逐约束 |
| 模型关系声明（hasMany/belongsTo/morphTo…） | 1 | 逐关系 |
| `routes/api.php` 动作 | 2 | 逐 Route:: 行 |
| lifecycle / 状态字段及其迁移 | 2 | 逐状态 |

每个点判入一桶（**D 与 U 的区别是本计划的核心分歧轴**）：

- **E 已表达且执行**——编译成功 **且** 运行时断言按 realsee 原语义通过。
- **D 塌缩**——能编译，但语义丢失或不执行（如 `unique` 落成字符串而非 DB 约束、声明了审批但无运行点）。
- **U 无落点**——声明层没有位置可写，或编译器报 `SCC_UNSUPPORTED`/未知字段拒绝。
- **X 越界**——按 [theory/BOSE.md §6](file:///Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/theory/BOSE.md) 属不适用域（算法/体验/性能热点），单独统计、不进失败。

三个输出指标：

```
覆盖率        = E / (E + D + U)
模型外扩展占比 = (D + U) 加权点数 / 全部加权点数     ← 对 BOSE §6 的 20% 警戒线
静默错值率     = D 中 diagnostics.json 无任何记录的比例 ← 阈值 0
```

> **为什么静默错值率阈值是 0**：缺功能可以手写绕过（痛但可活）；写出但静默不执行会毁掉"可验证生成"这个唯一卖点，且生产上是**数据完整性事故**。10-17 审计已证"声明了却不执行，编译仍成功"。

**扩展吞吐副指标**：U 桶每类若需新增 Go expander，记 `需改 Go 文件数 / 新增 Go 行数`，换算成"作者加一类新需求 = 编译器团队写多少 Go"。*理由*：这是把"表达力不足"翻译成的真实瓶颈——28 个 Pattern 全部是 `internal/pattern/` 内置 Go expander，L1 声明式 registry 仍未落地（[docs/extension-mechanism.md:28-30](file:///Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/extension-mechanism.md#L28)）。

**盲度自检**：随机抽 10% 判定点，由另一会话独立复判（不给第一判结果）。分歧率 > 20% ⇒ 该 wave 结论作废、重判。

---

## 4. 抽样：必覆盖清单

从 realsee 取 **3 条单据流**（报价→销售单→发货 / 采购单 / 伙伴与租户额度），共约 **35–50 个模型面**。
以下 10 项为**硬覆盖**（当年被 led-erp 砍掉，或自评点名的 U），缺一项即视为样本偏差、不出结论：

1. 自动单号 AutoCodeRule（`sequence` 投影丢/未接线）
2. 多规格×价格矩阵 ProductSpec/ProductVariant/SpecValuePrice
3. money 精度与币种（**注**：BIR 0.3 已实现 `decimal/money/quantity/address`，见 AGENTS-01 §2 —— 本项用于**复验该修复是否真的落地到 DB 约束与前端**）
4. 多租户 `tenant_id` 分区（Partner/Quotation/SalesOrder 均含）
5. 媒体/附件（Spatie Media Library、`cover_image` array）
6. 发货 Box/Sku **行级**子表（多层嵌套明细）
7. ReceiptDetail 收款明细行
8. 审批运行时门禁与步骤路由
9. lifecycle `field_rules` + 表达式守卫
10. 单实体的**多 party 角色**（customer/distributor/purchaser/supplier/project）

另加 3 项自评压力项（对应 `not-expressive` 7 域）：字段×字面量谓词整类（RFC-0012）、PatternOverride 语法（RFC-0008）、多 Pattern 横向合并冲突规则（RFC-0011）。

---

## 5. Wave 划分

| Wave | 产出 | 预估 | 判据 |
|---|---|---|---|
| **W0 加权表 freeze + 需求抽取** | 本文件 §3 权重表提交；按 [EXTRACT-STANDARD.md](EXTRACT-STANDARD.md) 由 WorkBuddy 分批抽取 realsee 需求 → `data/requirements.<batch>.jsonl` + `data/census.<batch>.jsonl` | 3–4 天（6 批，派发 prompt 见 [wb-prompt-extract.txt](wb-prompt-extract.txt)） | 点数可由脚本重跑复现；权重表**先于**任何 BIR 书写提交；词汇隔离自检零命中 |
| **W1 手写 BIR** | `examples/realsee-blind/business.ir.yaml` + `presentation.yaml` + 逐点判定表 `data/verdict.csv` | 3–5 天 | 每点落 E/D/U/X 一桶，带证据；`scc validate` 实跑 |
| **W2 运行时执行验证** | 生成后端在**白名单容器**（`scc-acceptance-php:8.4` + `mysql:8.0`，禁 pull/build）跑注入式验收（沿用 AGENTS-01 §6 的 `examples/*/acceptance/*.php` 机制） | 2 天 | 只有**运行时断言通过**才允许从 D 升 E；DB 约束须 `SHOW CREATE TABLE` 实证 |
| **W3 判定与口径改写** | 本文件 §7 三指标实数 + 一条 Go/No-Go 结论 | 1 天 | 盲度自检完成 |

并行建议：W0 内 10 项硬覆盖可分 3 批派给不同 agent（文件域不重叠），但 **W1 的 BIR 必须单人/单会话统笔**——多人各写一份 IR 会让"语言一致性"这个被测物本身失真。

---

## 6. 过程税上限（自我兑现）

本计划**只允许**四类产物：`PLAN.md`（本文件）、`EXTRACT-STANDARD.md`、`wb-prompt-extract.txt`、`data/*.jsonl` 加每批一份 `wb-closeout.<batch>.md`（≤40 行）。
⛔ 不建 `reports/`、不写轮次日志、不新增 PROGRESS 分卷、W3 结果只回填本文件 §7 一张表。
*理由*：过程资产已 95,440 行，是产品代码（47,008 行非测试）的 2 倍，且 5 天内 reports 文件 204→366。本计划的目的之一是**证明结论可以不用长篇报告来承载**。

---

## 7. 判据与结论档位（事先写死，事后不得改）

实测待填：覆盖率 = __ ｜ 模型外扩展占比 = __ ｜ 静默错值率 = __ ｜ 每类新需求需写 Go 行数 = __

| 档 | 触发条件 | 结论与后续动作 |
|---|---|---|
| **A 可用** | 覆盖率 ≥ 80% **且** 模型外 ≤ 20% **且** 静默 = 0 | 定位为"结构/规则密集型 ERP 加速器"投产；推广口径按此收窄，不得声称通用业务语言 |
| **B 条件可用** | 覆盖率 60–80%，或模型外 20–35%，且 U 集中在"已有设计但需作者面"的机制 | 最高杠杆改造 = **落地 L1 声明式 registry**（把加需求从改 Go 变成写 YAML），而非继续补 Pattern；补一轮 `spec/03 §2.3` registry 格式立法 |
| **C 不在适用域** | 覆盖率 < 60%，或静默错值率 > 0 且 2 周内无法收口 | 按 BOSE §6 诚实条款承认边界，项目定位改为"特定域代码生成脚手架"；停止以通用业务语言为目标投入 |

**若判为 B，须附**：U 桶里"加一个 YAML 就能表达"与"必须加 Go 才能表达"的点占比——这决定 B 档的改造是真的能降本，还是只是把债挪个地方。

---

## 8. 已知风险

- **样本代表性**：realsee 单项目，属"结构/规则密集型"，即 BOSE 自认的适用域——**对它失败即无救，对它成功仍不足以推广**。缓解：结论措辞一律带"ERP/CRM 型"限定；若要外推，另取一个不同形态项目复测（不在本计划）。
- **需求抽取的翻译损失**：从 PHP 代码反推"业务规则点"可能把实现细节当成需求。缓解：权重口径机械化 + 10% 独立复判。
- **冻结红线的执行诱惑**：测到一半会强烈想改编译器补洞。任何此类改动一律记为 U，不许顺手实现。
- **`money/quantity` 可能已修好**：若 §4 第 3 项实测通过，则 led-erp §7 的部分排除项已 stale，需同步更正那份文档（该更正属于本计划允许的文档改动之外，登记后交后续轮处理）。

---

## 9. 修订（只追加，§1 至 §8 原文不改）

### 9.1 2026-11-24：重新锚定、两项增补、权重表冻结

依据：`docs/planning/integrate-sc-mini/DECISION-JOURNAL.md` 的 D-52（owner 对简报 Q5 选 A）。

**重新锚定**

- 被测编译器钉在提交 `959afba`。红线内的路径（`internal/**`、`patterns/registry/**`、`templates/**`、`spec/**`、`docs/rfcs/**`）在该提交与 `6f4c1ee` 之间无差异（`git diff --stat` 实测为空）。本文件其他位置的 `47aa4ce` 是历史锚点，以本节为准。
- W1、W2 使用的 `scc` 必须由该提交的干净检出构建（`git worktree add <临时目录> 959afba`）。理由：本 worktree 有别的会话的未提交改动，直接构建会把它们带进被测物。
- realsee 钉在提交 `f7b6552`（2026-07-09）。2026-11-24 复算普查锚点，与 §2 完全一致：133 Models、123 migrations、30 Policies、117 `*Request.php`、75 Controllers、`routes/api.php` 742 行、44 Enum 文件。

**增补一：逃生阶梯注记列**

- `data/verdict.csv` 加一列 `ladder`。只对 D、U 两桶的点填写，值为能承载该点的最低一级（1 至 7），或 `none`。级别定义见 `docs/planning/integrate-sc-mini/tasks/convergence-roadmap-2026-11-24.md` §4 的逃生阶梯表。
- 该列不改变分桶，不改变权重，不进入 §3 的三项指标，也不进入 §7 的档位判定。
- 该列随 10% 独立复判一起复判。该列的分歧率超过 20% 时，该列作废，三项主指标不受影响。

**增补二：AI 首次通过率副指标**

- 做法：W1 统笔结束后，取 `E1-AU` 一批已冻结的需求清单，交给一个新会话。该会话只读面向作者的文档（`README.md`、`MVP.md`、`docs/patterns/`、`examples/`），不读统笔会话的 Business IR，一次写出该批的 Business IR。
- 记录两个数：第一次 `scc validate` 时无 error 的实体数除以该批实体数；修到零 error 所用的轮数。
- 该副指标不进入 §7 的档位判定。它写出的 Business IR 不进入 `data/verdict.csv`，放在 `examples/realsee-blind/ai-first-pass/`。

**权重表冻结**

§3 的权重表与分桶口径自本次提交起冻结，内容与原文一致，没有调整。此后不得改权重或分桶口径（红线 2）。

### 9.2 2026-11-24：首批抽取复核后的口径澄清（owner 裁定）

依据：首批 `E1-AU` 交回后发现 §3 权重表对三种情况没有写明。owner 逐项裁定如下。此时尚未写任何 Business IR，澄清不受编译结果影响。§3 原有六行的权重不变。

- 只读路由（列表、详情、下拉）属于「`routes/api.php` 动作」，权重 2。
- §3 没有列出的两类来源补上权重：从业务代码抽出的行为规则记 2；普通字段记 1（同一字段的校验键与列定义合并为一条）。实体记 1，这一项沿用首批抽取方的取值，owner 未单独裁定。
- 源项目自身两处实现冲突的点（`blocked`）不进分母，单独统计条数与权重合计，随 §7 的三项指标一并报告。

逐 `kind` 的取值表与 `blocked` 的收紧定义写在 [EXTRACT-STANDARD.md](EXTRACT-STANDARD.md) §10.1，供抽取会话阅读（抽取会话不读本节）。
