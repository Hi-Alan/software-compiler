# S3d 切换执行计划（A→B→C 三批）

- **任务书**：`docs/planning/integrate-sc-mini/tasks/S3d-pipeline-cutover.md`
- **裁决背景**：`docs/planning/integrate-sc-mini/PROGRESS.md` §16.2（A→B→C 三批的由来）、§16.3（`crm-gin` T2 空洞）
- **基线**：`47e5d25`（本批前置提交，见 §0）
- **本文件状态**：⛔ **计划文档，未执行任何一步**。A 批需 owner 明确放行才能开始（任务书 `:5` 原文「规模中。动手前先请人确认」）。

---

## 0. 本批已完成的唯一改动（前置保护，非切换本体）

S3d B 批的前置项之一：闭集机制级负例移植到 v2 入口。

- **提交**：`47e5d25`
- **文件**：`internal/conformance/closedset_v2_mechanism_test.go`（新建，149 行，**只增不改**）
- **为什么必须先做**：`internal/conformance/closedset_test.go` 的 5 个测试里 4 个是覆盖机制自身的负例
  （`:85` `RejectsInertValue` / `:107` `RejectsIndistinguishableSiblings` / `:127` `ReportsInjectFailure` /
  `:145` `ValidatesInput`），全部走 v1 入口 `CheckClosedSetCoverage`（`internal/conformance/closedset.go:41`）。
  v2 入口 `CheckV2ClosedSetCoverage`（`closedset.go:53`）此前**没有任何**机制级负例。B 批删 v1 时这 4 条随之消失且无替代。
- **夹具不能照搬**：v1 用的 `emphasisSample`（`closedset_test.go:15`）+ `plainListView`（`:32`）经 `writeBaseSample`（`:43`）
  写 `presentation.yaml`，用 `labelPatch`（`:57`）打 `/views/0/columns/0/label`；而 `runV2`
  （`internal/compile/compile.go:239` 起）全程不读 `presentation.yaml`（PS 接入 v2 仍是 pending 批，PROGRESS §15 第 9 项）。
  改用 v2 可消费的 `v2ConstraintKindSample`（`closedset_v2_test.go:63`）+ `writeV2Sample`（`:90`）+ `probePatches`（`:103`）。
- **inert 样本的选取依据**：`v2ConstraintKindSample` 的 probe 字段本身即 `type: boolean`，重声明 `boolean` 是合法但逐字节不变的值；
  这与 `closedset_v2_test.go:146-151` 记录的「boolean 字段类型不产出 constraint kind」是同一惰性。
- **反向证有牙（4/4）**：隔离 worktree `/tmp/s3d-prep-teeth` @ `a48c1f5`（已清理），逐项破坏 `closedset.go` 实现后重跑：

  | # | 破坏方式 | 对应测试 | 结果 |
  |---|---|---|---|
  | 1 | `if treeEqual(tree, base)` → `if false && ...` | `RejectsInertValue` | 红 → 恢复后绿 |
  | 2 | `if treeEqual(tree, trees[previous])` → `if false && ...` | `RejectsIndistinguishableSiblings` | 红 → 恢复后绿 |
  | 3 | inject 错误由 return 改为 `continue` | `ReportsInjectFailure` | 红 → 恢复后绿 |
  | 4 | 删掉三条输入校验 if | `ValidatesInput` | 3 个子测试全红 → 恢复后绿 |

  恢复后隔离树 `-run TestV2` 共 15 个 PASS（8 既有 v2 函数 + 4 新增父测试 + 3 子测试）。

- **⛔ 本批未改任何切换相关文件**：`closedset.go` / `closedset_test.go` / `compile.go` / `cmd/scc/**` 全部未动。

---

## 1. 规模数据复核（本批独立复核，2026-10-11 @ `47e5d25`）

⚠️ **依赖面数字与 PROGRESS §16.2 记载不一致**。§16.2 记「28 文件 import `internal/tir`、12 引用 `internal/pass`、9 引用 `internal/render/pipeline`」——
那是**含三个待删目录自身**的原始计数。剔除目录内部引用后的**真实外部依赖面**是下面这组
（两种独立手段复验：`grep -rln` 与 `go list -deps ./cmd/scc`）：

| 对象 | 行数 | .go 文件 | 非 .go 文件 | 外部依赖文件数 |
|---|---|---|---|---|
| `internal/tir` | 397 | 1 | 0 | **8**（§16.2 记 28） |
| `internal/pass` | 4101 | 24 | 0 | **7**（§16.2 记 12） |
| `internal/render/pipeline` | 3500 | 21 | 0 | **1**（§16.2 记 9） |
| **合计** | **7998** | **46** | **0** | — |

- 行数与 §16.2 完全吻合（397 + 4101 + 3500 = 7998）。
- v1 模板 `templates/{laravel,laravel-cap,vue,vue-cap}` = 96 + 100 + 59 + 64 = **319 个文件**，与 §16.2 吻合。
- **真实外部依赖面合计 13 个文件**（8 ∪ 7 ∪ 1，去重后）：

  | 文件 | 依赖 |
  |---|---|
  | `internal/compile/compile.go` | tir + pass + render/pipeline（**唯一同时依赖三个的**） |
  | `internal/compile/x6_test.go` | tir |
  | `internal/compile/input_contract_test.go` | pass |
  | `internal/conformance/runner.go` | pass |
  | `internal/conformance/analytics.go` | pass |
  | `internal/conformance/analytics_artifacts.go` | pass |
  | `internal/conformance/negativepatch.go` | tir |
  | `internal/conformance/traceability_test.go` | tir |
  | `internal/presentation/spec.go` | tir |
  | `internal/presentation/spec_test.go` | tir |
  | `internal/render/registry.go` | tir |
  | `internal/render/registry_test.go` | tir |
  | `internal/analytics/pipeline_test.go` | pass |
  | **`cmd/scc/analytics.go:15`** | pass |

- ⚠️ **`cmd/scc/analytics.go:15` 直接 import `internal/pass`**。任务书说「`cmd/scc/main.go` 不直接 import v1 三包」是对的
  （`main.go:33` 只用 `compile.PipelineV1` 常量，经 `compile.Run` 分派），但**整个 `cmd/scc` 包仍直接依赖 `internal/pass`**。
  这是 B 批的隐藏工作量，容易被漏掉。

---

## 2. A 批：默认管线翻 v2（不删任何东西）

### 动作（两处，各一行）

| # | 文件:行 | 现状 | 改为 |
|---|---|---|---|
| A1 | `internal/compile/compile.go:88-90` | `if opts.Pipeline == "" { opts.Pipeline = PipelineV1 }` | `PipelineV2` |
| A2 | `cmd/scc/main.go:33` | `pipeline := compile.PipelineV1` | `compile.PipelineV2` |

- ⚠️ **两处都要改**。只改 A1 时 `compile.Run` 默认走 v2，但 `cmd/scc` 的 CLI 变量已显式初始化为 `PipelineV1`，
  会**覆盖** A1 的默认值 ⇒ 实际仍跑 v1。A2 是真正的生效点。
- ⚠️ A1 的兜底与 A2 的显式初始化**语义重叠但不相等**：A1 服务库调用方，A2 服务 CLI。
  改完后 `compile.go:100` 的 `unknown pipeline %q (allowed: v1, v2)` 错误文案暂不动（B 批删 v1 时才收敛为只允许 v2）。

### 可回滚性

✅ **改两个默认值即回滚**，不涉及任何删除/改名。

### 判据

1. 四套 target 的 T1/T2 在新默认下全绿。
2. 双轨 acceptance 8/0/0 全绿。
3. ⛔ 若 `crm-gin` 的 T2 空洞（§5 前置项 2）未裁决，A 批**不能开始**——见下。

### ⛔ 前置门（硬）

- §5 的前置项 1–4 全部闭合。
- **owner 明确放行**（任务书 `:5`）。

---

## 3. B 批：删 v1

### 3.1 精确删除清单（逐文件，46 个）

⚠️ 禁止目录通配（`rm -rf internal/pass`）。逐文件 `git rm`：

```
# internal/tir (1)
internal/tir/types.go

# internal/pass (24)
internal/pass/actions.go
internal/pass/actions_test.go
internal/pass/contract.go
internal/pass/contract_test.go
internal/pass/documentflow_contract.go
internal/pass/documentflow_contract_test.go
internal/pass/documentflow_lower.go
internal/pass/documentflow_lower_test.go
internal/pass/expand.go
internal/pass/expand_composition_test.go
internal/pass/expand_test.go
internal/pass/field_expand.go
internal/pass/input_contract.go
internal/pass/input_contract_composite_test.go
internal/pass/lower.go
internal/pass/lower_order_test.go
internal/pass/multicompany_lower.go
internal/pass/multicompany_lower_test.go
internal/pass/naming.go
internal/pass/normalize.go
internal/pass/normalize_test.go
internal/pass/relation.go
internal/pass/reporting.go
internal/pass/service.go

# internal/render/pipeline (21)
internal/render/pipeline/backend_schema_guard_test.go
internal/render/pipeline/bigint_test.go
internal/render/pipeline/casts_determinism_test.go
internal/render/pipeline/context.go
internal/render/pipeline/crud_backend.go
internal/render/pipeline/crud_backend_vm.go
internal/render/pipeline/crud_frontend.go
internal/render/pipeline/discover.go
internal/render/pipeline/discover_test.go
internal/render/pipeline/engine.go
internal/render/pipeline/globals.go
internal/render/pipeline/manifest.go
internal/render/pipeline/numeric_rounding_test.go
internal/render/pipeline/ops.go
internal/render/pipeline/paths.go
internal/render/pipeline/paths_test.go
internal/render/pipeline/pattern_contract_test.go
internal/render/pipeline/prohibited_test.go
internal/render/pipeline/renderer.go
internal/render/pipeline/soft_delete_filename_determinism_test.go
internal/render/pipeline/soft_delete_test.go
```

合计 **46 个唯一 .go 文件**（1 + 24 + 21，已用 `find ... | sort -u | wc -l` 独立核实）。
执行前仍须用 `git rm --dry-run` 复核条数——**以命令输出为准，不以本文档抄录为准**。

另删 v1 模板目录（319 个文件，⚠️ 逐路径确认，⛔ 不用 `rm -rf` 通配）：

```
templates/laravel/        (96)
templates/laravel-cap/   (100)
templates/vue/            (59)
templates/vue-cap/       (64)
```

### 3.2 删除后必须修的引用点

| 文件 | 处理 |
|---|---|
| `internal/compile/compile.go:25` | 删 `internal/tir` import + `runV1` 函数体 |
| `cmd/scc/analytics.go:15` | ⚠️ **删 `internal/pass` import**——改用 v2 等价物或一并删除该功能；**不可留下悬空 import** |
| `internal/conformance/closedset.go:41` | 删 `CheckClosedSetCoverage`（v1 入口）及其测试 `closedset_test.go` 整文件 |
| `internal/conformance/closedset_test.go` | ⛔ B 批删此文件（它还要走 v1 管线，所以本批只能新增不能删） |
| `internal/conformance/{runner,analytics,analytics_artifacts}.go` | 依赖 `internal/pass`，逐个确认是 v1-only 还是共用 |
| `internal/conformance/negativepatch.go`、`traceability_test.go` | 依赖 `internal/tir` |
| `internal/presentation/spec*.go`、`internal/render/registry*.go`、`internal/compile/x6_test.go`、`internal/compile/input_contract_test.go`、`internal/analytics/pipeline_test.go` | 依赖 v1 包，逐个确认替代物 |

### 3.3 可回滚性

❌ **不可逆**，只能靠快照。删除前必须完成 §4 快照。

### 3.4 判据

1. `go build ./...` 绿、`go vet ./...` 绿。
2. conformance 全绿。
3. ⛔ **删除前后 v2 产物逐字节一致**（见 §4.3）。
4. 无悬空 import（`go build` 是唯一可靠检查，`grep` 会漏）。

---

## 4. 快照与回滚程序（任务书 `:22-27` 的具体化）

### 4.1 前置：WT 改动已成可恢复提交

```bash
cd <WT>
git status --short                 # 必须为空，或已逐条登记
git log --oneline -1                # 记录完整 SHA
git rev-parse --abbrev-ref HEAD     # 记录分支
```
⚠️ 本项目实测：共享 WT 上常有**他人未提交改动**。本批撰写时就观测到
`internal/lower/lower.go`、`internal/pattern/merge.go`、`internal/compile/v2_authz_test.go` 处于已修改未提交状态。
**这些不是 S3d 的改动，不得混入 S3d 的提交，也不得当作 S3d 的回归。**

### 4.2 快照（在 WT 外独立目录）

```bash
SNAP=/Users/edo/s3d-snapshots/$(date +%Y%m%d-%H%M%S)-$(git rev-parse --short HEAD)
mkdir -p "$SNAP"/{v1,v2,manifests}

# 四套 target × v1/v2 全样例产物
for target in laravel laravel-cap vue vue-cap; do
  for pipe in v1 v2; do
    # 用固定的 $SCC_BIN，避免构建差异混进产物比对
    "$SCC_BIN" compile examples/crm -o "$SNAP/$pipe/$target" \
      --pipeline "$pipe" --templates templates
  done
done

# SHA256 清单
(cd "$SNAP" && find v1 v2 -type f | sort | xargs shasum -a 256 > manifests/SHA256SUMS.txt)

# 生成命令 + 环境指纹（Go 版本、commit SHA、平台）
{
  echo "commit: $(git rev-parse HEAD)"
  echo "branch: $(git rev-parse --abbrev-ref HEAD)"
  echo "go: $(go version)"
  echo "uname: $(uname -srm)"
  echo "binary: $(shasum -a 256 "$SCC_BIN")"
} > manifests/ENV.txt
```

- ⛔ **备份目录不得作为编译输出目录**（否则快照被后续运行覆盖）。
- 快照路径写进 `reports/S3d.md`。

### 4.3 删除/改名后逐字节比对

```bash
for target in laravel laravel-cap vue vue-cap; do
  "$SCC_BIN" compile examples/crm -o "$SNAP/after/$target" --pipeline v2 --templates templates
  diff -r "$SNAP/v2/$target" "$SNAP/after/$target" || echo "DIFF in $target"
done
```
**任何差异先停下调查**，不继续下一批。（C 批改名后再跑一次。）

### 4.4 恢复

- ⛔ **禁止破坏性 `git reset --hard`**。
- 恢复分支：`git checkout -b s3d-recovery <记录的 SHA>`
- 共享分支上的 B/C 批用 **`git revert <sha>`** 切换恢复。
- 已发布输出用 §4.2 的验证快照恢复。

---

## 5. B 批前必须先闭合的前置项

| # | 前置项 | 状态 | 证据 |
|---|---|---|---|
| 1 | **闭集机制级负例移植**（4 条） | ✅ **本批已完成**（`47e5d25`） | §0；4/4 反向证有牙 |
| 2 | **`crm-gin` 的 T2 空洞裁决** | ⛔ **未闭合** | `conformance/targets.yaml:40-47` 声明 `required: true` 但 `scenarios: false`；`targetlayer.go:180` 的 `if entry.Scenarios` 使它**连 skipped 都不记**，闸门结构上看不见。根因是 gin `runtime.reset` 声明为 `rm -f` 删文件，而服务进程持旧 inode 的 fd（T2-target-filter.md:88）。**owner 需回答 PROGRESS §16.3 问题 2** |
| 3 | T12a 的 T1/T2 在四套 target 产物上实际执行 | ⛔ 未闭合 | 任务书 `:19` |
| 4 | S3b 各报告的 v1/v2 产物 diff 回归数 = 0 | ⛔ 未闭合 | 任务书 `:18` |
| 5 | S3-0 行为矩阵每项有 T12a 实际通过证据 | ⛔ 未闭合 | 任务书 `:31` |
| 6 | `internal/pattern/merge.go` 与 `conformance/targets.yaml` 的并行改动落地 | ⛔ 未闭合 | 本批撰写时两文件均有他人未提交改动；B 批会删 `internal/pass` 触及 `merge.go` 同域 |

---

## 6. C 批：改名

### 6.1 改名映射表

| 旧路径 | 新路径 | 类型 |
|---|---|---|
| `internal/tir2/` | `internal/tir/` | 包（B 批已腾空该路径） |
| `templates/laravel.v2/` | `templates/laravel/` | 目录（B 批已腾空） |
| `templates/laravel-cap.v2/` | `templates/laravel-cap/` | 目录（B 批已腾空） |
| `templates/vue.v2/` | `templates/vue/` | 目录（B 批已腾空） |
| `templates/vue-cap.v2/` | `templates/vue-cap/` | 目录（B 批已腾空） |

- `internal/tir2` = 8 个 `.go` 文件，外部依赖面 **47 个文件**（C 批的真正工作量，远大于 B 批）。
- ⚠️ **任务书改名表漏了 `templates/gin.v2/`**。实际 `templates/*.v2` 有 **5 个**：`gin.v2`、`laravel.v2`、
  `laravel-cap.v2`、`vue.v2`、`vue-cap.v2`（`ls -d templates/*.v2` 核实）。gin 同样必须改名，否则改名后
  laravel/vue 有正式名而 gin 仍叫 `.v2`，`Discover` 只会加载 `.v2` 后缀的目录 ⇒ **gin target 直接消失**。
  **此项须 owner 裁决是否纳入 C 批。**

### 6.2 ⚠️ C 批不是纯机械改名 —— 有协议耦合

`.v2` 后缀**不是装饰，是 target 发现协议的一部分**：

- `internal/render/v2/discover.go:29` — `if !d.IsDir() || !strings.HasSuffix(d.Name(), ".v2") { continue }`
  ⇒ 目录一旦去掉 `.v2`，**`Discover` 会跳过它，所有 target 都不被发现**。
- `internal/render/v2/target.go:59` — `const manifestName = "target.v2.yaml"`
  ⇒ manifest 文件名也带 `.v2`。
- `internal/render/v2/discover.go:21` — 注释明确：「target ID 是 manifest 的 name，**不是目录名**，所以 `.v2` 后缀
  是布局事实、绝不泄漏到 ID 里」。

⇒ C 批**必须同步改发现协议**（`discover.go:29` 的后缀判断 + `target.go:59` 的 manifest 常名 + 全部
`templates/*/target.v2.yaml` 文件名 + 相关测试与文档），否则 B/C 判据里的「v2 产物逐字节一致」会**必然失败**。
这不是「机械但不可逆」，而是**协议变更**。任务书 `:48` 与 PROGRESS §16.2 的「机械」描述不准确。

### 6.3 可回滚性

❌ 不可逆（且因 §6.2 的协议耦合，回滚需同时回退发现逻辑）。

### 6.4 判据

1. 同 B 批判据 1–2。
2. ⛔ **改名后再做一次 v2 产物逐字节比对**（任务书 `:55` 明确要求「改名之后再比较一次」）。
3. 验收判据 `rg -n "pipeline v1|tir2|\.v2" --type go` 无命中（执行方式见 §7）。
4. `ARCHITECTURE.md` / `MVP.md` / `AGENTS.md` 的管线描述同步更新（任务书 `:49`，遵守「文档不超前于代码」）。

---

## 7. 每批通用判据的执行方式

### 7.1 ⚠️ 本机无 `rg` 二进制

已核实：`command -v rg` → **NOT FOUND**。任务书 `:53` 的验收命令 `rg -n "pipeline v1|tir2|\.v2" --type go`
**在本机无法直接执行**，替代方案：

```bash
# 用 grep -E（等价正则）
grep -rnE 'pipeline v1|tir2|\.v2' --include='*.go' . ; echo "exit=$?"
```
- ⛔ **禁止写成 `grep -rn "pipeline v1|tir2|\.v2"`**（BSD grep 无 `-E` 时 `|` 是**字面量**）。
  已实测：`printf "tir2\n" | grep "tir2|tir"` 退出码 **1**（假阴性，看起来像「已清理干净」），
  而 `grep -E "tir2|tir"` 退出码 **0**（正确命中）。
- 也可用 IDE 的 Grep 工具（正则已启用）。
- **否定性结论必须两种独立手段复验**：「没采到」≠「不存在」。例如「`pipeline v1` 无命中」应同时用
  `grep -rnE 'pipeline v1' --include='*.go'` 与 `grep -rnE 'PipelineV1' --include='*.go'` 各查一遍。

### 7.2 通用判据

| # | 判据 | 命令 | 通过标准 |
|---|---|---|---|
| 1 | 无 v1 残留引用 | §7.1 的 `grep -E`（两种手段） | 无命中 |
| 2 | 构建 | `go build ./... && go vet ./...` | 退出 0 |
| 3 | conformance | `./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/conformance` | PASS |
| 4 | 产物一致 | §4.3 的 `diff -r` | 无差异 |
| 5 | 测试无新增失败 | `regress.sh test`（⛔ 禁止手工 `go test ./...`） | 无新增失败 |

### 7.3 低本回归纪律

- ⛔ 禁止手工 `go test ./...`；一律走 `regress.sh`。
- ⛔ 禁止把原始日志贴回上下文，只读一行摘要。
- ⚠️ 若 `regress.sh` 提示「复用旧二进制」（`build_scc` 的 WARNING 分支，`regress.sh:103`），
  **先查是不是有别人的未提交改动**再判断结果——脚本自己已注明「静默复用正是本项目产生幽灵失败的原因」。

---

## 8. 未完成判据与原因

| 判据 | 状态 | 原因 |
|---|---|---|
| A 批执行 | ⛔ 未做 | 需 owner 放行；本批只出计划 |
| B 批执行 | ⛔ 未做 | 前置项 2–6 未闭合 |
| C 批执行 | ⛔ 未做 | 同上；且 gin 改名范围待裁决 |
| §4.2 快照实际生成 | ⛔ 未做 | 属 A/B 批动手前的动作，本批不执行 |
| `cmd/scc/analytics.go` 的 pass 依赖如何处置 | ⛔ **未裁决** | 该文件 import `internal/pass`，B 批必然触及；改用 v2 等价物还是删除功能需 owner 定 |
| `templates/gin.v2` 是否纳入 C 批 | ⛔ **未裁决** | 任务书改名表只列 4 个，实际有 5 个 `.v2`；不改则 gin target 会在改名后消失 |

### 本批已完成判据

| 判据 | 结果 |
|---|---|
| 4 个机制级负例移植到 v2 入口 | ✅ 4/4（`TestV2ClosedSetCoverageRejectsInertValue` / `...RejectsIndistinguishableSiblings` / `...ReportsInjectFailure` / `...ValidatesInput`） |
| 每条反向证有牙 | ✅ 4/4（隔离 worktree `/tmp/s3d-prep-teeth` @ `a48c1f5`，逐项破坏→红→恢复→绿） |
| 证据入库 | ✅ 测试文件已入库 `47e5d25`；本报告入库（见 §9） |
| 既有 v2 闭集测试一条不少 | ✅ 8 个函数全在、期望值未改（`closedset_v2_test.go` 4 个 + `closedset_v2_authz_test.go` 4 个） |
| `regress.sh test -r ClosedSet` | ✅ PASS |
| `regress.sh build` | ✅ PASS |
| `regress.sh test ./internal/conformance` | ⚠️ 2 个 FAIL，**归因于他人未提交的 `internal/lower/lower.go`**（golden mismatch `conformance/level-2/quote-to-cash/expected/capability.ir.yaml`），非本批引入 |
| 既有 v1 测试期望值 | ✅ 未改（`closedset_test.go` 未触碰） |

> ⚠️ **本批撰写期间主 WT 上观测到的并行改动**（**不是本批引入，不应算作 S3d 回归**）：
> `internal/lower/lower.go`、`internal/pattern/merge.go`、`internal/compile/v2_authz_test.go` 已修改未提交；
> `internal/pattern/merge_ownership_test.go` 未跟踪；`.workbuddy/**` 有改动。
> 另：`9cac3a1`（他人文档提交）在本批开工后出现，使 HEAD 从 `a48c1f5` 前进——**并行 agent 在同一 WT 提交**。

---

## 9. 证据口径

- 本报告全部规模数据由本批在 `47e5d25` 独立复核（`find`/`wc -l`/`grep -rln`/`go list -deps`），**未直接采信** PROGRESS §16.2 的数字。
- 反向证有牙在**隔离 worktree** 完成（`git worktree add --detach /tmp/s3d-prep-teeth a48c1f5`），
  ⛔ 全程未用 `git checkout <commit> -- <dir>`；两个隔离 worktree 均已 `git worktree remove` 清理。
- 测试文件**已入库**（`47e5d25`）——本项目已两次栽在「结论对但证据只在 /tmp」，那等于没有回归保护。