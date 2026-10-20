# 08 — Versioning and Evolution

> **Status:** Normative  
> **Version:** 0.3.0-rc.1

---

## 1. Purpose

本章规定 BM Spec 与 BIR 的版本格式、兼容性契约、迁移规则、RFC 流程与弃用策略。从第一天建立演进纪律，避免 MDA 式「再往元模型加一个概念」的循环。

---

## 2. Version Format

### 2.1 BM Spec 版本

BM Spec 采用语义化版本 `MAJOR.MINOR.PATCH`；候选发布使用 SemVer 预发布后缀 `-rc.N`：

```
0.2.0-rc.1       # 当前：Level 1/2 release candidate
1.0.0            # 首个声称稳定的 Level 1 规范
```

|  bump | 含义 |
|-------|------|
| MAJOR | 不兼容的语义变更或移除 |
| MINOR | 向后兼容的功能增加 |
| PATCH | 澄清、勘误、非语义编辑 |

### 2.2 BIR 版本字段

BIR MUST 在**文档根级**携带 `version` 字段（与 `app`、`entities` 同级；**不在** `App` 对象内）：

```yaml
version: "0.1"
app:
  name: crm
  title: CRM
entities: []
```

**BIR 版本 grammar：** `MAJOR.MINOR`（两位数字段，例如 `"0.1"`、`"1.0"`）。与 BM Spec 的 `MAJOR.MINOR.PATCH`（§2.1）不同；BIR 不要求 PATCH 段。

Schema 伴随物：[schemas/business.ir.schema.yaml](../schemas/business.ir.schema.yaml)（`required: [version, app, entities]`）。

**Normative requirement：** 编译器 MUST 拒绝无法识别的 MAJOR 版本，或执行 documented 迁移 Pass。

---

## 3. Compatibility

### 3.1 向后兼容

| 规则 | 级别 |
|------|------|
| 新版本 BM Spec 的 MINOR 升级 MUST 能读取旧 MINOR 的 BIR | MUST |
| 新版本编译器 MUST 提供 `BIR(vN) → BIR(vN+1)` 迁移 Pass，或声明无法自动迁移 | MUST |
| 破坏性变更 MUST 递增 MAJOR | MUST |

### 3.2 Schema 与正文

[schemas/business.ir.schema.yaml](../schemas/business.ir.schema.yaml) 是 BIR 序列化的伴随物。Schema 变更 MUST 与 BM Spec 版本同步发布，且 MUST NOT 领先于规范正文定义新语义。

---

## 4. RFC Process

### 4.1 何时需要 RFC

以下变更 MUST 走 RFC：

1. Kernel 新概念（02-kernel）；
2. 新 Pattern 入库或现有 Pattern 的不兼容参数变更（03-patterns）；
3. Expression 语法或语义变更（04-expressions）；
4. Capability / Action 语义变更（05）；
5. Conformance Level 内容定义（07）；
6. [appendix-b-open-decisions.md](appendix-b-open-decisions.md) 中登记的任何开放决策。

### 4.2 RFC 文档要求

RFC MUST 包含：

| 节 | 内容 |
|----|------|
| Summary | 一句话变更摘要 |
| Motivation | 解决什么问题 |
| Corpus evidence | 语料编号 + 证据强度；**不得**声称语料完备 |
| Alternatives | 至少两种方案与 trade-off |
| Pattern vs Kernel | 若进 Kernel，论证「无法作为 Pattern」 |
| Spec impact | 影响的规范章节 |
| Conformance impact | 影响哪个 Level |
| Migration | 对现有 BIR 的迁移策略 |
| Test plan | golden / conformance 用例 |

**Normative landing（`accepted` → `implemented`）：**

1. 当 RFC 状态升为 **`implemented`** 时，该 RFC 所定义的 **Normative requirement MUST 已全部写入** [本目录 `spec/`](README.md) 对应章节（及被纳入的 Level Profile）；`docs/rfcs/` 中的 RFC **MUST NOT** 再作为与 `spec/` **并列的第二份现行法律**。
2. RFC 内原 **Normative Text / Spec Impact 提议段** SHOULD 改为 **Informative**：简短摘要 + 指向 `spec/` 具体小节（例如：「已落地，见 [02-kernel.md §2.5.1](02-kernel.md)」）。
3. 动机、语料、Alternatives、Decision Record **MAY** 保留在 RFC 中作为决策档案。
4. 落点登记见 [docs/rfcs/README.md §规范落点台账](../docs/rfcs/README.md)。

### 4.3 RFC 状态

```
draft → review → accepted → implemented → superseded
```

RFC 编号格式：`RFC-NNNN`（四位数字，仓库内自增）。登记处：[appendix-b-open-decisions.md](appendix-b-open-decisions.md)。

物理路径：**[docs/rfcs/](../docs/rfcs/README.md)**（文件名 `RFC-NNNN-<kebab-title>.md`）。

---

## 5. Deprecation

| 规则 | 级别 |
|------|------|
| 弃用构造 MUST 至少保留一个 MINOR 周期的 warning | MUST |
| 弃用 MUST 在规范正文中标注 `Deprecated since spec X.Y.Z` | MUST |
| 移除 MUST 递增 MAJOR | MUST |

弃用提示 **MUST** 使用已注册码族或条款号（`warning` 级），**MUST NOT** 引用未登记码位；`DEPR-*` 是未分配占位记号，登记前不得引用（见 [06-processing-and-diagnostics.md §5.3.6](06-processing-and-diagnostics.md)）。

---

## 6. Kernel 变更纪律

**Normative requirement（重申）：** Kernel 概念数增速是体系健康度信号（[theory/BM-SPEC.md §5](../theory/BM-SPEC.md) 信号 2）。每接新项目就要加 Kernel 概念 = 分层失守。

Kernel RFC MUST 附带：

- 语料证据计数；
- 「为什么不能是 Pattern」论证；
- 对模型外扩展占比的影响评估。

---

## 7. Relationship to Business Diff

BIR 版本化使 **业务 diff** 成为可能（[theory/BCT.md §4](../theory/BCT.md)）：两份 BIR 的差异即业务变更的精确描述。迁移 Pass 与普通 Pass 同型：`Pass : IR → IR`。

**Unspecified in this version：** 标准 diff 格式与 merge 语义。

---

## 8. Traceability

| 主题 | 链接 |
|------|------|
| 演进机制设计 | [theory/BM-SPEC.md §4.4](../theory/BM-SPEC.md) |
| 健康度信号 | [theory/BM-SPEC.md §5](../theory/BM-SPEC.md) |
| BCT 版本化 | [theory/BCT.md §4](../theory/BCT.md) |
| 开放决策 | [appendix-b-open-decisions.md](appendix-b-open-decisions.md) |

详见 [appendix-a-traceability.md](appendix-a-traceability.md).
