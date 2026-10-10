# gin handler 模板的 `.Name` 缺陷修复（`tir2.Guard` 无 `Name` 字段）

批次：极小缺陷修复批（单文件单行）
改动面：`templates/gin.v2/overlays/handler.go.jet:259` 一行
提交前缀：`fix(gin):`

---

## 1. 缺陷确认（读文件，非仅凭转述）

`tir2.Guard`（`internal/tir2/endpoint.go:164-176`）声明的字段是：

| 字段 | 类型 | 用途 |
|---|---|---|
| `Kind` | `string` | 结构化 guard 族名（`yaml:"kind"`） |
| `Actions` | `[]string` | 该 guard 门控的端点动作 |
| `StateField` | `string` | lifecycle 状态字段（`terminal_state_deny`） |
| `States` | `[]string` | 状态集（`terminal_state_deny`） |
| `Field` | `string` | ownership 字段（`ownership_deny`） |

**没有 `Name`**。而 `templates/gin.v2/overlays/handler.go.jet:259` 遍历 `.Endpoint.Guards` 读 `.Name`，
故任何**声明了 action guards 的样本**在 gin 上渲染必然失败。

守卫的两个构造点都在 `internal/lower/endpoint.go:145`（`terminal_state_deny`）与
`:159`（`ownership_deny`）——两者都填 `Kind`，都不填 `Name`。

全树只有 gin 一处模板读 `.Endpoint.Guards`（`grep` 扫 `templates/**/*.jet` 确认），
故这是 gin 独有的缺陷，laravel / cap 目标不受影响。

## 2. 修前真实报错（`/tmp` 隔离副本实跑，非推断）

共享 worktree 下其他人正在改 `internal/**`，因此用 `git archive HEAD` 导出隔离副本
（`HEAD=41cb96f`，`/tmp/gin-guard-before`），在副本内自行构建 `scc` 再编译
`conformance/extensions/actions.x6/input`（声明了 lifecycle terminal + ownership 两个 guard）到 gin：

```
$ /tmp/gin-guard-before-scc compile conformance/extensions/actions.x6/input \
    -o /tmp/gin-guard-before-out --backend gin --pipeline v2 -templates templates

compile failed: v2 gin render: overlay handler: execute handler.go.jet: Jet Runtime Error
("/handler.go.jet":259): can't use Name as field name in struct type tir2.Guard
```

退出码 `1`。此文本与 `reports/S7c-followup-gate-vocab.md` §5.6 独立记录的取证**逐字一致**
（两次取证来自不同副本、不同构建，互为复验）。

## 3. 修法与判断理由：为什么是 `.Kind`

**改动**（唯一一行）：

```diff
 {{- if .Endpoint.Guards }}
 
 // SCC_UNSUPPORTED: the declared action guards have no gin implementation yet
-// ({{ range .Endpoint.Guards }}{{ .Name }} {{ end }}).
+// ({{ range .Endpoint.Guards }}{{ .Kind }} {{ end }}).
 {{- end }}
```

**先回答「这段注释的目的到底是什么」**：它的目的是**诚实地告诉读者 gin 不支持哪些 guard**——
`SCC_UNSUPPORTED` 是本项目的「缺口不藏」标记，括号里是缺口的**标识**，让读产物的人知道
自己面对的是哪一类未实现的策略，而不是只知道「有 guard 没实现」。

在这个目的下逐个评估候选字段：

| 候选 | 是否该列 | 理由 |
|---|---|---|
| `Kind` | ✅ **选它** | 唯一能**标识 guard 本身**的字段。它是注册在案的闭集 `v2.guard_kind`（`internal/tir2/endpoint.go:162` 注释自述），取值 `terminal_state_deny` / `ownership_deny`。读者据此能回答「gin 缺的是哪一族」。 |
| `StateField` / `Field` | ❌ | 二者是**族的参数**而非族的标识，且**互斥**：`terminal_state_deny` 才有 `StateField`，`ownership_deny` 才有 `Field`。逐个列出会得到 `status  owner` 这样看似两个 guard、实为两个不同族的字段值，读者无法还原「有哪几个 guard」。 |
| `Actions` | ❌ | `Actions` 已被紧邻的上一行 `the declared action guards` 涵盖，且它是 guard 的**作用范围**不是 guard 的**身份**；`terminal_state_deny` 与 `ownership_deny` 的 actions 有重叠，列出无法区分两族。 |

结论：**注释要的是身份，故列 `Kind`**。这也是 S7c 报告 §8 给出的候选，本批独立复核后同意。

**未顺手改的其他内容**：该注释的措辞与结构（`SCC_UNSUPPORTED:` 前缀、句式、括号位置、末尾空格）
一字未动。`git diff` 为 1 insertion / 1 deletion。

## 4. 修后：渲染成功

同一副本、同一命令（仅模板换成修复版，`/tmp/gin-guard-after`）：

```
$ /tmp/gin-guard-before-scc compile conformance/extensions/actions.x6/input \
    -o /tmp/gin-guard-after-out --backend gin --pipeline v2 -templates templates

compiled conformance/extensions/actions.x6/input → /tmp/gin-guard-after-out
  entities:  1
  expanded:  1
  entities: 1 (v2 lowered)
  endpoints: 1 (v2)
  pages:     3 (v2)
  pending:   3 (v2)
```

退出码 `0`。产物 `backend/gen_handler_Order.go:185-186`：

```go
// SCC_UNSUPPORTED: the declared action guards have no gin implementation yet
// (terminal_state_deny ownership_deny ).
```

两个 guard 族名如实落进产物——**这正是 `.Kind` 语义应有的样子**，也是第 5 节证伪的锚点。

## 5. 塞垃圾证伪记录

### 5.1 产物里的 guard 标识确实来自 `Kind`（正向可变性）

在隔离副本 `/tmp/gin-guard-trash` 里把 `internal/lower/endpoint.go:146` 的
`Kind: "terminal_state_deny"` 改成 `Kind: "TRASHED_guard_family"`，重新构建 `scc` 后渲染同一���本：

```go
// SCC_UNSUPPORTED: the declared action guards have no gin implementation yet
// (TRASHED_guard_family ownership_deny ).
```

产物注释**随之改变** ⇒ 该括号里的文本确实来自 `tir2.Guard.Kind`，不是模板里的常量。
恢复 `Kind` 后重新 `diff` 确认与修复版**逐字节相同**（退出码 0）。

### 5.2 转绿的那条断言不是恒真（它有牙齿）

从「skipped 转绿」本身**不能**推出断言有效——一个恒真断言同样会「转绿」。
故在修复后的副本上，往 gin 模板注入一个 PHP 类名 `App\Models\Order`：

```
$ go test -count=1 -run TestActionGateVocabChecksDirectly ./internal/conformance/
--- FAIL: TestActionGateVocabChecksDirectly (0.53s)
    --- FAIL: .../v2.gate_go_artifact_carries_no_foreign_class (0.01s)
        gen_handler_Order.go names "App\Models": the Go artifact carries a foreign language's class name
FAIL
```

**闸门变红**。移除注入后（`diff` 确认模板与修复版逐字节相同）：

```
$ go test -count=1 -run TestActionGateVocabChecksDirectly ./internal/conformance/
ok  	github.com/Alan/SoftwareCompiler/internal/conformance	0.759s
```

**恢复后转绿**。⇒ 该断言对「产物里混入外语类名」有真实牙齿，不是恒真。

### 5.3 断言不恒真的补充证据

`internal/conformance` 整包在修复后全绿：

```
$ go test -count=1 ./internal/conformance/
ok  	github.com/Alan/SoftwareCompiler/internal/conformance	3.996s
```

其中 `TestActionGateVocabChecksDirectly` 的 Go 产物子测试原本写的是「失败也必须点名 blocker」
的宽松形态（`action_gate_vocab_test.go:46-55`）。修复后它走的是 `err == nil` 的提前返回分支，
**宽松形态没有被触发**——即它没有被本批的修复「顺带放松」。

## 6. actions.x6 数字对照（改动前 / 改动后）

两侧都在 `/tmp` 隔离副本内、同一个 `scc` 二进制（`/tmp/gin-guard-before-scc`，
由 `HEAD=41cb96f` 构建）、同一条命令，**唯一差异是模板那一行**：

```
$ scc conformance --level all --extension actions.x6
```

| 层 | 改动前 | 改动后 | 变化 |
|---|---|---|---|
| **T0 compiler** | 78 passed, 0 skipped | **79 passed, 0 skipped** | **+1 passed** |
| **T1 target static** | 3 passed, 0 skipped | 3 passed, 0 skipped | 不变 |
| **T2 behavior** | 13 passed, 0 skipped | 13 passed, 0 skipped | 不变 |
| **skipped（合计）** | **1** | **0** | **−1** |
| 进程退出码 | 0 | 0 | 不变 |

改动前那条 skip 的原文：

```
⊘ skipped: v2.gate_go_artifact_carries_no_foreign_class — the Go target cannot render
this sample, so its artifact was never produced to scan: v2 compile onto gin: v2 gin render:
overlay handler: execute handler.go.jet: Jet Runtime Error ("/handler.go.jet":259): can't use
Name as field name in struct type tir2.Guard; ...
```

改动后该行变成通过项：

```
✓ v2.gate_go_artifact_carries_no_foreign_class
```

**缺口自行闭合**：断言始终注册在 runner 里（`runActionGateVocabChecks` 的 `checks` 切片），
本批**没有触碰任何断言代码**——skip 的消失完全是模板修好后的自然结果，
这正是 `recordSkip` 设计当初承诺的「缺陷一修，skip 自动消失、断言转绿」。

> 注意 T1 / T2 数字不变：gin 在 actions.x6 里只参与 T0 的产物层断言，
> T1（`build_and_routes` 等）与 T2（`ring5_guard_failed_*` 等）走的是 laravel 目标。
> 本批**没有**把 gin 的 T2 打开（见 §7）。

## 7. 显式 pending（本批未修的相邻问题）

1. **`conformance/targets.yaml:45` 的 `crm-gin` 仍是 `scenarios: false`** —— **不属于本批**。
   其登记理由是样例的 `metrics.yaml` / `export.yaml` 用 `php artisan tinker` 备种子，
   而 runner 用**当前目标的运行时**执行 prepare 步骤，故无法对 gin 产物运行。
   `t2-targets` 另报告 gin 的 `runtime.reset` 用 `rm -f app.db` 而服务经 `sql.Open` 持有旧 inode，
   reset 对运行中的服务无效（laravel 用 `migrate:fresh` 重建 schema 故不受影响）。
   **两者都需要 target 声明层决策**，需要动 `internal/**` 或 runner，超出本批授权。

   **如实确认它是否同时阻碍了本批验证：不阻碍。** 本批的验证对象是
   `actions.x6` 的产物层断言，它自己 `compileGateBackend` 到 gin 并直接扫产物树，
   **不经过 scenarios / prepare / runtime 任何一环**。已实跑验证：
   `crm` 样例在修前就能渲染 gin（`/tmp/gin-guard-before` 上 `compile examples/crm --backend gin` 退出码 0，
   因该样例不声明 action guards）。

   补充：修前 `targets.x6` 实跑**全绿**（T0 50 passed / T1 18 passed / T2 13 passed，退出码 0），
   其中 gin 的 T1 五项已通过：
   `t1.target_verify.crm-gin.gin.go_mod_tidy` / `go_build` / `go_vet` / `migrations` /
   `action_contract_is_declared_not_silently_dropped`，以及 `t1.once_abi.crm-gin`。
   ⇒ **`crm-gin` 条目本就不受本缺陷影响**（crm 样例不声明 action guards），
   本缺陷的作用域仅限 actions.x6 这类**声明了 guards 的样本**。

2. **`SCC_UNSUPPORTED` 注释目前只是「诚实标注」，gin 仍无 guard 的运行时实现。**
   本批修的是「产物能不能渲染出来」，**不是**「gin 会不会执行 guard」。
   产物里那句注释的语义恰恰是「gin 不实现它们」——修好之后这句话才**真的成立**
   （修前 gin 连这份「不实现」的声明都渲染不出来）。

3. **`ginRenderBlocker` 常量与 `goArtifactClaimSkipReason` 的跳过通道仍在**
   （`internal/conformance/action_vocab.go:120`）。本批**故意不动**：
   它是一个窄匹配（只在报错含 `tir2.Guard` 时才 skip）的防御，
   留着对未来同类模板缺陷仍有价值；删它属`internal/**`，超出授权。

4. **`TestActionGateVocabChecksDirectly` 里 Go 产物子测试的宽松形态**
   （`action_gate_vocab_test.go:46-55`，失败时只要求错误点名 blocker）
   在缺陷修好后已走不到该分支。是否收紧为「必须 outright 通过」需改 `internal/**`，
   本批不动，登记为后续可清理项。

## 8. 环境阻塞与本机陷阱登记

### 8.1 `targets.x6` 在本批期间变得不稳定——**已证为本机环境问题，与本批无关**

排查过程（如实记录，不掩饰）：

| # | 副本 | 代码 | 结果 |
|---|---|---|---|
| 1 | `/tmp/gin-guard-before` | **修前** | ✅ EXIT=0，T0 50 / T1 18 / T2 13 全绿 |
| 2 | `/tmp/gin-guard-after` | 修复后 | ❌ `CONF-001 targets.crm-cap`：`vue-cap.typecheck_and_build` |
| 3 | `/tmp/gin-guard-after` | 修复后（重跑） | ❌ `CONF-001 targets.crm`：`vue-tdesign.typecheck_and_build` |
| 4 | `/tmp/gin-guard-before` | **修前**（重跑） | ❌ `CONF-001 targets.crm`：`vue-tdesign.typecheck_and_build` |

初次看到「修后红、修前绿」时，**不能**直接归因于本改动——那只是**时序相关**
（run1 在 run2 之前跑）。做了两件事才敢下结论：

1. **同一份修复后代码跑两次，失败在不同条目上**（`crm-cap` → `crm`）⇒ 失败点不固定。
2. **对照组：把未修改的修前副本再跑一次，同样失败，且报同一个错**：

   ```
   Could not resolve "./index.css" from "node_modules/tdesign-vue-next/es/badge/style/css.mjs"
   ```

⇒ **修前代码在当前时点也会以完全相同的方式失败**，故这是环境问题（npm 依赖树/
`tdesign-*` 包解析，典型表现是并发极重时 npm 安装不完整或缓存被扰），
**不是本批引入的回归**。四次运行里唯一稳定的变量是「跑得越晚越容易失败」。

同时注意：失败条目全部是**前端 Vue 目标**（`vue-tdesign` / `vue-cap` 的 `npm run build`），
本批只改 gin 的 **Go 后端**模板 `handler.go.jet`，二者无交集；
且报错发生在 `node_modules/tdesign-*` 的模块解析上，产物模板根本没参与。

**登记为环境阻塞**：`targets.x6` 的 T1 前端段在本机当前状态下不稳定，
本批**未能**在 `targets.x6` 上取得「修后全绿」的干净对照。
本批的核心验收证据不依赖它——`actions.x6` 前后两次运行**均干净退出 0**，
且修后那次拿到完整的 79/3/13 与零 skipped。

### 8.2 其他

- **容器**：本批**全程未使用任何容器镜像**，故白名单约束未被触发。gin 产物是 Go 源码，
  本批只做「渲染产物 + 扫产物文本」，**未起 gin 服务**，故 §7.1 的 `runtime.reset`
  问题不影响本批任何一步。
- **`sed -i` 失败**：`/tmp` 副本上用 `sed -i.bak` 改 `Kind` 时 broker 超时中断，
  副本未建成。改用 Edit 工具后成功。**与任务书登记的「`sed -i` 间歇失败」一致。**
- **`cp -R` / `ls` 连续 SIGTERM(137)**：本机并发极重时，多条 shell 命令
  （`cp -R` 20M 目录、`ls -d`）被 SIGTERM 杀掉，**同一失败两次无进展即停**，
  改走复用既有副本（`/tmp/gin-guard-trash`）的路径，未硬跑。
- **共享 worktree 的取证纪律**：本批所有「修前」证据均取自 `git archive HEAD` 的隔离副本，
  **未在共享 worktree 上取证**。当时 worktree 内有其他 agent 的在途改动
  （`internal/analytics/compile.go`、`internal/conformance/runner.go`、
  `internal/diagnostic/codes.go` 等），若直接在 worktree 上编译会看到他人的中间态、
  并把假故障写进报告。
- **未重建就复用二进制**：修后验证刻意复用**同一个** `/tmp/gin-guard-before-scc`
  （两侧唯一差异是模板文本，模板是运行时读取的数据而非编译进二进制的代码），
  这样前后数字对照的**唯一自变量就是那一行**，不存在「别人改完 `internal/render/v2`
  不重建」的假故障面。

## 9. 改动清单

```
templates/gin.v2/overlays/handler.go.jet | 2 +-   (1 insertion, 1 deletion)
```

- 未新增任何文件（报告本身除外）。
- 未触碰 `internal/**`、`conformance/extensions/actions.x6/**`、`docs/**`、
  `templates/` 下其他 target。
- 提交只 `git add` 该单一路径，**未用 `git add -A`**（worktree 内有他人未提交改动）。
- 无 `.go` 文件被改动，故 `gofmt` 无对象。