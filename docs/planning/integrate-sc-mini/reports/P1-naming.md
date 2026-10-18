# P1-naming 报告

范围：`internal/pattern` 不再保留第二份蛇形/复数规则，统一到 `internal/naming`。
未 commit。

## 1. 前置核对：两份实现是否一致

对照 `internal/naming/naming.go` 与 `internal/pattern/naming.go`：**逐字符相同**，
不是「逐支相同」。`toSnake` / `pluralize` / `isVowel` / `resourcePath` 四个函数
（`routeParam` = `toSnake`）与 `naming.ToSnake` / `Pluralize` / `isVowel`
（`ResourcePath`）实现完全一致，无分支差异需要上报。因此合并没有行为风险，
也没有「选边」问题。

## 2. 改动文件

| 文件 | 改动 |
| --- | --- |
| `internal/pattern/naming.go` | **删除**（50 行，含 `toSnake`/`pluralize`/`isVowel`/`resourcePath`/`routeParam`） |
| `internal/pattern/crud.go` | import `internal/naming`；`resourcePath(e.Name)` → `naming.ResourcePath(e.Name)`；`routeParam(e.Name)` → `naming.ToSnake(e.Name)` |
| `internal/pattern/search.go` | import `internal/naming`；1 处 `resourcePath`、2 处 `routeParam` 改为 `naming.ResourcePath` / `naming.ToSnake` |
| `internal/pattern/attachment.go` | import `internal/naming`；`resourcePath(e)` → `naming.ResourcePath(e)` |
| `internal/pattern/webhook.go` | import `internal/naming`；`toSnake(ctx.Entity.Name)` → `naming.ToSnake(ctx.Entity.Name)` |
| `internal/pattern/naming_test.go` | **新增**一致性测试（见 §3） |

没有保留 `routeParam` 转发层：四个调用点直接调 `naming.ToSnake`，
`rg` 在 `internal/pattern` 下已无 `func toSnake` / `func pluralize` / `func resourcePath`。

`internal/naming` 是 leaf 包（仅 import `strings`、`unicode`），`pattern → naming`
不会引入环。

## 3. 新增测试

`internal/pattern/naming_test.go`（包 `pattern_test`，不新增 naming 包文件）：

1. `TestResourcePathIsSingleRule` —— 表驱动 `Company / Address / Box / Series`
   以及 `OrderItem / Bus / Status / Customer`，每个实体断言四件事：
   - `ResourcePath(x) == Pluralize(ToSnake(x))`
   - `TableName(x) == ResourcePath(x)`
   - 两者的字面期望值（`companies` / `addresses` / `boxes` / `serieses` …）
2. `TestCrudUsesNamingPackage` —— 消费点承重：`CrudPattern.Expand("Company")`
   产出的 endpoint `Path` / `Parameter` 必须等于 `naming.ResourcePath` /
   `naming.ToSnake` 的结果，把「pattern 用的是同一份规则」钉在行为上。

## 4. 测试摘要

```
[build] scc -> /tmp/scc-regress/integrate-sc-mini-501/scc
[test] running 2 package(s) with -count=1 ...
PASS  ./internal/pattern
SKIP  ./internal/naming (no test files)
```

- `go test ./internal/pattern -count=1` → `ok`
- 新增两条测试单独 `-v` 跑过，8 个子用例全 PASS。
- `gofmt -l` 对改动的 5 个文件无输出。

### 承重证明（语义突变，仍可编译）

临时把 `crud.go` 的 `path := naming.ResourcePath(e.Name)` 改成 `... + "x"`：

```
--- FAIL: TestCrudExpand            endpoint path/param = "customersx"/"customer"
--- FAIL: TestCrudUsesNamingPackage endpoint path = "companiesx", want naming.ResourcePath = "companies"
FAIL  github.com/Alan/SoftwareCompiler/internal/pattern
```

已立即回退，回退后全包 PASS。证明新断言确实在管这次改动，且既有展开测试
也在同一条规则上。

## 5. golden / 产物路径差异

**无**。`git status` 中没有 `testdata/`、golden 或 conformance 产物的改动；
`internal/pattern` 的所有展开断言（crud/search/attachment/webhook 的
`Path` / `Parameter`）原样通过。由于两份实现逐字符相同，替换是纯符号搬运。

## 6. 发现与剩余风险

1. **不规则复数未处理**（既有行为，本次未改）：`Series` → `serieses`、
   `Status` → `statuses`、`Bus` → `buses`。`Pluralize` 只有 y / s / x / z /
   ch / sh 六条规则。这属于 `internal/naming` 自身的能力边界，不在本次
   「消除第二份真值」范围内；若后续要修，只改一处即可，这正是本次合并的收益。
2. **`ToSnake` 不处理连续大写**：`APIKey` → `a_p_i_key`。同样既有行为，
   本次不动。
3. **未跑 conformance/golden 全量**：任务范围是 build + 定向 test。全量
   conformance 在本机有 137 风险，且与并行队友共享 worktree。产物等价由
   「实现逐字符相同 + pattern 展开断言全绿 + 无 testdata 改动」三点支撑，
   证据强度到此为止，不外推为「全量 golden 已验证」。
4. **`naming` 包仍无自有测试**：本次测试放在 `internal/pattern` 以遵守改动
   白名单。若允许扩面，建议后续把规则测试下沉到 `internal/naming`，
   pattern 侧只保留消费点断言。
