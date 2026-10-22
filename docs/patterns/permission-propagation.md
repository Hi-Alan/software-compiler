# Permission-Propagation Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-20
> **Authority:** yes（`permission-propagation` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/permission-propagation.yaml`](../../patterns/registry/permission-propagation.yaml)  
> Scope: Business Pattern / access / proposed Level 2（SRA L3-P）  
> Discipline: [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`）

## 应用场景

`permission-propagation` 表达「子实体上的记录级 grant **不单独派人**，而由用户在**源（父）实体**上的具名岗位（或约定退化码），经声明的 `role → ability` 规则沿关联传导而来」。典型说法是「项目文档管理员可读下属合同」「项目经理可改本合同」（对齐 [SRA](../../theory/SRA.md) **L3-P**）。

它适合以下场景：

- 子单据（合同、订单、收款）权限跟父对象岗位走，避免给每条子记录批写 sharing / stakeholder；
- **同宿主多源**：「合同既属项目又关联客户」——多条传导源（`sources[]` 列表）各自声明、单调 OR（SF 隐式共享本就是多源 OR）；
- **子→父只读**：「合同编辑者可读所属客户主数据」——`direction: to_parent_readonly`（SF implicit parent sharing 同构：拥有/被分享子记录访问权 → 父只读）；
- **跟派单走**：`from` 声明 `assignment` 时以约定码 `assignee` 传导（「工单受派人可读下属任务与附件」，SN-32）；
- BIR 必须写出**显式**传导规则（源实体、关联字段、岗位码 → 动作），禁止仅靠约定；
- 与源侧 [`stakeholder`](stakeholder.md) / [`ownership`](ownership.md) / [`assignment`](assignment.md) 及记录轴其它 grant 按 [RFC-0001](../rfcs/RFC-0001-permission-composition-algebra.md) **单调 OR** 叠加。

它不适合：

- 子实体**根本没有独立授权面**、check/list 全部归约到父——那是 [`master-detail`](master-detail.md) × 权限的 **`controlled_by_parent`（L3-C）** 交互，**与本 Pattern 互斥**（见 [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)）；
- 本实例上任命具名岗位——那是 [`stakeholder`](stakeholder.md)（L2-E）；
- 无岗位语义的逐条例外——那是 [`sharing`](sharing.md)；
- 本部门整批可见——那是 [`org-scope`](org-scope.md)；**部门管辖 ≠ 记录岗位传导**——role hierarchy（org-scope）冒充传导是非示例（SF 把 role hierarchy 与 team 分成两个机制）；
- 全局角色 × 动作——那是 [`rbac`](rbac.md)。

**易混句：** 本 Pattern = **声明式岗位传导（L3-P）**；L3-C = **权限随父、无子授权面**。二者不得同挂。

## BIR 包络 vs 运行时（§1.5）

| 进 BIR（不变） | 运行时 |
|----------------|--------|
| `sources[]`（每源：`from` 源实体、`via` 关联字段、`rules`（role → actions）、`direction`） | 源实例上的任命边 / 属主值 / 受派快照 |
| （可选）源角色是否含约定退化码 `owner` / `assignee` | 列表集合化策略（EXISTS / whereHas / 物化） |

见 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。

## 业务需求

- 哪个（子）Entity 声明传导；
- 有几条传导源（多源各配 `from` / `via` / `rules`）；
- 每条源：权限从哪个实体传来（`from`）、子记录如何指向源（`via` reference 字段）、源上哪些 `role_code` 传导哪些动作；
- 方向：默认父→子；是否需要子→父只读（`direction: to_parent_readonly`）；
- 源侧岗位从何处来（通常 `from` 上的 `stakeholder`；可选约定码 `owner` / `assignee`）；
- 与 L3-C、其它记录级 Pattern 如何划界与 OR 组合。

## 解决方案

Pattern 声明挂在**目标（子）实体**上。蓝本（SRA R3 / sra-laravel L3-P）：

```yaml
- name: Project
  patterns:
    - stakeholder:
        roles:
          - { code: manager, cardinality: one }
          - { code: doc_admin, cardinality: many }
        subject_types: [user]
        grant_actions:
          manager: [read, update]
          doc_admin: [read]

- name: Contract
  fields:
    - { name: project, type: reference, target: Project, required: true }
    - { name: customer, type: reference, target: Customer }
  patterns:
    - crud
    - permission-propagation:
        sources:
          - from: Project
            via: project
            rules:
              - { role: doc_admin, actions: [read] }
              - { role: manager, actions: [read, update] }
          - from: Customer
            via: customer
            rules:
              - { role: owner, actions: [read] }
```

多源在**单实例内**表达（`sources` 列表），不违反 [spec/03](../../spec/03-patterns.md) §3.1「同名 PatternInstance 唯一」；各源独立求值后单调 OR。

子→父只读例（合同编辑者可读所属客户主数据；SF implicit parent sharing 同构）：

```yaml
- name: Customer
  patterns:
    - permission-propagation:
        sources:
          - direction: to_parent_readonly
            from: Contract     # 子实体
            via: customer      # Contract 上指向宿主的 reference
            rules:
              - { role: editor, actions: [read] }   # actions MUST ⊆ [read]
```

跟派单走例（工单受派人可读下属任务；`assignee` 约定码，RFC-0013 §6.3）：

```yaml
- name: TicketTask
  fields:
    - { name: ticket, type: reference, target: Ticket, required: true }
  patterns:
    - permission-propagation:
        sources:
          - from: Ticket
            via: ticket
            rules:
              - { role: assignee, actions: [read] }  # Ticket 须声明 assignment
```

Expand 产生权限级 Capability IR 候选：

- 校验每个源：`from` 实体存在；`via` 为指向 `from`（`to_parent_readonly` 时为 `from` 上指向宿主）的 reference；
- 校验每条 `rules[].role` 在源侧可解析（`from` 的 `stakeholder.roles` L2-E，或约定退化码 `owner` / `assignee`，见下）；
- 注入记录级 grant（逐源、单调 OR）：`from_parent`（默认）——`∃ 源 s = host.via` 且用户在 `s` 上具有 `role` 且该 role 对本宿主授予 `actions`；`to_parent_readonly`——`∃ 源实例 s（s.via == host）` 且用户在 `s` 上具有 `role` → 宿主 `[read]`；
- `via` 值为 **null**（可空弱边，[RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md) 强度位）→ 该源**不触发**（lookup 弱边 + 传导是合法组合）；
- 图级校验（Validate 波次，全 Expand 完成后）：**全库传导引用图无环**（`A.via→B` ∧ `B.via→A` → `PAT-INV-001`）；L3-P↔L3-C 互斥为**全局事后断言**（仅单侧声明仍须报 `PAT-CONFLICT-001`）；
- 标注列表须集合化（不得对每行现场走图）；
- **不**注入对象级 rbac；**不**在子实体上伪造 stakeholder 任命边；**不**与 `controlled_by_parent` 同开。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `sources` | source[] | **是** | — | 传导源列表（非空）；多源在单实例内表达（不违反 spec/03 §3.1 同名实例唯一） |
| `sources[].from` | Entity name | **是** | — | 源实体；`from_parent` 时为父，`to_parent_readonly` 时为子；省略 → `PAT-002` |
| `sources[].via` | Field name | **是** | — | 关联 reference：`from_parent` 时为宿主上指向 `from` 的字段；`to_parent_readonly` 时为 `from` 上指向宿主的字段；省略 → `PAT-002` |
| `sources[].rules` | rule[] | **是** | — | 传导规则；每项含 `role`（必填）、`actions`（默认 `[read]`） |
| `sources[].direction` | enum | 否 | `from_parent` | `from_parent`（父→子）\| `to_parent_readonly`（子→父，`actions` MUST ⊆ `[read]`，违者 `PAT-002`） |

> 兼容注记：早期单源写法（顶层 `from` / `via` / `rules`）由 loader 归一为单元素 `sources` 并发 deprecation warning；新 BIR MUST 用 `sources`（旧写法 → `PAT-002`）。

`sources` 空列表或某源缺 `from`/`via`/`rules` → `PAT-002`。`from` / `via` 不可解析 → `PAT-003`。`role` 在源侧不可解析 → `PAT-003`。`assignee` 用于未声明 [`assignment`](assignment.md) 的 `from` → `PAT-003`（RFC-0013 §6.3）。宿主同时声明 `controlled_by_parent`（经 master-detail 交互，含跨实体单侧声明）→ `PAT-CONFLICT-001`（全局 Validate 断言，见 RFC-0002）。

### `sources[].rules[].role`

| 来源 | 语义 |
|------|------|
| `from` 上 `stakeholder.roles[].code`（L2-E） | 标准：源侧具名岗位。**V1 仅解析 L2-E**——L2-D（`derived`）作传导源标 Unspecified / Target escape（源侧谓词联编的集合化组合口径未定，见「尚未确定」） |
| 约定码 `owner` | 当 `from` 声明 `ownership` 时，属主视为退化角色 |
| 约定码 `assignee` | 当 `from` 声明 `assignment` 时，当前受派人（或受派组现任成员）视为退化角色（RFC-0013 §6.3） |

约定码不进模型级角色词表、不可被产品词表遮蔽（RFC-0013 §6.3）。

### `sources[].rules[].actions`

匹配时授予的动作列表；默认 `[read]`。键须 ⊆ 宿主已登记动作词汇（与 rbac 同纪律）；`direction: to_parent_readonly` 时 MUST ⊆ `[read]`——防止子记录 grant 被放大成父记录写权（SF implicit parent sharing 平台内置只读同构）。

## 与 SRA 的关系

[`theory/SRA.md`](../../theory/SRA.md) §6 / §8.3：

> 未入库候选 → **`permission-propagation`（L3-P）**  
> L3-P：声明式 `Parent.role → Child.ability`；与 L3-C **互斥声明**

```text
记录轴:  ownership ∨ org-scope ∨ sharing ∨ stakeholder ∨ permission-propagation ∨ rbac-wide?
结构归约: master-detail → controlled_by_parent（L3-C；与本 Pattern 互斥）
横切:     State ∧ WSB（只能收紧；见 RFC-0002）
```

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| SRA L3-P / sra-laravel | theory/SRA；golden `l3-propagation-parent` | 显式规则 + 集合化 list |
| Salesforce 隐式共享（双向） | SF | 父→子（team 影响关联记录）与**子→父只读**（ImplicitParent）双向形态；多源 OR |
| ServiceNow assignment_group | SN-32 | `assignee` 约定码的派单传导蓝本 |
| 批写 sharing / 子实体 stakeholder | — | **非示例**：授权爆炸、难审计 |
| master-detail  alone | SF-25 | 那是 L3-C，不是按岗传导 |
| role hierarchy（org-scope） | SF | **非示例**：部门管辖 ≠ 记录岗位传导；SF 把 role hierarchy 与 team 分成两个机制 |

## 模式总结

### POEA 六元组

| 要素 | `permission-propagation` 候选定义 |
|---|---|
| Name | `permission-propagation` |
| Intent | 沿关联将源实体岗位（或约定码 owner/assignee）传导为宿主记录级 grant；支持多源与子→父只读 |
| Params | **必选** `sources[]`（每源 `from` / `via` / `rules`，可选 `direction`） |
| Requires | 宿主 Entity；各源 from/via 可解析；源侧角色可解析（L2-E 岗位或约定码；`assignee` 须 from 有 assignment）；非 L3-C；传导引用图无环 |
| Expansion | 逐源注入传导记录 grant；monotone OR；via=null 不触发；标注集合化 list |
| Invariants | 只放开不收紧；不伪造子实体任命；与 `controlled_by_parent` 互斥（全局 Validate 断言）；不把任命人写进 BIR；`to_parent_readonly` 只许 `[read]`；**传导不级联**（多跳须逐跳显式声明） |

### 与其它 Pattern

- **[`stakeholder`](stakeholder.md)：** 通常挂在 `from`；本 Pattern 消费其 **L2-E** `role_code`（L2-D 作传导源 V1 标 Unspecified）。
- **[`ownership`](ownership.md)：** 源侧可用 `role: owner` 退化传导。
- **[`assignment`](assignment.md)：** 源侧可用 `role: assignee` 退化传导（`from` 须声明 assignment；SN-32 派单场景）。
- **[`lifecycle`](lifecycle.md) / State：** **源状态不影响传导 grant 本身**——「项目 close 后 doc_admin 不再可改下属合同」须在**子（宿主）侧**声明 State/WSB 收紧（收紧归 State，RFC-0002）；传导 `rules` 不支持 `when`。
- **[`master-detail`](master-detail.md)：** L3-C 交互与本 Pattern **互斥**（Validate 波次全局断言）；明细无独立授权面用 C，可独立授权子实体用 P。
- **ownership / org-scope / sharing / stakeholder / rbac-wide：** 同记录轴 **OR**（RFC-0001）。
- **[`rbac`](rbac.md)：** 对象轴；传导只贡献记录谓词。

## 非示例

### 1. 用 sharing 批写假装传导

```yaml
# 错误：每个 Contract 插入 RecordShare，模拟「项目经理可见」
```

**正确方向：** 本 Pattern + 源侧 stakeholder。

### 2. 与 controlled_by_parent 同挂

```yaml
# 错误：OrderLine 既 controlled_by_parent 又 permission-propagation
```

**正确方向：** 明细用 L3-C；可独立授权的子实体（如 Contract）用本 Pattern。

### 3. 只靠 master-detail 暗示「经理能读子单」

结构关系 ≠ 岗位传导。无 `rules` 则 BIR 未表达 L3-P。

### 4. 把具体用户写进 rules

```yaml
# 错误
rules:
  - { role: doc_admin, user: user_42, actions: [read] }
```

**正确方向：** 任命在源侧运行时边；BIR 只定 role → actions。

### 5. 用 role hierarchy（org-scope）冒充传导

部门管辖 ≠ 记录岗位传导。「经理看本部门所有合同」若靠加宽 org-scope 实现，泄密面扩大到无岗位关系的记录；SF 把 role hierarchy 与 team 分成两个机制同理。

**正确方向：** 源侧 stakeholder 岗位 + 本 Pattern 显式 `rules`。

### 6. 子→父方向申请写权

```yaml
# 错误：期望「合同编辑者可改所属客户」
- direction: to_parent_readonly
  rules:
    - { role: editor, actions: [read, update] }
```

**正确方向：** 子记录 grant 不得放大成父记录写权——`to_parent_readonly` 的 `actions` MUST ⊆ `[read]`（`PAT-002`）；父侧写权走其自身的授权源。

### 7. 期望传导自动多跳

「孙实体跟祖实体岗位走」未声明中间跳的传导 → BIR 未表达。传导**不级联**：每跳分别声明（中间实体上挂自己的 propagation 实例，其岗位只认该实体自身 L2-E / `owner` / `assignee`）。

## 尚未确定的语义

- 多跳传导（祖 → 父 → 子）是否允许及深度上限——本版锁死**单跳**（RFC-0002 §11.2 P2），多跳须逐跳显式声明；
- 源角色来自 L2-D 推导时的求值（V1 标 Unspecified / Target escape：源侧谓词联编的集合化组合口径未定）；explain 路径标注归 Target；
- `via` 多态 / 多字段关联；
- 与 sharing「子行是否继承父分享」的交界——open question **归属 sharing 文档单处维护**（[sharing.md 尚未确定的语义](sharing.md)），本页不另立第二口径。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `sources[]`：from / via / rules（+direction）；任命仍在源侧运行时 |
| 核心 params | `sources[]`（含 `direction`） |
| proposed / unspecified | 多跳深度（锁单跳）；via 多态；L2-D 作传导源 |
| Requires | 各源 from/via 可解析；角色可解析（L2-E 或约定码，assignee 须 from 有 assignment）；非 L3-C（全局断言）；传导引用图无环 |
| Expansion | 逐源传导记录 grant（OR）；via=null 不触发；集合化 list 标注 |
| Invariants | 只放开；`to_parent_readonly` ⊆ [read]；传导不级联；与 `controlled_by_parent` **互斥** |
| Composition | 纪律 [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`） |
| render_touches | `fields: [record_level_propagation]`；`grants`；`grant_compose` |

**写 schema 候选枚举：** `conflicts_with: [master-detail.controlled_by_parent]`（机器字段候选）；`direction ∈ {from_parent, to_parent_readonly}`；约定码 `role ∈ {owner, assignee}`（RFC-0013 §6.3）。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| 纪律 RFC | [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`） |
| 组合代数 | [RFC-0001](../rfcs/RFC-0001-permission-composition-algebra.md) |
| SRA 对照 | [`theory/SRA.md`](../../theory/SRA.md) §6、§8.3 |
| 实现证明 | [`packages/sra-laravel`](../../packages/sra-laravel/) L3-P；golden `l3-propagation-parent` |
| L3-C 对照 | [`master-detail.md`](master-detail.md)；SF-25 |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
