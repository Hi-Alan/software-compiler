# 08 — 模型转换编排与组合 → Pattern 组合代数系统化

> **优先级**：P1 ｜ **关联**：`theory/POEA.md §4`（组合代数）、`docs/rfcs/RFC-0001-permission-composition-algebra.md`（`accepted`）、`docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md`（`accepted`）、`internal/pattern/registry.go`（`mergeCapabilities`）
> **草案标注**：以下草拟片段待 RFC 裁决，MUST NOT 反向定义规范语义。

---

## 1. MDA 原貌（精确引用）

MDA 对"如何组合多个模型转换"有大量研究，归纳为三类：

- **外部组合（External / Sequential）**：`T1 ; T2`——转换串联，对应本项目的 Pass 管线。
- **内部组合（Internal / Parallel）**：同一个源同时触发多个转换规则——对应多 Pattern 同驻一个实体。
- **高阶转换（Higher-order）**：一个转换接收另一个转换的规约并产出新转换——对应 Pattern 本身作为 meta-transformation 的角色。

MDA 的关键教训是：组合若没有系统化的冲突检测，就会退化为"不可预测的模板堆叠"。

---

## 2. 项目现状锚点（已核实）

组合代数在本项目**已有四规则 + 两个 accepted RFC**：

- `theory/POEA.md §4` 定义四条组合规则：① 展开有序（结构→流程→权限→协作/数据/分析）；② 交互显式化（两 Pattern 对同一 IR 构造有主张时须有显式交互规则）；③ 冲突即错误（无交互规则可解 = 编译错误）；④ 不变量合取。
- `docs/rfcs/RFC-0001-permission-composition-algebra.md`（`accepted`）：权限组合代数——monotone relaxation + OR of grants；`effective = State ∧ WSB ∧ allowed_grants`。
- `docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md`（`accepted`）：传播横切纪律——L3-P ↔ L3-C 互斥；WSB 只能收紧；禁止 Pattern 名 `sra`。
- `internal/pattern/registry.go` 的 `mergeCapabilities` 已实现机械合并（去重 Endpoints/APIs/Pages/Relations），但**是追加而非冲突检测**。

---

## 3. 缺口

1. **冲突检测是"逐 Pattern 手写"，不是系统化**：`mergeCapabilities` 只 `appendUnique`，真正的冲突判定（如 approval×crud 的 update 权限收窄）散落在各 Pattern 的 Expand 逻辑里，没有一份"冲突矩阵"。
2. **MDA 的三类组合未显式映射**：外部/内部/高阶在本项目分别对应 Pass 管线 / 多 Pattern 同驻 / Pattern 作 meta-transformation，但仅 POEA §4 文字提及，未形成可机器检查的代数。
3. **高阶转换未定义**："Pattern 本身作为转换生成转换"（如 master-detail 的 `child` 参数生成子实体的展开）已在使用，但其 meta-transformation 性质未形式化，难以推导"改一个参数会影响哪些展开"。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：把 POEA §4 的四规则 + RFC-0001/0002 的权限代数，沉淀为一份**可机器检查的冲突矩阵与组合检查器**，挂在 `ExpandEntity`（`registry.go`）的合并之后。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 定义 Pattern 交互矩阵（主张 × 主张 → 解决规则） | `theory/POEA.md §4` + 新 `docs/rfcs/` 或 `spec/03-patterns.md` | 任意两 Pattern 组合都有显式交互规则或"冲突即错误"判定 |
| `ExpandEntity` 合并后跑冲突检查 | `internal/pattern/registry.go`（`mergeCapabilities` 之后） | 无交互规则的冲突主张 → `PAT-CONFLICT-*` 错误 |
| 形式化"高阶转换"影响推导 | `theory/POEA.md §4` | master-detail `child` 参数变更可推导影响子实体展开 |

---

## 5. 草拟片段（B：待 RFC 裁决）

### B.1 Pattern 交互矩阵（草案，对应 POEA §4 规则 ②）

```yaml
# 草案：组合冲突矩阵（机器可查）
# 行/列 = Pattern 名；单元格 = 交互解决规则
composition_matrix:
  - pair: [approval, crud]
    conflict: "approval 冻结 edit 时 crud.update 主张冲突"
    resolution: "when state in frozen_states: crud.update := denied"
    code: PAT-CONFLICT-approval-crud
  - pair: [org-scope, ownership]
    conflict: "两者都收窄读集"
    resolution: "read_set = ownership ∩ org_scope (monotone relaxation, RFC-0001)"
  - pair: [permission_propagation, master-detail]
    conflict: "传播需 parent 边"
    resolution: "MUST NOT 同驻无 master_detail parent (RFC-0002 L3-P↔L3-C 互斥)"
  - pair: [X, Y]   # 任意未列对
    resolution: "无交互规则 → 编译错误 PAT-CONFLICT-unknown"
```

### B.2 组合检查器草图（草案，挂 `registry.go`）

```go
// 草案：ExpandEntity 合并后调用冲突检查
func (r *Registry) ExpandEntity(entity HostEntity, patterns []PatternRef) (*capir.EntityCapabilities, error) {
    merged, err := r.expandAndMerge(entity, patterns) // 现有逻辑
    if err != nil { return nil, err }
    if err := checkComposition(merged, patterns); err != nil {
        return nil, err // PAT-CONFLICT-* 错误
    }
    return merged, nil
}

// checkComposition 查交互矩阵；未列对且主张冲突 → 错误
func checkComposition(merged *capir.EntityCapabilities, pats []PatternRef) error
```

### B.3 conformance 用例（草案）

```yaml
  - id: comp.conflict_approval_crud_freeze
    expect: "crud.update 在 approval frozen_states 下被收窄为 denied"
    spec: theory/POEA.md#4-composition
  - id: comp.unknown_pair_is_error
    expect: "两 Pattern 无交互规则且主张冲突 → PAT-CONFLICT-unknown"
    spec: theory/POEA.md#4-composition
```

---

## 6. 关联 RFC / 规范章节

- `theory/POEA.md §4`（组合代数，已有）
- `docs/rfcs/RFC-0001-permission-composition-algebra.md`（`accepted`，已有）
- `docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md`（`accepted`，已有）
- `internal/pattern/registry.go`（`mergeCapabilities`，待补检查）
- 上游思想：`theory/MDA-Legacy.md §8`
