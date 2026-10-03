# S3d：切换到 v2 管线并删除 v1

- **依赖**：S3a（全部批次）、S3b（四个 target）、S3c、T12
- **性质**：代码删除与改名
- **规模**：中。动手前**先请人确认**

## 背景

v1 和 v2 并存只是过渡状态。v2 在全部样例上达到同等功能、且 T0/T1/T2 全绿之后，切换默认管线，并删除 v1 的 TIR、lowering、渲染和模板。

## 必读

- 所有 `reports/S3a-*`、`S3b-*`、`S3c` 中的"缺口"和"回归"列表
- `WT/internal/compile/compile.go`

## 前置条件（任何一条不满足就停下）

- 各 S3b 报告中，v1 与 v2 产物 diff 的"回归"数为 0，"待补缺口"已经全部关闭或经用户豁免。
- T12 的 T1 和 T2 在 laravel/vue 和 laravel-cap/vue-cap 上全绿。
- 父项目原有的 PHP acceptance（如 `examples/crm/acceptance/GeneratedCRMTest.php`）在 v2 产物上通过。

## 目标

1. `--pipeline` 默认改为 v2，然后删除这个参数。
2. 删除 v1：
   - 旧 `internal/tir` 中被 v2 取代的部分；
   - `internal/pass/lower.go` 及其附属文件；
   - `internal/render/pipeline` 中的 v1 驱动；
   - v1 模板目录。
   
   然后把 v2 的包和目录改名为正式名称（例如 `tir2 → tir`，`templates/laravel.v2 → templates/laravel`），并全局修正 import。
3. 更新 `ARCHITECTURE.md`、`MVP.md`、`AGENTS-01.md` 中关于管线的描述（遵守"文档不超前于代码"）。

## 验收

- `rg -n "pipeline v1|tir2|\.v2" WT --type go` 无命中。
- `go build ./... && go vet ./...` 通过；conformance 全绿；`go test ./...` 的失败数不多于基线。
- 删除 v1 前后，各样例的 v2 产物逐字节一致（改名之后再比较一次）。

## 交付物

- `reports/S3d.md`
