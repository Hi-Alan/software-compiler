> **Doc-status:** snapshot
> **As-of:** 2026-11-12
> **Authority:** no（本轮 Playwright 实测证据；结论以 §3 的实测记录与被引代码为准）
> **Supersedes:** —

# BM Editor Web UI 易用性 / 合理性 / 一致性复审（2026-11-12，第二轮）

## 1. 范围与方法

- 目标：`cmd/bm-editor` Go 服务（端口 18865，一次性实例，数据目录 `/tmp/bm-editor-audit/root`）+ 内嵌 Vue 3 单包。源码对照 `templates/vue-bm-editor/skeleton/app/src/` 与 `cmd/bm-editor/*.go`。
- 方法：Playwright（Chromium headless，1440×900 为主，另测 375 / 768 / 1280）真实点击、真实键入、`getComputedStyle` 与 `getBoundingClientRect` 度量、`POST` 请求拦截、对比度按 WCAG 2.1 相对亮度公式现算。
- 覆盖场景：工作台、项目库、概览、应用（设置 / 货币 / 单位 / 能力 / 动作）、业务实体（基本 / 字段 / 关系 / 模式 / 约束 / 提示）、呈现视图（基本 / 列 / 结构 / 交互 / 布局）、诊断、编译与预览、命令面板、新建项目向导、深色与英文模式。
- 数据面：仅 `/tmp` 下 5 个样例项目。`bm-editor-ui/business.ir.yaml` 在测「预览可写」时被服务写入，测完已从备份还原，`shasum` 与测前一致（`4fc5817b…79bdae28`）。

本轮**不与** `bm-editor-ui-audit-2026-11-12.md` 的 14 项重叠：那 14 项的修复结论已复核仍成立（见 §4）。本文只记新发现。

## 2. 结论

可用性骨架良好：删除类操作全部有确认、输入有 250 ms 防抖、可访问名称零缺失、控制台全程无报错、无横向溢出。问题集中在**三处会让人误判状态**的地方：深色模式主按钮看不清、预览页与编辑器无法区分且能写盘、输入框内 `⌘Z` 静默失效。

共 16 项：严重 3、中等 6、轻微 7。无阻断项。

**本轮的 16 项已在同一工作分支修完并复测**，改法与逐项验证见 §7。§3 保留的是修复前的实测记录，作为判定依据不追改。

| # | 严重度 | 问题 | 场景 |
|---|---|---|---|
| 1 | 严重 | 深色模式主按钮对比度 2.37:1（悬停 1.82:1），低于 AA 与 AA-Large | 深色 / 全部 |
| 2 | 严重 | 「打开预览」得到的是同一个可写编辑器，无只读护栏、无预览标识，改动直接落盘 | 编译与预览 |
| 3 | 严重 | 输入框内的 ⌘Z 被全局快捷键吞掉，撤销看似无效，需先失焦再点按钮 | 全部表单 |
| 4 | 中等 | `save-bar` 的 `position: sticky` 全部失效；未保存提示条会被滚出视口 | 全部 |
| 5 | 中等 | 侧栏搜索框聚焦无任何可见指示；无结果时侧栏空白且无文案 | 全部 |
| 6 | 中等 | 字段名清空被静默丢弃，无错误、无未保存、无撤销步；与「应用标题」清空行为相反 | 实体 / 字段 |
| 7 | 中等 | `role="tablist"` 缺 `tabpanel` / `aria-controls`，方向键无效（两处重复） | 实体 / 视图 / 镜像 |
| 8 | 中等 | 命令面板按 Esc 关闭后焦点落到 `body`，不回到触发处 | 命令面板 |
| 9 | 中等 | `compilable` 是唯一未翻译的枚举值，同义状态在项目库显示「就绪」 | 工作区条 / English |
| 10 | 轻微 | 新建项目向导：`创建项目` 恒可点，错误挂在表单底部，名称框无 `aria-invalid` | 项目库 |
| 11 | 轻微 | 中文界面里残留三处英文：`<值> remove`、`aria-label="Diagnostics"`、605 字符参数说明 | 多处 |
| 12 | 轻微 | 主题按钮无 `aria-pressed`，图标在 `☾` / `☀` 间跳且语义反直觉 | 顶栏 |
| 13 | 轻微 | 空态：19 处手写 `.state-card.empty-state`，只有 3 处用 `EmptyState.vue` | 全部 |
| 14 | 轻微 | 无间距 / 圆角刻度 token：65 个 padding、14 个圆角、16 个 gap、14 个字号字面量 | 全站样式 |
| 15 | 轻微 | Toast 覆盖检查器右下部 304 px，且不随悬停暂停（4.2 s / 错误 7 s） | 全部 |
| 16 | 轻微 | 「编译」会先隐式写盘再编译，按钮本身没有任何提示 | 编译与预览 |

## 3. 详细条目

### 3.1（严重）深色模式主按钮对比度 2.37:1

复现：顶栏 → `主题` 切到深色 → 看任意 `.button-primary`（`▶ 编译`、`+ 添加字段`、`+ 添加模式`、`升级到 0.4`）。

实测（`getComputedStyle`）：

| 模式 | 背景 | 文字 | 对比度 | 判定 |
|---|---|---|---|---|
| 浅色 | `rgb(47, 95, 221)` | `rgb(255, 255, 255)` | **5.52** | 通过 AA |
| 深色 | `rgb(125, 167, 255)` | `rgb(255, 255, 255)` | **2.37** | 不通过（含 AA-Large 3:1） |
| 深色 · 悬停 | `rgb(164, 192, 255)` | `rgb(255, 255, 255)` | **1.82** | 更差 |

原因：`style.css:82` 的 `.button-primary { background: var(--accent); color: #fff }` 把文字色写死为白色，而深色主题把 `--accent` 换成了亮蓝 `#7da7ff`（`style.css` 的 `[data-theme="dark"]` 块）。同一份亮蓝作为文字放在 `--accent-soft` 上是 5.44（通过），说明只有「当背景用」这一种用法没有跟着主题走。

影响：深色模式下页面最高频的两个动作（保存、编译）的按钮文字最难读；悬停时反而更难读。

证据：[ev-03-dark-primary-contrast.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-03-dark-primary-contrast.png)、[ev-09-dark-dashboard.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-09-dark-dashboard.png)

### 3.2（严重）「打开预览」打开的是同一个可写编辑器

复现：`编译与预览` → `运行编译` → `打开预览`。

预览地址 `/preview/build-d40f40b980c38acc0ebf8569/` 返回的页面：

- `title` 为 `BM Editor UI · 业务模型编辑器`，品牌区为 `◈ BM Editor UI / 业务模型工作台`，与大标题为 `BM Editor UI`——**与编辑器首页逐字相同**。
- 列出全部 5 个项目卡片、`就绪` 徽标、`打开` / `克隆` 按钮。
- 在预览页里 `打开` `bm-editor-ui`，URL 变成 `/preview/build-…/#/p/bm-editor-ui/overview`，可以正常进入任意场景。
- `应用设置` 的标题输入框 `isEditable() === true`；改成 `BM Editor UI-PVWRITE` 后点 `保存` → 发出 `POST /api/apply`（body 带 `dir:/private/tmp/bm-editor-audit/root/bm-editor-ui`），toast `修改已保存`，磁盘上 `business.ir.yaml` 第 4 行变为 `title: BM Editor UI-PVWRITE`。

原因：`cmd/bm-editor/static.go:159` 的 `handlePreview` 只做静态文件托管，`frontend/dist` 里就是 `templates/vue-bm-editor/skeleton/app` 的完整构建产物（`src` 目录文件级相同，仅 `src/generated/*` 按项目重生成）；而 `src/api/client.ts` 走相对路径 `/api/*`，因此预览页与原编辑器共用同一套后端 API，包括写接口。

代价：预览的语义从「看生成结果」退化成「第二个编辑器」。用户无法判断自己是在看产物还是在改源文档；在预览里的一次误点会改到源文件，而且没有「这是预览」的任何视觉线索（无横幅、无只读徽标、按钮不禁用）。

证据：[ev-50-preview-live.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-50-preview-live.png)、[ev-51-preview-write-success.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-51-preview-write-success.png)、[ev-01-preview-shows-editor-with-projects.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-01-preview-shows-editor-with-projects.png)、[ev-02-preview-editable.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-02-preview-editable.png)

### 3.3（严重）输入框内的 ⌘Z 被全局快捷键吞掉

复现：`业务实体` → 实体 0 → `字段` → 点第一个字段的「名称」输入框 → 键入 `XYZ` → 按 `⌘Z`。

实测三拍（同时观察输入框值与字段卡片标签，后者是真实模型）：

| 时刻 | 输入框 | 字段卡片（模型） | 撤销按钮 |
|---|---|---|---|
| 键入后 | `nameXYZ` | `名称 nameXYZ` | 可用 |
| 按 `⌘Z` | `nameXYZ` | `名称 name` | **禁用** |
| 失焦后 | `nameXYZ` | `名称 nameXYZ` | 可用 |

即：`⌘Z` 确实执行了撤销（模型真的回退了，撤销按钮随之变灰），但**输入框因为仍在焦点中而拒绝刷新显示**，用户看到的是「按了没反应」；一旦失焦，输入框又用自己缓存的旧值把模型覆盖回去，撤销被完全吃掉。

两处原因叠加：

- `Workspace.vue:235-237` 的窗口级 `onKeydown` 对 `⌘Z` / `⇧⌘Z` 一律 `preventDefault()`（整个处理器 `Workspace.vue:224-242`），且**不判断焦点是否在输入框内**，因此输入框的原生撤销永远不会执行。
- `ui/TextInput.vue:27` 在 `document.activeElement === element` 时跳过外部 `modelValue` 回写，于是撤销结果不显示。

影响：所有文本框都受影响（应用标题、字段名、字段标签、视图标题、模式参数……）。`⌘Z` 是编辑器里最常用的快捷键之一，现状是「要么看起来无效，要么吃掉一次编辑」。同一处理器里的 `⌘K` / `⌘S` / `⌘⏎` 在输入框内有意义（保存、编译），不受此影响。

证据：[ev-30-t0-typed.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-30-t0-typed.png)、[ev-31-t1-cmdz.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-31-t1-cmdz.png)、[ev-32-t2-after-blur.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-32-t2-after-blur.png)

### 3.4（中等）`save-bar` 的 sticky 全部失效，未保存提示条会被滚出视口

复现：改一个字段让 `未保存` 出现 → 滚到底（`window.scrollY = 297`，即 `maxScroll`）→ 量各区块的 `getBoundingClientRect().top`。

| 元素 | 声明 | 滚到底后的 `top` |
|---|---|---|
| `.app-bar` | `sticky; top: 0` | 0（生效） |
| `.workspace-bar` | `sticky; top: 62px` | 62（生效） |
| `.save-bar` | `sticky; top: 0` | **-163（失效）** |
| `.sidebar .search-field` | 静态 | -167 |
| `.inspector .panel-head` | `sticky; top: 0` | **-179（失效）** |

原因：`body` 才是真正的滚动容器（`style.css:56` 只写了 `overflow-x: hidden`，没有 `overflow: hidden`），而 `.workspace-main` / `.sidebar` / `.inspector`（`style.css:157,172`）的 `overflow: auto` 因此从不触发滚动——实测 `.workspace-main` 的 `scrollHeight === clientHeight === 1079`。sticky 相对的是最近的滚动祖先，而这个祖先正是 `body`，所以侧栏与主区的 sticky 都不可能在各自容器内生效。

影响：未保存提示条（含 `保存` / `放弃修改`）在长表单里会被滚走，用户滚到底部时看不到「还没保存」。顶栏和工作区条仍然固定，所以`保存` 还能从工作区条触发——这也是它至今没被发现的原因。`.inspector .panel-head` 失效则让右侧检查器的标题在长诊断列表里滚走，失去「检查器 / 诊断」这一层定位。

证据：[ev-04-unsaved-bar-before-scroll.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-04-unsaved-bar-before-scroll.png)、[ev-05-unsaved-bar-after-scroll.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-05-unsaved-bar-after-scroll.png)

### 3.5（中等）侧栏搜索框聚焦无可见指示；无结果时侧栏空白

聚焦实测（`.sidebar .search-field input` 获得焦点后）：

```
input: outline 0px none, box-shadow none
wrapper: border-color rgb(219, 227, 238)（未变）, box-shadow none
```

对照同一页面的 `.text-input:focus`：`border-color rgb(47, 95, 221)` + `box-shadow 0 0 0 3px rgb(232, 239, 255)`。原因：`style.css:97` 给 `input` 写了 `border: 0; outline: 0`，而外层 `.search-field`（`style.css:96`）没有 `:focus-within` 规则。键盘用户 Tab 到搜索框时屏幕上没有任何变化。

无结果：输入 `zzzz` 后侧栏只剩 `⌕` 和页脚的 `7 个实体 · 6 个视图 / ⌘K`，导航区完全空白，无「无匹配」文案、无 `aria-live`（计数 0）。对照项目库搜索有 `无匹配` 空态（`ProjectDashboard.vue:199`），同一交互两套表现。

证据：[ev-08-search-focus-crop.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-08-search-focus-crop.png)、[ev-22-search-nomatch.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-22-search-nomatch.png)

### 3.6（中等）字段名清空被静默丢弃

复现：`业务实体` → 实体 0 → `字段` → 清空第一个字段的「名称」→ 失焦。

实测：

| 操作 | 输入框 | 保存条 | `.field-error` |
|---|---|---|---|
| 清空字段「名称」 | 空 | **不出现** | **无** |
| 清空应用「标题」 | 空 | 出现 | `应用标题 必填` |

清空字段名后切到 `field-item-1` 再切回 `field-item-0`，输入框**又变回 `name`**——说明模型从未改变，UI 只是显示了一个不存在于模型里的空值。

原因：`components/scenarios/FieldForm.vue:65` 的 `if (!current || !next || next === current.name) return;` 把空串当成「无操作」直接短路，既不改模型也不报错。对照 `EntityPage.vue:52` 的 `setLabel` 没有这层短路，清空就正常报「必填」。同一表单里两种相反行为。

另有一处相关的陈旧提示：先把名称改成非法值（如 `Bad Name!`）得到 `字段名 格式不合法`，再改成纯空格 `"   "`，报错文案仍是 `字段名 格式不合法`，没有区分「为空」与「格式错」。

证据：[ev-20-field-name-cleared-silently.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-20-field-name-cleared-silently.png)、[ev-21-app-title-cleared-errors.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-21-app-title-cleared-errors.png)

### 3.7（中等）`role="tablist"` 缺 `tabpanel`，方向键无效

`ui/TabsBar.vue` 全量 25 行：`role="tablist"` + 每个按钮 `role="tab"` + `aria-selected`，但**没有任何 `role="tabpanel"`、没有 `aria-controls`、没有 roving tabindex、没有方向键处理**。

实测：焦点在 `tab-basic`（`基本`）时按 `→`，焦点不动、选中项不变。屏幕阅读器会听到「选项卡，已选中」但找不到对应面板。

同一缺陷在 `YamlMirror.vue:59` 再出现一次（`业务 IR` / `呈现规范` 两个 `role="tab"`），即同一个错误实现被复制成两处。

证据：[ev-06-tabs-basic.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-06-tabs-basic.png)、[ev-07-tabs-after-arrowright.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-07-tabs-after-arrowright.png)

### 3.8（中等）命令面板 Esc 关闭后焦点落到 `body`

实测：`⌘K` 打开面板 → `document.activeElement` 为 `INPUT`（正确）→ `Esc` → `document.activeElement` 为 `BODY`。

对照 `DialogHost.vue`（同为 `role="dialog" aria-modal="true"`）的 Esc 会把焦点还给触发按钮，`CommandPalette.vue` 是唯一例外。Tab 循环本身正常（连按 14 次全部落在面板内 5 个控件上），所以只是退出时丢焦点——键盘用户关闭面板后必须重新 Tab 一遍才能回到原位置。

证据：[ev-43-palette.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-43-palette.png)

### 3.9（中等）`compilable` 是唯一未翻译的枚举值

工作区条徽标直接渲染 `editor.compileState.value`（`Workspace.vue:281`），中文与英文界面都显示英文枚举 `compilable`，且无 `title`（`getAttribute("title") === null`）。

对照：同一个状态在项目库卡片走 `statusLabel()` → `status.ready` → `就绪`（`ProjectDashboard.vue:146-152`，`i18n/messages.ts:666` / `:1408` 中英各一份）。同一个语义，两个界面一处中文一处英文。

（`bm-editor-ui-audit-2026-11-12.md` §3.14 修的是「同一视口出现 3 次」，本轮记的是「文案未翻译」，两者不重叠。）

证据：[ev-10-en-badge.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-10-en-badge.png)、[ev-40-en-badge.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-40-en-badge.png)

### 3.10（轻微）新建项目向导的校验呈现

实测：打开向导时 `创建项目` `isDisabled() === false`（恒可点）；空名称直接点它，出现 `.field-error` `必须填写项目名称`（有 `role="alert"`），但：

- 错误块挂在表单**底部**、按钮上方，离名为「名称」的输入框隔了两个字段（路径、起始模板）。
- 名称输入框没有 `aria-invalid`（全页 `[aria-invalid="true"]` 计数 0），也没有与之关联的 `aria-describedby`。
- 输入框占位符就是 `名称`，与上方 label `名称` 重复。

对照编辑区：字段名非法时错误紧贴该字段，且检查器给出 `entities[0].fields[0].name` 精确路径。同一套校验在两处呈现方式不同。

证据：[ev-23-wizard-empty-submit.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-23-wizard-empty-submit.png)、[ev-11-inspector-vs-savebar.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-11-inspector-vs-savebar.png)（对照：编辑区的错误定位方式）

### 3.11（轻微）中文界面里残留三处英文

| 位置 | 实测内容 | 代码 |
|---|---|---|
| 货币 / 单位 / 模式参数标签的删除按钮 | `aria-label="list remove"`、`"create remove"`、`"CNY remove"` | `ui/TagListInput.vue:39`，模板串 `` `${value} remove` `` |
| 右侧检查器根元素 | `aria-label="Diagnostics"` | `DiagnosticPanel.vue:81`（仓库内唯一硬编码英文 `aria-label`） |
| 模式参数说明 | 605 字符全英文段落，CJK 计数 0 | `.pattern-params-form` 帮助文本 |

前两项影响的是屏幕阅读器在中文语境下的播报；第三项是直接可见的正文。`i18n/messages.ts` 中英各 704 条、完全对齐，说明词条机制没问题，是这三处绕过了它。

证据：[ev-41-pattern-params-en-help.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-41-pattern-params-en-help.png)

### 3.12（轻微）主题按钮的状态暴露

`App.vue:159-160`：`<button :title="t('app.theme')" @click="toggle">{{ theme === "dark" ? "☀" : "☾" }}</button>`

- 无 `aria-pressed`（全仓库 `aria-pressed` 出现 0 次），屏幕阅读器无法知道当前是深色还是浅色。
- 图标表达的是「点下去会变成什么」而不是「当前是什么」，与开关类按钮的通行约定相反。
- 浅色显示 `☾`、深色显示 `☀`，同时文字恒为 `主题`；顶栏另两个按钮 `中文 / English` 用的是 `active` 类表达选中态，两套机制并存。

证据：[ev-09-dark-dashboard.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-09-dark-dashboard.png)

### 3.13（轻微）空态有两套实现

`ui/EmptyState.vue` 存在且带 `empty-illustration` + `title` + 插槽，但只被 3 处使用（`EntityListPage`、`EntityPatternsTab`、`ViewListPage`）；另有 **19 个文件**手写 `<div class="state-card empty-state">`（`grep -c 'state-card empty-state'` = 19，排除 `EmptyState.vue` 自身）。

后果：手写版本的插图、标题层级、操作按钮各不相同（有的有图标有的没有，有的带 `+ 添加` 有的只有一行字）。新增一个场景时复制哪一份全凭就近。

### 3.14（轻微）没有间距 / 圆角刻度 token

`style.css` 共 24 个自定义属性（44 处声明，深色主题重复一遍），全部是颜色、字体、`--radius` / `--radius-small` / `--shadow`——**没有间距刻度**。字面量统计：

| 属性 | 去重后取值数 | 最高频 |
|---|---|---|
| `padding` | 65 | — |
| `gap` | 16 | `8px`×28、`10px`×21、`6px`×19、`12px`×12 |
| `border-radius` | 14 | `8px`×14、`var(--radius-small)`×10、`10px`×10、`999px`×6 |
| `font-size` | 14 | `12px`×28、`11px`×19、`10px`×11 |

`border-radius` 里 `8px` / `10px` / `9px` / `7px` / `5px` / `6px` 共存，`999px` 与 `99px` 并存（视觉等价，写法不一）。字号 10 / 11 / 12 / 13 / 14 / 15 / 16 / 18 / 19 / 24 / 25 / 26 / 30 十三档加一个 `clamp(26px,4vw,38px)`。这是本轮唯一一条「一致性」类的结构性缺陷：所有 `.vue` 文件里 0 个 `<style>` 块，样式全部集中在 `style.css`，纪律本身很好，缺的是一次刻度收敛。

### 3.15（轻微）Toast 遮挡检查器，且不随悬停暂停

实测（1440×900，打开项目后）：

```
toast      x=1064 y=832 w=360 h=52
inspector  x=1120 y=118 w=320 h=1262
重叠宽度   304 px（检查器 320 px 的 95%）
```

`useToasts.ts:16` 的 `duration = 4200`（错误 7000），栈上限 5 条，**没有悬停暂停、没有手动关闭以外的延长机制**。右下角正是检查器「诊断」列表的底部区域——一条 toast 会盖住约 95% 宽度的底部一行诊断，4.2 秒内无法阅读；读屏用户与阅读较慢的用户没有补偿手段。

证据：[ev-42-toast-over-inspector.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-42-toast-over-inspector.png)

### 3.16（轻微）「编译」先隐式写盘，按钮无任何提示

实测：改 `应用标题` 让 `未保存` 出现 → 点 `▶ 编译`，捕获到的 POST 顺序为：

```
["/api/apply", "/api/compile"]
toasts: ["修改已保存", "编译完成"]
```

行为来自 `Workspace.vue:95-97`（`const ok = await editor.save(); if (!ok) return;`）与 `useEditorState.ts:247-252`，两处都写明「编译前先保存」，是**有意设计**。本条记的不是行为本身，而是**界面没有任何暗示**：按钮文案只有 `▶ 编译`，`title` 也为空，用户无法预知点它会写盘。对照 `↻ 重新加载` 在有未保存改动时会弹 `confirm`——同为「会影响磁盘/内存状态」的操作，一个拦一个不拦。

## 4. 已排除的误报

复核后否定的项，避免后续重复排查：

| 曾记录 | 复核结论 |
|---|---|
| 场景切换后滚动位置被保留 | 否。切场景/切 tab 都把滚动位置重置为 0 |
| 窄视口横向溢出 | 否。375 / 768 / 1280 三档均 `scrollWidth === clientWidth`；≤1120 px 隐藏检查器，≤820 px 侧栏改为整宽块，≤820 px 工作区条改 `static` |
| 深色模式整体对比度不足 | 否。除 §3.1 的主按钮外，`nav-active` 7.11、`badge` 6.55、`eyebrow` 7.77、`ink-muted` 7.66、表头 7.07、单元格 14.51，全部通过 |
| 浅色 11–12 px 小字对比度不足 | 否。`.project-path` 5.43、`.stat-label` 5.43、`.eyebrow` 5.52、`.brand small` 5.43，均过 AA |
| 删除操作缺确认 | 否。7 个场景的破坏性操作（删实体/字段/关系/模式/约束/视图/能力）全部走 `useDialog.confirm`，且字段删除受阻时给出 `fieldDeleteBlockers` 原因 |
| 对话框无焦点陷阱 | 否。`DialogHost` 的 Tab 循环、`inert` 背景、Esc、关闭后归还焦点全部正常；缺焦点的只有命令面板（§3.8） |
| 图标按钮无可访问名称 | 否。`↶` / `↷` 有 `aria-label` + `title`（含禁用态解释），检查器 `↻` 有 `aria-label="刷新诊断"`；全站 0 个无名按钮、0 个无名输入框 |
| 控制台有报错 | 否。全部探针全程 `console` 错误数 0 |
| 版本门控失效 | 否。`货币 / 单位` 页在 BIR 0.2 下显示 `需要 BIR 0.4 才能声明单位表。 / 当前版本 0.2 不支持这些字段。` + `升级到 0.4`；点击后版本变 `0.4`、保存条出现、无多余对话框；`放弃修改` 能还原横幅 |
| 语言切换会丢未保存改动 | 否。切换 `中文 / English` 后 `未保存` 状态与输入值都保持 |
| 「编译」隐式保存是 bug | 部分否。行为有文档、有代码注释；归入 §3.16 记「缺提示」而非「不该这样做」 |

## 5. 建议修复顺序

按「改一处收益最大」排序：

1. **§3.1 深色主按钮**：`--accent` 在深色主题下同时承担背景与文字两种角色，需要拆成 `--accent`（文字用）与 `--accent-fill`（背景用），或让 `.button-primary` 的 `color` 跟随主题。一行级别的改动，影响全站最高频按钮。
2. **§3.2 预览**：先定性质——预览是「生成产物的可交互验收」还是「第二个编辑器」。若为前者，构建时注入只读标记（禁用写接口 + 顶部横幅 + `保存` 隐藏）；若为后者，就把入口改名为「在编辑器中打开产物」并去掉「预览」字样。这条路必须先决定，否则后面每个场景都要分叉。
3. **§3.3 输入框内 ⌘Z**：`onKeydown` 里对 `z` 增加「焦点在可编辑元素内则放行」的判断（`⌘S` / `⌘⏎` / `⌘K` 保持拦截）。不修这条的任何撤销相关改动都无法验证。
4. **§3.4 sticky 失效**：给 `html` / `body` 加 `height: 100%; overflow: hidden`，让 `.workspace-main` 成为真正的滚动容器；或去掉这些 sticky 声明改为视觉上的固定条。二选一，不要留半生效状态。
5. **§3.6 空串短路**：`FieldForm.vue:65` 去掉 `!next` 判断，让空串进入校验并报「必填」。
6. **§3.5 / §3.7 / §3.8**：焦点可见性（`.search-field:focus-within`）、tablist 补齐（`tabpanel` + `aria-controls` + 方向键，`TabsBar` 修一次两处受益）、命令面板归还焦点。
7. **§3.9 / §3.11 / §3.13 / §3.14**：一致性收敛。`compilable` 补词条、三处英文走 i18n、19 处空态合并回 `EmptyState.vue`、`padding` / `gap` 收成 4–6 档。

## 6. 本轮不涉及

- §3 的取证阶段未改动仓库任何文件；`git status` 中当时仅本报告与 `assets/bm-editor-ui-audit-2026-11-12-r2/`。后续的修复是本轮之后的独立动作，改动清单见 §7。
- 一次性服务与数据在 `/tmp/bm-editor-audit/`；测「预览可写」时被写入的 `bm-editor-ui/business.ir.yaml` 已从备份还原，`shasum -a 256` 与测前一致。
- `bm-editor-ui-audit-2026-11-12.md` §3.2 的「切场景不提示」仍是既定的不改项，本文不重提。

## 7. 修复记录

§3 的 16 项全部改完。改动只在 `templates/vue-bm-editor/skeleton/app/src/`，Go 侧与接口未动；内嵌产物用 `go run ./cmd/scc compile-editor-ui` 重建（`npm run typecheck` 在该步骤内通过）。

### 7.1 逐项改法

| # | 改法 | 落点 |
|---|---|---|
| 1 | 拆开「文字色」与「填充色」两种角色：新增 `--accent-fill` / `--accent-fill-strong` / `--on-accent` 与 `--danger-fill*` / `--on-danger`，浅色取深底白字、深色取亮底深字。`.button-primary` / `.button-danger` / `.diff-count` 改吃填充 token；`--accent` 从此只作文字、边框、软背景 | `style.css` |
| 2 | 按「第二个编辑器」定性，改口径不改行为：入口文案 `打开预览` → `在编辑器中打开产物`，`编译与预览` → `编译`，并加 `title` 说明产物页就是同一个编辑器 | `i18n/messages.ts`、`CompilePage.vue` |
| 3 | `onKeydown` 先判焦点：可编辑元素内的 `⌘Z` / `⇧⌘Z` 直接放行，交给浏览器原生撤销；`⌘S` / `⌘⏎` / `⌘K` 照旧拦截 | `Workspace.vue` |
| 4 | `body` 改 `overflow: hidden` + `.app-shell` 撑满高度，让 `.workspace-main` / `.sidebar` / `.dashboard` 成为真正的滚动容器，`sticky` 随之生效 | `style.css` |
| 5 | 加 `.search-field:focus-within` 焦点环；侧栏无结果时渲染 `.nav-empty`（`role="status"`，文案 `没有匹配的场景` + 换词提示） | `style.css`、`Workspace.vue` |
| 6 | 去掉 `FieldForm.vue` 里 `!next` 的短路，空串照常进入校验并报「必填」；`operations.renameField` 加 `fieldIndex` 形参，让「清空」这一步仍能找到卡片，交叉引用不会失去落点 | `FieldForm.vue`、`model/operations.ts` |
| 7 | `TabsBar` 与 `YamlMirror` 补齐 `tabpanel` / `aria-controls` / `aria-labelledby`，加漫游 `tabindex` 与方向键 / `Home` / `End`；10 个 TAB 子组件各自补 `role="tabpanel"` | 新增 `ui/tabs.ts`、`TabsBar.vue`、`YamlMirror.vue`、10 个 TAB 组件 |
| 8 | 命令面板接 `useModalFocus`，Esc 交给统一的模态处理，关闭后焦点回触发处 | `CommandPalette.vue` |
| 9 | 新增 `model/compile-state.ts`，把 `compilable` / `draft` / 兜底映射到 `status.*` 词条，徽标带 `title` 说明 | 新增 `model/compile-state.ts`、`Workspace.vue` |
| 10 | 错误提示移到名称框正下方，名称框加 `aria-invalid` / `aria-describedby`，提交失败时聚焦名称框；改了名称就撤掉旧错误；去掉与标签重复的占位符 | `ProjectDashboard.vue` |
| 11 | 三处英文各按性质处理：`remove` 走 `common.removeItem`；`aria-label="Diagnostics"` 走词条；605 字符参数说明来自 `patterns/registry/crud.yaml`、经 `metamodelForBootstrap` 注入，属编译器的英文原样，标 `lang="en"` 并在源码注明边界 | `TagListInput.vue`、`DiagnosticPanel.vue`、`PatternParamsForm.vue` |
| 12 | 主题按钮加 `aria-pressed`、固定 `aria-label`、`title` 说明「切换到某主题」，图标 `aria-hidden` | `App.vue` |
| 13 | `EmptyState.vue` 定形为 `{ title, hint, icon, compact }`，19 处手写空态全部改用它；`grep -c 'state-card empty-state'` 在组件外已归零 | `ui/EmptyState.vue` + 19 个调用点 |
| 14 | 补 `--space-1…6`、`--radius-xs/small/md/pill`，把 130 处 `gap`、42 处 `border-radius` 收到刻度上，15 处亚刻度字面量按有意保留 | `style.css` 及各组件 |
| 15 | Toast 改由 `useToasts` 托管剩余时长，悬停 / 聚焦即暂停、移开续走 | `composables/useToasts.ts`、`ToastStack.vue` |
| 16 | 编译按钮补 `title`，明说「编译前会先保存未保存的修改，并通过写接口落盘」 | `Workspace.vue`、`CompilePage.vue` |

### 7.2 §3.2 的性质没有改变

按 owner 决定，产物页**保持可写**，只改文案。这一点必须记清：`cmd/bm-editor/static.go:159` 的 `handlePreview` 仍然只是托管 `frontend/dist`，`/api/*` 仍是同一套后端，写接口仍然可用。本轮消除的是「预览」这个词带来的误判——入口现在叫「在编辑器中打开产物」，鼠标悬停会说明「产物页就是同一个编辑器，指向本次构建的目录，可以在其中继续修改并保存」。若后续要真正的只读验收视图，需要另立需求（构建时注入只读标记 + 禁用写接口），本轮没有做。

### 7.3 复测

同一套 Playwright 装置，服务换成本轮构建的二进制（端口 18866，数据目录仍是 `/tmp/bm-editor-audit/root`）：

| 装置 | 项数 | 结果 |
|---|---|---|
| 逐项行为探针（徽标词条、`⌘Z`、tablist、面板焦点、向导校验、Toast 暂停、主题状态、空态、编译提示） | 21 | 21 通过 |
| 视口与滚动探针（375 / 768 / 1280 / 1600：无横向溢出、`app-bar` 恒定在顶、页面自身不滚、面板可滚、侧栏搜索钉住） | 32 | 32 通过 |
| 视觉与语言探针（两主题各填充色对、品牌渐变两端、向导错误就近、中文界面无残留英文、registry 说明标 `lang`） | 13 | 13 通过 |
| 填充色与 tab 探针（`.button-primary` / `.button-danger` / `.diff-count` / `.brand-mark` 两主题、10 个 tab 逐个开面板、镜像 tab） | 7 | 7 通过 |
| 仓库回归 `scripts/bm-editor-e2e.mjs` | 42 | 42 通过 |

`GOCACHE=/tmp/bm-editor-gocache go test ./cmd/bm-editor/...` 通过。

对比度按 WCAG 2.1 现算，全部通过 AA（4.5:1）：

| 填充 | 浅色 | 深色 |
|---|---|---|
| 主按钮 | 5.52 | 7.77 |
| 主按钮 · 悬停 | 7.65 | 10.16 |
| 危险按钮 | 6.50 | 8.38 |
| 危险按钮 · 悬停 | 8.67 | 10.18 |
| 品牌标记（两端） | 6.36 / 5.15 | 6.36 / 5.15 |

### 7.4 修复后的界面

| 修复前 | 修复后 |
|---|---|
| [ev-03-dark-primary-contrast.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-03-dark-primary-contrast.png) | [after-01-dark-primary-fixed.png](assets/bm-editor-ui-audit-2026-11-12-r2/after-01-dark-primary-fixed.png) |
| [ev-09-dark-dashboard.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-09-dark-dashboard.png) | [after-04-dark-tabs.png](assets/bm-editor-ui-audit-2026-11-12-r2/after-04-dark-tabs.png) |
| [ev-23-wizard-empty-submit.png](assets/bm-editor-ui-audit-2026-11-12-r2/ev-23-wizard-empty-submit.png) | [after-02-wizard-error-inline.png](assets/bm-editor-ui-audit-2026-11-12-r2/after-02-wizard-error-inline.png) |
| 375 px 溢出（§4 已排除项复核） | [after-03-375-workspace.png](assets/bm-editor-ui-audit-2026-11-12-r2/after-03-375-workspace.png) |

### 7.5 数据面

5 个样例项目未变；`bm-editor-ui/business.ir.yaml` 的 `shasum -a 256` 仍是 `4fc5817b48108b02d2a588059f52060dd993263d71c14b293b7db17579bdae28`，与测前备份一致。
