# S2a：统一码表机制、`scc codes`，并制定 sc-mini 码的映射表

- **依赖**：S0-adr（已获批）
- **性质**：代码（Go）+ 映射表文档
- **规模**：中

## 背景

父项目的诊断码散落在 Go 字符串字面量里，约 61 个，没有集中注册表，因此已经出现漂移（`PAT-002/003`）和预留冲突（`PRES-PROJ-005`）。sc-mini 的做法是 `internal/diagnostics/diagnostics.go`：一张常量加 `codeTable` 的表，配一个锁步测试 `TestCodeTableMatchesConstants`，再通过 `scc codes` 输出。共 233 个码。

## 必读

- `SC/internal/diagnostics/diagnostics.go`（697 行）及其测试
- `WT/internal/diagnostic/diagnostic.go`（73 行）
- `WT/spec/06-processing-and-diagnostics.md`：命名空间 `KERN / PAT / EXPR / CAP / ACT / PROC / PRES`
- `WT/patterns/registry/*.yaml` 的 `diagnostics:` 段（registry 里也声明了码）
- `../00-decisions.md` §10

## 目标

1. 在 `internal/diagnostic` 中建立集中码表：
   - 每个码有常量、严重级别、一句话含义、所属命名空间；
   - 锁步测试：全仓 Go 代码里出现的码字符串，都必须在表中。用 AST 扫描或 `rg` 风格的扫描都可以；
   - 新增 `scc codes` 子命令，以 markdown 表格输出全部码。
2. 把父项目现有的码全部登记进表，同时修正：
   - `PAT-002/003` 漂移：以 `patterns/registry/crud.yaml` 中 `diagnostics` 的定义为准（`PAT-002` = params 格式错，`PAT-003` = 宿主前置不满足），修正 `internal/pattern/registry_test.go` 第 122、243 行的期望值；
   - 把 `PRES-PROJ-005`、`PRES-PROJ-006` 以"reserved"状态登记。
3. 写映射表 `WT/docs/planning/integrate-sc-mini/code-mapping.md`：sc-mini 233 个码，每个都给出父项目侧的新码号、或"由构造保证，删除"、或"暂不迁移"三者之一。原则：
   - 结构类的 `ACT-*` 改到 `PAT-*` / `CAP-*`，`ACT-*` 留给 Action Contract；
   - WIRE 码族用 S0-adr 批准的前缀；
   - `MET-*` 归入 reporting Pattern 的 `PAT-RPT-*` 段（父项目已有 `PAT-RPT-003`）。
   
   映射表只写不实现：各码在引入对应语义的任务中才落地。

## 不做

- 实现 sc-mini 码对应的检查。
- 改动诊断的 Go 结构体字段（`Code / Severity / Message / Location / Source`），保持兼容。

## 验收

- `go build -o /tmp/scc-wt ./cmd/scc && /tmp/scc-wt codes | head` 能输出表格。
- 锁步测试有反例：临时加一个未登记的码字符串，测试应失败，然后撤掉。
- `internal/pattern` 中两处 `PAT-002→003` 的失败消失，基线失败数从 5 降到 3。
- 映射表覆盖 233 个码。用 `grep -oE 'Code = "[^"]+"' SC/internal/diagnostics/diagnostics.go | sort -u | wc -l` 核对数量，不要用 `[A-Z]+-[0-9]{3}` 提取，那样会把 `PRES-WIRE-001` 截成 `WIRE-001`。
- conformance 全绿。

## 交付物

- 代码、`scc codes` 子命令、映射表
- `reports/S2a.md`
