# BM Spec Level 2 Profile

> Status: Normative  
> Spec version: `0.2.0-draft`  
> BIR serialization: `0.2`

## 1. Scope

Level 2 is cumulative: every Level 2 implementation MUST conform to Level 1.
It adds the following closed, executable set:

- `master-detail` relation ownership;
- scalar CEL validation, invariants, and read-only computed fields;
- a single-field `lifecycle` state machine;
- `ownership` and `rbac` authorization with monotone OR record grants.

`lookup` is a reference-implementation extension and is not a Level 2 MUST.
org-scope, sharing, field-security, permission propagation, aggregate or
multi-hop CEL, injected functions, approval, free workflow, money/decimal,
Presentation Spec, Interaction Pattern, and authentication UI are out of scope.

## 2. Serialization and compatibility

- A Level 2 document MUST declare `version: "0.2"`.
- A `0.1` document is validated strictly against the Level 1 Profile and MUST
  reject Level 2 fields, relation strength, Pattern parameters, and Patterns.
- Unknown fields and multiple YAML documents are `PROC-004`.
- Normalize, Expand, Lower, diagnostics, and generated artifacts MUST be
  deterministic. Missing conformance goldens MUST fail.

## 3. Kernel additions

`principal` is an opaque external-authentication subject identifier. It is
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

`kind` is `validation` or `invariant`; `target` is required for validation and
omitted for invariant.

## 4. CEL subset

The environment contains the current entity's scalar fields. Level 2 permits
literals, identifiers, `!`, `&&`, `||`, comparisons, and integer `+ - * / %`.
The result of a constraint MUST be bool; the result of a computed expression
MUST match the field type.

Member traversal, comprehensions/macros, lists/maps, calls, injected functions,
I/O, and runtime interpretation are forbidden. Type errors are
`EXPR-TYPE-001`, unknown references are `EXPR-REF-001`, and expressions outside
the portable projection subset are `EXPR-PROJ-001`.

## 5. Lifecycle

`lifecycle` requires `field`, non-empty `states`, `initial`, and explicit
`transitions`. The field MUST be an enum whose values equal the state set.
Every transition has `from`, `to`, and `action`; `(from, action)` MUST be
unique. The state field cannot be changed by CRUD update. Create assigns the
initial state and transitions execute atomically through a dedicated endpoint.

## 6. Authorization

`ownership` requires a `principal` field and grants, by default,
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

A Level 2 implementation MUST pass Level 1 and Level 2 normalization,
idempotence, diagnostics, Capability/Backend/Frontend golden, determinism,
no-publish, and generated-target acceptance gates.
