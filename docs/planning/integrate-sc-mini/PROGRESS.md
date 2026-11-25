# 整合计划执行进度与交接（新会话从这里恢复）

> **Doc-status:** plan
> **As-of:** 2026-11-24
> **Authority:** yes（仅限当前断点、待裁项指针与 §4、§5 判据；历史轮次不在本文件）

> **2026-11-24 瘦身**：轮次横幅、任务表、§6 轮次索引与全部 `PROGRESS-ARCHIVE-*.md` 已移入 git 标签 `docs-archive-2026-11-24`，取法见 [../ARCHIVE.md](../ARCHIVE.md)。标签里的本文件是瘦身前的完整版本。§4、§5 原文与编号未动，因为 `AGENTS-02-decision-model.md` 与 `AGENTS-03-engineering-discipline.md` 按条款号引用它们。§4、§5 正文里的 `reports/…` 路径与 `§NN` 轮次号同样到标签里取。

---

## 0. 30 秒速览

| 项 | 状态 |
|---|---|
| **当前断点** | 收敛路线图 P1（realsee 盲测）：W0 已完成，W1 未开始。权重表已冻结（[../realsee-blind-audit/PLAN.md](../realsee-blind-audit/PLAN.md) §9；口径澄清见 §9.2）。六批需求清单已冻结，数字见 [../realsee-blind-audit/wb-closeout.W0.md](../realsee-blind-audit/wb-closeout.W0.md) |
| **下一步** | 开新会话做 W1（单会话手写 Business IR）。**盲测在另一个 worktree 做**：`/Users/edo/Projects/software-compiler-worktrees/realsee-blind`，分支 `blind/realsee`；入口与进度都在 [../realsee-blind-audit/HANDOFF.md](../realsee-blind-audit/HANDOFF.md)，盲测期间本文件不再记录盲测进度。分步计划见 [tasks/convergence-roadmap-2026-11-24.md](tasks/convergence-roadmap-2026-11-24.md) |
| **已交付** | 整合计划 22 个正式任务；T2 通用性整改（0 open、4 by-design）；能力审计波次 7 至 10；BM Editor Web UI 2.0 及其后续修复。明细在归档标签里 |
| **默认管线** | v2。`--pipeline v1` 会被拒绝，v1 已删除 |
| **冻结** | 见路线图 §2（owner 2026-11-24 已确认）。盲测期间禁止修改 `internal/**`、`patterns/registry/**`、`templates/**`、`spec/**`、`docs/rfcs/**`；被测编译器钉在提交 `959afba` |

⚠️ 仓库根的 `./scc` 是陈旧二进制，回归一律经 `regress.sh build` 的产物（§5.2）。
⚠️ 本 worktree 可能有别的会话的未提交改动。提交用路径限定，不用 `git add -A`。

---

## 1. 新会话恢复指令

1. 读本文件 §0 与 §3。
2. 读简报与路线图（§0 的两个链接）。
3. 用 `git log --oneline -15` 与 `git status --short` 确认在途改动。
4. 派发前按 §4、§5 的判据写 prompt；需要历史论证时按 [../ARCHIVE.md](../ARCHIVE.md) 到标签里取，不要凭记忆。

---

## 2. 全局状态

没有在途代码批。唯一打开的工作线是收敛路线图。

---

## 3. 待裁决

| 项 | 落点 |
|---|---|
| W0 已完成（2026-11-24）：分母 1,300 点、权重 2,055；blocked 50 点；跨批重复 49 点。10% 独立复判分歧率 20.0%，门槛是「大于 20% 作废」，余量为零；分歧集中在 `permission` 类。第一判有 6 条被判与代码不符，更正须 owner 批准后走 `data/amendments.md` | `../realsee-blind-audit/wb-closeout.W0.md` |
| W1 的入口：被测 `scc` 已从 `959afba` 的干净 worktree 构建，路径 `/Users/edo/Projects/software-compiler-worktrees/realsee-blind-scc-959afba/scc-pinned`（不要用本 worktree 构建的二进制）。W1 必须由一个新会话单独统笔，输入是 `data/requirements.merged.jsonl` 里 `status=ok` 且 `dup_of` 为空的行，输出写 `examples/realsee-blind/` 与 `data/verdict.csv` | `../realsee-blind-audit/PLAN.md` §5、§9 |
| 派发通道：MCP 通道需要先登录；CLI 通道可用，模型 ID 须小写 `deepseek-v4.1-flash`，权限参数 `-y --permission-mode bypassPermissions`（owner 2026-11-24 选定） | `../realsee-blind-audit/wb-prompt-extract.txt` |
| 本 worktree 有别的会话在 `cmd/bm-editor/`、`templates/vue-bm-editor/`、`docs/rfcs/RFC-0007` 的未提交改动，后两处在盲测红线内，且编辑器新功能已冻结。去留由 owner 定 | `git status --short` |
| 归档前抽出的 14 条遗留未闭合项（含原 #23 `decimal` 跨层 CEL 类型、原 #29 gin skeleton 单测执行路径） | [tasks/convergence-roadmap-2026-11-24.md](tasks/convergence-roadmap-2026-11-24.md) §7 |

---

## 4. 纪律速查（写进每个派发 prompt）

**低成本回归（强制）**：一律用
`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`
（`build` / `test [pkgs]` / `conformance <ext>` / `regen <kind>` / `all`），日志落 `/tmp/scc-regress/*.log`，
**只读一行摘要，禁止把 `go test ./...` 全量日志贴回上下文**。
⚠️ `regress.sh` 的 `REPO_ROOT` 从**脚本位置**向上找 `go.mod` ⇒ 在隔离 worktree 跑之前先把它 `cp` 到仓库根，用完删除。
⚠️ `conformance` **不带参数一个扩展都不跑**；裸 `--extension` 一次只吃一个；脚本内硬编码 `--level all`（不是单跑基线）。
⚠️ 仓库根 `./scc` 是**陈旧二进制** ⇒ 一切回归必须经 `regress.sh build` 的产物。

**验证硬规则**

- 登记任何「已保护 / 已覆盖」之前先**塞垃圾**，闸门必须变红。
- 承重证明必须用**语义突变**（改动后仍可编译）；**构建失败路径不构成承重证明**。
- 涉及框架 / 运行时行为的断言**必须容器实跑**，不得标「推断」。
- 新增闭集取值必须改变产物；负例先行；golden **先 diff 逐条归因再落盘**。
- **「闸门绿了」≠ 在管这件事**：给结论前读比较函数源码，确认「它断言的属性 = 我推理的属性」；
  **判别轴要数，不是闸门数要数**。
- **结论强度不得超过证据强度**：绝对量化词（都 / 必然 / 所有）是自检信号；静态阅读只支持「可能 / 倾向」。
- **「同名 ≠ 同载体」**：判某能力「在 X 侧有无载体」时，必须**追到消费点**（产物 / 模板 / golden），⛔ 不凭同名字段或注释下结论。
- **「加了字段」≠「接通」**：断言某契约「已接线」必须给出**消费点的 `文件:行号`**。
  **golden 存在 ≠ 被比较**：判一个 golden 是否在门控内，必须找到**比较点的 `文件:行号`**。

**本机陷阱**

- 裸 `grep`/`sed`/`find` 是 **toybox shim**（`grep --version` 自报 `toybox 0.8.13`）：BRE 不支持 `\|`/`\d`/`\>`，无 `-P`，
  **静默返回空 + exit 1（假阴性）**。一律用 **Grep 工具** 或 `/usr/bin/grep -E`。
  ⚠️ `git grep` **不支持 `\b`**（同样静默 0 命中）。
- **「没采到」≠「不存在」**：否定性结论必须**两种独立手段**复验并**报命中总数**；
  ⛔ 凡以 `head`/`-m` 截断的检索，其输出**不得**作为否定性结论依据。
- macOS `sed -i` 间歇失败 → 用 Edit 工具。
- 容器镜像白名单：`scc-acceptance-php:8.4`、`mysql:8.0`；**禁止 pull/build**；`--pull=never`；`--no-dev`；
  长命令拆短（可能 SIGTERM 137）。

**提交**：⛔ 禁止 `git add -A`；⛔ 禁止 `--amend`；`gofmt` 只跑自己改过的文件；
消息前缀 `feat(<主题>):` / `docs(<主题>):`；**用 `git commit -m "…" -- <精确路径>` 路径限定提交**。
⚠️ **提交信息 ≠ 内容**：以 commit message 作「已更新 X」的证据，必须同时 `git show --stat -- <path>` 核对。
⚠️ **号位先查映射表不查码表**；号段留空不动就是对的，⛔ 不为「号段连续」补空位。

**并行度（实测得出，非拍脑袋）**：同一 worktree 内并行**不超过 3 个**代码 agent；
**过多 agent 并行跑 docker/conformance 会触发本机 shell 全端口 SIGTERM**。
「启动即死 / 137 / 空输出」先**换执行通道**（后台 / 分片）区分环境与代码，⛔ 不就地重试。

**批量改名 / 机械重命名（本条付出过代价，§86.8.2）**

- 验收**必须含全量 `go test ./...`**。C1 改名只跑 `go build` + 两个定向测试 ⇒ 把一个**自相矛盾的断言**漏进主线（`compile_test.go:62` required 与 `:67` forbidden 同含一个名字）。
- 机械字符串替换**无法区分**「作为新名被要求」与「作为旧名被禁止」的**同一字面量** ⇒ 改名前须专门枚举「同一字面量承担相反语义」的站点（测试的 required / forbidden 列表是典型形态）。

**判「某能力有无实现」**：⛔ 不得止于**按名字检索** —— 须追到**生产 / 消费 / 门控**三点（§86.8.4：检索域窄化到 `internal/prespec/` + `internal/presentation/`，漏掉 `internal/projection/wire/` 与 `templates/`，导致错判「批次 3 全未实现」）。同族既有教训：**同名 ≠ 同载体 · 加了字段 ≠ 接通 · golden 存在 ≠ 被比较**。
⚠️ **域划分要按「改动会拖拽谁」切，不是按「文件在哪」切**（实测：analytics 语料扩容**必然**拖拽 e2e 链的 3 处）。
⚠️ **唯一可信判据是文件系统事实**：TaskList 状态、派发记录、提交信息都不是判据；
**agent 终止后其未提交改动不自动入库，lead 必须代提**。

---

## 5. 本轮（R16–R19）纪律速查 —— 十五条判据（**每条都付出过代价，不许丢**）

> 这 15 条是 R16–R19 的**判据与教训**。它们比任何单批的技术细节都值钱：
> 忘了就会按原样重犯。以下每条都带**具体证据（文件:行号 / 数字）**。

### 5.1 ⛔ 引用 conformance 数字必须写全口径

本项目至今**有 4 种 conformance 口径**。引用任何数字**必须同时写「取样扩展 + 单跑/聚合 + 是否带 level」**：

| 口径 | 命令 | 权威值 |
|---|---|---|
| **单跑** | `scc conformance --extension presentation.x6` | **T0 77**（0 skipped） |
| **聚合（裸，不带 `--extension`）** | `scc conformance` | **T0 50**（0 skipped / exit 0） |
| 聚合 + level | `scc conformance --level all` | **T0 50** |
| **重复 `--extension` 六扩展聚合** | 六次 `--extension` | **T0 194 / T1 3 / T2 13** |

⚠️ **四组数都对，只是口径不同**。两次 agent 各测一个数（`194/3/13` 与 `50`），
差异根源是**一个跑重复 `--extension` 六扩展、另一个跑裸 `scc conformance`**。
⚠️ lead 派发时把口径**给反了**（把「单跑」写成 50、把「聚合」写成 77），
**两个 agent 各自独立测出「lead 给反了」** ⇒ 这是一次可复用的自我纠错信号：
**当两个独立来源报出不同的基线数时，先怀疑「口径」而不是「谁错了」。**
（出处：`reports/R16-decision-dossier.md`、`reports/R16-page-columns-from-ps.md`）

### 5.2 ⛔ 仓库根的 `./scc` 是陈旧二进制 —— 直接跑会得到**假红**

⚠️⚠️ 仓库根目录的 `./scc` 二进制是**陈旧的**（`2026-10-11 08:58`，**早于 R14/R15/R16**）
⇒ 直接跑它会得到 **`CONF-001 golden mismatch` 假红**。
⇒ **必须用 `regress.sh build` 产出的 `/tmp/scc-regress/<repo>-<uid>/scc`**，
⛔ **不要跑仓库根的 `./scc`**。
⇒ 这是「**拿旧证据当现状**」的又一例（出处：`reports/R16-page-columns-from-ps.md`）。

### 5.3 ⛔ 结论强度不得超过证据强度

lead 曾写「缺省取 `create` 或 `edit` **都必然**对其中一页是错的」⇒ **实测不成立**。
⚠️ **绝对量化词（「都必然」「一定」「全部」）是自检信号** —— 若只有静态阅读支撑，就必须删掉该词。
⚠️ **反面价值同样要记**：agent 报「**我复现不出 50 这个数**（未找到能得出 50 的口径）」
**不是拆台，是有效证伪** —— 与 lead 那句是同一类错误（用比证据更强的措辞陈述结论）。
⇒ **agent 敢直接推翻 lead 的措辞、并给出反证数据，这是要保住的行为。**

### 5.4 ⛔「采到了 ≠ 采对了」——已两次踩坑

| # | 坑 | 修正 |
|---|---|---|
| 1 | 扫描 `data.projection*.yaml` 判断哪些实体 `GetKeys ≠ ListKeys` 时，**正则截断了每个键集末项**，误报 7 个文件 | 修正后才是 **0**。⚠️ 一个 off-by-one 的正则会给出**看似合理的错误答案**，而这个错误恰好支持「有 7 个文件受影响」的**有利结论** ⇒ **必须归因后再落盘** |
| 2 | 用 `find -name presentation.yaml` 扫描 PS 规格时，**漏了单行流式写法的 `wrong-bir-field.yaml`** | 用 `grep -rEn 'id:.*kind:\s*form'` **独立复现该漏报**并修正。⚠️ **同一个陷阱第二次出现** |

⇒ **采集脚本必须能被第二种手段独立复现**，否则「采到了」只是「脚本跑过了」。

### 5.5 ⛔「观察到一个消费者丢弃输入」≠「该输入非法」

lead 曾断言「一个 `(entity,kind,mode)` 最多一个 view」是**必须实现的唯一性约束**，
并写进 prompt ⇒ **agent 实测该约束会禁用一条已被 golden 钉住的正确行为，已回退**。

失败证据：`CONF-001 ...pres_proj_001: expected PRES-PROJ-001, got PRES-001`
⇒ 追到 `manifest.yaml:325-350` 的 `data_projection.p3_l2_read_keys_and_view_modes`，
其注释逐字写着 *"The second view exists to make the answer a **union** rather than a copy"*。

| 消费者 | 对「同 key 两个视图」的行为 | 合法性 |
|---|---|---|
| `findView`（页面投影 `spec.go:486`，唯一调用点 `spec.go:408`） | **取第一个** ⇒ 第二个**静默不可达** | 🔴 **确实静默** ⇒ **已知缺口，未修** |
| `DeriveV2FromPS`（L2 聚合 `psdriven.go:116/203`） | **取并集** ⇒ 两个都贡献 | ✅ **合法输入，被 golden 钉住** |

⇒ **落定表述（勿再简化为「唯一性约束」）**：两者语义不同，**不可用同一条唯一性约束概括**。
⇒ **方法论：设计任何「唯一性/合法性」约束前，必须先穷举消费者集合。**

### 5.6 ⛔ 断言「某契约已不成立」必须覆盖**所有路径**

lead 在 prompt 里写 `projection.go:58-60` 的注释「**现已不成立**」⇒ **agent 指出这过强**：
`internal/projection/entities.go:265-276` 的 `AggregateViews` **至今仍是**「one set, two names」，
且**是复制不是别名**（`ep.GetKeys = append([]string(nil), keys...)`）。

⇒ **精确结论**：`1c16e03` 修掉的是**下游 Lower 侧**的别名（`fields.go:147-154`），
**不是这个不变量**；原注释对「基线聚合路径」仍成立，只对「PS 驱动路径」不成立
⇒ **问题是它把基线性质当成了全局性质**。
⚠️ **这是 5.5 的镜像**：那次**漏了一个消费者**，这次**漏了一个路径**。

### 5.7 ⛔ lead 的错误断言会活成注释残骸 —— 而**活误导比过时代码注释更坏**

`schemas/presentation.spec.schema.yaml:179-183` 曾逐字写着：
*"The one (entity, kind, mode) is the view's **complete lookup key** — **the finder matches on all three** …
and the loser would be read and then **discarded silently**. **Rejecting the pair makes the collision loud.**"*

两处硬错误（lead 逐条核实）：
① 「the finder **matches on all three**」⇒ 🔴 **假**，`findView(spec *Spec, entity, kind string)` **只有两个参数，根本不读 `mode`**；
② 「Rejecting the pair makes the collision loud」⇒ 🔴 **已被实测证伪**（union 用例要求并集）。

⚠️ **来源是 lead 自己的指令**：`git log -S "complete lookup key" -- schemas/` ⇒ 该注释由 **`51f3312`** 引入，
而 **`51f3312` 正是照 lead 的错误断言执行的** ⇒ **写错 → 写进 prompt → agent 忠实实现 →
断言被证伪后代码回退了，但注释留在 schema 里**（它在 `schemas/`，lead 只禁改了 `spec.go`）。

⇒ **为什么是「活误导」**：它位于**可执行的 spec 文件**里，**读起来像已实施的设计**，
下一个人照它实施就会**重新引入被证伪的约束**。
⚠️ ⇒ **lead 的错误断言一旦进了代码注释，就会比代码活得久。**

### 5.8 ⛔ 活误导的正确修法是「**记录而非删除**」

`schemas/presentation.spec.schema.yaml:178+` 现在的写法（`e517f7c`，§51.1）：
⚠️ 原文改写为「⚠️ This comment **once asserted** … **Both halves were checked against the tree and are false.**
They are **recorded rather than deleted**, because it is that reasoning which makes this requirement
read as a uniqueness constraint — and it is not one」。

⇒ **不是删掉错误推理**（删了下一个人会重新发明它），
而是**保留它 + 标注已证伪 + 说明它为什么会误导**。
（已核实：三处误导短语**仅出现在这段「已证伪」记录里**，不再作为断言存在。）

### 5.9 ⛔ 派发前必须逐项复验「待派发表」

「待派发表」**本身会腐化**。本项目已因此派出幽灵任务：
**首轮拦下 2 项**（`PAT-WARN-004/005`+`KERN-026` 早已处置；i18n 悬空链接改法已被 RFC 指定），
**本轮又划掉 3 项**（见 §2.1）。
⇒ **开新批次前逐项复验，否则会派出重复劳动。**

### 5.10 ⛔ 防无效循环三件套（针对「agent 完成 ≠ agent 会停」）

每份派发 prompt 必须内置：
① **停止条件**（同一命令连续失败 3 次即停；需解冻禁改文件之外的大改即停；遇语义决策即停）；
② **明确告知 SIGTERM（exit 137）是本机环境问题、不是实现失败**，
并给出三条判据（① 进程是否存在 ② 日志/文件 mtime 与 size 是否变化 ③ 用非 shell 工具核实），
⛔ 明令「**不要反复重试 shell**」；
③ **lead 兜底**：代为提交报告 + 清理 worktree。

✅ **已验证生效**：R16 收尾阶段 shell 持续 SIGTERM，agent 按判据核实后判为环境问题，
改用 Read/Grep 完成取证且**未反复重试 shell** ⇒ lead 代提交 + 清理 worktree。
（历史先例：`sr-fix` 报告写完后仍重试 `targets.x6` 三次、日志全 0 字节 ⇒ 判定为循环而非工作。）

### 5.11 ⛔「代码违反了自己注释里声明的契约」是**可判定的客观依据**

`internal/lower/fields.go` 的 `readShape` 曾把 `GetKeys` **别名到 `ListKeys`**。
其函数头注释原文自称：*"… the lowering owns what each key physically is (column, type, computed
expression) and **never decides membership**."*
⇒ 旧代码 `GetKeys: append(nil, joined...)`（`joined` 来自 `dp.ListKeys`）
**正是「lowering 自己决定 membership」—— 代码违反了它自己声明的规则**。
⇒ **改法**：各自 join `dp.GetKeys` / `dp.ListKeys`（同一份 `byName` 物理索引），**不互相派生**。

⚠️ **这条判据值得推广**：它**不依赖 lead 猜作者意图**，比「我觉得应该这样」强得多。

### 5.12 ⛔ `psDiags` vs `pdiags`：**同名不同物**

`internal/compile/compile.go` 的 `LoadFromDir` 只有两个调用点：`:309`（`runV2`，原先丢弃 `_`）
与 `:607`（v1，捕获 `pdiags`）。
⚠️ **`:315` 起的 `pdiags` 已被另一个变量名占用** —— 它是 **`DeriveV2FromPS` 的 projection 派生返回**，
**不是 PS 校验诊断**。
⇒ R18 实现用 **`psDiags`**（`:312`），**未复用/覆盖** `:315` 的 `pdiags`。
⚠️ 派发时若不提前说，agent 很可能在改 `:309` 时踩到重定义或误用。

### 5.13 ⛔ 排查受影响夹具**不能只扫 `testdata/`**

R18 接上 v2 门控后，受影响夹具共 **2 处**：
① `internal/lower/testdata/ps-narrow-list-columns/input/presentation.yaml` 的 `order.form.default`
（夹具**自身注释**即写「the **edit** form grants `channel`」⇒ 取 `edit` 才保住区分力）；
② 🔴 **`internal/conformance/presentation_x6_ps_independence_test.go` 的内联 PS** 的 `customer.form.default`
⇒ **第 2 处不在 `testdata/` 目录** ⇒ **只按 `testdata/` 排查会漏掉它**。
⇒ **内联 PS（测试文件里内嵌的 PS 规格）是第二处来源，扫描时必须一并覆盖。**

### 5.14 ⛔ 不要用**关键词匹配**批量清理注释

`internal/conformance/runner.go:956-963` 与 `:775` **都含 "consumes no PS"**：
- `:956-963` 写「runV2 consumes no `presentation.yaml` at all」⇒ 接上门控后**字面不准确** ⇒ **已修**；
- `:775` 说的是 **v2 的 L1 `views:` 段为空**（由 `compile.go:289-291` 支持）⇒ **该断言仍为真** ⇒ **有意未改**。

⇒ **按关键词批量替换会把仍为真的表述一起改错。**
⇒ **本批判据不是「删掉过期注释」，而是「让每条注释与当前代码一致」**：
仍成立的设计**保留**；已推翻的断言**改写为「已推翻 + 出处」**。
⛔ **不得借机改行为**（只改注释与文档）。

### 5.15 ✅「无 `presentation.yaml` 不算错」——v2 门控的两侧边界之一

R18 接上 PS 校验诊断后，**两个边界都验了**（这是「门控不是空转」的另一半）：

| 输入 | 默认管线 `scc compile`（无 flag） |
|---|---|
| 无 `mode` 的 form 视图 | 🔴 R18 之前 **exit 0 静默接受** → ✅ R18 之后 **exit 1** `PRES-001 …form view requires mode (create\|edit)` |
| **整个 `presentation.yaml` 不存在** | ✅ **仍 exit 0** ⇒ **「无 PS 不算错」未被破坏** |

⚠️ 同批三态齐全（塞垃圾端到端）：合法 PS → exit 0；删 `mode` → exit 1 + PRES-001 且不发布输出目录；删整个 PS → exit 0。
⚠️ ⇒ **裁决① 现在在默认管线上真实生效**（这是 R16–R19 最重要的结果）。
⚠️ 另：`main.go:33` 默认 `PipelineV2`，但 `main.go:244` 的帮助文本写
`--pipeline Compiler pipeline: v1 (default, full compile + render) or v2` ⇒ **help 说 v1 是默认，代码是 v2**。
