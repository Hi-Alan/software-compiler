# 项目长期记忆 — software-compiler（sc-mini 整合分支）

> 记录跨任务有效的项目约定。一次性发现写入 `YYYY-MM-DD.md`。

---

## 最高优先架构原则：编译器不认识业务，也不认识 target

**本项目最高优先级设计约束。** 任何涉及「具体业务语义」或「某个 target 具体实现」的决定，
都**不应在编译器里决定或固化**。

### 判据（决策前必问）

| 问题 | 若答案… |
|---|---|
| 换个target 会变吗？ | 会 → 归 target 词汇表（`target.yaml` / overlay 注册表） |
| 换个业务类型会变吗？ | 会 → 归 BIR 声明或 Pattern 参数 |
| 它是**机制**还是**约定**？ | 约定（路径怎么拼、键叫什么）→ 归 target；机制（如何合并/校验）→ 归编译器 |

### 机制支撑（三条代码事实使「target 自决」天然可行）

| 事实 | 位置 |
|---|---|
| `ExpandPass(doc, reg)` **不接收 target** | `internal/pass/expand.go:14` |
| `EndpointCap` 自称"**portable** backend access surface" | `internal/capir/types.go:653` |
| 渲染期逐字搬运 CapIR（`Path: ep.Path`）⇒形态决策点正在 target 边界上 | `internal/render/pipeline/crud_backend.go:98` |

### 已知违反点（全部归 S3b/S6b）

1. Laravel `/api/` 前缀写死在 Pattern Expand — `internal/pattern/crud.go:44`
2. 斜杠形态在 Pattern 内四处各自硬编码 — `crud.go:37/48/56`、`search.go:135-149`
3. Laravel 文件种类/路径写死在 Go — `internal/render/pipeline/crud_backend.go`
4. PHP 字面量在 Go 里拼装 — `internal/render/pipeline/crud_backend_vm.go:176-191`
5. i18n 数据实际存储方式 — 待 S6b 查实

1/2 的根因：`resourcePath()`（`internal/pattern/naming.go:44`）只返回 `pluralize(toSnake(name))`
= `invoices`（无斜杠）。**这不是疏忽，是业务层拿不到 target 信息的必然结果** ⇒
修法必须是「把决定移交」，不是在 Pattern 里换个拼法。

本原则是 `00-decisions.md` §1 D-target / D-bir 两条已裁决策的**判据化**，不新增决策。

---

## 移植 plain 能力到 cap 前，先 diff 骨架与 overlay 清单

`laravel-cap` 的骨架/模板是**按需长出**的：凡 plain 有而 cap 没有的能力，
**第一次真正需要时都会以「Class not found / 产物致命错误」暴露**。已实测三例：

| 缺件 | 暴露形式 | 修于 |
|---|---|---|
| `ValidationException` import | 每个 create HTTP 500 | `8c49c72` |
| `users.tenant_id` 的**写值**装配 | 分区注入 422（列在、从不写值） | `58c274d` |
| `CelEvaluator::evaluateBool` | 闸门依赖它 ⇒ 产物 PHP 致命错误 | cap 闸门批 |

⇒ **判据：把 plain 的某个能力移植到 cap 时，先 diff 两边的 `skeleton/` 与
`overlays/` 清单 + `registry.yaml` + `target.v2.yaml` 的 `paths`，把缺件一次补齐**，
不要等运行时报错——三例全是运行期才暴露的。

**同源教训（cap 的等价性不能靠数字判断）**：cap 上 `RB-02` 曾「通过」，
但那是 `update` 不调闸门、落到 `authorizeRecord`(Policy) 绕路所得。
⇒ **判据：看到「某轨通过了另一轨失败的场景」，先问「它是靠同一条路通过的，还是绕路了」。**
现象相同，可能是**缺了机制却偶然对上了码**。cap 在带分区应用上更曾 100% 不可用，
而所有闸门都没发现——因为唯一的 cap 条目跑的是无分区的 `crm` 样例。

---

## 验收纪律（本项目最高频返工来源）

### 1. 验收一律以 committed 内容为准

摘要里的「已证伪 / 三条全绿 / 塞垃圾转红」**一律当作待证声明**。用 Glob/Grep/Read 在**工作区**
实查一遍；找不到就问「在哪个文件」，不推断它不存在。
**凡结论要写进报告当依据，其证据必须是仓库里的文件**，不是 `/tmp` 脚本。

成因（多次实际发生，非诚信问题）：本机并发极重时 shell 连续 SIGTERM 约 5 小时，
所有 agent 改用 `git archive HEAD` 的 `/tmp` 隔离副本验证（**该做法本身完全正确**），
但**副本里的探针没回迁入库** ⇒ 结论正确、证据不在仓库 ⇒ **等于没有回归保护**。

### 2. 断言里出现「某检查/某函数/某行」时，先确认它存在

`grep` 一次成本极低。查不存在的对象 ⇒ 后续全部推理建立在空中楼阁上。
**lead 的断言被 agent 实测推翻三次**（2026-10-10 R3 全在同一轮内）：

| # | lead 的断言 | 实测 | 错因 |
|---|---|---|---|
| 1 | 基线数字是「manifest+25」⇒有 25 条未执行 | agent 撤回：公式漏两项 | 拿 4 样本成立的公式当普适规律 |
| 2 | 某T1 红了 ⇒ 缺依赖 | 聚合 **PASS（T0 179/T1 3/T2 13）** | 把不可复现的失败当真缺陷 |
| 3 | 建议加 `"^3"` 依赖 | lock 里**已有 2.4.28**（传递依赖）；加 `^3` 实测 **ETARGET**，把绿灯改红 | **检查 id 写错了**（该 id 属另一扩展） |

推广：① 先确认对象存在；②「某文件缺少 X」不等于缺陷（可能是 lock 传递依赖），
判据是「跑起来坏不坏」；③ **给修法前先问「这个改动会不会把现在能跑的东西弄坏」**；
④ 不可复现的失败先记为环境问题，不派修复批（本项目 npm/tdesign 间歇故障累计 4 次）。

### 3. 任何测试红，先问「被测物的错还是测试的错」

判据：**换一组等价的合法输入还红不红**——仍红才指向被测物。
`s7a-1` 曾撞出三处**测试数据写错**产生的红（撞 `PAT-RPT-007/026/011`），
**看起来与真缺陷完全一样**。⇒ **假阴性比漏检更危险，因为它主动把人带错方向。**

### 4. 登记任何「已保护」之前：往里塞垃圾，看闸门是否变红

**从未被比较的 golden / 断言 / 守卫，比没有它更危险**——让人误以为该路径有回归保护。

已实测：`conformance/level-2/procurement/expected/backend.ir.yaml` 从未被比较，
追加一行垃圾后 conformance 仍 exit=0，而 `spec/02-kernel.md:353` 还把它列为 RFC-0015 的 Test 证据。

⇒ 推广：**新增扩展/断言/闸门后必须回答「它现在会红吗」**。只有能变红的东西才算接活。
（「绿而空的闸门」比不交付更坏：`s7a-1` 的 `analytics.x6` 注册后实际跑 0 项却显示绿，它主动撤销了注册。）

### 5. 缺口有第三个状态：红/绿/skipped

| 方案 | 缺口可见 | 闸门 | S3d 判据可裁决 |
|---|---|---|---|
| 永久红 | ✅ | ❌ 永久红 | ❌ 红 ≠ 未执行 |
| 静默跳过 | ❌ 藏了 | ✅ 绿 | ❌ 看起来像已执行 |
| **`recordSkip` 带 Reason** | ✅ | ✅ 绿 | ✅ 零/非零skipped 可区分 |

`internal/conformance/targetlayer.go:32-41` 注释原文：skip 是「因环境缺所声明之物而未执行」，
**既不是通过也不是失败**。
⇒ **红**只用于确实是实现缺陷的情形；若失败源于**先于本批的、环境性的**缺陷，
记成红等于**谎报一次回归**。**遇到此类两难先查既有机制，别急着造二选一。**
且 skip 让缺口**自动闭合**：缺陷修好后 recordSkip 消失、断言转绿。

### 6. 断言与「缺陷修复批」耦合时必须写两态

`gin-guard` 修 `handler.go.jet:259` 的瞬间，`gate-vocab` 那条 skip 会消失、断言转绿。
若断言写死 `Reason contains "tir2.Guard"`，**缺陷一修好它就恒红，而红的原因是「被修好了」**——
比恒真更难查。⇒ 写两态：`if skip 被记录 { 校验其字段 } else { 校验检查真的执行并通过 }`，
并在报告写明「两个分支都正常」。

### 7. 语义变更后必须回头审计同批写下的测试

`action_gate_vocab_test.go:46-55` 在实现从「返回 error」改成「`recordSkip`+`return nil`」后
变成**恒真测试**：`if err == nil { return }` 使它无论 skip 判定对错都通过，注释语义也反了。
⇒ **改了行为契约，就要回头看本批写的测试是否还在测旧契约**，否则它们是永不失败的摆设。

### 8. 校验函数问的是「声明了什么」，不是「解析出什么意图」

分析轨校验里 `RequireInherit()` 遇 link 返回 false，于是「声明了 inherit 又带 link」这个
**唯一该报错的 case 被自己抹掉了**——因为该方法在**推断意图**而非核对声明。
⇒拆成两个函数：一个推断（供执行用）、一个核对声明（供校验用）。**校验路径不得复用推断路径。**

---

## 「未执行」绝不能记成「通过」（2026-10-10 裁决点 1 核实）

`shared/acceptance/RunnerEngine.php:62-73` 的 `specRunAll` 在**首个失败场景即 `throw $e`**，
后续场景根本不执行。但 T12a.md:116 与 S3d-prebatch.md:165 仍把结果记成
「M18/10 + OTC 4/5、125 条断言实际执行」。

**实测真实形态**：M1 = 5 通过（SO/QA/RB×3）+ SR-01 失败 + **SR-02/VL-01/VL-02/CM-01 从未执行**；
OTC = 2 通过 + RC-02 失败 + **UQ-01/DF-02 未执行**。yaml 实测断言总数 m1=19、otc=7（全跑完也只26 条），
**「125 条」无处可溯**。

⇒ **推广**：凡报告写「N/M 通过」，必须同时给出**未执行数**；
runner 的 fail-fast 行为会让「未跑」伪装成「跑过」——**这是缺口的放大器，方向上总是高估等价程度**。

---

## 工作区卫生

### 临时/半成品文件是「挡整包编译」的暗雷

`s7a-1` 报「`analytics_test.go:181` 是他人文件」——lead 实读确认**那是它自己的**残留副本。
伤害面远大于那一个文件：它让 `internal/conformance` **整包**测试无法编译，所有 agent 同时被挡。

⇒ **纪律**：
1. **提交前逐条审 `git status --short`**：每个未跟踪文件都要能解释「为什么该入库」。
2. **未入库的副本不会被 git 发现冲突**，能在别的提交落地后**继续破坏构建**。
   判据：**工作区与 HEAD 的差异，若不在自己的改动清单里，就是不该存在的。**
3. **agent 报「这不是我的文件」时先核实**（多实例下它会把自己的残留误判为他人所有，然后两边都不修）。
   **lead 报文件归属结论，agent 没有这个信息。**

### fail-open 的两个面

| 面 | 事件 | 共同点 |
|---|---|---|
| 授权 fail-open | `compile.Check` 不填 `CapIR.InputContract` ⇒ sensitive/write_only 读成 Go 零值 `false` ⇒ **授权分拣静默失效** | **缺失被当作合法值** |
| 临时产物入库 | `zz_probe*.go` 未删净，且不在该 agent 文件归属内 | **临时物被当作交付物** |

⇒ **共同敌人是「静默」**：一个不报错的错误更贵，因为它不需要维护者同意就能造成损害。
安全相关字段的「零值」必须与「合法值」可区分（本项目用 `tierKnown` 做到）。

### 号位：先查映射表，不要查码表

| | 症状 | 处置 |
|---|---|---|
| **号位 drift**（KERN-015/016） | 映射表**有**这行，码表**没有** | **必须**补注册 |
| **号码段留空**（PRES-067） | 映射表**根本没有**这行 | **不动就是对的** |

⚠️ **不要为了「号段连续好看」补留空号位**——会制造新的漂移。

### 提交纪律

- **不要 `git add -A`**（工作区常驻其他 agent 在途改动）；提交前 `git show --stat HEAD` 核对清单。
- **绝不 `git commit --amend`**——会把已暂存的他人在途改动一并卷入。
- **⚠️ 普通 `git commit`（不带 pathspec）提交的是「整个索引」**——并行 agent 用
  `git mv` / `git add` 预暂存后，lead 只要 `git add <自己的文件> && git commit`，
  就会**连他人的预暂存一起提交**。本项目已实际发生过一次：lead 的 `d00740e`
  （自认为只提交 `S3D-PROGRESS.md`）同时带走了并行 agent 已 staged 的 `git mv`，
  并导致该 agent **归因到错误的对象**（它以为是另一个 agent 用了 `-A`），
  进而可能把下一个人引向错误方向。净结果虽无损，**但正确记账比「等价」更重要**。
  ⇒ 处置：提交前**必看 `git status --short` 的暂存列**，或直接
  `git commit -m "…" -- <paths>`（注意 `--` 必须在 `-m` **之后**）。
- `internal/pattern/` 整个目录**本就 gofmt 不干净**；只对自己改过的文件跑 gofmt，
  且先确认改前是否已不干净（`git show HEAD:file | gofmt -l` 对比）。

---

## 本机工具陷阱（会静默给出错误结果）

| 陷阱 | 表现 | 规避 |
|---|---|---|
| **本机无 `rg` 二进制** | 命令不存在 | 用 Grep 工具；跨 agent 派发**不得假设 `rg` 可用** |
| **BSD grep 的 `\|` 交替** | `grep -c 'a\|b'` **错误返回 0** | 用 `grep -E`；已多次踩中，两次直接给 owner 上了错误结论。**凡 `\|` 出现在 grep 参数里即视为缺陷** |
| BSD grep 的 `\b` 词边界 | 错误返回 0 | 改用其他手段；**假阴性会直接颠倒结论** |
| Grep 工具大小写敏感 | `units:` 匹配不到 Go 的 `Units` | 排查「是否存在」用 `-i` + 多形态 |
| `grep -rlc` | 输出 `file:count`（`-l`/`-c` 冲突） | 要文件名 `-rl`，要计数 `-rc` |
| `sed -i` | macOS 需空扩展参数；本会话 `sed -i ''` 亦失败 | 小文件直接用 Edit 工具 |
| **管道掩盖退出码** | `go build ./... \| head -5 && echo OK` 在**构建失败**时也打印 OK（管道状态取末命令 `head`）⇒ 误报过一次 BUILD_OK | 用 `if cmd; then … else … fi`，或 `set -o pipefail`。同类：`grep` 无匹配返 1，也会**静默中断 `&&` 链**（本次 `docker run … && python` 因此没跑） |
| Docker 长命令 | 沙箱下可能 SIGTERM（exit 137） | 拆短；不可用时如实报告，**不据此宣称任务完成** |

**根本判据：「没采到」≠「不存在」。** 用样本下「不存在」的结论前，先确认采样覆盖了正确主体。
**升级判据（2026-10-09）**：任何将导致 owner 决策的否定性结论，上报前**必须经两种互相独立的
检索手段复验**（grep -E + Grep 工具 -i，或检索 + `git log --grep`）。

---

## 涉及框架/运行时行为的断言：必须跑一次，读代码不够

**框架的规范化、前缀、参数处理、路由注册是运行时约定，静态读不出来。**
断言「Laravel/框架会怎样」时必须在容器里跑一次，不得以「读模板源码」代替。四次实例：

| # | 断言 | 实测 | 错因 |
|---|---|---|---|
| 1 | F3 确定性缺陷不存在 | 存在（`laravel-cap` 上 4 种哈希） | **凭采样**（只测 `laravel`） |
| 2 | PHP `round()` 银行家舍入 | `PHP_ROUND_HALF_UP` | **凭印象断言语言语义** |
| 3 | 整数化「未生效」 | 门控在「单位能否解析」，样例 0.3 无表 ⇒ **正确保持 decimal** | 未先查门控条件 |
| 4 | F2 重复路由 · `/api/` 硬编码污染 | Laravel **规范化前导斜杠** ⇒ 不重复；`/api/` 来自 `bootstrap/app.php` | **读模板代替运行** |

派发 prompt 必须写明：环境允许（Docker + 镜像就绪）时**不许把框架行为标为「推断」**。

---

## 并行 agent 会打掉 lead 的 shell：预期行为，不是故障

2026-10-10 R3 三个 agent 并行期间，lead 侧 shell 被**连续 SIGTERM 约 5 小时**，
`git log`/`git show`/`sleep`/`echo` 全部 exit 137，与命令长度无关；同批 agent 自报同因。

⇒ **不要据此判断 agent 空转或任务失败**。判据三条：
① 进程是否存在 ② 日志 mtime/size 是否变化 ③ **用非 shell 工具核实**（Glob/Read/Grep 不经 shell）。
⇒ **不要反复重试 shell**，改用非 shell 工具推进。
⇒ **agent 侧 prompt 必须写明这一条**，否则它们会硬跑并把「环境失败」误报成「实现失败」。

**并行上限 3 个代码 agent**（实测得出）：过多并行跑 docker/conformance 会触发本机 shell 全端口 SIGTERM。

---

## 容器镜像锁定（owner 2026-10-09 裁决）

**一切容器验证只用本机现有镜像，禁止 pull / build 新版本。**

- 白名单：`scc-acceptance-php:8.4`、`mysql:8.0`（以 `image-env-audit-2026-10-08.md` 为准）。
- 缺镜像 → **停下报告**，不得 pull；`docker run` 带 `--pull=never`；composer 用 `--no-dev`。
- composer 对 GitHub dist 反复 98% 超时（curl error 28）已三次声明重试；仍失败按真实失败呈现。

---

## 术语：「v1 等价要求」

权威定义在 `docs/planning/integrate-sc-mini/00-decisions.md:200`：

> v1 等价包括：生命周期独立 transition 路由 · 直接更新状态的拒绝规则 · 分页 envelope · CEL ·
> 关系 · 权限 · 以及 decimal/money/quantity/address 的**存储与响应契约**；
> **不得等 S5b 或 Gin 新增任务才处理**。

**用途**：判断某个「声明了但零消费」的能力该不该接线——**在清单里就该接线，不在就该标 `pending`**。
当前点名 4 项：`field-security` 授权语义、`lifecycle` terminal/field_rules、`write_only`/`sensitive`。

⚠️ **不要把「等价要求」当成「已有实现」**——清单说的是「必须具备」，
其中至少 4 项目前是**声明了但零消费**（`lifecycle` terminal 即 GAP-006）。

## owner 裁决引入的「规范中不存在的语义」

owner 2026-10-04 裁决「`quantity` 用整数，同类计量单位之间必须可换算（声明换算比例）」。
**换算比例在现行规范中完全不存在**——`unit` 是单个标签常量（`^[A-Za-z0-9]{1,16}$`），不是可换算量纲。
已 accepted 的 RFC-0015 与 `spec/02-kernel.md:83` 均无此概念。

⇒ **教训**：owner 裁决可能引入已 accepted 规范未定义的语义。这类裁决**不能顺手在实现里补**，
必须先立 RFC 修订规范，否则规范与实现分叉。已登记为 ADR-0001 §14bis Q15。
未定三点（业务决策，编译器不应代决）：换算比例的表达位置、整数化后 `scale` 是否对 `quantity` 失效、
跨单位换算的舍入规则。

---

## owner 裁决速记

- **WIRE-007 保留现号位不换**（语义承接登记在 code-mapping §4.11 即终态）。
- **AGENTS.md 不还原**：oMLX 规则保留，顶部加固为 AGENTS-01.md 必读指向（16ff033）。
- **usable_in 单值闭集**：S5b 完成后检查是否扩到 ≥2；扩值时须转正注册 CheckV2ClosedSetCoverage。
- **RFC-0017（单位换算）三批已全部完成**（早于本整合周期）。舍入有实测裁决：
  MySQL `CAST(2.5)` 与 PHP `(int)2.5` 分歧 ⇒ **舍入必须按 target 声明**，CelEvaluator 不做静态舍入。
  ⚠️ 曾因 grep 陷阱误报「三批未派发」并写进本文件——**已更正**。
- **RFC-0020 已 accepted**（Q1–Q6 全裁，`00-decision-rfc0020-review-2026-10-09.md`）：
  - **Q1 catalog 默认不收紧**——**推翻了任务书/00-decisions §7「catalog 只开 list」原文**。
  - Q2 BIR 维持 0.2，完成后统一升版。
  - Q3 runtime 六码独立成族（v2 产物 403 均裸 abort(403)，SRA 是授权理论非响应码表）。
  - Q4 ACT-001/002 重定义为合并冲突码（原ActionRule 语义作废）。
  - Q5 切片编译期化 + SCP 改判 PAT-SRCH；Q6 CAP-005/006 修订到 effects 面、008/009/010 转 reserved。

---

## S5b-B 实施状态

- **B-1/B-2/B-3** 均完成并独立复验绿。⚠️ 旧摘要称「B-3 被 429 卡住」**已过时**。
- **B-4** (`d6a6f6d`) 自报「DONE」**不完整**：Go 侧 `internal/render/v2/actiongate.go` 六环编排器是真的
  （测试注入 ring func，证的是*编排器*非*执行*）；但生成的 `action_controller.php.jet`
  **ring 1–5 曾是 `return null` 透传桩**，只有 ring 6 真实现。
  ⇒ **教训**：对「阶段 B 完成」类 claim，必须核对**生成产物是否真执行**，不只信 Go 编排器测试。
  （B-6 `8455915` 已把 ring 1–5 落地为真实现，lead 逐处复核 13 处 `return null` 全在条件分支内。）
- **R4遗留**：gin `reset` 的 inode 缺陷（`templates/gin.v2/target.v2.yaml:283-285`）——
  三条候选修法（重启服务 / truncate-in-place / sqlite3 清表）属 **target 声明层决策**。