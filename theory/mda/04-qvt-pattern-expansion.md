# 04 — QVT Relations 声明式转换 → Pattern Expansion 蓝图

> **优先级**：P1 ｜ **关联**：`theory/POEA.md §2`（六元组）、`internal/pattern/contract.go`（Pattern 接口）、`internal/pattern/registry.go`（ExpandContext / ExpandEntity）、`internal/pattern/crud.go`（命令式展开示例）
> **草案标注**：以下草拟片段待 RFC 裁决，MUST NOT 反向定义规范语义。

---

## 1. MDA 原貌（精确引用）

QVT Relations（Query/View/Transformation）语言的核心模式是：**声明"如果源满足 A，则目标应满足 B"，而非"如何从 A 计算出 B"**。这是一种双向、声明式的变换规约，特点：

- `checkonly` domain（仅验证）vs `enforce` domain（执行转换）——对应本项目的 Validate Pass vs Expand Pass。
- `when` / `where` 子句的自然链式组合——对应 Pattern 组合的展开有序规则。
- **多目标一致性**：一个源声明同步影响多个目标方向——对应同一 Business IR 同时展开为后端 + 前端的能力。

QVT 的精髓是"关系契约"而非"转换步骤"：作者描述源与目标之间的不变关系，引擎负责满足它。

---

## 2. 项目现状锚点（已核实）

Pattern 展开在本项目**已是确定性 IR→IR 变换**，结构对：

- POEA 的 Pattern 六元组 `(Name, Intent, Params, Requires, Expansion, Invariants)`（`theory/POEA.md §2`）——`Expansion` 即"确定性的 IR→IR 展开"。
- `internal/pattern/contract.go` 已定义 `Pattern` 接口：`Expand(ctx ExpandContext) (capir.EntityCapabilities, error)`，以及 `ExpandContext{Entity, Params}`、`HostEntity`/`HostField`/`HostRelation` 视图。
- `internal/pattern/registry.go` 的 `ExpandEntity` 已对实体的多个 Pattern 逐一 `Expand` 并 `mergeCapabilities` 合并——这本质上是 QVT 的"多 Pattern 同驻、合并产出"。
- `internal/pattern/crud.go` 的 `CrudPattern.Expand` 已产出 `Endpoints` / `APIs` / `Menus` / `Pages`——即"一个源实体 → 多个目标能力"。

**但展开是命令式的**（见下节缺口）。

---

## 3. 缺口

1. **展开是"步骤式"Go，不是"关系式"声明**：`crud.go` 里是显式构造 `capir.EntityCapabilities{Endpoints: [...], Pages: [...]}`——作者手写"要生成哪些字段"。QVT 主张作者只声明"源满足 X 时目标应有 Y"，由引擎满足。当前写法在 Pattern 数量增长时难以保证多 Pattern 间的不变量合取。
2. **`checkonly` 与 `enforce` 未区分**：当前 `Expand` 一律 `enforce`（产出能力）；QVT 的 `checkonly` 对应 Validate Pass 的"仅验证不展开"，目前 POEA 的不变量检查在 `Validate` 而非 Expansion 里，二者未统一成语义对应。
3. **`when`/`where` 组合规则未形式化**：POEA §4 的"展开有序 / 交互显式化"是文字规则，`registry.mergeCapabilities` 只是机械追加，没有 `when`/`where` 的声明式约束来表达"approval 在审批中状态下收窄 crud 的 update 权限"。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：为 **Level 2+ 的新 Pattern**，把 Expansion 定义为**声明式 relation**（而非命令式 Go 块）。保留 `crud` 等既有命令式实现作为参考实现，但新 Pattern 的 Expansion 用 relation 规约描述，`ExpandEntity` 负责满足它。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 定义 Expansion relation 的形态（`checkonly`/`enforce`、`when`/`where`） | `theory/POEA.md §2` Expansion 段 + `spec/03-patterns.md` | 一个 relation 式 Expansion 例子能静态描述"源→目标" |
| 区分 `checkonly`（Validate）与 `enforce`（Expand） | `internal/pattern/contract.go` 接口演进 | Validate Pass 复用同一 relation 的 checkonly 语义 |
| `when`/`where` 表达 Pattern 交互 | `theory/POEA.md §4` + 组合代数 | approval×crud 的权限收窄能用 `when` 声明而非隐式覆盖 |

---

## 5. 草拟片段（B：待 RFC 裁决）

### B.1 声明式 Expansion relation（草案，对应 POEA 六元组的 `Expansion`）

```yaml
# 草案：Pattern Expansion 用 relation 而非步骤描述
# 概念：source 满足 guard 时，target 应满足 obligations
pattern: approval
expand_relations:
  - when: "host has lifecycle"            # guard（QVT when）
    enforce:                            # enforce domain（QVT enforce）
      - target: EndpointCap.actions
        satisfies: "contains approve, reject"
      - target: EntityCapabilities.pages
        satisfies: "contains approval-todo list"
    checkonly:                          # checkonly domain（仅验证，不产出）
      - target: host.lifecycle.transitions
        satisfies: "all transitions have approver role"
  - when: "host also has crud and state == 'in_review'"
    where:                              # where：交互显式化（QVT where）
      - narrow: "crud.update permission"
        to: "frozen during in_review"
```

> 语义：`enforce` 由 `ExpandEntity` 满足并产出 CapIR；`checkonly` 由 Validate Pass 检查；`where` 显式描述跨 Pattern 交互（对齐 POEA §4 规则 2「交互显式化」）。

### B.2 Go 接口演进草图（草案，不改现有 `crud.go`）

```go
// 草案：在现有 Expand 之外，新增 Relation 式 Expansion 契约。
// 现有命令式 Pattern 仍实现 Expand；新 Pattern 可选实现 Relations。

type RelationExpansion interface {
    // Checkonly 返回需验证的性质（由 Validate Pass 检查）
    Checkonly(ctx ExpandContext) []Obligation
    // Enforce 返回目标应满足的产出（由 ExpandEntity 满足）
    Enforce(ctx ExpandContext) []Obligation
}

type Obligation struct {
    Target   string // 如 "EndpointCap.actions"
    Satisfies string // 如 "contains approve"
    When     string // guard 表达式（复用 spec/04 Expression）
}
```

### B.3 conformance 用例（草案，追加到 `conformance/level-3/quote-to-cash/manifest.yaml`）

```yaml
  # --- QVT 式 Expansion ---
  - id: pat.expand_relation.approval_enforce
    expect: "approval enforce 产出 EndpointCap.actions ⊇ {approve, reject}"
    spec: theory/POEA.md#2-expansion
  - id: pat.expand_relation.crud_freeze_when
    expect: "crud.update 在 in_review 被 where 收窄为 frozen"
    spec: theory/POEA.md#4-composition
```

---

## 6. 关联 RFC / 规范章节

- `theory/POEA.md §2`（六元组，已有）、`§4`（组合代数，已有）
- `internal/pattern/contract.go`（`Pattern` / `ExpandContext`，已有）
- `internal/pattern/registry.go`（`ExpandEntity` / `mergeCapabilities`，已有）
- `docs/rfcs/RFC-0004-workflow-bir-boundary.md`（workflow 边界，Expansion 不进图）
- 上游思想：`theory/MDA-Legacy.md §4`
