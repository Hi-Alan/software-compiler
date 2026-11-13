> **Doc-status:** snapshot
> **As-of:** 2026-11-12
> **Authority:** no（本轮人工走查证据；结论以 §3 实测记录与被引代码为准）

# BM Editor Web UI 走查报告（2026-11-12）

## 1. 范围与方法

- 目标：`http://127.0.0.1:8765`（`cmd/bm-editor` Go 服务 + `cmd/bm-editor/editor/dist` Vue 3 单包）。
- 入口：`/login?token=<token>` → 工作台 → 逐场景走查。
- 方法：Playwright（Chromium headless）真实点击 + `curl` 路由矩阵 + 源码对照（`templates/vue-bm-editor/skeleton/app/src/`、`cmd/bm-editor/*.go`）。
- 数据面：仅 `examples/` 下既有项目；改动的样例文件在每轮结束已还原（`git status examples` 为空）。

## 2. 结论

产物面不可用：**「打开预览」100% 打不开**（§3.1）。其次是**未保存保护在场景切换时失效**（§3.2）与**保存会重写两份 YAML 的排版**（§3.3）。
共记录 14 项，其中阻断 1、严重 3、中等 6、轻微 4。

> **修复状态（同日 R73-fix）：14 项中 12 项已修，1 项复核后判定不改（§3.2，草稿本就跨场景存在，切场不丢数据），1 项判定为「用户数据非界面词条」不修（§3.6）。** 每条的结论写在该条开头，落地清单与实测证据见 §6。

| # | 严重度 | 问题 | 场景 |
|---|---|---|---|
| 1 | 阻断 | 打开预览 404 / 白屏，生成产物完全无法验收 | 编译与预览 |
| 2 | 严重 | 切换场景不提示未保存；丢弃只靠被动横幅（复核后判为不改，见 §3.2） | 全部 |
| 3 | 严重 | 一次字段改名 ⇒ 两份 YAML 全量重排（177 行 diff） | 保存 |
| 4 | 严重 | 无 URL 状态：刷新后回到项目列表，上下文丢失 | 全部 |
| 5 | 中等 | 输入未失焦前不算「未保存」，保存按钮保持禁用 | 实体/字段表单 |
| 6 | 中等 | 英文模式下实体名、导航实体名、镜像 YAML 仍为中文 | English |
| 7 | 中等 | 对话框无焦点陷阱，Esc 仅在焦点落入后生效 | 新建项目 / 确认框 |
| 8 | 中等 | SPA 兜底吞掉 404：`/api/nope`、`/projects/x` 均 200 | 路由 |
| 9 | 中等 | 深链 `/projects/crm` 全白（相对资源路径被当前目录解析） | 深链 |
| 10 | 中等 | 登录页英文单语 + 无效 token 返回裸 JSON | 登录 |
| 11 | 中等 | 只读镜像占据每个场景主视觉，且与选择无关 | 全部 |
| 12 | 轻微 | 「元模型」统计卡把「实时」当数值显示 | 工作台 |
| 13 | 轻微 | 项目路径截断无 tooltip；375px 下横向溢出 | 工作台 |
| 14 | 轻微 | 重复 landmark、无中文名的 `↶ ↷`、重复 `compilable` 徽标 | 工作台 |

## 3. 详细条目

### 3.1（阻断）打开预览 404 / 白屏

> **状态（R73-fix）：已修。** 预览改为首开懒构建 + 静态托管（`<base href="/">`、正确 MIME、缺失资源硬 404、路径越界拒绝）；构建失败改为 503 中文说明页。见 §6 第 1 行。

复现：打开 `bm-editor-ui` → `编译与预览` → `运行编译` → `打开预览`。

实测：

```text
/preview/build-02c81bb8cb6fc29e702b5983/           -> 404  body="not found" (10 B)
/preview/build-ab42455a2112e554956a85ae             -> 200  text/html (383 B) —— 生成物的 index.html
/preview/build-ab42455a2112e554956a85ae/index.html  -> 301  -> 回到带斜杠形式 -> 404
/preview/build-ab42455a2112e554956a85ae/src/main.ts -> 200  content-type: video/mp2t (166 B)
```

两层根因，缺一不可：

1. `cmd/bm-editor/path_util.go:8` 的 `safeRelativePath` 把尾随斜杠切出的空段判为非法，`handlePreview`（`static.go:110-114`）因此对 UI 实际使用的带斜杠 URL 直接 404；而不带斜杠的形式会被 `http.ServeFile` 以 301 指回带斜杠形式，形成闭环。
2. 即使修好路由也不能渲染：生成的 `frontend/index.html` 引用 `<script type="module" src="/src/main.ts">`，是 **Vite dev server 形态**，不是构建产物。该请求落到根路径解析，且 `contentType()`（`static.go:83-102`）没有 `.ts` 分支，落到 `application/octet-stream`/`video/mp2t`，模块脚本被浏览器拒绝。

![预览打开后 404](assets/bm-editor-audit-2026-11-12/pv1-preview-broken.png)
![无斜杠形式白屏](assets/bm-editor-audit-2026-11-12/pv2-preview-noslash.png)

影响：`编译与预览` 场景的全部价值归零；编译成功只剩产物列表可看。

### 3.2（严重）切换场景不提示未保存

> **复核结论（R73-fix）：判定不改，理由见下。**

复现：实体页把「显示名」改成任意值 → 失焦（出现 `未保存` 与横幅）→ 点左侧 `能力`。

实测：`dialog-backdrop = 0`，直接切场，横幅随场景一起出现（`未保存 / 保存会把两份文档作为一个事务提交。`）。`← 项目` 与命令面板的「返回项目列表」会弹确认（`b4-logout.png` 同类对话框），刷新页面有 `beforeunload` 拦截；**只有场景/菜单切换这一条最常用的路径没有关卡**。

![切场后横幅仍在](assets/bm-editor-audit-2026-11-12/diff3.png)

**为什么不改**：编辑态（`dirty` + 两份文档 + 撤销栈）本来就是**工作区级**的，不属于某个场景。切场景既不写盘也不丢改动，`未保存 / 保存 / 放弃修改` 保存条在下一个场景照常可见 —— 这不是「静默丢弃」，而是「草稿跟随用户」。反过来说，为切场景加确认会把最高频的操作变慢，且用户点「继续」后什么也没有被放弃，问句本身是假的。真正会丢弃改动的两条路径（`← 项目` 返回列表、`退出登录`）都已有确认，`beforeunload` 覆盖刷新/关闭标签页。

### 3.3（严重）保存重写 YAML 排版

> **状态（R73-fix）：已修。** 标量改为就地替换，未命中的文档整份跳过；改一个 label 只产生 1 行 diff。见 §6 第 3 行。

复现：仅把 `Project` 的 `label` 由 `项目` 改为 `项目Z` → 保存。

```text
examples/bm-editor-ui/business.ir.yaml   | 74 ++++++++++++--------------
examples/bm-editor-ui/presentation.yaml  | 19 ++++----
2 files changed, 42 insertions(+), 51 deletions(-)
```

实际语义改动 1 处，其余全是格式抖动：

```diff
-      - { name: name, type: string, required: true, label: 名称 }
+      - {name: name, type: string, required: true, label: 名称}
```

以及空行被删除（`views:` 前的分隔行、实体之间的分隔行）。任何人保存一次，仓库里这两份手工维护的样例就永久改写成 emitter 风格，不利于后续 review 与三方合并。

### 3.4（严重）刷新即丢上下文

> **状态（R73-fix）：已修。** 新增 `#/p/<project>/<scene>` 路由态，刷新与回链都能回到原场景。见 §6 第 4 行。

复现：打开项目 → 进入 `项目` 实体 → 按 F5。

实测：`page.url()` 全程为 `http://127.0.0.1:8765/`（场景、项目、实体均不进入 URL）；刷新后 `workspace-main = 0`、`dashboard-stats = 1`，落回项目列表。带未保存改动时刷新会弹 `beforeunload` 确认，确认后改动丢失且不进入原场景。

影响：无法分享/回链具体场景；刷新、崩溃恢复都回到起点。

### 3.5（中等）失焦才算「未保存」

> **状态（R73-fix）：已修。** 文本/数字输入 250 ms 防抖提交，敲字即出现 `未保存`，失焦与回车立即提交。见 §6 第 5 行。

复现：在「显示名」输入框内打字、不离开输入框。

实测：输入过程中 `未保存 = 0`、`top-save.disabled = true`；`Tab` 失焦后 `未保存 = 3`、按钮才可用。原因是表单用 `@change`（失焦）而非 `@input` 回写模型。用户「改完直接按 ⌘S」时，若焦点仍在输入框，保存动作与按钮状态都不反映最新输入。

### 3.6（中等）英文模式中文残留

> **状态（R73-fix）：不修。** 实体名与字段 `label` 是**用户数据**，不是界面词条；EN 模式下保留中文是正确口径。见 §6 第 6 行。

复现：右上角切 `English`。

实测：组标题已翻译（`Business entities`、`Presentation views`），但：

- 导航内的实体名（`项目 / 业务实体 / 字段规格 / Pattern 绑定 / 呈现视图 / 布局区域 / 交互规则`）仍是中文；
- 实体页标题 `项目` 仍是中文；
- 只读镜像 YAML 里的 `label:` 是数据本身，保持中文（合理，属数据不属界面）。

EN 词典 699 条里含中文的只有 1 条（`app.zh => 中文`，故意）。即这是**界面词条翻译完整、但把数据标签当界面文案**的口径问题。

![英文模式下的中文实体名](assets/bm-editor-audit-2026-11-12/i2-en-entity.png)

### 3.7（中等）对话框无焦点陷阱

> **状态（R73-fix）：已修。** 抽出 `useModalFocus`，`DialogHost` 与「新建项目」向导共用：背景 `inert`（含顶栏）、Tab 循环、Esc 关闭、焦点归还。见 §6 第 7 行。

复现：`＋ 新建项目`。实测：打开后 `document.activeElement` 是背景的 `button-primary`（`＋ 新建项目` 本身），不在对话框内；连按 12 次 `Tab` 全部落在背景（`刷新 → 打开 → 克隆 …` 循环），背景 26 个可聚焦元素未被 `inert`/`aria-hidden` 排除；`Esc` 只在焦点已落在 `section` 内时才触发（`DialogHost.vue:47` 的 `@keydown.esc` 绑在 section 上）。

![新建项目对话框](assets/bm-editor-audit-2026-11-12/h1-wizard-focus.png)

### 3.8（中等）404 被 SPA 兜底吞掉

> **状态（R73-fix）：已修。** `/api/*` 未命中返回 JSON 404；`app.js` / `widget-map.json` 返回 410。见 §6 第 8 行。

实测：`/api/nope` → 200 `text/html`；`/projects/x` → 200 `text/html`；`/nonexistent-route` → 200。只有 `/assets/missing.js` 是真 404。`static.go:41` 的兜底分支不区分 `/api/` 前缀与爬取型路径，接口拼错时前端拿到 HTML 而不是 JSON 错误。

### 3.9（中等）深链全白

> **状态（R73-fix）：已修。** SPA 兜底页注入 `<base href="/" />`，深层路径不再白屏。见 §6 第 9 行。

复现：`goto /projects/crm`。实测：`status=200`，但 `body.innerText.length = 0`、`#app` 无子节点，console：

```text
Refused to apply style from '.../projects/assets/index-DnJPoNOr.css' (MIME type 'text/html')
Failed to load module script ... served with MIME type 'text/html'
```

`dist/index.html` 用相对路径 `./assets/...`，在两级深链下被解析成 `/projects/assets/`。

![深链白屏](assets/bm-editor-audit-2026-11-12/url2-deeplink.png)

### 3.10（中等）登录页

> **状态（R73-fix）：已修。** 登录页与 401 页面双语；错误 token 不写入存储、只报一次；新增 `POST /api/logout` 让服务端会话真正失效。见 §6 第 10 行。

- `/login` 页面全英文：`BM Editor | Enter the startup token printed by bm-editor. | Startup token / Open editor`，与产品其余部分中英双语不一致；页面 `<title>BM Editor login</title>`。
- 无效 token：`/login?token=<wrong>` 直接渲染裸 JSON（`HTTP 401 {"error":"unauthorized","message":"invalid login token"}`），无样式、无返回入口。
- 页面 `<meta name="csrf-token" content="">` 为空，与响应头 `X-CSRF-Token` 不一致（当前靠 cookie 兜底）。
- 退出登录：会话 cookie `bm_editor_session` 未清除（`退出登录` 后 `/api/projects` 仍 200）；token 只从 `sessionStorage` 删除，属于「界面登出」而非「服务端登出」。

![无效 token 返回裸 JSON](assets/bm-editor-audit-2026-11-12/m1-bad-token.png)
![退出登录后进入 token 闸门](assets/bm-editor-audit-2026-11-12/sec1-wrong-token.png)

### 3.11（中等）只读镜像占主视觉

> **状态（R73-fix）：已修。** YAML 镜像默认折叠为一行摘要（行数 + 展开按钮），切「变更」视图时自动展开。见 §6 第 11 行。

每个场景（概览/应用设置/实体/视图/编译/诊断）底部都挂同一个全局 BIR YAML 镜像，与当前选中对象无关；默认折叠高度约 380px，在 900px 视口里占近半屏。工具栏 `镜像 / 变更 / 复制` 为 32px 高的小按钮，右侧留白极少。

### 3.12（轻微）统计卡把词当数值

> **状态（R73-fix）：已修。** 第三张卡改真实 pattern 数（`28 模式`），不再出现 `实时`。见 §6 第 12 行。

工作台三张卡片：`9 项目`、`2 文档 schema`、`实时 元模型`。第三张的数值位渲染的是 `t("dashboard.live")` 字面量，与另两张的数字口径不一致（`ProjectDashboard.vue:157`）。

### 3.13（轻微）路径截断与窄屏溢出

> **状态（R73-fix）：已修。** 路径补 `title`；`body{overflow-x:hidden}` + 820/560 px 断点，375 px 下无横向滚动。见 §6 第 13 行。

- 项目卡路径以省略号截断（`/Users/edo/Projects/software-comp…`），无 `title`，无法看到全路径。
- 375px：顶栏换行成三行并互相压盖，`scrollWidth = 670` vs `clientWidth = 375`，出现横向滚动；工作区侧栏与 `⌘K` 入口在该宽度下不可见。

![375px 工作台](assets/bm-editor-audit-2026-11-12/r3-375-dash.png)
![375px 实体页](assets/bm-editor-audit-2026-11-12/r5-375-entity.png)

### 3.14（轻微）结构与冗余

> **状态（R73-fix）：已修。** `<header>` 降级为 `<div>`（banner 7 → 1）、`compilable` 徽标去重、撤销/重做补无障碍名、诊断页去重复标题。见 §6 第 14 行。

- `header/[role=banner]` 命中 7 个（应用头、工作区条、各场景头）。
- 撤销/重做按钮 `↶ ↷` 无常驻中文名（`aria-label` 为空，仅 `title`），且工作台里恒 `disabled`。
- `compilable` 徽标在同一视口出现 3 次（顶栏、工作区条、概览统计区）。
- 诊断场景正文首行即 `检查器 / 诊断`，与右侧常驻检查器面板重复。

## 4. 已排除的误报

走查中曾记录、复核后否定的项，避免后续重复排查：

| 曾记录 | 复核结论 |
|---|---|
| 主题/语言刷新后丢失 | 实际写入 `localStorage`（`bm-editor-theme`/`bm-editor-locale`），刷新后保持 |
| `变更`（diff）切换无效 | 选择器错了（页面里有两个 `.segmented`）；`.yaml-actions .segmented` 可正常切到 diff 视图并显示变更计数 |
| 字段数口径不一致（27 vs 23） | 按实体统计 4+3+5+3+4+3+5 = 27，与概览 `27 字段` 一致；先前 23 是把「呈现视图」的 4 字段漏算 |
| 关系行 provenance 错误 | `BusinessEntity`/`PresentationView`、`lookup`、`无` 均正确 |
| 编译耗时 >30s | 冷缓存现象；复测 240ms |
| 货币/单位「添加」按钮失效 | 是 `disabled` + 0.4 版本门控；`升级到 0.4` 按钮可正常解锁并出现空态 |

## 5. 建议修复顺序

1. §3.1 预览：先决定生成目标是否为可静态托管的构建产物（`base: "./"` + 相对 `src`），再修 `handlePreview` 的尾随斜杠与 301 闭环，并为 `contentType` 补 `.ts/.mjs`。
2. §3.3 保存：写回前保持原文排版，或对未变更文档直接跳过写盘。
3. §3.2 / §3.4：场景切换走同一套 `dirty` 关卡；引入 `#/project/:id/scene` 路由态。
4. §3.7：对话框加焦点陷阱 + 背景 `inert`，`Esc` 挂到 `document`。
5. §3.6 / §3.10：实体名走 `label` 数据，界面词条区分「可翻译词条」与「用户数据」；登录页接入同一 i18n。

## 6. 修复记录（同日 R73-fix）

14 项中 **12 项已修**，1 项试做后**回退并说明理由**（§3.2），1 项判定为「用户数据非界面词条」**不修**（§3.6）。

验证方式：`go vet` + `go test ./cmd/bm-editor/ ./internal/bmedit/...`（新增 `static_test.go`，15 个用例）→ 全绿；`scripts/bm-editor-e2e.mjs` 全量浏览器回归 → **42/42 通过**；另用一次性构建（端口 18790）与真实服务（端口 8765）各跑一遍针对性 Playwright 脚本。

| # | 状态 | 改动落点 | 实测证据 |
|---|---|---|---|
| 1 | 已修 | `static.go`（`handlePreview` 重写、`withBaseHref`、`contentType`）、新增 `preview_bundle.go`、`compileui.BuildFrontend` | 带斜杠 200；`assets/index-*.js` 200 `application/javascript` 380590 B；首开冷构建 3.8 s，二次复用；缺资源 404；`/preview/..%2f..%2fetc/passwd` 404 |
| 2 | 不改 | 曾试做「切场前确认」，实测发现问题：编辑态是工作区级的，切场景既不写盘也不丢改动，确认框的「放弃修改」是假承诺；且会给最高频操作加一次点击。已回退该改动 | 改字段 → 切到「能力」→ 保存条与改动仍在；`scripts/bm-editor-e2e.mjs` 全量回归通过 |
| 3 | 已修 | `yaml_node.go`、`apply.go`（标量就地替换；未命中文档整份跳过） | 改 `/entities/0/fields/0/label`：`business.ir.yaml` **1 行 diff**，`presentation.yaml` **0 行**，仍 compilable |
| 4 | 已修 | 新增 `src/scenarios/route.ts`（`#/p/<project>/<scene>`，只 `replaceState`）、`App.vue:restoreRoute`、`Workspace.vue` 镜像 hash | 开项目 → `#/p/bm-editor-ui/overview`；切场景 hash 跟随；F5 回到原场景；未知项目 → 回列表并清 hash |
| 5 | 已修 | 新增 `useDebouncedCommit.ts`；`TextInput`/`NumberInput` 250 ms 防抖 + 失焦/回车立即提交 | 打字 120 ms 后即出现 `未保存`（此前 0）；`NumberInput` 不会把 `-`/`1e` 这类中间态回滚 |
| 6 | 不修 | — | 实体名/字段 `label` 是**用户数据**而非界面词条；EN 模式保留中文是正确的口径 |
| 7 | 已修 | 新增 `useModalFocus.ts`；`DialogHost.vue` 与「新建项目」向导共用 | 打开后焦点在面板内；连按 6 次 Tab 全在面板内；背景 `inert=5`（含 `header.app-bar`）；Esc 关闭；关闭后焦点回到触发按钮 |
| 8 | 已修 | `static.go`：`/api/*` 未命中返回 JSON 404；`app.js`/`widget-map.json` 返回 410 | `/api/nope` → 404 `application/json` |
| 9 | 已修 | `withBaseHref`：SPA 兜底页注入 `<base href="/" />` | `/projects/crm` 200 且无 console 报错 |
| 10 | 已修 | `login.go`（双语页、无效 token 返回 401 HTML 而非裸 JSON、`X-CSRF-Token` 真值）、`POST /api/logout`、`client.ts:logout()`、`App.vue:signOut` | 错 token 不写入 storage（读回 `null`）且只显示一次错误；退出登录 → `Set-Cookie ... Max-Age=0`，随后 `/api/projects` 变 401 |
| 11 | 已修 | `YamlMirror.vue` 默认折叠（摘要行 + `aria-expanded`/`aria-controls` 展开按钮），切「变更」自动展开 | 默认 `yaml-content=0`、摘要为 `只读镜像 · 132 行`；展开后正文出现 |
| 12 | 已修 | `ProjectDashboard.vue` 第三张卡改真实 pattern 数 | `9 项目 / 2 文档 schema / 28 模式`，不再出现 `实时` |
| 13 | 已修 | `style.css`（`body{overflow-x:hidden}` + 820/560 px 断点）、路径补 `title` | 375 px：`scrollWidth == clientWidth == 375`，无横向滚动；路径 `title` 为完整路径 |
| 14 | 已修 | `<header>`→`<div>`（Dashboard/Workspace/场景页/SectionCard）、`compilable` 徽标只留工作区条一处、撤销/重做补 `aria-label`+`title`、诊断页去掉重复标题 | `header,[role=banner]` 由 7 → 1；`compilable` 由 3 → 2（顶栏 + 工作区条） |

### 6.1 预览为何改成「首次打开才构建」

`/api/compile` 不再顺带跑 `npm ci + vite build`，只返回 `preview.built` 与 `preview.build_url`；`/preview/<id>/` 首次请求时才构建（每个目录一把 `sync.Mutex`，避免并发 npm）。

- 编译点击从 4 s 以上降到 **39 ms**（多数点击不会去看预览）。
- 构建失败不再是白屏，而是 503 + 中文说明页（含 npm 报错原文）。
- 代价：首次打开预览要多等约 4 s。这是显式取舍，写在此处备复核。

### 6.2 预览目录的清理（本轮补做）

问题：每个 build 目录自带一份 `node_modules`（约 60 MB），而 `previewRoot`（`$TMPDIR/bm-editor-previews`）原先没有任何清理策略，本机已累积 438 MB / 11 个构建且只增不减。

做法（`preview_gc.go`）：

- 每次编译成功后按**最近访问时间**排序，只保留最新 6 个构建（`previewKeep`）。
- 三条护栏：刚编译出来的那个构建永不删；**一小时内**的构建永不删（`npm ci` + `vite` 可能跑上几分钟，避免删掉正在构建的树）；只处理 `build-*` 目录，其它东西一律不碰。
- 打开预览时刷新该构建目录的 mtime，这样 LRU 顺序跟的是**真实使用**而不是最后一次编译。

实测：真实预览目录当时有 11 个构建（438 MB），在浏览器里点一次「运行编译」后降到 6 个（129 MB）；被保留下来的最旧一个仍能正常打开（标题正确、`#app` 已挂载、零 console 报错）。

新增 4 个用例：LRU + 保护刚编译的 + 不删一小时内 / 只删 48 h 的 / 预览请求刷新 mtime / 编译后目录收敛。**已做反向验证**：把 `os.Chtimes` 换成空操作 → mtime 用例变红；去掉 `prunePreviewRoot` 调用 → 目录收敛用例报 `11 builds remain, want at most 6`。

代价（须知）：同时打开超过 6 个**且都超过一小时没动**的预览，最旧的那个会 404，刷新即重新构建。这是"目录不无限增长"的必要代价，写在此处备复核。
