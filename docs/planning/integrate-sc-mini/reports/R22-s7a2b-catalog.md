# R22-S7a-2b 切片 1 交付报告：分析轨的 `catalog.json` 投影

- **日期**：2026-10-12
- **任务**：[S7a-analytics-compile](../tasks/S7a-analytics-compile.md) 目标 4（`catalog.json` 投影）
- **分支**：`integrate/sc-mini`；基线 `fc9c384`
- **性质**：代码（Go）+ conformance golden + 单测
- **状态**：**已交付**（`catalog.json` 可生成、落盘、有能变红的断言），**未提交**（按要求留给 lead 统一提交）

---

## 1. 一句话结论

`catalog.json` 已由 `scc analytics <app> -o out` 编译期产出并落盘，内容为**主体授权的可查询字段表 + 与 S4 reporting **共用同一份定义**的 spec 闭集词汇 + 本应用 reporting 指标的投影**；它由 conformance 的逐字节 artifact 闸门钉住（`analytics.x6` T0 **87 → 88**），三次人工注入（污染 golden / 去掉授权裁剪 / 污染闭集）全部变红并精确指名 `catalog.json:<行>`。

---

## 2. 改动清单

| 文件:行号 | 改了什么 |
|---|---|
| `internal/analytics/catalog.go`（新增，366 行） | `Catalog`/`CatalogField`/`SpecVocabulary`/`EntityMetrics` 等投影类型 + `BuildCatalog(snap, cap, subject)`。字段表只列**可查询**字段（来自 `Snapshot.FieldVisibilityOf`），闭集全部读 `internal/pattern` accessor（见 §5.1），metrics 段投影 `capir.ReportCapabilities` 并对消费字段做同一套授权判定 |
| `cmd/scc/analytics.go:211-226` | 在写完 `analytics.json` 后投影并落盘 `catalog.json`；`Scope note` 注释（:38）更新为 catalog 已产出 |
| `internal/conformance/analytics_artifacts.go:83,113-123,211-238,268-278` | `compileAnalyticsArtifacts` 增返 `*analytics.Catalog`（与编译同一 snapshot 构建）；`produced["catalog.json"]` 纳入逐字节比较；新增 `marshalAnalyticsCatalog`（与 CLI 同一编码器） |
| `internal/conformance/analytics_artifact_test.go:58` | 正对照的 artifact 计数断言 11 → 12（5 query × 2 dialect + manifest + catalog） |
| `internal/conformance/analytics_artifact_test.go:170-205` | 新增 `TestAnalyticsCatalogGoldenGoesRedOnAuthorizationChange`：投毒 `business.ir.yaml`（去掉 `remark` 的 `sensitive: true`），断言 runner 变红且报错**指名 `catalog.json`** 与 `first difference at` |
| `internal/analytics/catalog_test.go`（新增，215 行） | 4 个单测：只列可查询字段 + basis；闭集 == 共享 accessor 输出；metrics 投影丢弃越权项；逐字节确定性 |
| `conformance/extensions/analytics.x6/expected/catalog.json`（新增 golden） | 12 个 golden 之一；`subject: "finance"`（conformance 的 `analyticsSubject`） |

**既有文件零行为改动**：`sqlgen.go` / `snapshot.go` / `compile.go` / `analyze` 的负数 runner / `runner.go` 均未触碰。`reporting.x6` / `wire.x6` / `service.x6` conformance 聚合 **PASS**（§6）。

---

## 3. 判别力注入记录

> 本项目的先例是「某个 golden 从未被真正比较，塞进垃圾后 conformance 仍 exit 0」。以下三次注入各自针对**不同失效模式**，均在实测中变红。

| # | 注入位置 | 注入内容 | 闸门反应（原文） | 恢复 |
|---|---|---|---|---|
| **A** | **golden 文件** `expected/catalog.json:93` | `"median"` → `"median_garbage"` | `conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:` / `first difference at catalog.json:94` / `golden: "median_garbage",` | 复原 → T0 88 PASS |
| **B** | **产物源码** `catalog.go:181` | 授权裁剪短路：`reason != Visible` → `false && reason != Visible`（等价于「列出所有字段，包括 sensitive/write_only」） | `1 artifact(s) differ` / `first difference at catalog.json:70`（`remark` 行被插入处） | 复原 → PASS |
| **C** | **产物源码** `catalog.go:210` | 投影的 agg 闭集追加 `"median_garbage"` | `1 artifact(s) differ` / `first difference at catalog.json:96` | 复原 → PASS |

**为什么三次都要做**：

- **A 证「golden 被真正读取」**。若 runner 把 `catalog.json` 放进了 `produced` 却从不读 golden，污染 golden 后 conformance 仍是绿的——这正是本项目发生过的「绿而空」。A 变红 ⇒ 比较确实发生。
- **B 证「产物本身被比较、且授权投影有判别力」**。它模拟最危险的一类缺陷：catalog 停止遵守可见性分级，把 `sensitive` 字段名登出来。错误行号 70 落在 `Visit` 字段列表中 `remark` 应在的位置。
- **C 证「闭集段落也被钉住」**。B 只覆盖字段表；若 golden 只比对 fields 段，C 会是绿的。C 在闭集段变红 ⇒ 三段内容都在 golden 内。

**自动化判别力（可回归、非一次性）**：`TestAnalyticsCatalogGoldenGoesRedOnAuthorizationChange`（`analytics_artifact_test.go:180`）把 B 的场景固化为测试：改 `business.ir.yaml` 的字段分级 ⇒ 只有 `catalog.json` 字节可变 ⇒ 断言变红且**指名文件与 diff 行**（而非泛指「出错」）。已实测 `--- PASS`（§6）。它是「runner 自身可被证伪」的常驻证据。

---

## 4. 诚实声明

### 4.1 哪些是**实测**
- `scc analytics conformance/extensions/analytics.x6/input -o … --backend laravel` **exit 0**，产出 `analytics.ir.json` / `analytics.json` / `sql/**` / **`catalog.json`**。
- `analytics.x6` conformance：**T0 88 passed / 0 skipped**（S7a-2a 报告为 87，增量 1 = catalog.json 一条）。
- 注入 A/B/C 的**原文报错**（§3）均为实跑复制。
- `TestAnalyticsCatalogGoldenGoesRedOnAuthorizationChange` 与 `TestAnalyticsArtifactRunnerPassesItsOwnGoldens` 均 `--- PASS`。
- `go test ./internal/analytics ./internal/conformance ./internal/pattern` 全 PASS；`go vet` 三包干净。
- **确定性**：同一输入连跑两次，`diff -r` 全部产物**逐字节一致**（含 `catalog.json`）。
- **metrics 段**：对 `examples/crm`（声明了 reporting 的 metrics/ranges/dimensions/breakdowns/via）实跑，projection 正确展开 5 个 metric、6 个 range、2 个 dimension（含 `via: customer → level` 解析）、2 个 breakdown。
- **无 ReadShape 依赖**（两种独立手段复验）：Grep 工具 + `/usr/bin/grep` 在 `internal/analytics/` 全域搜 `ReadShape`，**仅命中 `catalog.go` 注释的 2 行**（:17、:19），无任何代码引用。

### 4.2 哪些是**推演**（未经端到端实测）
- **metrics 段的授权过滤**：仅在**手搭 CapIR** 的单测（`TestCatalogProjectsMetricsAndDropsUnauthorizedOnes`）里验证过「消费 sensitive 字段的 metric/dimension/breakdown 被丢弃」。**conformance 底样没有 reporting pattern**（其 `business.ir.yaml` 只声明 `crud`），所以这条路径**没有被 conformance golden 覆盖**。`examples/crm` 实跑证明了**正常投影**，但 CRM 里没有「越权 metric」样本，故**过滤分支未在真实入口上实测**。
- **via 链解析失败即丢弃**（`dimensionAuthorized`/`viaTerminal`）：为 fail-closed 的防御分支，**未构造出真实触发样本**。若它真的触发会**静默丢弃**该 dimension（属小 fail-open，已在注释标明）。
- 「catalog 不泄漏禁止字段 ⇒ 只列可查询字段」是**我对任务书的解读**（依据：背景段「catalog 来自业务**可查询**字段与主体授权」+ 验收「catalog/run 不能泄漏禁止字段」），**非 owner 明确裁决**——见 §5.3。

### 4.3 未执行 / 未完成
- **未跑全量 T2/T1**（含 npm/typecheck）；`presentation.x6` / `actions.x6` 未跑。本批不触碰前端路径，风险低，但**未实测**。
- **未跑全量 `go test ./...`**（按低本钱纪律只跑相关包）。
- **未提交**（按要求）。

---

## 5. 阻塞项与建议

### 5.1 闭集是否共用？——**是，共用；未发现第二份拷贝**（正面结论 + 证据）
`catalog.go:204-217` 的 `specVocabulary()` **全部**读共享 accessor，本身不持有任何取值集合：

- reporting 侧：`pattern.ReportAggs()` / `ReportPeriods()` / `ReportRangeKinds()` / `ReportBuckets()` / `ReportFilterOps()` / `NumericFieldTypes()` / `TemporalFieldTypes()` / `SystemDateFields()` / `MaxViaDepth()`。
- 分析侧：`analytics.Orders` / `CompareKinds` / `RequireLinkKinds` / `SupportedVersions`（`types.go` 的唯一声明）。

**证据**：`/usr/bin/grep -E '"(count|count_distinct|sum|avg|median|min|max|calendar|rolling|quarter|planned|done)"' internal/analytics/catalog.go` → **exit 1（零命中）**，即 catalog 里没有任何闭集字面量。⇒ **没有第三份拷贝，也未改写闭集**，无需报停。
`TestCatalogClosedSetsAreTheSharedDefinition` 进一步把该不变式固化为断言（oracle = 共享 accessor）；accessor → reporting 自身定义的链路由 S7a-1 的 `TestReportingVocabularyIsTheSingleAuthority` 覆盖，两者串起来闭合。

> ⚠️ **一处需 owner 知悉的既有张力（我未改动）**：`analytics.json`（S7a-2a 已交付）的 `rejected_fields` **含被拒字段的名字与原因**，而本批 `catalog.json` 按「不泄漏禁止字段」**完全不列**。两个 artifact 对「能否点名禁止字段」的口径**不一致**。两者用途不同（前者是编译诊断留痕、后者是交给 skill/运行时的授权面），可能都正确；但若「不泄漏」是硬产品规则，`analytics.json` 需另案处理。**列为决策项，不在本批处理**（任务书明确 `analytics.json` 结构改动❌）。

### 5.2 `.agents/skills/<app>-analytics/SKILL.md` 的 once 策略（待 owner 裁）
本批**未做**。catalog 的字段表按 **subject** 分叉，而 SKILL.md 是**每 app 一个文件**：若 skill 要引用 catalog 的字段表，则「once 还是每次重写」取决于是否把 `--subject` 编入 skill。**建议**：skill = once（静态词汇 + 用法），字段表不内联进 skill 而由运行时按 subject 取 catalog。**此判断需 owner 确认**，本批不越界实现。

### 5.3 需 owner 确认的解读
「catalog 字段表只列可查询字段（连字段名都不出现）」是我的解读。sc-mini 参考实现（`FormatCatalog`）反而**列出全部字段并加 auth 标记**。本仓任务书的字面表述（「可查询字段」+「不能泄漏禁止字段」）支持我的选择，但**若 owner 要的是 sc-mini 的「全列 + 标记」**，改动很小（`catalog.go:181-196` 去掉 `continue`，改为给被拒字段加 `"basis": "<reason>"`）。**请裁**。

---

## 6. 证据快照（实测命令与输出摘要）

```
$ regress.sh conformance analytics.x6
  PASS  conformance analytics.x6

$ scc conformance --level all --extension analytics.x6
  T0 compiler: 88 passed, 0 skipped      # S7a-2a 为 87；+1 = catalog.json

$ regress.sh conformance reporting.x6 wire.x6 service.x6
  PASS  conformance reporting.x6 wire.x6 service.x6   # 既有扩展零漂移

$ regress.sh test ./internal/analytics ./internal/conformance ./internal/pattern
  PASS  ./internal/analytics
  PASS  ./internal/conformance
  PASS  ./internal/pattern

$ diff -r /tmp/det1 /tmp/det2     # 两次 compile
  DETERMINISTIC: identical
```

**prod 二进制**：`/tmp/scc-regress/integrate-sc-mini-501/scc`（`regress.sh build` 产出，非仓库根陈旧 `./scc`）。

---

## 7. 改动文件清单（供 lead 提交；**我未提交**）

```
 M cmd/scc/analytics.go
 M internal/conformance/analytics_artifacts.go
 M internal/conformance/analytics_artifact_test.go
?? internal/analytics/catalog.go
?? internal/analytics/catalog_test.go
?? conformance/extensions/analytics.x6/expected/catalog.json
```

无其它文件被本 agent 触碰（并行 agent 的在途改动未动、未 add）。
