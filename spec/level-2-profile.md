# BM Spec Level 2 Profile

> Status: Normative  
> Spec version: `0.3.0-rc.1`
> BIR serialization: `0.3`

## 1. Scope

**L2-SCOPE-001 — Cumulative closed profile.** Level 2 is cumulative: every Level 2 implementation MUST conform to Level 1.
It adds the following closed, executable set:

- `master-detail` relation ownership;
- scalar CEL validation, invariants, and read-only computed fields;
- a single-field `lifecycle` state machine;
- `ownership` and `rbac` authorization with monotone OR record grants.

`lookup` is a reference-implementation extension and is not a Level 2 MUST.
org-scope, sharing, field-security, permission propagation, aggregate or
multi-hop CEL, injected functions, approval, free workflow,
`percent`/`journal`（0.4 候选）,
Presentation Spec, Interaction Pattern, and authentication UI are out of scope.
`integer`, `boolean`, and `principal` are in scope as kernel scalar types (see [02-kernel.md §2.4](02-kernel.md)).
`lookup` is a reference-implementation extension and is not a Level 2 MUST.
money/decimal/quantity/address were previously in scope and have been specified
since 0.3.0 — they are no longer listed here.
`date`/`datetime` were previously in scope and have been specified since 0.5.0
([RFC-0023](../docs/rfcs/RFC-0023-bir-temporal-types.md)) — they are no longer
listed here.

`reporting` is a **Level 2 optional surface**: an implementation MAY reject a
document that declares it. An implementation that accepts
`patterns: [reporting]` MUST satisfy §5.2 and
[03-patterns.md §4.2](03-patterns.md). It is not part of the closed Core set
above.

## 2. Serialization and compatibility

**L2-SER-001 — Versioned closed serialization.**

- A Level 2 document MUST declare a root `version` in **`"0.1"` … `"0.6"`** (inclusive). Each capability MUST be gated by its BIR version threshold; declaring a type or construct below its gate MUST emit `PROC-001` (unsupported for that root version).
- A `0.1` document is validated strictly against the Level 1 Profile and MUST
  reject Level 2 fields, relation strength, Pattern parameters, and Patterns.
- Unknown fields and multiple YAML documents are `PROC-004`.
- Normalize, Expand, Lower, diagnostics, and generated artifacts MUST be
  deterministic. Missing conformance goldens MUST fail.

## 3. Kernel additions

**L2-KERN-001 — Kernel additions.** `principal` is an opaque external-authentication subject identifier. It is
stored as a portable string and is not a relation to a generated User entity.

A Field MAY declare `computed: <CEL>` only together with `editable: false`.
Computed fields are server-derived and MUST be rejected from client writes.

An Entity MAY declare constraints:

```yaml
constraints:
  - kind: validation
    target: qty
    expression: "qty > 0"
    message: 数量必须大于零
```

`kind` is `validation`, `invariant`, or `precondition` (precondition is
annotation-only in Level 2; MUST NOT affect projection or runtime). `target` is
required for validation and omitted for invariant.

## 4. CEL subset

**L2-EXPR-001 — Portable scalar CEL.** The environment contains the current entity's scalar fields. Level 2 permits
literals, identifiers, `!`, `&&`, `||`, comparisons, and integer `+ - * / %`.
The result of a constraint MUST be bool; the result of a computed expression
MUST match the field type.

Member traversal, comprehensions/macros, lists/maps, calls, injected functions,
I/O, and runtime interpretation are forbidden. Type errors are
`EXPR-TYPE-001`, unknown references are `EXPR-REF-001`, and expressions outside
the portable projection subset are `EXPR-PROJ-001`.

## 5. Lifecycle and reporting

### 5.1 Lifecycle

**L2-LIFE-001 — Single-field lifecycle.** `lifecycle` requires `field`, non-empty `states`, `initial`, and explicit
`transitions`. The field MUST be an enum whose values equal the state set.
Every transition has `from`, `to`, and `action`; `(from, action)` MUST be
unique. The state field cannot be changed by CRUD update. Create assigns the
initial state and transitions execute atomically through a dedicated endpoint.

### 5.2 Reporting (Level 2 optional)

**L2-RPT-001 — Optional Level 2 surface.** `reporting` is not part of the closed
Level 2 Core set in §1. An implementation MAY reject a document that declares
`patterns: [reporting]`. An implementation that accepts it MUST implement the
declaration and expansion semantics in [03-patterns.md §4.2](03-patterns.md) and
the Level 2 gates below.

**L2-RPT-002 — Layer-1 read projection.** Consistent with the non-widening
invariant in [03-patterns.md §4.2](03-patterns.md), every field consumed by a
metric (aggregate field, window anchor, scope-filter field, CEL identifier) or
by a dimension (grouping field, including the terminal field of a `via` chain)
MUST be in the host's Layer-1 read projection. A field pruned at Layer 1 MUST
emit `PAT-RPT-028` and the affected metric MUST NOT be projected. An
implementation MUST NOT degrade a pruned metric to an empty cell or to zero.

**L2-RPT-003 — Aggregate and result shape.** `sum`, `avg`, `min`, and `max` over
an empty set MUST read 0; `median` over an empty set MUST read NULL/empty and
MUST NOT be coalesced to 0. For a closed-set dimension (a plain `enum` or
`boolean` field), the response MUST carry every declared key in declaration
order for each declared range and MUST zero-fill rows that the query did not
return; keys outside the declared set MUST be discarded. Runtime-set dimensions
(`bucket`, `via`, and reference-terminal groupings) MUST NOT be zero-filled and
MUST follow the query's key order. A NULL grouping key MUST land on the
deterministic empty key `""` and MUST NOT be dropped.

**L2-RPT-004 — Request-side surface is reserved (L3).** `filters`,
`sort_fields`, and `max_page_size` MUST be carried into CapIR verbatim.
`filters[].field` MUST be non-empty and `filters[].operator` MUST be one of
`eq | neq | gt | lt | gte | lte | in` (`PAT-RPT-011`); this vocabulary MUST NOT
be conflated with the metric-scope operator vocabulary in
[03-patterns.md §4.2](03-patterns.md). Until Data Projection L3 grows a reporting
consumer, targets and runtimes MUST NOT interpret these keys on their own. An
implementation that claims `max_page_size` enforcement MUST enforce it
target-side; it MUST NOT silently ignore it.

**L2-RPT-005 — Executable gate.** An implementation claiming Level 2 reporting
support MUST pass [`conformance/extensions/reporting.x6`](../conformance/extensions/reporting.x6/manifest.yaml):
the clean base MUST compile, every negative case MUST emit its expected
`PAT-RPT-*` / `EXPR-PROJ-001`, and the artifact assertions MUST hold. This suite
is necessary, not sufficient: L2-RPT-002..004 are normative even where the suite
has no case.

## 6. Authorization

**L2-AUTH-001 — Ownership and RBAC.** `ownership` requires a `principal` field and grants, by default,
`read`, `update`, and `delete` when it equals the current subject id. Create
assigns the current subject.

`rbac` contains roles with action scopes `standard` or
`all_within_tenant`. `standard` is object/action permission;
`all_within_tenant` additionally contributes a record grant.

For an authorization-enabled entity:

```text
effective = lifecycle_allows
          AND rbac_object_allows
          AND (ownership_grant OR rbac_wide_grant)
```

If no rbac Pattern is declared, object permission is true. If no record-grant
Pattern is declared, record permission is true. Grant composition is monotone
OR; deny, except, and revoke constructs are forbidden.

The generated Target obtains `{id, roles}` through a `CurrentSubject`
adapter. Authentication account management and login UI are outside BM Spec.

## 7. Conformance

**L2-CONF-001 — Executable gates.** A Level 2 implementation MUST pass Level 1 and Level 2 normalization,
idempotence, diagnostics, Capability/Backend/Frontend golden, determinism,
no-publish, and generated-target acceptance gates.

## 8. Field Type System (0.3.0+)

**L2-FTS-001 — BIR 0.3 field type system (RFC-0015).** The following types are
added to the Level 2 kernel starting with BIR 0.3. They are version-gated:
documents declaring `version: "0.2"` or lower MUST reject `decimal`, `money`,
`quantity`, `address` as unsupported.

| 类型 | 物理展开 | 约束 |
|------|----------|------|
| `decimal` | 物理列由 target 声明；MUST 保证精确十进制、MUST NOT 使用浮点。`decimal(19, scale)` 为参考缺省 | `scale` 缺省 2；无单位表，MUST NOT 受 `numeric.rounding` 影响 |
| `money` | **BIR 0.4 起** `<name> bigint` + `<name>_currency char(3)`；BIR 0.3 为 `<name> decimal(19, scale)` + 同卫星列 | 卫星列 `Nullable: false`，`ConstValue` = currency |
| `quantity` | **BIR 0.4 起** `<name> bigint` + `<name>_unit varchar(16)`；BIR 0.3 为 `<name> decimal(19, scale)` + 同卫星列 | 同左 |
| `address` | 6 个子字段 `<name>_{line1,line2,city,region,country,postal_code}` | `Nullable: false` 仅 `line1` 继承 `required` |

**L2-FTS-001a — BIR 0.4 integer storage (RFC-0017).** `money` 与 `quantity` 自
BIR 0.4 起以整数存储：`<name>` 是 `bigint`，计该币种的最小货币单位或该量纲的
标准刻度。生效前提是 `units` / `currencies` 表能解析该字段的 `unit` /
`currency`；表未声明或引用未定义项时 `MUST` 报 `KERN-009`，且 `MUST NOT`
猜测存储类型。BIR 0.3 文档不含这两个段，其 `money` / `quantity` 保持
`decimal(19, scale)` 不变。

整数化后 DB 侧不产生舍入，入参的十进制收窄发生在 target 侧，
按该 target 声明的 `numeric.rounding` 处理（见 [02-kernel.md](02-kernel.md) §2.4.2）。
`decimal` 的精度仍由列定义固定，MUST NOT 受 `numeric.rounding` 影响。

> **加注（D-47 Q1 / Q2 A′，Informative）：** 物理列类型的默认原则（Kernel / Profile 定语义与量纲，target manifest 声明物理列）见 [02-kernel.md §2.4.3](02-kernel.md)。本节的 `money` / `quantity` = `bigint` 是该原则的**具名例外**，按 `L2-FTS-001a` 的 MUST 执行；不得以「物理列由 target 声明」为由回退本节。

**L2-FTS-002 — Lowering semantics.** Composite fields lower to flat Target IR:
main part uses the business field name, satellites use the physical column name
with `_currency`/`_unit`/`_{subfield}` suffix. The REST payload is flat.
Frontend `PageField.Type` preserves the logical type; `Currency`/`Unit`/`Scale`
are passed through from the BIR.

**L2-FTS-003 — `required` propagation.** A composite field's `required: true`
propagates only to `line1` for `address`; main decimal parts and satellites
inherit from the field's `required` flag (money/quantity satellites are
`Nullable: false`).

**L2-FTS-004 — Satellite constants.** Money/quantity satellites carry `ConstValue`
so the target must default them on create and keep them out of client write
rules. Satellite columns are `Nullable: false`.

**L2-FTS-005 — `computed` on composite types.** `computed` MUST NOT appear on
`money`, `quantity`, or `address` (composite or unit-bearing); structured diagnostic
`EXPR-TYPE-001` MUST be emitted. **`decimal` MAY carry `computed`** when typed as a
fixed-scale scalar; CEL type-checking MUST treat `decimal` as integer (same as
reference implementation). `integer`, `boolean`, `string`, and `enum` follow the
portable scalar rules in §4.

**L2-FTS-006 — L2-SCOPE-001 exclusion.** `money`/`decimal`/`quantity`/`address`
have been specified since 0.3.0 and are no longer in the exclusion list.

**L2-FTS-007 — BIR 0.5 temporal types (RFC-0023).** `date` and `datetime` are
added to the Level 2 kernel starting with BIR 0.5. They are version-gated:
documents declaring `version: "0.4"` or lower MUST reject them as unsupported
(`PROC-001`). `date` is a pure date (no time component); `datetime` is date and
time. Neither takes a type parameter (`currency` / `unit` / `scale` are
`KERN-009`); `required` keeps its type-independent field-level meaning (D5).

Temporal storage and comparison MUST obey two constraints:

1. **Storage-format closed set.** A temporal column accepts only the compiler
   layouts — `date` = `2006-01-02`, `datetime` = `2006-01-02 15:04:05` (the
   constants at `internal/analytics/window.go`'s `LayoutDate` / `LayoutDateTime`).
   Every other spelling MUST be rejected, including ISO variants carrying `T`,
   `Z`, or a timezone offset. This is a **preventive** constraint: a value in a
   foreign spelling breaks the lexicographic-equals-chronological property the
   `TEXT` storage relies on. It is not a fix for an already-observed defect.
2. **Comparison in half-open intervals.** "Falls within one day" MUST be
   expressed as `[d, d+1day)`; generated target code MUST NOT use a bare `<=` or
   `=` to hit a temporal column that may hold a time component (they would miss
   rows of the same day).

The physical column type is declared by the serving target (SQLite: `TEXT`;
MySQL: `DATE` for `date`, `DATETIME` for `datetime`). MySQL silently truncates a
value carrying a time component into a `DATE` column (Note 1292 — the row still
inserts, and strict mode does not raise it to an error); the specification MUST
NOT claim strict mode rejects that truncation.

**L2-FTS-008 — Field-level `unique` (spec/02-kernel.md §3.1).** The declaration
face is §3.1's and this section does not restate it as a second truth: a scalar
field MAY declare `unique: true` (default false), at most one field per entity
MAY declare it, and every violation is `KERN-009`. What Level 2 adds is the
obligation to carry an accepted declaration through to the artifact:

| 义务 | 落点 | 要求 |
|------|------|------|
| 载体 | BIR `Field.unique` → TIR `Field.Unique` → CapIR `InputField.unique` | 三处同值；MUST NOT 在任一中间层丢失或改写 |
| 入参契约 | `tir.Constraint{Kind: "unique", Table, Column}` | 写路径 MUST 产出唯一性拒绝规则（422），MUST NOT 让冲突落到数据库错误或 500 |
| 物理约束 | target 的列 / 索引声明 | `unique: true` MUST 产生物理唯一约束（唯一索引或 `UNIQUE` 子句）；只做应用层查重 MUST NOT 视为满足 §3.1 |
| 复合字段 | `money` / `quantity` / `address` 的卫星列 | MUST NOT 继承 `unique`（`internal/lower/composite.go` 清零）；复合唯一在本版本不可表达 |

- 标量闭集与 `internal/bir/validate.go` 一致：`string` | `integer` | `enum`。
  其余类型（含 `boolean` / `decimal` / `date` / `datetime`）声明 `unique: true`
  MUST 报 `KERN-009`。
- 「每实体≤1」是**实体级**不变量而非文档级：两个实体各自声明一个 unique 合法。
- 本版本没有复合唯一（`Constraint.kind: unique` 仍 `Unspecified`，§2.6），也没有
  命名或条件唯一；`unique` 只是字段级布尔位，不带谓词。
