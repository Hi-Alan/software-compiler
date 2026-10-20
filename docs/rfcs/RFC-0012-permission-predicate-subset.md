# RFC-0012: Permission Predicate Subset（权限谓词子集）

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-08-19 |
| **Closes** | 横切（非 appendix-b 单号；权限谓词方言统一） |
| **Amends** | [RFC-0001](RFC-0001-permission-composition-algebra.md) §6.1(4)（deny 静态检查形）；[RFC-0002](RFC-0002-permission-propagation-and-crosscuts.md)（谓词方言 Unspecified 收编） |
| **Spec impact** | [03-patterns.md](../../spec/03-patterns.md) §3.2.1–3.2.2；[04-expressions.md](../../spec/04-expressions.md)（子集文法）；org-scope / sharing / stakeholder / field-security Pattern 文档 |
| **Conformance** | Level 2 候选（org-scope / sharing，**均 Profile 外**）；Level 3（stakeholder derived / field-security when）；`draft` 不作为符合性依据 |
| **Reference case** | [examples/quote-to-cash](../../examples/quote-to-cash/README.md)；[docs/patterns 审查 2026-08-19](../审查-pattern提案-2026-08-19/主报告.md)（S2） |

---

## 1. Summary

定义 **`permission_predicate`**：用于授权求值的表达式 MUST 是全局 Expression 的**封闭形状子集**（正合取形状类，禁否定、禁函数、禁跨实体引用）。org-scope 长形 `roles[].predicate`、sharing `predicate`、stakeholder `derived[].predicate`、field-security 候选 `when` 统一收编至该子集；同时确立 **compileScope 契约**：每个记录级 grant 源 MUST 声明「可编译为集合化查询」的能力，conformance golden MUST 声明求值口径。

---

## 2. Motivation

当前三处权限谓词是自由 `expression`，方言未定义、静态检查未定义：

1. **org-scope** 长形 `roles[].predicate`（例 `"sales_org in current_user.managed_orgs"`）；
2. **sharing** `predicate`（必选，例 `"shared_with contains current_user"`）；
3. **stakeholder** `derived[].predicate`（L2-D 推导，含 `current_user.org AND type in [...]` 类表达式）。

三处同病，后果三连：

- **静态校验失守**：编译器无法验证谓词只引用宿主可解析字段与封闭的 `current_user` 属性集（`PAT-003` 无处可报）；
- **集合化编译失守**：list 端授权求值必须编译为查询改写（WHERE 析取）；方言开放则每个 Target 都要实现完整表达式求值器，「check 过但列表页全表扫后内存过滤」的 Target 会无声通过 conformance；
- **单调性旁路**：RFC-0001 §6.1(4) 只查语法形 deny，`predicate: "not (owner == current_user)"` 之类的负向谓词会**静默通过**，实质构成记录级 deny，违反 PAT-PERM-001 单调性纪律。

Salesforce 为同类问题付出了直接先例的代价：criteria-based sharing 刻意禁用 lookup / 公式字段，目的是保证共享表可增量重算（SF-22）——**平台为可求值性主动收窄谓词语言**。ServiceNow 的反面教训是 before-query script（SN-21）：方言开放（脚本）导致声明性弱、不可分析。

---

## 3. Corpus Evidence

| 样本 | 语料 | 强度 | 简述 |
|------|------|------|------|
| 单一受限谓词语言全栈复用 | OD-41 / SF-11 / SN-11 / WD-11 | strong（四系统收敛，定论级） | 权限、过滤、条件、可见性共用一门**受限**语言 |
| 权限谓词刻意更窄于一般计算 | SF-22 | strong | criteria sharing 禁 lookup/公式字段，换取增量重算可行 |
| 开放方言（脚本）的反面教训 | SN-21 | strong | before-query script 可表达任意逻辑 → 声明性弱、不可静态分析 |
| 组受派 / 队列属主（`current_user ∈ field` 形状的需求来源） | SN-32 / SF-06 | strong | `contains`/成员检查是权限谓词的一等形状 |

证据强度：**strong → 定论级需求「权限谓词必须是 Expression 的封闭子集」**；子集的具体形状类是本 RFC 的选型裁决。

**不得声称语料完备。** 本 RFC 以 CRM/ERP 记录级授权为第一适用域；时态授权（G14）、跨实体存在量词（sharing criteria 物化）另议。

---

## 4. Alternatives

### A. 封闭形状类子集 + 全族统一（采纳）

```
permission_predicate ::= 合取（∧）of:
    field == user_attr                 # 相等匹配
  | field in user_attr_set             # 维度 ∈ 用户属性集（org-scope 主形态）
  | user_attr in field                 # 用户 ∈ 集合列（sharing shared_with 主形态）
  | scope_enum                         # 封闭枚举（org-scope 五档数据范围）
```

- 禁：`¬`（否定）、任意函数调用、跨实体路径、聚合、时间函数；
- `field` ⊆ 宿主实体可解析字段；`user_attr` ⊆ 封闭属性集（§6.2）。

| 优点 | 缺点 |
|------|------|
| 静态可判定（引用集、形状全可机械检查） | 表达力上限低，复杂条件必须下沉 Escape |
| 恒可编译为查询改写（合取可分配进 WHERE 析取） | 否定语义（"排除某部门"）不可直接表达 |
| 负向谓词在文法层不存在 → 单调性旁路被结构性关闭 | — |

### B. 各 Pattern 自定方言

每个 pattern 在自己的文档里定义谓词参数的文法与检查。

| 优点 | 缺点 |
|------|------|
| 无需横切规范 | 复刻 SN-21 教训 ×N：每个 Target 对每种方言各实现一个求值器；方言间互操作（org-scope ∧ sharing）无定义 |
| — | 与 OD-41「单一受限语言」四系统定论相悖 |

### C. 完整 Expression 直接用于权限

谓词仍是 `expression` 类型，靠「实现者自律 + 运行时测试」保证可求值。

| 优点 | 缺点 |
|------|------|
| 零收窄成本，表达力最大 | 负向谓词旁路 PAT-PERM-001（§2）；集合化编译无保证；SF-22 证明平台级先例都要收窄 |

**否决 B、C**；采纳 A。

---

## 5. Pattern vs Kernel / Expression 分层

`permission_predicate` **不是新 Pattern**，而是 Expression 层的**门控子集**：

| 问题 | 归属 |
|------|------|
| 一般计算 / 校验 / 守卫表达式 | Expression 层（全局文法，OD-41 单一语言原则不变） |
| **用于授权求值**的表达式 | 本 RFC 子集（文法 ⊆ Expression，静态检查更严） |
| grant 的产生、合并（单调 OR） | RFC-0001 代数（不变） |
| 求值执行、组成员解析 | Target / 运行时（不变） |

**为什么进规范而不是 pattern 文档：** 子集被 ≥4 个 pattern 共同消费；若分别定义则出现 ≥4 套方言与 ≥4 套 Target 求值义务。单一子集是「无法由单一 Pattern 私有表达而不泄漏到其他层」的横切契约——与 RFC-0005 强度位进 Kernel 的论证同构。

**Escape 影响：** 超出子集的授权需求（否定条件、跨实体谓词、脚本）走 Declared Function / Target 扩展，**不**通过放宽子集文法解决（对齐 SF-22 教训）。lifecycle 守卫、通知条件等**非授权求值**场景继续使用完整 Expression——本 RFC 只约束权限面。

---

## 6. Normative Text

> 以下文本拟写入 [04-expressions.md](../../spec/04-expressions.md)（子集文法）与 [03-patterns.md](../../spec/03-patterns.md) §3.2（权限代数引用）。本 RFC 状态为 `draft`；accepted 后下列条款对引用 Level 为规范性要求。

### 6.0 Abstract Semantics（MUST）

```
permission_predicate ::= conjunct ( "∧" conjunct )*

conjunct ::=
    field_ref  "=="  user_attr_ref
  | field_ref  "in"  user_attr_ref        # user_attr 为集合
  | user_attr_ref "in" field_ref          # field 为集合/多值列
  | scope_enum                           # 封闭枚举，如 org-scope 五档
```

**禁用（MUST NOT）**：否定（`not` / `¬` / `!=`）、任意**未登记**函数调用、聚合、跨实体路径（field_ref 不得越出宿主实体）、字面量与字段间的任意比较（仅 field × user_attr 两侧）。

> **草案修订方向（R16，informative）：** 参考实现已投产的 org-scope 形状（含角色合取、`managed_orgs`、`explicit_list` 等）在本 RFC 升 `accepted` 前 MUST 被收编进 §6.0/§6.2 的**封闭扩展**，而不是要求先删代码再对齐草案。`user_has_role(role)` 类检查 SHOULD 规范化为合取形态（`current_user.roles` 与闭集 role 名）。

**语义**：谓词求值为真 ⇔ 该 grant 参与记录级 OR（并入 RFC-0001 单调代数）。子集内**不存在**可表达「剥夺他人已有授权」的形状——单调性由文法结构保证，而非运行时检查。

### 6.1 适用面（MUST）

| 消费点 | 现状 | 本 RFC 后 |
|--------|------|-----------|
| org-scope `roles[].predicate` | 自由 expression | MUST ⊆ permission_predicate |
| sharing `predicate` | 自由 expression | MUST ⊆ permission_predicate |
| stakeholder `derived[].predicate` | 自由 expression（Unspecified） | MUST ⊆ permission_predicate |
| field-security `when`（候选） | 未定 | 若引入，MUST ⊆ permission_predicate，且只能收紧本字段可见性（AND 进字段谓词），MUST NOT 当记录过滤器（PAT-PERM-003） |
| assignment `rules[].when`（候选）、通知条件 | 未定 | 非授权求值场景**不强制**子集；但建议复用以收敛方言 |
| lifecycle 守卫（未来 RFC） | 未定 | 非授权求值，用完整 Expression；复用全局词表，禁流程专用方言 |

违反子集形状 → `PAT-002`（参数形状非法）。

### 6.2 `current_user` 属性封闭集与 Target 契约（MUST）

`user_attr_ref` 限于封闭属性集，初始集：

```
current_user.id
current_user.org                    # 主属部门
current_user.orgs                   # 所属部门集合
current_user.managed_orgs           # 管辖组织集合（org-scope A 形态）
current_user.roles                  # 持有角色集合
```

- 扩展属性 MUST 经规范版本演进添加（MINOR），MUST NOT 由 BIR 私有命名；
- `managed_orgs` 等上下文属性由 Target 提供——Target registry / preflight MUST 声明提供该属性，否则宿主引用它的 pattern 实例编译失败（报 `PAT-003`，而非运行时缺属性）；
- 属性的**求值**（管辖集闭包、组成员解析）属运行时；BIR 只引用名字。

**draft 边界：** 本 RFC 状态为 `draft`。扩展属性须经 **Profile 演进**
（[level-2-profile.md](../../spec/level-2-profile.md)）生效，**不得以本 draft 自立 MUST**；
现行 Profile 的 `current_user` 封闭集仍为 `{id, roles}`（L2-AUTH-001）。

### 6.3 compileScope 契约（MUST）

1. 每个记录级 grant 源（org-scope / sharing / stakeholder L2-D / ownership / propagation）在 CapIR 上 MUST 携带 `compile_scope: query` 能力声明——意为「该 grant 可编译为集合化查询的 WHERE 析取项」；
2. Target MUST NOT 以「逐行 check 后内存过滤」实现授权 list——conformance 侧以行为口径断言（同一用户同一数据集，list 结果与 check 逐一一致且查询计划含谓词下推）；
3. conformance golden 涉及多 grant 源的 MUST 声明求值口径（live / 物化），不同口径的 Target 各自登记，不可混跑同一 golden。

### 6.4 Diagnostics（MUST）

| Code | Severity | Condition（可判定） |
|------|----------|---------------------|
| `PAT-002` | error | 谓词形状超出 permission_predicate（含否定、函数、跨实体路径、非封闭 user_attr） |
| `PAT-003` | error | `field_ref` 在宿主不可解析；或 `user_attr` 不在封闭集 / Target 未声明提供 |
| `PAT-PERM-001` | error | 其他构造性单调性违反（子集内文法已排除负向谓词；此码保留给 WSB 类违反） |
| `PAT-PERM-003` | error | field-security `when` 被用作记录过滤器（破坏字段轴/记录轴正交） |

---

## 7. Spec Impact

| 文档 | accept 动作 |
|------|-------------|
| [04-expressions.md](../../spec/04-expressions.md) | 新增 `permission_predicate` 子集文法节 |
| [03-patterns.md](../../spec/03-patterns.md) §3.2 | 权限代数条目引用子集；「谓词方言 Unspecified」相关表述收编 |
| [docs/patterns/org-scope.md](../patterns/org-scope.md) | 长形 predicate 绑定子集；五档 scope 枚举（informative 候选，另由 org-scope 修订落地） |
| [docs/patterns/sharing.md](../patterns/sharing.md) | predicate 绑定子集；Unspecified「表达式方言」条目关闭 |
| [docs/patterns/stakeholder.md](../patterns/stakeholder.md) | `derived.predicate` 绑定子集；L2-D 求值集合化前提成立 |
| [docs/patterns/field-security.md](../patterns/field-security.md) | `when` 候选若引入，绑定子集 + 收紧-only 纪律 |
| RFC-0001 §6.1(4) | deny 静态检查升级：文法层排除 + 保留 PAT-PERM-001 兜底 |
| schemas | `permission_predicate` 形状校验（implemented 波次） |

---

## 8. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 2 | org-scope / sharing 谓词 MUST 过子集校验；golden 增加 negative case（负向谓词、跨实体路径） |
| Level 3 | stakeholder `derived` / field-security `when` 同口径；compileScope 行为口径断言 |

---

## 9. Migration

| 来源 | 策略 |
|------|------|
| Q2C org-scope 长形 `"sales_org in current_user.managed_orgs"` | 符合子集（field in user_attr_set）→ **零修改** |
| sharing `"shared_with contains current_user"` | `contains` 归一为子集形状 `current_user.id in shared_with` → 示例改写，语义不变 |
| stakeholder derived 现例 `current_user.org AND type in [...]` | 拆解：`current_user.org` 侧需改写为 field × user_attr 形状或改用 scope 枚举；属 proposal 文档修订，非破坏性 |
| 无谓词的 L1/L2 BIR | 零影响 |

BIR `version`：MINOR bump（收紧校验 + 归一化别名，无破坏性 Pass）。

---

## 10. Test Plan

### 10.1 Negative tests

| Case | expect diagnostic |
|------|-------------------|
| `predicate: "not (owner == current_user)"` | `PAT-002`（否定形状） |
| `predicate: "amount > current_user.limit"`（字段×字段/任意比较） | `PAT-002` |
| `predicate: "project.owner == current_user"`（跨实体路径） | `PAT-002` |
| `predicate: "region in current_user.zones"`（zooes 非封闭属性） | `PAT-003` |
| field-security `when` 同时出现在字段谓词与记录 grant | `PAT-PERM-003` |

### 10.2 Golden

| 断言 | expect |
|------|--------|
| org-scope 长形谓词归一化形状 | `sales_org in current_user.managed_orgs` 原样 |
| sharing 谓词归一化 | `current_user.id in shared_with` |
| grant 源 compile_scope 标注 | `query` |

---

## 11. Open Questions（out of scope）

| ID | 问题 | 归属 |
|----|------|------|
| — | 子集 EBNF 精确文法与 Expression 层语法树复用方式 | implemented 波次 |
| — | `current_user` 封闭属性集的完整清单与时态属性（G14） | Expression / 时态 RFC |
| — | sharing criteria-based 规则物化（规则引擎产 share 行） | sharing 扩展子形态 / 独立 RFC |
| — | org-scope 五档 scope 枚举的参数化落地 | org-scope Pattern 修订 |
| — | 谓词在「写侧」（WSB）的复用边界 | RFC-0002 家族 |

---

## 12. Decision Record

**提议裁决（2026-08-19，draft 待接受）：**

1. **Accept Alternative A**：`permission_predicate` 封闭形状类（等值 / `field in user_attr_set` / `user_attr in field` / scope 枚举的合取；禁否定、函数、跨实体、聚合），四个权限消费点统一收编；
2. **Reject B**（各 pattern 自定方言）与 **C**（完整 Expression 直用于权限）；
3. 确立 compileScope 契约与 conformance 求值口径声明义务；
4. 诊断：子集形状违反 → `PAT-002`；引用不可解析 / 属性未声明 → `PAT-003`；文法层结构性排除负向谓词，PAT-PERM-001 保留兜底。

**理由：** OD-41/SF-11/SN-11/WD-11 四系统收敛「单一受限谓词语言」；SF-22 证明权限面必须比一般计算更窄；SN-21 是方言开放的反面定论。子集使三个 pattern 的可实现性问题（静态校验、集合化编译、单调性旁路）一次闭合。
