# 项目长期记忆 — software-compiler（sc-mini 整合分支）

> 规则索引，不是流水账。细节在 `.workbuddy/memory/YYYY-MM-DD.md`；与 `PROGRESS.md` §4/§5 互为镜像。**编号稳定**，外部有 `§2 第 N 条` 引用。

## 0. composer 只用腾讯云镜像（owner 2026-10-16）
`https://mirrors.cloud.tencent.com/composer/`；容器内 `COMPOSER_HOME=/tmp/ch`（`HOME` 已被 .env/cache 占用）下写 config.json：repositories 一条指向该 URL + `canonical: true`，`config.secure-http: false`。
- ⛔ 不写 `"packagist.org": false`（产物含 `sra-laravel` path repo，禁默认源会连它一起失败）。
- 其它镜像不可用：华为云（security advisory）、阿里云（过期快照）、网易（404）。
- 只加在 composer **执行点**：`scripts/field-authz-acceptance.sh:131`（`actions.x6` → `field-authz-run.sh`）；⛔ 不是 `acceptance.sh:320`；`regress.sh` 无 docker/composer。镜像锁版禁 pull/build。
- 耗时须写基线：`:130` 有 `rm -f composer.lock` ⇒ 条件「无 lock」。packagist 11m02s vs 镜像 30.5s（≈21.7×）；波动 58.6s~662s ⇒ 只引单次实测。

## 1. 最高架构原则：编译器不认识业务，也不认识 target
必问：**换 target 会变吗**（→target 词汇表）？换业务会变吗（→BIR/Pattern）？机制还是约定？
- 42 处违例清单：`reports/target-genericity-audit-2026-10-13.md`。`/api` 前缀与 `:id` 形态在 pattern 层写死（`crud.go:156`/`search.go:164`），`wire.go:610/634/668/727` 持第二份；命名配方、谓词→目标语言、SQL 骨架在 Go；v1 `render/pipeline` 是违例区。
- 正面范式：`gin.v2/target.v2.yaml` 全词汇表、`numeric.rounding` 缺省即失败、analytics `SQLVocabulary`、`routePathOf` 剥前缀。
- 改词汇表前数清**哪个 target 有哪张表**（vue.v2/vue-cap.v2 无 `storage.column_types`/`action.cel_types`）；移植 plain→cap 先 diff skeleton/overlays/registry/target.v2.yaml；「某轨通过另一轨失败」先问同路还是绕路（RB-02 绕过 `authorizeRecord`）。

## 2. 验收纪律（编号稳定，最高频返工来源）
1. 以 committed 为准；证据须是仓库文件。
2. 断言对象先确认存在；不可复现的失败记环境问题，不派修复批。
3. 测试红先问「被测物错还是测试错」——假阴性比漏检更危险。
4. 登记「已保护」前先塞垃圾；能变红才算接活。
5. 缺口第三态：`recordSkip` 带 Reason（可见+绿+可裁决）。
6. 校验函数问「声明了什么」，不复用推断路径。
7. 「N/M 通过」必给未执行数+取样全集；复现他人基线须换一条它没用的口径。
8. 「证明缺口的证据」≠「修复后目标形态」；prompt 须答「谁读它」（消费点 file:line）。
9. lead 转述 agent 结论须指出报告章节号；指不出不写文档。
10. 「闸门绿了」≠ 在管这件事：先读比较函数源码，确认断言属性=推理属性；闭集加成员须全仓搜越界探针。
11. 结论强度不超证据强度；绝对量化词是自检信号。
12. 验行号同时验版本（`git show HEAD:<file>`，⛔ 工作区，实测 `sqlgen.go` 偏 −2）；文档行号明示版本锚点。
13. 二手文档的前置条件有保质期（已实测 3 条失效）；派发前落回仓库复核并附复核提交。
14. `grep -l` 命中 ≠ 被消费：看命中性质（代码/注释/报错串）+ 消费点 file:line。
15. 注入正确 ≠ 测试正确：换变量做受控对照，并补语义突变（`<=`→`<`）；只删臂不构成承重证明。
16. 新特性判别面逐轴清点：问「这条语义的哪一轴被哪条闸门钉住」，不是数闸门（compare 基线平移只有 `analytics.json` 文本 golden 一条轴，值层 `value_gate_test.go:82-84`）。
17. 诊断码 = 族级码 + 具体消息：`PRES-066`/`PRES-064`/`PRES-046` 各覆盖一族 ⇒ 新拒绝优先复用族码（`validate.go:483`），⛔ 开新号位、⛔ 用 meaning 穷举的码（`PRES-068`=per|filter）；新号位须同改映射表，`codes.go:251` 记 `PRES-067` 故意留空禁补。裸 `error` 转结构化时 `Location` 易空（R48-A `42a5daa` 的 `measureSpecPath`）；断言须码+location 精确匹配。
18. 同名 ≠ 同载体：同名字段可能属不同层（`projection/projection.go:239/:287` 的 `col.Emphasis`/`col.Parts` 是 PS spec 类型，`DeriveV2FromPS` 不写 tir2 前端字段）⇒ 追到消费点。同族①：agent 自认「影响面未量化」⇒ 不采信。同族②：只读批的否定结论价值不打折 ⇒ 派实现批给「阶段 0 不可行即停」出口。
19. 「测试改成遍历多目标」不是机械重构：混着 target 中立断言与依赖 target 私有载体的断言，改前逐条数清（R69 #27：cap 只有布局那条红，因 `templates/vue-cap/overlays/list.vue.jet:246` 不读布局树 ⇒ 机制 vue 独有，不是漏测）。判据：红是单条且查 target 私有机制 ⇒ 停住登记（回退+`SCOPE: <target> only`+实测表），⛔ 放宽断言/改模板/per-target 期望掩掉。

## 3. 工具陷阱（grep/sed/find 是 toybox shim）
- toybox 0.8.13 BRE 不支持 `\|`/`\d`/`\>`、无 `-P`，静默返回空+exit 1（假阴性）。优先级：Grep 工具（rg）> `~/.local/bin/rg` > `grep -E`/`/usr/bin/grep`。
- 管道掩盖退出码；zsh glob 无匹配打断 `&&`（用 `;`）；`--include='*.go'` 必须加引号；`sed -i` 间歇失败 ⇒ 用 Edit。
- 「没采到」≠「不存在」：否定结论须两种手段复验；grep 片段不单独作语义证据。
- 凡 `head`/`-m` 截断的检索，输出不得作否定结论依据（实测把截断读成零命中，`SQLParam` 实际在 `sqlgen.go:129`）⇒ 去截断重跑并报命中总数。

## 4. 并行与 agent 环境
- 并行上限 3 个代码 agent（过多触发全端口 SIGTERM）；「启动即死/137/空输出」换执行通道，⛔ 就地重试。
- agent 会纠正 lead 的 prompt 笔误 ⇒ lead 写进 prompt 的路径先自核；更正逐条复核后写入报告。
- agent 越出唯一可改域先判成因（R44-3 实因 lead 路径写错 ⇒ 接受域例外并写理由），⛔ 机械回退。
- 陈旧 `index.lock` 三证（lsof 零持有者 + 无写入进程 + 0 字节/数十分钟）齐备后才删，⛔ 盲删、⛔ `--no-verify`。
- 唯一可信判据是文件系统事实：TaskList/提交信息都不是；agent 终止后未提交改动须 lead 代提。
- 派发前复验「待派发」表；域边界按 `git log -- <path>` 实证；多批禁改域须构成划分；阻塞依赖按渲染路径枚举。
- 域划分按「改动会拖拽谁」切：analytics 语料扩容必连带 `internal/conformance/testdata/agui-e2e/{results.json,events_all.ndjson}` + `agui_e2e_test.go` corpus 计数（拆两批曾致 6 条红）。
- 团队随会话清理 ⇒ prompt 自包含；镜像 `scc-acceptance-php:8.4`/`mysql:8.0`，禁 pull/build，`--pull=never`。

## 5. 提交与工作区卫生
- ⛔ `git add -A`；⛔ `--amend`；普通 commit 提交整个索引 ⇒ `git commit -m "…" -- <paths>`，新文件先精确 `git add`，提交前核对暂存列 = 本批清单。
- 🔴 pathspec 须**同时含新增与修改路径**：`git commit -- <pathspec>` 只提交 pathspec 命中项，已 `git add` 但不在其内的新文件**静默留在暂存区**（实测 `f8ee6fc` 漏掉 6 个新文件 ⇒ 提交信息描述了下一提交才出现的文件，且 `--amend` 禁用无法补救，只能拆第二次提交）。
- 可能有兄弟会话同时写入 ⇒ 提交必须路径限定；认不出的 `??` 先定性再动。
- 提交信息 ≠ 内容：引用须配 `git show --stat -- <path>`。
- 号位先查映射表；号段留空不动，⛔ 为连续补位。

## 6. conformance 与闸门口径（非常量）
- 引用 T0/T1/T2 数字须写：测于哪个提交+取样扩展+单跑/聚合+是否带 level。裸 `--extension` 只吃一个；`regress.sh conformance` 不带参数一个不跑；`regress.sh:265` 硬编码 `--level all`；根 `./scc` 陈旧 ⇒ 用 `regress.sh build` 产物（脚本在 `.workbuddy/skills/scc-lowcost-regress/scripts/`，本 worktree 无 `scripts/regress.sh`；日志 `/tmp/scc-regress/<worktree>-<uid>/log-<pid>/`）。
- `PRES-*` 断言必须 `scc analytics`；`scc compile` 不跑分析轨（negative_patch 能跑到）。
- 文本 golden 通过 ≠ 可执行：`internal/conformance/value_gate_test.go` 用 `/usr/bin/sqlite3` CLI 真执行并逐值比对（无 sqlite 驱动；缺 CLI 时 `t.Skip` 带 Reason）；覆盖面：只 sqlite、mysql 未执行、`:from`/`:to` 固定窗口（§2-16）。
- 新增 analytics 语料后必跑 `internal/conformance/testdata/agui-e2e/gen_results.py`，否则闸门正确地报「manifest N vs fixture M」。
- 🔴 T2 `ready_url` 前缀不得写字面量（`awaitReady` 只要求任意状态 ⇒ 写死 `/api` 时迁 `/v1` 仍绿）；用 `{{ .APIPrefix }}`，展开取 `Target.TransportURL("")`（`targetruntime.go` 的 `expandWith`/`apiPrefix`），归一只在 `internal/render/v2/target.go:299`。gin `/healthz` 特例。见 `reports/P3-ready-url.md`。

## 7. 术语与既有裁决（索引）
- v1 等价权威定义 `00-decisions.md:200`；「必须具备」≠「已有实现」。RFC-0017 舍入按 target；RFC-0020 accepted；RFC-0023 BIR temporal。
- 台账 `DECISION-JOURNAL.md`（证据强度+可证伪判据+重开条件）；进度权威 `PROGRESS.md`。
- 隔离 worktree 算证据；对照实验⛔ `stash+checkout`，用 `git worktree add --detach`。

## 8. 契约与消费者（owner 政策 2026-10-14）
- 成文契约无消费者 ⇒ 参考兄弟仓 `sc-mini`/主仓补齐消费者，⛔ 不删契约（R52 闭环：`PRES-069` + `cmd/agui-emit` 消费 `compare_of`）。
- 「加了字段」≠ 接通、「golden 存在」≠ 被比较：都须给消费点/比较点 file:line（`GAP-011` 已由 R53 `3e4a046` 补比较；「`x6.frontend_projection` 该对 v1 还是 v2」未决）。
- 模板文件 ≠ 视图模型（R53 实测，R54 `e17cf7b` 部分补齐）：IR 轴✅、视图模型轴✅（合成 fixture）、真实模板轴⚠️仅 `ps:blocks`/`ps:compose`（`TestRenderRealTemplate{BlocksPanel,ComposeColumnCell}`），stats/breakdowns/derive/地址列 `cell:` 仍无。⇒ 必追问门的是哪一轴、覆盖哪几条分支。
- `ps:*` golden 三类重生成入口：`S3A3_REGEN_V2IR`（`internal/compile/testdata/v2ir/**`，7 样本）、`R9B1_REGEN_V2CONF`（3 个 `conformance-*`）、`R17_REGEN_PS_NARROW`（`internal/lower/testdata/ps-narrow-list-columns`）。派 `ps:*` 批三个都写进 prompt。
- PS 额外页面（2026-10-18）：form 视图带 `path`+`api`（成对必填，`api`=APICap.Name，端点存在性仍归 `WIRE-001`）= 一条附加页；无 `path` 保持叠加。实现 `presentation.projectPagesV2` + `viewForPage`（先精确 path、再退无 path 的同 (entity,kind)）。文件名靠 `{{ .Stem }}`（默认页 `Stem=""`，crm 两轨逐字节不变）。`mode: edit` 已放行、先到先得（`EditPath` 取 IR 第一张 edit 页；列表不加第二入口）。额外页 `fields` 取值域是模式页原字段集（`patternFormFields` 叠加前抓拍）。边界：无菜单项，`path` 仅 form 视图。见 `reports/PS-extra-page.md`、`PS-extra-edit-page.md`。

## 9. PROGRESS.md 拆分约定
- 章节号原样保留、只换承载文件，⛔ 重编号（外部 `§NN` 引用会失效）。落点：§0–§5+§6 轮次索引+§67 后 ⇒ 主文件；§6–§66（R20–R47）/§6–§41（R6–R17）/R1–R5 ⇒ 三个归档。⛔ 新会话不读归档。
- 已知漂移：轮次日志 `## 6.`–`## 66.` 与 R6–R17 归档 `## 6.`–`## 41.` 是两套编号 ⇒ 按语境判落点。
- 拆分须脚本断言零丢失（归档体/保留段逐字相同、标题可寻址）；派压缩任务前先冻结内容。约每 20 轮膨胀一次。

## 10. 文档治理（2026-10-21 落地）
- 写法规范 `docs/governance/doc-style.md`（⛔ 不是 `docs/doc-style.md`；它自指的豁免路径就是 governance 下）。分类权威 `docs/DOC-MAP.md`（新建，glob→类别 + `yaml` 机器块，镜像 §2 表格，两者 MUST 同改）。
- 校验：`python3 scripts/doc-style-lint.py`（R1 头部/R2 状态值/R3 禁用词/R4 S1/R5 链接）；`--write-baseline` 只在**有意接受新债**时跑，⛔ 不要为了让红变绿就重写基线。规则有效性用 `scripts/doc-style-lint-probe.py`（8 探针）证明，⛔ 只跑 lint 不报错 ≠ 规则受保护。
- 棘轮是**计数级**：同 (rule,path) 超出基线计数即红；改判据前先看 `main()` 里 `seen` 那段。
- ⛔ lint 与 probe **不可并发执行**：探针临时文件 `spec/_lintprobe.md` 会被扫描窗口捕获，产出「新增 1 处」假红。
- 存量 579 处（2026-10-21 口径）：R1 535（D 398 / E 74 / A 57 / GOV 6）、R3 31、R4 13；R2/R5 为 0。D 类 398 按 §8 冻结**不回填**；B 类 30 个已于本轮清零。
- 补头部时 `As-of` MUST 取 `git log -1 --date=short --format=%ad -- <path>`，⛔ 不取回填日（等于伪造复核日）。
- DOC-MAP 规则顺序有硬约束：**B 必须排在 D、E 之后**，否则 `pattern-review-*`（D）与 `schema-prep-open-questions`（E）被 B 吞掉；脚本 `SELF_TEST` 会拒绝运行。
- 误报优先在**检测器**侧修（`S1_PRECEDE_BLOCK` 处理 操作+出现 / 写入|写进+行为，`S1_FOLLOW_BLOCK` 处理 作出+的），⛔ 不要在语料上加 `lint:ignore` 掩盖。
- 本仓与主仓差异：`output/`（不是 `outputs/`）、无 `docs/PATTERN_PROGRESS.md`；主仓 `governance/` 三件套是**未提交**的本地文件，别假设 git 里有。
- 迁移注意：`doc-style.md` §1/§4 依据是主仓 audit 的**时点快照**，其 §8「已加 Doc-status 头」对本仓不成立。
