# S0-worktree 交付报告：建立迁移 worktree 并记录基线

> 历史基线报告。后续按测试名称及失败原因核对，不以失败总数代替回归检查。第三个 Pattern 测试的消息已经包含 PAT-SRCH-003，不能直接认定为码号漂移；2026-10-03 跨项目复验已确认 fixture 缺少必需 filter_operators，导致提前失败；下文旧“实得其他码/同类漂移”解释作废。基线按测试名和原因逐项核对，不以失败总数减少抵消新回归。原报告其余历史表述保留。

- **执行日期**：2026-10-03
- **任务**：[`../tasks/S0-worktree-baseline.md`](../tasks/S0-worktree-baseline.md)
- **性质**：环境搭建，不改代码
- **结论**：✅ 完成。worktree 已建立，基线已记录，硬闸门 `scc conformance` 全绿。

---

## 1. 环境

| 项 | 值 |
|---|---|
| `WT` | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` |
| 分支 | `integrate/sc-mini` |
| 基点 | `8a08cc8`（`feat(presentation): wire form groups and field-group blocks (X6)`） |
| Go 模块 | `github.com/Alan/SoftwareCompiler`，`go 1.26.3` |
| Go 工具链 | `go1.26.4 darwin/arm64` |
| 平台 | macOS（darwin/arm64） |

---

## 2. 验收命令与输出摘要

| # | 命令 | 期望 | 实测 | 判定 |
|---|---|---|---|---|
| 1 | `git -C $WT branch --show-current` | `integrate/sc-mini` | `integrate/sc-mini` | ✅ |
| 2 | `git -C $WT log -1 --format=%h` | `8a08cc8` | `8a08cc8` | ✅ |
| 3 | `go build ./...` | 通过 | exit 0，无输出 | ✅ |
| 4 | `go vet ./internal/...` | 通过 | exit 0，无输出 | ✅ |
| 5 | `go test ./...` | 5 处已知失败 | 18 包中 2 包 FAIL，**5 处失败** | ✅ 与清单一致 |
| 6 | `/tmp/scc-wt conformance` | 全绿 | **42/42 通过，exit 0** | ✅ 硬闸门通过 |

### 2.1 `go test ./...` 包级统计

| 分类 | 数量 |
|---|---|
| `ok` | 11 |
| `FAIL` | 2（`internal/bir`、`internal/pattern`） |
| `?`（无测试文件） | 5 |
| 合计包数 | 18（`go list ./...` = 18，其中 `./internal/...` = 16） |

### 2.2 `scc conformance`

```
conformant: BM Spec 0.3.0-rc.1 Level 2
  checks: 42
```

42 项全部 `✓`，零 `✗`，退出码 0。含计划 §6 点名的 `level2.backend_projection`、`level2.frontend_projection`、`level2.determinism`、`positive.determinism`。

---

## 3. `go test` 失败清单（5 处，全部为既存失败）

与任务文件 §验收 的预期清单**逐条吻合**，行号也完全一致。

| # | 包 | 测试 | 位置 | 症状 |
|---|---|---|---|---|
| 1 | `internal/bir` | `TestPositiveSamplesValidate/lifecycle` | `schema_consistency_test.go:90` | `PROC-004`：`conformance/level-2/lifecycle/business.ir.yaml:3` 的 `resources` 字段在 `bir.Document` 中不存在（`field resources not found in type bir.Document`） |
| 2 | `internal/pattern` | `TestDefaultRegistryHasExpectedPatterns` | `registry_test.go:24` | `KnownNames()` 返回 **28**，测试期望 **30** |
| 3 | `internal/pattern` | `TestExpandEntity_DuplicatePattern` | `registry_test.go:122` | 期望 `PAT-002`，实得 `PAT-003`（`entity Customer: pattern crud requires at least one field (PAT-003)`） |
| 4 | `internal/pattern` | `TestExpandEntity_MultiPatternMerge` | `registry_test.go:243` | 期望 `PAT-002`，实得 `PAT-003`（`entity Customer: lifecycle field "name" must be an enum (PAT-003)`） |
| 5 | `internal/pattern` | `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` | `registry_test.go:377` | 期望 `PAT-SRCH-003`，实得其他码（`entity Invoice: filter_operators must declare at least one operator (PAT-SRCH-003)`） |

**基线纪律**：以上 5 处为**后续所有任务的已知基线**。`go test` 失败数**只许减少，不许增加**；硬闸门是 `scc conformance`，当前全绿。

### 3.1 失败根因（实测定位，供后续任务参考）

本任务不修复任何失败，仅记录可查的根因：

**#2（28 vs 30）** — `patterns/registry/` 下实际有 **28** 个 yaml，与 `KnownNames()` 返回值一致；测试的 `want` 列表写了 30 个。差的两个是：

- `freeze-fieldlock`
- `merge`

即这两个 pattern 的 yaml 不在注册表里，而测试期望它们在。属**注册表内容缺失**，不是排序或大小写问题。

**#3 #4（`PAT-002` → `PAT-003` 漂移）** — 语义定义在 `patterns/registry/crud.yaml:224-231`：

| 码 | condition | 语义 |
|---|---|---|
| `PAT-002` | `params_not_well_formed` | 模式**参数**不合规 |
| `PAT-003` | `host_requirements_not_satisfied` | **宿主实体**不满足模式前提 |

失败 #3 的消息是 `pattern crud requires at least one field`，#4 是 `field "name" must be an enum`——两者都是对**宿主实体**的要求，不是对 `params` 的要求，因此实现报 `PAT-003` 是**语义正确**的，是**测试期望过时**。这印证了 DP 计划 §6 Phase 0 的判断：父仓存在与 sc-mini 同类的**诊断码语义漂移**问题。

**#5（`PAT-SRCH-003`）** — `PAT-SRCH-003` 定义在 `patterns/registry/search.yaml:430`，condition 为 `filter_operator_valid`（`search.yaml:273` 注释亦引用）。实得消息 `filter_operators must declare at least one operator` 语义上就是 `filter_operator_valid`，属同一类期望值与实现不一致。

---

## 4. 与计划不符之处（如实记录）

### 4.1 PARENT 未提交改动数是 **40**，不是 37

任务文件与 DP 计划 §6 Phase 0 都记录 PARENT 有 **37** 项未提交改动。**实测为 40 项**：

| 分类 | 数量 |
|---|---|
| 已跟踪文件被修改（`M`） | 26 |
| 未跟踪（`??`） | 14 |
| **合计** | **40** |

按验收要求「`git -C PARENT status --short | wc -l` 与开始前相同」——**本任务开始前为 40，结束后仍为 40，`git status --short | md5` 前后一致（`176be8d720abcdf2ad8bfae2c4053faa`）**，即 PARENT 未被本任务改动，验收通过。数字 37 → 40 的差异是计划记录之后 PARENT 又新增了 3 项改动所致，与本任务无关。

### 4.2 计划记录的 `go build` / `go vet` 范围比本任务窄

DP 计划 §6 Phase 0 记录的是 `go build ./internal/...` 和 `go vet ./internal/compile/...`（更窄）。本任务按任务文件 §步骤 5 跑的是更宽的 `go build ./...` 和 `go vet ./internal/...`，**两者均通过**。这是范围扩大，不是失败。

---

## 5. 交付物清单

| 路径 | 内容 |
|---|---|
| `$WT` | worktree 根目录 |
| `integrate/sc-mini` | 分支，基点 `8a08cc8` |
| `docs/planning/integrate-sc-mini/` | 25 个文件：`README.md`、`00-decisions.md`、两份 DP 规划文档、`tasks/` 下 21 个任务文件 |
| `docs/planning/integrate-sc-mini/reports/S0-worktree.md` | 本报告 |
| `/tmp/scc-wt` | 现编的 `scc` 二进制（仓库根的 `scc` 可能过期，一律现编到 `/tmp`） |

### 5.1 复制来源对照

| 目标 | 来源 |
|---|---|
| `2026-10-02-data-projection-two-layer-plan.md` | `PARENT/docs/planning/`（未纳入版本控制，`cp`） |
| `2026-10-02-data-projection-plan-review.md` | `PARENT/docs/planning/`（未纳入版本控制，`cp`） |
| `README.md` / `00-decisions.md` / `tasks/*` | `SC/docs/integrate-into-parent/` 整体（`cp -R`，非 `mv`） |

---

## 6. 未对 PARENT 做的操作（纪律自证）

| 禁止项 | 实际 |
|---|---|
| `git stash` | 未执行 |
| `git commit` | 未在 PARENT 执行 |
| `git checkout` / `git reset` / `git clean` | 未执行 |
| 格式化 | 未对 PARENT 任何文件跑 `gofmt` 或编辑器格式化 |
| 带入在途改动 | 未做。WT 建自 `8a08cc8` 的干净树，`git -C $WT status --short` 建库后为 0 项 |

**唯一对 PARENT 的操作**：`git worktree add`（只写 `.git` 元数据）+ 两次只读 `cp`。PARENT 工作树的 40 项改动字节级未变（`md5` 前后一致）。

---

## 7. 提交

在 WT 中执行 `git add docs/planning && git commit -m "chore: import integration plans and baseline"`。提交只含 `docs/planning/integrate-sc-mini/` 下的文档与本报告，**不含任何代码**。

---

## 8. 发现（任务范围外的问题，仅记录不处理）

1. **PARENT 改动数已从 37 增至 40**，DP 计划 §6 Phase 0 的记录过时。后续任务若以「37 项」为判断依据会误判，建议以本报告的 40 为准。
2. **`freeze-fieldlock` 与 `merge` 两个 pattern 的 yaml 缺失**（#2 根因）。这属于父仓 pattern 资产缺口，与 S3-0「pattern relanding 估算」直接相关，建议在 S3-0 里显式列入估算范围。
3. **父仓存在诊断码语义漂移**（#3 #4 #5 根因）：`PAT-002`（params 不合规）与 `PAT-003`（宿主要求不满足）语义边界清晰，是**测试期望过时**而非实现错误。DP 计划已提示「Phase 2 动 `PRES-PROJ-001` 判定时须留意同类漂移」——此处再次确认该风险真实存在，且形态一致：**同一个码在不同测试里被期望承担不同语义**。
4. **`internal/bir` 的 `lifecycle` fixture 与 `bir.Document` 不同步**（#1 根因）：`business.ir.yaml:3` 用了 `resources` 字段，但 `bir.Document` 无此字段。因为 `conformance` 硬闸门是绿的（conformance 走的是另一套加载路径），这个不一致被 `go test` 单独暴露。修它属于任务范围外，但它是 5 处失败里唯一一处**可能是真 bug**（其余四处是测试期望过时）——建议后续任务优先看这一处。
