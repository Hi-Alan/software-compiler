# 生产取向设计审计

- **日期**：2026-10-17
- **范围**：设计与策划是否符合生产目标。不改编译器。
- **证据**：当前工作区源码。行号会漂移，复验以符号名为准。
- **整改派发**：[tasks/P-production-audit-remediation.md](../tasks/P-production-audit-remediation.md)

## 总判断

编译器已经能稳定表达结构（实体、引用、主从、树、生命周期、权限声明）和作者事先写死的看板。它还不能当生产业务语言用。现实里这三件事各自失败：

- 再做一个页面：写不出来，编译仍成功。
- 再问一个未声明的分析问题：必须重跑 `scc analytics`。
- 确认后通知并改另一张单据：没有语言位置，或声明了不执行。

四条原则的文本是对的，落点经常反着来。

- **业务优先**。页面路径和「每实体一个 Form」仍是前端脚手架习惯。
- **一份定义**。分页、复数、主键槽、动作门禁各有第二份真值。
- **双 IR 不污染**。`/api` 已离开 CapIR。`:id`、SQL 方言闭集、动作门禁的 PHP 形状还在共享层。
- **代码是产物**。新业务行为仍要改 `internal/pattern` 的 Go expander。模板只把已经下降的事实写成某个栈的代码。

## 不该当缺陷修的

- 看板 `/stats` 与 breakdown 应当预编译。格子和口径是作者声明的界面，窗口在请求时绑定。
- `catalog.json`（可读字段、聚合/周期/分桶闭集，不含表名列名）是 agent 该拿到的编译期词汇。
- Eloquent 的 `SoftDeletes`、`$fillable`，以及 TDesign 组件名，留在 `templates/`。
- pattern 的 API `Base` 已是 `/{resource}`。前缀属于 target 的 `transport.api_prefix`。问题是 Laravel 骨架和 T2 客户端没读它。

## 不合理项

### 1. 页面不是业务对象

`internal/prespec/types.go` 的 `View` 注释仍写：pages are derived from CapIR/Pattern, never from this spec。`PageCap` 的生产构造只在 `internal/pattern/crud.go` 与 `internal/pattern/search.go`。

渲染再打掉一层。`internal/render/v2/context_frontend.go` 的路由循环只收 `kind == list`，并用 `formSeen[entity]` 保证每实体一个 Form。`templates/vue/overlays/scc_routes.ts.jet` 与 `templates/vue-cap/overlays/scc_routes.ts.jet` 从 list 路径拼出 `/create` 和 `/:id/edit`。

后果：地址页、向导第二步、只读详情无法作为页面进入编译。多写一个 form 视图不会多出路由，编译仍然成功。`OPEN-QUESTIONS.md` 的方向（PS 声明页面、只引用既有端点）没有落地。

### 2. Agent 分析被收成编译期 SQL

`DECISION-JOURNAL.md` D-36 选定的路线是对的：会话 spec 在请求时经专用程序变成 SQL，PHP 只填授权孔和窗口。D-41 把该程序推出本片。D-43 写明不写会话 spec → SQL 程序。今天的 `run` 只接受 query id。

`PHILOSOPHY.md` 的「一份定义生成 Agent」与「分析不要预编译」不冲突：agent 的工具来自 BIR；agent 的问题在运行时对着 catalog 组合。现在把问题走成了和看板同一条「先声明、再出 SQL 文件」的路。

via 跨实体分组被 `PRES-047` 拒绝，因为 JOIN 的 ON 上没有行级授权孔。这是未完成，不是「问题形状应当永久拒绝」。

### 3. 声明了却不执行，编译仍成功

- 审批、通知、审计、编号、派工、webhook：能投影到 CapIR，lower 标 pending，运行时没有。
- `unique` 收成字符串 `"is unique"`，不建库级约束。每实体最多一个 unique，且不能加在 reference 上。
- `internal/lower/lower.go` 只在同时 `soft_delete` 时才把 `optimistic_lock` / `system_fields` 放进 pending。单独声明乐观锁时，连 pending 都没有，模板也没有消费者。
- Gin 对 action、CEL 校验、分区、行级授权输出 `SCC_UNSUPPORTED` 注释。T1 把这句注释锁成绿。
- 动作门禁的语义源在 `internal/render/v2/actiongate.go`，PHP 模板是手写镜像。

### 4. 多 target 的接缝仍有第二份真值

- **主键槽**。CapIR/wire 写 `/:id`。Gin 模板写 `/:{{ .Controller.Parameter }}`（`:customer`）。Laravel 写 `{customer}`。`internal/conformance/derived.go` 拼 `listPath + "/{id}"`。
- **分页**。`patterns/registry/crud.yaml` 的 `pagination` 默认写 `max_page_size: 500`，这段 expansion 没有执行器。`patterns/registry/search.yaml` 既引用 20/500，又把 `max_page_size` 默认写成 100。`internal/projection/requests.go` 的 `DeriveRequests` 在未声明时写死 `DefaultSize: 20, MaxSize: 100`。`internal/render/v2/context_frontend.go` 的 list 分页只用 `r.Target.Pagination`（五份 `target.yaml` 都是 20/100），不读端点上已经投影的 caps。参数名（`per_page`）留在 target 是对的；页大小不该有第二份。
- **挂载前缀**。`internal/render/v2/target.go` 的 `TransportURL` 是拼接函数。Gin 的 `templates/gin/overlays/mount.go.jet` 把它写成 `APIMount`。Vue 客户端路径也走 `TransportURL`。Laravel 两份 `skeleton/bootstrap/app.php` 把 `routes/api.php` 交给框架默认的 `api:` 挂载，不读 `api_prefix`。`derived.go` 把 wire 的 `/customers` 直接当 HTTP 路径。
- **方言键**。`DialectSpelling` 只有 `sqlite` 和 `mysql`。聚合函数拼写已在 target yaml。第三个数据库必须改 Go。
- **复数**。`internal/naming/naming.go` 的 `ToSnake` / `Pluralize` / `ResourcePath` 与 `internal/pattern/naming.go` 的未导出副本逐支相同。`crud.go`、`search.go`、`attachment.go`、`webhook.go` 用的是副本。

### 5. 现实业务还没有语言位置

这些不该用再写一个 Go pattern 零散补。缺的是语义位：副作用事件、库存分桶与跨记录累计、多对多与复合唯一、运行时自定义字段、生效日分段。自由流程图继续留在 target。模板不是业务扩展点：overlay 与词汇只决定一个已经下降的事实在某个栈里怎么写。

## 策划层

- 「22/22、部分交付 0」把派发单元计数写成了能力完备。S6b 无 target 存储、S7b 的 visits 内层孔是 `1 = 1`、crm-gin 的 T2 为零，都是缩小范围后的交付。
- D-36 选定了符合生产原则的分析路线，D-41/D-43 推迟实现后任务仍标成已交付。
- 通用性审计的「24 条」不要整表重开。`/api` 发射源、按路径推断 mode 已不在当前代码里。
- 2026-10-17 复跑 `targets.x6` 为红（派生场景 404）。旧的全绿不是今天的证明。本批不跑全量 `targets.x6`（本机会 137）。

## 改进顺序

先消除静默的第二份真值，再改表达力。第一批不实现新语义。

1. **现在派（波次 1，三个文件域不相交）**。复数收成 `internal/naming`。Laravel 挂载和 T2 请求读 `api_prefix`，默认值仍是 `/api`。前端页大小读已经投影的 caps，参数名仍来自 target。活缺省保持 20/100，不把运行时上限抬到 registry 里那个没人执行的 500。
2. **等波次 1 报告后再派**。页面收成一份清单。乐观锁只要声明就 pending。分析轨回到 D-36：请求时 spec → SQL，看板继续预编译。
3. **本批不做**。审批/通知/审计的运行时、事件、分桶、多对多、自定义字段、第三种 SQL 方言、把 Gin 的 `SCC_UNSUPPORTED` 改成构建失败、全量 `targets.x6`。
