# P：生产审计整改

- **依据**：[reports/production-design-audit-2026-10-17.md](../reports/production-design-audit-2026-10-17.md)
- **现在只派波次 1**。波次 2 的 prompt 写在文末，等三份报告落盘后再派。
- **并行上限**：同一 worktree 同时 3 个代码 agent。本波正好 3 个，文件域不相交。

## 给 workbuddy 的派发 prompt

```text
你是 lead。不要自己改编译器，不要自己跑实现。读完下面两份再派发：

1. /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/reports/production-design-audit-2026-10-17.md
2. /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/tasks/P-production-audit-remediation.md

现在只派波次 1 的三个 subagent（P1-naming、P1-prefix、P1-pagination）。
把该节的 prompt 原文整段交给对应 agent。不要合并任务，不要加第四个代码 agent，不要派波次 2。

纪律：
- 工作区是脏的。agent 只改自己允许路径里属于本任务的差异。禁止 git checkout / git restore 别人的改动。禁止 git add -A。禁止 commit。
- 同一 worktree 同时不超过 3 个代码 agent。
- 回归只用 .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh 的 build 与定向 test。禁止 go test ./... 全量日志贴回。禁止跑 targets.x6。禁止 docker pull/build。仓库根 ./scc 是陈旧二进制，不要用。
- 行号先复核。审计里的行号可能已漂移，以符号名为准。
- agent 报告写到 docs/planning/integrate-sc-mini/reports/<任务ID>.md。你只确认三份报告都落盘、允许路径之外没有新改动。不要代为扩大范围。
- 任一 agent 触发停止条件：收下报告，不要就地重派去「绕过」。
```

---

## 波次 1

三个任务都是收敛已经有活缺省的第二份真值。默认行为保持不变：复数规则与现在相同，对外前缀仍是 `/api`，页大小缺省仍是 20/100。

### P1-naming

```text
你在 /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 执行 P1-naming。
先读 docs/planning/integrate-sc-mini/reports/production-design-audit-2026-10-17.md 第 4 节「复数」，以及 docs/planning/integrate-sc-mini/PROGRESS.md §4。

目标：internal/pattern 不再保留第二份蛇形/复数规则。调用 internal/naming 的 ToSnake、Pluralize、ResourcePath。

允许修改：
- internal/pattern/naming.go（删掉副本；routeParam 若仍需要，只做 naming.ToSnake 的一行转发，或让调用点直接调用 naming.ToSnake）
- internal/pattern/crud.go、search.go、attachment.go、webhook.go 里对 toSnake / resourcePath / routeParam 的调用
- internal/pattern 下为这件事新增或修改的测试

禁止修改：页面如何生成、路由字符串、Base 的拼法、templates/、internal/render/、internal/projection/、internal/conformance/、golden。禁止顺手改分页或 /api。

做法：
1. 先对照 internal/naming/naming.go 与 internal/pattern/naming.go。若分支不一致，停下并在报告里写下差异，不要选边。
2. 调用点改到 naming 包。pattern 不得再有自己的 pluralize / toSnake 实现。
3. 加测试：Company、Address、Box、Series 的 ResourcePath 与 TableName 规则一致（ResourcePath 就是 Pluralize(ToSnake)）。
4. 用 regress.sh build，再 regress.sh test internal/pattern internal/naming。只读一行摘要。

验收：
- rg 在 internal/pattern 找不到 func toSnake、func pluralize、func resourcePath。
- 既有 golden 与产物路径不变。若任一 golden 或 API path 发生变化，回退并停止。那说明两份规则并不等价。

停止条件：同一测试失败两次仍无新证据；必须改允许路径以外的文件才能通过；发现规则不一致。
不要 commit。报告写到 docs/planning/integrate-sc-mini/reports/P1-naming.md：改了哪些文件、测试摘要、是否有 golden 差异、发现。
SIGTERM 137 是环境问题，不要反复重试同一条 shell。
```

### P1-prefix

```text
你在 /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 执行 P1-prefix。
先读审计报告第 4 节「挂载前缀」，以及 internal/render/v2/target.go 的 TransportURL、templates/gin/overlays/mount.go.jet。

目标：对外 URL 的前缀只有 target.yaml 的 transport.api_prefix。Laravel 挂载和 T2 派生请求都读它。Gin 与 Vue 已经读了，不要再改它们。五份 target.yaml 的 api_prefix 保持 /api，现有 URL 不得搬家。

允许修改：
- templates/laravel/skeleton/bootstrap/app.php
- templates/laravel-cap/skeleton/bootstrap/app.php
- 为注入前缀所必需的一个已有生成通道（优先复用 AppContext.Transport.APIMount；Gin 用 mount.go.jet 把同一字段写成常量）
- internal/conformance/derived.go 及其直接测试
- 若 conformance 不能引用 render 包，只允许把「前缀 + 资源路径」的拼接抽到一个不引用 render、也不引用 conformance 的叶子函数，并让 TransportURL 与 derived 都调用它

禁止修改：internal/pattern/、vue 模板、gin 模板、分页、页面路由、analysis。禁止在 bootstrap 或 derived 里再写死一份默认 "/api"。禁止复制 TransportURL 的拼接逻辑到第二处。

做法：
1. 先找 Laravel 骨架里已经从词汇生成的 PHP（例如 config/scc_i18n.php 的生成方式）。能复用生成通道就不要新开一种。
2. Laravel 11 的 withRouting 是否接受 apiPrefix，以本骨架锁定的框架签名为准，不要凭记忆。签名对不上就停下。
3. 生成物里的前缀字符串只能来自 APIMount / api_prefix。bootstrap 只读这个生成值。
4. derived 场景的 HTTP 路径必须是同一拼接的结果。wire 里的 /customers 仍然是资源路径；加上前缀之后才是请求路径。
5. 测试两头：api_prefix 为 /api 时，派生请求仍是 /api/customers（与今天服务端挂载一致）；把夹具前缀改成 /v1 时，PHP 挂载与派生请求一起变成 /v1，而不是一个变一个不变。改完夹具要改回去，不要把仓库默认前缀改成 /v1。
6. regress.sh build，再 regress.sh test 你改过的包。不要跑 targets.x6。

验收：
- templates/laravel/skeleton/bootstrap/app.php 与 laravel-cap 副本不再依赖框架默认的 api 前缀作为第二份真值。
- internal/conformance 里不再把未加前缀的 wire path 直接当作 HTTP path。
- 默认 /api 的既有请求路径不变。

停止条件：只能靠复制一份拼接函数才能完成；laravel 与 laravel-cap 的 bootstrap 结构不同且无法用同一注入点；测试要求改 golden 才能变绿且你无法逐条归因。
不要 commit。报告写到 docs/planning/integrate-sc-mini/reports/P1-prefix.md。
SIGTERM 137 是环境问题，不要反复重试。
```

### P1-pagination

```text
你在 /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 执行 P1-pagination。
先读审计报告第 4 节「分页」，internal/projection/requests.go 的 DeriveRequests，internal/render/v2/context_frontend.go 里给 ctx.Pager 赋值的那段，以及后端如何读取 ep.Pagination（internal/render/v2/context.go 附近）。

目标：页大小只有一份。业务在 CapIR 里声明了 DefaultPageSize / MaxPageSize 时，后端和前端都用这组数。没声明时保持今天的活缺省 20/100。查询参数名（page、per_page）仍只来自 target 词汇。

允许修改：
- internal/render/v2/context_frontend.go 里构造 PagerView 的那一段，以及为了把「已投影的 caps」传进这段所必需的函数参数
- internal/render/v2 下对应测试
- patterns/registry/crud.yaml 与 patterns/registry/search.yaml 里互相矛盾的页大小数字和指向对方的句子

禁止修改：路由枚举、formSeen、scc_routes.ts.jet、internal/pattern/naming.go、Laravel bootstrap、derived.go、target.yaml 里的 20/100、lower.go 的 pagination:host_caps pending。禁止把运行时上限从 100 改成 500。禁止新写一套 20/100 常量。

做法：
1. 先确认前端渲染函数看不看得到端点或 L3 投影上的 DefaultSize/MaxSize。看不到就从已经投影的那一份传进来，不要在前端再 Derive 一次。
2. SizeKey / PageKey 继续用 target。DefaultSize / MaxSize 用投影值。投影缺省已经是 20/100，因此现有样例的前端产物应保持 20/100。
3. 单测：某实体 DefaultPageSize=50、MaxPageSize=80 时，前端 Pager 是 50/80，SizeKey 仍是 target 的 per_page；另一实体不声明时仍是 20/100。
4. registry：crud.yaml 那条没人执行的 max_page_size: 500，改成与活缺省一致的 100，或明确写成「本段 expansion 不执行，活缺省在 DeriveRequests」。search.yaml 不要同时写 500 和 100。不要实现那段 expansion。
5. 若默认路径的 golden 发生变化，先逐条归因。归因不了就回退停止。50/80 只存在于新单测，不要写进 conformance 样例。
6. regress.sh build，再 regress.sh test internal/render/v2 internal/projection。

验收：
- 声明 50/80 的单测失败于改动前、通过于改动后。
- 不声明时前后端仍是 20/100。
- registry 里不再同时出现 500 与 100 作为页上限。

停止条件：要让前端读到 caps 就必须改动禁止列表里的文件；默认样例 golden 大面积变化且不是页大小数字；你发现后端其实也没读投影（那与本次阅读不一致，停下报告，不要改后端缺省）。
不要 commit。报告写到 docs/planning/integrate-sc-mini/reports/P1-pagination.md。
工作区里 context_frontend.go 可能已有别人的未提交改动。只改 Pager 相关语句。若那段已被改成另一种语义，停下。
SIGTERM 137 是环境问题，不要反复重试。
```

---

## 波次 2（现在不要派）

等 `reports/P1-naming.md`、`reports/P1-prefix.md`、`reports/P1-pagination.md` 都落盘，且没有越域改动，再派。仍不超过 3 个，且不要与仍在改 `context_frontend.go` / `crud.go` 的代理重叠。

### P2-pages（一个 agent，独占 crud.go 与 context_frontend.go）

```text
你在 /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 执行 P2-pages。
先读审计报告第 1 节，以及 docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md 文首（四问在代码上仍开放）。方向已定，不要重开：PS 可以声明额外页面，但只能引用既有端点；pattern 仍补默认 list/create/edit；同一 path 声明两次必须报错，禁止后写覆盖。

允许修改：internal/prespec/、internal/pattern/crud.go 与 search.go 的页面发射、internal/render/v2/context_frontend.go 的路由与 form 组件去重、templates/vue/overlays/scc_routes.ts.jet、templates/vue-cap/overlays/scc_routes.ts.jet、list 里指向 create 的 router.push、对应测试与经逐条归因的 golden。

禁止：从 list 路径字符串拼接 /create 或 /:id/edit；用 formSeen[entity] 丢掉第二个 form；把框架词写进 BIR；改分页 caps 或 api_prefix。

先做探针再改代码：对 crm 样例，默认路由必须仍是现有的 list、create、edit 三条。只有额外 PS 页面才增加路由。探针显示默认 crm 路由会变，就停下。

组件按页面 path 一个 path 一个组件。Mode 仍是 create/edit 的唯一判定。

停止条件：必须改禁止路径；默认样例路由集合变化；同一 path 的冲突只能靠静默覆盖解决。
不要 commit。报告写到 docs/planning/integrate-sc-mini/reports/P2-pages.md。
```

### P2-declared（一个 agent）

```text
你在 /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 执行 P2-declared。
只做这一件：internal/lower/lower.go 里，OptimisticLock 或 SystemFields 只要出现就登记 pending，不要要求同时 soft_delete。补一个改动前不 pending、改动后 pending 的测试。

不要实现乐观锁模板，不要改 Gin 的 SCC_UNSUPPORTED，不要把 unique 收成数据库约束，不要给审批/通知/审计做运行时。那些留在报告的「发现」里。

不要 commit。报告写到 docs/planning/integrate-sc-mini/reports/P2-declared.md。
```

### P2-analytics（一个 agent，与 P2-pages 文件域不相交，可同时派）

```text
你在 /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 执行 P2-analytics。
这是在执行审计结论，重开 D-43 里「不写会话 spec → SQL」这一句，只重开这一句。D-36 的其余边界仍然有效：PHP 不重写 SELECT / JOIN / GROUP BY；catalog 响应不含表名列名；本阶段方言仍是 mysql 与测试用 sqlite；不要实现 PostgreSQL。

目标：请求可以提交一份会话 spec，由已有的 Go 编译能力变成 SQL 并执行。run 不再只能点名预先编译的 query id。看板 /stats 与 breakdown 保持预编译，不要改 reporting 端点。

不要新增预编译 query 作为产品路径。conformance 里已有的 analysis.yaml 与 sql/*.sql 可以留下，作为该编译器对固定夹具的 golden，不是 agent 的问题清单。via 分组仍因 ON 上没有授权孔而拒绝时，保持拒绝，不要静默放行。

允许修改：internal/analytics/、packages/analytics-laravel/、该轨的测试与夹具。禁止修改 templates/vue、internal/pattern、internal/render/v2/context_frontend.go。

阶段 0：若仓库里已经没有「spec 进、SQL 出」的函数入口，先在报告里指出缺口再实现。不要用 PHP 重写一套 SQL 组装。

不要 commit。报告写到 docs/planning/integrate-sc-mini/reports/P2-analytics.md。不要跑 targets.x6。
```

## 本文件不派的事

审批、通知、审计、编号、派工的运行时；事件与 Outbox；库存分桶与跨记录累计；多对多与复合唯一；运行时自定义字段；生效日；第三种 SQL 方言；把 Gin 注释改成构建失败；全量 targets.x6。这些需要单独的语义设计，不是这批的收尾。
