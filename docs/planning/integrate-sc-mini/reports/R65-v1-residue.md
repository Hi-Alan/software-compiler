# R65 — v1 管线删除后的「活残留」清点 + 收口

**批次**：integrate/sc-mini · v1-residue
**判级**：A·自决（依据 `AGENTS-02-decision-model.md` §4：可逆 / 不触不变量 / 有构建期闸门）
**背景**：v1 管线已于 `5a6c19b`（S3d B 批）删除；`internal/tir2` 已改名 `internal/tir`（`a589e9d`）；`templates/**/target.v2.yaml` → `target.yaml`（`37c2d2b`）。

---

## 1. 清点（全仓，Grep 工具 + `/usr/bin/grep -E` 两手段）

判定口径：**活** = 会被执行 / 被编译期消费；**惰性** = 仅注释或纯文本。

| 检索词 | Go 源命中 | 判定 | 处置 |
|---|---|---|---|
| `--pipeline` | `cmd/scc/main.go:60,62`（flag 解析，**活**）；`cmd/scc/main.go:221`（usage 行，**活误导**）；`cmd/scc/main.go:238`（flag 说明，**活误导**） | 2 处活误导 | **已修**（项 1/2） |
| `PipelineV1` | **0**（两手段复验，见 §2.1） | — | 登记（仅 `docs/**`+`gap.md`） |
| `LowerOnly` | 全为**注释**：`internal/compile/compile_test.go:18`、`internal/compile/masterdetail_test.go:20`、`internal/conformance/v2_conformance_golden_test.go:15`、`internal/conformance/runner.go:163,312,418,490,557,739,822`（无 def、无 call site，见 §2.2） | 惰性 | 登记 |
| `ProjectionOnly` | 同上（仅 `v2_conformance_golden_test.go:15` 注释） | 惰性 | 登记 |
| `internal/render/pipeline` | 目录**不存在**；注释命中：`internal/conformance/closedset_v2_mechanism_test.go:18`、`internal/render/v2/prohibited_target_test.go:27`、`internal/naming/naming.go:5`、`internal/pass/naming.go:11` | 惰性（1 处随项 4 顺带改写） | 登记 |
| 旧模板目录（`templates/vue`\|`laravel`\|`laravel-cap`\|`vue-cap`，+`gin`） | 目录**存在且为当前名**（内含 `target.yaml`，无 `.v2` 后缀）；Go 引用均指向当前名（`LoadTarget("../../templates/laravel")` 等） | 无残留 | — |
| `.ir.v2.yaml` 命名 | `internal/compile/compile_test.go`（**负例断言「旧名不得复现」**，承重） | 活（受保护断言） | 不改 |
| `tir2` | **0**（两手段复验，见 §2.3） | — | 登记（md 113 / yaml 9 / jet 1 / `./scc` 二进制） |
| `target.v2` / `templates/*.v2` | **0**（Go 源） | 无残留 | — |

**模板面复核**：`templates/` 下 `gin / laravel / laravel-cap / vue / vue-cap` 五个目录均已 `target.yaml`（`find` 全仓 `target.v2.yaml` ⇒ 0 命中）；manifest `name:` 为 `gin / laravel / laravel-cap / vue-cap / vue-tdesign`。

---

## 2. 「零命中」结论的双手段复验

| # | 结论 | 手段 A（Grep 工具 / rg） | 手段 B（`/usr/bin/grep -E`） |
|---|---|---|---|
| 2.1 | `PipelineV1` 在 `*.go` 零命中 | 0 matches | `rc=1`（0 命中） |
| 2.2 | `LowerOnly(` / `ProjectionOnly(` 无 def、无 call site | 仅注释命中 | `rc=1`（0 命中） |
| 2.3 | `tir2` 在 `*.go` 零命中 | 0 matches | `rc=1`（0 命中） |
| 2.4 | `ToSnake`/`Pluralize`/`ResourcePath`/`Ensure` 在 `internal/**`+`cmd/**` 无调用点 | 仅 `pass/naming.go` 定义 + `naming.`（叶子包）限定调用 + 2 处无关注释 | `pass.<sym>(` ⇒ `rc=1`；`internal/pass` 内未限定调用（除 naming.go）⇒ `rc=1` |

> ⚠️ 工具陷阱：本机裸 `grep` 是 toybox shim（BRE 无 `\|` / 无 `-P`，静默空返回 + exit 1）。上表手段 B 一律用 `/usr/bin/grep -E`。

---

## 3. 收口（仅改判定为「活误导」或「死代码」的项）

### 项 1 / 2 — `cmd/scc/main.go` CLI 活误导
按 `PROGRESS.md` §5.8「记录而非删除」：**保留原述** `[--pipeline v1|v2]` 与 `or v1 (full compile + render)`，就地标注**已失效**并给出处（v1 管线已于 `5a6c19b` 删除；只有 `v2` 被接受，其它值被拒）。
⛔ **未改** `internal/compile/compile.go:81-85` 的拒绝行为；⛔ **未动** `TestCompilePipelineFlag`（`internal/compile/compile_test.go:35`）——该测试钉住「空值 / `v2` 跑通、其它值被拒」的契约。

### 项 3 — `internal/tir/tir.go:8` 过时注释
原句「the old internal/tir stays untouched until the S3d cutover; the two packages coexist behind the --pipeline switch」改写为「已失效」记录：v1 及其 `internal/tir` 于 `5a6c19b` 删除，本包于 `a589e9d` 由 `tir2` 改名为 `tir`，现为唯一 tir 包。

### 项 4 — `internal/pass/naming.go` 死代码
删除零消费的 `ToSnake` / `Pluralize` / `ResourcePath` / `Ensure`（连带删除随后者的 `fmt` import）。
**保留** `TableName` / `FKName`（及其注释与签名）——二者仍被本包消费（`internal/pass/normalize.go:35,40`、`internal/pass/relation.go:24,29,63` 未限定调用）。
`naming.go:9-13` 的解释性注释原含「so internal/render/pipeline could share them」——该包已随 v1 删除，**一并改写**为已失效记录（⛔ 不引入自指行号）。

---

## 4. 本轮 `[自决]` 清单

| # | 条目 | 依据条款 | 影响面 |
|---|---|---|---|
| 1 | `cmd/scc/main.go:221` usage 行标注 `[--pipeline v1\|v2]` 已失效 | `AGENTS-02-decision-model.md` §4；`PROGRESS.md` §5.8 | 仅 CLI usage 文本（打印到 stderr），无运行时行为改变 |
| 2 | `cmd/scc/main.go:238` flag 说明标注 `or v1 (full compile + render)` 已失效 | 同上 | 同上 |
| 3 | `internal/tir/tir.go:8` 注释改写为与当前代码一致 | 同上 | 包文档注释，无行为改变 |
| 4 | `internal/pass/naming.go` 删 4 个零消费符号（保留 `TableName`/`FKName`） | 同上 | 死代码删除；已用两手段复验 `internal/**`+`cmd/**` 零调用点 |

**登记不修**（范围外，owner D-34「不单开批」）：`docs/**` + `gap.md` 旧名（约 414 处）、`templates/**`/`patterns/registry/**`/`schemas/**` 的 `tir2.` 注释（9 yaml + 1 jet）、`scripts/*.sh` 的 `--pipeline v1\|v2` usage 文本（`acceptance.sh`、`lib/v2-acceptance-prepare.sh`、`reporting-sql-acceptance.sh`、`document-flow-acceptance.sh`）、Go 注释里的 `LowerOnly`/`ProjectionOnly`/`internal/render/pipeline` 历史引用、仓库内 `./scc` 预编译二进制含 `tir2` 串。

---

## 5. 验收（实跑）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `regress.sh build` | **exit 0**（`[build] scc -> /tmp/scc-regress/integrate-sc-mini-501/scc`） |
| 2 | `go test ./...`（全量，强制项） | **20 包 ok / 0 FAIL** |
| 3 | `gofmt -l`（仅本轮改过的 3 文件） | **空**（无输出） |

⛔ 未改任何断言 / 测试以让结果变绿。
