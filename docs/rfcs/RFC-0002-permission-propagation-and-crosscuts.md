# RFC-0002: Permission Propagation, Controlled-by-Parent, and Write-Scope Binding

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-07-25 |
| **Related** | [RFC-0001](RFC-0001-permission-composition-algebra.md)（单调 OR）；[theory/SRA.md](../../theory/SRA.md) L3-P / L3-C / WSB |
| **Spec impact** | [03-patterns.md](../../spec/03-patterns.md)；[`permission-propagation`](../patterns/permission-propagation.md)；[`stakeholder`](../patterns/stakeholder.md) L2-D；[`master-detail`](../patterns/master-detail.md) 交互；[`org-scope`](../patterns/org-scope.md) 写侧 |
| **Conformance** | Level 2（候选；本 RFC `accepted` 前 Unspecified） |
| **Reference** | sra-laravel L3-P / L3-C / WSB golden；SF-25 |

---

## 1. Summary

固定 SRA 增强形态在 **Pattern / 交互 / 横切** 三侧的落点，避免把整个 SRA 升格为单一 Pattern，也避免 L3-P、L3-C、WSB 语义互相污染：

1. **L3-P** → 权限族 Pattern [`permission-propagation`](../patterns/permission-propagation.md)；
2. **L3-C** → [`master-detail`](../patterns/master-detail.md) × 权限的交互语义 `controlled_by_parent`（**不是**独立 Pattern）；
3. **L2-D** → [`stakeholder`](../patterns/stakeholder.md) 子形态参数（`derived` / `org_edge_matrix`），不另立 Pattern 名；
4. **WSB** → 写范围绑定横切约束（优先挂 `org-scope` 写侧），**不得**冒充记录级 deny；
5. **SRA 整体** → 保持观察命名 / Target 求值蓝本，**不**入库为 `sra` Pattern。

与 RFC-0001 相容：L3-P / L2-D / stakeholder 等产出 **grant** 参与单调 OR；State 与 WSB **只能收紧**。

---

## 2. Motivation

缺口分析表明：现有权限族已覆盖 L1（rbac + org-scope）、L2-E（stakeholder）、ownership、sharing、field-security；真正无法用既有 Pattern 表达的是 **L3-P 岗位传导** 与 **L2-D 推导干系人**。若：

- 把整个 SRA 做成一个 Pattern → 吞掉正交族，违反 POEA；
- 用 sharing / 批写 stakeholder 硬凑 L3-P → 授权爆炸、难审计（SRA §5）；
- 把 L3-C 再做成独立 Pattern → 与 master-detail 结构强度重复声明；
- 把 WSB 做成 OR grant Pattern → 与「只能收紧」矛盾。

需要一条纪律 RFC，明确升格边界与互斥 / 合取规则。

---

## 3. Corpus Evidence

| 证据 | 强度 | 用途 |
|------|------|------|
| [SRA](../../theory/SRA.md) §6–8；R1–R6 | observation → convergent（实现子集） | 问题结构与子形态命名 |
| SF-25 Controlled by Parent | strong（inventory） | L3-C = master-detail × 权限交互 |
| Salesforce 隐式父共享 / Teams / criteria sharing | convergent（平台同构） | L3-P / L2-E / L2-D 方向 |
| `packages/sra-laravel` L3-P / L3-C / WSB / L2-D golden | convergent（单实现） | 可执行证明；非正式第二完整产品实现 |

**不得声称语料完备。** 升格 `normative_status` 仍建议满足「≥2 独立完整实现」后再从 proposal-draft 推进。

---

## 4. Alternatives

### A. 分解升格（推荐）

| 能力 | 落点 |
|------|------|
| L3-P | 新 Pattern `permission-propagation` |
| L2-D | 扩展 `stakeholder` 参数 |
| L3-C | master-detail 交互 `controlled_by_parent` |
| WSB | 横切 / org-scope 写侧参数 |
| SRA 整体 | 不入库 |

| 优点 | 缺点 |
|------|------|
| 正交、可组合、与 RFC-0001 OR 代数对齐 | Pattern 数量 +1；需维护互斥规则 |
| 与 SRA「不新增平行境」一致 | L2-D 参数使 stakeholder 略重 |

### B. 单一 `sra` Pattern

六元组吞掉三境。**否决**：违反 POEA 正交性；BIR 无法细粒度选型。

### C. L3-C 也做独立 Pattern `controlled-by-parent`

| 优点 | 缺点 |
|------|------|
| 命名显式 | 与 master-detail 关系强度重复；易双声明冲突 |

**否决** 作为默认；保留为交互语义。

### D. WSB 作为独立权限 Pattern

| 优点 | 缺点 |
|------|------|
| 可见性高 | 收紧语义与单调 OR grant 叙事打架 |

**否决** 独立 Pattern；本 RFC 定为横切。

**推荐 A。**

---

## 5. Pattern vs Kernel

全部落在 Pattern 层或 Pattern 交互 / 横切约束：

- **不**引入 Kernel 新概念；
- **不**把 SRA 求值函数写进 Kernel；
- 组合代数仍属 RFC-0001；本 RFC 只增加 **grant 源种类** 与 **收紧横切** 的挂点纪律。

---

## 6. Proposed Normative Text

> 拟写入 [03-patterns.md](../../spec/03-patterns.md) 权限组合小节与各 Pattern Spec。**在本 RFC `accepted` 之前仍为 Unspecified / proposal-draft。**

### 6.1 Record-axis grant sources（扩展 RFC-0001）

记录级 `allowed(op,r,u)` 的 OR 集合 MAY 包含（在已声明时）：

```
ownership ∨ org-scope ∨ sharing ∨ stakeholder(L2-E∨L2-D) ∨ permission-propagation ∨ rbac-wide
```

新增上述 grant 源 MUST 服从 RFC-0001 单调性。

### 6.2 L3-P vs L3-C（MUST 互斥）

| 符号 | BIR 表达 | 语义 |
|------|----------|------|
| L3-P | 宿主声明 `permission-propagation` | 子实体**保留**授权面；grant 来自源岗位传导 |
| L3-C | master-detail 交互 `controlled_by_parent` | 子实体**无**独立授权面；check/list/subjects 归约到父 |

同一宿主 MUST NOT 同时启用两者；冲突 → `PAT-CONFLICT-001`。

### 6.3 L2-D（SHOULD）

`stakeholder` MAY 声明 `derived` / `org_edge_matrix`。推导 MUST NOT 被 Expand 物化为海量用户级任命边。禁止用加宽 `org-scope` 或批写 `sharing` 冒充 L2-D。

### 6.4 WSB — Write-Scope Binding（横切）

对 `create` / `update`：

```
effective(op,r,u,attrs?) ⇔
    State.allows(op, r)
    ∧  WSB.allows(op, r, attrs?)
    ∧  ( ∨ grants )
```

- WSB 约束拟写属性落在授权范围（与 org-scope **同源范围、不同挂点**）；
- WSB MUST **只能收紧**；MUST NOT 作为记录级 deny 剥夺他人已有的 read（保持单调 OR）；
- 声称「用 WSB 收紧别人的可见性」→ `PAT-PERM-001`。

BIR 形状（informative 候选，挂 `org-scope`）：

```yaml
org-scope:
  via: department_id
  write_scope:
    fields: [department_id]
    # 拟写值须 ∈ current_user 授权组织集
```

完整参数语法本 RFC 不锁死；纪律优先于语法。

### 6.5 SRA 不作为 Pattern（MUST）

BIR MUST NOT 使用 Pattern 名 `sra`。需求用本 RFC 所列 Pattern / 交互表达；Target MAY 用 SRA 代数实现求值。

### 6.6 Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `PAT-CONFLICT-001` | error | `permission-propagation` 与 `controlled_by_parent` 同宿主 |
| `PAT-PERM-001` | error | WSB 或其它构造违反单调性（RFC-0001） |
| `PAT-003` | error | 传导 `role` / 推导 `role` 在源或本字典不可解析 |

---

## 7. Spec Impact

| 文件 | 变更 |
|------|------|
| [spec/03-patterns.md](../../spec/03-patterns.md) | inventory 增加 `permission-propagation`；引用本 RFC |
| [docs/patterns/permission-propagation.md](../patterns/permission-propagation.md) | 新建 proposal-draft |
| [docs/patterns/stakeholder.md](../patterns/stakeholder.md) | L2-D 参数 |
| [docs/patterns/master-detail.md](../patterns/master-detail.md) | 交互指向本 RFC |
| [theory/SRA.md](../../theory/SRA.md) §6 | 候选 → Pattern Spec 草案 |
| [theory/POEA.md](../../theory/POEA.md) §3.3 | 权限族清单补充 |
| [RFC-0001](RFC-0001-permission-composition-algebra.md) | Open Questions 指向本 RFC |

**不修改 Kernel。**

---

## 8. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 1 | 无 |
| Level 2 | 本 RFC accept 后：互斥与 WSB 纪律 MUST；Expand 可执行性仍待各 Pattern 落地 |
| Level 3 | 继承 |

---

## 9. Migration

| 来源 | 策略 |
|------|------|
| 仅 crud / 既有 ownership·org-scope·sharing·rbac | 无变更 |
| 手写 Policy「父角色读子单」 | 改为 `permission-propagation` 声明 |
| 明细已暗示随父 | 在 master-detail 交互中声明 `controlled_by_parent`，勿再挂 propagation |
| 无 BIR 的 sra-laravel 配置 | 保持 Target 运行时；产品模型迁移时对齐 Pattern |

BIR 版本：引入本语义的规范版本建议与 RFC-0001 同列（MINOR）；旧 BIR 无相关 Pattern 则零修改。

---

## 10. Test Plan

| Case | expect |
|------|--------|
| Contract + propagation from Project.doc_admin → read | allow（L3-P） |
| OrderLine + controlled_by_parent，无独立 stakeholder | check 归约到 Order |
| 同宿主 propagation + controlled_by_parent | `PAT-CONFLICT-001` |
| 追加 propagation 后原 owner 仍可读 | 单调 OR |
| WSB：create 时 department ∉ 授权集 | deny（wsb）；他人既有 read 不变 |
| derived：dept_assistant 换人后新人自动获 doc_admin | 无需改 L2-E 边 |

Golden 对齐：`packages/sra-schema/golden/l3-propagation-parent.yaml`、`wsb-l2d-org-matrix.yaml`（informative，直至编译器接入）。

---

## 11. Open Questions

| ID | 问题 | 归属 |
|----|------|------|
| — | WSB 完整 BIR 参数语法 | org-scope / 后续短 RFC |
| — | 多跳 L3-P 深度 | permission-propagation unspecified |
| — | L2-D 是否拆独立 Pattern | 待语料；本 RFC 默认不拆 |
| X2 | Lookup vs Master-Detail 强度 | [RFC-0005](RFC-0005-relation-ownership-strength.md) `accepted`；L3-C 依赖其落地 |

---

## 12. Decision Request

请审查方确认：

1. **采纳 Alternative A**（分解升格 + L3-P/L3-C 互斥 + WSB 横切 + 禁止 `sra` Pattern）；
2. 本 RFC `draft → review`；accept 后将 §6 提升为相关 Spec / inventory 的规范性引用。

**推荐意见：** Accept A。与既有 stakeholder / sharing / RFC-0001 叙事一致，且与 SRA 增强纪律同构。
