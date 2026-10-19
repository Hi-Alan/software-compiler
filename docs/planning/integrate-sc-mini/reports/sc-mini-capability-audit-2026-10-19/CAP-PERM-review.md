---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-PERM
title: 数据投影（Data Projection）+ 授权族
scope_files: [internal/projection, internal/pattern, internal/capir/types.go, internal/capir/input_contract.go, internal/bir, internal/lower/endpoint.go, internal/tir, internal/diagnostic/codes.go, patterns/registry/rbac.yaml, patterns/registry/ownership.yaml, patterns/registry/field-security.yaml, patterns/registry/org-scope.yaml, patterns/registry/sharing.yaml, patterns/registry/multi-company.yaml]
capabilities_enumerated: 26
verdict: conflicts-and-gaps
counts: {CONF: 1, GAP: 6, STALE: 3, OK: 8}
blocking: [GAP-PERM-1]
decisions_checked: [D-16, D-24, D-25, D-32, D-34, D-36, D-41]
spec_checked: [spec/level-2-profile.md#6, spec/level-2-profile.md#1, spec/03-patterns.md#3.2.1, spec/03-patterns.md#3.2.2, spec/03-patterns.md#3.3, spec/03-patterns.md#2.2, spec/03-patterns.md#5, spec/02-kernel.md#2.3, spec/02-kernel.md#5, spec/07-conformance.md#5, spec/06-processing-and-diagnostics.md#5.3, spec/level-1-profile.md#7]
rfcs_checked: [RFC-0001, RFC-0002, RFC-0006, RFC-0009, RFC-0012, ADR-0001]
scmini_source_confirmed: medium
evidence_confidence: high
---

## 1. 一句话结论

- **Q1（冲突）**：迁移进来的授权能力与 `spec/` / accepted-RFC 的**规范原句**只有 1 处硬冲突（`rbac` 越权动作域用 `PAT-003` 而非规范要求的 `PAT-002`，minor）；org-scope / sharing / field-security / multi-company / propagation 被代码强制执行，但它们**本就由 `level-2-profile.md` §1 与 `spec/03-patterns.md` §3.2.1 L131-132 / §3.2.2 排除在 Level 2 Core Profile 之外**——按 BRIEF §2「Profile 外 accepted/draft 条款未落地是实现缺口不是冲突」判为 STALE/GAP，**不立案为 CONF**。真正的 Q1 冲突面很小。
- **Q2（空白）**：**整块 Data Projection（DP）四层能力没有任何 `spec/` 正文条款为其立法**（唯一事实来源是 `docs/rfcs/ADR-0001`、`00-decisions.md`/`S1-P*`/`S3-0-*` planning 报告与 Go 代码），加上 `write_only`/`sensitive` 两层可见性、SoD（`conflicts_with`）、field-security 多维、org-scope 谓词方言——**6 条 GAP（1 条 blocking）+ 3 条 STALE**，均需新写或上收规范。

方向 code→document；与 `rfc-audit-2026-10-18`（document→表达力）互补：本域所有差集是「代码实产 vs 文档立法」，仅在 PAT-PERM 诊断码缺席、`current_user` 属性集两处引用其 `CONF-P-*` 编号并标 `ref:`。

## 2. 能力清单与立法映射

| 能力 | 作者面键 / 产物 / 诊断 | 来源 | 立法落点（spec 章节 / RFC 节 / **无**） | 判定 |
|---|---|---|---|---|
| 权限组合代数（单调放开 / grant OR） | `capir.FieldGrant.Compose=monotone_or`；`merge.go` | 迁入后重设计 | spec/03 §3.2.1（RFC-0001 §6，Core 仅 ownership+rbac 子集） | OK |
| `ownership` 核心（principal 字段 / 默认动作） | `ownership.field`/`actions` → `PermissionPolicy`；PAT-002/003 | 迁入后重设计 | spec/03 §2.2；level-2 §6 L2-AUTH-001 | OK |
| `ownership` `required_owner` / `target` 参数 | `ownershipConfig.RequiredOwner`/`Target`（ownership.go:17-18,67-72） | sc-mini 迁入 | **无**：§2.2 ownership 签名只含 field/actions（L2-PAT-001 视多余参数为未知→PAT-002） | GAP |
| `rbac` roles × actions 作用域闭集 {standard,all_within_tenant} | `rbac.go:62-71` RoleGrant | 迁入后重设计 | level-2 §6；spec/03 §2.2 | OK（行为） |
| `rbac` 越权动作域拒绝用的诊断码 | 非法 scope → `PAT-003`（rbac.go:64-68） | sc-mini 迁入 | spec/03 §5/level-1 §7 定义 PAT-003 为「requires 前置不满足」，参数取值错应报 PAT-002 | **CONF** |
| deny/revoke/except 拒绝 | `PAT-PERM-001`（rbac.go:31-35） | 迁入后重设计 | spec/03 §3.2.1 L129；RFC-0001 §6.1(4)/§6.6 | OK |
| SoD / `rbac.conflicts_with` | →`capir.SoDConstraints`（rbac.go:78-91）→`tir.SoDPair`（endpoint.go:70-71）；`PAT-004` | sc-mini 迁入 | **无**：spec/RFC/level 均无 SoD；PAT-004 仅在 `codes.go:94` 且语义（Requires 缺失）与用法不符 | **GAP** |
| `org-scope` 数据范围（五档 scope/via/roles） | 生成 `FieldGrant` monotone_or（org_scope.go:103-129） | sc-mini 迁入 | Profile 外（§3.2.1 L131-132）；§3.3 Unspecified；无 org-scope RFC | STALE |
| org-scope 谓词方言（`current_user.orgs/.managed_orgs`、`user_has_role()`、`explicit_list`） | `org_scope.go:110,145,152,159` | sc-mini 迁入 | **无正式条款**：RFC-0012 仅 `draft`（§6.0 禁函数调用、§6.2 封闭属性集），且代码谓词违反该草案形状 | **GAP** |
| `sharing` Pattern（via/predicate/record_types） | `FieldGrant` monotone_or（sharing.go:66-77）；PAT-002/003 | sc-mini 迁入 | Profile 外：RFC-0009 accepted；§3.3 仍「Unspecified in this version」（ref: rfc-audit/CONF-P-3） | STALE |
| sharing `Expand` 校验 via 实体存在 + 解析 `record_id_field`/`record_type_field` | sharing.go 仅查非空（:35-46） | sc-mini 迁入 | RFC-0009 §6.1 L130 MUST / §6.3 L156 PAT-003 —— **从未实现** | **STALE** |
| `field-security` readable_by（字段轴读授权） | `FieldGrant.ReadableBy`→DP crop/运行时过滤 | 迁入后重设计 | spec/03 §3.2.1 L127 正交 MUST（Core）；§3.3 Expand 整体 Unspecified | OK（readable_by 交互） |
| field-security mask/exportable/searchable/storage/when/profile 多维 | `FieldGrant.*`（types.go:592-597）、`StorageConfig`（:561-566） | sc-mini 迁入 | **无**：仅 docs/patterns/field-security.md + registry；EncryptAtRest 只落 KERN-017（lower.go:522,540） | **GAP** |
| field-security computed 引用受限字段禁令 | `validateFieldSecurityComputedBan`→PAT-003（field_security.go:157-207） | sc-mini 迁入 | **无**：registry/schema-prep B8 注释 + Go；spec/RFC 无「继承 readable_by」MUST | GAP |
| `multi-company` 分区轴 + `cross_partition` {none,read_all,declared_pairs} | `MultiCompanyCapabilities`（校验 only，multicompany.go） | sc-mini 迁入 | Profile 外：RFC-0006 `draft`；§3.3 Unspecified（D-16 EP-13 收窄为枚举） | GAP（minor） |
| `stakeholder` 双通道 monotone_OR | `StakeholderCapabilities`（stakeholder.go:38,103） | sc-mini 迁入 | Profile 外纪律 RFC-0002 §3.2.2（Not in Core）；docs/patterns | STALE |
| `permission-propagation`（L3-P，校验 only） | `validationOnlyCaps`（propagation.go） | sc-mini 迁入 | Profile 外：RFC-0002 accepted，§3.2.2 L139-140 明列不入 Core | OK（按设计） |
| DP L1 可读字段 / D1 restricted 判定 | `entities.go:104 RestrictedFields`/`:120 FieldAuthorizations`；PRES-PROJ-001 | 迁入后重设计 | **无 spec 正文**：仅 ADR-0001 D-dp-8/§3.2.1 L120 公式 + planning S1-P1 | **GAP** |
| DP L2 per-entity ListKeys/GetKeys/AggregateViews | `entities.go:242`；`baseline.go`；GetKeys≡ListKeys | 迁入后重设计 | **无**：S1-P*/S3-0 planning + Go 注释；spec 无 Data Projection 章 | **GAP** |
| DP D2 角色交集（Unknown≠Empty，无角色表仍裁不告警） | `roles.go:93 JudgeRoleIntersection`/`:97 Unknown` | 迁入后重设计 | **无**：planning S1-P2 + Go；spec/RFC 无编译期裁剪 vs 运行时过滤口径 | **GAP** |
| DP `AuthTrimmed`（编译期裁剪集 ∪ 运行时受限全集） | `entities.go:205`；ADR-0001 L325-333 澄清 | 迁入后重设计 | 仅 ADR-0001（docs/rfcs 决策记录）+ Go；非 Kernel/Profile 条款 | **GAP** |
| DP L3 请求面对 write_only/sensitive 的排除 | `requests.go:55-58 eligible`（`!WriteOnly && !Sensitive`）；WIRE-007 | 迁入后重设计 | 分页机制归 CAP-TARGET-INFRA；此处仅可见性排除，随 GAP-PERM-2 | GAP（随 GAP-2） |
| `write_only` 类型层可见性（可写不可读） | `bir/types.go:191`；KERN-013（validate.go:272）；DP/L1/L3/lower/analytics 裁剪 | sc-mini 迁入（2b-2） | **无 Kernel 条款**：spec/02 §2.3 Field 无此键、§5 无 KERN-013；schema:291 + ADR-0001 D-dp-10 | **GAP** |
| `sensitive` 类型层可见性（API 全不可见） | `bir/types.go:192`；KERN-013/014（validate.go:272-277） | sc-mini 迁入（2b-2） | **无 Kernel 条款**：同上；schema:292 + ADR-0001 D-dp-10 | **GAP** |
| PAT-PERM-003 field-security↔记录过滤耦合拒绝 | MUST：spec/03 §3.2.1 L129 / RFC-0001 §6.3/6.6 | — | **代码从未发出**（Go 无 PAT-PERM-003、codes.go 未注册）；ref: rfc-audit/CONF-P-6 | **STALE** |
| PAT-PERM-002 实体无任何记录级 grant → warning | SHOULD：RFC-0001 §6.2 / spec/03 §3.2.1 L128 | — | **代码从未发出**；codes.go 未注册 | STALE |

### 抽查证据（8 项 `OK`，BRIEF §3「只记数量与抽查证据」）

- **组合代数单调 OR**：`internal/pattern/merge.go:409-414` 仅在两侧均非 `monotone_or` 时判 conflict，新增 grant 不收紧既有授予——合 `spec/03` §3.2.1 L125。
- **`ownership` 核心**：`ownership.go:50-61` 要求 principal 字段（PAT-003）、`:62-64` 默认 `[read,update,delete]`——合 `level-2-profile.md` §6 L2-AUTH-001。
- **`rbac` roles×actions 构建**：`rbac.go:57-72` 逐动作生成 `ActionGrant{Scope}` 并限 `standard|all_within_tenant`——判据合 §6（诊断码贴错另计 CONF-1）。
- **deny/revoke/except 拒绝**：`rbac.go:31-36` 参数含 deny/revoke/except 关键字即 `PAT-PERM-001`——合 §3.2.1 L129 / RFC-0001 §6.1(4)。
- **readable_by 与记录级正交**：`entities.go:124` `Field==""` 记录级 grant 被跳过、不进字段裁剪集——合 §3.2.1 L127 字段轴/记录轴分道。
- **`permission-propagation` 校验 only**：`propagation.go` `validationOnlyCaps`（不做投影）——Profile 外按设计（§3.2.2 L139-140），无当前符合性主张。
- **grant 身份键单调合流**：`merge.go:399-419` org-scope 以 `Name`、field-security 以 `Field` 前缀分键，避免空 Name 碰撞——合 §3.2.1 单调并集。
- **Core 路径不越 `CurrentSubject` 闭集**：ownership/rbac/lifecycle 仅用 `{id,roles}`（`level-2-profile.md` §6 L103-104）；越集属性（`.orgs/.managed_orgs`）全在 Profile 外 org-scope，已计入 GAP-5，Core 面 ref: rfc-audit/CONF-P-7 在此不成立。

## 3. 冲突逐条（Q1）

**CONF-PERM-1 | minor | `rbac` 非法动作作用域报 `PAT-003`（应为 `PAT-002`）**
- 代码事实：`internal/pattern/rbac.go:64-68`，`RBACPattern.Expand`——当 `role.Actions[action]` 不是 `standard`/`all_within_tenant` 时返回 `...invalid scope %q (PAT-003)`（同文件 `:39/:50/:65` 的 roles/actions 形状/非空校验已正确用 `PAT-002`）。
- 规范原句：`spec/03-patterns.md` L53（L2-PAT-001）「未知对象字段、**未知参数、参数类型错误**和同名重复实例 MUST 报 `PAT-002`」；`spec/03-patterns.md` §5 L298 + `spec/level-1-profile.md` §7 L190 定义 `PAT-003` = 「Pattern 前置条件不满足 / requires 前置不满足」，并非参数取值越界。
- 为何不是已裁定：DECISION-JOURNAL 无 D-* 裁定诊断码映射；`rbac` 属 Level 2 Core，码语义由 spec 正文管辖。
- 收敛方向：**改代码**（一份定义优先——规范定义已存在且一致，代码贴错码）：非法作用域值并入 `PAT-002`。行为本身（拒绝越闭集）正确，不改判据。

## 4. 规范空白与勘误逐条（Q2）

**GAP-PERM-1 | blocking | Data Projection 四层模型整块无 spec 正文立法**
- 缺什么：L1 `field_readable`/D1 restricted 判定、L2 `ListKeys`/`GetKeys`/`AggregateViews`、D2 角色交集（Unknown≠Empty）、`AuthTrimmed`、L3 请求面可见性排除、诊断 `PRES-PROJ-001/002/003/004/008`——**作者可经 readable_by/呈现 hint/list 页声明并产 `data.projection.yaml`/读形状**，但 `spec/` 正文无「数据投影」章，`docs/rfcs/` 唯一落点是 `ADR-0001`（决策记录，非 §2 权威链内的 accepted-in-Profile RFC），其余是 `S1-P1/P2/P3`、`S3-0-*` planning 报告与 Go 注释。产物真值由代码单方面决定，符合性无法声称。
- 该写在哪：新章 `spec/09-data-projection.md`（或并入 `spec/06`），并升 `ADR-0001` D-dp-8/D-dp-10 为规范性条款；建议配套新 RFC「**RFC-00NN Data Projection L1–L3 与授权分拣**」。
- 最小 MUST 集合：① L1 MUST 由「实体可读字段 ∩ 授权」决定，编译期裁剪与运行时过滤 MUST 二选一且口径唯一；② D2 MUST 区分「无角色表=Unknown，仍裁剪且不告警」与「有角色表但无人可读」；③ `AuthTrimmed` MUST 记受限全集（含被保留项），且类型层不可见键 MUST NOT 进入授权分拣；④ L2 `GetKeys`/`ListKeys` MUST 从 L1 已授予集聚合，MUST NOT 回读实体全字段；⑤ `PRES-PROJ-*` MUST 登记进诊断命名空间。

**GAP-PERM-2 | major | `write_only`/`sensitive` 两层可见性缺 Kernel 条款与诊断登记**
- 缺什么：作者面布尔键 `write_only`/`sensitive`（`bir/types.go:191-192`、`schemas/business.ir.schema.yaml:291-292`），KERN-013 互斥 / KERN-014 sensitive+required（`bir/validate.go:272-277`），及其在 DP/lower/analytics 的裁剪——**唯一立法是 `ADR-0001` §D-dp-10**；`spec/02-kernel.md` §2.3 `Field` 抽象语法与 §5 诊断表均无该形态（KERN-013/014 未进 spec §5）。是类型层闭集取值、「声明后仍输出=缺陷必须发诊断」的 MUST 却不在 Kernel 正文。
- 该写在哪：`spec/02-kernel.md` §2.3 Field + §5 诊断表（补 KERN-013/014），`spec/level-2-profile.md` §6 增设可见性子段。
- 最小 MUST 集合：① 每个 Field MAY 声明 `write_only` 或 `sensitive`，二者 MUST 互斥（KERN-013）；② `sensitive` MUST NOT `required`（KERN-014）；③ `write_only` MUST 出现在写请求、MUST NOT 出现在任何读闭包；`sensitive` MUST NOT 出现在 Form/Read/客户端类型；④ 二者 MUST NOT 改变存储 schema，仅在编译期裁剪读闭包；⑤ 声明后仍输出 MUST 报错。

**GAP-PERM-3 | major | SoD / `rbac.conflicts_with` 无任何条款，`PAT-004` 语义漂移**
- 缺什么：`conflicts_with` 参数→`capir.SoDConstraints`（rbac.go:78-91）→`tir.SoDPair`（endpoint.go:70-71，`:88` 注明「约束角色指派非端点动作」）；诊断用 `PAT-004`（rbac.go:80-83），但 `PAT-004` 不在 spec §5、且 `codes.go:94` 其义为「Requires() 前置缺失」与用法不符。SoD 不属 RFC-0001 单调 OR grant 代数。
- 该写在哪：`spec/03-patterns.md` §2.2 rbac 签名补 `conflicts_with`、§3.2.1 增 SoD 规则、§5 注册 `PAT-004`（或换用既有码）；建议新 RFC「**RFC-00NN Separation of Duties**」。
- 最小 MUST 集合：① `rbac` MAY 声明 `conflicts_with: [{role_a, role_b}]` 表达角色互斥；② 每个 `conflicts_with` 项 MUST 引用该实体角色字典内可解析角色，否则报既定诊断；③ SoD MUST NOT 被表达为记录级 grant，亦 MUST NOT 进入 §3.2.1 单调 OR（属角色指派面）；④ 展开 MUST 把互斥对投影为单一稳定产物；⑤ `PAT-004` MUST 在 spec 正文定义其条件。

**GAP-PERM-4 | major | field-security 多维（mask/exportable/searchable/storage/when/profile）与 computed 禁令无立法**
- 缺什么：`FieldSecurityPattern.Expand` 仅投影 `readable_by`（field_security.go:54-108），其余维度被 `FieldGrant` 承载但 `Expand` 整体 Unspecified（spec/03 §3.3）；`StorageConfig.EncryptAtRest` 声明而不执行，仅由 `KERN-017`（lower.go:522,540）告警；computed 引用受限字段的「继承 readable_by」禁令（field_security.go:157-207→PAT-003）只有 registry/schema-prep 注释与 Go。
- 该写在哪：`spec/03-patterns.md` §3.3 `field-security` 由 Unspecified 提升为分维度 Specified，或新 RFC「**RFC-00NN Field-Level Security dimensions**」。
- 最小 MUST 集合：① 每维度 MUST 声明其投影义务或标注重试语义；② MUST NOT 执行且 MUST NOT 静默丢弃的声明参数（如 `encrypt_at_rest`）MUST 以既定诊断（KERN-017）显式告警；③ field-security 各维度 MUST 与记录级 `effective` 正交（重申 §3.2.1 L127）；④ computed 字段引用受限字段 MUST 满足结果 `readable_by ⊆` 各引用字段 `readable_by`。

**GAP-PERM-5 | major | org-scope 谓词方言无正式条款，且实现违反草案 RFC-0012**
- 缺什么：`org_scope.go` 生成 `user_has_role(role) && (...)`（:110）、`current_user.orgs`/`.managed_orgs`（:145,152）、`in (explicit_list)`（:159）、`scope=all → true`（:162），及五档 scope 闭集（:35-41）。org-scope Profile 外且 §3.3 Unspecified；唯一相关立法 `RFC-0012` 为 `draft`（非权威链）。更关键：RFC-0012 §6.0 禁止「任意函数调用」、§6.2 封闭属性集无 `explicit_list`——**若该 RFC 照原样接受，现代码谓词反而违规**。ref: rfc-audit/CONF-P-7（`current_user` 属性闭集）。
- 该写在哪：推动 `RFC-0012` `draft→accepted` 并把 §6.0/§6.2 落 `spec/04-expressions.md`；在 `spec/03-patterns.md` §3.3 org-scope 绑定该子集。
- 最小 MUST 集合：① org-scope/sharing/stakeholder 的 `predicate` MUST ⊆ `permission_predicate` 封闭子集；② `user_attr` MUST 限于 `current_user.{id,org,orgs,managed_orgs,roles}`，扩展 MUST 经版本演进；③ MUST NOT 出现函数调用/否定/跨实体路径形状（现 `user_has_role(...)` MUST 改写为合取形状）；④ 越界 MUST 报 `PAT-002`，不可解析引用/未声明属性 MUST 报 `PAT-003`。

**GAP-PERM-6 | minor | multi-company `cross_partition` 取值语义无立法**
- 缺什么：`multicompany.go` 校验 `cross_partition ∈ {none,read_all,declared_pairs}`（D-16 EP-13 已收窄），但 `read_all`/`declared_pairs` 语义仅 RFC-0006 `draft` + registry 注释；`spec/03` §3.3 Unspecified。
- 该写在哪：`RFC-0006` `draft→accepted` 并在 §3.3 落 `cross_partition` 枚举语义。
- 最小 MUST 集合：① 每个枚举值 MUST 有可判定的跨分区可读语义；② `declared_pairs` MUST 引用已声明的分区对；③ 未声明 `cross_partition` MUST 取默认 `none`；④ MUST NOT 借 `cross_partition` 实现记录级授权（与 §3.2.1 访问轴正交）。

**STALE-PERM-1 | major | PAT-PERM-003 属 Core MUST 却从未实现**
- 现象：`spec/03` §3.2.1 L127/L129 与 RFC-0001 §6.3/§6.6 定 MUST——field-security 表达式写成记录级过滤 → `PAT-PERM-003` error。全仓 Go 从不发该码、`codes.go` 未注册（grep 无 `PAT-PERM-00[23]`）。正交 MUST 因此不可执行。ref: rfc-audit/CONF-P-6。
- 该写/改在哪：**代码补齐**——在 field-security↔记录 grant 判据处发 `PAT-PERM-003`，并登记进 `codes.go` + spec/03 §5。
- 最小 MUST 集合：① field-security `readable_by`/`when` MUST NOT 使记录整体不可见；② 检测到耦合 MUST 报 `PAT-PERM-003` 并终止 Lower。

**STALE-PERM-2 | minor | PAT-PERM-002 SHOULD 从未实现**
- 现象：RFC-0001 §6.2 / spec/03 §3.2.1 L128——实体无任何记录级 grant Pattern 时 Validate SHOULD 报 `PAT-PERM-002`（warning）；Go 从不发、未注册。
- 该写/改在哪：`codes.go` 注册 + 在 Validate 补 SHOULD 告警（Target 默认仍须文档化）。
- 最小 MUST 集合：① 声明权限语义但零记录级 grant 的实体 SHOULD 得 `PAT-PERM-002`；② Target MUST 文档化无 grant 时的默认可见性，不得静默。

**STALE-PERM-3 | major | sharing `Expand` 未实现 RFC-0009 §6.1 存在性/字段解析 MUST**
- 现象：RFC-0009 §6.1 L130 MUST「`Expand` 校验 `via` 实体存在；解析 `record_id_field`/`record_type_field`」，§6.3 L156 绑 `PAT-003`；`sharing.go:35-46` 只校验 `via`/`predicate` 非空，从不校验 via 实体存在或解析两字段。RFC-0009 属 **Profile 外**（spec/03 §3.3 L212「已 accepted，但未被 0.3.0-rc.1 Profile 纳入」），故按 BRIEF §2 记为实现缺口、不据此声明当前符合性。ref: rfc-audit/CONF-P-3（§3.3 仍「Unspecified」vs RFC-0009 §7 欲提升为 Specified(L2) 的文档内漂移）。
- 该写在哪：随 RFC-0009 入 Profile 时补实现；`spec/03` §3.3 sharing 状态须与 RFC-0009 §7 对齐。
- 最小 MUST 集合：① via 实体不存在 MUST 报 `PAT-003`；② `record_id_field`/`record_type_field` 在 via 上不可解析 MUST 报 `PAT-003`；③ sharing MUST 仅注入 grant（MUST NOT 生成 revoke/UI）。

## 5. 未取证与残余不确定性

- **未实跑**：按 BRIEF §5 未跑 `targets.x6`；DP/pattern 判定为静态取证 + 单测引用（`v2_authz_test.go`、`capabilities_probe_test.go`、`field_visibility_test.go`）。
- **sc-mini 回查 medium**：`write_only`/`sensitive` 与 org-scope 谓词方言明确溯源 sc-mini（`ADR-0001:316` 引 `sc-mini internal/bir/types.go:137-146`、2b-2），但 SoD/field-security 多维未逐文件对读 `/Users/edo/Projects/sc-mini`，仅据 ADR 登记，故标 medium。
- **ownership `required_owner`/`target`（GAP 面）**：是否构成 CONF 取决于把 `spec/03` §2.2 参数签名读作「穷举拒绝集」还是「摘要」——registry 声明这两个参数后 L2-PAT-001 未知参数 MUST 不在机层触发，故判 GAP 而非 CONF；SoD（`conflicts_with`）同理。此判据薄弱，汇总轮可复核。
- **跨域指针（不重复立案）**：L3 分页模式/`query_keys`/`DefaultPageSize` 机制 → `CAP-TARGET-INFRA`；`WireContract` L4（`projection.go` 本包 `Wire=nil`）与 PS 隐藏字段 `WIRE-014/015` → `CAP-PRESENT`（D-32 已裁 WIRE-014 维持 Reserved，不重开）；分析轨 `internal/analytics/projection.go` 的 Model O（D-25，filter 字段不需授权）与本域 REST 轨 `requests.go:57` 排除 write_only/sensitive 属**两条独立轨道**，非冲突，归属 CAP-ANALYTICS。
- **文档内差集交回 rfc-audit**：PAT-PERM-002/003 在 `spec/03` §5 表缺席、`current_user` 闭集、§3.3 sharing 状态漂移均为 document↔document，本文只取代码侧证据，不复制其结论。
- **DP 接线未完成（残余）**：`internal/projection/projection.go` `resolveRelationTarget` 仍返回 `""` 且带 `TODO: wire with real BIR during compiler integration`——include 关系目标未接真实 BIR，L1/L2 include 相关键集在当前整合态不完整；此为实现进行态，非规范冲突，但影响 GAP-PERM-1「产物真值」论断的取证强度（未实跑 DP golden 佐证）。

<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->
