# 文档地图（DOC-MAP）

> **Doc-status:** living-spec
> **As-of:** 2026-10-21
> **Authority:** yes（本仓文档分类与阅读顺序的活索引。每类文档「怎么写」见 [governance/doc-style.md](governance/doc-style.md)；写什么以 `spec/` 为准）

本文件只回答一个问题：**这份文档属于哪一类，以及能不能拿它当依据**。分类结果机械可判定，见 §3 机器块。

---

## 1. 该读什么（按问题）

| 你想了解 | 读 |
|----------|-----|
| 项目定位与快速开始 | `README.md` → `MVP.md` → `AGENTS-01.md` |
| 遇到岔路怎么判 | `AGENTS-02-decision-model.md` |
| 规范正文 | `spec/README.md` |
| 开放决策登记 | `spec/appendix-b-open-decisions.md` |
| RFC 索引与状态 | `docs/rfcs/README.md` |
| Pattern 语义契约 | `docs/patterns/*.md`（除 `README.md` 与 review 类） |
| Pattern 实现进度（唯一权威） | `docs/patterns/README.md` 机器块 + `internal/pattern/*.go` |
| Pattern 机器草案 | `patterns/registry/*.yaml` |
| Pattern 写作与实现纪律 | `docs/patterns/pattern-field-authoring.md`、`docs/patterns/pattern-implementation.md` |
| 理论体系（非规范） | `theory/README.md` |
| 旁路权限运行时 | `packages/sra-laravel/README.md` |
| 文档治理 | `docs/governance/` |
| 已移出工作树的历史过程文档 | `docs/planning/ARCHIVE.md`（git 标签 `docs-archive-2026-11-24`） |

**不要**用下列东西判断当前实现进度：`docs/planning/**/reports/`、`docs/审查-*`、`docs/spec-2026-*.md`、`docs/progress-*.md`、`output/`、`.workbuddy/memory/`、`.codebuddy/memory/`。

---

## 2. 文档类别

匹配顺序自上而下，先命中先定类。类别决定「必填头部」与「能否作依据」两件事。

| 类型 | 匹配规则（路径模式） | 头部 | 可否作依据 | 处置 |
|------|---------------------|------|-----------|------|
| **G 记忆/生成物** | `.workbuddy/**`、`.codebuddy/**`、`output/**`、`baselines/**`、`session/**` | 不要求 | 否 | 不进导航 |
| **治理** | `docs/governance/**`、`docs/DOC-MAP.md`、`docs/patterns/pattern-field-authoring.md`、`docs/patterns/pattern-implementation.md`、`AGENTS*.md` | 必填 | 是 | 持续维护 |
| **A 规范真相** | `spec/**`、`docs/rfcs/**`、`docs/patterns/README.md`、`docs/RFC-0XXX-*.md`、`README.md`、`MVP.md`、`ARCHITECTURE.md`、`docs/presentation-authoring-guide.md` | 必填 | 是 | 持续维护 |
| **D 快照审查** | `docs/审查-*`（文件与目录）、`docs/spec-2026-*.md`、`docs/progress-*.md`、`docs/planning/**/reports/**`、`docs/planning/realsee-blind-audit/**`、`docs/patterns/pattern-review-*.md`、`docs/mvp/document-consistency-report.md` | 必填 | 是（限其 As-of 时点） | 冻结；过期新建不加改 |
| **B 语义契约** | `docs/patterns/*.md`（除已命中上两类的文件） | 必填 | 是 | 只写目标语义；进度归 A |
| **C 理论/叙事** | `theory/**`、`docs/blog/**`、`docs/whitepaper-*.md`、`MANIFESTO.md`、`PHILOSOPHY.md`、`Intro*.md`、`docs/abbreviations.md`、`docs/bm-editor-authoring-guide.md`、`docs/ai-agent-erp-oa-crm.md`、`docs/lights-out-*.md`、`docs/mvp/**` | 不要求 | 否（非规范） | 随认知更新 |
| **E 执行计划** | `docs/planning/**`、`TODO.md`、`gap.md`、`docs/extension-mechanism.md`、`docs/field-type-system.md`、`docs/Business-Operation-Compilation-plan.md`、`docs/patterns/schema-prep-open-questions.md`、`docs/superpowers/plans/**` | 必填 | 是（限计划范围） | 完成后标 `completed-plan` 或 `superseded` |
| **F 包/样例** | `packages/**`、`examples/**`、`conformance/**`、`corpus/**`、`templates/**`、`schemas/**`、`docs/examples/**`、`docs/superpowers/fixtures/**` | 不要求 | 是（限所指对象） | 随实现更新 |

**头部三字段**（A/B/D/E/治理）：`Doc-status`、`As-of`、`Authority`，写法见 [governance/doc-style.md](governance/doc-style.md) §2。

**未命中任何规则的文件**不受头部校验。新增文档 MUST 归入某类；落在规则外等于绕过校验，`scripts/doc-style-lint.py --all` 会把它算进「未归类」计数。

---

## 3. 机器块

校验脚本 `scripts/doc-style-lint.py` 只读这一块，不解析 §2 表格。改分类 MUST 同改此块与 §2 表格，两者互为镜像。

```yaml
# doc-map-rules v1 — As-of: 2026-10-21
schema_version: 1
# 匹配顺序：自上而下，先命中先定类
rules:
  - category: G
    label: 记忆/生成物
    check_header: false
    patterns:
      - ".workbuddy/**"
      - ".codebuddy/**"
      - "output/**"
      - "baselines/**"
      - "session/**"
  - category: GOV
    label: 治理
    check_header: true
    patterns:
      - "docs/governance/**"
      - "docs/DOC-MAP.md"
      - "docs/patterns/pattern-field-authoring.md"
      - "docs/patterns/pattern-implementation.md"
      - "AGENTS*.md"
  - category: A
    label: 规范真相
    check_header: true
    patterns:
      - "spec/**"
      - "docs/rfcs/**"
      - "docs/patterns/README.md"
      - "docs/RFC-0XXX-*.md"
      - "README.md"
      - "MVP.md"
      - "ARCHITECTURE.md"
      - "docs/presentation-authoring-guide.md"
  - category: D
    label: 快照审查
    check_header: true
    patterns:
      - "docs/审查-*.md"
      - "docs/审查-*/**"
      - "docs/spec-2026-*.md"
      - "docs/progress-*.md"
      - "docs/planning/**/reports/**"
      - "docs/planning/realsee-blind-audit/**"
      - "docs/patterns/pattern-review-*.md"
      - "docs/mvp/document-consistency-report.md"
  - category: C
    label: 理论/叙事
    check_header: false
    patterns:
      - "theory/**"
      - "docs/blog/**"
      - "docs/whitepaper-*.md"
      - "MANIFESTO.md"
      - "PHILOSOPHY.md"
      - "Intro*.md"
      - "docs/abbreviations.md"
      - "docs/bm-editor-authoring-guide.md"
      - "docs/ai-agent-erp-oa-crm.md"
      - "docs/lights-out-*.md"
      - "docs/mvp/**"
  - category: E
    label: 执行计划
    check_header: true
    patterns:
      - "docs/planning/**"
      - "TODO.md"
      - "gap.md"
      - "docs/extension-mechanism.md"
      - "docs/field-type-system.md"
      - "docs/Business-Operation-Compilation-plan.md"
      - "docs/patterns/schema-prep-open-questions.md"
      - "docs/superpowers/plans/**"
  - category: B
    label: 语义契约
    check_header: true
    patterns:
      - "docs/patterns/*.md"
  - category: F
    label: 包/样例
    check_header: false
    patterns:
      - "packages/**"
      - "examples/**"
      - "conformance/**"
      - "corpus/**"
      - "templates/**"
      - "schemas/**"
      - "docs/examples/**"
      - "docs/superpowers/fixtures/**"
# 整文件豁免：该文件正文含规则定义本身，R3/R4 必然自判违规
file_exempt:
  - "docs/governance/doc-style.md"
```

D 类规则排在 B 类之前，故 `docs/patterns/pattern-review-*.md` 判为 D 而非 B。E 类规则也排在 B 类之前，故 `docs/patterns/schema-prep-open-questions.md` 判为 E 而非 B。`docs/patterns/README.md` 排在 A 类规则内、B 类之前，故判为 A。**B 类必须排在 D、E 之后**，否则这两个特例会被它吞掉。

---

## 4. 不在本地图范围

- `baselines/` 内的基线工程 README：生成/对照产物，不属文档体系。
- `packages/**/vendor/**`：第三方依赖自带文档。
- `.workbuddy/skills/**`：工具自带说明。
