# R24-A — edit-only 实体的 form 组件收敛

- 分支：`integrate/sc-mini`
- 基线 commit（开工时）：`b32821d`
- 批次：R24-A（实现 agent `r24a-editonly`）
- 报告日期：2026-10-13
- 前置：`docs/planning/integrate-sc-mini/reports/R23-route-converge.md`

---

## 1. 一行结论

**已实测修复**：v2 的 form 组件此前只从 `/create` 页构建（`context_frontend.go` 的 `/create` 守卫），
使 `actions:` 排除 `create` 的 edit-only 实体拿到 `/:id/edit` 路由 + `import XxxForm` 却**不产出**
`XxxForm.vue`（`scc compile` 仍 rc=0 —— 本项目定义的「不报错的错误」）；改为「**优先 create 页，无则取该实体第一个 form 页**」后，
edit-only 实体（夹具 `Ticket`）产出 `TicketForm.vue`，全部既有 v2 语料产物**逐字节不变**（34/34 SAME），
conformance `presentation.x6` 单跑 T0=77 不变。

---

## 2. 改动清单（完整绝对路径）

仓库根 = `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`

| 状态 | 文件 |
|---|---|
| **修改** | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/internal/render/v2/context_frontend.go` |
| **修改** | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/internal/compile/frontend_routes_test.go` |
| **新增** | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/docs/planning/integrate-sc-mini/reports/R24-A-edit-only-form.md`（本报告） |

生产改动细节（均为本人 `sed -n` / Read 复核过的**改动后**行号）：

- `internal/render/v2/context_frontend.go:421-441`：`buildFrontendPageContexts` 增加 `formSource`
  预扫描——每实体选一个 form 页：**有 create 页取 create 页，否则取 IR 序第一个 form 页**。
- `internal/render/v2/context_frontend.go:454-460`：`case "form"` 分支**删除**旧守卫
  `if p.Path != "" && !strings.Contains(p.Path, "/create") { continue }`（改前在 `:437`），
  换成 `if formSource[p.Entity] != p { continue }`（只让该实体被选中的那一页播种组件）。
- `formSeen[p.Entity]` 去重（`:461-464`）**原样保留**，未被绕过（见 §7 陷阱说明）。
- 未动：`templates/**`（含 `paths.form`）、两份 `scc_routes.ts.jet`、`.Routes` 收集范围、
  v1 模板、PS/CapIR/prespec、`strings` 仅此一处删除使用（文件内仍有大量其它 `strings.*`，import 不悬空）。

测试改动细节：

- `internal/compile/frontend_routes_test.go:124` 新增 `TestFrontendFormComponentsConvergeWithPages`
  （工具函数 `readFileString` 复用；新增 import `regexp`）。

---

## 3. 证伪证据（改动生产代码**之前**，红）

命令（先确认「组件集合目前无断言」——两手段复验：① 全仓检索 `TicketForm` 在 Go 测试中无断言；
② `frontend_routes_test.go` 既有断言只 `strings.Count` 路由表与 import 行，无任何文件存在性检查）：

```
$ go test ./internal/compile -run TestFrontendFormComponentsConvergeWithPages -count=1
--- FAIL: TestFrontendFormComponentsConvergeWithPages (0.04s)
    frontend_routes_test.go:151: views/TicketForm.vue must exist — the IR lowered a form page for the entity: stat .../views/TicketForm.vue: no such file or directory
    frontend_routes_test.go:169: scc_routes.ts imports '@/views/TicketForm.vue' but the build emitted no such component: stat .../views/TicketForm.vue: no such file or directory
    frontend_routes_test.go:176: read .../views/TicketForm.vue: open ...: no such file or directory
FAIL	github.com/Alan/SoftwareCompiler/internal/compile	0.562s
```

独立佐证（用**新**二进制直调 fixtures，确认「import 有、文件无、rc=0」）：

```
$ /tmp/scc-regress/integrate-sc-mini-501/scc compile internal/compile/testdata/frontendroutes/route-converge \
    -o $OUT --pipeline v2 --backend laravel --frontend vue-tdesign -templates templates   # rc=0
=== scc_routes.ts ===
import TicketList from '@/views/TicketList.vue'
import TicketForm from '@/views/TicketForm.vue'   <-- import 存在
...
=== views/ ===
CatalogList.vue  OrderForm.vue  OrderList.vue  TicketList.vue   <-- 无 TicketForm.vue
```

修复后同一夹具（实测）：

```
=== views/ ===
CatalogList.vue  OrderForm.vue  OrderList.vue  TicketForm.vue  TicketList.vue   # rc=0
```

`TicketForm.vue` 内容（节选，证明是既有「模式无关」共享组件）：

```ts
import { createTicket, getTicket, updateTicket } from '@/api/tickets'
const isEdit = computed(() => !!id.value)
...
    if (id.value) { await updateTicket(Number(id.value), payload) } else { await createTicket(payload) }
```

---

## 4. 塞垃圾证据（2 个突变，各自贴红后还原）

两处注入均**只**用 `go test ./internal/compile -run TestFrontendFormComponentsConvergeWithPages` 判红。

**注入 ①（恢复旧路径守卫）**：在 `formSource` 判据后加回
`if p.Path != "" && !strings.Contains(p.Path, "/create") { continue }`。

```
--- FAIL: TestFrontendFormComponentsConvergeWithPages (0.04s)
    frontend_routes_test.go:151: views/TicketForm.vue must exist — ... no such file or directory
    frontend_routes_test.go:169: scc_routes.ts imports '@/views/TicketForm.vue' but the build emitted no such component
    frontend_routes_test.go:176: read .../TicketForm.vue: no such file or directory
FAIL
```

**注入 ②（无 create 时恒不取）**：在 `formSource` 预扫描里加 `if p.Mode != "create" { continue }`
（即永不回退到非 create 页）。

```
--- FAIL: TestFrontendFormComponentsConvergeWithPages (0.04s)
    frontend_routes_test.go:151: views/TicketForm.vue must exist — ... no such file or directory
    frontend_routes_test.go:169: scc_routes.ts imports '@/views/TicketForm.vue' but the build emitted no such component
    frontend_routes_test.go:176: read .../TicketForm.vue: no such file or directory
FAIL
```

两次注入均已还原（复核 `grep MUTATION` 无残留、测试复绿）。

> **诚实说明**：题面给的注入 ② 第二选是「取最后一个 form 页」**或**「恒不取」。本批采用「恒不取」。
> 「取最后一个」在本域内**不可判别**：crud pattern（`internal/pattern/crud.go:104-140`）对每个实体
> 最多产出 **一个** edit 页，故 edit-only 实体的 form 页集合恒为单元素，「第一个=最后一个」。
> 因此「取最后」与「取第一」对本夹具观测等价，任何由 crud 产出的夹具都无法区分——这是域的性质，非测试弱点。

---

## 5. 回归证据 + 取样全集（口径三要素）

### 口径

- **目录族**：`examples/*`（6）、`conformance/level-1/*/input`（1）、`conformance/level-2/*/input`（5）、
  `conformance/extensions/*/input`（6）——共 **18 个输入目录**，枚举法为「目录内存在 `business.ir.yaml`」。
- **是否含 v1 语料**：**否**。全部以 `--pipeline v2` 编译；v1 模板（`templates/vue`、`templates/vue-cap`）
  本批未触碰（§2 已声明），v1 不在评测面内。
- **是否含 conformance 输入**：**是**。level-1/level-2/extensions 的 `input/` 全在取样集内。
- **对比法**：以 HEAD 版生产代码构建 `scc-old`、以本批修复构建 `scc-new`（`git show HEAD:...` 临时还原后各 `regress.sh build` 一次，
  两次二进制 `diff -q` 确认不同 ⇒ 修复确已编入），对每个输入 × 两个 v2 前端目标
  （`vue-tdesign`、`vue-cap`，backend 固定 `laravel`）各编译一次到独立目录，`diff -rq` 整树比对。

### 结果（实测）

```
### frontend=vue-tdesign        ### frontend=vue-cap
  SAME examples/crm               SAME examples/crm
  SAME examples/led-erp           SAME examples/led-erp
  SAME examples/led-erp-full      SAME examples/led-erp-full
  SAME examples/lookup-demo       SAME examples/lookup-demo
  SAME examples/procurement       SAME examples/procurement
  SAME examples/quote-to-cash     SAME examples/quote-to-cash
  SAME conformance/level-1/quote-to-cash/input
  BOTHFAIL rc=1 conformance/level-2/crud-search/input   （old/new 同失败）
  SAME conformance/level-2/lifecycle/input
  SAME conformance/level-2/procurement/input
  SAME conformance/level-2/quote-to-cash/input
  SAME conformance/level-2/unit-conversion/input
  SAME conformance/extensions/{actions,analytics,presentation,reporting,service,wire}.x6/input
=== totals: same=34 diff=0 bothfail=2 rcdiff=0 ===
```

- **34 SAME**（17 输入 × 2 目标）：整棵输出树 `diff -rq` 为空 ⇒ **产物逐字节不变**。
- **2 BOTHFAIL**：`conformance/level-2/crud-search/input` 在 old/new 下**都** rc=1，与本批无关（既有状态）。
- **0 DIFF、0 rcdiff**。

### 旁证：v2 IR golden 重生成无漂移

```
$ regress.sh regen v2ir ; rc=0
$ git status --short internal/compile/testdata/v2ir   # 空
$ git diff --stat -- internal/compile/testdata/v2ir   # 空
```

### 包级回归

```
$ go test ./internal/... -count=1   # rc=0；18 个包 ok，0 FAIL
```

（定向：`regress.sh test ./internal/render/v2 ./internal/compile` 亦两包全绿。）

---

## 6. conformance 数字（口径三要素）

- **取样全集**：单扩展 `presentation.x6`。
- **单跑（非聚合）**：是——**直接调二进制**，不经 `regress.sh conformance`（后者 `:265` 硬编码 `--level all`）。
- **是否带 level**：**不带**（无 `--level`）。

```
$ /tmp/scc-regress/integrate-sc-mini-501/scc conformance --extension presentation.x6
  ...
  extension: presentation.x6
  T0 compiler: 77 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
rc=0
```

**T0 = 77 passed, 0 skipped；T1 = 0；T2 = 0；rc = 0**，与 R23 基线（T0=77）一致。

---

## 7. 实测 / 推断 / 未测项

### 实测（本机实跑）

- §3 改动前红（新测试 + 二进制直调夹具的「import 有/文件无/rc=0」）。
- §3 改动后 `TicketForm.vue` 生成及其内容。
- §4 两次注入各自红、还原后复绿、`grep MUTATION` 无残留。
- §5 全部数字（34/34 SAME、2 BOTHFAIL、regen 无漂移、`go test ./internal/...` rc=0）。
- §6 conformance T0=77/0 skipped/T1=T2=0/rc=0。
- **陷阱处理**：`internal/render/v2/context_frontend.go:461-464` 的 `formSeen[p.Entity]` 去重**保留**；
  新选取逻辑不绕它——被选中的页每实体仅出现一次，`formSeen` 仍为第二道闸；两个注入都是通过**选页**变红，而非绕过去重。

### 逃生门评估（结论：**未触发**，本批可行）

题面要求：若组件内容烘进 mode 特定信息（标题/提交端点）导致 create 与 edit 不能共用组件，则立即停止。
**实测/复核结论：不触发。** 依据：

- `templates/vue.v2/overlays/form.vue.jet:13` 由路由 id 运行时推导 `isEdit`；`:42-46` 提交按 `id.value` 二选一；
  `:98` 标题拼 `isEdit ? '编辑' : '新建'`。组件内容**模式无关**。
- `templates/vue.v2/overlays/api.ts.jet:27/31` 对每个实体**无条件**导出 `create<Entity>` / `update<Entity>`，
  故 edit-only 实体的组件内 `import { createTicket, ... }` **不会**悬空。
- wire 侧**按页**组装 form view（`internal/projection/wire/wire.go:267-291` 的 `ViewShape{ViewID: page.Path}` +
  `formSources`），故 edit 页自带自己的 lookup 源，从 edit 页建组件不会缺 lookup。

### 推断（未逐例端到端实测）

- 「既有语料每实体恰有 create+edit（故本批对它们无操作）」——由 §5 的 34/34 逐字节相同**反证**（非逐份人读 IR）。
- 「edit-only 实体 + reference 字段」场景：wire 会为 edit 页组装 lookup（依 `wire.go:282-291` + `formSources`），
  故本批应可正常渲染——**但无此语料，未端到端跑过**。

### 未测项

- v1 侧同源缺陷（R23 §5.2 已登记，本批题面明确不碰）。
- `Mode` 为空的手写 IR 中「edit 页排在 create 页之前」的输入：现实中不存在（crud 恒 create 在前、
  存量语料 `Mode` 均已写入），故未构造。
- 未跑 `--level 2/all`、未跑 `targets.x6`（题面禁止）。

---

## 8. 未解决项与建议下一步

1. **v1 `scc_routes.ts.jet` 同源缺陷**（`templates/vue/`、`templates/vue-cap/`）：R23 已登记、本批题面不碰，
   仍悬空。建议单开一批（v1 已非主线，可按 v2 同法处理路由 gate）。
2. **`paths.form` 组件命名（F1/Q4）**：`templates/vue.v2/target.v2.yaml:66` 每实体一个 `{{ .Entity }}Form.vue`。
   本批沿用该契约（共享组件），未碰。若 owner 裁定「一页一组件」，则 `buildFrontendPageContexts` 的每实体单组件
   选取（本批的 `formSource`）与 `paths.form` 需同步改为按页命名——属 Q4，非本批。
3. 建议：把「import ⇒ 文件存在」这一不变式（本报告 §3 测试内已实现）推广为全量 v2 渲染的通用静态闸，
   以覆盖同类「不报错的错误」。

---

## 附：本批未触碰（尽管同 worktree 中存在他人改动）

- `docs/planning/integrate-sc-mini/PROGRESS.md`（他人修改，M）
- `docs/planning/integrate-sc-mini/reports/R24-B-r5-two-api.md`（r24b 的报告，??）
- `.workbuddy/**`（技能/记忆，??）
- `templates/**`、v1 模板、PS/CapIR/prespec：**零改动**。
