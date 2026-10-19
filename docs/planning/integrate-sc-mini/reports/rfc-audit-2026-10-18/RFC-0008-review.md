---
audit: rfc-audit-2026-10-18
rfc: RFC-0008
title: "RFC-0008: Entity Inheritance（Kernel `extends`）"
status_in_index: draft
verdict: not-expressive
scores: {D1: 2, D2: 3, D3: 2, D4: 2, D5: 2, D6: 2}
blocking_gaps: [GAP-0008-1, GAP-0008-2, GAP-0008-3, GAP-0008-4]
corpus_checked: [corpus/systems/servicenow.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/salesforce.md, corpus/systems/dolibarr.md, corpus/systems/workday.md, corpus/systems/medusa.md, corpus/systems/infor-epicor.md, corpus/inventory.md]
spec_checked: [spec/02-kernel.md#2.2, spec/02-kernel.md#2.5.1, spec/02-kernel.md#4, spec/02-kernel.md#7, spec/01-scope-and-model.md#2.4, spec/appendix-b-open-decisions.md#4, spec/appendix-a-traceability.md, spec/level-2-profile.md, patterns/registry/lifecycle.yaml, patterns/registry/lookup.yaml]
cross_cutting_claims:
  - with: RFC-0010
    topic: 物理表名与判别列的归属（BIR 源文本 vs Enrichment 层）
    this_rfc_says: "§6.0:153-156 `storage?: { table?, discriminator? }` 属 Entity 抽象语法；§6.3:189「物理表 MUST 含判别列（缺省 `type`）」"
    other_says: "RFC-0010 §6.2:130 `Enrichment ::= { tables: { EntityName: { physical, discriminator? } } }`（X5，同为 draft）"
    kind: duplicate-definition
  - with: spec/02-kernel.md
    topic: 表名/判别列能否写进 BIR 源文本
    this_rfc_says: "§7:216 要求把 §6.0-6.4 填入 02-kernel §2.2（含 `storage.table`）"
    other_says: "02-kernel §4:279「推导物理表名、FK 列名等 Enrichment — MAY，存入 Enrichment 层，**不写入**规范定义的 BIR 源文本」"
    kind: boundary-overlap
  - with: spec/appendix-b-open-decisions.md
    topic: G13 待裁形态（子类型是否各有独立表）
    this_rfc_says: "§3:39「多子类（incident/problem/change…）**共享同表**，靠 `sys_class_name` 判别列区分」"
    other_says: "appendix-b §4:139「子类型**独立表** + 独立字段 + 「查父得全体子表」是否进入 Kernel？」（corpus/systems/servicenow.md:13 同措辞）"
    kind: terminology-drift
  - with: patterns/registry/lifecycle.yaml
    topic: 子类型能否持有与父类型不同的状态集
    this_rfc_says: "§6.1:168 子类型 MUST 继承父类型全部 Pattern 声明；§6.2:179 `enum` 仅可收窄、MUST NOT 增删父值"
    other_says: "lifecycle.yaml:79「`params.states` MUST exactly equal the enum value set in declared order」"
    kind: ordering-conflict
  - with: RFC-0005
    topic: 继承下来的 reference 边能否覆写 `strength` / `on_delete`
    this_rfc_says: "§6.2:174-182 可覆写属性集 = required/visible/label/enum/rules，其余 MUST NOT"
    other_says: "RFC-0005 §6.0 + 02-kernel §2.5.1:193 EdgeCarrier：`Field.type=reference` 同型承载 `strength` / `on_delete`"
    kind: boundary-overlap
  - with: RFC-0015
    topic: 「改 type」是否包含改类型参数（scale / currency / unit / address 展开）
    this_rfc_says: "§6.2:182「禁止：改名、改 `type`、删除继承字段」"
    other_says: "02-kernel §2.4:82-84 `money{currency,scale}` / `quantity{unit,scale}` 是同一 type 的参数位并物理展开卫星列"
    kind: terminology-drift
  - with: spec/02-kernel.md
    topic: 本文自称的符合性级别
    this_rfc_says: "§表:9「Conformance | Level 2」；§8:230「Level 2 MUST 实现 §6.0-6.5」"
    other_says: "02-kernel §7:340「实体继承 (G13)｜Level 2 = **Unspecified in this version**」；spec/level-2-profile.md 全篇无继承条目"
    kind: ordering-conflict
owner_escalations:
  - "ServiceNow task 层级的**物理事实**本审计无法在仓库内一手核实；但仓库内唯一的语料已明确写成「子类型有独立表、独立字段、独立扩展」（corpus/systems/servicenow.md:13），与 §6.3:188「同一继承层级 MUST 共享一张物理表」文本级相反——不是「若为前者」的假设，而是本文规范与本文所引语料已经口径相反。不推翻 G13 草案裁定，只提风险：若语料记述为真，§6.3 的 MUST 描述的不是参考案例。"
  - "「根抽象 + 根同时提供读端点（查父得全体子）」是否算实例化，牵动 §6.1:167 与 `KERN-INH-005`:208 的判据形状，并与 RFC-0016 endpoint 身份键、权限族 RFC 交叉，不属本 RFC 可自决范围。"
  - "子类型差异化行为（状态机 / 编号前缀 / 审批链）走「父不声明、子各自声明」还是「父声明 + 子覆写」，决定 G6（模块 overlay）、G7（per-state 字段约束）与本 RFC 的裁决顺序，属排期决策。"
evidence_confidence: high
verified: {by: verify-g5, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 21, corrected: 7, verdict_changed: false}
---

## 1. 一句话结论

继承的**语义骨架**（单继承、无环、禁改名/改类型、查父得全体子）方向正确且默认路径很短；但这份 RFC 现在能表达的只有「子类型复用父字段」这一件事：**子类各自的行为（状态机、编号、审批）没有合法覆写落点、SN-04 的覆写只落了三分之一、派生类型上的多态引用完全没有构造、而物理存储策略却被写成了 Kernel MUST 并与 RFC-0010 双重定义**。以面向生产的口径判：本域尚不可投产（`not-expressive`，4 个 blocking gap），需在升 `accepted` 前补一轮表达力修订，而非补实现。

## 2. 常用需求走一遍

DSL 均为**示意**（RFC 未给具体语法，X4 命名 DSL 仍 pending，appendix-b:42）。

**场景 A｜工单分层：incident 继承 task 的公共字段，查 task 得全体子类型**（ServiceNow 蓝本，SN-03）

```yaml
# 示意
entities:
  - name: Task
    abstract: true
    fields: [{name: number, type: string}, {name: caller_id, type: reference, target: Contact}]
    patterns: [crud]
  - name: Incident
    extends: Task
    fields: [{name: impact, type: enum, values: [low, high]}]
```

顺畅（4-6 行，无样板，`abstract` + `extends` + 查父语义都到位，§6.0:144-158 / §6.4:196-197）。唯一别扭处：模型er 并不知道自己要为这张表付什么物理代价——`storage` 位存在但缺省即锁定单表多态（§6.3:188「MUST（v1 默认）」），想「子类型独立表」只能等后续 RFC，这是 GAP-0008-4。

**场景 B｜各工单类型有自己的状态机与编号前缀**（SN-03「子表继承业务规则」+ SN-08「每表可配自动编号，前缀如 INC0001234」，servicenow.md:13/18；同需求见 OD-20/OD-27、EN-20/EN-07、DL-20/DL-21）

按 RFC 只能这样写：把 `lifecycle` 声明在 `Task` 上 → §6.1:168 强制所有子类型继承同一份声明，而 incident 与 change 的状态集天然不相交；`lifecycle.yaml:79` 又要求 `states` 与枚举值集**逐项全等**，于是「继承父 Pattern」与「子类型各自状态机」互相否斥。想绕开就得**不在父上声明**，代价是父层级失去共性行为——而 SN-03 明确把「子表继承父表业务规则」列为该机制的一半价值。写「父声明 + 子覆写」？§6.1:168 括号里留了「除非子类型显式覆写」，但全文没有 `PatternOverride` 的任何语法、合并规则或诊断码（§4 A 的语法块 66-84 只有 `FieldOverride`）。这是 GAP-0008-1（blocking）。

**场景 C｜incident 上 `caller_id` 必填、默认当前登录人、在表单里只读**（SN-04 的原始三属性，servicenow.md:14）

```yaml
# 示意（RFC §6.2 允许的覆写集）
- name: Incident
  extends: Task
  field_overrides:
    - {name: caller_id, required: true}      # ✅ §6.2:176
```

`required` 可写；`label` / `visible` / `enum` 收窄 / `rules` 追加也在集内（§6.2:174-180）。但语料点名的另两项——**默认值**与**只读**——在可覆写属性集里根本不存在，只能靠 `rules` 追加约束（`rules` 是 Constraint，不是赋值）或落 Escape。同时 `required` 由 true→false 的「放宽」路径只写了「实现侧可告警」（§6.2:176），§6.5 无对应诊断码，§11:287 自认「精确判定」未定。这是 GAP-0008-2（blocking）：RFC 自称「满足 SN-04」（§1:16、§4:88），实际只满足三分之一。

## 3. 个性化需求走一遍

**机制 D｜Odoo 的两类「继承」：模块叠加同一实体 + mixin 复用字段组**（odoo.md:23 OD-11 `_inherit` 加字段、odoo.md:25 OD-13 mail.thread 混入；dolibarr.md:21 DL-11「可复用字段组（mixin 候选）」）

企业软件按模块交付是常态：CRM 模块给核心实体加字段，不动父定义。RFC-0008 把 `extends` 定义为「子类型 is-a」，与这类「重开同一实体」**同名不同物**，而 §5 只与 G3 划界、并把 mix-in 一句推给「后续 RFC 或 Target 扩展」（:131、:133），未与 G6/OD-11/DL-11 划界。后果：一旦 G6 落地，「overlay 给父实体加的字段与继承字段同名」到底是 §6.2 的覆写、还是 `KERN-002` 重名，无规则可判（02-kernel §3.1:240 的字段名唯一性是按**单实体**定义的，§6.0:160 的继承链解析只说并集、没定同名冲突）。mixin 的正本正道语料已给出——「BM 可用 Pattern 注入字段实现」（dolibarr.md:21），但 RFC §11:285 禁止多重继承时只写「违背 YAGNI」，没把禁用理由指向这条替代落点，读者会以为个性化需求无路。可表达性：**部分可达（Pattern 注入字段），但边界须由本 RFC 写明**，属 GAP-0008-6。

**机制 E｜运行时扩展属性与继承的交界：Dolibarr extrafields 影子表 / Infor UET 三级适用域 / Epicor UD 字段**（dolibarr.md:20 DL-10、infor-epicor.md:15 IN-03「default/组/用户三级适用域」、:16 IN-04「扩展字段随对象流动」、:34 EP-01「类型安全沿扩展链丢失」）

生产里最普遍的个性化不是新增子类型，而是「给工单加两个自定义字段」。ServiceNow 自己就把 `u_` 前缀列加在 `task` 上、全体子类型同等参与 ACL/BR/报表（servicenow.md:15 SN-05）。RFC-0008 对「加在父上的扩展字段是否自动流向全部子类型」「单表层级下子类型专属扩展列的稀疏性」「扩展字段能否在某子类型上收窄」三问**一字未提**，§5:131 只声明「不增加 Escape 面」。G1 是 P0 开放项（appendix-b:19），本 RFC 作为同样改写 Kernel §2.2 的提案，有责任声明边界与优先序，否则两者一旦同时落地就是 Epicor 的教训复现（EP-01：类型安全沿扩展链丢失）。落点评估：**当前无受控扩展点可承接**，属 GAP-0008-6。

## 4. 缺口清单

| ID | 严重度 | 业务场景 | 现状为何不行（行号） | 四条内核下的收敛方向（改数据/模板/词汇表优先） | 影响文件 |
|----|--------|----------|----------------------|-----------------------------------------------|----------|
| GAP-0008-1 | **blocking** | 工单层级：incident / problem / change 各自的状态机、编号前缀、审批链（SN-03:13、SN-08:18；OD-20/27、EN-20/23、DL-20/21） | 只有「MUST 继承父 Pattern 声明」（:168）与一句无语法的「除非子类型显式覆写」（:168），无 `PatternOverride` 形状、无合并规则、无诊断；且与 `lifecycle.yaml:79` 的 states 全等不变量直接互斥 | 补 `PatternOverride ::= {pattern, replace?/merge?, params}` 的**词条表**（registry 侧声明每个 Pattern 的「可按子类型覆写的参数」闭集，如 sequence.prefix、lifecycle.field），把「哪些 Pattern 参数允许 per-subtype」变成数据而非编译分支；父未声明即为合法默认 | spec/02-kernel §2.2、spec/03-patterns.md、patterns/registry/{lifecycle,sequence,approval}.yaml |
| GAP-0008-2 | **blocking** | 子类型上把继承字段设为默认值 / 只读 / 放宽必填并给出诊断（SN-04:14 明列「必填、默认值、只读」） | 覆写集只有 required/visible/label/enum/rules（:174-180），`default`、`readonly` 缺位；required 放宽只写「实现侧可告警」（:176），§6.5 无码，§11:287 自认未定 | 把 `FieldOverride` 的属性集补齐为 Kernel 字段的**完整可覆写闭集**（含 default、编辑性），可编辑性若归 field-security/lifecycle 则在表中显式指向该词汇表；缺省即收紧、放宽必须有确定诊断码（新增 `KERN-INH-006` warning） | spec/02-kernel §2.2/§2.3、§6.5、docs/patterns/field-security.md |
| GAP-0008-3 | **blocking** | 审批单挂任意工单类型（SN-34:45）、附件/评论挂任意子类型（attachment.yaml:183 `access_inheritance`）、引用候选集限定为 incident+problem（SN-06:16、OD-07） | §6.4 只规定 `query(Supertype)`（:196），全文未规定 `reference.target` 可否指向 `abstract` 实体、指向抽象父时 lookup 显示名/on_delete/强度如何取；`KERN-INH-005`:208 的触发条件写成「独占 crud **且** 独立 table」，把「根抽象 + 共享父表 + 可读」这一参考案例刚需也排除在诊断之外；按子类型裁剪候选集无落点（lookup.yaml:21-60 无该参数，RFC-0010:121 已声明为未来项） | 加一条 Kernel 谓词「reference MAY 指向继承层级根，此时候选集 = 全部非抽象子类型」，并在静态语义里定出该形态下的 display/on_delete 归属；子类型集裁剪 SHOULD 落 Expression 的既有受限谓词词汇，不新增第二套语言 | spec/02-kernel §2.2/§2.5/§3.2、spec/03-patterns.md（lookup）、patterns/registry/lookup.yaml、attachment.yaml |
| GAP-0008-4 | **blocking** | 迁移既有系统时子类型需要独立表（Odoo `_inherits` 委派式 Product/ProductTemplate〔行业通用实践，非本仓语料条目；语料仅有 OD-11 `_inherit` 模块叠加〕、Dolibarr 头行分表 DL-04）、或审计要求物理隔离；以及今天已有的「查父得全体子」**并不需要**任何特定表布局 | §6.3:188 把「同一层级 MUST 共享一张物理表」定为 Kernel MUST，§6.0:153-156 把 `table`/`discriminator` 写进 Entity 抽象语法：① 语义保证与物理布局被绑死， joined/table-per-class 从 Level 2 起就无法表达；② 与 §6.0:154「省略 → 默认 name 单数化」和 `discriminator` 缺省 `type` 一起，把存储/宿主词法放进上游模型；③ 与 RFC-0010 §6.2:130 的 `Enrichment.tables{physical,discriminator}` 构成两处真值，并与 02-kernel §4:279「不写入 BIR 源文本」相反；④ 与 G13 登记口径（appendix-b §4:139「子类型独立表」）相反 | 从 Kernel 抽象语法里**删除** `storage` 段：语义层只保留「层级根 + 判别谓词（业务可见的『类型』属性，值域=子类型名）」，表布局交 Enrichment（RFC-0010 单点持有），并显式声明 v1 只**认证**单表投影、其余布局为 Unspecified 而非 MUST | spec/02-kernel §2.2/§4、RFC-0010 §6.2、schemas/business.ir.schema.yaml、appendix-a-traceability.md |
| GAP-0008-5 | major | 已有 `Incident`/`Problem` 两张独立实体的存量 BIR，改造为 `extends Task` 后既有数据怎么办（§9:239-245 只谈 IR 版本 bump 与「示例清理 PR」） | 无判别列回填规则、无「存量行的类型如何归属」的确定性契约、无撤销继承（合并表拆回多表）的方向；§9:245 只说「旧骨架无 extends 字段，无需破坏性迁移」，回避了反向迁移 | 在 §9 增加「引入/撤销继承 = 数据搬迁」的一节，规定回填谓词由 Target migration 承载（模板/词汇表层），并在 §6.5 给出未回填行的诊断码 | spec/08-versioning-and-evolution.md、target manifest、§9 |
| GAP-0008-6 | major | 一组字段挂多个实体（DL-11/OD-13 mixin）、模块给核心父实体加字段（OD-11/G6）、运行时扩展字段与继承的优先序（SN-05/IN-03/EP-01） | §5 只与 G3 划界、mix-in 仅一句推给「后续 RFC 或 Target 扩展」（:131、:133），未与 G1/G6 划界；§11:285 禁多重继承只给「YAGNI」，未指向「Pattern 注入字段」这条语料给出的正道；继承链上的字段同名冲突无规则（§6.0:160 只说并集） | 在 §5 增一行边界声明：复用字段组的正道 = Pattern 注入（registry 词条），多重继承 = 不采纳且给出理由；同名并入时的优先级须写成一条静态语义 MUST | docs/patterns/README.md、spec/appendix-b（G1/G6 行）、spec/02-kernel §3.1 |
| GAP-0008-7 | major | 报表按工单类型分组（ServiceNow 报表按 `sys_class_name` 分组）、权限按子类型授权、lookup 只允许选部分子类型 | 「类型」在 RFC 里只以物理判别列出现（:155、:189），业务层没有任何可引用的谓词；`query(Subtype)` 存在（:197）但投影/分组/权限动作词汇都拿不到「这一行属于哪个子类型」 | 把判别列升为 Kernel 的**业务可见类型谓词**（一个隐式只读属性，值域=层级内非抽象子类型名），报表维度与权限谓词都能引用它；物理列名仍归 Enrichment | spec/02-kernel §2.2、spec/03-patterns.md（reporting/rbac）、patterns/registry/reporting.yaml |
| GAP-0008-8 | minor | 子类型收窄金额精度 / 改币种 / 收紧继承边的删除行为 | 这些既不在可覆写集（:174-180），又可能被「MUST NOT 改 `type`」（:182）误判为违规；`strength`/`on_delete` 是否属 type 参数亦无定义（对照 RFC-0005 §6.0 EdgeCarrier） | 用词汇表方式一次性定清：「type 标识符不可变；type 参数与边属性 MAY 按 §6.2 同一收窄规则覆写」，并在 §10.2 加两条负例 | spec/02-kernel §2.4/§2.5.1、RFC-0015 §9、RFC-0005 §6.2 |

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠，不裁决（口径统一交给汇总轮）：

- **RFC-0010**（`draft`，X5）：表名与判别列同时出现在 RFC-0008 §6.0 的 Entity 语法与 RFC-0010 §6.2 的 `Enrichment.tables` 两处，且 `discriminator` 一词两边同义不同主。两者都是 draft，必须指定唯一持有者。
- **spec/02-kernel.md §4:279**：现行规范正文规定物理表名推导「不写入 BIR 源文本」；RFC-0008 §7:216 要求把含 `storage.table` 的 §6.0 填入 §2.2。方向相反。
- **spec/appendix-b §4:139 / corpus/inventory.md:114**：G13 的登记形态为「子类型**独立表**」，RFC-0008 §3:39 转述为「共享同表」并据此定出 §6.3 的 MUST；本域唯一规范来源与唯一语料的物理口径需要对齐（见 `owner_escalations` 第一条）。
- **patterns/registry/lifecycle.yaml:79**：`states` 与枚举值集逐项全等是 accepted 级不变量；RFC-0008 §6.1:168 的 Pattern 继承 MUST 与 §6.2:179 的 enum 只可收窄，使「子类型自己的状态集」在该不变量下不可满足。
- **RFC-0005（accepted）**：`strength` / `on_delete` 是 reference 字段的同型承载位；RFC-0008 的覆写属性集未列入，也未说明省略即视为不可覆写。
- **RFC-0015（accepted）**：`money/quantity/address` 的 type 参数与卫星列展开使「改 type」这一措辞在继承覆写场景下有两种可读法。
- **RFC-0019（accepted）**：无交叠。RFC-0019 §3:86-88 明写「**不设** `entity` 字段——服务是系统级能力，与实体的挂接由 Action effect 引用完成」，`usable_in` 闭集见其 §4:129；故不存在「`capabilities[].entity` 绑到抽象父」这一形态（原稿据此立的 minor gap 已撤销，见 §6）。
- **spec/02-kernel.md §7:340 / §2.2:53 / spec/level-2-profile.md**：Level 2 对 G13 记为 Unspecified、Level 2 Profile 无继承条目；RFC-0008 §表:9 自称 Conformance Level 2、§8:230 称 Level 2 MUST。同一份 02-kernel 内亦不自洽：§2.2:53 已把 `extends?` / `abstract?` 写进 Entity 定义并注「由 RFC-0008 定稿（提案，`draft`）」。另 `appendix-b:267` 已把 G13 写作「已由 RFC-0008 收口」，与 `docs/rfcs/README.md:22` 的 `draft` 状态漂移。

**关于 §11 自称 Unspecified 是否等于 D6 静默退化**：不等。§11:284-288 的五条多数是**诚实的适用域收缩**（多表存储、多重继承、G3），且 §7:340 与 01-scope §2.4:65 已把它们标为 Unspecified，不构成符合性承诺。真正构成静默退化的是**未被 §11 登记的沉默**：§6.1:168 的「显式覆写」无语法（GAP-1）、§6.4:198「权限沿继承链继承」是规范句式却把合并细则推给 §11:286 的权限族 RFC、§6.2:176「实现侧可告警」无诊断码、`KERN-INH-005`:208 条件写成合取导致最该报错的形态不报错（GAP-3）、§10.3:276「runner Unspecified」。这些落在本文已经自称 MUST 的范围内部，才是 D6 计 2 分的依据。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g5 · 基线提交 4fbfcf5 · 复核条目 21（front matter 10 / 缺口 9 / 抽样 2）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | cc#1 RFC-0010 双重定义 | duplicate-definition | 成立 | `RFC-0010:129-130` `Enrichment ::= { tables: { EntityName: { physical: TableName, discriminator?: FieldName } } }`；`RFC-0008:153-156` `storage?: { table?, discriminator? }` | 无改动 |
| 2 | cc#2 §7:217 与 02-kernel §4:279 相反 | 行号 217 | 部分成立（行号错） | `RFC-0008:216`「填入 §6.0–6.4」；`:217` 是 Enrichment 行；`02-kernel:279`「不写入规范定义的 BIR 源文本」 | 已改行号（front matter + §5 两处） |
| 3 | cc#3 G13 登记口径 | 独立表 vs 共享同表 | 成立 | `appendix-b:139`「子类型独立表」；`corpus/inventory.md:114` 同；`RFC-0008:39`「共享同表」 | 无改动 |
| 4 | cc#4 lifecycle.yaml:79 | 「MUST NOT 增父值」 | 成立（引文微差） | `lifecycle.yaml:79` 全等不变量；`RFC-0008:179` 原文为「MUST NOT 增删父值」 | 已改引文 |
| 5 | cc#5 RFC-0005 边属性 | 覆写集不含 strength/on_delete | 成立 | `02-kernel:193` EdgeCarrier「同型承载 strength / on_delete」；`RFC-0008:174-180` 覆写表 | 无改动 |
| 6 | cc#6 RFC-0015 type 参数 | 「改 type」二义 | 成立 | `02-kernel:82-84` money{currency,scale} / quantity{unit,scale} / address 卫星列 | 无改动 |
| 7 | cc#7 RFC-0019 `capabilities[].entity` | boundary-overlap | **不成立** | `RFC-0019:86-88`「**不设** `entity` 字段。服务是系统级能力……挂接由 Action effect 引用完成」；`:118` 明确把 entity 字段列为**拒绝方案**；`usable_in` 闭集在其 §4:129 不在 §3 | 已删该 claim，§5 改写为「无交叠」 |
| 8 | cc#8 自称 Conformance Level 2 | ordering-conflict | 成立（且 spec 内部亦不自洽） | `02-kernel:340`「Unspecified in this version」；`level-2-profile.md` grep「继承/inherit/extends」仅 2 处 address `required` 继承，无实体继承条目；`02-kernel:53` 已把 `extends?` 写入 Entity 定义并注「提案，draft」 | 已补 `§2.2:53` 证据 |
| 9 | esc#1 ServiceNow 物理事实「无法一手核实」 | 条件句「若为前者」 | 部分成立（低估证据） | `corpus/systems/servicenow.md:13`「子类型有独立表、独立字段、独立扩展」——仓库内语料已明写，与 `RFC-0008:188` 单表 MUST 文本级相反，非假设 | 已改论断 |
| 10 | esc#2 根抽象是否算实例化 | 需 owner | 成立 | `RFC-0008:167` 与 `:208` KERN-INH-005 判据形状 | 无改动 |
| 11 | esc#3 差异化行为归属顺序 | 需 owner | 成立 | `RFC-0008:285` + G6/G7 排期（属裁决顺序问题） | 无改动 |
| 12 | GAP-0008-1 blocking | PatternOverride 无语法 | 成立 | `:168`「除非子类型显式覆写」无形状/无合并规则/无诊断；§4 A 语法块 `66-84` 只有 FieldOverride | 无改动 |
| 13 | GAP-0008-2 blocking | default/readonly 缺位 | 成立 | `:174-180` 覆写表仅五项；`:176`「实现侧可告警」；§6.5 `KERN-INH-001..005` 无放宽码；§11:287 自认未定 | 无改动 |
| 14 | GAP-0008-3 blocking | 多态引用无构造 | 成立 | `:196` 只规定 query(Supertype)；`:208` 条件为「独占 crud **且** 独立 table」；`attachment.yaml:183` access_inheritance；`RFC-0010:121` 候选集过滤为未来项；`lookup.yaml:21-60` 无候选集参数 | 无改动 |
| 15 | GAP-0008-4 blocking | storage 进内核 + 双源 | 成立 | `:188-189` 单表/判别列 MUST；`:153-156` storage 段；`02-kernel:279`；`RFC-0010:130` | 已补出处标注（`_inherits` 非本仓语料，仓库仅 OD-11 `_inherit`） |
| 16 | GAP-0008-5 major | 无回填/撤销契约 | 成立 | `:239-243` 三行迁移策略；`:245` 只谈版本 bump | 无改动 |
| 17 | GAP-0008-6 major | 「§5 只与 G3 划界」 | 部分成立 | `:131` 已把「接口 / mix-in」划给「后续 RFC 或 Target 扩展」；但确未与 G1/G6 划界、未指向 Pattern 注入 | 已改措辞 |
| 18 | GAP-0008-7 major | 类型无业务谓词 | 成立 | `:155`/`:189` 类型仅以判别列出现；`:197` 仅 query(Subtype) | 无改动 |
| 19 | GAP-0008-8 minor | type 参数/边属性二义 | 成立 | `:182`「MUST NOT 改 `type`」；`RFC-0005:140` §6.0 | 无改动 |
| 20 | GAP-0008-9 minor | capabilities[].entity 绑抽象父 | **不成立** | 同 #7：RFC-0019 无 entity 字段；`spec/05-actions-and-capabilities.md:168` 亦为应用级 `capabilities:` 段 | 已删除该行（minor，不入 blocking 清单） |
| 21 | 抽样：`extends` 实现现状 | 报告未断言 | 成立（与 draft 定位一致） | `schemas/*.schema.yaml` 全文 0 命中 `extends`；`internal/` 仅 2 处无关注释（`context_service_test.go:73`、`reporting_test.go:11`） | 无改动 |

本节小结：成立 16 / 部分成立 3 / 不成立 2；verdict 保持 `not-expressive`——4 个 blocking（PatternOverride 无语法、default/readonly 缺位、多态引用无构造、storage 写进 Kernel 并与 RFC-0010／02-kernel §4 双源）经回查全部成立，删除的 GAP-0008-9 为 minor，不改变结论与六维分数。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
