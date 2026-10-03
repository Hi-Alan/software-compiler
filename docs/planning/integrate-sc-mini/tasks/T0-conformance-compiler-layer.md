# T0：扩展 scc conformance 的编译器层（与 target 无关）

- **依赖**：S0-worktree
- **性质**：代码（Go）
- **规模**：中

## 背景

sc-mini 的 `examples/*/run.sh`（三份共 2231 行 bash）里，与 target 无关的检查是这几类：

- IR golden 逐字节比较（mini-crm 第 1.5 步）；
- 负例编译：`neg_compile` 和 `neg_ps_compile` 用 sed 改输入，再断言诊断码（第 7.5 步，以及第 1205–1256 行附近的一批负例）；
- 确定性；
- 闭集覆盖测试：`SC/internal/render/pipeline/closedset_template_coverage_test.go`、`predicate_coverage_test.go`。

父项目已有 Go 写的、由 manifest 驱动的 runner `WT/internal/conformance/runner.go`（579 行）。它支持 `generated_target`、`negative`、确定性等检查，但负例只能放在独立的 fixture 目录里。本任务为父项目补上"基础样例 + 补丁"的负例机制，以及一个闭集覆盖框架。T1/T2 两层放在任务 T12a。

## 必读

- `WT/internal/conformance/runner.go`：重点看 `Run`、`runPresentationNegativeCases`、`runDiagnosticCases`、`compareYAMLFile`、`runDeterminism`
- `WT/conformance/extensions/presentation.x6/manifest.yaml`：manifest 的格式
- `SC/examples/mini-crm/run.sh` 第 200–228 行：`neg_compile` / `neg_ps_compile` 的语义
- `SC/internal/render/pipeline/closedset_template_coverage_test.go`
- `../00-decisions.md` §9

## 目标

1. **补丁负例**：manifest 新增测试类型 `negative_patch`，字段为：
   - `base`：基础样例目录；
   - `patches`：补丁列表。每项包含 `file`（`business.ir.yaml` 或 `presentation.yaml`），以及 `op`（`add` / `replace` / `remove`）、`path`（JSON Pointer）、`value`；
   - `expect_codes`：期望诊断码列表；
   - `expect_no_publish: true`：编译失败时不得写出产物。

   runner 在内存里应用补丁，然后编译，断言诊断码集合**包含** `expect_codes`。
2. **闭集覆盖**：在 `internal/conformance` 新增一个可复用的辅助函数。输入是一个闭集（名字和取值列表），以及"把某个取值注入基础样例的补丁模板"。它对每个取值各编译一次，断言产物互不相同，也都不同于基础样例。这个函数供后续任务注册各自的闭集。
3. 至少用一个现有的父项目负例改写成 `negative_patch` 形式作为示范，例如 `presentation.x6` 下的 `pres_proj_001`。原有的 fixture 目录形式**保留不删**。

## 不做

- 移植 sc-mini 的任何具体负例。具体负例由引入对应语义的任务（S1、S4、S5…）各自添加。
- T1/T2（构建、运行时、HTTP）。
- 改动现有测试的期望值。

## 步骤

1. 先写失败测试：在 `internal/conformance/runner_test.go` 增加一个 `negative_patch` 用例，此时它应该失败，因为还没有实现。
2. 实现补丁应用：用 `yaml.v3` 解析成节点树，按 JSON Pointer 定位。不要引入新的外部依赖；如果确实需要，写进报告并说明理由。
3. 实现闭集覆盖辅助函数，并写它自己的单测：一个"取值不改变产物"的人造闭集必须让检查失败。
4. 改写示范用例，跑完整 conformance。

## 验收

- `go test ./internal/conformance/...` 通过，其中包含：
  - 补丁应用的正例；
  - 补丁路径不存在时报清晰错误的反例；
  - 闭集覆盖辅助函数的反例。
- `/tmp/scc-wt conformance` 全绿，报告里能看到新的 `negative_patch` 示范用例。
- `go test ./...` 无新增失败或失败原因变化（按 S0 测试名称清单核对）。

## 交付物

- 代码：`internal/conformance/` 下新增或修改的文件
- `docs/` 中 conformance manifest 格式说明的增补（如果有这份文档）
- `reports/T0.md`
