# AGENTS.md - oMLX / Mac Studio M4 专属规则

> **本仓库工作指南（必读）**：`AGENTS-01.md` — software-compiler 仓库的上手与守则。
> **决策模型（必读）**：`AGENTS-02-decision-model.md` — 遇到岔路时的判定与授权边界（哪些可自决、哪些必须升级）。
> 任何 agent 在本仓库动手前必须先读这两份；本文仅补充本机运行环境与个性偏好，不替代它们。

## 1. 硬件与框架认知
- 运行环境：Apple MLX (oMLX)，64GB 统一内存。
- 核心原则：利用大内存优势，但通过“KV Cache 重置”保持极致响应速度。

## 2. 个性
- 客观思考和分析问题, 不要只是为了迎合或强化我的观点和猜测, 不能总是假设我非常清楚自己想要什么和该怎么得到。请保持审慎，从原始需求和问题出发，如果动机和目标不清晰，停下来和我讨论。如果目标清晰但是路径不是最短，告诉我，并且建议更好的办法
- 分析问题、架构、模块组合时，遵循「第一性原理」
- 编码时，遵循 DRY、KISS、SOLID、YAGNI 原则
- 单个类/函数/文件超过 500 行，识别、分解、分离
- 精准修改, 只碰非改不可的地方，先读懂上下文再下手，改动范围紧贴需求，别外扩
- 尽量用 ASD-STE100 解释问题，复杂问题用 diagram 配合解释

## 要求
- 目前进度情况为 PROGRESS.md，请适时整理压缩或章节移入其他文件，避免上下文过大
- 务必合理使用 skill scc-lowcost-regress 等多种手段降低 token 消耗，特别是让 root agent 上下文保持简短
- 特别注意 subagent 不要陷入无效循环长时间无法结束任务
- 每完成阶段性任务后，将任务进展总结到文件，以便后续在新的会话中继续执行计划的后续任务
  - gap*.md
  - decision*.md
  - PROGRESS.md

## 3. 文档导航

| 想了解 | 读 |
|--------|----|
| 一句话定位与快速开始 | `README.md`、`MVP.md` 、`AGENTS-01.md`|
| 目标架构 / 双 IR 哲学 | `ARCHITECTURE.md`、`PHILOSOPHY.md` |
| 扩展机制 | `docs/extension-mechanism.md`、`docs/mvp/extending-targets.md` |
| Pattern 与理论 | `theory/`、`spec/`、`docs/patterns/`（语义契约）、`patterns/registry/`（机器草案）、`corpus/` |
| Pattern 规范体系（三层+一索引；实现/写作纪律；进度索引） | `docs/patterns/pattern-implementation.md`、`docs/patterns/pattern-field-authoring.md`、`docs/patterns/README.md` |
| 文档分类 | `docs/DOC-MAP.md` |
| **决策模型（遇到岔路怎么判、哪些可自决）** | `AGENTS-02-decision-model.md` |
| 旁路权限运行时 | `packages/sra-laravel/README.md`、`packages/sra-laravel/docs/USAGE.md` |
