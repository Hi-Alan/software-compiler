---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-KERN-TYPES
title: kernel 与字段类型系统
scope_files: [internal/bir/types.go, internal/bir/validate.go, internal/bir/field_types.go, internal/bir/locales.go, internal/bir/load.go, internal/bir/schema_consistency_test.go, internal/pass/expand.go, internal/pass/input_contract.go, internal/pass/relation.go, internal/expression/expression.go, internal/lower/fields.go, internal/lower/endpoint.go, internal/lower/reporting.go, internal/capir/input_contract.go, internal/diagnostic/codes.go, schemas/business.ir.schema.yaml, spec/02-kernel.md, spec/04-expressions.md, spec/level-1-profile.md, spec/level-2-profile.md]
capabilities_enumerated: 33
verdict: conflicts-and-gaps
counts: {CONF: 8, GAP: 6, STALE: 3, OK: 12}
blocking: [CONF-KERN-TYPES-1, CONF-KERN-TYPES-2, CONF-KERN-TYPES-3, CONF-KERN-TYPES-6, GAP-KERN-TYPES-1, GAP-KERN-TYPES-4]
decisions_checked: [D-05, D-07, D-11, D-16, D-30, D-35, D-39, D-42, ADR-0001-D-dp-10]
spec_checked: [spec/README.md#1.1, spec/README.md#39-40, spec/00-conventions.md, spec/02-kernel.md#2.4, spec/02-kernel.md#2.4.1, spec/02-kernel.md#2.4.2, spec/02-kernel.md#2.5.1, spec/02-kernel.md#2.6, spec/02-kernel.md#5, spec/02-kernel.md#7, spec/04-expressions.md, spec/06-processing-and-diagnostics.md#98, spec/08-versioning-and-evolution.md, spec/level-1-profile.md#4, spec/level-2-profile.md#2, spec/level-2-profile.md#8]
rfcs_checked: [RFC-0015, RFC-0017, RFC-0023, RFC-0007#11, RFC-0022, RFC-0005#2.5, RFC-0020, RFC-0010, RFC-0018, ADR-0001#11, ADR-0001#14]
scmini_source_confirmed: high
evidence_confidence: medium
---

## 1. 一句话结论

- **Q1（冲突）**：有 8 条。最重的是「同一条 MUST 有两份且已漂移」的三例——字段→CEL 标量类型映射（`decimal` 在校验层是 int、在扩展层是 string，且 string 已写进 CapIR 产物）、`decimal` 上的 `computed`（规范禁止、代码放行）、Level 2 根版本 MUST（Profile 正文写 `0.2`、表头写序列化 `0.3`、L1 Profile 写 `0.1`，代码 0.1–0.6 全收）；另有 L2-EXPR-001 的禁式集合未执法、`integer`/`boolean` 在规范里是 Unspecified 却是活跃作者类型、`on_delete: reparent` 落在非自引用边时 `KERN-REL-001` 未抛、复合数值类型的物理展开由 target 单方面决定。
- **Q2（规范空白）**：`spec/` 正文与两份 Level Profile 对被迁入的 kernel 能力面覆盖不足一半。`unique`、`write_only`/`sensitive`、`reveal_field`、系统列注入与保留名这四类**作者可声明或可产出的能力，唯一来源是 Go 代码 + schema 注释 + ADR/planning/registry**；按 `spec/README.md:39-40`，ADR 与 accepted-RFC 之外的事实源不能建立符合性，故这四类必须新写或补条款（`unique` 与系统列两条为 blocking）。`KERN-009` 作为覆盖约 25 个抛点的兜底码也只有一行八字规范。

> 判类纪律：D-16（系统锚点布局保持 `date`）、D-35（RFC-0007 采纳、无阶段 B）、D-39（BIR-013/033/034/035 暂不迁移）、D-30（RFC-0022 不派实现批）的**方向一律不重开**，只登记其立法空白；`sc-mini` 的 `role:` / `i18n: true` / `default_i18n` / `max_length` 在父项目**作者面不存在**，故不立冲突，只在 STALE-3 里纠正映射表的措辞。

---

## 2. 能力清单与立法映射

| 能力 | 作者面键 / 产物 / 诊断 | 来源 | 立法落点 | 判定 |
|---|---|---|---|---|
| FieldType 闭集（13 型） | `bir.Field.Type`；`allowedFieldTypes`（validate.go:14-36）；schema:263 | sc-mini 迁入后逐波扩（0.3→0.6）| `spec/02-kernel.md:68,71`（informative）+ L2-FTS-001 | **CONF-4** |
| `integer` / `boolean` | validate.go:18-19；schema:263；gin `int` 列 | sc-mini 迁入 | `spec/02-kernel.md:88-89` 标 **Unspecified**；`level-2-profile.md:20` 列为 out of scope | **CONF-4** |
| `principal` | validate.go:20；endpoint.go:237 拒写 | 父项目原生 | L2-KERN-001（profile:42）有、`spec/02` §2.4 表**无行** | **CONF-4** |
| `decimal` + `scale` | `defaultScale`/`maxScale`（field_types.go:88）；`FieldColumns` | sc-mini（RFC-0015 波次）| profile:121 L2-FTS-001；`spec/02:81` | **CONF-7** |
| `money` + `_currency` + BIR 0.4 整数化 | `integerStored`；`input_contract.go:87-96` `StorageType: bigint` | 迁入后重设计（RFC-0017 D-mig-5）| profile:122；`spec/02` §2.4.1:120-129；RFC-0017:398-399 | OK-1 |
| `quantity` + `_unit` + `units:` 量纲表 | `UnitTable`/`ValidateUnitTables`；`_unit varchar(16)` | 迁入后重设计（RFC-0017）| profile:123；`spec/02:122,125` | OK-2 |
| `address` 6 子字段 | `AddressSubFields`；`validateCompositeNameCollisions` | sc-mini（RFC-0015）| profile:124 L2-FTS-001；`spec/02` §2.4 | OK-3 |
| `numeric.rounding` per target | target 词汇；decimal 不受影响 | 父项目原生 | `spec/02` §2.4.2:139-156；profile:121 | OK-4 |
| `date` / `datetime` + 0.5 版本门 | `temporalFieldTypes`；PROC-001 门 | sc-mini/RFC-0023 | L2-FTS-007（profile:158-183）；`spec/02:85` | OK-5 |
| 时间布局与半开区间比较 | `analytics/window.go:122-123` LayoutDate/LayoutDateTime | 父项目（RFC-0023 §6.7）| RFC-0023 + profile:170-183（MUST 半开）| OK-6 |
| `localized_string` + `locales:`/`fallback` | `locales.go` validateLocales/validateLocalizedField；I18N-008/009/012 | 迁入后重设计（RFC-0007 §11，D-35）| `spec/02:68` + §7:610（Specified）；schema:263,293-310 | OK-7 |
| `write_only` / `sensitive` + 读闭包裁剪 | types.go:183-192；KERN-013/014；`lower/fields.go:42-44` | sc-mini 2b-2 | **无**：仅 ADR-0001 D-dp-10 + schema:291-292 注释 | **GAP-2** |
| `reveal_field` | types.go:164-168；validate.go:984-994 抛 KERN-009 | sc-mini BIR-022 | **无**：仅 `patterns/registry/lookup.yaml:256` | **GAP-3** |
| `unique`（字段级唯一）| types.go:169-173；validate.go:263-269,358-373；`input_contract.go:75`→`fields.go:207` | sc-mini BIR-026/027 系 | **无**：schema **无该属性**（:259 `additionalProperties: false`）；`spec/02:222,227` 把它归为 constraint_kind | **GAP-1 (blocking)** |
| `required` | types.go；L1-NORM-001 缺省 false | sc-mini | `spec/level-1-profile.md:127`；`spec/02` §2.4 | OK-8 |
| 字段级 `default` | 作者面**不存在** | sc-mini 有、未迁 | code-mapping:148 声称映射 `KERN-019`（未注册）| **STALE-3** |
| `max_length` | 作者面**不存在** | sc-mini 有、未迁 | code-mapping:147 声称映射 `KERN-018`（未注册）| **STALE-3** |
| enum `values` | types.go；KERN-004 | sc-mini | `spec/02` §2.4 / §5:292 | OK-9 |
| 系统列 `id`/`created_at`/`updated_at` 注入 + 保留名 | `lower/fields.go:27-29,47-50,124-128`；reporting.go:22,210 | 父项目 recipe | **无**：spec/RFC 零条款；sc-mini `SystemFields`+BIR-025 未迁 | **GAP-4 (blocking)** |
| 保留名拒绝（作者声明 `id`） | `internal/bir` grep `reserved`/`created_at` 零命中 | sc-mini 有、未迁 | **无** | **GAP-4** |
| `computed` + `editable: false` + 客户端写拒绝 | validate.go:661-685；`endpoint.go:237`；`context_fragments.go` | 父项目（Level 2 加项）| profile:45-46 L2-KERN-001；`spec/04:181` | OK-10 |
| 4 新类型上 `computed` 禁止 | validate.go:666 放行 `decimal` | 迁入后重设计 | L2-FTS-005（profile:152-153）；RFC-0015:69,133 | **CONF-2 (blocking)** |
| 字段→CEL 标量类型映射 | validate.go:643-659,676-681 vs expand.go:149-158,46,51 | 父项目双处独立实现 | L2-EXPR-001（profile:63-66）；`spec/04` §2 | **CONF-1 (blocking)** |
| CEL 表达式禁式集合（宏/推导/调用/列表/映射）| `expression.Check` 用默认 `cel.NewEnv`；`celType` default → `DynType`（expression.go:49-51,58-85）| 父项目 | L2-EXPR-001（profile:67-71 forbidden 集）| **CONF-6 (blocking)** |
| `Constraint.kind` 闭集 | validate.go:689（含 `precondition`）；expand.go:62 跳过 | 迁入后扩 | profile:58（只两值）；`spec/02:226`（precondition 待 L3）| **CONF-8** |
| `Constraint.require` 谓词闭集 | `constraintPredicateOps`（validate.go:786-790）| 父项目（RFC-0020 F18）| RFC-0020 §6/F18 | OK-11 |
| `strength` / `on_delete` 合法组合 | `checkEdge`（validate.go:846-859）；`lower.go:670-676` | 父项目（RFC-0005 §2.5）| `spec/02:201` §2.5.1（MUST，含 reparent 行）| **CONF-5** |
| `KERN-001`~`KERN-011` 抛点 | codes.go:55-66；validate.go/relation.go 各抛点 | 父项目 | `spec/02` §5:287-300；L1 profile:175-187 | OK-12 |
| `KERN-011` 一码四因 | `relation.go:136-144` `relationDiagnostic` 对 :102/:108/:119/:125 四类各抛同码 | 父项目 | `spec/02:299`（仅"未双向配对"）| **GAP-5** |
| `KERN-009` 兜底码覆盖面 | validate.go 约 25 处抛点 + field_types.go:319-412 + locales.go:77-81 | 迁入后逐波堆积 | `spec/02:297` 一行；§2.4.1 四行 | **GAP-5** |
| `KERN-012` 注册但从不作为诊断抛出 | codes.go:66 StatusActive；`reporting.go:136,176,184,196,217,229` 仅 `fmt.Errorf` 文本 | 父项目 | **无**：`spec/02` §5 表无此行 | **GAP-6** |
| 根版本门与未知键拒绝 | `supportedVersions` 0.1–0.6（validate.go:51-63,:105）；`load.go:64` KnownFields→PROC-004 | 父项目 | profile:33（MUST 0.2）/表头:5（0.3）/L1:35（MUST 0.1）| **CONF-3 (blocking)** |
| schema 与运行时的单向一致性 | `load.go:56-60`「DESIGN CONTRACT only」；`schema_consistency_test.go:17-21` | 父项目 | `spec/README.md` 权威序第 4 层 | **GAP-1**（证据）|

---

## 3. 冲突逐条

### CONF-KERN-TYPES-1 · blocking · 字段→CEL 标量类型有两份定义，`decimal` 已漂移
- 代码事实：`internal/bir/validate.go:643-659`（`fieldTypes` 构造，`case "integer","reference","decimal"` → `expression.TypeInt`，注释「decimal maps to int for CEL type-checking」）与 `:676-681`（`if field.Type == "decimal" { wantType = expression.TypeInt }`）按 int 校验；`internal/pass/expand.go:149-158` 的 `expressionType` 只有 `integer/reference → TypeInt`、`boolean → TypeBool`，`decimal` 落 `default: TypeString`，`:46` 用它复核、`:51` 把 `Type: string(expressionType(field.Type))` 写进 `capir.ExpressionRule`。
- 规范原句：`spec/level-2-profile.md:65-66` L2-EXPR-001 —「the result of a computed expression MUST match the field type」。
- 为何非已裁定：`DECISION-JOURNAL.md` 对 `computed` 零命中；D-05/D-07/D-11 裁定的是类型分层与 §6.7 输入校验，未裁定 `decimal` 的 CEL 类型归属。
- 收敛方向：**改代码**（一份定义优先）。把类型映射收敛为单一导出函数，`decimal` 归类只在该函数里出现一次；CapIR 产物里的 `ExpressionRule.Type` 随其一致。

### CONF-KERN-TYPES-2 · blocking · `decimal` + `computed` 被放行，规范明文禁止
- 代码事实：`internal/bir/validate.go:666` 的白名单 `field.Type != "integer" && != "decimal" && != "string" && != "boolean"` 反向即允许 `decimal` 携带 `computed`，`:676-684` 随即按 `TypeInt` 校验并落进 `capir.ExpressionRule`（`expand.go:51`）。
- 规范原句：`spec/level-2-profile.md:152-153` L2-FTS-005 —「v1 forbids `computed` on the 4 new types; structured diagnostic `EXPR-TYPE-001` must be emitted」；`docs/rfcs/RFC-0015-field-type-system.md:69`「v1 禁止 `computed`」、`:133`「computed 字段对 4 新类型禁止（EXPR-TYPE-001）」。
- 为何非已裁定：无 D 号覆盖；`docs/examples/led-erp-full/diff-m1.md:120` 只把「decimal/money 上 computed 解禁评估（R7）」列为 M2 待评估项，属计划而非裁定。
- 收敛方向：**二选一但必须只留一份**。若 owner 认定 `decimal` 可算（现实需求强、且 `validate.go` 已按 cents 建模），则改文档：L2-FTS-005 与 RFC-0015:133 把禁式集合从「4 新类型」改为「money/quantity/address」；否则改代码：从 `:666` 白名单删 `decimal`。**本审计不代替 owner 裁定方向，只登记 MUST 与实现相反且无 D 号。**

### CONF-KERN-TYPES-3 · blocking · Level 2 根版本 MUST 有三份互斥写法，代码第四份
- 代码事实：`internal/bir/validate.go:51-63` `supportedVersions` 收 0.1–0.6，`:105` 的 PROC-001 文案「(supported: 0.1, 0.2, 0.3, 0.4, 0.5, 0.6)」；类型层再按 `BIRVersion03/04/05/06` 分型门（field_types.go、locales.go:19）。
- 规范原句：`spec/level-2-profile.md:33`「A Level 2 document MUST declare `version: "0.2"`」；同文件 `:4-5` 表头「Spec version: `0.3.0-rc.1` / BIR serialization: `0.3`」；`spec/level-1-profile.md:35`「根版本 MUST 为 `"0.1"`」。
- 为何非已裁定：D-05/D-07/D-35 裁定的是「哪个类型落在哪个 BIR 版本」，恰与代码一致；被违反的是 Profile 的那句版本 MUST 本身，且三处写法从未收口。
- 收敛方向：**改文档**，以 Profile 权威最高（`spec/README.md` §1.1）。`spec/level-2-profile.md` §2 应改写为「Level 2 MUST 接受 0.1–0.6 的根版本，逐类型能力按 §8/§11 的版本门判定；低于门的类型 MUST 报 PROC-001」，并把表头序列化值改为与 §8/§11 一致（见 STALE-2）。

### CONF-KERN-TYPES-6 · blocking · L2-EXPR-001 的禁式集合没有执法点
- 代码事实：`internal/expression/expression.go:58-85` `Check` 构造的是 `cel.NewEnv(opts...)`（默认含标准库全部宏与推导能力），仅在结尾比较 `ast.OutputType()`；`:43-52` `celType` 的 `default: cel.Variable(name, cel.DynType)` 让未知形态字段以 Dyn 参与运算。`size(x)`/`x.exists(...)`/`[1,2]`/`{"a":1}`/方法式调用均可编译通过，随后原样进入 CapIR（`expand.go:51` `Expr` verbatim）与产物。
- 规范原句：`spec/level-2-profile.md:67-71` L2-EXPR-001 —「Member traversal, comprehensions/macros, lists/maps, calls, injected functions, I/O, and runtime interpretation are forbidden」，`:63-64` 正面枚举许可集合。
- 为何非已裁定：无 D 号裁定放宽表达式面；`spec/04-expressions.md:27-41` 语法里出现 `CallExpr`/`Comprehension`/`LetExpr` 属更高层形态，非 L2 授权。
- 收敛方向：**改代码**（禁式在 `cel.Env` 层实现：`cel.StdLib()` 之外不注册宏、或用 AST 形状白名单），并同时决定 `EXPR-PROJ-001` 的严重度（`spec/04-expressions.md:156` info vs `codes.go:86` Error —— 该条主责在 actions/reporting 域，此处只作 cross_domain_pointer）。
- 取证强度：未实跑 `targets.x6`，静态取证。

### CONF-KERN-TYPES-4 · major · `integer`/`boolean` 是活跃作者类型却是 Unspecified；`principal` 无 §2.4 行
- 代码事实：`internal/bir/validate.go:14-36` `allowedFieldTypes` 含 `integer`、`boolean`、`principal`；`schemas/business.ir.schema.yaml:263` 同 13 型枚举；`templates/laravel/target.yaml:45` 有 `integer: int`、`templates/gin/target.yaml:83` 有 `integer: INTEGER`；`principal` 在 `lower/endpoint.go:237` 被拒写。
- 规范原句：`spec/02-kernel.md:88`「| `boolean` | — | **Unspecified** |」、`:89`「| `integer` | — | **Unspecified** |」，§2.4 表内**无 `principal` 行**；`spec/level-2-profile.md:20` 把 `integer`（0.4 候选）与 `percent`/`journal` 并列列入 out of scope。
- 为何非已裁定：`:71` 的 informative「MVP 映射」也只列 10 型，从未更新；无 D 号裁定 integer 的 Level 归属。
- 收敛方向：**改文档**（一份定义优先）。`spec/02` §2.4 表补 `integer`/`boolean`/`principal` 三行并标 Specified（含物理列型与参数），`level-2-profile.md:20` 的排除清单删去 `integer`；同时 L2-FTS-001 需声明这三型沿用既有标量映射而非新展开。

### CONF-KERN-TYPES-5 · major · `on_delete: reparent` 落在非自引用边时规范要求的 KERN-REL-001 未抛
- 代码事实：`internal/bir/validate.go:846-859` `checkEdge` 仅两条规则：`lookup+cascade`、`master_detail+set_null`；`schemas/business.ir.schema.yaml:282` 允许 `reparent`；值经 `capir` 原样进 TIR（`internal/tir/tir.go:402,435` `OnDelete string`）且 `internal/lower/lower.go:670-676` 注释明示「reparent 是 runtime-only，FK 子句保持数据库缺省」——非自引用边的 `reparent` 全程静默。
- 规范原句：`spec/02-kernel.md:201` §2.5.1 规则表 —「`lookup` + `on_delete: cascade`，或 `master_detail` + `on_delete: set_null`，或非自引用边 + `on_delete: reparent` → `KERN-REL-001` | MUST」。
- 为何非已裁定：无 D 号；`codes.go:67` KERN-REL-001 已注册且语义正是「strength 与 on_delete 不兼容」，不构成"规范未立法"。
- 收敛方向：**改代码**（在 `checkEdge` 补第三判据），或若 owner 认定 reparent-on-plain-edge 是有意保留的运行期语义，则改 `spec/02:201` 并在 §2.5.1 注明该组合无 FK 落点。

### CONF-KERN-TYPES-7 · major · 复合数值类型的物理展开被 target 单方面改写
- 代码事实：`templates/gin/overlays/columns/decimal.jet` 渲染 `, <name> INTEGER`（注释「a scaled INTEGER … never a REAL」）；`templates/laravel/overlays/columns/decimal.php.jet` 渲染 `$table->decimal('<name>', 19, <scale>)`；`templates/laravel/target.yaml:75` 与 `templates/laravel-cap/target.yaml:82` 的 `column_types.decimal: decimal(19)` 值实际未被消费（`render/v2/context_fragments.go:17` 只取 `storageKind(f)` 作存在性判断）。
- 规范原句：`spec/02-kernel.md:81`「物理展开 `<name> decimal(19, scale)`」、`spec/level-2-profile.md:121` L2-FTS-001 表同写；同一批文档对时间类型却反向声明「物理列类型由 target 声明」（`spec/02:85`、profile:179-180）。
- 为何非已裁定：D-42 修的是 MySQL shape，D-11 修的是输入校验，均未触及精度口径；RFC-0017:47/381 也仍写 `decimal(19, scale)`。
- 收敛方向：**改文档**并消除双标。L2-FTS-001 表应把 `decimal(19, scale)` 降级为参考实现缺省，改为「位宽与列型由 target 的 `column_types` 声明，MUST 保证精确十进制定标度（禁止浮点）」；gin 的 INTEGER 定标实现即合法。否则须改代码统一为 19/scale。

### CONF-KERN-TYPES-8 · major · `Constraint.kind` 接受 `precondition`，Profile 只授两值且 `spec/02` 明写待 Level 3
- 代码事实：`internal/bir/validate.go:689-692` 放行 `validation|invariant|precondition`（其余抛 KERN-009），`internal/pass/expand.go:62` 对 `precondition` 直接 `continue`（不进表达式检查、不进产物）。
- 规范原句：`spec/level-2-profile.md:58`「`kind` is `validation` or `invariant`」；`spec/02-kernel.md:226`「`precondition` / `postcondition` 待 Level 3」。
- 为何非已裁定：无 D 号；RFC-0020 的 action precondition 是另一个作者键（`actions[].preconditions`），不构成对 `constraints[].kind: precondition` 的授权。
- 收敛方向：**改文档**为「L2 可声明 `kind: precondition`，但仅作标注、MUST NOT 参与投影与运行时判定；Level 3 起成为强制项」，并同步 `spec/02:222` 的 `constraint_kind` 取值；若不想留半值，则改代码收回。

---

## 4. 规范空白与勘误逐条

### GAP-KERN-TYPES-1 · blocking · 字段级 `unique` 无任何条款，且被 corpus 明文否认
- 缺什么：作者可写 `unique: true`（`examples/led-erp-full/business.ir.yaml:18,41`、`examples/blocks-showcase/business.ir.yaml:36` 为真实用例），`validate.go:263-269`（仅标量）、`:358-373`（每实体 ≤1，抛 KERN-009）、`input_contract.go:75`、`lower/fields.go:207` 一路产生物理唯一约束；但 `spec/`、`docs/rfcs/` 无一条款；`schemas/business.ir.schema.yaml:259` `additionalProperties: false` 且**没有 `unique` 属性**（权威序第 4 层直接不认它）；`internal/bir/schema_consistency_test.go:17-21` 的测试只做「schema ⊆ 运行时」单向检查，天然抓不到本类缺口；`docs/examples/led-erp-full/out-of-model-registry.yaml:20-21` 与 `business-rules-registry.yaml:101` 更断言「BIR 字段与 constraints 词汇均无 unique 语义」。
- 该写在哪：建议新 **RFC-0024《字段唯一性：作者声明、诊断与物理落点》**，规范落点 `spec/02-kernel.md` §2.6（`constraint_kind ::= required | unique | …` 与 Field 简写关系）+ `spec/level-2-profile.md` §8 新增 **L2-FTS-008**；同步补 `schemas/business.ir.schema.yaml` 的 `unique` 属性。
- 最小 MUST 集合：① `unique` **必须**只在 `string`/`integer`/`enum`/`reference` 标量上声明，否则 `KERN-009`；② Level 2 每实体至多一个 `unique` 字段，超过 `MUST` 报 `KERN-009`；③ `unique` **必须**与 `constraints[].kind: unique` 二选一表达，同时声明视为冲突；④ 产物 **必须**包含 target 侧唯一索引，且 `schemas` **必须**声明该属性（消除 schema/代码双源）；⑤ corpus 的两处「无 unique 语义」断言 **必须**按新条款改写或登记勘误。

### GAP-KERN-TYPES-4 · blocking · 系统列注入与保留名无立法，且 sc-mini 的拒绝机制被丢弃
- 缺什么：`internal/lower/fields.go:27-29` 无条件注入 `id`（Type `id`）、`:47-50` 无条件注入 `created_at`/`updated_at`（Type `timestamp`）、`:124-128` 再把三者写进 readShape 物理索引、`internal/lower/reporting.go:22` `systemDateColumns` 与 `:210` 缺省 `date_field: created_at` 是第四处；`internal/bir/` 全目录 grep `reserved`/`created_at` **零命中**，即作者声明同名 `id` 字段时没有任何拒绝路径（会与注入列撞名）。sc-mini 侧原有 `internal/bir/field_types.go:113-125 SystemFields` 与注释「declaring them is a BIR-025 error」，本仓库未迁；`docs/planning/integrate-sc-mini/code-mapping.md:149` 声称 BIR-025 → `KERN-020`，而 `internal/diagnostic/codes.go` 从未注册 `KERN-020`。
- 该写在哪：建议新 **RFC-0025《系统列与保留名（system columns & reserved names）》**，落点 `spec/02-kernel.md` §2.3（Entity/Field 命名）新增 §2.3.1 + `spec/level-2-profile.md` §8 表后一条 **L2-KERN-002**；诊断在 `spec/02` §5 表补 `KERN-015`（保留名）槽位并注册。
- 最小 MUST 集合：① `id`/`created_at`/`updated_at`（软删实体再加 `deleted_at`）**必须**为编译器注入列，作者 `MUST NOT` 声明同名 Field，违者结构化诊断 `KERN-015`（禁止只走 `fmt.Errorf`）；② 注入列类型 **必须**固定为 id/timestamp，`date_field` 缺省 **必须**为 `created_at`（与 D-16 布局裁定一致，不重开）；③ 注入点 **必须**唯一（一处 recipe 常量表，禁止 ≥3 处各自 append）；④ 保留名集合 **必须**进入 `schemas/business.ir.schema.yaml` 与 `spec/06` 的 namespace 说明；⑤ target `MUST` 能对注入列产出物理列（缺省时行为 `MUST` 可诊断）。

### GAP-KERN-TYPES-2 · major · `write_only` / `sensitive` 仅有 ADR 与 schema 注释为源
- 缺什么：`types.go:183-192` 两键、`validate.go:272-279` 抛 KERN-013（互斥）/KERN-014（sensitive+required）、`input_contract.go:79-80` 载运、`lower/fields.go:42-44` 读闭包裁剪；`spec/02-kernel.md` 与两份 Profile **全文无 `write_only`/`sensitive`/KERN-013/014 命中**，唯一描述是 `docs/rfcs/ADR-0001` D-dp-10（`:290-326`）与 schema:291-292 注释。按 `spec/README.md:39-40`，ADR 不是可建立符合性要求的规范源（它记录裁定，不定义 Level 义务）。
- 该写在哪：`spec/02-kernel.md` §2.4 后新增 **§2.4.3 字段可见性层级**；`spec/level-2-profile.md` §8 增 **L2-FTS-009**；`spec/02` §5 与 `spec/06:98` 的 KERN 行补 013/014。
- 最小 MUST 集合：① `write_only` **必须**「可写不可读」，`sensitive` **必须**「整个 API 面不可见（表单、响应、客户端类型）」；② 二者 `MUST NOT` 同时声明（KERN-013）；③ `sensitive` 字段 `MUST NOT` 携带 `required: true`（KERN-014）；④ 两键 `MUST NOT` 改变物理 schema；⑤ 二者 `MUST` 与角色授权正交，且不进入授权计算。
- 注：**不推翻 D-dp-10，只登记空白**（BRIEF §2 判读规则）。

### GAP-KERN-TYPES-3 · major · `reveal_field` 的语义唯一落在 registry yaml
- 缺什么：`types.go:164-168` 声明它指向「同实体兄弟 string 字段，在被选行为 sentinel 时条件揭示/必填」，`validate.go:963,969,984,990,994` 用 **KERN-009** 覆盖全部失配条件；但 `spec/`、`docs/rfcs/` 零条款，语义源只有 `patterns/registry/lookup.yaml:256`；`code-mapping.md:146` 却声称 BIR-022 → `KERN-017`，而 `codes.go:235` 的 KERN-017 已注册含义是「capability parameter 指向 v2 不执行的运行期行为」，与 reveal_field 无关。
- 该写在哪：`docs/rfcs/RFC-0010`（draft → 落 kernel/pattern 边界条款）与 `spec/02-kernel.md` §2.4 的 reference 型参数行；诊断 `MUST` 用新号（`KERN-015` 之后的空闲槽）而非 KERN-009 兜底；`code-mapping.md:146` 与 `:60` 行 `MUST` 修正对应关系。
- 最小 MUST 集合：① `reveal_field` `MUST` 只出现在 reference 字段上；② 目标 `MUST` 是同实体、同层的 `string` 兄弟字段，否则新诊断码（禁止复用 KERN-009）；③ sentinel 判定 `MUST` 由 lookup 目录的 `is_sentinel` 决定，`MUST NOT` 由字段名推断；④ 该能力 `MUST` 声明为非 Level 2 MUST（profile:17/22 已把 lookup 定为参考实现扩展），但一旦声明即 `MUST` 全层可投影，否则给出可诊断的降级路径。

### GAP-KERN-TYPES-5 · major · `KERN-009` 是无清单的兜底码，`KERN-011` 一码四因
- 缺什么：`spec/02-kernel.md:297` 只写「Field type 或 type-specific 参数非法」八字；实现里 KERN-009 至少覆盖：参数错位（`field_types.go:319-329,340-399,403,412`）、名称冲突（`validateCompositeNameCollisions`）、`unique` 两条（`:263-269,358-373`）、`editable`/`values`/`target` 误用、`constraints[].kind`（`:689`）、lookup 的 `sentinel_field`/`sort_field`/`reveal_field`（`:963-994`）、`locales`/`fallback` 误用（`locales.go:77,81`）、units/currencies 引用与 scale override（`spec/02:122-127` 已立法者除外）。`KERN-011` 在 `internal/pass/relation.go:102,108,119,125` 四种不同成因共用一码（`:136-144`）。
- 该写在哪：`spec/06-processing-and-diagnostics.md`（namespace 表 `:98` 之后新增「诊断码粒度」节）+ `spec/02-kernel.md` §5 表补行。
- 最小 MUST 集合：① 一个诊断码 `MUST` 只对应一种可修复成因，或 ② 该码 `MUST` 声明为总括码并 `MUST` 靠 `message` 与 `path` 区分（现实现即此形，但无人立法）；③ 总括码 `MUST` 在 `spec/02` §5 列出其覆盖的成因清单；④ `codes.go` 注册含义与 spec 行 `MUST` 一致，漂移即视为缺陷；⑤ 新增作者面校验 `MUST` 优先取新号位，禁止默认落到 KERN-009。

### GAP-KERN-TYPES-6 · minor · `KERN-012` 注册为 active 却从不作为结构化诊断抛出
- 缺什么：`codes.go:66` StatusActive/SeverityError；全仓 `KERN-012` 只出现在 `internal/lower/reporting.go:136,176,184,196,217,229,233,250,259,269,311` 的 `fmt.Errorf` 文本里，即管道一致性失败以 Go error 上抛、不进诊断注册表驱动的机检通道；`spec/02` §5 表（`:287-300`）无该行。
- 该写在哪：`spec/02-kernel.md` §5 诊断表补 `KERN-012` 行，或在 `spec/06-processing-and-diagnostics.md` 明确「编译期一致性失败允许 Go error，不占诊断号」并把 `KERN-012` 改为 StatusReserved。
- 最小 MUST 集合：① 任何注册为 StatusActive 的号位 `MUST` 至少有一处结构化抛出点；② 内部一致性失败若走 Go error，`MUST NOT` 占用命名空间号位；③ `spec/02` §5 表 `MUST` 与 `codes.go` 的 active 集一一对应（可用机检测试）。

### STALE-KERN-TYPES-1 · major · `spec/02-kernel.md:71` 的 informative MVP 类型表落后实现三波
- 现文：该行只列 10 型（到 BIR 0.3 的 `address`）；实现 `validate.go:14-36` 与 `schema:263` 已是 13 型（含 `date`/`datetime`/`localized_string`），`:85` 与 §7:610 也已标 Specified。
- 该写在哪：`spec/02-kernel.md` §2.4 的 informative 映射行（或直接删该行、改为指向 `spec/level-2-profile.md` §8/§11，避免第二份清单）。
- 处置：勘误（改文档），⛔ 不新增 MUST。

### STALE-KERN-TYPES-2 · major · Profile 表头「BIR serialization: 0.3」落后其自身 §8/§11
- 现文：`spec/level-2-profile.md:5` 写 `0.3`；同文件 §8 却按 0.4 整数化（`:122-123`）、0.5 时间类型（`:158-183`，RFC-0023）设门，且 `locales.go:19` 的 0.6（RFC-0007 §11，D-35）已实现。与 CONF-3 的 MUST 漂移同源。
- 该写在哪：`spec/level-2-profile.md` 表头 + §2（L2-SER-001）。
- 处置：勘误为序列化区间 `0.1–0.6`（逐能力门在正文），并与 CONF-KERN-TYPES-3 的改写一次完成。

### STALE-KERN-TYPES-3 · major · `code-mapping.md` §4.2 的五个映射行立法了不存在的作者面与号位
- 现文：`docs/planning/integrate-sc-mini/code-mapping.md:147-149,155-156` 把 `BIR-023 max_length`、`BIR-024 default`、`BIR-025 遮蔽系统字段`、`BIR-031/032` 标为「映射」到 `KERN-018/019/020/021/022`；`internal/diagnostic/codes.go` 一个都没注册（对照同文件 `:64`「**号位 drift 已归零**」「八个号位均未注册」），而 `max_length` / 字段级 `default` 在父项目作者面根本不存在（`internal/bir/types.go` 的 `Field` 无该键、`schema:259` 亦不允许）；`:137` 对 BIR-013 `role` 的处置已是「暂不迁移」的正确写法，可作范式。
- 该写在哪：`docs/planning/integrate-sc-mini/code-mapping.md` §4.2 各行 + §3.1 号位台账。
- 处置：把这五行改为「暂不迁移」并注理由（作者面未落地），`KERN-018`~`KERN-022` 显式声明为未占用；BIR-025 的语义改由 GAP-4 的新 RFC 承接。属 planning 文档勘误，⛔ 不动 `spec/`。

---

## 5. 未取证与残余不确定性

- **未实跑**：本域未跑 `targets.x6`（BRIEF §5 禁全量），也未跑单 target 窄检查。CONF-KERN-TYPES-6（CEL 禁式）、CONF-KERN-TYPES-7（物理展开差异）与 CONF-KERN-TYPES-2 的实际可编译性均为**静态取证**：依据是 `expression.Check` 的环境构造与 jet 模板文本，而非一次成功渲染。故 `evidence_confidence: medium`。
- **corpus 反证**：`examples/` + `conformance/` 的多行扫描（`type: decimal` 同现 `computed:`）**零命中**，即 CONF-2 目前没有真实用例落地，冲突存在于「作者可达路径 + 规范 MUST」层面。若 owner 视其为纯文档问题，应降级而非删除。
- **未穷尽的读点**：`spec/07-*` 与 `spec/appendix-b-open-decisions.md` 未逐节读完（只查了与 FieldType/版本相关的坐标）；`internal/capir/` 中与字段类型无关的载运面（rules/services）本域未展开，归 CAP-ACT-SVC。
- **有意不立案**：① `render/v2/context_fragments.go:202` 的 `*fc.Scale > 18` 内部守卫不是第二个作者界（作者界只有 `field_types.go:88` 的 `maxScale = 8`），不构成「双 MUST 漂移」；② `EXPR-PROJ-001` 严重度（`spec/04-expressions.md:156` info vs `codes.go:86` Error，`RFC-0018:279`）立法落点在 reporting/actions，只作 cross_domain_pointer；③ sc-mini 的 `role:`、`i18n: true`、`default_i18n`、`ReadableBy` 未迁且本仓库不呈现为可写（`RFC-0007:479`、`docs/patterns/i18n.md:41`、D-39），故不判 GAP；④ RFC-0022 的序关系条款无实现，D-30 已裁定不派实现批 → 属实现缺口，不立案；⑤ RFC-0015/RFC-0017/RFC-0023 自身条文与实现的先后冲突已在 CONF-2/CONF-7/STALE-2 就地登记，不重复。
- **判据薄弱**：CONF-KERN-TYPES-8 依赖 `spec/level-2-profile.md:58` 一句陈述式描述是否构成封闭集合的 MUST 读法；若汇总轮认定该句为 informative，则本条应降为 GAP（kind 集合需立法）。

<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->
