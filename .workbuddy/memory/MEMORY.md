# 项目长期记忆 — software-compiler（sc-mini 整合分支）

> 跨任务有效的约定。一次性发现写 `YYYY-MM-DD.md`（>30 天并入本文件）。

## 1. 最高架构原则：编译器不认识业务，也不认识 target
决策前必问：换 target 会变吗（→ target 词汇表）？换业务类型会变吗（→ BIR/Pattern）？
是**机制**还是**约定**（约定→target，机制→编译器）？

事实支撑「target 自决」：`ExpandPass(doc, reg)` 不收 target（`pass/expand.go:14`）；
`EndpointCap` 自称 portable access surface（`capir/types.go:653`）；渲染期逐字搬运 CapIR（`render/pipeline/crud_backend.go:98`）。

**已知违反点**：Laravel `/api/` 前缀写死在 `pattern/crud.go:44`；斜杠形态硬编码（`crud.go:37/48/56`、`search.go:135-149`）；
Laravel 文件路径写死在 Go；PHP 字面量在 Go 拼装（`crud_backend_vm.go:176-191`）。
根因：`resourcePath()` 只返 `pluralize(toSnake(name))` —— 业务层拿不到 target 信息 ⇒ 修法必须是「把决定移交」。

## 2. 移植 plain 能力到 cap 前，先 diff 骨架/overlay 清单
cap 的骨架**按需长出**，缺口以「Class not found / 产物致命错误」暴露（三例：`ValidationException` import `8c49c72`；
`users.tenant_id` 写值装配 `58c274d`；`CelEvaluator::evaluateBool`）。
⇒ 先 diff 两边 `skeleton/`+`overlays/`+`registry.yaml`+`target.v2.yaml` 的 `paths`，一次补齐。

同源教训：cap 的 RB-02 曾「通过」，实为 update 绕路到 `authorizeRecord`；cap 曾因唯一 conformance 条目跑无分区
`crm` 样例，在带分区应用上 100% 不可用而**所有闸门无感**。
⇒ 看到「某轨通过另一轨失败」，先问「**同一条路还是绕路了**」。

## 3. 验收纪律（本项目最高频返工来源）
1. **以 committed 内容为准**：摘要里的「已证伪/全绿/塞垃圾转红」一律当待证声明。写进报告的证据必须是仓库文件，不是 `/tmp` 脚本。
2. **断言提到某对象先确认它存在**（曾报不存在的 `wire_readshape.go`）。给修法前先问「会不会弄坏现在能跑的」；不可复现的失败记为环境问题，不派修复批。
3. **测试红先问「被测物的错还是测试的错」**：换等价合法输入还红才指向被测物。已撞出 3 处**测试数据写错**产生的红（`PAT-RPT-007/026/011`）——假阴性比漏检更危险。
4. **登记「已保护」前先塞垃圾**。实测某 golden 从未被比较，加垃圾仍 exit=0。**只有能变红的才算接活**（`analytics.x6` 曾跑 0 项却显绿）。
5. **缺口有第三态**：永久红 / 静默跳过 / **`recordSkip` 带 Reason**（可见+绿+可裁决，`targetlayer.go:32-41`）。skip 随缺陷修复自动闭合。
6. **断言与修复批耦合时写两态**：`if skip 被记录 { 校验字段 } else { 校验真跑过 }`，否则缺陷一修好就恒红。
7. **校验函数问「声明了什么」而非「解析出什么意图」**：`RequireInherit()` 遇 link 返 false，把唯一该报错的 case 抹掉了。拆「推断」与「核对声明」，**校验路径不得复用推断路径**。
8. **凡「N/M 通过」必须给未执行数**：runner fail-fast 让「未跑」伪装「跑过」，方向上总是高估等价程度。
9. 🔴 **「证明缺口存在的证据」≠「修复后的目标形态」**，⛔ 不可互相转写。实测（R25）：§24.1 用
   「`analytics.x6/` 下无 `negative/` 目录」证明「24 负例未迁移」，lead 在派发 prompt 里把它误读成
   「**新建** `negative/` 目录」⇒ 属臆造形态（该目录**无任何 reader**，全仓只有 `presentation.x6` 是特例；
   正确范式是 manifest **内联 `negative_patch`**，实测 analytics 26/reporting 28/actions 20/service 16）。
   ⇒ 纪律：prompt 里凡出现「新建 X 目录 / 新增 Y 文件」这类**形态规定**，必须能回答「**谁读它？**」
   （给出消费点 `文件:行号`）。答不上来 ⇒ 改为「按仓库既有范式落地，并把范式路径写进 prompt」。
10. 🔴 **lead 转述 agent 结论，必须能指出该结论在报告中的章节号**；指不出 ⇒ ⛔ 不得写入文档。
    实测（R25）：lead 在 PROGRESS 收口稿里**凭空生成**了 3 处 agent 从未报告的结论
    （「4 条夹具无对象」·「3 条 K = pres-052/054/056」·「`sqlgen.go:357` 注释明确 layout 是 presentation 的业务」），
    其中第 3 处是把**自己亲验过的**证据与**未取证的**结论**拼成一个看似双重证据的句子**（最难自查）。
    ⇒ 与「采到了≠采对了」同族，但更危险：前者是**误读证据**，本条是**凭空生成证据**。

## 4. 工作区卫生与提交
- 临时/半成品文件挡整包编译。提交前逐条审 `git status --short`；**不在自己改动清单里的差异，就是不该存在的**。
- fail-open 两面：授权（`compile.Check` 不填 `InputContract` ⇒ sensitive 读成零值 `false`）、临时产物入库。共同敌人是**「静默」**。
- 号位：先查**映射表**不查码表。映射表有而码表无 = drift ⇒ 必须处置；号段留空（如 `PRES-067`）不动就是对的。⛔ 不要为「号段连续」补空位。
- 提交三条：⛔ 不用 `git add -A`；⛔ 不用 `--amend`；⚠️ 普通 `git commit` 提交**整个索引**（曾把并行 agent 预暂存的 `git mv` 一起带走）⇒ 用 `git commit -m "…" -- <paths>`，提交前必看暂存列。
- `internal/pattern/` 本就 gofmt 不干净；只对自己改的文件跑，且先确认改前是否已不干净。
- **派发前逐项复验「待派发」表本身**：曾拦下 2/7 项（码表里根本没这个码 / 改法已由 RFC 指定）⇒ ⛔ 不要照表派发。

## 5. 工具陷阱（本机 shell 的 `grep`/`sed`/`find` 是 toybox shim）
根因：WorkBuddy 把 `cli/vendor/shim/brokered-bin/` 插到 PATH 最前，其中 `grep/sed/find` 软链到 **toybox 0.8.13**
（`grep --version` 自报 "toybox 0.8.13"）。toybox 的 BRE 不支持 `\|`、`\d`、`\>`，无 `-P`，且**静默返回空 + exit 1**（假阴性）。
`/usr/bin/grep`（BSD 2.6.0）**支持** `\|`。⇒ 优先级：① Grep 工具（rg+PCRE2）② `~/.local/bin/rg`（实体副本）③ shell 里加 `-E` 或写 `/usr/bin/grep`。

其他：「全仓唯一」类断言**禁用带排除参数的 find**；`sed -i` 间歇失败 ⇒ 改用 Edit 工具；
**管道掩盖退出码**（`go build | head && echo OK` 失败也打 OK；`grep` 无匹配返 1 会**静默中断 `&&` 链**）
⇒ 用 `if cmd; then … else … fi` 或 `set -o pipefail`。Docker 长命令可能 SIGTERM(137) ⇒ 拆短，不可用时如实报告。
`brew install` 不可用（sandbox-exec 受限）。

**根本判据：「没采到」≠「不存在」。** 将导致 owner 决策的否定性结论，上报前必须经**两种独立检索手段**复验。

## 6. 框架/运行时行为：必须跑一次，读代码不够
四次凭静态阅读的错判：F3 确定性缺陷（只测一个 target）/ PHP `round()` 银行家舍入 / 整数化「未生效」（未查门控）/
F2 重复路由（`/api/` 实际来自 `bootstrap/app.php`）。⇒ 环境允许时**不许把框架行为标为「推断」**。

## 7. 并行与环境
- **并行上限 3 个代码 agent**：过多会触发本机 shell 全端口 SIGTERM（与命令长度无关，实测连续 5 小时）。
  判据三条：① 进程是否存在 ② 日志 mtime/size 是否变 ③ **用非 shell 工具核实**。**不要反复重试 shell。**
- **agent 完成 ≠ 会停**。lead 必须审：报告 mtime + 重试日志字节数（0 字节=命令启动即死）+ 仓库文件改动时间。
  **agent 终止后其未提交改动不自动入库，lead 必须代提**（判据：报告完整但仍 `??`）。
- 团队随会话自动清理 ⇒ prompt **自包含是硬要求**。
- 镜像锁定：只用 `scc-acceptance-php:8.4`、`mysql:8.0`；**禁止 pull/build**；`--pull=never`；composer `--no-dev`（v1 baseline 例外）。
- 不要反复唤醒同一 agent；报「分工冲突」时**先核对派发名单**（lead 有权威信息，agent 没有）。
- 🔴 **共享 TaskList 不是完成判据**。实测（R24）：teammate 会**互相改写/抢占 task 标题**，并可能
  **在自己完工前就置为 completed**。判据必须是**文件系统事实**：报告 mtime + 隔离副本改动时间 + 产物是否存在。
  ⛔ 不用 TaskList 状态判定；⛔ 也不用它追踪 lead 自己的批次划分（以 PROGRESS.md 为权威）。
- ⚠️ **agent 报告是否内嵌探针源码，各批不一致**（R24-B 内嵌了、R24-C 没内嵌）⇒ 若某批结论**驱动未裁决策**，
  lead 必须主动把探针 diff/源码**固化进仓库**（否则 `/tmp` 回收后数字不可复现）。见
  `docs/planning/integrate-sc-mini/reports/R24-C-appendix-probe-source.md`。
- 🔴 **「派发记录已提交」≠「agent 已启动」**。实测（R25 首轮）：§24 派发记录已 commit（`768e630`），
  21 分钟后三批**零产物**（`cmd/agui-emit` 无 / `analytics.x6/negative` 无 / 无 R25 报告 / `/tmp` 无副本 / `git status` 干净）。
  ⇒ 新会话接手⛔ **不得以文档里的「在途 agent」列表为判据**；✅ 必须用**四类文件系统事实**逐项验证：
  ① 产物目录 ② 报告 mtime ③ 隔离副本 ④ `git status`。
  ⚠️ 与「TaskList 不可作完成判据」**同源但对象不同**：前者防 agent 虚报完成，本条防 **lead 虚报派发**。
  共性：**唯一可信判据是文件系统事实，不是任何进程/任务清单的自述。**
  若连续两轮零产物 ⇒ ⛔ 停止重试，向 owner 报告环境不可用并给 lead 亲执行的降级方案。

## 8. conformance 口径必须写全三要素：取样扩展 + 单跑/聚合 + 是否带 level
| 口径 | 命令 | 实测 |
|---|---|---|
| 单跑 | `conformance --extension presentation.x6` | T0 **77** |
| 聚合（裸） | `conformance` | T0 **50** |
| 聚合+level | `conformance --level all` | T0 **50** |
| 聚合（重复 `--extension` 六扩展） | — | T0 **194 / T1 3 / T2 13**（R22 时）→ **T0 216 / T1 3 / T2 13**（R29 收口时，见下） |
| 单跑 `wire.x6` / `reporting.x6` / `service.x6` / `analytics.x6` | `--extension <e>` | T0 **51 / 79 / 67 / 111**（R29–R30 收口时，均 0 skipped） |

⚠️ **上表是「随时间移动的量」，⛔ 不是常量**：引用前必须写明**测于哪个提交**。
R29 收口实测六扩展聚合 T0 由 194 → **216**（**+22，未做单变量归因**——最可能的贡献者是迁入的
analytics 24 条负例，但那是 +21，**差 1 条，不得硬凑**）。⇒ 按 §16，**只登记观测值 + 取样全集 + 二进制来源，
⛔ 不写未取证的归因**。

⚠️ 裸 `--extension` **一次只吃一个值**；`regress.sh conformance` **不带参数时一个扩展都不跑**（看起来全绿其实是空的）。
⛔ 不要用 `--level 2`（触发前端 typecheck，已登记 4 次 npm/tdesign 间歇故障）。
🔴 **仓库根 `./scc` 是陈旧二进制**（mtime 早于 R14–R16）⇒ 直接跑得**假红**。
**必须用** `regress.sh build` 产出的 `/tmp/scc-regress/<repo>-<uid>/scc`。
🔴 **`regress.sh:265` 硬编码 `conformance --level all`** ⇒ 它打印的数字**不是**上表的单跑基线
（R22-A 实测：agent 被迫**绕开脚本直调二进制**才拿到 `presentation.x6` 单跑 77）。
⇒ 派发 prompt 必须写明这一边界，否则 agent 会拿 `--level all` 的数字去对单跑基线。
（未经 owner 同意，⛔ 不擅改该 skill。）
🔴 **`regress.sh` 的 `REPO_ROOT` 从脚本自身位置向上找 `go.mod`（不看 cwd）**，
且 `BIN_DIR = /tmp/scc-regress/$(basename $REPO_ROOT)-$(id -u)`（`:77`）。
⇒ **在隔离 worktree 做回归必须先把脚本复制进该副本**，否则脚本会去改**主 worktree 的 golden**。

## 9. 术语与既有裁决
- **v1 等价要求**权威定义在 `docs/planning/integrate-sc-mini/00-decisions.md:200`（生命周期 transition 路由 · 状态直改拒绝 · 分页 envelope · CEL · 关系 · 权限 · decimal/money/quantity/address 契约）。
  ⚠️ 「必须具备」≠「已有实现」——至少 4 项零消费（`field-security`、`lifecycle` terminal/field_rules、`write_only`/`sensitive`）。
- **owner 裁决可能引入规范未定义的语义**：`quantity` 换算比例现行规范不存在 ⇒ **必须先立 RFC**（ADR-0001 §14bis Q15）。
- RFC-0020 accepted：Q1 catalog 默认不收紧；Q2 BIR 维持 0.2；Q3 runtime 六码独立成族；Q4 ACT-001/002 重定义为合并冲突码；Q5 SCP 改判 PAT-SRCH；Q6 CAP-005/006 修订到 effects 面、008/009/010 转 reserved。
- RFC-0017 三批完成。**舍入按 target 声明**（MySQL `CAST(2.5)` vs PHP `(int)2.5` 分歧），CelEvaluator 不做静态舍入。
- WIRE-007 保留现号位；AGENTS.md 不还原（`16ff033`）。

## 10. S5b-B 六环闸门
- B-1/B-2/B-3 完成；旧摘要「B-3 被 429 卡住」**已过时**。
- 🔴 **B-4（`d6a6f6d`）自报 DONE 不完整**：Go 侧编排器是真的，但产物 `action_controller.php.jet` 的 ring 1–5
  曾是 `return null` 透传桩（B-6 `8455915` 落地真实现）⇒ **对「阶段完成」claim 必须核对生成产物是否真执行**。
- ⚠️ 两套 `action_controller.php.jet` 逐字节同源**只是当前事实**——一旦有意分叉，传递覆盖失效，须同时补 cap 侧断言。
- gin `reset` inode 缺陷仍在（`templates/gin.v2/target.v2.yaml:283-285`），属 target 声明层决策。

## 11. 共享 worktree 的对照实验
⛔ **禁用** `git stash push -- <dir>` + `git checkout <commit> -- <dir>`（SIGTERM 后留脏状态且难归因）。
⇒ 用 `git worktree add --detach /tmp/<name> <sha>`。
**恢复核验三连**：`git diff HEAD --stat -- <dir>` 空 · `git stash list` 空 · `git merge-base --is-ancestor <commit> HEAD` 真。
✅ **隔离 worktree 算证据**（要求「被验证代码与提交内容一致」，不要求验证发生在主 worktree）；报告须写明隔离路径 + 检出 SHA。

## 12. 结论强度不得超过证据强度（lead 与 agent 各犯一次）
绝对量化词（都/必然/一定/所有）是**自检信号**；**静态阅读只支持「可能/倾向」**。
agent 报「复现不出这个数」「这条推论不成立」是**在守纪律，不是拆台**——不要因为结论对自己不利就要求重确认。
反面纪律同样有效：agent 修正 lead 必须给**反证数据 + 更强结论**（「推翻 + 反证 + 更强结论」是合格范式）。

## 13. 派发前先确认「问的是哪个对象、哪个文件、哪一层」
R16 一批 agent 推翻 lead 4 条、全部成立，共同特征：**lead 用单一手段检索就下结论**。
一个概念在多层各有 struct（`PageCap` vs `tir2.Page`）；「有几个载体」要**穷举定义处**
（`ProjectedView.Mode` 与 `View.Mode` **同名不同义**：`list|get` vs `create|edit`）。
⚠️ 最危险的不是答错，是**用不存在的路径/对象推理，推理链看起来完全自洽**。

## 14. 内部文档的行号**与路径**都必须验
`OPEN-QUESTIONS.md` 建立时 lead 逐条 `sed -n` 校验，发现并修正 1 处行号错误。
对外文档会被**没读过代码的人当权威** ⇒ 每个 `文件:行号` 都要亲自验。
🔴 **「路径」同样要验，且「摘要里的路径」不算验过**。实测（R29 收口）：摘要把
`docs/planning/integrate-sc-mini/reports/workspace-closure-2026-10-08.md` 记成**漏掉 `reports/`** 的路径，
按它 `Read`/`Grep` **直接 ENOENT**；若照抄进权威文档，就写下了一个**不存在的路径**（§13 同族：
「用不存在的路径推理，推理链看起来完全自洽」）。⇒ 凡转述而来的 `文件:行号` / 文件路径，
**写入前必须各自做一次存在性检查**（`Read` 成功 / `Glob` 命中），⛔ 不得因为「行号对了」就推定路径也对。

## 15. 判据数量要与单次运行成本匹配
实测 `targets.x6` 单跑 **46m48s** ⇒ **一次批一条判据**，并明确告知「时间不够时如实报告哪个步骤没做，比假装全做完有价值」。
`regress.sh` 已改为 `BIN_DIR`（按 repo+uid 共享二进制）+ `LOG_DIR`（按进程隔离日志）+ build 失败有旧二进制则警告复用。
⚠️ 代价：可能跑过期二进制。**agent 报工具缺陷时，先问「你的修法会不会破坏该工具存在的理由」**。

## 16. 🔴 「N/M 通过」还必须写**取样全集**（口径错误第五种形态）

R22-A 报「**10** 份 v2 语料」，R23-A 报「**17/17** 输入」，**lead 实测**：
`internal/compile/testdata/*/` = 7 目录 + `conformance/extensions/*/input` = 6 ⇒ **13**；
全仓 `business.ir.yaml` 共 **61** 份。
⇒ **两者的取样全集都没写出来，数字不可比**（两者都做了真实比较，方向上不算高估）。

⇒ **纪律**：凡写「N/M 通过 / 逐字节不变」，必须写明**取样全集**（哪个目录族、如何枚举、
是否含 v1 语料与 conformance 输入）。**只有口径 + 取样都写全，数字才是证据。**
⚠️ 反面同样成立：**不要因为两个数字不等就断言谁错了** —— 先问「取样是否同一集合」。

## 17. ⚠️ agent 可能产出**未在声明清单内**的文件 ⇒ 提交前必须对账

实测 2026-10-12：工作区出现 `reports/R23-open-questions-review.md`，
**不在 R22 三批与 R23 两批任何一份清单里**。内容有价值（修正了 lead 的评审），lead 通读后采纳。
⚠️ 但这**破坏了「agent 清单 = lead 提交依据」这条链**。
⇒ **纪律**：提交前逐条审 `git status --short`；**凡不在任何 agent 清单内、也不在自己改动清单内的文件，
必须逐个定性**（采纳 / 删除 / 追问来源），⛔ 不许「看着没问题就一起提交」。

## 18. 跨仓移植「同名不同形」的取证范式（2026-10-13，N1）

**症状**：移植件（`cmd/agui-emit`）读 sc-mini 形状的 `analytics.json`，本仓编译器产另一种形状 ⇒ `exit 0` 但**静默降级**（fail-open 缝）。

**⚠️ 第一版结论是错的**（agent 报告 + lead 转述均写「表 2 非空 ⇒ 不可适配，需 owner 裁语义」）。
**纠正后的取证方法**（本类问题通用）：
1. **不要停在「字段缺不缺」，要去比对两侧算法的「类型 + 闭集 + 分支」**。
   实测：本仓 `internal/lower/reporting.go:115-148` `reportingWindowBounds` 与 sc-mini
   `internal/pass/lower_backend.go:938-969` `windowBounds` **逐分支同构**（rolling/day/week/month/year/all、
   `all` 双方都是**空 Bound**、offset 双边位移、连「月不是 30 天」的注释理由同源）；
   本仓 `period` 闭集（`pattern/reporting.go:119`）与 sc-mini anchor 闭集（`tir/backend.go:404-421`）**逐一对应**。
   ⇒ 「需一条未声明约定」实为「**本仓早有的纯函数**」。
2. **「推导得出」与「缺失」必须分开判**：`layout` 由 `kind` 决定（sc-mini `paramLayout`），
   本仓窗口参数 `kind` 恒为 `date` ⇒ **常量**，不是缺失；`rows[]` = sc-mini 只取 `dims[0]` 的 enum 闭集且
   `Label := Key`（`pass/analytics.go:405-436`），本仓列级 `keys` 是**超集** ⇒ 无损。
3. ⇒ 修正后 **「适配器」由「补不出语义」升格为「纯函数转换、无损」**；
   真问题变成 **目标优先级**：产出迁就消费者 / 消费者迁就产出（破坏「逐字节移植」验收项）/ 中间适配器。

**判「彻底解决」的唯一判据**：端到端 `本仓 compile → manifest → 发射器 → 事件序列` 与源仓**权威事件 golden**
逐字节一致。⚠️ **从手工 fixture 起的单测不算**（r25-agui 的 golden 测试即属此类，未走本仓编译器）。

**顺带登记的空白**：本仓 `windowPredicates`（`analytics/sqlgen.go:355-363`）只发 `:from`/`:to` 占位符 +
`Window` 指针 ⇒ **全仓无运行时把 window 求值成日期**。属既有「零消费」族，任何对齐路线都要回答它。

## 19. N1 裁决：路线 **(A) 产出迁就消费者**（2026-10-13）

owner 裁决：**改本仓产出**去符合 sc-mini 6-4 契约，并附前提「reporting 轨实现可能不够灵活强大，需引入 sc-mini 的」。

⚠️ **前提取证后一半不成立**：本仓 `internal/lower/reporting.go:115-166`（`reportingWindowBounds`+`shiftBound`）与
sc-mini `internal/pass/lower_backend.go:938-993`（`windowBounds`+`shiftBound`）**逐行同构**，`shiftBound` 分支体**逐字符相同**。
⇒ **窗口求值不引入 sc-mini 版本**（产物会完全相同）；但按 owner 指示该求值应在 **analytics 轨内自持**，
⛔ 不跨轨 import `internal/lower` 的 `tir2.Bound`/`reportingWindowBounds`。

✅ **前提的另一半成立，落点在产出层**：本仓 `analytics.json` 是 sc-mini 契约的**真子集**。权威目标形态来自
`/Users/edo/Projects/sc-mini/examples/agent-analytics/golden/analytics.json`（27 查询，实测键频次）：
- 顶层**仅 `queries`**；query: `id/label/file/date_column/columns/params/limit/order(数组 [{name,desc}])/rows/generated/compare_of`
- column: `name/role(dim|measure)/label/agg/bucket/per/link_days/duration`
- param: `name/kind/layout/bound{anchor,years?/months?/days?}`（零值省略；`from={anchor:month,months:-1}`/`to={anchor:month}`）
- row: `key/label`（`label == key`，`pass/analytics.go:424-436`）

**缺口分类**（决定批次）：形态层 = `date_column`（本仓 `QueryIR.DateField` 有数据不发射）、列级 `label`（=name）、
列级 `bucket`（`DimensionIR.Bucket` 有数据不发射）、`role` 改名、`file` 单值、`order` 数组化、query 级 `rows`（取 `dims[0]`）、
`layout`+逐边 `bound`；**能力待判** = 列 `per`/`link_days`/`duration`、`generated`/`compare_of`、语料/查询数差异。

⛔ **顶层独有键（`app`/`spec_version`/`subject`/`dialects`/`rejected_fields`）不删**（`rejected_fields` = 授权拒绝留痕，属重要语义）；
⛔ 不得为让 schema 通过而删语义字段或放宽 `cmd/agui-emit/analytics.schema.json`。
⇒ 纪律：**「schema 通过」不得当作判据**（那是自证），真判据是「产出喂给 emitter 后语义正确」。

派发：`r26-shape`（形态层，`internal/analytics/**` + `analytics.x6/expected` 重生成）· `r26-cap`（**纯取证**，只写报告）；
延后 `r26-e2e`（端到端闸门 + 把 emitter 挂进 T0）。

## 20. 🔴 BIR 无 temporal 类型 —— 分析轨多项能力**当前不可达**（2026-10-13，r26-cap 取证 + lead 复验）

- `internal/bir/validate.go:14-27` `allowedFieldTypes` = `string/enum/reference/integer/boolean/principal/decimal/money/quantity/address`
  —— **没有 `date`/`datetime`** ⇒ 本仓**无法声明任何日期字段**；窗口只能锚托管时间戳（`pattern/reporting.go:125` `created_at`/`updated_at`）。
- 本仓语料**自己写明了**：`conformance/extensions/analytics.x6/input/analysis.yaml:7-9`
  「No query declares date_field or a bucket dimension: BIR 0.3 has no …; those shapes are unreachable from a real BIR」。
- 连带：`pattern/reporting.go:115` 的 `temporalFieldTypes = {date, datetime}` **判据测的是永远声明不出的类型** ⇒ 分支不可达。
- ⇒ **不可达能力**：`date_field` 声明、bucket 维度、`per`（`types.go:240` 有，但 `sqlgen.go:249-255` lowering 拒发）、
  `link_days`（同，`sqlgen.go:261-267`）、`duration`（`types.go:236-242` 语言层就没有）、compare 孪生（`compile.go:227` 每声明只 append 一条）。
- ⚠️ **缺陷（与「零消费」同族）**：`PRES-064`/`PRES-065` 是 `StatusActive`、语言也接受 `per`/`link`，
  但 lowering **直接 `return error`** ⇒ 使用者拿到的是内部错误而非可读诊断。
- ⇒ **纪律**：凡「能力缺口」判定，必须区分「**语料不出现**」与「**语言表达不了**」；并先问「**在本仓可达吗**」——
  ⛔ 给不可达的能力派批次 = 派一个无法验证的任务。
- **端到端判据**：「与 sc-mini 逐字节一致」**不可达**（不是同一应用，查询集 5 vs 27，仅 1 个 id 重合）。
  ✅ **可达的强替代**：用 sc-mini **自己的 stub 断言**验收本仓产出——`agui_stub.sh:91`（params 必须有 `from.bound`）、
  `:110-117`（dim 流必须 `role=="dim"`、标量流不得含 dim）、`:127`（退出码）。**该断言查询无关**，且能天然把
  「改造前 fail-open」变红 ⇒ 可把静默降级转成红色闸门。

## 21. 🔴 两条新纪律：引用源码须带控制流上下文 · 「文本 golden」不等于「产物可执行」（2026-10-13）

**(1) grep 片段不得单独作为语义证据（lead 实错一次）**
派 `r26-e2e` 时，lead 用 `/usr/bin/grep -nE "dim|bound|layout|FAIL|assert|exit"` 抽 `agui_stub.sh`，
**该 grep 没命中 `if mode == "--scalar":` 那一行** ⇒ lead 把**分支内**的断言「标量流不得含 dim 列」
误当成**全局**断言「有 dim 列的流必须含 role==dim」，并写进了 §28.4 与派发 prompt。
⇒ **纪律**：⛔ grep 片段不得单独作为语义证据；**引用 `if`/`switch` 内的行为必须给出分支条件上下文**
（`sed -n` 读整段，或 `grep -B/-A` 带足上下文）。与「采到了 ≠ 采对了」同族，形态是**丢控制流上下文**，更隐蔽。
✅ 反面范式（agent 做对了）：**更正 lead 的引用 + 给出更强归属**（该意向的正主是消费者契约
`cmd/agui-emit/analytics.schema.json:127` 的 `enum ["dim","measure"]`），且**不擅自放宽断言**。

**(2) 文本 golden 通过 ≠ 产物可执行**
新端到端闸门（`internal/conformance/agui_e2e_test.go`，提交 `1297e8a`）立刻抓到真实缺陷：
`count_distinct` 作用在**引用字段**上产出**逻辑字段名**而非物理列名 ——
`expected/sql/customer_stats.sqlite.sql:3` = `COUNT(DISTINCT visits.customer)`，而该查询**无 JOIN**、
物理列是 `customer_id`（`pass/normalize.go:9-10`；本仓 dimension 路径是对的：`visits_by_customer_level.sqlite.sql:6`；
sc-mini 权威：`.../golden/sql/visit_customers_this_month.sql:3` = `COUNT(DISTINCT customer_id)`）。
⇒ 真实 schema 上必然 `no such column`，而 **T0（文本比对）与 T2（未跑）都抓不到**。
⇒ **纪律**：凡「产出可执行产物」的轨道，判据必须包含**用真 schema 执行**；文本 golden 只证明「没变」，不证明「对」。
⚠️ 另一条同类纪律：上一批为让语句可执行而在 fixture 里**同时声明两个列**的权宜**必须拆除**，否则闸门继续瞎。

**(3) 裁决登记**：owner 裁决 **N2 = 给 BIR 引入 temporal 类型（date/datetime）** ⇒ 先纯取证（`r27-temporal-scope`，五问含
**v1 等价性**：若 v1 支持日期字段而 v2 不支持，则是**回归、属补齐而非新增**，代价与结论完全不同）。
⏳ 仍待裁：**N3**（是否拆分 params 的窗口参数与值参数）· Q1–Q4 · `WIRE-014` 翻 Active · `SKILL.md` once 策略。
## 25. 🔴 派发前的「文件域边界」必须实证，不得采信报告的形态建议

实测（R27 派发 T-A）：报告 §7 建议 draft 批同改 `spec/02-kernel.md:85` + G14 + level-2-profile。lead 用 `git log` 实证**本仓既有范式**：
`9170afb`（**draft**：RFC 文件 + `docs/rfcs/README.md` + 报告，**不含 `spec/`/`schemas/`**）
→ `df10091`（**accept**：RFC 状态 + README + 跨 RFC 更正，**仍不含**）
→ `63731f8`（**实现批**：**`spec/02-kernel.md` + `schemas/*.yaml` 同批** + 报告）。
⇒ **`spec/` 正文与 `schemas/` 属实现批，不进 draft 批**。照报告派发会把 `spec/` 正文**提前于 accept 落库**且与实现批冲突。

⇒ **纪律**：**派发前必须回答「这批的文件域边界是本仓既有范式，还是我的推测」**；答不出 ⇒ 先 `git log -- <path>` / `git show --stat` 实证。
   （与 §3.9「形态规定须能回答『谁读它』」**同源但对象不同**：前者管**新建物谁消费**，本条管**已有物的改动归哪一波**。）
⇒ 推论：当某批**不**改某文件时，该批的产物必须**内联「逐字 before/after 文本」**，供后续批照抄（T-A 的 Spec impact 节）。

## 26. ⚠️ 未跟踪文件有**第三态**：安装残留 ⇒ 不提交、不删除

实测：`?? .workbuddy/skills/scc-lowcost-regress.zip`（8009 B，早于本批）经查为 `.workbuddy/skills/scc-lowcost-regress/`
的**打包副本**（3 条目：SKILL.md / references/golden-conformance.md / scripts/regress.sh）⇒ 定性 **安装残留**。
⇒ §17 的「逐个定性」有三态而非两态：**采纳 / 删除 / 安装残留（不提交不删除）**。⛔ 不得因「看着没问题就一起提交」，也⛔ 不得擅自删除。

## 27. ⚠️ zsh 下 glob 无匹配会**打断 `&&` 链**（与「grep 无匹配返 1」同族）

实测：`ls docs/rfcs/RFC-0023* 2>&1 | head -3 && echo ...` 在 zsh 报 `no matches found` ⇒ exit 1 ⇒ **后续 `&&` 段全部不执行**，
导致「git status 一行没打印」这种**看起来像工具坏了**的假象。⇒ 同类守卫一律用 `;` 分隔或 `if cmd; then … else … fi`，**别用 `&&`**。

## 28. 幂等提交的次序：`git add` 精确路径 → 核对暂存列 → `git commit -m … -- <paths>`

实测（r26-fix-col 代提）：`git commit -- <paths>` 对**未跟踪**新文件不生效（需先 `git add`）。
⇒ 正确次序：① `git add <逐条精确路径>`（含新文件）② `git diff --cached --name-only` 核对**恰好**是本批清单 ③ `git commit -m "…" -- <paths>`。
  ③ 的 pathspec 是**防并行 agent 预暂存文件被带走**的第二道闸。
## 29. 🔴 「闸门存在」≠「闸门覆盖到新对象」

实测（`r27b` 发现，lead 亲验）：`internal/bir/field_types.go:259-273` 的 `validateFieldTypeParams` **先**判
`if !compositeFieldTypes[f.Type] { …; return }` ⇒ 非 composite 类型（如拟新增的 `date`/`datetime`）**提前返回**，
`:275` 的版本检查**永不执行**；`internal/bir/validate.go:187-191` 的旧门控**只门 `"0.1"`**。
⇒ 只往 `allowedFieldTypes` 加类型，**0.2/0.3/0.4 的文档也能声明**新类型 —— 新类型不被门控拦住。

⇒ **纪律**：给闭集**加成员**时，必须同时问「**既有的门控/校验是否会覆盖这个新成员**」。
   典型漏法：门控写在**新成员走不到的分支里**（早退 / 类型分派未命中 / 只门旧版本号）。
   与 PROGRESS §26「cap 骨架按需长出」同族：**结构存在 ≠ 结构覆盖**。

## 30. ✅ 正面范式：agent 主动「删掉超出证据的结论」应被记录与复制

实测（`r27b` 收尾轮）：其在报告与 RFC 里**主动删除**了「违反任一条都会静默漏行」这类超出实测范围的结论，
改为逐条标注**证据边界**（「已实测：若 X 则引擎上 Y」/「未测量：编译器当前是否产生 X」），
并把两条规范要求定性为**防御性 prevent** 而非缺陷修复，另加「诚实交代」段防止读者误读。

⇒ 这是「结论强度不得超过证据强度」的**自我执行**。lead 应在**收口记录里显式表扬并归纳其做法**，
   因为它比「被 lead 逼出来的更正」更有价值：前者是**流程内生**的，后者依赖 lead 恰好发现。

## 31. ⚠️ lead 自省：不得凭「文件已存在」推断 agent 的结论

实测（本轮）：lead 在**未读** `r27b` 报告的情况下，于消息中断言「`r27b` 报出版本门控陷阱…」。
归因**碰巧正确**（其报告 §4 确有该发现），但**方法违规**——结论先于证据。

⇒ **纪律**：转述 agent 结论前**必须先读其报告并定位章节号**；「产物文件已落盘」只能证明**它做过事**，
   不能证明**它得出了什么结论**。这与 §3.10「转述必须能指出章节号」是同一纪律的**前置条件**版本。

## 32. ⚠️ **提交信息 ≠ 内容**：不得以 commit message 作「已更新 X」的证据

实测（本轮）：`4723278` 的提交信息自称 `… RFC-0018/0019 edits, **README status**`。
但其 `--stat` 里唯一的 README 是 **`docs/planning/integrate-sc-mini/README.md`**（`:56`），
**从未触碰 `docs/rfcs/README.md`** ⇒ 追查 `docs/rfcs/README.md` 为何缺 RFC-0018–0022 时，
**差点把「已更新」当作前提**（若采信提交信息，就会去别处找原因，方向全错）。

⇒ **纪律**：凡以提交信息为「某文件已被更新 / 某状态已同步」的证据，**必须同时 `git show --stat -- <path>` 核对文件名**。
   与 §7「派发记录已提交 ≠ agent 已启动」**同族**：**任何一种自述（消息 / 任务清单 / 进度表）都不是判据，只有内容本身是。**

## 33. 🔴 断言「某集合的极值 / 完整性」时，必须**同时**枚举**文件系统**与**索引（映射）表**

实测（本轮）：lead 此前断言「最高现有 RFC = 0022」，依据是 `ls docs/rfcs/` —— **只枚举了目录**。
本轮同时枚举**文件系统**与 **`docs/rfcs/README.md` 的 Index 表**，一次撞出两个真问题：

| 发现 | 内容 |
|---|---|
| **N4** | Index **不含 RFC-0018/0019/0020/0021/0022**（`grep -c` = **0**），而其中 **0018/0019/0020 是 `accepted`**；且 **RFC-0016 文件 `accepted` 而 Index 写 `draft`** ⇒ 索引现呈 `…0017 → 0023` 跳号 |
| **N5** | `spec/03-rfc/0023-pipeline-arch-review.md`（**不在 `docs/rfcs/`**）第 1 行**自称 `# RFC-0023`** ⇒ 与 `docs/rfcs/RFC-0023-bir-temporal-types.md` **编号争用** |

⇒ **纪律**：**「两处清单不一致」本身就是发现**，不是噪声。凡「目录 / 索引 / 注册表 / 清单」与真实文件**双份存在**时，
   断言极值或完整性**必须两份都查**，并**显式说明是哪一份**。
   ❗与 §13「一个概念在多层各有载体，要穷举定义处」是**同族但对象不同**：§13 管**同一概念横跨多层 struct**，
   本条管**同一份清单横跨多个存储位置**（磁盘 vs 索引）。缺任一份 ⇒ 结论上限**低于**「可能」。
   ⚠️ 且**不要把它当成「新交付的错」**：本轮 drift **早于** T-A；T-A 只被要求「加一行」，加得**完全正确且无 reflow**。

## 34. ⚠️ 多 target 词汇表改动的范围：先数清「**谁有哪张表**」，再动手

实测（本轮，T-D1 派发前置）：本仓 **5 个 target**，三层词汇表**不是每个都有**：

| target | `language.types` | `storage.column_types` | `action.cel_types` |
|---|---|---|---|
| `gin.v2` / `laravel.v2` / `laravel-cap.v2` | ✅ | ✅ | ✅ |
| `vue.v2` / `vue-cap.v2` | ✅（且**连 `timestamp`/`bigint` 都没声明**） | ⛔ 无 | ⛔ 无 |

⇒ 「给三 backend 加 date/datetime」这句**口头分组不足以为范围**；**必须先把上表填出来**（`grep -c` 三张表逐 target）。
⇒ 同时发现 **注释自称的校验强度必须与代码核对**：`templates/laravel.v2/target.v2.yaml:165-167` 自称
   「LoadTarget rejects a cel_types table that does not declare exactly the declared types, **in both directions**」，
   而 `internal/render/v2/target.go:411-431` 的**注释与实现都表明只有单向**（多余项 ⇒ **load 期**报错；
   **缺失**项 ⇒ 走 `CelScalar`（`target.go:525-531`）的**用期**失败）。
   ⇒ **纪律**：target/template 的注释是**文档**，不是契约；凡据此判断「已有闸门」必须先读实现（§29 同族）。

## 35. 🔴 多批并行的**禁改域必须构成「划分」**（2026-10-13，本轮 lead 亲犯）

实测（T-C/T-D1/T-D2 三批）：我给 **T-D1** 写的禁改域是「`templates/*/overlays/**`（属 **T-D2**）」，
给 **T-D2** 写的禁改域是「`templates/gin.v2/**` · `templates/laravel.v2/**` · `templates/laravel-cap.v2/**`（属 **T-D1**）」。
⇒ 两份禁改域在**交集** `templates/<backend>.v2/overlays/**` 上**互相矛盾** ⇒ 该交集**无人认领**。
⇒ 后果：闭集注册真正需要的**后端 `columns` 片段**无人有权创建；**两个 agent 都正确地按字面拒绝动它，并都主动上报了这个空档**。

⇒ **纪律**：**多批并行的禁改域必须构成一个「划分」（partition）**——派发前必须
   ① 列出「本批可能被触及的文件全集」；
   ② 与各批的**允许域 + 禁改域**做**交叉核对**；
   ③ 断言**没有任何交集同时落在两批的禁改域里**，且**每个可能被触及的文件至少落在一批的允许域里**。
⇒ ❗与 §25「文件域边界必须实证」是**两步而非同一件事**：§25 管「**每批的边界对不对**」（本仓既有范式 vs 我的推测）；
   本条管「**多批的边界合起来是否覆盖完备且互不重叠**」。§25 做得再好，边界之间仍可能留缝。
⇒ ⚠️ **归因纪律**：这种空档**必须记成 lead 的派发失误**，⛔ 不得记成「agent 未完成」或「agent 越界」——
   agent 严格遵守写死的禁改域**正是**我们希望的行为；它**没有**擅自越界才是纪律生效的证据。

## 36. 🔴 派发多批时，「阻塞依赖」要按**渲染路径**枚举，不能只按「词汇表」枚举（2026-10-13）

实测（T-D1 更正 lead 的任务书）：我断言「闭集注册当前 **只**因 `templates/*/target.v2.yaml` 未声明而失败」——
**结论不完整**。真正的阻塞有**两道**：
1. **后端 `columns` 片段**（`templates/<backend>.v2/overlays/columns/<type>.*.jet` + `registry.yaml` 的 `columns` 段）；
2. **前端 `language.types`** —— 探针走 `compileForCoverage` **同时渲染 BackendTarget + FrontendTarget** ⇒ 前端也是**硬依赖**。

⇒ **纪律**：列「阻塞清单」时必须先问「**这条路径上到底渲染了几个 target / 经过几道预检**」，
   而不是只数「有几张词汇表」；`Preflight(<kind>, …)` 这类**预检点**本身就是阻塞面，必须逐个列出。
⇒ 📌 同源正面范式：agent 报「你的任务书与文件系统不符」是**在守纪律**；
   ⛔ 不得因结论对自己不利就要求它重确认（与 §12 同族）。

## 37. 🔴 **给闭集加成员**必须全仓搜索「**越界探针**」的使用点（2026-10-13，T-B 真回归）

实测（lead 亲测 + 隔离 worktree **单变量归因**）：T-B 把 `date`/`datetime` 收进 `allowedFieldTypes`（BIR 0.5），
`conformance/extensions/service.x6/manifest.yaml:158` 的负例 `svc.019_param_type_outside_closed_set` **正是用 `datetime` 当越界探针**
（`expect_codes: [CAP-019]`）⇒ 探针**不再越界** ⇒ 补丁**编译成功** ⇒ 负例**假绿** ⇒ `CONF-001`。

| 检出 | `--extension service.x6` |
|---|---|
| `84cb832`（T-B 前） | ✅ T0 **67** pass |
| **`9f2a6fe`（T-B 本身）** | 🔴 `CONF-001 … expected CAP-019, got no diagnostics` |
| 当前工作树 + lead 一行修正 | ✅ T0 **67** pass |

⚠️ **T-B 只修了 Go 侧的同一个探针**（`internal/bir/capabilities_test.go:133` 的 `datetime`→`tensor`），**漏了语料侧**。

⇒ **纪律**：**给任何闭集加成员时，必须全仓搜索该成员是否被当作「越界/非法值探针」使用**：
   **① Go 测试 ② `conformance/**/manifest.yaml` ③ `examples/` ④ `schemas/` 负例 ⑤ docs 里的示例**。
   ⛔ 只改「当前这个测试」不算。**每一处都要换成一个仍然越界的值**（并与原作者的替换保持一致，如 `tensor`）。
⇒ ❗与 §29「闸门存在 ≠ 闸门覆盖到新对象」是**反面同族**：§29 管「**新成员不被门控拦住**」；
   本条管「**旧探针因新成员失去越界性质 ⇒ 负例假绿**」。两者共同点：**新成员的语义变化会同时打破「拦不住」与「测不出」两端。**

## 38. 🔴 复现他人基线时，⛔ **不得沿用他人选定的取样**；必须至少另换一条口径（2026-10-13，lead 亲犯）

T-B 报「无 golden 因 `date`/`datetime` 变化」，给出的两条口径是**单跑 `analytics.x6` = 109** 与**裸跑 = 50**。
lead **照抄了同样两条**、「数字未移动」⇒ 采信。**但两条口径都不含 `service.x6`** ⇒ **本项目的真回归被完全漏检**，
且 lead 在 PROGRESS §35.1 与 §37.7 把它写成了「已复现全成立」。

⇒ **纪律**：复核另一个 agent/另一批的基线时，**必须至少换一条它没用的口径**（不同扩展 / 不同 level / 不同 pipeline），
   ⛔ 不得「用同一把尺量同一处」就算复现。**沿用他人取样 = 复制他人盲区。**
⇒ 与 §16「必须写取样全集」是**先后半步**：§16 管「**报数字时必须写清取样**」；
   本条管「**复核时必须换取样**」。§16 做得再好，复核者若只沿用原取样，仍然测不出原盲区。
⇒ 另：**本条再次证明「注入垃圾」的价值** —— 我本意是验证**另一个闸门**（前端 registry），
   却在过程中撞出这条**无关但更严重**的回归。⇒ **做注入实验时，顺手读一遍全量输出**，不要只看目标断言。

## 39. ⚠️ 同一张 registry 表内的键**未必同构** ⇒ 落新键时先**量大小 + 读内容**再选范式

实测（lead 复核 T-D1）：`templates/laravel.v2/overlays/columns/` 九个片段：
`bigint 86 B` / `boolean 83 B` / `date 80 B` / `datetime 84 B` / `decimal 101 B` / `enum 158 B` / `foreignId 293 B` / `id 26 B` / `integer 83 B` / `string 120 B` / **`timestamp 0 B`**。
⇒ **`columns.timestamp` 是 0 字节空片段** —— 因为 Laravel 的 system timestamp 由 `overlays/migration.php.jet:13` 的**表级** `$table->timestamps()` 承担，**不存在逐列片段**。
⇒ 若照「名字最接近」（`timestamp`）去仿写，`date`/`datetime` 会渲染成**空片段** = 「闸门过了但产物缺列」，即本项目最危险形态。
⇒ T-D1 **正确**地改仿 `boolean`/`integer` 范式。**纪律**：**落新键前，先 `wc -c` 量一遍同表所有片段 + 读最接近的 2–3 个**
   （「最接近」按**形状/语义**选，不按**名字**选）；空片段/透明转发片段必须单独识别。
⇒ 这是 §34「先数清谁有哪张表」的**表内细化**：**同一张表里的键也未必同构。**

## 40. ⚠️ 工具输出的单字符异常必须用**第二种手段**复验（2026-10-13）

实测：一次 `git diff` 输出里出现 `+m    # DATETIME. …`（看似 YAML 里混进了杂散字符 `m`），
换个命令重跑同一 hunk 得到干净的 `+    # DATETIME. …`，再用 `sed | od -c` 逐字节确认第 71 行是 **4 空格 + `#`**。
⇒ **结论：文件是干净的，是那一次输出渲染的暂时异常。** 若据单次输出下结论，我会向 owner 报一个**不存在的缺陷**。
⇒ **纪律**：看到**单字符 / 不可解释的异常**（乱码、缺字符、多字符），**必须换第二种手段复验**（Read 工具 / `od -c` / 换命令重跑），
   ⛔ 不得据单次工具输出下结论 —— **误报不存在的缺陷与漏报真缺陷同样有害**（§3.2 同族：断言某对象存在前先确认它存在）。

## 41. 🔴 「闸门绿了」的**第三种**失效形态：门的断言语义比你以为的弱（2026-10-13）

本项目已登记两种「闸门看着全绿但没在管这件事」：
① §29 **门没接上新对象**（闭集注册未覆盖新成员）；② §37 **探针失去越界性质**（闭集扩容 ⇒ 负例假绿）。
**R30 撞出第三种**：`negative_patch` 的 `expect_codes` 用的是**包含**语义。

事实：`internal/conformance/negativepatch.go:954-958` 逐码调 `hasDiagnosticCode`（`runner.go:921-928`，只判「该码存在且为 error」），
**没有「不得有额外码」的检查**。⇒ **负例无论是否 co-fire 都会 pass。**

⚠️ **第 43 节更正（本条原先只写了单点，实为两个 runner）**：负例判定**不在同一处**——
① 共享 runner `RunNegativePatchCases`（`negativepatch.go:872`，被 `actions.go:53` 与 `runner.go:623/638/665/801` 用）
② **analytics 有自己的 runner** `RunAnalyticsNegativeCases`（`analytics.go:43`，重复实现了 expect 循环；
   `analytics.go:17` 自带注释「Why it is separate from RunNegativePatchCases」）。
二者在 T-G 之前**都只读 `expect_codes`** ⇒ 上面的结论对两者都成立，但「改哪里」必须**两处都改**。
🔴 **我派发时只说了①**，T-G 用实测（把 `absent_codes` 设成它自己 expect 的码、结果仍绿）证伪并两处都接了。
📌 **纪律（第 43 节）**：派发「在 X 处接线」时，必须先**把调用链 map 出来**证明「目标对象真的经过 X」，
   ⛔ 不靠命名/目录直觉（我曾因为 `runNegativePatchCase` 在 `negativepatch.go` 里、而负例都在 manifest 里，就默认 analytics 也走它）。
   与 §42「CLI 口径 ≠ conformance 口径」同族：**同一个概念在这个仓里常有多个消费点。**

**lead 犯的错（自省）**：我曾据「3 个 bucket case 现在 pass」推断「co-fire 已被消除」——
该推理**默认了**比较是精确集合语义，而**我从未验证过这个假设**。⇒ 差点把一个**闸门不保护**的改进
当成**已被保护**的事实写进文档（§3.4「登记『已保护』前先塞垃圾」的同族，但更隐蔽：
塞垃圾能变红，**但它红的不是你关心的那条**）。

📌 **纪律**：**「某闸门绿了」只有在该闸门确实断言了你关心的那条属性时才是证据。**
   给结论前必须先回答：**它断言的属性 = 我推理的属性吗？**（读比较函数的源码，⛔ 不靠「按理说应该」）。
⚠️ 已知缺口：`absent_codes` **已存在**但只接在 `positivePatchCase`（`negativepatch.go:175`）；
   `negativePatchCase`（`:150-160`）**没有**该字段 ⇒ 修法现成（纯增性、opt-in）。

## 42. 分析法断言的运行口径：`scc compile` 不跑分析轨（2026-10-13）

实测：把 `analysis.yaml` 的 query0 改成 `{field: status, bucket: decade}` 后，
`scc compile <dir> -o <out>` ⇒ **0 条** `PRES-*`（**假阴性**，令人误以为「无诊断」），
`scc analytics <dir> -o <out>` ⇒ **2 条 PRES-044**（越界臂 + 非时态臂），exit=1。
⇒ **凡 `PRES-*`（分析轨）断言，必须用 `scc analytics`**；`scc compile` 只做 compile 轨。
⚠️ 但 conformance 的 `negative_patch` **能**跑到 `PRES-*`（走 `compile.Run` 内部的分析轨），
   ⇒ **CLI 口径与 conformance 口径不同**，⛔ 不要用 CLI 的 0 条去反驳 conformance 的红。

## 43. 🔴 放新的闸门断言时，必须把**调用链 map 出来**（2026-10-13，T-G）

派发 prompt 写了「在 `runNegativePatchCase`（`internal/conformance/negativepatch.go`）里接上 `absent_codes` 即可」。
**事实**：负例判定有**两个** runner，且 analytics 走的是**另一个**：
① 共享 `RunNegativePatchCases`（`negativepatch.go:872`）—— `actions.go:53` + `runner.go:623/638/665/801`
② **analytics 专属** `RunAnalyticsNegativeCases`（`analytics.go:43`，`analytics.go:17` 注释即「Why it is separate」）
⇒ 只接①会让新断言在 analytics 上**静默失效**（T-G 实测：把 `absent_codes` 设成该 case 自己 expect 的码，仍绿）。

📌 **纪律**：派发「在 X 处接线」前，必须**先 grep 出调用链**证明目标对象经过 X（`grep -rn <runner>` + 读调用点归属），
   ⛔ 不靠「文件里有这个函数 + 语料里有这些 case」就推定它们相连。同族：§42（`scc compile` ≠ `scc analytics`）、§34（谁有哪张表）。
🔴 **更重要的lead 纪律（决定性对照）**：agent 报「只改 A 不够，还必须改 B」时，**「会变红」不证明「是 B 在管」**。
   必须做**切换单一变量的 A/B**：同一份注入，A 接上 ⇒ 红；A 摘掉 ⇒ **绿**（断言失效）。本批照此做了 (d)，才敢下结论。
   ⛔ 不要只用「按预期变红」采信 agent 的因果claim —— 那只能证明**某处**在管，不能证明**是它**在管。

## 44. 「启动即死」的 137 必须先用**换执行通道**区分环境与代码（2026-10-13）

实测 `scc conformance --extension actions.x6`（`conformance/extensions/actions.x6/` 含 `scenarios/`，T1/T2 需容器）：
- **前台**通道：**输出为空 + exit=137(SIGTERM)**；加 `--level 1` 同样 137（即与工作量无关）
- **后台**通道：**正常运行**（日志持续增长，最终 exit=0）
同一二进制、同一命令、仅执行通道不同 ⇒ 属 memory §7 已登记的本机 SIGTERM 现象，**不是被测物失败**。
📌 **纪律**：见「启动即死 / 137 / 空输出」时，**先换执行通道**（后台 / 分片 / 写文件）区分「进程被外部杀」与「代码崩溃」；
   ⛔ 不要把它记成被测物的红，⛔ 也不要就地反复重试（§7）。
⚠️ 副作用：这让「`actions.x6` / `targets.x6` 在本提交上的非回归」无法在前台通道取到 ⇒ **必须如实登记为未验**，
   不得用改动前的旧数字代替（§16 的取样/时点纪律）。


## 18. 决策台账（Decision Journal）—— 复盘「决策对不对」的载体

- 📄 载体：`docs/planning/integrate-sc-mini/DECISION-JOURNAL.md`（**不是**进度权威，也**不新增决策语义**；
  进度权威仍是 `PROGRESS.md`，已定决策权威仍是 `00-decisions.md`）。
- 结构（每条决策五件套）：**候选全集**（含被否项与各自的理由/代价）+ **当时证据强度**（亲验 / 推断分级）
  + **可证伪判据** + **重开条件** + **空白复盘结论**。另附 `§3 证据等级 🅐受控实验 /🅑实测 /🅒亲读 /🅓转述 /🅔推断`
  （🅔 不得作为重开或关闭决策的依据）。
- 📌 **索引表专设「采纳」列**：`否` = **owner 否决了 lead 的推荐**。这类条目应**优先复盘**（它们记录的是 lead 的判断被推翻）。
- 🔴 **两条写台账的纪律**：
  1. **「裁决理由」若 owner 未陈述，⛔ 不得代为编造**。`AskUserQuestion` **不采集理由** ⇒ 一律显式写「未陈述（未采集）」，
     留待 owner 补录。⛔ 不许从选项描述里倒推 owner 的动机。
  2. **归因精度：并非所有 owner 裁决都经选择题采集**。实测有一条（N1「产出迁就消费者」）是 owner 在**自由文本**里直接陈述的，
     候选是 **lead 在 `PROGRESS §26.6` 列出备裁**的 ⇒ ⛔ 不得把它写成「owner 在选项间勾选」。
     台账里凡「候选由 lead 列出」的条目，须显式标注，并提示「owner 未必逐条看过」。
- ⚠️ **反面价值同等重要**：台账收录了 D-08（§6.7 要求 1 承载点）这条**已被实测推翻**的裁决，
  以及它在 RFC-0023 §6.7 里被**如实固化为「该面尚未实现 ⇒ MUST 视为未生效」**的处置。
  ⇒ 可复用范式：**失败的决策应被固化成规范里的显式状态，而不是被掩盖**。

## 19. ⚠️ 本 worktree 可能有「兄弟会话」在同时写入

- 实测 2026-10-13 09:38：出现 `reports/target-genericity-audit-2026-10-13-A-core.md`，自述
  「工作区有未提交在途改动（**另一会话 R31**）」「另由 `audit-pattern` / `audit-render` 负责」
  ⇒ 本 worktree 同时被**另一个 WorkBuddy 会话**的 Target 通用性审计批写入。
- ⇒ 纪律（与 §17「agent 可能产出未在声明清单内的文件」同族但**对象不同**：这里是**跨会话**）：
  ① 提交**必须路径限定**（`git commit -m "…" -- <paths>`），⛔ 绝不用 `git add -A`；
  ② `git status --short` 里凡**认不出来源**的 `??` 文件，**先定性再动**（采纳 / 留待对方 / 追问），⛔ 不许「看着没问题就一起提交」。
