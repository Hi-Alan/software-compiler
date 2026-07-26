# RFC-0005: Relation Ownership Strength (Lookup vs Master-Detail)

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-07-26 |
| **Closes** | X2 ([appendix-b](../../spec/appendix-b-open-decisions.md#6b-x2--关系属主强度)) |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §2.5（Relation）；门控引用 [03-patterns.md](../../spec/03-patterns.md)、[04-expressions.md](../../spec/04-expressions.md) |
| **Conformance** | Level 2 |
| **Reference case** | [examples/quote-to-cash](../../examples/quote-to-cash/README.md)；[`business.ir.normalized.yaml`](../../examples/quote-to-cash/business.ir.normalized.yaml) |

---

## 1. Summary

在 Kernel `Relation` 上引入属主强度位 **`strength ∈ { lookup, master_detail }`**：`lookup` 为弱引用（缺省）；`master_detail` 为强属主。强属主「图像」（父引用必填、行序、删除策略）由 Pattern `master-detail` Expand 投影；字典 Pattern `lookup` 与 Relation 强度 `lookup` 为正交双轴。聚合门控与 L3-C（`controlled_by_parent`）仅对 `master_detail` 开放。

---

## 2. Motivation

Level 2 结构族（`master-detail`、`lookup`）与权限 L3-C、Expression 受限聚合均依赖「这条关系是否强属主」：

1. 无 Kernel 强度位时，同一 BIR 在不同 Target 上对级联删除、roll-up、权限随父的口径必然漂移；
2. 冲突无法在编译期判定（违反 [POEA §4](../../theory/POEA.md)「冲突即错误」）；
3. [RFC-0002](RFC-0002-permission-propagation-and-crosscuts.md) 的 L3-C 与 conformance `kernel.relation.ownership_strength` 无法成为 MUST；
4. quote-to-cash 已在 normalized IR 预写 `strength: master_detail`，规范与 schema 仍 Unspecified，形成「示例超前于 Kernel」的空洞。

语料给出显式二分（SF-03）与多系统头行结构样本（EN-04、DL-04）；规范 MUST 择一并写入 Level 2 Kernel。

---

## 3. Corpus Evidence

| 样本 | 语料 | 强度 | 简述 |
|------|------|------|------|
| **Lookup vs Master-Detail 二分** | **SF-03** | **strong** | 弱引用（可空可跨）vs 强属主（级联删除、权限随父、汇总字段仅此可用）；能力按强度门控 |
| 有序子表 | EN-04 | convergent | Child DocType 依附父；`parent` / `idx` 系统字段 → 行序参数 |
| 头行结构 | DL-04 | convergent | `llx_commande` + `llx_commandedet` 等同构头行 |

门控先例（informative，细节属后续条款）：

| 能力 | 语料 | 与强度关系 |
|------|------|------------|
| Roll-up / 受限聚合 | SF-13；OD-09a；DL-08 | 仅 Master-Detail / 强集合 |
| Controlled by Parent | SF-25 | Detail 无独立授权面，随 Master（L3-C） |

证据强度：**convergent → 定论级需求「Relation 需要属主语义位」**；选型上 SF-03 给出最完整的二元对立与门控叙事。

**不得声称语料完备。** 本 RFC 以 CRM/ERP 头行与字典弱引用为第一适用域；树自引用、多公司等横切另议。

参考案例断言（informative）：

```yaml
# conformance/level-2/quote-to-cash/manifest.yaml
- id: kernel.relation.ownership_strength
  expect:
    Quote.lines.strength: master_detail
    OrderLine.order.strength: master_detail
  corpus: [SF-03, EN-04]
```

---

## 4. Alternatives

### A. Kernel strength bit + Pattern Expand（采纳）

```
Relation ::= {
  name, type: relation_kind, target,
  strength?: ownership_strength,   # omit → lookup
  on_delete?: delete_behavior,     # 合法空间依 strength 约束
  ...
}

ownership_strength ::= lookup | master_detail
```

- **Kernel** 只承载强度位与（可选）删除行为空间；
- **Pattern `master-detail`** Expand 将 collection + 回指 `reference` 标为 `master_detail`，并投影 `cascade_delete` → `on_delete`、行序与父引用必填；
- **Pattern `lookup`（字典）** 与强度轴正交：目录宿主挂 Pattern；引用方仅用强度 `lookup`。

| 优点 | 缺点 |
|------|------|
| 与 SF-03、现有双轴文档、Q2C IR 同构 | 需扩展 BIR / CapIR schema |
| 能力门控有单一机器可读谓词 | Expand 必须保证双端配对，否则易漂移 |
| L3-C / 聚合 / PAT-CONFLICT 可静态判定 | — |

### B. Pattern-only（无 Kernel 位）

强属主仅由挂 `master-detail` 暗示；Relation 上不写 `strength`。

| 优点 | 缺点 |
|------|------|
| Kernel 概念数不增 | 弱引用与「未挂 Pattern」不可区分；门控只能扫 Pattern 表 |
| — | 与 SF-03「关系自身有强度」不符；易与 L3-C / 聚合双声明冲突（RFC-0002 已否决独立 L3-C Pattern 的同类理由） |

**否决 B** 作为 Level 2 默认。

### C. 多值强度（L2 引入第三档及以上）

例如 `lookup | master_detail | shared | composition | …`。

| 优点 | 缺点 |
|------|------|
| 覆盖 DDD aggregate / 部分所有权等细粒度 | 语料未收敛；tree 自引用已另有 Pattern，不必塞进强度枚举 |
| — | Level 2 过早膨胀 Kernel；违背 YAGNI 与健康度信号 |

**否决 C** 作为 Level 2 默认；第三强度若未来有强证据，另开 RFC。

---

## 5. Pattern vs Kernel

属主强度是 **Relation 元模型位**，不是新 Pattern：

| 问题 | 为何进 Kernel |
|------|----------------|
| 「这条边是弱还是强？」 | 跨 Pattern / Expression / 权限门控的公共谓词；无法由单一 Pattern 私有参数表达而不泄漏到其他层 |
| 强属主图像（行序、级联、父引用） | 仍属 Pattern `master-detail` Expand——Kernel **不**内建「子表」实体形状 |
| 字典可维护性 | Pattern `lookup`；与强度 `lookup` **同名不同轴** |

**为什么不能只是 Pattern：** 若强度仅存在于 `master-detail` 参数空间，则未挂该 Pattern 的弱引用、字典入站引用、以及 Expression「可否聚合」均无统一 IR 形状；Target 只能启发式猜测，违反「不定死则口径漂移」。

**Escape 影响：** 本 RFC 不增加 Escape 面。越界需求（跨 Lookup 聚合、自由 reparent、软删与级联交错）继续走 Declared Function / Target 扩展，而非放宽强度枚举（对齐 SF-14 教训）。

**X3（ownership 是否 Kernel 内建）不在范围。** 记录 Owner 公理与关系属主强度正交。

---

## 6. Normative Text（提案）

> 以下文本拟在本 RFC `accepted` 后写入 [spec/02-kernel.md](../../spec/02-kernel.md) §2.5 及静态语义；当前状态为 `draft`，**尚未**升格为规范 MUST。门控交叉引用拟写入 03 / 04 的对应 Unspecified 条目说明。

### 6.0 Abstract Semantics（提案）

```
Relation ::= {
  name: RelationName,
  type: relation_kind,          # reference | collection | …（既有）
  target: EntityName,
  strength: ownership_strength, # 省略则等价 lookup
  on_delete?: delete_behavior,
  ...
}

ownership_strength ::= lookup | master_detail

delete_behavior ::= restrict | set_null | cascade
```

命名：BIR / CapIR 使用 snake_case 值 `master_detail`（与 Pattern 名 `master-detail` 区分）。

### 6.1 Defaults（提案 MUST）

| 规则 | 级别 |
|------|------|
| `strength` 省略时 MUST 视为 `lookup` | MUST |
| Level 1 BIR 可不出现 `strength`；语义等同全 `lookup` | MUST |
| 显式 `strength: master_detail` 而无配套强属主图像时，Expand / Validate MUST 报错或要求 `master-detail` Pattern（见 §6.3） | MUST |

### 6.2 Delete behavior space（提案 MUST）

| `strength` | 合法 `on_delete` | 默认倾向 |
|------------|------------------|----------|
| `lookup` | `restrict` \| `set_null` | `restrict`；`set_null` 仅当引用可空 |
| `master_detail` | `cascade` \| `restrict` | Pattern `cascade_delete: true` → `cascade`，否则 `restrict` |

`lookup` 强度下 MUST NOT 将 `cascade` 作为默认或字典 Pattern 默认空间（见 [`lookup`](../patterns/lookup.md)）。`master_detail` 强度下 MUST NOT 使用 `set_null` 作为父引用删除策略（父引用必填，与强存在依赖冲突）。

### 6.3 Pairing and Expand（提案 MUST）

挂在 master 上的 Pattern `master-detail` Expand MUST：

1. 将指定（或唯一解析的）master `collection` 标记为 `strength: master_detail`；
2. 将 detail 上指向 master 的必填 `reference` 同步标记为 `strength: master_detail`；
3. 按 `cascade_delete` 投影 `on_delete`；
4. 确保行序整型字段与父引用必填约束（细节见 Pattern 文档）。

若 BIR 在 Relation 上显式写 `strength: master_detail`，同时未声明可解析的 `master-detail` Pattern（或等价完整强属主约束），Validate MUST 失败（诊断提案：`PAT-002` / 专用 Kernel 诊断，accept 时择一写入）。

若 BIR 同时声明 `strength: lookup` 与要求 `master_detail` 的 Pattern 投影，或同关系两端强度不一致 → `PAT-CONFLICT-001`。

### 6.4 Dual axis（提案 MUST）

| 轴 | 载体 | 语义 |
|----|------|------|
| Pattern `lookup` | 字典 Entity 上的 Pattern | 可维护目录 |
| Relation `strength: lookup` | Kernel Relation | 弱引用 |

指向 `Product` / `Contact` 等业务主数据的边可以为强度 `lookup`，目标实体 MUST NOT 因此获得 Pattern `lookup`。`tree` 自引用边 MUST NOT 仅因「父子」被建模为 `master_detail`（见 [`tree`](../patterns/tree.md)）。

### 6.5 Capability gates（提案 MUST for Level 2 门控谓词）

| 能力 | 门控 | 备注 |
|------|------|------|
| Expression 沿 collection 的 sum/count/min/max（受限聚合） | 仅 `strength = master_detail` | 完整增量规则属 Expression RFC；本 RFC 只锁门控谓词 |
| L3-C `controlled_by_parent` | 仅 master-detail 结构且强度为 `master_detail` | 纪律见 [RFC-0002](RFC-0002-permission-propagation-and-crosscuts.md) |
| L3-P `permission-propagation` | 与 L3-C 互斥；不要求改强度枚举 | RFC-0002 |

### 6.6 Diagnostics（提案）

| 码 | 条件 |
|----|------|
| `PAT-CONFLICT-001` | 同关系主张 `lookup` 与 `master_detail`；或双端强度不一致；或 L3-C ↔ L3-P 同挂（后项属 RFC-0002） |
| `PAT-002` / `PAT-003` | `master-detail` 参数不可解析（既有 Pattern 纪律） |

---

## 7. Spec Impact

| 文档 | accept 后动作 |
|------|----------------|
| [02-kernel.md](../../spec/02-kernel.md) §2.5 / §3 | 填入 §6；状态 → Specified（Level 2） |
| [03-patterns.md](../../spec/03-patterns.md) | master-detail / lookup 行引用本 RFC；互斥与 Expand 依赖 |
| [04-expressions.md](../../spec/04-expressions.md) | 聚合门控「仅 master_detail」引用本 RFC（细则可仍部分 Unspecified） |
| [appendix-a-traceability.md](../../spec/appendix-a-traceability.md) | `kernel.relation.ownership_strength` → specified |
| [appendix-b](../../spec/appendix-b-open-decisions.md) | X2 → closed / RFC accepted |
| [`schemas/business.ir.schema.yaml`](../../schemas/business.ir.schema.yaml) | `relations[].strength`、`on_delete` |
| Capability IR schema | 关系强度与删除行为字段（与 registry `schema_extensions` 对齐） |

本 draft **不**修改上述规范正文或 schema。

---

## 8. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 1 | 无新 MUST；省略 `strength` ≡ `lookup` |
| Level 2 | MUST 实现 §6.0–6.5；golden：`kernel.relation.ownership_strength`；`pattern.master_detail` 依赖强度投影 |
| Level 3 | 继承 Level 2；reparenting / soft-delete 组合仍 Unspecified |

测试计划见 §10。

---

## 9. Migration

| 来源 | 策略 |
|------|------|
| 现有 L1 BIR（无 strength） | 零修改；全部视为 `lookup` |
| quote-to-cash normalized IR | 已写 `strength: master_detail` 于头行 collection → **零修改**；Expand 须补齐 detail 回指强度（conformance 已期望 `OrderLine.order.strength`） |
| 仅 Pattern、无 strength 的草案 BIR | Expand 写入强度；或 Validate 要求显式/可推导 |
| 误将 `Product`/`Contact` 挂 Pattern `lookup` | **不**由本 RFC 自动改写；示例清理另 PR（见 §11） |

BIR `version`：引入本语义的规范版本建议为 MINOR bump（与权限族同波次 Level 2）；旧骨架 BIR 无 strength 字段，无需破坏性迁移 Pass。

---

## 10. Test Plan

### 10.1 Golden（quote-to-cash）

| 断言 | expect |
|------|--------|
| `Quote.lines.strength` | `master_detail` |
| `OrderLine.order.strength` | `master_detail`（Expand 配对） |
| `SalesOrder` / `Invoice` 同行结构 | 同左 |
| 非头行弱引用（若声明） | `lookup` 或缺省 |

Manifest：[conformance/level-2/quote-to-cash/manifest.yaml](../../conformance/level-2/quote-to-cash/manifest.yaml) 条目 `kernel.relation.ownership_strength`。

### 10.2 Negative tests

| Case | expect diagnostic |
|------|-------------------|
| 同关系显式 `lookup` + `master-detail` Pattern | `PAT-CONFLICT-001` |
| collection=`master_detail` 而回指 reference=`lookup`（Expand 后仍不一致） | `PAT-CONFLICT-001` |
| `strength: lookup` 且 `on_delete: cascade`（默认空间） | Validate 拒绝或 warning→error（accept 时锁级别） |
| `controlled_by_parent` 挂在非 `master_detail` 关系上 | 拒绝（与 RFC-0002 对齐） |

### 10.3 Artifacts

- Manifest：`kernel.relation.ownership_strength`、`pattern.master_detail`
- 可执行 runner：**Unspecified** 直至 Level 2 Expand Pass 与 schema 落地

---

## 11. Open Questions（out of scope）

| ID | 问题 | 归属 |
|----|------|------|
| — | 受限聚合的增量维护、函数表与路径边界 | Expression RFC（门控谓词由本 RFC 锁死） |
| — | detail reparenting（改挂 master） | master-detail Pattern / 后续短 RFC |
| — | 级联删除 × soft-delete × audit-log × document-flow 顺序 | 各 Pattern 组合 RFC |
| — | BIR/CapIR JSON Schema 字段精确定义 | accept 后实现 PR |
| — | Q2C 等示例误用 Pattern `lookup` 于业务主数据 | 示例清理 PR |
| X3 | ownership 是否 Kernel 内建 | appendix-b |
| — | L3-C 运行时语义细节 | [RFC-0002](RFC-0002-permission-propagation-and-crosscuts.md)（依赖本 RFC 强度位落地） |

---

## 12. Decision Request

请审查方确认：

1. **采纳 Alternative A**（Kernel `strength: lookup | master_detail` + Pattern Expand；缺省 `lookup`；双端配对；删除空间与门控如表）；
2. **拒绝 B**（Pattern-only）与 **C**（L2 多值强度）；
3. 本 RFC `draft → review`；accept 后将 §6 提升为 [02-kernel.md](../../spec/02-kernel.md) 规范性文本，并扩展 schema / Expand。

**推荐意见：** Accept A。与 SF-03、双轴 Pattern 文档、quote-to-cash IR 及 RFC-0002 L3-C 前置依赖一致。
