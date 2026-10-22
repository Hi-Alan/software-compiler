# Sharing Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-19
> **Authority:** yes（`sharing` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: 语义由 [RFC-0009](../rfcs/RFC-0009-instance-sharing-permission.md)（`accepted`）规定；**未纳入 0.2.0-rc.1 Level 2 Core Profile**（[`spec/03-patterns.md` §3.3](../../spec/03-patterns.md)、level-2-profile L2-SCOPE-001）；registry 草案仍 `proposal-draft` 
> Registry entry: [`patterns/registry/sharing.yaml`](../../patterns/registry/sharing.yaml)  
> Scope: Business Pattern / access / proposed Level 2（G10）

## 应用场景

`sharing` 表达「经分享表对**单条记录**给出扁平例外 grant（无具名岗位）」。典型说法是「销售助理可查看分享给自己的报价/订单」（PD-32、SF-23、Quote-to-Cash 规则 13），常落在 Manual Share / RecordShare 一类中间实体上。

它适合以下场景：

- 在 ownership / org-scope 之外，临时把**某一条**记录放开给指定用户（或组）；
- 与 [`ownership`](ownership.md)、[`org-scope`](org-scope.md)、rbac 宽范围 grant 按 [RFC-0001](../rfcs/RFC-0001-permission-composition-algebra.md) **单调 OR** 叠加；
- 分享行由业务操作写入，不进产品模型终态表。

它不适合：

- 本部门 / 组织切片的整批可见——那是 [`org-scope`](org-scope.md)；
- 单槽属主——那是 [`ownership`](ownership.md)；
- 同实例多具名岗位（设计/执行/检验）——[`stakeholder`](stakeholder.md)（见 [org-scope 非示例](org-scope.md#非示例一任务多部门职责设计--执行--检验)）；
- 对象级角色×动作——那是 [`rbac`](rbac.md)；
- 字段级隐藏——那是 [`field-security`](field-security.md)；
- 「谁被分享」的具体用户名单——那是**运行时数据**，不是 Pattern 参数。

**易混句：** Pattern 只声明「从哪张表、用什么谓词放出 grant」；分享行本身 = 运行时数据。

## BIR 包络 vs 运行时（§1.5）

| 进 BIR（不变） | 运行时（个性化） |
|----------------|------------------|
| `via` 分享实体、谓词形状、`record_types`、默认 `actions` | `RecordShare` 行：谁分享给谁、哪条 `record_id` |
| 多态字段名约定（`record_id` / `record_type`） | 分享的创建/撤销 |

「谁能创建分享」走 [`rbac`](rbac.md)（及对象/记录轴），不另拆 sharing 语法。见 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。

## 业务需求

一个可移植的实例分享模式至少需要确定：

- 哪个业务 Entity 声明 sharing；
- 分享行落在哪个实体（`via`）；
- 如何把分享行关联回宿主实例（id / 可选 type）；
- 当前用户如何匹配「被分享方」（`predicate`）；
- 匹配时授予哪些动作（默认只读）；
- 与其它记录级 Pattern 如何 OR 组合。

## 解决方案

Pattern 声明挂在业务 Entity 上；分享表为独立实体。Quote-to-Cash 蓝本：

```yaml
- name: Quote
  patterns:
    - name: ownership
      params: { field: owner }
    - name: org-scope
      params:
        roles:
          - role: sales_manager
            predicate: "sales_org in current_user.managed_orgs"
    - name: sharing
      params:
        via: RecordShare
        record_types: [Quote]
        predicate: "current_user.id in shared_with"
        # actions 默认 [read]

- name: RecordShare
  label: 记录分享
  fields:
    - name: record_type
      type: enum
      values: [Quote, SalesOrder]
      required: true
    - { name: record_id, type: integer, required: true }
    - { name: shared_with, type: reference, target: User, required: true }
    - { name: shared_by, type: reference, target: User }
  patterns: [crud, audit-log]
```

Expand 产生权限级 Capability IR 候选：

- 校验 `via` 实体存在；解析 `record_id_field` / `record_type_field`；
- 注入记录级 grant：存在 `via` 行满足「指向本宿主实例」∧ `predicate`；
- 默认动作 `[read]`；标注 **monotone relaxation**（RFC-0001）。

**分享行产生方式（owner-based vs criteria-based）：** [RFC-0009](../rfcs/RFC-0009-instance-sharing-permission.md) §6.1 说「两型由 predicate 形状表达」——此处须澄清：SF-22 的 owner-based / criteria-based 区分的是**分享行如何被产生**（规则引擎按记录字段值 / 属主角色批量物化 share 行），而非如何匹配已有行。当前参数面只有 `via` + `predicate`，覆盖的是「manual / Apex-managed sharing」半边（逐行写入）；「凡 region=EMEA 的报价自动共享给 EMEA 组」这类 criteria-based 规则需展开一个**规则物化引擎**（SF 为此付出异步重算、上限 100 条 sharing rule、criteria 不能用 lookup/公式字段等沉重代价——SF-22）。**criteria-based 规则明确为扩展子形态**（或并入未来的 sharing-rule pattern），不在本 Pattern 核心参数面表达。

**`subject` 多态（被分享方）：** 当前 `shared_with → User` 只覆盖个人行。SF manual share 的主目标是 public group / queue；Dynamics 365 是 Team。`subject` 多态（`User | Group`）升为 proposed 核心参数——谓词含组成员归属检查 `current_user ∈ group_members(shared_with)`，与 ownership 的 `target` 多态对称。

**行级 access level：** 同一张分享表里有的行只读、有的行可编辑（SF manual share 的 Read/Edit 两档；team member access level 同型）。当前 `actions` 是 pattern 实例级常量，只能靠挂两个实例硬凑。`access_level_field` 升为 proposed 核心参数——指定 `via` 实体上一个 enum 字段（如 `access_level: read|edit`），Expand 按该字段值决定 grant 动作集。

**不**注入对象级 rbac；**不**替代 ownership 槽；**不**生成分享 UI（Target）；**不**把具体被分享用户写进 BIR。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `via` | Entity name | **是** | — | 分享实体；须存在于模型 |
| `predicate` | permission_predicate | **是** | — | 匹配「当前主体是被分享方」；MUST ⊆ `permission_predicate` 子集（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md)：正合取、禁否定、禁跨实体；`current_user` 属性限于封闭集）；省略 → `PAT-002`；形状违反 → `PAT-002`；引用不可解析 → `PAT-003` |
| `record_types` | entity name[] | 否 | `[host]` | 多态分享表时限定本宿主类型 |
| `actions` | action[] | 否 | `[read]` | 匹配时授予的动作（当 `access_level_field` 缺省时为常量） |
| `record_id_field` | Field name | 否 | `record_id` | 分享表上指向宿主实例的字段 |
| `record_type_field` | Field name | 否 | `record_type` | 多态类型字段 |
| `subject` | reference_target | 否（proposed） | `User` | 被分享方 reference 目标类型；支持 `User \| Group`。Group 时谓词含组成员归属检查 |
| `access_level_field` | Field name | 否（proposed） | — | `via` 实体上的 enum 字段（如 `access_level: read\|edit`）；存在时 grant 动作集按该字段值逐行决定，覆盖 `actions` 常量 |

`via` 不存在 → `PAT-003`。`record_id_field`（及使用多态时的 type 字段）在 `via` 上不存在 → `PAT-003`。

本版以 Quote-to-Cash（[Q2C](../abbreviations.md#q2c)）显式 `predicate` 为准；短形便捷默认（若有）属扩展，不在本草案锁定。

**compileScope 契约（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md) §6.3）：** 本 Pattern 作为记录级 grant 源，CapIR 上 MUST 携带 `compile_scope: query` 能力声明；Target MUST NOT 以「逐行 check 后内存过滤」实现授权 list。

## 与 SRA 的关系

[`theory/SRA.md`](../../theory/SRA.md) §6：

> `sharing` / G10 = L2/L3 的**扁平授权**特例（无具名岗位，只有 grant）

无 `role_code`；有岗位语义时不要用多行 sharing 硬凑。

```text
记录轴:  ownership ∨ org-scope ∨ sharing ∨ rbac-wide-grant?
字段轴:  field-security（分享放开整行后仍可挡字段）
```

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| SF Manual Share / Sharing 表 | SF-23 | 实例行 + 用户/组；与规则 OR 放开 |
| Pipedrive 可见性 / 分享 | PD-32 | 助理等例外可见 |
| SRA | theory | 扁平 grant，非具名岗位 |
| sra-laravel | — | 无独立 SharingGrantSource 亦可接入 OR 管道；本版 informative |

## 模式总结

### POEA 六元组

| 要素 | `sharing` 候选定义 |
|---|---|
| Name | `sharing` |
| Intent | 经分享表为宿主提供实例级扁平例外 grant |
| Params | **必选** `via`、`predicate`；可选 `record_types` / `actions` / `subject`（proposed）/ `access_level_field`（proposed）/ 字段名 |
| Requires | 宿主 Entity；`via` 实体及关联字段可解析；`predicate` ⊆ permission_predicate |
| Expansion | 注入「存在匹配分享行」记录 grant；monotone OR；行级 access_level 按字段值决定 |
| Invariants | 只放开不收紧；无岗位码；不把分享成员写进 BIR；不替代 ownership/org-scope；宿主删除 MUST 级联/禁止择一 |

### 与其它 Pattern

- **ownership / org-scope / rbac-wide：** 同记录轴 **OR**（RFC-0001）。
- **field-security：** 行允许之后仍受 FLS。
- **rbac：** 对象动作（含「能否创建分享」）；sharing 只贡献记录谓词。

## 扩展候选

| 题 | 证据 | 候选 |
|---|---|---|
| 短形默认谓词 | — | `via` only → 约定 `shared_with == current_user` |
| 失效 / 时效 | — | `expires_at` 进入谓词 |
| criteria-based 共享规则 | SF-22 | 规则物化引擎（独立扩展子形态或 sharing-rule pattern）；异步重算、上限 100 条、criteria 禁用 lookup/公式字段 |

## 非示例

### 1. 用 sharing 冒充部门可见

```yaml
# 错误：为本部门每人写一条分享，代替 org-scope
sharing:
  via: RecordShare
  predicate: "current_user.id in shared_with"
# 运行时批量插入「部门全员 × 全部单据」
```

**正确方向：** [`org-scope`](org-scope.md) 用 `via ∈ managed_orgs`。

### 2. 用多行 sharing 冒充岗位

```yaml
# 错误：设计人 / 执行人 / 检验人各一行 sharing，假装 L2 岗位
```

**正确方向：** BIR 声明 [`stakeholder`](stakeholder.md)；实现可用 SRA L2 边或其他；见 org-scope 非示例。

### 3. 把被分享用户写进 BIR

```yaml
# 错误：产品模型里写死用户
sharing:
  via: RecordShare
  seed_users: [user_42, user_99]
```

**正确方向：** 运行时写入 `RecordShare.shared_with`；BIR 只保留 `via` + `predicate`。

## 尚未确定的语义

- 「谁能创建分享行」的跨实体检查缺口：SF 中「只有 owner 或 Modify All 者能分享」是**记录级**约束（检查 `RecordShare.record_id → 宿主.owner == current_user`），这是跨实体谓词，当前四个 pattern 都表达不了。RecordShare 宿主本身若不挂记录级 pattern 还会触发 PAT-PERM-002。建议在 Composition 里显式写「sharing 行创建的授权形状 Unspecified（需跨实体谓词）」或给 ownership 加一个 `may_share` 联动参数；
- 属主转交 / 记录删除时分享行处置：SF 转交会清理部分共享行；宿主删除时分享行成孤儿。至少须 invariant「宿主删除 MUST 级联 / 禁止」择一；`record_id` 类型应跟宿主主键类型走而非写死 integer；
- criteria-based 共享规则的完整形态（规则物化引擎）——属扩展子形态或独立 sharing-rule pattern（SF-22 沉重代价：异步重算、上限 100 条、criteria 不能用 lookup/公式字段）；
- 分享与 master-detail 子行是否自动继承（Target / L3 交界；按岗传导见 [`permission-propagation`](permission-propagation.md)；纪律 [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`））；
- 求值策略（live EXISTS vs 物化）：属 Target 策略，但 conformance golden MUST 声明求值口径（live / 物化），不同口径的 Target 不可混跑同一 golden；
- G10 已由 [RFC-0009](../rfcs/RFC-0009-instance-sharing-permission.md)（`accepted`）裁决：本 Pattern 语义由该 RFC §6 规定；纳入 Level 2 Core Profile 留待后续波次。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `via` 实体 + `predicate` 形状（⊆ permission_predicate）；分享行 ∈ 运行时 |
| 核心 params | `via`；`predicate`；可选 `subject`（proposed，User\|Group）/ `access_level_field`（proposed） |
| proposed / unspecified | 跨实体「谁能分享」检查；转交/删除时分享行处置；criteria-based 规则物化引擎；子行继承；求值口径声明 |
| Requires | via 可解析；predicate ⊆ permission_predicate 形状合法 |
| Expansion | 记录级例外 grant（OR）；行级 access_level 按字段值决定 |
| Invariants | 不冒充 org-scope / stakeholder；宿主删除 MUST 级联/禁止择一 |
| Composition | G10；与 ownership/org-scope **OR**（RFC-0001） |
| render_touches | `fields: [record_level_sharing]` |

**写 schema 候选枚举：** `predicate` type = `permission_predicate`（RFC-0012）。`subject` 默认 `User`。禁止 params 内 `seed_users`。`record_id` 类型跟宿主主键走。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| G10 | [`appendix-b-open-decisions.md`](../../spec/appendix-b-open-decisions.md) |
| SRA 对照 | [`theory/SRA.md`](../../theory/SRA.md) §6 |
| 组合代数 | [RFC-0001](../rfcs/RFC-0001-permission-composition-algebra.md) |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) |
| Conformance | Q2C 规则 13 / `pattern.sharing`（traceability） |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
