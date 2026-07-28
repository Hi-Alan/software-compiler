# 03A — Pattern Composition

> **Status:** Normative draft  
> **Version:** 0.1.0-draft  
> **Layer:** Pattern Expand — Capability IR 组合

---

## 1. Purpose

本章规定同一宿主上的多个 Pattern 如何把各自的 Capability IR fragment
组合为一个 `EntityCapabilities`。目标是使组合满足：

1. **确定性**：同一输入重复编译得到相同结果；
2. **无隐式覆盖**：后展开的 Pattern 不得静默替换先展开的主张；
3. **单调增加可合并**：集合型能力可以增加，不可隐式删除；
4. **冲突可诊断**：冲突必须指出宿主、语义键和双方 Pattern；
5. **不变量合取**：合并结果必须同时满足所有成员 Pattern 的不变量。

本章定义的是强类型 Capability IR 的组合语义，不定义 relation DSL、通用约束求解或双向转换。

---

## 2. Terms

- **Fragment**：一个 PatternInstance 的 Expand 结果。
- **Identity key**：判断两个构造是否主张同一逻辑对象的稳定键。
- **Shape**：身份键以外、决定构造含义的标量字段。
- **Stable union**：保留已有顺序，按新值首次出现的顺序追加，并去重。
- **Atomic configuration**：必须作为整体比较和写入的一组字段，不能逐字段拼接。
- **Origin**：产生 fragment 的 Pattern 名。

普通合并只支持：

```text
相同主张       → 幂等去重
正交主张       → 并存
集合型新增     → stable union
同键不同 shape → PAT-CONFLICT-001
非法合并结果   → PAT-INV-001
```

删除、deny、冻结和条件收窄不属于普通合并。它们 MUST 由显式、强类型的 Pattern
交互规则定义；没有交互规则时 MUST 报 `PAT-CONFLICT-001`。

---

## 3. Normative Merge Semantics

### 3.1 Entity-level fields

| Capability | Identity / presence | Merge rule |
|---|---|---|
| `entity` | 宿主 Entity 名 | 每个 fragment MUST 等于宿主；不同值报 `PAT-CONFLICT-001`，空值报 `PAT-INV-001` |
| `patterns` | Pattern 名 | 按 BIR 声明顺序 stable union；重复 PatternInstance 报 `PAT-002` |
| `emit_schema` | boolean claim | OR；任一 Pattern 要求生成 schema 即为 `true`，其他 Pattern 不得关闭 |

### 3.2 Collection capabilities

| Capability | Identity key | Allowed merge | Conflict |
|---|---|---|---|
| Endpoint | `resource` | shape 相同时，`actions` stable union | `style`、`path` 或 `parameter` 不同 |
| API | `name` | 完全相同则去重 | `entity` 或 `base` 不同 |
| Menu | `path` | 完全相同则去重 | `title` 或 `icon` 不同 |
| Page | `path` | shape 相同时，`list_columns`、`form_fields` 分别 stable union | `kind`、`entity`、`label`、`api` 或 `search` 不同 |
| Relation | `(name, kind)` | 完全相同则去重 | `target`、`strength`、`parent_field`、`line_order_field` 或 `on_delete` 不同 |

Endpoint 的 action 并集是单调增加。例如一个流程 Pattern MAY 在已有 CRUD endpoint
上增加 `approve`，但不得通过省略 `update` 表示删除或冻结它。

### 3.3 Lookup atomic configuration

以下字段构成一个原子配置：

```text
(catalog_role, display_field, sentinel_field, sort_field, allow_inactive)
```

其规则为：

1. 没有 lookup 元数据的 fragment 不参与该配置的合并；
2. 第一个 writer 写入完整配置；
3. 后续完全相同的配置幂等去重；
4. 任一字段不同均报 `PAT-CONFLICT-001`；
5. `allow_inactive: false` 的“已声明”状态由同组 `catalog_role` 等字段携带，
   不得把布尔零值解释成“无主张”。

### 3.4 Output retention

只有 `entity` / `patterns` 溯源而没有实际能力的结果 MAY 被省略。

下列任一项存在时，Expand Pass MUST 保留该 `EntityCapabilities`：

- `emit_schema`；
- Endpoint、API、Menu、Page 或 Relation；
- lookup 原子配置中的任一字段。

因此 relation-only 与 lookup-only 展开都是有效 Capability IR，不得因没有 endpoint
或 page 而被丢弃。

---

## 4. Diagnostics and Invariants

### 4.1 Conflict

`PAT-CONFLICT-001` 的诊断 MUST 至少包含：

- 宿主 Entity；
- 冲突的 identity key；
- 两个 Origin Pattern；
- 双方发生差异的值。

`entity` 与宿主不一致是例外：诊断 MUST 包含宿主 Entity、Origin Pattern 和其错误的
Entity 值，不要求虚构第二个 Pattern Origin。

禁止采用“最后写入获胜”“优先级更高者覆盖”或依赖 BIR Pattern 顺序消解冲突。

### 4.2 Post-merge invariants

合并完成后实现 MUST 检查：

- Endpoint `resource` 等于宿主 Entity；
- API 和 Page 的 `entity` 等于宿主 Entity；
- API 名、Menu 路径、Page 路径非空；
- Relation 的 `name`、`kind`、`target` 非空；
- 每类 identity key 在合并结果中唯一；
- stable union 的集合中没有重复项。

失败 MUST 报 `PAT-INV-001`。

---

## 5. Examples

### 5.1 正交组合：`crud × lookup`

输入：

```yaml
entities:
  - name: ComplaintCategory
    patterns:
      - crud
      - name: lookup
        params:
          display_field: name
          sentinel_field: is_sentinel
          sort_field: sort_order
          allow_inactive: false
```

`crud` 产生 schema、endpoint、API、menu 和 page；`lookup` 产生目录元数据。两者身份键
正交，合并结果 MUST 同时保留：

```yaml
entity: ComplaintCategory
patterns: [crud, lookup]
emit_schema: true
endpoints:
  - resource: ComplaintCategory
    actions: [list, create, get, update, delete]
catalog_role: lookup_catalog
display_field: name
sentinel_field: is_sentinel
sort_field: sort_order
```

`allow_inactive: false` 因 YAML `omitempty` MAY 不序列化，但仍属于 lookup 原子配置的值。

### 5.2 单调增加：Endpoint actions

已有主张：

```yaml
resource: Quote
style: rest_resource
path: quotes
parameter: quote
actions: [get, update]
```

另一个 Pattern 对相同 endpoint 增加：

```yaml
resource: Quote
style: rest_resource
path: quotes
parameter: quote
actions: [update, approve, reject]
```

结果为 stable union：

```yaml
actions: [get, update, approve, reject]
```

重复的 `update` 只保留一次。

### 5.3 同页字段扩展

两个 Pattern 对 `/quotes/:id/edit` 的 Page shape 完全一致，分别贡献：

```yaml
form_fields: [number, customer]
```

和：

```yaml
form_fields: [customer, note]
```

结果为：

```yaml
form_fields: [number, customer, note]
```

若第二个 Pattern 把同一路径的 `kind` 改为 `list`，则不是字段扩展，而是 shape 冲突，
MUST 报 `PAT-CONFLICT-001`。

### 5.4 Relation 冲突

Pattern A：

```yaml
name: lines
kind: collection
target: QuoteLine
strength: master_detail
```

Pattern B 对相同 `(lines, collection)` 主张 `target: DraftLine`。两个构造身份相同但
shape 不同，MUST 报：

```text
PAT-CONFLICT-001
entity=Quote
key=relations[lines|collection]
origins=(PatternA, PatternB)
```

不得保留先到者或后到者。

### 5.5 禁止把省略解释成收窄

`crud` 产生 `actions: [get, update]`，approval fragment 只产生 `actions: [approve]`。
普通合并结果是 `[get, update, approve]`；省略 `update` 不表示冻结。

如果 approval 要求“审批中禁止 update”，必须使用未来经 RFC 裁决的显式交互规则。
在该规则存在前，任何试图覆盖或删除 `update` 的实现 MUST 报 `PAT-CONFLICT-001`。

---

## 6. Conformance

参考实现至少 MUST 覆盖：

1. `crud × lookup` 双顺序组合不丢能力；
2. Endpoint actions 和 Page fields 的 stable union；
3. API、Menu、Page、Relation、lookup 配置的相同主张去重；
4. 上述每类同键不同 shape 的冲突诊断；
5. Registry 被直接调用时的重复 Pattern 检查；
6. relation-only、lookup-only 结果保留；
7. 合并后宿主引用不一致的 `PAT-INV-001`。
