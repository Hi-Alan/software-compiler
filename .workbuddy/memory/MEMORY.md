# 项目长期记忆 — software-compiler（sc-mini 整合分支）

> 跨任务有效的约定。一次性发现写 `YYYY-MM-DD.md`（>30 天并入本文件）。**本文件是规则索引，不是事件流水账**——每条规则的实测细节在对应日期的日志里。

## 1. 最高架构原则：编译器不认识业务，也不认识 target
决策前必问：**换 target 会变吗**（→ target 词汇表）？换业务会变吗（→ BIR/Pattern）？是**机制**（→编译器）还是**约定**（→target）？
- **系统性违例清单**（2026-10-13 三路并行审计，lead 逐条复验）：`docs/planning/integrate-sc-mini/reports/target-genericity-audit-2026-10-13.md`（总报告 + A/B/C 分报告）。共 **42 处违例代码点**（阻塞 6/重要 18/次要 18）。核心形态：`/api` 前缀与 `:id` 形态在 pattern 层写死（`crud.go:156`/`search.go:164`）且 `wire.go:610/634/668/727` 持第二份硬编码；命名/类名/函数名配方、谓词→目标语言编译、SQL 骨架在 Go；v1 管道（`render/pipeline`）是系统性违例区（`phpRoundingExpr`/Blueprint 词法/PHP 字面量）。
- **正面范式（修复的着陆模板）**：`gin.v2/target.v2.yaml` 全词汇表（「IR fact this file cannot spell is a build failure」）；`numeric.rounding`「缺省即加载失败」；analytics `SQLVocabulary` 注入；`routePathOf` 数据推导剥离前缀；v2 模板侧修复态三例（controller.php.jet:115-119 等）。
- 改词汇表前先数清**哪个 target 有哪张表**（vue.v2/vue-cap.v2 无 `storage.column_types`/`action.cel_types`）；同一张表内的键未必同构（曾有 0 字节空片段）。
- 移植 plain 能力到 cap 前先 diff 两边 skeleton/overlays/registry.yaml/target.v2.yaml 的 paths；看到「某轨通过另一轨失败」先问**同一条路还是绕路**（RB-02 曾绕路 `authorizeRecord`）。

## 2. 验收纪律（本项目最高频返工来源）
1. **以 committed 内容为准**；写进报告的证据必须是仓库文件，不是 `/tmp` 脚本。
2. 断言提到某对象先确认它存在；不可复现的失败记环境问题，不派修复批。
3. 测试红先问「被测物的错还是测试的错」（已撞出 3 处测试数据写错产生的红）——假阴性比漏检更危险。
4. 登记「已保护」前先塞垃圾；**只有能变红的才算接活**。
5. 缺口有第三态：`recordSkip` 带 Reason（可见+绿+可裁决）；断言与修复批耦合时写两态。
6. 校验函数问「声明了什么」而非「解析出什么意图」；校验路径不得复用推断路径。
7. 「N/M 通过」必给**未执行数 + 取样全集**；**复现他人基线必须换一条它没用的口径**（沿用取样 = 复制盲区）。
8. 「证明缺口存在的证据」≠「修复后的目标形态」，不可互相转写；prompt 里的形态规定必须能回答「**谁读它**」（消费点 file:line）。
9. lead 转述 agent 结论必须能指出报告章节号；指不出不得写入文档（防凭空生成证据）。
10. **「闸门绿了」≠ 在管这件事**：给结论前读比较函数源码，确认「它断言的属性 = 我推理的属性」。给闭集加成员必须全仓搜「越界探针」使用点（Go 测试/manifest/examples/schemas/docs），且问既有门控是否覆盖新成员。
11. **结论强度不得超过证据强度**：绝对量化词（都/必然/所有）是自检信号；静态阅读只支持「可能/倾向」；agent 报「复现不出」是在守纪律，不是拆台。
12. **验行号要同时验版本**：核对文档里的 `文件:行号` 必须用 `git show HEAD:<file> | grep -n`，⛔ 不直接读工作区——**同 worktree 内有 agent 在途改该文件时，工作区行号会整体偏移**（实测 `sqlgen.go` 偏移 −2：文档记的 `link_days` 拒绝区 `:334-340` 在工作区已变成 `compare` 拒绝）。写文档时行号须**明示版本锚点**（HEAD / 某提交 / 工作区）。
13. **二手文档的「前置条件」有保质期**：转述的报告里「本仓无 X」「需先裁 Y」类表述，派发前必须落回仓库事实复核并附**复核提交**。实测 3 条前置已失效（`PRES-066/068`「Reserved 转正」不是输入门而是强制输出，`internal/diagnostic/analysis_codes_test.go:154` 强制；`compare` 的「平移落法未定」前提已由 `r26-shape` 落地，`internal/analytics/window.go:33/62/103`；**`S3d-prebatch.md §6.2-1` 的「4 项有效 v2 回归」全部已闭合** —— `SR-01`/`SR-02`←`1edcf9c`、`RB-02`←`b18c741`、`RC-02`←`92fce5c`，而该报告逐字称 `list.php.jet`「零 filter、零 sort」，HEAD 实测 65 行含 `:29` filter `:45` sort）。**报告当时的正确描述 ≠ 今天仍正确。**
14. **`grep -l` 的「文件级命中」≠「被消费」**：判某 artifact 是否被消费，必须看**命中的性质**（代码 / 注释 / 报错消息字符串），并给**消费点 `文件:行号`**。实测踩坑：由 `git grep -ln 'analytics.schema.json'` 得出「schema 被 `agui_e2e_test.go` 消费」，实为 `:31`/`:446` 注释 + `:470` 在 `fmt.Sprintf` 消息串；`go.mod` 无 schema 校验器、`cmd/agui-emit/main.go:42-47` 的 `column` 不读该字段 ⇒ 该 schema 是**成文契约但只有 2 条规则被手工移植为可执行检查**（`checkConsumerContractRules`）。⇒ 与 §3「grep 片段不得单独作语义证据」同族，此处补上「**受控词是 -l 时尤其危险**」。
15. **注入正确 ≠ 测试正确**：verifier 必须**换变量**做受控对照（T-F1 删 mysql 臂 ⇒ 我删 sqlite 臂），并补一层**语义突变**（把 `<=` 改成 `<`，SQL 仍合法）——后者才是检验「闸门绿但产物坏」的那一层。只做「删臂」（构建失败路径）无法区分「闸门在管算术」与「闸门只管词汇缺不缺」。
16. 🔴 **新特性的判别面必须逐轴清点**（2026-10-14 实测，`T-F7`）：不要问「有闸门吗」，要问「**这条语义的哪一轴被哪条闸门钉住**」。实测 `compare` 的**基线平移只有 `analytics.json` 文本 golden 一条轴**：值层闸门 `internal/conformance/value_gate_test.go:82-84` 逐字「binds these two dates to `:from`/`:to` **for every query regardless of the manifest's `bound` anchor**」⇒ 我自设计的反向实验（突变孪生 `months -2 → -3`）**值层绿、文本闸门红**。同族于第 10 条「闸门绿了 ≠ 在管这件事」，但此处的教训是**判别轴要数，不是闸门数要数**。
17. **诊断码的粒度范式 = 「族级码 + 具体消息」**（2026-10-14 亲核确立，`R47`）：`PRES-066` 一个码覆盖 duration 的 **8** 条子规则、`PRES-064` 覆盖 per 的 **5** 条、`PRES-046` 覆盖 compare **全部**规则。⇒ 同族的新拒绝**优先复用族码**（`validate.go:483` docstring 逐字自述理由「reused rather than duplicated … **cannot drift**」），⛔ **不要**给每个子规则开新号位；尤其 ⛔ 不要用**meaning 已穷举具体情形**的码去装新情形（`PRES-068` 的 meaning 穷举了 per\|filter ⇒ 「兄弟 measure」不可塞进去）。新增号位的门槛：需同时改映射表，且 `internal/diagnostic/codes.go:251` 记 `PRES-067` 为**故意留空禁补**。
   ⚠️ 同族残留：把裸 `error` 改结构化诊断时，**`Location`（`pres` 的第二个参数）容易留空**（lowering 期无路径上下文）⇒ 可断言但定位性弱。**已由 R48-A（`42a5daa`）修复**：新增 `measureSpecPath` **重建校验期同款路径**（照抄 `validate.go:50` + `.measures[<name>]`，⛔ 不自创第二套路径语法、⛔ 不加 IR 字段）；断言须**同步升级为「码 + location 精确匹配」**（⛔ 只断言「非空」= 弱断言，等于没管）。

18. 🔴 **「同名 ≠ 同载体」**（2026-10-14，`R48-B`）：判某能力「在 X 侧有无载体」时，**同名字段可能属于不同层**。实测踩坑：`internal/projection/projection.go:239/:287` 读 `col.Emphasis`/`col.Parts` 看似证明「v2 已有载体」，实为 **PS spec 类型**（用于 `PRES-PROJ-002` 守卫与 DP L2 读键集）；`DeriveV2FromPS` 返回的是**后端读形状**，**不写任何 tir2 前端字段**。⇒ 判「X 会使能力回归」前必须**追到消费点**（产物 / 模板 / golden），⛔ 不凭同名字段或注释下结论。
   同族纪律：agent 报「X 会使能力回归」类**影响面判断**时，若它**自己**把「影响面未量化」列入未完成项 ⇒ **不得采信**，派回量化（本例把「5 条全回归」细化为「**5 条真回归 + 2 条预存缺口**」）。
   同族纪律②：**只读批的「否定结论」价值不打折**——`r48-valuegate-bound` 阶段 0 判「只改绑定 = 净回归」，正因如此才定位到**真实前置是 seed 时空覆盖**，续批一次做对。⇒ 派发实现批时给「阶段 0 不可行即停」的出口，是最省 token 的手段。

## 3. 工具陷阱（本机 shell 的 grep/sed/find 是 toybox shim）
- toybox 0.8.13 的 BRE 不支持 `\|`/`\d`/`\>`，无 `-P`，**静默返回空 + exit 1**（假阴性）。优先级：① Grep 工具（rg+PCRE2）② `~/.local/bin/rg` ③ shell 加 `-E` 或 `/usr/bin/grep`。
- 管道掩盖退出码；zsh glob 无匹配会打断 `&&` 链 ⇒ 用 `;` 或 `if/then/fi`；`sed -i` 间歇失败 ⇒ 用 Edit 工具。
- **「没采到」≠「不存在」**：否定性结论上报前经两种独立检索手段复验。grep 片段不得单独作语义证据（引用 if/switch 内行为必须带分支条件上下文）。单字符/不可解释的输出异常必须换第二种手段复验。
- 🔴 **凡以 `head`/`-m` 截断的检索，其输出不得作为否定性结论的依据**（实测踩坑：`grep -rn 'Param|…' internal/analytics/ | head -8` 的输出被 `sqlgen.go` 的后续命中截断，我把「截断」读成「全目录零命中」，据此在 `D-25` 写下「无运行期参数设施」——实为假阴性，`SQLParam` 就在 `sqlgen.go:129`）。⇒ 否定性结论必须**去截断重跑并报命中总数**，且**先检索既有登记**（`PROGRESS.md:2078` 早已登记 `:from`/`:to`）。同族：`grep -l` 的文件级命中 ≠ 被消费（§2 第 14 条）。

## 4. 并行与 agent 环境
- **并行上限 3 个代码 agent**（过多触发本机 shell 全端口 SIGTERM，与命令长度无关）。「启动即死/137/空输出」先**换执行通道**（后台/分片）区分环境与代码，⛔ 不就地重试。
- **agent 会纠正 lead 的 prompt 笔误**：实测 3 批中有 2 批各纠正 1–2 处（`analytics_artifacts.go` 在 `internal/conformance/` 不在 `internal/analytics/`；`internal/lower` 是 **v2** 包、v1 lowering 在 `internal/pass/lower.go`；`scripts/gen_results.py` 不存在、真路径在 `internal/conformance/testdata/agui-e2e/`）。⇒ **lead 写进 prompt 的路径必须先自核**；agent 的更正须逐条复核后写入报告，⛔ 不得当作「agent 不听话」。
- **agent 越出「唯一可改域」时，先判成因再判对错**：`R44-3` 改了任务书未授权的 `internal/conformance/**`，实因 (a) lead 的 prompt 路径写错、(b) 目标在定义上只能靠该域的数据交付。⇒ 裁定为**接受域例外**并写明三条理由，⛔ 不机械回退。
- ⚠️ **`git` 陈旧 `index.lock` 的归因手段**：`…/.git/worktrees/<wt>/index.lock` 存在时，先 `lsof <lock>`（**零持有者**）+ `pgrep -fl git`（无写入进程）+ 看 **大小/年龄**（0 字节 + 数十分钟 = 陈旧）；三证齐备再按 git 官方指引删除，⛔ 不盲删、⛔ 也不用 `--no-verify` 绕过。
- **唯一可信判据是文件系统事实**：TaskList 状态、派发记录、提交信息都不是判据。agent 完成 ≠ 会停；agent 终止后其未提交改动不自动入库，lead 必须代提。
- 派发前：逐项复验「待派发」表本身；文件域边界按本仓既有范式实证（`git log -- <path>`）；**多批禁改域必须构成划分**（曾出现交集无人认领）；阻塞依赖按**渲染路径**枚举（Preflight 也是阻塞面）；「在 X 处接线」前先 map 调用链（analytics 负例有独立 runner，不走共享 runner）。
- 🔴 **域划分要按「改动会拖拽谁」切，不是按「文件在哪」切**（2026-10-14 实证）：我把 `conformance/extensions/analytics.x6/**` 给 B 批、`internal/conformance/**` 给 C 批，**未预见语料扩容必然拖拽 e2e 链** ⇒ 6 条测试红（`agui_e2e_test.go:508 want 11` / `:634 fixture 11 vs manifest 17` / `agui-emit: results missing query` / `value_gate_test.go:391`），须追加收口批。⇒ **analytics 语料扩容的必连带三处**：`internal/conformance/testdata/agui-e2e/{results.json,events_all.ndjson}` + `agui_e2e_test.go` 的 corpus 计数断言；派语料批时**把这三处并入同一批的域**，或显式排一个收口批。
- 团队随会话自动清理 ⇒ prompt 自包含是硬要求；镜像锁定 `scc-acceptance-php:8.4`/`mysql:8.0`，禁 pull/build，`--pull=never`。

## 5. 提交与工作区卫生
- 三条：⛔ 不用 `git add -A`；⛔ 不用 `--amend`；⚠️ 普通 `git commit` 提交**整个索引** ⇒ 用 `git commit -m "…" -- <paths>`；新文件先 `git add` 精确路径，提交前核对暂存列恰好是本批清单。
- **本 worktree 可能有兄弟会话同时写入** ⇒ 提交必须路径限定；认不出来源的 `??` 文件先定性（采纳/留待对方/追问/安装残留）再动。
- **提交信息 ≠ 内容**：以 commit message 作「已更新 X」的证据，必须同时 `git show --stat -- <path>` 核对文件名。
- 号位先查映射表不查码表；号段留空不动就是对的，⛔ 不为「号段连续」补空位。

## 6. conformance 与闸门口径（随时间移动，⛔ 非常量）
- 引用任何 T0/T1/T2 数字必须写明：**测于哪个提交 + 取样扩展 + 单跑/聚合 + 是否带 level**。裸 `--extension` 一次只吃一个；`regress.sh conformance` 不带参数一个扩展都不跑；`regress.sh:265` 硬编码 `--level all`（不是单跑基线）；仓库根 `./scc` 是陈旧二进制 ⇒ 必须用 `regress.sh build` 产出；`regress.sh` 的 REPO_ROOT 从脚本位置向上找 go.mod ⇒ 隔离 worktree 跑回归先复制脚本进去。
- 分析法断言（`PRES-*`）必须用 `scc analytics`；`scc compile` 不跑分析轨（但 conformance 的 negative_patch 能跑到）。
- **文本 golden 通过 ≠ 产物可执行**：可执行产物轨道的判据必须包含用真 schema 执行。
  - 2026-10-14 起本仓**有**第一条这样的闸门：`internal/conformance/value_gate_test.go` —— 用 `/usr/bin/sqlite3` CLI **真执行** committed `expected/sql/<id>.sqlite.sql` 并与 committed `results.json` 逐值比对（`go.mod` **无** sqlite 驱动 ⇒ 只能用 CLI；缺 `sqlite3` 时 `t.Skip` **带可见 Reason**，非静默绿）。内置三条常驻自证（值突变 / SQL 语义突变 / 提交值比对）。
  - ⚠️ 其**已知覆盖面**（⛔ 引用它时必须连带声明）：只跑 **sqlite** 方言·`mysql` 未执行；`:from`/`:to` 按**固定窗口**绑定（见 §2 第 16 条）。
  - **新增 analytics 语料后必须重跑** `internal/conformance/testdata/agui-e2e/gen_results.py` 重生成 `results.json`（它**真执行** SQL），否则该闸门会**正确地**报「manifest N 条 vs fixture M 条」——那不是假红。

## 7. 术语与既有裁决（索引，详情见对应文档）
- v1 等价要求权威定义：`00-decisions.md:200`；「必须具备」≠「已有实现」。
- RFC-0017 舍入按 target 声明；RFC-0020 accepted；RFC-0023 BIR temporal（date/datetime）。
- 决策台账 `DECISION-JOURNAL.md`（候选全集+证据强度+可证伪判据+重开条件；owner 否决 lead 推荐的条目优先复盘）；进度权威 `PROGRESS.md`。
- 隔离 worktree 算证据；对照实验⛔ 禁 `stash+checkout`，用 `git worktree add --detach`。

## 8. 契约与消费者（owner 政策，2026-10-14 起）
- 🔴 **「成文契约但无消费者」⇒ 参考其他项目补齐消费者**（⛔ 不是删契约）。参考源优先兄弟仓 `sc-mini`（同族能力更完整的实现）与主仓 `software-compiler`。
- ⛔ **「加了字段」≠「接通」**：断言某契约「已接线」必须给出**消费点的 `文件:行号`**（谁读它、读了驱动什么）。`analytics.schema.json` 是成文契约但**无 schema 校验器消费**（`grep -l` 文件级命中 ≠ 被消费，见 §2 第 14 条）。
- ⛔ **golden 存在 ≠ 被比较**：判一个 golden 是否在门控内，必须找到**比较点的 `文件:行号`**。实测 `conformance-presentation-x6/frontend.ir.v2.yaml` **无任何测试消费**（`runner.go:739-748` 刻意不比较，登记 `GAP-011`）——同步它只是「保持诚实」，不是「门控」。
- 🔴 **`ps:*` 类切片有「四类 golden 重生成入口」**，⛔ 不是一个 `regress.sh regen v2ir` 能覆盖：`S3A3_REGEN_V2IR`（`examples/` 六样本）· `R9B1_REGEN_V2CONF`（`internal/conformance` 的三个 `conformance-*`）· `R17_REGEN_PS_NARROW`（`internal/lower/testdata/ps-narrow-list-columns`）· **x6 无任何测试写它**（须手工按编译器输出同步）。派 `ps:*` 类批时把四类都写进 prompt。
- **判别轴要数，不是闸门数要数**（§2 第 16 条再现）：`ps:emphasis` 承重突变后仅 `TestPSNarrowListColumnsGolden` 一条轴变红（`TestV2IRGolden` 不红，因 `examples/` 的 PS 无**普通列** emphasis）。

## 9. 文档卫生：`PROGRESS.md` 的拆分约定（2026-10-14 第三次拆分后）
- **约定 = 「章节号原样保留，只换承载文件」**。⛔ 从不重编号（否则 `gap.md`/`DECISION-JOURNAL.md` 等外部 `§NN` 引用全失效）。
- 现状落点：**§0–§5 + §6 轮次索引 + §67–§72** ⇒ `PROGRESS.md`；**§6–§66（R20–R47）** ⇒ `PROGRESS-ARCHIVE-R20-R47.md`；**§6–§41（R6–R17）** ⇒ `PROGRESS-ARCHIVE-R6-R17.md`；**R1–R5** ⇒ `PROGRESS-ARCHIVE-R1-R5.md`。
- ⚠️ **既有编号漂移（已知未修）**：轮次日志的 `## 6.`–`## 66.` 与 R6–R17 归档的 `## 6.`–`## 41.` **是两套互不相干的编号** ⇒ 外部引用按**语境**（轮次 R≥20 还是 R6–R17）判断落点。
- 🔬 **拆分必须做零丢失校验且用脚本断言**（⛔ 非目测）：断言「归档体 == 原文区间逐字相同」「保留段逐字相同」「原文每个 `## ` 标题在新文件或归档中可原样寻址」。
- ⚠️ **派压缩/重组类任务前必须先冻结内容**：历史上曾「先派发压缩、后追加新 §」⇒ agent 读到 lead 自己制造的意外版本（`§6.2` 记录为 lead 的**时序错误**，非 agent 读错）。
- 经验频率：约每 20 轮膨胀一次（R1–R5 → R6–R17 → R20–R47）。
