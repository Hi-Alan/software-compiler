# MDA 遗产：可落地建议集

> 本目录是 [`../MDA-Legacy.md`](../MDA-Legacy.md) 的**可执行化展开**：把原文 9 条借鉴线索，逐条锚定到本项目的真实文件 / 章节 / 字段，并给出**可落地的草拟片段**（schema 字段增量、Go 签名、RFC 草稿、conformance 用例）。
>
> 思想谱系定位见 [`../README.md`](../README.md) §2.2；原单篇论述见 [`../MDA-Legacy.md`](../MDA-Legacy.md)。
>
> **草案标注**：本目录所有草拟片段一律标注「待 RFC 裁决」，且 MUST NOT 反向定义规范语义（遵循 [`../../spec/README.md`](../../spec/README.md) §2.3：schema 与草案是伴随物，规范正文是语义来源）。

---

## 1. 九条线索 → 文档映射

| # | MDA 借鉴点 | 文档 | 优先级 | 当前状态 | 本文动作 |
|---|-----------|------|--------|---------|---------|
| 1 | Expression 层（选定 CEL） | [01-ocl-expression.md](01-ocl-expression.md) | **P0** | 已有 Expression 层骨架（`spec/04-expressions.md`），聚合/路径仍 Unspecified | 以 CEL 为表达式语言，OCL 仅作语义参考；闭包用注入函数 |
| 2 | 模型追溯性（trace links） | [02-traceability.md](02-traceability.md) | **P0** | 已有追溯矩阵 + `document-flow` 的 `trace_field`；IR 节点 provenance **（已闭合，MUST 已实现）** | 给 IR 加 `source` 元数据 + 诊断溯源（已实现：`internal/trace`、`internal/tir`、`internal/pass/lower.go`、`internal/bir/validate.go`；不变量测试 `internal/conformance/traceability_test.go`） |
| 3 | MOF 四层元建模纪律 | [03-mof-layering.md](03-mof-layering.md) | **P1** | 已有四层（Kernel/Pattern/Expression/Controlled Extension）+ Kernel RFC 纪律 | 给出「M2 还是 M1」判定模板 |
| 4 | QVT Relations 声明式转换 | [04-qvt-pattern-expansion.md](04-qvt-pattern-expansion.md) | **P1** | Pattern 展开是命令式 Go（`internal/pattern/crud.go`） | 给出 relation 式展开蓝图 |
| 5 | 语义模型差异化（Semantic Diff） | [05-semantic-diff.md](05-semantic-diff.md) | **P2** | `spec/08 §7` 标注 diff/merge 格式 Unspecified | 起草语义 diff 格式 |
| 6 | 可执行 UML（fUML）精确语义 | [06-fuml-workflow.md](06-fuml-workflow.md) | **P2** | 行为边界已定（`docs/rfcs/RFC-0004-workflow-bir-boundary.md`） | 补 token-flow 受限执行语义 |
| 7 | 领域本体建模（ODM） | [07-odm-domain-dsl.md](07-odm-domain-dsl.md) | **P2（未来）** | Domain DSL 未实现；POEA 仅有分类学 | 设计 Domain DSL 输入 |
| 8 | 模型转换编排与组合 | [08-transformation-composition.md](08-transformation-composition.md) | **P1** | POEA §4 已有 4 条组合规则 + RFC-0001/0002 | 系统化冲突检测矩阵 |
| 9 | MDA 失败经验正用 | [09-mda-failures-positive.md](09-mda-failures-positive.md) | **常驻** | README §2.2 已逐条回答 | 反漂移核对表（CI 护栏） |

---

## 2. 优先级与落地节奏

- **P0（近期，Level 2 之前）**：CEL 表达式细化（含注入函数注册表）、IR 追溯性（**已实现，MUST 强制**：TIR 节点携带 `source`、诊断携带 `source_ref`，由 `internal/conformance/traceability_test.go` 守护）。两者都直接服务于"编译错误能溯源到业务字段"与"Expression 层可静态分析"——这是 Level 2 的门槛。
- **P1（Pattern 增多时）**：MOF 纪律模板、QVT 声明式展开、组合代数系统化。服务于 Pattern 库从 1 个（`crud`）长到 20–30 个时的可维护性。
- **P2（多人协作 / 未来阶段）**：语义 diff（协作场景）、fUML（Workflow 行为语义）、ODM（Domain DSL）。服务于团队协作规模与更高层抽象。

---

## 3. 统一文档结构

每篇文档遵循：

1. **MDA 原貌** — 精确引用（规范名 / 核心机制）
2. **项目现状锚点** — 指向真实文件 / 章节 / 字段（已核实）
3. **缺口** — 现状与 MDA 成果的差距
4. **可落地建议 A** — 定位（改哪个文件 / 章节）+ 验收标准
5. **草拟片段 B** — schema 字段增量 / Go 签名 / RFC 草稿 / conformance 用例（标注「待 RFC 裁决」）
6. **关联 RFC / 规范章节**

---

## 4. 与既有资产的关系

- 溯源矩阵：`../../spec/appendix-a-traceability.md`（概念 → 语料 / RFC / schema / test）
- 规范正文：`../../spec/`（02-kernel / 04-expressions / 08-versioning 等）
- 编译实现：`../../internal/bir`、`../../internal/capir`、`../../internal/tir`、`../../internal/pass`、`../../internal/pattern`
- RFC 流程：`../../spec/08-versioning-and-evolution.md` §4；物理路径 `../../docs/rfcs/`
- 一致性测试：`../../testdata/crm`、`../../conformance/level-{1,2,3}/`
