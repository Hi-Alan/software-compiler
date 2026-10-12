# 待裁决事项说明（三项）— 2026-10-11 22:3x

> 给 owner 的决策材料。每项含：**要决定什么 / 为什么必须你定 / 选项与代价 / lead 推荐及依据**。
> lead 的所有代码事实均已实测并双手段复验；凡涉数量均给出口径。

---

# 裁决 1：B 批口径（v1 管线去留）🔴 **最高优先级，当前唯一硬阻塞**

## 1.1 要决定什么

「删除 v1 管线」这件事，按什么口径做。原计划 §17.9 写的是「删四个 v1 文件 + 摘 `compile.go` 的 v1 路径」，
把它当作**一次性纯删除**。实测证明这不成立 —— 你现在要选的是**怎么删**，而不是**删不删**。

## 1.2 为什么必须你定

因为三个方案的代价差异极大，且其中一个会让**闸门整体消失**（不是变红）。
这是「拆掉安全网」的决定，不该由我或 agent 自行决定。

## 1.3 事实（实测，隔离副本 @ `8159049`）

**关键事实：`compile.LowerOnly` 不是死代码，是 conformance 的活依赖。**

| 事实 | 数据 |
|---|---|
| `runner.go` 调用 `LowerOnly` / `ProjectionOnly` | **8 处 + 1 处** |
| 这些调用支撑的断言点 | **20 个** |
| 被比对的 v1 golden | **13 个**（`backend.ir.yaml`×6、`frontend.ir.yaml`×6、`data.projection.yaml`×1） |
| 另有测试文件调用 | **4 个**（traceability / compile / masterdetail / x6_test） |
| v2 侧对这些语义的断言 | **0 个** |

**v2 无等价物**，三条独立证据：

1. conformance 包对 v2 产物 **0 断言**（两种检索手段各查一遍）
2. v2 golden 只存在于单测，输入源是 `examples/` 而非 `conformance/`，且**缺 unit-conversion / lifecycle / presentation.x6 三类**
3. v2 的 `runV2`（`compile.go:239-456`）**完全不读 `presentation.yaml`** ⇒
   `x6.frontend_projection` / `x6.data_projection` 的语义**当前无法在 v2 表达**

**项目自己已遇同类问题并留下警告**（`closedset_v2_mechanism_test.go:19-24` 原文）：

> *"Deleting v1 without this file would leave the mechanism **green and empty**."*

## 1.4 三个选项

| | **A 按原计划一次删** | **B 先补 v2 等价物再删** | **C 分两步走** |
|---|---|---|---|
| 做什么 | 删四文件 + 摘 `compile.go` 5 处，一次提交 | 先新增 v2 断言覆盖 20 个语义点 + 补 3 类 golden，再删 | 先摘 `runner.go` 8 处，**v1 代码与 13 个 golden 全留** |
| `go build ./...` | 🔴 **红** | ✅ 绿（先补后删两次提交） | ✅ 绿 |
| **闸门后果** | 🔴 **闸门整体消失** | ✅ 不消失 | 🟡 闸门在，但 20 个断言点降为「不执行」 |
| 净损失 | 20 断言点 + 13 golden，无接手 | 理论 0，但**卡在「v2 不读 PS」** | 暂时失效，**可回滚** |
| 达成「`pass` 不依赖 `tir`」 | ✅ 达成（代价是拆闸门） | ✅ 达成 | ❌ 未达成 |
| 风险 | 🔴 高 | 🟡 中（工作量最大） | 🟢 低 |

### ⚠️ A 的致命点

`cmd/scc/main.go:14` `import conformance` ⇒ 删 `LowerOnly` 会让 **`scc` 二进制本身编译不过**。

- 若 CI 看 `go build` → 得到红灯（还算好）
- 若 CI 忽略该错误或看别的信号 → **闸门静默消失**

**§17.9 自己写的验收判据 1 是「`go build ./...` 绿」，而 A 恰好使它无法满足。**

### ⚠️ C 的注意点

若用 `skip` 而非删除来摘那 8 处，**必须用 `recordSkip` 带 Reason 显式登记**，
否则重演本项目登记过的「skip 掩盖缺口」模式。

## 1.5 lead 推荐

### **建议：选 C 立即执行 + B 作为 S3d 切换前的正式门槛，明确否决 A。**

理由：

1. **A 会破坏最基本的验收判据**（`go build` 绿），且失败形态可能是静默的。
   本项目的核心教训是「一个不报错的错误更贵 —— 它不需要维护者同意就能造成损害」。
2. **C 是唯一可回滚的两步走**：先摘调用点，代码与 golden 全留。若后续发现 v2 等价物不足，
   直接回滚即可，不需重建 golden。
3. **B 需要独立批次 + 你逐扩展确认**，塞进当前轮次会让闸门长时间不可信。
4. 判据「`internal/pass` 不依赖 `tir`」**不该作为删 v1 的目标** —— 它是**结果**，不是**前提**。
   达成它的路径会同时拆掉 20 个断言点，本末倒置。

**若你倾向 B**，请一并裁决：20 个断言点 + 3 类 golden 的补齐由谁做、何时做。
特别注意 B 的前置卡点是「v2 `runV2` 不读 `presentation.yaml`」—— 这需要先解决 PS 接入 v2。

## 1.6 你可以只回答一句话

> 「B 批走 C」或「B 批走 B，先补 v2 等价物」或 「B 批暂缓」。

---

# 裁决 2：S3-0 零消费能力逐档口径

> ⚠️ **口径已更正（2026-10-11 22:5x）**：本节原写「**14 个**零消费能力」是**错的** ——
> 那个 14 是 **14 个 Pattern 名**（`S3-0-estimate.md:452` 的 S3a-5 行），不是字段数。
> **按字段口径实测：顶层真零消费 18 个，展开嵌套后 43 个。**
> ✅ **逐项清单见 `R9-decision2-itemized.md`**（含勾选表与 lead 建议）。

## 2.1 要决定什么

`internal/capir` 的 `EntityCapabilities` 有一批**声明了但没有任何消费点**的能力字段。
对每一个，你要选：**接线**（真正消费它）/ **标 pending**（声明保留但显式标记未接线）/ **移除**（删掉）。

## 2.2 现状

- §3.4 只裁决了 **`Validatable`** 一个（owner 2026-10-03 裁决：**暂不删除**）。
- 其余 **14 项**仍待逐档确认。
- 登记在 `reports/S3-0-decisions.md:454`。

## 2.3 为什么必须你定

「接线」意味着要实现消费逻辑（工作量按项不同）；「移除」会改变已 accepted 规范的产物契约；
「标 pending」是折中。**这三者对交付节奏和后续维护的影响不同，且涉及产品契约，不宜由我替你选。**

## 2.4 lead 的建议（作为参考，非决定）

按字段性质分三类给默认倾向：

| 类别 | 字段示例 | 建议 | 理由 |
|---|---|---|---|
| **有 v1 等价要求** | 涉及 money / quantity / lifecycle 的字段 | **接线** | v1 等价要求「必须具备」，标 pending 会让 T12a 判为回归 |
| **纯声明元数据** | `QueryIntents`、`AllowInactive` 等 | **标 pending** | 成本低，且保留扩展位；显式标记比静默留着好 |
| **冗余标记**（如 `Validatable`） | 已有等价字段表达同一事实 | **标 pending** | 与 owner 已裁决的 `Validatable` 处置一致，保持口径统一 |

### ⚠️ 不要与另一组混淆：15 项 pending ≠ 14 项零消费

`gap.md:631-647` 另有一组 **15 项 pending**（11 个 `pattern:*` + `dp:l1` / `dp:l4` /
`field-security:storage` / `validation:legacy-expressions`）。**这与本裁决的「14 项零消费能力」
是两个不同的集合**，且那一组**已经裁决为不阻断 S3d**，并被 `capabilities_probe_test.go:75-76`
的探针锁定（断言 pending **精确等于**那 15 项，任何悄悄实现或消失都会红）。

⇒ 本裁决要处理的是 **`EntityCapabilities` 里声明了但零消费点的字段**，
不是那 15 项。处理时建议沿用同样的手法：**探针锁定**，让状态可见而非静默。

## 2.5 你需要提供

- 逐档口径（接线 / 标 pending / 移除），或
- 授权我按 §2.4 的三类默认倾向执行，**但要接受「与 v1 等价要求相关的项一律接线」这个前提**

---

# 裁决 3：C 批是否追认 `gin.v2` 改名

## 3.1 待决事项的原文

C 批计划里有一项「把 `gin.v2` 改名」，但**任务书里没有这条**，属计划自行追加 ⇒ 需你追认。

## 3.2 我核实到的事实（可能改变这项的必要性）

**目录名（去 `.v2`）与注册名（`target.v2.yaml` 的 `name:`）的精确对照：**

| 目录 | 注册名 | 是否一致 |
|---|---|---|
| `templates/gin.v2` | **`gin`** | ✅ 一致 |
| `templates/laravel.v2` | `laravel` | ✅ 一致 |
| `templates/laravel-cap.v2` | `laravel-cap` | ✅ 一致 |
| `templates/vue-cap.v2` | `vue-cap` | ✅ 一致 |
| `templates/vue.v2` | **`vue-tdesign`** | ⚠️ **不一致**（设计系统名，非 target 名） |

⇒ **5 个 v2 target 里 4 个目录名与注册名一致。** `vue.v2` 注册为 `vue-tdesign` 属**刻意命名**
（前端 target 需要指明设计系统），不是失衡。

⚠️ **⇒ 按这个事实，「gin.v2 命名不一致」这个理由不成立 —— gin 恰恰是命名最规整的那个。**
因此这项裁决的真实诉求**不可能只是命名一致性**。

## 3.3 为什么需要你确认

既然命名一致性已成立，改名若仍要做，目的应是别的（例如：让 v1/v2 并存时目录不冲突、
或与其他 target 的版本标注方式统一）。**不同目的对应完全不同的改法**，我不应替你猜。

若改目录名，当前 `gin.v2` 在 `internal/render/v2/go_test.go` 有 **15+ 处引用**，
并可能被 manifest / conformance 引用 ⇒ 需要先确认目标形态再评估。

## 3.4 lead 建议

**先不要追认。** 请先回答一句：**「改名要达成什么？」**

- 若目的是「命名一致性」⇒ **现状已一致，无需改动**，这项可以从计划里划掉。
- 若是其他目的（v1/v2 并存、版本标注统一等）⇒ 请说明目标形态，我再评估影响面。

## 3.5 附：一个可能相关的事实

`templates/` 下**没有 `gin` 目录**（只有 `gin.v2`），而 `laravel` / `laravel.v2` /
`laravel-cap` / `laravel-cap.v2` 都成对存在。⇒ 若 C 批的目标是「v1/v2 并存」，
**真正的缺口是「gin 没有 v1」，不是「gin 目录名不对」**。这一点值得你在决策前一并考虑。

---

# 汇总

| # | 裁决项 | 优先级 | lead 推荐 | 卡住什么 |
|---|---|---|---|---|
| 1 | **B 批口径** | 🔴 最高 | **C 立即 + B 作门槛，否决 A** | S3d 切换、B 批全部后续 |
| 2 | S3-0 14 项逐档 | 🟡 中 | 授权按三类默认倾向执行 | S3d 切换本体、T12a 等价检查 |
| 3 | `gin.v2` 改名 | 🟢 低 | **先不追认** —— 命名已一致，先说目的 | C 批 |

**另外发现一个可能需要你决策的事实**（不属于原三项，但与裁决 3 相关）：

`templates/` 下 **`gin` 只有 `.v2`，没有 v1**；而 `laravel` / `laravel-cap` / `vue` /
`vue-cap` 四对都是 **v1 + v2 成对存在**。

⇒ 如果项目要求「每个 target 都有 v1 和 v2 两套」，**gin 是唯一的缺口**，
且补 gin v1 是**新增能力**（工作量大），而改名是**低价值动作**。
建议把它登记为独立缺口，不要混进 C 批的改名里。

---

## 最省事的回复方式

你只需回三句话：

1. **B 批走 C**（或「走 B，先补 v2 等价物」/ 「暂缓」）
2. 裁决 2：**授权按默认倾向执行** / **逐项给口径** / **暂缓**
3. 裁决 3：**取消这项** / **目的是 XXX**（我据此评估）

## 复核命令

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini

# 裁决 1：LowerOnly 的 9 处调用（必须 grep -E，用 \| 会静默返回 0）
/usr/bin/grep -nE 'compile\.LowerOnly|compile\.ProjectionOnly' internal/conformance/runner.go

# scc 依赖 conformance ⇒ A 方案会让二进制编译不过
/usr/bin/grep -n 'internal/conformance' cmd/scc/main.go

# v2 完全不读 presentation.yaml ⇒ B 方案的前置卡点
/usr/bin/sed -n '239,456p' internal/compile/compile.go | /usr/bin/grep -c 'presentation'

# 裁决 3：目录名 vs 注册名（gin 是一致的那个）
for d in templates/*.v2; do echo "$(basename $d .v2) -> $(/usr/bin/grep -E '^\s*name:' $d/target.v2.yaml | head -1)"; done

# 裁决 3 附带发现：gin 缺 v1
ls -d templates/gin* templates/laravel*
```

## 详细数据

- 取证全文：`reports/R8-v1-deletion-closure.md`
- 裁决材料：`R8-B-batch-decision.md`
- 进度与背景：`PROGRESS.md` §19
