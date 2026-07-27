# RFCs — Business Model Specification

本目录存放 BM Spec 的 RFC。流程与状态机见 [spec/08-versioning-and-evolution.md](../../spec/08-versioning-and-evolution.md) §4。开放决策登记见 [spec/appendix-b-open-decisions.md](../../spec/appendix-b-open-decisions.md)。

## 状态

```
draft → review → accepted → implemented → superseded
```

## Index

| RFC | Title | Closes | Status |
|-----|-------|--------|--------|
| [RFC-0001](RFC-0001-permission-composition-algebra.md) | Permission Composition Algebra | X1 | accepted |
| [RFC-0002](RFC-0002-permission-propagation-and-crosscuts.md) | Permission Propagation, Controlled-by-Parent, and Write-Scope Binding | SRA L3-P/L3-C/WSB 落点（非 appendix-b 单号） | accepted |
| [RFC-0003](RFC-0003-ledger-multi-bucket-balance.md) | Ledger — Multi-Bucket Balance from Immutable Events | G15 | draft |
| [RFC-0004](RFC-0004-workflow-bir-boundary.md) | Workflow–BIR Boundary | （非 appendix-b 单号；approval / 自由 workflow 划界） | draft |
| [RFC-0005](RFC-0005-relation-ownership-strength.md) | Relation Ownership Strength (Lookup vs Master-Detail) | X2 | accepted |

规划中的扩展机制 RFC（尚未起草）：Pattern Registry + L1 声明式 Expand DSL — 见 [extension-mechanism.md](../extension-mechanism.md) §12。

## Authoring

新 RFC MUST 使用下一序号 `RFC-NNNN`，文件名 `RFC-NNNN-<kebab-title>.md`，并包含 08 §4.2 要求的全部章节。
