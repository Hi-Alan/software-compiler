# Conformance Test Suite

> **Status:** Executable companion suite for `0.3.0-rc.1`（与根目录 `conformance.yaml` 一致）
> **Spec:** [spec/07-conformance.md](../spec/07-conformance.md)

本目录是 BM Spec 一致性测试套件的载体。规范文档说人话，**golden 测试才是仲裁者**（[theory/BM-SPEC.md §4.2](../theory/BM-SPEC.md)）。

## 目录结构

```
conformance/
├── README.md
├── level-1/
│   ├── quote-to-cash/          # L1 正例与 IR golden（可执行）
│   │   ├── input/business.ir.yaml
│   │   └── expected/
│   ├── negative/               # L1 反例与结构化 diagnostics
│   └── warnings/               # L1 可继续编译的 warning 案例
├── level-2/
│   ├── quote-to-cash/           # L2 positive + IR goldens
│   ├── negative/                # L2 diagnostic/no-publish cases
│   └── COVERAGE.md
├── extensions/
│   └── presentation.x6/         # independent Presentation v0.1 suite
└── level-3/
    └── quote-to-cash/
        └── manifest.yaml
```

Level 1/2 核心覆盖正反例、Capability/Target IR golden、诊断、provenance、no-publish 与确定性。Presentation 不计入核心检查数，只通过扩展 ID `presentation.x6` 显式执行。逐条规范映射见 [Level 1 Coverage](level-1/COVERAGE.md) 与 [Level 2 Coverage](level-2/COVERAGE.md)。

Quote-to-Cash 三层制品见 [examples/quote-to-cash/](../examples/quote-to-cash/README.md)：

| 文件 | 角色 |
|------|------|
| `business.model.yaml` | Business Model 语义参考 |
| `business.ir.yaml` | L1 可编译 BIR |
| `business.ir.normalized.yaml` | L2 七元组规范化 BIR |

## 运行 Level 1 / Level 2

```bash
# 推荐：执行正例、负例、warning、全部 golden 与完整编译确定性
go run ./cmd/scc conformance
go run ./cmd/scc conformance --level 1
go run ./cmd/scc conformance --level all
go run ./cmd/scc conformance --level all --extension presentation.x6

# 开发者回归
go test ./internal/conformance ./internal/compile -v
```

## 测试类型

| 类型 | Level 1 状态 | 说明 |
|------|-------------|------|
| Well-formedness | 正例 `diagnostics.json` + `negative/*` | 期望 error/warning 集合 |
| Normalize | `business.ir.normalized.yaml` | 缺省补全与规范化快照 |
| Projection | `backend.ir.yaml`, `frontend.ir.yaml` | Lower 后 Target IR 快照 |
| Expansion | `capability.ir.yaml` | `crud` Expand 快照 |
| Determinism | executable | 同一输入两次完整编译产物等价 |

## 参考案例

完整 Business Model 见 [examples/quote-to-cash/](../examples/quote-to-cash/README.md)。

- **Business Model：** `examples/quote-to-cash/business.model.yaml`
- **L1 BIR（可编译）：** `examples/quote-to-cash/business.ir.yaml`（与 level-1 input 同步）
- **L2 normalized BIR：** `examples/quote-to-cash/business.ir.normalized.yaml`

## RFCs in flight

| RFC | Closes | Status | Conformance hook |
|-----|--------|--------|------------------|
| [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) | X1 权限组合代数 | accepted | [permission-matrix.yaml](level-2/quote-to-cash/permission-matrix.yaml) |
| [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) | L3-P / L3-C / WSB / L2-D 落点 | accepted | `packages/sra-schema/golden/l3-propagation-parent.yaml`、`wsb-l2d-org-matrix.yaml`（informative） |

## 与 testdata/crm 的关系

`testdata/crm/` 保留为 CRM MVP golden（历史路径）。新案例统一放入 `conformance/level-N/`。
