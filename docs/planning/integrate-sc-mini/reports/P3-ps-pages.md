# P3-ps-pages：PS 额外页验收

- **日期**：2026-10-18
- **结论**：**PASS**。三包全绿；六条已接受规则逐条有证据（非仅"测试绿"）；crm 两轨默认产物与 HEAD **全树逐字节相同**。本次**未修改任何生产代码**、未 commit。
- **版本锚点**：HEAD = `fa84f8b`。文中 `文件:行号` 指**当前工作区未提交状态**（含 P1/P2/P3 改动），引用处同时给符号名——工作区会被并发写入，行号会漂移。复核时刻的 in-scope diff 校验和：`cdb82b75b1b1a92f`（`git diff -- internal/presentation internal/render/v2 internal/compile templates/vue*/target.yaml schemas/presentation.spec.schema.yaml`）。

## 1. 测试

```
.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test \
  ./internal/presentation ./internal/render/v2 ./internal/compile
→ PASS ×3   （跑了两次：12:28 与 12:32 PDT，两次之间工作区被兄弟会话改动，见 §6）
```

被点名的 6 个测试**逐个单独执行**，确认存在且真实运行（不是被改名/删掉后的空绿）：

| 测试 | 位置 | 结果 |
|---|---|---|
| `TestFrontendListEditEntryAbsentWithoutEditPage` | `internal/render/v2/context_frontend_routes_test.go:127` | PASS |
| `TestFrontendListEditEntryAbsentWithoutUpdateVerb` | 同上 `:168` | PASS |
| `TestFrontendSecondEditPageKeepsListEntryOnFirst` | 同上 `:236` | PASS |
| `TestFrontendAdditionalPageGetsItsOwnFileAndRoute` | `internal/render/v2/context_frontend_extra_page_test.go:78` | PASS |
| `TestFrontendStemCollisionFailsBuild` | 同上 `:147` | PASS |
| `TestPSAdditionalPageRefusesDuplicatePath` | `internal/compile/ps_extra_page_test.go:113` | PASS |

结构校验 13 个子测试（`TestValidateStructureAdditionalPageShape`，`internal/presentation/spec_v2_extra_page_test.go:60`）全部 PASS，含 5 条放行例、4 条 `path`/`api` 与 kind 拒绝例、4 条 mode×path 拒绝例。

两个"编辑链接不出现"的测试各自带**非空洞控制**：`>删除</t-link>` 必须仍在（证明缺席的是编辑入口，不是整个 `#ops` 槽没渲染）。这正是"绿了不等于在管"的防线，通过。

## 2. 六条规则逐条验收

| # | 已接受规则 | 代码落点 | 实测证据 |
|---|---|---|---|
| 1 | 带 `path`+`api` 的 form 视图是额外页面，不按实体推导 `api`；两者成对 | `internal/prespec/types.go:49`(`View.Path`) `/ :52`(`View.API`)；`internal/presentation/spec.go:114,117`（缺哪半报哪半）；投影端 `spec_v2.go:196`(`projectPagesV2`) 直接 `page.API = view.API`、`page.Path = view.Path` | 注入"有 path 无 api" → `PRES-001 at …views[3].api: … it is not inferred from the entity` |
| 2 | 同一 path 声明两次 → 构建失败 | `spec.go:123-130`（`pathOwner`）；另 `projectPagesV2` 拒绝占用模式页路径 | 端到端 `PRES-001 … duplicate page path "/customers/import": views "customer.form.import" and "customer.form.import_again" both declare it` |
| 3 | 内容与默认 form 相同 → 共用 `{{ .Entity }}Form.vue`（`Stem` 空）；内容不同 → `{{ .Entity }}{{ .Stem }}Form.vue` | `context_frontend.go:151`(`pageStems`)、`:1039`(`samePageRendering` 抹掉 Path/Mode 后比内容)、`:109`(`frontendPageComponent`)；`templates/vue/target.yaml:89`、`templates/vue-cap/target.yaml:96` | 见 §2.1 探针：4 页只有 2 个 `.vue`，`/customers/quick-add` 复用 `CustomerForm` |
| 4 | 列表编辑入口 = IR 中第一张 `mode=edit` 页；后续 edit 页照常进路由、各有文件；**禁止恢复"第二张即失败"** | `context_frontend.go:990-1000`（先到先得，`if _, ok := editPath[p.Entity]; ok { continue }`）；`:1135` 赋 `EditPath` | 夹具 `extra-edit-page` 编译 `pages: 4`；路由第 4 条 `CustomerAddressEditForm`；列表 `>编辑</t-link>` 计数 = **1**，指向 `/customers/:id/edit` |
| 5 | 无 edit 页、或 wire 无 `update` → 编辑链接不出现 | `context_frontend.go:1135`（`if ctx.RowUpdate && editPath != ""` 才赋值）；`RowUpdate` 来自 wire action 契约 | 两个测试 PASS，各带删除链接作非空洞控制 |
| 6 | create 路径不含 `:` 段；edit 路径有且只有一段恰好 `:id`；诊断仍 `PRES-001`，不开新号 | `internal/presentation/spec_path_mode.go:17`(`formPathModeMismatch`)；调用点 `spec.go:185`；`internal/diagnostic/codes.go` **未改**（`git status` 无该文件） | 端到端两条见 §3；旧"keep exactly one mode=edit page"文案全仓零残留 |

### 2.1 "同内容共用默认文件"的探针（该轴没有提交测试，故单独实测）

把额外页声明成与模式页字段集完全相同（`fields: [name, phone, level]`，`path: /customers/quick-add`）：

```
pages: 4 (v2)
views/: CustomerForm.vue  CustomerList.vue          ← 只两个文件，没有 CustomerQuickAddForm.vue
routes: … { path: '/customers/quick-add', component: CustomerForm }
```

规则 3 的两个方向都成立：同形 → 空 stem 共用；异形 → 取路径末段作 stem（`extra-form-page` 得 `CustomerImportForm.vue`）。

## 3. 拒绝面端到端（真实二进制，非单测内部调用）

四个注入都是在合法夹具上追加一条声明，其余部分完全合法，因此诊断只有注入那一条：

| 注入 | 输出 |
|---|---|
| 同一 path 两次 | `PRES-001 at …views[3].path: duplicate page path "/customers/import": views "customer.form.import" and "customer.form.import_again" both declare it…` |
| 有 path 无 api | `PRES-001 at …views[3].api: a view that declares path must also declare api (…; it is not inferred from the entity)` |
| create 路径带 `:id` | `PRES-001 at …views[3].path: page path "/customers/:id/address" mode "create" fails the create rule: no path segment may start with ":" (segments :id)` |
| edit 路径无 `:id` | `PRES-001 at …views[3].path: page path "/customers/address" mode "edit" fails the edit rule: exactly one path segment must be ":id" … (":id" count 0, ":" segments none)` |

码位全部复用 `PRES-001`（spec 家族码 + 具体文案），与"族级码 + 具体消息"的既定口径一致。

## 4. crm 默认产物零变化（有基线，不是只看"看起来对"）

基线做法：`git worktree add --detach /tmp/p3-head-wt HEAD`（HEAD 版本二进制 **+ HEAD 版本模板**，避免"新二进制读工作区模板"的串味），用它编译 `examples/crm`；与工作区二进制产物 `diff -r`。

| 对比 | vue-tdesign 轨 | vue-cap 轨 |
|---|---|---|
| `frontend/` | IDENTICAL | IDENTICAL |
| `ir/` | IDENTICAL | IDENTICAL |
| 其余全部目录（含 backend） | IDENTICAL | IDENTICAL |

两个时刻各测一次（12:29 与 12:33，后者已含兄弟会话对 laravel target 的改动）：均 IDENTICAL。

不变式逐条对照：3 实体 × (`/<list>`、`/create`、`/:id/edit`)、`pages: 9`、`views/` 下只有 `XxxList.vue` + `XxxForm.vue`（cap 轨另有骨架自带的 `auth/`）。没有实体被拆出带 stem 的 form 文件。

## 5. 边界（本次验收不含，不是漏检）

1. 未跑 `./internal/conformance`、`./internal/lower`、`./internal/pattern`、`go test ./...`（不在本次指定范围）。value gate 与 v2 golden 的通过性以三份既有报告的记录为准，未在本轮复测。
2. 未做突变注入。三份报告已各自记录突变→变红的对照（`PS-extra-page.md` §4.4、`PS-extra-edit-page.md` §5、`PS-path-mode.md` "变异"），本轮未重做。
3. `pages: 4` 夹具的 `pending: 2` 仍是 `ps:overlay`/`ps:interaction`，未因本特性新增 pending。
4. 规则 3 的"同内容共用"只有探针证据，无提交测试钉住；规则 4 的"第二张 edit 页"有提交测试。若要长期防回归，前者建议补一条（本轮按"只验收"要求未加）。

## 6. 验收期间的并发事实（影响复现，不影响结论）

同一 worktree 有兄弟会话在写入：验收开始（12:28）时 `git status` 只有 PS 批次 + GAP-010 的 `internal/compile/compile.go` 等；12:33 复看时新增 `internal/conformance/targetruntime.go`、`internal/conformance/targetruntime_test.go`、`templates/laravel/target.yaml`、`templates/laravel-cap/target.yaml` 的改动。这些文件不在本次三包范围内（`internal/conformance` 未跑），且第二次 crm 全树比对仍 IDENTICAL ⇒ 对本验收无影响。

`gofmt -l` 报 `internal/render/v2/context_frontend.go`：`gofmt -d` 显示差异**仅是文件末尾多一个空行**（`@@ -1560,4 +1560,3 @@` 删 `-` 空行），属历史遗留、非本批产生（另三个被报的文件 `layout.go`/`context.go`/`context_layout.go` 在 `git diff` 中无改动）。未动，符合"只碰非改不可的地方"。

## 7. 本次动作清单

- 只跑测试与编译探针（`/tmp` 下产物、`/tmp/p3-head-wt` 为一次性对照 worktree）。
- 生产代码、夹具、模板、schema、三份既有报告：**零修改**。
- 未 commit（工作区里的改动来源是前序批次与兄弟会话）。
- 对照 worktree `/tmp/p3-head-wt` 已 `git worktree remove` 回收（`git worktree list` 已无该条）。`/tmp/p3-*` 下的编译产物留着可直接查看。
