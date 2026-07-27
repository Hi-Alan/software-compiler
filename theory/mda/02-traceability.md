# 02 — 模型追溯性（Traceability）→ IR 溯源元数据

> **优先级**：P0 ｜ **关联**：`spec/appendix-a-traceability.md`、`examples/quote-to-cash/traceability.yaml`、`docs/patterns/document-flow.md`（`trace_field`）、`internal/pass/lower.go`
> **草案标注**：以下草拟片段待 RFC 裁决，MUST NOT 反向定义规范语义。

---

## 1. MDA 原貌（精确引用）

ATL（ATLAS Transformation Language）的关键设计：**每次模型转换自动产生追溯链接（trace links）**，记录源元素到目标元素的映射。EMF 进一步把 trace 提升为一等模型（Trace Model）。

MDA 的经验是：当 PSM（对应本项目 Target IR）中某个产物报错时，能回溯到是 PIM（对应 Business IR）的哪个元素产生的——这是诊断、审计、变更影响分析的基础设施。

---

## 2. 项目现状锚点（已核实 —— 本项目已部分实现！）

**重要发现：本项目的追溯性不是空白，而是"两层都有、唯独 IR 节点缺 provenance"。**

- **规范级追溯矩阵已存在**：`spec/appendix-a-traceability.md` 定义了 `concept_id / spec_section / spec_status / corpus / rfc / schema / test` 的矩阵格式。
- **案例级追溯索引已存在**：`examples/quote-to-cash/traceability.yaml` 把每个概念映射到语料编号 + 规范章节 + 测试路径（如 `kernel.relation.ownership_strength` → `SF-03, EN-04` → `conformance/level-2/quote-to-cash/manifest.yaml`）。
- **实例级溯源 Pattern 已存在**：`docs/patterns/document-flow.md` 已实现 `trace_field` 机制——单据派生时（`Quote → SalesOrder → Invoice`），`source_quote` / `source_order` 字段记录溯源；`conformance/level-3/quote-to-cash/manifest.yaml` 已用 `trace_field: source_quote`。
- **编译期已落盘诊断**：`docs/mvp/compile-pipeline-intro.md` §6 的 `output/ir/diagnostics.json` 是结构化编译诊断的输出位置。

**真正的缺口在 IR 结构与诊断的 provenance（见下节）。**

---

## 3. 缺口

1. **IR 节点无 provenance 字段**：`internal/bir/types.go` 的 `Entity` / `Field`、`internal/capir/types.go` 的 `EntityCapabilities` / `EndpointCap` / `PageCap`、`internal/tir/*` 类型，都**没有**可选的 `source` 溯源元数据。Lower 在 `internal/pass/lower.go` 投影时把 BIR 信息"展平"成 Target IR，但**不携带"我来自哪个 BIR 字段"的引用**。
2. **诊断不可溯源**：当 `buildValidation` 生成某个字段约束报错时，`diagnostics.json` 无法指出它对应 BIR 的哪个 `Field` / 哪条 `Constraint`。
3. **`trace_field` 仅限 document-flow**：它是"实例级"的业务溯源（运行时数据指向源单），不是"编译期"的产物溯源（生成代码指向模型元素）。两者互补，但后者尚未有机制。

> 一句话：本项目有**规范→语料**的追溯和**实例→源单**的追溯，独缺**生成产物→模型元素**的编译期追溯。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：在 IR 节点类型上增加**可选的 `source` provenance 元数据**（仅用于诊断，不影响编译确定性），并在 Lower 投影时把 BIR 来源一路带进 Target IR；`diagnostics.json` 的每条记录携带 `source_ref`。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 定义 `SourceRef` 结构并挂到关键 IR 节点 | `internal/bir/types.go`、`internal/capir/types.go`、`internal/tir/*` | 新增字段为 `omitempty`，缺省不影响现有 golden（确定性不变） |
| Lower 投影时填充 `SourceRef` | `internal/pass/lower.go`（`buildTable`/`buildResource`/`projectPage`/`buildValidation`） | 生成的 `tir.Column` 携带 `Field: "name"`（已有 `Field` 字段！）延伸出 `SourceEntity`/`SourceField` |
| 诊断携带 `source_ref` | `output/ir/diagnostics.json` 格式 | 一条校验错误能指出 BIR 的 `Entity.Field` |
| 把 `document-flow` 的 `trace_field` 抽象为通用 `trace` 能力 | `docs/patterns/document-flow.md` + 新 Pattern 或泛化到 relation | 任意"副本/派生"关系可声明溯源字段 |

---

## 5. 草拟片段（B：待 RFC 裁决）

### B.1 `SourceRef` 结构（草案，三个 IR 层同构）

```go
// 草案：编译期溯源元数据。仅诊断用，omitempty，不影响确定性重编译。
// internal/bir/types.go
type SourceRef struct {
    Entity string `yaml:"entity,omitempty"` // 起源实体，如 "SalesOrder"
    Field  string `yaml:"field,omitempty"`  // 起源字段，如 "grand_total"
    Path   string `yaml:"path,omitempty"`   // 可定位到源 YAML 的 entity.field
}

// 在 Entity / Field 上追加（不影响现有字段）：
type Field struct {
    // ... 现有字段 ...
    Source *SourceRef `yaml:"source,omitempty"`
}
```

```go
// 草案：capir / tir 同级追加 SourceRef（Lower 投影时填入）
// internal/capir/types.go —— EndpointCap / PageCap 增加：
type EndpointCap struct {
    // ... 现有字段 ...
    Source *SourceRef `yaml:"source,omitempty"`
}
```

### B.2 Lower 投影填充溯源（草案，改动 `internal/pass/lower.go`）

```go
// 草案：buildTable 中为每列附带 SourceRef
func buildTable(e bir.Entity, enr *Enrichment, searchField string) tir.Table {
    t := tir.Table{Name: enr.TableFor(e.Name)}
    for _, f := range e.Fields {
        col := tir.Column{
            Name:  enr.ColumnFor(e.Name, f.Name),
            Field: f.Name,
            Source: &tir.SourceRef{Entity: e.Name, Field: f.Name, Path: e.Name + "." + f.Name},
        }
        // ...
    }
    return t
}
```

> 注：`tir.Column` 已有 `Field` 字段（`lower.go` 中 `Column{Name, Type, Field}`），`SourceRef` 是其溯源强化，不破坏现有 golden。

### B.3 诊断格式（草案，`output/ir/diagnostics.json`）

```yaml
# 草案：诊断条目携带 source_ref
- code: KERN-009
  severity: error
  message: 字段类型非法
  source_ref:
    entity: SalesOrder
    field: grand_total
    path: SalesOrder.grand_total
```

### B.4 conformance 用例（草案，追加到 `conformance/level-2/quote-to-cash/manifest.yaml`）

```yaml
  # --- Traceability (IR provenance) ---
  - id: trace.ir_provenance_lowered_column
    expect: "backend.ir.yaml 的 columns[].source.field == 对应 BIR 字段名"
    spec: spec/appendix-a-traceability.md#1-matrix-format
    notes: Lower 投影须保留溯源；缺失 source 视为诊断降级
```

---

## 6. 关联 RFC / 规范章节

- `spec/appendix-a-traceability.md`（规范级矩阵，已有）
- `examples/quote-to-cash/traceability.yaml` + `conformance/level-3/quote-to-cash/manifest.yaml`（`trace_field`，已有）
- `docs/patterns/document-flow.md`（实例级溯源 Pattern，已有，可泛化）
- `internal/pass/lower.go`（投影落点，待改）
- 上游思想：`theory/MDA-Legacy.md` §2
