# AGENTS-03 — 工程纪律总纲（索引式）

> **Status:** Informative（**索引**，非规范，不新增纪律）。
> **Audience:** 新会话 / 新 agent / 复核者 —— 需要**一次看清**本项目开发纪律的人。
> **读法：** 本文件只做两件事：把散落在四处权威文档里的纪律**提炼成可扫读的总纲**；为每一条给出**权威落点**。
> ⛔ **与 [`AGENTS-01.md`](AGENTS-01.md) / [`AGENTS-02-decision-model.md`](AGENTS-02-decision-model.md) 冲突时，以那两份为准。**
>
> **版本锚点：** 本文全部 `文件:行号` 核对于提交 **`e806ebb`**（2026-10-15）。
> ⚠️ 行号会漂移 —— 引用时以**章节号 / 符号名**为准；必要时 `git show HEAD:<file> | grep -n` 复核（⛔ 不读工作区）。

---

## §0 30 秒速览

本项目最独特之处：**把「开发纪律」本身做成了有闸门的资产** —— 不变量可判、决策分级可判、简报结构可机械校验。

三层结构：

| 层 | 回答 | 权威 |
|---|---|---|
| **一条主线** | 什么是不变的价值观 | [`PHILOSOPHY.md`](PHILOSOPHY.md) · [`MANIFESTO.md`](MANIFESTO.md) |
| **两层判定** | ① 能不能做（不变量）② 谁来定（分级） | [`AGENTS-02`](AGENTS-02-decision-model.md) §2 / §4 |
| **三类证据纪律** | 闸门承重 · 口径完整 · 追溯到位 | [`PROGRESS.md`](docs/planning/integrate-sc-mini/PROGRESS.md) §4 / §5 |

**短名约定：** 下文的 `PROGRESS.md` / `PLAN-README.md` / `DECISION-JOURNAL.md` 均指 `docs/planning/integrate-sc-mini/` 下的同名文件。

两条主线判据的浓缩：

```mermaid
flowchart LR
    BIR[Business IR] -->|Pattern Expand| CAP[Capability IR] -->|Lower| TIR[Target IR] -->|Render| CODE[代码]
    MAIN["① 业务优先于技术<br/>② 一份定义<br/>③ 双 IR 互不污染<br/>④ 代码是产物"] -.-> BIR
```

---

## §1 架构：四层互不污染

核心主张：**企业业务才是真正的源代码**，代码只是编译产物（`PHILOSOPHY.md:40`、`:52`）。

架构的第一原则不是分层，而是**层的边界不可越**（`AGENTS-01.md:62`）：

```mermaid
flowchart TD
    BIR["Business IR<br/>业务语义 · 技术无关 · 保持薄<br/>⛔ 表名 / FK 列 / ORM / 框架名"] --> CAP["Capability IR<br/>Pattern 展开后的能力语义<br/>⛔ 物理表名 / 框架词法"]
    CAP --> TIR["Target IR<br/>可移植技术形状<br/>⛔ fillable / exists: / TDesign 控件名"]
    TIR --> R["Renderer / templates<br/>框架词法唯一合法层<br/>⛔ 回读 Business IR"]
    R --> CODE["Laravel + Vue + MySQL<br/>可运行软件 · 是产物不是设计"]
```

| 层 | 允许 | 禁止 |
|---|---|---|
| Business IR | 实体、字段、`reference`/`collection`、pattern、呈现提示 | 表名、FK 列名、ORM、校验 DSL、框架名 |
| Capability IR | `endpoint`/`page`/`menu`/`api` 语义意图；逻辑实体名与字段名 | 物理表名/列名、框架词法 |
| Target IR | `schema`/`resource`/`endpoint`/`page`/`api`（语义类型） | `apiResource`、`fillable`、`exists:…`、`foreignId`、TDesign 控件名 |
| Renderer / templates | 框架 DSL、物理列映射、图标映射 | 回读 Business IR |

**Pass 链**：Strict Parse → Normalize → Validate/CEL/Relation → Expand(Pattern Registry) → LowerToTarget → Render（`ARCHITECTURE.md:65`）。

### §1.1 三个让分层「可执行」的机制契约

| 机制 | 内容 | 落点 |
|---|---|---|
| **Pattern 资产三层 + 一索引** | ① 语义契约 `docs/patterns/<n>.md` ② 机器草案 `patterns/registry/<n>.yaml` ③ **唯一执行真相** `internal/pattern/<n>.go` ④ 差值报告 `docs/patterns/README.md` | `AGENTS-01.md:186` |
| **输出契约 staging + manifest + once** | 先渲染到 staging 再原子发布；`generated`/`written_once`/`preserved` 三模式；**一次归属，终身归属**；不在 manifest 里的文件发布时被清除 | `ARCHITECTURE.md:129` |
| **扩展面按层分流** | 加字段类型/action/约束 ⇒ **只改 `templates/` 的 Jet overlay + `registry.yaml`，⛔ 不改 Go**；加 Target ⇒ Renderer + 注册 + `templates/`；加 Pattern ⇒ 只在 `internal/pattern/` | `AGENTS-01.md:179` |

### §1.2 Pattern 三条红线（历史事故教训，LLM 高频违反）

1. ⛔ 禁止「YAML 写全了假装已 Expand」—— Go 才是执行真相；
2. ⛔ 禁止只写 expander 不注册进 `DefaultRegistry()` —— 未注册 = BIR `PAT-001`；
3. ⛔ 禁止 Go 接受未登记参数 —— 先登记 YAML 或进豁免清单（豁免即债务，须写明理由）。

⇒ 实现步骤清单与 DoD 见 [`docs/patterns/pattern-implementation.md`](docs/patterns/pattern-implementation.md)；写作纪律见 [`pattern-field-authoring.md`](docs/patterns/pattern-field-authoring.md)。

---

## §2 策略：四条内核决定「两条路都行时选哪条」

`AGENTS-02.md:21` 明确把四条内核限定为**打破僵持的锚**，而不是价值排序：

| 内核 | 判定用途 |
|---|---|
| **业务优先于技术** | 两条路都能实现时，选更贴业务语义、**技术泄漏更少**的那条 |
| **一份定义**（One Source of Truth） | 出现第二份定义 / 第二份真值时，**默认判错**，走收敛而非并存 |
| **双 IR 互不污染** | 任何「顺手把框架词法写进上游」的做法一律否 |
| **代码是产物，不是设计核心** | 优先改**数据 / 模板 / 词汇表**，而非改编译逻辑 |

⚠️ 与 owner 当轮裁决冲突时，**以 owner 为准**。

### §2.1 两条收敛策略

- **契约无消费者 ⇒ 补齐消费者，而不是删契约**（owner 政策，2026-10-14 起；参考兄弟仓 `sc-mini` 与主仓 `software-compiler`）。先分性质：**契约**（有独立语义承诺）⇒ 补消费者；**重复登记**（语义已被活闸门钉住）⇒ 删该条目。见 `AGENTS-02.md:99`（S3）。
- **迁移先补载体再删旧路**：v1→v2 切换拆为 A（翻默认）/ B（删 v1）/ C（改名）三个**单批**，⛔ 不得合成一批。见 `PROGRESS.md:471`（§86）。

### §2.2 双管线与切换

S3a 后 v1 的 TIR/lower/render/templates 冻结；S4 及以后新能力**只进入 v2**。v1 回归持续阻断，v2 已交付批次的失败同样阻断；未迁移能力**显式 pending**（`docs/planning/integrate-sc-mini/README.md:108`）。

---

## §3 原则：两层判定

### §3.1 第一层 — 不变量：判「能不能做」

违反任一条 ⇒ **直接否，不必请示**（`AGENTS-02.md:36`）：

| # | 不变量 | 落实点 |
|---|---|---|
| **V1** | 分层边界：BIR / Capability IR / Target IR / Renderer 互不越界读写 | `AGENTS-01.md:62` |
| **V2** | 框架词法（Eloquent / Laravel Validation / TDesign 控件名 / SQL 方言）只出现在 Renderer 与 `templates/` | 同上 |
| **V3** | Renderer 只读 Target IR，**绝不回读 Business IR** | 同上 |
| **V4** | 确定性：编译可复现，不引入随机性 / 时间依赖 | `AGENTS-01.md:226` |
| **V5** | 输出契约：staging + manifest + once | `ARCHITECTURE.md:129` |

⇒ 若某方案**必须**违反其中一条才能成立 ⇒ **这不是决策题，是设计题** ⇒ 走 C 级。

### §3.2 第二层 — 决策分级：判「谁来定」

把「逐条请示 owner」换成「按规则自决，例外才升级」（`AGENTS-02.md:64`）：

```mermaid
flowchart TD
    S[遇到岔路] --> Q1{违反 V1–V5 不变量?}
    Q1 -- 是 --> C1["C 级 · 升级<br/>这是设计题，附替代方案"]
    Q1 -- 否 --> Q2{可逆 ∧ 有闸门兜底?}
    Q2 -- 是 --> A["A 级 · 自决<br/>立即执行 + 标 [自决] + 一句理由"]
    Q2 -- 否 --> Q3{阻塞当前工作?}
    Q3 -- 否 --> B["B 级 · 攒批<br/>OPEN-QUESTIONS.md，继续推进别的工作"]
    Q3 -- 是 --> C2["C 级 · 升级<br/>七段简报 D1–D7，落文件"]
```

两个最易误用的判定（**原文见 `AGENTS-02.md:72` / `:78`**）：

- **「可逆」三条须同时成立**：① 有回滚点（未提交 / 隔离 worktree / 改动范围可枚举）；② **不改对外契约**（IR 形状、golden、`schemas/`、诊断码号位、`target.v2.yaml` 词汇表）；③ 不删不弱化任何已有检查或断言。
- **「有闸门兜底」不能靠猜**：须先读比较函数源码，确认「**它断言的属性 = 你推理的属性**」。
  🔴 放权范围**不得超出闸门覆盖面** —— 无门控的面，A 级授权**自动失效**，退回 B / C（`AGENTS-02.md:302`）。

### §3.3 十二条高频自决（S1–S12，全部来自真实裁决）

出处 `AGENTS-02.md:99`；引用时**带条款号**（如「按 §5.13」）。

| # | 情形 | 自决动作 |
|---|---|---|
| **S1** | 文档与实现冲突 | **以代码为准，改文档**（⛔ 不改实现去迁就文档） |
| **S2** | 注释里的理由已被证伪 | 改写为「已推翻 + 出处」，⛔ 不删除；不单独派批 |
| **S3** | 某条目**无消费者** | 契约 ⇒ **补消费者**；重复登记 ⇒ 删该条目 |
| **S4** | 诊断码选型 | **优先复用族级码**；⛔ 不开新号位；号段留空不动 |
| **S5** | golden 变红 | 先 **diff 逐条归因**，确认无遗漏后再落盘；⛔ 不直接 `regen` |
| **S6** | 测试变红 | 先问「**被测物错，还是测试错**」；测试数据写错就改测试 |
| **S7** | 索引 / 编号 drift | 修索引与状态行；消歧走脚注 |
| **S8** | 旧的「待办 / 待派发」条目 | **派发前逐项复验**，失效的当场划掉 |
| **S9** | 关键词式批量清理注释 | ⛔ 禁止。逐条确认「当前是否**仍为真**」 |
| **S10** | 想声称「已保护/已接通/已覆盖」 | 先**塞垃圾使闸门变红**；并给出**消费点 / 比较点的 `文件:行号`** |
| **S11** | 两个独立来源报出**不同**基线数 | 先怀疑**口径**，而非「谁错了」 |
| **S12** | 引用随时间移动的量 | 必须写明**测于哪个提交 + 口径 + 是否带 level**；⛔ 不裸引数字 |

### §3.4 工程原则

DRY · KISS · SOLID · YAGNI；单个类 / 函数 / 文件 **> 500 行须识别、分解、分离**；**精准修改**——只碰非改不可的地方，先读懂上下文再下手，⛔ 不外扩（`AGENTS-01.md:6`）。

---

## §4 技巧：四组可复用的操作纪律

每条都有实测出处；**§4 与 §5 几乎每条都付出过代价**。

### §4.1 验证纪律 — 如何证明「真的接上了」

| 技巧 | 要点 | 出处 |
|---|---|---|
| **塞垃圾** | 登记任何「已保护 / 已覆盖」前先注入垃圾，闸门必须变红 —— **只有能变红才算接活** | `PROGRESS.md:143` |
| **语义突变** | 承重证明必须用**改动后仍可编译**的突变；**构建失败路径不构成承重证明** | `PROGRESS.md:144` |
| **容器实跑** | 涉及框架 / 运行时行为的断言**必须容器实跑**（`--pull=never`），⛔ 不得标「推断」 | `PROGRESS.md:145` |
| **闭集承重** | 新增闭集取值**必须改变产物**；否则该值是死的，要么接通要么删掉 | `PROGRESS.md:146` |
| **负例先行** | 每个新诊断码先写触发它的测试，确认改前不触发、改后触发 | `PLAN-README.md:216` |
| **golden 归因** | 先生成新产物与旧 golden 逐行 diff，每条增删可归因后再落盘 | `PROGRESS.md:146` |
| **判别轴要数** | 「闸门绿了」≠「在管这件事」。要问「**这条语义的哪一轴被哪条闸门钉住**」—— 逐轴清点，不是数闸门数量 | `PROGRESS.md:147` |

### §4.2 追溯纪律 — 如何判「某能力到底有没有」

**同族三陷阱**：**同名 ≠ 同载体** · **加了字段 ≠ 接通** · **golden 存在 ≠ 被比较**（`PROGRESS.md:150-152`）。

⇒ 判「某能力有无实现」**⛔ 不得止于按名字检索**，必须追到 **生产 / 消费 / 门控** 三点，并给出**消费点 / 比较点的 `文件:行号`**（`PROGRESS.md:179`）。

⚠️ 检索域窄化会直接造成错判 —— 已有实测：把域收窄到 `internal/prespec/` + `internal/presentation/`，漏掉 `internal/projection/wire/` 与 `templates/`，导致错判「批次 3 全未实现」（`PROGRESS.md:179`）。

### §4.3 口径与证据强度

| 技巧 | 要点 | 出处 |
|---|---|---|
| **数字带口径** | 引用 conformance 数字必须写全 **取样扩展 + 单跑/聚合 + 是否带 level**（本项目有 4 种口径） | `PROGRESS.md:191` |
| **先怀疑口径** | 两个独立来源报出不同基线数 ⇒ 先怀疑**口径**，而非「谁错了」 | `PROGRESS.md:206` |
| **时间锚点** | 引用随时间移动的量须写明**测于哪个提交**；核对 `文件:行号` 用 `git show HEAD:<file>`，⛔ 不读工作区 | `DECISION-JOURNAL.md:29` |
| **结论 ≤ 证据** | 绝对量化词（都 / 必然 / 所有）是**自检信号**；静态阅读只支持「可能 / 倾向」 | `PROGRESS.md:217` |
| **「采到了 ≠ 采对了」** | off-by-one 的正则会给出**看似合理的错误答案**，且常恰好支持有利结论 ⇒ **必须归因后再落盘** | `PROGRESS.md:225` |
| **「没采到」≠「不存在」** | 否定性结论须**两种独立手段**复验并报命中总数；⛔ 被 `head` / `-m` 截断的输出**不得**作否定性结论依据 | `PROGRESS.md:159` |
| **以 committed 为准** | ⛔ 不以摘要、报告自述或 `/tmp` 脚本为证据 | `DECISION-JOURNAL.md:31` |

### §4.4 本机环境与协作（踩过坑的部分）

| 技巧 | 要点 | 出处 |
|---|---|---|
| **grep 假阴性** | 裸 `grep`/`sed`/`find` 是 **toybox shim**（BRE 不支持 `\|` `\d` `\>`，无 `-P`，**静默空 + exit 1**）⇒ 一律用 **Grep 工具**或 `/usr/bin/grep -E`。⚠️ `git grep` 也**不支持 `\b`** | `PROGRESS.md:156` |
| **陈旧二进制** | 仓库根 `./scc` 是**陈旧**的，直接跑得 **假红** ⇒ 一律走 `regress.sh build` 产物 | `PROGRESS.md:209` |
| **低成本回归** | 一律用 `scc-lowcost-regress` 的 `regress.sh`（`build`/`test`/`conformance <ext>`/`regen`/`all`），**只读一行摘要**，⛔ 不把全量 `go test` 日志贴回上下文 | `PROGRESS.md:133` |
| **全量测试不可省** | 机械改名 / 机械重命名批的验收**必须含全量 `go test ./...`**；只跑 `go build` + 定向测试曾漏进一个**自相矛盾的断言** | `PROGRESS.md:176` |
| **相反语义同字面量** | 机械替换无法区分「作为新名被要求」与「作为旧名被禁止」的**同一字面量**（测试的 required / forbidden 列表是典型） | `PROGRESS.md:177` |
| **并行度** | 同一 worktree 内并行 **≤ 3 个**代码 agent；超了会触发本机 shell 全端口 SIGTERM。「启动即死 / 137 / 空输出」先**换执行通道**，⛔ 不就地重试 | `PROGRESS.md:170` |
| **域划分** | 按「**改动会拖拽谁**」切，**不是**按「文件在哪」切（analytics 语料扩容**必然**拖拽 e2e 链 3 处） | `PROGRESS.md:180` |
| **唯一判据** | 唯一可信判据是**文件系统事实**：TaskList 状态 / 派发记录 / 提交信息都**不是**判据；**agent 终止后其未提交改动不自动入库，lead 必须代提** | `PROGRESS.md:181` |
| **prompt 自包含** | 团队随会话自动清理 ⇒ prompt 必须自包含，并内置**停止条件** | `PLAN-README.md:250` |
| **不采信自述** | lead 必须**独立复验** agent 自报（换一条它没用的口径） | `AGENTS-02.md:114` |
| **容器白名单** | `scc-acceptance-php:8.4`、`mysql:8.0`；⛔ 禁止 pull/build；`--pull=never`；长命令拆短 | `PROGRESS.md:162` |

---

## §5 提交与文档卫生

| 类 | 纪律 | 出处 |
|---|---|---|
| **提交** | ⛔ 禁止 `git add -A`；⛔ 禁止 `--amend`；用 `git commit -m "…" -- <精确路径>` **路径限定提交** | `PROGRESS.md:165` |
| | **提交信息 ≠ 内容**：以 commit message 作「已更新 X」的证据，必须同时 `git show --stat -- <path>` 核对 | `PROGRESS.md:167` |
| | 号位先查**映射表**不查码表；号段留空不动就是对的，⛔ 不为「号段连续」补空位 | `PROGRESS.md:168` |
| | `gofmt` 只跑自己改过的文件 | `PLAN-README.md:224` |
| **升级简报** | 七段 **D1–D7**（要你判什么 / 现在什么状态 / 各条路通向哪 / 你推荐哪条 / 你不判会怎样 / 什么现象算选错 / 回退需要什么）；⛔ **正文落文件，对话框只放索引** | `AGENTS-02.md:144`、`:129` |
| | 机械面由 `decisionfmt` 校验（`E-SECTION-MISSING` 等 10 个诊断码）；🔴 **工具放行 ≠ 简报合格** | `AGENTS-02.md:265`、`:284` |
| **进度权威** | `PROGRESS.md` 为进度权威；**章节号原样保留，只换承载文件**（⛔ 从不重编号，否则外部 `§NN` 引用全失效） | `PROGRESS.md:7` |
| **决策台账** | `DECISION-JOURNAL.md` 只记「当时有哪些选项 / 选了什么 / 后来怎样」，**不新增决策语义**；`00-decisions.md` 是已定决策（**执行时不得推翻**） | `DECISION-JOURNAL.md:8` |
| **文档不超前于代码** | 文档里写「已接线」的，代码必须已经接通 | `PLAN-README.md:225` |

---

## §6 权威落点索引（⛔ 不要把本总结当规范）

| 你想知道 | 读 |
|---|---|
| 有什么、边界在哪、怎么扩展 | [`AGENTS-01.md`](AGENTS-01.md) |
| **遇到岔路怎么判、哪些能自决** | [`AGENTS-02-decision-model.md`](AGENTS-02-decision-model.md) |
| 目标架构 / 双 IR 哲学 | [`ARCHITECTURE.md`](ARCHITECTURE.md) · [`PHILOSOPHY.md`](PHILOSOPHY.md) · [`MANIFESTO.md`](MANIFESTO.md) |
| 当前实现事实源 | [`MVP.md`](MVP.md) · [`docs/mvp/ir-mvp.md`](docs/mvp/ir-mvp.md) |
| **纪律速查 + 十五条判据** | `PROGRESS.md` §4（`:131`）/ §5（`:186`） |
| 任务执行纪律 / 术语 / 派发模板 | `PLAN-README.md` §4（`:211`）/ §5（`:233`）/ §6（`:250`） |
| Pattern 实现规范（10 步 + DoD） | [`docs/patterns/pattern-implementation.md`](docs/patterns/pattern-implementation.md) |
| Pattern 语义契约写作（七列纪律） | [`docs/patterns/pattern-field-authoring.md`](docs/patterns/pattern-field-authoring.md) |
| 历史裁决「当时有哪些选项 / 后来怎样」 | [`DECISION-JOURNAL.md`](docs/planning/integrate-sc-mini/DECISION-JOURNAL.md) |
| 已定决策（执行时不得推翻） | `docs/planning/integrate-sc-mini/00-decisions.md` |
| 扩展机制（Render / Pattern / Interaction） | [`docs/extension-mechanism.md`](docs/extension-mechanism.md) |
| 理论体系（BOSE / BCT / POEA / AAC） | [`theory/README.md`](theory/README.md) |

---

## §7 本文件的维护约定

1. **只做索引，不新增规范。** 任何新纪律必须先落进 `AGENTS-01` / `AGENTS-02` / `PROGRESS.md` §4·§5 的**正文**，本文件才登记一行。
2. **冲突以权威文档为准**（§0 已声明）；发现本文件与正文不一致 ⇒ 按 **S1**：以正文/代码为准，改本文件。
3. **行号随版本漂移。** 更新本文件行号时，必须同时更新 §0 的**版本锚点提交**，并按 `git show HEAD:<file>` 复核。
4. ⛔ **不得把本文件当作「已保护」的依据** —— 它没有闸门。
