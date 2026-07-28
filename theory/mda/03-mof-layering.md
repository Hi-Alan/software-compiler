# 03 — MOF 四层元建模纪律 → Kernel 准入判定

> **优先级**：P1 ｜ **关联**：`theory/BM-SPEC.md §2` / `§2.1` / `§4.4`、`spec/02-kernel.md §1`、`theory/README.md §3`（健康度信号 2）
> **草案标注**：§5 的判定模板为 **operational 落地件**，可直接套用；将其接入 `spec/08 §4.2` 作为强制附件仍待 RFC 裁决。本文档 MUST NOT 反向定义规范语义。

---

## 1. MDA 原貌（精确引用）

MOF（Meta-Object Facility）的核心洞见是**分层自反**：每一层严格定义"什么是合法的模型"。

| MOF 层 | 含义 |
|---------|------|
| M3（元元模型） | 定义元模型的语法 |
| M2（元模型） | 定义模型的语法 |
| M1（模型） | 具体业务定义 |
| M0（实例） | 运行时数据 |

MOF 的关键纪律是 **M2 与 M1 的严格分离**——哪些概念是"定义模型的语法"（进 M2），哪些是"用模型表达的实例"（进 M1）。UML 的失败原因之一，正是不断往元模型（M2）里加概念，导致元模型无限膨胀、模型不可互换。

---

## 2. 项目现状锚点（已核实 —— 本项目已暗合，缺"判定工具"）

本项目的四层语言架构**就是 MOF 四层的同构物**（`theory/BM-SPEC.md §2`）：

| MOF 层 | 项目对应 |
|---------|---------|
| M3（元元模型） | YAML Schema（`schemas/business.ir.schema.yaml`） |
| M2（元模型 / Kernel） | BM Spec / Kernel（Entity, Field, Relation, Pattern） |
| M1（模型） | `examples/crm/` 等业务 BIR |
| M0（实例） | 编译产物的数据库行 |

而且项目**已经制度化了 MOF 的"M2/M1 分离"纪律**：

- `theory/BM-SPEC.md §2.1`：「任何新概念想进 Kernel，必须先证明它无法作为 Pattern 表达。」
- `spec/02-kernel.md §1` 规范化要求：「任何新概念欲进入 Kernel，MUST 先通过 RFC 证明其无法作为 Pattern 表达。」
- `theory/BM-SPEC.md §4.4` + `spec/08-versioning-and-evolution.md §4`：Kernel 变更 MUST 走 RFC，附语料证据 + "为什么不能是 Pattern"论证。
- `theory/README.md §3` 健康度信号 2：「Kernel 概念数增速是体系健康度信号……每接新项目就要加 Kernel 概念 = 分层失守。」

---

## 3. 缺口

纪律**已写进规范**，但此前缺少一个**可操作的判定模板**——当有人提 RFC 要把概念 X 进 Kernel 时，没有一份固定的"M2 还是 M1？"检查清单逼他走完 MDA 的反退化流程。RFC-0005（属主强度）走通了一次，但其模板未沉淀为通用件。→ **该缺口已在 §5 以可操作模板补上**（决策流 + 裁决输出块 + RFC-0005 走查范例）；剩余待办是把模板**固化为 RFC 必填项并接入 `spec/08 §4.2`**（见 §4 提案，本次范围仅限本文档，未实施）。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：把"M2/M1 判定"固化为 **Kernel 准入 RFC 模板**，作为 `spec/08 §4.2` RFC 文档要求的强制附件。每当有 Kernel 新概念 RFC，MUST 填写该模板。

> **本次进展**：模板本身已落地于 §5（决策流 B.1 + 裁决输出块 B.1.2 + RFC-0005 走查范例 B.2），可直接套用；将其设为 `spec/08 §4.2` 强制附件属下列落地动作，本次范围仅限本文档，**未改动 `spec/08`**。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 在 `spec/08-versioning-and-evolution.md §4.2` 的 RFC 要求表中，增加"M2/M1 判定模板（必填）" | `spec/08-versioning-and-evolution.md` | 新增 Kernel RFC 缺该模板 → 流程拒绝 |
| 模板提供"为什么不能是 Pattern"的逐项判定（参数化？组合？正交？） | 模板文件（建议 `docs/rfcs/_kernel-admission.md` 或 §4.2 内嵌） | 模板含 ≥3 条强制否定项，全部通过才算 M2 |
| 模板关联健康度信号 2（Kernel 概念增速） | `theory/README.md §3` | RFC accepted 后更新信号基线 |

---

## 5. 可操作判定模板（B：operational；spec/08 接线待 RFC）

### B.1 Kernel 准入判定模板（决策流，operational）

> **用法**：从 `START` 顺序过 Gate 1→4。任一道 Gate 命中「是」即路由到对应结论并 `STOP`；四道全过才得「进 M2」资格。结论共 5 类（B.1.1）。

```
START  提案概念 X：拟进层 M2（Kernel）／ 主张作 Pattern 参数

Gate 1 ── 参数化？
  问：X 能否表达为「既有 Pattern 的新参数」？
  ├─ 是 → 路由【退回 Pattern 参数】→ STOP
  └─ 否 → 继续 ↓

Gate 2 ── 组合？
  问：X 能否表达为「既有 Pattern 的组合」（POEA §4）？
  ├─ 是 → 路由【退回组合】→ STOP
  └─ 否 → 继续 ↓

Gate 3 ── 普适？
  问：X 是否「跨领域普适」（语料 universal / convergent），而非单系统特有？
  ├─ 否 → 路由【退回 Escape / 企业私有库】→ STOP
  └─ 是 → 继续 ↓

Gate 4 ── 结构？
  问：X 是否「改变编译管线的结构」（而非仅是数据）？
  ├─ 否 → 路由【退回数据扩展：Pattern / FieldType】→ STOP
  └─ 是 → 继续 ↓

ALL PASS → 路由【进 M2（Kernel）】→ 仍须 RFC（§4.2）+ 语料计数 + 健康度信号（README §3）基线评估
```

#### B.1.1 路由结论表

| 路由结论 | 命中条件 | 后续动作 |
|----------|----------|----------|
| 退回 Pattern 参数 | G1 为「是」 | 在既有 Pattern 定义加参数，不开 Kernel 概念 |
| 退回组合 | G2 为「是」 | 用 POEA §4 正交组合表达，不开 Kernel 概念 |
| 退回 Escape / 企业私有库 | G3 为「否」 | 进 Escape / 企业私有扩展，不进 Kernel |
| 退回数据扩展 | G4 为「否」 | 用 Pattern / FieldType 扩展表达（仅数据变化） |
| **进 M2（Kernel）** | 四 Gate 全过 | 走 RFC（§4.2）+ 语料计数 + 健康度信号评估 |

#### B.1.2 裁决输出块（RFC 必填骨架）

```markdown
# Kernel 准入裁决（MDA MOF 纪律落地件）
提案概念：__________
路由结论：☐ 进 M2  ☐ 退回 Pattern 参数  ☐ 退回组合  ☐ 退回 Escape  ☐ 退回数据扩展

逐 Gate 记录：
  G1 参数化：☐ 能 → 路由____   ☐ 否
  G2 组合：  ☐ 能 → 路由____   ☐ 否
  G3 普适：  ☐ 否 → 路由____   ☐ 是
  G4 结构：  ☐ 否 → 路由____   ☐ 是

论证摘要：__________
语料证据计数：__________（编号 + 强度；不得声称完备）
健康度信号影响（README §3）：Kernel 概念数 +__；Escape 占比 Δ __
反退化护栏：若未来发现可作 Pattern，回退路径 __________
```

### B.2 走查范例：RFC-0005 属主强度（accepted，跨 M2/M1 细粒度路由）

> 目的：演示同一 RFC 内**非全有全无**的路由——概念的一部分进 M2，另一部分退回 Pattern。

提案概念：引用边属主语义（`strength: lookup | master_detail`）。

| Gate | 判定 | 路由 |
|------|------|------|
| G1 参数化 | **拆分**：强属主「图像」（级联删除、行序、父引用必填）可由 `master-detail` Pattern 的 Expand 投影表达 → 这部分【退回 Pattern】；但「这条边是弱还是强」这一**跨层公共谓词**无法作为某单一 Pattern 的私有参数而不泄漏到 Expression 受限聚合门控、L3-C 权限门控、字典入站引用 → 谓词本身为「否」 | 图像→Pattern；谓词继续 ↓ |
| G2 组合 | 否——强度是贯穿引用边的正交轴，不是 Pattern 组合问题 | 继续 ↓ |
| G3 普适 | 是——SF-03（strong 二分）、EN-04 / DL-04（convergent 头行） | 继续 ↓ |
| G4 结构 | 是——`strength` 是 Kernel `EdgeCarrier` 位，门控级联投影、受限聚合、L3-C；编译期可判定 `PAT-CONFLICT-001` / `KERN-REL-001` | 继续 ↓ |
| ALL PASS | — | **进 M2（但细粒度）** |

**裁决（细粒度）：**

- 最小 `strength` 位 + `on_delete` 合法空间 → **进 M2**（02-kernel §2.5 `EdgeCarrier`）；
- 强属主「图像」（行序、级联、父引用必填）→ **退回 Pattern** `master-detail` Expand（M1）。

这正是 MOF「M2/M1 分离」纪律的细粒度落实：**只在 Kernel 放跨层公共谓词，把「形状/行为」留给 M1 的 Pattern**。它也修正一种常见误读——属主强度并非「没进 Kernel」，而是「仅最小谓词进 Kernel」，其余退回 Pattern。

### B.3 `spec/08 §4.2` RFC 要求表增量（落地提案，本次未实施）

> 本文件范围仅交付上述可操作模板（B.1 / B.1.2 / B.2）。将其设为 RFC 必填项并接入 `spec/08 §4.2` 属 §4 的后续提案，**本次未改动 `spec/08`**。

```text
| 节 | 内容 |
|----|------|
| Summary | 一句话变更摘要 |
| Motivation | 解决什么问题 |
| M2-or-M1 | **必填**：Kernel 准入判定模板结论（见 §5 B.1 / B.1.2 裁决输出块） |  ← 落地时新增
| Corpus evidence | 语料编号 + 证据强度 |
| Alternatives | 至少两种方案与 trade-off |
| Pattern vs Kernel | 若进 Kernel，论证「无法作为 Pattern」 |
| Spec impact | 影响的规范章节 |
| Conformance impact | 影响哪个 Level |
| Migration | 对现有 BIR 的迁移策略 |
| Test plan | golden / conformance 用例 |
```

---

## 6. 关联 RFC / 规范章节

- `theory/BM-SPEC.md §2.1`（"先证伪 Pattern 才进 Kernel"，已有）
- `spec/02-kernel.md §1`（规范化准入要求，已有）
- `spec/08-versioning-and-evolution.md §4`（RFC 流程；判定模板已在 §5 交付，待接入 §4.2 必填项）
- `theory/README.md §3`（健康度信号 2：Kernel 概念增速）
- 既有范例：`docs/rfcs/RFC-0005-relation-ownership-strength.md`（属主强度**细粒度**落地：最小 `strength` 谓词进 Kernel，强属主「图像」留 `master-detail` Pattern；走查见 §5 B.2）
- 上游思想：`theory/MDA-Legacy.md §3`
