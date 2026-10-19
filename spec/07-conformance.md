# 07 — Conformance

> **Status:** Normative  
> **Version:** 0.3.0-rc.1

---

## 1. Purpose

本章定义 **Conformance Level**（一致性级别）的声明方式、级别结构与符合性判定原则。本版本固定 Level 1/2 Core；每个 Level 的唯一能力边界以对应 Profile 为准。

设计依据：[theory/BM-SPEC.md §4.3](../theory/BM-SPEC.md)。

---

## 2. Conformance Declaration

实现（编译器、验证器、编辑器等）若要声称符合 BM Spec，MUST 公开声明：

```yaml
conformance:
  spec_version: "0.3.0-rc.1"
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
| **Level 1** | Kernel 元模型 + `crud` Pattern | **Normative RC** — 见 [Level 1 Profile](level-1-profile.md) |
| **Level 2** | + master-detail + 标量 CEL + lifecycle + ownership/RBAC | **Normative RC** — 见 [Level 2 Profile](level-2-profile.md) |
| **Level 3** | + approval（自由 workflow 图不入库；见 [RFC-0004](../docs/rfcs/RFC-0004-workflow-bir-boundary.md)）+ 数据/分析族 + Capability Registry | **Unspecified in this version** |

**Informative note（后续版本候选，非 Level 2 Core 要求）：**

- 字段类型扩展 — **已于 0.3.0 规范**（[RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)）
- 多对多、关系属主强度、唯一约束、display 声明
- Expression 层（含 master-detail 门控聚合）
- 权限族：ownership / org-scope / rbac / field-security / **sharing**（G10）
- 权限组合代数中 ownership/rbac-wide 的单调 OR 子集已纳入 Level 2 Core；其它 grant 源延后。
- RFC-0002 的权限传导、L3-P/L3-C 与 WSB 未被当前 Profile 纳入。
- lifecycle + master-detail + lookup + tree

来源：[corpus/inventory.md §6.1](../corpus/inventory.md)。

**Informative note（Level 3 候选）：**

- approval（BPF 中间层参数）
- sequence、document-flow、snapshot、multi-company
- G2 动作机制、Capability Registry
- reporting 的**交叉表 / 财年 / 层级**（本代 reporting 仅运营统计面，见 [RFC-0018](../docs/rfcs/RFC-0018-reporting-metrics-breakdown.md) §范围边界；归 S7a）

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

---

## 9. 当前不可表达与待指定 owner（D-47 登记）

> 本节是**登记**，不增加任何 Level Profile 的符合性要求；列入项在获得新裁决与
> 唯一落点之前，声明层写不出、编译器也不得据其报「已支持」。

### 9.1 Presentation / Formatting owner 待指定（D-20）

**Presentation / Formatting 的 owner 本代待指定**（不立项 widget registry）。
下列**格式类能力**列入「当前不可表达」，不得为它们新增 BIR / Pattern 声明位：

- 复数 / 性别形态；
- 千分位与数字格式；
- 日期格式本地化；
- RTL。

结构标签 i18n 仍按 [RFC-0007](../docs/rfcs/RFC-0007-i18n-localization.md) 归 Presentation 层；
内容 i18n 的 `localized_string` 不受本节影响（见 [02-kernel.md §2.4](02-kernel.md)）。

### 9.2 事件半边 RFC 的输入（D-27）

后续**事件半边（event half）** RFC 的输入 MUST 至少包含下列三项；缺任一项，
该 RFC 视为输入不完备、不得进入裁决：

1. **悬空清单**——已声明、但当前无执行载体的项；
2. **归属变更留痕**——ownership 变更的审计轨迹要求；
3. **非变迁触发登记**——不是由 lifecycle 变迁触发的累计 / 事件触发点。

本节只登记输入要求，不定义事件半边的语义或诊断码。

### 9.3 Endpoint 合并语义的 defer（D-12）

下列两项在本代**不定义合并语义**，不得由实现自行发明规则；需要时须先经 RFC 裁决：

1. **嵌套子资源路径**——父路径段的锚定与受控子资源名闭集（当前父段是自由字符串）；
2. **多源态同名动作**——同一个 `action` 名由多个来源 / 多个状态主张时的合并语义。
