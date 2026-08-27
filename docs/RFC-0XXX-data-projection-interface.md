# RFC-XXXX: Data Projection Interface Specification (深度参数化版本)

> **Status**: proposal-draft  
> **Author**: Software Compiler team (2026-08-26)  
> **Replaces/Resolves**: DATA-PROJECTION.md §8 开放问题 1–2, 4; PRESENTATION.md Open Question 1  
> **Supersedes**: DP v0 (单实体字段消费集)

---

## 0. One-liner

**DP 接口升级：支持 `includes` 深度参数化（≤5）、声明多 view 投影图、定义聚合需求分类规则，以及 DP 与 reporting/analytics Pattern 的契约。**

---

## 1. Motivation

v0 DP 仅覆盖 **单实体字段消费集**（list columns / form fields），由 field-security grant 裁剪后 Lower 到 Backend/Frontend TIR。  
实际产品页普遍需要关联信息：客户详情页带最近订单、联系人摘要等。当前若无 `includes`，呈现迭代只能转受控扩展或 BIR hack ——二者都违反 [BOSE](../theory/BOSE.md) 半衰期纪律。

本 RFC 定义 DP includes 的 **完整语义**（深度参数化、授权裁剪传播、环路拒绝），并声明聚合需求如何分类进入 reporting/analytics Pattern，而非伪装成呈现变更。

---

## 2. Scope

### In scope

1. `includes` 子句进 PS v1 schema + internal/presentation Go types
2. DP Pass (`internal/projection`) 派生深度可达 5 的关联切片投影（包含授权裁剪传播）
3. 聚合需求分类规则：何时报诊断、何时转 reporting/analytics pattern
4. DP ↔ reporting/analytics Pattern 契约接口定义

### Out of scope

- Presentation 侧图表声明（趋势/柱状/饼图 = PS rendering，不在 pattern 内）
- Query DSL 的 SQL 编译语义（归入 reporting/analytics Pattern YAML spec + Lower）
- Incremental compilation invalidation graph（需 provenance v2）
- Integration Contract / Declared Service 与 DP 的共享投影代数复用（§3.5 DATA-PROJECTION.md 已明确分仓，待后续 RFC）

---

## 3. DP Includes Deep Dive

### 3.1 PS Schema Addition

Presentation Spec schema (`schemas/presentation.spec.schema.yaml`) 扩展 `View` 类型：

```yaml
View:
  type: object
  properties:
    id: {type: string}
    entity: {type: string}
    kind: {enum: [list, form]}
    columns: {$ref: "#/$defs/columns"}
    fields: {type: array, items: {type: string}}
    includes:  # ★ NEW (v1)
      type: array
      $ref: "#/$defs/include_spec"

include_spec:
  type: array
  items:
    $ref: "#/$defs/include_entry"

include_entry:
  type: object
  required: [relation, fields]
  properties:
    relation:       # MUST ∈ root entity declared relations (hard constraint 1)
      type: string
    fields:          # ⊆ target entity fields
      type: array
      items: {type: string}
      minItems: 1    # at least 1 field or empty = diagnostic
    limit:           # optional ceiling; default by Target policy
      type: integer
      minimum: 1
      maximum: 9999
    order_by:        # optional sort hint
      type: array
      items:
        type: string
    depth:            # ★ NEW: max nesting for this include (recursive)
      type: integer
      minimum: 1
      maximum: 5       # HARD CEILING — deeper = BLOCKS EXPANSION
      default: 1
```

**Key decisions**:

| Decision | Choice | Why |
|----------|--------|-----|
| Max depth ceiling | **5** | Hard constraint >5 ⇒ BLOCKS; ≤5 keeps compile-time projection tractable |
| Include `limit` semantics | Declarative only (compile flag); Target enforcement | PS 不应控制 API 响应量，Limit 是编译期提示词（"不要超过 N 条"） |
| Include fields subset | `∩ authorized_set` — 同 root entity 授权裁剪传播 | Include 切片不拥有完整实体生命周期 |

### 3.2 Depth Parameterization Rules

1. **depth=1 (default)**: Expand include as a single-level projection slice; Lower generates 1 additional TIR Resource or inline embedded struct (Target policy).
2. **depth>1 (=2..5)**: Recursive expansion — each included entity may have its own `includes` array which the DP Pass must traverse until depth=0 or no more includes remain.  
   The effective traversal graph MUST be a **DAG** (oracyclic loop detection = PRES-PROJ-003 error).
3. **depth>5**: Diagnostic code `PRES-PROJ-004` with Severity=ERROR — "include depth exceeds maximum (allowed: 1-5)".

### 3.3 Loop Detection Algorithm

DP Derive phase MUST check for include cycles before emitting any projection:

```go
// visitDFS checks the include graph rooted at entity E for cycles.
// Returns visited set and errors on loops.
func visitDFS(entity string, depth int, path []string) error {
    if depth > currentEntity.max_depth {
        return PRES_PROJ_004(depth)  // exceeds ceiling
    }
    if contains(path, entity) {
        return PRES_PROJ_003(entity, path)  // cycle detected
    }
    for _, inc := range includes[entity] {
        targetEntity := resolveRelation(inc.relation).TargetEntity
        visitDFS(targetEntity, depth+1, append(path, entity))
    }
}
```

Diagnostics emitted on loop: `PRES-PROJ-003` (relation cycle A→B→A at depth N).

### 3.4 Authorization Crop Propagation

For each include layer:

```
include_consume_set = include_declared_fields ⊇ BIR_target_entity_known_fields
include_granted     = include_consume_set ∩ field_security.readable_by[target_entity]
include_cropped     = include_consume_set \ include_granted
```

Same as root entity crop logic (§3.1 DATA-PROJECTION.md), cascaded per layer.  
**Implementation note**: `Derive()` must pass a `Grants map[string][]string` to each layer; current grants come from capir (field-security pattern expansion).

### 3.5 Multi-view Entity Projection

同一实体多 view → 多 DP entry，共享底层 Domain API + CapIR。DP Pass 产出中每个 view id 独立记录 consumed fields / granted fields / cropped fields；Backend/Frontend TIR Lower phase 可合并重复字段请求。

---

## 4. Aggregation Request Classification Rules

Per [DATA-PROJECTION.md §3 hard constraint 5](../theory/DATA-PROJECTION.md):  
> "聚合 / 趋势 / 新指标：若需 BIR 未声明的派生事实，属于 **业务或查询能力变更**（或 Declared Function / 受控扩展），不是纯 Presentation 变更。"

### 4.1 Classification Decision Tree

| Input (from PS consumption or includes) | Output | Mechanism |
|------------------------------------------|--------|-----------|
| Fields ⊆ root entity declared fields (no aggregation) | DP v0/v1 normal projection | `Derive()` → granted/cropped, Lower to TIR |
| Include relations with explicit limit/offset/order | Standard include projection (≤5 depth) | DP includes Derive + authorization crop |
| Aggregate operator on non-declared field（SUM(orders.amount), COUNT(items)） | **BUSINESS CAPABILITY CHANGE** | `PRES-PROJ-005` diagnostic → BLOCKS; route to reporting/analytics pattern or Declared Service |
| Trend / time-series metric（month-over-month revenue, retention curve） | **BUSINESS CAPABILITY CHANGE** | `PRES-PROJ-006` diagnostic → route to reporting pattern |

### 4.2 New Diagnostic Codes

| Code | Severity | Message template | Action |
|------|----------|-----------------|--------|
| PRES-PROJ-003 | ERROR | "include relation cycle: {path}" | BLOCKS EXPANSION |
| PRES-PROJ-004 | ERROR | "include depth {d} exceeds maximum (allowed: 1-5)" | BLOCKS EXPANSION |
| PRES-PROJ-005 | ERROR | "aggregate operator on undclared metric — this is a business capability change" | BLOCKS; suggest reporting pattern |
| PRES-PROJ-006 | ERROR | "trend/time-series metric detected in view" | BLOCKS; suggest reporting pattern |

**Rationale**: Aggregation must not slide silently into layout diff. If PS declares `columns: [{name: "sum_revenue", format: "..."}]` — the compiler classifies as PRES-PROJ-005/006 and forces modeler to define it in reporting/analytics Pattern YAML.

### 4.3 When Reporting Pattern vs Declared Service?

| Type | Routing |
|------|---------|
| Read-model aggregation（聚合查询组合） | → **reporting/analytics pattern** (query DSL) |
| Write operation / event / callback / batch sync with side effects | → **Declared Service** (§5 DATA-PROJECTION.md, Integration Contract 分仓) |

---

## 5. DP ↔ Reporting/Analytics Pattern Contract

### 5.1 Direction of Information Flow

```text
reporting/analytics pattern (YAML registry):
    declares: "For entity X, these metrics are queryable, with these dimensions & filters"
    ↓
        produces: CapIR QueryCapabilities[...], EntityCapabilities.QueryDSL
    ↓
DP Pass: may consume QueryIntent from CapIR to build its view's `includes` or cross-entity slices.

PS presentation.yaml:
    declares: "I need Customer → recent orders (projection fields)"
    ↓
        produces: DP view with includes[]
    ↓
Backend/Frontend TIR Lower uses both pattern-derived QueryCapabilities and DP projection to emit real API/data-model code.
```

**Key principle**: **reporting/analytics Pattern declares "what metrics are queryable"; DP and PS decide which ones the page needs.**  
Pattern is source of truth for capability; DP is consumer.

### 5.2 Interface Definition (pseudocode contract)

Reporting/Analytics pattern will set these CapIR fields:

```go
type EntityCapabilities struct {
    // ... existing fields (unmodified) ...

    // Reporting capabilities (populated by reporting pattern Expand)
    HasReportingQueries bool              `yaml:"reporting_queries,omitempty"`
    QueryCapabilities   []QueryCapability `yaml:"query_capabilities,omitempty"`
}

type QueryCapability struct {
    ID          string   `yaml:"id"`             // e.g. "revenue_by_region_monthly"
    Metrics     []Metric `yaml:"metrics"`        // what to aggregate
    Dimensions  []Dimension `yaml:"dimensions"`  // grouping axes
    Filters     []Filter  `yaml:"filters"`      // WHERE / HAVING predicates (DSL)
    MaxPageSize int64     `yaml:"max_page_size,omitempty"` // safety limit from pattern
}

type Metric struct {
    Name        string   `yaml:"name"`         // e.g. "sum_revenue"
    Expression  string   `yaml:"expression"`   // DSL: "SUM(order_line.quantity * line_unit_price)"
    EntityField string   `yaml:"entity_field,omitempty"` // if directly on host entity (shortcut)
}

type Dimension struct {
    Name        string `yaml:"name"`              // e.g. "region", "month"
    EntityField string `yaml:"entity_field"`      // must be BIR-declared field
    DataType    string `yaml:"data_type"`         // date | enum | text | numeric
}

type Filter struct {
    Field     string `yaml:"field"`          // BIR-declared or dimension
    Operator  string `yaml:"operator"`       // eq / neq / gt / lt / gte / lte / in
    Expression string `yaml:"expression,omitempty"` // DSL expression for HAVING-style filters
}
```

**DP Pass reads these from CapIR**. When PS/DP declares a field or metric that requires an undetermined aggregation:

```go
// In projection.Derive():
for _, view := range ps.Views {
    for _, field := range viewConsumptionSet(view) {
        if isMetric(field) && !queryDSLHasCapability(field) {
            diags = append(diags, diagnostic.Diagnostic{
                Code:    "PRES-PROJ-005",
                Severity: diagnostic.SeverityError,
                Message: fmt.Sprintf("aggregate field '%s' needs reporting pattern capability", field),
                Location: ...
            })
        } else if isDimension(field) {
            // OK — dimension can be projected as-is
        }
    }
}
```

### 5.3 Invariant

**Reporting/Analytics Pattern MUST NOT grant visibility.** Only permission patterns (ownership/rbac/field-security) control field visibility. Query capability + DP projection only affects what is readable if already authorized; it does not expand the security boundary.

---

## 6. Summary of Changes from DP v0

| Feature | DP v0 (current) | DP v1 (this RFC) |
|---------|-----------------|------------------|
| Root entity field consumption | ✅ Yes | ✅ Unchanged |
| Authorization crop (granted/cropped) | ✅ One layer | ✅ Cascade to N layers |
| Single-view projection | ✅ Yes | ✅ Yes |
| **includes** | ❌ Not defined | ✅ Defined with relation/fields/limit/order_by/**depth**(1–5) |
| **Loop detection** | ❌ N/A | ✅ DFS cycle alert (PRES-PROJ-003) |
| **Depth limit enforcement** | ❌ N/A | ✅ Hard ceiling 5, PRES-PROJ-004 if exceeded |
| **Aggregation classification** | ❌ Silent or BIR-hack | ✅ PRES-PROJ-005/006 blocking diagnostics → routing to pattern |
| **Multi-view entity projection** | ✅ Implicit (one view = one DP entry) | ✅ Explicit multi-entry per entity, shared Domain API |

---

## 7. Dependencies & Order of Implementation

1. **RFC finalization** ← this document
2. PS schema + Go types for includes (presentation.yaml extension; §3.1)
3. DP Pass: Derive handles includes with depth ≤5, loop detection, authorization crops (§3.4)
4. Diagnostic codes PRES-PROJ-003/004/005/006 registered in `internal/diagnostic`
5. Reporting/analytics Pattern YAML spec (slots → CapIR mapping per §5.2)
6. Go implementation + test for reporting pattern, DefaultRegistry registration

**Sequence: RFC → PS includes support → DP Pass extension → reporting pattern.**  
Report pattern slots must be defined after the RFC interface is frozen.

---

## 8. A Note on Integration Contract Separation (Reiterated)

Per DATA-PROJECTION.md §5: integration contracts (webhooks, partner APIs, ERP sync) are **siblings** of DP in the contract projection family — but MUST NOT enter PS/DP namespace. Writing Partner field mapping into Presentation Spec would violate BOSE "semantic stability / presentation independence" — short-halflife presentation changes would tether long-halflife integration contracts.

This RFC reinforces that boundary: reporting/analytics pattern handles **read-model aggregation within system boundaries**; external-facing data exchange stays with Integration Contract (Declared Service).

---

## 9. One-liner

**DP 通过 includes 声明受约束的关联切片（深度≤5、授权裁剪传播），聚合需求走 PRES-PROJ-005/006 诊断强制进 reporting/analytics Pattern——PS 只消费不定义，pattern 只声明不渲染。**
