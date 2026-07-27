# Master-Detail Pattern Spec

> Status: `proposal-draft`；Pattern Expand 仍为 `Unspecified`；Kernel 强度位已 Specified（[RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md)）
> Registry entry: [`patterns/registry/master-detail.yaml`](../../patterns/registry/master-detail.yaml)  
> Scope: Business Pattern / structural / proposed Level 2

## BIR 包络 vs 运行时（§1.5）

| 进 BIR | 运行时 |
|--------|--------|
| `child` / 可选 `relation`、级联与行序字段策略、`controlled_by_parent`（L3-C） | 具体主从实例行、行序值 |

关系**强度**属 Kernel 位；本 Pattern 声明强属主意图像。

## 应用场景

`master-detail` 用于表达“明细记录从属于一个主记录”的强属主结构。典型对象是订单与订单行、发票与发票行、报价单与报价明细，也包括商品与变体、带数量和单价的商机产品行等。

它适合以下场景：

- 明细脱离主记录没有独立业务意义；
- 主记录删除时，明细必须级联删除，或在仍有明细时禁止删除；
- 明细需要稳定的同级行序；
- 后续需要在受控边界内对明细集合做合计、计数等聚合；
- 明细权限可能归约到主记录，而不是建立独立授权面。

## 业务需求

一个可移植的主从模式至少需要确定：

- 哪个 Entity 是 master，哪个 Entity 是 detail；
- master 上哪条 `collection` Relation 指向 detail；
- detail 上哪个必填 reference 指回 master；
- detail 使用哪个整数字段保存兄弟记录的稳定顺序；
- 删除 master 时采用 `cascade` 还是 `restrict`；
- 该强关系如何与 CRUD、权限、聚合表达式和展示方式组合。

Kernel 关系强度 `lookup`（弱引用）不构成强属主；字典目录 Pattern 见 [`lookup.md`](lookup.md)。`master-detail` 额外承诺 detail 的存在依赖于 master，因此不能只靠一个可空外键或 UI 上的嵌套表格来模拟。

## 解决方案

Pattern 声明挂在 master Entity 上，`child` 始终表示子实体名。`relation` 和 `parent_field` 可显式指定；省略时仅在候选唯一时自动解析，从而避免按命名猜测错误关系。

```yaml
patterns:
  - name: master-detail
    params:
      child: QuoteLine
      relation: lines
      parent_field: quote
      cascade_delete: true
      line_order_field: seq
```

Expand 产生关系级 Capability IR：

- 将 master 的 collection relation 标记为 `strength: master_detail`；
- 将 detail 上指向 master 的必填 reference（`fields[].type: reference` 或 `relations[].type: reference`）同步标记为 `strength: master_detail`；
- 确保 detail 存在一个指向 master 的必填 reference；
- 确保 detail 存在必填整型行序字段；
- 将 `cascade_delete: true` 投影为两端 `on_delete: cascade`，否则为 `restrict`；
- 将父引用和行序字段约束加入 detail endpoint validation。

当前 Capability IR schema 尚无关系强度和删除策略字段，因此 YAML 中的 `schema_extensions` 与 `expected_candidate_capability_ir` 是拟新增形状，不是当前编译器可执行输出。Kernel 强度位已由 [RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md)（`accepted`）写入 [02-kernel §2.5.1](../../spec/02-kernel.md)。

## 参数决议

| 参数 | 类型 | 默认值 | 语义 |
|---|---|---|---|
| `child` | Entity reference | 必填 | detail Entity |
| `relation` | Relation name | 自动解析唯一候选 | master 上指向 child 的 collection |
| `parent_field` | Field name | 唯一已有引用，否则 `snake_case(master)` | detail 上指向 master 的必填 reference |
| `cascade_delete` | boolean | `true` | `true → cascade`，`false → restrict` |
| `line_order_field` | Field name | `idx` | detail 同级稳定排序字段 |

自动解析发生歧义时必须报错，不能任意选择第一条关系或字段。若同一 detail Entity 可通过多种业务角色从属于同一 master，必须显式填写 `relation` 和 `parent_field`。

## 模式总结

### POEA 六元组

| 要素 | `master-detail` 候选定义 |
|---|---|
| Name | `master-detail` |
| Intent | 表达 detail 对 master 的强存在依赖和有序集合关系 |
| Params | child、关系消歧、父引用、删除策略、行序字段 |
| Requires | child 存在；master 有对应 collection；字段类型和目标合法 |
| Expansion | 标记 **双端** 关系强度，补全父引用和行序，投影删除及校验语义 |
| Invariants | 关系目标一致、父引用唯一且必填、行序为整数、两端强度一致、detail 不可脱离 master |

### 与 `crud` 的组合

`master-detail` 本身不生成 `list/create/get/update/delete`。Quote-to-Cash conformance 中出现这些 actions，是因为 Quote、SalesOrder 和 Invoice 同时声明了 `crud`。

结构族先展开，因此推荐组合顺序为：

```yaml
patterns:
  - name: crud
  - name: master-detail
    params:
      child: OrderLine
      relation: lines
      parent_field: order
      line_order_field: seq
```

同一关系不能同时具有强度 `lookup` 与 `master_detail`；这种强度冲突必须报 `PAT-CONFLICT-001`。字典实体上的 Pattern `lookup` 与业务主数据上的弱引用 Relation 不是同一轴，见 [`lookup.md`](lookup.md) 双轴划界。

## 尚未确定的语义

以下行为有明确语料证据，但还依赖其他层或专项 RFC，本草案不将其伪装为已规范：

- `controlled_by_parent`：detail 的 check、list 和主体审查是否全部归约到 master（**L3-C**；与 [`permission-propagation`](permission-propagation.md) **互斥**；纪律见 [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`））；
- 沿 master-detail collection 的受限聚合**增量维护**（门控谓词「仅 `strength=master_detail`」已由 [RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md) 锁定）；
- detail 是内嵌表格、子页面还是独立页面；
- 已存在 detail 是否允许从一个 master 改挂到另一个 master；
- 级联删除与 soft-delete、audit-log、document-flow 的组合顺序。

权限随父应由 `master-detail × permission` 交互规则确定（**不是**独立 Pattern）；聚合属于 Expression；页面形态属于 Presentation Spec 和 Interaction Pattern。按岗从父传到子（子仍有授权面）用 [`permission-propagation`](permission-propagation.md)（L3-P），不要与 `controlled_by_parent` 同挂。

## 与现有草案的差异

[`docs/extension-mechanism.md`](../extension-mechanism.md) 的早期示例把 `child` 同时用于“子实体”和“关系名”。Quote-to-Cash 实际声明 `child: QuoteLine`，关系名却是 `lines`。本候选规范固定 `child` 为 Entity reference，并增加可选 `relation` 完成消歧。

早期草案还默认 `line_order_field: idx`，而 Quote-to-Cash 的行序字段是 `seq`。默认值继续采用有 ERPNext 证据的 `idx`，使用 `seq` 的模型必须显式声明，避免生成重复行序字段。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `child` / `relation` / 级联与行序策略；实例行数据 ∈ 运行时 |
| 核心 params | `child`（必填）；`relation`、`cascade_delete`、`line_order_field`、`controlled_by_parent`（后者 L3-C / proposed） |
| proposed / unspecified | 聚合、改挂 master、与 soft-delete 组合序 |
| Requires | child 实体存在；关系可解析 → `PAT-002`/`PAT-003` |
| Expansion | 声明式：标 **双端** 强度、补父引用/行序、投影删除语义（不可执行） |
| Invariants | 目标一致、父引用唯一必填、行序整数、detail 不脱离 master、两端 `strength` 一致 |
| Composition | 与同关系 `lookup` 强度 **互斥**；`controlled_by_parent` ↔ [`permission-propagation`](permission-propagation.md) **互斥** |
| render_touches | `relation_strengths: [master_detail]`；`delete_behaviors`；`validation_kinds` |

**写 schema 候选枚举：** `cascade_delete: boolean`；`controlled_by_parent: boolean`；delete_behaviors ⊆ `{cascade, restrict}`。依赖 Kernel **关系强度** [RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md)（`accepted`）。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory 与状态 | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| 关系强度（Specified） | [`spec/02-kernel.md` §2.5.1](../../spec/02-kernel.md)；[RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md) `accepted` |
| 声明式操作草案 | [`docs/extension-mechanism.md`](../extension-mechanism.md) |
| 多系统收敛证据 | [`corpus/inventory.md`](../../corpus/inventory.md) |
| Quote-to-Cash 参数蓝本 | [`examples/quote-to-cash/business.ir.normalized.yaml`](../../examples/quote-to-cash/business.ir.normalized.yaml) |
| Pending Level 2 断言 | [`conformance/level-2/quote-to-cash/manifest.yaml`](../../conformance/level-2/quote-to-cash/manifest.yaml) |

当前 `internal/pattern` Registry 只登记 `crud`，BIR loader 也只接受字符串形式的 `crud`。因此本 Pattern Spec 暂不接入编译器；Kernel 强度位已 Specified，仍需扩展 BIR/Capability IR schema，并实现 Expand 与 conformance golden（`implemented` 波次）。
