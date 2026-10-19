---
audit: rfc-audit-2026-10-18
rfc: RFC-0011
title: "RFC-0011: Pattern-Level Presentation Defaults & Interaction Patterns"
status_in_index: "draft（proposal-grade）"
verdict: not-expressive
scores: {D1: 2, D2: 3, D3: 3, D4: 2, D5: 2, D6: 2}
blocking_gaps: [GAP-0011-1, GAP-0011-2, GAP-0011-3, GAP-0011-4]
corpus_checked: [corpus/systems/pipedrive.md, corpus/systems/salesforce.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/workday.md, corpus/systems/servicenow.md]
spec_checked: [spec/03-patterns.md#presentation_defaults摘要, spec/02-kernel.md#presentation-hint, spec/04-expressions.md#3.4-使用挂点, spec/07-conformance.md#4, spec/08-versioning-and-evolution.md#4.2, spec/appendix-b-open-decisions.md#X6]
cross_cutting_claims:
  - with: patterns/registry/crud.yaml
    topic: presentation_defaults 中 default_groups 的参数形态
    this_rfc_says: "§4.2（L161-167）规则绑定类必须写 `binding: <BIR constraint>`，PS 里不写条件"
    other_says: "crud.yaml L129-131 仍写 `interaction_params: condition: \"host.type == 'vip'\"`（旧形态）"
    kind: duplicate-definition
  - with: theory/PRESENTATION.md
    topic: 默认呈现值（emphasis / compose / 布局）住在哪一层
    this_rfc_says: "§3.1（L56-71）默认呈现必经 Expand 进 normalized BIR 再投影，§3.5（L118）+ §4.1（L141-144）允许集合含 default_emphasis / default_groups / compose 列"
    other_says: "PRESENTATION.md §2 分层表 L69 明文 BIR 禁止「列组合、强调、布局、组件名」；§6（L292-303）迁移方向是把 hint 从 BIR 剥离"
    kind: boundary-overlap
  - with: spec/03-patterns.md
    topic: 页面级 layout 的归属（PS 管辖 vs 交互壳容器族）
    this_rfc_says: "同文两读：§1 L37 与 §8 L278 说 layout「归 PS 管辖」；§5.5 L237 说 layout 归「原子壳的容器族」"
    other_says: "spec/03-patterns.md L277 采用「归 PS 管辖」旧口径；INTERACTION.md §9.5（L637-649）采用容器族口径"
    kind: terminology-drift
  - with: patterns/interaction/conditional-reveal.yaml
    topic: binding 解析失败的诊断码与参数命名域
    this_rfc_says: "RFC 仅新增 PRES-MERGE-001（L100）；INTERACTION §2.3.2（L164）口径为 PRES-013/024/015"
    other_says: "conditional-reveal.yaml L51/L84-95 用 PAT-004/005/006，且注释（L5）指向不存在的 docs/patterns/INTERACTION.md，effect 枚举注释为 reveal/hide/editable（L6），非闭集 disable/reveal/hide/require/confirm"
    kind: duplicate-definition
  - with: RFC-0010
    topic: BIR hint 与 PS 优先级链
    this_rfc_says: "§3.4（L104-112）三级链 user PS > pattern presentation_defaults > BIR hints"
    other_says: "RFC-0010 §6.3（L152）只定「PS 优先于 BIR hint」两级；中间层的键冲突归并无提及"
    kind: boundary-overlap
owner_escalations:
  - "RFC §6（L251）称 crud.yaml「完整内容见该文件」，但该文件仍是 D-37 登记的未改批次旧形态（DECISION-JOURNAL.md L1141：本轮不改 conditional-reveal.yaml）。不推翻裁定，只提风险：读者照抄 registry 即复制已作废语法；请 owner 决定是指针加勘误注还是等 S6a 批次 1 自然收敛。"
  - "§3.1 L71「默认 PS 必须经 normalized BIR 一致点」是 owner 已裁的管线决策还是本 RFC 草案主张？00-decisions.md §8（L178）只定了 PS Load→Interaction Expand→…管线顺序，未裁 defaults 的物理载体。若为前者，需先出 theory/PRESENTATION.md §2 禁令表的修订；若为后者，本审计 GAP-0011-4 的收敛方向成立。"
  - "本 RFC Closes 栏（L7）声称收口『呈现层规范空白』，但角色/多端呈现轴（PRESENTATION §7 开放项 1/7）既未在本 RFC 表达也未显式 defer 登记；范围声明应精确化，否则『收口』名不副实。"
  - "钉钉/宜搭类低代码交付平台的呈现默认形态无对应语料清点（corpus/systems/ 下不存在），本域审计仅以 6 个既有系统取证——语料外待补样。"
evidence_confidence: high
verified: {by: verify-g6, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 22, corrected: 6, verdict_changed: false}
---

# RFC-0011 审查报告

## 1. 一句话结论

方向正确（默认物化进 registry、绑定 BIR 规则不写条件、三路合并冲突即诊断均与 D-37/00-decisions §8 裁定一致），但作为面向生产的表达力规范**尚不可投产**：优先级链只定义了纵向三层、没定义横向多 Pattern 冲突；角色/多端/子类型呈现轴整体缺位；pattern 级默认对实体特有约束的泛化引用不自洽；且 §3.1「默认经 normalized BIR」与 theory/PRESENTATION.md 的 BIR 禁令表直接冲突。loader 未实现（L25-27）是自我声明，不扣投产性以外的分，但 spec/08 §4.2 要求的九个 RFC 章节缺五个（详见 GAP-0011-6）。

## 2. 常用需求走一遍

### 场景 A：crud 实体零配置出「列表 + 表单」（示意）

```yaml
# BIR 侧（业务）
patterns: [crud]
# registry 侧（presentation 维护人，RFC §4.1 L136-148 形态）
presentation_defaults:
  default_list_columns: [host.name, host.phone]
  default_form_fields: [host.name, host.phone, host.email]
  default_emphasis: { host.name: primary }
```

列序/表单序/强调**能写**，意图清晰（这是本 RFC 的最好部分）。不顺处：宿主实体没有 `phone`/`email` 时怎么办没有定义——BIR hints 引用不存在字段有 `KERN-005`（spec/02-kernel.md L293），`presentation_defaults` 的 `host.` 引用失效却无任何诊断（RFC 全文只给了 PRES-MERGE-001，L100）。连 registry 示范文件自己都引用了示例实体没有的字段（crud.yaml L117-128 引用 email/vip_*，而 L259-261 的示例宿主只有 name/phone）。→ GAP-0011-6。

### 场景 B：「VIP 时显隐补充分组」（零配置侧）

```yaml
default_groups:
  - id: vip_section
    fields: [host.vip_level, host.vip_note]
    interaction: conditional-reveal
    interaction_params: { binding: vip_requires_level, effect: reveal }
```

单个实体写在 user PS 里没问题（§5.4 L212-222）；但这段挂在 **crud 模式级** defaults 上时，`binding: vip_requires_level` 要求**每一个**crud 宿主实体都恰好声明同名约束——§4.1 只为字段设计了 `host.` 通配（L134），约束名没有对应的通配/挂点规则。模式级默认交互在起草形态下不可泛化。→ GAP-0011-3（blocking）。

### 场景 C：管道/看板形态开箱可用

Pipedrive 的核心工作界面是 Deal 看板（PD-20「Pipeline=有序 Stage 容器」，pipedrive.md L25；Odoo 同构 OD-22，odoo.md L33）。lifecycle 阶段推导看板列是「零配置就可用」的标杆场景，但：§3.5 允许集（L118）只有列表列序/表单字段序/强调/分组/交互绑定引用；PS v0 `views.kind` 只有 `list|form`（PRESENTATION.md L223；00-decisions.md L143-146 确认 detail/dashboard 未纳入）；INTERACTION.md §3.4 L258 把 kanban 明确逐出交互库、§7.6（L488）仍是开放问题。本 RFC 的默认层级对这个形态**既不承接也不转述落点**。→ GAP-0011-5。

## 3. 个性化需求走一遍

### 个性化 1：同一对象按记录类型给不同布局（SF-04）

Salesforce Record Type 按记录子类型差异化页面布局（salesforce.md L14，SF-04 归类 Gap）。按本 RFC：presentation 维护人可在 user PS 声明多个视图（`views[]` 复数，PRESENTATION.md L217-228），这步有落点；但「哪个主体/哪个子类型进入哪个默认视图」的**选择轴不存在**——优先级链（L105）只有 user/pattern/hint 三层，没有角色/子类型/端维度，且 RFC §8（L275-279）没有把它列入后续工作。PRESENTATION.md §1 L40 自己把「同一实体为销售与财务提供不同默认视图」列为立论动机（§7 开放项 1、7，L308/L314）。RFC-0011 声称收口呈现层空白却绕过了动机的另一半。→ GAP-0011-2（blocking）。受控扩展落点：user PS 多视图 + 未定义的选择器。

### 个性化 2：字段分组同时是授权单位（EN-31 / WD-30）

ERPNext Permission Level 0-9 给字段分组配读写（erpnext.md L38）、Workday 安全域按分组授权（workday.md L42）。本 RFC 的 `default_groups` 与之边界清楚——§3.5（L116-119）明文 MUST NOT 改权限，分组仅呈现——这是**正确的收敛**，与 D-37「藏列不等于授权」一致。落点：呈现分组在本 RFC，授权分组在 field-security（enforcement 语义 EN-31 应归它管）。遗留摩擦：两套「分组」词汇无互指声明，易被误读为同一机制（minor，并入 GAP-0011-8 词汇条目）。

## 4. 缺口清单

| ID | 严重度 | 业务场景 | 现状为何不行（证据） | 四条内核下的收敛方向 | 影响的 spec/pattern/registry 文件 |
|----|--------|----------|----------------------|----------------------|-----------------------------------|
| GAP-0011-1 | blocking | 同一实体叠加 crud + lifecycle + tree（EN-20/SN-05/OD-05 均要求组合），各 Pattern 都带 `presentation_defaults` | §3.4 优先级链（L104-112）只排了 user/默认/hint 纵向三层；两个 Pattern 默认同时设 `default_list_columns` 谁赢、键是否并集/覆盖，全文无一句；也无冲突诊断码（横向合并只 RFC-0010 也没这条，见 cross_cutting） | 在 §3 补一条横向规则：同键先到先得报错、异键并集，复用「冲突即错误」纪律（INTERACTION §5 规则 3），以数据表形式写死，不加编译逻辑 | spec/03-patterns.md（L262-279 摘要同步）、patterns/registry/lifecycle.yaml、tree.yaml（当前均无 presentation_defaults 段） |
| GAP-0011-2 | blocking | 销售/财务/移动端的同一实体默认视图不同（PRESENTATION §1 L40；SF-04 L14；WD-31 L43） | 选择轴缺位且未 defer：§7 L7 声称收口空白，§8 L275-279 无此项；user PS 多视图能声明、不能绑定 | 明确本 RFC 范围声明（不承诺角色轴），并把「视图选择维度」立项进 §8：优先落 user PS 的 `views[].applies_to` 型声明词，而不是新层 | theory/PRESENTATION.md §7（开放项 1/7 需指针回指）、spec/appendix-b X6 |
| GAP-0011-3 | blocking | 模式级默认「按规则显隐补充区」在任意 crud 实体开箱可用 | `binding` 需点名宿主实体上的约束（§4.2 L167），`host.` 通配只覆盖字段（L134）；示范 binding（L163/L221、crud.yaml L131）在绝大多数宿主上解析必败 | 二选一写死：模式级 defaults 禁止 binding（交互绑定只许出现在 user PS/实体旁注），或为约束名设计 `host.` 级通配挂点；倾向前者——模式级该沉淀的是纯结构默认，规则天然属实体 | patterns/registry/crud.yaml（L126-131 示范须重写）、patterns/interaction/conditional-reveal.yaml |
| GAP-0011-4 | blocking | 审计「默认呈现住在哪层」时得到两个相反答案 | §3.1（L56-71）要求把含 emphasis/compose/groups 的默认 Expand 进 normalized BIR；PRESENTATION.md §2 表 L69 禁止 BIR 携带列组合/强调/布局，§6（L292-303）迁移方向相反——同一语义二处真值且口径冲突（同一条 MUST 不得双写） | 按内核「双 IR 互不污染」：registry defaults 应旁路 Expand，直接投影 `presentation.default.yaml`（BIR 只当符号表校验引用），§3.1 图上「normalized BIR 中间真相」节点删除；需 owner 先裁（见 escalation 2） | theory/PRESENTATION.md §2/§6、spec/02-kernel.md（L255-260 hint 边界）、schemas/business.ir.schema.yaml |
| GAP-0011-5 | major | 看板/详情/时间线/行内编辑/批量栏/筛选排序默认「零配置可用」（PD-20/22、OD-22/40、SN-33 场景） | §3.5 允许集封闭且只覆盖列表/表单/分组/强调；详情无 `default_*` 键；筛选排序默认无落点（crud.yaml proposed `query_intents` L104-107 只声明能力面、RFC 未接）；INTERACTION §3.4 L258 把看板逐入受控扩展 | 允许集要么显式声明「v1 仅 list/form，其余走受控扩展并计入 BOSE §6」并给出转接口径，要么增补 `default_detail_blocks`/`default_query_defaults` 类键；把 query_intents（排序/筛选默认）与 presentation_defaults 的关系写进 §7 接力表 | patterns/registry/crud.yaml、theory/PRESENTATION.md §7、docs/patterns/crud.md（L79-87） |
| GAP-0011-6 | major | 第二个实现者想按本文验收「默认解析失败会报什么」 | spec/08 §4.2（L80-95）要求的九节中缺 Corpus evidence、Alternatives、Pattern vs Kernel、Migration、Test plan 五节；§3.3「规划中」无 manifest；仅新增 PRES-MERGE-001 一个码，而 host. 字段引用失效、未注册 interaction 名、非 form 宿主挂规则绑定（PRES-015 口径在 theory 不在本 RFC）、多 Pattern 默认冲突全部静默交给实现 | 补 §10 测试计划（三路合并 golden + 上述四个负例码），诊断统一 PRES- 前缀登记进 code-mapping；语料条目用 PD/OD/SF/EN/WD/SN 编号回指 | spec/07-conformance.md §4、docs/planning/integrate-sc-mini/code-mapping.md（L352-361） |
| GAP-0011-7 | major | BM 变更后重编译，用户删除的列不得复活（§3.3 L87-96 承诺） | 三路合并的 base=「上一次生成的默认 PS」，但 §3.2 三文件表（L75-79）没有 base 快照的落盘位置/格式/失效规则——base 不持久则「删除不复活」不可兑现，等于实现自己决定 | 增补第四文件（如 `presentation.default.prev.yaml`）或声明 base 取自 git 制品；一句话即可，但要写死 | schemas/presentation.spec.schema.yaml（伴随物清单）、RFC §3.2 |
| GAP-0011-8 | minor | 同一概念三个命名域；维护人按 RFC 找不到权威文件 | §4.1 L150 自认 registry 键 `default_list_columns` vs schema 键 `columns` vs BIR `list_columns` 三域并存但无映射表；§9 术语表（L289）把 `host.` 字段通配与 `host.label`/`host.list_columns` 属性混列；同语义 MUST（优先级链+维护人分工）在 RFC §3、spec/03 L262-279、docs/patterns/crud.md L201 写三遍，违反「一份定义」默认判错 | 命名域映射表放进 §9；两处摘要改为指针（摘要+链接），正文唯一真源留 RFC，accepted 后按 08 §4.2 收口进 spec | spec/03-patterns.md、docs/patterns/crud.md、spec/00-conventions.md §3.2 |
| GAP-0011-9 | minor | 维护人打开 RFC 引入的物理载体目录，发现文件形态对不上草案 | §5.3 草案形态（name/level/class/params/effect.source／target，L190-202）与已存在的 patterns/interaction/conditional-reveal.yaml（slots+Legacy alias、source_placeholder、无 class 三分字段、注释枚举 reveal/hide/editable）不一致；载体目录 patterns/presentation/layout.yaml 存在但 RFC §5.2 载体清单（L181-184）从未登记；conditional-reveal.yaml L5 注释指向不存在的 docs/patterns/INTERACTION.md | 以 theory/INTERACTION.md §2.3.1 为唯一形态权威重写草案节，把 patterns/presentation/ 纳入 §5.2 载体清单并声明 layout.yaml 的 5-mode 闭集承接关系 | theory/INTERACTION.md §2.3.1/§9.5、patterns/presentation/layout.yaml、patterns/interaction/conditional-reveal.yaml |

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠，不裁决：

- **RFC-0010**：共享「BIR hint 与 PS 优先级」。RFC-0010 §6.3（L152）两级口径「PS 优先」；本 RFC §3.4 插入 pattern 默认成三级，但多 Pattern 同键冲突（GAP-0011-1）超出 RFC-0010 已定范围，属本 RFC 单方新增、未回写 RFC-0010。
- **theory/PRESENTATION.md**：默认值载体冲突（GAP-0011-4，boundary-overlap）；其 §7 开放项 1/7 与本 RFC「收口空白」的 Closes 声明存在范围口径差（escalation 3）。
- **spec/03-patterns.md（L262-279）**：已吸收本 RFC 摘要并沿用了「layout 归 PS 管辖」旧口径，与本 RFC §5.5 修订后口径分叉（terminology-drift）——同文两读（§1 L37 vs §5.5 L237）。
- **patterns/registry/crud.yaml / patterns/interaction/conditional-reveal.yaml**：registry 残留旧 `condition` 形态（D-37 已记「本轮不改」，不重开，仅提风险）；交互文件的 PAT-004 用法与 PRES-013 口径撞码，且违反 docs/patterns/pattern-implementation.md L70「禁止新增 PAT-004 用法」的既有纪律。
- **ADR-0001 / 00-decisions §8**：三分法、binding、advisory、layout/split-pane 分工均按 D-37 接受口径同步修订，本 RFC 未重开任何已裁事项。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g6 · 基线提交 4fbfcf5 · 复核条目 22（front matter 9 / 缺口 9 / 抽样 4）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | fm-claim1 crud.yaml 旧 condition | duplicate-definition | 成立 | crud.yaml L129-131 `interaction_params.condition: "host.type == 'vip'"`；RFC L163 已改 `binding` | 无改动 |
| 2 | fm-claim2 BIR 承载默认值 | boundary-overlap | 部分成立 | PRESENTATION L69 禁区「列组合、强调、布局、组件名」✓；但 §3.5 L118 允许集不含 compose，compose 列在 §4.1 L141-144 | 已改论断 |
| 3 | fm-claim3 layout 归属两读 | terminology-drift | 成立 | RFC L37、L278「归 PS 管辖」vs L237「原子壳容器族」；spec/03 L277 用旧口径；INTERACTION L641-647 容器族 | 无改动 |
| 4 | fm-claim4 交互诊断码/命名域 | duplicate-definition | 成立 | conditional-reveal L51、L84-96 用 PAT-004/005/006；L5 指向 docs/patterns/INTERACTION.md（该文件不存在）；L6 注释枚举 reveal/hide/editable；INTERACTION L164 为 PRES-013/024/015；RFC L100 只新增 PRES-MERGE-001 | 无改动 |
| 5 | fm-claim5 与 RFC-0010 优先级 | boundary-overlap | 成立 | RFC-0010 L152 两级；本 RFC L104-112 三级 | 无改动 |
| 6 | esc1 registry 旧形态 / D-37 | 成立 | 成立 | DECISION-JOURNAL L1136「仍用 condition」、L1141「本轮不改该文件」；RFC L251 指向该文件 | 无改动 |
| 7 | esc2 00-decisions §8 只管管线 | 成立 | 成立 | 00-decisions L175-181 只有 `PS Load → Interaction Expand → DP Derive…`，未裁 defaults 物理载体 | 无改动 |
| 8 | esc3 Closes 范围名不副实 | 成立 | 成立 | RFC L7 Closes 声称收口；PRESENTATION L308（开放项 1 角色轴）、L314（项 7 Target-local）；RFC §8 L275-279 未列 | 无改动 |
| 9 | esc4 钉钉语料缺位 | 成立 | 成立 | corpus/systems/ 12 个文件中 dingtalk／钉钉／宜搭 0 命中；corpus/README.md L33 已把「钉钉宜搭／简道云」列为扩样候选 | 无改动 |
| 10 | GAP-0011-1 blocking | 多 Pattern 同键无规则 | 成立 | RFC 全文「多个 Pattern／并集」0 命中；INTERACTION L454 规则 3「冲突即错误」可复用 | 严重度保持 |
| 11 | GAP-0011-2 blocking | 角色/多端选择轴缺位 | 部分成立 | 立论动机句在 PRESENTATION L40（L41 为空行）；轴缺位与未 defer 成立（L105、L275-279） | 已改行号 |
| 12 | GAP-0011-3 blocking | 模式级 binding 不可泛化 | 部分成立 | 示范 binding 在 RFC L163、L221；L262 是 §7 表头；`host.` 通配仅字段（L134） | 已改行号 |
| 13 | GAP-0011-4 blocking | 默认值两处真值 | 成立 | RFC L56-71 经 normalized BIR；PRESENTATION L69 禁 BIR 带强调/布局、L292-302 迁移方向相反 | 严重度保持 |
| 14 | GAP-0011-5 major | 看板/详情默认缺位 | 成立 | RFC L118 允许集闭合；INTERACTION L258 逐出 kanban、L488 开放项 6；crud.yaml L104-107 `proposed_query_intents` | 无改动 |
| 15 | GAP-0011-6 major | 九节缺五 / 诊断不全 | 部分成立 | spec/08 L80-95 九节；缺 Corpus evidence／Alternatives／Pattern vs Kernel／Migration／Test plan ✓；「仅 PRES-MERGE-001 一个码」须读作「仅新增」（§0 另复用 PRES-048） | 已改论断 |
| 16 | GAP-0011-7 major | base 快照无落盘 | 成立 | RFC L87-96 base=上次默认；L75-79 三文件表无 prev 文件 | 无改动 |
| 17 | GAP-0011-8 minor | 三命名域/重复 MUST | 成立 | RFC L150 自述三域；L289 混列；同一 MUST 见 RFC §3、spec/03 L262-279、crud.md L201 | 无改动 |
| 18 | GAP-0011-9 minor | 载体形态对不上 | 部分成立 | layout.yaml 存在（166 行）且 RFC L181-184 未登记 ✓；但其注释只引「INTERACTION.md §9.5」（L159）；指向不存在的 docs/patterns/INTERACTION.md 的是 conditional-reveal.yaml L5 | 已改论断 |
| 19 | 抽样：场景 A crud 示例引用不存在字段 | 成立 | 成立 | crud.yaml L117-128 引 email／vip_*，示例宿主 L259-261 仅 name／phone | 无改动 |
| 20 | 抽样：场景 B 约束名无通配 | 成立 | 成立 | RFC L134 只给字段 `host.` 通配；L163 要求约束名同名 | 无改动 |
| 21 | 抽样：场景 C kind 枚举行号 | PRESENTATION L224 | 部分成立 | `kind: list` ／ `form` 枚举行在 PRESENTATION L223（L224 是 `columns?`）；00-decisions L143-146 确认 detail／dashboard 未纳入 | 已改行号 |
| 22 | 抽样：spec/03 摘要沿用旧口径 | 成立 | 成立 | spec/03 L277 原文「属 presentation 的 layout 维度，归 PS 管辖」 | 无改动 |

本节小结：成立 16 / 部分成立 6 / 不成立 0；verdict 保持 not-expressive，理由：四条 blocking（GAP-0011-1/2/3/4）证据均成立，其中 GAP-0011-4 与 theory/PRESENTATION.md 的直接冲突实测存在。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
