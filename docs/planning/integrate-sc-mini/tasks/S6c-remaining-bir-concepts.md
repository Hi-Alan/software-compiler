# S6c：其余 BIR 概念的 RFC（Scopes、ViaChain、序关系）

- **依赖**：S4（via 深度）、S5b（命名切片的裁决）
- **性质**：只写 RFC，**写完停下等人审**。不写代码
- **审阅**：2026-10-15 owner 批准 [RFC-0022](../../../rfcs/RFC-0022-remaining-bir-concepts.md) 为 `accepted`（D-30）。实现批未派
- **规模**：中

## 背景

sc-mini 的 BIR 有 541 行，父项目的只有 83 行。前面的任务已经把以下概念分流到 Pattern、CEL 或 DP：Metrics、Services、Actions、export、i18n。剩下三个概念需要逐一决定落点，并坚持"薄 BIR、语义来自 Pattern"：

1. **Scopes（命名数据切片）**：`SC/internal/bir/scopes.go`、`validate_scopes.go`。S5b 的 RFC 可能已经裁决过命名切片的落点；如果已裁决，本 RFC 只引用并补齐剩余部分。
2. **ViaChain（跨关系路径）**：`SC/internal/bir/via_chain.go`，深度 4，只允许 many-to-one。它在 dimension、filter、display 中被引用。需要决定：作为 CEL 中的路径表达式，还是作为一个独立的结构化引用类型。考虑到它要编译成 SQL JOIN，按 D-expr 属于多语言投影，倾向结构化引用。
3. **序关系（`must_be_before / must_be_after`）**：sc-mini 中 `Consequent.OtherField` 的这一类约束（`SC/internal/bir/validate_ordering_test.go`）。需要决定：作为闭集谓词的一种 consequent，还是作为 CEL constraint。同时记录 PRES-048 的结论：序关系不能投影到前端。

## 必读

- `../00-decisions.md` §1（D-bir、D-expr）、§4、§7、§8
- `WT/internal/bir/types.go`、`WT/spec/02-kernel.md`
- `WT/internal/expression/`（父项目的 CEL 集成）
- 上面列出的 sc-mini 文件，以及它们的测试
- `reports/S4-A.md`、`reports/S5b-A.md` 中的相关裁决

## 交付物：`WT/docs/rfcs/RFC-00xx-remaining-bir-concepts.md`

每个概念各一节，每节包含：

- sc-mini 中的语义（附测试作为证据）；
- 父项目中已有的相近机制；
- 候选落点：BIR 原语、Pattern 参数、CEL、闭集谓词；
- 裁决和理由，以及拒绝的方案；
- 若被采纳，后续代码任务的验收要点（只列要点，不写代码）。

## 验收

- 3 节都写全；每个裁决都对照了"薄 BIR"和 D-expr 两条原则。
- 不修改任何代码。

## 停止条件

写完后停下等人审。代码任务在获批后另行派发。

## 不做

- 本任务仅输出 RFC，不实现 BIR、CapIR、TIR、模板或运行时，不增加可解析但无人消费的闭集值。
