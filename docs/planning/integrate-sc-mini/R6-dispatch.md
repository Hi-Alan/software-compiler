# R6 派发单 — prohibited 移植收尾 + A 批（2026-10-11 20:4x）

> **本文件是 R6 的唯一派发依据。自包含：新会话/新agent 读这一份即可开工。**
> 上一批见 `PROGRESS.md` §16.4/ §16.5；本批是它的直接后续。

## 0. 当前基线（lead 实测，勿重新推导）

- 仓库：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，分支 `integrate/sc-mini`
- 提交链：`bf01b56`（§16.5 重写）→ 本批 lead 已提交 `prohibited` 移植（见 §2）
- `go build ./...` ✅ 绿
- 回归命令（**必须用它，不要手工 `go test ./...`**）：
  ```bash
  .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test <pkgs>
  .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh regen v2ir
  .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance <ext-id>
  ```
  日志落`/tmp/scc-regress/*/log-$$/`，**只读一行摘要**（`PASS`/`FAIL` 行）。⛔ 禁止把原始日志贴回上下文。

## 1. R6 要解决的根问题

**v1 与 v2 不是能力对等的**：v1 有 `prohibited`（写入侧拒绝授权裁剪字段），
v2 完全没有。v2 对被裁字段是 `continue` **跳过** —— 请求因此成功、值被静默丢弃。
⇒ **B 批（删 v1）会因此构建失败或行为回退**，这是切���的真实阻塞。

## 2. lead 已完成并提交的部分（**不要重做**）

| 项 | 内容 |
|---|---|
| `internal/lower/endpoint.go` | `validation()` 里`authz.Cropped[f.Name]` 分支从 `continue` 改为发 `[]tir2.Constraint{{Kind:"prohibited"}}`，create/update 两路各一份（update 用 `append([]tir2.Constraint(nil), cs...)` 防别名） |
| `internal/render/v2/context.go` | `FieldRuleView` 新增 `Prohibited bool` |
| `internal/render/v2/context_fragments.go` | `buildFieldRules` 填充 `Prohibited` |
| `templates/{laravel,laravel-cap}.v2/overlays/form_request_{store,update}.php.jet` | `'nullable'` 前置条件加 `Prohibited` 守卫 |
| `templates/{laravel,laravel-cap}.v2/overlays/registry.yaml` | `constraints:` 段新增 `prohibited: constraints/prohibited.rule.jet` |
| `templates/{laravel,laravel-cap}.v2/overlays/constraints/prohibited.rule.jet` | 新建，内容 `'prohibited'`（**12 字节、无尾换行**，与 v1 同款） |
| `internal/lower/validation_prohibited_test.go` | 新建 4 条测试 |
| `internal/compile/v2_authz_test.go` | **改断言**（见 §3，方向性变更，必读） |
| `internal/compile/testdata/v2ir/led-erp/backend.ir.v2.yaml` | regen：+12 行、**零删除**，归因 = `email`/`phone` 两字段各 2 处 `constraints: - kind: prohibited` |

### 已完成的验证（lead 亲跑，可直接采信）
- **反向证有牙**（`internal/lower`）：把 `prohibited` 分支改回 `continue` ⇒
  `TestValidationCroppedFieldCarriesProhibited` 与 `TestValidationProhibitedPathsDoNotAlias` **变红** ✅
- **端到端渲染**：`go run ./cmd/scc compile conformance/extensions/presentation.x6/input --pipeline v2 -o /tmp/proh-check -templates templates --backend laravel --frontend vue-tdesign`
  ⇒ 产物 `StoreCustomerRequest.php:26` / `UpdateCustomerRequest.php:26` 均为 `'ssn' => ['prohibited'],`
- 五包回归 `PASS`：`lower` / `render/v2` / `compile` / `pattern` / `conformance`

### ⚠️ 一个已被实跑抓到的坑（别再踩）
Go template **没有 `and` 函数**。最初写成
`{{ if and (not .Required) (not .Prohibited) }}` ⇒ 渲染期报
`parsing if: unexpected keyword 'and' (expected term)`。
**正确写法是嵌套 if**：`{{ if not .Required }}{{ if not .Prohibited }}'nullable', {{ end }}{{ end }}`
⇒ **任何 `.jet` 改动都必须实跑一次渲染验证**，不能只看测试绿。

## 3. R6 三批（并行上限 3，文件域严格互斥）

### R6-1 `authz-prohibited-guard` — A 批放行前的最后闸门
**目标**：证明 `prohibited` 在 **四套 target** 上都成立，而不只是 laravel/plain。
**独占文件域**：`internal/render/v2/**_test.go`、`docs/planning/integrate-sc-mini/reports/R6-prohibited.md`

判据（逐条必须给证据，缺一条即报未完成）：
1. 枚举 `templates/*/overlays/registry.yaml`，断言**每个** backend target 都注册了
   `constraints.prohibited`；漏注册即红。（v1 侧有 `TestProhibitedFieldCarriesNoNullableRule`
   用 `filepath.Glob` 遍历官方 target，v2 需等价物—— 现有 `pipeline_test.go:254` 只测单个 fixture target）
2. 对 `laravel.v2` 与 `laravel-cap.v2` 各断言：渲染出的 `Store*Request`/`Update*Request` 里
   被裁字段行**恰为** `['prohibited']`，**不含 `nullable`**。
3. **反向证有牙**：临时把某target 的 registry `prohibited` 键删掉 ⇒ 你的测试必须红
   （v2 的 `resolveFragment` 会报 `constraints.prohibited` 未注册）。验证后**必须还原**。
4. 报告写明 `gin.v2` / `vue*.v2` 是否需要对应处理及理由（后端 target 才需要 constraints 片段；
   若判定不需要，给出依据，不要沉默略过）。

### R6-2 `cutover-A` — A 批执行（**只在 owner 明确放行后开工**）
**目标**：`--pipeline` 默认翻 v2，**不删任何东西**。
**独占文件域**：`internal/compile/compile.go`、`cmd/scc/main.go`、`docs/planning/integrate-sc-mini/reports/R6-cutover-A.md`

判据：
1. `internal/compile/compile.go:89` `opts.Pipeline = PipelineV1` → `PipelineV2`
2. `cmd/scc/main.go:33` `pipeline := compile.PipelineV1` → `compile.PipelineV2`
   （**两处都要改**：只改 ① 时 ② 的显式初始化会覆盖它，实际仍跑 v1）
3. ⛔ **不改** `compile.go:100` 的 `unknown pipeline %q (allowed: v1, v2)` 文案（B 批才收敛）
4. `regress.sh test ./internal/compile ./internal/lower ./internal/pattern ./internal/conformance` 全 PASS
5. **v1 golden 零漂移**：`git diff --stat -- testdata/ conformance/` **必须为空**
6. 反向证：把两处默认值改回 v1 ⇒ 判据 4 的结果应回到 v1 行为（报告写明观察到的差异）

### R6-3 `cutover-prep-B` — B 批前置收敛（**只出材料，不执行删除**）
**目标**：把 B 批的六项前置 + 本次新发现项收敛成可裁决清单。
**独占文件域**：`docs/planning/integrate-sc-mini/reports/R6-cutover-B-prereq.md`（**只写这一个文件**）

判据：
1. 逐项核实 `docs/planning/integrate-sc-mini/reports/S3d-cutover-plan.md` §5 的 6 项前置，
   每项标**已闭合/未闭合 + 证据文件:行号**（不采信文档自述，用代码与测试说话）
2. 核实并给出**精确删除清单**（逐文件路径），含本批新增的 v1 独有能力：
   - `internal/pass/lower.go`、`documentflow_lower.go`、`field_expand.go`、`multicompany_lower.go`（import tir）
   - `internal/pass/normalize.go`（`NormalizePass` —— ⚠️ **v2 的 `conformance/runner.go:140` 与
     `compile.go:518` 仍在用它**，它**不是** v1 遗产，要么搬出要么给替代）
   - `internal/pass/input_contract.go`（`BuildInputContract` —— ⚠️ **v2 主路径 `compile.go:266`
     的 `runV2` 内部就在调它**，它**不是** v1 遗产，必须保留并搬出 `internal/pass`）
   ⇒ **产出必须明确回答**：`internal/pass` 是整包删除还是**拆分保留**。§16.5 #3 的
   「删 analytics 子命令」选项**已证伪**（删了也编不过，因`compile.go:266` 还在）。
3. 核实 `prohibited` 之外**是否还有 v1 独有能力**（方法：v1 文件清单减 v2，逐条给 v2 等价物或缺口）。
   ⚠️ 已知 lead 只核了 `templates/laravel`；**`laravel-cap` / `vue` / `vue-cap` / `gin` 未核**。
4. ⚠️ **不得删除任何文件、不得改任何 `.go`**（除本报告）。发现阻塞就报告，不动手。

## 4. 纪律（每批都适用）

1. **必须自己提交**：逐个 `git add <file>`；⛔ 不用 `git add -A`；⛔ 不用 `--amend`；
   提交前**必看 `git status --short` 暂存列**；或直接 `git commit -m "…" -- <paths>`（`--` 在 `-m` 之后）。
2. ⛔ **共享 worktree 里禁用 `git checkout <commit> -- <dir>` 做对照实验**（SIGTERM 会留脏状态）。
   正确做法：`git worktree add --detach /tmp/<name> <sha>`，报告写明隔离路径 + 检出 SHA。
3. **停止条件写成可判定形式**：「同一失败两次无进展即停并报告」/「shell 连续 3 次 exit 137 即停，
   改用 Grep/Read/Glob 取证」/「到预算时间即停，**如实报告哪个步骤没做，比假装全做完有价值**」/
   「**报告写完即停，不要顺手再跑一次验证**」。
4. **本机工具陷阱**（会静默给出错误结果）：
   - 无 `rg` 二进制 ⇒ 用 Grep 工具或 `grep -E`
   - BSD grep 的 `\|`（BRE 交替）与 `\b` **静默返回空**；`grep -E` 的 `\s` 不存在
     ⇒ **凡在 grep 参数里写 `\|` 即视为缺陷**
   - zsh 下 `--include=*.go` 未加引号报 `no matches found` ⇒ 路径含 `[]`/`*` 一律加引号
   - `sed -i` 在 macOS 需空扩展参数且间歇失败 ⇒ 小文件直接用 Edit 工具
   - **「没采到」≠「不存在」** ⇒ 任何将导致owner 决策的否定性结论，上报前须**两种独立检索手段复验**
5. **并行上限 3**。过多并行跑 docker/conformance 会触发本机 shell 全端口 SIGTERM（曾连续 5 小时，
   `git log`/`sleep`/`echo` 全部 137）。若shell 连续 137：**不要反复重试**，改用非 shell 工具取证。
6. **容器镜像锁定**：只用 `scc-acceptance-php:8.4`、`mysql:8.0`；**禁止 pull/build**；`--pull=never`。
   本批R6-1/R6-2 **不需要容器**（纯 Go + 模板渲染）。

## 5. ⛔ hard 禁止（三批都适用，lead 回收时逐条核实）

- 不得改 `internal/pass/**`、`internal/tir/**`、`internal/render/pipeline/**`（v1 代码，B 批才动）
- 不得改 `conformance/targets.yaml` 的**非注释**部分（gin T2 空洞是已登记缺口 GAP-008，不是本批范围）
- 不得改 `internal/conformance/targetlayer.go`
- 不得跑容器
- 不得 `git add -A`

## 6. 回收时 lead 必做

1. `git log --oneline` 确认提交入库；`git status --short` 查残留
2. 逐条核对判据，**特别是 R6-1 判据 3 的反向验证结果**（绿而空的闸门比不交付更坏）
3. 确认 R6-3 **没有新建第二个 `checkClosedSetCoverage` 实现**、**没有删除任何文件**
4. 若R6-2 已执行：独立核实 v1 golden 零漂移（`git diff --stat -- testdata/ conformance/` 为空）