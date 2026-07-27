# RFC-0001: Permission Composition Algebra

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Created** | 2026-07-15 |
| **Accepted** | 2026-07-26 |
| **Closes** | X1 ([appendix-b](../../spec/appendix-b-open-decisions.md#6-x1--权限组合代数)) |
| **Spec impact** | [03-patterns.md](../../spec/03-patterns.md)（权限族组合语义） |
| **Conformance** | Level 2 |
| **Reference case** | [examples/quote-to-cash](../../examples/quote-to-cash/README.md) §4 |

---

## 1. Summary

将多源记录级权限规则的组合代数定为 **单调放开（monotone relaxation）**：已声明的权限族 Pattern 展开为 **grant 谓词**，同操作下取 **OR**（`allowed_grants`）；新增 grant MUST NOT 收紧既有授予集合。`effective` 由 State / WSB（只能收紧）与 `allowed_grants` 合取得到。字段级安全（field-security）与记录级访问正交叠加。

---

## 2. Motivation

Level 2 引入 ownership、org-scope、rbac、sharing（G10）后，同一实体上多个 Pattern 同时主张「谁能读这条记录」。若不显式定死组合代数：

1. 各 Target 投影口径必然漂移（同一 BIR 在不同 Renderer 下可见集不同）；
2. 组合冲突无法在编译期判定（违反 [POEA §4](../../theory/POEA.md)「冲突即错误」）；
3. quote-to-cash 规则 7/12/13/14 无法给出可执行的 golden 断言。

语料中三大厂给出三种互不兼容模型（见 §3），规范 MUST 择一并写进 Level 2。

---

## 3. Corpus Evidence

| 模型 | 语料 | 强度 | 简述 |
|------|------|------|------|
| 全局 AND、组内 OR | OD-32 | convergent | ir.rule：多规则 AND；同组 OR |
| **底线 + 单调放开** | **SF-20**, SF-21, SF-22 | **strong** | OWD 定底线 → 角色层级 / 共享规则只加不减（informative 类比；规范层无独立 baseline 算子，见 §6） |
| ACL 间 OR | SN-20 | convergent | 任一 ACL 通过即通过；字段 ACL 先于表 ACL |

证据强度：**convergent → 定论级需求「必须有一种代数」**；选型上 SF 模型证据最完整且与「共享只扩大可见性」的从业直觉一致。

**不得声称语料完备。** 九系统样本未覆盖所有权限产品；本 RFC 以 CRM/ERP 记录级读访问为第一适用域。

参考案例断言（informative）：

```yaml
# conformance/level-2/quote-to-cash/manifest.yaml
- id: expr.permission.composition_algebra
  expect_model: monotone_relaxation
  predicates: [ownership, sharing, org_scope, rbac]
```

业务读法（quote-to-cash §4）：

> 读访问 = ownership ∨ sharing ∨ org-scope ∨ rbac(tenant-all)

---

## 4. Alternatives

### A. Monotone relaxation（采纳）

记录级 grant 层唯一算子为 OR：

```
grants = { ownership?, org-scope?, sharing?, rbac-wide?,
           stakeholder?, permission-propagation?, … }  # 若已声明
allowed_grants(op, r, u) ⇔ ∨_i P_i(op, r, u)
```

SF「OWD 底线」是从业类比（§3），**不是**与 OR 并列的第二个算子；ownership 若声明，则作为 OR 中的一个 grant 源（通常构成最小可见集）。

| 优点 | 缺点 |
|------|------|
| 可推理：加规则不会意外收紧别人的访问 | 「临时收回某人访问」需显式 revoke / 例外机制（G10 对偶） |
| 与 SF 二十年生产模型同构 | 与 Odoo 全局 AND 不完全同构，迁移 Odoo 模型需改写 |
| quote-to-cash 四角色场景零改写即可表达 | 字段级与记录级正交需另写清（见 §6.3）；收紧层见 §6.0 |

### B. Global AND of rule groups（Odoo 风格）

```
allowed = ∧_group ( ∨_rules_in_group rule )
```

| 优点 | 缺点 |
|------|------|
| 与 Odoo 从业者心智接近 | 「共享给助理」与「经理看部门」同时存在时，AND 容易误伤；quote-to-cash 需把共享做成 OR 组，语义不直观 |
| 表达「同时满足多维约束」更直接 | 组合结果对规则分组敏感，难静态解释 |

**不作为 Level 2 默认。** 「必须同时满足」的约束改写进 Expression 内 AND，或拆成更小 grant（见 §9）。

### C. Configurable algebra per entity

允许在 BIR 上声明 `permission_algebra: monotone | and_or`。

| 优点 | 缺点 |
|------|------|
| 兼容多遗产 | Target 实现复杂度 ×2；跨实体推理崩溃；违背「不定死则口径漂移」的原动机 |
| — | Level 2 过早引入配置面，健康度信号差 |

**否决 C** 作为 Level 2 默认；若未来有强证据，可在 Level 3 以 extension 重开。

---

## 5. Pattern vs Kernel

组合代数是**跨 Pattern 的交互规则**，不是新 Kernel 概念：

- 不引入新实体/字段元模型；
- 落在 [POEA §4](../../theory/POEA.md)「交互显式化」与 [03-patterns](../../spec/03-patterns.md) 组合规则；
- ownership / org-scope / rbac / sharing（及后续 grant 源）各自仍是 Pattern；代数是它们的**记录级 grant 析取组合规则**。

**Ownership 是否 Kernel 内建（X3）不在本 RFC 范围。** 本代数只要求：若实体声明 ownership，则其谓词作为 OR 中的一个 grant；X3 裁决不改变组合算子。

---

## 6. Normative Text

> 以下文本写入 [spec/03-patterns.md](../../spec/03-patterns.md) §3.2.1。本 RFC 状态为 `accepted`；下列条款对 Level 2 为规范性要求。

### 6.0 Layering（MUST）

```
effective(op, r, u [, attrs]) ⇔
    State.allows(op, r)
  ∧  WSB.allows(op, r, attrs?)     # 若启用；细节见 RFC-0002
  ∧  allowed_grants(op, r, u)
```

| 层 | 语义 | 单调方向 |
|----|------|----------|
| `allowed_grants` | 本 RFC：已声明 grant Pattern 的 OR | 只能放开（§6.1） |
| State / WSB | 流程态守卫、写范围绑定等 | **只能收紧** `effective`；MUST NOT 伪装成记录级 deny 剥夺他人已有 grant |
| field-security | §6.3 | 与记录级正交 |

本 RFC 的单调性作用于 **grant 层**。State / WSB / L3-P / L3-C 参数细节属 [RFC-0002](RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`；见 [03-patterns §3.2.2](../../spec/03-patterns.md)）；分层合取在本 RFC 锁死。

### 6.1 Record-level grant composition（MUST for Level 2）

对操作 `op ∈ {read, update, delete, create, …}` 与记录 `r`（或 `create` 的拟创建属性/归属）、主体 `u`：

1. 每个已启用的记录级权限 Pattern 实例展开为一组 **grant predicate** `P_i(op, r, u) → bool`（纯 Expression，见 04）；
2. **组合：** `allowed_grants(op,r,u) ⇔ ∨_i P_i(op,r,u)`；
3. **单调性：** 新增权限 Pattern 实例或放宽其谓词 MUST NOT 使任何既有 `(op,r,u)` 的 `allowed_grants` 从 true 变为 false；
4. **冲突（可判定）：** grant Pattern 的参数或展开若含 deny / except / revoke 形收紧语义，或声称剥夺其他 grant 源已覆盖的主体，Validate MUST 报 `PAT-PERM-001`。Validate **不**要求对任意 Expression 做全局语义单调性证明。

Grant 源（若已声明）包括但不限于：ownership、org-scope、sharing、rbac-wide、stakeholder、permission-propagation。

### 6.2 Ownership and empty grant set（SHOULD / Unspecified）

实体若声明 `ownership`，则 ownership 谓词参与 OR 集合（SHOULD 作为常见最小可见源）。

实体若未声明任何记录级权限 Pattern：

- 记录级访问语义 **Unspecified**；
- Validate SHOULD 报 `PAT-PERM-002`（warning）；
- Target MUST 在文档中声明默认（「认证用户全可读」或「全拒绝」等），不得静默；
- Level 2 conformance 中声明权限语义的实体 MUST 至少声明一个 record grant Pattern。

### 6.3 Orthogonality with field-security（MUST）

记录级 `effective(read,r,u)`（或在无 State/WSB 时等价于 `allowed_grants`）与字段级 `field_readable(f,u)` **正交**：

```
可见字段值 ⇔ effective(read,r,u) ∧ field_readable(f,u)
```

field-security MUST NOT 通过「让记录不可见」实现；记录级 Pattern MUST NOT 覆盖字段 ACL。对齐 SF-24、SN-20（字段 ACL 先于表 ACL 的分析需求保留为 diagnostic 顺序，不改变真值表）。

### 6.4 Write vs read（MUST）

默认代数适用于声明的每个 `op`。`create` 的 record-level grant 求值对象可为拟创建属性/归属（如 owner、org）。quote-to-cash 首版仅强制 **read** 的 golden；`update`/`delete`/`create` 的 grant 集合 MAY 与 read 不同（例如仅 owner 可改，经理只读），但 MUST 仍服从单调 OR 模型。

### 6.5 Revocation / deny rules（Unspecified）

显式 deny、临时收回、例外封锁 **不在本 RFC**。G10 的 sharing 是 **grant**；对称的 revoke 留待后续 RFC。在 revoke 落地前，实现 MUST NOT 提供静默 deny 旁路。

### 6.6 Diagnostics

| Code | Severity | Condition（可判定） |
|------|----------|---------------------|
| `PAT-PERM-001` | error | grant Pattern 参数/展开含 deny、except、revoke 形收紧语义，或声称剥夺其他 grant 源已覆盖主体；State/WSB 伪装记录级 deny 同此码 |
| `PAT-PERM-002` | warning | 实体无任何记录级权限 Pattern |
| `PAT-PERM-003` | error | field-security 表达式被写成记录级过滤（与记录级谓词耦合） |

---

## 7. Spec Impact

| 文件 | 变更 |
|------|------|
| [spec/03-patterns.md](../../spec/03-patterns.md) | §3.2.1 Permission composition → Specified；组合规则交叉引用 |
| [spec/04-expressions.md](../../spec/04-expressions.md) | 权限谓词挂点引用本代数（Level 2） |
| [spec/07-conformance.md](../../spec/07-conformance.md) | Level 2「权限组合代数」MUST |
| [spec/appendix-a-traceability.md](../../spec/appendix-a-traceability.md) | `perm.composition_algebra` → specified |
| [spec/appendix-b-open-decisions.md](../../spec/appendix-b-open-decisions.md) | X1 → RFC-0001 `accepted` |

**不修改 Kernel**（02-kernel）。

---

## 8. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 1 | 无（无权限族） |
| Level 2 | MUST 实现 §6.0–6.4；golden：`expr.permission.composition_algebra` |
| Level 3 | 继承 Level 2；revoke/deny 仍 Unspecified |

测试计划见 §10。

---

## 9. Migration

| 来源 | 策略 |
|------|------|
| 现有 L1 BIR（仅 crud） | 无权限 Pattern → 无迁移 |
| quote-to-cash normalized IR | 已按 OR/monotone 书写 → **零修改** |
| Odoo 风格「多规则 AND」模型 | 需把「必须同时满足」的约束改写为 Expression 内 AND，或拆成更小 grant；migration 指南（informative）可后补 |

BIR `version`：引入本语义的规范版本建议为 `0.2.0`（MINOR）；旧 `0.1.0-skeleton` BIR 不含权限族，无需自动迁移 Pass。

---

## 10. Test Plan

### 10.1 Golden matrix（quote-to-cash）

| User fixture | Record fixture | expect read |
|--------------|----------------|-------------|
| sales A（owner） | Quote owned by A | allow |
| sales A | Quote owned by B，未分享 | deny |
| sales_assistant | Quote shared via RecordShare | allow |
| sales_manager（managed_orgs ⊇ record.sales_org） | 本部门任意 owner | allow |
| general_manager | 任意租户内记录 | allow |
| sales A | 本部门他人记录，无分享 | deny（org-scope 不授予 sales） |

组合单调性：

| 变更 | expect |
|------|--------|
| 在「仅 ownership」实体上追加 sharing Pattern | 原 owner 仍可读；被分享者新增可读 |
| 追加 org-scope for manager | 上述集合 ⊆ 新集合 |

完整 fixture 表：[conformance/level-2/quote-to-cash/permission-matrix.yaml](../../conformance/level-2/quote-to-cash/permission-matrix.yaml)。

### 10.2 Negative tests

| Case | expect diagnostic |
|------|-------------------|
| Pattern 参数写 `except_owners: deny` 类收紧语义 | `PAT-PERM-001` |
| `readable_if: ownership AND org_scope` 写在 field-security 伪装记录过滤 | `PAT-PERM-003` |

### 10.3 Artifacts

- Manifest 条目：`expr.permission.composition_algebra`（[manifest.yaml](../../conformance/level-2/quote-to-cash/manifest.yaml)）
- Golden 矩阵：已有 [permission-matrix.yaml](../../conformance/level-2/quote-to-cash/permission-matrix.yaml) 承载 §10.1
- 可执行 runner：**Unspecified** 直至 Level 2 Expand Pass 落地

---

## 11. Open Questions（out of scope）

| ID | 问题 | 归属 |
|----|------|------|
| X3 | ownership 是否 Kernel 内建 | 后续 RFC |
| G10 | sharing / RecordShare 完整语义 | 与本代数兼容的 grant Pattern；参数待 RFC |
| — | State / WSB / Controlled by Parent / L3-P 细节 | **[RFC-0002](RFC-0002-permission-propagation-and-crosscuts.md)** `accepted`（分层合取已由本 RFC §6.0 锁死；L3-C 依赖 RFC-0005 强度位） |
| — | 权限谓词的字段可达性窄化（SF-22） | Expression RFC |
| — | 干系人关系型授权（SRA）整体入库 | **不入库**为单一 Pattern；分解见 RFC-0002 + [theory/SRA.md](../../theory/SRA.md) |

---

## 12. Decision Record

**裁决（2026-07-26）：**

1. **Accept Alternative A**（monotone relaxation + OR of grants）作为 Level 2 MUST；
2. **Reject C**（可配置代数）作为 Level 2 默认；
3. **B 不作为默认**——Odoo 风格全局 AND 须改写进 Expression 内 AND 或拆成更小 grant；
4. 本 RFC `draft → accepted`；§6 提升为 [03-patterns.md](../../spec/03-patterns.md) §3.2.1 规范性文本。

**理由：** quote-to-cash 已按该模型建模；与 SF-20 对齐；可分析性与单调推理满足编译期组合纪律；与 RFC-0002 的 State/WSB 只能收紧分层相容。
