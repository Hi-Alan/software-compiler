# S3d-gin-t2：gin T2 空洞的可见化与登记（裁决点 5 材料）

- **批次**：R5 / `gin-t2`（登记与决策材料，**不含实现**）
- **日期**：2026-10-11
- **基线**：`a48c1f5`（工作区 HEAD 另有并行 agent 的未提交改动，见 §7）
- **本批改动的文件**：`conformance/targets.yaml`、`gap.md`、本报告。**仅此三个。**
- **⛔ 未改动**：`internal/conformance/targetlayer.go`、`internal/conformance/targetruntime.go`、
  `templates/gin.v2/**` 任何文件。**未跑容器、未跑 `targets.x6`**（理由见 §6）。

---

## 0. 一句话结论

`crm-gin` 的 T2 **从未执行**，而 `targets.x6` 的 T2 计数里它一项都不占；
两个独立原因（reset 删掉运行中服务持有的 inode、造数步骤无 gin 等价物）各自都足以挡住它；
**修法 A/B/C 中没有任何一条能单独解封这条 entry**，因为 b 独立于 a 存在。
**但确实存在一条不动 `templates/gin.v2/target.v2.yaml` 就能解封原因 a 的路径**——见 §4.4。

---

## 1. 空洞本身（已在 `gap.md` GAP-008 登记，此处只列证据）

| 项 | 证据 |
|---|---|
| 条目声明 | `conformance/targets.yaml:71-77`（改注释后行号）：`crm-gin`，`scenarios: false`，`required: true` |
| T2 被整块跳过 | `internal/conformance/targetlayer.go:180` — `if entry.Scenarios { runEntryScenarios(...) }` |
| ⇒ 无 pass 无 skip | `runEntryScenarios` 是**唯一**调用 `recordPass`/`recordSkip` 的 T2 路径（`targetlayer.go:277` / `:271`），入口被 `if` 挡住 ⇒ gin 在 T2 计数里**零项** |
| 任务书要求 | `tasks/S3d-pipeline-cutover.md:19` 只点名两组产物；gin 是**第四套** target（`templates/gin.v2`，S7c 新增） |
| 第三例同型 | `PROGRESS.md:1082` — 前两例：S3D-PROGRESS §4.2 cap 分区盲区、§8.6 terminal 盲区（后者即 GAP-006） |

**本批交付的可见化**：`conformance/targets.yaml:35-70` 新增注释段（照同文件 `:66-79`
`led-erp-full-cap` 的规格写），写明两个原因各一行、解封三步顺序、以及
「`required: true` 不等于 T2 跑过」这句反直觉的事实。

---

## 2. 原因 a：reset inode 缺陷（证据链）

```
templates/gin.v2/target.v2.yaml:314-316
    reset:
      - run: rm -f app.db
      - run: ./sccapp -check -db app.db
```

```
templates/gin.v2/skeleton/scc/db.go:30-35
    func Open(path string) (*sql.DB, error) {
        db, err := sql.Open("sqlite", path)   // :31
        ...
        db.SetMaxOpenConns(1)                // :35
```

```
templates/gin.v2/overlays/main.go.jet:34,47,59
    var appDB *sql.DB          // :34  进程级句柄
    db, err := scc.Open(*database)   // :47  启动时打开一次
    appDB = db                 // :59  整个进程生命周期持有
```

⇒ `rm -f app.db` 只 unlink 目录项；运行中的服务仍持有旧 inode 的 fd。
`./sccapp -check -db app.db`（`:316`）是**另起进程**对新路径重建文件并跑迁移，
但运行中的服务看不到它。**第 2 个场景起，所有断言读到的是第 1 个场景的行。**

**为什么只有 gin 中招**（这一点是本报告的关键对照，必须逐条确认）：

| target | reset 声明 | 是否换 inode |
|---|---|---|
| `laravel.v2` | `templates/laravel.v2/target.v2.yaml:486-487` — `DB_CONNECTION=sqlite DB_DATABASE=database/database.sqlite php artisan migrate:fresh --force` | ❌ 不换：`migrate:fresh` 在**原文件内** drop + 重建 schema，服务已打开的 fd 指向同一 inode |
| `laravel-cap.v2` | `templates/laravel-cap.v2/target.v2.yaml:473-474` — 同上 | ❌ 同上 |
| `gin.v2` | `templates/gin.v2/target.v2.yaml:314-316` — `rm -f app.db` | ✅ **换 inode** |

⇒ **任何针对 gin reset 的改法，只要它改的是「删文件」这个动作本身，就与 laravel 两套无关**
（laravel 的 reset 在另一个文件里，物理上不可能被波及）。这是三条修法共同的安全边界。

---

## 3. 原因 b：造数步骤无 gin 等价物（独立于 a）

| 场景 | 造数方式 | gin 上会怎样 |
|---|---|---|
| `examples/crm/scenarios/metrics.yaml:20-42` | `php artisan tinker --execute='…'` | `errVerifyToolMissing: php`（已实测记录于 `reports/S7c.md:175`） |
| `examples/crm/scenarios/export.yaml:19-30` | 同上 | 同上 |
| `examples/crm/scenarios/crud_flow.yaml` | **无 prepare**，纯 HTTP | 与 target 无关，理论上 gin 可跑 |
| `examples/crm/scenarios/smoke.yaml` | 派生场景，走 HTTP POST（`internal/conformance/derived.go:171,198,240`） | 同上 |

**过滤机制的能力边界**：`internal/render/v2/target.go:248-268` 的 `RuntimeStep.Targets` +
`AppliesTo` —— 它的语义是**「这条步骤不属于本 target 就跳过」**。
`internal/conformance/targetruntime.go:115-123` 的 `prepareStepsFor` 消费它。
**它只能跳过，没有任何一条代码路径能凭这条机制生成一条新步骤。**
（交付提交 `6786858` + `0b939c7`，已 `git log` 核实；且 `b56ef72`（写 `scenarios: false`
注释的 S7c 提交）是 `6786858` 的祖先 ⇒ **注释写于机制交付之前**，
现注释已按新事实重写。）

⇒ **即使 a 完全修好，b 仍会挡住 `metrics.yaml` / `export.yaml`。**
需要新写一个 gin 种子程序（Go 或 sqlite3 语句），并在场景 yaml 里为它声明 `targets: [gin]`。

---

## 4. 三条 reset 修法的对照（**只分析，未实现**）

### 4.0 共同前提

三条修法**都只改 gin 的文件**，与 laravel / laravel-cap **零影响**——因为
laravel 两套的 reset 声明在它们各自的 `target.v2.yaml` 里，物理上不可能被 gin 的改动波及。
下表的「对 laravel 有无影响」一列因此全部为「无」，但各自的**理由不同**，已逐条注明。

### 4.1 修法 A：改 reset 为「重启服务」而非删文件

| 维度 | 内容 |
|---|---|
| ① 改哪个文件 | **两处，缺一不可**：<br>· `templates/gin.v2/target.v2.yaml:314-316` —— 声明层（reset 命令本身）<br>· `internal/conformance/targetruntime.go:242-253` 的 `reset()` —— 机制层（当前只跑声明的步骤，**不重启进程**；已 grep 确认全仓无 `restart` 概念） |
| ② 对 laravel / laravel-cap | **无影响**，但要注意机制层改动是**共享**的：`reset()` 被所有 target 共用（`targetlayer.go` → `runEntryScenarios` → `session.runScenario` → `targetruntime.go:354-357`）。新增「reset 后重启」必须**由 target 声明驱动**（如 reset 步骤上带一个标记，或新增一个 `restart: true` 字段），**不能无条件重启**——否则 laravel 每个场景重启一次 `php artisan serve`，是行为变更而非等价 |
| ③ 解封能力 | **只解 a，不解 b。** a 修好后 gin 的 `crud_flow` + 派生 smoke 场景可跑；`metrics`/`export` 仍因缺 gin 种子步骤被跳过/失败 |
| ④ 风险 | ① **端口与就绪**：重启后必须重跑 `awaitReady`（`targetruntime.go:220-239`），否则第一个请求可能打在未监听的端口；<br>② **状态丢失面更大**：重启会丢掉进程内一切（如 `appDB` 之外的缓存），比 truncate 更容易暴露隐藏的进程内状态依赖；<br>③ 机制层改动落在**共享文件** `targetruntime.go`，影响面覆盖全部 target，是三条里**唯一动共享机制**的 |

### 4.2 修法 B：truncate-in-place

| 维度 | 内容 |
|---|---|
| ① 改哪个文件 | `templates/gin.v2/target.v2.yaml:314-316` —— **仅此一处**。如 `sqlite3 app.db "DELETE FROM …"` 或 `VACUUM` |
| ② 对 laravel / laravel-cap | **无影响**（不同文件）。⚠️ 但引入一个**新的宿主工具依赖**：`sqlite3` CLI。若宿主无此二进制，`runOneShot`（`targetruntime.go:279-295`）的探针会返回 `errVerifyToolMissing` ⇒ **变成 skipped 而不是 pass**——即「换一种方式回到同一个绿而空」。**必须先确认宿主有 `sqlite3`**，否则这条路走不通 |
| ③ 解封能力 | **只解 a，不解 b**（同 A） |
| ④ 风险 | ① **表名耦合**：reset 命令要逐表 `DELETE`，表名来自 IR（`migration.sql.jet:10` 的 `{{ .Entity.Table }}`），样例一改表名 reset 就漏表 ⇒ **漏掉的表带着上个场景的行**。更稳的写法是遍历 `sqlite_master`；<br>② **`AUTOINCREMENT` 计数器不重置**：`migration.sql.jet:11` 用 `INTEGER PRIMARY KEY AUTOINCREMENT`，`DELETE` 不重置 `sqlite_sequence` ⇒ id 单调增长。`crud_flow.yaml:75` 断言 `GET /api/customers/99999 → 404`，若计数器曾爬过 99999 就会假红；<br>③ **需要 `sqlite3` CLI**（见 ②）；<br>④ **仍跑 `-check` 迁移那步会撞 schema**：`./sccapp -check -db app.db`（`:316`）会**重跑一遍 `CREATE TABLE`**（`migration.sql.jet:10` 无 `IF NOT EXISTS`）⇒ truncate 后必须**删掉 `:316` 那一步**，否则报 `table already exists` |

### 4.3 修法 C：调 `SetMaxOpenConns(1)` 的持有方式 / 换驱动，使 reset 能生效

| 维度 | 内容 |
|---|---|
| ① 改哪个文件 | `templates/gin.v2/skeleton/scc/db.go:30-45`（`Open`）+ 可能连带 `overlays/main.go.jet:34,47,59` |
| ② 对 laravel / laravel-cap | **无影响**（不同目录，laravel 走 PHP/PDO，与 Go 连接池无关） |
| ③ 解封能力 | **只解 a，不解 b**（同 A） |
| ④ 风险 | ① **这条最接近「换驱动」= 换存储语义**。要让 reset 生效，方向是让连接**不长期持有**（如 `db.SetMaxIdleConns(0)` 让连接用完即关，下次重新 open 新 inode）——已核实 Go 的语义：`putConnDBLocked`（GOROOT `database/sql/sql.go:1559-1566`）在 `maxIdleConnsLocked() > len(freeConn)` 为假时走 `db.maxIdleClosed++` 分支，即**不归还空闲池** ⇒ 连接被关闭。**这条路技术上成立**；<br>② 但它**直接违反 db.go:26-29 自己的注释承诺**：「one connection is the honest configuration for a file-backed database: a pool would let two writers race for the same file lock」——把连接变成一次性，等于承认并发写要靠 SQLite 自己的文件锁而不是靠池；<br>③ **性能**：每个请求一次 open/close，SQLite open 含文件锁与 schema 读取；<br>④ **`PRAGMA` 的设置时机会变**：`db.go:36-41` 的 `foreign_keys` / `busy_timeout` 现在在 `Open` 里 `db.Exec` 一次——若连接不再复用，**这两个 PRAGMA 会丢失**（PRAGMA 是 per-connection 的）。必须改用 modernc 驱动的 DSN 参数 `_pragma=` 逐连接设置（已核实驱动支持：`modernc.org/sqlite@v1.34.5/sqlite.go:894` 解析 `q["_pragma"]`，`:862` 在**每次 newConn** 时应用；文档见 `:1980`）。**漏了这一步 ⇒ 外键约束静默失效**，而 `crud_flow.yaml:6-8` 恰好注明关系保护依赖数据库外键 |

**三条修法的共同结论：没有一条能解封 `crm-gin` 这条 entry。**
a 和 b 是两个独立的门（§3），任一修法只开一门。

---

## 4.4 ⛔ 明确回答：有没有路径能**不动 `templates/gin.v2/target.v2.yaml`** 就解封原因 a？

**有，且只有一条静态证据充分的：修法 C（改 `skeleton/scc/db.go` 的连接持有方式）。**

**证据路径**：

1. `templates/gin.v2/target.v2.yaml:314-316` 之所以坏，是因为它 `rm -f app.db`
   而服务**持有该路径的 fd**（`overlays/main.go.jet:47` → `skeleton/scc/db.go:31`）。
   ⇒ **只要服务不再长期持有那个已 unlink 的 inode，`rm -f app.db` 就重新变得正确**，
   reset 无需任何改动。
2. 让它不长期持有的最小手段是让连接用完即归还/关闭（`SetMaxIdleConns(0)`），
   Go 的语义已核实（`database/sql/sql.go:1559-1566`）。
3. 随之必须把 `foreign_keys` / `busy_timeout` 迁到 DSN 的 `_pragma=`（驱动已支持，
   `modernc.org/sqlite@v1.34.5/sqlite.go:894,862`），
   否则 per-connection 的 PRAGMA 丢失 ⇒ 外键静默失效。

**这条路径的三个前提，缺一不可**：

| # | 前提 | 不满足的后果 |
|---|---|---|
| 1 | 改 `db.go`（`SetMaxIdleConns(0)` + DSN `_pragma`）**与** `target.v2.yaml` | 只改 `target.v2.yaml`（A/B）就必须动声明文件，违反题设 |
| 2 | 必须实测 `crud_flow.yaml:75` 的 404 断言仍成立、`crud_flow.yaml:6-8` 注明的关系保护仍成立 | 外键失效 ⇒ 关系保护退化为静默失效（正是 GAP-002/GAP-006 同型的「声明了 ≠ 生效」） |
| 3 | **它仍不解 b** | `metrics.yaml` / `export.yaml` 依旧没有 gin 种子步骤 |

**另外两条（A / B）都需要动 `templates/gin.v2/target.v2.yaml`**：
A 要改 reset 声明 **且** 改共享机制 `targetruntime.go:242-253`；B 只改 reset 声明。

⚠️ 以上全部是**静态分析**。「C 在真机上确实让 reset 生效」这一点
**未取证**——需要实跑 `targets.x6` 才能确认，理由见 §6。

---

## 5. 对 owner 的问题（一句话版）

**是否接受「登记为不阻断 S3d、`crm-gin` 保持 `scenarios: false`、暂不改 `targetlayer.go`」？**
若要**立刻可见**，则必须**同批**修 reset（推荐先试 §4.4 的 C，因为它不动 target 声明），
否则单独改可见化只会造出永久红闸门。

---

## 6. 未取证项与原因

| # | 未取证项 | 原因 |
|---|---|---|
| 1 | 「修法 C 实跑后 gin 的 reset 真的生效」 | 需跑容器。`docs/planning/integrate-sc-mini/S3D-PROGRESS.md` §12.2 与 §13.4：单跑 `targets.x6` 约 **47 分钟**，且本机在并发重载时会连续 exit 137。**本批为纯登记 + 静态分析，默认不跑** |
| 2 | 「修法 C 下 `crud_flow.yaml` 的 404 与关系保护仍成立」 | 同上 |
| 3 | 「宿主是否有 `sqlite3` CLI」（决定修法 B 是否可行） | 未跑 `command -v sqlite3`——本批禁止跑容器外的额外验证，且结论会随环境变；应由实施批次在动手前先查 |
| 4 | 「`crm-gin` 的 T2 计数当前确为零」 | 同 1。**但该结论不依赖实跑**：`targetlayer.go:180` 的 `if entry.Scenarios` 是**静态可判**的——`Scenarios=false` ⇒ `runEntryScenarios` 不被调用 ⇒ T2 的 `recordPass`/`recordSkip` 均不发生（`targetlayer.go:271,277` 是该文件内 T2 唯一的两个记录点，已 grep 确认无第三处） |
| 5 | 宿主 `php` 是否在 PATH | 不影响本报告任何结论：b 的成立**不依赖** `php` 存在与否——`metrics.yaml:20-42` 的种子步骤用的是 **PHP 专有 API**（`php artisan tinker` + Eloquent/Carbon），gin 产物里**根本没有 `artisan`**，无论宿主有没有 php 都无法执行 |

---

## 7. 纪律与边界自证

- **未改** `internal/conformance/targetlayer.go`（`:180` 的 `if entry.Scenarios` 原样保留）
- **未改** `templates/gin.v2/**` 任何文件（`target.v2.yaml`、`skeleton/scc/db.go`、
  `overlays/main.go.jet` 均只读）
- **未改** `internal/render/v2/target.go`、`internal/conformance/targetruntime.go`
- **未跑容器、未跑 `targets.x6`、未跑 `go test`**（本批只改 yaml 与 markdown）
- **只追加/插入**：`conformance/targets.yaml` 替换的是 `crm-gin` **自己那条注释**
  （原注释所述「runner 尚不能按 target 过滤 prepare 步骤」已被 `6786858` 证伪，
  属该条目自身的事实更正，未触碰他人条目）；`gap.md` 追加 GAP-008 于文件末尾
- **未触碰**并行 agent 的未提交改动（`internal/pattern/merge.go`、
  `internal/lower/lower.go`、`internal/compile/v2_authz_test.go` 等）
- **否定性结论的复验**：
  - 「runner 无 restart 概念」——`Grep restart|Restart` 于 `internal/conformance` ⇒ 0 命中；
    另读 `targetruntime.go:242-253` 全文确认 `reset()` 只调 `runOneShot`
  - 「T2 只有两处记录点」——`Grep recordPass|recordSkip` 逐行核对 `targetlayer.go`
  - 「laravel 两套 reset 不换 inode」——读 `migrate:fresh` 语义 + 两侧 `target.v2.yaml` 行号对照，
    并与 gin 的 `rm -f` 并列成表
- **提交方式**：逐个 `git add <具体文件>`，⛔ 不用 `git add -A`，⛔ 不用 `--amend`
