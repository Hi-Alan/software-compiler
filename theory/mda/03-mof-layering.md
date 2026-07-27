# 03 — MOF 四层元建模纪律 → Kernel 准入判定

> **优先级**：P1 ｜ **关联**：`theory/BM-SPEC.md §2` / `§2.1` / `§4.4`、`spec/02-kernel.md §1`、`theory/README.md §3`（健康度信号 2）
> **草案标注**：以下草拟片段待 RFC 裁决，MUST NOT 反向定义规范语义。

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

纪律**已写进规范**，但缺少一个**可操作的判定模板**——当有人提 RFC 要把概念 X 进 Kernel 时，没有一份固定的"M2 还是 M1？"检查清单逼他走完 MDA 的反退化流程。RFC-0005（属主强度）走通了一次，但其模板未沉淀为通用件。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：把"M2/M1 判定"固化为 **Kernel 准入 RFC 模板**，作为 `spec/08 §4.2` RFC 文档要求的强制附件。每当有 Kernel 新概念 RFC，MUST 填写该模板。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 在 `spec/08-versioning-and-evolution.md §4.2` 的 RFC 要求表中，增加"M2/M1 判定模板（必填）" | `spec/08-versioning-and-evolution.md` | 新增 Kernel RFC 缺该模板 → 流程拒绝 |
| 模板提供"为什么不能是 Pattern"的逐项判定（参数化？组合？正交？） | 模板文件（建议 `docs/rfcs/_kernel-admission.md` 或 §4.2 内嵌） | 模板含 ≥3 条强制否定项，全部通过才算 M2 |
| 模板关联健康度信号 2（Kernel 概念增速） | `theory/README.md §3` | RFC accepted 后更新信号基线 |

---

## 5. 草拟片段（B：待 RFC 裁决）

### B.1 Kernel 准入 RFC 模板（草案，挂 `spec/08 §4.2`）

```markdown
# Kernel 准入判定模板（MDA MOF 纪律落地件）

提案概念：__________
拟进层：M2（Kernel） ／ 主张作 Pattern 参数

## 必填否定项（全部为"否"方可进 M2）
1. 该概念能否表达为**既有 Pattern 的新参数**？
   □ 能 → 退回 Pattern 层，不进 Kernel（例：属主强度进了 `strength` 参数 + RFC-0005，而非新 Kernel 概念）
   □ 否 → 继续
2. 该概念能否表达为**既有 Pattern 的组合**？
   □ 能 → 退回组合（POEA §4），不进 Kernel
   □ 否 → 继续
3. 该概念是否**跨领域普适**（语料 universal / convergent），而非单系统特有？
   □ 否 → 属 Escape / 企业私有库，不进 Kernel
   □ 是 → 继续
4. 该概念是否**改变编译管线的结构**（而非仅是数据）？
   □ 否 → 属数据，进 Pattern/FieldType 扩展
   □ 是 → 才有资格进 M2

## 语料证据计数：__________（编号 + 强度）
## 对 Escape 占比的影响评估：__________
## 反退化护栏：若未来发现可作 Pattern，回退路径 __________
```

### B.2 `spec/08 §4.2` RFC 要求表增量（草案）

```text
| 节 | 内容 |
|----|------|
| Summary | 一句话变更摘要 |
| Motivation | 解决什么问题 |
| M2-or-M1 | **必填**：Kernel 准入判定模板结论（见 _kernel-admission） |  ← 新增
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
- `spec/08-versioning-and-evolution.md §4`（RFC 流程，待补模板）
- `theory/README.md §3`（健康度信号 2：Kernel 概念增速）
- 既有范例：`docs/rfcs/RFC-0005-relation-ownership-strength.md`（属主强度以参数 + RFC 落地，而非新 Kernel 概念）
- 上游思想：`theory/MDA-Legacy.md §3`
