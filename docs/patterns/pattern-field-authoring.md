# Pattern 七列字段写作指南

> **Status:** Working notes（非规范）  
> **目的:** 说明入库核对表七列的含义、写法纪律与完整示例，供撰写/审阅 [`docs/patterns/*.md`](.) 与 [`patterns/registry/*.yaml`](../../patterns/registry/) 时对照。  
> **配套:** 跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)；形式化定义见 [theory/POEA.md](../../theory/POEA.md) §2–§4、[spec/03-patterns.md](../../spec/03-patterns.md) §2–§4；**Go 实现侧规范见 [`pattern-implementation.md`](pattern-implementation.md)**（实现步骤 + 验收清单 + 词汇一致性机器断言）。  
> **范本:** [`crud`](crud.md) / [`patterns/registry/crud.yaml`](../../patterns/registry/crud.yaml)（实现进度见 [`README.md`](README.md) 索引）；[`document-flow`](document-flow.md) / [`document-flow.yaml`](../../patterns/registry/document-flow.yaml)（草案完整度高）；[`approval`](approval.md)（人读边界范本）。

---

## 先建立坐标系

POEA 形式化六元组是：

```text
Pattern = (Name, Intent, Params, Requires, Expansion, Invariants)
```

核对表多了两列，因为入库门槛需要它们，但它们**不在**经典六元组里：

| 列 | 与六元组关系 |
|----|----------------|
| Intent/边界 | Intent + 显式非目标（划界） |
| Params 面 | Params |
| Requires | Requires |
| Expansion 意图 | Expansion（今日多数仍声明式、不可执行） |
| Invariants | Invariants |
| Composition | 六元组外；组合代数（POEA §4） |
| render_touches | 六元组外；Pattern→Target 语义键契约（spec/03 §4.1） |

分层纪律（写任何一列前先记住）：

1. `docs/patterns/*.md` = 人读语义与契约  
2. `patterns/registry/*.yaml` = 同契约的机器形状草案  
3. `internal/pattern/*.go` = **唯一执行真相**（可执行集与已知缺口见 [`README.md`](README.md) 索引，机器断言）

禁止用「YAML 写全了」假装已 Expand。

```mermaid
flowchart LR
  BIR["BIR PatternInstance + params"] --> Req["Requires 检查"]
  Req --> Exp["Expansion IR to IR"]
  Exp --> Cap["Capability IR"]
  Cap --> Inv["Invariants 检查"]
  Cap --> RT["render_touches 键"]
  RT --> Tgt["Target overlays 按键分区"]
  Comp["Composition 规则"] -.-> Exp
  Comp -.-> Inv
```

---

## 1. Intent / 边界

### 是什么

- **Intent**：一句话说明「这个 Pattern 给宿主带来什么业务语义」，供人选型与 AI 推荐。
- **边界**：显式写出「不负责什么 / 与近亲如何划界 / BIR 装什么 vs 运行时装什么」。没有边界的 Intent 无法证明正交性（[schema-prep §6](schema-prep-open-questions.md) 入库门槛）。

### 怎么写

Intent 要可证伪、可选型：读者能判断「该不该挂这个 Pattern」。

边界至少覆盖四类：

1. **近亲划界**（如 approval ≠ lifecycle ≠ workflow 图；document-flow ≠ snapshot ≠ sequence）  
2. **BIR 包络 vs 运行时**（规则形状进 BIR；实例进度/具体 id 进运行时）  
3. **与 CRUD/权限的关系**（是否生成动作？是否只收窄？）  
4. **本版明确不做**（写进 `unspecified` / 非示例）

### 好例子（approval）

- Intent：在 lifecycle 之上声明条件人审、角色路由与提交冻结。  
- 边界：不自造状态机；自由编排图不进 BIR；路由 ≠ rbac；副作用走 `actions:`。

### 坏例子

- 「提供强大的审批与工作流能力」——无法选型、无法划界、会吞掉 lifecycle/workflow。

---

## 2. Params 面

### 是什么

挂在宿主 Entity 上时，建模者**可填、须校验**的参数签名：类型、必填、默认值、语义。这是 BIR 包络的「旋钮」，不是运行时表字段清单。

### 怎么写

对每个 param 写清：`name` / `type` / `required` / `default` / `description`，并分三档：

| 档 | 含义 | 写入位置 |
|----|------|----------|
| **核心** | 本版契约必选或有稳定默认 | `params:` |
| **proposed** | 语料支持、L3/RFC 候选 | `proposed_params` 或文档「扩展候选」 |
| **unspecified** | 故意未决 | `unspecified:` |

纪律：

- 只放 **BIR 包络**（角色码、谓词形状、掩码、边声明）；禁止 `seed_users`、具体 instance id、票面进度。  
- 类型跟核心集走：`boolean` / `integer` / `string` / `enum` / `list` / `map` / `field_name` / `entity_name` / `action_name` / `expression`（见 [schema-prep §3.4](schema-prep-open-questions.md)）。  
- 违反类型/必填 → `PAT-002`。
- **策略参数必须显式（写作通则，2026-08-25 结构族审查升格）：** 凡属**业务策略**的自由度（默认归属、auto-inject、删除策略、路由策略等），建模者 MUST 显式选择，编译器**不**替业务填默认值。缺参 → `PAT-002/PAT-003`（让建模者补），而非静默套内置默认。技术默认（如 `deterministic: true`）不受此约束。理由：编译器填业务默认 = 把产品决策埋进工具，租户间不可移植、conformance golden 无法独立于编译器版本复现。先例：tree `root_mode`/`on_delete_children` 须显式（tree.md）、master-detail `ensure_*` 削为 `project_*`（master-detail.md）、sequence 机制参数显式化（sequence.md）。

### 完整形状示例（document-flow 核心面）

```yaml
params:
  from:        { type: entity_name, required: true }   # 源单据
  action:      { type: action_name, required: true }   # convert/generate…
  preserve:    { type: name_list,   required: true }   # 拷贝字段/关系名
  trace_field: { type: field_name,  required: false }  # 省略则要求宿主恰有一个 ref→from
```

BIR 实例：

```yaml
# 挂在目标单据 SalesOrder 上（to = host，无 target 参数）
- name: document-flow
  params:
    from: Quote
    action: convert
    preserve: [customer, lines]
```

对照：`crud` 的 Params 面是 `{}`——「启用标准访问面」本身无业务旋钮。

---

## 3. Requires

### 是什么

Expand **之前**必须成立的前置条件：对宿主、对其他 Pattern、对 params 可解析性。失败用 `PAT-003`（宿主/依赖不满足）或 `PAT-002`（参数本身不合法）——不要混用。

### 怎么写

每条写成可机械检查的断言：`subject` + `constraint` + `diagnostic`；条件性约束用 `when`。

常见主语：

- `host`（必须是 Entity、已有某 Pattern、字段数 ≥1）  
- `params.X`（非空、实体存在、字段落在源/宿主上）  
- 隐式依赖（如 approval → 宿主已有 `lifecycle`）

### 完整形状示例（摘自 document-flow）

```yaml
requires:
  - subject: host
    kind: entity
    diagnostic: PAT-003
  - subject: params.from
    constraint: { op: entity_exists, name: params.from }
    diagnostic: PAT-003
  - subject: params.preserve
    constraint: { op: non_empty_list }
    diagnostic: PAT-002
  - subject: host
    when: trace_field_omitted
    constraint: { op: exactly_one_reference_to, target: params.from }
    diagnostic: PAT-002
```

`crud` 的最小 Requires：宿主 Entity 且 `fields` min_items 1 → `PAT-003`。

---

## 4. Expansion 意图

### 是什么

确定性的 **Business IR → Capability IR** 变换：往 IR 里注入哪些能力片段（动作、页面、边、冻结面、附属实体意图……）。  
POEA 要求可执行；**当前事实**：可执行集与声明式草案的划分以 [`README.md`](README.md) 索引为准（机器断言）；registry YAML 共 22 份，未列入可执行集者是**声明式 ops 意图**，禁止把 Tengo/框架代码当 Expand 面。

### 怎么写

写清四件事：

1. `input` / `output`（通常 `business_ir.entity` → `capability_ir.entity`）  
2. `deterministic: true` + 幂等范围（`same_input_fragment`）  
3. `operations[]`：封闭动词意图（`inject_*` / `project_*` / `ensure_*`），每步写产出物，不写 Laravel/Vue  
4. 与 Params 的解析（`resolution:`）：默认值如何补全

不要写「调用某某服务」；要写「IR 上出现什么语义构造」。

### 对照

**crud（可执行意图 → 已实现）**：`ensure_resource` + `inject_endpoint`（五动作）+ `inject_api/menu` + 两页 `inject_page`。

**document-flow（声明式意图）**：`resolve_trace_field` → `ensure_preserve_resolvable` → `project_document_flow_edge` → `attach_derive_action` → `bind_trace_field`；明确「实例 id 与拷贝值属运行时」。

**approval（人读意图）**：校验 lifecycle → 投影 `when` / 路由挂点 → 纳入 approve/reject → 可选投影待批冻结；**不**自造 states。

---

## 5. Invariants

### 是什么

Expand **之后**必须成立、Validate 可机械验证的性质。失败码 `PAT-INV-001`。  
与 Requires 的分工：Requires = 进门资格；Invariants = 出门质量。

### 怎么写

写成否定式或等式更好验：

- 「动作皆可追溯到宿主」  
- 「不在 BIR 编码实例 id」  
- 「不实现自由 workflow 图」  
- 「重复 Expand 同输入片段结果相等」  
- 「freeze 与 lifecycle.field_rules 合取」  

避免散文愿望：「系统应该好用」。

### 示例（crud）

```yaml
invariants:
  - op: actions_traceable_to_host
  - op: endpoint_actions_subset_of
    allowed: [list, create, get, update, delete]
  - op: references_same_host_entity
    subjects: [endpoints, apis, pages]
  - op: repeated_expansion_equals
    scope: same_input_fragment
```

### 示例（document-flow 划界型不变量）

```yaml
invariants:
  - op: to_equals_host
  - op: does_not_implement_free_workflow_graph
  - op: does_not_implement_snapshot_freeze
  - op: this_draft_one_to_one_only
```

---

## 6. Composition

### 是什么

与其他 Pattern 同挂一宿主时：展开顺序中的位置、显式交互规则、互斥、正交声明。没有 Composition，组合会退化成「靠展开顺序暗覆盖」（POEA §4 明确禁止）。

### 怎么写

每条交互写：`with` + `effect`（或 `semantic`）+ 状态（`proposed_interaction` / 已采纳）+ 证据可选。

覆盖三类：

1. **正交**：各管各的（audit-log 可跟 derive 事件，但不替代 document-flow）  
2. **合取/收窄**：approval 冻结 ∩ crud.update ∩ lifecycle.field_rules  
3. **互斥**：如 `permission-propagation` ↔ master-detail `controlled_by_parent` → `PAT-CONFLICT-001`

展开族序（informative）：结构 → 流程 → 权限 → 协作/数据/分析；同族内依赖方向写死（lifecycle 先于 approval）。

今日 Composition 在 schema 中保持 **informative**（[schema-prep T6 / §3.6](schema-prep-open-questions.md)）；文档必须写清，机器化等 RFC。

### 示例片段（document-flow）

```yaml
composition:
  rules:
    - with: master-detail
      effect: preserve_lines_requires_md_on_both_sides
    - with: lifecycle
      effect: orthogonal_action_not_source_transition
    - with: snapshot
      effect: orthogonal_preserve_may_copy_same_artifact_ref_not_live_link
    - with: approval
      effect: orthogonal_approval_not_derive
```

---

## 7. render_touches

### 是什么

Expand 写入、各 Target 的 `registry.yaml` / 前端配方 **MUST 覆盖** 的 **CapIR/TIR 语义键集合**。  
**不是**「对应哪个 template 目录」，**禁止** `templates/<target>/crud/` 这种按 Pattern 名建一级目录。overlays 按键分区：`actions/`、`page_kinds/`、`fields/`…

规范键名是 `render_touches`（历史文称 `touches` = 同义别名）。

### 怎么写

顶层键走封闭候选（[schema-prep §3.2](schema-prep-open-questions.md)），值是本 Pattern 触及的符号列表：

`actions` · `page_kinds` · `fields` · `grants` · `predicates` · `freeze_behaviors` · `routing` · `semantic_paths` · …

`semantic_paths` 目前 **informative**（路径提示），不进 Target Preflight MUST。

### 示例

```yaml
# crud —— Target 义务最清楚的范本
render_touches:
  actions: [list, create, get, update, delete]
  page_kinds: [list, form]

# approval —— 流程面
render_touches:
  actions: [submit, approve, reject, recall]
  predicates: [approval_when]
  freeze_behaviors: [update_denied_while_pending]
  routing: [approver]
  bypass: [bypass_to]

# document-flow —— 数据边
render_touches:
  fields: [document_flow_edge, document_flow_trace]
  semantic_paths:
    - capability_ir.entities[].document_flow
    - capability_ir.entities[].actions[]
```

---

## 7.1 presentation_defaults（与 render_touches 并列，proposal-grade）

> 规范见 [RFC-0011](../docs/rfcs/RFC-0011-pattern-presentation-defaults-and-interaction.md)（draft）。以下为写作纪律。

### 是什么

Pattern 级**默认呈现**声明。与 `render_touches` 同处 registry 顶层、互为并列：

- `render_touches` = "会碰哪些 IR 语义键"（`actions` / `page_kinds`，封闭集）；
- `presentation_defaults` = "这些 IR 上的默认呈现值"。

### 分层纪律（谁编辑）

- **presentation 维护人**负责 `presentation_defaults`；
- **BM 维护员不碰**：BIR 只声明 `patterns: [crud]`，不写默认呈现；
- 编译器从 `presentation_defaults` → Expand 进 normalized BIR → 投影 `presentation.default.yaml` → 与 `presentation.user.yaml` 三路合并 → 最终 PS。默认 PS **必须**经 normalized BIR 一致点，不得绕开 Expand 直接读 registry。

### 怎么写（只能碰呈现维度）

键集合（仅呈现，MUST NOT 改业务语义）：

- `default_list_columns` / `default_form_fields`：用 `host.` 通配前缀引用实体字段（展开解析为具体字段名）；
- `default_emphasis`：`primary|secondary|muted|status` 封闭枚举；
- `default_groups`：默认分组，可引用 Interaction Pattern（`interaction:` + `interaction_params.condition` 引用 BIR 字段）。

引用 BIR 数据：列表列可用 `compose`（`parts` / `format`）组合多字段；`host.` 前缀须等 Expand 后 normalized BIR 已有该字段才能解析。

### 反例（禁止）

- 在 `presentation_defaults` 里写 `required` / 类型 / 权限 → 违反 PRESENTATION.md §2.2，改了业务语义；
- BM 维护员在 BIR 里直接写默认列序 → 越权，应由 presentation 维护人在 registry 表达。

### 优先级链

`user PS > pattern presentation_defaults > BIR hints`（与 RFC-0010 §6.3 接力；default 物化了"系统级 hint"）。

### Interaction Pattern 写作边界附注

Interaction Pattern **独立目录** `patterns/interaction/*.yaml`，**不在 POEA 六族**（INTERACTION.md §10）。它是**组件间影响**（conditional-reveal / cascading-select / derived …），挂在字段/分组组件上，**不是页面壳**。每个必对应 ≥1 个 template overlay。⚠️ 与 `internal/pattern/interaction.go`（权限 guard）**无关**，勿混淆。页面级 layout（master-detail-edit 等）属 **presentation 的 layout 维度**、归 PS 管辖，与 Interaction Pattern **正交**。

---

## 7.2 义务键族 `freeze_behaviors`（规范化，2026-08-25 横切收口）

> 主报告 S5「Target 义务键族 + conformance 求值口径」的落地。此前义务键逐 pattern 散落自造，本节收口为统一键族。

### 为什么需要义务键

BIR **正确地不表达**事务、原子性与并发（§1.5 / BM-SPEC 边界）——但 Target 实现若分步执行，会呈现「状态已变、数据未冻」等**非法中间态**。义务键把「Target MUST 原子执行 / MUST append-only」等**实现契约**投影进 CapIR：Expand 不执行事务，但**不允许任何合规 Target 实现出中间态**。义务键 ≠ 业务参数：无默认值语义、建模者不填，由 Pattern Expand **无条件投影**。

### 命名与登记纪律

- 命名：`<语义域>_<义务形态>`（snake_case）；`_atomic` = 与某状态变迁原子执行，`_append_only` = 只增不改，`_immutable` = 制品不可变，`_denied_*` = 状态窗内动作拒绝。
- **封闭键族**：新增键 MUST 登记进下表 + 对应 pattern registry `render_touches.freeze_behaviors` 双处，禁止 pattern 私造未登记键（防词汇分裂，同 RFC-0013 纪律）。

### 当前键族登记表

| 键 | 语义 | 归属 pattern | 来源 |
|----|------|-------------|------|
| `audit_append_only` | 审计行只增不改不删；与业务写事务提交 | audit-log | schema-prep C2 |
| `snapshot_atomic` | 固化与 on_state 变迁原子执行（含 scope 全部行） | snapshot | schema-prep C2 |
| `snapshot_artifact_immutable` | 固化制品（`*_ref`）内容不可变 | snapshot | snapshot.md |
| `update_denied_while_pending` | 待批窗内裸 `crud.update` denied（与 lifecycle `field_rules` 合取） | approval | approval.md |

### conformance 求值口径声明（通则）

conformance golden 涉及 **Target 策略自由度**（义务键的实现方式、live EXISTS vs 物化、soft vs hard delete 等）时，golden **MUST 声明求值口径**；不同口径的 Target **不可混跑同一 golden**。先例：sharing 求值策略声明（sharing.md）；import-export「可见集」显式非 conformance 口径（import-export.md）。义务键族的 conformance 断言对象是**终态等价**（任意合规实现不出中间态、终态一致），不是实现路径本身。

---

## 完整对照：同一 Pattern 七列一眼看完

以 **document-flow**（草案最完整）+ **crud**（已接入编译器，实现进度见 [`README.md`](README.md) 索引）对照：

| 列 | crud | document-flow |
|----|------|----------------|
| Intent/边界 | 标准 CRUD 访问面与基础页；不做权限/生命周期/删除策略 | 一对一单据派生+溯源；≠ snapshot/sequence/workflow/approval |
| Params 面 | `{}` | `from`/`action`/`preserve`/`trace_field?` |
| Requires | Entity ∧ fields≥1 | host；from 存在；preserve 非空且可解析；trace 唯一或显式 |
| Expansion | 注入 endpoint/API/menu/list+form（**已实现**） | 投影 derive 边、动作、trace 绑定（**声明式**） |
| Invariants | 动作可追溯、五动作封闭、引用一致、幂等 | to=host、不装实例 id、一对一、不冒充其他 Pattern |
| Composition | 为其他 Pattern 提供动作底面 | 与 MD/lifecycle/snapshot/… 显式正交或前置 |
| render_touches | actions×5 + page_kinds | fields + semantic_paths |

**端到端 BIR 迷你例（Quote→SalesOrder）**——七列如何同时成立：见 [`document-flow.yaml`](../../patterns/registry/document-flow.yaml) 的 `examples[0]`（`quote_to_sales_order_q2c`）：宿主 SalesOrder 挂 `master-detail` + `document-flow`；Expand 候选产出 `document_flow` 边与 `derive_action: convert`；非示例同时钉死「勿挂在源上写 target」「勿把 lifecycle 变迁当派生」「勿把实例 id 写进 BIR」。

---

## 写作检查清单（对应 schema-prep §6）

写完一个 Pattern 的七列后自问：

1. Intent 能否让人 10 秒内决定挂/不挂？边界是否点名近亲？  
2. Params 是否只有 BIR 包络？核心/proposed/unspecified 是否分档？  
3. Requires 是否都能映射到 `PAT-002`/`PAT-003`？  
4. Expansion 是否只描述 IR 构造、且标明可执行 vs 声明式？  
5. Invariants 是否可机械验、是否含「不做 X」划界？  
6. Composition 是否写清正交/合取/互斥，而非依赖展开顺序？  
7. render_touches 是否是语义键而非模板路径？

---

## 相关链接

- [schema-prep-open-questions.md](schema-prep-open-questions.md) — 跨切未决与入库门槛  
- [bm-editor-authoring-guide.md](../bm-editor-authoring-guide.md) — BM Editor 产品侧  
- [spec/03-patterns.md](../../spec/03-patterns.md) · [theory/POEA.md](../../theory/POEA.md)  
- 范本：[`crud.md`](crud.md) · [`document-flow.md`](document-flow.md) · [`approval.md`](approval.md)
