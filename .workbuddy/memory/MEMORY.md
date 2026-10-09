# 项目长期记忆 — software-compiler（sc-mini 整合分支）

> 记录跨任务有效的项目约定。一次性发现写入 `YYYY-MM-DD.md`。

---

## 核心架构原则：编译器不认识业务，也不认识 target

**这是本项目最高优先级的设计约束。** 任何涉及「具体业务语义」或「某个 target 的具体实现」
的决定，都**不应在编译器里决定或固化**。

### 为什么

编译器必须以**多种 target 与多种业务类型**为目标。一旦编译器里固化了某个 target 的
做法，这个决定就同时成为：

1. 其他 target 的错误默认值；
2. 业务语义泄漏进技术层——换业务就得改编译器，改编译器就得回归所有业务。

### 判据（决策前必问）

| 问题 | 若答案… |
|---|---|
| 这个决定**换个 target 会变**吗？ | 会 → 归 target 词汇表（`target.yaml` / overlay 注册表） |
| 这个决定**换个业务类型会变**吗？ | 会 → 归 BIR 声明或 Pattern 参数 |
| 它是**机制**还是**约定**？ | 约定（如路径怎么拼、键叫什么）→ 归 target；机制（如何合并、如何校验）→ 归编译器 |

### 已在代码中确认的机制支撑

三条事实使「target 自决」在当前结构下天然可行：

| 事实 | 位置 | 含义 |
|---|---|---|
| `ExpandPass(doc, reg)` **不接收 target** | `internal/pass/expand.go:14` | 合并阶段与 target 解耦，业务层**不可能**知道 target 形态 |
| `EndpointCap` 自称 "**portable** backend access surface" | `internal/capir/types.go:653` | CapIR 字段语义是目标无关的**逻辑结构**，不是某目标的 HTTP 字面量 |
| 渲染期逐字搬运 CapIR | `internal/render/pipeline/crud_backend.go:98`（`Path: ep.Path`） | 形态决策的位置**正好在 target 边界上**，target 有条件自己决定 |

### 当前已知的违反点

| # | 违反 | 位置 | 归属 |
|---|---|---|---|
| 1 | Laravel 的 `/api/` 前缀写死在业务层 Pattern Expand | `internal/pattern/crud.go:44` | S3b（target 词汇表） |
| 2 | 斜杠形态在 Pattern 内四处各自硬编码 | `crud.go:37/48/56`、`search.go:135-149` | S3b（同上） |
| 3 | Laravel 文件种类与路径写死在 Go | `internal/render/pipeline/crud_backend.go` | S3b（D-target 已裁决） |
| 4 | PHP 字面量在 Go 里拼装 | `internal/render/pipeline/crud_backend_vm.go:176-191` | S3b（D-target 已裁决） |
| 5 | i18n 数据实际存储方式 | 待 S6b 查实 | S6b，须先判定是否属 target 词汇表 |

违反点 1/2 的根因值得记住：`resourcePath()`（`internal/pattern/naming.go:44`）只返回
`pluralize(toSnake(name))` = `invoices`（无斜杠），斜杠与 `/api/` 是 Pattern 各自拼上去的。
**这不是疏忽，是业务层拿不到 target 信息时的必然结果**——所以修法必须是「把决定移交」，
不是在 Pattern 里换个拼法。

### 与既有决策的关系

`00-decisions.md` §1 的 **D-target** 已裁定「target 机制替换硬编码」，
§1 的 **D-bir** 已裁定「薄 BIR，语义由 Pattern 展开」。
本原则是这两条在日常决策中的**判据化**，不新增决策，是它们的执行标准。

---

## 术语约定：「v1 等价要求」

这是本项目整合计划的**专有术语**，不是通用说法。权威定义在
`docs/planning/integrate-sc-mini/00-decisions.md:200`：

> v1 等价包括：生命周期独立 transition 路由 · 直接更新状态的拒绝规则 · 分页 envelope ·
> CEL · 关系 · 权限 · 以及 decimal/money/quantity/address 的**存储与响应契约**；
> **不得等 S5b 或 Gin 新增任务才处理**。

**含义**：v2 必须在**切换前**具备这些能力，不能推给未来任务。S3d 闸门只验 T12a（v1 等价），
不验新增能力。

**用它做什么**：判断某个「声明了但零消费」的能力该不该接线——**在清单里就该接线，
不在就该标 `pending`**。当前清单点名的 4 项：`field-security` 授权语义、
`lifecycle` terminal/field_rules、`write_only` / `sensitive`。

⚠️ **不要把「等价要求」当成「已有实现」**。清单说的是「必须具备」，
其中至少 4 项目前是**声明了但零消费**（`lifecycle` terminal 即 GAP-006）。

## 已 accepted 规范中不存在的语义（owner 裁决引入）

owner 于 2026-10-04 裁决「`quantity` 用整数，同类计量单位之间必须可换算（声明换算比例）」。
**换算比例在现行规范中完全不存在**——`unit` 是单个标签常量（`^[A-Za-z0-9]{1,16}$`），
不是可换算量纲。

已 accepted 的相关规范：[RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)
（`quantity` = `decimal` + 单位码，缺省 `scale: 2`）与
`spec/02-kernel.md:83`（列为 Specified）。

**教训**：owner 裁决可能引入已 accepted 规范未定义的语义。这类裁决**不能顺手在实现里补**，
必须先立 RFC 修订规范，否则规范与实现分叉。已在 ADR-0001 §14bis 登记为 Q15。

**未定的三点**（属业务决策，编译器不应代决）：换算比例的表达位置、
整数化后 `scale` 是否对 `quantity` 失效、跨单位换算的舍入规则。

---

## 涉及框架/运行时行为的断言：必须跑一次，读代码不够

**这是本项目已四次让我判错方向的失误类型。** 判据：

> 框架的**规范化、前缀、参数处理、路由注册**是**运行时的约定**，静态读不出来。
> 断言「Laravel/框架会怎样」时，**必须在容器里跑一次**，不得以「读模板源码」代替。

今天四次实例（全部由 subagent 或我的复核推翻）：

| # | 我的断言 | 实测结果 | 错因 |
|---|---|---|---|
| 1 | F3 确定性缺陷不存在 | 存在（`laravel-cap` 上 4 种哈希） | **凭采样**（只测 `laravel`） |
| 2 | PHP `round()` 用银行家舍入 | `PHP_ROUND_HALF_UP`（四舍五入） | **凭印象断言语言语义** |
| 3 | 整数化「未生效」 | 门控在「单位能否解析」，样例 0.3 无表⇒**正确保持 decimal** | 未先查门控条件 |
| 4 | F2 是重复路由 · `/api/` 是硬编码污染 | Laravel **规范化前导斜杠**⇒不重复；`/api/` 来自 `bootstrap/app.php` | **读模板代替运行** |

**派发 prompt 时必须写明这一条**——subagent 若环境允许（Docker + 镜像就绪），
**不许把框架行为标为「推断」**，必须实跑。

## 登记任何「已保护」之前：往里塞垃圾，看闸门是否变红

**一个从未被比较的 golden / 断言 / 守卫，比没有它更危险**——它让人误以为该路径有回归保护。

**今天实测案例**：`conformance/level-2/procurement/expected/backend.ir.yaml`
从未被比较（`runner.go` 只硬编码 4 条 level-2 路径，不含它）。
我往里追加一行垃圾，conformance **仍 exit=0**。

⚠️ 后果：批次 1/2/3 若按 RFC §7 字面把断言放进该目录，
**会交付一个永不执行、闸门照样绿的断言**。
且 `spec/02-kernel.md:353` 还把它列为 RFC-0015 的 Test 证据——**规范声称的覆盖不存在**。

### 验证方法（成本极低，应作为前置）

```
往该 expected 文件追加一行明显非法的内容 → 跑 conformance → 必须变红
```

**绿 = 该夹具无效，先接线再登记**。

**推广**：适用于任何「已覆盖 / 已保护 / 已验证」的说法。
**断言保护力之前先证伪它**。

### 今天记录的第 1–4 例同根因（均为「声明了 + 注册了 + 无消费方」）

| # | 声明 | 状态 |
|---|---|---|
| 1 | `lifecycle` 的 `terminal` | GAP-006 |
| 2 | BIR 侧 `bigint` | ✅ 已修（`2dae854`） |
| 3 | `vue` 的 `numeric.rounding` | ⏳ **等产品契约**（B7） |
| 4 | `procurement/` 的 golden | ⏳ **从未被比较** |

**三者齐全时所有人工检查都通过**——只有自动守卫或「塞垃圾」能抓到。

## 验证纪律（跨 agent 协���）

本机（macOS / OrbStack）有若干**会静默给出错误结果**的工具行为。任何用它们得出的结论
必须用第二手段复验：

| 陷阱 | 表现 | 规避 |
|---|---|---|
| **本机无 `rg` 二进制** | 命令不存在 | 用 Grep 工具；跨 agent 派发时**不得假设 `rg` 可用** |
| **BSD grep 的 `\|` 交替** | `grep -c 'a\|b'` 错误返回 0 | 用 `grep -E`；**同一会话内已三次踩中，其中两次直接给 owner 上了错误结论**（检查点表位置、RFC-0017 实施状态——后者导致 owner 对已完成的工作下达「完整实施」指令）。凡 `\|` 出现在 grep 参数里即视为缺陷，写命令前自检 |
| BSD grep 的 `\b` 词边界 | `grep -c '\bbeta'` 错误返回 0 | 改用其他手段；**假阴性会直接颠倒结论** |
| Grep 工具大小写敏感 | 模式 `units:` 匹配不到 Go 的 `Units`/`yaml:"units"` | 排查「是否存在」用 `-i` + 多形态模式（units\|Units\|to_base）|
| `grep -rlc` | 输出 `file:count` 而非文件名（`-l` 与 `-c` 语义冲突） | 要文件名用 `-rl`，要计数用 `-rc` |
| `sed -i` | macOS 需空扩展参数；**本会话 `sed -i ''` 亦报 No such file or directory** | 小文件改写直接用 Edit 工具，不依赖 sed |
| `git commit --amend` | **会把已暂存的他人在途改动一并卷入** | 修正 commit message 用新 commit，绝不 amend |
| Docker 长命令 | 沙箱下可能 SIGTERM（exit 137） | 改用短命令；不可用时如实报告环境限制，**不据此宣称任务完成** |

**根本判据**：**「没采到」不等于「不存在」**。用样本下「不存在」的结论前，
先确认采样覆盖了正确的主体（如只测 `laravel` 采样 20 次不能否证 `laravel-cap` 的问题）。

**升级判据（2026-10-09 教训）**：任何将导致 owner 决策的「未实施/不存在/未派发」类否定性结论，
上报前**必须经两种互相独立的检索手段复验**（如 grep -E + Grep 工具 -i，或检索 + git log --grep）。
单一手段的假阴性已经两次把 owner 的决策建立在了错误前提上。

---

## 提交纪律

- **不要 `git add -A`**：工作区常驻其他 agent 的在途改动。
- 提交前 `git show --stat HEAD` 确认文件清单。
- `internal/pattern/` 整个目录**本就 gofmt 不干净**——只对自己改过的文件跑 `gofmt`，
  且**先确认该文件改前是否已不干净**（用 `git show HEAD:file | gofmt -l` 对比），
  不要把无关的既存格式问题卷入提交。

---

## 容器镜像锁定（owner 2026-10-09 裁决）

**一切容器验证只用本机现有镜像，禁止 docker pull / build 新版本。**

- 白名单（以 image-env-audit-2026-10-08.md 报告为准）：`scc-acceptance-php:8.4`、`mysql:8.0`。
- 派发 prompt 必须写明：缺镜像 → **停下报告**，不得 pull；docker run 尽量带 `--pull=never`；
  composer 用 `--no-dev` 避免外部 dist 下载（pint 15MB 曾反复 300s 超时）。
- 已知本机风险：宿主 shell 孵化层整体卡死（全部命令 exit 137，含 echo）——Docker 长命令
  拆短、逐样例、同一失败两次无进展即停。

## owner 裁决速记（2026-10-09）

- **WIRE-007 保留现号位不换**（语义承接登记在 code-mapping §4.11 即终态）。
- **AGENTS.md 不还原**：oMLX 规则保留，顶部已加固为 AGENTS-01.md 必读指向（16ff033）。
- **usable_in 单值闭集**：S5b 完成后检查是否扩到 ≥2；扩值时必须转正注册
  CheckV2ClosedSetCoverage（当前为协议盲区，靠 svc.021 负例钉住）。
- **RFC-0017（单位换算）三批实施已全部完成**（2026-10-04 晚，早于本整合派发周期：
  63731f8 批次1 spec → c853c77 BIR 0.4 → c1d2644 批次2 整数存储 → b4a372b 批次2 收尾
  → 6043474 批次3 负例+golden，实施报告在 reports/RFC-0017-batch2-impl.md）。
  舍入设计有实测裁决：MySQL CAST(2.5) 与 PHP (int)2.5 分歧 ⇒ 舍入必须按 target 声明
  （target.v2.yaml numeric.rounding + numeric_input.php.jet narrow()），CelEvaluator 不做静态舍入。
  lead 于 2026-10-09 复核：level2.unit_conversion 在 50 项常跑清单、4 负例全在执行、
  证伪抽查（篡改期望 KERN-010 → CONF-001 红 → 恢复绿）通过。
  ⚠️ 曾于同日因 grep 陷阱误报「三批未派发」并写进本文件——已更正。上负面结论须双手段复验。
- **RFC-0020 审阅裁决（Q1–Q4 已裁，Q5/Q6 补充信息后二裁）**，记录在
  `00-decision-rfc0020-review-2026-10-09.md`：
  - **Q1 catalog 默认不收紧**——字典表需要后台维护，5 动词全开，收紧走显式子集声明；
    **推翻了任务书/00-decisions §7「catalog 只开 list」原文**，S5b-B B-1 须同步该措辞。
  - Q2 BIR 维持 0.2，完成后统一升版。
  - Q3 runtime 六码独立成族（实测无既有体系可并入——v2 产物 403 均裸 abort(403)，
    SRA 是授权理论非响应码登记表）。
  - Q4 ACT-001/002 号位重定义为合并冲突码（原 ActionRule 语义确认作废）。
  - Q5（切片编译期化+实现推迟+SCP 改判 PAT-SRCH）与 Q6（CAP-005/006 修订到 effects 面、
    008/009/010 转 reserved 构造消除）**已二裁（均按建议确认）**——RFC-0020 已转
    `accepted`，S5b-B 已派发；spec 02/04/05 修订登记为独立 spec impact 批不随做。
