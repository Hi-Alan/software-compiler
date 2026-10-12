# R11 —— `EntityCapabilities` 零消费字段的分类处置

批次：R11（`internal/capir.EntityCapabilities` 四个「声明了但没有消费点」的字段）
基线：`0835291`（§25 B-3a 完成，5 处 v1 断言已切 v2）

## 0. 结论摘要

| # | 字段 | 处置 | 一句话理由 |
|---|------|------|-----------|
| 1 | `ValidationKinds`<br>`types.go:81` | **接线**（生产 + 消费 + 回归） | `patterns/registry/tree.yaml:400` 的**已批准示例**逐字要求 `validations: [...]` 出现在 capability IR 上，而 `tree.go` 从不投影它 ⇒ 这是**注册表契约缺口**，不是设计委托 |
| 2 | `Paginated`<br>`types.go:116` | **登记 pending**（`pagination:host_caps`） | 生产者属未批准的 `search` pattern（⛔ owner 级）；把 `Paginated=false` 解释成「不分页」会对**每个实体**改行为 |
| 3 | `PerContextPageSizeOverrides`<br>`types.go:121` | **登记 pending**（同上，同一 key） | 同上；且它连生产者都没有 |
| 4 | `OptimisticLockField`<br>`types.go:95` | **接线**（载体 + 回归） | 真实的断裂：guard 表达式里带了字段名，但 **target IR 里没有任何载体**说明要比哪个列 |
| 5 | `CodeField`<br>`types.go:64` | **接线**（载体 + 回归） | `CatalogMeta` 五个同族全部已接线，唯独它被丢弃；零输入使用 ⇒ 零行为变更 |

「接线」3 项、「登记 pending」2 项、「移除」0 项。

---

## 1. `ValidationKinds` —— 接线

### 1.1 定性：这是缺口，不是「推给运行时」

`types.go:76-80` 的注释说 *「runtime data checks … compile-time only projects intent」*，
容易被读成「编译期只声明、执行交给运行时，所以没有消费点是设计使然」。
**实测否掉了这个读法**：

- `patterns/registry/tree.yaml:133-138` 在 `validation_kinds:` 下**逐条列出**
  `acyclic / not_self_parent / not_descendant_parent / root_mode`；
- `tree.yaml:189-198` 有对应的 expansion 算子 `op: project_validation_intents`；
- `tree.yaml:400` 的**已批准示例**（`expected_candidate_capability_ir`）逐字写着
  `validations: [acyclic, not_self_parent, not_descendant_parent, root_mode]`；
- 而 `internal/pattern/tree.go:134-143`（改动前）只投影 `QueryIntents`，**没有 `ValidationKinds`**。

即：注册表把它当作**必须出现在 capability IR 上的契约**，实现侧漏了。
同族的 `QueryIntents` 已经在 TIR 上（`tir2/tir2.go:159` ← `lower.go:573`），
`ValidationKinds` 连 TIR 都没进 —— 落差不只是「没执行」，是**IR 无法表达**。

⚠️ 注释里的 *「actual enforcement belongs to Target/Middleware」*（`tree.yaml:197`）
只约束**执行**，不豁免**投影**。本批做的是投影，不假装做执行。

### 1.2 改法

| 文件 | 改动 |
|------|------|
| `internal/pattern/tree.go:119-124` | 新增 `vk`，按注册表顺序投影四条检查（两种 root mode 同集：单亲层次下 acyclic / self-parent / descendant-parent 三条恒成立，与 root policy 无关） |
| `internal/pattern/tree.go:141` | `ValidationKinds: vk` 进 `EntityCapabilities` |
| `internal/tir2/tir2.go:160-167` | `Tree` 新增 `ValidationKinds []string \`yaml:"validation_kinds,omitempty"\`` |
| `internal/lower/lower.go:573` | `l.tree()` 复制该字段到 TIR（与 `QueryIntents` 同一载体、同一手法） |
| `internal/capir/types.go:79-81` | 注释更新（原注释未说明消费路径）；`HasSemanticContent` 补 `len(e.ValidationKinds) != 0` |

### 1.3 反向证

| 破坏动作 | 测试 | 结果 |
|---------|------|------|
| 摘掉**生产者**（`vk` 置 nil） | `TestTreeExpandHappyPath`（`pattern/tree_test.go`） | 🔴 **FAIL** |
| 摘掉**消费者**（`lower.go` 少一行） | `TestLowerCarriesTreeValidationKinds`（`lower/zero_consumption_test.go`） | 🔴 **FAIL** |
| 端到端（`led-erp` 真跑 v2 管线） | `TestV2IRGolden/led-erp` + `TestV2Relations` 新断言 | ✅ 转绿 |

### 1.4 golden 影响（1 文件 5 行，已逐行核对）

只有 `examples/led-erp` 用了 tree pattern（`grep -rn "name: tree" conformance/ examples/`
只命中 `examples/led-erp/business.ir.yaml:91`）。漂移**恰好**是这 5 行：

```yaml
         query_intents:
             - list_roots
             - list_children
             - subtree
+        validation_kinds:
+            - acyclic
+            - not_self_parent
+            - not_descendant_parent
+            - root_mode
```

`internal/conformance/runner.go:157/306/414` 字节比对的是 **v1** `capability.ir.yaml`；
conformance 的 3 个样本**都不含 tree pattern**（已 grep 确认），所以 v1 字节面**零影响**，
只有 v2 golden 需要重生成。`git diff --stat` 复核：`1 file changed, 5 insertions(+)`。

---

## 2. `Paginated` + `PerContextPageSizeOverrides` —— 登记 pending

### 2.1 为什么不是「接线」

两项的注释（`types.go:108-115`）自己就把答案写清楚了：

> *No pattern projects these caps yet (S3-0 §8 F7: merge carries them, no Expand sets
> them), so they are zero on every capability IR today and the target vocabulary's
> declared defaults apply… A future pattern that projects a declared cap overrides the
> target default.*

生产者本应是 `search` pattern，而 `patterns/registry/search.yaml` 是
`status: proposal-draft` / `normative_status: level-2-proposed`。
**把它从 proposal 提升到 accepted 是 owner 级决策**（⛔ 本批明确不做）。

那么「消费侧加个 if」行不行？不行，而且理由比「没生产者」更强：

- 消费侧现状（`internal/projection/requests.go:59`）是**无条件** `rp.Mode = "page"`，
  同族 4 个字段全部已接线、连错误处理都有（`:72-76` 两条诊断）；
- 若按字面实现「`Paginated=false` ⇒ 抑制分页」，那么**今天每一个实体**都会因此
  丢掉分页 —— 因为没有任何 pattern 能把它设成 true；
- `00-decisions.md:200` 的 v1 等价要求**明列分页 envelope**。
  ⇒ 那是**行为变更**，不是补缺口。

### 2.2 为什么是「pending」而不是「就这样」

注释的原意是「未来 pattern 覆盖 target 默认值」的**机制**。
机制的前提是**这个字段可见**。一个恒为 false、无人读、也不在任何清单里的字段，
既不能证明机制存在，也不能在 `search` 落地时提醒任何人它还没接 ——
它就是 lead 说的「零消费的孤儿」。

所以正确处置是**让它可见**：`collectPending` 里加

```go
if ec.Paginated || len(ec.PerContextPageSizeOverrides) != 0 {
    l.pend["pagination:host_caps"] = true
}
```

这**不是**给所有实体挂一个假 pending —— 条件挂在「真的声明了这两个 cap 之一」上。
今天没人声明 ⇒ 不触发 ⇒ **conformance 计数与 golden 全部不动**（已验证）；
`search` 一旦被接受并开始投影，它们**自动**变成可见的未实现项。

选**一个** key 而不是两个：两项是同一个机制的两半（总闸门 + 每上下文覆盖），
生产者同属 `search`，拆成两个 key 只会让同一个 pattern 的缺口裂成两条噪音。

### 2.3 反向证

| 破坏动作 | 测试 | 结果 |
|---------|------|------|
| 摘掉 pending 注册 | `TestCollectPendingPaginationHostCaps`（两个子用例） | 🔴 **FAIL ×2** |
| 反向：未声明时**不得**触发 | `TestCollectPendingNoPaginationPendingWhenUndeclared` | ✅ 绿（防空挂） |

---

## 3. `OptimisticLockField` —— 接线

### 3.1 定性：断裂在「target IR 里没有载体」

`internal/pattern/crud_behaviors.go:145-147` 确实生成了 guard：

```go
Guard: capir.ActionGuard{Action: "update", Expression: cfg.OptimisticLockField + " = {latest}"}
```

⚠️ **取证修正**：lead 来信说这行在 `internal/render/.../crud_behaviors.go`，
实际在 **`internal/pattern/crud_behaviors.go:147`**，且读的是
**pattern 自己的 `cfg.OptimisticLockField`**（`crud_behaviors.go:44` 的私有 config 结构），
**不是** `capir.EntityCapabilities.OptimisticLockField`。
两处字段同名，容易误判成「已经消费了」—— 这正是它看起来没坏的原因。

真实的断裂是：`capir` 侧那个字段被 `merge.go:171` 搬运、被
`HasSemanticContent`（`types.go:453`）读取，但**从未进入 target IR**。
后果：一个**读 IR 而不是解析 guard 字符串**的 target，无从知道要比哪个列。

### 3.2 改法

`internal/tir2/tir2.go` 的 `Entity` 上、与 `SoftDelete`/`DeletedAtColumn` 并列加
`OptimisticLock bool` + `OptimisticLockField string`；
`internal/lower/fields.go` 在 soft-delete 块**之外**接线
（乐观锁与删除策略正交 —— 原代码把两者混在一个 `if` 里，容易被误读成绑定关系）。

### 3.3 为什么这是零行为变更

两种独立手段核实 `optimistic_lock` 在**任何输入**里都不出现：

- shell `grep -rn "optimistic_lock" --include='*.yaml' .` → 只命中
  `patterns/registry/*.yaml`（注册表**声明**），零命中 `conformance/` `examples/` `testdata/`；
- Grep 工具 `glob=*.yaml` 全仓搜索 → 同样只命中注册表。

⇒ 今天所有 entity 的 `out.OptimisticLock` 恒为 false，`omitempty` 使序列化**逐字节不变**
（6 个 v2ir golden 样本全绿已证）。

### 3.4 反向证

| 破坏动作 | 测试 | 结果 |
|---------|------|------|
| 摘掉接线 | `TestLowerCarriesOptimisticLockField` | 🔴 **FAIL** |
| 反向：未声明时不得凭空出现 | `TestLowerOptimisticLockAbsentWhenUndeclared` | ✅ 绿（防空挂） |

---

## 4. `CodeField` —— 接线

`CatalogMeta`（`tir2/tir2.go:165-180`）已承载
`Role / DisplayField / DisplayColumn / SentinelField / SortField / AllowInactive`，
**唯独 `CodeField` 没接**（`capir` 侧由 `pattern/lookup.go:116` 生产）。

它与 `DisplayField` 是**不同轴**：DisplayField 是人读的标签，CodeField 是
保存引用所锚定的稳定标识 ⇒ 独立字段，不并入 display 对。

接线：`tir2.CatalogMeta.CodeField` + `lower/fields.go:74`。
**零 golden 影响**：`code_field` 在 `examples/` `conformance/` `internal/compile/testdata/`
全无出现（两种手段确认），且 `internal/conformance/closedset.go` 未登记 catalog 相关闭集。

**反向证**：摘掉 `CodeField: ec.CodeField` → `TestLowerCarriesCatalogCodeField` 🔴 **FAIL**
（该测试同时断言 `DisplayField` 未回归）。

---

## 5. conformance 计数

| 口径 | 期望 | 实测 | 结论 |
|------|------|------|------|
| 单跑 T0（`TestLevel2CumulativeSuite`） | **50** | 50 ✅ | 不变 |
| 聚合 T0（`TestPresentationExtensionSuite`） | **77** | 77 ✅ | 不变 |

⚠️ 计数断言的真实位置是 `internal/conformance/runner_test.go:52` 与 `:81`。
第一次用 `-run 'TestT0|TestConformance|TestRunner'` 时得到
`ok ... [no tests to run]` —— **这正是 lead 警告的假绿**：正则没匹配到任何测试，
Go 仍报 `ok`。改用真实函数名并带 `-v` 复核，两条都 `=== RUN` 且 `--- PASS`。

### pending 清单口径

`collectPending` 新增 `pagination:host_caps`，但**条件触发**（§2.2），
今天没有任何 host 声明这两个 cap ⇒ **不触发**。

- `internal/compile/capabilities_probe_test.go:37-53` 断言 pending **精确等于 15 项**
  —— **未修改**，仍为 15 项（`TestCapabilitiesProbePendingAndDiagnostics` 等 3 条实测绿）；
- conformance golden 内嵌 pending 列表（`backend.ir.v2.yaml:1338-1340` 只有
  `dp:l1` / `dp:l4`）—— **未受影响**，因为新 key 不触发。

⇒ **pending 产出零变化，探针零修改，计数零变化。**

---

## 6. 验收自检

| 判据 | 结果 |
|------|------|
| 全仓 `go build ./...` 绿（非单包） | ✅ 退出码 0 |
| `regress.sh test ./internal/lower ./internal/projection ./internal/render/... ./internal/capir` | ✅ 全 PASS（`capir` 为 `SKIP: no test files`，非失败） |
| 全仓 `go test ./internal/...` | ✅ 24 个包全绿，含 `conformance` / `compile` / `pass`（v1 字节比对套件） |
| T0 单跑 50 / 聚合 77 | ✅ 不变（带 `-v` 核对实际 RUN） |
| 反向证 | ✅ 5 条全红，逐条记录于各节 |
| conformance 计数口径 | ✅ 未变；pending 产出零变化，探针未改 |

⚠️ **反向证方法说明**：全部用 `-v` 并核对 `=== RUN` 行。
第 3 次破坏（pagination pending）特意带子用例，确认 2 个子测试都真的跑了并都红。

---

## 7. 未完成 / 越界项（如实记录）

1. **`search` pattern 的 status 提升** —— ⛔ owner 级决策，本批未动。
   `Paginated` / `PerContextPageSizeOverrides` 的 pending 要转成真正接线，
   前提是 `patterns/registry/search.yaml` 从 `proposal-draft` 转 accepted。**未做。**
2. **`PerContextPageSizeOverrides` 连 merge 都不搬运** ——
   `internal/pattern/merge.go:467-497` 的分页合并块处理了
   `Paginated / CursorSupport / StableSortColumn / DefaultPageSize / MaxPageSize`，
   **独缺 `PerContextPageSizeOverrides`**。
   本批**未修**：它当前无生产者、无消费者，修它等于为一个尚不存在的声明铺路，
   且属于 owner 决策的下游。**已登记为已知缺口。**
3. **`DisplayI18n`（`types.go:63`）** —— lead 的批次说明把它排在第 3 类，
   本批**未处理**（4+1 项已占满本批预算）。它与 `CodeField` 同族同判定，
   接线手法可直接照搬 `CodeField`（给 `CatalogMeta` 加一个 `display_i18n` 载体）。
4. **未触碰** `internal/conformance/`（B 批刚切完，余量工作）与
   `internal/compile/compile.go` 的 v1 路径。
   ⚠️ 工作区里 `internal/conformance/runner.go` 有**并行 agent 的在途改动**
   （x6 → v2 golden 迁移，67 insertions），**非本批产出**，已从本批提交中排除。