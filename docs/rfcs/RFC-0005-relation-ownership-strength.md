# RFC-0005: Relation Ownership Strength (Lookup vs Master-Detail)

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Created** | 2026-07-26 |
| **Accepted** | 2026-07-26 |
| **Closes** | X2 ([appendix-b](../../spec/appendix-b-open-decisions.md#6b-x2--关系属主强度)) |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §2.5（Relation）；门控引用 [03-patterns.md](../../spec/03-patterns.md)、[04-expressions.md](../../spec/04-expressions.md) |
| **Conformance** | Level 2 |
| **Reference case** | [examples/quote-to-cash](../../examples/quote-to-cash/README.md)；[`business.ir.normalized.yaml`](../../examples/quote-to-cash/business.ir.normalized.yaml) |

---

## 1. Summary

在 Kernel 引用边上引入属主强度位 **`strength ∈ { lookup, master_detail }`**：`lookup` 为弱引用（缺省）；`master_detail` 为强属主。`Field.type = reference` 与 `Relation.type = reference` **同型**承载 `strength` / `on_delete`。强属主「图像」（父引用必填、行序、删除策略）由 Pattern `master-detail` Expand 投影；字典 Pattern `lookup` 与边强度 `lookup` 为正交双轴。聚合门控与 L3-C（`controlled_by_parent`）仅对 `master_detail` 开放。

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

路径解析：`Quote.lines` ∈ `relations[]`；`OrderLine.order` ∈ `fields[]` 且 `type: reference`——二者同为 EdgeCarrier（§6.0）。

---

## 4. Alternatives

### A. Kernel strength bit + Pattern Expand（采纳）

```
EdgeCarrier ::= {
  name, target,
  strength?: ownership_strength,   # omit → lookup
  on_delete?: delete_behavior,     # 合法空间依 strength 约束
  ...
}
# 附着于 Relation（任意 relation_kind）或 Field（仅 type = reference）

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

属主强度是 **引用边元模型位**，不是新 Pattern：

| 问题 | 为何进 Kernel |
|------|----------------|
| 「这条边是弱还是强？」 | 跨 Pattern / Expression / 权限门控的公共谓词；无法由单一 Pattern 私有参数表达而不泄漏到其他层 |
| 强属主图像（行序、级联、父引用） | 仍属 Pattern `master-detail` Expand——Kernel **不**内建「子表」实体形状 |
| 字典可维护性 | Pattern `lookup`；与强度 `lookup` **同名不同轴** |

**为什么不能只是 Pattern：** 若强度仅存在于 `master-detail` 参数空间，则未挂该 Pattern 的弱引用、字典入站引用、以及 Expression「可否聚合」均无统一 IR 形状；Target 只能启发式猜测，违反「不定死则口径漂移」。

**Escape 影响：** 本 RFC 不增加 Escape 面。越界需求（跨 Lookup 聚合、自由 reparent、软删与级联交错）继续走 Declared Function / Target 扩展，而非放宽强度枚举（对齐 SF-14 教训）。

**X3（ownership 是否 Kernel 内建）不在范围。** 记录 Owner 公理与关系属主强度正交。

---

## 6. Normative Text — 已收口（Informative）

> **Status:** Informative（决策档案）。**已落地，见 [spec/02-kernel.md](../../spec/02-kernel.md) §2.5.1**
> （Level 2 MUST）。本节不再构成第二份 MUST；与 spec 正文不一致时以 spec 为准——
> 尤其 `delete_behavior` 取值与自引用 `reparent` 以 §2.5.1 为准（RFC-0013 草案的修订方向已先在 spec 反映）。

| 原小节 | 决策要点 | 规范落点 |
|--------|----------|----------|
| §6.0 Abstract semantics | `strength ∈ {lookup, master_detail}`；Field(`type=reference`) 与 Relation 同为 EdgeCarrier；缺省 `lookup` | spec/02 §2.5.1 |
| §6.1 Defaults | 省略 `strength` ≡ `lookup`；显式 `master_detail` 无配套强属主图像 → `PAT-003` | spec/02 §2.5.1 |
| §6.2 Delete behavior space | `on_delete` 合法空间随 `strength` 门控；越界 → `KERN-REL-001` | spec/02 §2.5.1（含自引用 `reparent`） |
| §6.3 Pairing and Expand | `master-detail` Expand 双端标 `master_detail` 并投影 `on_delete`；两端不一致 → `PAT-CONFLICT-001` | spec/02 §2.5.1 |
| §6.4 Dual axis | Pattern `lookup`（字典）与边强度 `lookup`（弱引用）正交 | spec/02 §2.5.1 |
| §6.5 Capability gates | 受限聚合与 L3-C 仅对 `master_detail` 开放 | spec/02 §2.5.1；04 / RFC-0002 |
| §6.6 Diagnostics | 四码条件（`KERN-REL-001` 在 02 §5；`PAT-*` 见 03 §5） | spec/02 §2.5.1 / §5 |

完整规范性文本：[spec/02-kernel.md §2.5.1](../../spec/02-kernel.md)。

---

## 7. Spec Impact

| 文档 | accept 动作 |
|------|-------------|
| [02-kernel.md](../../spec/02-kernel.md) §2.5 / §3 / §5 | 填入 §6；状态 → Specified（Level 2） |
| [03-patterns.md](../../spec/03-patterns.md) | master-detail / lookup 行引用本 RFC；互斥与 Expand 依赖强度位 |
| [04-expressions.md](../../spec/04-expressions.md) | 聚合门控「仅 master_detail」引用本 RFC（增量细则仍 Unspecified） |
| [appendix-a-traceability.md](../../spec/appendix-a-traceability.md) | `kernel.relation.ownership_strength` → specified |
| [appendix-b](../../spec/appendix-b-open-decisions.md) | X2 → RFC accepted / Specified |
| [`schemas/business.ir.schema.yaml`](../../schemas/business.ir.schema.yaml) | `strength`、`on_delete`（Field.reference 与 Relation）— **implemented** 波次 |
| Capability IR schema | 同左（与 registry `schema_extensions` 对齐）— **implemented** 波次 |

---

## 8. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 1 | 无新 MUST；省略 `strength` ≡ `lookup` |
| Level 2 | MUST 实现 [spec/02 §2.5.1](../../spec/02-kernel.md)（本 RFC §6 已改为 Informative 指针）；golden：`kernel.relation.ownership_strength`；`pattern.master_detail` 依赖强度投影 |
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
| `Quote.lines.strength` | `master_detail`（`relations[]`） |
| `OrderLine.order.strength` | `master_detail`（`fields[].type: reference`；Expand 配对） |
| `SalesOrder` / `Invoice` 同行结构 | 同左 |
| 非头行弱引用（若声明） | `lookup` 或缺省 |

Manifest：[conformance/level-2/quote-to-cash/manifest.yaml](../../conformance/level-2/quote-to-cash/manifest.yaml) 条目 `kernel.relation.ownership_strength`。

### 10.2 Negative tests

| Case | expect diagnostic |
|------|-------------------|
| 同关系显式 `lookup` + `master-detail` Pattern | `PAT-CONFLICT-001` |
| collection=`master_detail` 而回指 reference=`lookup`（Expand 后仍不一致） | `PAT-CONFLICT-001` |
| `strength: lookup` 且 `on_delete: cascade` | `KERN-REL-001` |
| 显式 `strength: master_detail` 无配套强属主图像 | `PAT-003` |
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
| — | BIR/CapIR JSON Schema 字段精确定义 | implemented 波次 |
| — | Q2C 等示例误用 Pattern `lookup` 于业务主数据 | 示例清理 PR |
| X3 | ownership 是否 Kernel 内建 | appendix-b |
| — | L3-C 运行时语义细节 | [RFC-0002](RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`；依赖本 RFC 强度位落地） |

---

## 12. Decision Record

**裁决（2026-07-26）：**

1. **Accept Alternative A**（Kernel EdgeCarrier `strength: lookup | master_detail` + Pattern Expand；缺省 `lookup`；`Field.type=reference` 与 `Relation.type=reference` 同型；双端配对；删除空间与门控如表）；
2. **Reject B**（Pattern-only）与 **C**（L2 多值强度）作为 Level 2 默认；
3. 诊断锁定：`PAT-CONFLICT-001`（强度冲突/双端不一致）、`PAT-003`（裸 `master_detail` 无图像）、`KERN-REL-001`（非法 `on_delete`）；
4. 本 RFC `draft → accepted`；§6 提升为 [02-kernel.md](../../spec/02-kernel.md) §2.5 规范性文本。

**理由：** quote-to-cash 已按该模型建模；与 SF-03 / 双轴 Pattern 文档对齐；统一 Field/Relation 载体使 `OrderLine.order.strength` golden 可判定；为 RFC-0002 L3-C 提供机器可读门控谓词。
