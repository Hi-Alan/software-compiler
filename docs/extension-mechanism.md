# 扩展机制规划

> **Status:** Planning reference（informative，非 normative）  
> **Audience:** 交付团队、客户 Compiler Engineer、学派维护者  
> **MVP 边界：** 见 [MVP.md](../MVP.md)；Render 扩展已可用，Pattern / Interaction Registry 为规划项

本文汇总 **Render、业务 Pattern（POEA）、Interaction Pattern** 三层的扩展模型：今日能做什么、完整系统目标、实现语言选型、声明式 Expand 适用边界与示例。

**相关文档：**

| 主题 | 文档 |
|------|------|
| Render 实操（今日可用） | [mvp/extending-targets.md](mvp/extending-targets.md) |
| 编译流水线 | [mvp/compile-pipeline-intro.md](mvp/compile-pipeline-intro.md) |
| POEA 业务 Pattern | [spec/03-patterns.md](../spec/03-patterns.md)、[theory/POEA.md](../theory/POEA.md) |
| Interaction Pattern | [theory/INTERACTION.md](../theory/INTERACTION.md) |
| Presentation Spec | [theory/PRESENTATION.md](../theory/PRESENTATION.md) |
| 受控扩展 / 能力注册 | [theory/BM-SPEC.md](../theory/BM-SPEC.md)、[spec/05-actions-and-capabilities.md](../spec/05-actions-and-capabilities.md) |

---

## 1. 核心结论

三层扩展**成熟度不同**；客户不应假设「改 YAML 就能扩展一切」。

| 层 | 客户改什么 | 今日 MVP | 完整系统目标 |
|----|-----------|----------|--------------|
| **Render** | 模板 + `target.yaml` steps + `registry.yaml` | **已可用**（通用 CRUD driver + discover） | 细粒度 steps 动词表扩展；可选 WASM |
| **业务 Pattern（POEA）** | 实体上的 `patterns: [...]` | **L2 内置 Go Expand**（`crud`；[`internal/pattern/`](../internal/pattern/)） | 分层 Registry + L1 声明式 YAML |
| **Interaction Pattern** | PS 上的 `interaction: ...` | **未接线**（文档与样例已有） | 独立 Interaction Registry + Expand |

设计意图：**业务语义进 Pattern 库，呈现壳进 Interaction 库，框架词法只在 Render**。客户扩展应遵循同一分层；在生成代码里「偷偷改 Vue/PHP」会在重编译时丢失，且计入 [BOSE §6](../theory/BOSE.md) 的模型外扩展占比。

```mermaid
flowchart TB
  subgraph inputs [客户可编辑输入]
    BIR[Business IR / Model]
    PS[Presentation Spec]
    TPL[templates overlays registry.yaml]
  end

  subgraph compiler [编译器 Pass 链]
    ExpandBiz[Pattern Expand]
    ExpandUI[Interaction Expand]
    Lower[Lower to Target IR]
    Render[Renderer]
  end

  subgraph outputs [产物]
    SW[Deployable Code]
    Escape[受控扩展手写区]
  end

  BIR --> ExpandBiz --> Lower
  PS --> ExpandUI --> Lower
  Lower --> Render
  TPL --> Render
  Render --> SW
  BIR --> Escape
  PS --> Escape
```

---

## 2. Render 扩展

权威实操：[mvp/extending-targets.md](mvp/extending-targets.md)。

### 2.1 在现有 Target 上扩展（不改 Go，客户可做）

1. 在 `templates/<target>/overlays/` 新增 Jet 碎片
2. 在同目录 [`registry.yaml`](../templates/laravel/overlays/registry.yaml) 登记语义键 → 碎片路径
3. 重新 `scc compile`；Preflight 对未注册键报 `scc overlay:` 错误

| registry 段 | 驱动源 | 典型场景 |
|-------------|--------|----------|
| `actions` / `action_methods` | Backend IR `endpoints[].actions` | 自定义 `export`、`approve` 方法体 |
| `columns` | 列类型 | migration 列碎片 |
| `constraints` | validation constraints | Form Request 规则碎片 |
| `widgets` / `field_*` | 字段 `type` | Vue 控件与 setup 碎片 |

**边界：** 若多个 Target 都需要同一**可移植语义**（新字段类型 `money`、新 page kind `detail`），应先扩展 TIR + Lower，再为各 Target 补 registry。

### 2.2 Pattern ↔ Render 契约（语义键，非目录名）

Pattern **间接**决定 Target 要准备哪些碎片：经 Expand → CapIR → Lower → TIR 语义键，再由 `registry.yaml` / 前端配方消费。

| 做法 | 评价 |
|------|------|
| 强制 `patterns/crud/` ↔ `templates/*/crud/` | **禁止**（把业务 Pattern 绑死到 Target 目录） |
| 无约定、随意命名 overlays | **禁止**（新 Pattern 展开出新 action 时 Render 静默缺碎片） |
| **Expand `RenderTouches` ↔ registry / 配方键** | **推荐且已小范围落地** |

`crud` 的 `render_touches`（历史别名 `touches`）见 [spec/03-patterns.md §4.1](../spec/03-patterns.md)；Go：[`internal/pattern/contract.go`](../internal/pattern/contract.go)（`RenderTouches`）。Render 时 Preflight 仍按 **实际 TIR 键**校验；官方 laravel Target 另有静态测试保证覆盖 `crud` 的 `actions`。

新 Pattern 入库时：在 Expand 实现旁声明 `HasRenderTouches`；为每个官方 Target 补齐对应 registry 键或配方支持。

### 2.3 新增 Target（同构 CRUD：不改 Go）

1. 添加 `templates/<target>/{skeleton,overlays,target.yaml}`（见 [`schemas/target.manifest.schema.yaml`](../schemas/target.manifest.schema.yaml)）
2. `driver: generic` + `steps:`（`copy_skeleton` + `backend_crud` 或 `frontend_crud`）；路径在 yaml 中覆盖
3. [`pipeline.DiscoverTargets`](../internal/render/pipeline/discover.go) 自动注册；**无需** blank import、**无需** Target 专用 Go

官方 laravel / vue-tdesign 已用此模式证明。复杂异构再升专用 L2 driver（判据见 [extending-targets.md](mvp/extending-targets.md)）。

### 2.4 未来：WASM 动态加载（开放项）

[TODO.md](../TODO.md) 提到将 render 等编译为 WASM、按配置动态加载——客户不 fork `scc` 也能挂载私有 Renderer。与现有 Registry 并存，尚未设计。

---

## 3. 业务 Pattern（POEA）扩展

### 3.1 模型侧引用（已有语法）

```yaml
patterns:
  - crud
  - ownership: { field: owner }
  - lifecycle: { states: [draft, confirmed] }
```

编译器对每个 PatternInstance 执行 **确定性 IR→IR Expand**，再 Lower 到 Target IR。

### 3.2 新增 Pattern 的分层生态

| 层级 | 维护者 | 示例 |
|------|--------|------|
| 核心库 | 学派 / 厂商 | `crud`、`approval`、`ownership` |
| 行业库 | 行业伙伴 | 制造、贸易、医疗变体 |
| 企业私有库 | 客户 | 本企业独特打法 |

**MVP 已实现（L2 内置 Go）：**

- [`internal/pattern/`](../internal/pattern/) — Pattern Registry + `crud` Expand
- [`internal/pass/expand.go`](../internal/pass/expand.go) — 独立 Expand Pass → [`internal/capir/`](../internal/capir/)
- [`internal/pass/lower.go`](../internal/pass/lower.go) — 仅做 Capability IR + BIR → Target IR 投影
- [`internal/bir/validate.go`](../internal/bir/validate.go) — pattern 名校验委托 Registry

**仍 pending：**

- L1 声明式 Pattern Registry YAML（§7）
- [spec/03-patterns.md](../spec/03-patterns.md) §2.3：Registry 物理格式 **Unspecified**

### 3.3 Pattern 覆盖不了时：受控扩展

| 机制 | 用途 |
|------|------|
| **Declared Function** | 纯计算/校验（如 `credit_score`） |
| **Declared Service** | 外部集成、异步副作用 |
| **命名扩展点** | 事件钩子（对标 Dolibarr triggers） |

计入模型外扩展占比；[BOSE §6](../theory/BOSE.md) 以 20% 为警戒线，超过时说明表达力或适用域可能有问题。

---

## 4. Interaction Pattern 扩展

与 POEA **分库**（[theory/INTERACTION.md](../theory/INTERACTION.md)）。

| | 业务 Pattern | Interaction Pattern |
|--|-------------|---------------------|
| 挂载点 | BIR 实体 | Presentation Spec `views[]` |
| 展开落点 | Business / Target 构造 | Frontend IR 页壳、步骤、槽位 |
| **禁止** | 写 UI 壳 | 改 BIR 权限/状态机 |

**接线后模型侧示例：**

```yaml
views:
  - id: quote.create.wizard
    entity: Quote
    kind: form
    interaction: wizard
    interaction_params:
      steps:
        - { fields: [customer, currency] }
        - { fields: [lines] }
```

**今日：** `scc` 读取输入目录的 `presentation.yaml`（`internal/compile/compile.go:167`）；Interaction Expand 未实现（appendix-b X6 pending）。

---

## 5. 角色与决策树

### 5.1 变更分类（[BOSE 推论 3](../theory/BOSE.md)）

| 变更类型 | 改什么 | 典型角色 | 扩展方式 |
|----------|--------|----------|----------|
| 业务变更 | BIR / Business Model | Business Engineer | 实体、字段、引用官方 Pattern |
| 呈现变更 | Presentation Spec | 产品 / UX | 列序、组合列、绑定 Interaction |
| 模式变更 | Pattern / Interaction 库 | Compiler Engineer | Registry + Expand |
| 技术变更 | Target / Renderer | 前端 / 平台 | overlays + registry 或新 Target |

### 5.2 决策树

```text
我要改的是…

├─ 列表列顺序 / 组合列 / 强调档位
│     → Presentation Spec（接线后）；今日临时用 BIR list_columns hints
│
├─ 页面是向导还是抽屉 / 批量栏
│     → Interaction Pattern（接线后）；未入库 → 受控扩展
│
├─ 新业务规则：审批、归属、主从、状态机
│     → 官方/行业 Pattern；若无 → Declared Function/Service
│
├─ 控件样式、Validation 方言、Controller 方法体
│     → templates overlays + registry.yaml（不改 Go）
│
├─ 换 React / 换后端框架
│     → 新 Renderer + templates
│
└─ 支付、短信、复杂算法
      → Declared Service / Function + 命名扩展点（受控扩展）
```

---

## 6. Expand 实现架构：三层混合

**不建议**用单一语言（Go 脚本 / Tengo 脚本）承担全部客户扩展。

```mermaid
flowchart TB
  subgraph engine [Expand Engine 用 Go 实现]
    Load[加载 Registry 分层]
    Decl[L1 声明式 Expand]
    Builtin[L2 内置 Go Expand]
    Wasm[L3 WASM Expand 宿主]
    Compose[组合代数 + Invariants]
  end

  BIR --> Load
  PS --> Load
  Load --> Decl
  Load --> Builtin
  Load --> Wasm
  Decl --> Compose
  Builtin --> Compose
  Wasm --> Compose
  Compose --> IR[Business / Frontend IR]
```

| 层级 | 实现 | 维护者 | 典型 Pattern |
|------|------|--------|--------------|
| **L1 声明式** | Registry YAML + 封闭动词表 | 客户 / 产品 | Interaction 全族；简单业务变体 |
| **L2 内置 Go** | `internal/pattern/*` 编译进 scc | 厂商 | `crud`、`approval`、`lifecycle` |
| **L3 WASM** | `.wasm` + 稳定 IR ABI | 企业私有库 | 行业复杂模式 |

与 Render 对称：

- Render：**registry.yaml + Jet**（L1）+ 可选 **WASM Renderer**（L3）
- Expand：**Registry + patch**（L1）+ **内置 Go**（L2）+ **WASM**（L3）

### 6.1 为何不采用 Go 脚本 / Tengo 作为默认客户扩展面

| 方案 | 主要问题 |
|------|----------|
| Go plugin | Go 版本锁死、跨平台差 |
| Yaegi / in-process Go | 沙箱弱、生态不成熟 |
| Tengo 等嵌入式脚本 | 组合代数难静态化；Go↔VM 双栈；Invariants 难形式化；与 WASM 插件栈分裂 |

Tengo 在 **规则引擎** 场景合理，但不适合作为 POEA Expand 的默认交付面。若必须用脚本 VM，须配 YAML `render_touches` 侧车，且 Interaction **禁止**脚本化。

**Expand 硬约束：** 确定性、可审计、沙箱、组合代数静态冲突检测（`PAT-CONFLICT-001`）、Interaction 不得改 BIR。

---

## 7. 声明式 Expand（L1）

> **Status:** RFC 草案；语法为设计参考，**非现行 schema**。

### 7.1 三层文本职责

```text
① Pattern / Interaction Registry   — 六元组 + render_touches + expansion
② Business Model / Presentation Spec — patterns: / interaction:
③ Expand Engine（Go）              — 确定性 patch + invariants
```

**声明式** = ① 的 `expansion` 使用**封闭动词表**（`inject_endpoint`、`set_page_shell`…），不是 Turing-complete 脚本。

与 Render 同构：Render 是 **语义键 → Jet 模板**；Expand 是 **语义键 → IR 片段**。

**能否声明式的判据：**

| 适合 L1 | 需 L2 Go 或 L3 WASM |
|---------|---------------------|
| 注入固定形状 IR（端点、页壳、字段、grant） | 多实体复杂图（审批链、ledger、单据转换） |
| 封闭枚举 + Expression（状态集、谓词） | 跨实体图算法、无界迭代 |
| `render_touches` 可静态列出 | 依赖运行时外部数据 |
| Invariants 为子集/引用检查 | 需全局图遍历证明 |

### 7.2 Registry 条目形状（参考）

```yaml
# patterns/registry/crud.yaml
name: crud
layer: business                    # business | interaction
intent: 实体具备标准 CRUD 生命周期与访问动作
version: "1.0.0"

requires:
  entity.fields.min: 1

params: {}

render_touches:                    # 组合代数：静态冲突检测（历史键名 touches）
  backend_ir:
    - schema.tables[]
    - resources[]
    - endpoints[].actions
  frontend_ir:
    - apis[]
    - menus[]
    - pages[]

expansion:
  backend:
    - op: ensure_table
      from: host_entity
    - op: inject_endpoint
      style: rest_resource
      actions: [list, create, get, update, delete]
      validation: from_entity_fields
  frontend:
    - op: inject_pages
      pages:
        - { kind: list, columns: from_list_columns }
        - { kind: form, mode: create }
        - { kind: form, mode: edit }

invariants:
  - op: actions_traceable_to_host
  - op: endpoint_actions_subset_of
    allowed: [list, create, get, update, delete]
```

设想中的 CLI：

```bash
scc compile examples/crm \
  --pattern-registry ./enterprise/patterns/registry \
  --interaction-registry ./enterprise/interaction/registry
```

### 7.3 L1 封闭动词表（RFC 建议）

**Backend / BIR：**

| 动词 | 作用 |
|------|------|
| `ensure_table` / `ensure_resource` | 从 host entity 投影 |
| `inject_endpoint` | actions + validation 模板 |
| `ensure_field` / `ensure_enum_field` / `ensure_reference_field` | 注入字段 |
| `set_relation_cascade` | master-detail |
| `add_state_transition_validation` | lifecycle |
| `inject_record_grant` / `narrow_actions_by_state` | 权限族 |

**Frontend：**

| 动词 | 作用 |
|------|------|
| `inject_api` / `inject_menu` / `inject_pages` | crud 级 |
| `set_page_shell` | list-page / form-page / detail / wizard / modal / drawer |
| `set_wizard_steps` / `inject_filter_bar` / `set_row_actions` | Interaction |
| `attach_overlay` | modal 等叠加层 |
| `compose_shells` | drawer ⊕ form-page |

**Invariants（机械检查）：**

| 动词 | 作用 |
|------|------|
| `fields_subset_of_entity` | wizard / filter / PS |
| `row_actions_subset_of_bir_actions` | Interaction |
| `union_step_fields_eq_view_fields` | wizard |
| `does_not_deny_crud_actions` | 权限单调放开（RFC-0001） |
| `primary_action_exists_in_bir` | modal confirm |

---

## 8. Interaction Pattern：声明式适用性

| Pattern | 声明式 | 边界 |
|---------|--------|------|
| `list-page` / `form-page` / `detail-page` | **强** | detail 需 TIR 增 `kind: detail` |
| `empty-state` / `modal` | **强** | confirm 用 `intent: confirm`，禁止另立 `confirm-dialog` |
| `drawer` / `tabs` / `wizard` / `batch-bar` / `filter-bar` | **强** | wizard 步骤分支超出 L1 → WASM |
| `split-pane` / `inline-edit` | **中** | 窄屏降级归 Renderer |

**组合纪律：** 用 `compose: [drawer, form-page]`，**禁止** `drawer-edit` 等组合名单独入库。

### 8.1 示例：`list-page` + `filter-bar`

**Presentation Spec：**

```yaml
views:
  - id: customer.list.default
    entity: Customer
    kind: list
    interaction: [list-page, filter-bar]
    interaction_params:
      list-page:
        search: name
        row_actions: [view, edit, delete]
      filter-bar:
        fields: [level, owner]
    columns:
      - name: identity
        kind: compose
        parts: [name, level]
        format: "{name} · {level}"
      - { name: phone }
```

**Registry（list-page 片段）：**

```yaml
name: list-page
layer: interaction
requires:
  host_view.kind: list
params:
  search: { type: string, default: name }
  row_actions: { type: array, default: [view, edit, delete] }
render_touches:
  frontend_ir: [pages[].shell, pages[].search, pages[].row_actions]
expansion:
  frontend:
    - op: set_page_shell
      shell: list-page
    - op: set_page_search
      field: "{{ params.search }}"
    - op: set_row_actions
      actions: "{{ params.row_actions }}"
invariants:
  - op: row_actions_subset_of_bir_actions
```

**Expand 后 Frontend IR（示意）：**

```yaml
pages:
  - kind: list
    entity: Customer
    path: /customers
    shell: list-page
    search: name
    row_actions: [view, edit, delete]
    filter_fields: [level, owner]
    columns: [...]
```

### 8.2 示例：`wizard`

```yaml
views:
  - id: quote.create.wizard
    entity: Quote
    kind: form
    interaction: wizard
    interaction_params:
      steps:
        - { title: 基本信息, fields: [customer, currency] }
        - { title: 明细, fields: [lines] }
    fields: [customer, currency, lines]
```

Invariants：每步 `fields ⊆ entity`；各步字段并集 = view `fields`；`steps ≥ 2`。

### 8.3 示例：`modal` confirm

```yaml
views:
  - id: customer.delete.confirm
    entity: Customer
    kind: list
    interaction: modal
    interaction_params:
      intent: confirm
      title: 确认删除
      message_key: customer.delete.warning
      primary_action: delete
```

Invariant：`intent: confirm` 时 fields 必须为 0；`primary_action` 须在 BIR 已声明。

### 8.4 示例：`drawer` ⊕ `form-page`

```yaml
views:
  - id: customer.list.with_drawer_edit
    entity: Customer
    kind: list
    interaction:
      - list-page
      - compose: [drawer, form-page]
    interaction_params:
      drawer:
        anchor: row_action.edit
      form-page:
        fields: [name, phone, level]
```

---

## 9. 业务 Pattern：声明式适用性

| Pattern | 声明式 | 说明 |
|---------|--------|------|
| `crud` | **强** | 今日 [`lower.go`](../internal/pass/lower.go) 可迁 Registry |
| `lookup` / `soft-delete` / `sequence` | **强** | 字段 + action + 守卫 |
| `ownership` / `rbac` / `field-security` | **强** | grant 矩阵 + Expression |
| `lifecycle` | **中强** | states + field_rules + `interactions` 规则表 |
| `master-detail` / `org-scope` / `audit-log` 等 | **中** | 主体 declarative + Expression |
| `approval` / `document-flow` / `ledger` / `workflow` | **弱 → L2/L3** | 多实体、图算法、repost |

### 9.1 示例：`ownership`

完整候选规范见 [`docs/patterns/ownership.md`](patterns/ownership.md) 与 [`patterns/registry/ownership.yaml`](../patterns/registry/ownership.yaml)。

**Registry：**

```yaml
name: ownership
params:
  field: { type: string, default: owner }
requires:
  patterns_present: [crud]
render_touches:
  bir: [entities[].fields[]]
  grants: [record_level]
expansion:
  bir:
    - op: ensure_reference_field
      name: "{{ params.field }}"
      target: User
  grants:
    - op: inject_record_grant
      predicate: "{{ params.field }} == current_user.id"
      actions: [read, update, delete]
      compose: monotone_relaxation
invariants:
  - op: does_not_deny_crud_actions
```

**模型侧：**

```yaml
patterns:
  - crud
  - ownership: { field: owner }
```

### 9.2 示例：`lifecycle` + 组合规则

完整候选规范见 [`docs/patterns/lifecycle.md`](patterns/lifecycle.md) 与 [`patterns/registry/lifecycle.yaml`](../patterns/registry/lifecycle.yaml)。

**模型侧：**

```yaml
patterns:
  - lifecycle:
      field: state
      states: [draft, pending_approval, confirmed, cancelled]
      initial: draft
      field_rules:
        pending_approval: { editable: [] }
```

**Registry 中的 `interactions` 规则表：**

```yaml
interactions:
  - with: approval
    when: both_present
    rule: freeze_actions.update
      during_states: [pending_approval]
```

### 9.3 示例：`master-detail`

```yaml
name: master-detail
params:
  child: { type: string, required: true }
  cascade_delete: { type: boolean, default: true }
  line_order_field: { type: string, default: idx }
requires:
  relation:
    name: "{{ params.child }}"
    type: collection
render_touches:
  bir: [entities[]]
  backend_ir: [resources[].relations, endpoints[].validation]
expansion:
  bir:
    - op: ensure_child_fk
      child: "{{ params.child }}"
      order_field: "{{ params.line_order_field }}"
  backend:
    - op: set_relation_cascade
      child: "{{ params.child }}"
      on_delete: "{{ cascade_delete ? 'cascade' : 'restrict' }}"
invariants:
  - op: child_entity_exists
  - op: collection_relation_present
```

### 9.4 不适用声明式（需 Go / WASM）

```yaml
- document-flow:
    from: Quote
    action: convert
    preserve: [customer, lines]
    target: SalesOrder
```

preserve 映射、溯源链、子实体批量创建宜 **L2 官方 Go** 或 **L3 企业 WASM**。

---

## 10. 产品化差距清单

若要兑现「客户自行扩展三层」：

1. **独立 Expand Pass** + Pattern Registry 物理格式（分层路径、版本、组合规则）
2. **Presentation Spec 接线** + Interaction Registry + Interaction Expand
3. **L1 声明式 DSL RFC** + L2 Go SPI + L3 WASM ABI
4. **Conformance 与诊断**：`PAT-001`、`scc overlay:`、模型外扩展占比报表
5. **（可选）WASM 动态 Renderer/Expand 加载** — [TODO.md](../TODO.md)
6. **命名扩展点生成策略** — 重编译中手写代码如何保留（[BCT §6](../theory/BCT.md) 开放项）

---

## 11. 决策汇总

```text
Interaction（12 条候选）     → 几乎全 L1 声明式
简单业务 Pattern（~10 条）   → L1 声明式
中等业务 Pattern（~8 条）    → L1 + Expression + interactions 规则表
复杂业务 Pattern（~8 条）    → L2 内置 Go；企业变体 L3 WASM
Render                       → 今日 overlays + registry；未来可选 WASM Renderer
填不上的语义                 → 受控扩展（Declared Function/Service + 命名扩展点）
```

**一句话：** 客户在模型里**引用**模式；**定义**新模式走分层 Registry（L1/L2/L3），不要改生成代码当源代码；Render 层**今天就能**通过 overlays 深度定制。

---

## 12. 后续 RFC

| 议题 | 建议文档 |
|------|----------|
| Pattern Registry + L1 DSL | `docs/rfcs/RFC-XXXX-declarative-expand.md`（待起草） |
| WASM Expand/Render 加载 | 与 [TODO.md](../TODO.md) 一并评估 |
| PS + Interaction 接线 | appendix-b X6 关闭项 |
