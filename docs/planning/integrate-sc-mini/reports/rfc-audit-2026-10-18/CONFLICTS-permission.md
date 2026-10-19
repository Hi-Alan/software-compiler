---
cluster: 权限·关系·作用域·词表（permission / relation / scope / vocabulary）
reports_reviewed:
  - RFC-0001-review.md
  - RFC-0002-review.md
  - RFC-0005-review.md
  - RFC-0006-review.md
  - RFC-0008-review.md
  - RFC-0009-review.md
  - RFC-0012-review.md
  - RFC-0013-review.md
  - RFC-0022-review.md
conflicts_total: 27                       # 25（§1 CONF-P-1…P-25）＋ 1（§5.1 CONF-P-26）＋ 1（§5.6 CONF-P-27）
verified: 25                              # 已裁定 13（11＋P-26＋P-27）＋ 需 owner 12
rejected: 2
needs_owner: 12                           # 与 §1 状态列同集（P-2/4/7/9/10/12/13/14/16/18/21/23）；§4 文字枚举另含 P-15，见 §5.4
revised: 2026-10-18 终检归口补记（`CONCLUSION-CHECK.md §2` 判定的漏网项 #4、#15 落本簇，新增 CONF-P-26；§2.9 的「四义」并案为五义）
audit: rfc-audit-2026-10-18
adjudication_authority: "spec/README.md §1.1（L30-41）：Level Profile → spec/ 正文 → 被 Profile 纳入的 accepted RFC；README 台账 L42/L44-49 的落点标记"
---

# 冲突台账 · 权限·关系·作用域·词表簇（CONFLICTS-permission）

口径定义：**verified** = 逐条回原文（docs/rfcs、spec/、patterns/registry、docs/patterns、conformance）核实行号与措辞成立；**rejected** = 核实后不成立；**needs_owner** ⊂ verified，指按 §1.1 权威顺序仍无法在文档层裁定、必须 owner 拍板的条目。
状态列只允许三种取值：`已裁定` / `需 owner` / `不成立`（§1 数字口径：已裁定 11 ＋ 需 owner 12 ＋ 不成立 2 ＝ 25；**含 §5 补记后为已裁定 12 ＋ 需 owner 12 ＋ 不成立 2 ＝ 26**）。
本轮只读、只汇总、只裁定，未修改任何 RFC / spec / registry / pattern / 他人报告。**终检归口补记（2026-10-18）同守此纪律：只在 §5 追加，§1 的 1–25 行原文一律保留。**

## 1. 冲突表

| ID | 主题 | 涉及文件与行号 | 各方口径（一句原话） | 类型 | 四条内核下的收敛方向 | 状态 | 影响 RFC |
|---|---|---|---|---|---|---|---|
| CONF-P-1 | 无 record-grant Pattern 时的默认可见性 | `spec/level-2-profile.md:99-101`；`spec/03-patterns.md:128`；`docs/rfcs/RFC-0001…:150-159` | Profile：「If no record-grant Pattern is declared, record permission is true.」／RFC §6.2：「记录级访问语义 **Unspecified**；Target MUST 在文档中声明默认」 | duplicate-definition | Profile 为第 1 权威 → allow-by-default 即现行法律；spec §3.2.1 L128 与 RFC §6.2 改为指向 Profile，删除 Target 自选默认的义务（否则重新造出 RFC L25 要消除的口径漂移） | 已裁定 | 0001, 0006 |
| CONF-P-2 | `effective` 合取式到底含哪几层 | `spec/level-2-profile.md:93-96`；`spec/03-patterns.md:115-121`；`RFC-0001:124-137`；`RFC-0006:153-159` | Profile：`effective = lifecycle_allows AND rbac_object_allows AND (ownership_grant OR rbac_wide_grant)`／RFC-0001：「分层合取在本 RFC 锁死」（无对象轴、无 partition 槽） | boundary-overlap | 对象轴（rbac_object_allows）在 RFC/spec 层式缺席＝同一公式两份文本 → 合一；「切分/合规类收紧轴」是否成为第四槽触及 X1 已闭合裁决（`appendix-b:192`）→ 只能 owner | 需 owner | 0001, 0006, 0002 |
| CONF-P-3 | 四份 RFC 自称 Level 2 MUST，Profile 却排除该域 | `RFC-0002:10,108,195`；`RFC-0009:9,178`；`RFC-0012:10`；`RFC-0001:148` ↔ `level-2-profile.md:15,18-21`；`spec/03-patterns.md:131-132,139-140,212`；`conformance/level-2/quote-to-cash/manifest.yaml:44-49` | RFC-0002：「下列条款对 Level 2 为规范性要求」／spec §3.2.2：「**Not included in BM Spec 0.3.0-rc.1 Level 2 Core**，不能据此声明当前 Level 2 能力」 | ordering-conflict | 台账 L48「Profile 外不得增加现行符合性要求」+ spec/README L40-41 已给出裁定 → 四处表头/§8 统一改「未来 Level 2；0.3.0-rc.1 Profile 外」；§6.1「包括但不限于」补版本限定 | 已裁定 | 0001, 0002, 0009, 0012 |
| CONF-P-4 | deny / 例外 / 收回 / 到期整体无落点 | `RFC-0001:175-177`；`level-2-profile.md:101`；`RFC-0002:115,234-243,264-268`；`RFC-0009:81,229`；`RFC-0012:129` | RFC-0001 §6.5：「显式 deny、临时收回、例外封锁 **不在本 RFC**」／Profile：「deny, except, and revoke constructs are forbidden」 | boundary-overlap | 三份审查不矛盾，是同一空白的三面；因 Profile 明文禁止，任何「收紧源」词表都必须走 Profile 版本演进 → 排期与归属（revoke RFC vs propagation 豁免参数）owner 定 | 需 owner | 0001, 0002, 0009, 0012 |
| CONF-P-5 | deny 形谓词归哪条诊断码 | `RFC-0001:146,183`；`spec/03-patterns.md:129,300` ↔ `RFC-0012:172,222-224` | RFC-0001 §6.6：「grant Pattern 参数/展开含 deny、except、revoke 形收紧语义 → `PAT-PERM-001`」／RFC-0012 §10.1：`predicate: "not (owner == current_user)"` → `PAT-002` | ordering-conflict | 现行法律 = spec §3.2.1 L129 → `PAT-PERM-001`；draft RFC-0012 若接，须在 accept 的同一批把 spec 该行改掉，禁止两码并存解释同一形状（一份定义） | 已裁定 | 0001, 0012 |
| CONF-P-6 | `PAT-PERM-002/003` 未进诊断总表 | `RFC-0001:184-185`；`spec/03-patterns.md:128-129` ↔ `spec/03-patterns.md:294-301` | spec §3.2.1 正文使用两码，§5 总表只有「`PAT-PERM-001` \| error \| grant / WSB 违反单调性」 | duplicate-definition | 同一文件内正文与总表不一致＝漏登，勘误级：补 §5 两行，并把 RFC §6.6 改引用 spec §5 | 已裁定 | 0001, 0012 |
| CONF-P-7 | `current_user` 封闭属性集归谁 | `RFC-0012:148-158,243`；`level-2-profile.md:103`；`docs/patterns/org-scope.md:101,119` | RFC-0012 §6.2 初始五属性「扩展属性 MUST 经规范版本演进」，§11 L243 又把「完整清单」让渡给 Expression/时态 RFC；org-scope.md L101 允许 `managed_orgs_attr: path` 实例级任意路径 | duplicate-definition | 单一真值文件未定 ⇒ 不能由 draft RFC 自领；建议属性集只落 `spec/04-expressions.md`，pattern 文档引用；`managed_orgs_attr` 的任意 path 与封闭集互斥，须收编或废除 → owner | 需 owner | 0001, 0009, 0012 |
| CONF-P-8 | 权限谓词能否用注入函数 / 跨实体 | `spec/04-expressions.md:119-133,208` ↔ `RFC-0012:129` ↔ `level-2-profile.md:63-71` | spec/04 直接给出「`customer.owner in subtree(current_user)`」作 SRA L3-P 权限谓词示例；RFC-0012 §6.0「禁用（MUST NOT）…任意函数调用、跨实体路径」 | duplicate-definition | 三级读法其实自洽：Profile L68-69 L2 禁成员遍历/调用，spec/04 L208 把注入函数列为 Level 3「MAY（待 RFC 裁决）」⇒ 判错的是 RFC-0012 头部「Conformance: Level 2」，以及 spec/04 L130-133 示例未标 Level 3 | 已裁定 | 0001, 0012, 0022 |
| CONF-P-9 | 记录字段值条件（field×字面量）整类写不出来 | `RFC-0012:120-129,209` ↔ `docs/patterns/org-scope.md:110-111` ↔ `docs/patterns/rbac.md:89` ↔ `corpus/systems/salesforce.md:35` | RFC-0012 §6.0「字面量与字段间的任意比较」MUST NOT；org-scope 展开表却给出 `via ∈ <显式列表>` 与「`all` → 注入 `predicate: true`」，rbac.md L89 亦用 `predicate: true` | boundary-overlap | 缺口成立（`state == 'done'`／`amount > 10000` 无合法形状）；是否扩容（`field == literal` / `field in literal_set` / 布尔常量 `true`）属 RFC-0012 §6.0 选型层 ⇒ owner，扩容后须同步 org-scope/rbac 展开表为唯一落点 | 需 owner | 0001, 0009, 0012 |
| CONF-P-10 | 组共享 / 时效：代数层—谓词层—参数层同一条缺口 | `RFC-0001:148,175-177`；`RFC-0009:113-122`；`RFC-0012:129` ↔ `patterns/registry/sharing.yaml:77-93` ↔ `docs/patterns/sharing.md:90-92,161` | registry L83-84 已写「When Group, predicate includes group membership check (`current_user in group_members(shared_with)`）」，而 RFC-0012 §6.0 L129 禁函数调用 | duplicate-definition | 0001/0009/0012 不互相矛盾（分别命中层式、参数面、文法），但必须**同批**收敛：`subject: User\|Group` 由 Expand 生成受控形状（不进自由 predicate）+ `expires_at` 升为一等参数；两处 draft 同时改 ⇒ owner | 需 owner | 0001, 0009, 0012 |
| CONF-P-11 | 「最终可见」公式是否合取访问层 | `RFC-0006:159`；`docs/patterns/multi-company.md:84` ↔ `:165-166`；`spec/03-patterns.md:115-121` | RFC-0006 L159：「最终可见 ⇔ partition(record) 可落在 u 的可见租户集 ∪ shared_definitions ∪ cross_partition 放宽集」（无 `∧ allowed`）；同文件 L165-166 却带 `∧ allowed(op,r,u)` | duplicate-definition | X1 已裁「State/WSB 只能收紧，与 grant OR 分层合取」（`appendix-b:192`），D-27 Q8 亦 MUST 施加分区 scope ⇒ 判无 `∧` 版本为错；pattern doc 内两版并存须删一版，公式唯一落点 = spec §3.2.1 | 已裁定 | 0006, 0001 |
| CONF-P-12 | Company×Site 维度字段由谁声明 | `RFC-0006:66,137,145` ↔ `docs/patterns/org-scope.md:96,270` ↔ `patterns/registry/org-scope.yaml:248-250` ↔ `spec/03-patterns.md:210,224` | RFC-0006：`dimensions: FieldName+`（如 `[company, site]`，各字段 required reference）／org-scope.md L270：多维 scope「`via: [company, site]` 或复合谓词」，registry 把 `multi_dimension_via` 挂 org-scope Unspecified（EP-13） | duplicate-definition | 同一 BIR 字段两处自立形状＝双真值，判错；「org-scope 的 `via` MUST 引用已登记分区维度」是符合一份定义的方向，但谁是登记方涉及两个均无 accepted 源的 Pattern ⇒ owner | 需 owner | 0006, 0001, 0022 |
| CONF-P-13 | `via` / `scope` 词表收口的落点三选 | `RFC-0022:89(F27),224-225,243-245`；`RFC-0013:4,104-105`；`RFC-0006:132`；`spec/00-conventions.md:51-66` | 0022 只登记「scope 不是空闲名字」（F27）未登记 via 四义；0006 GAP-0006-10 要求「按 RFC-0013 的统一词表通道登记」；0022 GAP-0022-3 要求在本 RFC 补 N11 或写进 `spec/00-conventions §3.2` | terminology-drift | 三个候选登记处并存即违一份定义；建议 `spec/00-conventions.md §3.2` 为唯一同音异义登记处，RFC-0013/RFC-0022 只引用不另立表；但 RFC-0013 自称「统一横切词汇」有承接意图 → 归属 owner | 需 owner | 0006, 0013, 0022 |
| CONF-P-14 | `delete_behavior` 取值空间四套 | `RFC-0005:165,188-191,232`；`spec/02-kernel.md:176,200-201,300`；`RFC-0010:118-120`；`RFC-0013:110,113,116-122` | RFC-0005 §6.0：`delete_behavior ::= restrict \| set_null \| cascade`（三值、门控表两行）／spec §2.5.1 L176：四值含 `reparent`，L200 增自引用边行；RFC-0010 L118 仍把 `orphan` 列为合法成员 | duplicate-definition | 真值方向可定：权威顺序第 2 级 = spec §2.5.1，故 RFC-0005 §6 三处 stale、`orphan` 为待归一别名；但 spec 的 `reparent` 尚无 accepted 源背书（RFC-0013 = draft，README 台账 L27/L58）→ 收口节奏 owner | 需 owner | 0005, 0013, 0010 |
| CONF-P-15 | §6.2 生命周期钉子的解析目标不存在 | `RFC-0013:171-178,185-186` ↔ `patterns/registry/lifecycle.yaml:29-51` ↔ `level-2-profile.md:75-79` | RFC-0013 L178：「`name` MUST 在…（`states` / `transitions[].name` / `transitions[].action`）可解析，否则 `PAT-003`」／lifecycle.yaml transition item `required: [from, to, action]`，字段仅 from/to/action/guard，**无 name** | duplicate-definition | Profile L2-LIFE-001 与 registry 一致：变迁由 `(from, action)` 寻址 ⇒ 现行 `kind: transition` 恒不可解析（ledger.yaml L130-136、approval 提交边都依赖它）；事实已裁定，但二选一（改解析到 action vs 给变迁加 `name`）牵动 Kernel，方向仍需 owner | 已裁定 | 0013, 0003, 0004 |
| CONF-P-16 | 钉子形状：纯引用 vs 携带载荷 | `RFC-0013:179,210` ↔ `patterns/registry/ledger.yaml:81-93,137-141` ↔ `patterns/registry/approval.yaml:52-63` | RFC-0013 L179：「钉子是**纯引用**：不携带条件、不携带副作用」，L210 把「钉子携带条件/副作用语法」判 `PAT-002`／ledger.yaml L82 `on_transition: type: lifecycle_pin_with_events` 且带 `events[]` 载荷 | boundary-overlap | 按现文，唯一已把钉子写实的 registry（ledger）会撞自己的码；两份均非 accepted 权威 ⇒ 不能裁定谁让步，须 owner 先定钉子形状归属再单处登记 | 需 owner | 0013, 0003, 0004 |
| CONF-P-17 | 角色码：限定名 + label MUST vs 语料/registry 扁平码 | `RFC-0013:142-152,247` ↔ `patterns/registry/rbac.yaml:24-31` ↔ `spec/03-patterns.md:64` | RFC-0013 L147「两段形式 `model.name` 为主」、L152「每个角色 MUST 附带人类可读标签」／rbac.yaml L27「snake_case recommended」、L30 `label: required: false`；同 RFC §9 L247「`sales_manager`（已在 rbac 声明）→ 零修改」 | terminology-drift | 单段码违反自家文法＝自相矛盾；spec §2.2 参数签名 L64 只要求 `role: string` ⇒ 词表可解析（L132/L135 + `PAT-003`）为唯一 MUST，限定名与 label 降为 SHOULD/登记项 | 已裁定 | 0013, 0002, 0008 |
| CONF-P-18 | 谁定义租户边界过滤 / 宽 grant 修饰词注册权 | `docs/patterns/rbac.md:87-89` ↔ `RFC-0006:77,118,162-164` ↔ `level-2-profile.md:87-88` ↔ `spec/03-patterns.md:224` | rbac.md L89：「`all_within_tenant` …展开为 `predicate: true` ∩ 租户边界过滤——租户边界由 multi-company / Kernel 注入」，L87 又称修饰词「由数据切分 pattern 注册——例如 `all_within_company`」／RFC-0006 Invariants：「不产出记录级 grant」 | boundary-overlap | Pattern 文档在 RFC 层式之外另定义第四合取项＝第二真值，判错：应改为引用 §6.0 层位；但 Profile L87-88 只封闭 `{standard, all_within_tenant}`，切分轴宽 grant 无现行载体 → 层位 owner | 需 owner | 0001, 0006 |
| CONF-P-19 | sharing × partition 是否「无冲突」 | `RFC-0009-review.md:121`（「无冲突…partition 与 sharing 正交（multi-company.md L170）」）↔ `RFC-0006-review.md:32-36`（grep 无命中）↔ `docs/patterns/multi-company.md:170` | 本轮复核：`grep -n "partition\|company\|租户\|公司" docs/patterns/sharing.md docs/rfcs/RFC-0009…` **零命中**；正交只在 multi-company.md L170 单向声明，且该文件公式自相矛盾（L84 vs L165-166） | boundary-overlap | 0006 口径成立；0009 的「无冲突」应加注为「互不提及、无互反规则（跨 partition 的单条例外授权未定）」——不改他人报告，只在汇总轮加脚注 | 已裁定 | 0006, 0009 |
| CONF-P-20 | 环断言与 L3-C 归属的落点倒挂 | `RFC-0002:166-170` ↔ `docs/patterns/permission-propagation.md:121,137` ↔ `patterns/registry/permission-propagation.yaml:151-154,189-201` ↔ `spec/03-patterns.md:188-192,301` | pattern doc L121：「全库传导引用图无环（`A.via→B ∧ B.via→A` → `PAT-INV-001`）」；RFC §6.6 三码与 spec §3.2.2 三码表均无环项 | duplicate-definition | 纪律 RFC 比被约束的 Pattern 文档少一条规范＝反常；`PAT-INV-001` 已在 spec §5 L301 存在，补一行进 §3.2.2 即闭合（纯引用，不新增法律）。L3-C 归属 RFC-0002↔RFC-0005 L315 互指无取值冲突，只登记 | 已裁定 | 0002, 0005 |
| CONF-P-21 | 跨关系谓词（EN-32 / L3-P / ViaChain）三方不接住 | `RFC-0022:243-245`；`RFC-0012:129`；`RFC-0002-review.md:84-84`；`docs/patterns/org-scope.md:281`；`patterns/registry/org-scope.yaml:242-256`；`spec/04-expressions.md:75-76` | 0022：「ViaChain 只在分析维度的 cross-entity 分组中被消费」；org-scope.yaml L246-247「Lineage question: org-scope family vs permission-propagation family（both can claim it）」 | boundary-overlap | 三份审查都指向「沿关系传递的读收窄/授权裁剪」无落点且互不接管 ⇒ 需 owner 指定唯一谱系（org-scope / propagation / ViaChain 之一），并在 `spec/04` 的多跳 Unspecified 上写死落点 | 需 owner | 0002, 0012, 0022, 0001 |
| CONF-P-22 | 主体侧多角色并集 & grant 沿继承/谱系合流住在 pattern 文档 | `RFC-0001:145` ↔ `docs/patterns/rbac.md:74` ↔ `patterns/registry/rbac.yaml:68` ↔ `RFC-0008-review.md:115,136` | rbac.md L74：「多角色 actions 取并集…**此不变量是 RFC-0001 单调 OR 在角色轴的投射**；Target MUST NOT 采用最后匹配角色覆盖」；0008 §6.4 L198「权限沿继承链继承」把合并细则推给 §11 权限族 RFC | boundary-overlap | 代数 RFC 声明、pattern 文档补条＝同一 MUST 两处真值；把「主体侧并集单调」「继承而来的 grant 源与自声明源同列 OR，收窄只允许发生在收紧轴」上收为 §6.1 MUST，doc 改引用 | 已裁定 | 0001, 0002, 0008, 0013 |
| CONF-P-23 | 组主体谓词形状：∨ vs 正合取 | `RFC-0013:195-201` ↔ `RFC-0012:120-129` | RFC-0013 L201：sharing `subject` 支持组主体，「授权谓词形状 `field == current_user ∨ current_user ∈ field`，进 RFC-0012 子集」，但 RFC-0012 §6.0 文法 `permission_predicate ::= conjunct ("∧" conjunct)*` 无 `∨` | duplicate-definition | 两个 draft 互认对方为子集却形状不相容 ⇒ 现行无权威可判；建议由 Expand 生成受控形状、不放开文法（与 CONF-P-10 同批）→ owner | 需 owner | 0013, 0012, 0009 |
| CONF-P-24 | 「pattern 文档示例反噬 RFC-0012 文法」是否构成隐藏双真值 | `RFC-0012-review.md:27-31` ↔ `docs/patterns/stakeholder.md:101,163-165` ↔ `RFC-0012:209` | 审查称 stakeholder/org-scope 示例「均为 field×literal 形…同时又写 MUST ⊆ permission_predicate」；实际 stakeholder.md L165 已明文登记「`type in ['special_type']`（字段 × 字面量）不在子集文法内——是否为宿主侧常量条件引入 `field == literal` 属 RFC-0012 实施波次裁决」 | duplicate-definition | **不成立（作为「隐藏矛盾」）**：已登记、已归口的待裁项，不是静默双真值；实质缺口仍由 CONF-P-9 承载。行号另需注意：迁移行在 RFC-0012 **L209**（L208 是 sharing `contains` 归一行） | 不成立 | 0012 |
| CONF-P-25 | 「RFC-0013 §6.0 对 spec 只是冗余复述」 | `RFC-0013-review.md:49,57,73` ↔ `RFC-0013:110,113,122-123` ↔ `spec/02-kernel.md:176,200-201` | 审查：「§6.0 未新增任何 spec L176 之外的取值，只是把已生效的现行法律再抄一遍」／实读：枚举集合相同但排列不同（非「逐字重合」），且 L113 `orphan` loader 归一化、L122 `reparent` 语义、L123 `on_delete_children ⊆ delete_behavior` 收编三项**均不见于 spec §2.5.1** | duplicate-definition | **不成立**：§6.0 是「枚举抄写 + 三项新 MUST」；因此 0005 的 stale 判定成立、0013 的「纯冗余」定性应撤回。此条只作加注，不改他人报告 | 不成立 | 0013, 0005 |

## 2. 逐条取证记录（9 份报告 → 原文核实）

### 2.1 RFC-0001-review（7 claims，全部核实）
- `spec/level-2-profile.md:99-101`（allow-by-default ＋ deny/except/revoke forbidden）→ CONF-P-1 / P-4。
- `spec/level-2-profile.md:93-96`（三层 `effective` 式，含 `rbac_object_allows`）↔ `RFC-0001:124-137`（四元组层式无对象轴）→ CONF-P-2。
- `spec/03-patterns.md:131-133`（grant 源封闭为 ownership 与 rbac-wide）、`:128`（记录级语义 Unspecified）、`:224`、`:294-301`（§5 总表仅 `PAT-PERM-001`）→ CONF-P-3 / P-6。
- `docs/patterns/rbac.md:74`（多角色并集单调）、`:89`（`all_within_tenant` 展开式）→ CONF-P-18 / P-22。
- `conformance/level-2/quote-to-cash/manifest.yaml:38-42`（`record_grants: [ownership, rbac_wide]`、`model: monotone_relaxation`）、`:44-49`（Profile 外表）、`permission-matrix.yaml:2`（`model: monotone_allow`）、`:29-34`（excluded 含 org-scope / sharing）、`:22`（`unauthenticated`）。
- GAP-0001-9「工件与 §3 L48-52 宣称不符」**成立**；本轮补记：两份 conformance 工件之间 `model` 字段亦不一致（`monotone_relaxation` vs `monotone_allow`），属同一双真值。
- `RFC-0001:231-238`（§10.1 确有 sales_assistant / sales_manager 两行）⇒ 问题定性是「golden 声称与工件不符」，而非「RFC 无此表」，审查者措辞需收窄但不影响结论。

### 2.2 RFC-0002-review（5 claims，全部核实）
- `spec/03-patterns.md:139-140`（「**Not included in BM Spec 0.3.0-rc.1 Level 2 Core**」）、`:131-132`、`:161-182`（WSB 全文复述）、`:188-192`（§3.2.2 三码表无环项）、`:301`（`PAT-INV-001` 确在 §5 存在）→ CONF-P-3 / P-20。
- `RFC-0002:10`（表头「Conformance: Level 2」）、`:108`、`:195`（§8 分级表）、`:115`、`:234-243`、`:264-268`（§11 未登记局部豁免）→ CONF-P-3 / P-4。
- `docs/patterns/permission-propagation.md:121`（无环断言）、`:137`；registry `permission-propagation.yaml:151-154`、`:189-201` → CONF-P-20。
- `RFC-0005:315`（L3-C → RFC-0002）与 `RFC-0002` 侧反向互指：无取值冲突，仅登记；`RFC-0005:222`（门控 `strength = master_detail`）；`RFC-0012:246`（WSB 谓词归 RFC-0002 家族）。
- **行号勘误**：审查引「§8 L194」实为 `:195`（L194 是 Level 1 行）；结论不受影响。

### 2.3 RFC-0005-review（5 claims，全部核实）
- `spec/02-kernel.md:176`（四值含 `reparent`）、`:200`（自引用边行）、`:201`、`:193`、`:300`（`KERN-REL-001` 正式码）→ CONF-P-14。
- `RFC-0005:165`（三值文法）、`:188-191`（门控表两行）、`:232`（KERN-REL-001 触发条件不含 `reparent`）、`:315`（L3-C 归属）。
- `RFC-0010:118-120`（`orphan` 仍列合法、FK 置 NULL）；`RFC-0013:110/113/122`（四值 + `orphan` 归一 + `reparent` 语义）。
- 双源收口对照表 11 行中「一致」9 行、「分裂」3 行的分布与 `spec/02-kernel.md` §2.5.1 正文相符 ⇒ 审查者统计成立。
- **本轮新发现（无人登记）**：`RFC-0010:119` 写「违反触发 **KERN-REL-02**（RFC-0005）」，该码在 `spec/02-kernel.md:295-300` 与 `RFC-0005` §6.6 均未登记 ⇒ 并入 CONF-P-14 的收口批。

### 2.4 RFC-0006-review（7 claims，全部核实）
- `RFC-0006:159`（无 `∧ allowed`）↔ `docs/patterns/multi-company.md:84` ↔ `:165-166`（同文件两版并存）→ CONF-P-11。
- `multi-company.md:94-99`（全维 AND、上卷非本版语义、禁空）、`:157/:159`（跨 partition transfer / 派生禁止或 Unspecified）、`:170`（sharing 独立于 partition）→ CONF-P-19。
- `patterns/registry/multi-company.yaml:193-226` **八项** Unspecified 逐条命中：company_dependent_fields / record_level_mixing / active_company_default_on_create / inter_company_transactions / cross_partition_read_all / consolidation / embedded_posture_overlay / cross_schema_isolation。
- `docs/patterns/org-scope.md:96`、`:270` 与 `org-scope.yaml:242-256`、`rbac.yaml:36-40`、`reporting.yaml`（无 consolidation 词条）、`RFC-0006:194-196`（Test 列「—」）均命中 → CONF-P-12 / P-13。
- **行号勘误**：`spec/00-conventions.md` §3.2 术语条目为 **12** 项（`:55-66`），非「仅 10 个」；实质（未收录切分轴 / via 词）成立。

### 2.5 RFC-0008-review（8 claims，仅取与本簇相交三项）
- `spec/03-patterns.md` §3.1 / §2.2 参数封闭表 `:56-64`（含 `role: string`）→ CONF-P-17 的判定基线。
- `RFC-0008-review.md:115`（GAP-0008-7「权限按子类型授权」无可引用类型谓词）与 `:136`（§6.4 L198「权限沿继承链继承」把合并细则推给 §11 权限族）→ 与 CONF-P-22 同源。
- `RFC-0008` 表头 / §8 L230 自称 Level 2 ↔ `spec/02-kernel.md:340`（「实体继承 (G13)｜Level 2 = Unspecified in this version」）→ 属 CONF-P-3 的同一现象（继承域），本轮不重复计数。

### 2.6 RFC-0009-review（6 claims + 3 escalations）
- `RFC-0009:9`（Conformance Level 2）、`:113-122`（六参，无 `subject` / `access_level_field`）、`:133`（criteria = 扩展子形态）↔ `:207`（§10.1 仍写「由 predicate 形状表达」，自相矛盾）、`:178`（golden 待登记）、`:81`（revoke 走删行）、`:225-233`（§11 五项无时效 / 组主体）→ CONF-P-3 / P-4 / P-10。
- `patterns/registry/sharing.yaml:77-93`（`subject`、`access_level_field` 确在 `params` 而非 `proposed_params`）、`:96-107`；`docs/patterns/sharing.md:90-92/:161/:199` 逐条命中。
- **证据缺失核实**：`corpus/arch/` **目录不存在**（`ls corpus/` 仅 README / ecommerce / erp-crm / inventory / systems），`docs/abbreviations.md:36` 明示「PD-* = Pipedrive 语料条目」⇒ 表头 L10 的 `corpus/arch/relationship-based-sharing.md` 指向失效，审查者结论成立。
- `permission-propagation.md:258`（「归属 sharing 文档单处维护」）命中 ⇒ 其 §5「与 RFC-0002 无冲突」**成立**；但 §5「与 RFC-0006 无冲突」**需下修**（CONF-P-19）。

### 2.7 RFC-0012-review（7 claims + 4 escalations）
- `RFC-0012:10`（Conformance Level 2）、`:120-129`（`permission_predicate ::= conjunct ("∧" conjunct)*` 与四类禁用）、`:137-142`（适用面）、`:148-158`（五属性封闭集）、`:164`（`compile_scope: query` MUST）、`:172-174`（PAT-002/003/PERM-001 分工）、`:207-209`、`:222-225`（含 `zooes` 拼写）、`:243-246` → CONF-P-5 / P-7 / P-8 / P-9。
- `spec/04-expressions.md:119-133`（subtree 权限示例）、`:140`（查询改写 MAY）、`:208`（注入函数 Level 3 MAY 待 RFC）、`:103`（权限谓词挂点 Unspecified）；`spec/level-2-profile.md:63-71`、`:103`。
- pattern 侧展开表命中：`org-scope.md:101/:110-111/:119/:121`、`sharing.md:101/:113`、`stakeholder.md:163/:165/:167`、`field-security.md:120/:396`、`rbac.md:89`。
- claim 4（「pattern 文档示例反噬文法＝隐藏双真值」）判 **不成立**，理由见 CONF-P-24；实质缺口保留在 CONF-P-9。

### 2.8 RFC-0013-review（7 claims）
- `RFC-0013:110/113/116-123`、`:142-152`、`:171-190`、`:195-203`、`:207-212`、`:247-248` 全部逐行命中。
- registry 侧：`lifecycle.yaml:29-51`（transition item `required: [from, to, action]`，**无 name**）、`ledger.yaml:81-93/:130-141`、`approval.yaml:52-63`（`bypass_to` = `{state, action}` 双字段）、`rbac.yaml:24-31`；`sequence.yaml` / `document-flow.yaml` 侧三处消费点。
- claim 5（钉子解析目标不存在）与 claim 6（角色码 MUST 越权）**成立** → CONF-P-15 / P-17；claim「§6.0 只是冗余复述」判 **不成立**（CONF-P-25）。
- 本轮新增、双方审查均未登记：`RFC-0013:201` 的组谓词含 `∨`，与 `RFC-0012:120` 的正合取文法不相容（CONF-P-23）。

### 2.9 RFC-0022-review（10 claims，取与本簇相交四项）
- `RFC-0022:89`（F27 只登 `scope` 过载，确未登 `via` **五义**〔终检归口 2026-10-18：原记「四义」，义数按 §5 CONF-P-26 与 `CONFLICTS-types.md:36`（CONF-T-15）统一为五义；「F27 未登记 via」这一结论不受影响〕）、`:243-245`（ViaChain 只在分析维度 cross-entity 分组消费）、`:224-225`（N4/N5）→ CONF-P-13 / P-21。
- `§11.2:491-497`（saved_views 并存裁定，并自认「只读 RFC-0020 的人仍会看到替换字面」）↔ `RFC-0020:327-328` 相反；`spec/02-kernel.md:229` 与 `docs/rfcs/README.md:72`（「accepted 未吸收」）命中。
- `via` **五义**全部核实（终检归口 2026-10-18 补第五义，原取证只列四义）：`org-scope.md:96`（单值 Field name；正文同形用法见 `spec/03-patterns.md:176-181` 的 `via: department_id`）、`sharing.md:64` 与 `RFC-0009:115`（Entity name；正文同形用法见 `spec/03-patterns.md:350` 的 `via: RecordShare`）、`reporting.yaml:216-217`（`via: type: string`）、`RFC-0022` 的 ViaChain、**第五义＝`RFC-0021:96-100` 表格行「`via` | 宿主上的 `reference` 字段，`target == target.entity`」与 `:181`「`via` 必须是 `reference` 且 `target` 指向 `target.entity`」** ⇒ CONF-P-13 / P-21，登记权之问另见 §5 CONF-P-26。

## 3. 审查者口径漂移（建议加注，不改写他人报告）

1. **0005 vs 0013 · delete_behavior**：定级不同——0005 记 `GAP-0005-1`（blocking、本域）；0013 判 `verdict: conflicts`、D4=1 却把 blocking 名额给了钉子与角色码，并写「此轴无缺口」。
   两者**收敛方向一致**（以 `spec/02-kernel.md` §2.5.1 为准、`orphan` 归一、RFC-0005 §6 改引用、节奏交 owner），故不是矛盾而是分工：建议在两份报告各加一行「同一条 blocking 已计入对方视角」，汇总轮只计一次。
2. **0013 的自我否定**：`RFC-0013-review.md:49` 称「§6.0 的四值与 spec L176 逐字重合」——实读顺序不同（`restrict|cascade|set_null|reparent` vs `restrict|set_null|cascade|reparent`），且 §6.0 另有三项 spec 未载的 MUST（CONF-P-25）。
   建议把「逐字重合」修订为「取值集合相同」，并把「纯冗余」定性撤回。
3. **0012 的「示例反噬」**：实质缺口成立，但「隐藏双真值」的定性不成立（`docs/patterns/stakeholder.md:165` 已显式登记并归口到 RFC-0012 实施波次）。
   建议加注为「已登记的待裁项」，缺口保留在 CONF-P-9，避免同一缺口在汇总轮被计为两件事。
4. **0009 的「与 RFC-0006 无冲突」**：与 0006 的 grep 结论直接相反，本轮复核支持 0006（CONF-P-19）。
   建议在 0009 §5 加脚注：「正交仅由 `multi-company.md:170` 单向声明，sharing 侧互不提及；且该文件公式自相矛盾（`:84` vs `:165-166`）」。
5. **0001 与 0009 / 0012 的「deny / 例外 / 到期」**：0001 说代数层整体无路径、0009 说参数层缺治理、0012 说文法层缺常量类——三层同因（CONF-P-4 / P-9 / P-10），不是互相矛盾。
   建议三份报告互相引用同一 GAP 编号，避免汇总轮把一条缺口重复计数三次。
6. **0006 与 0022 的「谁是真值」**：0006 要求实质裁定维度字段归属（CONF-P-12），0022 只要求登记词汇多义（CONF-P-13）。
   两者落点不同且都不越权，但 0022 的「不是重新裁决任何一处的语义」与 0006 的「`via` MUST 引用已登记维度」若同时执行会互相遮蔽——建议汇总轮明确：登记归 0022 / `spec/00-conventions §3.2`，归属权归 owner。**（终检归口 2026-10-18：该「登记归谁」之问已由 §5 CONF-P-26 按权威顺序第 2 级裁归 `spec/00-conventions.md` §3.2，不再悬置；`via` 的维度归属权之问仍在 CONF-P-12／D-18，两者不复用。）**
7. **0013 §6.3 与 0012 §6.0 的 ∨ / ∈ 形状冲突**（CONF-P-23）：双方审查者均未发现，属本轮新增，需补登到两份报告的下一版。
8. **行号漂移汇总（勘误级，不动结论）**：`RFC-0002-review` §8 应指 `:195`；`RFC-0006-review` conventions 术语数应作 12；`RFC-0012-review` 迁移行应指 `:209`；`RFC-0009-review`「profile L35」的 `version: "0.2"` 实际在 `:33`。
9. **未被任何报告登记的新事实**：`RFC-0010:119` 使用未注册诊断码 `KERN-REL-02`（正式码 `KERN-REL-001`，见 `spec/02-kernel.md:300`），应并入 CONF-P-14 的收口批。

## 4. 本簇生产可用性判定

**结论：权限体系当前不可投产。** 可在 Profile 内的只有 `ownership` + `rbac`（`spec/level-2-profile.md:15`）这一条窄路径，且它自己也带着默认基线双真值。三条硬卡点：

1. **真值层：同一 MUST 多处并存，且最高权威与 RFC / spec 正文相反。**
   默认基线（CONF-P-1）、层式成员（P-2 / P-11 / P-18）、`sharing` 与 org-scope 的现行符合性（P-3）、`delete_behavior` 取值（P-14）四条中，只有 P-1 / P-3 / P-11 能由现有权威顺序直接裁定，其余须 owner。
   `docs/rfcs/README.md` L54 / L55 / L58 自认「双源，待收口」但尚未启动任何一轮收口 ⇒ 同一 BIR 交给两个实现会出现不同可见集，这正是 `RFC-0001:25` 自己列出的第一失败模式。
2. **表达层：读侧「收紧」与「例外」整体无落点。**
   deny / except / revoke 被 `level-2-profile.md:101` 明文禁止，`RFC-0001:175-177` 宣布不在范围，`RFC-0002` §11 未登记局部豁免，`RFC-0009:81` 只给「删分享行」；叠加 `RFC-0012:120-129` 把 field×字面量、函数、跨实体、`∨` 全部关在门外（P-4 / P-9 / P-10 / P-21 / P-23）。
   企业权限最常见的三型——按记录值例外、按组共享、临时授权到期——**连谓词形状都不存在**，且合法收紧（把 `department_and_below` 改窄）在编译期静默（`RFC-0001:146`）。
3. **词表层：统一词汇的承接方三家并存且各自不自洽。**
   `RFC-0013`（自称统一横切词汇，draft）、`RFC-0022`（accepted 未吸收）与 `spec/00-conventions §3.2` 都在争夺登记权（P-13；**终检归口 2026-10-18：该争夺已由 §5 CONF-P-26 按 `spec/README.md:32-41` 裁归第 2 级的 `spec/00-conventions.md` §3.2，P-13 剩余部分只是批次**）；钉子形状 P-15 / P-16 与角色码 P-17 使 RFC-0013 与 registry 现状（lifecycle / ledger / approval / rbac）互不兼容——落地任何一条都会让另一个 Pattern 的既有形状被判违规。

**可投产窗口判断**：P-1 / P-3 / P-5 / P-6 / P-11 / P-15 / P-17 / P-19 / P-20 / P-22 属「改文本即可闭合」，构成一次 spec-only 收口批（11 条已裁定含 P-15 的事实层）。
P-2 / P-4 / P-9 / P-10 / P-12 / P-13 / P-14 / P-16 / P-18 / P-21 / P-23 共 11 条 + 已裁定但方向仍需 owner 的 P-15 = 12 条需 owner 拍板，其中 **CONF-P-4（deny / 例外 / 收回 / 到期的排期与归属）** 最需要 owner 决策：它决定第 2 条卡点能否解开，且同时触及 X1 已闭合裁决（`appendix-b:192`）与 Profile L101 的明文禁令，审计层不得自决。

**（终检归口 2026-10-18 计数勘误，不改上文原文）**：上段的两份清单与本文件 §1 状态列不是同一个集合——§1 判 `需 owner` 的 12 行为 **P-2 / P-4 / P-7 / P-9 / P-10 / P-12 / P-13 / P-14 / P-16 / P-18 / P-21 / P-23**，上文文字枚举**漏 P-7、改含已裁定的 P-15**（P-15 事实层已裁、方向二选一仍交 owner，故它进 `OWNER-DECISIONS.md` D-13 的来源列，但不计入 `needs_owner`）。合并轮照文字枚举取数，导致 **P-7 与 P-13 两条 needs_owner 未落任何 D-xx**（`OWNER-DECISIONS.md` 全文 `CONF-P-7`、`CONF-P-13` 各 0 命中，已实测），即 `CONCLUSION-CHECK.md §2` 判定的漏网 #15 与 #4 的账目根源。采信口径以 **§1 状态列**为准（与 `OWNER-DECISIONS.md §2` 「needs_owner 的 12 条枚举」一行同判），补登去向见 §5.2 与 §5.4。

## 5. 补记 · 终检归口 2026-10-18

**触发**：`CONCLUSION-CHECK.md §2` 把 15 个跨报告共享主题判为「一致 4 ／ 已裁定 8 ／ 漏网 3」，其中落本簇的两项是 **#4 `via`／ViaChain 词义与登记权** 与 **#15 `current_user` 封闭属性集归谁**。本轮复核后**两项指控均成立**（成因见 §5.4 末段），但**实际漏网条数仍是 3、不增为 4**：#7（生命周期钉子）在类型簇 `CONF-T-12` 与动作簇侧收口，本簇的 `CONF-P-15/P-16` 行已存在且已被 D-13 承接，不属漏网。
**纪律**：本节只**追加**，§1 的 1–25 行原文一律保留；§2 取证记录的义数口径与 §4 枚举属**口径同步**（同一现象的第二份文本，非新裁定）；未修改任何 RFC / spec / registry / pattern / 单份审查报告 / `CONCLUSION-CHECK.md`。
**取证基准（本轮亲自复读）**：`spec/README.md:32-41`（权威顺序五档 ＋ 「accepted 未纳入 MUST NOT 增加现行符合性要求」）、`docs/rfcs/README.md:42,44-49,86-96`、`spec/00-conventions.md:45-49`（§3.1 新术语登记规则）、`:51-66`（§3.2 十二核心术语，**无 `via` 词条**，已实测）、`spec/level-2-profile.md:103`、`spec/03-patterns.md:176-181,348,350`、`spec/04-expressions.md:130-133,183-192`、`docs/rfcs/RFC-0021-accumulating-effect.md:96-100,181`、`RFC-0022-remaining-bir-concepts.md:42,64,84,96,193,198,224-225,243-245`、`RFC-0012-permission-predicate-subset.md:146-158,243`、`RFC-0009-instance-sharing-permission.md:115`、`docs/patterns/org-scope.md:96,101,119`、`docs/patterns/sharing.md:64`、`patterns/registry/reporting.yaml:216-219`。

### 5.1 新增冲突行（沿用 §1 表式与 CONF-P 编号）

| ID | 主题 | 涉及文件与行号 | 各方口径（一句原话） | 类型 | 四条内核下的收敛方向 | 状态 | 影响 RFC |
|---|---|---|---|---|---|---|---|
| CONF-P-26 | `via` 五义的**登记权**与义数口径（并 CONF-P-13 的落点三选、§2.9 的「四义」） | `spec/00-conventions.md:45-49`（§3.1：首现给定义、与学派词汇表冲突时「以 **BM Spec 正文为准** 并提交 RFC 更新词汇表」）、`:51-66`（§3.2 十二术语表**无 `via`**）；`spec/level-2-profile.md`（grep `via` 0 命中）；已用四处：`spec/03-patterns.md:176-181`（`via: department_id`＝Field name）、`:350`（`via: RecordShare`＝Entity name）、`docs/patterns/org-scope.md:96`、`docs/patterns/sharing.md:64`＋`RFC-0009:115`、`patterns/registry/reporting.yaml:216-219`（`via: type: string`，引用链，深度上限 4）、`RFC-0022:42,64,84,96,193,198,224-225,243-245`（ViaChain）、**`RFC-0021:96-100,181`（第五义）**；本文件 `:44`（P-13）、`:114,:116`（§2.9 四义）；`CONFLICTS-types.md:36`（T-15） | `RFC-0021:98`「`via` \| 宿主上的 `reference` 字段，`target == target.entity`」；`CONFLICTS-types.md:36`「`via` 条目补登 accumulate 的第 5 义……补进 0022 GAP-0022-3 的四义清单」；本文件与 `INDEX.md` 仍写四义 | terminology-drift | **登记权唯一落 `spec/00-conventions.md` §3.2**（§3.1 只给流程、不给任一 RFC 自领登记权；RFC-0013 是 draft、RFC-0022 是 accepted 未被 Profile 纳入 ⇒ `spec/README.md:40-41` 禁止其自立词表）；义数定为**五义**；P-13 的「三选」在文档层就此定向，owner 只剩「进 §3.2 的哪一批」。纯改词汇表文本，不动任何既有裁决（内核二） | 已裁定 | 0006, 0009, 0013, 0018, 0021, 0022 |

### 5.2 CONF-P-7（漏网 #15）：状态两段式与归口去向——**不另立编号**

不新建 `CONF-P-27` 的理由：该现象在 §1 `:38` 早已有行（`CONF-P-7`，状态 `需 owner`，影响 0001/0009/0012），漏的是**合并轮未把它落进任何 D-xx**（`OWNER-DECISIONS.md` 全文 `CONF-P-7` 与 `current_user` 均 0 命中，已实测），再立一号即同一现象两份真值，违 BRIEF §6「一现象一主维度」与本文件 :24 的计数口径。故本节只登记**状态两段式**与去向：

- **已裁定（方向）**：rank 1 `spec/level-2-profile.md:103`「The generated Target obtains `{id, roles}` through a `CurrentSubject` adapter.」⇒ 现行符合性义务只授两属性；`RFC-0012:146-158` 的五属性（`id/org/orgs/managed_orgs/roles`）**非现行法律**——该件是 draft，且 `:158` 自设「扩展属性 MUST 经规范版本演进添加（MINOR）」、`:243` 又把完整清单让渡给 Expression/时态 RFC，两份让渡叠加 ⇒ 无自领权。`docs/patterns/org-scope.md:101,119` 属 rank 4/5，须按 `docs/rfcs/README.md:86-96` 的勘误回正文纪律处理。
- **须 owner（落点与批次）**：补一条本簇新取证，收窄而非推翻上判——**rank 2 正文自身已在示例里用 `managed_orgs`**：`spec/03-patterns.md:348`（`sales_org in current_user.managed_orgs`，位于「完整 Model 参考」示例块，无 Informative 自标）、`spec/04-expressions.md:190`（同串，但该块 `:183-185` 明标「Example（Informative）」＋「Unspecified: 具体语法待 Level 2 RFC」）。⇒ rank 1 只胜在**创设义务层**，不能把正文示例判为错侧（示例不创设 MUST）；`spec/03-patterns.md:348` 缺 Informative 标注本身是正文瑕疵。故「扩展属性写进 `spec/04-expressions.md` 还是 Profile」仍只能 owner 定，`CONF-P-7` 的 `需 owner` 判定**成立且不属于过度上移**（与 CONF-P-13 相反，见 §5.4）。
- **去向**：并入 `OWNER-DECISIONS.md` **D-07**（其报告集 0001/0009/0012 与 P-7 影响面完全相同，且 D-07 的文件列已含 `spec/00-conventions.md` §3.2 与 `RFC-0012:120-129,209`），不新开 D-30。
- **归口复检 · 本条最终状态＝`escalate`（2026-10-18 第二轮补记，只追加、不删上文）**：`escalate` 即 §1 状态列的 `需 owner`（`needs_owner ⊂ verified`），故 §1 `:38` 原文行与本文件 §5.5 的「需 owner 12 条含 P-7」计数**均不变**，不存在第四种取值。
  - **现行真值（文档层可直接判，采信依据）**：rank 1 `spec/level-2-profile.md:103` "The generated Target obtains `{id, roles}` through a `CurrentSubject` adapter." ⇒ 现行符合性义务只授 `id`／`roles` 两属性；`docs/rfcs/RFC-0012-permission-predicate-subset.md:146-158` 的初始五属性（`id`/`org`/`orgs`/`managed_orgs`/`roles`）出自 draft RFC（上判沿用），`docs/patterns/org-scope.md:101`（`managed_orgs_attr` 默认 `current_user.managed_orgs` ＋ Target MUST 声明）与 `:119`（属性限于五属性封闭集）属 rank 4/5，按 `spec/README.md:32-41` 不得增加现行符合性要求。
  - **对上列「须 owner」一半的取证勘误**：本轮复读 `spec/03-patterns.md:318-353`，发现 `:348` 的 `sales_org in current_user.managed_orgs` 位于 `:324`「**Example（Informative）— Quote-to-Cash 权限与流程组合：**」标题所辖示例块内；`spec/04-expressions.md:186` 亦自标 "Unspecified: 具体语法待 Level 2 RFC"（`:190` 同串）。⇒ 上段「`spec/03-patterns.md:348` 无 Informative 自标／缺标注属正文瑕疵」**不成立，撤回**；rank 2 正文对 `current_user` 属性集**零创设**，两份 spec 用法都是 Informative。
  - **为何仍 escalate 而非改判 `已裁定`**：判定不靠 rank 2 补强，而靠**演进门槛**——`RFC-0012:158`「扩展属性 MUST 经规范版本演进添加（MINOR）」＋ `:243` 把完整清单让渡给 Expression／时态 RFC ⇒ 任何把 `managed_orgs`（`org-scope.md:108-109` 默认档 `department_and_below` 的运行前提）写入现行义务的动作都必须走 Profile/spec MINOR 演进，审计层与文档层皆无裁量权；`org-scope.md:101` 的实例级任意 `path` 与封闭属性集互斥，「收编 or 废除」同归 owner。这正是本簇 §5.4 判 P-13「过度上移」的反例：P-13 的登记权在 rank 2 可自证，P-7 的义务扩张不行。
  - **选项与代价**：**A｜维持 rank 1 现状（属性集不加）**——代价：org-scope 的 `managed_orgs_attr` 契约在 Profile 内不可声明符合，「本部门及以下」主形态（`org-scope.md:109`）无现行落点，`{via, scope}` 短形只能作 Profile 外扩展；`org-scope.md:101,119` 须按 `docs/rfcs/README.md:86-96` 勘误回正文。**B｜走 `RFC-0012:158` 的 MINOR 演进（封闭集扩为五属性，唯一落点定在 `spec/04-expressions.md`，同步 `spec/level-2-profile.md:103` 的 `CurrentSubject` adapter 契约）**——代价：Profile 版本号演进 ＋ adapter 须新增管辖集求值口径，且 `managed_orgs_attr` 的任意 path 要么收编为「属性名 × Target preflight 声明」要么废除。**A′（只把清单落 `spec/04-expressions.md` 而不动 Profile:103）不建议**：会在义务层与清单层留下两份真值，即本条要消除的 duplicate-definition 本身。
  - **阻塞投产**：§1 `:38` 影响面 0001／0009／0012 三份——谓词侧引用 `current_user.<attr>` 的符合性判定（`RFC-0012:159-160` 的 Target preflight 与 `PAT-003`）、`RFC-0009` 记录级共享谓词的属性引用、`RFC-0001` 单调性校验可引用的属性面，均须先择 A/B 才能投产；A/B 之择归 D-07，不改任何已闭合裁决（内核二）。

### 5.3 `via` 义数口径并案（本簇 §2.9 ＋ `INDEX.md`）

三处「四义」与本簇 §5.1／`CONFLICTS-types.md:36`「五义」的差已由 §2.9（`:114`、`:116`）就地并案为五义，`INDEX.md §3 T4 证据 1`、`§4 榜第 3 行`同步改。**并案只锁定计数「五」，不重排成员**：本簇 §2.9 的四义清单把 `reporting.yaml:216-219` 的 `via: type: string` 与 `RFC-0022` 的 ViaChain 分列两义、不及 export，而 `RFC-0022-review.md:166`（GAP-0022-3）的四义清单含 export `scope.range/set` 邻近命名、把 `string | string[]` 计为一义——**该成员分歧属登记粒度，两份清单各加第五义后同为五义，不构成结论矛盾；`INDEX.md §3 T4 证据 1` 已并列两份清单以免第三方误读为第三套口径**。**未执行**的一处：`RFC-0022-review.md:166`（GAP-0022-3 原文写「一词四义」）属单份审查报告，本批禁止修改 ⇒ 第三方读到该行时以 `CONF-P-26`／`CONF-T-15` 的五义为准；该报告「F27 只登 `scope` 未登 `via`」的实质缺口结论不因义数变化而失效。

### 5.4 按权威顺序（Level Profile → `spec/` 正文 → 被 Profile 纳入的 accepted RFC）的逐 rank 采信

1. **rank 1 Level Profile：无**。`spec/level-2-profile.md` 全文 grep `via` 0 命中（已实测）⇒ Profile 未授任何一读。
2. **rank 2 `spec/` 正文：两处用法、零处登记**。`spec/03-patterns.md:176-181`（Field name）、`:350`（Entity name）说明正文已在用；`spec/00-conventions.md:51-66` 的 §3.2 是规范视角核心术语表且现无 `via` 词条，而 §3.1 `:45-49` 把「引入新术语」的义务与「与学派词汇表冲突时以 BM Spec 正文为准」写死在**正文侧** ⇒ **登记权在 rank 2 的 §3.2，无需任何人授权**。
3. **rank 3 被 Profile 纳入的 accepted RFC：无**。ViaChain 出自 `RFC-0022`（accepted 未被本 Profile 纳入，`docs/rfcs/README.md:44-49` 台账标记），按 `spec/README.md:40-41` 不得增加现行符合性要求，更不得自立词表；`RFC-0013`（自称统一横切词汇）为 **draft**，`:4`、`:104-105` 的承接意图无法律效果。
4. **rank 4/5**：`org-scope.md:96`、`sharing.md:64`、`reporting.yaml:216-219`、`RFC-0009:115`、`RFC-0021:96-100,181` 只是**使用者**，各读各的参数空间，恰是 T4「用词碰撞冒充规则冲突」的形态。
⇒ **采信 `spec/00-conventions.md` §3.2**；**CONF-P-13 原标 `需 owner` 属过度上移**（owner 只需定批次），本轮不重排 P-13 行、改由 CONF-P-26 承接登记权之问，P-13 的 `需 owner` 继续留在 §1 状态列并计入 needs_owner 的 12 条（去向 D-19）。
**漏网成因（两项同因）**：`CONF-P-7` 与 `CONF-P-13` 都在 §1 状态列里、都不在任何 D-xx 来源列里——合并轮取数用的是 §4 的文字枚举而非 §1 状态列（见 §4 末补注）。属**分流账目缺陷**，不属任何一份报告的判读矛盾。

### 5.5 计数核对

- 冲突行 27：§1 的 25（`:32-56`）＋ §5.1 的 1（CONF-P-26，`:164`）＋ §5.6 的 1（CONF-P-27，`:214`）。状态分布：`已裁定` 13（§1 的 11 ＋ P-26 ＋ P-27）／`需 owner` 12（P-2/4/7/9/10/12/13/14/16/18/21/23，与 §1 状态列同集）／`不成立` 2（P-24/P-25）＝ **27**；`verified` ＝ 13＋12 ＝ **25**（`needs_owner ⊂ verified`）。
- 本轮新增裁定条目 1（CONF-P-26，已裁定）；新增需 owner 条目 **0**（登记权之问按 rank 2 可判，批次之问沿用 P-13，不重复计数）；驳回条目 0（`CONCLUSION-CHECK` 对本簇的两项指控经取证**均成立**，其中 #15 获本簇新证 `spec/03-patterns.md:348` 补强）。
- 与 `CONFLICTS-types.md`（47）、`CONFLICTS-actions.md`（41）合计 **115** 行，`需 owner` 三簇合计 **42**（12＋16＋14），见 `INDEX.md §5`。

### 5.6 `via` 一词多义的逐口径归口裁定（终检补登 2026-10-18 第二轮；本簇第 27 行）

**动机**：`CONCLUSION-CHECK.md §2 #4`／`§3 #4` 判 `via` 为漏网（义数三处未收敛 ＋ 登记权无 D 归口）。§5.1 CONF-P-26 已裁「登记权＋义数＝五」，但**各口径分别是什么意思、每份文件读作哪一义**尚未逐条落表。本轮按用户指令亲自 grep 复核（`docs/rfcs/RFC-0022/0010/0005/0002`、`spec/02-kernel.md`、`spec/03-pattern-composition.md`、`patterns/registry/lookup.yaml`、`patterns/registry/org-scope.yaml`、`docs/patterns/org-scope.md`），只追加、不重排 §1 与 §5.1–5.5。

**亲自 grep 的增量事实（此前各报告未列）**：
- `spec/02-kernel.md`、`spec/03-pattern-composition.md`、`docs/rfcs/RFC-0010-…`、`docs/rfcs/RFC-0005-…` 四件 grep `via` **0 命中** ⇒ rank 2 的 kernel／composition 正文与 0005/0010 两份 RFC **根本不使用** `via`，任何把它们算进「via 口径」的清单都是虚增；0010 只在 `delete_behavior`（CONF-P-14）上与本主题相邻。
- `patterns/registry/lookup.yaml:53,63,228` 的 `via` 全是**英文介词**（"via maintenance endpoints / via their own sort / core via filter param"），**不是术语口径**，不得计入义数。
- `docs/patterns/org-scope.md:96` ＋ `patterns/registry/org-scope.yaml:36,147,153-155,169,190,212-213,248,274,277,316,356` ⇒ org-scope 的 `via` 是**作用域来源＝维度 reference 字段名**（短形必选，`via ∈ current_user.managed_orgs`）；`:270` 的多维 `via: [company, site]` 与 `multi_dimension_via`（EP-13，registry 挂 org-scope Unspecified）是同义的集合扩张，非第六义。
- `docs/rfcs/RFC-0002-…:152`（`via: department_id`）、`:241`（"via 多态"）、`:254-255`（P1 多维 via／P2 一跳 `from`＋`via`）⇒ 传播语境下的 `via` 是**传播父级/挂点字段**，与 org-scope 的「作用域来源」共用同一字段但**目的不同**（收窄可见 vs 授权传导）。
- `RFC-0022:42,64-70,84,96,183-209,224-226,243-245` ⇒ **关系跳转**（跨关系路径：沿外键 parent-ward 的引用字段跳，多跳 ≤4，仅 many-to-one）；`:70` F13 明示 metrics 轨还有一个**单跳** `bir.Dimension.Via string`，`RFC-0022:225` N5 主张集成后合并为多跳的一个概念。`patterns/registry/reporting.yaml:214-219`（用户给定区间；实测 `via` 在 `:216-223`，`type: string`）＝ reporting 轨的**切分轴**（维度引用链，深度 4）。

**逐口径归口（表式沿用 §1／§5.1）**：

| ID | 主题 | 涉及文件与行号 | 各方口径（一句原话） | 类型 | 四条内核下的收敛方向 | 状态 | 影响 RFC |
|---|---|---|---|---|---|---|---|
| CONF-P-27 | `via` 四／五口径的**逐条归位**（关系跳转／作用域来源／切分轴／传播父级／宿主 reference＝第五义）；与 lookup 英文介词、kernel·composition·0005·0010 零命中的排伪 | `spec/00-conventions.md:45-49,51-66`（§3.2 无 `via`）；`spec/level-2-profile.md`（0 命中）；关系跳转 `RFC-0022:42,64-70,183-209,224-225`＋`reporting.yaml:216-223`；切分轴 `reporting.yaml:214-219`；作用域来源 `org-scope.md:96`＋`org-scope.yaml:36,147,212-213,248`；传播父级 `RFC-0002:152,241,254-255`；宿主 reference 第五义 `RFC-0021:96-100,181`；Entity name 一读 `sharing.md:64`＋`RFC-0009:115`＋`spec/03-patterns.md:350`；Field name 一读 `spec/03-patterns.md:176-181`；伪口径 `lookup.yaml:53,63,228`（介词）、`spec/02-kernel.md`/`spec/03-pattern-composition.md`/`RFC-0010`/`RFC-0005`（**grep `via` 0 命中**） | `RFC-0022:70` F13「另有一个同名但不同义的 `via`…与分析轨的 ViaChain 不是一个类型」；`org-scope.md:96`「`via` \| Field name \| 维度 reference 字段」；`RFC-0002:255` P2「一跳（`from`＋`via`）」；`RFC-0021:98`「宿主上的 `reference` 字段」（第五义）；`lookup.yaml:228`「core via filter param」（英文介词，非术语） | terminology-drift | **五义**，逐口径归位：①关系跳转＝ViaChain（`spec/00-conventions §3.2` 采纳时以 `RFC-0022` N5 的多跳定义为准）②切分轴＝reporting 维度（同①，长度 1 为特例）③作用域来源＝org-scope 维度 reference 字段④传播父级＝RFC-0002 挂点字段⑤宿主 reference＝RFC-0021 accumulate；`spec/00-conventions.md §3.2` 为唯一登记点（rank 2，无需授权，见 §5.1／CONF-P-26）；`spec/02-kernel.md`、`spec/03-pattern-composition.md`、`RFC-0005`、`RFC-0010` **不入本主题**（0 命中），`lookup.yaml` 三处介词**剔出义数**；`org-scope.yaml` 多维／EP-13 读作③的集合扩张，非新义 | 已裁定 | 0002, 0006, 0009, 0013, 0018, 0021, 0022 |

**漂移点名（本条与既有报告的差异）**：
- 与 `RFC-0022-review.md:166`（GAP-0022-3「一词四义」）**漂移**：该报告未计入 `RFC-0021:96-100,181` 的宿主 reference 第五义；以本条／`CONF-T-15`／`CONF-P-26` 的**五义**为准。其实质缺口「F27 只登 `scope` 未登 `via`」不因义数改变而失效（同 §5.3）。
- 与 `INDEX.md:133,:185`、本簇 §2.9（`:114,:116`）的「四义」口径同步为五义；`CONFLICTS-types.md:36`（T-15）已登第五义，方向一致。
- **新增排伪结论（此前各报告未提）**：`spec/02-kernel.md`、`spec/03-pattern-composition.md`、`RFC-0005`、`RFC-0010` 四件 `via` 0 命中，`lookup.yaml:53,63,228` 为英文介词 ⇒ 若任一「via 口径」清单把上述文件计入，即为虚增，应以本条为准剔除。
- 状态仅锁定**登记权（§3.2）＋义数（五）＋逐口径归位**为 `已裁定`；「进 §3.2 的哪一批」沿用 `CONF-P-13`（需 owner，去向 D-19），**不新增** needs_owner 计数，不重开 §5.4。

**计数影响（本节落笔时的增量；§5.5 已按本轮重算同步为 27／25）**：本簇冲突行合计 **27**（§1 的 25 ＋ §5.1 CONF-P-26 ＋ §5.6 CONF-P-27）；§5.6 新增为 `已裁定`，`需 owner` 仍为 12（去向未变）。三簇合计 **115**（types 47＋permission 27＋actions 41）。

<!-- third-party-adjudication: 本文件只做跨份核实与裁定，未修改任何 RFC / spec / registry / pattern / 他人报告；§5 为 2026-10-18 终检归口补记（§5.1–5.5 CONF-P-26 ＋ §5.6 CONF-P-27），仅追加，未重排 §1 的 1–25；复核轮已把 front matter 与 §5.5 的合计同步为重算值 27／25（见 `OWNER-DECISIONS.md` 末「附：计数口径」） -->

<!-- verified-aggregates: verify-g3 2026-10-18 -->
