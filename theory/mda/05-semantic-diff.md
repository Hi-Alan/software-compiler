# 05 — 语义模型差异化（Semantic Model Differencing）

> **优先级**：P2（多人协作场景出现后）｜ **关联**：`spec/08-versioning-and-evolution.md §7`、`theory/BOSE.md` 推论 3（变更的分类）、`examples/quote-to-cash/business.ir.yaml`（可 diff 文本）
> **草案标注**：以下草拟片段待 RFC 裁决，MUST NOT 反向定义规范语义。

---

## 1. MDA 原貌（精确引用）

EMF Compare 等工具研究的是**语义级模型差异**，而非文本级：

- **语义 merge**：两个团队分别加了 `Entity C`，应合并而非冲突。
- **重命名检测**：`Entity Client → Customer` 的正确追溯，而非"删旧建新"。
- **冲突检测**：两个变更对同一 IR 元素有矛盾主张。

语义 diff 的前提是"模型是结构化对象"，而非"模型是一坨文本"——这正是 BIR 作为 YAML 文本已经具备、但还停留在文本层的优势。

---

## 2. 项目现状锚点（已核实）

- BIR 是 YAML 文本，天然可被 `git diff` 比对（`theory/README.md` 反复强调"可 diff、可版本化"）。
- `spec/08-versioning-and-evolution.md §7` **已预留**语义 diff 的位置，但明确标注：

  > **Unspecified in this version：** 标准 diff 格式与 merge 语义。

- BOSE 推论 3 已把变更分为业务 / 模式 / 呈现 / 技术四类——语义 diff 是"业务变更"可被精确描述的基础。
- `examples/quote-to-cash/business.ir.yaml` 是 Level 1 可编译 IR，可作为语义 diff 的基准样本。

---

## 3. 缺口

1. **只有文本 diff，没有语义 diff**：`git diff` 看不出"这是 Entity 重命名"还是"删一建一"，也做不了"两分支各加一个 Entity 应合并"。
2. **重命名检测缺失**：改了 `Entity.name`（PascalCase 全局唯一）会被当成破坏性删除+新增。
3. **§7 的 Unspecified 未填**：规范预留了位置，但格式与 merge 语义仍是空白。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：在 `spec/08 §7` 补**标准语义 diff 格式 + merge 语义**，并提供 `scc diff` 子命令（或 `internal/bir` 的 diff 包）。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 定义 BIR 语义 diff 格式（实体/字段/关系级增删改 + 重命名） | `spec/08-versioning-and-evolution.md §7` | 格式含 `op: add|remove|rename|modify` + `path: Entity.Field` |
| 定义语义 merge 规则（同加 Entity 合并、矛盾主张报错） | `spec/08 §7` | 两分支各加 `Entity C` → 合并；矛盾约束 → 冲突错误 |
| 提供 `scc diff` 子命令 | `cmd/scc`（新增）、`internal/bir`（diff 包） | 输出语义 diff YAML，可被 CI 消费 |
| 重命名检测（基于 `Entity.name` 稳定 id + label 相似度） | `internal/bir` diff 包 | `Client → Customer` 识别为 rename 而非 del+add |

---

## 5. 草拟片段（B：待 RFC 裁决）

### B.1 语义 diff 格式（草案，填 `spec/08 §7`）

```yaml
# 草案：scc diff 输出格式（语义级，非文本级）
diff:
  - op: rename
    kind: entity
    from: Client
    to: Customer
    reason: "name 改变；字段集合 95% 重合"
  - op: add
    kind: entity
    path: Invoice
  - op: modify
    kind: field
    path: Customer.level
    change: values            # enum 增项
    from: [normal, vip]
    to:   [normal, vip, enterprise]
  - op: conflict
    kind: constraint
    path: SalesOrder.grand_total
    left:  "grand_total == lines.map(l, l.line_total).sum()"
    right: "grand_total >= 0"
    note: "两分支对同一字段有矛盾约束 → 需人工裁决"
```

### B.2 merge 规则（草案）

| 规则 | 语义 |
|------|------|
| 两分支各 `add` 同名 `Entity` | 合并字段/关系集合（语义 merge） |
| 一分支 `rename`、另一分支 `modify` 同实体 | 应用 rename 后再 modify |
| 两分支对同一 `constraint` 有不同 `expression` | `conflict`，报人工裁决（不静默取舍） |
| `remove` 与 `modify` 同元素 | `conflict`（被删元素不可改） |

### B.3 `scc diff` 入口草图（草案，不改现有）

```go
// 草案：cmd/scc diff 子命令
// scc diff <dirA> <dirB> -o diff.yaml
func runDiff(a, b string) (*BIRDiff, error) {
    da, _ := bir.LoadFromDir(a)
    db, _ := bir.LoadFromDir(b)
    return bir.SemanticDiff(da, db) // 基于 Entity.name 稳定 id
}
```

---

## 6. 关联 RFC / 规范章节

- `spec/08-versioning-and-evolution.md §7`（语义 diff 位置已预留，待填）
- `theory/BOSE.md` 推论 3（变更分类，业务 diff 是精确变更描述的基础）
- `examples/quote-to-cash/business.ir.yaml`（可 diff 基准样本）
- 上游思想：`theory/MDA-Legacy.md §5`
