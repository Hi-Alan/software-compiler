# S3b 批次 2 交付报告：vue v2 target（前端渲染接线）

- **日期**：2026-10-05
- **分支**：`integrate/sc-mini`（WT）
- **依据**：S3b 任务文件（批次 2 = vue；laravel-cap / vue-cap 归后续批次）+ D-target / D-engine + S3b-laravel 报告（批次 1 交付与发现）+ S3a-1/S3a-2 报告（v2 TIR 前端面实际形状）
- **状态**：交付并自证。v1 产物 12 组逐字节不变、conformance 50/50、`go build ./...` 绿、`go test ./...` 0 失败（17 包 ok）、v2 双端编译 5/6 样例成功、`npm ci && npm run typecheck && npm run build` Docker 实测 2 样例全过、v1/v2 前端 diff 回归 = 0

---

## 1. 做了什么

### 1.1 `internal/render/v2` 前端渲染扩展（4 文件改动 + 2 新文件）

| 文件 | 改动 |
|---|---|
| `registry.go` | scope 闭集扩至 `app\|entity\|page\|api`（page/api 为本批 live 值）；`Overlay.PageKind`（page scope 专用选择器，闭集 `list\|form`，非 page scope 声明即加载失败）；新增前端片段表 `widgets` / `field_init` / `field_setup` / `field_mount`（v1 四表拆分的同构）+ `icons`（抽象图标键 → target 图标名），全部纳入 `resolveFragment` 闭集解析 |
| `context_frontend.go`（新） | 三级前端上下文：`FrontendAppContext`（菜单图标解析 + 路由表 + 落地路径）、`FrontendAPIContext`、`FrontendPageContext`（list/form；form 按实体去重、取 create 页构造——v1 配方）；9 控件类型预检（language.types + 四片段表全覆盖）；复合类型 scale/currency/unit 从**同一次 Lower 产出的 backend IR** join（见 §4 发现 1）；复合 payload keys 派生（`formPayloadKeys`，v1 `compositeKeys` 同构）；每个 list 页强制 pagination 词汇完备（缺 `size_key`/caps 即失败）；reference 字段强制 `pagination.max_size`（选项加载 cap） |
| `pipeline.go` | `RenderFrontend(fe, be, w)`：skeleton 复制 + app/api/page 三 scope 遍历（page scope 按 `PageKind` 过滤）；`OnceOutputsFrontend`（once 展开的 frontend 孪生）；`jsStr` 注册为全局 |
| `js.go`（新） | **语言模块（边界登记）**：`jsStr`——JS 单引号字面量转义（反斜杠/单引号/换行），IR 携带字符串（标签、枚举值）进客户端源码的唯一通道；与 `php.go` 同规格，报告登记为包的 JS 词法边界 |
| `discover.go` | `DiscoverFrontends`（kind 过滤提取为 `filterKind`） |
| `target.go` | 包注释更新（语言模块从 one 变 two） |

通用驱动零 target 名、零框架词法：`grep -rn -iE "laravel|eloquent|tdesign|vue" internal/render/v2 --include="*.go"` 非 test 命中仅注释（批次标注与边界登记），驱动代码零命中。

### 1.2 `templates/vue.v2/`（新目录，既有 `templates/vue/` 一字未动）

- `target.v2.yaml`：`name: vue-tdesign`（v2 注册名保持）、`kind: frontend`、`root: frontend`；`language.types` 10 个 live 类型（string/enum/reference/integer/boolean/decimal/money/quantity/address/principal——v2 前端 IR 实际承载的列与表单字段类型闭集）；`pagination`（`size_key: per_page`、`default_size: 20`、`max_size: 100`，三值全部有消费点，见下）；5 个 slot 路径（api/routes/menu/list/form）。语言词汇的消费形态与 laravel.v2 一致：类型覆盖契约（缺条目即失败），本批直接产出拼写的是分页与图标词汇。
- `overlays/registry.yaml`：5 overlay（app×2 + api×1 + page×2，list/form 各以 `page_kind` 收窄）+ 片段表 4×10 类型 + icons（`entity: user`）。不声明 once（前端无开发者所有文件，与 sc-mini vue3 设计一致）。
- Jet 模板 5 主模板 + 控件片段 9 类型 × 4 表：`scc_routes.ts.jet` / `scc_menu.ts.jet` / `api.ts.jet` / `list.vue.jet` / `form.vue.jet` + `fields/<type>/{form_item,init,setup,mount}.vue.jet`。模板承担全部框架词法（TDesign 控件、枚举 option 循环、reference 选项加载与哨兵 watch、复合类型卫星键）；IR 携带字符串经 `jsStr` 进字面量。
- 分页词汇消费点：list 请求显式携带 `per_page: <default_size>`（v1 硬编码省略、依赖服务端默认，行为等价）；reference 选项加载携带 `per_page: <max_size>`（v1 硬编码 100，与 laravel.v2 `max_size: 100` 等值）。
- `skeleton/`：v1 vue skeleton 的静态内容复制（本批骨架零改动）。

### 1.3 compile 接线（`internal/compile/compile.go` runV2 + `cmd/scc/main.go`）

- runV2 渲染条件扩为 `renderBackend || FrontendTarget != ""`：v2 target 发现一次（`render2.Discover`），按 `kind` 各取所求；请求 target 无对应 v2 目录 / kind 不符 → 硬错误（不回退 v1）。加载期校验在 `render2.New`，双端共一次 Discover。
- once 展开与 preserve 合并双端路径后一次执行；渲染共用同一 staging writer；发布走 S2b manifest → publish 路径（与批次 1 完全同构）。
- pending 提示按实际状态改写：backend-only（或 frontend-only 无 backend）时 stderr 打 `no frontend target requested; the frontend tree was not rendered`；IR-only（无任何 target 请求）不打；双端渲染不打。绝不静默。
- `TestCompilePipelineFlag` 更新：新增双端渲染断言（frontend/src/views/CustomerList.vue 等 5 文件存在 + backend 模型并存）、未知 frontend 硬错误断言、backend-only 时 frontend/ 缺席断言保留。
- main.go usage 文本更新（v2 描述从「前端 pending」改为「按请求渲染双端」）。

## 2. 加载期校验与闭集（负例测试齐备）

`internal/render/v2/pipeline_frontend_test.go`（新增 10 测试，包内 22 测试全绿）：

| 校验 | 测试 |
|---|---|
| 控件类型缺 vocabulary/widgets 片段 | `TestRenderFrontendRejectsUnhandledWidgetType`（`widgets.decimal is not registered`） |
| 复合类型 backend 事实缺失 / scale / currency / unit 缺失 | `TestRenderFrontendRejectsCompositeFactsMissing`（join 强制，不产无精度控件） |
| 菜单图标键缺词汇 | `TestRenderFrontendRejectsUnknownIcon`（`icons.dashboard`） |
| 页面 kind 闭集外 | `TestRenderFrontendRejectsUnknownPageKind` |
| pagination 词汇缺失 | `TestRenderFrontendRejectsMissingPaginationVocabulary` |
| `page_kind` 闭集外 / 用在非 page scope | `TestLoadRegistryRejectsPageKindOutsideClosedSet` / `TestLoadRegistryRejectsPageKindOnNonPageScope` |
| composite payload keys 闭集钉死 | `TestFormPayloadKeys`（money=2 / quantity=2 / address=6 / 其余=1） |
| `jsStr` 转义契约 | `TestJsStrEscapesSpecials` |

既有三反例（缺模板 / 缺 slot / 缺类型）不受影响，全绿。

## 3. 验收自证（命令与输出摘要）

| 验收项 | 命令 | 结果 |
|---|---|---|
| 编译绿 | `go build ./...` | exit 0 |
| 测试 0 失败 | `go test ./...` | **0 FAIL，17 包 ok**（含 compile 包；期间一次 `TestV2IRGolden` 瞬态失败为 s3a3-impl 并行改文件的竞态，单独复跑即绿，与本批语义无关） |
| conformance 不回退 | `/tmp/scc-s3b2 conformance` | **50/50 全绿**（checks: 50，✗×0，exit 0） |
| v1 产物逐字节不变 | `git archive HEAD` 基线现编 `/tmp/scc-base-s3b2`，与 `/tmp/scc-s3b2` 各编 6 样例 × 2 target set（laravel/vue-tdesign、laravel-cap/vue-cap），`diff -rq` + 退出码核对 | **12 组全 IDENTICAL，exit 0**（⚠️ 首轮脚本踩 zsh 无词切分陷阱、以失败编译跑出假绿，已显式展开 target 名重跑，见 §4 发现 6） |
| v2 双端冒烟 | `/tmp/scc-s3b2 compile examples/<s> --pipeline v2 --backend laravel --frontend vue-tdesign -o <mktemp>` | crm / led-erp / led-erp-full / lookup-demo / quote-to-cash **5 样例成功**（crm：backend 14 php + frontend 4 vue；led-erp-full：26 vue）；**procurement 显式失败**：`v2 laravel render: entity Supplier: field address: target laravel declares no storage.column_types entry for "address"`——既有 S3a-4 复合类型 lowering 缺口（S3b-laravel 报告发现 2 已登记），非本批缺陷 |
| npm 构建（T1 记录） | `docker run node:22-bookworm … npm ci && npm run typecheck && npm run build`（node:22 镜像，非 scripts/Dockerfile.acceptance 单独构建） | **crm 与 quote-to-cash 双样例 NPM_EXIT=0 / TYPECHECK_EXIT=0 / BUILD_EXIT=0**（vue-tsc --noEmit + vite build 实际通过） |
| v1/v2 前端 diff | v1/v2 各编 crm、quote-to-cash、lookup-demo，`diff -rq frontend/` | 三分类见 §3.1，**回归 = 0** |
| 依赖隔离 | `go list -deps ./internal/render/v2` | 无 bir/projection/lower 命中（渲染只读 tir2；RenderFrontend 的 backend 参数同样是 v2 TIR） |
| 通用驱动无 target 名 | `grep -rn -iE "laravel\|eloquent\|tdesign\|vue" internal/render/v2 --include="*.go"` | 非 test 命中仅注释；驱动代码零命中 |
| gofmt | `gofmt -l` 本批文件 | 无输出 |

### 3.1 v1/v2 前端产物目录级 diff（三分类，回归 = 0）

**crm**（4 文件差异）：

| # | 差异 | 分类 | 说明 |
|---|---|---|---|
| 1 | list 请求加 `per_page: 20`（两实体 List.vue） | **预期改进** | target.v2.yaml 声明的分页 envelope 显式消费；行为等价（服务端默认同为 20） |
| 2 | CustomerList 缺 `identity` 列（emphasis + cell 表达式） | **待补缺口** | 该列来自 PS interaction/overlay 投影；v2 管线 `ps:overlay` / `ps:interaction` 显式 pending（v2 frontend golden 已锁定），归 S3a-3 / S3c，非渲染缺陷 |
| 3 | CustomerForm 缺 `t-collapse` 分组块（基本信息/其它） | **待补缺口** | PS blocks；v2 前端 IR 无 Block 载体（ps:overlay pending），同上 |
| 4 | ContactForm.vue **逐字节一致**（reference 选项加载、哨兵 watch、载荷键集全同） | — | 语义等价实证 |
| **回归** | **0** | | |

**quote-to-cash**（8 文件差异）：7 个 List 均仅 `per_page: 20`（预期改进）；**QuoteForm / QuoteLineForm 逐字节一致**——lifecycle transition 按钮、money/quantity 的 `:precision`/`suffix`（经 backend join）与 v1 完全一致。回归 = 0。

**lookup-demo**（3 文件差异）：

| # | 差异 | 分类 | 说明 |
|---|---|---|---|
| 1 | 2 个 List 加 `per_page: 20` | 预期改进 | 同 crm #1 |
| 2 | TicketForm 加 `form.category_other = data.category_other` | **预期改进** | 揭示字段回填：v1 的 load 循环遍历非揭示字段集，编辑哨兵工单时补充说明不回填、保存即丢数据（v1 可观察缺陷）；v2 load 遍历全字段修复 |
| **回归** | **0** | | |

## 4. 发现（任务外，仅记录）

1. **v2 前端 IR 不携带复合类型事实（scale/currency/unit）**：v1 把它们放进 `tir.PageField`；v2 `tir2.PageField` 无此字段（S3a-1 注释承诺的「九控件事实」只有 type/enum/ref）。本批渲染期从同一次 Lower 的 backend IR join（两半同源、无第二漂移源），**复合事实缺失即硬失败**。建议 S3a-4（复合类型批次）把卫星事实/`Keys` 正式落进前端 IR，渲染侧 join 降级为校验。
2. **复合 payload keys 派生暂居渲染包**：`formPayloadKeys`（money/quantity 卫星 + address 六子键）是 v1 `pass/field_expand.go compositeKeys` 的同构拷贝——语义本属编译前半段，暂以闭集测试钉死；随发现 1 一并归 S3a-4。
3. **v2 前端 IR 的 `principal` 列**：led-erp-full 列面出现 `principal` 类型，v1 vue 词汇表没有它（v1 只对表单字段做控件预检，列不查）；v2 的列覆盖契约按语言词汇表强制，故 vue.v2 声明了 `principal`（string 拼写 + string 控件）。两套目标对「类型覆盖」的严格度不同，属既定设计差异（v2 更严）。
4. **Jet 陷阱再确认（S3b-laravel 发现 5 的变体）**：`{{ range v := .Values }}` 单变量取**索引**而非元素（v1 text/template 直觉），枚举 option 曾渲染成 NUL/SOH 控制字符——grep 断言抓到后改为 `range i, v :=`。已写进本报告供后续模板作者参考。
5. **与 s3a3-impl 的并行碰撞**：其 `v2_authz_test.go` 在途状态两度使 `go test ./internal/compile/` 编译失败（helper 未定义），已两次致信协调；其 helper 落地后 compile 包恢复全绿。其 tir2/lower 在途改动（权限 lowering）本批只读未触碰；若 TIR 增权限字段，vue.v2 模板本批不渲染（不预支，缺什么随其批次登记）。
6. **zsh 无词切分陷阱（本机纪律新增候选）**：`set -- $var` 在 zsh 不按空格拆分，首轮 v1 逐字节脚本以「失败的编译」跑出 12 组假 IDENTICAL（exit 1 也一致）。已显式展开 target 名重跑并以 `exit 0` 复核。建议 README §3 的 shell 陷阱表收录：**凡以退出码/空输出为判据的循环，必须显式断言成功路径**。
7. **CLI 无法请求 v2 frontend-only**：main.go `--backend` 默认 `laravel`，库层支持 backend 为空仅渲前端，但 CLI 无法表达；当前无场景需要，不动 CLI（登记备用）。

## 5. 未完成项

| # | 项 | 归属 |
|---|---|---|
| 1 | laravel-cap / vue-cap 的 v2 target（cap 变体） | S3b 后续批次 |
| 2 | PS overlay/interaction 接入 v2（identity 列、collapse 分组块等待补缺口） | S3a-3 + S3c |
| 3 | 复合类型卫星事实/Keys 落进 v2 前端 IR，渲染侧 join 降级为校验 | S3a-4 |
| 4 | procurement 类样例 v2 双端渲染解锁（backend 复合列词汇 + lower 展开） | S3a-4 |
| 5 | v2 前端 typed API/types.ts（`language.types` 拼写的直接产出） | 后续批次（词汇表已就位） |
| 6 | `v2.*` 渲染层检查 ID 接入 conformance 套件 | T12a 配对批次 |

## 6. 改动文件清单

**新建**：`internal/render/v2/{context_frontend,js}.go` + `pipeline_frontend_test.go`；`templates/vue.v2/`（target.v2.yaml + overlays/registry.yaml + 5 主模板 + 36 控件片段 + skeleton 复制）

**修改**：`internal/render/v2/{registry,pipeline,discover,target}.go`、`internal/compile/compile.go`（runV2 前端分支 + 注释）、`internal/compile/compile_test.go`（TestCompilePipelineFlag 新契约）、`cmd/scc/main.go`（usage 文本）

**未触碰**：`internal/render` 既有文件、`internal/render/pipeline`、`templates/` 既有目录、`internal/lower`/`tir2`/`projection`/`conformance`/`bir`（只读，s3a3-impl 在改前两处）、SC/PARENT、他人未提交文件（README.md 之外的全部在途文档、RFC-0018/0019、AGENTS.md、AGENTS-01.md、docs/patterns/i18n.md、00-decision-*、spec/03-rfc/、.workbuddy/）。

## 7. 结论

vue v2 target 全部交付并自证：v2 管线前端渲染按「显式 target 请求」契约接线，加载期校验与闭集纪律扩展至前端四片段表 + icons + 分页词汇；5/6 样例双端产出（procurement 阻塞于既有 S3a-4 缺口并显式报错）；T1 层 npm typecheck/build 两样例 Docker 实测通过；v1 产物 12 组逐字节不变、conformance 50/50、全量测试 0 失败；v1/v2 前端 diff 逐处归因，**回归 = 0**。
