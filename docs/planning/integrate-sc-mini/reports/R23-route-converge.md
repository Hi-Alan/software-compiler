# R23 — 前端路由表与实际页面收敛

- 分支：`integrate/sc-mini`
- 基线 commit（开工时）：`fc9c384`
- 批次：R23-A（实现 agent `r23-routeconverge`）
- 报告日期：2026-10-12

---

## 1. 一句话结论

**已实测确认**：v2 路由模板此前对每个 list 页**无条件**发 `/create` 与 `/:id/edit` 两条路由，而
crud pattern 只在 `actions:` 子集包含对应动词时才降级该表单页；把「该实体是否真有 create/edit 页」
从 `fe.Pages` 带进路由载体后，两份 v2 模板按页存在性发路由（且 Form import 也随之一致），
既有 17 份语料的路由**逐字节不变**，新夹具在改动前复现悬空路由、改动后收敛。

v1 侧的两份 `scc_routes.ts.jet`（`templates/vue/`、`templates/vue-cap/`）**有同一缺陷，已登记未修**（见 §5）。

---

## 2. 改动清单

全部改动留工作区，**未提交**。

### 2.1 载体：`internal/render/v2/context_frontend.go`

| 位置 | 改动 |
|---|---|
| `:44-57` | `FrontRouteView` 增 `HasCreate bool` / `HasEdit bool`（+ 文档说明「判据来自该实体在 `fe.Pages` 里的实际页，不再从 action 子集/BIR 二次推导」） |
| `:323-346` | `buildFrontendAppContext` 的 list 页循环：仍**按 list 页建条目**，但内层扫描 `fe.Pages` 里同实体的 form 页，按 `q.Mode`（`create`/`edit`）置位 `HasCreate`/`HasEdit` |

判据用 `tir2.Page.Mode`（`internal/tir2/frontend.go:26-29` 自陈「carried from CapIR PageCap.Mode —
the pattern states which of the two form routes this page is, **so consumers need not re-derive it
from Path**」）。`Mode` 由 `internal/pattern/crud.go:122/133` 写入、`internal/lower/frontend.go:53`
透传，与页面的产生是同一处真相源。

⛔ 未动 `buildFrontendPageContexts`（改后位于 `:409` 起；题面所指的 `/create` 守卫现在在 `:437`，
即 `if p.Path != "" && !strings.Contains(p.Path, "/create")`——被 R22-A 证伪的「按 path 去重」路径）。
⛔ 未动 `paths.form`（F1）、PS schema、`views:`。

### 2.2 模板：两份 v2 `scc_routes.ts.jet`（改动后 md5 相同）

| 位置 | 改动 |
|---|---|
| `templates/vue.v2/overlays/scc_routes.ts.jet:4` | `{{- if .HasCreate \|\| .HasEdit }}` 包住 `import <Entity>Form`（无任何表单页的实体不再 import 不存在的 Form） |
| `templates/vue.v2/overlays/scc_routes.ts.jet:13` | `{{- if .HasCreate }}` 包住 `/create` 行 |
| `templates/vue.v2/overlays/scc_routes.ts.jet:16` | `{{- if .HasEdit }}` 包住 `/:id/edit` 行 |
| `templates/vue-cap.v2/overlays/scc_routes.ts.jet` | 同上（改完与 vue.v2 逐字节相同） |

改动后 md5（两份一致）：

```
MD5 (templates/vue.v2/overlays/scc_routes.ts.jet)     = 86d0833bc0a0f77d24cc8280d0324507
MD5 (templates/vue-cap.v2/overlays/scc_routes.ts.jet) = 86d0833bc0a0f77d24cc8280d0324507
```

> 注：为了拿到『全部 form 页都缺』的第三种形状，Form import 也必须跟路由一起收敛。
> 若只改路由行不改 import，list-only 实体仍会 emit 一条指向不存在 `<Entity>Form.vue` 的
> import（TS `noUnusedLocals` 下还会报未使用）。这与「每实体一个 Form 组件」的既有约定一致
> （`templates/vue.v2/target.v2.yaml:66`），不涉及 Q4 的组件命名决策。

### 2.3 夹具（本批新增）

- 语料：`internal/compile/testdata/frontendroutes/route-converge/business.ir.yaml`
- 断言：`internal/compile/frontend_routes_test.go`（`TestFrontendRoutesConvergeWithPages`）

**为什么放这里（实测决定，不是猜）**：
- 断言的对象是**渲染出来的** `frontend/src/router/scc_routes.ts`，只有端到端 v2 渲染会产出它；
  `internal/compile` 已有端到端「v2 + 目标」渲染测试（`TestCompilePipelineFlag`，`compile_test.go:131-146`）
  与同构夹具目录（`testdata/v2rel/`、`testdata/v2authz/`），新夹具沿用这一既定形制。
- 对比候选 `conformance/extensions/<x>.x6`：`internal/conformance/runner.go` 用**字面量切片**登记扩展
  （`:254/:622/:637/:664/:690`），加扩展要改 runner 并改变 conformance check 计数
  （presentation.x6 单跑基线 T0=77）——侵入且会污染别处的基线。**不选**。
- `internal/compile/testdata/**` 会被 `go test ./internal/compile` 真实读取（非无人读取的假夹具）。

夹具含 3 个 crud 实体，覆盖三种形状：

| 实体 | `actions:` 子集 | 降级的页 | 该批前（缺陷） | 该批后 |
|---|---|---|---|---|
| `Order` | `[list, get, create, delete]` | list + create | 多发 `/orders/:id/edit`（悬空） | 只发 list + create |
| `Ticket` | `[list, get, update, delete]` | list + edit | 多发 `/tickets/create`（悬空） | 只发 list + edit |
| `Catalog` | `[list, get]` | 仅 list | 多发 `/catalogs/create`、`/catalogs/:id/edit`、`import CatalogForm` | 只发 list |

---

## 3. 证伪记录 + 判别力注入

### 3.1 先证伪：改动前，新夹具跑出悬空路由（实测输出）

临时把 3 个源文件还原到 `HEAD`（`git show HEAD:<path>`），跑新测试：

```
$ go test ./internal/compile -run TestFrontendRoutesConvergeWithPages -count=1
--- FAIL: TestFrontendRoutesConvergeWithPages (0.05s)
    frontend_routes_test.go:97: scc_routes.ts: Order edit route (update dropped => no edit page) appears 1 time(s), want 0
    frontend_routes_test.go:97: scc_routes.ts: Ticket create route (create dropped => no create page) appears 1 time(s), want 0
    frontend_routes_test.go:97: scc_routes.ts: Catalog create route (list-only => no form page) appears 1 time(s), want 0
        --- rendered (pre-fix) ---
        import type { RouteRecordRaw } from 'vue-router'
        import OrderList from '@/views/OrderList.vue'
        import OrderForm from '@/views/OrderForm.vue'
        import TicketList from '@/views/TicketList.vue'
        import TicketForm from '@/views/TicketForm.vue'
        import CatalogList from '@/views/CatalogList.vue'
        import CatalogForm from '@/views/CatalogForm.vue'

        export const routes: RouteRecordRaw[] = [
          { path: '/', redirect: '/orders' },
          { path: '/orders', component: OrderList },
          { path: '/orders/create', component: OrderForm },
          { path: '/orders/:id/edit', component: OrderForm },   <-- 无此页
          { path: '/tickets', component: TicketList },
          { path: '/tickets/create', component: TicketForm },   <-- 无此页
          { path: '/tickets/:id/edit', component: TicketForm },
          { path: '/catalogs', component: CatalogList },
          { path: '/catalogs/create', component: CatalogForm }, <-- 无此页
          { path: '/catalogs/:id/edit', component: CatalogForm },<-- 无此页
        ]
```

改动前 IR 实测只有 4 个页（Order list/create、Ticket list/edit），而路由表发了 7 条资源路由 + 1 条
redirect = 10 条 `path:` 行；其中 4 条指向不存在的页（Catalog 还多一条 `<Catalog>Form` import）。
**该夹具确实能触发并被观测到。**

### 3.2 改动后：同一夹具收敛（实测输出）

```
$ scc compile internal/compile/testdata/frontendroutes/route-converge -o ... \
    --pipeline v2 --backend laravel --frontend vue-tdesign -templates templates
import type { RouteRecordRaw } from 'vue-router'
import OrderList from '@/views/OrderList.vue'
import OrderForm from '@/views/OrderForm.vue'
import TicketList from '@/views/TicketList.vue'
import TicketForm from '@/views/TicketForm.vue'
import CatalogList from '@/views/CatalogList.vue'

export const routes: RouteRecordRaw[] = [
  { path: '/', redirect: '/orders' },
  { path: '/orders', component: OrderList },
  { path: '/orders/create', component: OrderForm },
  { path: '/tickets', component: TicketList },
  { path: '/tickets/:id/edit', component: TicketForm },
  { path: '/catalogs', component: CatalogList },
]
```

生成的 `views/` = `CatalogList.vue  OrderForm.vue  OrderList.vue  TicketList.vue`
（无 `CatalogForm.vue`——正确，且现在也无对应 import；**无 `TicketForm.vue`——见 §5 的既有缺口**）。

### 3.3 判别力注入（塞垃圾必须变红）

两处独立注入，均**只**用 `go test ./internal/compile -run TestFrontendRoutesConvergeWithPages` 判红：

- **注入 A（载体恒真）**：`buildFrontendAppContext` 里加一行 `rv.HasEdit = true`。
  结果：**红**——`Order edit route ... appears 1 time(s), want 0`、`Catalog edit route ... want 0`、
  `Catalog Form import ... appears 3 time(s), want 0`。
- **注入 B（模板忽略 gate）**：`templates/vue.v2/overlays/scc_routes.ts.jet` 把 `{{- if .HasCreate }}`
  改成 `{{- if true }}`。
  结果：**红**——`Ticket create route ... want 0`、`Catalog create route ... want 0`、
  `Catalog Form import ... want 0`。

两次注入均已还原，还原后测试复绿（并复核模板 md5 仍相等）。

---

## 4. 验收 5 条（数字）

### ① 先证伪再修
见 §3.1（改动前红，4 条悬空路由 + 1 条悬空 import）与 §3.2（改动后收敛）。✅

### ② 既有语料路由逐字节不变
用同一脚本对 **17 份**输入分别用旧/新二进制编译并比对 `scc_routes.ts` 的 md5 与行数。
**17/17 全部 md5 相同**（含 1 份本就编译失败的语料，old/new 同样失败）。

题面点名的 3 份基线，我自己复核（「行数」= 含 redirect 的 `path:` 行数，与 R22-A 口径一致）：

| 语料 | 目标 | `path:` 行数 | md5 |
|---|---|---|---|
| `crm`（examples） | vue-tdesign | **10** | `9976503c1d2a2106c5dee1ad063b340a` |
| `quote-to-cash`（examples + level-1 相同） | vue-tdesign | **22** | `dbe47f63f3ab03207e54a169e791fbcf` |
| `led-erp-full`（examples） | vue-cap | **40** | `4d98752c7b987cbfda5de38ffb3e238c` |

其余已比对语料（每份 old==new md5）：`led-erp`(60) `lookup-demo`(15) `procurement`(25)
`l2-lifecycle`(10) `l2-unitconv`(10) `l2-proc`(25) `l2-q2c`(40) `x6-actions`(10)
`x6-reporting`(15) `x6-service`(15) `x6-wire`(15) `x6-present`(10) `x6-analytics`(15)。✅

> 附注：`conformance/level-2/crud-search/input` 在 old/new 下**都**编译失败
> （`endpoint Invoice: overlays/registry.yaml: actions.search_list is not registered`），与本批无关，
> 属既有状态，未计入「不变」统计的 OK 行。

### ③ 塞垃圾必须变红
见 §3.3：注入 A、注入 B 均判红。✅

### ④ `regress.sh test ./internal/render/v2` 与 `./internal/compile` 全绿

```
$ regress.sh test ./internal/render/v2 ./internal/compile
  [test] running 2 package(s) with -count=1 ...
  PASS  ./internal/render/v2
  PASS  ./internal/compile
```
（`internal/render/v2` 的 3 个既有前端测试未被破坏——因为本批**未动** `buildFrontendPageContexts`，
也**未动**按实体命名的组件路径。）✅

### ⑤ conformance 单跑 `presentation.x6`（不带 `--level`），T0 = 77

绕开 `regress.sh`（`:265` 硬编码 `--level all`），直调二进制：

```
$ /tmp/scc-regress/integrate-sc-mini-501/scc conformance --extension presentation.x6
  ...
  extension: presentation.x6
  T0 compiler: 77 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
```

**T0 = 77 passed, 0 skipped**，与基线一致。✅

---

## 5. 诚实声明

### 5.1 实测 vs 推演

- **实测**：§3 的两组输出、§4 的全部数字（17 份语料 md5、注入红、2 包全绿、T0=77）均为本机实跑数据。
- **推演（未逐行实测）**：
  - 「Form import 收敛」对既有语料无影响——**靠 md5 逐字节相同反证**（不是逐份人读）。
  - 判据用 `Mode` 而非 `Path` 子串：`Mode` 在**全部实测语料**里都被正确写入（见 §3.2 的 IR 页
    `mode: create` / `mode: edit`），但「所有未来输入都必写 Mode」属推演。
- 题面要求「既有 10 份语料」——我实际覆盖 **17 份**输入（>10），并额外把 1 份本就失败的语料纳入
  old/new 对照以证明其失败与本批无关。

### 5.2 未完成项 / 已登记缺口

1. **⛔ 未修：edit-only 实体的 Form 组件缺失（本批外，Q4 同源）**
   `buildFrontendPageContexts`（`context_frontend.go:409` 起，`/create` 守卫在 `:437`）只从 `/create` 页建表单组件，
   所以 `actions:` 排除 `create` 的实体（夹具里的 `Ticket`）**有** `/:id/edit` 路由与
   `import TicketForm`，却**不产出** `TicketForm.vue`。实测证据：夹具编译后
   `frontend/src/views/` = `CatalogList.vue OrderForm.vue OrderList.vue TicketList.vue`（无 `TicketForm.vue`）。
   这不属「路由表收敛」（路由确实指向 IR 里真实存在的 edit 页），而是「组件生成」的另一条收敛
   （Q4：一页一组件 / 每实体一组件、以及 edit-only 该从哪页建组件）。**本批按题面要求不越界，登记于此。**
2. **⛔ 未修（只登记）：v1 侧 4 个 `scc_routes.ts.jet` 中有 2 个同一缺陷**
   全仓共 4 个 `scc_routes.ts.jet`；本批只改 v2 的两份。v1 的两份
   `templates/vue/overlays/scc_routes.ts.jet`、`templates/vue-cap/overlays/scc_routes.ts.jet`
   结构相同（`range .Pages` 只取 list 页，却无条件发 `/create` 与 `/:id/edit`）。
   **两种独立手段复验**：
   - 静态：两份模板均无任何 create/edit 条件（`vue-cap` 版仅多 `meta:{requiresAuth:true}`）。
   - 实测：以 `--pipeline v1` 编译同一探针语料（`/tmp/r23-probe/input`，Order 无 update / Ticket 无 create）：
     - `--frontend vue-tdesign` → `scc_routes.ts` 含 `/orders/:id/edit`、`/tickets/create`（悬空）。
     - `--frontend vue-cap` → 同样含这两条（带 meta）。
   ⇒ v1 侧缺陷**实际存在**，未修（题面要求只登记）。
3. 题面列出的其它坑均已按约束回避：未改 `paths.form`、未动 PS/`views:`、未做「PS 声明页面」；
   未用 `--level 2`、未跑 `targets.x6`；conformance 单跑直调二进制而非脚本。

### 5.3 交付物文件清单（工作区，未提交）

```
M  internal/render/v2/context_frontend.go              （FrontRouteView + buildFrontendAppContext，:44-57 / :323-346）
M  templates/vue.v2/overlays/scc_routes.ts.jet          （import :4 / create :13 / edit :16 三处 gate）
M  templates/vue-cap.v2/overlays/scc_routes.ts.jet      （同上，改后与 vue.v2 md5 相同）
?? internal/compile/frontend_routes_test.go             （TestFrontendRoutesConvergeWithPages）
?? internal/compile/testdata/frontendroutes/route-converge/business.ir.yaml
```

（同 worktree 另有**不属于本批**的改动：analytics 相关、`.workbuddy/memory`、R22 报告等，均未触碰。）
