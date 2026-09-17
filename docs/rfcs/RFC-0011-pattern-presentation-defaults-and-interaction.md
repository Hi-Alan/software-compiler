# RFC-0011: Pattern-Level Presentation Defaults & Interaction Patterns

| Field | Value |
|-------|-------|
| **Status** | `draft`（proposal-grade，loader 未实现） |
| **Created** | 2026-08-05 |
| **Closes** | 呈现层规范空白：默认 Presentation Spec 的权威来源层级、用户覆盖的合并语义、Interaction Pattern 的独立定义与边界 |
| **Spec impact** | [spec/03-patterns.md](../../spec/03-patterns.md)（crud 呈现默认）、[theory/PRESENTATION.md](../../theory/PRESENTATION.md)（§2.2/§4/§5/§6）、[theory/INTERACTION.md](../../theory/INTERACTION.md)（§2.3/§7/§9/§10）、[schemas/presentation.spec.schema.yaml](../../schemas/presentation.spec.schema.yaml) |
| **Conformance** | 规划中（proposal-grade，loader 未实现） |
| **Reference** | [RFC-0010](./RFC-0010-lookup-expansion-enrichment-presentation.md) §6.3（BIR hint 与 PS 优先级）、[patterns/registry/crud.yaml](../../patterns/registry/crud.yaml)（render_touches 同位）、[theory/INTERACTION.md](../../theory/INTERACTION.md) §9（跨槽关系 12 枚举） |

---

## 0. Proposal-Grade 声明

> **本文档所有新增载体（`patterns/registry/*.yaml` 的 `presentation_defaults` 段、`patterns/interaction/*.yaml`）均为 proposal-grade 草案。当前 loader 未实现、不参与 `scc compile` 真实管线。执行真相仍仅 `internal/pattern/crud.go`（business pattern）与 `internal/presentation/spec.go`（PS 解析）。本 RFC 目标是先把"默认呈现从哪来、谁编辑、如何合并"以及"Interaction Pattern 如何定义"钉死，为后续接线 RFC 与 loader 预留接口。**
>
> **接线状态（2026-09-17）：** PS 正文中的 form `groups`（及等价 `blocks` / `type: field-group`）已由 `presentation.x6` 接线（Validate → Frontend IR `pages[].blocks[]` → vue-tdesign 分段渲染）。`presentation_defaults` loader 与三路合并**仍未**实现；`groups[].interaction` **仍未**接线。

---

## 1. Summary

当前依据 BM 编写 Presentation Spec（PS）与 Interaction Pattern 缺乏明确规范。本 RFC 收口三件事：

1. **默认 PS 的权威来源上提到 Pattern Registry**：在 `patterns/registry/*.yaml` 新增 `presentation_defaults` 段（与 `render_touches` 同位），由 **presentation 维护人**编辑，**BM 维护员不触碰**。它声明该 pattern 在所有宿主上的默认呈现（列序、表单字段、强调）。
2. **默认 PS 的生成与合并语义**：定义层级 `Pattern 默认 → Expand 进 normalized BIR → 编译器投影 presentation.default.yaml → 与 presentation.user.yaml 结构化三路合并 → 最终 PS`，并钉死优先级链 `user PS > pattern presentation_defaults > BIR hints`。
3. **Interaction Pattern 独立定义**：Interaction = **组件间影响**（显隐/联动/派生），挂在字段或分组组件上；独立目录 `patterns/interaction/*.yaml` 定义，每个必对应 ≥1 个 template overlay；规范含 `level / name / params / effect`。页面级 layout（master-detail-edit 等）属 **presentation 的 layout 维度**，归 PS 管辖，与 Interaction Pattern **正交**。

---

## 2. Motivation

- **默认呈现的来源不清晰**：今日 MVP 里列表列序 / compose / emphasis 是编译器从 BIR hints 推断补全的"过渡 hint"（RFC-0010 §6.3）。它们隐式、不可审计、BM 维护员易误改业务语义。把默认行为显式物化为 `presentation.default.yaml` 并上提到 Pattern Registry，使其可读、可 diff、可审查，且把"过渡 hint"从 BIR 剥离，更贴合 PRESENTATION.md §6 迁移方向。
- **用户修改无合并规范**：BM 变更后重新生成默认 PS 时，用户已做的呈现定制如何保留/合并无定义。本 RFC 钉死结构化三路合并（非文本 git merge），冲突即诊断。
- **Interaction Pattern 无载体**：INTERACTION.md 已定义 `Relation = (Kind, Source, Target, Condition, Effect)` 与 §9 的 12 个跨槽关系种类，但"如何把它写成可复用、可扩充的 pattern 文件 + 对应 template overlay"未定义，且明确"不在 POEA 六族"（§10）。本 RFC 给出独立 `.yaml + overlay` 形态。

**不得声称语料完备。** interaction 仅以 `conditional-reveal` 做示范，其余 11 个 Kind 待各自扩充。

---

## 3. 默认 Presentation Spec 的层级与来源

### 3.1 来源层级（单向投影，非环形）

```
patterns/registry/*.yaml          presentation_defaults  (presentation 维护人编辑)
        │  Expand (business pattern pass)
        ▼
normalized BIR                    含 pattern 投影的呈现默认（中间真相）
        │  编译器投影 (project)
        ▼
presentation.default.yaml         ← 生成物，非手写，可被用户 review/diff
        │  结构化三路合并 (base=上次默认, ours=新默认, theirs=用户覆盖)
        ▼
presentation.user.yaml            ← presentation 维护人增量覆盖（落盘完整 PS，非 patch）
        │
        ▼
最终 PS  ──(+ BIR)──▶  Frontend Target IR  ──▶  compile
```

**关键纪律**：默认 PS **必须**经 normalized BIR 这一致点投影，**不得**让生成器绕开 Expand Pass 直接读 registry。否则 BM 字段变更后 default 与 BIR 失同步。这与 schema-prep §1 分层纪律一致：registry 是 proposal-grade 物理格式，执行真相仅 `crud` Go 展开。

### 3.2 三文件结构

| 文件 | 编辑者 | 性质 | 说明 |
|------|--------|------|------|
| `presentation.default.yaml` | 编译器 | 生成物 | 从 normalized BIR 投影，权威、可重生成 |
| `presentation.user.yaml` | presentation 维护人 | 手写 | 完整 PS，只含呈现维度增量（override / 增 / 删） |
| 合并产出（内存或 `presentation.merged.yaml`） | 编译器 | 生成物 | 结构化三路合并结果，进入 Frontend IR |

> **diff 是展示层，落盘是完整 user PS**。diff（`scc diff-presentation`）仅向用户呈现"user 相对 default 改了什么"，落盘仍是完整 `presentation.user.yaml`，符合项目"可 diff 审计、人可手改"的一贯纪律。

### 3.3 合并语义（结构化三路，非文本 merge）

合并是**字段级三路合并**，不是通用文本 diff/merge：

- `base` = 上一次生成的默认 PS；
- `ours` = 本次重新生成的默认 PS（BM 变更后）；
- `theirs` = 用户 `presentation.user.yaml`。

冲突处理（冲突即诊断，符合 RFC-0010 "冲突即错误"纪律）：

| 场景 | 行为 |
|------|------|
| 用户删了默认某列，BM 加了同名字段 | 默认不得静默复活该列；以用户删除意图为准 |
| 用户加了 compose 列 | BM 变更不冲掉 |
| BM 重命名字段 | 默认 PS 该列名变；用户 PS 旧列名失效 → 报 `PRES-MERGE-001` |
| 用户 PS 引用不存在的字段/实体 | 编译错误（PRESENTATION.md §2.2 静态语义） |

新诊断码（proposal-grade，落地时在 `internal/presentation/spec.go` emit）：`PRES-MERGE-001`（合并冲突：字段重命名/删除导致用户引用失效）。沿用 `PRES-` 前缀风格（参照 `PAT-INV-` / `PAT-CONFLICT-`）。

### 3.4 优先级链

```
user PS  >  pattern presentation_defaults  >  BIR hints
```

- `user PS`：最高，用户显式覆盖；
- `pattern presentation_defaults`：pattern 级默认，物化了"系统级 hint"；
- `BIR hints`：最低，今日 MVP 的过渡补全，最终被物化进 default。

与 RFC-0010 §6.3 "BIR hint 与 PS 优先级"接力，且 default 物化了 hint，故不冲突。

### 3.5 硬约束（MUST NOT）

PRESENTATION.md §2.2：`presentation_defaults` **MUST NOT** 改变业务语义——不得重定义 `required` / 类型 / 权限。它只能定义呈现维度：

- **允许**：`default_list_columns`（列序）、`default_form_fields`（表单字段序）、`default_emphasis`（primary\|secondary\|muted\|status）、`default_groups`（分组）、交互绑定引用。
- **禁止**：required / 类型 / 权限 / 任何改变 BIR 语义的声明。

---

## 4. `presentation_defaults` 在 Pattern Registry 中的形态

挂在 `patterns/registry/*.yaml` 顶层，与 `render_touches` **并列**（sibling）：

- `render_touches` = "会碰哪些 IR 语义键"（`actions` / `page_kinds`，封闭集，见 `internal/pattern/contract.go`）；
- `presentation_defaults` = "这些 IR 上的默认呈现值"。

二者**不重复定义 key**。

### 4.1 引用 BIR 数据：`host.` 前缀 + compose

`presentation_defaults` 在 registry 里用 `host.` 通配前缀引用宿主实体字段（既有稳定约定，见 `crud.yaml` inject_page + naming + examples），展开时解析为具体实体字段：

```yaml
presentation_defaults:
  default_list_columns:
    - host.name            # 通配前缀，展开解析为具体实体字段名
    - host.phone
    - name: summary        # compose 组合列，引用多字段
      kind: compose
      parts: [host.name, host.phone]
      format: "{name} · {phone}"
  default_form_fields: [host.name, host.phone, host.email]
  default_emphasis:
    host.name: primary
```

> `compose` 是 `Column.kind` 枚举值（schema 侧列叫 `columns`，BIR 侧叫 `list_columns`）；`parts` / `format` 在 compose 列内部。registry 物理格式偏 BIR/registry 视角，子键沿用 `default_list_columns` / `default_form_fields`，与 `render_touches` 同处一致。

### 4.2 默认分组 + Interaction 引用（示范见 §6）

`presentation_defaults` 可声明默认分组并引用 Interaction Pattern（`patterns/interaction/*.yaml`）：

```yaml
presentation_defaults:
  default_groups:
    - id: vip_section
      fields: [host.vip_level, host.vip_note]
      interaction: conditional-reveal
      interaction_params:
        condition: "host.type == 'vip'"   # 引用 BIR 字段，展开后解析
```

> 注意：`host.type` 须在 Expand 之后 normalized BIR 已有该字段才能解析，**再次印证 default PS 必经 normalized BIR 一致点**。

---

## 5. Interaction Pattern 独立定义

### 5.1 本质：组件间影响，非页面壳

Interaction Pattern = **组件之间的影响关系**（显隐 / 联动 / 派生），挂在**字段或分组组件**上。它**不是** `list-page` / `form-page` 那种页面壳（那是 Outer / PS 的页面语境）。本定义对齐 INTERACTION.md §2.3 `Relation = (Kind, Source, Target, Condition, Effect)` 与 §9 跨槽关系。

**每个 Interaction Pattern 必对应 ≥1 个 template overlay**（作为其实现的一部分），`.yaml` 定义逻辑契约，overlay 实现具体组件行为，二者打包 = 一个完整可复用的 Interaction Pattern。这与现有 `templates/laravel/{skeleton,overlays}` overlay 机制天然对齐。

### 5.2 物理落点：独立目录 `patterns/interaction/`

```
patterns/interaction/<name>.yaml
templates/<target>/overlays/interaction/<name>/   # 每个 interaction 必对应 ≥1 overlay
```

> ⚠️ **命名冲突声明**：`patterns/interaction/` 目录与 `internal/pattern/interaction.go` **无关**。后者是 capability 非单调交互（permission guard，`add_guard` / `replace_if`），语义正交。本 RFC 的 Interaction Pattern 是**呈现侧**组件间影响，不在 POEA 六族（INTERACTION.md §10）。二者不得混淆，未来若担心歧义可改名目录为 `patterns/interaction-pattern/`，但本 RFC 采用 `patterns/interaction/` 并在文档显式区分。

### 5.3 规范形态（草案）

```yaml
# patterns/interaction/conditional-reveal.yaml (草案形态)
name: conditional-reveal
level: group                 # field | group | page —— 适用级别
params:
  condition: string          # 引用 BIR 字段的表达式, 如 "host.type == 'vip'"
effect:
  kind: reveal               # 复用 INTERACTION.md §9.1 封闭枚举之一
  source: <component>        # 触发组件(字段/分组)
  target: <component>        # 受影响组件
overlay: templates/<target>/overlays/interaction/conditional-reveal/  # 必对应 ≥1 overlay
```

规范必须定义四元组：**适用级别（level）/ 名称（name）/ 参数（params）/ 影响（effect）**。编译环节参与度可能不高，故用独立 `.yaml + overlay` 自包含完成、便于扩充。

### 5.4 在 Presentation 中如何使用

interaction 绑定在**字段/分组组件**上，而非页面上：

```yaml
views:
  - id: customer.form.default
    kind: form
    groups:
      - id: vip_section
        fields: [vip_level, vip_note]
        interaction: conditional-reveal     # 引用 patterns/interaction/conditional-reveal.yaml
        interaction_params:
          condition: "customer.type == 'vip'"   # 引用 BIR 字段
```

`interaction_params` 的值即引用 BIR 数据的入口，语法同 `compose.parts` 字段引用。

### 5.5 与 Presentation 的正交边界（重要）

```
presentation = layout(页面结构, 如 master-detail-edit, PS 管辖)
             + components(组件选择/参数)
             + interactions(组件级影响, 引用 patterns/interaction/*.yaml)
```

- **Interaction Pattern**（本 RFC）：严格 = 组件间影响（conditional-reveal / cascading-select / derived 等）。
- **页面级 layout（master-detail-edit 等）**：属 **presentation 的 layout 维度**，是 PS 的 `kind` / 页面骨架，归 PS 管辖。**不在本次 interaction 范围**。

> 命名提示：INTERACTION.md §9.1 的级联选择 Kind 名为 **`cascading-select`**（非 `cascade`）；其余 11 个 Kind（filter-linkage / enable-disable / read-only / derived / default-value / conditional-required / range-gating / master-selection / selection-action / badge-count）待各自扩充。

### 5.6 本次范围（YAGNI）

- 仅以 `conditional-reveal` 做形态 + 一个示范（yaml + overlay 落点注释，不写实际 overlay 文件）；
- 其余 11 个 Kind 待各自扩充；
- 不实现 loader、不改 `internal/pattern/crud.go`（PS `groups`/`blocks` 已由 `internal/presentation/spec.go` 接线；`PRES-MERGE-001` 仍为 TODO）。

---

## 6. crud Pattern 最小示范（proposal-grade）

`patterns/registry/crud.yaml` 新增 `presentation_defaults` 段（完整内容见该文件）。要点：

- `default_list_columns` / `default_form_fields` 用 `host.` 前缀引用实体字段；
- 一个 `compose` 组合列示范（`summary`）；
- 一个 `default_groups` + `conditional-reveal` 引用示范（condition 引用 `host.type`）；
- 段头注释 `proposal-grade: loader 未实现`。

---

## 7. 与既有规范的接力

| 既有规范 | 接力点 |
|----------|--------|
| RFC-0010 §6.3 | BIR hint 与 PS 优先级；default 物化 hint，优先级链 `user > pattern默认 > BIR hints` |
| PRESENTATION.md §2.2 | `presentation_defaults` MUST NOT 改业务语义 |
| PRESENTATION.md §5 | compose / parts / format 复用为引用 BIR 数据的机制 |
| PRESENTATION.md §6 | 把"过渡 hint"从 BIR 剥离，上提到 registry |
| INTERACTION.md §2.3 / §9 / §10 | Relation 四元组、12 Kind 封闭枚举、不在 POEA 六族 |
| schema-prep §1 | registry 为 proposal-grade 物理格式，执行真相仅 Go 展开 |

---

## 8. 后续工作（不在本 RFC）

- [ ] 实现 `presentation_defaults` loader 与 `presentation.default.yaml` 投影 Pass；
- [ ] 实现结构化三路合并 + `PRES-MERGE-001` emit；
- [ ] `patterns/interaction/conditional-reveal.yaml` 对应的真实 template overlay；
- [ ] 页面级 layout pattern（master-detail-edit 等）的形态定义（归 PS 管辖维度）；
- [ ] 其余 11 个 Interaction Kind 的 `patterns/interaction/*.yaml` 扩充。

---

## 9. 关键术语复用清单（避免术语漂移）

| 类别 | 复用名称 |
|------|----------|
| 段名 | `presentation_defaults`、`render_touches`（同层并列） |
| 子键 | `default_list_columns`、`default_form_fields`、`default_emphasis`、`default_groups` |
| 宿主前缀 | `host.name` / `host.label` / `host.list_columns` / `host.form_fields` |
| 呈现值 | `emphasis` 枚举 `primary\|secondary\|muted\|status`；`compose`/`parts`/`format` |
| 关系 Kind | §9.1 的 12 条封闭枚举（`conditional-reveal`、`cascading-select` 等） |
| 视图字段 | `interaction` / `interaction_params` / `relations[]`（设计态，先不接线） |
| 诊断前缀 | `PRES-`（呈现层）、`PAT-`（pattern 层）；合并冲突 `PRES-MERGE-001` |
