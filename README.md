# Software Compiler

> Compile Business into Software.

Software Compiler 将**业务模型**编译为企业软件——不是 Low-Code，也不是泛用代码生成器。

```
Business Model
      ↓
Business IR  (+ Presentation Spec → Frontend overlay；可绑定 Interaction Pattern)
      ↓
Compiler Pass → Target IR → Renderer
      ↓
Backend / Frontend / …
```

业务语义写在 Business IR；信息架构与可移植呈现写在 [Presentation Spec](theory/PRESENTATION.md)（与 BIR 并列）；交互壳收敛靠 [Interaction Pattern](theory/INTERACTION.md)（呈现侧分库，不进 POEA 业务六族）。Presentation v0.1 已由 `presentation.x6` 扩展接入 `scc compile`；Interaction Pattern 仍未接线、也不属于本轮核心范围。

---

## 文档入口

| 文档 | 用途 |
|------|------|
| **[MVP.md](MVP.md)** | **当前实现事实源**：范围、快速开始、目录 |
| [ARCHITECTURE.md](ARCHITECTURE.md) | 愿景架构（含 MVP / 目标分层） |
| [MANIFESTO.md](MANIFESTO.md) / [PHILOSOPHY.md](PHILOSOPHY.md) | 宣言与设计原则 |
| [Intro.md](Intro.md) | 叙事导读 |
| [theory/](theory/README.md) | 理论体系与术语表 |
| [spec/](spec/README.md) | BM Spec（Level 1/2 executable draft） |
| [corpus/](corpus/README.md) | 语料库 |
| [packages/](packages/README.md) | SRA 等旁路运行时（独立于编译器权限 MVP） |
| [docs/mvp/ir-mvp.md](docs/mvp/ir-mvp.md) | Dual IR 与 Pass 细节 |

---

## 快速开始（当前 MVP）

**范围：** 手写 Business IR ⇒ Laravel + Vue(TDesign) + MySQL 默认栈；`gin` + `vue-tdesign` 是已存在的第二后端/前端目标对，`vue-bm-editor` 是 Web UI 自身使用的 Go + Vue3 目标。  
**Level 2 核心：** BIR `0.2`、master-detail、受限 CEL 校验/计算字段、
lifecycle、ownership/RBAC、org-scope。
**扩展：** `lookup`（显式 extension，非 L2 MUST）、`presentation.x6`（Presentation Spec 已接线）。
**不在本轮核心范围：** Domain DSL / Parser、完整 Workflow Pass、AI Pass、
Interaction Pattern 的 shell/wizard 执行语义。

```bash
go run ./cmd/scc validate examples/crm
go run ./cmd/scc normalize examples/crm -o /tmp/crm.normalized.yaml
go run ./cmd/scc conformance
go run ./cmd/scc compile examples/crm -o output
docker compose up -d
cd output/backend && cp .env.example .env && composer install && php artisan key:generate && php artisan migrate && php artisan serve
# 另开终端
cd output/frontend && npm ci && npm run dev
```

完整步骤与 Dual IR 说明见 [MVP.md](MVP.md)。

### BM Editor（Web UI 2.0）

Go HTTP 服务 + Vue3 工作台：新建/打开/克隆项目，统一编辑 `business.ir.yaml` 与 `presentation.yaml`，提供 BIR、Pattern、layout、interact 的完整属性编辑、诊断、编译与预览。元模型由运行时结构和 registry 资产导出；完成运行时注册或闭集扩展后，Web UI 自动获得能力，不复制词表到前端。

```bash
go run ./cmd/scc compile-editor-ui -o cmd/bm-editor/editor/dist
go run ./cmd/bm-editor --allowed-dirs examples --dir examples/crm
# 浏览器打开启动日志中的 /login?token=... 一次性入口
```

Web UI 自身的应用声明与路由由 `examples/bm-editor-ui/{business.ir.yaml,presentation.yaml}` 经正式 v2 流水线生成：

```bash
go run ./cmd/scc compile examples/bm-editor-ui -o /tmp/bm-editor-target \
  --backend gin --frontend vue-bm-editor --pipeline v2
```

详见 [docs/bm-editor-authoring-guide.md](docs/bm-editor-authoring-guide.md)、[docs/mvp/metamodel-export.md](docs/mvp/metamodel-export.md) 与 [docs/mvp/bm-editor-build.md](docs/mvp/bm-editor-build.md)。

### 作者面 CLI 闭集（informative）

本节是参考实现的**信息性**清单，不增加规范条款。`scc` 当前子命令闭集如下：

| 子命令 | 用途（一句话） |
|--------|----------------|
| `scc compile [input-dir]` | 跑完整流水线，落盘 `output/ir/` 并渲染所选后端/前端 |
| `scc validate [input-dir]` | 只加载与校验输入，打印诊断，不写产物 |
| `scc normalize [input-dir] [-o out]` | 输出规范化后的 Business IR（缺省写 stdout） |
| `scc actions [input-dir]` | 打印 Canonical Action Contract 只读视图（RFC-0020） |
| `scc analytics [input-dir] [-o out]` | 编译 `analysis.yaml`；带 `-o` 时落盘分析 IR、SQL 与 `analytics.json` |
| `scc i18n scaffold [input-dir] [--locale tag]` | 一次性播种输入语料 `i18n/<locale>.yaml`，不覆盖已有文件 |
| `scc conformance [flags]` | 运行 BM Spec 一致性套件（`--suite/--templates/--level/--extension`） |
| `scc codes` | 打印结构化诊断的机器码表 |
| `scc compile-editor-ui [-o dir] [--source dir]` | 由 Web UI 自身 BIR/PS 生成声明并构建/嵌入 Vue3 工作台 |
| `scc version` | 打印编译器、Spec、Level 与 BIR 版本 |
| `scc help` | 打印用法与可用 backend/frontend（同 `-h`/`--help`） |

其中 `scc conformance` 是 Profile 引用的符合性入口；其余子命令是参考实现的便利入口。
**normative 的符合性契约见 [`spec/07-conformance.md`](spec/07-conformance.md)**（§4 测试
原则与分层、§5 扩展），本表不改变其义务。

### 输入示例（Business IR，非 DSL）

```yaml
version: "0.2"
app: { name: crm, title: CRM }
entities:
  - name: Customer
    fields:
      - { name: name, type: string, required: true, label: 名称 }
    patterns: [crud]
```

样例目录：[`examples/crm/business.ir.yaml`](examples/crm/business.ir.yaml)。  
Presentation Spec 样例（由 `presentation.x6` 扩展消费）：[`examples/crm/presentation.yaml`](examples/crm/presentation.yaml)。

---

## 仓库结构（摘要）

```
SoftwareCompiler/
├── cmd/scc/                 # CLI
├── internal/                # bir / tir / pass / render / compile
├── templates/               # laravel + vue skeletons & overlays
├── schemas/                 # IR / Presentation Spec schema
├── examples/                # crm、quote-to-cash 等
├── packages/                # sra-laravel、sra-schema（旁路包）
├── conformance/             # BM Spec 一致性套件
├── AGENTS.md                # AI 编码助手工作指南（LLM 自动读取；Pattern 路由见 §8.1）
├── docs/patterns/           # Pattern 语义契约 + 写作/实现规范 + 进度索引
├── theory/ · spec/ · corpus/
└── docs/mvp/
```

当前 Level 2 MVP 已实现 **30+ Pattern**（可执行 27 + validation-only 7）；
核心 L2 Core 为 `crud`、`master-detail`、`lifecycle`、`ownership`、`rbac`。
`lookup` / `tree` / `approval` / `field-security` 等为扩展 Pattern。
更多 Pattern 与呈现接线见 theory / spec / corpus。

可执行集以 `docs/patterns/README.md` 机器校验块为准（`status_index_test.go` 自动断言）。

---

## Pattern 规范体系（三层 + 一索引）

Pattern（业务模式）是本项目的核心资产：可参数化、可展开、带不变量的
**可执行编译单元**（POEA 六元组）。相关规范按「三层 + 一索引」组织，
**语义契约与执行真相分离**——写全 YAML 不等于已实现，`internal/pattern/*.go`
才是当前实况的唯一权威：

| 层 | 位置 | 作用 | 维护者 |
|----|------|------|--------|
| ① 语义契约 | `docs/patterns/<name>.md` | 人读的目标语义（Intent/边界/参数/组合），只写「应当成立什么」 | Pattern 维护人 |
| ② 机器形状草案 | `patterns/registry/<name>.yaml` | 同一契约的机器可读形状（params/requires/expansion/invariants/render_touches） | Pattern 维护人 |
| ③ 唯一执行真相 | `internal/pattern/<name>.go` | Go expander：参数校验 + 能力投影，**实况的唯一权威** | 编译器维护人 |
| ④ 差值报告 | `docs/patterns/README.md` | 目标 vs 实况：已执行子集、已知缺口；由 `status_index_test.go` 机器断言 | 全库一份 |

**配套规范文档：**

| 文档 | 定位 |
|------|------|
| [`docs/patterns/pattern-field-authoring.md`](docs/patterns/pattern-field-authoring.md) | 七列写作纪律：怎么写语义契约与 registry 草案 |
| [`docs/patterns/pattern-implementation.md`](docs/patterns/pattern-implementation.md) | Go 实现规范：10 步实现清单、诊断码速查、Definition of Done（**LLM 实现代码时必读**） |
| [`spec/03-patterns.md`](spec/03-patterns.md) | Pattern 规范本体：六元组抽象语法、静态语义、诊断码、组合代数 |
| [`theory/POEA.md`](theory/POEA.md) | Pattern 形式化定义与组合代数（理论层） |
| [`internal/pattern/registry_yaml_params_test.go`](internal/pattern/registry_yaml_params_test.go) | 机器断言：registry YAML ↔ Go 参数面一致性（CI 强制执行） |

> **给 AI 编码助手的入口：** [`AGENTS.md`](AGENTS.md) §8.1 提供「任务 → 文档」路由表与三条红线；改 Pattern 前先读 `pattern-implementation.md`，改完同步 README 索引与两个机器断言测试。
