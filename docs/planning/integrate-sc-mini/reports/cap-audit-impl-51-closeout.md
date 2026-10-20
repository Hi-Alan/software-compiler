# 能力审计 · impl-51 closeout（`reparent` 渲染：已知值、无 FK 删除子句）

- **日期**：2026-10-20
- **批次**：波次 8 / impl-51（M 面，投影）
- **依据**：`reports/cap-audit-impl-45-closeout.md` §4 R1（render 侧 `onDeleteValues` 仍三值，
  lower 已放行的 `reparent` 会在 v2 渲染被误杀）；`spec/02-kernel.md` §2.5.1
  （`on_delete` 闭集四值，`KERN-REL-006`）；`docs/patterns/tree.md:82`
  （`on_delete_children` 含 `reparent`）
- **owner 决策**：`reparent` = **已知值，投影为无 FK 子句**。理由是外键**无法表达**
  「删父时子改挂祖父」——写一个 `ON DELETE CASCADE/RESTRICT/SET NULL` 都是错语义。
  因此投影是「写外键、不写删除子句」，由 tree pattern 的 `DeleteBehavior` 承担运行期语义
  （分工不变）。
- **范围**：`internal/render/v2/context_fragments.go` 的闭集、错误文本与两处注释；
  `templates/gin/overlays/columns/reference.jet` 的头部注释；
  `internal/render/v2/pipeline_test.go` 两个测试。未改 BIR / lower 闭集、未 regen 任何
  golden、未开诊断号、未 commit、未写 memory

## 1. 缺口事实（改动前）

| 位置 | 改动前 | 后果 |
|------|--------|------|
| `context_fragments.go:84` | `onDeleteValues` 三值 + 空 | 自引用边声明 `on_delete: reparent` 已过 BIR（`KERN-REL-006`）与 lower（impl-45），却在 v2 渲染以 `outside the known set` 硬失败 |
| 错误文本 | `(restrict\|set_null\|cascade)` | 作者唯一能读到的闭集说明比规范少一值，把人导回错误登记 |
| 模板分支 | 只有 cascade / set_null / restrict 三个分支 | 本身正确（reparent 命中不到任何分支 ⇒ 无子句），但无一处文字说明这是**决策**而非遗漏 |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 闭集 | `context_fragments.go:87` | 加 `reparent`，与 BIR `allowedOnDelete` 等值 |
| 注释 | `context_fragments.go:79-86` | 写明「同一闭集、两种投影」：三值有 FK 子句，`reparent` 无；接受它是为了让 kernel 放行的声明不被渲染层二次收窄；运行期语义归 tree pattern 的 `DeleteBehavior` |
| 守卫注释 | `context_fragments.go:27-31` | 「模板只对**带子句的值**分支，`reparent` 已知且按决策不渲染」——避免下一个读者把无子句当漏写 |
| 错误文本 | `context_fragments.go:91` | `(restrict\|set_null\|cascade\|reparent)` |
| gin 模板注释 | `templates/gin/overlays/columns/reference.jet:1-5` | 原文「closed set is the BIR's … fails at the fragment resolver」在闭集迁到 Go 后已过期；改为「渲染前已判闭集；已知但无 SQL 形式的值（reparent）写键不写删除子句」 |
| laravel / laravel-cap 模板 | 未动 | 三值分支已够：reparent 不命中任何 `{{ if }}`，本来就输出空子句。为「显式」加注释反而要给每个文件补一行，收益低于噪声（判据见 §5） |
| 单测 | `pipeline_test.go:283` `TestCheckOnDeleteRejectsUnknownValue` | 五值（含 `reparent`）全通过；`orphan` 被拒且错误文本同时含 `orphan` 与 `reparent` |
| 单测 | `pipeline_test.go:303` `TestColumnFragmentOmitsDeleteClauseForReparent` | 真实 `templates/laravel` 与 `templates/gin` 两个 target：自引用 `reparent` 参考列渲染出 `categories`（键在），且不含 `ON DELETE` / `OnDelete`（子句不在）；同一 fragment 用 `cascade` 仍渲染子句（正对照，证明分支是被解释而非被删掉） |

## 3. 验证

```
$ GOMODCACHE=/Users/edo/go/pkg/mod GOFLAGS=-mod=mod GOPROXY=off \
    go test ./internal/render/v2/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2	1.195s

$ ... go test ./internal/render/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/render	0.190s
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2	0.953s

$ ... go test ./internal/render/v2/... -run 'TestCheckOnDelete|TestColumnFragment' -v
--- PASS: TestCheckOnDeleteRejectsUnknownValue
--- PASS: TestColumnFragmentOmitsDeleteClauseForReparent/{laravel,gin}
```

闭集与投影都只**放宽**（此前必失败的输入现在成功），既有用例产物不变，故未 regen golden；
gin 模板只改 jet 注释，`internal/render/...` 全绿证明注释不产生输出。

## 4. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | 无 tree pattern 的普通自引用边投影出的是「键在、删除规则交数据库默认 RESTRICT」，运行时没有 reparent 执行者（`tir.Relation.DeleteBehavior` 只在 `SelfTree` 时填写） | tree / runtime 面（impl-45 R2 同源） |
| R2 | tree pattern 的 `on_delete_children: reparent` 走 `DeleteBehavior` 而不走 reference 字段的 `OnDelete`，两条路径暂无一致性断言 | tree 面；本批未扩大范围 |
| R3 | 无 reparent 语料 fixture（`corpus/`、`conformance/` 皆无），本批的自引用正例是**构造**的 TIR 字段而非端到端 compile | 语料面；如需端到端证据，应挂到 impl-54 的 analytics golden 之后的语料补强 |

## 5. 自评

- 只改一个闭集、一个错误文本、三处注释、两个测试；`buildColumnsBody` 的判定结构、
  `newColumnContext` 的字段、任何 `.jet` 的**输出**都未动。
- 与 tree pattern 的分工保持不变：`DeleteBehavior` 仍是运行期执行者，本批只是让渲染层
  **接受**这一声明，不替运行期做决定——这正是「非静默丢约束」的判据：拒绝是可见的失败，
  接受并写一个假子句才是静默丢；接受、写键、不写子句、并在代码与模板注释里各记一次，
  三者合起来才叫显式。
