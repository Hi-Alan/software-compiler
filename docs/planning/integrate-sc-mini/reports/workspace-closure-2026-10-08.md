# 工作区收尾：在途工作归属提交 + WIRE-007 锁步修复

- 日期：2026-10-08
- 范围：WT；SC/PARENT 只读。起点 HEAD=`73fe07a`（s3a-3），91 项脏文件（M+??）对应 S3a-4、S3a-5、S3a-documentflow、S3b-laravel-cap、S3b-vue-cap 五份已交付但未提交的报告，另有一个锁步测试失败。
- 性质：收尾归属提交，不是新的实现批次；不关闭 T12a/S3d 闸门，不改变任何报告的交付边界。

## 1. WIRE-007 锁步失败修复

**根因**：S3c L3 在途起步的 `internal/projection/requests.go`（`DeriveRequests`，untracked）引入诊断码 `WIRE-007`，未注册进 `internal/diagnostic` 的 `codeTable`，`TestEveryCodeLiteralIsRegistered`（锁步扫描用 go/parser，不受 BSD grep 陷阱影响）报：

```
diagnostic code literal WIRE-007 (e.g. internal/projection/requests.go:34) is not registered in codeTable
```

**注册位置**：

- `internal/diagnostic/codes.go` — 新增 `WIRE-*` 组（首个 live 的 WIRE 码），`NamespaceWire`、`SeverityError`、`StatusActive`，含义："request projection cannot be derived: entity has no capability input contract, or a declared search field, stable sort key, or pagination pair is invalid against it"。这与 `requests.go` 的四处触发点一致（缺输入契约/DP、实体无输入契约、声明的 search 字段不存在、cursor 稳定排序键不合格、分页 default>max）。
- `docs/planning/integrate-sc-mini/code-mapping.md` §4.11 — 映射表**已有** WIRE-007 条目（sc-mini 原语义："a wire contract list source's query keys fall outside the declared BIR whitelist"），但与 `requests.go` 的用法**语义不同**（同属请求限定键面，但一个是 CrossCheck 侧键集闭合、一个是 derive 侧输入契约校验）。已把该行的"说明"列改写为：号位已由 S3c L3 起步启用，sc-mini 原 CrossCheck 语义由 L3 白名单构造承接、形状闭合复核归 CrossCheck。sc-mini 的 WIRE-001..013 其余号位在父项目仍为"只写不实现"，未受影响。

**负例先行**：`requests_test.go` 的 `TestRequestsNegativePatches`（4 个子例）改动前失败于码未注册引发的锁步、改动后断言 `WIRE-007` 触发全部通过。

**验证**：`go test -count=1 ./internal/diagnostic` 通过；`gofmt -l`（仅对本任务触及文件）无输出。

## 2. 提交序列（`73fe07a..cadd7a9`，共 10 个 commit）

| # | SHA | 文件数 | 内容 |
|---|---|---|---|
| 1 | `9abfe7a` | 15 | `feat(s3a-4)` 复合类型 lowering：lower 的 fields/composite/endpoint/frontend 拆分、tir2 的 endpoint/frontend/composite 拆分与 tir2.go 瘦身、closedset_v2_test numeric、schema、procurement inputcontract + 两份 v2 golden |
| 2 | `5e813de` | 19 | `feat(s3a-5)` document-flow 迁移：capir/pass/lower/tir2 documentflow 载体、render context_documentflow、v2documentflow fixture、acceptance 脚本、led-erp 两样例 golden、laravel.v2 methods/derive.php.jet |
| 3 | `eae2c95` | 122 | `feat(s3b)` laravel-cap v2 target：`templates/laravel-cap.v2/`（骨架 96 文件）、laravel.v2 numeric 列/约束/输入 fragment、render/v2 context 拆分 + cap 测试 + NumericInput testdata、target.go NumericDesc/PageKey |
| 4 | `a9a70df` | 72 | `feat(s3b)` vue-cap v2 target：`templates/vue-cap.v2/`（骨架 68 文件）、vue.v2 api/form/list overlay、context_frontend |
| 5 | `3853229` | 8 | `feat(s3c)` L3 起步 WIP：projection/requests.go + requests_test.go + projection.go（Requests 字段）、diagnostic/codes.go（WIRE-007）、code-mapping §4.11、prespec 拆包（见发现 2） |
| 6 | `4723278` | 19 | `docs(planning)` 五份批次报告 + 2 份早期分析报告 + 两份 00-decision + README 在途改动 + S3a 任务文件 + RFC-0016/0017/S0-adr 修正 + RFC-0018/0019 编辑 + i18n.md + procurement acceptance 整数断言 + .workbuddy/memory |
| 7 | `92448b8` | 2 | `docs` AGENTS.md 换为 oMLX 工作站规则、原指南存为 AGENTS-01.md（见发现 3） |
| 8 | `8287ce2` | 1 | `docs(spec)` RFC-0023 管线架构审查草稿（见发现 4） |
| 9 | `c3d3aea` | 1 | `feat(s3c)` tir2/request.go 补充（L3 的 TIR 侧载体，批 5 清单遗漏，见发现 5） |
| 10 | `cadd7a9` | 1 | `docs(planning)` README 状态与快照更新（本报告的 §4） |

共享文件按"承载最终状态的批次"归属：

- `capir/input_contract.go`、`pass/input_contract.go`、`lower/lower.go`、led-erp/led-erp-full golden → 批 2（documentflow），批 1 message 注明兼含 s3a-4 拆分与 numeric 载体。
- `laravel.v2` 的 `controller.php.jet`、`scc_api.php.jet`、`registry.yaml` → 批 3（laravel-cap），兼含 documentflow 的 derive 接线；`methods/derive.php.jet` 新文件在批 2。
- `vue.v2` 的 `api.ts.jet`/`form.vue.jet`/`list.vue.jet` → 批 4（vue-cap），兼含 documentflow 的 derive 接线。
- 未使用 `git add -A`/`git add .`；每批 `git show --stat HEAD` 核对通过；无 amend。

## 3. 验证

提交前全量闸门（注册 WIRE-007 之后）：

| 命令 | 结果 |
|---|---|
| `go build -o /tmp/scc-wt ./cmd/scc` | 成功 |
| `/tmp/scc-wt conformance` | `conformant: BM Spec 0.3.0-rc.1 Level 2`，checks 50/50 全 ✓，exit 0 |
| `go test -count=1 ./...` | 全部 ok（含 `internal/diagnostic`、`internal/projection`、`internal/prespec`、`internal/tir2`、`internal/render/v2`、`internal/compile`、`internal/conformance`） |

提交后工作区 `git status --short` 为空。

## 4. 发现（任务外问题与归属不了的状态）

1. **WIRE-007 号位语义漂移（已登记，未停止）**：code-mapping §4.11 的 sc-mini WIRE-007 是 CrossCheck 侧键集闭合检查；S3c L3 起步把同号用作 derive 侧输入契约诊断。两者同属请求限定键面、不冲突但不同一。已在映射表行内注明承接关系。若 owner 认为应换新号（如 WIRE-014），需单独裁决——改名会变动 `requests_test.go` 断言与锁步。
2. **prespec 拆包无报告归属**：`internal/presentation/spec.go` 的可移植 Spec 类型被移入新包 `internal/prespec`（types.go/form.go），`projection.go` 改 import。五份批次报告与计划文档均未提及。已随批 5 提交并在 message 注明。该重构编译干净（`go vet` 无输出），`presentation/spec_test.go` 未随迁仍在原包。建议后续派发时确认这是 S3c L1 的准备步骤还是独立重构，并补报告。
3. **AGENTS.md 被整体覆盖（疑似污染，建议人审）**：仓库级 agent 工作指南（243 行）被替换为"oMLX / Mac Studio M4 专属规则"（25 行），原文备份为新增的 `AGENTS-01.md`。无任何报告归属。按收尾指令原样提交（批 7，commit message 带 WARNING），如属意外可单独 revert 该 commit。
4. **sc-mini 管线架构审查报告为无关草稿**（原 `spec/03-rfc/0023-pipeline-arch-review.md`，已归档至 [`sc-mini-pipeline-arch-review-2026-10-05.md`](sc-mini-pipeline-arch-review-2026-10-05.md)）：审查 sc-mini 历史 29 个提交范围（引用 `c7ca4aa..HEAD`、`d9fc2d6`），与 integrate-sc-mini 计划无关联；**不是** BM Spec RFC-0023。
5. **`internal/tir2/request.go` 初次清点遗漏**：它是 L3 的 tir2 侧 `RequestProjection` 载体（当前无消费者），第一轮批次清单漏收；已在批 9 补交并注明。已提交的批 1–8 树不受影响（该类型无引用者）。
6. **两份早期分析报告无派发来源**：`reports/RESOURCES-field-probe.md`（507 行）与 `reports/S3-0-search-crud-merge-analysis.md`（458 行）内容完整但不在本计划任何任务的交付清单里；随批 6 归档，建议在下次任务核对时确认其结论是否已被吸收（后者主题对应 S2a 遗留 #2 crud+search 合并问题）。
7. **`examples/procurement/acceptance/GeneratedProcurementTest.php`**：整数断言变化（`50.00`→`50`、`5000.00`→`5000`）对应 RFC-0017/0.4 整数存储的响应契约；该文件属原 acceptance，不在五份报告的改动清单中，按指令随 docs 批提交。原 LED OTC acceptance 失败（seed tenant 422）仍开放，归 T12a。

## 5. 未完成项（不因本次提交改变状态）

- S3a 收尾实现批：14 项 CapIR 级探针、pending 按子能力拆分、强语义"不支持"诊断阻断（S3a-5 报告 §4）。
- S3c：L4（WireContract）、CrossCheck 吸收逐项裁决、L1–L3 接入主管线、模板消费；`tir2/request.go` 尚无消费者。
- T12a：四套 target 完整验收（原 LED OTC acceptance 当前失败于 seed tenant 缺参 422，修复归此）。
- S3d 切换闸门、S4-B/S5-B、Z01–Z13 专题均待派发。
