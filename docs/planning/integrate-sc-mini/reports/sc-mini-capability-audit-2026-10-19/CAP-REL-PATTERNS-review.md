---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-REL-PATTERNS
title: 关系与业务 Pattern 层（非权限、非呈现）
scope_files:
  - internal/pattern/
  - internal/bir/validate.go
  - internal/bir/types.go
  - internal/lower/lower.go
  - internal/lower/fields.go
  - internal/diagnostic/codes.go
  - patterns/registry/
  - schemas/business.ir.schema.yaml
  - spec/02-kernel.md
  - spec/03-patterns.md
  - spec/03-pattern-composition.md
  - spec/level-1-profile.md
  - spec/level-2-profile.md
capabilities_enumerated: 30
verdict: conflicts-and-gaps
counts: {CONF: 6, GAP: 8, STALE: 6, OK: 7}
blocking: [CONF-REL-01, CONF-REL-02, CONF-REL-03, CONF-REL-04, GAP-REL-03, GAP-REL-04]
decisions_checked: [D-27, D-29, D-30, D-31, D-32, D-34, D-35, D-39, D-44, D-46]
spec_checked:
  - spec/02-kernel.md#2.5.1
  - spec/02-kernel.md#2.6
  - spec/03-patterns.md#2.2
  - spec/03-patterns.md#3.3
  - spec/03-patterns.md#4.1
  - spec/03-patterns.md#5
  - spec/03-pattern-composition.md#3
  - spec/03-pattern-composition.md#7
  - spec/04-expressions.md#4
  - spec/06-processing-and-diagnostics.md#5.3
  - spec/level-1-profile.md
  - spec/level-2-profile.md
rfcs_checked: [RFC-0005, RFC-0013, RFC-0020, RFC-0021, RFC-0022, RFC-0010, RFC-0003, RFC-0004, RFC-0008, RFC-0018, ADR-0001]
scmini_source_confirmed: high
evidence_confidence: high
---

# CAP-REL-PATTERNS · 关系与业务 Pattern 层审查

## 1. 一句话结论

- **Q1（冲突）**：成立且严重。关系声明与删除词汇是重灾区——`spec/02-kernel.md` §2.5.1 的三条 MUST 里有两条判定臂从未落地（重复 relation 名、`strength`/`on_delete` 越界、`reparent` 非法组合全部静默通过），`validation` Pattern 生成的伪 CEL 直接违反 `spec/level-2-profile.md` L2-EXPR-001 的禁用形态，`search` Pattern 往 CapIR 写进行为封闭集之外的六个动作动词。
- **Q2（规范空白）**：成立且量大。跨 Pattern 统一词汇（RFC-0013 仍 `draft`）、6 个已投产 Pattern 的参数闭集、"声明未执行"的诊断义务、反向引用命名、registry 自身的契约地位，五类都只有 Go / registry 注释 / 规划报告在充当事实来源；`spec/03-patterns.md` §5 只登记 6 个 `PAT-*` 码，而 `codes.go` 注册 73 个。

> 前提修正（供汇总轮采用，非重开已裁事项）：本域的 28 个 Go expander 与 28 份 `patterns/registry/*.yaml` 是**父项目原生**（`git log --diff-filter=A`：`internal/pattern/tree.go`=a456a06、`search.go`/`validation.go`/`webhook.go`=814e7f6，均在 `main`，2026-08-26；`patterns/registry/tree.yaml`=a7eb3cd）。sc-mini 的 `patterns/registry/` 只有 8 份且多为呈现层（layout/blocks/related-list/filter-bar/stat-bar/annotate/interact），其 `internal/diagnostics/diagnostics.go:96-102` 的 `PAT-*` 止于 `PAT007`，**无 PAT-INV/PAT-SRCH/PAT-DEPTH 族**。因此本域真正"迁入"的能力面是 sc-mini 的**校验词汇族** `REL-002..011` / `CST-001..015` / `REG-001..012`（`code-mapping.md` §4.3/§4.4/§4.6 逐行标"映射"）。按 BRIEF §4.2，父项目原生条目只在**与迁入能力撞车**处立案（撞车点即 RFC-0013/0020 试图治理、且映射表已分配码号的三族），其余以 `来源=父项目原生` 标注后计入 GAP。

## 2. 能力清单与立法映射

| 能力 | 作者面键 / 产物 / 诊断（符号） | 来源 | 立法落点 | 判定 |
|---|---|---|---|---|
| 关系声明闭集校验（重名、双锚定、`inverse`） | `KERN-REL-002/007/008`（`code-mapping.md:166/172/173`）；`internal/bir/validate.go:812 validateRelationStrength` | sc-mini `REL-002/008/009` 迁入 | **无**（`codes.go` 仅 `KERN-REL-001`，:67） | CONF-REL-01 |
| `delete_behavior` / `on_delete` 词汇 | `spec/02-kernel.md:176`；`schemas/business.ir.schema.yaml:240/282/364`；`internal/bir/types.go:302-308 Relation.OnDelete` | 父项目 + RFC-0005 吸收 | spec/02 §2.5 ↔ RFC-0005 §6.0 两份且漂移 | CONF-REL-02 |
| `reparent`（自引用边） | `internal/pattern/tree.go:35/63/139 onDeleteReparent`；`patterns/registry/tree.yaml:50/105/125` | 父项目原生（撞车） | spec/02:176/200 有；RFC-0005:165/130 无 | CONF-REL-02 |
| `master-detail` × 删除策略叠加 | `masterDetailConfig`（`masterdetail.go:20-25`）、`CascadeDelete` 默认 true（:28-35） | 父项目原生 | spec/03 §2.2:61 + RFC-0005:191/203 | OK-7 |
| `delete_guard` 参数 | `masterdetail.go:41-56/85-91` → `ExpressionRule{Kind:"invariant"}` | 父项目原生 | **无**（仅 `master-detail.yaml:86-94`） | GAP-REL-04 |
| `render_touches.actions` 封闭集 | `spec/03-patterns.md:255/268`；`templates/laravel/overlays/registry.yaml:87-93` | 父项目 | spec/03 §4.1 有、Target 侧已漂（多 `derive`） | CONF-REL-03 |
| `search` 动作动词 / saved_views | `internal/pattern/search.go:152`（6 动词）、`search.yaml` saved_views | 父项目原生 | **无**（`search` 不在 spec/03 §3.3 inventory） | GAP-REL-04 |
| `crud` 动作子集 | `crud.go:31-56 resolveCrudActions`、`PAT-CRUD-001..003`（`codes.go:107-109`） | 迁入后重设计（sc-mini ACT-* 按 D-code-3 落 PAT） | RFC-0020 §5 裁决 1（accepted） | OK-1 |
| `crud-behaviors`：`delete_semantics` / 乐观锁 | `crud_behaviors.go:23 delete_semantics`、:61 错误、:106-112 版本字段类型白名单 | 父项目原生 | **无**（spec/03:284 明写 Unspecified） | GAP-REL-08 |
| 软删除列承载 | `internal/lower/fields.go:52-54 DeletedAtColumn="deleted_at"` | 父项目 + ADR-0001 Q16 | **无**（`docs/patterns/crud.md:131` 唯一实质来源） | GAP-REL-08 |
| `lifecycle` 参数与状态集 | `lifecycle.go:48-57`（states 必须按序等于 enum 值） | 父项目 | spec/03 §2.2:62 + L2-LIFE-001（:75-79） | OK-3 |
| lifecycle 重复 `(from,action)` 诊断 | `lifecycle.go:114/125 PAT-CONFLICT-001` vs `lifecycle.yaml:104 conflicting_transition: PAT-INV-001` | 父项目 | L2-LIFE-001 未指定码 | STALE-REL-06 |
| `terminal` / `field_rules` 投影 | `lifecycle.go:20-21/141-148`（注释宣称的规则未发射） | 父项目 | spec/03:62 无 `terminal`；field_rules 明写延后 | GAP-REL-04 |
| tree `root_mode`/`on_delete_children`/`validation_kinds` | `tree.go:46-69/128`；`tree.yaml:50/105/124-125` | 父项目 | spec/03 §3.3:205 = Unspecified | GAP-REL-02 |
| tree `max_depth` 执行相位 | `tree.go:26/96-101/151` → `lower/lower.go:688`（此后无消费者）；`PAT-DEPTH-001`（`codes.go:130`） | 父项目 | **无**（`tree.yaml:325-326` 自认未裁） | GAP-REL-03 |
| `lookup` 边强度合法域 | `lookup.go:64-66`（restrict/set_null） | 父项目 + RFC-0005 | spec/02:200 + RFC-0005:190/193 | OK-7 |
| `lookup.filter` 与 tier-1 闭集 | `lookup.go:35`（不透明串直传 `Filter`）；`lookup.yaml:84-92/205-206` | 父项目 | **无**（schema:232-241 未列该键；RFC-0010 仍 draft） | GAP-REL-03 |
| `lifecycle_pin` 钉子词汇 | `validate_helpers.go:25 lifecyclePin{Kind,Name}`（无 entity）；`snapshot.go:56-58`、`sequence.go:109-125`、`documentflow.go:55-65` | 父项目，RFC-0013 试图治理 | **无**（spec/ 零命中；RFC-0013 `draft`） | GAP-REL-01 |
| 钉子 `kind: transition` 可解析性 | `siblingLifecycleView`（只建 states/actions 两表）；`bir/types.go` transitions 无 `name` | 父项目 + D-27 撞车 | spec/03:62 只给 `{from,to,action}` | GAP-REL-02 |
| document-flow 派生与 `source_gate` | `documentflow.go:55-65/101`、`RenderTouches{Actions:["derive"]}` | 父项目 | spec/03 §3.3:220 = Unspecified | GAP-REL-02 |
| `validation` Pattern 五类规则 | `validation.go:81-148 buildExpressionRules`；`PAT-VAL-001..004`（`codes.go:191-194`） | 父项目承载 sc-mini `CST-*` 语义 | **无**（`validation` 不在 inventory） | CONF-REL-04 |
| 约束谓词 op 闭集（10 op） | `bir/validate.go:786-790 constraintPredicateOps` | 迁入（sc-mini `CST-006`） | RFC-0020 F18（:55，事实表）；spec/ 无 | OK-7 / GAP-REL-07 |
| `validation` 约束 `target` 形状 | `validation.go:124-127`（多字段规则无 Field） | 父项目 | L2 profile:58-59 | CONF-REL-05 |
| 约束真值极性 | `validation.go:114`（`!…matchesRegex`）vs :96-101/146（成立=通过） | 父项目 | **无**（profile:65 只说 MUST be bool） | GAP-REL-07 |
| 交互相位（非单调合取） | `registry.go:197-214 ApplyInteractions`、:220 `applyFreezeConjoin`、`interaction.go:65/105/176` | 父项目（ADR D-pres-8 已实施改名） | spec/03-composition §3.4/§4.3；§7 仍称"不在编译器中" | STALE-REL-02 |
| 组合身份键与冲突 | `merge.go:57/568 PAT-CONFLICT-001`；`bir/validate.go:897/905` 双端强度 | 父项目 | spec/03-composition:73 + spec/02:204 | OK-6 |
| registry 契约与自检 | `patterns/registry/*.yaml` 全量字段；`PAT-REG-001..012`（`code-mapping.md` §4.6，未注册） | sc-mini `REG-*` 迁入 | **无**（spec/03:76 明写 Unspecified） | GAP-REL-05 |
| `PAT-*` 诊断命名空间 | `codes.go:91-212`（73 个）vs `spec/03-patterns.md:294-301`（6 个）；`spec/06:94-102` | 混合 | spec/03 §5 是命名空间归属章节 | STALE-REL-03 |
| notification / audit-log 事件词汇 | `notification.go:31 validEvents`（4）vs `auditlog.go:28 auditLogAllowedEvents`（6，含 view/restore） | 父项目 | spec/03:215「事件词汇与 audit-log 同源」 | CONF-REL-06 |
| 无档案 Pattern 群 | `attachment`/`webhook`（`webhook.go defaultWebhookConfig`）、`reporting`（关系消费侧见 §5） | 父项目原生 | **无**（§3.3 inventory 无行、`docs/patterns/` 无页） | GAP-REL-04 |
| 声明未执行的诊断义务 | `lower.DeclaredButUnexecuted:512-551`（手写三项白名单）、`l.pend`（:376-472）、`KERN-017`（`codes.go:235`） | 迁入治理件 | **无**（ADR-0001 D-exec-4:965 是规划义务） | GAP-REL-03 |

## 3. 冲突逐条（Q1）

**CONF-REL-01 · blocking · 关系声明校验"映射已登记、判定未落地"**
- 代码事实：`internal/bir/validate.go:812 validateRelationStrength` 的文档注释只列三项（`KERN-REL-001`、`PAT-003`、`PAT-CONFLICT-001`）；`checkEdge`（:846-858）无 `strength`/`on_delete` 越界臂、无重名臂、无"两个 relation 锚定同一字段"臂、无 `set_null` 要求可空臂；`validate.go:153/200/226/169` 的 duplicate 检查只覆盖 entity / field / enum / pattern，**relation 名重复无检查**。
- 规范原句：`spec/02-kernel.md:241`「`Relation.name` MUST 在所属 Entity 内唯一」；`:174`「`ownership_strength ::= lookup | master_detail`」；`:176`「`delete_behavior ::= restrict | set_null | cascade | reparent`」；`:195` 路径解析 MUST。迁移账本 `docs/planning/integrate-sc-mini/code-mapping.md:166-175` 逐行处置=「映射」，目标码 `KERN-REL-002/003/004/005/006/007/008/009`，而 `internal/diagnostic/codes.go` 只注册 `KERN-REL-001`（:67）。
- 为何不是已裁定：`DECISION-JOURNAL.md` 对 `reparent` / `delete_behavior` / `KERN-REL` **零命中**；D-39 #2 只裁 `BIR-033/034/035`，未覆盖本三族。
- 收敛方向：一份定义优先——**保留 spec/02 现有 MUST**，按 `code-mapping.md` 注册缺失码并补判定臂（改代码）；⛔ 不得为省事把三族改成"暂不迁移"而不改账本（见 STALE-REL-05）。

**CONF-REL-02 · blocking · 同一条 MUST 两份且已漂移（删除词汇 + `reparent` 判定臂）**
- 代码事实：`internal/pattern/tree.go:35/63-69/139`（`onDeleteReparent`，自引用边 `DeleteBehavior: reparent`）；`schemas/business.ir.schema.yaml:282/364 enum: [restrict, set_null, cascade, reparent]` 对普通边与字段边开放 `reparent`，而同文件 `:240`（lookup Pattern 参数）只给 `[restrict, set_null]`；`internal/bir/types.go:302-308` 的 `Relation.OnDelete` 注释写 `// restrict | set_null | cascade`（三值）。
- 规范原句：`spec/02-kernel.md:201`「`lookup` + `on_delete: cascade`，或 `master_detail` + `on_delete: set_null`，**或非自引用边 + `on_delete: reparent`** → `KERN-REL-001`」为 MUST；`checkEdge`（`validate.go:846-858`）只实现前两臂 ⇒ 非自引用边声明 `reparent` **静默通过**。同时 `docs/rfcs/RFC-0005-…md:165`（accepted）仍是 `delete_behavior ::= restrict | set_null | cascade`，`:130` 把「自由 reparent」推给 Target 扩展，而 `spec/02-kernel.md:208` 又写「完整规范性文本见 RFC-0005 §6」。
- 裁定核对：`spec/README.md` §1.1 权威顺序 + `docs/rfcs/README.md:42`「同一条 MUST 最终以 `spec/` 为唯一现行法律」⇒ `tree.go` 的 reparent **合法**，不立案；立案对象是**缺臂的校验**与**未收口的双源**。
- 收敛方向：以 spec/02 四值词汇为准，把 RFC-0005 §6.0/§6.2 与 `bir/types.go` 注释、schema `:240` 同步收口（改文档 + 补一臂代码），并按 CONF-REL-01 注册 `KERN-REL-006`。

**CONF-REL-03 · blocking · Pattern 写入的行为键越出规范封闭集，且 Target 义务无法满足**
- 代码事实：`internal/pattern/search.go:152` 发 `search_list / list_saved_views / create_saved_view / update_saved_view / delete_saved_view / run_saved_view`（6 个），官方 Target 只登记 6 个片段且**不含其中任何一个**（`templates/laravel/overlays/registry.yaml:87-93`：`derive/list/create/get/update/delete`）。
- 规范原句：`spec/03-patterns.md:255`「`actions`: list, create, get, update, delete —— 后端 Target `registry.yaml` 的 `actions`（及建议的 `action_methods`）**MUST 覆盖**」；`:268`「`render_touches` = …（`actions` / `page_kinds`，**封闭集**）」；`:34`「Expand 会写入、各 Target 的 `registry.yaml` / 前端配方 MUST 覆盖的语义键集合」。
- 为何不是已裁定：D-29/D-30 只裁 RFC-0022 状态与停派，未裁动词集；DECISION-JOURNAL 无 `search_list`/`saved_view` 相关条目。`derive`（document-flow）同样在封闭集外，说明**封闭集本身已被两处实现单方面改掉**（Target 侧多 `derive`，Pattern 侧多 6 个搜索动词）。
- 收敛方向：把封闭集扩容这一步交给立法（改文档为唯一动作词汇闭集，含 `derive`/搜索动词的归属），⛔ 禁止把 spec/03:255 降级成"举例"——那会让 L2 Target 符合性声称失效。

**CONF-REL-04 · blocking · `validation` Pattern 合成非 CEL 伪表达式，违反 Level Profile**
- 代码事实：`internal/pattern/validation.go:77 buildExpressionRules` 产出的五族表达式为 `:85` `"has(resource.X) && resource.X is unique"`、`:114` `"has(resource.X) && !resource.X.matchesRegex(%q)"`、`:126/132` `"(…) => …"`、`:146` `"… resource.X in [%s]"`。仓库内自证：`internal/lower/lower.go:484-501 hasLegacyValidationExpressions` 注释「The pattern synthesizes pseudo-CEL ("is unique", "=>", "matchesRegex") that **no CEL checker has validated**」，同一族 :369-371 说约束**已被 v2 `Endpoint.Constraints` 消费并渲染**，:376-377 又登记 `l.pend["validation:legacy-expressions"]`——同一产物既"已消费"又"pending"。
- 规范原句：`spec/level-2-profile.md:63-71`（**L2-EXPR-001，本域最高权威**）「Level 2 permits literals, identifiers, `!`, `&&`, `||`, comparisons, and integer `+ - * / %`」+「**Member traversal, comprehensions/macros, lists/maps, calls, injected functions, I/O, and runtime interpretation are forbidden.**」；`spec/04-expressions.md:126`「注入函数 MUST 为纯函数…注册表清单与签名**待 RFC 裁决**」。
- 裁定核对：DECISION-JOURNAL 对 `is unique` / `matchesRegex` / 伪 CEL / `legacy-expressions` **零命中**；S3a-5 只把 Z11 记为待办（规划层，不构成裁决）。
- 收敛方向：一份定义优先——**保留 L2-EXPR-001 的禁用面**，把 Pattern 侧改造成结构化谓词（与 `00-decisions.md` §8「谓词归属 validation」同向），由 `expression.Check` 统一把关；⛔ 不得放宽 Profile 来追认伪 CEL。

**CONF-REL-05 · major · `cross_field_dependency` 发出无 `target` 的 validation 约束**
- 代码事实：`internal/pattern/validation.go:124-127`——`len(cfg.Fields) >= 2` 分支只设 `Kind`/`Expression`，**不设 `Field`**。
- 规范原句：`spec/level-2-profile.md:58-59`「`kind` is `validation` or `invariant`; **`target` is required for validation** and omitted for invariant」。
- 裁定核对：无相关条目（DECISION-JOURNAL 零命中）。
- 收敛方向：要么改代码（多字段规则发 `invariant`，与 `masterdetail.go:85-91` 的 `delete_guard` 同形），要么立一条"跨字段规则归 invariant"的条款；禁止静默产出双解。

**CONF-REL-06 · major · notification 与 audit-log 事件词汇不同源**
- 代码事实：`internal/pattern/notification.go:31 validEvents = {create, update, delete, state_change}`；`internal/pattern/auditlog.go:28 auditLogAllowedEvents` 另含 `view`、`restore`（:42 校验）。
- 规范原句：`spec/03-patterns.md:215`「`notification` … **事件词汇与 audit-log 同源**」。
- 裁定核对：DECISION-JOURNAL 无事件词汇条目；该句位于 §3.3 inventory 的规范状态列，是本域 spec 正文里对 notification 的唯一实质约束。
- 收敛方向：以"一份定义"为准，抽出共享事件词汇表（Kernel 或 RFC-0013 的词汇节承载），两个 Pattern 各自引用，⛔ 各自维护 map。

## 4. 规范空白与勘误逐条（Q2）

**GAP-REL-01 · major · 跨 Pattern 统一词汇无落点**
- 缺什么：`spec/` 全文零命中 `lifecycle_pin`、`orphan`、统一 role 词汇；`docs/rfcs/RFC-0013-unified-cross-pattern-vocabulary.md` 仍是 `draft`（:5），其 :171-172 `lifecycle_pin ::= {kind: state|transition|action, name, entity?}`、:296「五个消费点复用，禁私造参数语法」都还没成为法律；实现已投产并各自私有收窄（`snapshot.go:56-58` 只许 `state`、`sequence.go:113-115` 只许 `action`、`documentflow.go:56-58` 只许 `state`），`validate_helpers.go:25` 的结构体**没有 `entity` 字段**。
- 写在哪：`spec/02-kernel.md` §2.5（OnDelete 词表）+ `spec/03-patterns.md` §2.2（参数签名），并把 RFC-0013 升 `accepted` 或由 Profile 纳入；台账 `docs/rfcs/README.md` 同步落点。
- 最小 MUST 集合：必须固定 `OnDelete` 单一词表与别名域；必须定义钉子形状 `{kind, name, entity?}` 及其合法 kind 闭集；禁止 Pattern 私有收窄或私造等价参数；不可解析钉子必须有一个规范码；`entity` 限定符的缺省解析规则必须写明。

**GAP-REL-02 · major · "Unspecified" 但已投产的 10 个 Pattern 的参数闭集无签名法**
- 缺什么：`spec/03-patterns.md:205/207/213/214/215/218/219/220/221/223` 把 `tree/approval/audit-log/assignment/notification/sequence/snapshot/document-flow/import-export/ledger` 判为 Unspecified，而 `:88` 又要求「实例 params MUST 满足 §2.2 的类型、必填、默认值和封闭字段约束」——§2.2（:58-64）只签名 5 个 Pattern，其余 23 个无签名可校；实际闭集全在 Go/registry（`tree.go:46-69`、`assignment.go:51-125` 的 mode/action/claim/multiplicity 四组、`sequence.go:109-125`、`snapshot.go:56-58`）。
- 写在哪：`spec/03-patterns.md` §2.2 逐 Pattern 补签名行；展开语义补 §4.2（现仅一句 :288「Unspecified in this version. 展开规格待 RFC」）；建议新 RFC `RFC-0026 流程与数据族 Pattern 参数签名与展开语义`。
- 最小 MUST 集合：必须给出每 Pattern 的参数名/类型/默认/闭集；必须规定越界取值报 `PAT-002`；必须规定钉子与 `via` 的解析失败码；必须声明哪些参数只投影不执行（接 GAP-REL-03）。

**GAP-REL-03 · blocking · "已声明但未执行"既不被允许也不被要求诊断**
- 缺什么：本域没有任何条款说"声明合法、行为可不执行、但必须显式诊断"。机制全在代码里：`internal/lower/lower.go:512-551 DeclaredButUnexecuted` 用**手写三项白名单**（approval freeze / field-security encryption / attachment limits）发 `KERN-017`（`codes.go:235`），`l.pend`（:376-472）由 Go 私有拼装；ADR-0001 `D-exec-4`（:965「未迁移能力**显式 pending**」）是规划义务不是规范。落在白名单外的静默失效无人报警：`tree.go:151`→`lower.go:688` 之后的 `max_depth`、`lookup.yaml:205-206` 声明的 tier-1 校验、以及零生产者的注册码 `PAT-DEPTH-001`/`PAT-020`/`PAT-005`/`PAT-DG-001`/`PAT-VAL-002..004`（`grep` 全仓仅命中 `codes.go` 与 registry）。
- 写在哪：`spec/06-processing-and-diagnostics.md` §5 增设「声明-执行一致性」小节；`spec/03-patterns.md` §2.3 同步 registry 侧义务。
- 最小 MUST 集合：每个可声明参数必须处于"执行/显式 pending/非法"三态之一；pending 必须逐条可枚举并进入产物；禁止以白名单硬编码 pending 集合；已注册码必须有 raiser 或被标 Reserved；`scc` 必须能在 CI 判定三态完备性。

**GAP-REL-04 · blocking · 6 个已注册已投产 Pattern 完全无档案**
- 缺什么：`attachment`/`crud-behaviors`/`reporting`/`search`/`validation`/`webhook` 既不在 `spec/03-patterns.md` §3.3 inventory（:202-225 的 24 行里没有），也没有 `docs/patterns/*.md`（`ls` 实测：28 份 registry ↔ 28 份 docs，逐名差集正是这 6 个），也没有任何 RFC 条款。其作者面与产物由 Go 单方面决定：`webhook.go defaultWebhookConfig`（2048 / v1.0.0 / HMAC-SHA256 / 90d / 3 retries）、`crud_behaviors.go:23 delete_semantics`、`attachment` 的 `PAT-ATT-001..003` 与 `PAT-ATTC-001..004` 双拼族（`codes.go:120-127`，:123 自述「registry spelling of」= 同一条件两码）。
- 写在哪：`spec/03-patterns.md` §3.3 补 6 行并给出规范状态；§2.2 补签名；`docs/patterns/` 补 6 页；诊断双码收敛为一条建议写进 `RFC-0027 Pattern 诊断码唯一化`（或直接作为 spec/03 §5 扩表）。
- 最小 MUST 集合：必须为每个 Pattern 声明参数闭集与默认值；禁止同一语义两个码（新旧必须择一 Reserved）；Webhook 的安全参数（摘要算法、载荷上限、重试退避）必须归 target 词汇或业务声明，不得内置默认。

**GAP-REL-05 · major · Registry 契约自身不是法律，却在自封权威**
- 缺什么：`spec/03-patterns.md:76`「**Unspecified in this version：** Registry 的物理格式、版本化与分发机制」；自检能力（sc-mini `REG-001..012`，`code-mapping.md` §4.6 逐行"映射"到 `PAT-REG-001..012`）在 `codes.go` **一个都没注册**，现存测试只比名字（`internal/pattern/registry_consistency_test.go` 的 `TestRegistryConsistency` / `TestGoPatternNamesYamlConsistency`）与单向 schema 子集（`internal/bir/schema_consistency_test.go:18-48`，注释自认 schema 是 human-readable DESIGN CONTRACT、`load.go:57` 同义）。而 `patterns/registry/validation.yaml:50-52` 明文写「本 pattern 的规则定义**仍保持为权威**的结构化入口…不因 kernel 落地而删除」，与 `docs/rfcs/README.md:42`（spec/ 为唯一现行法律）互相否定。
- 写在哪：`spec/03-patterns.md` §2.3 升格 registry 字段为 normative，或反向限定其信息性地位并禁止自封权威；建议新 RFC `RFC-0028 Pattern Registry 契约与自检`。
- 最小 MUST 集合：registry 字段名/类型/默认必须有闭集自检；registry 与 Go expander 的参数集、诊断集必须双向锁步；registry 不得声明"权威"，只能引用 spec 条款号；自检失败必须有已注册码。

**GAP-REL-06 · major · 反向引用（`inverse`）命名无章，且迁入能力已从作者面删除**
- 缺什么：`spec/README.md` 目录承诺 `spec/03-patterns.md` §4.4「关系与反向引用命名」，实际 §4 止于 §4.3（:358-360），`spec/` 全文除该目录行外**零 `inverse` 命中**；`internal/bir/types.go:302-308 Relation` 无 `inverse` 字段，`schemas/business.ir.schema.yaml` 亦无该键（`load.go` 用 `KnownFields(true)`，声明它的文档会被 PROC-004 拒）。但 sc-mini 有 `relation.inverse.name`（`internal/diagnostics/diagnostics.go:112-113` REL-009/010），`code-mapping.md:173-174` 仍给它分配 `KERN-REL-008` / `KERN-006`。
- 写在哪：新建 `spec/03-patterns.md` §4.4（补齐 README 承诺的章节），唯一性规则并入 §3.1（:237-242 表）。
- 最小 MUST 集合：必须定义 inverse 的承载层（Kernel Relation 还是命名约定）；必须给反向名格式与冲突码；必须规定"作者面已删除"时映射行的处置（改暂不迁移并置 `—`）；禁止 inventory 目录承诺不存在的章节。

**GAP-REL-07 · major · 约束真值极性与谓词词表无落点**
- 缺什么：`spec/level-2-profile.md:65` 只要求「The result of a constraint MUST be bool」，`spec/02-kernel.md:226` 只说 invariant 表达"始终成立"，`:229` 更把「复合唯一、校验规则、invariant」整段标 Unspecified；于是 `validation.go:114` 的 `!…matchesRegex` 与同族另四条极性相反却无条款可判。10-op 谓词闭集（`bir/validate.go:786-790`）唯一的规范侧影子是 RFC-0020 `:55` 的**事实表**（F18），而 `spec/` 无任何 op 词表。
- 写在哪：`spec/02-kernel.md` §2.6 扩写 + `spec/level-2-profile.md` §3/§4 各加一条；谓词词表建议随 RFC-0013 词汇节或 `RFC-0026` 一并落。
- 最小 MUST 集合：必须定义约束真值方向（成立=满足）；必须禁止 Pattern 自行取反；必须列出谓词 op 闭集及其 values 要求；必须要求 `message` 非空与 severity 闭集（对应未注册的 `CST-009/010`）。

**GAP-REL-08 · major · 软删除的承载层与 `deleted_at` 命名无条款**
- 缺什么：`spec/03-patterns.md:284` 仍写「删除行为 **Unspecified in this version**（soft-delete vs hard-delete）」；承诺来自 `ADR-0001` §14bis Q16（:1328-1346，依据是 `docs/patterns/crud.md:131`「`deleted_at IS NULL`」——ADR 不在 BRIEF §2 权威链里）；实现把列名硬编码（`internal/lower/fields.go:52-54 DeletedAtColumn = "deleted_at"`），`search.go` 的 `isInternalField` 依赖该命名，`crud_behaviors.go:61` 对非法 `delete_semantics` 抛错时**没有码**、`:68` 又把参数取值越界标成 `(PAT-001)`（与 `registry.go:184` 的"未知 Pattern 名"同码两义）。
- 写在哪：`spec/02-kernel.md` §2.4（作为字段系统属性）或 `spec/03-patterns.md` §2.2（作为 crud-behaviors 参数），二者取一并写明；删除语义词表与 CONF-REL-02 的统一 `OnDelete` 词表同批立法。
- 最小 MUST 集合：必须规定软删除的承载层与列名来源（target 词汇 or BIR 声明）；必须定义读取侧默认过滤；必须为非法 `delete_semantics` 指定唯一码；禁止同码两义。

**STALE-REL-01 · `spec/03-patterns.md:331` 的规范自带示例已失效**——示例写 `master-detail: { child: OrderLine, cascade_delete: true }`，而 `:61` 的签名只有 `parent_field/line_order_field/cascade_delete`，`masterDetailConfig`（`masterdetail.go:20-25`）无 `Child`，`decodeParams` 用 `DisallowUnknownFields()`（`params.go:15`），`:52-54` 判定该情形 MUST 报 `PAT-002`。勘误方向：删 `child` 或把"指定 child"正式纳入签名（若纳入则需同时回答 RFC-0005:201-203 的"唯一解析"）。

**STALE-REL-02 · `spec/03-pattern-composition.md` §7 与代码相反**——§7「下列能力当前不在编译器中」把 interaction phase 列为 P1，而 `registry.go:197-214` 已在投产路径调用 `ApplyInteractions` 并于 :220 `applyFreezeConjoin`；`ADR-0001` D-pres-8（:742-762）已记载改名 `PatternInteraction` **实施完毕**。勘误方向：把 §7 该行改为"已具备、待裁范围"，并显式区分它与呈现侧 Interaction Pattern。

**STALE-REL-03 · `spec/03-patterns.md` §5 诊断表严重落后于码表**——表内 6 行（:294-301），`codes.go:91-212` 注册 73 个 `PAT-*`；`spec/06-processing-and-diagnostics.md:94-102` 又把 `PAT-*` 命名空间归属判给 spec/03；`docs/patterns/pattern-implementation.md:70` 要求「确需新码，先经 RFC 登记进 spec §5」。勘误方向：spec/03 §5 按族（CRUD/VAL/REG/SRCH/ATT/RPT/INV/CONFLICT）分表登记，并把"未登记即非法"写成 MUST。

**STALE-REL-04 · `PAT-INV-002` 的注册语义与发射点无关**——`codes.go:133` Meaning「filter tier exceeds level 1」，而唯一发射点 `interaction.go:65/105/176` 报的是「unknown interaction kind / targets undefined action」；tier 检查本身（`lookup.yaml:205-206`）无生产者；且 sc-mini 无 `PAT-INV` 族（`diagnostics.go:96-102` 止于 PAT007），spec/ 无 `PAT-INV-002` 行（只有 :301 的 PAT-INV-001）。勘误方向：为交互相位错误另立并注册语义正确的码，`PAT-INV-002` 要么接上 tier 检查要么转 Reserved。

**STALE-REL-05 · `code-mapping.md` 的"号位 drift 已归零"对本域三族不成立**——:64 声称 2026-10-11 已把"映射表有、码表无"清零，:18 定义 映射 = 「父项目侧有对应码号」；实测 §4.3/§4.4/§4.6 全部行处置均为「映射」（逐行 awk 复核），其中 26 个目标码未注册：`KERN-REL-002..009`、`PAT-VAL-005..014/017..019`、`PAT-REG-001..012`。另 :169/:170/:183 的"含义"单元含未转义 `|`（`lookup|master_detail`、`restrict|set_null|cascade`、`validation|invariant|precondition`），表格自身错位。勘误方向：三族逐行改处置为「暂不迁移（归属任务）」并置父项目码 `—`，或补注册；同时新增双向锁步测试（现有 `TestEveryCodeLiteralIsRegistered` 只管运行→注册方向，`TestActiveAnalysisCodesHaveARaisingSite` 只覆盖 PAT-RPT 族）。

**STALE-REL-06 · registry 的 diagnostics 段与代码/规范三方不一致**——`lifecycle.yaml:104 conflicting_transition: PAT-INV-001` vs `lifecycle.go:114/125` 实发 `PAT-CONFLICT-001` vs `spec/03:299` 把该码定义为"Pattern 组合冲突且无交互规则"；`attachment.yaml` 用 `PAT-ATTC-*`（`codes.go:123-126` 自述为"registry spelling"，同义双码）且出现码表完全没有的 `PAT-ATTC-DANGER-001`；`snapshot.yaml` 头部 `rfc: docs/rfcs/RFC-0013-snapshot-field-freeze.md` 指向**不存在的文件**（真实 RFC-0013 是统一词汇）。勘误方向：registry 的 `diagnostics`/`rfc` 字段改为引用 spec 条款号与真实路径（承接 GAP-REL-05 的自检 MUST）。

## 5. 未取证与残余不确定性

- **未实跑**：按 BRIEF §5 未跑 `targets.x6` 与全量 `scc conformance`；全部结论为静态取证（`grep`/`sed`/`git log`/`comm` 集合差）。CONF-REL-01/02 的"静默通过"未经运行时反证（未构造非法 BIR 用例）。
- **未逐条核验**：73 个 `PAT-*` 码只抽查 9 个发射点；`PAT-SRCH-WARN-001`（`search.go:131-133` 构造后 `_ =` 丢弃）与 `PAT-SRCH-002`（Reserved，注释称被 `PAT-004` 抢先）判为已裁/已知，未升为条目。
- **归属让渡（cross_domain_pointers，不重复立案）**：`org-scope/field-security/sharing/stakeholder/permission-propagation/multi-company` 与 ownership/rbac 语义 → **CAP-PERM**；`render_touches` 端点/Action 合并、effects 与 `transition_hooks` → **CAP-ACT-SVC**（本域只保留"动词越出封闭集"这半边，见 CONF-REL-03）；PS 视图与 interaction pattern → **CAP-PRESENT**；`quantity/money` 字段类型 → **CAP-KERN-TYPES**；reporting 的 `via` 链深度与 `PAT-RPT-*` 26 个码 → **CAP-REPORT-ANALYTICS**（本域只核 `via` 作为关系声明的载体缺失：`bir/types.go` 无 `Relation.via`，`ActionAccumulate.via` 与 `lower/reporting.go:282-331 lowerViaChain` 是另一条链，请汇总轮并案）。
- **判据薄弱项**：CONF-REL-06 所依据的 `spec/03:215` 位于 inventory 表的"规范状态"列（该行整体标 Unspecified），单句是否构成规范性陈述需 owner 复核；GAP-REL-01/02 的严重度取决于 RFC-0013 何时升 `accepted`。
- **已读到但未展开**：`spec/03-pattern-composition.md` §1 Note（组合块信息性）与 §3.2/§3.3（`field_rules` ∧ WSB 必须经交互相位）——`masterdetail.go` 的 `delete_guard` 走 ad-hoc `PAT-003` 字符串错误、`crud_behaviors.go:106-112` 的版本字段白名单，都未与该节逐条对齐，留给后续批次。
- `00-decisions.md` §7「命名切片」/ ADR-0001 Q9（`search.saved_views` 是否改编译期声明）仍是待决问题，本域只登记不判定。

<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->
