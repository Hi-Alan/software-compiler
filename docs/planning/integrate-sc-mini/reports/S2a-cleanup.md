# S2a 清理：注册表期望集合修正 + `PAT-SRCH-002` 码表状态归位

范围：两项已裁决的漂移修正。**不删任何 Go 代码**，**不改** `spec/`、`theory/` 正文，**不改其他诊断码的状态**。

---

## 1. `TestDefaultRegistryHasExpectedPatterns` 的期望集合

### 问题

`internal/pattern/registry_test.go:24-25` 断言 `len(names) == len(want)`，但 `want` 列了 30 个名字，`DefaultRegistry().KnownNames()` 实际只返回 28 个，测试恒失败：

```
registry_test.go:25: KnownNames() count = 28, want 30
```

### 根因

`want` 里的 `freeze-fieldlock` 与 `merge` **从来不是已注册的 Pattern**：

| 名字 | 实情 |
|---|---|
| `freeze-fieldlock` | 只有 `internal/pattern/freeze_fieldlock_test.go`（`_test` 包），**无 `Name() string` 实现**，无对应 YAML。它测的是 `applyFreezeConjoin` 的组合行为（`approval.freeze_on_submit` × `field-security.writable_by`），不是独立 Pattern |
| `merge` | 是 `internal/pattern/merge.go` 里 `capabilityMerger` 的合并代数实现，被 `ExpandEntity` 内部调用，不是 Pattern |

即：缺的不是注册表里的项，而是测试期望集合里两个从未存在过的名字。

### 修改

只删这两个名字，别的一律不动：

```diff
 	want := []string{
 		"approval", "assignment", "attachment", "audit-log", "crud", "crud-behaviors",
-		"document-flow", "field-security", "freeze-fieldlock", "import-export",
-		"ledger", "lifecycle", "lookup", "master-detail", "merge",
+		"document-flow", "field-security", "import-export",
+		"ledger", "lifecycle", "lookup", "master-detail",
 		"multi-company", "notification", "org-scope", "ownership",
 		"permission-propagation", "rbac", "reporting", "search", "sequence",
 		"sharing", "snapshot", "stakeholder", "tree", "validation", "webhook",
 	}
```

### 关于「断言改为 `len(want)` 形式」

**已经是这个形式，无需改动。** 原断言是 `len(names) != len(want)`，不是硬编码的 `28` 或 `30`——本次失败纯粹是 `want` 列表本身多了两项。修完列表后该断言天然自洽，下一次新增 Pattern 只改列表、不改数字。

比对风格也保持原样：逐下标比较（`names[i] != want[i]`），未引入 `reflect.DeepEqual` / `slices.Equal`。`reflect`、`slices` 两个 import 为文件内其他测试所需，保留。

### 验证

实测 `DefaultRegistry().KnownNames()` 的 28 项与修正后的 `want` 逐项一致（临时探针，已删除）。测试转绿：

```
=== RUN   TestDefaultRegistryHasExpectedPatterns
--- PASS: TestDefaultRegistryHasExpectedPatterns (0.00s)
```

---

## 2. `PAT-SRCH-002`：从 `active` 改为 `reserved`

### 问题

码表把 `PAT-SRCH-002` 登记为 `active`（含义「search requires crud on the same host」），但**实现里没有任何路径能发出它**：

1. `internal/pattern/search.go:18` 的 `Requires()` 返回 `["crud"]`；
2. `internal/pattern/registry.go:207-217` 在调用任何 Pattern 的 `Expand` **之前**统一检查 `Requires()`，缺失即报 **`PAT-004`**；
3. 所以 `search.go:91-95` 的 `if !hasCrudPattern(ctx.Patterns) { … PAT-SRCH-002 }` 分支永不执行。

### 实测证据

自建最小 IR（实体只声明 `search`、不声明 `crud`）：

```yaml
version: "0.3"
app: { name: probe, title: Probe }
entities:
  - name: Invoice
    label: Invoice
    fields: [{ name: code, label: Code, type: string }]
    patterns:
      - name: search
        params: { fields: [code], filter_operators: [eq] }
```

```
$ scc validate /tmp/probe_nocrud
  error PAT-004 at : entity Invoice: pattern "search" requires missing pattern "crud"
```

报出的是 `PAT-004`，不是 `PAT-SRCH-002`。且该码**零 conformance 覆盖**。

这是确定的漂移：码表声称 Active，实现里没有任何路径能发出它。RFC-0016 调研已把它列为 F3 并归入 S2a（码表清理）。

### 修改

**`internal/diagnostic/codes.go`** —— 状态 `active` → `reserved`，并在 `Meaning` 与紧邻注释里注明不可达原因：

```go
// PAT-SRCH-002 is unreachable today: search.Requires() returns ["crud"], and
// ExpandEntity checks Requires() before calling any Expand (registry.go,
// requires pre-check), so a host without crud fails with PAT-004 first. The
// hasCrudPattern branch in search.go is therefore dead. This code is reserved
// rather than deleted; it activates if the crud precondition is ever relaxed.
{Code: "PAT-SRCH-002", …, Meaning: "search requires crud on the same host (unreachable: PAT-004 fires first because search.Requires()[\"crud\"])", Status: StatusReserved},
```

**`patterns/registry/search.yaml`** —— 两处声明（`requires:` 的 `diagnostic:` 与 `diagnostics:` 的条目）都**没有 `status` 字段**：实测全仓 25 个 registry YAML 的 `diagnostics:` 段只出现 `severity` / `condition` / `description` / `message` / `note` / `when_applies` / `op` 七个键，**没有任何 YAML 把某个码标为 active**，所以 YAML 侧不存在与码表冲突的状态声明，无需改状态。

改为按仓库既有先例（`patterns/registry/ledger.yaml:451` 的 `note: Reserved; …`）给两处各加一条 `note`，把不可达原因写进契约：

- `requires:` 的 `pattern_composition` 条目 —— 加 `note:`，说明这是意图声明而非实际发出的码，`PAT-004` 先触发；
- `diagnostics:` 的 `PAT-SRCH-002` 条目 —— 加 `note:`，标明码表状态为 reserved、当前不可达、无调用点发出。

**改动最小化说明**：只加 `note:`（仓库已在用的键），不改 `severity`、`condition`、`description`，不删条目，不动 `search.yaml` 的其余部分。

### 明确不做

- **不删** `internal/pattern/search.go:91-95` 的死分支——删它属S3b 范畴，是独立决定。本任务只动码表状态。
- 不改其他任何诊断码的状态。

### 验证

```
$ scc codes | grep SRCH-002
| `PAT-SRCH-002` | error | PAT | reserved | search requires crud on the same host (unreachable: PAT-004 fires first because search.Requires()["crud"]) |
```

码表总数仍为 72 条；`reserved` 由 5 条变为 6 条（`KERN-013`、`KERN-014`、`PRES-PROJ-005/006/007` + 新增的 `PAT-SRCH-002`）。

`search.yaml` 经 `gopkg.in/yaml.v3` 实际解析通过，两条 `note` 均落在预期条目上（临时校验测试，已删除）。

---

## 硬闸门

| 闸门 | 结果 |
|---|---|
| `go build -o /tmp/scc-cl ./cmd/scc` | ✅ 通过 |
| `/tmp/scc-cl codes \| head` | ✅ 正常输出表头与数据行 |
| `/tmp/scc-cl conformance` | ✅ **42/42 通过，0 失败，exit 0** |
| `go test ./...` | ⚠️ 剩 **2 处**基线失败（见下） |

### `go test ./...` 逐项核对

剩余失败 **2 处**，与已知基线**完全吻合**（按名称核对）：

| 测试 | 包 | 状态 |
|---|---|---|
| `TestPositiveSamplesValidate` | `internal/bir` | 既存失败，**本任务不涉及**（基线项，未触碰） |
| `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` | `internal/pattern` | 既存失败，**本任务不涉及**（根因是Endpoint identity key，属 RFC-0016） |
| ~~`TestDefaultRegistryHasExpectedPatterns`~~ | `internal/pattern` | ✅ **本任务消除，已转绿** |

基线 3 处 → 现2 处，减少的正是本任务负责的那一项。**没有为凑数字放宽任何其他断言。**

### 锁步测试

`internal/diagnostic` 三个测试全绿，码字符串锁步未受影响：

```
--- PASS: TestCodeTableMatchesConstants (0.00s)
--- PASS: TestEveryCodeLiteralIsRegistered (0.05s)
--- PASS: TestNoSpecClauseIsRegistered (0.00s)
```

`TestCodeTableMatchesConstants` 显式接受 `active` 与 `reserved` 两种状态（`codes_lockstep_test.go:72`），故状态翻转本身合规；本次未新增或改名任何码字符串，`TestEveryCodeLiteralIsRegistered` 的双向扫描不受影响。

### gofmt

`internal/diagnostic/codes.go` gofmt 干净。`internal/pattern/registry_test.go` 仍被 `gofmt -l` 列出，但**这是既存漂移**：改动前`git stash` 验证同一文件同样被列出，且 `gofmt -d` 显示差异全部位于第 207行及以后（其他测试的 map 对齐与 var 块对齐），**与本次编辑的 16–23 行无关**。按任务要求未对该文件做整体格式化，避免把无关的既存格式问题卷入本次提交。

---

## 变更文件清单

| 文件 | 改动 |
|---|---|
| `internal/pattern/registry_test.go` | 从 `want` 删 `freeze-fieldlock`、`merge`（2 项） |
| `internal/diagnostic/codes.go` | `PAT-SRCH-002` 状态 `active`→`reserved`，加注释与 `Meaning` 后缀 |
| `patterns/registry/search.yaml` | `requires:` 与 `diagnostics:` 各加一条 `note:`，说明不可达 |
| `docs/planning/integrate-sc-mini/reports/S2a-cleanup.md` | 本报告 |

## 遗留 / 转交

- **`search.go:91-95` 的死分支仍在**。码表标`reserved` 后，它成为「已登记但确认不可达」的死代码，删除属 S3b 范畴。本任务按约定保留。
- `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` 的根因（Endpoint identity key）属 RFC-0016，不在本任务范围。