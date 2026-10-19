---
audit: rfc-audit-2026-10-18
rfc: RFC-0010
title: "Lookup Expansion · Enrichment (X5) · Presentation Spec Wiring (X6)"
status_in_index: "draft（X5）/ scope-bounded（X6）（docs/rfcs/README.md:24）"
verdict: pass-with-gaps
scores: {D1: 3, D2: 4, D3: 3, D4: 2, D5: 3, D6: 3}
blocking_gaps: [GAP-0010-1, GAP-0010-2]
corpus_checked: [corpus/systems/dolibarr.md, corpus/systems/odoo.md, corpus/systems/salesforce.md, corpus/systems/servicenow.md, corpus/systems/erpnext.md, corpus/systems/pipedrive.md, corpus/systems/medusa.md, corpus/systems/saleor.md]
spec_checked: [spec/02-kernel.md#4, spec/02-kernel.md#3.3, spec/level-2-profile.md#1, spec/04-expressions.md#computed, spec/appendix-b-open-decisions.md#7, docs/patterns/lookup.md, patterns/registry/lookup.yaml, schemas/presentation.spec.schema.yaml, theory/PRESENTATION.md, theory/DATA-PROJECTION.md]
cross_cutting_claims:
  - with: RFC-0005
    topic: on_delete 合法空间与诊断编号
    this_rfc_says: "§6.1 L118-119：on_delete ∈ {restrict, set_null, cascade, orphan}，违反触发 KERN-REL-02"
    other_says: "RFC-0005 L165：delete_behavior ::= restrict | set_null | cascade（无 orphan）；L232 只有 KERN-REL-001，全档无 KERN-REL-02"
    kind: duplicate-definition
  - with: RFC-0013
    topic: orphan 归一与 on_delete 语义归属
    this_rfc_says: "§6.1 L120：orphan = 允许悬空（FK 置 NULL）"
    other_says: "RFC-0013 L8/L113：本 RFC §6.1 被其 Amends；orphan ≡ set_null 历史别名，新 BIR 写 orphan 报 PAT-002"
    kind: terminology-drift
  - with: patterns/registry/lookup.yaml
    topic: filter / display_i18n / code_field 参数状态
    this_rfc_says: "§6.1 L117：display_i18n / code_field 已升 proposed；L121：SN-06 候选集过滤为未来项（不在 L2）"
    other_says: "lookup.yaml L84-92/L228：filter 已是 core 参数（tier-1，「now core」）；L65-82：display_i18n / code_field 在 params（core）；L29-31：on_delete 仅 {restrict, set_null}"
    kind: terminology-drift
  - with: docs/patterns/lookup.md
    topic: Expand 职责归属（强度缺省投影）
    this_rfc_says: "§6.1 L111-121 把 catalog 角色 / FK 列 / on_delete 声明收口为 Pattern Expand 正文"
    other_says: "lookup.md L235：on_delete 语义收口到消费边、由 Kernel 统一处理；强度缺省投影是 Kernel 缺省行为（RFC-0005），不是 lookup Pattern Expand 职责"
    kind: boundary-overlap
  - with: RFC-0011
    topic: 呈现优先级链
    this_rfc_says: "§6.3 L152：BIR list_columns/form_fields（hint）与 PS 冲突时 PS 优先"
    other_says: "RFC-0011 L105：三级链 user PS > pattern presentation_defaults > BIR hints"
    kind: boundary-overlap
  - with: theory/PRESENTATION.md
    topic: PS 形态与 Enrichment 形状的真值载体
    this_rfc_says: "§6.2 L129-134 Enrichment 含 discriminator?；§6.3 L154 声明 PS 形态由 theory/PRESENTATION.md 维护"
    other_says: "spec/02-kernel.md L281 的 Enrichment 无 discriminator；theory/PRESENTATION.md L223 仍写 kind: list | form，而 schemas/presentation.spec.schema.yaml L85/L104 已有 path/api、L484-509 已有 includes（depth≤5，PRES-PROJ-004）"
    kind: terminology-drift
owner_escalations:
  - 多跳展示列的归属（PS includes→列绑定 vs L3 multi-hop CEL computed vs 平铺字段）没有任何既有裁定给出唯一落点；theory/DATA-PROJECTION.md L270 仍把它登记为开放问题，需 owner 拍板，审查者不自决。
  - 展示格式/空值回退词法进 PS v1 封闭属性集还是永久归 Renderer：theory/PRESENTATION.md L70 只列禁止项（CSS／像素／组件库专名／任意 JS／权限规则／DTO 手写），未裁定可移植格式归属；涉及与 RFC-0017/0023 的分工声明，跨 RFC 需 owner。
  - RFC-0013 L222 已安排「RFC-0010 §6.1 加修订注记」但正文未回改；勘误与 D2 二分诊断（本条不重开 2026-10-02 裁定，只登记滞后）落回 RFC-0010 正文的批次由 owner 定时。
evidence_confidence: high
verified: {by: verify-g6, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 21, corrected: 6, verdict_changed: false}
---

# RFC-0010 表达力审查

## 1. 一句话结论

lookup 单跳展示与字典治理的默认路径已可用、X6「PS 不进 Kernel」的边界判断干净可投产；但**多跳关联取字段（订单→客户→行业）在本 RFC 三条链路里没有任何声明落点**（GAP-0010-1），**§6.1 的 on_delete 枚举与诊断码同已 accepted 的 RFC-0005、registry 实现形成多套真值**（GAP-0010-2），另有展示格式/回退词法缺位与口径滞后四条 major——判 `pass-with-gaps`，两条 blocking 收口前不宜作为该域投产依据。

## 2. 常用需求走一遍

**场景 A｜字典付款条件 + 单据列表显示名称（DL-06/OD-07 收敛形态）** —— 顺畅。
按 RFC-0010 §6.1（L114-117）+ docs/patterns/lookup.md L61-79（示意）：

```yaml
- name: PaymentTerm
  display: name
  patterns: [crud, { name: lookup, params: { display_field: name, on_delete: restrict } }]
- name: Quote
  fields: [ { name: payment_term, type: reference, target: PaymentTerm } ]
```

display 解析有歧义即报错（registry/lookup.yaml L121-122），FK 列由 X5 标定（RFC L116），默认参数即可用。⚠️ 但 §6.1 教的 `cascade`/`orphan` 写法实现直接拒绝（internal/pattern/lookup.go L63-66 只许 restrict/set_null）——见 GAP-0010-2。

**场景 B｜订单列表一列显示「客户所属行业」（Order→Customer→Industry）** —— 写不出来。
真实写法（示意）需要列引用非自有字段：

```yaml
views:
  - id: order.list.default
    kind: list
    columns: [ { name: number }, { name: customer.industry.name } ]   # 无处安放
```

现状：PS 列 `name` 只收 BIR 自有字段名（schemas/presentation.spec.schema.yaml L145；theory/PRESENTATION.md L245-248 `MUST ∈ entity.fields`）；compose `parts` 同限（L156）；X5 `display_fields` 只登记 catalog 单字段（RFC L132）；BIR computed 在 L2 禁止成员遍历与聚合（level-2-profile.md L63-71、L18-19）；ViaChain 多跳被 RFC-0022 明确限定在 reporting.dimensions[].via（分析轨），不供展示。RFC-0010 的 §11（L228-231）也没把「关联消费/多跳列」登记为开放项——**该域最高频的展示需求之一只能靠平铺冗余字段绕过（数据两份、会漂移）**。落点线索：schema 已有 `include_entry`（L484-509，relation/fields/depth≤5/PRES-PROJ-004），但「include.fields → 列/预填绑定」的形态不在 RFC-0010 任何一节。→ GAP-0010-1（blocking）。

**场景 C｜金额列按区域显示币种、日期样式、空值占位** —— 写不出来。
列属性封闭集只有 name/label/kind/parts/format/emphasis（schema L143-163）；`format` 仅是 compose 拼接模板（「{name} · {level}」），空 parts 渲染语义未定义；货币/日期/截断/占位符无任何挂点。RFC-0017 的 `numeric.rounding` 是业务舍入（02-kernel L342），RFC-0023 §6.7 闭集是存储 layout（RFC-0023 L359），都不管展示；RFC-0007 只覆盖译文。→ GAP-0010-4（major）。

## 3. 个性化需求走一遍

**机制 1｜ERPNext fetch_from：引用带出远端字段进表单（EN-03，erpnext.md L13，与 OD-08 related 同构，odoo.md L18）。**
能否走扩展点：registry 词表（filter/archive，lookup.yaml L84-106）覆盖不到「字段值沿路径流入另一字段」；受控扩展的命名扩展点/Declared Service（docs/extension-mechanism.md L151、L217）是脚本兜底，非声明层；唯一可声明形态是 BIR computed——L2 禁多跳（level-2-profile L63-71），L3 的 multi-hop CEL 在 out-of-scope 清单（L18-19）。结论：个性化需求要等「Expression 多跳」或「PS includes 绑定」二选一被裁定，RFC-0010 两者都没接——D3 只能给受控扩展兜底留分。→ 计入 GAP-0010-1 收敛方向。

**机制 2｜ServiceNow Reference Qualifier 二三级动态过滤（SN-06，servicenow.md L16）+ Salesforce 公式仅沿 Lookup 向父遍历（SF-10，salesforce.md L22）。**
第一级已有受控落点：registry core 参数 `filter` + tier-1 封闭校验（lookup.yaml L84-92、L205-206、PAT-INV-002）；二三级按 pattern 文档留给 Expression/Escape（docs/patterns/lookup.md L113-119、L233）——路径清晰。但 RFC-0010 §6.1 L121 仍写「候选集过滤是未来项（不在 L2）、默认返回全部目标行」，与 registry/pattern 文档的现行口径不同步。→ 计入 GAP-0010-7（minor）。

**旁证（未引用系统清点）**：MD-08 区域币种上下文（medusa.md L20）、SA-02 Channel 钉死币种（saleor.md L14）、PD-06 16 种字段类型含 monetary/daterange（pipedrive.md L16）、EN-10「布局进字段序列是反面教训」（erpnext.md L20）——均落在 GAP-0010-4 / GAP-0010-1 所述缺口，无新增机制可推翻本判定。

## 4. 缺口清单

| ID | 严重度 | 业务场景 | 现状为何不行 | 四条内核下收敛方向（改数据/词汇表优先） | 影响文件 |
|----|--------|----------|--------------|------------------------------------------|----------|
| GAP-0010-1 | **blocking** | 订单列表/表单显示客户·行业等多跳字段（EN-03、OD-08、SF-10；Odoo/ERPNext 列表点路径列是原生高频能力） | PS 列与 compose 限自有字段（schema L145-156；theory L245-248）；X5 只登记 catalog 单 display（RFC L132）；L2 computed 禁多跳/聚合（level-2-profile L63-71/L19）；ViaChain 归 reporting（RFC-0022 L42/L224-225）；§11（L228-231）未登记 | 不改 RFC 立场，只**收敛真值**：把「include/路径消费 → 列与预填绑定」钉为唯一落点候选（schema 已有 include_entry L484-509），在 RFC-0010 勘误节登记为 X6 残余项并指向 DATA-PROJECTION §7（L270），禁止各 Target 以平铺字段各自消化 | theory/PRESENTATION.md、schemas/presentation.spec.schema.yaml、spec/level-2-profile.md |
| GAP-0010-2 | **blocking** | 建模者按 §6.1 给字典引用写 `on_delete: cascade`/`orphan` | §6.1（L118-120）四值枚举 + KERN-REL-02（L119）；RFC-0005 accepted 只有三值 + KERN-REL-001（L165/L232）；registry/实现只有两值（lookup.yaml L29-31；lookup.go L66）；RFC-0013 定 orphan≡set_null（L113）；KERN-REL-02 编号不存在 | 不新增编译分支：RFC §6.1 勘误为「指向 RFC-0013 统一枚举 + Kernel 按 strength 门控」，Pattern 正文只留 {restrict, set_null} 增量；诊断码以 codes.go 账本为唯一登记处，RFC 不复写编号 | RFC-0010 §6.1/§10.1、spec/02-kernel.md §2.5.1/§5、patterns/registry/lookup.yaml |
| GAP-0010-3 | major | finance 可读、sales 不可读的字段被 sales 页面列消费 | RFC L153 仍写单刀切「被授权排除 → PRES-PROJ-001」；2026-10-02 D2 裁定并已实现二分：无角色可读才 error，有角色可读 → 保留+运行时过滤+PRES-PROJ-008 warning（projection.go L170-231；schema L16-17；codes.go L410-419）；appendix-b L242 同旧 | **不重开裁定**：RFC §6.3 第 4 条与 §8 改为指向诊断账本（codes.go + schema 头注），删除自写语义——一份定义 | RFC-0010 §6.3/§8、spec/appendix-b-open-decisions.md §7、theory/PRESENTATION.md §3 |
| GAP-0010-4 | major | 列表金额按区域出币种/千分位、日期样式、长文本截断、空值显示「—」（MD-08、SA-02、PD-06；「统计排除/存量保留」同款跨层分工见 lookup.md L121-127） | PS 列无展示格式词法与空值回退属性（schema L143-163：`format` 仅 compose 拼接模板）；空 parts 渲染语义未定；RFC-0017 管业务舍入、RFC-0023 §6.7 管存储 layout、RFC-0007 管译文，展示格式悬空 | 在 theory §7 增设「可移植展示格式词法」条目并定唯一归属（PS v1 封闭属性集，或显式永久归 Renderer/主题包——二选一，不许两处各写一半）；不改 Kernel | theory/PRESENTATION.md §5/§7、schemas/presentation.spec.schema.yaml |
| GAP-0010-5 | major | 同一 BIR 面向 Dolibarr（fk_* / llx_c_*，DL-06）与文档型/事件存储 Target | §6.2 把 `discriminator?`（单表继承存储词法，L130）、name 单数化 MUST（L139）、`<target>_<id>` 命名默认（L116）钉进 Kernel 规范正文——一份 Target 惯例上升为 Kernel 缺省；「多 Target 物理形态差异」自认后续细化（L229） | Kernel 只保「Enrichment MUST 可序列化/可审计」的抽象形状（此点保留，是本 RFC 净贡献）；物理命名规则下移为 Target 侧词汇表/模板函数（extension-mechanism §2 registry 机制 L65-82），Kernel 缺省降级为参考实现约定 | spec/02-kernel.md §4、RFC-0010 §6.2 |
| GAP-0010-6 | minor | 列表 200 行 × 关联字段取数的 N+1 治理 | 单跳靠 Backend join（X5 标定 FK）成立；关联批量语义依赖 DP「受约束 Include、禁止无界展开」（DATA-PROJECTION L99-104），但 §6.3 收口条款未指向该约束，也未把「逐行回查退化」定为诊断 | §6.3 加一句指针：关联消费 MUST 经 Derive DP Pass 派生（深度上限诊断 PRES-PROJ-004 已在码表），不新增编译逻辑 | RFC-0010 §6.3、theory/DATA-PROJECTION.md |
| GAP-0010-7 | minor | 读 RFC 判断「候选集过滤现状」 | §6.1 L121/§8 L183 说 SN-06 未来项、L3 仍 Unspecified；registry 已 core（lookup.yaml L84-92/L228）、实现已解析（lookup.go L35）；pattern 文档 yet 写 proposed（lookup.md L110-119/L245）——三处三个状态词 | 勘误以 registry+实现为现状、pattern 文档与 registry 统一状态列词汇；proposed→core 的升格裁定本身不在本报告重开 | RFC-0010 §6.1/§8、docs/patterns/lookup.md、patterns/registry/lookup.yaml |

## 5. 与相邻 RFC 的关系

只陈述 front matter 已登记的交叠，不裁决：

- **RFC-0005**（accepted）：`on_delete` 合法空间与 `KERN-REL-*` 编号在两文档中口径不同（RFC-0005 L165/L232 vs RFC-0010 L118-119）。
- **RFC-0013**（draft）：其 L8/L113/L222 明确 Amends RFC-0010 §6.1（orphan 归一、on_delete 归消费边）；RFC-0010 正文与 docs/patterns/lookup.md L235 的 Expand 职责表述并存，待 owner 定时回写。
- **RFC-0011**（draft）：优先级链两级 vs 三级（本 RFC L152 vs RFC-0011 L105）；RFC-0011 L112 自称与 RFC-0010「接力」，汇总轮再判。
- **RFC-0022**（accepted）：多跳 ViaChain 被限定于 reporting 维度（RFC-0022 L42/L206 否决 CEL 路径、L224-225 双 via 合并），展示侧因此无路径可借——GAP-0010-1 的边界事实，非冲突。
- **RFC-0016**（accepted）：endpoint 身份键 `(resource, path)` 与其批次 3「路径映射归 target 词汇表」（L16）划出的方向，与 schema 新增 view.path/api（L85/L104）共同构成「路由词法离 Kernel 多远」的同一边界问题，交汇总轮对表。
- **theory/PRESENTATION.md + schema**：RFC-0010 指定的 PS 真值载体（L154）自身滞后于已实现 schema（kind 枚举、includes、PRES-PROJ-008），本 RFC 的 scope-bounded 关闭状态描述（L150-154）随之失真。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g6 · 基线提交 4fbfcf5 · 复核条目 21（front matter 9 / 缺口 7 / 抽样 5）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | fm-claim1 RFC-0005 on_delete/KERN-REL | duplicate-definition | 成立 | RFC-0005 L165 `delete_behavior ::= restrict／set_null／cascade`；全文 `orphan` 0 命中、`KERN-REL-0*` 5 处全为 001；RFC-0010 L118-119 四值+KERN-REL-02（全仓仅 RFC-0010 自述 1 处，无定义） | 无改动 |
| 2 | fm-claim2 RFC-0013 orphan 归一 | terminology-drift | 成立 | RFC-0013 L8（Amends RFC-0010 §6.1）、L113「orphan ≡ set_null」、L222（加修订注记） | 无改动 |
| 3 | fm-claim3 registry 参数状态 | terminology-drift | 成立 | lookup.yaml L21 `params:` 起；L65 display_i18n、L74 code_field、L84-92 filter；L228-229「now core」/`status: core`；L29-31 两值 | 无改动 |
| 4 | fm-claim4 lookup.md L235 Expand 职责 | boundary-overlap | 成立 | lookup.md L235 原文「on_delete 语义收口到消费边，由 Kernel 统一处理」 | 无改动 |
| 5 | fm-claim5 优先级两级 vs 三级 | boundary-overlap | 成立 | RFC-0010 L152「PS 优先」；RFC-0011 L105 三级链 | 无改动 |
| 6 | fm-claim6 PS 形态载体 | terminology-drift | 部分成立 | 02-kernel L281 无 discriminator ✓；PRESENTATION kind 枚举行在 L223（L222 是 `entity:`）；schema L85 `path:`、L104 `api:`、L480-508 include_entry（depth≤5、PRES-PROJ-004） | 已改行号 |
| 7 | esc1 DATA-PROJECTION 开放项 | 成立 | 成立 | DATA-PROJECTION L270 开放问题 1（includes 是否进 PS v1） | 无改动 |
| 8 | esc2 PRESENTATION L70 未裁格式归属 | 成立 | 部分成立 | L70 禁止项为六类（CSS／像素／组件库专名／任意 JS／权限规则／DTO 手写），非「只禁 CSS/像素」；「未裁可移植格式」部分成立 | 已改论断 |
| 9 | esc3 RFC-0013 L222 未回改 | 成立 | 成立 | RFC-0013 L222 要求「各加修订注记」；RFC-0010 正文无该注记 | 无改动 |
| 10 | GAP-0010-1 blocking | 多跳展示列无落点 | 成立 | includes 仅有 DP 消费（projection.go L254-255），列名仍限自有字段（schema L145；PRESENTATION L246），templates/ 与 internal/render/ 对 Include 0 命中 | 严重度保持 |
| 11 | GAP-0010-2 blocking | on_delete 多套真值 | 成立 | RFC-0010 4 值 / RFC-0005 3 值 / lookup.yaml L31 2 值 / lookup.go L64 2 值；KERN-REL-02 全仓 1 命中无定义 | 严重度保持 |
| 12 | GAP-0010-3 major | 二分已实现、RFC 仍旧 | 成立 | projection.go L188、L218（仅 croppedSet 报 001）、L171-177（008 注释）；roles.go L159 发 008；codes.go L419；appendix-b L242 仍 001/002 | 无改动 |
| 13 | GAP-0010-4 major | 展示格式悬空 | 部分成立 | 行内「PS 列无 format/fallback 属性」与 §2C 自述「有 format」矛盾；schema L158-160 确有 `format`（compose 模板），缺的是格式词法/回退；列属性区间应为 L143-163 | 已改论断+行号 |
| 14 | GAP-0010-5 major | Target 惯例上升 Kernel | 成立 | RFC L130 `discriminator?`、L139 单数化 MUST、L116 `<target>_<id>`；extension-mechanism L65-82 registry 键机制 | 无改动 |
| 15 | GAP-0010-6 minor | 关联取数 N+1 | 成立 | DATA-PROJECTION L99-100（受约束 include／禁无界）；PRES-PROJ-004 登记于 codes.go L334 | 无改动 |
| 16 | GAP-0010-7 minor | 过滤状态三处三词 | 成立 | RFC L121/L183；lookup.yaml L228；lookup.go L35；lookup.md L110、L245（proposed） | 无改动 |
| 17 | 抽样：场景 A 歧义报错行号 | registry L102、L122 | 部分成立 | 解析/歧义检查在 lookup.yaml L117-122（L121 `ambiguous_existing_policy: error`、L122 `diagnostic: PAT-002`）；L102 属 archive 描述 | 已改行号 |
| 18 | 抽样：场景 B L2 禁遍历行号 | level-2-profile L45 | 部分成立 | L45 只要求 computed 配 `editable: false`；禁成员遍历在 L68-69，「聚合一档」见 L19 | 已改行号 |
| 19 | 抽样：场景 C 列属性区间 | schema L137-158 | 部分成立 | 列属性在 schema L143-163（emphasis 在 L161-163） | 已改行号 |
| 20 | 抽样：lookup.go 两值 + PAT-INV-002 | 成立 | 成立 | lookup.go L64 只许 restrict／set_null；codes.go L133「filter tier exceeds level 1」 | 无改动 |
| 21 | 抽样：多跳路径无替代 | 成立 | 成立 | RFC-0022 L42（落 reporting.dimensions[].via）、L206（否决 CEL 路径）；RFC-0010 §11 L228-231 无登记 | 无改动 |

本节小结：成立 15 / 部分成立 6 / 不成立 0；verdict 保持 pass-with-gaps，理由：两条 blocking（GAP-0010-1 无列绑定消费点、GAP-0010-2 四套 on_delete 真值）经实测均成立。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
