# R24-C 探针报告：Q4 的 F1（`paths.form` 按页身份）实测

- 探针：`r24c-q4probe`（本批唯一执行者）
- 基线 commit：**`b32821d`**（MAIN 分支 `integrate/sc-mini`）
- 隔离副本：`/tmp/r24c-q4probe`（**修复版**，`git worktree add --detach … b32821d`）
- 对照副本：`/tmp/r24c-baseline`（**未修改版**，同一 SHA，仅用于 Q3 的「旧做法」对照）
- 复用二进制：`/tmp/scc-regress/r24c-q4probe-501/scc`（由 `regress.sh build` 产出）
- 性质：**只测量，不做 Q4 决策**。改动只在隔离副本，未 `git add` / `git commit`；本报告是唯一进 MAIN 的产物。
- 报告日期：2026-10-13

---

## 1. 一句话结论（三问各一句）

1. **问 1（成本）**：改 `paths.form` 到「按页身份」后，**32 份可渲染 v2 语料**里**全部 94 个 form 组件文件被重命名**（0 内容变化）；**单独改 `paths.form` 是纯破坏性**——`.jet` 的 import 是**独立硬编码**，故 94 处 import 全部变成**悬空引用**，且产物里**不会多出第 2 个 form 页组件**（因为表单上下文仍按实体去重）。把配套环一起改（逐页建上下文 + 路由逐页枚举 + 路由/文件同源命名）后：form 组件 **94 → 188**（每实体新增一个 edit 组件），路由 path 集合 **32/32 逐条不变**，**0 重复 import**，import↔文件↔路由 **0 结构错误**。
2. **问 2（充分性）**：**不足**。只改 `paths.form` 缺**至少 4 环**：① `context_frontend.go:437` 的 `/create` 守卫 + `:440-443` 的 `formSeen[p.Entity]` 去重（第 2 个 form 页**根本不建上下文**）；② `context_frontend.go:323-346` 的路由载体只有 `HasCreate/HasEdit` 两个布尔，**没有 form 页的 path**；③ `scc_routes.ts.jet:13-18` 的 `/create`、`/:id/edit` **模板字面量**与 `:5` 的**字面量 import 名**；④ `paths.form` 之外，`.jet` 里的 `@/views/{{ .Entity }}Form.vue` 是**第 5 处**同源硬编码。`.jet` 是两份 `.v2`，**必须同步改**。
3. **问 3（判别力）**：**旧做法必须失败，且失败形态是「静默缺失」**——合成语料（同实体：list + `create` + `/:id/edit` + `/:id/addressEdit`）在 HEAD 下渲染**成功**（无报错），但 `/customers/:id/addressEdit` 页**既无组件、又无路由、又无 import**（三环一齐消失）；新做法产出 3 个 form 组件 + 3 条 form 路由，**一一对应、无重复 import**。

---

## 2. 隔离路径 + 检出 SHA + 恢复核验三连

| 项 | 值 |
|---|---|
| 修复副本 | `/tmp/r24c-q4probe`，`git rev-parse HEAD` = **`b32821d36bf4a64bb501ac5ebde9575c0eabdd04`** |
| 对照副本（旧做法） | `/tmp/r24c-baseline`，同 SHA `b32821d`（**未修改**，仅加了 Q3 的测试文件） |
| MAIN | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，HEAD = `b32821d` |

**恢复核验三连**（在 MAIN 上执行）：

| 检查 | 命令 | 结果 |
|---|---|---|
| 工作区差异 | `git diff HEAD --stat` | ⚠️ **非空**——见下注 |
| stash | `git stash list` | ✅ **空** |
| 祖先关系 | `git merge-base --is-ancestor b32821d HEAD` | ✅ **TRUE** |

> ⚠️ **`git diff HEAD --stat` 非空的诚实说明**：开工时 MAIN 只有 `M PROGRESS.md` + 几个 untracked；
> 本批进行中，**其他 teammate（`r24a-editonly` / `r24b-r5probe` 批次）向 MAIN 写了新改动**
> （现为 `PROGRESS.md` + `internal/compile/frontend_routes_test.go` + `internal/render/v2/context_frontend.go`）。
> **这三处均非本批产物**：本批只在 `/tmp/r24c-q4probe`（5 文件）与 `/tmp/r24c-baseline`（1 测试文件）内改动，
> 对 MAIN 只做了**只读**操作（Read / git 查询 / 复制 `regress.sh` 到隔离副本）。本批对 MAIN 的**唯一写入**是本报告。

**隔离副本改动清单**（`/tmp/r24c-q4probe`，`git diff --stat`，均为**探针产品，不进仓库**）：

```
 internal/render/v2/context_frontend.go          | 72 +++++++++++++++++++++----
 templates/vue-cap.v2/overlays/scc_routes.ts.jet | 11 ++--
 templates/vue-cap.v2/target.v2.yaml             |  2 +-
 templates/vue.v2/overlays/scc_routes.ts.jet     | 11 ++--
 templates/vue.v2/target.v2.yaml                 |  2 +-
 5 files changed, 72 insertions(+), 26 deletions(-)
（另：?? internal/render/v2/r24c_synth_test.go —— Q3 合成语料测试）
```

---

## 3. 问 1：成本 —— 取样全集 + diff 统计 + 分类

### 3.1 取样全集（口径写全三要素）

| 要素 | 口径 |
|---|---|
| **取样全集** | 全仓 **61** 个 `business.ir.yaml`（`find . -name business.ir.yaml`，**排除** `internal/compile/testdata/v2ir/*` 下的 10 份 golden IR）。含 `examples/*`(6) · `conformance/extensions/*/input`(6) · `conformance/level-1|2/**`(含 negative) · `internal/compile/testdata/**` · `internal/lower/testdata/**` · `scripts/fixtures/**`。 |
| **可渲染子集** | 上述 61 份里，`--pipeline v2` 下 **rc=0 且产出 `frontend/src/views/`** 的共 **32** 份（29 份为负例夹具，本就编译失败；`conformance/level-2/crud-search` 亦失败，属**既有**状态，与 F1 无关）。⇒ **Q1 的所有数字口径 = 这 32 份。** |
| **渲染命令** | `/tmp/scc-regress/r24c-q4probe-501/scc compile <dir> -o <out> --pipeline v2 --backend laravel --frontend vue-tdesign -templates templates` |
| **是否含 v1** | **否**。v1 语料（`templates/vue`、`templates/vue-cap`）**不在本批范围**（题面明令不碰）。 |
| **是否含 conformance 输入** | **是**（`conformance/extensions/*/input` 与 level-1/2 正例已计入上述 32 份）。 |

### 3.2 变体 A：**只改 `paths.form`**（表单上下文循环不动）——问 1 的字面口径

改动：`internal/render/v2/context_frontend.go` 给 `FrontendPageContext` 加 `Slug`（由 `p.Path` 归一化），
两份 `target.v2.yaml` 的 `form:` 改为 `src/views/{{ .Entity }}Form_{{ .Slug }}.vue`。**`buildFrontendPageContexts` 一行未动。**

| 指标 | 基线 | 变体 A | 差 |
|---|---|---|---|
| 可渲染语料 | 32 | 32 | 0 |
| `.vue` 组件总数 | 190 | 190 | 0 |
| 其中 **form 组件** | **94** | **94** | 0（**全部改名**） |
| form 组件内容（改名前后逐字节） | — | — | **94 个全部逐字节相同**（`content-diff=0`） |
| List 组件 | 96 | 96 | 0（未触碰） |
| `scc_routes.ts` | — | — | **32/32 与基线逐字节相同** |
| **悬空 import** | 0 | **94** | +94（`.jet` 仍 import `@/views/<Entity>Form.vue`，文件已改名 ⇒ **指向不存在的文件**） |

**分类**：**100% 纯命名变化**，0 内容变化，0 路由变化。⇒ **变体 A 是纯破坏性的**：它不改任何路由、
不多产任何组件，只把每个 form 文件改名并让路由 import 全部悬空（`scc compile` **仍 rc=0**）。

### 3.3 变体 B：配套环一起改（真正让「按页身份」生效）——问 1 的实质口径

改动（隔离副本，5 文件）：`paths.form` = `src/views/{{ .Component }}.vue`；`FrontendPageContext` 加 `Slug`/`Component`；
`FrontendPageContexts` 去重键 `formSeen[p.Entity]` → `formSeen[p.Path]` 并**删掉 `/create` 守卫**；
`FrontRouteView` 增 `Forms []FrontFormRoute{Path, Component}`（逐页携带）；两份 `.jet` 改为**逐 form 页**发 import+路由（改后两份 md5 相同）。

| 指标 | 基线 | 变体 B | 差 |
|---|---|---|---|
| 可渲染语料（rc=0） | 32 | **32**（无新失败） | 0 |
| `.vue` 组件总数 | 190 | **284** | **+94** |
| 其中 **form 组件** | 94 | **188** | **+94**（每实体由 1 个 form 组件 → 2 个：create + edit） |
| **路由 `path:` 集合** | — | — | **32/32 逐条相同**（因既有语料每实体都恰有 create+edit 页，路由集不变） |
| **重复 import** | 0 | **0**（32/32 语料 `import` 行数 == 去重后行数） | 0 |
| **结构一致性**（route 组件 ⊆ import 标识符；import 标识符 == 文件名；import 文件存在） | — | **0 错误 / 32 语料** | 0 |
| `scc_routes.ts` import 段 | 每实体 1 条 `Form` | 每实体 2 条（create/edit 各一） | 改名 + 增量 |

**分类**：①**纯命名**：94 个原 form 文件改名；②**内容新增**：94 个 **edit 页新组件**（基线被「按实体去重」吞掉的 edit 组件现在真正产出）；
③**路由**：path 集合不变（既有语料恰好两页俱全），仅 import 绑定名变化。

**变体 B 的附加成本（测试断言）**——**必须如实登记**（不是缺陷，是断言编码了旧命名/旧去重）：
- `go test ./internal/render/v2`：**12 个 FAIL**。9 个是**断言写死旧文件名**（`output missing src/views/QuoteForm.vue`，实际产 `QuoteForm_quotes_create.vue`）；3 个是**去重放开后暴露的既有 fixture wire 不完整**（`page /customers/:id/edit: field owner: reference selector reads catalog "User" which the wire contract composes no lookup source for`）——与 R22-A §2.7 **同型**。
- `go test ./internal/compile`：**2 个 FAIL**（`TestCompilePipelineFlag` 断言 `CustomerForm.vue`；`TestFrontendRoutesConvergeWithPages` 断言旧 import/组件名）。

### 3.4 conformance（口径三要素写全）

**单跑 · `presentation.x6` · 不带 `--level`**（绕开 `regress.sh:265` 硬编码的 `--level all`，直调二进制）：

```
$ /tmp/scc-regress/r24c-q4probe-501/scc conformance --extension presentation.x6
  extension: presentation.x6
  T0 compiler: 77 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
  rc=0
```

⇒ **T0 = 77**，与基线一致（presentation.x6 校验 IR，不经路由渲染路径，符合预期）。

---

## 4. 问 2：充分性 —— 三环（及第 4、5 处硬编码）逐项排查

**结论：只改 `paths.form` 不足。** 逐环（`文件:行号` 均已亲验，引用 HEAD 基线行号）：

| # | 环 | 位置 | 若不改会怎样 |
|---|---|---|---|
| **1** | **表单上下文按实体去重 + `/create` 守卫** | `internal/render/v2/context_frontend.go:437`（`if p.Path != "" && !strings.Contains(p.Path, "/create") { continue }`）、`:440-443`（`formSeen[p.Entity]`） | 每个实体**只建 1 个** form 上下文，且**只从 create 页建** ⇒ 第 2 个 form 页**永不被渲染**。改 `paths.form` 再多也只是**给这唯一组件改名**（变体 A 实测：组件数不变）。 |
| **2** | **路由载体不含 form 页 path** | `context_frontend.go:323-346`（`if p.Kind != "list" { continue }` 在 `:324`；`FrontRouteView` 只有 `HasCreate/HasEdit`） | `.Routes` 只有 list 页 + 两个布尔，**无法表达**「第 3 个 form 页」。→ 见 §5：合成语料里 `addressEdit` 页**无路由**。 |
| **3** | **路由模板字面量** | `templates/vue.v2/overlays/scc_routes.ts.jet`（与 `vue-cap.v2` 逐字节相同）：`:13-14` `{{- if .HasCreate }} { path: '{{ .Path }}/create' …}`、`:16-17` `{{- if .HasEdit }} … '/:id/edit'` | 模板只能发 `/create`、`/:id/edit` **两个字面量子路径**；任意 form 页 path（如 `/customers/:id/addressEdit`）**在模板层不可表达**。（R23-A 只加了 gate，**未**改成逐页枚举。） |
| **4** | **import 名/路径是第二处独立硬编码** | 同上 `.jet:4-6`：`import {{ .Entity }}Form from '@/views/{{ .Entity }}Form.vue'` | 组件**文件**由 `paths.form` 决定，组件 **import** 由 `.jet` 字面量决定 ⇒ **两者不同源**。仅改 `paths.form` ⇒ import 悬空（变体 A 实测：**94 处悬空**）。 |
| **5** | **`.v2` 两份模板必须同步** | `templates/vue.v2/…/scc_routes.ts.jet` ↔ `templates/vue-cap.v2/…/scc_routes.ts.jet` | 只改一份 ⇒ 两 target 产物**分叉**（本项目最怕的「同名不同源」）。本批改后两份 **md5 相同**（`3f589647611ec7de73ab605b21dd8917`）。 |

**另有第 5 处（组件命名本身）与写入语义**：
- **F1 = 第 4 处硬编码（组件命名）**已复核：`templates/vue.v2/target.v2.yaml:66` 与 `templates/vue-cap.v2/target.v2.yaml:81` 均为 `form: "src/views/{{ .Entity }}Form.vue"`（**按实体命名**）——**与前提一致**。
- `internal/render/v2/emit.go:31-36`：`Writer.Write` 为 `MkdirAll + WriteFile`，**同名静默覆盖**；`pipeline.go:160/172` 的 `emitOverlay` 对 page-scope 逐上下文写同一 slot ⇒ 若两个上下文渲染到同一 slot path，**后写者胜、无告警**。

⇒ **缺的不是 1 环，是「命名(F1) + 上下文去重环 + 路由载体环 + 模板枚举环 + import 同源环」这一整条链**；`paths.form` 是链首，单独动它只制造破坏。

---

## 5. 问 3：判别力 —— 合成语料构造 + 旧失败 / 新产物对比

### 5.1 合成语料构造手段（**直接构造 `tir2`，非 PS、非手写 business.ir.yaml**）

**为什么不用 PS / business.ir.yaml**：本仓 **PS 进不了 `PageCap`**（R22/R23 已复核：无「PS→PageCap 生成器」，`crud.go:104/120/131` 是唯一非测试 `PageCap{}` 字面量来源），crud pattern 又只能生成 create+edit 两页 ⇒ **全仓无任何输入能产「同实体 3 条 form 页」**。故按题面允许的手段，**直接构造 `tir2.Frontend`**。

- 文件：`/tmp/r24c-q4probe/internal/render/v2/r24c_synth_test.go`（`TestR24CSynthTwoFormPages`）。
- 内容：实体 `Customer` 的页 = `list /customers` + `form(create) /customers/create` + `form(edit) /customers/:id/edit` + **`form(edit) /customers/:id/addressEdit`**（**第 3 个 form 页**；两条 edit 页 `Mode` 同为 `edit` —— **证明 `Mode` 不足以做页键**，`Path` 才行）。字段只用 `string`/`enum`（**无 reference** ⇒ 不依赖 wire lookup）。
- **用真实目标渲染**：`LoadTarget("../../../templates/vue.v2")` → `RenderFrontend(...)`，产物 = 与 `scc compile` 同一条渲染路径的 `scc_routes.ts` + `views/`。
- 同一测试文件**分别**在 `/tmp/r24c-baseline`（HEAD，旧做法）与 `/tmp/r24c-q4probe`（变体 B，新做法）运行。

### 5.2 旧做法（HEAD `b32821d`，`/tmp/r24c-baseline`）—— **静默缺失**

```
=== R24C SYNTH: views/ (3) ===
.gitkeep
CustomerForm.vue          ← 只有 1 个 form 组件（create 页）；edit + addressEdit 被吞
CustomerList.vue

=== R24C SYNTH: scc_routes.ts ===
import type { RouteRecordRaw } from 'vue-router'
import CustomerList from '@/views/CustomerList.vue'
import CustomerForm from '@/views/CustomerForm.vue'

export const routes: RouteRecordRaw[] = [
  { path: '/', redirect: '/customers' },
  { path: '/customers', component: CustomerList },
  { path: '/customers/create', component: CustomerForm },
  { path: '/customers/:id/edit', component: CustomerForm },   ← 无 addressEdit
]
```

**失败证据（具体是哪一种）**：`/customers/:id/addressEdit` 页在三环上**同时消失**——
**(a) 无路由条目**（路由只到 `/:id/edit`）、**(b) 无组件文件**（views 里没有对应 `.vue`）、**(c) 无 import**。
渲染**无任何报错**（测试 PASS）。⇒ **失败形态 = 「静默缺失」（silent omission）**，**不是**重复 import、也**不是**悬空引用。

> 对照 R22-A §2.2/§2.6：R22-A 的 **naive 逐页枚举**（放开去重但 `paths.form` 仍按实体）会得到**重复 import + 组件静默覆盖**。
> 本批 HEAD（R23-A 之后）已按 `HasCreate/HasEdit` 收敛 import ⇒ 今天 HEAD 的失败形态是**静默缺失**。
> 三种形态（重复 import / 覆盖 / 静默缺失）都属「编译成功、功能缺失」，**没有一种是报错的**。

### 5.3 新做法（变体 B，`/tmp/r24c-q4probe`）—— 三环一一对应

```
=== R24C SYNTH: views/ (5) ===
.gitkeep
CustomerForm_customers_create.vue
CustomerForm_customers_id_addressEdit.vue
CustomerForm_customers_id_edit.vue
CustomerList.vue

=== R24C SYNTH: scc_routes.ts ===
import type { RouteRecordRaw } from 'vue-router'
import CustomerList from '@/views/CustomerList.vue'
import CustomerForm_customers_create from '@/views/CustomerForm_customers_create.vue'
import CustomerForm_customers_id_edit from '@/views/CustomerForm_customers_id_edit.vue'
import CustomerForm_customers_id_addressEdit from '@/views/CustomerForm_customers_id_addressEdit.vue'

export const routes: RouteRecordRaw[] = [
  { path: '/', redirect: '/customers' },
  { path: '/customers', component: CustomerList },
  { path: '/customers/create', component: CustomerForm_customers_create },
  { path: '/customers/:id/edit', component: CustomerForm_customers_id_edit },
  { path: '/customers/:id/addressEdit', component: CustomerForm_customers_id_addressEdit },
]
```

⇒ **`/customers/:id/addressEdit` 页现在组件、路由、import 三者齐备且一一对应；0 重复 import。**
（`/customers/:id/addressEdit` 出现在路由里，旧做法**必定**产不出——因为 `:323` 收不到它、`:437` 跳过它、`.jet` 字面量写不出它。）

**判别力旁证**：既有 32 语料在变体 B 下**无一条新失败、路由 path 集合 32/32 不变**（§3.3）⇒ 新做法**没有**为了修合成语料而打坏既有产物。

---

## 6. 可复现命令清单

```bash
# 0) 隔离副本（当前 HEAD）
git -C /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini worktree add --detach /tmp/r24c-q4probe b32821d
git -C /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini worktree add --detach /tmp/r24c-baseline b32821d
# 0b) 必须先把 regress.sh 复制进隔离副本（REPO_ROOT 由脚本位置向上找 go.mod；否则会改 MAIN golden）
mkdir -p /tmp/r24c-q4probe/.workbuddy/skills/scc-lowcost-regress/scripts
cp <repo>/.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh /tmp/r24c-q4probe/.workbuddy/skills/scc-lowcost-regress/scripts/

# 1) 建二进制（隔离副本内；BIN_DIR=/tmp/scc-regress/r24c-q4probe-501/）
cd /tmp/r24c-q4probe && ./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build

# 2) 问 1：全语料渲染 + diff（示例，单份）
SCC=/tmp/scc-regress/r24c-q4probe-501/scc
$SCC compile examples/crm -o /tmp/out --pipeline v2 --backend laravel --frontend vue-tdesign -templates templates
diff -rq /tmp/r24c-base/examples__crm/out/frontend /tmp/r24c-fix/examples__crm/out/frontend
# （全量：脚本 /tmp/r24c-run.sh <scc> <outdir>，遍历 61 份 business.ir.yaml，见 §3.1）

# 3) 问 2：conformance 单跑（口径：单跑 · presentation.x6 · 不带 --level；绕开脚本硬编码 --level all）
$SCC conformance --extension presentation.x6        # T0=77

# 4) 问 3：合成语料（新做法）
cd /tmp/r24c-q4probe && go test -count=1 -run TestR24CSynthTwoFormPages -v ./internal/render/v2
#   旧做法：把同一测试文件拷到 /tmp/r24c-baseline 后同上运行

# 5) 恢复核验三连（在 MAIN）
git -C <repo> diff HEAD --stat ; git -C <repo> stash list ; git -C <repo> merge-base --is-ancestor b32821d HEAD
```

---

## 7. 实测 / 推断 / 未测项 分栏

**实测（有命令与数字，本机实跑）**
- §3.1 取样全集 61 份 / 可渲染 32 份（逐目录 rc + views 计数）。
- §3.2 变体 A：94 form 文件全改名、内容逐字节相同、routes 32/32 逐字节不变、94 悬空 import。
- §3.3 变体 B：190→284 views、94→188 form 组件、路由 path 集合 32/32 不变、0 重复 import、0 结构错误。
- §3.3 测试影响：`render/v2` 12 FAIL（9 改名 + 3 fixture-wire）、`compile` 2 FAIL（断言旧命名）。
- §3.4 conformance 单跑 `presentation.x6` T0=77。
- §5.2/§5.3 合成语料新旧产物（真实 `templates/vue.v2` 渲染）。
- §2 恢复核验三连 + 两份模板 md5 相同。

**推断（静态阅读，未实测）**
- 「Q1a 的 94 悬空 import = 非法 TS（模块不存在）」：未跑 `npm run typecheck`（本机无 npm 流程，且本批不跑 T1）——属**静态判断**。
- 「第 2 个 form 页在只改 `paths.form` 时不会产出」：由代码（`:437/:440`）推演 + 变体 A 的组件数不变**间接**印证；未单独构造「仅改 paths.form」的合成语料逐页核对。
- 「`.jet` import 与 `paths.form` 不同源」：`grep` + 变体 A 的悬空 import 实测支持。

**未测（如实登记，未假装完成）**
- ⛔ 未跑 **T1 / `npm run typecheck`**（题面与本仓已知间歇故障，且本批明令不跑）。
- ⛔ 未跑 **`targets.x6`**（已知单跑约 46m48s，题面明令不跑）。
- ⛔ 未跑 **全量 `go test ./...`**（只跑了 `./internal/render/v2`、`./internal/compile` 两个受影响包）。
- ⛔ 未跑 **`--level 2`**。
- ⛔ 未构造 **PS 输入**（PS 进不了 PageCap，见 §5.1；本批 Q3 用直接构造 `tir2` 补齐）。
- ⛔ 未测 **v1 语料**（范围外）。

**否定性结论的两种独立手段复验**
- 「只改 `paths.form` 不改 `.jet` ⇒ import 悬空」：① 静态——`.jet:5` 的 import 路径是字面量、不读 `paths.form`；② 实测——变体 A 的 `scc_routes.ts` 32/32 与基线**逐字节相同**，而对应文件已改名 ⇒ 悬空。
- 「既有语料不存在『同实体 >2 form 页』」：① R22-A 已对 10 份 v2ir golden 枚举（`form = 2×list`）；② 本批对 32 份可渲染语料实测：变体 B 下路由 path 集合 32/32 与基线一致（若存在第 3 页，其 path 会新增 ⇒ 集合必变）⇒ 两法一致。

---

## 8. 对 Q1 / Q4 决策的**直接含义**（只陈述证据，不越权裁决）

**对 Q1（`:410/:437` 该不该改读 `PageMode`）**：
- `Mode` 值域仍只有 `create|edit`：本批合成语料中**两条 edit 页 Mode 相同**，**无法区分**（§5.1）。
- 页的唯一可用键是 **`Path`**（变体 B 用 `Path` 做去重键与命名键，32 语料 + 合成语料均正确）。⇒ **Page 身份的判别器是 `Path`，不是 `Mode`**；`Mode` 可作 create/edit 二值辅助，不能作页键。

**对 Q4（crud 页与 PS 页并存 / 第 4 处硬编码）**：
- **F1（组件按实体命名）确为真障碍**，但**不是唯一障碍**：即便改了 F1，还须同时改 §4 的 ①②③④⑤ 五环，才能让「同实体多 form 页」端到端成立。**只改 F1 是纯破坏性**（§3.2）。
- 三环齐备（组件/路由/import）**不可能靠「只调一个模板变量」实现**：因为**路由条目的 path 来自"页面"、组件文件名来自 `paths.form`、import 名来自 `.jet` 字面量**，**三者当前不同源** ⇒ 要一致，**必须把「页身份」提升为渲染上下文的单一事实源**，让三者都从它派生（本批变体 B 即此形态：`formComponentName(entity,path)` 一处定义，文件/import/路由同源）。
- **并存场景的风险形态**：本批实测，在 HEAD 下「同实体第 3 条 form 页」表现为 **静默缺失**（§5.2）——**不是报错**。若要避免「编译成功、功能缺失」，**需要在渲染层建立「页 → (组件,import,路由)」的完整性校验**（本批只证明缺陷，未设计校验）。

---

## 9. 未解决项

1. **未给「并存去重」定规则**：PS 页与 crud 页**同 `(entity,kind,path)`** 如何裁决（报错 / 覆盖 / 显式标记）——本批范围外，**未构造 PS 输入**（PS 进不了 PageCap）。
2. **未做「页完整性校验」设计**：本批只暴露「静默缺失」，未设计任何闸门（按纪律「塞垃圾必须变红」，此处**尚无闸门**）。
3. **变体 B 全是在 `tir2` 层构造**：`crud` pattern 与 `PS` 都产不出第 3 条 form 页 ⇒ **真实流水线无法复现该场景**，端到端（`scc compile`）只覆盖到既有 32 语料。要真正端到端，仍须先建「PS→PageCap/Page 生成器」（与 R23 §19.7 结论一致）。
4. **`Mode` 的消费点未穷举**：本批只确认它不足以做页键；它在全仓的其它消费点未逐点复核（本项目纪律 §7「只改一层不等于改全仓」）。
5. **测试断言的更新清单未做**：变体 B 会让 `render/v2` 12 个 + `compile` 2 个断言失败，**未修改任何断言**（本批纪律）；其更新属实现批。
