# 07 — 领域本体建模（ODM）→ Domain DSL 设计输入

> **优先级**：P2（未来阶段，Domain DSL 尚未实现）｜ **关联**：`theory/POEA.md §3`（分类学）、`theory/BOSE.md` 公理二（半衰期）、`theory/BM-SPEC.md §1.5`（产品不变 vs 企业个性化）
> **草案标注**：本篇是 Domain DSL 的**设计输入草案**，待未来 RFC 裁决，MUST NOT 反向定义规范语义。

---

## 1. MDA 原貌（精确引用）

ODM（Ontology Definition Metamodel）把 OWL/RDF 本体论与 MOF 元建模结合，提供：

- **概念分类学（Taxonomy）**：`Customer` 是 `Organization` 的子类型还是独立概念？
- **等价性声明**：不同业务部门对同一概念的不同命名如何映射（如"客户"vs"客商"）。
- **属性继承**：若两个 Entity 共享相同 Field 集合，如何声明而不重复？

ODM 本质是"比模型更高层、更稳定的抽象"——它描述**领域本身的结构**，而非某个系统的业务模型。

---

## 2. 项目现状锚点（已核实）

Domain DSL 在本项目**尚未实现**，但有清晰的衔接位：

- `theory/POEA.md §3` 已有 **Pattern 分类学**（六族：结构/流程/权限/协作/数据/分析）——这是"可复用构件"的分类，还不是"领域概念本体"。
- `theory/BOSE.md` 公理二（业务知识半衰期远长于技术）为 Domain DSL 提供哲学基础：领域本体比 Business Model 更稳定。
- `theory/BM-SPEC.md §1.5` 已区分"产品不变"vs"企业个性化"——Domain DSL 恰好是"跨企业共享的领域不变知识"的承载层。
- `spec/02-kernel.md §2.2` 的 `Entity` 已是 M1 模型；Domain DSL 对应其上的 M1.5（领域层）。

---

## 3. 缺口**

1. **没有领域层**：当前 `Entity` 直接表达业务模型，缺一层"跨系统共享的领域本体"（如"组织/人员/商品"的通用分类与等价映射）。
2. **等价性未表达**：两个业务系统对"客户"的不同命名（`Customer` / `Client` / `客商`）无法声明等价、无法自动映射。
3. **属性继承未形式化**：多个 Entity 共享字段集合时只能重复写，没有 ODM 式继承。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：把 Domain DSL 设计为 **Business Model 之上的更高、更稳定抽象层**（领域本体），通过"继承 / 等价映射"降低每个新系统的建模成本。它**不进 Kernel**（那是 M2），而是 M1 与具体 BIR 之间的"领域层"。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 定义 Domain DSL 形态（概念 / 分类 / 等价 / 继承） | 未来 `spec/` 新增章节或 `theory/` 设计文档 | 一份领域本体可声明，并被 ≥2 个 BIR 复用 |
| 等价映射（跨系统命名归一） | Domain DSL + 编译器映射 Pass | `Client` ↔ `Customer` 可声明等价，BIR 引用归一 |
| 属性继承（共享字段集合上提） | Domain DSL | 两个 Entity 共享字段可继承而非重复写 |

---

## 5. 草拟片段（B：待 RFC 裁决）

### B.1 Domain DSL 形态（草案）

```yaml
# 草案：领域层（位于 Kernel 与具体 BIR 之间）
# 不进 Kernel（M2）；是 M1 之上的领域本体
domain: crm-ontology
concepts:
  - name: Party                 # 顶层领域概念
    taxonomy: [Organization, Person]   # 子类型（ODM Taxonomy）
  - name: Customer
    is_a: Party                         # 属性继承（ODM）
    equivalence:                        # 跨系统等价映射（ODM Equivalence）
      - system: erp-x
        name: 客商
      - system: legacy-crm
        name: Client
    fields:                            # 共享字段上提，BIR 继承而非重写
      - { name: name, type: string, required: true }
      - { name: credit_score, type: integer }
```

### B.2 BIR 引用领域层（草案）

```yaml
# 草案：具体 BIR 继承领域概念，而非从零声明
entities:
  - name: Customer
    derives_from: crm-ontology.Customer   # 继承字段 + 等价映射
    fields:
      - { name: level, type: enum, values: [normal, vip] }  # 仅补领域未覆盖的
    patterns: [crud]
```

> 说明：`derives_from` 是草案字段；它把"领域不变知识"从"企业个性化 BIR"中分离，对齐 `BM-SPEC §1.5` 的双姿态纪律。

### B.3 映射 Pass 草图（草案）

```go
// 草案：Domain DSL → BIR 的领域层 Lower（未来）
// 把 derives_from 解析为具体字段 + 等价归一
func ResolveDomain(e bir.Entity, dom *Domain) (bir.Entity, error) {
    base, ok := dom.Lookup(e.DerivesFrom)
    if !ok { return e, nil }
    e.Fields = appendUniqueFields(base.Fields, e.Fields) // 继承
    return e, nil
}
```

---

## 6. 关联 RFC / 规范章节

- `theory/POEA.md §3`（Pattern 分类学，已有——领域层在其之上）
- `theory/BOSE.md` 公理二（半衰期：领域本体比 BIR 更稳定）
- `theory/BM-SPEC.md §1.5`（产品不变 vs 企业个性化；Domain DSL 承载"跨企业共享不变"）
- `spec/02-kernel.md §2.2`（`Entity` 是 M1；Domain DSL 是 M1.5 领域层，不进 M2/Kernel）
- 上游思想：`theory/MDA-Legacy.md §7`
