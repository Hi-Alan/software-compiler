# Pattern Schema 前未决决策与建议

> **Doc-status:** plan
> **As-of:** 2026-08-25
> **Authority:** yes（Pattern schema 前置未决决策清单；非规范）

> **Status:** Working notes（非规范）  
> **目的:** 在编写 Pattern Registry **meta-schema / JSON Schema** 之前，集中无法在单 Pattern 内拍板的跨切决策；给出选项、推荐、理由与可延后时机。  
> **配套:** 各 Pattern 的预写资料以 [`docs/patterns/*.md`](.) 为准；物理草案见 [`patterns/registry/*.yaml`](../../patterns/registry/)。  
> **明确不做:** 本文不定义 meta-schema 本身，不实现 Go loader。

---

## 1. 现状基线（尊重既有分析）

| 项 | 状态 |
|----|------|
| Registry YAML | 21 条，与 `docs/patterns` 对齐；**proposal-grade 物理格式**，无正式 meta-schema |
| 执行真相 | 见 Pattern 库索引 [`docs/patterns/README.md`](README.md)（可执行集由 `internal/pattern/status_index_test.go` 机器断言） |
| 设计真相 | 同上：未列入索引可执行集的 Pattern 均为语义/参数/组合草案，expansion ops **声明式、不可执行** |
| 完整度 / 灵活度（上一轮） | ~6.5 / ~5.5；主缺口在 schema、封闭动词、组合代数机器化 |

**分层纪律（推荐锁定为文档约定，schema 时写成 MUST）：**

1. `docs/patterns/*.md` = 语义边界与参数契约（人读）；
2. `patterns/registry/*.yaml` = 同契约的候选机器形状（尚无 loader）；
3. `internal/pattern/*.go` = 唯一执行真相（可执行集见 [`docs/patterns/README.md`](README.md) 索引，机器断言）。

禁止用「YAML 写全了」假装已 Expand。

---

## 2. Top 建议（先读此表）

| # | 议题 | 推荐 | 可延后到 |
|---|------|------|----------|
| T1 | `category` 词汇 | **封闭为 POEA 六族英文小写**：`structural` \| `behavioral` \| `access` \| `collaboration` \| `data` \| `analytical`；禁止裸 `flow` | meta-schema 初稿 |
| T2 | `document-flow` 族别 | **`data`**（与 sequence / snapshot / import-export 同族；Editor 已标 Data） | **done** — registry / docs / spec 已是 `category: data` |
| T3 | `touches` vs `render_touches` | **规范名 `render_touches`**；散文/历史文中的 `touches` 视为同义别名，schema 只认前者 | **done** — spec §4.1 表头与 registry 已统一；`extension-mechanism` 叙述跟进 |
| T4 | 设计真相 vs 执行真相 | Registry `status` 保留 `specified-draft` / `proposal-draft`；**另加或沿用** `normative_status: specified \| unspecified`；loader 未实现前不得暗示全库可 Expand | meta-schema |
| T5 | 动作 / 动词表 | **分层封闭**：L1 固定 crud 五动作；流程/协作动作为「宿主已登记动作 ⊆ 扩展词表」；禁止全局无限字符串 | 随 L2 Expand RFC |
| T6 | 权限组合 | [RFC-0001](../rfcs/RFC-0001-permission-composition-algebra.md)（`accepted`）：记录级 **monotone OR**；`effective` = State ∧ WSB ∧ grants；field-security 正交；schema `GrantCompose = monotone_or` | done |
| T7 | 参与方模型 | BIR 只声明**槽 / 岗位码 / 角色码**；具体用户/任命 ∈ 运行时（BM-SPEC §1.5）。`User` / `Org` / `Group` 作 reference **target 类型候选**，不把租户成员表写进 Pattern params | Kernel identity RFC |
| T8 | inventory 未入库候选 | 维持「registry 有草案 ≠ 规范 Specified」；入库门槛见 §6；**勿**为凑数先写 meta-schema 再补语义 | 各候选 RFC / 语料门槛 |

---

## 3. 跨 Pattern 未决清单

### 3.1 `category` 统一（含 document-flow）

| 选项 | 说明 |
|------|------|
| A. POEA 六族封闭集 | `structural` / `behavioral` / `access` / `collaboration` / `data` / `analytical` |
| B. 允许自由字符串 | Editor / 索引无法稳定分组 |
| C. 另造 `flow` 族 | 与 POEA §3 不一致；document-flow 会孤立 |

**推荐：A。** `document-flow` 选 **`data`**（单据派生 + 溯源是数据/身份链语义，不是状态机/审批）。spec/03 行内「流程/结构」改为「数据族（单据派生）」脚注即可。  
**已完成：** registry `document-flow.yaml` 的 `category` 已为 `data`（非 `flow`）。

### 3.2 `render_touches` 键空间

| 选项 | 说明 |
|------|------|
| A. 开放字典 + 文档约定键 | 灵活，难静态校验 |
| B. 封闭顶层键 + 开放值列表 | 如 `actions` / `page_kinds` / `fields` / `grants` / `semantic_paths` / … |
| C. 完全自由 | 与「按语义键分区 overlays」目标冲突 |

**推荐：B。** 顶层键候选（schema 初稿用 enum，值仍可为 string list）：

`actions`, `page_kinds`, `fields`, `grants`, `grant_compose`, `predicates`, `freeze_behaviors`, `routing`, `relation_strengths`, `relation_kinds`, `catalog_roles`, `delete_behaviors`, `validation_kinds`, `state_machines`, `form_intents`, `query_intents`, `semantic_paths`

`semantic_paths` 保持 **informative**（路径提示），不进 Target Preflight MUST，直到 CapIR 形状稳定。

### 3.3 Expansion 操作名（`expansion.operations[].op`）

| 选项 | 说明 |
|------|------|
| A. 每 Pattern 私有 op 名 | 现状；难写统一 schema |
| B. 全局封闭 op 词表 | 过早，会阻碍草案迭代 |
| C. **两阶段**：schema 只约束形状（`op: string` + 常用字段）；词表另附 `expansion-ops.md` 候选表 | 平衡 |

**推荐：C。** meta-schema v0 不冻结全库 op；v1 在 L2 结构/流程族落地后再收紧。  
**现在该做的：** 各 pattern 文档已写清「声明式、不可执行」；禁止把 Tengo/脚本当默认 Expand 面（见 extension-mechanism）。

### 3.4 参数类型系统（`params.*.type`）

Registry 已出现的类型名（候选封闭集，**尚未规范**）：

`entity_name`, `field_name`, `action_name`, `action_list`, `role_list`, `enum`, `enum_list`, `boolean`, `string`, `list`, `map`, `integer`, `expression`, `predicate`（别名？）

| 选项 | 说明 |
|------|------|
| A. 立即封闭上表 | 可能漏 `reference_target` 等 |
| B. `string` 兜底 + `format` 提示 | 弱校验 |
| C. 小型核心集 + `x-pattern-specific` 扩展 | 实用 |

**推荐：C。** 核心：`boolean`, `integer`, `string`, `enum`, `list`, `map`, `field_name`, `entity_name`, `action_name`, `expression`。`role_list` / `action_list` 化为 `list` + `item` 约束。  
Expression 方言本身是 **Kernel/EXPR RFC**，Pattern schema 只声明「此槽是 expression」。

### 3.5 Requires 约束算子（`requires[].constraint.op`）

已出现：`min_items`, `non_empty_list`, `field_exists_on_host`, `readable_by_or_writable_by_present`, 以及大量散文式 constraint。

**推荐：** schema v0 允许 `constraint` 为开放对象 + 必填 `diagnostic`（`PAT-002`/`PAT-003`）；算子词表随 loader 实现增量冻结，不在 schema-prep 假装已完备。

### 3.6 组合代数机器化

POEA §4 / spec/03 §3.2 组合通则仍为 informative；权限细则 [03 §3.2.1](../../spec/03-patterns.md) 已 Specified（RFC-0001 `accepted`）；L3-P/L3-C/WSB 纪律 [03 §3.2.2](../../spec/03-patterns.md) 已 Specified（RFC-0002 `accepted`）；各 Pattern Expand 仍 Unspecified。

**RFC-0002 剩余 Unspecified 与处理优先级**（Validate → WSB 最小语法 → 单跳 L3-P Expand → L3-C 随 RFC-0005 schema → 多跳/拆 Pattern 等语料）：见 [RFC-0002 §11](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md#11-remaining-unspecified--recommended-handling)。

| 选项 | 说明 |
|------|------|
| A. 等 RFC accept 再写 composition schema | 稳；纪律 RFC 已 accept，剩 Expand/schema |
| B. 现在就把 `composition.rules[]` 做成必填机器字段 | 过早，Expand 语义未定 |
| C. **保留 YAML `composition` 为 informative**；meta-schema 标 `additionalProperties` 友好；互斥先走 Validate（`PAT-CONFLICT-001`） | 推荐（对齐 RFC-0002 §11.2 P0） |

**推荐：C。** 冲突诊断码 `PAT-CONFLICT-001` 保留；互斥对（如 L3-P ↔ `controlled_by_parent`）在文档/RFC 写死，schema 用可选 `conflicts_with: [pattern_name]` 列表即可起步。

### 3.7 版本与兼容

| 字段 | 现状 | 建议 |
|------|------|------|
| `spec_version` | Registry 条目格式 | 跟 meta-schema 走；破坏性改格式升 major |
| `version` | Pattern 语义版本 | semver；expansion/params 破坏升 major |
| `status` | `specified-draft` / `proposal-draft` | 保留给人读 |
| `normative_status` | 部分 YAML 已有 `unspecified` | **推荐全库必填**：`specified` \| `unspecified` |

**兼容策略建议：** 旧 BIR 只保证 crud；新 Pattern 参数加字段必须带 default 或显式 `required: false`，否则 major。

### 3.8 参与方 / 身份

跨 ownership、assignment、approval、stakeholder、sharing、rbac：

- BIR：**槽位、岗位码、角色码、谓词形状**；
- 运行时：具体 User/Group 任命、分享行、审批候选人解析结果。

**推荐：** schema 用 `reference_target` 枚举候选 `User` \| `Org` \| `Group` \| `*`（建模者实体名）；禁止 `seed_users` / 具体 id 类 params（已在多篇非示例中否定）。

### 3.10 生命周期交界真空（权限族 A 组审查 2026-08-19 登记）

以下事项是四个权限 pattern（ownership / rbac / org-scope / sharing）两两之间都推给对方或推给 Target 的真空带，逐条登记于此：

| # | 事项 | 涉及 Pattern | 当前状态 | 建议归属 |
|---|------|-------------|----------|----------|
| L1 | **Create 默认属主注入**：create 时 owner 从哪来 | ownership × crud | ownership 声明归属，crud 注入默认值（已落 ownership.md） | 已解决 |
| L2 | **转交时旧属主残留 grant** | ownership × sharing | 旧属主即时不保有任何来自 ownership 源的 grant（已落 ownership.md）；sharing 行清理属 Target 策略 | 已部分解决 |
| L3 | **转交时 sharing 行处置** | ownership × sharing | SF 按规则保留/清除；属 Target 策略，conformance golden 须声明口径 | Unspecified |
| L4 | **「谁能创建分享行」跨实体检查 | sharing × ownership | 记录级约束（只有 owner 或 Modify All 能分享），当前四 pattern 都表达不了 | Unspecified；候选 ownership `may_share` 联动 |
| L5 | **宿主删除时分享行处置** | sharing × master-detail / soft-delete | 分享行成孤儿；须 invariant 级联/禁止择一 | Unspecified |
| L6 | **代建语义**（create 时 owner ≠ creator） | rbac × ownership | 任何持 create 的角色可指定任意属主；SF 用 Created By ≠ Owner 区分 | Unspecified |
| L7 | **角色码词表共享校验** | rbac × org-scope × stakeholder | 三者各自独立 string，无跨 pattern 校验（PAT-003 只查动作名） | 建议实体级/模型级角色词表登记 + 跨 pattern 引用校验 |

### 3.11 权限族 B 划界决议（审查 2026-08-19 · 已按分报告 04 落地 pattern 文档）

| # | 事项 | 涉及 Pattern | 决议 |
|---|------|-------------|------|
| B1 | **委派/代理（delegation）归属** | stakeholder × assignment × approval | 不属 stakeholder（临时 appoint 破坏审计与基数）；划给 assignment（运行时委托）/ approval（审批代理），本版均未规范化——显式划界非真空 |
| B2 | **watcher/订阅型干系人** | stakeholder × notification | 属通知族正交；不塞只读岗位冒充（stakeholder.md「与其它 Pattern」已写） |
| B3 | **L2-D 作 propagation 传导源** | stakeholder × permission-propagation | V1 仅解析 L2-E 岗位码与约定码 owner/assignee；L2-D 源标 Unspecified / Target escape（源侧谓词联编集合化口径未定） |
| B4 | **sharing「子行是否继承父分享」归属** | sharing × permission-propagation | open question 单处维护于 sharing.md；propagation 侧只留链接不另立口径（防漂移成两种答案） |
| B5 | **岗位级字段安全** | field-security × stakeholder | 刻意不支持（岗位记录相关，塞 readable_by 破坏正交性）；正解 = stakeholder 记录轴 grant + FLS 全局 L1；非示例 5 已写 |
| B6 | **ownership 与 stakeholder 并存** | ownership × stakeholder | 属主不自动占岗，须显式 appoint（无 seed_from_owner 隐式注入） |
| B7 | **FLS 不可读者不可写终态校验** | field-security × Target | 双层定价：编译期验 BIR 内子集关系；overlay 保存时拒绝破坏不变量的修改为 Target MUST 契约 |
| B8 | **computed 字段绕过 FLS** | field-security × Expression | 最小禁令已进 Invariants（不得引用受约束字段除非显式继承约束，PAT-003）；完整 WD-32 派生形式化待 RFC |

### 3.12 协作+数据族划界决议（审查 2026-08-19 · 已按分报告 05 落地 pattern 文档）

| # | 事项 | 涉及 Pattern | 决议 |
|---|------|-------------|------|
| C1 | **「Expand 可提议」MAY 措辞** | audit-log × approval × assignment | 全部改确定性规则：approval/assignment 同挂 audit-log → MUST 合并动作事件（audit-log `merge_approval_events` 默认 true 可显式关）；同一 BIR 两次编译产出同一事件集 |
| C2 | **append-only / 固化原子性义务** | audit-log / snapshot × Target | 「沉默排除」升显式义务键：render_touches 增 `freeze_behaviors: [audit_append_only]` 与 `[snapshot_atomic]`（后者=固化与状态变迁原子执行，含 scope 全部行） |
| C3 | **运行时策略的显式排除** | assignment | 负载均衡 / 排班 / 组内再分派策略写进「不适合」非目标清单；BIR 只钉 `auto_assign` 触发面，策略枚举语义全部运行时执行（sequence posture 同款处理） |
| C4 | **「创建人」解析** | assignment | 顺序冻结：created_by → owner-at-create → audit 首条 create；各 Target MUST 同序解析 |
| C5 | **snapshot×document-flow 顺序** | snapshot × document-flow | 钉死：preserve 拷贝当时值（源已冻则拷贝源即冻结值）；目标单 snapshot 按其 on_state 独立执行，两者并存（两侧文档对称落地） |
| C6 | **sequence×document-flow 取号时机** | sequence × document-flow | 取号遵循被派生方自己的 allocate_on（derive ≙ 目标 create）；计数器按目标宿主维度独立 |
| C7 | **sequence×lifecycle 重入取号** | sequence × lifecycle | 正式号至多分配一次：field 空时才分配；同 action 多 transitions 重入不二次取号（幂等守卫） |
| C8 | **reset×mask 日期粒度** | sequence | 静态诊断：reset≠never ⇒ mask 日期 token 覆盖该粒度（PAT-002）；overlay 保存时 Target 管理面 MUST 重验 |
| C9 | **多 snapshot 实例字段交集** | snapshot | 交集非空 → PAT-CONFLICT-001 拒绝（后冻覆盖无定义语义） |
| C10 | **state_change×lifecycle** | audit-log | Requires：events 含 state_change ⇒ 宿主有 lifecycle（PAT-003，静态可查） |

### 3.13 数据族划界决议（审查 2026-08-19 · 已按分报告 06 落地 pattern 文档）

| # | 事项 | 涉及 Pattern | 决议 |
|---|------|-------------|------|
| D1 | **重复派生防护** | document-flow | 增参 `allow_rederive: once（默认）\| many`：产品结构非运行时策略；once = 同一源实例沿边至多一个目标（Expand 投影唯一性意图，运行时拒绝重复）；many = 多次派生的结构前提（部分开票场景） |
| D2 | **源单状态门控定形** | document-flow × lifecycle | 增参 `source_gate`（RFC-0013 §6.2 state 钉子，`entity` 缺省 = `from`，纯引用）；name 无法在 `from` lifecycle states 解析 → PAT-003。原 Unspecified 项关闭 |
| D3 | **映射词汇收死** | document-flow | 「同名或约定映射」废弃，三档显式化：same_name（本版唯一 MUST，宿主无同名字段 → PAT-002）→ rename_1to1（提案，Unspecified）→ expression mapping（禁止，Escape）。开放的「约定映射」= 隐藏映射引擎入口，破坏 Expand 确定性 |
| D4 | **派生实例目标侧校验** | document-flow | 派生实例进入宿主 lifecycle initial state；完整校验属运行时（Expand 不静态保证目标约束满足性，如 date_due 缺省） |
| D5 | **部分派生量跟踪归属** | document-flow × ledger | 划归 ledger 数量账（发票行引用源行 + 过账增量即「从源行扣减」）；document-flow `preserve` 不做 deduct、不发明 `derived_qty`。两份文档划界表对称落地 |
| D6 | **document-flow 补全** | document-flow | 多对一合并派生入「不适合」（显式排除）；行级过滤、目标上下文值重算、源单转换后自动推进、跨 partition 派生（inter-company）入 Unspecified；snapshot×document-flow 顺序、source_gate 两项原 Unspecified 关闭并同步 registry |
| D7 | **`match_on` 唯一性** | import-export | Requires 增静态断言：match_on 字段集满足唯一性（单字段唯一或联合唯一，DL-11/SF external ID 同形）→ 否则 PAT-002。upsert/sync 语义成立的前提 |
| D8 | **dry-run 与报告落盘** | import-export | 隐式 MUST 面增补：dry-run 预检（仅校验不写入、产出同形错误报告）；成功/错误报告可导出为 interchange 文件（大批量时响应装不下；SF success/error 双文件事实标准） |
| D9 | **引用字段解析** | import-export × lookup | 升 MUST（报告二选一取进 MUST，沉默最糟）：reference 字段按目标实体 `match_on` 业务键或 lookup `code_field`（RFC-0007）解析；0/多命中 = 行级错误；不引入第二套 name 模糊匹配通道（Odoo name_search 属 Target 便利） |
| D10 | **sync 收窄与幂等** | import-export | sync_scope MUST 为静态谓词（BIR 可表达 filter）；「当前用户可见集」降为 Target 便利默认、显式非 conformance 口径；「校验失败 → 跳过移除」从建议升 MUST；幂等重放声明（create 重放第二次全行失败 = 预期） |
| D11 | **event_matrix 形状静态校验** | ledger | 三条从测试用例升编译期断言（违反 → PAT-002）：软事件向量 on_hand ≡ 0（I3 静态形态）、transfer 双边对称（I4 静态形态）、声明桶至少一个非零向量；I1 诚实标注为运行时可重放校验能力 |
| D12 | **过账钉子锁形状** | ledger × lifecycle | 增参 `on_transition: {kind: transition, name, entity?, events[]}`（RFC-0013 §6.2 钉子 + ledger 侧 events 载荷；events ∈ 已注册词汇表否则 PAT-002）。原 lifecycle_on_state_post_syntax Unspecified 关闭 |
| D13 | **盘点语义** | ledger | 增参 `adjust_semantics: delta（默认）\| absolute`（absolute = 盘后绝对值系统算差，ERPNext Stock Reconciliation 同形） |
| D14 | **冲销与退货词汇** | ledger | `reverse_hard` 分录 MUST 带 `reversal_link` 回链原分录（部分冲销 Unspecified）；**不采纳新增 `return` 事件词**——退货 = receive/issue（带方向）+ origin 回链（运行时/Target 呈现），理由：事件词汇封闭纪律，另立词会 fork 第二套数量语义（S4 病）；取消策略二分（冲销 vs is_cancelled/cancel-amend）属单据侧 lifecycle/Target |
| D15 | **跨 partition transfer 禁止** | ledger × multi-company | balance_key 含分区维度时 transfer 双侧分区值 MUST 相同；跨 partition transfer 本版**禁止**（非 Unspecified——公司间调拨是 inter-company 派生语义，归 multi-company Unspecified/Declared Service）。UoM、软事件部分满足入 Unspecified |
| D16 | **multi-company 四决议** | multi-company | ① 共享粒度：本版**实体级**，记录级混合（空值并存，Odoo record rule 形状）显式 Unspecified；② `data_crossing` 布尔收窄为 `cross_partition: none\|read_all\|declared_pairs` 枚举（本版仅 none 规范化，其余 Unspecified；布尔无法确定 Expand 谓词形状）；③ 多维匹配定死**全维 AND** + 维度字段 MUST required 禁空（上卷继承/空值共享不是本版语义）；④ check_company 同构不变量（reference→分区宿主的字段分区一致性，静态形状冲突 → PAT-CONFLICT-001，Odoo check_company 同形）。组合规则补 ledger/import-export/document-flow/sequence 四条；company-dependent 字段、active-company 新建默认、inter-company 对开单、consolidation（划归 report 族）入 Unspecified/划界 |

不采纳项登记：分报告 06 建议「ledger 加 `return` 事件词」→ 不采纳（D14 理由）；「跨 partition transfer 禁止或 Unspecified」→ 取禁止（D15，确定性优先）；「import 引用解析进 MUST 或标 Unspecified」→ 取 MUST（D9，可确定性展开且为导入第一痛点）；「multi-company 记录级混合」→ 不承载仅显式 Unspecified（D16①，需空值语义完整规范）。

### 3.9 POEA / inventory 理论滞后

| 滞后点 | 建议 |
|--------|------|
| POEA §3.5 ledger / sequence / document-flow | **已完成：** 已列入数据族正文；`time-series-aggregate` 仍留观察候选 |
| inventory 候选未进 registry | 见 §6 入库门槛；不必全部入库才写 meta-schema |
| Q2C 示例与 lookup/tree/lifecycle 参数纪律不一致 | **已清理：** Q2C 实体不再挂 Pattern `lookup`；弱引用只留 Relation `strength: lookup` |

---

## 4. 21 Pattern 预写完整度（schema 前核对）

图例：● 齐备　◐ 可写 schema 但有脚注　○ 仅有意图/缺口大

| Pattern | Intent/边界 | Params 面 | Requires | Expansion 意图 | Invariants | Composition | render_touches | 备注 |
|---------|-------------|-----------|----------|----------------|------------|-------------|----------------|------|
| crud | ● | ●（空） | ● | ● | ● | ◐ | ● | 实现进度见索引 |
| master-detail | ● | ● | ● | ● | ● | ● | ● | 赖 Kernel 关系强度 |
| lookup | ● | ● | ● | ● | ● | ● | ● | 双轴；Q2C 示例误用 |
| tree | ● | ● | ● | ● | ● | ● | ● | |
| lifecycle | ● | ● | ● | ● | ● | ● | ● | 守卫 expression 未决 |
| approval | ● | ●+proposed | ● | ● | ● | ● | ● | L3 扩展候选多 |
| ownership | ● | ● | ● | ● | ● | ● | ● | X3 Kernel 升格未决 |
| org-scope | ● | ● | ● | ● | ● | ● | ● | WSB 语法未决 |
| rbac | ● | ● | ● | ● | ● | ● | ● | 动作词表开放 |
| field-security | ● | ●+proposed | ● | ● | ● | ● | ● | posture/X7 |
| sharing | ● | ● | ● | ● | ● | ● | ● | G10 |
| stakeholder | ● | ● | ● | ● | ● | ● | ● | L2-D 形状富 |
| permission-propagation | ● | ● | ● | ● | ● | ● | ● | RFC-0002 |
| assignment | ● | ● | ● | ● | ● | ● | ● | |
| audit-log | ● | ● | ● | ● | ● | ● | ● | events 封闭集未决 |
| sequence | ● | ● | ● | ● | ● | ● | ● | mask token 已封闭 |
| snapshot | ● | ● | ● | ● | ● | ● | ● | |
| document-flow | ● | ● | ● | ● | ● | ● | ● | 族别已改为 `data`（曾错位 `flow`） |
| import-export | ● | ● | ● | ● | ● | ● | ● | |
| ledger | ● | ● | ● | ● | ● | ● | ● | RFC-0003；POEA 曾滞后 |
| multi-company | ● | ● | ● | ● | ● | ● | ● | RFC-0006；缺非示例节 |

各篇文末「Schema 前资料」节含本 Pattern 的候选枚举；跨切项以本文为准。实现进度（是否可执行）不在此表，见 [`docs/patterns/README.md`](README.md) 索引。

---

## 5. 写 schema 时建议冻结的全局枚举（草案）

```text
PatternCategory = structural | behavioral | access | collaboration | data | analytical
PatternStatus   = specified-draft | proposal-draft   # 人读
NormativeStatus = specified | unspecified            # 合入/conformance
ConfigPosture   = product | embedded                 # BM-SPEC §1.5
CrudAction      = list | create | get | update | delete
GrantCompose    = monotone_or                        # 记录级；RFC-0001 accepted
DiagnosticPat   = PAT-001 | PAT-002 | PAT-003 | PAT-CONFLICT-001 | PAT-INV-001
                 | PAT-PERM-001..003                   # RFC-0001
```

**不要在 v0 冻结：** 全库 `expansion.operations[].op`、全库业务 `action_name`、Expression 函数表、Target 私有 `semantic_paths`。

---

## 6. Inventory 候选「入库门槛」建议

适用于尚无 `patterns/registry/*.yaml` 的候选（摘自 [corpus/inventory.md](../../corpus/inventory.md)）：

| 候选 | 建议门槛 | 推荐时机 |
|------|----------|----------|
| `polymorphic` | ≥2 系统形态对齐 + 与 Kernel relation 划界 RFC | L3 |
| `bpf` / 封闭步骤模板 | 与 approval / RFC-0004 边界成文；参数蓝本（WD-20） | L3 设计输入，非自由 workflow |
| `comment` / `activity` | 与 audit-log 划界；Journal 字段形态是否 Kernel | 协作族下一波（`notification` 已入库：registry + [`notification.md`](notification.md)；其事件词汇与 audit-log 同源的纪律已定） |
| `soft-delete` / `versioning` | 与 crud.delete unspecified、G14 划界 | 可先 soft-delete |
| `sla-escalation` | ITSM/制造第三证或明确行业库 | 观察→convergent 后再 registry |
| `time-series-aggregate` | IoT/MES 语料复核；勿并入 ledger | 行业库优先 |
| `dashboard` / `report` | 与 Interaction Pattern 分库；权限继承不变量 | 分析族专项 |
| `multi-company` | 与 org-scope / sequence 维度键交互 RFC | 定论级但横切大，单独 RFC |
| `workflow` 图 | **明确不入库**（RFC-0004） | — |

**门槛清单（建议作为 registry PR 模板）：**

1. Intent + BIR/运行时边界；  
2. 核心 params vs proposed/unspecified；  
3. Requires + 诊断码意图；  
4. Expansion 意图（声明式）+ Invariants；  
5. Composition / 互斥；  
6. `render_touches` 草案；  
7. 语料证据强度 ≥ convergent（或行业库声明）；  
8. 证明不可由既有 Pattern 组合表达（POEA 正交性）。

---

## 7. 依赖 / 阻塞关系

```mermaid
flowchart TD
  A[POEA 六族 category 封闭] --> B[meta-schema v0]
  C[render_touches 顶层键] --> B
  D[params 核心 type 集] --> B
  E[RFC-0001 accept] --> F[composition 权限规则机器化]
  G[Kernel 关系强度] --> H[master-detail / lookup Expand]
  I[Expression 方言] --> J[lifecycle 守卫 / sharing predicate]
  B --> K[Registry loader]
  K --> L[非 crud Expand 实现]
  H --> L
  F --> L
```

**可并行、不阻塞 meta-schema v0：** 各 pattern 文档精炼、Q2C 示例纠错、POEA 正文滞后修正、候选入库门槛评审。

---

## 8. 刻意不做（本轮 / schema-prep 范围外）

- JSON Schema / meta-schema 正文与 Go 校验器；  
- 使 19 个 proposal Pattern 的 expansion 可执行；  
- 改 conformance golden / 大规模改 Q2C model；  
- 把 inventory 观察候选批量写成 registry YAML。

---

## 9. 相关链接

- [pattern-field-authoring.md](pattern-field-authoring.md) — 入库核对表七列（Intent/边界、Params、Requires、Expansion、Invariants、Composition、render_touches）含义与写法  
- [spec/03-patterns.md](../../spec/03-patterns.md)  
- [theory/POEA.md](../../theory/POEA.md)  
- [docs/bm-editor-authoring-guide.md](../bm-editor-authoring-guide.md)  
- [RFC-0001](../rfcs/RFC-0001-permission-composition-algebra.md) · [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md) · [RFC-0003](../rfcs/RFC-0003-ledger-multi-bucket-balance.md) · [RFC-0004](../rfcs/RFC-0004-workflow-bir-boundary.md)  
- [corpus/inventory.md](../../corpus/inventory.md) · [spec/appendix-b-open-decisions.md](../../spec/appendix-b-open-decisions.md)
