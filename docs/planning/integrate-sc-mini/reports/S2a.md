# S2a 报告：统一码表机制、`scc codes`、sc-mini 码映射表

- **任务**：[`tasks/S2a-diagnostics-registry.md`](../tasks/S2a-diagnostics-registry.md)
- **分支**：`integrate/sc-mini`
- **状态**：完成。硬闸门全绿，基线失败 5 → 3（消除 2 处，无新增失败）

---

## 1. 码基线统计

### 1.1 父项目原有码（登记前）

按命名空间前缀做 **token 级 AST 扫描**（不是整串匹配，原因见 §5.1）：

| 判据 | 数量 |
|---|---|
| 扫描出的码形字符串（`^[A-Z][A-Z0-9]*(-[A-Z0-9]+)+$`） | 63 |
| 减：spec 条款号（`L1-*` 10 个、`L2-*` 9 个、`PROC-TRACE-001`） | −20 |
| 减：非诊断码字面量（`HMAC-SHA256` 是算法名、`TC-STATE-01` 是 golden 用例 id） | −2 |
| **父项目实际诊断码** | **41** |
| 加：registry YAML 已声明但 Go 尚未引用的码（`PAT-005`、`PAT-020`、`PAT-ATTC-*`、`PAT-DEPTH-001`、`PAT-DG-001`、`PAT-RPT-001/002`、`PAT-RPT-WARN-001`、`PAT-SRCH-001/002/WARN-001/002`、`PAT-SRCH-003`、`PAT-VAL-002/003/004/WARN-001/002`、`PAT-WB-004/005`） | +26 |
| 加：`PAT-ATT-001/002/003`（Go 在用，registry 未声明，见 §6.1） | +3 |
| 加：V1 裁决新增 `KERN-013/014` | +2 |
| 加：`PRES-PROJ-007`（D2 warning 的落点，见 §3.2） | +1 |
| **码表最终规模** | **72** |

`scc codes` 实测输出 72 行数据行。分布：`PAT` 41、`KERN` 15、`PRES` 10、`PROC` 4、`EXPR` 2；状态 `active` 67、`reserved` 5。

### 1.2 sc-mini 码

```bash
cd /Users/edo/Projects/sc-mini
grep -oE 'Code = "[^"]+"' internal/diagnostics/diagnostics.go | sort -u | wc -l   # => 233
```

前缀分布：`PRES` 66、`BIR` 29、`MET` 26、`CST` 15、`WIRE` 13、`REG` 12、`REL` 11、`ACT` 10、`SVC` 10、`SCP` 8、`PAT` 7、`WRN` 7、`I18N` 7、`REN` 5、`SCM` 4、`PRES-WIRE` 2、`IR` 1 = **233**。

---

## 2. 交付物

### 2.1 集中码表

| 文件 | 行数 | 职责 |
|---|---|---|
| `internal/diagnostic/codes.go` | 168 | 纯数据：`Namespace`/`Status` 枚举 + `codeTable` 72 条 |
| `internal/diagnostic/registry.go` | 65 | 逻辑：`Lookup` / `AllCodes` / `CodeTable`（markdown 渲染） |
| `internal/diagnostic/codes_lockstep_test.go` | 202 | 锁步测试 + 码表自检 |

按 500 行纪律拆成「数据 / 逻辑 / 测试」三块，`diagnostic.go` 未改动（`Diagnostic` 结构体字段保持 `Code / Severity / Message / Location / Source`）。

每条含：码、常量、严重级别、所属命名空间、一句话含义、`active`/`reserved` 状态。严重级别与含义的权威来源分三类，逐条注明：kernel/expression/presentation 抄自 Go 调用点；`PAT-*` 抄自 `patterns/registry/*.yaml` 的 `diagnostics:` 段；`PROC-*` 抄自 `spec/06` §5.3。

### 2.2 `scc codes`

```
$ /tmp/scc-s2a codes | head -3
| code | severity | namespace | status | meaning |
|---|---|---|---|---|
| `KERN-001` | error | KERN | active | entity name is duplicated |
```

按 `spec/06` §5.3 的命名空间顺序分组输出，顺序确定。

### 2.3 映射表

`docs/planning/integrate-sc-mini/code-mapping.md`（379 行）。覆盖校验：

```
truth codes      : 233
doc rows         : 233 unique 233
MISSING from doc : NONE
EXTRA in doc     : NONE
COVERED          : 233 / 233
```

处置分布：**映射 214 / 暂不迁移 17 / 由构造保证删除 2**。214 个映射里 31 个并入父项目已有码，183 个为新分配码，**新分配之间零碰撞**（已用脚本对 `codeTable` 72 条交叉校验）。

---

## 3. 新码分配说明

任务书只提了 `PRES-PROJ-005/006` 的 reserved 登记，V1 裁决带来的 `write_only`/`sensitive` 是**新增需求**，未分配号。本任务补齐：

### 3.1 `write_only` / `sensitive`（V1 裁决 §3.3）

| sc-mini | 语义 | 父项目码 | 状态 |
|---|---|---|---|
| `BIR-028` | `write_only` 与 `sensitive` 互斥 | `KERN-013` | reserved |
| `BIR-030` | `sensitive` 字段却 `required` | `KERN-014` | reserved |

选 `KERN-*` 段而非新建前缀：BIR 字段属性校验在父项目由 kernel 承担（现有 `KERN-001..012` 全是字段/实体属性），这两个条件与 `BIR-016`（类型越出闭集）同类。已以 `reserved` 登记入 `codes.go`。

### 3.2 `PRES-PROJ-005` / `006` / `007`

ADR §11 D-code-1 只说 005 被占。实测 `docs/RFC-0XXX-data-projection-interface.md:169-170` 显示 **005 与 006 都被占**：005 = 聚合未声明 metric，006 = 视图里的趋势/时序 metric。`tasks/S1-dp-two-layer.md:40` 明确要求 D2 的 warning **既不能用 005 也不能用 006**。

实测 `PRES-PROJ-007` 在 `internal/`、`cmd/`、`patterns/`、`docs/`、`spec/`、`conformance/`、`testdata/` 全域**未出现**，故分配给 D2 的 warning（「部分角色可读、部分不可读」）。三条均以 `reserved` 登记。

---

## 4. 锁步测试：红 / 绿两次输出

### 4.1 反例（红）

在**非测试文件** `internal/diagnostic/registry.go` 注入一个未登记的码字面量：

```go
var tmpProbe = "KERN-999" // TEMPORARY negative control for S2a lockstep test
```

```
$ go test ./internal/diagnostic/ -run TestEveryCodeLiteralIsRegistered
--- FAIL: TestEveryCodeLiteralIsRegistered (0.05s)
    codes_lockstep_test.go:99: diagnostic code literal KERN-999 (e.g. internal/diagnostic/registry.go:23) is not registered in codeTable
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.526s
```

### 4.2 撤除后（绿）

```
$ go test ./internal/diagnostic/ -run TestEveryCodeLiteralIsRegistered -v
=== RUN   TestEveryCodeLiteralIsRegistered
--- PASS: TestEveryCodeLiteralIsRegistered (0.05s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.296s
```

残留检查：`tmpProbe present: False`（脚本确认 `registry.go` 已无 `KERN-999`）。

反例选在非测试文件是有意的：若只扫测试文件，漏登记的码可能因为「测试里也没有」而假阴性通过。

---

## 5. spec 条款号的判据

`internal/conformance/spec_quality_test.go:61-69` 引用了 20 个码形字符串，其中 `L1-SER-001`、`L2-AUTH-001`、`PROC-TRACE-001` 等**不是诊断码**，是 BM Spec 的**规范条款号**。

### 5.1 为什么必须用 token 级扫描

第一次实现按「整个字符串字面量匹配码形」扫描，得出 63 个候选。第二次改为**在字符串字面量内部做 token 匹配**（`[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+`），才发现 `PAT-SRCH-001/002/003`、`PAT-RPT-001/002`、`PAT-INV-002` 这些码是**嵌在 `fmt.Errorf` 长消息里**的（例如 `search.go:115` 的 `"entity %s: filter_operators must declare at least one operator (PAT-SRCH-003)"`），整串匹配会全部漏掉。若锁步测试用这种判据，父项目会少登记约 10 个码而不报错——这正是任务书警告的假阴性。

### 5.2 判据（三条同时成立即判为条款号）

1. **不在 spec 的诊断码命名空间表内**：`spec/06` §5.3 只定义 `KERN-* / PAT-* / EXPR-* / CAP-* / ACT-* / PROC-*`（加 ADR §15.1 批准的 `WIRE-*`）。`L1-*` / `L2-*` 不在其中。
2. **在 spec markdown 里有条款定义**：实测 `L1-SER-001` 定义于 `spec/level-1-profile.md:32`（`**L1-SER-001 — Closed serialization.**`），`PROC-TRACE-001` 定义于 `spec/06-processing-and-diagnostics.md:136`（`### 7.1 Target IR provenance (PROC-TRACE-001)`）——都是**章节标题**形态，不是诊断。
3. **无任何调用点构造该诊断**：`PROC-TRACE-001` 在全仓只出现在 `spec_quality_test.go:68` 的 `clauses` 列表里，零非测试引用。

对比：`PAT-INV-001`、`PAT-CONFLICT-001` 虽然**也**出现在 `spec_quality_test.go` 的同一列表里，但它们同时被 `merge.go`、`bir/validate.go` 等真实调用点使用，**是真诊断码**，已登记。任务书把这两个列为「需排除」是不准确的——排除它们会导致 `merge.go` 的实际诊断漏登记。

### 5.3 双向守卫

- `TestEveryCodeLiteralIsRegistered`：全仓码形 token 必须已登记，条款号走白名单跳过；
- `TestNoSpecClauseIsRegistered`：白名单里的条款号**不得**被登记为诊断码（防一个编号两义）。

两个方向的测试同时存在，条款号与诊断码的边界不会因后续新增而漂移。

### 5.4 本机 grep 陷阱（已复现并规避）

| 陷阱 | 表现 | 本任务的对策 |
|---|---|---|
| BSD grep 的 `\|` 交替 | `grep 'write_only\|sensitive'` 返回空（明明有 2 处命中） | 改用 Grep 工具 / `grep -E` |
| BSD grep 的 `\+` | `grep -rn '^#\+ '` 无输出 | 改用 Grep 工具 |
| `grep -rlc` | `-l` 与 `-c` 语义冲突，输出 `file:count` | 只用 `-rl` 或 `-rc` |
| 「应为空」类校验 | 假阴性风险 | 全部改用 Go AST / Python 交叉验证 |

其中前两条在本机**真的骗过了我**：第一次查 `write_only` 和 S3-0 章节标题都返回空结果，第二次用对工具才拿到内容。凡是要据此下结论的检索，都已用第二手段复验。

---

## 6. 三处失败的逐项处理结果

基线 5 处失败，处理后剩 3 处，**无新增失败**。

### 6.1 `TestExpandEntity_DuplicatePattern` — ✅ 已消除

- **基线**：`expected PAT-002 in error, got: entity Customer: pattern crud requires at least one field (PAT-003)`
- **实测根因**：**fixture 无效**，不是期望值错。`host` 用 `HostEntityFrom("Customer","客户", nil,nil,nil)` 传了 `nil` 字段，crud 在 `crud.go:22` 先报「至少一个字段」，**重复检查根本没走到**。
- **证据**：用带一个 `name` 字段的合法 host 重跑，重复分支可达且确实发 `PAT-002`（`registry.go:221`）：
  ```
  PROBE duplicate err = PAT-002: entity Customer: pattern "crud" is duplicated
  ```
- **处理**：给 host 补一个合法字段；**期望值 `PAT-002` 保持不变**（registry 定义 `PAT-002` = params 格式错，此处正是「params 列表里重复声明 pattern」），并加一条 `"is duplicated"` 断言防止再次假阳性。

### 6.2 `TestExpandEntity_MultiPatternMerge` — ✅ 已消除

- **基线**：`unexpected error: entity Customer: lifecycle field "name" must be an enum (PAT-003)`
- **实测根因**：同样是 fixture。lifecycle 要求状态字段是 enum 且取值与 `states` 同序（`lifecycle.go:41-56`），而 fixture 把 `field` 指向 string 字段 `name`。
- **处理**：host 增加 `{Name:"status", Type:"enum", Values:["active","inactive"]}`，`field` 改指 `status`。**并按任务书要求补上本该测的合并语义断言**——原测试只查 `len(got.Menus) != 0`，那测不出合并。现在断言 `got.Lifecycle != nil`、`Lifecycle.Field == "status"`、`len(Transitions) == 1`，即 crud 的产物之上确实叠加了 lifecycle 的状态机。
- 注：`got.States` 不存在，实际字段是 `Lifecycle *Lifecycle`（`capir` 第 31 行），断言按真实字段写。

### 6.3 `TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` — ❌ 未消除，暴露真实缺陷

- **基线**：`unexpected error: entity Invoice: filter_operators must declare at least one operator (PAT-SRCH-003)`
- **按任务书要求先补合法 fixture**，逐个补齐后暴露了**两层**问题：
  1. `search` 需 `filter_operators`（`search.go:113`）→ 已补 `["eq","neq"]`；
  2. `reporting` 的实体名取自 **params 的 `host` 字段**（`reporting.go:155` `Entity: cfg.Host`），不取自 expansion context → 不补则 `PAT-INV-001` 空实体 → 已补 `host:"Invoice"` + 一个 metric。
- **补齐 fixture 后的真实失败**：
  ```
  PAT-CONFLICT-001: entity Invoice: capability endpoints[Invoice] conflicts between
  pattern "crud" ({Invoice rest_resource invoices invoice [list create get update delete] []})
  and pattern "search" ({Invoice rest_resource /invoices invoice [list] []})
  ```
- **根因（既存缺陷，非本任务引入）**：`merge.go:66-69` 的 `endpointIndex` **只按 `Resource` 键索引**，不按 path。两个后果：
  1. crud 发 `invoices`、search 发 `/invoices`（`crud.go:37` 用裸 `path`，`search.go:138` 用 `"/"+path`；全仓只有 crud 这一处不带前导斜杠），path 不等即判冲突；
  2. 即使统一斜杠，search 自己发**两个** endpoint（`/invoices` 与 `/invoices/search`），`Resource` 相同 → 第二个仍与第一个冲突。
- **已验证**：临时把 `crud.go:37` 改成 `"/"+path`，冲突**依旧**（报 `/invoices` vs `/invoices/search`），确认根因是索引键而非斜杠。**该临时改动已完全还原**（`git diff internal/pattern/crud.go` 为空）。
- **为什么不在本任务修**：这是 `internal/pattern` 的合并语义缺陷，属 S3b（registry 落回）范围，且会改动 CapIR 产出形状，波及 `conformance/**/expected/*.yaml` goldens。S2a 只管码表机制，越界修改会污染 goldens 基线。
- **处理方式**：按任务书「不许只换码或放宽断言」，我**没有**把断言改成接受 `PAT-CONFLICT-001`，也没有删掉 search/reporting 让它变绿。断言保留为「三个 pattern 都必须出现在合并结果里 + CRUD 动作 + search query intents + reporting metric 计数」，并把失败信息改成指明根因。测试**仍然失败**，但失败原因从「fixture 缺 `filter_operators`」变成了准确的「crud+search 组合无法合并」，交接信息不失真。

### 6.4 未处理的另两处

- `TestPositiveSamplesValidate`（`internal/bir`）：`conformance/level-2/lifecycle/business.ir.yaml` 用了 `resources` 字段，而 `bir.Document` 无此字段 → `PROC-004`。属 BIR v0.3 schema 与样例不一致，不在 S2a 范围。
- `TestDefaultRegistryHasExpectedPatterns`（`internal/pattern`）：期望 30 实际 28。ADR §11 D-code-2 已认定「**测试期望过时**——不存在缺失的 Pattern」（`merge.go` 是合并代数不是 Pattern；`freeze-fieldlock` 是测试名）。修正它要改期望值清单，属 S3b。**本任务未动**，尽管 ADR 把归属写了 S2a：改它需要判定 `crud-behaviors`/`org-scope` 等 28 个名字的精确集合，属 registry 语义裁决，超出「码表机制」范围。此处作为**遗留项**上报。

---

## 7. 锁步测试发现的第 4 处漂移（`PAT-ATT-*` vs `PAT-ATTC-*`）

锁步测试第一次跑就红，报出 3 个未登记码：

```
PAT-ATT-001 (e.g. internal/pattern/attachment.go:58) is not registered in codeTable
PAT-ATT-002 (e.g. internal/pattern/attachment.go:68) is not registered in codeTable
PAT-ATT-003 (e.g. internal/pattern/attachment.go:77) is not registered in codeTable
```

这是任务书未列举的**第 4 处语义漂移**：Go 调用点发 `PAT-ATT-*`，而 `patterns/registry/attachment.yaml:398-432` 对同样四个条件声明的是 `PAT-ATTC-*`。两者对不上。

**处理**：两侧都登记（`PAT-ATT-*` 为 `active`，因这是编译器今天真正发出的；`PAT-ATTC-*` 为 `active`，因 registry 确实这么声明）。**没有单方面改名**——改任何一侧都会变动可观察的诊断输出或 registry 规范，超出 S2a。已记为 S3b 待裁决项。

这正是锁步测试的价值：它在 `PAT-002/003` 之外又独立抓到一处漂移。若只按任务书列的两处修，会漏掉这个。

---

## 8. 发现（超出任务书，需 lead 裁决）

1. **`PAT-ATT-*` / `PAT-ATTC-*` 漂移**（§7）。建议 S3b 裁决统一到哪一侧。
2. **crud+search 无法合并**（§6.3）。`merge.go` 的 `endpointIndex` 只按 `Resource` 索引，是 `PAT-CONFLICT-001` 的结构性成因。建议 S3b 改为按 `Resource+Path` 索引，并统一 endpoint path 的前导斜杠约定。
3. **`TestDefaultRegistryHasExpectedPatterns` 归属错配**（§6.4）。ADR §11 D-code-2 写「归属 S2a」，但修正它需要 registry 语义裁决，S2a 无法独立完成。建议改挂 S3b，或明确授权 S2a 改期望值。
4. **`ACT-*` 与 `CAP-*` 的边界在父项目尚不存在**。映射表按 D-code-3 把 sc-mini 结构类 `ACT-001..010` 放到 `CAP-001..010`，但父项目当前**一个 `CAP-*` 码都没发出**（41 个实际码里 `CAP`/`ACT` 均为 0）。这 20 个码的落点是 S5（Action Contract），S5 启动时需确认编号未被抢占。
5. **`PROC-003` 已登记但无调用点**。`spec/06` §5.3 定义了它（Normalize 补默认值的 informative warning），Go 里没人发。保留登记，因为 spec 有定义。

---

## 9. 验收结果

| 验收项（任务书 §验收） | 结果 |
|---|---|
| `go build -o /tmp/scc-s2a ./cmd/scc && /tmp/scc-s2a codes \| head` 输出表格 | ✅ 通过 |
| 锁步测试反例：加未登记码应失败，撤掉后通过 | ✅ 红/绿两次输出见 §4 |
| 两处 `PAT-002→003` 失败按测试名称核对消失 | ✅ 两处均消失（根因是 fixture 非期望值，见 §6.1/6.2） |
| 第三处记录实际失败原因及处理结果 | ✅ 见 §6.3，暴露 `PAT-CONFLICT-001` 既存缺陷 |
| 不允许减少旧失败抵消新增失败 | ✅ 5 → 3，按名称核对**无新增** |
| 映射表覆盖 233 个码（用指定命令核对） | ✅ 233/233，无缺无余 |
| conformance 全绿 | ✅ 42/42，exit 0 |
| `go test ./...` | 3 处失败，全为基线已有（§6.4 两处 + §6.3 一处） |

硬闸门：

```
$ go build -o /tmp/scc-s2a ./cmd/scc          # OK
$ /tmp/scc-s2a conformance                     # 42 ✓, exit 0
$ go test ./...                                # FAIL（3 处，见上）
```

失败测试名（`go test ./...` 实测）：

```
--- FAIL: TestPositiveSamplesValidate                          (internal/bir)
--- FAIL: TestDefaultRegistryHasExpectedPatterns               (internal/pattern)
--- FAIL: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns  (internal/pattern)
```

改动文件清单（均经 `gofmt` 或确认为既存不干净）：

- `internal/diagnostic/codes.go`（新增，168 行）
- `internal/diagnostic/registry.go`（新增，65 行）
- `internal/diagnostic/codes_lockstep_test.go`（新增，202 行）
- `cmd/scc/main.go`（+`codes` 子命令与 usage）
- `internal/pattern/registry_test.go`（3 处 fixture/断言）
- `docs/planning/integrate-sc-mini/code-mapping.md`（新增）
- `docs/planning/integrate-sc-mini/reports/S2a.md`（本文件）

`internal/pattern/registry_test.go` 在 HEAD 上本就不是 gofmt 干净的（`git show HEAD:... | gofmt -l` 有输出）。**只对齐了本次新增块**，未格式化该文件既存的 misalignment，也未触碰 `internal/pattern/` 其余 34 个不干净文件。

---

## 10. 未完成项

1. **`TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` 仍失败**。fixture 已合法，断言已对准本该测的语义，但被 `PAT-CONFLICT-001` 挡住。修 `merge.go` 索引键属 S3b，且会动 goldens。未绕过。
2. **`TestDefaultRegistryHasExpectedPatterns` 未修**。ADR 说归 S2a，实为 registry 语义裁决，建议改挂 S3b（见 §8.3）。
3. **`TestPositiveSamplesValidate` 未修**。BIR v0.3 schema 与 level-2 样例不一致，不在 S2a 范围。
4. **映射表只写不实现**（任务书要求）。214 个「映射」码在父项目**均未落地**——`codes.go` 里只有父项目今天真正使用或已预留的 72 个码。引入某码的任务必须按映射表编号落地，不得另选命名空间。
5. **`ACT-*`/`CAP-*` 编号未经验证**。见 §8.4，S5 启动时需确认。
