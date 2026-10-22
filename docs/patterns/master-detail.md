# Master-Detail Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-10-19
> **Authority:** yes（`master-detail` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `specified-core` —— Specified（Level 2 Core），见 [`spec/03-patterns.md` §3.3](../../spec/03-patterns.md)；Kernel 强度位已 Specified（[RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md) `accepted`）  
> Registry entry: [`patterns/registry/master-detail.yaml`](../../patterns/registry/master-detail.yaml)  
> Scope: Business Pattern / structural / Level 2 Core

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
# 草案形状：child/relation 为候选参数，当前编译器尚不接受（见「参数决议」实现口径提示）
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

关系强度与删除策略在 Capability IR 中已有载体（`EntityRelation.Strength` / `OnDelete`，见 [`schemas/capability.ir.schema.yaml`](../../schemas/capability.ir.schema.yaml)）。Kernel 强度位已由 [RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md)（`accepted`）写入 [02-kernel §2.5.1](../../spec/02-kernel.md)。当前实现只做**投影**：BIR 必须已把边显式标为 `strength: master_detail`，Expand 将其复制进 Capability IR；上文列出的消歧、双端标记与补全操作（ops）仍是声明式草案，尚未实现。

## 参数决议

| 参数 | 类型 | 默认值 | 语义 |
|---|---|---|---|
| `child` | Entity reference | 必填 | detail Entity |
| `relation` | Relation name | 自动解析唯一候选 | master 上指向 child 的 collection |
| `parent_field` | Field name | 唯一已有引用，否则 `snake_case(master)` | detail 上指向 master 的必填 reference |
| `cascade_delete` | boolean | `true` | `true → cascade`，`false → restrict` |
| `line_order_field` | Field name | `idx` | detail 同级稳定排序字段 |

自动解析发生歧义时必须报错，不能任意选择第一条关系或字段。若同一 detail Entity 可通过多种业务角色从属于同一 master，必须显式填写 `relation` 和 `parent_field`。

**实现口径提示：** 当前编译器（`internal/pattern/masterdetail.go`）与 [`spec/03-patterns.md` §2.2](../../spec/03-patterns.md) 的 Level 2 Core 参数签名只接受 `parent_field?` / `line_order_field?` / `cascade_delete? = true`；表中 `child` 与 `relation` 是草案候选参数，尚未进入 spec 与实现——含这两个参数的实例当前会报 `PAT-002`。是移除还是经 RFC 纳入规范，待裁决。

### 草案参数（proposed）

以下参数有语料证据，升为 proposed 候选：

| 参数 | 类型 | 默认值 | 语义 | 证据 |
|---|---|---|---|---|
| `reparentable` | boolean | `false` | 已存在 detail 是否允许改挂到另一个 master。`false` = 禁止 reparent（对标 SF master-detail 默认禁止 Enforce Reparenting Restrictions）；`true` = 允许，但需 lifecycle 审计 | SF Enforce Reparenting Restrictions |
| `delete_guard` | expression \| null | `null` | 状态守卫删除：当 detail 满足谓词时禁止删 master（如「有非 draft 明细时禁止删主」）。与 lifecycle 合取；`null` = 无额外守卫，仅受 `cascade_delete` 控制 | Odoo 销售/采购单 unlink 受 state 限制是全平台惯例 |
| `line_order_scope` | enum: `per_parent` \| `global` | `per_parent` | 行序唯一性范围。`per_parent` = 同一 master 内行序唯一（常见）；`global` = 全局唯一（罕见） | Odoo sequence 默认 per-parent |

`reparentable: false` 是 SF 默认行为，也是多数 ERP 的安全选择。`reparentable: true` 时，改挂操作应触发 audit-log 记录（与 `assignment` pattern 组合）。

**词汇区分（informative）：** `reparentable`（存续期改挂 master）与 `on_delete: reparent`（删除时子改挂祖父，见 [RFC-0013](../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md)）共享词汇但语义正交——前者是 Pattern 参数，后者是 Kernel 删除策略。

### Expansion 操作分层

上文列出的 Expand 操作中，「确保 detail 存在必填 reference / 必填整型行序字段」两条需要分层澄清：

- **当前实现**（`masterdetail.go`）只做**投影**：BIR 必须已声明边和字段，Expand 复制进 Capability IR；
- **草案 ops 中的 `ensure_child_reference` / `ensure_line_order_field`** 意味着 Expand 静默注入字段——这会影响 CRUD 表单、presentation、Enrichment 命名，且注入产物对建模者不可见，违背「封闭声明式词汇」精神。

**裁决方向：** 削减 auto-inject。将 `ensure_*` 改为 `project_*`（只投影 BIR 已声明的内容），缺失时报 `PAT-003`（让建模者显式声明字段）。这与 tree pattern 的「策略参数由建模者显式选择，编译器不替业务填默认」纪律一致。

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

### detail 独立 CRUD 面收窄（Composition 规则）

`master-detail` 本身不生成 CRUD 动作，但如果 detail 同时声明了 `crud`，就会获得独立端点 + 菜单 + 列表页——这与「明细脱离主记录没有独立业务意义」的语义矛盾（SF 的 detail 对象无独立 tab、Odoo 订单行无独立菜单）。

**Composition 规则：** `master-detail` MAY 收窄同挂 detail 的 `crud`：抑制独立 menu / list（对标 crud 的 `suppress_menu` proposed 参数），保留嵌套访问（通过 master 的 inline table 或 subpage）。这是结构族内部就能写的规则，不需要建模者手动不挂 `crud`。

```yaml
# 推荐写法：detail 不独立挂 crud，由 master 的 master-detail 提供嵌套访问
- name: Quote
  patterns:
    - name: crud
    - name: master-detail
      params:
        child: QuoteLine
        relation: lines
        parent_field: quote
        line_order_field: seq

# QuoteLine 不挂 crud —— 通过 Quote 嵌套访问
- name: QuoteLine
  patterns: []  # 或由 master-detail Expand 投影必要的 validation
```

### 多级主从链（A→B→C）

Salesforce 明确规定「master-detail 的子对象不能同时是另一个 master-detail 的父对象」。本项目对 A→B→C 级联链的规则：

- **允许**，但删除传播语义必须明确：A cascade→B 且 B cascade→C 时，删 A 会级联删 B 再级联删 C；
- **混合策略**（A cascade→B、C restrict→B）时，删 A 会因 B 上有 C 的 restrict 而运行时失败——这属运行时数据约束，编译期可静态分析但成本高；
- **编译期诊断（proposed）：** 对 cascade×restrict 冲突链发 warning（lint 级），不进 MUST。

### junction（双父从属）划界

「父引用唯一且必填」的 invariant 事实上排除了 SF 用两个 master-detail 实现多对多的 junction object（如 Account-Contact Relationship 同时 master-detail 到 Account 和 Contact）。

**显式划界：** 双父从属不在本 pattern。需要 junction 语义时，使用两个独立 `reference`（均为 `strength: lookup`）+ 业务规则，而不是两个 `master-detail`。本 pattern 的 invariant 要求 detail 有且仅有一个必填父引用。

## 尚未确定的语义

以下行为有明确语料证据，但还依赖其他层或专项 RFC，本草案不将其伪装为已规范：

- `controlled_by_parent`：detail 的 check、list 和主体审查是否全部归约到 master（**L3-C**；与 [`permission-propagation`](permission-propagation.md) **互斥**；纪律见 [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`））；
- 沿 master-detail collection 的受限聚合**增量维护**（门控谓词「仅 `strength=master_detail`」已由 [RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md) 锁定）；
- detail 是内嵌表格、子页面还是独立页面；
- 级联删除与 soft-delete、audit-log、document-flow 的组合顺序（soft-delete 是结构族共同横切，需在族层面先出组合纪律）。

权限随父应由 `master-detail × permission` 交互规则确定（**不是**独立 Pattern）；聚合属于 Expression；页面形态属于 Presentation Spec 和 Interaction Pattern。按岗从父传到子（子仍有授权面）用 [`permission-propagation`](permission-propagation.md)（L3-P），不要与 `controlled_by_parent` 同挂。

## 与现有草案的差异

[`docs/extension-mechanism.md`](../extension-mechanism.md) 的早期示例把 `child` 同时用于“子实体”和“关系名”。Quote-to-Cash 实际声明 `child: QuoteLine`，关系名却是 `lines`。本候选规范固定 `child` 为 Entity reference，并增加可选 `relation` 完成消歧。

早期草案还默认 `line_order_field: idx`，而 Quote-to-Cash 的行序字段是 `seq`。默认值继续采用有 ERPNext 证据的 `idx`，使用 `seq` 的模型必须显式声明，避免生成重复行序字段。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `child` / `relation` / 级联与行序策略、`controlled_by_parent`（L3-C）；实例行数据 ∈ 运行时 |
| 核心 params | `child`（必填）；`relation`、`cascade_delete`、`line_order_field`、`controlled_by_parent`（后者 L3-C / proposed） |
| proposed / unspecified | proposed: `reparentable`、`delete_guard`、`line_order_scope`；unspecified: 聚合增量维护、`controlled_by_parent`、与 soft-delete 组合序 |
| Requires | child 实体存在；关系可解析 → `PAT-002`/`PAT-003`；`delete_guard` 已声明但宿主无 lifecycle → `PAT-DG-001` |
| Expansion | 已实现子集：投影 BIR 预标的 `strength: master_detail` 边（`masterdetail.go`）；标 **双端** 强度、补父引用/行序、消歧仍是声明式草案；裁决方向：削减 auto-inject（`ensure_*` → `project_*`） |
| Invariants | 目标一致、父引用唯一必填、行序整数、detail 不脱离 master、两端 `strength` 一致 |
| Composition | 与同关系 `lookup` 强度 **互斥**；`controlled_by_parent` ↔ [`permission-propagation`](permission-propagation.md) **互斥**；MAY 收窄 detail 的 `crud`（抑制独立 menu/list）；允许多级链（A→B→C）但 cascade×restrict 冲突链发 warning；junction（双父从属）不在本 pattern |
| render_touches | `relation_strengths: [master_detail]`；`delete_behaviors` ⊆ `{cascade, restrict}`（Kernel `on_delete` 统一枚举见 [RFC-0013](../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md)）；`validation_kinds`（候选键族，未入 spec §4.1 封闭集，待 schema 决议） |

**写 schema 候选枚举：** `cascade_delete: boolean`；`controlled_by_parent: boolean`；`reparentable: boolean`；`delete_guard: expression | null`；`line_order_scope ∈ {per_parent, global}`；delete_behaviors ⊆ `{cascade, restrict}`。依赖 Kernel **关系强度** [RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md)（`accepted`）与 **OnDelete 统一枚举** [RFC-0013](../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md)（`draft`）。

## 追溯

| 内容 | 当前来源 |
|---|---|
| Pattern inventory 与状态 | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| 关系强度（Specified） | [`spec/02-kernel.md` §2.5.1](../../spec/02-kernel.md)；[RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md) `accepted` |
| 声明式操作草案 | [`docs/extension-mechanism.md`](../extension-mechanism.md) |
| 多系统收敛证据 | [`corpus/inventory.md`](../../corpus/inventory.md) |
| Quote-to-Cash 参数蓝本 | [`examples/quote-to-cash/business.ir.normalized.yaml`](../../examples/quote-to-cash/business.ir.normalized.yaml) |
| Pending Level 2 断言 | [`conformance/level-2/quote-to-cash/manifest.yaml`](../../conformance/level-2/quote-to-cash/manifest.yaml) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
