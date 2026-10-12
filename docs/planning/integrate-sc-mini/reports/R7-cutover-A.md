# R7-3 报告 — A 批：`--pipeline` 默认值翻 v2

- **基线**：`99b5c83`（`integrate/sc-mini`）
- **执行**：R7-3 agent，owner 已放行
- **改动面**：2 行，2 文件，**零新增零删除**

---

## 0. 结论摘要

| # | 判据 | 结果 |
|---|---|---|
| 1 | 两处都改了 | ✅ |
| 2 | ⛔ 未改 `unknown pipeline` 文案 | ✅ |
| 3 | v1 golden 零漂移 | ✅ |
| 4 | 四包回归全 PASS | ❌ **不通过（7 个测试红，见 §3）** |
| 5 | 实跑默认走 v2 | ✅ |
| 6 | 反向证有牙 | ✅ |
| 7 | 四套 target 抽验 | ✅ |

⚠️ **判据 4 未通过。这是本次改动的真实后果，不是环境噪声** ——
已在隔离基线 worktree 上对照证明基线全PASS（§3.1）。
**代码已按要求提交**，但 A 批不能仅凭「两行改完」判定成功；建议 owner 裁决后再进B 批。

---

## 1. 改动内容

### A1 — `internal/compile/compile.go:88-90`（`compile.Run` 兜底默认值）

```go
if opts.Pipeline == "" {
		opts.Pipeline = PipelineV2
	}
```

### A2 — `cmd/scc/main.go:33`（CLI 显式初始化）

```go
		pipeline := compile.PipelineV2
```

`git diff --stat` 全仓口径：

```
 cmd/scc/main.go             | 2 +-
 internal/compile/compile.go | 2 +-
 2 files changed, 2 insertions(+), 2 deletions(-)
```

除这两行外无任何其他改动。**未删除任何文件，未改任何 `.jet` / `registry.yaml` /
`conformance/targets.yaml` / `internal/conformance/targetlayer.go` / `internal/pass/**`。**

---

## 2. 判据逐条证据

### 判据 2 — 文案未动 ✅

`internal/compile/compile.go:100` 原文保留：

```go
		return nil, fmt.Errorf("unknown pipeline %q (allowed: v1, v2)", opts.Pipeline)
```

本次改动**未引入任何文案变化**（`compile_test.go:155` 的 `unknown pipeline` 断言仍绿，
说明该错误分支可达且未被改动）。文案收敛留待B 批。

### 判据 3 — v1 golden 零漂移 ✅

```
$ git diff --stat -- testdata/ conformance/
（无输出）
```

**空**。翻默认值没有改动任何既有 golden 产物。

### 判据 5 — 实跑确认默认管线已变 ✅

⛔ 故意**不带** `--pipeline`：

```bash
$ go run ./cmd/scc compile examples/crm -o /tmp/r7-3-default \
    -templates templates --backend laravel --frontend vue-tdesign
compiled examples/crm → /tmp/r7-3-default
  entities:  3
  expanded:  3
  entities:  3 (v2 lowered)
  endpoints: 3 (v2)
  pages:     9 (v2)
  pending:   2 (v2)
```

`(v2 lowered)` / `(v2)` 标注确认默认管线已是 v2。

### 判据 6 — 反向证有牙 ✅

把 A1 + A2 两处改回 `PipelineV1`，跑**同一条**（仍不带 `--pipeline`）命令：

```bash
$ go run ./cmd/scc compile examples/crm -o /tmp/r7-3-revert \
    -templates templates --backend laravel --frontend vue-tdesign
compiled examples/crm → /tmp/r7-3-revert
  entities:  3
  expanded:  3
  tables:    3
  pages:     9
  backend:   laravel
  frontend:  vue-tdesign
```

**观察到的差异**：

| | v2（默认） | v1（回退） |
|---|---|---|
| `tables:` 行 | **无** | 有（`tables: 3`） |
| `endpoints:` 行 | 有，`(v2)` | **无** |
| `pages:` 行 | 有，`(v2)` | 有，**无标注** |
| `pending:` 行 | 有，`(v2)` | **无** |
| `backend:`/`frontend:` 行 | **无** | 有 |

⇒ 默认值确实由这两行控制，不是别处。已改回 `PipelineV2` 并确认：

```
$ sed -n '88,90p' internal/compile/compile.go
	if opts.Pipeline == "" {
		opts.Pipeline = PipelineV2
	}
$ sed -n '33p' cmd/scc/main.go
		pipeline := compile.PipelineV2
```

### 判据 7 — target 抽验 ✅

均**不带** `--pipeline`：

| backend / frontend | 结果 |
|---|---|
| `laravel` / `vue-tdesign` | ✅ `entities: 3 (v2 lowered)`、`endpoints: 3 (v2)`、`pages: 9 (v2)`、`pending: 2 (v2)` |
| `laravel-cap` / `vue-cap` | ✅ 同上，四项 v2 标注齐全 |

---

## 3. ❌ 判据 4 未通过：回归变红（**本批最重要的发现**）

### 3.1 已排除「基线本来就红」

```bash
$ git worktree add --detach /tmp/r7-3-baseline 99b5c83
$ cd /tmp/r7-3-baseline && .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh \
    test ./internal/compile ./internal/lower ./internal/pattern ./internal/conformance
  PASS  ./internal/compile
  PASS  ./internal/lower
  PASS  ./internal/pattern
  PASS  ./internal/conformance
```

**隔离基线 `99b5c83` 四包全 PASS** ⇒ 红是本次两行改动引入的。

### 3.2 失败清单

| 包 | 失败测试 |
|---|---|
| `internal/compile` | `TestCompileRejectsUnknownBackend`、`TestCompileRendersFiles`、`TestQuoteToCashDiagnosticsGolden`、`TestOnceFileLifecycle`、`TestOnceDeclarationValidation`（4 个子用例） |
| `internal/conformance` | `TestPresentationExtensionSuite` |
| `internal/lower` / `internal/pattern` | ✅ PASS（未受影响） |

### 3.3 根因

**大量调用方依赖「空串 = v1」这一隐式契约，改A1 会一次性翻转它们。**

- `internal/compile/compile_test.go:58-68` `TestCompileRejectsUnknownBackend`
  的 `compile.Options` **不设 `Pipeline`**。它原本断言 v1 的 `unsupported backend`，
  现在拿到 v2 的报错：
  ```
  expected unsupported backend error, got
  v2 pipeline: no v2 backend target "nestjs" under ../../templates
  (discovered: gin, laravel, laravel-cap, vue-cap, vue-tdesign)
  ```
- `internal/compile/manifest_test.go` 整个文件**从不设 `Pipeline`**（`grep -c "Pipeline:"` = **0**），
  故 `TestOnceFileLifecycle` / `TestOnceDeclarationValidation` 全线翻转。
- `internal/conformance/negativepatch.go:302` / `:948` 用 `Pipeline: tc.pipeline`，
  而 `tc.pipeline` 来自 manifest 的 `pipeline:` 字段，**留空即空串**。
  `conformance/extensions/presentation.x6/manifest.yaml` 有 2 个
  `expect_no_publish: true` 负例且 `pipeline: v2` 计数为 **0**
  ⇒ 负例被悄悄送进 v2，导致「本应被拒绝的非法输入竟然编译通过了」：
  ```
  CONF-001 x6.negative.unknown-field.no_publish: invalid input unexpectedly compiled
  ```
  ⚠️ **这是方向性风险信号**：负例不再被拒绝，意味着 v2 在某些非法输入上**比 v1 宽松**。

各 manifest 负例 vs 显式 `pipeline: v2` 计数（说明有多少负例靠空串吃 v1）：

| manifest | `expect_no_publish` 负例数 | 显式 `pipeline: v2` 数 |
|---|---|---|
| `actions.x6` | 20 | 0 |
| `presentation.x6` | 2 | 0 |
| `reporting.x6` | 27 | 29 |
| `service.x6` | 16 | 17 |
| `wire.x6` | 1 | 1 |

⇒ `actions.x6` / `presentation.x6` 的负例**完全没有**显式 v2 标记，全部依赖空串默认值。

### 3.4 定性

- 不是环境噪声、不是并行冲突、不是 flaky（隔离基线复跑 PASS）。
- 是**「空串 = v1」被写进了大量调用点与manifest 契约**这一隐式设计债的暴露。
- 本批**不能**修：修它需要改测试与 manifest（`conformance/extensions/*/manifest.yaml`、
  `internal/compile/*_test.go`），全部在本agent 独占文件域之外。

### 3.5 建议（供 owner 裁决，本agent 未执行）

1. **显式化**：给所有调用点与 manifest 负例补上 `Pipeline: compile.PipelineV1`，
   把隐式契约变显式，再翻默认值。改动面大但是唯一干净解。
2. 或**先只翻 A2（CLI）不翻 A1（库兜底）**：`scc compile` 默认即v2，
   而库调用方维持v1 ⇒ 回归面显著收窄。但**这与本批派发的两处都改要求冲突**，需 owner 明确。
3. ⚠️ `actions.x6` / `presentation.x6` 的负例在 v2 下「未被拒绝」需单独查证
   是否存在 v2 比 v1 宽松的校验缺口 —— **这可能是 B 批删 v1 前的真实阻塞**，
   与 R6 §1 记录的 `prohibited` 问题同类。

---

## 4. 纪律与边界自检

| 项 | 状态 |
|---|---|
| `git diff --stat -- testdata/ conformance/` | ✅ 空 |
| 删除文件 | ✅ 无（`git status --short` 无 ` D`） |
| 改 `internal/pass/**` | ✅ 无 |
| 改 `internal/tir/**`、`internal/render/pipeline/**` | ✅ 无 |
| 改 `compile.go` 除 `:89`、`main.go` 除 `:33` | ✅ 无 |
| 改 `.jet` / `registry.yaml` / `conformance/targets.yaml` / `targetlayer.go` | ✅ 无 |
| 跑容器 | ✅ 无 |
| `git add -A` / `--amend` | ✅ 均未用 |
| `git checkout <commit> -- <dir>` | ✅ 未用（对照实验走 `git worktree add --detach`） |
| 手工 `go test ./...` 贴日志 | ✅ 未做，全程只用 `regress.sh`，只读 `PASS`/`FAIL` 摘要 |
| conformance `--level 2` | ✅ 未用（避免触发前端 typecheck） |
| 新增文件 | ✅ 仅本报告 1 个 |

**隔离 worktree**：`/tmp/r7-3-baseline`，检出 SHA `99b5c83`（仅用于回归对照，未做任何提交）。

---

## 5. 提交

按派发要求逐个 `git add`，提交前核对暂存列，并用
`git commit -m "..." -- <paths>` 限定路径（`--` 在 `-m`之后），
避免带走并行 agent 的预暂存内容。

提交哈希见 `main` 的回收消息。

---

## 6. 未完成 / 需 owner 裁决

- **判据 4 未达成**，原因见 §3，已如实保留红灯未做掩饰。
- 未修复回归：修复需改 `internal/compile/*_test.go` 与
  `conformance/extensions/*/manifest.yaml`，**均在本 agent 文件域之外**。
- 「v2 是否比 v1 在负例校验上宽松」未展开查证（超出本批范围），已列为 §3.5 待办。