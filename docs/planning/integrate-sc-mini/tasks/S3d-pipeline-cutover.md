# S3d：切换到 v2 管线并删除 v1

- **依赖**：S3a（全部批次）、S3b（四个 target）、S3c、T12a（既有能力等价，不依赖 T12b）
- **性质**：代码删除与改名
- **规模**：中。动手前**先请人确认**

## 背景

v1 和 v2 并存只是过渡状态。v2 在全部样例上达到同等功能、且 T0/T1/T2 全绿之后，切换默认管线，并删除 v1 的 TIR、lowering、渲染和模板。

## 必读

- 所有 `reports/S3a-*`、`S3b-*`、`S3c` 中的"缺口"和"回归"列表
- `WT/internal/compile/compile.go`

## 前置条件（任何一条不满足就停下）

- 各 S3b 报告中，v1 与 v2 产物 diff 的"回归"数为 0，"待补缺口"已经全部关闭或经用户豁免。
- T12a 的 T1/T2 在 laravel/vue-tdesign、laravel-cap/vue-cap 两组产物上全部实际执行：后端 HTTP 行为及前端构建/静态检查均通过；必需项 skipped 为零。
- 父项目原有的 PHP acceptance（如 `examples/crm/acceptance/GeneratedCRMTest.php`）在 v2 产物上通过。

## 切换快照与恢复

- 动手前确认 WT 改动已形成可恢复提交；报告记录完整提交 SHA、分支和未完成能力清单。未提交修改不能仅靠 SHA 保存，先提交本任务所需快照，不改 PARENT。
- 在 WT 外独立目录保存四套 target 的 v1/v2 全样例产物快照、生成命令、文件 SHA256 清单；路径写进报告。备份不作为编译输出目录。
- 删除与改名后重新生成 v2，与切换前 v2 快照逐字节比较；任何差异先停下调查。
- 恢复时用记录的 SHA 在新的 WT 建恢复分支，复跑记录命令并核对快照；共享分支通过 revert 切换提交恢复，不使用破坏性 reset。已发布输出用验证过的快照恢复。

## 逐项兼容闸门

S3-0 行为矩阵的每一项必须有 T12a 实际通过证据，尤其 transition 路由、分页 envelope、CEL、关系、权限、复合字段和专用 hook。范围删除、语义改变的用户批准单独列出，不能以目录 diff 的“预期改进”替代。矩阵 pending 的既有行为阻断切换；S4/S5b/S7 新增能力 pending 不阻断既有能力切换。

## 不做

- 不重构与 v1 删除/改名无关的 internal 代码，不改业务语义或 conformance 负例期望。
- 不等待 S4/S5b/T12b 新能力；未交付能力列为 pending，已交付能力的回归仍阻断。
- 不删除 SC/PARENT 文件，不绕过人工切换检查点。

## 目标

1. `--pipeline` 默认改为 v2，然后删除这个参数。
2. 删除 v1：
   - 旧 `internal/tir` 中被 v2 取代的部分；
   - `internal/pass/lower.go` 及其附属文件；
   - `internal/render/pipeline` 中的 v1 驱动；
   - v1 模板目录。
   
   然后把 v2 的包和目录改名为正式名称（例如 `tir2 → tir`，`templates/laravel.v2 → templates/laravel`），并全局修正 import。
3. 更新 `ARCHITECTURE.md`、`MVP.md`、`AGENTS.md` 中关于管线的描述（遵守"文档不超前于代码"）。

## 验收

- `rg -n "pipeline v1|tir2|\.v2" WT --type go` 无命中。
- `go build ./... && go vet ./...` 通过；conformance 全绿；`go test ./...` 无新增失败或失败原因变化（按 S0 测试名称清单核对）。
- 删除 v1 前后，各样例的 v2 产物逐字节一致（改名之后再比较一次）。

## 交付物

- `reports/S3d.md`
