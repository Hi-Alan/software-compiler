# 06 — Processing and Diagnostics

> **Status:** Normative  
> **Version:** 0.2.0-rc.1

---

## 1. Purpose

本章规定 Business Model 的抽象处理阶段、Pass 分类、确定性要求与诊断聚合规则。规范不要求特定实现语言或 Pass 数量，但 MUST 支持等价的语义行为。

编译管线上下文：[theory/BCT.md §2.2](../theory/BCT.md)。MVP 实现：[docs/mvp/ir-mvp.md](../docs/mvp/ir-mvp.md)。

---

## 2. Processing Phases

### 2.1 规范内处理（BM Spec 范围）

以下阶段在 Validate 输出之前 MUST 可等价实现：

```mermaid
flowchart TD
    IN["Input"]
    N["Normalize"]
    E["Expand"]
    V["Validate"]
    OUT["Well-formed BIR + Diagnostics"]

    IN --> N --> E --> V --> OUT
```

| 阶段 | Pass 类型 | 职责 |
|------|----------|------|
| **Normalize** | Normalize | 补全缺省、统一形态；MUST NOT 改变已显式指定的语义 |
| **Expand** | Expand | Pattern 展开为 IR 构造；MUST 确定性 |
| **Validate** | Validate | 良构性 + 不变量；产出 Diagnostics |

### 2.2 规范外处理（BCT 范围，informative）

| 阶段 | 职责 | 规范引用 |
|------|------|---------|
| **Lower** | BIR → Target IR（Backend + Frontend 初稿） | BCT §2 |
| **Presentation Lower** | Presentation Spec + BIR 符号表 → overlay Frontend Target IR | [PRESENTATION.md](../theory/PRESENTATION.md) §3 |
| **Render** | Target IR → Code | BCT §2.4 |

Lower / Render 的输入 MUST 是通过 Validate 的 BIR（或有明确 documented 的 warning 容忍策略）。Presentation Lower 的输入另须为通过校验的 Presentation Spec（若存在）；PS **不在** BM Spec 规范性范围内。参考实现接线状态见 [appendix-b X6](appendix-b-open-decisions.md#7-x6--presentation-spec-接线与-conformance)。

---

## 3. Pass 纪律

| 规则 | 级别 |
|------|------|
| 每个 Pass MUST 单一职责 | MUST |
| Pass 之间 MUST 仅通过 IR 通信，禁止旁路全局可变状态 | MUST |
| Pass MUST 可独立启用/禁用（用于调试） | SHOULD |
| Expand Pass MUST 可重复执行且结果等价（幂等） | MUST |
| AI 驱动的 Pass（若有）输出 MUST 经确定性 Validate | MUST — 见 AAC |

Pass 类型形式化：[theory/BCT.md §2.2](../theory/BCT.md)。

---

## 4. Determinism

**Normative requirement：**

> 对同一输入 BIR、同一 BM Spec 版本、同一 PatternRegistry 与 CapabilityRegistry 快照，`Normalize → Expand → Validate` 的输出 MUST 确定性等价。

「确定性等价」定义：

1. 输出 BIR 的语义内容相同（序列化顺序 MAY 不同，但 canonical 序列化 MUST 一致——canonical 格式 **Unspecified in this version**）；
2. Diagnostics 集合相同（顺序 MAY 不同）。

**Informative note：** 参考实现使用 golden file 回归（[testdata/crm/](../testdata/crm/)）。

---

## 5. Diagnostics

### 5.1 格式

诊断 MUST 符合 [00-conventions.md §6](00-conventions.md)。

### 5.2 聚合规则

| 规则 | 级别 |
|------|------|
| 存在 `severity: error` 时，编译 MUST NOT 产出声称 valid 的 BIR | MUST |
| `warning` 存在时，编译 MAY 继续；实现 MUST 在文档中声明行为 | MUST |
| 同一 location 上多条 diagnostic SHOULD 合并展示 | SHOULD |

### 5.3 诊断码命名空间

| 前缀 | 章节 |
|------|------|
| `KERN-*` | [02-kernel.md](02-kernel.md) |
| `PAT-*` | [03-patterns.md](03-patterns.md) |
| `EXPR-*` | [04-expressions.md](04-expressions.md) |
| `CAP-*`, `ACT-*` | [05-actions-and-capabilities.md](05-actions-and-capabilities.md) |
| `PROC-*` | 本章（处理阶段通用） |

| Code | Severity | Condition |
|------|----------|-----------|
| `PROC-001` | error | 输入 IR 版本不受支持 |
| `PROC-002` | error | Pass 管线配置无效 |
| `PROC-003` | warning | Normalize 补全了缺省值（informative） |
| `PROC-004` | error | 输入序列化非法、包含未知字段或多个 YAML document |

---

## 6. Examples

**Example（Informative）— MVP 管线：**

```
Business IR (YAML)
  → NormalizePass
  → RelationPass
  → ExpandPass            # Pattern Registry → Capability IR（参考实现已实现 crud）
  → LowerToTargetPass     # BIR + Enrichment + Capability IR → Target IR
  → Renderer
```

参考实现（MVP）已提供独立 Expand Pass（[`internal/pass/expand.go`](../internal/pass/expand.go)）与 Capability IR（[`internal/capir/`](../internal/capir/)）；Level 1 conformance golden 仍仲裁 Lower 投影（Target IR），Expand 输出 golden 见 [`testdata/crm/capability.ir.yaml`](../testdata/crm/capability.ir.yaml)。

**Level 1 要求：** 实现 MUST 提供与 `Normalize → Validate → Expand` 等价的阶段，
并通过 [Level 1 Profile](level-1-profile.md) 的 diagnostics、Capability IR golden 与
确定性门槛。实现内部函数边界可以不同，但不得省略任何可观察语义。

---

## 7. Conformance

### 7.1 Target IR provenance (`PROC-TRACE-001`)

Any Level 1 or Level 2 implementation that emits Target IR MUST attach a
non-empty source reference to every derived table, column, resource, relation,
endpoint, constraint, menu, page, page field/column, and API node. A diagnostic
MUST carry a source reference whenever the originating Business IR element is
known. Missing provenance is a conformance failure. Concrete field names are an
implementation serialization choice; the observable mapping MUST identify the
originating Entity, Field, Relation, Pattern, or Presentation element.

This requirement is normative. Appendix A only indexes its evidence.

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| Normalize + 良构诊断（Validate 等价） | MUST（可为内嵌，见上豁免） | MUST（独立或等价） | MUST |
| Expand（crud） | MUST（可等价分阶段） | MUST | MUST |
| 确定性 | MUST | MUST | MUST |
| 完整 Pattern Expand | — | **Unspecified** | **Unspecified** |
| Capability 加载与校验 | — | — | **Unspecified** |

---

## 8. Traceability

| 主题 | 链接 |
|------|------|
| Pass 架构 | [theory/BCT.md §2.2](../theory/BCT.md) |
| 确定性 / golden | [theory/BCT.md §3](../theory/BCT.md), testdata/crm/ |
| MVP 管线 | [docs/mvp/ir-mvp.md](../docs/mvp/ir-mvp.md) |
| 执行序反面教训 | SN-30, appendix-b G2 |

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。
