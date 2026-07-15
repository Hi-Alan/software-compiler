# Conformance Test Suite

> **Status:** Informative (growing)  
> **Spec:** [spec/07-conformance.md](../spec/07-conformance.md)

本目录是 BM Spec 一致性测试套件的载体。规范文档说人话，**golden 测试才是仲裁者**（[theory/BM-SPEC.md §4.2](../theory/BM-SPEC.md)）。

## 目录结构

```
conformance/
├── README.md
├── level-1/
│   └── quote-to-cash/          # L1 BIR golden（可执行）
│       ├── input/business.ir.yaml
│       └── expected/
├── level-2/
│   └── quote-to-cash/
│       └── manifest.yaml         # source_model + source_ir
└── level-3/
    └── quote-to-cash/
        └── manifest.yaml
```

当前雏形：[testdata/crm/](../testdata/crm/)（CRM MVP）与 [conformance/level-1/quote-to-cash/](../conformance/level-1/quote-to-cash/)。

Quote-to-Cash 三层制品见 [examples/quote-to-cash/](../examples/quote-to-cash/README.md)：

| 文件 | 角色 |
|------|------|
| `business.model.yaml` | Business Model 语义参考 |
| `business.ir.yaml` | L1 可编译 BIR |
| `business.ir.normalized.yaml` | L2 七元组规范化 BIR |

## 运行 Level 1

```bash
# 编译并产出 Target IR
go run ./cmd/scc compile conformance/level-1/quote-to-cash/input -o output/q2c

# golden 测试（Lower 投影）
go test ./internal/compile/ -run TestLowerQuoteToCashGolden -v
```

## 测试类型

| 类型 | Level 1 状态 | 说明 |
|------|-------------|------|
| Well-formedness | `diagnostics.json` | 期望 error/warning 集合 |
| Projection | `backend.ir.yaml`, `frontend.ir.yaml` | Lower 后 Target IR 快照 |
| Expansion | — | Level 2+ Pattern 展开快照，待 RFC |
| Determinism | via golden | 同一输入两次 Lower 等价 |

## 参考案例

完整 Business Model 见 [examples/quote-to-cash/](../examples/quote-to-cash/README.md)。

- **Business Model：** `examples/quote-to-cash/business.model.yaml`
- **L1 BIR（可编译）：** `examples/quote-to-cash/business.ir.yaml`（与 level-1 input 同步）
- **L2 normalized BIR：** `examples/quote-to-cash/business.ir.normalized.yaml`

## RFCs in flight

| RFC | Closes | Status | Conformance hook |
|-----|--------|--------|------------------|
| [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) | X1 权限组合代数 | draft | [permission-matrix.yaml](level-2/quote-to-cash/permission-matrix.yaml) |

## 与 testdata/crm 的关系

`testdata/crm/` 保留为 CRM MVP golden（历史路径）。新案例统一放入 `conformance/level-N/`。
