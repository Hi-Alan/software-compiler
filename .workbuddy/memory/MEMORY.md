# 项目长期记忆 — software-compiler（sc-mini 整合分支）

> **规则索引，不是流水账**：实测细节在 `.workbuddy/memory/YYYY-MM-DD.md`；与 `PROGRESS.md` §4（纪律速查）/§5（十五条判据）互为镜像。

## 0. 环境约定：composer 国内镜像（owner 2026-10-16 定，本仓唯一选定的镜像源）
**固定用腾讯云：`https://mirrors.cloud.tencent.com/composer/`**，以后 composer 安装一律走它。

**用法**（容器内跑 composer 时，写一份 `COMPOSER_HOME` 下的 config.json）：
```json
{"config":{"secure-http":false},"repositories":[{"type":"composer","url":"https://mirrors.cloud.tencent.com/composer/","canonical":true}]}
```
配`COMPOSER_HOME=/tmp/ch`（容器内可写目录），`HOME` 已被 `.env`/cache 占用不要复用。

**实测筛选结论（勿再重复试错）**：
| 镜像 | `cel-php 2.0.0` 元数据 | 完整安装 | 耗时 |
|---|---|---|---|
| **腾讯云 `mirrors.cloud.tencent.com/composer/`** | ✅ 有 | ✅ PASS（40 包，脚本跑到底） | **20.9s / 22.4s** |
| 华为云 `mirrors.huaweicloud.com/repository/php/` | ✅ 有 | ❌ FAIL（security advisory 阻断） | 2:55 |
| 阿里云 `mirrors.aliyun.com/composer/` | ❌ **过期快照**（只有 dev 版） | ❌ FAIL（canonical 抢优先级，`could not be resolved`） | — |
| 网易 `mirrors.163.com/composer/` | HTTP 404 | — | — |

⛔ **不要写 `"packagist.org": false`**：产物含 `sra-laravel` path repository，禁默认源会连path 源一起解析失败（实测 5.2s FAIL）。**只加镜像、不禁默认源。**

🔴 **镜像只能加在 composer 执行点，不能改镜像**：`scc-acceptance-php:8.4` 锁版禁 pull/build。
composer 的真实执行点是 **`scripts/field-authz-acceptance.sh:131`**（`actions.x6` 走
`scripts/field-authz-run.sh` → 此文件），**不是** `scripts/acceptance.sh:320`
（那是另一条链路）。⛔ `regress.sh` 里没有 docker/composer 字样，别在那里找。

⚠️ **引用耗时数字须写明基线条件**：`field-authz-acceptance.sh:130` 有 `rm -f composer.lock`
（因 path repository，lock 不认它），故**真实条件是「无 lock」**。同条件基线（packagist 直连）
后台实测 **11m02s**，腾讯云镜像 **30.5s** ⇒ **约 21.7 倍**，端到端 field-authz 11 项断言全 PASS。
同条件曾出现 58.6s 与 662s 两次巨大差异（网络波动大）⇒ **只引用单次实测值，不要引用历史好值。**

## 1. 最高架构原则：编译器不认识业务，也不认识 target
决策前必问：**换 target 会变吗**（→target 词汇表）？换业务会变吗（→BIR/Pattern）？是**机制**（→编译器）还是**约定**（→target）？
- 系统性违例清单（42 处：阻塞 6/重要 18/次要 18）：`reports/target-genericity-audit-2026-10-13.md`。核心：`/api` 前缀与 `:id` 形态在 pattern 层写死（`crud.go:156`/`search.go:164`）且 `wire.go:610/634/668/727` 持第二份；命名/类名配方、谓词→目标语言编译、SQL 骨架在 Go；v1 管道 `render/pipeline` 是系统性违例区。
- 正面范式：`gin.v2/target.v2.yaml` 全词汇表（「IR fact this file cannot spell is a build failure」）、`numeric.rounding` 缺省即加载失败、analytics `SQLVocabulary` 注入、`routePathOf` 数据推导剥离前缀。
- 改词汇表前先数清**哪个 target 有哪张表**（vue.v2/vue-cap.v2 无 `storage.column_types`/`action.cel_types`）；移植 plain→cap 前 diff 两边 skeleton/overlays/registry/target.v2.yaml；「某轨通过另一轨失败」先问**同一条路还是绕路**（RB-02 曾绕 `authorizeRecord`）。

## 2. 验收纪律（最高频返工来源）
1. **以 committed 为准**；证据须是仓库文件，不是 `/tmp` 脚本。
2. 断言某对象先确认存在；不可复现的失败记环境问题，不派修复批。
3. 测试红先问「被测物错还是测试错」（已撞出 3 处测试数据写错的红）——假阴性比漏检更危险。
4. 登记「已保护」前先塞垃圾；**只有能变红才算接活**。
5. 缺口有第三态：`recordSkip` 带 Reason（可见+绿+可裁决）。
6. 校验函数问「声明了什么」而非「解析出什么意图」；校验路径不得复用推断路径。
7. 「N/M 通过」必给**未执行数+取样全集**；**复现他人基线必须换一条它没用的口径**。
8. 「证明缺口的证据」≠「修复后目标形态」，不可互写；prompt 形态规定须能回答「**谁读它**」（消费点 file:line）。
9. lead 转述 agent 结论必须指出**报告章节号**；指不出不写文档。
10. **「闸门绿了」≠ 在管这件事**：给结论前读比较函数源码，确认「断言属性 = 推理属性」。给闭集加成员须全仓搜「越界探针」使用点，并问既有门控是否覆盖新成员。
11. **结论强度不超证据强度**：绝对量化词（都/必然/所有）是自检信号；静态阅读只支持「可能/倾向」。
12. **验行号同时验版本**：核对 `文件:行号` 必须 `git show HEAD:<file> | grep -n`，⛔ 不读工作区（在途 agent 改该文件时行号整体偏移，实测 `sqlgen.go` 偏 −2）。文档行号须**明示版本锚点**。
13. **二手文档的「前置条件」有保质期**：转述的「本仓无 X」「需先裁 Y」派发前须落回仓库事实复核并附**复核提交**（已实测 3 条失效）。**当时正确 ≠ 今天正确。**
14. **`grep -l` 文件级命中 ≠ 被消费**：判 artifact 是否被消费须看**命中性质**（代码/注释/报错串）并给**消费点 `文件:行号`**（实测 `analytics.schema.json` 无校验器消费，命中全在注释与 `fmt.Sprintf` 串）。
15. **注入正确 ≠ 测试正确**：verifier 必须**换变量**做受控对照，并补一层**语义突变**（`<=`→`<`，SQL 仍合法）——后者才检验「闸门绿但产物坏」；只「删臂」不构成承重证明。
16. 🔴 **新特性的判别面须逐轴清点**：不问「有闸门吗」，问「**这条语义的哪一轴被哪条闸门钉住**」。实测 compare 基线平移只有 `analytics.json` 文本 golden 一条轴（值层 `value_gate_test.go:82-84` 逐字「for every query regardless of the manifest's `bound` anchor」）⇒ **判别轴要数，不是闸门数要数**。
17. **诊断码粒度 = 族级码 + 具体消息**：`PRES-066` 覆盖 duration 8 条、`PRES-064` 覆盖 per 5 条、`PRES-046` 覆盖 compare 全部 ⇒ 同族新拒绝**优先复用族码**（`validate.go:483` 逐字「reused rather than duplicated … cannot drift」）；⛔ 不开新号位；⛔ 不用 meaning 已穷举的码装新情形（`PRES-068` 穷举 per|filter）。新增号位须同改映射表，`codes.go:251` 记 `PRES-067` **故意留空禁补**。残留：裸 `error` 改结构化诊断时 `Location` 易留空 ⇒ R48-A（`42a5daa`）新增 `measureSpecPath` 修复（重建校验期同款路径，⛔ 不自创第二套语法）；断言须**码 + location 精确匹配**。
18. 🔴 **「同名 ≠ 同载体」**：判「X 侧有无载体」时同名字段可能属**不同层**。实测 `projection/projection.go:239/:287` 的 `col.Emphasis`/`col.Parts` 是 **PS spec 类型**，`DeriveV2FromPS` 返回**后端读形状**、不写任何 tir2 前端字段 ⇒ 必须**追到消费点**（产物/模板/golden），⛔ 不凭同名字段或注释下结论。
   - 同族①：agent 报「X 会使能力回归」类影响面判断，若它**自己**把「影响面未量化」列入未完成项 ⇒ **不得采信**，派回量化。
   - 同族②：**只读批的「否定结论」价值不打折** ⇒ 派实现批时给「**阶段 0 不可行即停**」出口，最省 token。
19. 🔴 **「把测试改成遍历多目标」不是机械重构**：一条测试里常混着 target 中立断言与**依赖 target 私有载体**的断言，改前逐条数清。实测 R69 #27：`TestRenderRealTemplateRefusedBlocksLeaveNoRegion` 遍历 `{vue,vue-cap}` 后 cap 只在第 4 条（布局载体仍到页）红，前三条拒绝断言全过 ⇒ 根因是 `templates/vue-cap/overlays/list.vue.jet:246` 只有 `{{- if .Filters }}`、**cap 不读布局树**，区域由 shape 驱动 ⇒ 被测机制 vue 独有，**不是漏测**。判据：红若是单条且该条恰好查 target 私有机制 ⇒ 停住登记（回退 + 注释写 `SCOPE: <target> only` + 实测表），⛔ 不放宽断言、⛔ 不改模板、⛔ 用 per-target 期望悄悄掩掉。

## 3. 工具陷阱（本机 shell 的 grep/sed/find 是 toybox shim）
- toybox 0.8.13 BRE 不支持 `\|`/`\d`/`\>`，无 `-P`，**静默返回空 + exit 1（假阴性）**。优先级：① Grep 工具（rg）② `~/.local/bin/rg` ③ shell 加 `-E` 或 `/usr/bin/grep`。`git grep` 不支持 `\b`。
- 管道掩盖退出码；zsh glob 无匹配打断 `&&` 链 ⇒ 用 `;` 或 `if/then/fi`；zsh 下 `--include='*.go'` 必须加引号；`sed -i` 间歇失败 ⇒ 用 Edit 工具。
- **「没采到」≠「不存在」**：否定性结论须两种独立手段复验；grep 片段不得单独作语义证据（引 if/switch 内行为须带分支条件上下文）。
- 🔴 **凡以 `head`/`-m` 截断的检索，其输出不得作否定性结论依据**（实测把「被后续命中截断」读成「全目录零命中」，据此写下「无运行期参数设施」——实为假阴性，`SQLParam` 就在 `sqlgen.go:129`）。⇒ 必须**去截断重跑并报命中总数**，且**先检索既有登记**。

## 4. 并行与 agent 环境
- **并行上限 3 个代码 agent**（过多触发本机 shell 全端口 SIGTERM）。「启动即死/137/空输出」先**换执行通道**（后台/分片），⛔ 不就地重试。
- **agent 会纠正 lead 的 prompt 笔误**（3 批中 2 批各纠正 1–2 处）⇒ **lead 写进 prompt 的路径必须先自核**；agent 更正须逐条复核后写入报告。
- **agent 越出「唯一可改域」先判成因再判对错**：`R44-3` 越出实因 lead 路径写错 + 目标只能靠该域交付 ⇒ 裁定**接受域例外**并写理由，⛔ 不机械回退。
- ⚠️ **陈旧 `index.lock` 归因三证**：`lsof`（零持有者）+`pgrep -fl git`（无写入进程）+大小/年龄（0 字节+数十分钟）⇒ 齐备后按 git 官方指引删除，⛔ 不盲删、⛔ 不用 `--no-verify`。
- **唯一可信判据是文件系统事实**：TaskList 状态/派发记录/提交信息都不是判据。agent 完成 ≠ 会停；agent 终止后未提交改动不自动入库，lead 必须代提。
- 派发前：逐项复验「待派发」表；文件域边界按 `git log -- <path>` 实证；**多批禁改域必须构成划分**；阻塞依赖按**渲染路径**枚举（Preflight 也是阻塞面）；接线前先 map 调用链。
- 🔴 **域划分按「改动会拖拽谁」切，不按「文件在哪」切**：实测把 analytics 语料给一批、`internal/conformance/**` 给另一批，未预见语料扩容必拖拽 e2e 链 ⇒ 6 条红。⇒ **analytics 语料扩容必连带三处**：`internal/conformance/testdata/agui-e2e/{results.json,events_all.ndjson}` + `agui_e2e_test.go` corpus 计数断言 ⇒ 并入同批域或显式排收口批。
- 团队随会话自动清理 ⇒ prompt 自包含是硬要求；镜像锁定 `scc-acceptance-php:8.4`/`mysql:8.0`，禁 pull/build，`--pull=never`。

## 5. 提交与工作区卫生
- 三条：⛔ 不用 `git add -A`；⛔ 不用 `--amend`；⚠️ 普通 `git commit` 提交**整个索引** ⇒ 用 `git commit -m "…" -- <paths>`；新文件先 `git add` 精确路径，提交前核对暂存列恰好是本批清单。
- **本 worktree 可能有兄弟会话同时写入** ⇒ 提交必须路径限定；认不出源头的 `??` 先定性（采纳/留待对方/追问/安装残留）再动。
- **提交信息 ≠ 内容**：以 commit message 作「已更新 X」的证据须同时 `git show --stat -- <path>` 核对文件名。
- 号位先查映射表不查码表；号段留空不动就是对的，⛔ 不为「号段连续」补空位。

## 6. conformance 与闸门口径（随时间移动，⛔ 非常量）
- 引用任何 T0/T1/T2 数字必须写明：**测于哪个提交 + 取样扩展 + 单跑/聚合 + 是否带 level**。裸 `--extension` 一次只吃一个；`regress.sh conformance` 不带参数一个扩展都不跑；`regress.sh:265` 硬编码 `--level all`；仓库根 `./scc` 是陈旧二进制 ⇒ 必须用 `regress.sh build` 产物；`regress.sh` 的 REPO_ROOT 从脚本位置向上找 go.mod。
- 分析法断言（`PRES-*`）必须用 `scc analytics`；`scc compile` 不跑分析轨（但 conformance 的 negative_patch 能跑到）。
- **文本 golden 通过 ≠ 产物可执行**：本仓第一条闸门 = `internal/conformance/value_gate_test.go`（用 `/usr/bin/sqlite3` CLI **真执行** committed SQL 并与 committed `results.json` 逐值比对；`go.mod` 无 sqlite 驱动 ⇒ 只能用 CLI；缺 `sqlite3` 时 `t.Skip` **带可见 Reason**；内置三条常驻自证）。
  - ⚠️ **已知覆盖面**（引用时必须连带声明）：只跑 **sqlite** 方言、`mysql` 未执行；`:from`/`:to` 按**固定窗口**绑定（见 §2 第 16 条）。
  - **新增 analytics 语料后必须重跑** `internal/conformance/testdata/agui-e2e/gen_results.py`，否则该闸门会**正确地**报「manifest N 条 vs fixture M 条」——不是假红。

## 7. 术语与既有裁决（索引）
- v1 等价要求权威定义：`00-decisions.md:200`；「必须具备」≠「已有实现」。
- RFC-0017 舍入按 target 声明；RFC-0020 accepted；RFC-0023 BIR temporal。
- 决策台账 `DECISION-JOURNAL.md`（候选全集+证据强度+可证伪判据+重开条件；owner 否决 lead 推荐的条目优先复盘）；进度权威 `PROGRESS.md`。
- 隔离 worktree 算证据；对照实验⛔ 禁 `stash+checkout`，用 `git worktree add --detach`。

## 8. 契约与消费者（owner 政策，2026-10-14 起）
- 🔴 **「成文契约但无消费者」⇒ 参考其他项目补齐消费者**（⛔ 不是删契约）。参考源优先兄弟仓 `sc-mini` 与主仓 `software-compiler`。首案已闭环（`R52`：`PRES-069` 转正 + `cmd/agui-emit` 消费 `compare_of`）。
- ⛔ **「加了字段」≠「接通」**：断言契约「已接线」须给**消费点 `文件:行号`**。
- ⛔ **golden 存在 ≠ 被比较**：判 golden 是否在门控内须找到**比较点 `文件:行号`**（实测 `conformance-presentation-x6` 的 v2 三产物曾**零消费者**，共 `GAP-011`；**R53 `3e4a046` 已补上比较** ⇒ 只关了「被比较」这一半，「`x6.frontend_projection` 该对 v1 还是 v2 golden」**仍未决**）。
- ⛔ **模板文件 ≠ 视图模型**（R53 实测 · **R54 `e17cf7b` 部分补齐**）：**IR 轴** ✅ 有门控 · **视图模型轴** ✅ 有门控（但用**合成 fixture 模板**）· **真实模板轴** ⚠️ **仅 `ps:blocks`/`ps:compose` 两分支**有门控（`TestRenderRealTemplate{BlocksPanel,ComposeColumnCell}` 穿真实 `templates/vue.v2`+`vue-cap.v2`；其余分支 stats/breakdowns/derive/地址列 `cell:` **仍无**）。⇒ 见「渲染轴已上门控」必追问：**门的是视图模型还是真实模板、覆盖了哪几条分支**。
- 🔴 **`ps:*` 类切片有「三类 golden 重生成入口」**（⛔ 原为**四类**；R53 `3e4a046` 把孤儿 x6 golden 并入 `TestV2IRGolden` ⇒ **已无「无任何测试写的 golden」**）：`S3A3_REGEN_V2IR`（`internal/compile/testdata/v2ir/**`，现 **7 样本**）·`R9B1_REGEN_V2CONF`（`internal/conformance` 的 3 个 `conformance-*`）·`R17_REGEN_PS_NARROW`（`internal/lower/testdata/ps-narrow-list-columns`）。派 `ps:*` 批时三类都写进 prompt。

## 9. 文档卫生：`PROGRESS.md` 拆分约定
- **约定 = 「章节号原样保留，只换承载文件」**，⛔ 从不重编号（否则外部 `§NN` 引用全失效）。
- 落点：**§0–§5 + §6 轮次索引 + §67 以后** ⇒ `PROGRESS.md`；**§6–§66（R20–R47）** ⇒ `PROGRESS-ARCHIVE-R20-R47.md`；**§6–§41（R6–R17）** ⇒ `PROGRESS-ARCHIVE-R6-R17.md`；**R1–R5** ⇒ `PROGRESS-ARCHIVE-R1-R5.md`。⛔ 新会话不读归档。
- ⚠️ **既有编号漂移（已知未修）**：轮次日志 `## 6.`–`## 66.` 与 R6–R17 归档 `## 6.`–`## 41.` 是**两套互不相干的编号** ⇒ 按语境判落点。
- 🔬 拆分必须零丢失校验且**用脚本断言**（⛔ 非目测）：归档体 == 原文区间逐字相同；保留段逐字相同；原文每个 `## ` 标题可原样寻址。
- ⚠️ 派压缩/重组类任务前必须先**冻结内容**。经验频率：约每 20 轮膨胀一次。
