# 07 — Conformance

> **Status:** Normative  
> **Version:** 0.2.0-draft

---

## 1. Purpose

本章定义 **Conformance Level**（一致性级别）的声明方式、级别结构与符合性判定原则。首版 **只固定级别结构**，不承诺 Level 2/3 的具体语义内容——各层能力的 MUST/MAY 子集见 02–06 各章 Conformance 节。

设计依据：[theory/BM-SPEC.md §4.3](../theory/BM-SPEC.md)。

---

## 2. Conformance Declaration

实现（编译器、验证器、编辑器等）若要声称符合 BM Spec，MUST 公开声明：

```yaml
conformance:
  spec_version: "0.1.0-draft"       # 或后续正式版本号
  level: 1                         # 1 | 2 | 3
  extensions: []                   # 非标准扩展列表，见 §5
```

**Normative requirement：**

- 声明 Level N 的实现 MUST 满足 Level 1..N 的全部 MUST 要求；
- 不得声称符合未在 BM Spec 中定义的能力（即使语料中有证据）；
- 不得将 MVP 实现细节（如仅支持 YAML 输入）隐含为 Level 1 要求，除非本章或下层章节显式写入。

---

## 3. Level Structure

```mermaid
flowchart TD
    L1["Level 1<br/>Kernel + crud"]
    L2["Level 2<br/>+ Expression + 权限族 + lifecycle"]
    L3["Level 3<br/>+ approval + ActionRule/Capability + 数据/分析族 + Capability Registry"]

    L1 --> L2 --> L3
```

| Level | 设计意图（informative） | 本版本规范状态 |
|-------|------------------------|---------------|
| **Level 1** | Kernel 元模型 + `crud` Pattern；即当前 MVP 目标 | **Specified draft** — 见 [Level 1 Profile](level-1-profile.md)、02、03、06 |
| **Level 2** | + master-detail + 标量 CEL + lifecycle + ownership/RBAC | **Specified draft** — 见 [Level 2 Profile](level-2-profile.md) |
| **Level 3** | + approval（自由 workflow 图不入库；见 [RFC-0004](../docs/rfcs/RFC-0004-workflow-bir-boundary.md)）+ 数据/分析族 + Capability Registry | **Unspecified in this version** |

**Informative note（语料驱动的 Level 2 候选，非规范要求）：**

- 字段类型扩展（Money、复合类型）
- 多对多、关系属主强度、唯一约束、display 声明
- Expression 层（含 master-detail 门控聚合）
- 权限族：ownership / org-scope / rbac / field-security / **sharing**（G10）
- **权限组合代数：** [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md)（`accepted`）— Level 2 MUST：monotone relaxation + OR of grants；见 [03-patterns §3.2.1](03-patterns.md)
- **权限传导与横切纪律：** [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`）— Level 2 MUST：L3-P/L3-C 互斥、WSB 只能收紧、禁止 `sra` Pattern；见 [03-patterns §3.2.2](03-patterns.md)；Expand 仍 Unspecified
- lifecycle + master-detail + lookup + tree

来源：[corpus/inventory.md §6.1](../corpus/inventory.md)。

**Informative note（Level 3 候选）：**

- approval（BPF 中间层参数）
- sequence、document-flow、snapshot、multi-company
- G2 动作机制、Capability Registry

来源：[corpus/inventory.md §6.2](../corpus/inventory.md)。

---

## 4. Conformance Testing

### 4.1 原则

符合性判定 MUST 依赖 **可执行测试**，而非 implementer 自述。规范文档说人话，**golden 测试套件才是仲裁者**（[theory/BM-SPEC.md §4.2](../theory/BM-SPEC.md)）。

### 4.2 测试套件结构（目标形态）

```
conformance/
  level-1/
    quote-to-cash/             # L1 positive goldens
      input/business.ir.yaml   # 同步 examples/quote-to-cash/business.ir.yaml
      expected/
        business.ir.normalized.yaml
        capability.ir.yaml
        backend.ir.yaml
        frontend.ir.yaml
        diagnostics.json
    negative/                  # error diagnostics
    warnings/                  # non-fatal diagnostics
  level-2/
    quote-to-cash/
      manifest.yaml         # source_model + source_ir (normalized)
  level-3/
    quote-to-cash/
      manifest.yaml
```

参考实现通过 `scc conformance --level all` 累计执行 Level 1/2 全部门槛；CRM 回归资产位于
[testdata/crm/](../testdata/crm/)，规范套件位于
[conformance/level-1/](../conformance/level-1/)。

Quote-to-Cash 制品分层见 [examples/quote-to-cash/README.md](../examples/quote-to-cash/README.md)：`business.model.yaml` / `business.ir.yaml` / `business.ir.normalized.yaml`。

### 4.3 测试类型

| 类型 | 判定 |
|------|------|
| **Well-formedness** | 输入 BIR → 期望 error/warning 集合 |
| **Expansion** | 输入 BIR → 期望展开后 IR 快照 |
| **Projection** | 输入 BIR → 期望 Target IR 或产物断言（L2 语义保持） |
| **Determinism** | 同一输入两次编译 → 输出等价 |

Level 1 参考套件 MUST 能由仓库测试命令执行；发布形式与跨实现分发协议
**Unspecified in this version**。

---

## 5. Extensions

实现 MAY 声明超出 BM Spec 的 **extensions**，但 MUST：

1. 在 `conformance.extensions` 中列出名空间与文档链接；
2. MUST NOT 与标准构造冲突或 silent 覆盖标准语义；
3. MUST NOT 使用与标准相同的构造名表达不同语义。

扩展域示例（均需 RFC 后才可进入标准）：G13 实体继承、G14 时态模型。

---

## 6. Relationship to Correctness Levels

BM Spec Conformance Level 与 [theory/BCT.md §3](../theory/BCT.md) 正确性分级的关系：

| BCT 级别 | 与 Conformance 的关系 |
|---------|----------------------|
| L1 结构正确 | Level 1 的最低要求 |
| L2 语义保持 | Level 2+ 引入 Expression/权限后 MUST 追求 |
| L3 行为等价 | 跨 Target 实现的可选声明，非 BM Spec 强制 |

---

## 7. Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `CONF-001` | error | 实现声称 Level N 但未通过 level-N 套件 |
| `CONF-002` | warning | 使用了未声明的 extension |

---

## 8. Traceability

| 主题 | 链接 |
|------|------|
| 分级设计 | [theory/BM-SPEC.md §4.3](../theory/BM-SPEC.md) |
| 语料建议 | [corpus/inventory.md §6](../corpus/inventory.md) |
| MVP 验证标准 | [docs/mvp/ir-mvp.md §验证标准](../docs/mvp/ir-mvp.md) |
| golden 雏形 | testdata/crm/, conformance/level-1/quote-to-cash/ |

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。
