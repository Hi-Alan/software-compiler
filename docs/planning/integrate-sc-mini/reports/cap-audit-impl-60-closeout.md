# 能力审计 · impl-60 closeout（gin migration 幂等）

- **日期**：2026-10-20
- **批次**：波次 10 / impl-60（M 面 — 必要）
- **依据**：`reports/cap-audit-impl-57-closeout.md` §5 R3（`reset` 先 `-check` 再 `start` → `table already exists`）；
  `templates/gin/skeleton/scc/db.go` `ApplyMigrations`；`templates/gin/target.yaml` `runtime.reset`
- **范围**：`ApplyMigrations` 的记账表、skeleton 新增 `db_test.go`、产物实跑。
  **未** commit、未写 memory、未改 laravel/laravel-cap 的 migration 语义、未改 `target.yaml`、
  未改 CapIR / 模板 / registry

## 1. 缺口事实（改动前）

`ApplyMigrations` 每次启动都 `fs.ReadDir` 全量脚本、按文件名排序、逐条 `tx.Exec`，
没有任何「这条跑过没有」的记录。而生成器的 DDL 是**裸 `CREATE TABLE`**
（`templates/gin/overlays/migration.sql.jet`），不幂等。

| 路径 | 改动前 |
|---|---|
| 首次 `./sccapp -check -db app.db` | 建表成功，`migrations ok`，进程退出但 **app.db 留在原地** |
| 紧接着 `./sccapp -db app.db`（即 `runtime.reset` 的声明序列） | `apply migration …: table invoices already exists` → `log.Fatalf` 退出，服务起不来 |
| 同一库的第二次 `start`（崩溃重启 / 验收重启） | 同上 |
| 验收后果 | 任何按 `target.yaml` 走 `reset` 的 gin T2 场景都在第一步之后死掉；impl-57 冒烟因此只能绕开 reset（closeout §5 R3） |

⇒ 这是**配方不可用**：`reset` 的两步各自都对，合起来必失败。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 记账表 | `templates/gin/skeleton/scc/db.go:48-53` | `schema_migrations(name TEXT PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT (datetime('now')))`，`CREATE TABLE IF NOT EXISTS` |
| 跳过已应用 | `db.go:90-111` | 建表 → 读账本成集合 → 只对不在集合里的文件名 `Exec` + `INSERT INTO schema_migrations` |
| 原子性 | `db.go:82-88` | 建表、脚本、记账行**同一个事务**；`defer tx.Rollback()` 覆盖全部早退（Commit 成功后是 no-op） |
| 读账本 | `db.go:115-135` | `appliedMigrations`：`SELECT name` → `map[string]bool` |
| 单测 | `templates/gin/skeleton/scc/db_test.go` | 三个用例，见 §3.1 |

### 2.1 为什么键是**文件名**（而不加校验和）

1. **与 laravel 同一条契约**：已应用的 migration 是不可变的，身份就是文件名。
   gin 目标没理由对同一件事另立一套真值（DRY）。
2. **文件名在本编译器里是确定性的**：migration 路径用
   `deterministicMigrationTimestamp = "20000101000000"`（`internal/render/v2/context.go:22`），
   同一 IR 每次编译产出**同名同内容**，账本不会因重新编译而错乱。
3. **校验和会把「重新生成」变成硬失败**。一旦生成物内容变了而名字没变，校验和实现要
   面对「报错 / 覆盖 / 静默跳过」三选一 —— 那是策略裁决，不是本批能自决的。
   代价记在 §5 R1。

### 2.2 为什么建表也在事务里

账本表本身是「这次运行的一部分」：若第一条脚本就失败，事务回滚后连
`schema_migrations` 都不存在，库回到「什么都没发生」。下一次启动重新建表重来，
没有「空账本 + 半套 schema」的中间态。`CREATE TABLE IF NOT EXISTS` 让这条路径
在成功之后的开机里也是一条无害语句。

## 3. 验证

### 3.1 skeleton 单测（绿，且旧实现下 RED）

```console
$ cd templates/gin/skeleton && gofmt -l . && \
    GOMODCACHE=/Users/edo/go/pkg/mod GOPROXY=off go test ./scc/... -count=1 -v
--- PASS: TestApplyMigrationsIsIdempotent
--- PASS: TestApplyMigrationsRunsOnlyTheScriptsItHasNotSeen
--- PASS: TestApplyMigrationsRecordsNothingWhenAScriptFails
--- PASS: TestCredentialTableResolvesIdentities
--- PASS: TestUnlistedCredentialsResolveAnonymous
ok  	sccapp/scc	0.536s
```

三个新用例各守一件事：

| 用例 | 守的契约 |
|---|---|
| `TestApplyMigrationsIsIdempotent` | 同一 FS 同一库跑两次不报错；账本恰好两行且按文件名有序 |
| `TestApplyMigrationsRunsOnlyTheScriptsItHasNotSeen` | 第一次只有 1 条，第二次给 2 条 ⇒ 只跑新的一条（旧的一条跑了就会撞 `table already exists`，所以「干净返回」本身就是证据） |
| `TestApplyMigrationsRecordsNothingWhenAScriptFails` | 坏脚本 ⇒ 报错，且账本表与脚本建的表都不存在（事务边界） |

**塞垃圾（RED 对照）**：把 `db.go` 暂存回旧实现（`git stash push -- …/db.go`），
前两个用例立刻红：

```console
--- FAIL: TestApplyMigrationsIsIdempotent (0.00s)
    db_test.go:91: second apply over the same database: apply migration
    20000101000000_01_create_invoices.sql: SQL logic error: table invoices already exists (1)
--- FAIL: TestApplyMigrationsRunsOnlyTheScriptsItHasNotSeen (0.00s)
    db_test.go:117: apply the grown migration set: apply migration
    20000101000000_01_create_invoices.sql: SQL logic error: table invoices already exists (1)
```

第三个用例在新旧实现下**都通过**（旧实现压根不建账本表），它守的是「账本与脚本同事务」
这条新不变量：若有人把记账挪到事务外或去掉事务，`invoices` 会残留 ⇒ 用例红。
恢复 `db.go` 即全绿。

> 与 impl-59 R1 的同一处境：`templates/gin/skeleton` 是嵌套 module，仓库根
> `go test ./...` 不覆盖它。执行路径仍归 **impl-61**。

### 3.2 产物实跑（`crud-search`）

```console
$ go run ./cmd/scc compile conformance/level-2/crud-search/input -o /tmp/out60-gin \
      --backend gin --frontend ""
compiled … → /tmp/out60-gin        # exit 0
$ cd /tmp/out60-gin/backend && go build ./... && go vet ./... && go test ./...
ok  	crud_search/scc	0.453s        # 单测随产物交付
$ rm -f app.db && ./sccapp -check -db app.db   # 第 1 次
migrations ok                                   # exit 0
$ ./sccapp -check -db app.db                    # 第 2 次，同一 app.db
migrations ok                                   # exit 0
$ ./sccapp -addr 127.0.0.1:18061 -db app.db & ; curl -s -o /dev/null -w '%{http_code}' …/healthz
200
$ sqlite3 app.db 'select name from schema_migrations order by name;'
20000101000000_01_create_invoices.sql
20000101000000_01_create_saved_views_for_invoices.sql
```

`target.yaml` 的 `runtime.reset` 序列原样重放（`rm -f app.db` → `-check` → `start`），
外加 stop 后在同一 `app.db` 上**再 start 一次**：

| # | 步骤 | 结果 |
|---|------|------|
| 1 | `rm -f app.db && ./sccapp -check -db app.db` | `migrations ok`，exit 0 |
| 2 | `start #1` → `/healthz` · `GET /api/invoices`（`tok-finance`） | 200 · 200 |
| 3 | 停进程，`start #2`（同一 `app.db`） | `/healthz` 200，无 `table already exists` |
| 4 | 服务日志 | 空（无 fatal、无重放告警） |

## 4. 收口

- impl-57 §5 R3 闭合：`reset` 的两步现在幂等，`-check` 留下的库可以直接 `start`。
- **未**改 `templates/gin/target.yaml`：`reset` 的 `rm -f app.db` 仍是「干净基线」的
  正解，账本只是让「不 rm 也不会炸」成立，不改变 reset 的语义。
- **未**改 laravel/laravel-cap：它们的 `artisan migrate` 本来就有自己的 `migrations`
  表（框架机制），本批只补 gin 的等价物。

## 5. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | 账本键是**文件名**：同一名字下内容变了（例如重新生成时改了列）不会在既有库上重放。这与 laravel「已应用 migration 不可变」同一条契约；今天由 `reset` 删库兜住。若将来要求「改列不删库」，需要内容摘要或版本化文件名 —— **策略裁决**，非缺陷 | 需要增量 schema 演进时 |
| R2 | **升级面**：由**旧产物**建出、没有账本表的 `app.db`，新二进制首启会重放并报 `table X already exists`。不作为本批范围：产物自带 DDL、库的生命周期就是 reset 周期，且错误是显式的、不静默。若验收环境留了旧的 `/tmp/*.db`，删掉即可 | 交付/验收环境 |
| R3 | `runtime.reset` 的 `rm -f app.db` 不清 `app.db-wal` / `app.db-shm`。当前未开 WAL（默认 rollback journal），无实际影响；若以后加 `PRAGMA journal_mode=WAL` 需同步 reset 配方 | 开 WAL 时 |
| R4 | 三个单测仍无自动执行路径（嵌套 module）；给 gin `verify` 加 `go test` 会把 T1 检查数 18→19、历史报告口径漂移 | **impl-61** |
| R5 | 无 conformance T2 场景跑「装 → 重启同一库」；本批证据是手工实跑（§3.2） | 后续 conformance 批次 |

## 6. 自评

- 幂等只有一处真值：`schema_migrations`。脚本本身不改成 `IF NOT EXISTS`（那会把
  「表已存在」从错误降级成静默，且生成器要为目标方言各写一套幂等 DDL）。
- 事务边界即断言：脚本失败 ⇒ 库与账本一起回到运行前，不存在「跑了一半还被记为已跑」。
- 只碰 gin 的 `db.go` 与新增的 `db_test.go`；未动 target 配方、未动其他 target、
  未 regen golden、未 commit、未写 memory。
- impl-57 R3 闭合；impl-59 R1 原样继承（§5 R4），下一批 impl-61 接。
