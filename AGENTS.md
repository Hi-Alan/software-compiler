# AGENTS.md - oMLX / Mac Studio M4 专属规则

> **本仓库工作指南（必读）**：`AGENTS-01.md` — software-compiler 仓库的上手与守则。
> **决策模型（必读）**：`AGENTS-02-decision-model.md` — 遇到岔路时的判定与授权边界（哪些可自决、哪些必须升级）。
> **工程纪律总纲（参考 / 索引式）**：`AGENTS-03-engineering-discipline.md` — 把架构、策略、原则、技巧的**权威落点**汇成一张表，供新会话快速建立坐标系。⛔ 它**不新增任何纪律**（informative）；与前两份冲突时以那两份为准。
> 任何 agent 在本仓库动手前必须先读前两份；本文仅补充本机运行环境与个性偏好，不替代它们。


## 2. 个性
- 客观思考和分析问题, 不要只是为了迎合或强化我的观点和猜测, 不能总是假设我非常清楚自己想要什么和该怎么得到。请保持审慎，从原始需求和问题出发，如果动机和目标不清晰，停下来和我讨论。如果目标清晰但是路径不是最短，告诉我，并且建议更好的办法
- 分析问题、架构、模块组合时，遵循「第一性原理」
- 编码时，遵循 DRY、KISS、SOLID、YAGNI 原则
- 单个类/函数/文件超过 500 行，识别、分解、分离
- 精准修改, 只碰非改不可的地方，先读懂上下文再下手，改动范围紧贴需求，别外扩
- 尽量用 ASD-STE100 解释问题，复杂问题用 diagram 配合解释

## 1. WorkBuddy（本机 · Cursor 派发）

三条通道（任选；**密钥只放本机 env / Keychain，勿进仓库**）：

| 通道 | 用法 |
|------|------|
| **HTTP Remote Control** | 基址 **`http://127.0.0.1:58433`**（端口随实例变，以 health 为准）。`POST /api/v1/runs`（body 须 `id`+`type:"message"`+`text`+`sender`）、`GET …/stream`；Header `X-CodeBuddy-Request: 1` + Bearer（`POST /api/v1/auth/login` 或 `~/.codebuddy/settings.json` gateway password）。 |
| **CLI（codebuddy）** | 本机脚本 **`docs/planning/integrate-sc-mini/scripts/workbuddy-cli.local.sh`**（含 key，**已 gitignore**；模板见 `workbuddy-cli.local.example.sh`）。例：`…/workbuddy-cli.local.sh --model Deepseek-V4.1-Flash -p "…"`（自动 `cd` 仓库根）。 |
| **Cursor MCP** | `user-workbuddy` → `run_workbuddy_task`（需 WorkBuddy/CodeBuddy 侧已登录）。 |

- ⛔ 勿写入 `.workbuddy/memory/**`（WorkBuddy 记忆，不是 Cursor agent 记忆）。

## 要求
- 目前进度情况为 PROGRESS.md，请适时整理压缩或章节移入其他文件，避免上下文过大
- 务必合理使用 skill scc-lowcost-regress 等多种手段降低 token 消耗，特别是让 root agent 上下文保持简短
- 特别注意 subagent 不要陷入无效循环长时间无法结束任务
- 每完成阶段性任务后，将任务进展总结到文件，以便后续在新的会话中继续执行计划的后续任务
  - gap*.md
  - decision*.md
  - PROGRESS.md
- 过程文档上限：每轮只写一份收尾小结（不超过 40 行）；`docs/planning/integrate-sc-mini/reports/` 只放决策简报；里程碑结束时把过程文档打 git 标签后移出工作树，并在 `docs/planning/ARCHIVE.md` 登记

## 3. 文档导航

| 想了解 | 读 |
|--------|----|
| 一句话定位与快速开始 | `README.md`、`MVP.md` 、`AGENTS-01.md`|
| 目标架构 / 双 IR 哲学 | `ARCHITECTURE.md`、`PHILOSOPHY.md` |
| 扩展机制 | `docs/extension-mechanism.md`、`docs/mvp/extending-targets.md` |
| Pattern 与理论 | `theory/`、`spec/`、`docs/patterns/`（语义契约）、`patterns/registry/`（机器草案）、`corpus/` |
| Pattern 规范体系（三层+一索引；实现/写作纪律；进度索引） | `docs/patterns/pattern-implementation.md`、`docs/patterns/pattern-field-authoring.md`、`docs/patterns/README.md` |
| 文档分类 | `docs/DOC-MAP.md` |
| 文档怎么写、写完怎么校验 | `docs/governance/doc-style.md`、`python3 scripts/doc-style-lint.py` |
| **决策模型（遇到岔路怎么判、哪些可自决）** | `AGENTS-02-decision-model.md` |
| 旁路权限运行时 | `packages/sra-laravel/README.md`、`packages/sra-laravel/docs/USAGE.md` |
