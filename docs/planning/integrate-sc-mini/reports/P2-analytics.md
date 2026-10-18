# P2-analytics 报告

范围：重开 D-43 里「不写会话 spec → SQL」这一句，只重开这一句。
`run` 接受请求提交的会话 spec，由既有 Go 编译能力产出 SQL 并执行；看板 `/stats` 与
breakdown 仍走预编译。未 commit。

## 0. 结论

- 目标达成：`POST <prefix>/session-analytics/run` 现在可以收 `{"spec": …}`，把一份会话
  spec 经**独立发布的 Go 编译程序**变成 SQL、列清单与孔清单，再由 PHP 填授权孔、绑窗口、
  执行、补零、投影。`{"query": "<id>"}` 的预编译路径行为不变。
- 没有用 PHP 重写 SQL 组装：PHP 不解析 spec、不改写 `SELECT/JOIN/GROUP BY`，只替换
  `:scc_auth_<n>`（D-36 #3）。
- 没有新增预编译 query 作为产品路径；`conformance/extensions/analytics.x6` 的
  `analysis.yaml` 与 `sql/*.sql` 一字未动，仍作为该编译器对固定夹具的 golden。
- via 分组仍因 ON 上没有授权孔被 `PRES-047` 拒绝（Go 单测 + 程序级手测 + PHP 侧测试三处都断言）。
- 方言闭集仍是 `mysql` / 测试用 `sqlite`；`postgres` 在会话编译入口即被拒（未实现 PostgreSQL）。
- 本改动**没有新增 analytics 语料**，因此不牵动 `internal/conformance/testdata/agui-e2e/`
  的 `results.json` / `events_all.ndjson`，也不触发 agui e2e 的 corpus 计数断言或
  value_gate 的「manifest N 条 vs fixture M 条」。`scc conformance analytics.x6` 复跑通过。

## 1. 阶段 0：入口盘点（先看清缺口）

「spec 进、SQL 出」的**函数**入口仓库里本来就有，缺的是**给宿主的程序边界**：

| 已有 | 位置 | 说明 |
| --- | --- | --- |
| `analytics.Decode` / `Load` | `internal/analytics/load.go` | 严格解码 analysis 文档（未知键即 `PROC-004`，版本闭集即 `PROC-001`） |
| `analytics.Compile` | `internal/analytics/compile.go:277` | spec + snapshot + subject → IR，含字段授权判定 |
| `analytics.GenerateArtifacts` | `internal/analytics/sqlgen.go:325` | IR + 目标词汇 → SQL（两种方言）+ manifest 条目 + 槽位清单，一次产出 |
| `scc analytics` | `cmd/scc/analytics.go` | 把上面的结果**落盘**成 `sql/*.sql` 等构建产物 |

缺口有两个，都在「请求时」这一侧：

1. **没有可被宿主调用的程序**。`scc analytics` 是构建命令：它读 `<app>/analysis.yaml`、
   写一个产物目录，不接受 stdin 上的单次 spec，也不作协议版本校验。D-36 #1 要的是
   「按版本发布、spec 走标准输入」的编译专用程序——仓库里不存在。
2. **PHP 的 `run` 只认 manifest id**。`RunController` 只取 `query`，`QueryRunner::prepare`
   从 `analytics.json` + `sql/<id>.<dialect>.sql` + `analytics.slots.json` 取材料。一份
   请求时写成的 spec 在三个产物里都没有对应条目，无处可执行。

据此实现：Go 侧补协议与函数入口 + 一个独立程序；PHP 侧补一次「向程序要 SQL」的调用，
其余管线复用（不复制）。

## 2. 改动

### 2.1 Go：`internal/analytics/session.go`（新增）

- `SessionProtocolVersion = "1"`：宿主↔程序**协议**版本，与 spec 的 `version` 分开——
  后者是声明词汇的版本（仍由 `Decode` 的 `PROC-001` 判），前者是请求/响应形状的版本。
  两者混用会让「部署换了程序」和「文档写错版本」报同一个错。
- `SessionRequest{version, subject, dialect, spec}` / `SessionResult{…, statement{query, sql, slots, scan_tables}}`
  / `SessionRefusal{code, message, diagnostics, rejected}`。
- `scan_tables`：每一个带孔的 relation 的 `entity → 物理表`。宿主抽行级谓词时要用它建
  探针查询，而构建期 projection 只认识「构建时被查过的实体」；缺了它，会话 spec 一旦
  扫到没被任何已提交 query 碰过的实体，就会在这里编译成功、在宿主填孔时被拒。
- `CompileSession(req, snap, vocab)`：按调用方能处置的顺序做检查——请求形状与协议版本 →
  方言闭集 → 文档身份（spec 版本、app、恰好一条 query、不得声明 `compare`）→ `Compile`
  （诊断与拒绝即判据）→ `GenerateArtifacts`。任一步拒绝都不留半份答案。
- 会话语句的 manifest 条目清空 `file` / `files`：会话语句不落文件，留一个不存在的路径
  只会让宿主在执行前自己拒绝一次「成功编译」的请求。

### 2.2 Go：`internal/analytics/cmd/scc-analytics-session/`（新增程序）

- 参数：`-app <目录>`（必需）、`-templates`（默认 `templates`）、`-backend`（模板根有多个
  backend 时必需）。stdin 读请求 JSON，stdout 写结果或 `{"error":{…}}`，拒绝退出 2。
- **spec 用与构建同一条严格解码**：信封按 JSON 解析，但 `spec` 保留原始字节交给
  `analytics.Decode`（YAML 是 JSON 的超集）。理由：`json.Unmarshal` 会静默丢掉不认识的键，
  于是 `metircs:` 写错会把 query 编成「没有 measure」而不是拒绝——正是 `PROC-004` 在
  `analysis.yaml` 上防的那种静默。顺带也让 `requires.window: inherit` 这类没有 JSON tag 的
  自定义形状照常工作。
- 前端复用 `compile.Check` + `pass.BuildInputContract` + `analytics.NewSnapshotFromCompile`，
  与 `scc analytics` 同一条（`cmd/scc/analytics.go` 那三步）。
- `main` 只做 `os.Exit(run(args, stdin, stdout, stderr))`；`run` 可被测试直接驱动，
  不必起进程。
- 放在 `internal/analytics/cmd/` 而不是根 `cmd/`：本任务允许路径只到 `internal/analytics/`，
  且这个程序的契约（`SessionProtocolVersion`）属于它服务的包，按轨版本发布。

### 2.3 PHP：`packages/analytics-laravel/`

| 文件 | 改动 |
| --- | --- |
| `src/Support/SessionCompiler.php` | **新增**。`proc_open` 以**数组命令**（不经 shell）启动程序，spec 走 stdin；校验返回信封的形状；把程序的错误信封转成异常。带 `stream_select` 超时。 |
| `src/Exceptions/SessionCompileException.php` | **新增**。透传程序的 code 与 `diagnostics` / `rejected_fields`，按 code 映射 400/422/500/503/504。 |
| `src/Exceptions/CompilerUnavailableException.php` | **新增**。没有配置程序、或程序不可执行 → 503。 |
| `src/Support/SlotFiller.php` | 把内部实现抽成 `fillWithSlots($sql, $queryId, $slots, …, $tables)`；原 `fill()` 从 `analytics.slots.json` 取孔后委托给它。填孔逻辑一字未改；`$tables`（entity → 物理表）优先于 projection，只在造探针查询时用。 |
| `src/Support/QueryRunner.php` | 新增 `runSession($spec, $subject, $user, $fields)`；抽出 `bindingsFor()` / `answer()` / `filler()`，`prepare()` 与 `run()` 行为不变。会话与预编译从孔清单之后是**同一段代码**。 |
| `src/Http/Controllers/RunController.php` | 接受 `spec`；`query` 与 `spec` 同时出现回 `ambiguous_request`（400），不按优先级静默选一个；`subject` 必须是角色字符串。 |
| `src/AnalyticsServiceProvider.php` | 组装 `SessionCompiler` 注入 `QueryRunner`（仍是非单例，每次解析重读产物）。 |
| `config/analytics.php` | 新增 `compiler.{binary,app_path,templates_path,backend,protocol_version,timeout}`；未配置 binary 时会话路径 503，预编译路径照常。 |
| `routes.php` / `README.md` | 文档化两种请求体、新 code 表、请求时步骤 0（取语句）与编译器成本。 |
| `tests/SessionRunEndpointTest.php` | **新增**。无二进制时 skip（见 §6）。 |

## 3. 关键取舍

1. **一条 query = 一个会话**。会话 spec 超过一条即 `session_multi_query`。多 query 文档是
   构建路径的单位（一次编译、一份产物目录），在此接受它只能意味着「悄悄回答第一条」，
   而响应里看不出这个选择。
2. **`compare` 在会话路径明确拒绝**（`session_compare_unsupported`）。`compare` 在
   `compile.go` 里被降级成**兄弟 query**（主 + 基线 twin），诚实的答案是两个语句加它们的
   配对关系——run 端点不返回这个形状，提交的 golden 也没覆盖。按 D-36 #5「golden 未覆盖
   的形状拒绝执行」，这里拒绝，而不是只答主 query 让调用方以为拿到了对比。
3. **角色 vs SRA user 分开**。编译期授权是角色制（`Snapshot.QueryableFields`），行级是
   SRA 的 user。`runSession($spec, $subject, $user, …)` 显式分开：`subject` 是请求里的角色
   字符串，`user` 由 `user_resolver` 解析。宿主解析出模型但没有角色时传空串，编译器按
   「无角色授权」处理（更严的一侧），不会猜。
4. **双重授权，互相不替代**。编译器按 subject 拒绝越权输出字段（拒绝时带 `rejected`），
   PHP 再用编译产物 catalog 校验 `fields` 投影。前者是 SQL 里有没有这一列，后者是响应里
   给不给这一列；两者都不能单独承担。
5. **语句与构建字节一致**。会话编译走 `Compile` + `GenerateArtifacts`，不是第二条降级路径。
   程序级测试把语料 query 编成 SQL 后与 `expected/sql/visits_by_status.sqlite.sql` **逐字节**
   比对，通过。
6. **不缓存 snapshot、不落 snapshot 产物**。程序每次调用重建应用前端（见 §7 成本）。

## 4. 边界核对（D-36 其余各条）

| 边界 | 结论 |
| --- | --- |
| PHP 不重写 SELECT / JOIN / GROUP BY | 成立。PHP 只替换 `:scc_auth_<n>`；SQL 文本从程序原样传给执行器。 |
| 编译程序只做「spec → SQL + 列清单」 | 成立。程序不连库、不填孔、不绑窗口。 |
| 方言仍只有 mysql / 测试 sqlite | 成立。`dialects` 闭集未改；`postgres` 在 `CompileSession` 即拒。 |
| 不实现 PostgreSQL | 未实现，仅有一条「拒绝」测试。 |
| catalog 响应不含表名/列名 | 未改 catalog 生成；会话路径不往 catalog 写任何东西。 |
| 会话 spec 版本不匹配则拒绝 | 成立（`spec_version_unsupported`；`Decode` 的 `PROC-001` 同源）。 |
| golden 未覆盖形状静默执行 | 未发生：`compare` 与多 query 显式拒绝；其余形状的 SQL 由同一 golden 覆盖。 |
| 不新增预编译 query 作为产品路径 | 成立，语料未动。 |
| 看板 /stats、breakdown 仍预编译 | 未改 reporting 端点与产物。 |
| via 分组保持拒绝 | 成立，三处断言。 |

## 5. 测试与回归

执行的命令（均按低成本回归）：

```
scripts/regress.sh build                                  # scc 构建，PASS
scripts/regress.sh test ./internal/analytics              # PASS
go test ./internal/analytics/... -count=1                 # PASS（含程序包）
go vet ./internal/analytics/...                           # 干净
go test ./internal/analytics/ -run 'TestSession' -count=1 # PASS
scripts/regress.sh conformance analytics.x6               # PASS（golden 未漂移）
```

Go 侧新增测试：

- `internal/analytics/session_test.go`：会话语句与构建语句逐字节一致；manifest 条目不带
  产物路径；按请求方言取语句（`AS CHAR` vs `AS TEXT`）；双关系语句两个孔都随答案下发；
  多 query / compare / via / 越权字段 / 方言 / 协议版本 / app 不匹配 各自拒绝，拒绝码与
  `PRES-047` / `rejected` 明细都断言。
- `internal/analytics/cmd/scc-analytics-session/main_test.go`：整程序（参数、加载、目标发现、
  编译、信封、退出码）跑语料第一条 query，SQL 与提交 golden **逐字节相同**；两条 query 时
  stdout 是带 `session_multi_query` 的信封且退出非 0；spec 里的未知键按 `PROC-004` 拒绝
  （证明会话 spec 走的是构建那条严格解码，而不是 `json.Unmarshal` 的宽松丢弃）。

程序手工验证（`/tmp/scc-analytics-session` 对语料）：

| 输入 | 结果 |
| --- | --- |
| 单 query `visits_by_status` | exit 0，SQL 与 `sql/visits_by_status.sqlite.sql` 完全一致 |
| via 维度 | exit 2，`spec_invalid` + `PRES-047` |
| `compare` | exit 2，`session_compare_unsupported` |
| 两条 query | exit 2，`session_multi_query` |
| 聚 `Visit.remark`（语料里的 `sensitive` 字段） | exit 2，`unauthorized_field` + `rejected[0].reason = "sensitive"` |
| 读语料未声明的字段 | exit 2，`unauthorized_field` + `rejected[0].reason = "unknown_field"` |
| `dialect: postgres` | exit 2，`dialect_not_supported` |
| `version: "2"` | exit 2，`protocol_version_mismatch` |
| `requires` 带 `window: inherit`（JSON 标量） | exit 0，语句与构建同源 |
| `requires` 带 `link`（行相对天数） | exit 0，两个孔（EXISTS 内层 + 外层）都随答案下发 |

**语料扩容连带影响：无。** 本次没有新增 analytics 语料或 golden，agui e2e 的 corpus 计数与
value_gate 的条数一致性不受影响；上面 `analytics.x6` 的复跑就是证据。

## 6. PHP 侧：未在本机执行（重要）

本机**没有 PHP 运行时**（`php`、`php8.*`、Homebrew/Cellar/asdf 均无命中），docker 按纪律
未使用。因此：

- `packages/analytics-laravel` 的改动**没有跑过 phpunit**，只做了静态复核与逐函数对齐。
- `tests/SessionRunEndpointTest.php` 在无 `ANALYTICS_COMPILER_BINARY` 时 **skip**，不会假绿；
  有二进制时才是真断言。需要执行时：

```
go build -o /tmp/scc-analytics-session ./internal/analytics/cmd/scc-analytics-session
cd packages/analytics-laravel
ANALYTICS_COMPILER_BINARY=/tmp/scc-analytics-session vendor/bin/phpunit
```

- 反向证据（PHP 侧的逻辑不是唯一闸门）：会话语句的正确性与拒绝语义已在 Go 侧单测与
  程序级测试钉住；PHP 侧只承担「调用、填孔、绑参、执行、补零、投影」，其中填孔与绑参的
  代码路径与既有预编译路径共用，未新增分支。

## 7. 发现与未做

1. **每请求重建应用前端**。程序每次调用都会 `compile.Check(app)` 建 snapshot（本机语料
   约 0.5–0.9s/次）。这是「一份降级、两条路径」的代价：从产物反推 snapshot 会是第二份
   实现，也是请求路径第一次能回答业务 IR 里不存在的问题。生产上正确的解法是让程序常驻
   （同一 stdin/stdout 契约），而不是放宽 `-app`。已写进 README 的「Compiler cost」。
2. **会话 subject 与产物 catalog 的 subject 可能不同**。`catalog.json` 是构建时某个
   subject 的交集；会话请求换 subject 时，PHP 的字段投影校验可能偏松或偏紧。输出授权
   仍由编译器按会话 subject 判定（SQL 里根本没有那列），所以这是「投影多给/少给一列」，
   不是越权读。彻底对齐需要 catalog 按 subject 重算，属于另一片。
3. **duration / median 的内层扫描没有行级孔**（README 已登记的 D-41 #4 缺口）。会话路径
   不改善也不恶化：它沿用同一降级，内层 `visits` 聚合仍无孔。
4. **`compare` 未接入会话路径**。要接就得让 run 返回两条语句加配对关系，是响应契约的
   变更，不在本片。
5. **需要按顺序重启编译器进程的运维项**：`compiler.binary` 未配置时是 503 而不是启动失败，
   这是刻意的（只跑预编译的宿主不该因为缺程序起不来），但部署检查需要覆盖这一条。

## 8. 文件清单

新增：

- `internal/analytics/session.go`
- `internal/analytics/session_test.go`
- `internal/analytics/cmd/scc-analytics-session/main.go`
- `internal/analytics/cmd/scc-analytics-session/main_test.go`
- `packages/analytics-laravel/src/Support/SessionCompiler.php`
- `packages/analytics-laravel/src/Exceptions/SessionCompileException.php`
- `packages/analytics-laravel/src/Exceptions/CompilerUnavailableException.php`
- `packages/analytics-laravel/tests/SessionRunEndpointTest.php`

修改：

- `packages/analytics-laravel/src/Support/SlotFiller.php`
- `packages/analytics-laravel/src/Support/QueryRunner.php`
- `packages/analytics-laravel/src/Http/Controllers/RunController.php`
- `packages/analytics-laravel/src/AnalyticsServiceProvider.php`
- `packages/analytics-laravel/config/analytics.php`
- `packages/analytics-laravel/routes.php`
- `packages/analytics-laravel/README.md`

未触碰：`templates/**`、`internal/pattern/**`、`internal/render/v2/context_frontend.go`、
`internal/lower/**`、`conformance/**`（含 `analysis.yaml` 与全部 golden）、reporting 端点。

## 9. 停止条件核对

未触发：没有改允许路径以外的文件；golden 无漂移（`analytics.x6` 复跑 PASS）；没有为了让
闸门变绿去改断言；没有跑 `targets.x6`；没有 commit / `git add -A`。
