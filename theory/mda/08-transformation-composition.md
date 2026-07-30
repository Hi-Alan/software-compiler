# 08 — 模型转换编排与组合 → Pattern 组合代数系统化

> **优先级**：P1 ｜ **状态**：分析结论 + 实施建议
> **规范锚点**：`spec/03-pattern-composition.md`
> **实现锚点**：`internal/pattern/merge.go`、`internal/pattern/registry.go`
> **关联**：`theory/POEA.md §4`、`docs/rfcs/RFC-0001-permission-composition-algebra.md`、`docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md`
>
> 本文从 MDA/QVT 的转换组合机制中提炼适用于本项目的设计原则，但不直接定义规范。
> 与 `spec/` 或 accepted RFC 冲突时，以后者为准；本文中的新增语义须经 RFC 与
> conformance 落地后才成为语言能力。

---

## 1. 结论

本项目不应把多个 Pattern 当成按声明顺序修改同一对象的脚本，而应采用：

```text
同一宿主快照上的独立展开
    → 按语义槽位进行强类型合并
    → 应用少量、显式的 Pattern 交互规则
    → 检查局部与跨实体不变量
```

核心决策如下：

1. **普通合并不允许覆盖**：正交主张并存，相同主张去重，可扩展集合做稳定并集；
   同一语义槽位上的不兼容主张报错。
2. **交互规则不是全量 Pattern×Pattern 矩阵**：仅当两个 Pattern 命中同一语义槽位，
   且普通合并不足以表达时，才需要一条显式交互规则。未登记但完全正交的 Pattern
   可以正常组合。
3. **覆盖是独立操作，不是合并的退化形式**：只有强类型交互规则可以定点替换或收窄；
   禁止 `last writer wins`、全局 `priority` 和依赖 BIR 声明顺序的隐式覆盖。
4. **不同层的“覆盖”必须分开**：
   - 业务能力冲突：Pattern 组合层解决或报错；
   - 页面标签、布局等定制：Presentation Spec / Interaction Pattern 解决；
   - 目标模板替换：Renderer overlay 解决。
5. **继续保留小型 Go 强类型边界**：当前没有必要引入 QVT DSL、通用 Claim IR
   或高阶转换语言；先按 Capability 类型逐项闭合语义和 conformance。

---

## 2. MDA/QVT 真正提供了哪些经验

MDA 是模型驱动方法体系；与本问题直接相关的标准机制主要来自
[OMG QVT 1.3](https://www.omg.org/spec/QVT/1.3/PDF)，不宜笼统地把所有转换组合能力
都称为“MDA 自带”。

### 2.1 三种不同问题必须分开

QVT 对组合问题提供了不同粒度的机制：

| QVT/MDE 机制 | 解决的问题 | 本项目对应物 |
|---|---|---|
| 显式实例化、调用转换 | 粗粒度转换串联 | Parse → Normalize → Expand → Lower → Render Pass |
| transformation extension、mapping inheritance / merge | 复用或补充一组转换规则 | 多 Pattern 对 Capability IR 的增量贡献 |
| conditional override、候选规则选择 | 特定条件下以专门规则取代一般规则 | 经注册的强类型 Pattern 交互规则 |
| trace record | 记录输入、执行规则与输出的关系 | `SourceRef` + Pattern origin ledger |

MDA/QVT 的首要经验不是“后面的转换可以覆盖前面的转换”，而是：**编排、增量合并、
条件替换和追溯是四种不同语义，必须分别建模。**

### 2.2 顺序必须显式，但顺序不等于冲突优先级

QVT Operational Mappings 的粗粒度组合显式调用转换；mapping merge 也是有序执行；
候选 mapping 的选择有确定的优先级规则。它说明任何依赖顺序的行为都必须被语言
明确定义。

本项目应吸收“显式顺序”，但不照搬“第一个匹配者获胜”：

- Pass 管线和 Pattern 前置依赖可以有顺序；
- 两个 Pattern 对同一能力的语义冲突不能靠顺序消解；
- BIR 中 Pattern 的书写顺序只可影响可读输出顺序，不可改变业务真值。

### 2.3 合并与继承/覆盖不是同一个操作

QVT 将 mapping merge、mapping inheritance 和 rule override 分开。相关的
[module superimposition 研究](https://researchportal.vub.be/en/publications/module-superimposition-a-composition-technique-for-rule-based-mod/)
也把“扩展既有规则”和“覆盖同名规则”作为显式组合机制，而非普通模块拼接的副作用。

对本项目的直接启示是：

- `Endpoint.actions` 增加 `approve` 是合并；
- approval 在特定状态下禁止 `update` 是添加守卫/收窄；
- 将同一路径 Page 的 `kind: form` 改成 `kind: list` 是替换；
- 三者不能共用一个 `append` 或 `override: true` 语义。

### 2.4 追溯是组合诊断的必要输入

QVT mapping execution 产生 trace record，记录调用与实际执行的 mapping 以及输入输出。
本项目已有 BIR → TIR 的 `SourceRef`，但 Pattern 合并还需要另一类内部追溯：

```text
semantic slot
  → contributing PatternInstance(s)
  → source model element
  → interaction rule（若有）
  → final claim
```

没有 contributor 集合，第三个 Pattern 加入后，诊断只能看到“当前聚合值”和最后一个
输入，无法完整说明组合链，也难以做影响分析。

### 2.5 不应误称为高阶转换

`master-detail(child: QuoteLine)` 是**参数化的一阶转换**：输入宿主模型与参数，输出
Capability IR。只有“把转换定义本身作为输入或输出”的机制才是高阶转换。

因此当前项目不需要以“高阶转换”为理由引入 meta-transformation DSL。Pattern 的
影响范围应通过 `requires`、产生的语义槽位、origin trace 和 conformance 表达。

---

## 3. 项目现状：已经解决什么

`spec/03-pattern-composition.md` 与 `internal/pattern/merge.go` 已经实现普通组合的核心：

| 情况 | 当前处理 |
|---|---|
| Pattern 重复声明 | `PAT-002` |
| 不同 identity key | 并存 |
| 完全相同的主张 | 幂等去重 |
| Endpoint actions、Page fields | stable union |
| API、Menu、Relation、Page shape 同键异值 | `PAT-CONFLICT-001` |
| lookup 配置 | 原子比较；任一字段不同即冲突 |
| `emit_schema` | OR |
| 合并后宿主引用或结构非法 | `PAT-INV-001` |
| relation-only、lookup-only 输出 | 保留 |

因此旧判断“`mergeCapabilities` 只是追加、没有冲突检测”已经失效。当前实现已经是
集中式强类型合并器，不应再另加一个与它重复的通用冲突检查器。

---

## 4. 尚未闭合的真实问题

### 4.1 规范与实现覆盖面不一致

`spec/03-pattern-composition.md` 详细规定了 Endpoint、API、Menu、Page、Relation 和
lookup；实现还处理 Lifecycle、Ownership 与 RBAC，但这些槽位的完整组合代数尚未
在该规范中逐项闭合。`Computed` / `Constraints` 当前由 Expand Pass 在 Pattern 合并
后加入，也没有 Pattern 多 writer 的规则。

### 4.2 “展开有序”尚未形成可执行计划

`theory/POEA.md §4` 提出结构 → 流程 → 权限 → 其他族的顺序，但当前 Registry 按 BIR
声明顺序调用 `Expand`。需要明确：

- **依赖顺序**：由 `requires` 形成 DAG，用于检查前置能力；
- **合并顺序**：不应决定冲突胜负；
- **序列化顺序**：为稳定输出采用声明顺序或规范化顺序。

这三种顺序不能混成一个 `priority`。

### 4.3 非单调交互尚无执行层

普通合并只能“增加”。以下语义需要独立的 interaction phase：

- approval 按状态冻结 `crud.update`；
- 多个写侧约束做合取；
- master-detail 的 `controlled_by_parent` 与 permission-propagation 互斥；
- 特定 Pattern 对另一个 Pattern 产生的能力做有条件替换。

Pattern registry YAML 中已有一些 `composition.rules`，但当前 Go 编译器不会读取并执行
这些描述，不能把文档性条目当成已实现语义。

### 4.4 实体内合并不足以检查跨实体组合

`ExpandEntity` 一次只合并一个宿主。master-detail、permission-propagation、
document-flow 等规则会跨实体或跨关系边，必须在完整 Capability IR 形成后由
document-level validator 检查，不能塞进 entity-local merger。

### 4.5 Origin 追踪仍是“首个 owner”

当前 merger 为多数 identity key 记录首个 owner，足以报告二元冲突，但不能表达：

- 一个 action/page field 由多个 Pattern 共同贡献；
- 聚合值经过哪条 interaction rule；
- 哪个 BIR 元素触发了最终主张。

这是实现显式覆盖、`explain` 和组合影响分析前必须补齐的基础。

---

## 5. 第一性模型：Pattern 产出的是 Claim，不是可变对象补丁

概念上，每个 Pattern fragment 可分解为一组 Claim：

```text
Claim = (
  slot,        // capability 类型，如 endpoint、page、permission.guard
  key,         // 该类型的 identity key
  facet,       // shape、actions、form_fields 等子槽位
  value,
  origin       // PatternInstance + SourceRef
)
```

`slot + key + facet` 决定如何组合，Pattern 名不决定合并算法：

```text
Compose(H, P[]) =
  ValidateDocument(
    ApplyInteractions(
      MergeBySlot(
        ExpandEachAgainstSameHostSnapshot(H, P[])
      )
    )
  )
```

这里的 Claim 是**规范分析模型**。MVP 可继续用 `capabilityMerger` 的强类型字段实现，
不必立刻引入通用 Claim 结构或反射式合并框架。

---

## 6. 冲突、合并、覆盖的统一决策表

编译器对命中同一语义槽位的主张依次判断：

| 情况 | 操作 | 示例 |
|---|---|---|
| key 不同 | `coexist` | `/quotes` Page 与 `/orders` Page |
| key、shape、value 全同 | `dedupe` | 两 Pattern 产生同一 API |
| 槽位声明为集合扩展 | `union` | Endpoint actions、Page fields |
| 槽位声明为 grant | `or` | ownership 与 sharing 的 record grants |
| 槽位声明为 restriction | `and` | lifecycle guard 与 write-scope boundary |
| 同一原子槽位值不同 | `conflict` | 同一路径 Page 的 kind 不同 |
| 存在匹配的强类型交互规则 | `interact` | approval 为 update 添加状态守卫 |
| 请求替换且存在合格 override rule | `replace_if` | 精确替换指定 origin 的指定 facet |
| 其他情况 | `PAT-CONFLICT-001` | 未定义的删除、deny、revoke、替换 |

关键规则：

1. `union`、`or`、`and` 的适用性由 Capability 槽位规范定义，不能由 Pattern 自报。
2. “没有 pair 规则”本身不是错误；**发生同槽位不兼容主张且没有交互规则**才是错误。
3. 冲突必须在尝试覆盖之前暴露，不允许把 `priority` 当作通用消歧器。
4. Pattern 的不变量始终合取，interaction/override 不得关闭不变量。

---

## 7. 覆盖语义：允许什么，禁止什么

### 7.1 MVP 默认：Pattern 层没有通用覆盖

当前 `spec/03-pattern-composition.md` 禁止 last-writer-wins 和按 Pattern 顺序覆盖，这个
决定应保留。遇到同键不同 shape 时，应优先问：

1. 它们是否其实属于不同语义槽位？
2. 是否应建模成集合增加、grant OR 或 restriction AND？
3. 是否存在真实、可复用的业务交互？
4. 是否只是 Presentation 或 Renderer 层的定制？

只有前三者都不能表达、并且业务上确实需要替换时，才考虑 override。

### 7.2 未来 override 必须是 compare-and-set 式定点替换

建议的最小语义是 `replace_if`，仅供受信 Pattern interaction registry 使用：

```yaml
# 分析草案，不是当前 BIR 语法
id: approval.crud.freeze-update
participants: [approval, crud]
target:
  origin: crud
  slot: permission.action_guard
  key: [Quote, update]
expect: "true"
replace_with: "state not in ['pending_approval']"
reason: "approval 冻结编辑面"
```

规则必须同时满足：

- 指定 interaction rule ID、参与 Pattern、目标 slot/key/facet；
- 指定目标 origin，不能覆盖“任何先到者”；
- 指定 `expect`，旧主张不匹配时失败，防止 Pattern 演进后误覆盖；
- 替换结果仍通过双方不变量；
- 同一目标同时命中多条 override 时默认冲突；
- 诊断记录旧值、新值、双方 origin、interaction rule 与 SourceRef。

### 7.3 禁止的覆盖

- 依赖 BIR 声明顺序的最后写入获胜；
- 给 Pattern 设置一个全局整数优先级；
- 用省略某个 action 表示删除；
- 用普通 merge 实现 deny、revoke、freeze；
- 改写 identity key 后假装是同一构造；
- 覆盖 Kernel 不变量、Pattern 前置条件或 accepted RFC 的安全边界；
- 用业务 Pattern 修改纯展示细节或 Target 模板。

---

## 8. 推荐的执行架构

```text
1. Validate declarations
   - Pattern 是否存在、是否重复、参数是否合法

2. Plan
   - 根据 requires 建依赖 DAG
   - 缺依赖或有环则报错
   - 计划顺序不产生覆盖优先级

3. Expand independently
   - 每个 Pattern 读取同一份不可变 HostEntity
   - 产出 typed fragment + origin

4. Merge locally
   - capabilityMerger 按槽位执行 dedupe / union / atomic conflict

5. Apply typed interactions
   - 只运行实际命中的稀疏规则
   - add_guard / conjoin / replace_if 等操作各自强类型化

6. Validate globally
   - entity-local invariants
   - relation / cross-entity / permission propagation invariants

7. Canonicalize and emit
   - 业务语义与 Pattern 声明排列无关
   - 输出顺序确定且可重复
```

不建议现在建立手写的全量 `composition_matrix[p1][p2]`。Pattern 数量为 `n` 时它需要
维护 `O(n²)` 对，而且大量单元格只是“正交”。应由“槽位策略 + 稀疏 interaction
registry”按需推导冲突关系。

---

## 9. 具体实例

### 9.1 `crud × lookup`：正交并存

`crud` 产生 Endpoint/API/Menu/Page，`lookup` 产生 lookup 原子配置。两者未命中同一
槽位，无需 pair 规则，任意声明顺序都应得到语义等价结果。

### 9.2 两个 Pattern 扩展同一 Endpoint：稳定并集

```yaml
# Pattern A
actions: [get, update]

# Pattern B
actions: [update, approve, reject]

# result
actions: [get, update, approve, reject]
```

这是 `union`，不是 B 覆盖 A；重复的 `update` 只保留一次，并记录两个 contributor。

### 9.3 同一路径 Page 的 shape 不同：冲突

一个 Pattern 产生 `path: /quotes, kind: list`，另一个产生相同 path、`kind: form`。
`kind` 是 Page 原子 shape 的一部分，普通合并必须报 `PAT-CONFLICT-001`。

如果真实需求是“同一业务能力采用另一种页面壳”，应在 Presentation Spec /
Interaction Pattern 中显式选择，而不是给业务 Pattern 排优先级。

### 9.4 `approval × crud`：添加守卫，不删除 action

`crud` 声明系统存在 `update` 能力；approval 的冻结语义应产生：

```text
effective_update =
  crud_update_exists
  ∧ lifecycle_allows_update
  ∧ approval_state_allows_update
  ∧ write_scope_boundary
```

因此 Endpoint action vocabulary 仍含 `update`。运行时是否允许执行由 guard 合取决定。
把 `update` 从 actions 中删掉会混淆“能力是否存在”与“此刻是否允许”。

### 9.5 权限 Pattern：grant OR，边界 AND

按 RFC-0001：

```text
effective = State ∧ WSB ∧ allowed_grants
allowed_grants = grant₁ ∨ grant₂ ∨ ...
```

ownership、sharing、org-scope 等 grant 源不能互相覆盖；State/WSB 只能在各自边界上
收紧。deny/revoke 在相关 RFC 落地前仍是错误，不得借 override 绕过。

### 9.6 `master-detail × permission-propagation`：跨实体互斥

若 detail 已采用 `controlled_by_parent`，又在同一授权路径上启用保留子对象授权面的
permission-propagation，两者语义互斥。该冲突依赖 relation graph，应由全局 validator
报错，而不是 entity-local merger 根据声明顺序选择一个。

---

## 10. 最小实施路线

### P0：先闭合现有边界

1. 让 `spec/03-pattern-composition.md` 覆盖当前已实现的 Lifecycle 与 Permission 槽位；
2. 明确 Pattern 排列不产生语义优先级，并增加排列等价 conformance；
3. 把 Pattern registry YAML 的 `composition.rules` 标为 informative，直到编译器执行；
4. 冲突诊断接入结构化 `Diagnostic + SourceRef`，而非只返回格式化字符串。

### P1：首个非单调交互落地时再建 interaction phase

以 `approval × crud` 为第一个纵切：

1. 定义独立的 action guard CapIR，而不是删除 Endpoint action；
2. 注册强类型 `add_guard/conjoin` interaction；
3. 记录所有 contributor 与 interaction rule；
4. 增加 Go 单测、conformance、Laravel/MySQL 与 Vue 生成目标验收。

### P2：出现真实替换需求时再引入 `replace_if`

在没有至少两个经验证的真实用例前，不开放通用 override 语法。届时先做内部受信
interaction API；只有第三方 Pattern authoring 成为明确需求后，才考虑声明式 DSL。

---

## 11. Conformance 建议

至少补齐下列类别：

| ID | 断言 |
|---|---|
| `comp.permutation.semantic_equivalence` | 正交/可交换 Pattern 的排列产生语义等价 CapIR |
| `comp.unlisted_orthogonal_pair_ok` | 未登记 pair 但槽位正交时成功 |
| `comp.same_slot_unknown_conflict` | 同槽位异值且无 interaction 时 `PAT-CONFLICT-001` |
| `comp.union_tracks_all_origins` | union 后保留每个 contributor |
| `comp.approval_crud_adds_guard` | approval 冻结通过 guard 表达，不删除 update |
| `comp.override_expected_value_mismatch` | `replace_if.expect` 不匹配时失败 |
| `comp.multiple_overrides_conflict` | 多条 override 命中同一目标时失败 |
| `comp.cross_entity_permission_conflict` | master-detail 与传播冲突由全局校验发现 |
| `comp.invariants_survive_interaction` | interaction 后仍满足所有 Pattern invariants |

---

## 12. 边界与关联

- **当前规范**：`spec/03-pattern-composition.md`
- **当前实现**：`internal/pattern/merge.go`、`internal/pattern/registry.go`
- **组合原则**：`theory/POEA.md §4`
- **权限代数**：`docs/rfcs/RFC-0001-permission-composition-algebra.md`
- **跨实体权限规则**：`docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md`
- **编译期溯源**：`theory/mda/02-traceability.md`、`spec/appendix-a-traceability.md`
- **MDA/QVT 来源**：[OMG QVT 1.3](https://www.omg.org/spec/QVT/1.3/PDF)
- **组合研究**：[Module superimposition](https://researchportal.vub.be/en/publications/module-superimposition-a-composition-technique-for-rule-based-mod/)

本文明确不建议：

- 引入完整 QVT 运行时或 relation DSL；
- 把 master-detail 参数化误建模为高阶转换；
- 手工维护全量 Pattern pair 矩阵；
- 在普通 BIR 中开放 `priority` 或 `override: true`；
- 在 Pattern 层处理 Presentation 或 Renderer 的覆盖。
