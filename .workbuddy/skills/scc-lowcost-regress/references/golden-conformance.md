# integrate-sc-mini：Golden 与 Conformance 机制参考

本参考文档供 `scc-lowcost-regress` 技能在执行回归时使用，详细说明"为什么省积分"以及
golden / conformance 的具体机制，避免在 SKILL.md 中堆砌细节。

## 一、积分消耗的根源（实证）

两次长会话各烧掉约 2100 积分（任务 `01a11f6439b472b6818e4a85e060d110` / `01a12007182a7861a6e69258555fd9b6`），
本地审计日志还原出的三类浪费：

| # | 浪费行为 | 审计实证 | 本技能对策 |
|---|---|---|---|
| 1 | 反复重编 `scc` 二进制 | 单会话 61 次 `go build`/`go run ./cmd/scc` | `build` 一次性编译到 `/tmp/scc-regress/scc`，源码不变时 Go 秒级复用（实测 0.2s vs 首编 2s），`conformance` 全程复用 |
| 2 | `go test ./...` 数 MB 日志整段回灌上下文 | 整段会话 ~180 次命令、~120 次文件操作 | 所有输出写 `/tmp/scc-regress/*.log`，仅打印每行一个包的结果 + 失败摘要 |
| 3 | 手工 `sed` 改 golden + 逐次重跑 | 单会话 16 次 golden 改写 | `regen` 用项目自带 env 变量一次 `go test` 批量刷新，再 `git diff` 核对 |

积分计费口径：WorkBuddy 按每轮模型/工具调用记很小一笔，会话总额 = 各笔累加，存储于
`session_usage.credit_json`。本会话的逐笔明细仅服务端账本保留，本地只有审计流水与 trace 元数据。
同项目会话 `e730e5d9`（GLM-5.3，1.49M tokens，缓存命中 98%）计费 5652 积分，印证"Go 编译器
build + conformance"类任务天然昂贵 —— 因此必须把日志挡在上下文之外、把重编降到零。

## 二、Golden 文件的两种类型

integrate-sc-mini 的 golden 分两类，刷新方式不同：

### A. 文件型 golden（支持 env 一键刷新）
由项目自带的 regen 环境变量驱动，可在**一次 `go test` 内批量重写**：

| 类型 | 环境变量 | 覆盖位置 |
|---|---|---|
| v2 IR | `S3A3_REGEN_V2IR=1` | `internal/compile/testdata/**`（v2 IR 产物） |
| input contract | `S3A0_REGEN_CONTRACT=1` | contract 相关 golden |
| masterdetail | `UPDATE_GOLDEN=1` | masterdetail 相关 golden |

`regen` 命令即对这些变量取并集（默认 `all` = 三者全开）。重写后用 `git diff` 精确核对，
只 `git add` 预期的改动。

### B. Conformance 扩展型 golden（无 env 开关，需手动复制）
`conformance/extensions/<ext>/expected/*.yaml`（presentation / service / wire / reporting 的
backend / frontend / diagnostics golden）**没有** regen 环境变量。

处理流程（最小消耗）：
1. `conformance <ext>` 跑出漂移，在 `FAIL` 输出里看 diff；
2. 确认实际产物正确后，把 `scc conformance` 的实际输出复制到对应 `expected/*.yaml`；
3. `git diff conformance/extensions/<ext>/expected/` 复核，再 `git add`。

## 三、Conformance 命令选项

`scc conformance` 支持：
- `--level 1|2|all`：测试层级（默认 all）
- `--extension <id>`：只跑指定扩展，可重复。可用扩展：`presentation.x6`、`reporting.x6`、
  `service.x6`、`wire.x6`

本技能的 `conformance` 子命令内置 `--level all`，并接受任意个 `--extension` 参数；
不带参数则跑全量（仅用于最终校验）。

## 四、关键约定与坑

- **包路径必须带 `./` 前缀**：裸 `internal/bir` 会被 Go 误判为标准库 `internal` 包而报
  `not in std`。脚本已对 `test` 参数自动补 `./` 前缀，但手动写 `go test` 时须注意。
- **测试缓存**：统一用 `-count=1` 强制真实回归，避免命中 Go 测试缓存导致"假绿"。
- **二进制与日志位置**：`/tmp/scc-regress/`（进程/重启间复用，不污染仓库，无需改 `.gitignore`）。
- **repo 根检测**：脚本从自身位置向上查找 `go.mod` 定位仓库根，因此无论在
  `<repo>/scripts/regress/` 还是 `<repo>/.workbuddy/skills/.../scripts/` 都能正确工作。

## 五、推荐的最小消耗工作流

1. 改完代码 → `regress.sh test`（只跑 git diff 涉及的包，秒级）。
2. 若 golden 漂移 → `regress.sh regen all` + `git diff` 核对，只 `git add` 预期的 golden。
3. 提交前 → `regress.sh conformance <你改的扩展>` 定向校验；最终再跑一次全量 `conformance` / `all`。

原则：**能定向就不全量，能复用二进制就不重编，日志只进文件不进上下文。**
