# PS-path-mode：额外页的 Mode 与路径必须一致

- **日期**：2026-10-18
- **状态**：未 commit。工作区里其他人的未提交改动原样留下。
- **落点**：`validateStructure` 对已经带 `path` 的 form 视图多一条结构规则。实现在 `formPathModeMismatch`（`internal/presentation/spec_path_mode.go`），只从 `validateStructure` 调用。诊断码仍是 PRES-001，没有新码。模板、渲染层、wire、pattern、golden、crm 样例都没改。

## 规则原文

只检查 **kind 为 form、并且已经声明了 path、mode 为 create 或 edit** 的视图。没有 path 的叠加视图不查：create 与 edit 继续共用一个 `CustomerForm.vue`，这份文件在运行时仍按 `!!id.value` 分支。

路径按 `/` 分段，空段忽略。

- **mode 为 edit**：路径段中有且只有一段恰好是 `:id`，不得再有其他以 `:` 开头的段。
- **mode 为 create**：任何段都不得以 `:` 开头。

违反时 PRES-001，位置在该视图的 `path`。消息写出该 path、该 mode，以及没过的是 create 规则还是 edit 规则：

- create：`page path %q mode %q fails the create rule: no path segment may start with ":" (segments …)`
- edit：`page path %q mode %q fails the edit rule: exactly one path segment must be ":id" and no other segment may start with ":" (":id" count N, ":" segments …)`

## 拒绝例

都在 `TestValidateStructureAdditionalPageShape`。每条都是除此之外合法的 form 视图（有 api、有 fields、path 以 `/` 开头），所以诊断只有这一条。

| 子测试 | path | mode | 没过的规则 |
|---|---|---|---|
| `edit path has no id` | `/customers/address` | edit | edit：`:id` 段数量是 0 |
| `create path carries id` | `/customers/:id/address` | create | create：段 `:id` 以 `:` 开头 |
| `edit path has a second parameter` | `/customers/:id/:addr` | edit | edit：已有一段 `:id`，另有 `:addr` |
| `edit path repeats id` | `/customers/:id/x/:id` | edit | edit：`:id` 段数量是 2 |

## 放行例

同一测试里，下列声明零诊断：

- `/customers/import` + create（原有 `well formed pair`）
- `/customers/:id/addressEdit` + edit
- `/resource/create` + create
- `/resource/:id/edit` + edit
- 无 path 的叠加 form（`no path is the overlay case`）

## 变异

拿掉检查的做法：`formPathModeMismatch` 开头加上 `return ""`，函数其余部分留着但不再执行。没有用 git checkout / git restore。

四个拒绝子测试全部变红，失败信息都是 `got none`。这些声明不再产生任何诊断，也就是被结构校验接受；没有另一条规则在替这条检查拒绝它们。放行子测试仍然通过。

已还原：删掉那个 `return ""`。还原后 `TestValidateStructureAdditionalPageShape`（连同 `TestValidateStructureRejectsDuplicatePagePath`、`TestValidateStructureFormMode`）通过。

## 测试摘要

```
GOMODCACHE=$HOME/go/pkg/mod go test -count=1 \
  -run 'TestValidateStructureAdditionalPageShape|TestValidateStructureRejectsDuplicatePagePath|TestValidateStructureFormMode' \
  ./internal/presentation
→ ok

.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
→ [build] scc -> /tmp/scc-regress/integrate-sc-mini-501/scc

.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test \
  ./internal/presentation ./internal/compile ./internal/render/v2
→ PASS ./internal/presentation
→ PASS ./internal/compile
→ PASS ./internal/render/v2
```

未跑 `targets.x6`，未跑 `go test ./...`。
