# DECISION-R61-c2-rename-go

> 载体说明（`AGENTS-02-decision-model.md` §6.0）：本文件是**正文**，对话框里只有索引。
> 本简报自包含，不要求读者记得本轮历史。

## D1 要你判什么
放行 **C2 改名**（把 v2 资产名 `target.v2.yaml` 改为 `target.yaml`、模板目录 `laravel.v2` 改为 `laravel` 等）合入主线 `integrate/sc-mini`。

## D2 现在什么状态
- 改名已在**隔离工作树** `/tmp/c2-rename` 完成并提交（HEAD `3204cdb`），**未合主线**。涉及 `internal/render/v2/discover.go:29`（模板目录发现改由清单名判定）、`internal/render/v2/target.go:60`（`manifestName` 常量）、`action_vocab.go` 拼接线、conformance 夹具与 5 个 target 目录。主线 `b18282f` 未受影响。【实测】
- **承重闸门已由受控突变实测（两轮对照）**：在**不改任何 Go 代码**的前提下，(a) 把 5 个 target 目录的 `target.yaml` 全部反向改回 `target.v2.yaml`；(b) 单点把 `templates/laravel/target.yaml` 反向改名。两轮结论**一致**：`scc conformance --extension presentation.x6` **红**（`CONF-001 … read templates/laravel/target.yaml: no such file or directory`）；真实模板渲染门禁 **红**（单点轮 15 个顶层测试 FAIL / 17 PASS，代表 `TestRenderFrontendActionCallersConsumeWirePaths`、`TestRenderFrontendListColumnsAreTheDeclaredShape`，报错同为 `read ../../../templates/laravel/target.yaml`）。而 `go build ./...` 与 `TestValueGate` **仍绿**（编译期不感知资产名）。⇒ 这正是 R1/R2「编译过但运行时全灭」陷阱的**可复现实例**，且**已被现有真实模板闸门捕获**。【实测】
- 判级依据：`AGENTS-02-decision-model.md:75`（§4「可逆」判定第 2 条）逐字把「`target.v2.yaml` 词汇表」列为**对外契约** ⇒ 触该条。第 3 条「有闸门兜底」虽已由上方突变坐实，但**三条缺一** ⇒ 不判 A·自决。
- 与本题无关、但并列声明以免误判：主线另有 1 个红测试（`internal/compile/compile_test.go:67` 的 required 与 forbidden 两列表互斥），由 **C1** 机械改名的副作用引入，已由独立批修复中。

## D3 各条路通向哪
| 选项 | 具体做什么 | 代价 | 可逆性 |
|---|---|---|---|
| A | 放行：`git merge` 隔离树 `3204cdb` 入主线 | 需重跑 build + `presentation.x6` + `TestValueGate` + **全量 `go test ./...`**；文档面残留（约 414 处 markdown 仍写旧名）、`discover.go` 注释语义未同步 | 单点 revert；隔离树保留可重建 |
| B | 先补文档面残留再合 | 同 A，另加文档批量替换的工作量；放行时点推后 | 同 A |
| C | 不放行，保留 `.v2` 命名 | 零改动；C2 成为长期悬置项，S3d 命名收尾叙事不完整 | `git worktree remove /tmp/c2-rename` |

## D4 我的推荐
**A** —— 承重闸门已实测穿透真实模板加载（代价面可枚举、可被 `go test ./...` 捕获），而文档面残留不影响任何产物，可另立 followup 批。

## D5 你不判会怎样
默认：我**不合入**，C2 停在隔离工作树（主线零污染），继续沿用 `.v2` 命名；隔离树保留待你后续放行。
最迟：**下一轮派发前**（我下一次为本计划派新批时）。过了按默认走。

## D6 什么现象算我选错了
合入后若出现任一现象 ⇒ 说明改名破坏了运行时发现逻辑，应回到选项 C：① 任何 `templates/` 下报 `load target:` 失败；② `presentation.x6` 或 `targets.x6` 出现 `CONF-001` 读不到 manifest；③ 前后端产物整树缺失而 `go build` 仍绿。

## D7 回退需要什么
回滚点 = 单个 merge 提交（`git revert -m 1` 即可；隔离树 `/tmp/c2-rename` 仍在）。代价：重跑 build / `TestPresentationExtensionSuite` / `TestValueGate` / `TestRenderRealTemplate*`。

---
**判级说明**：本简报为 **C 级**（触及对外契约），无 `[自决]` 项。
