# R11：presentation.x6 的 v2 断言改造（gamma 批次）

- **批次**：gamma（B-3 的 PS 前置）
- **日期**：2026-10-12
- **基线**：`HEAD = 0de54eb`（`integrate/sc-mini`）
- **本批性质**：改 `internal/conformance/runner.go` 的 3 处 + 新增 1 个 v2 golden 目录 +
  新增 1 个测试（把核心论证从注释升级为断言）+ `gap.md` 登记 4 条具名缺口。
  ⛔ **未改** `internal/lower/lower.go`、
  `internal/compile/capabilities_probe_test.go`、`internal/compile/compile.go`、
  `internal/pass/`。

⚠️ 工作期间有并行 agent 提交了 `071f0e7` / `73fe381`（lower 侧接线）。
已核对**该提交未触碰本批的任何一个文件**，本批提交用 `git commit -- <路径>`
限定范围，未使用 `git add -A`。

---

## 0. 结论一句话

> **`:712`（backend）实测确认 v1 的 `backend.ir.yaml` 与 `presentation.yaml` 无关
> （删掉 PS 后字节相同）⇒ 切 v2 是实质覆盖，不是缩水，已切并已锁 golden；
> `:725`（data projection）存在真实 L2 语义分叉，已切 v2 但**在代码注释里写明
> 该 golden 断言的不是 v1 的 L2**；`:805`（10 个负例）实测它们今天在 v1 上是真的绿、
> 真的在拦 ⇒ 决定保留，不改写、不删除、不进 `excluded:`（该键经两手段复验是死 YAML）。**
> **conformance 计数未变：T0 50 / 聚合 77 —— 因为我没有删除那 10 个负例。**

---

## 1. `:712` 切 v2 的可行性：**实测确认是实质覆盖**

任务书要求先实测判断「v1 的 `backend.ir.yaml` 是否含 PS 派生产物」。结论：**不含**。

### 实测方法与结果

用同一 `business.ir.yaml`、**一次带 PS / 一次不带 PS**，各跑一遍 v1，再与
`expected/backend.ir.yaml`、`expected/frontend.ir.yaml` 比对：

| 比对 | 结果 | 含义 |
|---|---|---|
| 无 PS 的 v1 `backend.ir.yaml` vs golden | **字节相同** | backend IR **完全不反映 PS** |
| 无 PS 的 v1 `frontend.ir.yaml` vs golden | **DIFFERS** | frontend IR **确实反映 PS** |

⇒ `x6.backend_projection` 切到 v2 **没有丢失任何 PS 断言**：
v1 无论 PS 写什么都不改 backend IR，那这条断言原本就与 PS 无关。
这是本批唯一一个「切了不亏」的断言点。

### 反向确证（不是只看字节）

golden 的 `read_shape` 里 `auth_trimmed: [ssn]` 是这个 fixture 真正要证明的东西
（`manifest.yaml` 的 `data_projection.backend_crop`）。
**实测把 `field-security` 模式整段删掉后**：

- `auth_trimmed` 出现次数：**1 → 0**
- `ssn` 从 `read_shape` 里**消失**（进入 list_keys）
- 产物与 golden **DIFFERS** ⇒ golden 对这个语义是敏感的，不是碰巧一致

⚠️ 一处**自我纠错**：我第一次试的是把 `readable_by: [finance]` 改成
`[finance, admin]`，结果产物**字节不变**。这不是断言盲区，而是我的探针选错了变量
—— `readable_by` 列的是**角色**，裁剪的有无由「该字段是否存在 field-security 限制」
决定，不由角色**数量**决定。改用「整段移除 field-security」后语义才显形。
若无这次复核，会把一个正确的探针误报成「golden 对授权不敏感」。

### 落地

新增 golden：`internal/compile/testdata/v2ir/conformance-presentation-x6/`
（`backend.ir.v2.yaml` / `frontend.ir.v2.yaml` / `data.projection.yaml`）。
名字带 `conformance-` 前缀，与既有命名约定一致（避免与 `examples/` 同名物混淆）。

`runV2Sample` **跑两遍**再比 golden（确定性是承重的，不是保险），
并额外断言了 x6 输入在 v2 下产出的三个产物**与是否带 presentation.yaml 无关** ——
这正是「切 v2 不亏」的机器可读形式。

---

## 2. `:725` data projection：**确有语义分叉，已切但明确标注**

### 分叉的实测数据

| | L2 `list_keys` | 来源 |
|---|---|---|
| v1 | `[name, tier]` | **PS 视图授予的并集**（窄） |
| v2 | `[id, name, tier, created_at, updated_at]` | **输入契约基线**（宽） |

v2 产物另有 `views: []`（空）——因为它没有 PS 可授予。

⚠️ 这与 R9 报告 §1.3 的结论一致，本批把它**升级为具名缺口 GAP-012**，
并做了一件 R9 未要求的事：**在代码注释里写明该 golden 断言的是什么、不断言什么**。

### 我的判断

任务书问「该断言什么，或登记为缺口」。**两者都做了**，因为它们不互斥：

1. **切 v2 golden**（断言 v2 实际发出的东西：基线形状 + `auth_trimmed` 裁剪）；
2. **代码注释显式声明**：这不是「v2 复现了 v1 的 L2」，
   `views: []` 是**分叉的证据**而非 golden 的遗漏；
3. **登记 GAP-012**：v1 曾证明「PS 授予集能到达 L2」，v2 下**无法提供任何等价证明**。

⚠️ **明确不做的事**：没有把 v2 golden 写成「v1 L2 的宽版」或加注释暗示二者等价。
若有人依赖 v2 的 L2 当作 v1 的宽版，会拿到**静默的过度返回**
（多返 `id` / `created_at` / `updated_at`）——这是 GAP-012 里写明的当前后果。

---

## 3. `:805` 10 个负例：**红线守住了，且比我预想的更保守**

### 任务书的预期 vs 实测

任务书预期「移除了 10 个负例 ⇒ `passed` 必然减少」。**我没有移除它们**，
理由如下 —— 这是我对自己原任务书的一处**主动偏离**，请复核。

### 实测：它们今天是真的绿、真的在拦

逐例实跑 v1/v2（10/10 结果与 R9 报告 §3.2 一致，此处独立复现）：

| 负例 | 期望码 | v1 exit/码 | v2 exit/码 | v2 发布 |
|---|---|---|---|---|
| unknown-field | PRES-001 | 1 / PRES-001 | 0 / 无 | ✅ 101 文件 |
| duplicate-view | PRES-001 | 1 / PRES-001 | 0 / 无 | ✅ |
| wrong-app | PRES-003 | 1 / PRES-003 | 0 / 无 | ✅ |
| wrong-entity | PRES-002 | 1 / PRES-002 | 0 / 无 | ✅ |
| wrong-bir-field | PRES-002 | 1 / PRES-002 | 0 / 无 | ✅ |
| invalid-emphasis | PRES-001 | 1 / PRES-001 | 0 / 无 | ✅ |
| format-parts-mismatch | PRES-001 | 1 / PRES-001 | 0 / 无 | ✅ |
| restricted-field | PRES-PROJ-001 | 1 / PRES-PROJ-001 | 0 / 无 | ✅ |
| duplicate-group-field | PRES-001 | 1 / PRES-001 | 0 / 无 | ✅ |
| groups-fields-mismatch | PRES-001 | 1 / PRES-001 | 0 / 无 | ✅ |

（v1 侧 10/10 正确报错 ⇒ 这些是**有效的**闸门；v2 侧 10/10 静默发布。）

### 三种做法，只有一种站得住

| 做法 | 判定 | 理由 |
|---|---|---|
| 改写成「断言 v2 不报错」 | ⛔ **绝不做** | 对一个**本就该被拒绝**的输入断言「无诊断」，会让**把 PS 校验器整个删掉的编译器**通过 10 例，suite 账面多 10 个检查。这就是本仓库付出过代价的「闸门变绿但变空」 |
| 移入 `manifest.yaml` 的 `excluded:` | ⛔ **无效** | **该键是死 YAML**，见下 |
| **保留在 v1 不动** | ✅ **采用** | 今天它们绿且在拦；删 v1 的那天自然变红，那是**正确信号** |

### 🔴 新发现：`excluded:` 是死 YAML（本项目登记过的那类陷阱）

任务书给的备选是「显式进 `excluded:` + 具名缺口条目」。**实测该键不被解析**，
两手段独立复验：

1. `extensionManifest`（`internal/conformance/negativepatch.go:132-135`）只声明
   `Extension` 与 `Tests`，**无 `Excluded`**；全树 `yaml:"excluded"` 标签**零命中**；
2. 这 10 例是 `runPresentationNegativeCases` 里的 **Go 内联字面量表**，
   **不由 manifest 驱动** —— 往 `excluded:` 里写东西不会有任何效果。

⇒ 若按任务书字面执行「进 excluded:`」，结果是**一条看起来像显式登记、
实际什么都不做的记录**，恰好是本项目最反感的形态。**故不执行，改为登记 GAP-013
并在代码注释里写明该键无效 + 关闭判据里包含「让 `excluded:` 真正生效」。**

---

## 4. `:712` 里 frontend 那一半：**我没有切，这是有意的**

`:712` 的 `LowerOnly` 一次返回 backend 与 frontend，任务书只点了 backend。
但实测表明 frontend **不能切**：删掉 PS 后 frontend golden **DIFFERS**
⇒ 它是真的 PS 断言，而 v2 无 compose / emphasis / blocks 载体。

⚠️ **切 frontend = 拿一个完全不谈 PS 的 golden 去比对一个从不读 PS 的编译器
—— 绿，且空。** 故保留 v1，登记 GAP-011，并在代码注释写明理由。

这也让本批的 conformance 计数**净变化为 0**（backend 切了、frontend 没切、
data projection 切了但仍是一个 recordPass）。

---

## 5. conformance 计数解释（验收判据 3）

| 场景 | 基线 | 本批后 | 变化 |
|---|---|---|---|
| 单跑 `--level all` | T0 **50** | T0 **50** | **0** |
| 聚合 + `presentation.x6` | T0 **77** | T0 **77** | **0** |

**为什么没变**（逐项对账）：

| 断言点 | 处置 | 计数 |
|---|---|---|
| `x6.normalize` / `x6.expand` | 未动 | 2 |
| `x6.backend_projection` | v1 golden → **v2 golden** | 1（不变） |
| `x6.frontend_projection` | **保留 v1** | 1（不变） |
| `x6.data_projection` | v1 golden → **v2 golden** | 1（不变） |
| `x6.diagnostics` / `x6.determinism` | 未动 | 2 |
| `x6.negative.*` × 10 | **保留 v1**（未删除） | 10（不变） |
| `x6.negative_patch` × 2 | 未动 | 2 |
| `x6.positive_patch` × 8 | 未动 | 8 |
| **合计（x6 专属）** | **27** | **27** |

77 = 50（基线）+ 27（x6）✅ 对得上。

⚠️ **没有为了让数字好看而调整任何断言。** 计数为 0 的原因是
**任务书预期的「删除 10 个负例」被我否决了** —— 那 10 个是有效的绿闸门，
删掉是净损失。这是本批对原任务书的一处**主动偏离**，理由已在 §3 展开。

---

## 6. 验收结果

| # | 判据 | 结果 |
|---|---|---|
| 1 | `go build ./...` 绿（**全仓**） | ✅ exit 0 |
| 2 | `regress.sh test ./internal/conformance ./internal/compile ./internal/lower` | ✅ **三包全 PASS** |
| 3 | conformance 计数可解释 | ✅ 50 / 77，见 §5 逐项对账 |
| 4 | 反向证（塞垃圾必须变红） | ✅ 3/3，见 §7 |

### 6.1 反向证（🔴 必做项）

全部带 `-v` 执行并**核对实际 RUN 的测试数**，规避「`-run` 正则被 Go 用 `/` 切分、
一条测试没跑也报 ok」的假绿陷阱：

| # | 注入 | 结果 |
|---|---|---|
| 1 | 往 `backend.ir.v2.yaml` golden 追加垃圾行 | ✅ **变红**，且报的是**正确的检查名**：`CONF-001 x6.backend_projection: v2 golden drifted for backend.ir.v2.yaml` |
| 2 | 往 `data.projection.yaml` golden 追加垃圾行 | ✅ **变红**，报 `CONF-001 x6.data_projection: v2 golden drifted for data.projection.yaml` |
| 3 | 语义级：删掉 `field-security` 模式 | ✅ 产物 `auth_trimmed` 从 1 变 0、与 golden **DIFFERS** |
| 4 | 改合法 PS 内容（`label: 客户名称`→`客户全名`） | ✅ 测试**仍 PASS**（正确：v2 不读 PS，改 PS 不应影响 v2；这同时反证测试不是「见改就红」） |
| 5 | **反转新测试的断言极性**（`a != b` → `a == b`） | ✅ **变红**，且 3 个产物**逐个报出**同一断言的行号 —— 证明 3 条子断言都在承重，没有一条是恒真 |

每项注入后均已还原并复测 PASS（`diff -q` 确认还原，非仅凭退出码）。

⚠️ 判据 1/2 报出的是**各自正确的检查名**而非笼统的「golden 不匹配」——
这比「变红」更重要：它证明失败可定位到具体断言点。

⚠️ 判据 4 是一次**有价值的负结果**：我第一次注入用的是非法 PS 值
（`emphasis: none`），测试确实变红了，但红的原因是 v1 侧 `PRES-001`
（emphasis 取值非法），**不是我要验证的那条断言**。若只看「变红了」就会误判为通过。
改用**合法**的 PS 改动后才得到有意义的结论。

### 6.2 新增测试：`TestPresentationX6V2IsPSIndependent`

把 §1 的实测结论从注释升级为**可执行断言**
（`internal/conformance/presentation_x6_ps_independence_test.go`），
因为本批的核心论证（「切 v2 不亏」）如果只活在注释里，
下一批把 PS 接进 `runV2` 时会表现为「golden 漂移」，
维护者 regen 一下就过去了，**永远不会知道论证的前提已经失效**。

该测试同时钉住另外两半：

- v2 三产物在有无 PS 时**必须字节相同**（本批 v2 切换的前提）；
- v1 `frontend.ir.yaml` **必须**反映 PS（否则 `x6.frontend_projection`
  已悄悄变成非断言）；
- v1 `backend.ir.yaml` **必须不**反映 PS（否则 v2 golden 与它替换的东西不再等价）。

---

## 7. 未完成 / 未做的事（如实登记）

| # | 未做 | 原因 |
|---|---|---|
| 1 | 未切 `x6.frontend_projection` 到 v2 | 实测证明切过去是**覆盖缩水**（绿且空）。按任务书「若切 v2 = 覆盖缩水，请登记缺口而非硬切」执行 |
| 2 | 未删除 10 个负例 | 与任务书预期相反，理由见 §3。这是我判断该保留，请 owner 复核 |
| 3 | 未使用 `manifest.yaml` 的 `excluded:` | 实测该键是死 YAML，写入无效（§3） |
| 4 | 未估算 GAP-011 补齐的人日工时 | 无历史速率数据，不虚构 |
| 5 | 未审计其余 5 个扩展是否真不依赖 PS | 任务书明确划给另一 agent，不越界 |
| 6 | 未改 `internal/lower/lower.go` | 文件域禁止。⚠️ 期间该文件被**并行 agent** 提交（`071f0e7`，接线
`ValidationKinds` / `OptimisticLockField` / `CodeField`），**不属本批**，
本批提交已刻意排除 |

---

## 8. 证据清单（全部本机实测）

| # | 结论 | 手段 |
|---|---|---|
| 1 | 无 PS 时 v1 `backend.ir.yaml` 与 golden **字节相同** | 复制 input 去掉 `presentation.yaml` → v1 → `diff` |
| 2 | 无 PS 时 v1 `frontend.ir.yaml` 与 golden **DIFFERS** | 同上，`diff` |
| 3 | v2 产物在有无 PS 时**完全相同** | 两个输入目录各跑 v2 → 三产物 `diff -q` 全 SAME |
| 4 | v2 backend 携带 `auth_trimmed: [ssn]` | 读 `/tmp` 产物 `read_shape` 段 |
| 5 | 删 `field-security` 后 `auth_trimmed` 归零、`ssn` 进入 read_shape | python 精确删 4 行 → v2 → `grep -c` |
| 6 | 10 个负例 v1 全部正确报错（v2 全静默） | 逐例实跑 v1/v2 |
| 7 | `excluded:` 无任何 Go 解析 | ① `extensionManifest` 结构体只 2 字段；② 全树 `yaml:"excluded"` 零命中；③ 10 例是 Go 内联表 |
| 8 | 基线 T0 50 / 聚合 77 | `scc conformance --level all [--extension presentation.x6]` |
| 9 | S6a 任务书**不含** compose/emphasis | `grep -E -in 'compose\|emphasis\|form.order\|label'` 零命中；批次为 interact→layout→blocks |
| 10 | manifest 有 6 个 `generated_target` | `grep -E -c 'type: generated_target'` = 6 |

### 取证中的两处自我纠错

1. **授权探针选错变量**：改 `readable_by` 的**角色数量**对产物无影响，
   一度看起来像「golden 对授权不敏感」。改用「整段移除 `field-security`」后语义显形。
   （详见 §1「反向确证」。）
2. **`grep -v` 破坏 YAML 缩进**：删除 `field-security` 时用 `grep -v -E` 按行过滤，
   误删了 `fields:` 上一层的缩进，导致 YAML 解析失败（exit 1）。
   改用 python 精确匹配行首缩进后才得到有效实验。

⇒ **若无这两次复核，本报告 §1 的「切 v2 是实质覆盖」与 §3 的「负例仍有效」
都可能得出相反结论。**

---

## 9. 给 owner 的三个决策点

1. **GAP-012 的 L2 语义裁决**（🔴 最贵的一条）：L2 取 PS 授予并集，还是取输入契约基线？
   这是语义决策，不是实现细节。两边都有代价，见 GAP-012「补齐的前置条件」第 1 条。
2. **GAP-014 的排期修正**（🔴 新发现）：**S6a 全做完，`presentation.x6` 的 6 个
   `generated_target` 断言仍有 3 个（compose / emphasis / `data_projection.derived`）
   无 v2 等价物。** S6a 的增量是 interact / layout / blocks，**不含 compose / emphasis**。
   ⇒ **「等 S6a 就能关掉 GAP-011」是错误的排期假设**，需另开批次。
3. **本批对任务书的偏离**（§3 / §7-2）：未删除 10 个负例 ⇒ 计数未降。
   若 owner 认为仍应在 B-3 前删除，请指示——但**删除方式必须是让它们变红，
   不是改写成恒真**。