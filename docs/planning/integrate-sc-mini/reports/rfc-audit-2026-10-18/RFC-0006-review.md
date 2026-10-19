---
audit: rfc-audit-2026-10-18
rfc: RFC-0006
title: "RFC-0006: Multi-Company / Multi-Tenant (数据切分轴 Pattern)"
status_in_index: draft
verdict: not-expressive
scores: {D1: 2, D2: 3, D3: 2, D4: 1, D5: 4, D6: 2}
blocking_gaps: [GAP-0006-1, GAP-0006-2, GAP-0006-3, GAP-0006-4, GAP-0006-5, GAP-0006-6]
corpus_checked: [corpus/systems/odoo.md, corpus/systems/dolibarr.md, corpus/systems/servicenow.md, corpus/systems/infor-epicor.md, corpus/systems/erpnext.md, corpus/systems/workday.md, corpus/systems/saleor.md, corpus/systems/medusa.md, corpus/systems/shopex-oms.md, corpus/systems/salesforce.md]
spec_checked: [spec/03-patterns.md#2.2, spec/03-patterns.md#3.2.1, spec/03-patterns.md#3.3, spec/03-patterns.md#wsb, spec/03-patterns.md#5, spec/level-2-profile.md#6, spec/appendix-b-open-decisions.md#x7, spec/00-conventions.md#3.2, docs/patterns/multi-company.md, docs/patterns/org-scope.md, docs/patterns/sharing.md, docs/patterns/schema-prep-open-questions.md#3.13, docs/patterns/README.md, patterns/registry/multi-company.yaml, patterns/registry/org-scope.yaml, patterns/registry/rbac.yaml, patterns/registry/reporting.yaml, docs/rfcs/README.md, docs/planning/integrate-sc-mini/DECISION-JOURNAL.md]
cross_cutting_claims:
  - with: docs/rfcs/RFC-0001-permission-composition-algebra.md
    topic: 记录级最终可见性的组合公式（partition 槽位于哪一层）
    this_rfc_says: "最终可见 ⇔ partition(record) 可落在 u 的可见租户集 ∪ shared_definitions ∪ cross_partition 放宽集（RFC:159，未与 allowed 合取）"
    other_says: "effective ⇔ State.allows ∧ WSB.allows ∧ allowed_grants（RFC-0001:125-128，accepted，已写入 spec/03-patterns.md §3.2.1；无 partition 槽）"
    kind: ordering-conflict
  - with: docs/patterns/multi-company.md
    topic: 同一 Pattern 的最终可见公式文本
    this_rfc_says: "RFC:159（无 ∧ allowed 版本）"
    other_says: "docs/patterns/multi-company.md:84 与 :165-166（同一文件内含 ∧ allowed 与不含 ∧ allowed 两版并存）"
    kind: duplicate-definition
  - with: patterns/registry/org-scope.yaml
    topic: Company×Site 维度字段（EP-13）归谁承载
    this_rfc_says: "dimensions: FieldName+，如 [company, site]（RFC:66、145）；维度字段是既有 reference（RFC:75、137）"
    other_says: "org-scope 的 BIR 包络同样声明「维度字段（via）」（docs/patterns/org-scope.md:11、96），且 multi_dimension_via 以 EP-13 为证据挂 org-scope Unspecified（patterns/registry/org-scope.yaml:241-254、docs/patterns/org-scope.md:170、277-281）"
    kind: duplicate-definition
  - with: patterns/registry/rbac.yaml
    topic: 「u 的可见租户集」由谁定义
    this_rfc_says: "放宽集基线为「u 的可见租户集」（RFC:159），全文与 registry 均未定义其来源"
    other_says: "rbac 已有 all_within_tenant 记录级授予（patterns/registry/rbac.yaml:36-40、64-68；spec/level-2-profile.md:87-89）；org-scope all → 租户内全可见（patterns/registry/org-scope.yaml:156）"
    kind: boundary-overlap
  - with: docs/rfcs/RFC-0009-instance-sharing-permission.md
    topic: 跨公司单条例外授权（sharing × partition）
    this_rfc_says: "sharing 处理单条记录的例外授权（RFC:23、118）"
    other_says: "docs/patterns/sharing.md 与 RFC-0009 对 tenant/partition/company/公司 零提及（grep 无命中），无「共享是否跨 partition」互反规则"
    kind: boundary-overlap
  - with: docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md
    topic: 维度值的写侧归属（create 注入 / 拟写值校验）
    this_rfc_says: "本 Pattern 不产出记录级 grant（RFC:77、118）；未声明 create 时维度值来源"
    other_says: "WSB 挂 org-scope 并校验拟写值 ∈ 授权组织集（spec/03-patterns.md:161-182）"
    kind: boundary-overlap
  - with: docs/rfcs/RFC-0018-reporting-metrics-breakdown.md
    topic: consolidation（合并报表）落点
    this_rfc_says: "consolidation 划归 report 族（docs/patterns/multi-company.md:37、180；patterns/registry/multi-company.yaml:220-223）"
    other_says: "accepted 的 reporting 侧只有 metrics/ranges/dimensions/breakdowns，无 consolidation/partition 词条（patterns/registry/reporting.yaml、RFC-0018 全文 grep 无命中）"
    kind: boundary-overlap
owner_escalations:
  - "不推翻裁定，只提风险：schema-prep D16③ 已钉死「全维 AND、无逐维上卷」（docs/patterns/schema-prep-open-questions.md:198、docs/patterns/multi-company.md:94-99），叠加 read_all 语义 Unspecified（:116）⇒ 集团多层法人树的上卷可见性本版无落点；请 owner 明确该需求归 cross_partition 后续档还是新参数，否则本 RFC 无法判 accept。"
  - "不推翻裁定，只提风险：owner 在 DECISION-JOURNAL.md:950、966-982（D-27 Q8）裁定累积效应目标行解析 MUST 自动施加 multi-company 分区 scope 并经 T2 跨角色负例复验；RFC-0006 §8（179-186）与 §9（194-196，Test 列为「—」）未回写该 MUST 与负例归属。"
  - "不推翻裁定，只提风险：DECISION-JOURNAL.md:358（D-08 推翻表的构造清点）与 internal/bir/types.go:145-193 表明 BIR Field 无 default 构造 ⇒ active-company 新建默认归属（patterns/registry/multi-company.yaml:205-209）只能落 Kernel 参数或 Target 注入，超出本 RFC 权限，需 Kernel 侧决定。"
  - "consolidation 划界的接收方（report 族）当前不存在对应词条（见 cross_cutting_claims），划界是否成立需跨份裁决，不由本 RFC 自决。"
evidence_confidence: high
verified: {by: verify-g3, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 30, corrected: 11, verdict_changed: false}
---

## 1. 一句话结论

单层「一条数据属于哪一切片」在本 RFC 可用且干净，但现实集团结构这一半几乎全落空：多层法人树上卷、合并口径、租户内局部共享、company-dependent 主数据、inter-company 对开、员工多公司任职与平台超级用户全部无承载位（`patterns/registry/multi-company.yaml:193-226` 八项 Unspecified 即其自认），且「最终可见」公式与 accepted 的 RFC-0001 / spec/level-2-profile.md 层式各写一套、切分维度与 org-scope `via` 同字段两份真值——投产判定 `not-expressive`，根因不是缺参数而是本域与访问域之间没有唯一真值。

## 2. 常用需求走一遍

**① 销售订单按 公司 × 站点 两级切分（EP-13 原型，`corpus/systems/infor-epicor.md:46`）** —— 按 RFC:63-71/145 写（示意）：

```yaml
- name: SalesOrder
  fields:
    - { name: company, type: reference, target: Company, required: true }
    - { name: site, type: reference, target: Site, required: true }
  patterns:
    - name: multi-company
      params: { dimensions: [company, site], shared_definitions: false, cross_partition: none }
```

顺畅：与 `docs/patterns/multi-company.md:54-65` 同形，诊断齐全（RFC:149）。不顺：三个 params 在 10 处逐字重复（`examples/led-erp-full/business.ir.yaml`：57、77、165、213、265、314、372、409、447、480，均为 `dimensions: [tenant]` + 两个默认开关），且默认 `dimensions: [company]`（RFC:136）与该模型真实字段名 `tenant` 不符，默认值形同虚设。

**② 客户/物料主数据跨公司共享** —— 按 RFC:67/146 只有实体级布尔一档（示意）：

```yaml
- name: Partner
  patterns:
    - { name: multi-company, params: { dimensions: [company], shared_definitions: true } }
```

`shared_definitions=true` 的既定语义是「对所有租户可见」（RFC:163、`docs/patterns/multi-company.md:88`），而集团要的是「本租户内 A/B/C 三公司共享、不外泄到别的租户」——写不出来。演示模型只能靠**不挂 pattern** 表达全局目录（`examples/led-erp-full/business.ir.yaml:86-102` 的 ProductCategory），语义落到「省略声明」上，违反一份定义。

**③ 员工多公司任职 + 新建单据默认落当前公司（OD-34 明示「用户跨公司切换」，`corpus/systems/odoo.md:48`）** —— 写不出来：`dimensions` 每项 MUST 是单值 `reference` 且 `required`（RFC:66、137、145），多公司任职需 collection；「当前公司」无参数（`patterns/registry/multi-company.yaml:205-209`）；BIR `Field` 无 `default`（`internal/bir/types.go:145-193`），实际只能由 Target 注入——`examples/led-erp-full/scenarios/partition_tenant.yaml:39-41、63-81` 记录该注入路径「从未被任何 conformance 闸门执行过」，且与 `required` 语义形成张力（:40 RB-02）。

## 3. 个性化需求走一遍

**① EP-13「All Companies（定义可见性）vs Cross-Company（数据跨界，且仍受用户公司权限约束）」（`corpus/systems/infor-epicor.md:46`）＋ SN-22「配置也随域分层」（`corpus/systems/servicenow.md:34`）。** 受控扩展点是存在的：`cross_partition` 已预留 `read_all | declared_pairs` 两个枚举位（RFC:147、`patterns/registry/multi-company.yaml:213-216`）。但落点空：EP-13 的「放宽后仍受用户公司权限约束」要求 partition 放宽与访问 grant **合取**，而本 RFC 主张「正交、不互相伪装、不构成 grant」（RFC:77、162-164），两句话在同一条真实规则上打架；`read_all`/`declared_pairs` 语义 Unspecified（RFC:164），结论只能是「等下一版交互 RFC」。SN-22 的「配置随域分层」要求 embedded 姿态下租户可 overlay 共享策略（RFC:122、`patterns/registry/multi-company.yaml:221-224`），本版既无参数也无诊断码。

**② 多值/空值切分形态：MD-03 商品多渠道上架后前台仅可购该渠道（`corpus/systems/medusa.md:15`）、SA-02 Channel 于创建时钉死（`corpus/systems/saleor.md:14`）、WD-31 Segment 按数据切片（`corpus/systems/workday.md:43`）、SX-02 多仓多店（`corpus/systems/shopex-oms.md:14`）、DL-34「entity 列，0=全局共享」（`corpus/systems/dolibarr.md:42`）。** 这些形态在语料里反复出现，而本 RFC 的文法只承认「单值 + 必填 + 全维 AND」一种：多值归属（MD-03/SA-02）、空值=全局（DL-34）不是 Unspecified，而是被 `dimensions: FieldName+` 与禁空规则直接排除（RFC:66、145；`docs/patterns/multi-company.md:98`）。轴本身通用（把 `dimensions` 换成 `[business_line]` 即可按业务线而非法人切分，这是本 RFC 的正向结论），但扩展必须回到参数形状决议层，不是 registry 词条或 declared function 能补的。

## 4. 缺口清单

**GAP-0006-1** ｜ blocking ｜ 业务场景：集团采购经理管辖 A/B/C 三公司，问「B 公司这张订单我可见吗」需要一条确定的求值次序。 ｜ 现状：RFC:159 的「最终可见」漏掉 `∧ allowed`，与 `docs/patterns/multi-company.md:165-166` 的两条并存文本各写一套；accepted 的 RFC-0001:125-128 与 `spec/level-2-profile.md:93-95` 的 `effective` 层式里没有 partition 槽；「u 的可见租户集」（RFC:159）全文无定义。
  - 收敛方向：改 spec 文本与词汇表——把 partition 定为与 State/WSB 同档的「只能收紧」合取项，写进 RFC-0001 §6.0 层式并同步 `spec/03-patterns.md` §3.2.1 与 `spec/level-2-profile.md` §6；RFC 与 pattern doc 只保留指向该层的引用，删除自有公式；禁止用 Renderer 里的 if 补合取。
  - 影响文件：`docs/rfcs/RFC-0006-multi-company-tenancy.md`（§6.2）、`docs/patterns/multi-company.md`（:78-89 与 :162-167）、`spec/03-patterns.md` §3.2.1、`spec/level-2-profile.md` §6、`docs/rfcs/README.md`（:54 已标 0001「双源，待收口」）。

**GAP-0006-2** ｜ blocking ｜ 业务场景：同一张单上的 `company` 字段既是数据归属键又是权限谓词字段，两个 Pattern 各按自己的形状投影 ⇒ 同一 BIR 在两套谓词下可见集不同。 ｜ 现状：本 RFC 把 Company×Site 收进 `dimensions`（RFC:66、145、149），org-scope 把同一字段收进 `via` 并把 EP-13 多维列为自己的扩展候选（`docs/patterns/org-scope.md:11、96、170、277-281`、`patterns/registry/org-scope.yaml:241-254`），两份 BIR 包络行都声称承载「维度字段」；EP-13 原文即提示「org-scope 维度可能多于一层」（`corpus/systems/infor-epicor.md:46`）。
  - 收敛方向：一份定义——词汇表层面钉死「同一 reference 字段只由 multi-company 声明为分区维度；org-scope 的 `via` MUST 引用已登记维度，不得自立第二份维度表」，并把 org-scope 的 `multi_dimension_via` Unspecified 项改为指向本 Pattern（改两份 registry 的 requires/intent，不加编译分支）。
  - 影响文件：`patterns/registry/multi-company.yaml`、`patterns/registry/org-scope.yaml`、`docs/patterns/org-scope.md`、`spec/03-patterns.md` §3.3（:209 `org-scope`、:224 `multi-company` 两行需同时收口）。

**GAP-0006-3** ｜ blocking ｜ 业务场景：母公司 CFO 出合并资产负债表，按法人树（总部→子公司→孙公司）上卷取数并抵消内部往来。 ｜ 现状：上卷「不是本版语义」（`docs/patterns/multi-company.md:97-99`），集团总览口径落在 `read_all`=Unspecified（:116），consolidation 被划归 report 族（:37、180、`patterns/registry/multi-company.yaml:220-223`）而 accepted reporting 侧无该词条（`patterns/registry/reporting.yaml`、RFC-0018 全文无命中）；语料 WD-06 明确组织树同时服务「安全与报表汇总」（`corpus/systems/workday.md:16`）。
  - 收敛方向：先补落点再补语法——在 `spec/03-patterns.md` §3.3 与 reporting registry 登记 consolidation/partition-rollup 词条及其与维度树的依赖，或在本 RFC §6 显式声明「集团上卷本版本族不可声明」并配诊断码；不重开 D16③ 的全维 AND 裁定。
  - 影响文件：`spec/03-patterns.md` §3.3、`patterns/registry/reporting.yaml`、`docs/patterns/multi-company.md`、`patterns/registry/multi-company.yaml`。

**GAP-0006-4** ｜ blocking ｜ 业务场景：三家公司共用一套客户与价目（不外泄给其他租户）；同一批共享物料每公司一份标准成本/售价/科目映射（Odoo `company_dependent`、SAP 分层主数据）；平台运营方需跨租户读写（DL-34 `entity=0`、SN-22 平台层）。 ｜ 现状：`shared_definitions` 是实体级全局布尔，true=对所有租户可见（RFC:67、163），公司级子集与字段级 per-partition 值之间没有第三态（`docs/patterns/multi-company.md:121-123`、`patterns/registry/multi-company.yaml:194-204`）；平台超级用户在 `partition(T)` 里没有可取的 `T.d`（RFC:155），禁空规则又排除 0/null 全局档（:145、`docs/patterns/multi-company.md:98`）。
  - 收敛方向：把共享从布尔升级为范围枚举（如 `all-tenants | same-tenant-companies | none`）并把 company-dependent 交给 Field 级「按分区取值的参数槽」词条（改 registry/参数决议与 `spec/02-kernel.md` 词汇表引用，不改 Expand 代码）。
  - 影响文件：`patterns/registry/multi-company.yaml`（params/unspecified）、`docs/rfcs/RFC-0006-multi-company-tenancy.md` §6.1、`spec/03-patterns.md` §3.3、`examples/led-erp-full/business.ir.yaml`（共享目录现靠省略表达）。

**GAP-0006-5** ｜ blocking ｜ 业务场景：A 公司向 B 公司采购，SO 确认后自动生成 B 公司 PO/Bill、按对方货币重算并走过账仓，形成双方内部往来科目。 ｜ 现状：`cross_partition` 只放宽「可见」，不派生对方单据（RFC:164），而 ledger 跨 partition transfer 本版禁止（`docs/patterns/multi-company.md:157`、schema-prep D15，`docs/patterns/schema-prep-open-questions.md:197`）、document-flow 跨 partition 派生亦 Unspecified（:159）⇒ 两头都登记为「不是我的事」，全仓无接收词条（`patterns/registry/multi-company.yaml:210-214`）。
  - 收敛方向：新增受控词条而非塞可见性——在 `spec/03-patterns.md` §3.3 登记 inter-company derivation 的归属 Pattern（document-flow/ledger 侧参数），本 RFC 只在其 Requires 里出现；对不可声明形态给确定诊断而非静默通过。
  - 影响文件：`patterns/registry/document-flow.yaml`、`patterns/registry/ledger.yaml`、`patterns/registry/multi-company.yaml`、`spec/03-patterns.md`。

**GAP-0006-6** ｜ blocking ｜ 业务场景：一个销售同时任职 A、B 两公司（OD-34「用户跨公司切换」）、一笔分销订单同时归属两条业务线、商品在多渠道上架（MD-03）。 ｜ 现状：`dimensions: FieldName+` 每项 MUST 单值 `reference` 且 `required`（RFC:66、137、145），全维 AND 又要求每维都匹配（`docs/patterns/multi-company.md:94-97`）⇒ 多值归属被文法排除，不是参数默认能绕开的。
  - 收敛方向：在参数决议层区分「归属维（可多值，谓词为交集非空）」与「分区键（单值、禁空）」两档形状，并把该区分写进 `spec/03-patterns.md` 与 registry 的 requires/invariants；避免在 Renderer 里为 collection 维度特判。
  - 影响文件：`docs/rfcs/RFC-0006-multi-company-tenancy.md` §4/§6.0-6.1、`patterns/registry/multi-company.yaml`、`docs/patterns/multi-company.md`（多维匹配节）。

**GAP-0006-7** ｜ major ｜ 业务场景：新建单据/新建员工时维度值默认取当前公司（Odoo company selector、SAP 会话公司码）。 ｜ 现状：无参数（`patterns/registry/multi-company.yaml:205-209`），Kernel `Field` 无 `default`（`internal/bir/types.go:145-193`）⇒ 只能 Target 注入，实测该注入未被任何闸门执行过（`examples/led-erp-full/scenarios/partition_tenant.yaml:39-41、63-81`）。
  - 收敛方向：由 owner 在 Kernel/`required` 语义决议「系统注入属性」是否可作为声明层构造（见 owner_escalations），本 RFC 先把它从「禁空必填」的隐含责任中摘出来并登记挂点。
  - 影响文件：`spec/02-kernel.md`、`docs/patterns/schema-prep-open-questions.md`、`patterns/registry/multi-company.yaml`。

**GAP-0006-8** ｜ major ｜ 业务场景：中型集团 40 张表接入多公司，作者要写 40 遍同样的三行 params。 ｜ 现状：语料主流是「几乎每表带 entity 列」（`corpus/systems/dolibarr.md:42`），本 RFC 却选择逐实体声明且无 Profile/文档级默认（RFC:66、145），演示模型 10 处样板逐字相同（`examples/led-erp-full/business.ir.yaml:57` 等，均为 `dimensions: [tenant]` + 两个默认开关）；默认 `[company]` 与实际维度名不符进一步放大样板。
  - 收敛方向：数据/模板优先——在 registry 增加文档级默认（默认维度字段名 + 未声明实体的归属策略）并在 `spec/level-2-profile.md` 或 Level 3 段登记，使单实体声明可省至 1 行。
  - 影响文件：`patterns/registry/multi-company.yaml`、`spec/03-patterns.md` §3.3、`examples/led-erp-full/business.ir.yaml`。

**GAP-0006-9** ｜ major ｜ 业务场景：Target 不支持分区执行时，模型作者应当立刻看到降级诊断，而不是上线后发现跨租户可见。 ｜ 现状：本 RFC 无 Target preflight 契约（对照先例 `docs/patterns/org-scope.md:296` 的 `target_preflight: [managed_orgs_attr]`，registry 侧声明见 `patterns/registry/org-scope.yaml:93-100` → PAT-003），§9 Test 列为「—」（RFC:194-196），无 Migration 节；`docs/patterns/README.md:83` 已把「Partition 运行时分区执行」列为 gap，`conformance/targets.yaml:82、97-105` 同记该盲区，且缺陷「实测出现两次」而所有闸门全绿。
  - 收敛方向：registry 词条 + conformance 台账——补 `target_preflight: [partition_execution, dimension_injection]` 并为其登记诊断码与 T2 跨角色负例，属数据/声明层扩充，不需要新编译分支。
  - 影响文件：`patterns/registry/multi-company.yaml`（diagnostics/schema_extensions）、`conformance/targets.yaml`、`docs/patterns/README.md`、`spec/07-conformance.md`。

**GAP-0006-10** ｜ minor ｜ 业务场景：同一文档里「租户 / 公司 / partition / domain / tenant_columns」交替出现，评审者无法判断是否同一概念。 ｜ 现状：`spec/00-conventions.md` §3.2 术语表未收录切分轴词（该节仅 12 条术语，:53-66），RFC:16、155 与 `patterns/registry/multi-company.yaml:89-90` 的 `backend_ir.schema.tables[].tenant_columns`、`shared_flags` 各用一套（后者属既有 `backend_ir.*` 约定，不算上游泄漏）。
  - 收敛方向：词汇表收词（上游统一用 partition/切分维度，Target 侧列名沿用后端词法并注明映射），按 `docs/rfcs/RFC-0013-unified-cross-pattern-vocabulary.md` 的统一词表通道登记。
  - 影响文件：`spec/00-conventions.md` §3.2、`patterns/registry/multi-company.yaml`（render_touches）。

**GAP-0006-11** ｜ minor ｜ 业务场景：作者同时写 `shared_definitions: true` 与 `cross_partition: read_all`，或让分区实体引用一个共享目录，需要确定是被拒绝还是被规范化。 ｜ 现状：§7 只有 4 条码且全为通用码（RFC:168-176），未覆盖共享×跨界组合、`read_all` 未规范化时的行为（应报 error 还是 warning 未定）；`PAT-CONFLICT-001` 复用通用同槽冲突是既有惯例，不算缺口。
  - 收敛方向：registry diagnostics 增两条形状规则（共享实体被分区宿主引用时的一致性豁免表达、跨界枚举未规范化档的显式降级诊断），并在 §6.1 说明诊断优先级。
  - 影响文件：`patterns/registry/multi-company.yaml:228-241`、`docs/rfcs/RFC-0006-multi-company-tenancy.md` §7、`spec/06-processing-and-diagnostics.md`。

## 5. 与相邻 RFC 的关系

只陈述交叠，不裁决（详见 front matter `cross_cutting_claims`）：与 **RFC-0001**（accepted，`docs/rfcs/README.md:15`、落点标「双源，待收口」:54）在「最终可见公式的层式与 partition 槽」上口径不同；与 **RFC-0002 / WSB**（accepted，`spec/03-patterns.md:161-182`）在「维度值写侧校验挂谁」上边界重叠；与 **RFC-0009 / sharing**（accepted，Profile 外，`docs/rfcs/README.md:23、62`）在「跨公司单条例外授权」上互不提及；与 **org-scope**（pattern + registry proposal-draft）在「Company×Site 维度字段归属」上重复定义；与 **rbac**（`patterns/registry/rbac.yaml:36-40`）在「谁定义 u 的可见租户集」上边界重叠；与 **RFC-0018 / reporting**（accepted）在「consolidation 落点」上一方划界、一方无词条；与 **RFC-0012 / RFC-0013**（draft，权限谓词子集与统一跨 Pattern 词表）在术语收词上有待合并项；与 **appendix-b X7**（informed，`spec/appendix-b-open-decisions.md:45、73-97`）的承接关系明确（RFC:122、`docs/patterns/multi-company.md:131-138`），此项无冲突。owner 已裁定项（schema-prep D15/D16、DECISION-JOURNAL D-27 Q8、D-08）本报告一律不重开，相关风险已列入 `owner_escalations`。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g3 · 基线提交 4fbfcf5 · 复核条目 30（front matter 11 / 缺口 11 / 抽样 8）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | claim1 最终可见公式 | RFC:159 未与 `allowed` 合取，accepted 层式无 partition 槽 | 成立 | `RFC-0006…md:159` 无 `∧ allowed`；`RFC-0001…md:125-128`、`spec/03-patterns.md:115-118`、`spec/level-2-profile.md:93-96` 均无 partition 项 | 无改动 |
| 2 | claim2 Pattern 文档双版本 | `multi-company.md:84` 与 `:165-166` 一有一无 `∧ allowed` | 成立 | :84「最终可见 ⇔ partition(record) 落在…」；:165-166「可见 ⇔ partition(r) 落在… ∧ allowed(op,r,u)」 | 无改动 |
| 3 | claim3 维度字段双承载 | multi-company `dimensions` 与 org-scope `via` 同字段两份真值 | 成立 | `docs/patterns/org-scope.md:11、96、169-170、277`；`patterns/registry/org-scope.yaml:248-250`（multi_dimension_via Unspecified） | 无改动 |
| 4 | claim4「u 的可见租户集」无定义 | RFC 全文与 registry 均未定义其来源 | 成立 | RFC-0006 全文该词仅 :159 一次；来源可判为 `patterns/registry/rbac.yaml:36-40、64-68` 与 `org-scope.yaml:156`，但本 RFC 未引用 | 已改行号（level-2 86-88 → 87-89） |
| 5 | claim5 sharing × partition 零提及 | `docs/patterns/sharing.md`、RFC-0009 对 tenant/partition/company/公司 无命中 | 成立 | `grep -Eic` 两文件各 0；Grep 工具（rg）复核亦 0 命中 | 无改动 |
| 6 | claim6 维度值写侧归属 | 本 RFC 不产出 grant，未声明 create 注入来源 | 成立 | `RFC-0006:77、118`；对照 `spec/03-patterns.md:161-182` WSB 节 | 无改动 |
| 7 | claim7 consolidation 划界无接收方 | report 族 accepted 侧无 consolidation/partition 词条 | 成立 | `patterns/registry/reporting.yaml`、`RFC-0018…md` 对 consolidat/partition 双查 0 命中 | 无改动 |
| 8 | esc1 全维 AND × read_all | D16③ 定死全维 AND，`read_all` Unspecified ⇒ 集团上卷无落点 | 成立 | `schema-prep-open-questions.md:198`；`multi-company.md:94-99、116` | 无改动 |
| 9 | esc2 D-27 Q8 未回写 | §8/:179-186 与 §9/:194-196 未回写分区 scope MUST 与 T2 负例 | 成立 | `DECISION-JOURNAL.md:950、966、978、982`；RFC §8/§9 原文无该 MUST、Test 全「—」 | 无改动 |
| 10 | esc3 BIR Field 无 default | 引 `DECISION-JOURNAL D-08` 与 `types.go:130-179` | 部分成立 | 结论成立：`types.go:145-193` 确无 `Default` 字段；D-08 本体是时态列承载点（:335-353），相关证据只在其 :358 构造清点行；原区间 130-179 起于 Entity 且截断 Field | 已改行号 |
| 11 | esc4 consolidation 需跨份裁决 | 划界接收方不存在对应词条 | 成立 | 同行 #7 | 无改动 |
| 12 | GAP-0006-1 · blocking | 可见性求值次序二义 | 成立 | #1 证据链 | 无改动 |
| 13 | GAP-0006-2 · blocking | 同一 reference 字段被两个 Pattern 各投影一套 | 部分成立 | 结论成立；但 `spec/03-patterns.md:210` 是 `rbac` 行，非维度相关；对应行是 :209 `org-scope` 与 :224 `multi-company` | 已改行号（210 → 209） |
| 14 | GAP-0006-3 · blocking | 合并报表/上卷无承载位 | 成立 | `multi-company.md:37、97-99、116、180`；`registry:217-220`；WD-06 `corpus/systems/workday.md:16` | 无改动 |
| 15 | GAP-0006-4 · blocking | 共享只有实体级布尔、无公司子集/字段级取值 | 成立 | `RFC-0006:67、163`；`multi-company.md:121-123`；`registry:194-203` | 无改动 |
| 16 | GAP-0006-5 · blocking | inter-company 派生无接收词条 | 成立 | `multi-company.md:157、159`；`schema-prep:197`；`registry:209-212` | 无改动 |
| 17 | GAP-0006-6 · blocking | 多值归属被 `dimensions: FieldName+` + 全维 AND 直接排除 | 成立 | `RFC-0006:66、145`；`multi-company.md:94-97`；语料 MD-03/SA-02/DL-34 见 #26 | 无改动 |
| 18 | GAP-0006-7 · major | 新建默认公司无参数，只能 Target 注入 | 部分成立 | 结论成立；`types.go:130-179` 未覆盖完整 Field 结构（145-193） | 已改行号 |
| 19 | GAP-0006-8 · major | 逐实体样板 + 无文档级默认 | 部分成立 | 结论成立；10 处样板实为 `dimensions: [tenant]`（非默认同名），仅两开关取默认，「全为默认值」表述不准 | 已改论断 |
| 20 | GAP-0006-9 · major | 无 Target preflight ⇒ 降级静默 | 部分成立 | 结论成立且 `target_preflight: [managed_orgs_attr]` 引文真实，但它在 `docs/patterns/org-scope.md:296`，不在 registry；registry 侧只 :93-100 有「Target preflight contract / PAT-003」文字 | 已改行号（改归 org-scope.md:296） |
| 21 | GAP-0006-10 · minor | §3.2 未收切分轴词，该节仅 10 个术语 | 部分成立 | 未收词成立；`spec/00-conventions.md:53-66` 实为 12 条 | 已改论断（10 → 12） |
| 22 | GAP-0006-11 · minor | 共享×跨界组合与 read_all 未规范化无诊断 | 成立 | `RFC-0006:168-176` 仅 4 条通用码；`registry:228-241` 同 4 条 | 无改动 |
| 23 | 抽样：RFC 行号 22 处 | :16/23/66/67/75/77/118/122/136/137/145/146/147/149/155/159/163/164/168/176/179/194-196 | 成立 | 逐行回查 `docs/rfcs/RFC-0006…md`，22/22 指向正确内容 | 无改动 |
| 24 | 抽样：语料 9 条 | EP-13:46、OD-34:48、SN-22:34、MD-03:15、SA-02:14、WD-31:43、SX-02:14、DL-34:42、WD-06:16 | 成立 | 9/9 行原文与所述形态一致 | 无改动 |
| 25 | 抽样：示例模型 | multi-company 10 处（57/77/165/213/265/314/372/409/447/480）、ProductCategory:86-102、partition_tenant:39-41、63-81 | 成立 | 逐处回查 `examples/led-erp-full/*`，位置与内容均符 | 无改动 |
| 26 | 抽样：registry Unspecified | `:193-226` 八项 | 成立 | :194/:199/:204/:209/:213/:217/:221/:225 共 8 个 topic | 无改动 |
| 27 | 抽样：org-scope registry 两处 | `:215-219` 跨界枚举、`:224-226` embedded overlay | 部分成立 | 前项实为 :213-216，后项实为 :221-224（原文多出相邻 topic 行） | 已改行号 |
| 28 | 抽样：conformance 盲区 | `conformance/targets.yaml:82、97-105` 记 partition 运行时盲区、缺陷出现两次且闸门全绿 | 成立 | :82「partition enforcement」；:99-104「never rendered and never executed…twice was…every gate stayed green」 | 无改动 |
| 29 | 抽样：Target preflight 缺失 | multi-company 侧无 `target_preflight` | 成立 | rg 全仓 `target_preflight` 仅命中 `docs/patterns/org-scope.md:296`，本 RFC 与 registry 均无 | 无改动 |
| 30 | 抽样：Pattern 文档 §5 引文 | `multi-company.md:157、159、180` | 成立 | :157 跨 partition transfer 禁止；:159 document-flow 跨分区 Unspecified；:180 consolidation 划归 report 族 | 无改动 |

本节小结：成立 23 / 部分成立 7 / 不成立 0；verdict 保持 not-expressive，理由：6 条 blocking 全部有原文锚点，纠错均为行号/归属/计数级，无一条动摇「本域与访问域无唯一真值」的根因判断。

**系统性问题（供汇总轮）：**（a）本批报告的「就近文件归属」易把引文挂到相邻文件（#20 把 `docs/patterns/org-scope.md` 的行算进 registry）；（b）§3.3/§3.2 这类「行号 + 章节号」混用时章号正确、行号漂移（#13）；（c）「全为默认值」一类概括性措辞未逐条比对示例（#19）。建议汇总轮对同类断言统一做「文件:行 + 原文摘录」二次抽检。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
