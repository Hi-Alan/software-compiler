# 09 — MDA 失败经验正用 → 反漂移核对表

> **优先级**：常驻（护栏）｜ **关联**：`theory/README.md §2.2`、`theory/BM-SPEC.md §2.1` / `§4`、`theory/README.md §3`（健康度信号）
> **草案标注**：本篇是核对表 / CI 护栏设计，不涉及规范语义变更。

---

## 1. MDA 原貌（精确引用）

MDA 的失败不是"模型驱动"这个方向的失败，而是四个具体工程的失败：

| MDA 失败项 | 根因 |
|-----------|------|
| XMI 过于冗长 | 机器可读优先于人可读 |
| UML Profile 机制失败 | 每个团队自定义 Profile → 模型不可互换 |
| QVT 实现学术界化 | 工具链不可用、性能差 |
| MDA 工具的封闭生态 | 厂商锁定、价格昂贵 |

---

## 2. 项目现状锚点（已核实 —— 四个失败项已被显式回答）

本项目在理论层**已经逐条回答了这四个失败**（即"负资产的正用"已成立）：

| MDA 失败项 | 本项目回答 | 落点 |
|-----------|------------|------|
| XMI 冗长 | YAML 文本（人可读优先） | `schemas/business.ir.schema.yaml` + `examples/crm/business.ir.yaml` |
| UML Profile 失败 | Kernel 极小 + Pattern 泄洪（新概念先证伪 Pattern） | `theory/BM-SPEC.md §2.1`、`spec/02-kernel.md §1` |
| QVT 学术界化 | Go 编译器，确定性 Pass | `internal/pass/`、`docs/mvp/compile-pipeline-intro.md` |
| 封闭生态 | 开源 + 开放文本 + 任何团队可扩展 Target | `README.md`（参考实现开源）、`templates/*/overlays/` |

`theory/README.md §2.2` 与 `theory/BM-SPEC.md §2.1` / `§4` 已把这些写进理论；`theory/README.md §3` 的健康度信号 2（Kernel 概念增速）是量化护栏。

---

## 3. 缺口

**已有回答，但缺一份"反漂移核对表"**：随着系统长大（Pattern 库扩张、Target 增多、可能引入更多 Kernel 概念），容易在无意识中重蹈 MDA 覆辙——例如：

- 为图方便往 BIR 里塞 Target 词法（重演 XMI 式"格式膨胀" / Target 污染）；
- 新需求直接加 Kernel 概念而非新 Pattern（重演 UML Profile 式"元模型膨胀"）；
- 把 Expresson 写成了程序（重演 QVT 式"过度学术化、不可分析"）；
- 某个 Target 搞私有扩展不贡献回 overlays（重演封闭生态）。

这些不该靠纪律记忆，而应成为 **CI / 代码评审的可执行护栏**。

---

## 4. 可落地建议（A：定位 + 验收）

**定位**：把四个 MDA 失败模式编码为**反漂移核对表 + 对应 CI 检查**，挂钩 `theory/README.md §3` 的健康度信号。

**具体动作**：

| 动作 | 改哪里 | 验收标准 |
|------|--------|---------|
| 写反漂移核对表文档 | 本篇 §5（或 `docs/` 护栏文档） | 四个失败模式各有一条可勾选的反漂移条款 |
| CI 检查：BIR 不得含 Target 词法 | 现有 schema 白名单 + `spec/02-kernel.md §3.4` 目标污染检查 | PR 引入 `t-input`/`Eloquent` 等词法 → 失败 |
| CI 检查：Kernel 概念增速 | `theory/README.md §3` 信号 2 | 新 Kernel 概念 RFC 缺 M2/M1 模板（见 `03-mof-layering.md`）→ 失败 |
| CI 检查：Expression 嵌套深度 | `spec/04-expressions.md §3.3`（`EXPR-DEPTH-001`） | 表达式超深度阈值 → warning/error |
| CI 检查：私有 Target 扩展须贡献回 overlays | `templates/*/overlays/registry.yaml` | 私有扩展未登记 → 提示 |

---

## 5. 草拟片段（B：反漂移核对表）

```markdown
# MDA 反漂移核对表（CI / 评审护栏）

## 防 XMI 式格式膨胀
- [ ] BIR 是否仍是人可读 YAML？（不得为机器优化牺牲可读性）
- [ ] 新增字段是否都在 schema 白名单内？（`spec/02-kernel.md §3.4`）
- [ ] 是否引入了 Target 词法？（Eloquent / TDesign / SQL 等 → 禁止）

## 防 UML Profile 式元模型膨胀
- [ ] 新概念是否走了 Kernel 准入 RFC + M2/M1 模板？（`03-mof-layering.md`）
- [ ] 是否本可作 Pattern 参数 / 组合，却被加进了 Kernel？
- [ ] Kernel 概念增速是否在健康基线内？（`README §3` 信号 2）

## 防 QVT 式过度学术化
- [ ] Expression 是否仍非图灵完备？（无循环 / 副作用 / I/O）
- [ ] 是否有人把"程序"写进了 Expression？（`EXPR-DEPTH-001`）
- [ ] 新 Pattern 展开是否确定性、可重编译一致？

## 防封闭生态
- [ ] 新增 Target 是否以开放 overlays 贡献，而非私有分支？
- [ ] 能力契约是否进 Capability Registry 而非硬编码？（`BM-SPEC §3`）
```

---

## 6. 关联 RFC / 规范章节

- `theory/README.md §2.2`（MDA 失败四问，已有回答）
- `theory/BM-SPEC.md §2.1` / `§4`（Kernel 防守 + 演进机制，已有）
- `theory/README.md §3`（健康度信号，已有）
- `spec/02-kernel.md §3.4`（目标污染检查，已有）
- `spec/04-expressions.md §3.3`（`EXPR-DEPTH-001`，已有）
- 配套：`03-mof-layering.md`（M2/M1 模板）、`08-transformation-composition.md`（组合护栏）
- 上游思想：`theory/MDA-Legacy.md §9`
