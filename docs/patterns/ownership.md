# Ownership Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-19
> **Authority:** yes（`ownership` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `specified-core`；Level 2 使用外部 `principal` 字段，不生成 User 认证实体
> Registry entry: [`patterns/registry/ownership.yaml`](../../patterns/registry/ownership.yaml)  
> Scope: Business Pattern / access / proposed Level 2

## 应用场景

`ownership` 表达「记录有一个属主槽位，属主对记录享有一组默认记录级权限」。典型说法是「销售只看自己的客户 / 报价」（OD-31、EN-33），属主字段常名 `owner` / `user_id`（SF-06、Quote-to-Cash（[Q2C](../abbreviations.md#q2c)））。

它适合以下场景：

- 业务对象需要明确负责人；
- 记录级可见/可写的底线是「我是属主」；
- 再与 `org-scope`、[`sharing`](sharing.md) 等按 RFC-0001 单调 OR 叠加放开。

它不适合：

- 同实例多个具名岗位（项目经理 / 财务 / 资料员）——[`stakeholder`](stakeholder.md)（实现可选 SRA L2），不是单槽 `owner`；
- 一任务上多部门分饰设计 / 执行 / 检验——同样是 [`stakeholder`](stakeholder.md)（`subject_types` 可含 `org`）；划界见 [`org-scope` 非示例](org-scope.md#非示例一任务多部门职责设计--执行--检验)；
- 沿组织树的部门可见——那是 `org-scope`；
- 单条例外授权——那是 [`sharing`](sharing.md)（G10）；
- 全局角色 × 动作矩阵——那是 [`rbac`](rbac.md)；
- 派单/转交流程本身——那是 [`assignment`](assignment.md)（可改 owner，但不由 ownership 定义 UI）。

**BIR vs 个性化：** 属主**槽**（哪个字段）是 BIR 不变结构；谁被任命为 owner 是**运行时数据**，不进产品模型终态表。见 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。

## 业务需求

一个可移植的属主模式至少需要确定：

- 哪个 Entity 声明 ownership；
- 属主落在哪个 `principal` 字段（建模者命名）；
- 主体 ID 与角色如何由 Target 的 `CurrentSubject` 适配器提供；
- 属主匹配时授予哪些动作；
- 字段是否必须非空（是否采用 SF「每条必有 Owner」公理）；
- 与其它记录级 Pattern 如何 OR 组合。

## 解决方案

Pattern 声明挂在业务 Entity 上。Quote-to-Cash 蓝本：

```yaml
- name: Quote
  fields:
    - { name: owner, type: principal, label: 负责人 }
  patterns:
    - name: crud
    - name: ownership
      params:
        field: owner
```

属主字段名与是否必填由**建模者显式选择**；规范不规定「业务上谁必须当 owner」。

Expand 产生权限级 Capability IR 候选：

- 确保 `field` 为 `principal`；身份账号、登录与主体存储不由 BIR 生成；
- 注入记录级 grant：`field == current_user.id`，默认动作 `[read, update, delete]`；
- 组合代数标注为 **monotone relaxation**（RFC-0001）：本 grant 只放开、不收紧其它源。

**Create 默认属主注入：** Expand MUST 声明「create 时 `field` 默认值 = `current_subject`」（SF-06 公理运行面；Odoo `user_id` 默认当前用户）。该默认值由 crud Expansion 的 create 动作面消费——ownership 产生归属声明，crud 负责注入默认值赋值语义。若建模者显式指定属主（「代建」场景：助理替销售建单，create 时 owner ≠ creator），默认值被覆盖；此情形下 `created_by ≠ owner` 由审计记录，不影响 ownership grant 谓词。

**组属主谓词形状（`target: Group`）：** 当 `target` 为 `Group` 时，grant 谓词为 `current_user ∈ group_members(field)`——当前用户是属主组的成员即匹配。编译器需为组引入 principal 多态类型（`User | Group`），IR 上字段类型预留；组成员解析属运行时。

**转交语义：** 当 `field` 值变更（assignment / 手动转交）时：(a) 旧属主即时不保有任何来自本 ownership 源的 grant（除非另有授权源）；(b) sharing 行是否清理属 Target 策略（SF 转交时手工共享按规则保留/清除）；(c) 审计事件由 audit-log pattern 消费，ownership 不额外定义审计动作。

不生成 CRUD 页面；不定义转交向导；不替代 `rbac` 对象级动作检查。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `field` | Field name | **是** | — | 属主 reference 字段；省略报 `PAT-002`（便捷默认名 `owner` 仅当字段已存在且唯一时可解析，见 registry） |
| `actions` | action[] | 否 | `[read, update, delete]` | 属主匹配时授予的动作 |
| `required_owner` | boolean | 否 | `true` | 属主字段 MUST 非空（SF-06 公理：每条记录必有 Owner）。`true` 时字段展开带 `required` 属性；`false` 时空属主不授予 ownership 源，其它源仍可 OR |
| `target` | reference_target | 否 | `User` | 属主字段 reference 目标类型；升核心以支持 `User \| Group`（SF-06 Queue、SN-32 组受派、Dynamics 365 User-or-Team）。谓词形状随 target 二分支：`field == current_user.id`（User）或 `current_user ∈ field`（Group，组成员归属检查） |

`field` 已存在但不是 `principal` 类型时报 `PAT-003`。

## 与 SRA 的关系

[`theory/SRA.md`](../../theory/SRA.md) §6 已定性：

> `ownership` = SRA **L2 的退化特例**（唯一角色 = owner）

完整形态由 [`stakeholder`](stakeholder.md) 在 BIR 声明（岗位字典 + 任命边）；[SRA](../../theory/SRA.md) L2 是**候选实现**。本 Pattern 把它压成**单槽位** reference，grant 谓词为 `field == current_user.id`。

| | `ownership`（本 Pattern） | [`stakeholder`](stakeholder.md) / SRA L2 |
|---|---|---|
| 岗位 | 隐式唯一：`owner` | 可配置多 `role_code` |
| 存储 | 宿主上一列 reference | `(entity_id, role_code, subject)` |
| 传导 | 无（L3 另议） | 可声明沿关联传导 |
| 组合 | RFC-0001 的一个 grant 源 | 同左，仍服从单调 OR |

**易混句：**

| 说法 | 判定 |
|---|---|
| ownership 语义更窄、更精准 | **对**——Pattern 职责 |
| SRA 是「完成 ownership 的具体实现」 | **不精确**——SRA 是更大求值标尺；ownership 只是 L2 退化源之一 |
| Target 可用 SRA 管道承载 ownership grant | **对**——作为 `GrantSource` 与其它源 OR |
| 实现 ownership 必须上完整 SRA | **错**——单谓词即可；SRA 引擎可选 |
| 多具名岗位只需「实现用 SRA」、BIR 不写 Pattern | **错**——BIR 须挂 [`stakeholder`](stakeholder.md) |

分层记法：

```text
Pattern 语义（精准）:  ownership  →  field + grant predicate
                     stakeholder →  roles + appointment edges (+ optional grants)
求值标尺（更宽）:    SRA L1×L2×L3 + RFC-0001 OR
Target 实现（可选）:  sra-laravel | Odoo ir.rule | 手写 Policy | Teams | …
```

**特例 ≠ 可删除**：[`stakeholder`](stakeholder.md) 已有 proposal-draft；ownership 仍是权限族一等公民（单槽场景不必升完整岗位表）。
## 模式总结

### POEA 六元组

| 要素 | `ownership` 候选定义 |
|---|---|
| Name | `ownership` |
| Intent | 为宿主提供单槽属主字段及「属主=当前用户」的记录级 grant |
| Params | **必选** field；可选 target / actions / required_owner |
| Requires | 宿主 Entity；field 可解析为合法 reference |
| Expansion | 确保属主字段；注入记录级 grant（单调 OR）；声明 create 默认属主 = current_subject |
| Invariants | 谓词形状稳定（User 等值 / Group 成员归属二分支）；不否认 crud 动作存在；不收紧其它 grant 源 |

### 与 `org-scope` / [`sharing`](sharing.md) / `rbac`

```text
allowed(op, r, u) ⇔ ∨ { ownership?, org-scope?, sharing?, rbac-grant?, … }
```

- **org-scope**：部门/维度可见；与 ownership **OR**（经理看本部门 ∪ 我看自己的）。
- **[`sharing`](sharing.md)**：实例例外授权；**OR** 放开。
- **rbac**：对象/动作轴；有 `read` 能力通常仍须过记录级谓词（Target 策略须声明）。
- **[`assignment`](assignment.md)**：可改变 `owner` 或独立受派槽；改槽值，ownership 解释 grant（见 assignment Spec）。
- **approval 路由**：候选人集 ≠ ownership grant；正交（须再与 rbac 合取）。

## 扩展候选（语料方案）

| 题 | 证据 | 候选 |
|---|---|---|
| Kernel 内建 vs Pattern | SF-06 | 本版保持 **Pattern**；X3 裁决另案 |
| 外部身份 / portal | OD-35、MD-30 | `identity: internal \| external` |
| 认领 | SA-26 | 动作候选 `claim`；不升格独立 Pattern |

## 尚未确定的语义

- ownership 是否升格 Kernel 公理（X3）；
- 与 [`assignment`](assignment.md) 转交的标准动作名与审计（assign/reassign；claim 仍为扩展）；
- 转交时 sharing 行处置策略（SF 按规则保留/清除；属 Target 策略，但 conformance golden 须声明口径）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 属主**槽**（字段）与默认 grant 动作；任命人 ∈ 运行时 |
| 核心 params | `field`；可选 `target`（User\|Group）、grant 动作集、`required_owner`（默认 true） |
| proposed / unspecified | Kernel 升格（X3）；转交时 sharing 行处置 |
| Requires | 宿主 Entity；字段为合法 reference |
| Expansion | 注入 owner 字段语义 + 记录级 grant（monotone OR）+ create 默认属主 = current_subject |
| Invariants | 单槽语义；不冒充 stakeholder 多岗；谓词二分支（User 等值 / Group 成员） |
| Composition | 与 org-scope/sharing **OR**；≠ assignment / stakeholder |
| render_touches | `fields: [owner_reference]`；`grants: [record_level]`；`grant_compose: [monotone_or]` |

**写 schema 候选枚举：** grant 动作 ⊆ 宿主动作表；`target` 默认 `User`；`required_owner` 默认 `true`。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| SRA 对照 | [`theory/SRA.md`](../../theory/SRA.md) §6 |
| 组合代数 | [`docs/rfcs/RFC-0001-permission-composition-algebra.md`](../rfcs/RFC-0001-permission-composition-algebra.md) |
| 记录规则 | OD-31、EN-33 |
| 必有 Owner 公理争议 | SF-06 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) |
| Conformance | [`conformance/level-2/quote-to-cash/manifest.yaml`](../../conformance/level-2/quote-to-cash/manifest.yaml) `pattern.ownership` |
| 早期示例 | [`docs/extension-mechanism.md`](../extension-mechanism.md) §9.1 |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
