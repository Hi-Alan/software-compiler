# R18-constraintdoc：唯一性约束表述修正报告

> 批次：`r18-constraintdoc`（**纯文档，零代码**）· 分支 `integrate/sc-mini` · 日期 2026-10-12

## ① 一句话结论

把「同一 `(entity,kind,mode)` 不得声明两个视图」这条**已被 manifest union 用例证伪**的断言，
在 `PROGRESS.md`（5 处）与 `.workbuddy/memory/2026-10-12.md`（1 处）就地收窄为拆分表述，
并**保留原文以存判断过程**；另修正 4 处行号漂移与 1 处**事实错误**（§41.7/§43.1 关于 `tir2.Page.Mode` 的降级依据）。

## ② 修正位置清单

### `docs/planning/integrate-sc-mini/PROGRESS.md`

| # | 位置（修正后行号） | 原表述 | 修正 |
|---|---|---|---|
| 1 | **§45.3** `:2399-2418` | 标题「裁决带来的**新约束**（必须写进 schema，否则裁决落不了地）」+「双向唯一：一个 `(entity,kind,mode)` 最多一个 view」+「同一 mode 下不得声明两个 view**需要新增显式校验**」 | 标题改为「🔴⚠️ 本节曾断言「唯一性约束」，**该断言已被 §47.2 实测证伪**」；原断言**逐字保留**并加 `（原文断言，已被证伪，勿照此实施）` 前缀；**新增两消费者对照表 + 落定表述**（`findView` 取第一个 ⇒ 静默不可达 = 已知缺口未修；`DeriveV2FromPS` 取并集 ⇒ 多视图合法）；前置「读本节前先读 §47.2」警示 |
| 2 | **§45.1** `:2386-2389` | 「`(entity, kind, mode)` 成为视图的**完整键** ⇒ 缺口从「静默」变成「可声明、可校验」」 | 加**收窄段**：该推断只覆盖 `findView` 一个消费者 ⇒ **不能推出「应当唯一」**；明确第 1、2 条理由**仍成立**（避免读者以为整节作废） |
| 3 | **§45.4** `:2433` | R17 派发表把 `r17-modemandatory` 的性质写为「**强制声明 + 一个 mode 一个 view + 反向唯一校验**」 | 改为「强制声明（`mode` 必填）」+ ⛔ 明示「唯一校验部分**已被 §47.2 证伪并回退**，实际交付不含唯一性校验」⇒ 防止读者从派发表误认为该校验已落地 |
| 4 | **§47.2** `:2585-2594` | 对照表正确，但缺「落定表述」 | 表下**新增落定段**：⛔ 不可再简化为唯一性约束；两个消费者各自的正确表述 + 「**已知缺口，未修**」标记。另修 `spec.go:472` → `spec.go:486`（唯一调用点 `:408`） |
| 5 | **§43.1** `:2123` | 「§41.7 的阻塞①被高估：字段早已存在…⇒**缺的只是赋值**」 | 改为「**产物端就绪、来源端缺失，整条链路仍断**」：⛔ `capir.PageCap` 仍**无 `Mode` 字段** ⇒ 阻塞②③仍在。另修 `lower/frontend.go:41` → `:51` |

### `.workbuddy/memory/2026-10-12.md`

| # | 位置 | 修正 |
|---|---|---|
| 6 | `:165-171` | 「**⚠️ 记录一条最易漏的反向约束**：「同一 `(entity,kind,mode)` 不得声明两个 view」**需要新增显式校验**」→ 改为「🔴 **已被推翻（勿照此实施）**」+ 引用块说明它只从 `findView` 单向推出、漏了并集消费者，并指向本文件末尾的定稿节 |

### 行号漂移修正（`spec.go:472` → `:486`）

`findView` 实测在 `internal/presentation/spec.go:486-493`（唯一调用点 `:408`），全仓共 2 处引用旧行号 `:472`（`§43.x` 表 与 `§47.2`），已一并修正；
`§45.2` 表中的 `spec.go:394` 实为 `:408`，同批修正。

## ③ 双手段复算命令

⛔ 未使用 `rg`；未使用 shell 的 `grep`（toybox shim，不支持 `\d|\b`，会静默返空）。
以下两组**互相独立**（Grep 工具走 ripgrep；`/usr/bin/grep` 走 BSD grep），用于复核「是否真的只有这些」：

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini

# 手段 A：Grep 工具（ripgrep）—— 关键词组同上，正则用 Rust 语法
#   pattern: entity, ?kind, ?mode|entity\`, \`kind|entity\+kind\+mode|三元组|唯一性约束|不得声明两个视图|两个视图
#   glob:    !**/.git/**
#   output_mode: content

# 手段 B：BSD grep（-E 必须显式加，否则 \| 被当字面量 → 假阴性）
/usr/bin/grep -rn -E "entity, ?kind, ?mode|entity\`, \`kind|entity\+kind\+mode|三元组|唯一性约束|不得声明两个视图" . --exclude-dir=.git
```

**自证**（本批已按此验明检索手段本身有效，未踩「采到了≠采对了」）：

```bash
# 已知位置反查 —— 必须命中
/usr/bin/grep -n "必须新增显式校验\|不得声明两个 view\|反向唯一校验" docs/planning/integrate-sc-mini/PROGRESS.md
# → 修正前命中 §45.3(:2391)、§45.4(:2404)、§47.2(:2560 引用)、§48.3(:2666 反向表述) —— 证明手段能采到

# 否定性结论的双人复核（针对「未被 lead 预料的位置」）
/usr/bin/grep -rn -E "entity, ?kind, ?mode|不得声明两个视图" . --exclude-dir=.git | wc -l
# 与 Grep 工具结果条数逐条比对，一致后才下「已穷举」的结论
```

**命中归类**（排除无关同形词后，实际相关的只有下列文件）：
`PROGRESS.md`、`reports/R17-mode-mandatory.md`（**已在记录证伪过程，表述正确，未改**）、
`.workbuddy/memory/2026-10-12.md`、`schemas/presentation.spec.schema.yaml`（**见 ④，已被禁止修改**）。
其余命中均为无关同形词：`corpus/*` 的「唯一性约束」指业务 DB 约束、`theory/SRA-vs-Casbin.md` 与 `docs/rfcs/*` 的「三元组」指完全不同的概念。

## ④ ⛔ lead 未预料到的错误表述（4 项）

### A. `schemas/presentation.spec.schema.yaml:176-182` —— **被证伪的表述散落在 lead 禁止我改的文件里** ⇒ **需另批处理**

⛔ `.schema.yaml` 在我的禁改清单内，**未修改**。该注释逐字写着：

> *"The one (entity, kind, mode) is the view's complete lookup key — the finder matches on all three, so a pair of form views for one entity that differs only by mode is two declarations competing for one screen, and the loser would be read and then discarded silently. Rejecting the pair makes the collision loud."*

**两处事实错误**：
1. 「the finder matches on all three」🔴 **假的** —— `findView`（`spec.go:486`）只匹配 `entity` + `kind`，**根本不读 `mode`**；
2. 「Rejecting the pair makes the collision loud」🔴 **不可实施** —— 拒绝该 pair 会让
   `manifest.yaml:330` 那条**已被 golden 钉住**的 union 用例失败。
⚠️ 这条注释若留着，会让下一个读者以为 schema 已按三元组唯一在守卫。

### B. `.workbuddy/memory/2026-10-12.md:165` —— lead 未提及的错误断言（**已修**）

⛔ lead 的 prompt 只说 `docs/planning/**`，但 `.workbuddy/memory/` 是 **git tracked**（`git ls-files` 已确认），
且里面逐字存着未加推翻标记的错误断言 ⇒ 已按同样原则修正。

### C. §41.7 阻塞①**并未被推翻** —— lead prompt 的前提本身需要修正

lead prompt 称阻塞①被推翻（「`tir2.Page.Mode` 字段早已存在，缺的只是赋值」）。
⚠️ **该说法把「产物端载体」当成了「阻塞①」**。实测：

| 事实 | 位置 | 结论 |
|---|---|---|
| `tir2.Page.Mode` 字段存在，注释 `Not emitted yet` | `tir2/frontend.go:26-27` | ✅ lead 说的这部分成立 |
| **`capir.PageCap` 无 `Mode` 字段** | `capir/types.go:843-853` | 🔴 **§41.7 阻塞①问的就是这个，仍无** |
| `crud.go` 的 3 个 `PageCap` 构造点都不带 `mode` | `internal/pattern/crud.go:104/120/130` | 🔴 阻塞②仍在（且文件在 `internal/pattern/`，非 `internal/lower/`） |
| 生产代码里 `tir2.Page{}` 唯一构造点 | `lower/frontend.go:51`（另 5 处命中全在 `*_test.go`） | 产物端只需赋值 |

⇒ **`mode` 的来源端仍无处可取，整条链路仍断**；准确表述是「**产物端就绪、来源端缺失**」。
已据此收窄 `§41.7`（加校准段）与 `§43.1` `:2123`。

### D. 3 处行号漂移（`spec.go:472`、`spec.go:394`、`lower/frontend.go:41`）

全部指向**当前行号已因后续 commit 移位**的旧位置。因本节论证正是靠这些行号定位消费者，
留着会让复核者按行号查不到东西 ⇒ 已随本批一并校正（§45.2 表、§43.x 表、§47.2 表）。

## ⑤ 未完成项 / 需 lead 决策

1. 🔴 **需另批授权**：`schemas/presentation.spec.schema.yaml:176-182` 的注释仍写着已被证伪的三元组唯一性理由（见 ④A）。
   本批禁改 `.schema.yaml`，**未动**。这是**残留的活误导**，建议下一批连注释一起改。
2. **§43.4 / §48.3 已在记录正确表述，未改**：`§48.3:2679-2683` 的「拆表述准确写法」是 lead 的定稿，
   `§47.2` 与之一致 ⇒ 无需改。（`R17-mode-mandatory.md` 亦已在记录证伪过程。）
3. ⛔ **未核实是否为文档表腐化的幽灵项**：本批只做**定向检索**，未对 `§43.4` 全表逐条复验
   ⇒ 若 lead 要清理历史表的腐化条目，需另一批（超出本次「只改这一条表述」的文件域判断）。
4. `findView` 的「静默不可达」缺口**仍在**，未修（按 prompt 只改文档）——
   修它必须**不伤并集语义**，故不能加唯一性校验；已登记为「已知缺口，未修」。
