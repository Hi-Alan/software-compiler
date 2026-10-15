# C1 — `internal/tir2` → `internal/tir` + `*.ir.v2.yaml` → `*.ir.yaml`（机械改名执行报告）

> 性质：**[自决]** —— 隔离 worktree 可逆、Stage-0 闸门兜底（AGENTS-02 A 级自决）。
> 执行 agent：general-purpose-2-83db（C1 机械改名）。
> 工作分支：`c1-rename`（基于 committed `35436ac`，避开兄弟会话未提交改动）。
> 工作目录：`/tmp/c1-rename`（隔离 worktree）。
> 权威范围：`docs/planning/integrate-sc-mini/reports/T1-c-batch-rename-scope.md`（§1.1/§1.2/§1.3/§3/§4.1/§4.3/§7）。

---

## 0. 摘要

| 指标 | 数值 | 说明 |
|---|---|---|
| (a) 包目录改名 | `internal/tir2` → `internal/tir` | `git mv` 1 个目录，8 文件随之移动 |
| (b) `package` 声明改写 | 8 处 | `package tir2` → `package tir` |
| (c) 全仓 `tir2` → `tir` 改写 | 全部 `.go` 文件（除 `targetlayer.go`） | 覆盖 import 串 `.../internal/tir2`→`.../internal/tir`、符号 `tir2.X`→`tir.X`、包内/注释中的 `tir2` 引用 |
| (d) IR golden 文件改名 `*.ir.v2.yaml`→`*.ir.yaml` | **22** 个 | `git mv`（`internal/compile/testdata/v2ir/*/` 20 个 + `internal/lower/testdata/ps-narrow-list-columns/golden/` 2 个） |
| (e) `.ir.v2.yaml` 硬编码字符串同步 | 全仓 `.go`（除 `targetlayer.go`） | `backend.ir.v2.yaml`→`backend.ir.yaml`、`frontend.ir.v2.yaml`→`frontend.ir.yaml` |
| (f) 总改动条目 | 144 | 114 ` M`（其它 .go）+ 8 `RM`（tir 包内文件重命名+改内容）+ 22 `R`（golden yaml 重命名） |

> 注：T1 报告 §3 估 27 个 `*.ir.v2.yaml`，实际仓库内仅 **22** 个（10 个 v2ir 样例目录 ×2 + 1 个 lower golden 目录 ×2）。其余 5 个为 `target.v2.yaml`（C2，按约定**不动**）。本执行对全部匹配的 22 个文件执行 `git mv`，数目以实际为准。

---

## 1. 改动明细

### 1.1 包路径与符号（C1a）
- `git mv internal/tir2 internal/tir`（8 文件：`tir2.go`、`service.go`、`composite.go`、`documentflow.go`、`endpoint.go`、`frontend.go`、`reporting.go`、`spelling_test.go`）。
- 8 文件 `package tir2` → `package tir`。
- 全仓 `.go`（除 `targetlayer.go`）执行 `s/tir2/tir/g`：覆盖 56 个 import 站点（import 串 `github.com/Alan/SoftwareCompiler/internal/tir2`→`.../internal/tir`）、~612 处符号 `tir2.X`→`tir.X`、以及 §1.1 中 6 处注释/字符串路径引用（如 `cmd/scc/main.go`、`internal/lower/lower.go`、`internal/compile/compile.go`、`internal/conformance/action_vocab.go`、`closedset.go`、`internal/render/v2/target.go`、`internal/tir/tir2.go`、`internal/presentation/spec_v2.go` 中的 `internal/tir2` 注释）。
- `gofmt -w` 全仓 `.go`（除 `targetlayer.go`）收尾，格式干净。

> 工具说明：`goimports` 不可用，依规采用 `gofmt -w` + `/usr/bin/sed -i` 精确替换（全程未使用 toybox grep/sed/find 软链）。

### 1.2 IR golden 文件名（C1b）
- 22 个 `*.ir.v2.yaml` 经 `git mv` 改为 `*.ir.yaml`（仅 `backend.ir.yaml` / `frontend.ir.yaml` 两种）。
- **未**触碰 `target.v2.yaml`（5 个模板 manifest），**未**触碰 `templates/<name>.v2` 目录。

### 1.3 硬编码字符串同步（C1c）
- 全仓 `.go`（除 `targetlayer.go`）执行 `s/ir\.v2\.yaml/ir.yaml/g`，覆盖 T1 §4.1/§4.3 点名文件：
  `internal/conformance/runner.go`（`v2Artifacts` 定义 + :180/184/322/326/733/745 比对串，及 :496/560/562 注释）、`internal/compile/compile.go`（写出侧 :282/285）、`internal/compile/v2_ir_test.go`、``v2_relations_test.go``、`frontend_routes_test.go`、`compile_test.go`、`internal/conformance/presentation_x6_ps_independence_test.go`、`internal/lower/ps_narrow_list_columns_golden_test.go`。
- `data.projection.yaml` / `capability.ir.yaml`（无 `.v2`）保持不变。

---

## 2. Stage-0 闸门（改前 / 改后）

| 闸门 | 改前（基线 35436ac） | 改后（c1-rename） |
|---|---|---|
| `go build ./...` | 绿 | **绿** |
| `go test ./internal/conformance/ -run TestPresentationExtensionSuite` | 67/0 | **PASS（67/0，无失败）** |
| `go test ./internal/conformance/ -run 'TestValueGate.*'` | 绿 | **绿** |
| `rg -n 'tir2' --type go` | 有命中 | **零命中** |
| `rg -n 'ir\.v2\.yaml' --type go` | 有命中 | **零命中** |

> 改名后 `go build ./...` 一次通过，未触发「立即停」条件。所有闸门仍绿。

---

## 3. 有意保留的 `.v2` 引用（属 C2，未改动；供 lead / C2 agent 参考）

以下 `.v2` 引用**不在 C1 严格范围**，本次**全部保留**：

1. **`target.v2.yaml`**（5 个模板 manifest：`templates/gin.v2`、`laravel.v2`、`laravel-cap.v2`、`vue.v2`、`vue-cap.v2`）—— 文件名**未**改名。
2. **`templates/<name>.v2` 目录**（5 个）—— **未**改名。
3. **`internal/render/v2/discover.go:29`** `strings.HasSuffix(d.Name(), ".v2")` —— 模板目录发现逻辑，**未**改。
4. **`internal/render/v2/target.go:60`** `const manifestName = "target.v2.yaml"` —— **未**改。
5. **`internal/conformance/action_vocab.go`** 的 `.v2` 模板目录拼接（约 :141/455：`gateVocabGoBackend+".v2"` / `target+".v2"`）—— **未**改（仅其中 `tir2` 包注释随包改名更新，`.v2` 拼接保留）。
6. **`internal/conformance/targetlayer.go`** —— **永不编辑**（兄弟会话在途）；其 `target.v2.yaml` 引用原样保留。
7. 语义性「v2」命名 `PipelineV2` / `runV2` / `ProjectV2` / `spec_v2.go` / `v2_*.go` 测试文件名 —— 超出 C1 严格定义，按 T1 §1.4 留待后续批次，本次未动。

> 说明：由于保留项均不含子串 `tir2` 或 `ir.v2.yaml`，全局 `tir2`→`tir` 与 `ir.v2.yaml`→`ir.yaml` 替换**不会**误伤上述 C2 引用；`target.v2.yaml` 与 `templates/*.v2` 在本次改动中完全未触碰。

---

## 4. 提交信息

- 分支：`c1-rename`
- 提交哈希：见 git log（本工作 tree 基于 `35436ac`，仅含 C1 改名 + 本报告）。
- 路径限定：仅 C1 改名相关路径；**未**提交 `main`，**未**编辑 `targetlayer.go`。

---

*C1 机械改名完成。Stage-0 闸门全绿，`tir2` 与 `ir.v2.yaml` 在 Go 内零命中。C2（`target.v2.yaml` / 模板目录 / `render/v2` 发现逻辑 / `targetlayer.go`）按约定移交。*
