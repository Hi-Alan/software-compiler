# 项目长期记忆 — software-compiler（sc-mini 整合分支）

> 跨任务有效的约定。一次性发现写入 `YYYY-MM-DD.md`（>30 天后归并入本文件）。

## 1. 最高架构原则：编译器不认识业务，也不认识 target

**决策前必问**：换个 target 会变吗（→ target 词汇表）？换个业务类型会变吗（→ BIR/Pattern）？
它是**机制**还是**约定**（约定→target，机制→编译器）？

三条代码事实支撑「target 自决」天然可行：`ExpandPass(doc, reg)` 不接收 target（`internal/pass/expand.go:14`）；
`EndpointCap` 自称 portable access surface（`internal/capir/types.go:653`）；
渲染期逐字搬运 CapIR（`internal/render/pipeline/crud_backend.go:98`）。

**已知违反点**：Laravel `/api/` 前缀写死在 Pattern Expand（`internal/pattern/crud.go:44`）；
斜杠形态在 Pattern 内四处硬编码（`crud.go:37/48/56`、`search.go:135-149`）；
Laravel 文件路径写死在 Go（`internal/render/pipeline/crud_backend.go`）；
PHP 字面量在 Go 拼装（`crud_backend_vm.go:176-191`）。
1/2 的根因：`resourcePath()` 只返回 `pluralize(toSnake(name))`（无斜杠）——
**不是疏忽，是业务层拿不到 target 信息的必然结果** ⇒ 修法必须是「把决定移交」。

## 2. 移植 plain 能力到 cap 前，先 diff 骨架与 overlay 清单

cap 的骨架/模板**按需长出**：凡 plain 有而 cap 没有的能力，第一次真正需要时才以
「Class not found / 产物致命错误」暴露。已实测三例：`ValidationException` import（`8c49c72`）、
`users.tenant_id` 的**写值**装配（`58c274d`）、`CelEvaluator::evaluateBool`（cap 闸门批）。
⇒ **先 diff 两边 `skeleton/` + `overlays/` 清单 + `registry.yaml` + `target.v2.yaml` 的 `paths`，一次补齐**。

**同源教训**：cap 上 RB-02 曾「通过」，那是 update 不调闸门、落到 `authorizeRecord` 绕路所得。
⇒ **看到「某轨通过了另一轨失败的场景」，先问「靠同一条路还是绕路了」。**
且 cap 曾因唯一的 conformance 条目跑无分区 `crm` 样例，而在带分区应用上 100% 不可用而**所有闸门无感**。

## 3. 验收纪律（本项目最高频返工来源）

1. **以 committed 内容为准**：摘要里的「已证伪/全绿/塞垃圾转红」一律当待证声明。
   凡写进报告当依据的证据，**必须是仓库里的文件**，不是 `/tmp` 脚本
   （并发重载时 agent 改用 `/tmp` 副本验证——做法本身正确，但探针未回迁入库 ⇒ 等于没有回归保护）。
2. **断言里提到某对象先确认它存在**。lead 的断言被 agent 实测推翻 3 次：拿 4 样本成立的公式当普适规律；
   把不可复现的失败当真缺陷；**检查 id 写错**导致建议的修法（加 `^3`）实测 ETARGET 把绿灯改红。
   推广：给修法前先问「会不会把现在能跑的东西弄坏」；不可复现的失败记为环境问题，不派修复批。
3. **测试红先问「被测物的错还是测试的错」**：换一组等价合法输入还红才指向被测物。
   已撞出三处**测试数据写错**产生的红（撞 `PAT-RPT-007/026/011`），**假阴性比漏检更危险**。
4. **登记「已保护」前先塞垃圾**。已实测某 golden 从未被比较，加垃圾后 conformance 仍 exit=0，
   而 spec 还把它列为证据。**只有能变红的东西才算接活**；绿而空的闸门比不交付更坏
   （`analytics.x6` 曾注册后跑 0 项却显绿，agent 主动撤销了注册）。
5. **缺口有第三态**：永久红（闸门永久红）/ 静默跳过（缺口被藏）/ **`recordSkip` 带 Reason**
   （缺口可见 + 闸门绿 + S3d 判据可裁决）。`targetlayer.go:32-41` 原文：skip「既不是通过也不是失败」。
   且 skip 会**自动闭合**：缺陷修好后 skip 消失、断言转绿。
6. **断言与修复批耦合时写两态**：`if skip 被记录 { 校验字段 } else { 校验真跑过 }`。
   否则缺陷一修好就恒红，而红的原因是「被修好了」——比恒真更难查。
7. **语义变更后回头审计同批写的测试**：`if err == nil { return }` 使其恒真，注释语义也反了。
8. **校验函数问「声明了什么」而非「解析出什么意图」**：`RequireInherit()` 遇 link 返回 false，
   把唯一该报错的 case 自己抹掉了。拆成「推断」与「核对声明」两个函数，**校验路径不得复用推断路径**。
9. **凡写「N/M 通过」必须同时给出未执行数**：runner fail-fast 会让「未跑」伪装成「跑过」，
   **方向上总是高估等价程度**。

## 4. 工作区卫生与提交

- **临时/半成品文件是挡整包编译的暗雷**。提交前逐条审 `git status --short`；
  **工作区与 HEAD 的差异，若不在自己改动清单里，就是不该存在的**。
  agent 报「这不是我的文件」时先核实（多实例下会把自身残留误判为他人所有）。
- **fail-open 的两个面**：授权（`compile.Check` 不填 `InputContract` ⇒ sensitive 读成零值 `false`）、
  临时产物入库（`zz_probe*.go` 未删净）。**共同敌人是「静默」**——
  一个不报错的错误更贵，它不需要维护者同意就能造成损害。
- **号位：先查映射表，不要查码表**。映射表**有**这行而码表没有 = drift ⇒ 必须处置；
  号码段留空（如 `PRES-067`）= 不动就是对的。⛔ 不要为「号段连续好看」补留空号位。
- **提交三条**：⛔ 不用 `git add -A`；⛔ 不用 `--amend`；
  ⚠️ **普通 `git commit`（不带 pathspec）提交整个索引**——已实际发生一次：lead 只提交自己的文件，
  却连并行 agent 预暂存的 `git mv` 一起带走，导致该 agent 归因到错误对象。
  ⇒ 提交前**必看 `git status --short` 暂存列**，或直接 `git commit -m "…" -- <paths>`（`--` 在 `-m` 之后）。
- `internal/pattern/` 整个目录**本就 gofmt 不干净**；只对自己改过的文件跑 gofmt，
  且先确认改前是否已不干净。
- **派发前逐项复验「待派发」表本身**（判据三第 1 条在**派发侧**的体现）：
  该表会腐化，实测一次拦下 **2/7 项**——`PAT-WARN-004/005`+`KERN-026` 早已由 code-drift 批
  判「暂不迁移」且未注册任何码；i18n §3.2 悬空链接的**改法已由 RFC 指定**（只差一行执行），
  单开批次纯浪费。⛔ **不要照表派发**。
  ⚠️ 复现路径：Grep 工具 + `/usr/bin/grep -rn` 双手段确认「码表里根本没有这个码」，
  再 `git log --grep` 找处置批次。

## 5. 本机工具陷阱（会静默给出错误结果）

| 陷阱 | 表现 | 规避 |
|---|---|---|
| **无 `rg` 二进制** | 命令不存在 | 用 Grep 工具；**跨 agent 派发不得假设 `rg` 可用** |
| **BSD grep 的 `\|`** | `grep -c 'a\|b'` **错误返回 0** | 用 `grep -E`；**凡 `\|` 出现在 grep 参数里即视为缺陷**（已两次直接给 owner 上错误结论） |
| BSD grep 的 `\b` | 错误返回 0 | 换手段；**假阴性会直接颠倒结论** |
| Grep 工具大小写敏感 | `units:` 匹配不到 `Units` | 查「是否存在」用 `-i` + 多形态 |
| `grep -rlc` | 输出 `file:count` | 要文件名 `-rl`，要计数 `-rc` |
| `sed -i` | macOS 需空扩展参数，且间歇失败 | 小文件直接用 Edit 工具 |
| **管道掩盖退出码** | `go build \| head && echo OK` 在失败时也打印 OK；`grep` 无匹配返 1 会**静默中断 `&&` 链** | 用 `if cmd; then … else … fi` 或 `set -o pipefail` |
| Docker 长命令 | 沙箱下可能 SIGTERM（137） | 拆短；不可用时如实报告，**不据此宣称完成** |

**根本判据：「没采到」≠「不存在」。** 任何将导致 owner 决策的否定性结论，
上报前**必须经两种独立检索手段复验**（`grep -E` + Grep 工具 `-i`，或检索 + `git log --grep`）。

## 6. 涉及框架/运行时行为的断言：必须跑一次，读代码不够

框架的规范化、前缀、参数处理、路由注册是运行时约定。四次凭静态阅读导致的错判：
F3 确定性缺陷（凭采样，只测了一个 target）/ PHP `round()` 银行家舍入（凭印象）/ 整数化「未生效」
（未先查门控条件）/ F2 重复路由（读模板代替运行；`/api/` 实际来自 `bootstrap/app.php`）。
⇒ 派发 prompt 必须写明：环境允许（Docker + 镜像就绪）时**不许把框架行为标为「推断」**。

## 7. 并行与环境

- **并行上限 3 个代码 agent**（实测）：过多并行跑 docker/conformance 会触发本机 shell 全端口 SIGTERM
  （曾连续 5 小时，`git log`/`sleep`/`echo` 全部 137，与命令长度无关）。
  ⇒ **这不是 agent 空转或任务失败**。判据三条：① 进程是否存在 ② 日志 mtime/size 是否变化
  ③ **用非 shell 工具核实**（Glob/Read/Grep 不经 shell）。**不要反复重试 shell。**
  ⇒ agent prompt 必须写明这一条，否则它们会硬跑并把「环境失败」误报成「实现失败」。
- **agent 完成 ≠ agent 会停**：停止条件「写了」不等于「会执行」。lead **必须主动审查**
  （报告 mtime + 重试日志字节数，0 字节 = 命令启动即死 + 仓库文件改动时间，三者都停即判循环）。
  **agent 终止后其未提交改动不会自动入库**，lead 必须审 `git status` → 核实 → 代提交。
- **团队随会话自动清理**（系统既定行为）⇒ prompt **自包含性是硬要求**，须把可复用知识写进 prompt。
- **容器镜像锁定（owner 裁决）**：只用 `scc-acceptance-php:8.4`、`mysql:8.0`；
  **禁止 pull/build**；`--pull=never`；composer `--no-dev`（例外：v1 baseline 需 dev）。
  composer 对 GitHub dist 反复超时（curl 28）是既有现象，仍失败按真实失败呈现。
- **并行 agent 报「分工冲突」时，第一反应是核对派发名单**——**lead 有权威信息，agent 没有**。
- **不要反复唤醒同一个 agent**（已致多实例各写一份、把自身残留误判为他人文件）。

## 8. conformance 数字有两种口径，混用会造出假回归

| 跑法 | 式子 |
|---|---|
| **单跑** `--extension <单个>`（不带 `--level`） | manifest 分派数 + runner 侧硬编码 + 25 |
| **聚合** 重复 `--extension` | Σ(各扩展分派数 + runner 侧硬编码) + 25 |

实测：单跑 reporting/service/wire/presentation = 79/67/51/77（和 274）；
四扩展聚合 = 124；六扩展聚合 = 179（T1 3 / T2 13）。
⇒ **引用数字必须写明是单跑还是聚合。** 本轮双方各踩一边，都一度怀疑对方造成回归。
⚠️ 裸 `scc conformance` 的 `--extension` **一次只吃一个值**；`regress.sh conformance a b c` 是脚本内部逐个重复。
⚠️ `regress.sh conformance` **不带参数时一个扩展都不跑**，只打印 T0 —— 看起来全绿其实是空的。
⚠️ 不要用 `--level 2`：会触发前端 typecheck，本项目已登记 4 次 npm/tdesign 间歇故障。

## 9. 术语与既有裁决

- **「v1 等价要求」**权威定义在 `docs/planning/integrate-sc-mini/00-decisions.md:200`
  （生命周期 transition 路由 · 状态直改拒绝 · 分页 envelope · CEL · 关系 · 权限 · decimal/money/quantity/address 存储与响应契约）。
  ⚠️ **清单说的是「必须具备」，不等于「已有实现」**——至少 4 项是声明了但零消费
  （`field-security` 授权语义、`lifecycle` terminal/field_rules、`write_only`/`sensitive`）。
- **owner 裁决可能引入已 accepted 规范未定义的语义**：`quantity` 单位换算比例在现行规范中不存在
  （`unit` 是标签常量不是量纲）⇒ **不能顺手在实现里补**，必须先立 RFC，否则规范与实现分叉（ADR-0001 §14bis Q15）。
- RFC-0020 **已 accepted**：Q1 **catalog 默认不收紧**（推翻任务书原文）；Q2 BIR 维持 0.2 后统一升版；
  Q3 runtime 六码独立成族；Q4 ACT-001/002 重定义为合并冲突码；Q5 SCP 改判 PAT-SRCH；
  Q6 CAP-005/006 修订到 effects 面、008/009/010 转 reserved。
- RFC-0017（单位换算）三批已完成。**舍入必须按 target 声明**（MySQL `CAST(2.5)` 与 PHP `(int)2.5` 分歧），
  CelEvaluator 不做静态舍入。
- WIRE-007 保留现号位不换；AGENTS.md 不还原（`16ff033`）。

## 10. S5b-B / 六环闸门现状（易被过时摘要误导）

- B-1/B-2/B-3 完成；旧摘要「B-3 被 429 卡住」**已过时**。
- **B-4（`d6a6f6d`）自报「DONE」不完整**：Go 侧六环编排器是真的，但产物
  `action_controller.php.jet` 的 ring 1–5 **曾是 `return null` 透传桩**（B-6 `8455915` 已落地为真实现）。
  ⇒ **对「阶段完成」类 claim，必须核对生成产物是否真执行**，不只信 Go 编排器测试。
- ring 5 现由 cap 也真正执行（GAP-006 语义在 cap 落地）。⚠️ **两套 `action_controller.php.jet`
  逐字节同源只是当前事实**——一旦有意分叉，传递覆盖立即失效，必须同时补 cap 侧断言。
- gin `reset` 的 inode 缺陷仍在（`templates/gin.v2/target.v2.yaml:283-285` 用 `rm -f app.db`，
  而服务持旧 inode）⇒ 三条候选修法属 **target 声明层决策**，未修。
---

## 11. 共享 worktree 里的对照实验：⛔ 禁用 `checkout <commit> -- <dir>`

`git stash push -- <dir>` + `git checkout <commit> -- <dir>` 做「改动前/改动后」对照，
**被 SIGTERM 打断后会留下脏状态**（目录被回退且已暂存），且**难以判断是谁留下的**。
2026-10-11 `s7a2a-sql` 实测发生，恢复命令：
`git restore --source=HEAD --staged --worktree <dir>`。

⇒ **正确做法**：`git worktree add --detach /tmp/<name> <sha>` 起独立副本。
这是本项目已确立的隔离判据（「`/tmp` 隔离副本验证」做法本身正确，**错的只是手段**）。

⚠️ **恢复后的核验三连**（缺一不可）：
`git diff HEAD --stat -- <dir>` 应为空 · `git stash list` 应为空 ·
`git merge-base --is-ancestor <你的commit> HEAD` 应为真。

## 12. 派发纪律补充（2026-10-11）

- **判据数量要与单次运行成本匹配**。实测 `targets.x6` 单跑 **46m48s** ⇒
  「60 分钟验 6 条判据」是错误假设。⇒ **一次批一条判据**，并明确告知
  「时间不够时如实报告哪个步骤没做，比假装全做完有价值」。
- **并行 agent 的工具要能抗并发写**：`regress.sh` 已改为
  `BIN_DIR`（按 repo+uid 共享二进制）+ `LOG_DIR`（`log-$$` 按进程隔离日志）
  + **build 失败时若有旧二进制则警告复用而非 `exit 1`**（共享 worktree 上
  `go build` 会类型检查所有包，别人的半成品文件不该杀死你的长跑）。
  ⚠️ 代价：可能跑的是过期二进制 ⇒ 警告文本已提示「结果不可能时先查工作区」。
- **agent 报工具缺陷时，先问「你的修法会不会破坏该工具存在的理由」**。
  实例：它建议 `CACHE` 加 PID，但 regress.sh 存在的原因就是**不重建 `scc`**；
  加 PID 会重新引入它要消除的成本。⇒ 正确解是**分离「二进制作用域」与「日志作用域」**。
- **「隔离 worktree 算不算证据」——算**。判据：**证据要求「被验证的代码与提交内容一致」，
  不要求「验证发生在主 worktree」**。⚠️ 唯一条件：报告写明隔离路径 + 检出 SHA。
  这与「`/tmp` 自造夹具不算证据」不矛盾——那条讲的是自造夹具，这条是检出已提交内容。
- ⚠️ **shell SIGTERM 会打到 agent 收尾阶段**（实测：取证agent 连 `echo` 都返137）。
  prompt 里的防循环条款**有效**：agent 按三条判据判为环境问题、改用 Read/Grep 完成取证、
  未反复重试 shell，并如实报告「报告未提交，请 lead 代提」。
  ⇒ **lead 必须兜这步**：agent 因环境原因交付不了时，**代为 `git add` + 带 pathspec 提交 +
  清理其隔离 worktree**，否则产出白丢。判据：报告文件已存在且完整，但 `git status` 里仍是 `??`。

## 13. conformance 基线必须写「取样扩展 + 单跑/聚合」，缺一即废（2026-10-12 实测打脸）

lead 派发时给了「单跑 50 / 聚合 77」（**未写是哪个扩展**），agent 实测复现不出来：

| 口径 | lead 原值 | 实测（`presentation.x6`） |
|---|---|---|
| 单跑 | 50 | **T0 77** |
| 聚合六扩展 | 77 | **T0 194 / T1 3 / T2 13** |

⇒ agent 明确报告「未找到能得出 50 的口径」——**它没有为了迎合 lead 而硬凑一个数**，
这正是要的行为。**后续派发一律用：单跑 77 / 聚合 194/3/13，且必须写明取样扩展。**
⚠️ 这是记忆 §8「混用口径造出假回归」的**第三种形态**：前两种是单跑/聚合混用、
裸 `--extension` 只吃一个值，这次是**口径缺失**（没说哪个扩展）⇒数字本身无意义。

## 14. 派发 prompt 里的「实现线索」也会被 agent 推翻（lead 前提错误第 12–15 处）

R16 一批agent 推翻 lead 4 条，**全部成立**，共同特征是**lead 用单一手段检索就下结论**：

| lead 错法 | 正确做法 |
|---|---|
| 报了一个**不存在的文件路径**（`wire_readshape.go`） | 下「某文件某行」前先确认文件存在（`ls` 一次的事） |
| `find` **带了排除参数**却仍声称「全仓只有 N 处」 | 「全仓唯一」类断言**禁用带排除的 find**；须用 `grep -rln` 复核（会多出 negative 夹具 + manifest 内联视图，11 处 vs 声称的 2 处） |
| 把「`PageCap` 无 Mode 字段」当阻塞，**没查 `tir2.Page`** | 一个概念在多层各有struct；**先确认问的是哪一层** |
| 数载体时只数了**自己知道的那几个** | 「有几个载体」这类断言要**穷举定义处**（本次由2 个变4 个，且新发现的 `ProjectedView.Mode` 与 `View.Mode` **同名不同义**：`list\|get` vs `create\|edit`） |

⇒ **推广**：判据三第 2 条（「给修法前先问会不会弄坏能跑的」）的**前置**是
**「你确定你问的是哪个对象、哪个文件、哪一层吗」**。
⚠️ 最危险的不是答错，是**用不存在的路径/对象去推理，推理链看起来完全自洽**。

## 15. 🔴 结论强度不得超过证据强度（lead 与 agent 各犯一次，同类错误）

**两次都是同一个错误**：用比证据更强的措辞陈述结论。

| 案例 | 过强表述 | 证据实际只支持 |
|---|---|---|
| lead（派发基线） | 「conformance 单跑 **50** / 聚合 **77**」 | 未写取样扩展；agent 实测**复现不出 50**，如实报「未找到能得出 50 的口径」 |
| lead（§42.5 推论） | 缺省取 create/edit「**都必然**对其中一页是错的」 | 只有静态阅读；agent 实测**两视图并存时 `GetKeys` 与单视图完全相同** ⇒ 两选项都不产生错产物 |

⚠️ **绝对量化词（都/必然/一定/所有）是自检信号**：写下去时问「我的证据支持「必然」吗？」
**静态阅读只能支持「可能/倾向」，不能支持「必然」。**
⇒ **推广**：agent 报「我复现不出这个数」「这条推论不成立」时，**那是它在守纪律，不是在拆台**——
本项目已实测agent 两次这样做都正确（一次推翻 lead 4 条前提、一次推翻 lead 一个推论），
**而 lead 两次都错**。⇒ **不要因为「结论对自己不利」就要求 agent 重新确认。**

⚠️ **反面纪律同样要守**：agent 修正 lead 时**必须同时给出反证数据**，
不能只说「你错了」。本次它给了端到端编译产物对比（`GetKeys` 与 `.vue` 字段逐项相同）
+ 根因分析（两条路径读视图方式不同）+ 更强的结论（`View` 无 `Path` ⇒ 无法表达）。
⇒ **「推翻 + 给反证 + 给更强结论」才是合格的修正**，这是本项目要保住的 agent 行为范式。

## 16. 🔴 仓库根的 `./scc` 是陈旧二进制，直接跑得假红（2026-10-12 实测）

`./scc` 的 mtime 是 **2026-10-11 08:58**，**早于 R14/R15/R16 三批** ⇒ 直接跑它得到
`conformance failed: CONF-001 level2.expand: golden mismatch` —— **这是假红，不是真缺陷**。

⇒ **必须用** `regress.sh build` 产出的 **`/tmp/scc-regress/<repo>-<uid>/scc`**。
⚠️ 这是「拿旧证据当现状」的又一例，与判据三第 1 条同源：
**二进制和 golden 都会过期，「跑出来了」不等于「跑的是当前代码」。**

## 17. 「代码违反了自己注释里声明的契约」= 可判定的客观依据

agent 自决修 `readShape` 的 `GetKeys`→`ListKeys` 别名时，依据是**函数头注释自己写着**：
*"The DP owns which keys exist … the lowering **never decides membership**"*
—— 而代码正用 `dp.ListKeys` 造 `GetKeys`，**自己决定 membership**。

⇒ **推广**：这类依据比「我觉得应该这样」强得多，**因为不依赖 lead 猜作者意图、可直接核对**。
⛔ 但**仅限注释与代码确实冲突时**；若注释只是过时（描述旧行为、代码是对的），
那是「更新注释」不是「修代码」——**先判断是哪种**。
（R16另一处正是后者：`projection.go:58-60` 的 `GetKeys ≡ ListKeys` 注释**已过时但代码当时是对的**
⇒ agent 正确地没动它，lead 建议紧随其后同步，否则下一个人会照它重新引入别名。）

## 18. conformance 口径至今有 4 种，引用数字必须写全三要素

R16 两个 agent 报的「聚合」值不同（`194/3/13` vs `50`）—— **两个都对，口径不同**。
lead 用自己二进制实测裁决：

| 口径 | 命令 | 实测 |
|---|---|---|
| 单跑 | `scc conformance --extension presentation.x6` | **T0 77** |
| 聚合（裸） | `scc conformance` | **T0 50** |
| 聚合+level | `scc conformance --level all` | **T0 50** |
| 聚合（重复 `--extension` 六扩展） | 见记忆 §8 式子 | T0 194 / T1 3 / T2 13 |

⇒ **引用数字必须同时写：取样扩展 + 单跑/聚合 + 是否带 level**，缺一即废。
⚠️ 这是记忆 §8 的**第四种形态**（前三：单跑/聚合混用、`--extension` 只吃一个值、口径缺失）。
