# 对「完成质量评审」的独立核实（含 2026-10-17 现场复跑）

- **核实对象**：[`review-plan-completion-quality-2026-10-17.md`](review-plan-completion-quality-2026-10-17.md)（未提交的新文件，217 行，下文简称**评审**）
- **核实锚点**：开始于 `64ee4b6`，**结束时 HEAD 已被兄弟会话推进到 `7ee9ce3`（2026-10-17 19:18）**。本文每条断言都标 `文件:行号@<sha>`，并区分「@HEAD 命中」与「@工作区命中」；两个 sha 的结论不同处已显式写出。
- **方法**：只用命令取数（`go build` / `go test` / `scc conformance` 逐扩展 / `git show <sha>:<file> | grep -n`），不使用工作区 grep 去断言 HEAD 事实。
- **本文不改评审原文**（owner 口径：原文不动，另立核实文件），也不改代码。唯一的文件改动是 README 里被抄错的锚点，见 §F-2。

---

## 0. 结论

1. **评审主体成立，可当依据用**。§1 的 10 行自测里 9 行逐字复现；§3.1 的 README 自相矛盾在 HEAD 为真；§3.2 的四问未闭合链条成立；§3.3 的六个行号在 `64ee4b6` 全部命中；§3.6 的「help 列 3 个 / 闭集 9 个」数字精确；§4 的 7 条正面证据 **7/7 成立，是全文最扎实的一节**。
2. **8 处需标注更正**（§B）。其中两处会影响外部顾问的判断：① 「最后绿锚 `7a9b00a`、距 HEAD 142 提交」**过期**，真正的最后有档全绿是 2026-10-15 的 `c8d82e9`（距 HEAD 35 提交），**风险被夸大约 4 倍**；② 「137 = 容器内存限制」是**因果断言而非测量**，本次可复现反证。
3. **评审漏了 6 项**（§C），最重一项发生在核实期间：`7ee9ce3` 当场修掉 3 条阻塞里的 2 条，**没有任何文档痕迹**，并且**当场把 `targets.x6` 打红**（真实 404，非环境问题）。⇒ 评审 §3.4 的担心是对的，但它给的成因是错的：**今天不是「无法复现」，是「复现了、而且红」**。

---

## A. 独立复现成立的部分

| # | 评审条目 | 我实跑的命令 | 结果 |
|---|---|---|---|
| 1 | §1 #1/#2 编译 + 全量测试 | `go build -o /tmp/scc-audit2 ./cmd/scc`；`go test -count=1 ./...` | exit 0，**零 FAIL**。评审记「22 包 ok」测于 `64ee4b6`；同一命令在 `7ee9ce3` 为 **23 包 ok**（`/tmp/verify-gotest.log`）⇒ 计数随版本移动，不是评审的错，但**引用它必须写锚点** |
| 2 | §1 #3 聚合 T0 50 / 0 skipped | `/tmp/scc-audit2 conformance` | 一致 |
| 3 | §1 #4 逐扩展计数 | `scc conformance --extension <id>` 单跑 ×7 | presentation **67** · wire **55** · service **67** · reporting **79** · analytics **135** · interact **62** ·（另测 layout **71**）**全部逐字命中，均 0 skipped** |
| 4 | §1 #5 值闸门真执行 | `go test -run TestValueGate -v ./internal/conformance/` | 4 个测试**全部 PASS 非 SKIP**（`value_gate_test.go:495/553/594/659@64ee4b6`） |
| 5 | §1 #6 v1 已删 | `scc compile --pipeline v1` | 拒绝信息逐字一致 |
| 6 | §1 #7 无 `storage.i18n` | `git grep -n 'i18n' HEAD -- templates` | 5 个 `target.yaml` 均无 `i18n:`；`paths.i18n_catalog` 在 laravel-cap:229 / vue-cap:97；vue/vue-cap **连 `storage:` 段都没有** ⇒ 评审结论成立且比它写的更强 |
| 7 | §1 #8 `InteractionRule` | `git grep -n InteractionRule HEAD -- '*.go'` | Go 源码 **0 命中** |
| 8 | §1 #9 最新两批落地 | `codes.go:551` + `i18n_target.go:46 HasSlot`；`codes.go:293` + `interact.go:452/455` | `I18N-013` / `PRES-073` 注册 + 抛出 + 消费点齐备 |
| 9 | §3.1 记账自相矛盾 | `git show HEAD:docs/planning/integrate-sc-mini/README.md` | **矛盾在 HEAD 为真**：`:4`「22 个正式任务全部交付（部分交付 0、尚未交付 0）」同文 `:153`「部分交付 \| 0」、`:135`「🔴 相 3 仅编译器侧完成」、`:127`「T12a 四套完整验收未做」 |
| 10 | §3.2 四问未在代码闭合 | 逐点 `git show HEAD:` 复核 | `types.go:22-23`；`context_frontend.go:571-576`（改读 `Mode`）；`:671-714`（`formSource`/`formSeen` 每实体单组件）；`templates/vue{,-cap}/overlays/scc_routes.ts.jet:13-17` 逐字相同；`capir.PageCap{` 生产字面量仅 `crud.go:104/120/131` + `search.go:175` ⇒ **「PS 不能声明页面」仍为真** |
| 11 | §3.3 三条阻塞的行号 | `git show 64ee4b6:` ×6 | 在 `64ee4b6` **全部命中**（`crud.go:156`、`search.go:164`、`wire.go:669/786` TrimPrefix 与 `:693/727` 硬编码、`crud.go:136`、`attachment.go:109/116`）；**其中 2/3 已被 `7ee9ce3` 推翻，见 §C-1** |
| 12 | §3.6 CLI 漂移 | `git show 64ee4b6:cmd/scc/main.go \| sed -n '248p'` vs `runner.go:104` | HEAD 上 help 列 **3** 个 id、闭集 **9** 个，数字精确（`7ee9ce3` 已修 help 侧，见 §C-4） |
| 13 | §3.7 文档熵 | `du -sk`、`ls`、`grep -c` | 目录 6.0 MB、reports 4.5 MB/237 份、R20-R47 418 KB/4480 行、第七次拆分（`PROGRESS.md:7@HEAD`）、§90–§98 编号漂移自述（`PROGRESS.md:22`）、§2.3 过期前提派发令（`PROGRESS.md:47`）成立 |
| 14 | §4 全部 7 条正面证据 | 逐条 | `value_gate_test.go:195-198`（缺 sqlite3 写成**可见 SKIP**）；`conformance/targets.yaml:71/76` crm-gin `scenarios: false` + 注释逐字；`DECISION-JOURNAL.md` `^### D-` **44** 条；`TestRenderRealTemplate*` 恰好 **9** 个且穿真实 `templates/`。**7/7 成立** |

---

## B. 评审内需标注更正的 8 处

### B-1 🔴 `targets.x6` 的「最后绿锚」过期，衰减被夸大约 4 倍
评审 `:134-135` 与 `:201` 用 `7a9b00a`（2026-10-13）／「距 HEAD **142** 个提交」，出处是 `PROGRESS-ARCHIVE-R48-R60.md:485` 与 `DECISION-JOURNAL.md:188`。真正的**最后一次有档全绿**是 [`T2-targets-x6-acceptance-evidence.md`](T2-targets-x6-acceptance-evidence.md)：`:3` 日期 **2026-10-15**，`:42-49` **EXIT=0，T0 50 / T1 20 / T2 15 / 0 skipped**，随 `c8d82e9` 入库。实测 `git log --oneline c8d82e9..HEAD \| wc -l` = **35**（`7a9b00a` 到 HEAD 已是 143）。
**保留的合理部分**：那次跑的是**脏工作区重建的二进制**（该报告 `:6` 自述），**没有干净提交锚**；且 crm-gin T2 记录数为 0（`:85`），两次都一样。⇒ 正确表述是「**最后一次有档全绿无干净提交锚；最后一次以干净提交为锚的全绿是 `7a9b00a`**」，两个事实并列，不能只留一个提交号。

### B-2 🔴 §1 #10 / §3.4 的因果句证据不足，且有反证
评审 `:138` 写「兄弟会话正在给 `targetlayer.go` 加『137 = OOM』的诊断 —— **说明该验收当前受容器内存限制**」；`:215` 又把两个 137 记为「本文不作结论」。因果句把不可复现当环境成因下了结论。反证（本机，`7ee9ce3`）：
- `layout.x6` **不起任何容器**，本次 **71 项秒级全绿、0 skipped**；
- `actions.x6` 本次 **T0 83 / T1 3 / T2 13，0 skipped，exit 0**，其中 T2 就是真实容器的行为场景。
⇒ 至少对 layout 那一次，「容器内存限制」不成立。按本项目纪律（`PROGRESS.md` §5 / 长期记忆 §2.2），**不可复现的失败应记为环境问题、不派修复批**，也不应在正文写成事实句。

### B-3 🟡 §4.1 与 §0 评分行的「SQL 语义突变（`<=`→`<`）」在代码里不存在
实际突变是 `MIN(visited_on)`→`MAX(visited_on)`（`value_gate_test.go:613`）、`INNER JOIN`→`LEFT JOIN`（`:626`）、`AVG`→`SUM`（`:717`）@`64ee4b6`；全仓 `value_gate_test.go` 无 `<=`→`<` 的突变。该例来自本项目纪律条款（长期记忆 §2.15），被当代码事实转述，并进入了「验证纪律 A-」的判据。另：`/usr/bin/sqlite3` 并非硬编码，代码是 `exec.LookPath("sqlite3")`（`:193`）。
**结论不变**：值闸门确实是真执行 + 自带突变自证，只是**举错了例子**。

### B-4 🟡 §3.2 / 对账表 #9 的「全仓零命中」应收窄为「Go 源码零命中」
`Contains(..."/create")` 在 `64ee4b6` 全仓仍有 **21** 处命中、工作区 **25** 处，**全部落在 `.md`**（含 `OPEN-QUESTIONS.md` 自身与评审原文）。Go/yaml/jet 为 0。口径过宽正是本项目 §2.11（结论强度不超证据强度）与 §2.14 禁止的否定式断言。

### B-5 🟡 §3.1 表格里 T12a 那行的出处标注不精确（**不是错**）
评审写「任务书原文验收：四套 target 必需 T1/T2 … skipped 为零」。核对：`tasks/T12a-conformance-target-layers.md:65` 确有「**四套 target 必需检查实际执行且 skipped 为零才可切换**」，但它在「以父项目行为为准的必需覆盖」节，**不在「验收」节（`:72-80`）**；「T1/T2」字样逐字出自 `README.md:110` 与 `reports/S3d-decision-1-acceptance-gate.md:181/:222`。⇒ 实质可追溯，**只需把出处写成 `:65` + 节名**。S6b（`tasks/S6b-i18n.md:76-79`）与 S7b（`tasks/S7b-analytics-laravel-runtime.md:71`）两处引用准确。

### B-6 🟡 §3.5 的「入账率无法保证」是断言而非测量，而它的建议正是「去测量」
5 分钟可量出（命令见 §G）：`reports/` 现有 **237** 份 `.md`@工作区（**236**@HEAD）⇒ 评审 `:3` 的「写作时 237、含本报告后 238」各偏 1；含 `^#+ .*发现` 标题的 **93** 份／**118** 处；用精确模板「发现（任务外）」的仅 **6** 份／7 处；`gap.md`@HEAD **13** 条 `## GAP-`、**9** 条 open ⇒ 评审的「9 条 open」成立。

### B-7 ⚪ 三处小口径
- archives 合计实测 **854,140 B（834 KiB，7 份）**；评审 `:172` 的「4.4 MB / 237 份」中 reports 体积实测 4,572 KiB（≈4.4 MiB）成立，但**份数需标锚点**（HEAD 236）。
- 评审 `:172` 把「已腐化过两次」挂在「§0/§2/§3 唯一可信入口」上；`PROGRESS.md:84` 的原文说的是**待派发表**。
- 评审 `:22` 写「8 个扩展」，与它自己 `:64`/§3.6 的 9 个闭集不一致；§4.6 的「39 处重开条件」是原字样计数，其中 2 处非决策正文（`:24` 用法指针、`:81` §1.5 汇总标题），**决策体内为 35**。

### B-8 ⚪ 评审自称的更正链无法复核
评审 `:4` 写「见同目录实施计划『核实完成质量评审』」——该文件**在仓库里不存在**（全仓检索只命中评审自身，`~/.qoder/plans/` 为空）。外部顾问按图索骥会落空。本文即为该缺口的替代承载：**核实类文档的每条更正必须能被命令复跑，不能只指向另一份不可寻址的计划**。

---

## C. 评审未看到的 6 项

### C-1 🔴 `7ee9ce3` 当场修掉 2/3 阻塞、**零文档痕迹**、并**当场把 `targets.x6` 打红**

**代码事实@`7ee9ce3`**（评审的 3 条阻塞只剩 1 条）：
- `internal/pattern/crud.go:156`、`search.go:164` 已是 `Base: "/" + path`（不再拼 `/api`）；
- `internal/projection/wire/wire.go` 的 `/api` **仅存于注释**（`:687`、`:776`），构造路径不再带前缀；
- 前缀改由 target 声明：`templates/gin/target.yaml:223`、`laravel:268`、`laravel-cap:204`、`vue:76`、`vue-cap:87` 全部 `api_prefix: /api`；消费点 `internal/render/v2/target.go:100`（`Transport TransportDesc`）与 `TransportURL()` `:296-306`，前端在 `context_frontend.go:609/616/787/1102/1177` 应用，后端经 `context.go:328 TransportView{APIMount}`（gin 侧 `templates/gin/overlays/mount.go.jet:7` + `routes.go.jet:20`；laravel 侧 `templates/laravel/skeleton/routes/api.php:5` 挂载 `scc_api.php`，走框架默认 `/api` 前缀）。
- **B-P-02（`:id` 形态）仍在**：`crud.go:136`、`attachment.go:109/116`@`7ee9ce3`。
- golden 佐证：`internal/compile/testdata/v2ir/blocks-showcase/data.projection.yaml:161` 由 `path: /api/block_tenants`@`64ee4b6` 变为 `path: /block_tenants`@`7ee9ce3`。

**它同时打红了最强验收**（评审 §3.4 的正确成因）：
```
$ /tmp/scc-audit3 conformance --extension targets.x6 --level 1   # 二进制 build 自 @7ee9ce3
REAL_EXIT=1
conformance failed: CONF-001 targets.crm: t2.behavior.crm.derived.customer:
  scenario "derived.customer": request POST http://127.0.0.1:53214/customers (role "") returned 404, want 201
```
同一条检查在 2026-10-15 是绿的（`T2-targets-x6-acceptance-evidence.md:72 ✓ t2.behavior.crm.derived.customer`）。**机制可归因**：派生场景的请求路径取自 wire 契约（`internal/conformance/derived.go:111-118 listSourcePath` → `source.Path`），而 `git grep -n 'api_prefix\|TransportURL\|transport' HEAD -- internal/conformance` **零命中** ⇒ 前缀从 CapIR/wire 搬走了，**T2 客户端这一侧没人接**。产物仍在 `/api/customers` 服务，客户端去要 `/customers`，于是 404。**这是产物/测试契约的真实回归，不是内存、不是容器。**
⇒ 评审 `:140` 的担心（「完成今天不可被独立复核」）**升级为**：复核做得到，结果是红。

**治理面**：`git show --stat 7ee9ce3 | grep -c 'docs/'` = **0**；`DECISION-JOURNAL.md` 仍止于 **D-46**（`:1321`）；`PROGRESS.md:5` 仍写「当前无代码可派。**T2 不排期**」；而 **D-39 可证伪判据第 4 条逐字**「若开始修 T2 审计 24 条 ⇒ 违反第 3 条」（`DECISION-JOURNAL.md:1190`）。两种读法：owner 口头授权未记账（仍违反本项目「决策台账是权威」的自定纪律），或确实违反冻结。**须 owner 裁：补 D-47 记解冻，或回退该批。本文只登记，不替 owner 判。**

### C-2 🟠 已提交的 137 诊断会把下一次排查带错方向
`targetlayer.go:347-363@7ee9ce3`（位于 `runVerifyCheckInImage`，`:326`，即 **T1 `verify:` 轨**，不是 T2 运行时轨）断言「container killed by SIGKILL (exit status 137) — **almost certainly the OOM killer**」。但 `isSIGKILL()`（`:449-462`）读的是**它自己 spawn 的 `docker` CLI 子进程**的 `WaitStatus.Signal()`，不是容器状态；宿主机把客户端进程杀掉（本机 `PhysMem: 62G used / 1441M unused` 时完全可能）同样命中这条分支并被宣判为容器 OOM。权威信号是 `docker inspect --format '{{.State.OOMKilled}}'`，而这里的 `docker run --rm`（`:338`）会让容器**退出即消失**、读取前先没了。另外该消息把**本机事实**（OrbStack VM ~15.66GiB）硬编进产品报错。
**改法**：三分支（容器退出 137 / 客户端被杀、容器命运未知 / 未知）+ 一条去歧义命令；⛔ 保留「almost certainly」。

### C-3 🟠 T2 容器存在回收缺口
`targetruntime.go:170` 用 `docker run -d --rm --name scc-behavior-<pid>`（`:172`）起服务，清理只在 `stop()` 对自己创建的那个名字 `docker rm -f`（`:259`）。进程被 SIGKILL 时 `stop()` 不执行，而 `--rm` 只在容器**退出**时生效 ⇒ 孤儿以 running 永久留存并占住端口。实测本机现有 `scc-behavior-27505` **Up 38 小时**（复核：`docker ps -a --filter name=scc-behavior`；始于约 10-16T13:22Z，`OOMKilled=false`，61.61 MiB，仍占 `127.0.0.1:54807`）。
**我没有证据说它是 137 的成因**（它只用 61 MiB）；成立的是「**被杀一次就污染下一次运行**」。

### C-4 🟠 扩展 id 锁步只做了一半
`internal/conformance/extensions.go` + `extensions_test.go` 已随 `7ee9ce3` 入库：`ExtensionIDs` 同时喂 help（`cmd/scc/main.go:248` ← `:268 strings.Join(...)`）与入参校验（`runner.go:104-110 KnownExtension`），测试断言 `len == 9`。**但派发仍是 9 处手写 `if requestedExtensions["<id>"]`**（`runner.go:220/225/230/235/240/248/253/258/287@7ee9ce3`）。⇒ 加第 10 个 id 并同步把测试里的 9 改成 10：**CLI 宣传它、接受它，`Run()` 对它什么都不做 = 静默空绿**。评审 `:201` 给的验收判据「故意删一个 id → 测试变红」恰好只覆盖了弱的一半（删会变红，**加不会**）。

### C-5 🟡 `regress.sh` 是第三份 id 清单，且标签与行为不符
`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`（**已入库**）`:34` 与 `:331` 的 usage、`:269` 的 label 都把不带参数的运行写成 **"(all extensions)"**，而 `:267` 只对非空参数追加 `--extension` ⇒ 裸跑追加 **0** 个扩展，实际只有 T0 50。与评审 §3.6 同族（「help 说 A、代码是 B」），且项目记忆里已记过仍未修。

### C-6 🟡 `--level 1` 管不住 targets 轨（我自己在 C-1 里就踩了）
`runner.go:83` 声明 Level 为累积 1..N，`:215` 用 `opts.Level >= 2` 门住 `runLevel2`；但 `runTargetsLayer` 从不调用 `opts.Level`（`git grep -n 'Level' HEAD -- internal/conformance/targetlayer.go` **零命中**），派发点 `runner.go:240` 无条件执行 ⇒ **`--level 1` 照样起 T2 容器**。我原本以为在跑「只 T1」的快批，实际跑的是全量容器轨。⇒ 与 §3.6/C-5 同类：**flag 名字与它的过滤范围不一致**，评审没抓到这条。

---

## D. 对评审方法论的 4 条改进（判据化）

| # | 判据 | 本批证据 |
|---|---|---|
| D-1 | 每条 `文件:行号` 必须标 `@<sha>`，并分 HEAD / 工作区两列 | B-1、B-2、C-1 三个硬错同源：在途工作区与 HEAD 混读。`PROGRESS.md` §5 与长期记忆 §2.12 早有「验行号同时验版本」，评审在 §6 承认了却没用 |
| D-2 | 「最后一次 X 全绿」须**按日期反查 `reports/` 全部同类实跑批**，不是读 PROGRESS + 归档两处 | B-1 就是这么漏的（`T2-targets-x6-acceptance-evidence.md` 从未被引用） |
| D-3 | 因果句（「说明…受容器内存限制」「almost certainly OOM」）必须进它自己 §6 的证据分级；不可复现的失败按纪律记环境问题，**不派修复批也不下成因结论** | B-2；C-2 是同一毛病的代码版 |
| D-4 | 结论要带**失效条款**：任何写进 README 的锚点须附一条复核命令，而不是只附提交号 | 评审被在途整改当输入消费后，其过期锚点已进入权威文档 5 处（§F-2）；而 `7a9b00a..HEAD` 的数字在核实期间自己从 142 漂到 143 |

---

## E. 项目侧改进建议（下轮派发，各带判据）

| # | 建议 | 判据 |
|---|---|---|
| E-1 | 停止条件加一条：**改动落在冻结清单内的代码 ⇒ 同批必须提交 DECISION-JOURNAL 条目或交付报告** | 对 `7ee9ce3` 这类提交跑 `git show --stat <sha> \| grep -c 'docs/'`，> 0。这条同时补上评审 §3.5 的缺口——它只治「发现不入台账」，没治「**交付不入台账**」 |
| E-2 | **先修 C-1 的 404**（T2 客户端读 `transport.api_prefix`，或由 target runtime 提供 base path），再谈任何「今日证据」批 | `scc conformance --extension targets.x6` exit 0；且有一条负例：删掉前缀拼接 ⇒ `derived.customer` 变红 |
| E-3 | `targetlayer.go` 137 诊断改三分支 + 孤儿回收（`docker ps -a --filter name=scc-behavior-` 按 PID 存活判定回收，⛔ 不无差别 `prune`） | stub `alive` 函数做表驱动测试，删掉存活判定即变红 |
| E-4 | 扩展 id 派发改单点注册表（`[]extensionRunner` ⇒ `ExtensionIDs` 由其键导出） | 从表里删掉 `layout.x6` 一条 ⇒ 测试变红（现修法不能变红，见 C-4） |
| E-5 | `regress.sh` 要么传满 9 个 id，要么把标签改回 "(core only)" | 裸跑的 label 与其 `--extension` 追加数一致 |
| E-6 | 评审 P2「今日证据重跑」仍需做，但**前置条件已变**：不是清内存/预打 vendor，而是先落定 C-1 的冻结裁定并修 E-2，否则重跑结果一出来就又被新提交作废 | — |

---

## F. 待裁 / 待派清单

**F-1 待 owner 裁**
1. 🔴 C-1：`7ee9ce3` 补 D-47 记解冻，还是回退该批？（`DECISION-JOURNAL.md:1190` 与 `PROGRESS.md:5` 现与其落码冲突）
2. 🟠 孤儿容器 `scc-behavior-27505`（Up 38h，占 `127.0.0.1:54807`）是否清理——它是别人那次被杀运行的残留，删除前先 `docker inspect` 留证据。
3. 🟡 §E 的 E-2/E-3/E-4/E-5 是否排进下一轮。

**F-2 本轮已落地的唯一文件改动**（owner 口径：只改错处，不整理结构）
README 工作区版把评审的**过期锚点 `7a9b00a`** 抄进了 5 处（`:4`、`:127`、`:140`、`:156`、`:171`）。已全部改为三条并列事实：① 最后一次有档全绿 = 2026-10-15 实跑报告（`c8d82e9` 入库，脏树重建二进制，**无干净提交锚**）；② 最后一次以干净提交为锚的全绿 = `7a9b00a`；③ **`7ee9ce3`（2026-10-17）复跑 `targets.x6` 为红**（本文 §C-1）。同时删去已被本次实测推翻的「HEAD 无 2026-10-17 复验」，并把 `:156` 的「距 HEAD 142 commits」换成复核命令指引（该数字随 HEAD 移动，本次核实期间自己从 142 漂到 143）。
**未改**：`README:4` 末句「T2 通用性审计 24 条仍不排期（D-39）」与 `PROGRESS.md:5`「T2 不排期」——它们与 `7ee9ce3` 的冲突属 F-1 第 1 项，不在「改错处」范围；评审原文；三态表（已正确）。

---

## G. 复跑命令与本文的证据强度自评

```bash
git log -1 --format=%h                                   # 锚点提交（本文写作时 7ee9ce3）
go build -o /tmp/scc-v ./cmd/scc && go test -count=1 ./... | tail -3
/tmp/scc-v conformance --extension actions.x6 > /tmp/a.log 2>&1; echo $?   # 容器轨今日可跑：T2 13/0
/tmp/scc-v conformance --extension layout.x6  > /tmp/l.log 2>&1; echo $?   # 无容器也绿：71/0
/tmp/scc-v conformance --extension targets.x6 --level 1 > /tmp/t.log 2>&1; echo $?   # 期望：非 0，见 C-1
git show --stat 7ee9ce3 | grep -c 'docs/'                # 0 ⇒ C-1 无文档痕迹
git show HEAD:internal/pattern/crud.go | grep -n 'Base:' # "/"+path ⇒ B-P-01 已解
git show HEAD:internal/pattern/crud.go | grep -n ':id'   # :136 ⇒ B-P-02 仍在
git grep -n 'api_prefix\|TransportURL\|transport' HEAD -- internal/conformance   # 零命中 ⇒ 404 机制
git log --oneline 7a9b00a..HEAD | wc -l; git log --oneline c8d82e9..HEAD | wc -l # 数字会漂，用这条复核
cd docs/planning/integrate-sc-mini/reports
ls *.md | wc -l; grep -lE '^#+ .*发现' *.md | wc -l; grep -l '发现（任务外）' *.md | wc -l
```

**证据强度**
- ✅ **实测命令为证**：§A 全部、B-1…B-7、C-1 的 404 与代码事实、C-2…C-6、§G 的每条计数。
- ⚠️ **静态阅读为证**（只支持「倾向」）：C-1 的 404 **机制归因**（wire 路径去前缀 × conformance 无前缀拼接）。现象与代码一致，但我未跑「补上前缀即变绿」的正向验证——归 E-2 的判据。
- ⛔ **无证据、本文不下结论**：`targets.x6` **四目标全量** T1/T2、原 PHP acceptance 全量、npm build、laravel-cap 运行时。我这次只跑到 `targets.crm` 第一条派生场景就红并 exit，其余目标**未执行**；「未执行数」必须与任何计数同时引用。
- 🔎 **版本警示**：本文所有 HEAD 类断言锚在 `7ee9ce3`。本 worktree 有兄弟会话并发写入，**下一条提交就可能让 §B-1 的提交距离、甚至 §C-1 的红/绿状态失效**——请按 §G 复核，不要按本文数字下结论。
