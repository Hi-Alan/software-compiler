# PS 额外页面（二）：放行第二种编辑页

**状态**：工作区改动，未 commit。默认产物逐字节不变。
**版本锚点**：本文所有 `文件:行号` 指**本批改后的工作区未提交状态**（2026-10-18），HEAD 仍是 `fa84f8b`；P1/P2 的未提交改动原样保留。
**范围**：`internal/presentation/`、`internal/render/v2/`、`internal/compile/`（夹具与测试）、`schemas/`。未动 `CreatePath` 口径、未动分页/api_prefix/naming、未动 laravel 模板、未加菜单、未 commit。

---

## 1. 结论

两件事原本被同一个前提锁住，现在分开处理：

| # | 原来的状态 | 现在 |
|---|---|---|
| A | `buildFrontendPageContexts` 见到同一实体第二张 `mode: edit` 页直接失败（「keep exactly one mode=edit page per entity」） | 失败取消。列表的编辑入口取**第一张** edit 页（模式页那张），第二张页照常进路由、拿到自己的 `.vue`；列表仍只有一个编辑按钮 |
| B | `projectPagesV2` 克隆的是**叠加之后**的第一张 form 页，于是 `projectFormV2` 只在已变窄的字段集里查名字 | 字段名字的取值域改为**模式页原本的字段集**（`ProjectV2` 在叠加循环前抓拍）。叠加只描述默认页，不再兼任「哪些字段可以点名」的闸门 |

A 是 P2-edit-path 自己定的规则（不是 owner 裁决），本批按指令取消；B 是 A 的前置——不修 B，"额外页点名被叠加拿掉的字段"这类声明一律 PRES-002，等于特性没做。

---

## 2. A：放行第二张编辑页

### 改动

| 文件:行号 | 改动 |
|---|---|
| `internal/render/v2/context_frontend.go:967-999` | 删掉「entity 有 N 张 mode=edit 页就报错」的分支，改为**先到先得**：`if _, ok := editPath[p.Entity]; ok { continue }`。注释写明「列表一张、入口取第一张」是**列表页的事实**，不是 edit 模式的规则 |
| `internal/render/v2/context_frontend.go:378-388` | `EditPath` 字段注释从「IR lowers exactly one edit form page」改为「at least one」，并说明多张时取第一张 |
| `internal/render/v2/context_frontend.go:891-908`、`pageStems` | **未改**。第二张 edit 页的独立路由与独立文件本来就由这两处负责（每页一条路由；内容不同 ⇒ 自己的 stem） |

为什么"先到先得"就是"模式页那张"：`presentation.projectPagesV2` 把声明的页**追加在**模式页之后（`spec_v2.go:243`），所以 IR 里该实体第一张 `mode: edit` 永远是模式页发出的 `/customers/:id/edit`。声明无法把按钮挪走。

### 目标形态（新夹具实测）

夹具 `internal/compile/testdata/pspage/extra-edit-page/`（`app: ps_extra_edit_page`，一个 crud 实体 Customer：name/phone/level）：

```yaml
  - { id: customer.form.default,     kind: form, mode: edit, fields: [name, phone] }          # 叠加：把 level 拿掉
  - { id: customer.form.address-edit, kind: form, mode: edit,
      path: /customers/:id/addressEdit, api: customers, fields: [level, name] }                # 额外页：点名 level
```

编译结果（`laravel + vue-tdesign`，`pages: 4 (v2)`）：

```
scc_routes.ts:8   { path: '/customers',                component: CustomerList },
              :9   { path: '/customers/create',           component: CustomerForm },
              :10  { path: '/customers/:id/edit',         component: CustomerForm },
              :11  { path: '/customers/:id/addressEdit',  component: CustomerAddressEditForm },
```

| 断言 | 实测 |
|---|---|
| 第二张 edit 页有自己的路由 | `:11` |
| 有自己的 `.vue` | `CustomerAddressEditForm.vue`（`form.level` + `form.name`，**0 处** `form.phone`） |
| 没覆盖默认文件 | `CustomerForm.vue` 仍是 `form.name` + `form.phone`，**0 处** `form.level`（叠加生效） |
| 列表只有一个编辑入口 | `CustomerList.vue` 中 `>编辑</t-link>` 计数 = **1** |
| 链接文本 | `` router.push(`/customers/${row.id}/edit`) `` —— 第一张 edit 页的 `Path` 替换 `:id`，不是拼出来的 |
| vue-cap 轨 | 同形：4 条路由，`CustomerAddressEditForm.vue` 同一套字段 |

### 测试

`internal/render/v2/context_frontend_routes_test.go:236` —— `TestFrontendRejectsSecondEditPage` 改名为 **`TestFrontendSecondEditPageKeepsListEntryOnFirst`**，不再要求构建失败，断言：

1. `buildFrontendPageContexts` 返回的列表上下文 `EditPath == "/customers/:id/edit"`；
2. 列表产物含第一张页的跳转、**不含** `addressEdit`、`>编辑</t-link>` 恰好 1 个；
3. 路由器**恰好 4 条**路由，第 4 条是 `CustomerAddressEditForm`；
4. 两个 `.vue` 都在盘上，且字段集不同（非空洞性：不是"同样的内容换了个文件名"）。

同文件 `:40-57`：`TestFrontendRoutesEnumerateEveryPage` 过去给第三张页塞 `Mode: "duplicate"` 只为绕开上面那条拒绝规则，现在恢复成真正的 edit 页，注释同步改写。

---

## 3. B：字段来源

### 问题

`projectFormV2`（`spec_v2.go:348`）用 `byName`（由 `page.Fields` 建）查名字。额外页的 `page` 克隆自 `formPageFor()` 返回的第一张 form 页——而那时叠加循环已经跑过，默认页的字段集已被无 path 的 form 视图重写成 `[name, phone]`。于是额外页写 `fields: [level, ...]` 必然得到：

```
PRES-002 at customer.form.address-edit: form view "customer.form.address-edit" references unknown field "level"
```

这条报错指向的**作者是错的**：`level` 是实体字段、也是模式页字段，只是默认页没显示。

### 改法

| 文件:行号 | 改动 |
|---|---|
| `internal/presentation/spec_v2.go:126-146` | `ProjectV2` 在**叠加循环之前**抓拍每个实体的第一张 form 页字段集（`patternFormFields`），并给出为何必须在此处的理由 |
| `internal/presentation/spec_v2.go:162` | 传给 `projectPagesV2` |
| `internal/presentation/spec_v2.go:236-243` | 声明了 `fields` 的额外页，先把 `page.Fields` 重置为**模式页原本的字段集**，再走同一个 `projectFormV2` |

语义边界（写进函数注释）：**叠加只描述默认页，不描述实体的字段宇宙**；未声明 `fields` 的额外页仍原样继承所派生页（"跟默认页一样，只是换个路由"仍是一行声明）。

`projectFormV2` 本身**未改**：未知名字依旧 PRES-002 且跳过，不会把零值字段塞进 IR。

### 测试

`internal/presentation/spec_v2_extra_page_test.go:229` —— `TestProjectV2AdditionalPageNamesFieldsTheOverlayRemoved`：

- 正面：叠加 `[name, phone]`，额外页 `[level, name]` ⇒ 零诊断；默认 create 页 `name,phone`，额外页 `level,name`；
- 非空洞控制：额外页 `[level, bogus]` ⇒ **恰好一条** PRES-002 点名 `bogus`，页仍被追加（错误由更上层成为构建失败），字段只剩 `level`（不拼空名字段）。

端到端由 `internal/compile/ps_extra_edit_page_test.go:47` 覆盖（IR 第 4 页 `mode: edit`、`fields = level,name`）。

---

## 4. 默认产物不变

| 对比 | 结果 |
|---|---|
| `examples/crm` `laravel+vue-tdesign`：`frontend/` 与 `ir/` vs 本批改前 | `diff -r` 全空 |
| `examples/crm` `laravel-cap+vue-cap`：`frontend/` 与 `ir/` vs 本批改前 | `diff -r` 全空 |
| crm 改前 vs **P2 之前**的快照 | 也全空（即 P1/P2 累计未动 crm） |
| 其余 7 个样例（quote-to-cash / led-erp / led-erp-full / blocks-showcase / layout-showcase / procurement / lookup-demo） | 与上一批产物 `diff -r` 全部 IDENTICAL |

口径声明：基线是本批改前用 `regress.sh build` 产物编译出的目录快照（`/tmp/pse-before-{vue,cap}`），非同提交重跑；7 个样例的基线是上一批收尾时留下的产物目录。

---

## 5. 突变（每条都能变红）

| 突变 | 内容 | 期望失败的断言 | 实测 |
|---|---|---|---|
| M1 | `editPath` 改最后一张赢 | 列表 `EditPath` / 编译端列表链接 | 红（`EditPath = "/customers/:id/addressEdit"`） |
| M2 | 保留第一张 edit 页，其余不产上下文（路由还在、文件没了） | `CustomerAddressEditForm.vue` 存在性 | 红（两包各报文件缺失） |
| M2b | 保留第一张，第二张**整页丢弃**（路由一起没了） | `pages = 4` / 路由条数 | 红（`pages = 3`） |
| M3 | 字段名字回到"只认叠加后的页" | 正面用例 | 红（正是本文 §3 那条 PRES-002） |
| M4 | `projectFormV2` 未知名字静默跳过 | 非空洞控制 | 红（`diagnostics = []`, want one PRES-002） |
| M5'' | 在实际渲染的那个 list 分支里复制一行编辑链接 | `>编辑</t-link>` 计数 | 红（2 ≠ 1） |

M5 第一次打在 `.Layout` 分支（夹具无 layout ⇒ 不渲染）上，**没有变红**——这说明该计数断言只对实际渲染的分支敏感，与"列表加了第二个入口"无关的模板改动它看不见。已改为打在 `{{- else }}`（无 layout）分支的 455 行并确认变红。全部突变已还原：`git diff` 与 `grep MUTANT` 均无残留。

---

## 6. 回归

```
regress.sh build
  → [build] scc -> /tmp/scc-regress/integrate-sc-mini-501/scc

regress.sh test ./internal/render/v2 ./internal/presentation ./internal/compile
  → PASS  ×3

regress.sh test ./internal/conformance ./internal/lower ./internal/pattern ./internal/projection/...
  → PASS  ×4
```

未跑 `go test ./...`，未用 targets.x6，未 docker pull/build。`gofmt -l` 对本批新增/修改的 4 个 Go 文件为空（`context_frontend.go` 尾部空行、`context.go` 等历史差异非本批产生，未动）。

---

## 7. 边界与仍未决

1. **列表永远指向第一张 edit 页**。若未来要"按行/按状态给不同编辑入口"，那是列表页自己的动作声明（action contract）问题，不该由额外页去抢入口。
2. **额外页没有菜单项**（菜单是 CapIR 事实），只能按 URL 到达；与上一批一致。
3. **`path` 仍只允许 form 视图**（schema 与 Go 双向拒绝）：list 没有可声明"第 N 张 list 页"的文件命名规则。
4. **未声明 `fields` 的额外页**继承所派生页（可能是被叠加变窄的那套）。这是"跟默认页一样"的合法读法，但没有测试钉住——如果 owner 认为应当继承模式页全集，需要单独一批。
5. 上一批遗留未决项（`x6.frontend_projection` 该对 v1 还是 v2 golden 等）未受本批影响。
