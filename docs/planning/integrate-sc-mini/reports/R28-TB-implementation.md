# R28 — T-B implementation report (RFC-0023 BIR temporal types)

| Field | Value |
|-------|-------|
| **Batch** | `T-B` (RFC-0023 §7: BIR layer — `allowedFieldTypes` + schema enum + version gate + param validation + `schema_consistency_test`) |
| **RFC** | [RFC-0023-bir-temporal-types.md](../../rfcs/RFC-0023-bir-temporal-types.md) |
| **Branch** | `integrate/sc-mini` (working tree only — not committed) |
| **Status** | Complete, with one item blocked by a downstream batch and one item recorded as an honest "no substrate" finding |

> **Scope discipline.** Every `file:line` below was read in the current working
> tree. Where a task premise turned out to disagree with the filesystem it is
> recorded in §8 rather than worked around silently.

---

## 1. What changed, per file

### 1.1 Runtime — `internal/bir/validate.go`

| Change | Location |
|---|---|
| `date` / `datetime` added to `allowedFieldTypes` | `validate.go:26-32` |
| `"0.5"` added to `supportedVersions` | `validate.go:52-54` |
| The unsupported-version message list extended to `0.1, 0.2, 0.3, 0.4, 0.5` | `validate.go:96-97` |

### 1.2 Runtime — `internal/bir/field_types.go`

| Change | Location |
|---|---|
| `BIRVersion05 = "0.5"` constant | `field_types.go:32-35` |
| `temporalFieldTypes = {date, datetime}` | `field_types.go:37-42` |
| **`versionAtLeast` / `versionRank`** helper (numeric order) | `field_types.go:44-70` |
| **New reachable temporal gate** (`PROC-001`, min 0.5) written *before* the non-composite early return | `field_types.go:~300-310` |
| Composite gate rewritten from `version != 0.3 && version != 0.4` to `!versionAtLeast(version, BIRVersion03)` | `field_types.go:~330` |
| `units`/`currencies` admission gate rewritten to `!versionAtLeast(doc.Version, BIRVersion04)` | `field_types.go:~179` |
| Money/quantity table checks + the `scale`-override ceiling rewritten from `version == BIRVersion04` to `versionAtLeast(version, BIRVersion04)` (5 sites) | `field_types.go` money/quantity cases + `:~407` |

**Why the last four rows are in this batch.** Adding `0.5` to `supportedVersions`
is not enough: RFC-0015/0017 spelled their minimum as an *equality enumeration*
(`!= BIRVersion03 && != BIRVersion04`, `== BIRVersion04`). Once `0.5` exists,
those spellings **re-close** — a `0.5` document would be rejected for `money` /
`quantity` / `address` / `decimal`, and `units:`/`currencies:` would be rejected
with "requires Business IR version 0.4". That contradicts the additive-MINOR
rule (`spec/08` §2.1, RFC-0023 §8: "已有 0.4 及更早文档不声明 date/datetime ⇒
语义不变"). The helper makes each minimum an *order*, which cannot be re-closed
by the next MINOR. Behaviour for `0.1`–`0.4` is bit-for-bit unchanged.

### 1.3 Runtime — `internal/bir/types.go`

The `Field` type-list doc comment now lists `date | datetime` (BIR 0.5). No
struct change: BIR `Field` has **no** default-value field (see §6).

### 1.4 Schema — `schemas/business.ir.schema.yaml`

| Change | Location |
|---|---|
| Version enum `["0.1","0.2","0.3","0.4"]` → `[...,"0.5"]` | schema `:18` |
| Field-type enum gains `date`, `datetime` (+ description) | schema `:240` |

Schema and spec text land in the same batch because `spec/08` §3.2 forbids the
schema from leading the spec. `TestSchemaContractMatchesRuntimeEnforcer` is
green — it asserts both the version enum and the field-type enum are subsets of
the runtime authority, which is why the two enums had to move together.

### 1.5 Spec — four verbatim edits from RFC §6 + one new L2 rule

| File | RFC block | Applied |
|---|---|---|
| `spec/02-kernel.md:85` | §6.1 | type-table row → **Specified** |
| `spec/appendix-b-open-decisions.md:32` | §6.2 | G14 registry row → partial closure, RFC-0023 `draft`（部分） |
| `spec/appendix-b-open-decisions.md:149-163` | §6.3 | §5 body → "部分裁决" + keeps `pending` |
| `spec/level-2-profile.md:17-24` | §6.4 | §1 exclusion list: `date`/`datetime` removed, "specified since 0.5.0" added |
| `spec/level-2-profile.md` §8 (after `L2-FTS-006`) | §6.5 (no verbatim text given) | **new `L2-FTS-007`** carrying §6.7's two requirements |

The four verbatim blocks were applied with a Python `read → assert count==1 →
replace → write` script (per the repo's large-markdown guidance) and the
resulting diff is minimal (see the git diff in §7). `spec/02-kernel.md:68`'s
grammar uses an ellipsis and lists no concrete types, so it was **not** touched
(confirmed by RFC §6.5).

`L2-FTS-007` states: the version gate (≤0.4 MUST reject, `PROC-001`); the type
semantics (date = pure date; no params; `required` type-independent); §6.7
requirement 1 (storage-format closed set, explicitly marked **preventive**, not
an existing-defect fix); §6.7 requirement 2 (half-open comparisons); and the
explicit note that MySQL strict mode does **not** reject the DATE truncation
(the RFC's wording constraint).

### 1.6 Tests

| Test | File | Kind |
|---|---|---|
| `TestTemporalFieldTypesPositive` | `internal/bir/field_types_test.go` | positive: a `0.5` doc declaring `date` + `datetime` validates clean |
| `TestTemporalFieldTypeVersionGate` | same | **negative, the reachability proof**: `0.1`–`0.4` × `{date, datetime}` each MUST report `PROC-001` "requires Business IR version 0.5" |
| `TestTemporalFieldTypeRejectsParams` | same | negative: `date`/`datetime` + `currency`/`unit`/`scale` ⇒ `KERN-009` (confirms the shared non-composite branch still bites for the new types) |
| `TestBIR05SupersetKeepsExistingTypes` | same | a `0.5` doc using `decimal`/`money`/`quantity`/`address` + `units`/`currencies` + `date`/`datetime` validates (locks the sibling-bug fix of §1.2) |
| `TestCapabilitiesRejectsParamTypeOutsideClosedSet` | `internal/bir/capabilities_test.go` | probe changed `datetime` → `tensor` (see §8.1) |

---

## 2. Gate reachability proof (mandatory — "can the gate go red?")

`date`/`datetime` are **non-composite**, so in `validateFieldTypeParams` they
take the `if !compositeFieldTypes[f.Type] { …; return }` early return
(`field_types.go`, was `:259-274`) and never reach the composite version gate.
The batch exists to close exactly this hole.

### 2.1 Negative test passes with the gate intact

```
$ go test ./internal/bir/ -run 'TestTemporalFieldTypeVersionGate' -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/bir	0.340s
```

### 2.2 Inject garbage — the negative test goes RED

I temporarily made the gate permissive by changing the constant to
`const BIRVersion05 = "0.0"` (so `versionAtLeast(version, "0.0")` is always true
and the gate can never fire):

```
$ go test ./internal/bir/ -run 'TestTemporalFieldTypeVersionGate' -count=1
--- FAIL: TestTemporalFieldTypeVersionGate (0.00s)
    field_types_test.go:112: version 0.1 type date: missing PROC-001 version 0.5 gate:
      [{PROC-001 error field type "date" requires Business IR version 0.2 entities[0].fields[0].type ...}]
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/bir	0.488s
```

A throwaway probe (since deleted) showed the starker case — with the gate
disabled, a `0.2`/`0.3`/`0.4` document declaring `type: date` produced **zero
diagnostics** (`err=nil`), i.e. the new type was completely ungated:

```
version 0.2: err=<nil> diagnostics=[]
version 0.3: err=<nil> diagnostics=[]
version 0.4: err=<nil> diagnostics=[]
```

### 2.3 Restore — green again, and each old version now reports the gate

After restoring `BIRVersion05 = "0.5"`, the same probe reports exactly one
`PROC-001` per pre-0.5 version:

```
version 0.2: err=PROC-001 at entities[0].fields[0].type: field type "date" requires Business IR version 0.5
version 0.3: err=PROC-001 at ... field type "date" requires Business IR version 0.5
version 0.4: err=PROC-001 at ... field type "date" requires Business IR version 0.5
$ go test ./internal/bir/ -run 'TestTemporalFieldTypeVersionGate' -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/bir	0.316s
```

The gate is reachable for the new types and is load-bearing.

---

## 3. Conformance numbers (exact invocations)

Binary built with `go build -o /tmp/scc-tb ./cmd/scc` (the repo-root `./scc` is
stale and was **not** used; `scripts/regress.sh` hardcodes `--level all` and is
**not** the single-run baseline).

```
$ /tmp/scc-tb conformance --extension analytics.x6
  T0 compiler: 109 passed, 0 skipped

$ /tmp/scc-tb conformance
  T0 compiler: 50 passed, 0 skipped
```

Both match the lead's baselines exactly (109 / 50) — unchanged by this batch.

### 3.1 Existing goldens

* **No golden changed on account of `date`/`datetime`.** The corpus
  (`conformance/` + `examples/`) declares zero `date`/`datetime` fields, so no
  existing artifact exercised them.
* **Exactly one golden changed, and it is forced by admitting version `0.5`**:
  `conformance/level-1/negative/invalid-kernel/expected/diagnostics.json:2`, the
  `unsupported Business IR version "9.9"` message list
  (`… 0.3, 0.4` → `… 0.3, 0.4, 0.5`). The number of diagnostics is unchanged
  (8), so the conformance counts are unaffected.

`go test ./...` is green (checked for `FAIL`/`panic` lines — none).

---

## 4. Spec edits — before/after, confirming verbatim match with RFC §6

The applied text is byte-for-byte the RFC §6 "After" blocks. Verbatim excerpts
(the full diff is in §7):

* **§6.1** `| \`date\` / \`datetime\` | — | **Unspecified**（0.4 候选） |`
  → `| \`date\` / \`datetime\` | — | **Specified**（0.5.0 + [RFC-0023](…)）— \`date\` 为纯日期（无时刻），\`datetime\` 为日期 + 时刻；无 \`currency\`/\`unit\`/\`scale\` 参数；物理列类型由 target 声明（SQLite = \`TEXT\`） |`
* **§6.2** G14 row → "**字段类型部分已收口**（`date`/`datetime` 升 Specified）；effective-dating / 双时态 / correction-rescind 仍开放 … [RFC-0023](…) `draft`（部分）".
* **§6.3** §5 body → appended "**部分裁决（[RFC-0023](…) `draft`）**… 故本条保持 `pending`。" and rewrote the closing line to "**不属于当前规范**（effective dating / 双时态 / correction-rescind 部分）。".
* **§6.4** §1 exclusion list: `date`/`datetime` removed from the `（0.4 候选）` line; new trailing paragraph "`date`/`datetime` were previously in scope and have been specified since 0.5.0 ([RFC-0023](…)) — they are no longer listed here."

**One discrepancy to flag:** the RFC's §6.2/§6.3 after-text says the RFC is
`draft`. The RFC file's own `Status` is still `draft`
(`docs/rfcs/RFC-0023-bir-temporal-types.md:5`), so applying it verbatim keeps
spec ↔ RFC consistent. The task brief says the owner "has just **accepted**" the
RFC, and RFC §6.2's own note says the RFC column updates "在 RFC `accepted` 时".
If the RFC has been accepted, the RFC `Status`, the G14 row, and the §5 body all
need a single follow-up substitution `draft` → `accepted`; I did **not** make it
because (a) you said "applied as written", and (b) the RFC file still reads
`draft`, so writing `accepted` into the spec would create a new inconsistency.
See §8.3.

---

## 5. §7 Conformance item — field-type closed-set registration: **blocked, not done**

The RFC §7 (and the task, item 4) asks for a field-type closed-set registration
in `internal/conformance/closedset_v2_test.go` (currently only
`v2.validation_constraint_kind` and `v2.relation_strength` are registered).

I prototyped it (`{date, datetime}` on a `0.5` base, injecting `type` on the
probe field). It **fails**, and the failure is a genuine downstream dependency,
not a half-done attempt:

```
closed set "v2.field_type.temporal": value date: action Item.create field probe:
  target laravel declares no action.cel_types entry for "date"
```

The v2 pipeline requires, for every field reachable through an action, a
coercion entry in the **target** vocabulary `action.cel_types`
(`internal/render/v2/target.go:529-531` `CelScalar`; table at
`templates/laravel.v2/target.v2.yaml:170-182`; also
`templates/gin.v2/target.v2.yaml:183`). `templates/**` is explicitly `T-D1`
scope and OUT of `T-B`. So the registration cannot land until the target
vocabulary gains the `date`/`datetime` arms. I removed the prototype rather
than hacking the probe to dodge the action surface.

⇒ **Recommendation:** schedule this registration with `T-D1` (it is a
conformance consequence of the target arms, not of the BIR closed set). This is
a correction to RFC §7, which places it in the BIR batch.

---

## 6. 🔴 §6.7 requirement 1 (value-domain rejection) — **finding: no BIR substrate**

The owner ruled the carrier is "BIR value-domain validation". I searched every
BIR construct that could carry a value, and named the consumer for each:

| Candidate construct | Carries a temporal value? | Consumer (`file:line`) |
|---|---|---|
| Field `default:` | **No — the construct does not exist.** BIR `Field` (`internal/bir/types.go:135-174`) has no default/value field. (RFC §11 D5 cites sc-mini's `EffectiveDefault`; this repo's BIR has no analogue.) | — |
| CEL literals (`computed`, `constraints[].expression`) | **No.** `internal/expression/expression.go:22-26` defines only `TypeBool`/`TypeInt`/`TypeString`; there is no temporal type or date literal. | — |
| Seed / fixture row data | **No.** No row-data/seed loader is reachable from `internal/bir` (`internal/bir/load.go` decodes the document only); compiling never ingests rows. | — |
| Constraint `require.values` | **No (not a stored value).** Projected as a **precondition gate** for the client, never written to a column. | `internal/pass/contract.go:323-335` (`preconditionOf`) |
| Reporting metric-filter `values` on a temporal field | **Partially — a comparison operand, not a stored value.** This is the only BIR surface where an authored string's *field* may be `date`/`datetime`. | `internal/pattern/reporting.go:400-422` (`p_metricFilter`; the temporal branch is `:410-415`), reaching artifacts via `internal/lower/reporting.go:193` → `internal/render/v2/context_reporting.go:167-177` |

**Conclusion — no substrate for requirement 1 as written.** Requirement 1 says
"时态**列**只接受编译器 layout" — a rule about a value *stored into a temporal
column*. No BIR construct stores a value into a temporal column, so there is
nothing for a BIR value-domain check to reject. The nearest candidate (the
reporting metric-filter operand) is a **comparison operand**, which is
requirement 2's family, not requirement 1's:

* Requirement 2's own recommended form uses **date-shaped operands against a
  datetime column** (`d >= '2026-01-05' AND d < '2026-01-06'`). Applying
  requirement 1's exact-layout rule to that operand would **contradict**
  requirement 2. (This is why I did not implement the check there.)
* The canonical layouts live downstream of the BIR/pattern layer:
  `internal/analytics/window.go:117-133`. `internal/analytics` imports
  `internal/pattern` (`analytics/sqlgen.go:7`, `catalog.go:7`, `validate.go:9`)
  and the reverse import is absent — so a BIR/pattern-side layout check could not
  even name the constants without duplicating them, which is itself evidence the
  intended carrier is not the BIR layer.
* The compiler never parses a temporal literal at all: `time.Parse` /
  `ParseInLocation` appear **only** in a target skeleton
  (`templates/gin.v2/skeleton/scc/reporting.go:50,84`), never under `internal/`.

**Evidence boundary (kept).** RFC §6.7 is explicit that requirement 1 is
**preventive**. I did **not** measure whether any non-canonical temporal string
currently reaches a column, and I make no claim that one does. I also make no
claim that the compiler currently produces a bad comparison shape.

**Recommendation.** Re-point requirement 1 to a surface that actually stores or
ingests a temporal value — the **target input-validation surface** the owner
excluded from this batch — or defer it to the batch that introduces such a
surface (e.g. a future field-default feature). If the owner still wants it
enforced at parse-time for the reporting metric filter, that is a *new*
normative decision (which layouts are legal per field type) and should be
specified first; the layout constants would also need a shared home, because
`internal/pattern` cannot import `internal/analytics`.

---

## 7. Files changed (working tree; the lead commits)

```
 M conformance/level-1/negative/invalid-kernel/expected/diagnostics.json   (version list → +0.5)
 M internal/bir/capabilities_test.go                                       (probe datetime → tensor)
 M internal/bir/field_types.go                                             (constant, helper, gates)
 M internal/bir/field_types_test.go                                        (4 new tests)
 M internal/bir/types.go                                                   (doc comment only)
 M internal/bir/validate.go                                               (closed set, versions, message)
 M schemas/business.ir.schema.yaml                                        (version + field-type enums)
 M spec/02-kernel.md                                                      (§6.1)
 M spec/appendix-b-open-decisions.md                                      (§6.2 + §6.3)
 M spec/level-2-profile.md                                                (§6.4 + new L2-FTS-007)
```

---

## 8. Premises that disagreed with the filesystem, and what I did

### 8.1 `CAP-019` negative probe used `datetime` (a real test change, not a workaround)

`internal/bir/capabilities_test.go:131-138` used `datetime` as the
"outside the closed set" probe for `CAP-019` (`ServiceParam.Type` must be a BIR
field-type member). Admitting `date`/`datetime` into `allowedFieldTypes`
legitimately enlarges that closed set, so the test failed. I changed the probe
to `tensor` (a type that remains outside the set, consistent with
`closedset_v2_test.go`'s own out-of-set probe) and noted why in the test. This
is a *required* consequence of the batch, not a silent adjustment.

### 8.2 The RFC-0015/0017 gates re-closed under `0.5`

The task said only to "add the version constant … and wire it into the version
validation path". The filesystem showed that adding `0.5` to `supportedVersions`
**alone** would reject `money`/`quantity`/`address`/`decimal` and
`units:`/`currencies:` for a `0.5` document (the gates are equality
enumerations). I fixed all seven sites to a `>=` order and added
`TestBIR05SupersetKeepsExistingTypes` to lock it. This is an addition to the
task's literal scope, forced by the additive-MINOR rule; report it if you would
prefer it split out.

### 8.3 RFC status (`draft` vs "accepted")

See §4. The RFC file still reads `Status: draft`
(`docs/rfcs/RFC-0023-bir-temporal-types.md:5`). I applied the spec text verbatim
(`draft`) so spec and RFC agree; if the acceptance is real, a follow-up should
flip the RFC `Status` and the two spec references together.

### 8.4 Line numbers in the brief vs the filesystem

* The brief placed `BIRVersion03`/`BIRVersion04` "in `internal/bir/validate.go`
  around `:41-46`"; they are in `internal/bir/field_types.go` (`:20-25`).
  `validate.go:41-46` is `supportedVersions`. Both were edited anyway.
* The brief's `field_types.go:259-273` / `:275` and `validate.go:187-191`
  matched the tree as read.

### 8.5 `internal/bir/types.go` is not gofmt-clean — pre-existing

`gofmt -l` flags `internal/bir/types.go`, but this is **pre-existing**:
`git show HEAD:internal/bir/types.go` is also unclean (struct-tag alignment at
`:37-41`, `:207-210`, `:259-264` — unrelated to my one-line comment edit). I did
**not** reformat it, to keep the diff minimal.

---

## 9. What I did NOT do (explicit)

* **`T-C` lowering** — did not touch `internal/pass/lower.go`,
  `internal/lower/endpoint.go`, `internal/render/pipeline/crud_backend_vm.go`
  (the three `default → string` silent-degradation sites). A `date` column still
  lowers to storage `string`; that is `T-C`'s job.
* **`T-D1` / `T-D2` target templates** — did not touch `templates/**`
  (backend column types, `action.cel_types`, frontend widgets). This is also why
  §5 is blocked.
* **`T-E` analytics corpus / goldens** — added no `date`/`datetime` corpus or
  golden.
* **`duration` / `link_days` / `per` / `compare`** — untouched (per D9).
* **§6.7 requirement 1** — no rejection logic written (see §6).
* **`bucket`** — I did not need to change anything: the RFC records that its
  lowering and SQL vocabulary are already in place (`internal/lower/reporting.go:247-255`,
  `internal/pattern/reporting.go:121`). It is "un-blocked" by the type becoming
  declarable, not by a code change in this batch.
* **The RFC file itself** (status, cross-references) — untouched.
* **Committing** — nothing staged/committed; everything is in the working tree.

---

## 10. Open items for the lead / owner

| # | Item | Why it needs a decision |
|---|---|---|
| **O1** | Field-type closed-set registration (RFC §7) | Blocked by `T-D1`'s `action.cel_types` arms — move the registration to `T-D1`. |
| **O2** | §6.7 requirement 1 carrier | No BIR substrate as a column-storage rule; re-point to target input validation or defer (§6). |
| **O3** | RFC `draft` ↔ "accepted" | Spec text says `draft`; flip RFC status + references together if accepted (§8.3). |
| **O4** | The seven `version == BIRVersion04` → `versionAtLeast(...)` changes | In-scope but beyond the brief's literal wording; confirm or split (§8.2). |
