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
| `generated_target` | manifest 声明 | 产物对 golden，声明式描述，检查由 runner 直接断言 |
| `negative` | `negative/*/input/` 目录 | 独立 fixture 目录，保留不删 |
| `negative_patch` | manifest 声明 | 基础样例 + 结构化补丁，见下节 |

## `negative_patch`：基础样例 + 补丁

`negative` 类型需要为每个反例复制一份完整的样例目录。样例一旦变大（十几个字段、
多层关系），复制出来的副本就会与正例脱节——正例改了字段，副本没跟着改，反例仍在
测一份没人再维护的输入。`negative_patch` 只声明**差异**：基础样例仍是正例用的那份，
补丁在内存里施加到副本上。

```yaml
- id: data_projection.pres_proj_001
  type: negative_patch
  base: input                 # 相对 manifest 所在目录
  patches:
    - file: presentation.yaml # business.ir.yaml 或 presentation.yaml
      op: add                 # add | replace | remove
      path: /views/-          # JSON Pointer（RFC 6901）
      value:
        id: customer.form.restricted
        entity: Customer
        kind: form
        fields: [name, ssn]
  expect_codes: [PRES-PROJ-001]
  expect_no_publish: true
```

要点：

- **`op` 是闭集**：`add` / `replace` / `remove`。写别的值直接报 manifest 错误，不会被静默忽略。
- **`path` 用 JSON Pointer**，不用 `sed` 正则。样例里插一行字段不会让补丁失去锚点。
- **按文件分组、组内按声明顺序施加**；补丁只改动目标节点，注释和未触及的键原样保留。
- **`expect_codes` 是包含关系**，不是全等：额外诊断不算失败。
- **`expect_no_publish: true`** 断言编译失败时没有写出产物目录。
- 编译产物写到临时目录，与样例副本不重叠——否则 `compile.Run` 的输出目录安全检查会
  抢先失败，把要测的诊断码掩盖成一条安全错误。

## 闭集覆盖

`internal/conformance.CheckClosedSetCoverage` 断言一个闭集的每个取值都会改变产物：
与基础样例不同，且与同集其他取值不同。它要抓的是**声明了但不起作用的取值**——编译器
接受它，下游却无法区分它和邻居：

```go
conformance.CheckClosedSetCoverage(baseDir, templatesDir, conformance.ClosedSet{
    Name:   "column-label",
    Values: []any{"客户名称", "客户", "名称"},
    Inject: func(value any) ([]conformance.Patch, error) { /* 注入该取值 */ },
})
```

后续任务引入新闭集时注册到自己的检查里。与 `negative_patch` 的区别：这里的基础样例
**必须仍能编译**，比的是产物差异而不是诊断码。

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
