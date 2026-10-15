# R62 — TestCompilePipelineFlag 红测试修复 + C1 引入点实测坐实

任务：修复已合入主线的红测试 `TestCompilePipelineFlag`，并实测坐实其由 C1 机械改名引入。

- 基线 SHA：`b18282f4bc344b64eb169b7d68dd04cde3495a00`（= 派发时 HEAD `b18282f`）
- 被测文件：`internal/compile/compile_test.go`（唯一被授权改动文件）
- 修复提交：见文末「提交」

---

## 阶段 0 — 坐实「C1 前是绿的」（强制）

```bash
git worktree add --detach /tmp/r62-pre 35436ac
cd /tmp/r62-pre && go test ./internal/compile/ -run TestCompilePipelineFlag; echo "EXIT=$?"
```

- 结果：`EXIT=0`
- 输出首行：`ok  github.com/Alan/SoftwareCompiler/internal/compile  0.563s`
- 结论：**C1 前该测试为绿**，归因成立（非「归因相反」）。worktree 已 `git worktree remove -f /tmp/r62-pre` 清理。

### 归因复核（`git show a589e9d -- internal/compile/compile_test.go`）

C1 对 `compile_test.go` 仅 `1 insertion, 2 deletions`，命中的是 required 列表中的两个含 `.v2` 字面量：

```
-  []string{"ir/backend.ir.v2.yaml", "ir/frontend.ir.v2.yaml", "ir/capability.ir.yaml", ".scc-manifest.json"}
+  []string{"ir/backend.ir.yaml",     "ir/frontend.ir.yaml",     "ir/capability.ir.yaml", ".scc-manifest.json"}
```

两处 forbidden 列表里的 `ir/backend.ir.yaml` / `ir/frontend.ir.yaml` **不含 `.v2`**，未被机械替换命中；但改名后这两个字面量**变成新的 required 名** ⇒ forbidden 与 required 重叠，逻辑互斥。与 lead 证据链一致。

---

## 阶段 1 — 修复要点

判据（本仓 §5 S6「测试变红先问被测物错还是测试错」）：`:62` 的 required 全部通过 ⇒ **产物侧正确**；两列表互斥 ⇒ **测试数据错**。故**只改测试**，不动实现，不净削弱断言。共两处：

1. **`:67` 段**（v2 IR-only）
   - 从 forbidden 列表**删除** `"ir/backend.ir.yaml"`、`"ir/frontend.ir.yaml"`（它们已是 required 名，作为 forbidden 无可观测对象）。
   - **保留** `"backend"`、`"frontend"`（查渲染产物目录，仍有效）。
   - **补等价/更强断言**：`filepath.Glob(v2out/ir/*.ir.v2.yaml)` 必须为空 —— 「旧命名不得复现」。
2. **`:88` 段**（v2 有 backend 无 frontend）
   - 同样**删除**这两项 IR 文件名，**保留** `"frontend"` 目录项。
3. 两处均**加注释写清为什么删**，并保留原「pins the --pipeline contract」测试意图注释（`:35-38` 未改动）。

净效果：删除的是「已无观测对象」的字面量，新增的形态度断言**只增不减**断言强度。

---

## 阶段 2 — 门禁（全绿）

| 门禁 | 命令 | 结果 |
| --- | --- | --- |
| 单测 | `go test ./internal/compile/ -run TestCompilePipelineFlag -v` | `--- PASS` / `ok ... 0.582s` |
| 整包 | `go test ./internal/compile/...` | `ok ... 1.046s` |
| **全量** | `go test ./...` | **20 包 ok / 0 FAIL**（7 包 `[no test files]`，非 FAIL） |
| 格式 | `gofmt -l internal/compile/compile_test.go` | 输出为空 |

全量无其它红。

---

## 阶段 3 — 突变验证（证明断言承重）

写入侧 IR 产物名位于 `internal/compile/compile.go:282`（`writeYAML(..., "backend.ir.yaml", ...)`）。两次临时改实现 + 还原：

### 突变 A（lead 指定）
把写入名 `backend.ir.yaml` → `backend.ir.v2.yaml`。重跑：

```
--- FAIL: TestCompilePipelineFlag (0.01s)
    compile_test.go:64: v2 output missing ir/backend.ir.yaml: ... no such file or directory
```

变红于 `:64`（required 缺失）——该突变命中的是 required 断言，未触达新 glob 断言。

### 突变 B（隔离证明新断言承重）
保留正确写入 `backend.ir.yaml`（required 仍满足），**额外**写一份游离 `backend.ir.v2.yaml`。重跑：

```
--- FAIL: TestCompilePipelineFlag (0.02s)
    compile_test.go:86: v2 IR-only output must not contain old-named IR files: [.../003/ir/backend.ir.v2.yaml]
```

变红于 `:86` —— 即**新增的 `*.ir.v2.yaml` 形态度断言确实承重**（required 满足时仍能抓到旧名复现）。

### 还原
两次均以 `git checkout -- internal/compile/compile.go` 还原；还原后测试复绿（`ok ... 0.373s`），`git diff --name-only` 中不再含 `compile.go`（仅剩本任务授权的 `internal/compile/compile_test.go` 及派发时已存在的兄弟会话脏文件）。

---

## 未决项

- 无功能层面未决项。本仓教训（供后续机械改名批次参考）：机械字符串替换**无法区分**「作为新名被要求」与「作为旧名被禁止」的同一字面量；改名批次需对 required/forbidden 这类语义相反的清单做**人工复核**，而不仅是文本命中。
- 兄弟会话在途脏文件 `internal/conformance/targetlayer.go` 及文档类改动**未触碰**。

---

## 提交

```
git add internal/compile/compile_test.go
git commit -m "fix(compile): resolve contradictory required/forbidden IR names in TestCompilePipelineFlag (C1 rename side effect)"
```

提交 SHA：`<见回报>`
