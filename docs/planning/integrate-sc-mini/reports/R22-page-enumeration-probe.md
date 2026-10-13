# R22 探针报告：form 路由「逐页枚举」实测

- 探针：r22-probe（R22-A 批）
- 隔离副本：`/tmp/r22-probe`（`git worktree add --detach ... fc9c384`）
- 基线 commit：`fc9c384`（MAIN 分支 `integrate/sc-mini`）
- 性质：**只测量，不交付功能**。改动只在隔离副本，未 `git add` / `git commit`；本报告是唯一进 MAIN 的产物。

---

## 1. 一句话结论

在**本仓现有全部 10 份 v2 语料**（每个实体恰好 `create`+`edit` 两条 form 页）上，把 form 路由从「按 list 页字面展开 3 条」改成「逐页枚举」后：**路由条目与 `.vue` 组件在数量与内容上完全不变**，唯一可观测的产物变化是 `scc_routes.ts` 里**多出 N 条重复 import**（N = 实体数）——而重复 import 是**非法 TS**；真正被修好的场景（实体只有 `create` 无 `update`）**在本仓语料里一个都没有**，我用合成输入单独实测确认了该场景下旧模板会产出**悬空 `/:id/edit` 路由**。

---

## 2. 改动前后对照数字表（同一手段、口径写明）

### 2.1 测量手段与口径

| 项 | 口径 |
|---|---|
| 渲染命令 | `/tmp/scc-regress/r22-probe-501/scc compile examples/<ex> -o <out> --backend laravel --frontend <fe>` |
| 前端产物位置（**实测定位**） | `<out>/frontend/src/views/*.vue` 与 `<out>/frontend/src/router/scc_routes.ts` |
| `.vue` 计数 | `ls <out>/frontend/src/views/*.vue \| wc -l` |
| 路由条目计数 | `grep -c "path: '" <out>/frontend/src/router/scc_routes.ts`（含 `{path:'/'...}` 重定向 1 条） |
| 目录内容对比 | `diff -rq <before>/frontend <after>/frontend` |
| IR golden | 隔离副本内 `regress.sh regen v2ir` → `git -C /tmp/r22-probe diff --stat` |
| conformance | **单跑 · `presentation.x6` · 不带 `--level`**：`<bin> conformance --extension presentation.x6`；基线 T0 = 77 |

⚠️ 关于 conformance 口径：skill 脚本 `regress.sh conformance` 内部**硬编码** `--level all`，与本批「不带 `--level`」口径不符，故我**绕开脚本**直接调用二进制，只加 `--extension presentation.x6`。

### 2.2 主表（vue-tdesign 与 vue-cap 结果逐项相同）

| 示例 | 实体数 | IR 页数 | `.vue` 前 | `.vue` 后 | 路由行 前 | 路由行 后 | `scc_routes.ts` 精确差异 |
|---|---|---|---|---|---|---|---|
| quote-to-cash | 7 | 21 | 14 | 14 | 22 | 22 | **+7 行重复 import，0 行路由改动** |
| led-erp-full | 13 | 39 | 26 | 26 | 40 | 40 | **+13 行重复 import，0 行路由改动** |
| crm | 3 | 9 | 6 | 6 | 10 | 10 | **+3 行重复 import，0 行路由改动** |

补充实测：
- **`.vue` 文件内容逐字节相同**：三个示例 × 两个 target，`diff -rq .../src/views` 输出均为空（0 差异）。
- **路由数组逐字节相同**：`diff` 的 `-0` 行删除、`+N` 行新增全部落在 import 段；`export const routes` 段与基线完全一致。N 恰好等于实体数（每个实体一条重复的 `<Entity>Form` import）。
- 路由条目数为何「不变」：旧口径 = list 页数 × 3；新口径 = list 页数 × 1 + form 页数 × 1。而**本仓每个实体都恰好 2 条 form 页**（见 2.3），故两者恒等。
- `.vue` 计数为何「不变」：组件输出路径是 `src/views/{{ .Entity }}Form.vue`（`templates/vue.v2/target.v2.yaml:66`），**只按 Entity 命名**。create 与 edit 两个 form 上下文写出**同一个文件**，`Writer.Write` 静默覆盖、后写者（IR 顺序中靠后的 edit 页）胜出 ⇒ 组件数不增，内容 = edit 页渲染结果（实测与基线 create 页渲染字节相同）。

### 2.3 语料事实（枚举确认，非抽样）

对 `internal/compile/testdata/v2ir/*/frontend.ir.v2.yaml` 全量统计（10 份）：

```
conformance-level1-quote-to-cash: list=7  form=14
conformance-level2-lifecycle:     list=1  form=2
conformance-level2-unit-conversion:list=1 form=2
conformance-presentation-x6:      list=1  form=2
crm:                              list=3  form=6
led-erp-full:                     list=13 form=26
led-erp:                          list=11 form=22
lookup-demo:                      list=2  form=4
procurement:                      list=4  form=8
quote-to-cash:                    list=7  form=14
```

**10/10 满足 `form = 2 × list`**。⇒ 本仓语料中不存在「只有 create」或「只有 edit」的实体，主表因此看不到枚举的价值（也看不到它的坏处，除重复 import）。

### 2.4 IR golden（测量 1）

`regress.sh regen v2ir` 后 `git diff --stat`（隔离副本）：

- 改动前：无任何文件变化。
- 改动后：仅 3 个源/模板文件变化，**0 个 golden 文件变化**。

```
internal/render/v2/context_frontend.go          | 23 +++++  17 -----
templates/vue-cap.v2/overlays/scc_routes.ts.jet |  2 +     5 -
templates/vue.v2/overlays/scc_routes.ts.jet     |  2 +     5 -
```

⇒ 该改动**完全不触碰 v2 前端 IR golden**（渲染层在 IR 下游，符合预期，实测确认）。第二独立手段：`regress.sh regen v2ir` 的 `go test ./internal/compile/...` 全部通过（脚本未打印 failure 行）。

### 2.5 conformance presentation.x6（测量 3）

| | 改动前 | 改动后 |
|---|---|---|
| T0 compiler | **77 passed, 0 skipped** | **77 passed, 0 skipped** |
| T1 target static | 0 passed, 0 skipped | 0 passed, 0 skipped |
| T2 behavior | 0 passed, 0 skipped | 0 passed, 0 skipped |
| rc | 0 | 0 |

⇒ presentation.x6 口径下**指标无变化**（一致）。原因：presentation.x6 校验的是 IR，不经过 `scc_routes.ts.jet` 渲染路径。

`regress.sh build`（只 build 一次，复用）：rc=0。

### 2.6 合成输入：一侧动词子集（本批价值场景，**用新旧两个二进制各实测一次**）

把 `examples/crm` 复制到 `/tmp/r22-synth`，将 Customer、Contact 的 crud 动词子集改为 `actions: [list, create, get]`（**去掉 update ⇒ 无 edit 页**）；Visit 保持全 crud。IR 页数 = 7。

| | 旧二进制（基线） | 新二进制（逐页枚举） |
|---|---|---|
| 路由条目 | **10**（1 redirect + 9 = 3 list × 3） | **8**（1 redirect + 7） |
| 是否含悬空 edit | **是**：`/customers/:id/edit`、`/contacts/:id/edit`（IR 无对应页） | 否，7 条恰等于 IR 7 页 |
| `.vue` | 6 | 6 |
| 重复 import | 0 | 1（VisitForm，仅 Visit 有 create+edit） |

⇒ **实测确认**：一侧子集下，旧模板会为**不存在 edit 页的实体**登记 `/:id/edit` 路由（悬空）；逐页枚举后路由集与页集精确对齐。该场景在仓库现有 10 份语料中**不存在**（2.3 已枚举确认）。

### 2.7 附带实测：render/v2 单测被打破

`regress.sh test ./internal/render/v2`：**3 个测试 FAIL**

```
FAIL: TestRenderFrontendFixture
FAIL: TestFrontendOnceOutputsExpand
FAIL: TestActionMountPointIsWhatDemandsTheLabelVocabulary
原因（三者相同）：page /customers/:id/edit: field owner: reference selector reads catalog "User"
      which the wire contract composes no lookup source for
```

根因（实测 + 代码）：`buildFormPageContext` 对 reference 字段按 **该页的 path** 取 wire lookup（`wireLookupPaths(r.Wire, p.Path)`，`context_frontend.go:610`）。旧行为只建 create 页上下文；改成逐页后 edit 页上下文也被建，而这三个 fixture 的 hand-written wire **只为 `/customers/create` 声明了 lookup view**（`pipeline_frontend_test.go` fixtureWire），edit 页取不到 ⇒ 编译期硬失败（闭环纪律，非静默）。

**真实流水线未受影响**：quote-to-cash / led-erp-full / crm 全部编译成功（rc=0）；`led-erp-full` 的 `LinkmanForm.vue`（IR 顺序中由 **edit 页**最后写出）实测解析出 `http.get('/api/partners')`，证明真实 wire 为 **edit 页 path** 也组合了 lookup view。⇒ 上述失败是 **fixture wire 声明不完整被逐页化暴露**，不是产品缺陷。

---

## 3. 改动清单（`文件:行号` + 改了什么）

均位于隔离副本 `/tmp/r22-probe`（基线 `fc9c384`）：

1. **`internal/render/v2/context_frontend.go`**
   - `:31-32`：`Routes` 字段注释改为「每页一条路由」（原「每 list 页一条」）。
   - `:44-54`：`FrontRouteView` 增加字段 `Component string`（`<Entity>List` / `<Entity>Form`），使模板不再自行推导组件名。
   - `buildFrontendAppContext`（原 `:314-323`）：由「只收 `Kind=="list"`」改为遍历全部页，`list→Entity+"List"`、`form→Entity+"Form"`；`LandingPath` 改为显式取**第一个 list 页** path（原取 `Routes[0].Path`，语义不变——IR 首页即 list）。
   - `buildFrontendPageContexts`（原 `:406-421`）：删除按路径判 create 的 `continue`；去重键由 `formSeen[p.Entity]` 改为 `formSeen[p.Path]`。**`buildFormPageContext` 用的是 `p.Path`（`:592`），确认组件拿到的是本页 path**，此点无需改。

2. **`templates/vue.v2/overlays/scc_routes.ts.jet`**：由「range list 页展开 3 条」改为「逐页枚举，每页 1 import + 1 route，component 取 `.Component`」。

3. **`templates/vue-cap.v2/overlays/scc_routes.ts.jet`**：与第 2 项**内容完全相同**。
   - 自证：改动前两份 md5 均为 `b4c378dac114973c60661ebec4e4cd76`；改动后两份 md5 均为 **`b6f1c674333e3cbadbfa513e3d2421fe`**（一致）。

**第 3 步是否被迫改了 context 结构？** 是。
- 原 `Routes` 载体只有 list 页、且没有组件名字段，模板无法「每个 form 页各出 1 条」。
- 改动量：`FrontRouteView` 加 **1 个字段**（`Component`）；`buildFrontendAppContext` **1 处**逻辑改写（list-only → 全页 switch）。合计 **1 结构 + 1 函数**，无其它文件。
- ⛔ 未改 `internal/pattern/crud.go`（本批明令不动）。
- ⛔ 未改 `target.v2.yaml` 的 `paths.form`（组件命名仍是 `{{ .Entity }}Form.vue`）——这正是 §2.2 组件碰撞的根因；若要真正「每页一个组件文件」，必须动这里，但本批范围不含。

---

## 4. 诚实声明

**实测（有命令与数字）**：§2 全部数字；§2.6 新旧二进制对照；§2.7 render/v2 三处失败及其报错；两份模板 md5 自证；conformance 77；regen v2ir 0 golden 变化；`.vue` 逐字节相同；路由数组逐字节相同。

**推演（静态阅读，未实测）**：
- 「重复 import ⇒ 非法 TS（Duplicate identifier）」：未跑 `npm run typecheck`（本批不跑 T1，且本机无 npm 流程）。属语法层静态判断。
- 「按 `p.Path` 去重可合并重复路径的页」：代码行为，但**本仓无任何输入触发**（无重复 path 的语料），未实测。
- 「PS 声明页与 crud 页并存时，同实体两个 form 页会撞 `<Entity>Form`」：由 `target.v2.yaml:66` 命名规则推演；未构造 PS 输入实测。

**否定性结论复验**：分两点，各两种独立手段。
- 「渲染产物没有 committed golden」：① `git ls-files '*.vue'` → 只有 `baselines/led-erp-handwritten/**`（手写基线，非生成）；② `git grep -l RouteRecordRaw` → 只有 4 份模板 overlay 与 skeleton 的静态 `scc_routes.ts`。两法一致 ⇒ 生成物仅在 `scc compile` 输出目录存在。
- 「IR golden 不受影响」：① regen 后 `git diff --stat` 0 golden；② 改动仅在 `internal/render/v2` + 模板，IR 由其上游 lowering 产出，二者无调用关系。

**未执行项**：
- `targets.x6`（本批明令不跑）。
- `--level 2` / 全量 conformance（已登记间歇故障，本批不需要）。
- T1 target static（npm/typecheck）——本机无此流程，且重复 import 注定不过。
- `go test ./...` 全量（只跑了受影响的 `./internal/render/v2`）。
- 未构造 PS 声明页输入（Q4 并存场景只到推演层）。

---

## 5. 对本批待决问题的实测含义

### Q1：第 2 处 `:410` 该不该改读 `p.Mode`？

**实测事实**：
- `tir2.Page` **确实携带** `Mode`（`internal/tir2/frontend.go:29`，`yaml:"mode,omitempty"`），由 `internal/lower/frontend.go:53` 从 `PageCap.Mode` 填充；`internal/compile/testdata/v2ir/quote-to-cash/frontend.ir.v2.yaml` 实测含 **14 行 `mode:`**（7 create + 7 edit）。
- 逐页化后**能编译成功**，靠的是**按 `p.Path` 去重/建上下文**，不是 Mode。
- 逐页化**暴露**了「form 页上下文按自身 path 读 wire lookup」的耦合：缺 view 的页会**编译失败**（§2.7，3 个 fixture 实测）。

**实测含义**：
- `Mode` 的值域实测只有 `create|edit` 两个。对「1 create + 1 edit」它**足以**区分二者；但**无法区分同实体的两条 edit 页**（值相同）。若 PS 能声明页，同实体多 edit 页是合法输入 ⇒ **只读 Mode 不够**。
- 本次唯一产生正确结果的键是 **`Path`**：它是分页的唯一鉴别器，且已驱动 wire lookup 的按页解析。**结论：`Mode` 可作辅助（判 create/edit），不能作页枚举/去重键；去重键必须是 `Path`。**

> 强度：由实测（语料枚举、fixture 失败、mode 值域）+ 代码阅读支持「Mode 不足以枚举页」；不主张「一定不能用 Mode」——它在 create/edit 二值上可用。

### Q4：crud 生成的页与 PS 声明的页并存时怎么办？

**实测事实**：
- 仅 crud 语料下，逐页枚举使**路由条目数不变、`.vue` 数不变、`.vue` 内容不变**，只多出 N 条重复 import（§2.2）。
- 组件输出路径**按 Entity 命名**（`target.v2.yaml:66`）：同实体的两个 form 页写**同一个文件**，静默覆盖（`Writer.Write`，`emit.go:31-37`），后写者胜（§2.2）。
- 一侧子集（无 update）时新模板路由集与页集精确对齐，旧模板产生悬空 edit 路由（§2.6）。

**实测含义**：
- **并存的核心风险不在 form 页上下文，而在组件命名与 wire lookup 覆盖**：
  1. 组件文件按 `Entity` 命名 ⇒ 同实体第 2 个 form 页（无论是 crud 的 edit 还是 PS 新增页）会**覆盖**，得到的产物数量不增、内容丢失。要真正「每页一个组件」，必须让 `paths.form` 含 path/mode，**这是 context 层之外的第 4 处改动**，本批未做。
  2. PS 新增 form 页若其 path **没有对应 wire lookup view**，逐页化后**编译直接失败**（§2.7，实测）——这既是保护（不静默）也是新的 PS 输入约束。
  3. PS 页若与 crud 页 **path 完全相同**，按 path 去重会合并为一条（代码如此，**未实测**）。
- 因此对 Q4 的实测支持是：**「逐页枚举」把风险从「有组件无路由」转移成「路由正确、但组件按 Entity 碰撞 + wire 必须逐页有 view」**。若 PS 允许同实体多 form 页，必须同时改组件命名方案；只改 context_frontend.go + 模板会产出**重复 import 且组件互相覆盖**的产物——**编译仍然成功**（`scc compile` rc=0 实测），再次落入「编译成功、功能缺失」的陷阱。

---

## 6. 备注：改动仍在隔离副本

`/tmp/r22-probe` 中的改动（§3）**未提交**，符合探针纪律。清理见另附回报。
