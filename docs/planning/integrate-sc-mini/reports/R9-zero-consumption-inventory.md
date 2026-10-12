# R9：`EntityCapabilities` 零消费字段逐项清单

> 调研产出，供 owner 逐项裁决「接线 / 标 pending / 移除」。
> ⛔ 本轮**只出清单与证据，未改任何 `.go` / conformance / golden，未 commit**。
> 产出时间：R9 批次（`integrate/sc-mini` worktree）。

---

## 0. 方法与本机陷阱复现记录（先说清楚「零消费」怎么证的）

任务书要求两手段复验。实际执行中**踩到了两个陷阱，都必须记录**，否则下面的
「零消费」结论本身不可信。

### 陷阱 A：`grep -E` + `\b` 在本机会静默返回 0

本机 `grep --version` = **toybox 0.8.13 (not GNU grep)**。BSD/toybox 的 ERE
**不支持 `\b`**：

```
$ grep -rEn "\.Endpoints\b" internal/lower --include='*.go' | grep -v _test | wc -l
0                      # ← 静默 0，假的
$ grep -rEn "\.Endpoints"  internal/lower --include='*.go' | grep -v _test | wc -l
7                      # ← 真的
```

**第一轮全字段扫描因此返回了 58 个字段全部 0 命中**，与手工对照矛盾。
处置：改用**显式字符类** `\.FIELD([^A-Za-z0-9_]|$)` 作词边界，重跑。

### 陷阱 B：shell 变量里的目录列表**不被分词**（比陷阱 A 更隐蔽）

```bash
CONS="internal/lower internal/projection ..."
grep -rEn "$pat" $CONS ...     # ← 整串被当成【一个文件名】
```

`for d in $CONS` 打印出 `MISSING internal/lower internal/projection ...`
（整串一行）证实了这一点。**结果同样是静默 0**，且不会报错。
处置：目录列表**内联**进命令，不用变量。

> 这两条与项目记忆里登记的「拿 4 样本成立的公式当普适规律」同类：
> **一个「查不到」的结果，必须先验证查询本身能不能查到东西**，否则
> 「零消费」和「查询坏了」不可区分。

### 最终判据

一个字段判为「零消费」，需**同时**满足：

| 手段 | 范围 | 结果 |
|---|---|---|
| Grep 工具（ripgrep，独立引擎） | `internal/**/*.go` | 仅命中定义 `types.go` / 生产者 `internal/pattern/**` / 测试 |
| shell `grep -E`（字符类词边界） | `internal/{lower,projection,pass,compile,conformance,render,analytics,prespec,presentation,sra,buildinfo}` + `cmd` | 0 |
| shell `grep -E` | `templates/**/*.jet`（342 个文件，**`go test` 不编译模板**） | 0 |

**「消费点」的定义**：读该字段且把结果推进产物（TIR / pending / 诊断 / IR）的代码。
`internal/pattern/**` 是**生产者**（Expand 赋值 + merge 归并），**不算消费点**；
`capir.HasSemanticContent()`（`types.go:433-462`）是**存在性判定**，也不是消费点
（它只回答「有没有语义内容」，不改变任何产物）。二者均单独标注。

---

## 1. 数量核对：计划文档的「14」是 **14 个 Pattern**，不是 14 个字段

⚠️ **这是本报告最重要的发现之一，直接改变 owner 的裁决单位。**

`S3-0-decisions.md:454` 写「D3 三档中另 **14 个**零消费能力」。追到源头
`S3-0-estimate.md:452`，该行的粒度是**Pattern 名**，共 14 个：

```
notification、audit-log、approval、sequence、snapshot、ledger、import-export、
reporting、assignment、stakeholder、webhook、validation、attachment、
permission-propagation
```

⇒ **「14 个」计的是 Pattern，不是 `EntityCapabilities` 的字段。**

这个差异有实际后果：其中一个 Pattern（`import-export`）的字段
**已有真实消费点**（`lower/export.go:24-140` 消费 `Export.Format/Columns/Filters/Scope.Range`），
另一个（`reporting`）在 S4-B 之后也大幅接线了。若按「14 个字段」理解并逐个找对应字段，
会得出「零消费字段数 ≈ 14」的错误等式。

### 我的实际计数

| 口径 | 数量 | 说明 |
|---|---|---|
| Pattern 级（计划文档口径） | **14** | 与 `S3-0-estimate.md:452` 完全吻合 |
| `EntityCapabilities` **顶层字段**级，真零消费 | **18** | 见 §2，粒度是字段 |
| 含嵌套结构体内部字段的真零消费 | **43** | 见 §3，展开到二级 |

**结论：「14」这个数字本身是准确的**（Pattern 口径）。但它**不能**用来推断
字段数。若 owner 的裁决单位是**字段**（任务书要求的是字段表），实际是 **18 个顶层字段**。

> ⛔ 我没有为了对齐 14 而调整口径。按 Pattern 口径是 14，按字段口径是 18，
> 两个数都对，但**单位不同**。把两者混用正是 S3-0 §3.4 那个待裁决项的成因。

---

## 2. 顶层字段完整清单（58 个字段）

「消费点」列给出真实消费者；`pattern/*` 已在表头声明为**生产者**，不计入。

### 2.1 建议「接线」——有 v1 等价要求，或语义上明显该有消费点

| 字段 | 定义 | 消费点 | 建议 | 理由 |
|---|---|---|---|---|
| `DefaultPageSize` | `types.go:119` | `projection/requests.go:60-61` | 保持 | 已接线 |
| `MaxPageSize` | `types.go:120` | `projection/requests.go:63-64` | 保持 | 已接线 |
| `CursorSupport` | `types.go:117` | `projection/requests.go:67,75` | 保持 | 已接线 |
| `StableSortColumn` | `types.go:118` | `projection/requests.go:69,75` | 保持 | 已接线，且有负向断言 `requests_test.go:54` |
| `MultiCompany` | `types.go:160` | `lower/endpoint.go:81-90`、`lower/lower.go:336`、`pass/multicompany_lower.go:19-38` | 保持 | 已接线；`CrossPartition` 非 `none` 显式 pending |
| `DocumentFlow` | `types.go:152` | `lower/documentflow.go:16-57`、`pass/documentflow_lower.go:24-114` | 保持 | 已接线 |

### 2.2 建议「标 pending」——整块 Pattern 未执行，探针已锁定

这 9 个顶层字段各自承载一个**整块未接线 Pattern 的全部信息**。它们**不是缺口**——
`lower/lower.go:52-72` 的 `batchPatterns` 已把它们排除，`collectPending`
（`lower.go:275-356`）会为每个未接线 Pattern 登记 `pattern:<name>`，
`capabilities_probe_test.go:37-53` 用 `wantProbePending` 断言 pending **精确等于** 15 项。

**处置：已 pending，无需 owner 逐项裁决。**

| 字段 | 定义 | 承载 Pattern | pending 证据 |
|---|---|---|---|
| `Notification` | `types.go:100` | notification | `lower.go:292` → `pattern:notification` |
| `AuditLog` | `types.go:101` | audit-log | `lower.go:292` → `pattern:audit-log` |
| `Sequence` | `types.go:106` | sequence | `lower.go:292` → `pattern:sequence` |
| `WebhookEndpoints` | `types.go:127` | webhook | `lower.go:292` → `pattern:webhook` |
| `AllowedWebhookEvents` | `types.go:129` | webhook | 同上 |
| `Snapshot` | `types.go:156` | snapshot | `lower.go:292` → `pattern:snapshot` |
| `Ledger` | `types.go:147` | ledger | `lower.go:292` → `pattern:ledger` |
| `Assignment` | `types.go:142` | assignment | `lower.go:292` → `pattern:assignment` |
| `Stakeholder` | `types.go:139` | stakeholder | `lower.go:292` → `pattern:stakeholder` |

⚠️ **注意**：`collectPending` 只在 `!batchPatterns[p]` 时登记，即**Pattern 级** pending。
这些字段的**内部子字段**（见 §3）并未被逐个区分——这是 pending 粒度的已知粗放处。

### 2.3 ⚠️ 疑似缺口——「有 v1 等价要求 / 语义上明显该有消费点」却零消费

**这组是本报告的最高价值部分。** 这不是「设计上的 pending」，是**实现缺口**。

| # | 字段 | 定义 | 消费点 | 建议 | 缺口理由 |
|---|---|---|---|---|---|
| **G1** | `QueryIntents` | `types.go:80` | **部分**：`lower/lower.go:573` 投影到 `tir2.Tree.QueryIntents`；`projection/requests.go:101` 消费。但 `types.go:76-79` 注释声明的 `list_roots/list_children/subtree` 遍历意图**无运行时执行点** | **接线（高亮）** | 注释明写「the Target MUST implement」。投影 ≠ 执行。`v2_relations_test.go:288` 只断言长度=3，**不断言这 3 个意图被执行** ⇒ 缺口被测试掩盖 |
| **G2** | `ValidationKinds` | `types.go:81` | **零**（仅 `merge.go:436,465` 生产者） | **接线（高亮）** | 注释明写「runtime data checks this host's edges must reject (acyclic / not_self_parent / not_descendant_parent / root_mode)」——这是**正确性不变量**。声明了环检测却无环检测 ⇒ 数据完整性无保护。同组的 `QueryIntents` 至少进了 TIR，`ValidationKinds` 连 TIR 都没有 |
| **G3** | `OptimisticLockField` | `types.go:95` | **零消费**（`merge.go:171,174-175` 生产者；`types.go:453` `HasSemanticContent` 判定） | **接线（高亮）** | `types.go:88-90` 注释：「names the version field the backend **MUST** compare on update (enforced by adding a guard in the interaction phase)」。`crud_behaviors.go:145-147` 确实生成了 `ActionGuard{Expression: field + " = {latest}"}`，但**该 guard 经 `EndpointCap.Guards` 是否真的到达产物**需复核（见 G4）。同组的 `OptimisticLock` bool 有 pending 登记（`lower.go:296-298`），**但 lock_field 本身无任何可见性** |
| **G4** | `Paginated` | `types.go:116` | **零消费**（`merge.go:469-484` 生产者） | **接线（高亮）** | 注释：「Emits Paginated=true on the host」。`00-decisions.md:200` **v1 等价要求**明列「分页 envelope」。同组的 `DefaultPageSize`/`MaxPageSize`/`CursorSupport`/`StableSortColumn` **全部已接线**（`requests.go:60-75`），**唯独 `Paginated` 这个总闸门零消费** ⇒ 一个孤儿开关。同组的 `PerContextPageSizeOverrides`（G5）同病 |
| **G5** | `PerContextPageSizeOverrides` | `types.go:121` | **零消费**（全仓库仅定义行 `types.go:121` 一处命中，连生产者都没有） | **接线或移除** | 与 G4 同组。map 类型，**无任何生产者** ⇒ 永远是 nil。要么补生产+消费，要么删 |
| **G6** | `DisplayI18n` | `types.go:63` | **零消费**（`pattern/lookup.go:115` 生产者） | **接线（高亮）** | 语义是「`display_field` 是 localized_string 类型」。lookup 的 `DisplayField` 已接线到 TIR（`lower/frontend.go:143`、`lower/fields.go:70`），**但本地化这个正交维度整个丢失** ⇒ 目标会按非本地化字符串渲染 |
| **G7** | `CodeField` | `types.go:64` | **零消费**（`pattern/lookup.go:116` 生产者） | **接线（高亮）** | 注释：「stable Kernel key field」。与 `DisplayField`（给人看的标签）正交的**稳定键**。`CatalogRole` 整族已接线（`lower/fields.go:67-73`、`lower/endpoint.go:101`、`lower/frontend.go:142`），唯独 code_field 丢失 ⇒ 数据传递缺稳定键 |
| **G8** | `ChildrenRelation` | `types.go:72` | **零消费**（`merge.go:434-453` 生产者） | **接线（高亮）** | tree 的子集合名。同组 `RootMode`/`OnDeleteChildren`/`MaxDepth`/`HasTree` **全部已接线**（`lower/lower.go:570-572`），唯独它丢失 ⇒ 目标无法知道从哪个 relation 下钻子节点 |
| **G9** | `SiblingOrderField` | `types.go:75` | **零消费**（`merge.go:435-462` 生产者） | **接线（高亮）** | 注释：「**required** to reorder siblings」。tree 的兄弟排序**必需字段**却无消费点 ⇒ 声明了排序需求但目标拿不到字段名 |
| **G10** | `Filter` | `types.go:62` | **零消费**（无任何生产者，ripgrep 仅命中 `MetricCap.Filter` 的同名字段） | **移除或接线** | 注释：「tier-1 candidate set expression」。零生产 ⇒ 永远为空。`R8-pending-decisions.md:116` 把 `AllowInactive`/`QueryIntents` 列为「纯声明元数据」的代表，**本字段连元数据都不是** |

> **G6/G7 与 G8/G9 是同一类错误的两个实例**：`HasSemanticContent()`（`types.go:433-462`）
> 把一整族字段当作「有语义内容」的证据，但该函数**只做存在性判定，从不改变产物**。
> 它的判据把「声明族」等同于「已实现族」，**这正是任务书警告的
> 「拿存在性当消费性」**。

### 2.4 建议「标 pending」（字段级）

| 字段 | 定义 | 消费点 | 建议 | 理由 |
|---|---|---|---|---|
| `Attachment`（`AccessInheritance`/`ThumbnailGeneration`/`VirusScan`） | `types.go:183-185` | 整块被 `lower.go:431-434` 的 **KERN-017 诊断**读取（`StorageBackend`/`MaxFileSizeBytes`/`FileTypes`）；三个辅助开关无任何读取 | **标 pending** | `S3a-5.md:33` 明写「部分参数被验证后丢弃」。`types.go:162-170` 的注释**自己承认**是「declared-but-unexecuted」载体。已被 `pattern:attachment` + KERN-017 双重可见 |
| `Validatable` | `types.go:124` | **零**（`merge.go:501-504` 生产者） | **维持 owner 裁决（保留）** | `S3-0-decisions.md:352-370` 已裁决。**本轮新增证据**：`capabilities_probe_test.go:147` 已把它锁进 CapIR 投影探针 ⇒ 已有探针保护，无需新加 |

### 2.5 有真实消费点（不在裁决范围）

`Entity`(32)、`Patterns`(33)、`EmitSchema`(34)、`Endpoints`(35)、`APIs`(36)、`Menus`(37)、
`Pages`(38)、`Relations`(39)、`Computed`(40)、`Constraints`(41)、`Lifecycle`(42)、
`Permissions`(43)、`FieldGrants`(44)、`ActionContracts`(51)、`CatalogRole`(56)、
`DisplayField`(57)、`SentinelField`(58)、`SortField`(59)、`AllowInactive`(60)、
`HasTree`(70)、`RootMode`(71)、`OnDeleteChildren`(73)、`MaxDepth`(74)、
`DeleteSemantics`(93)、`OptimisticLock`(94)、`SystemFields`(96)、`Approval`(102)、
`ImportExport`(103)、`Reporting`(132)、`SoDConstraints`(136)。

---

## 3. 嵌套结构体字段（展开到二级）

「消费点」为空即真零消费。父结构体已接线**不等于**子字段已接线。

### 3.1 `NotificationCapabilities`（`types.go:604-619`）—— 7/7 零消费

| 字段 | 定义 | 生产者 | 建议 |
|---|---|---|---|
| `Watch` | 605 | `notification.go:159` | 随 `pattern:notification` pending |
| `Events` | 606 | `notification.go:160` | 同上 |
| `AutoSubscribe` | 607 | `notification.go:164` | 同上 |
| `Rules` | 608 | `notification.go:168` | 同上 |
| `BroadcastMode` | 613 | `notification.go:180`（硬编码 `"scoped"`） | **接线（缺口）**：语义是「full 会绕过数据可见性发通知」——**这是安全相关开关**，却只能取一个常量 |
| `DedupMode` | 618 | **无生产者** | **接线或移除**：`types.go:615-618` 声明了完整取值域（none/user_id/event+user），**无任何代码写入** ⇒ 死字段 |

### 3.2 `AuditLogCapabilities`（`types.go:631-654`）—— 6/6 零消费

`Events`(634)、`FieldLevel`(637)、`RetentionDays`(640)、`MergeApprovalEvents`(644)、
`IncludeActions`(647)、`MergedEvents`(653)。全部随 `pattern:audit-log` pending。

⚠️ `RetentionDays`（640）是**合规相关**（审计留存期），建议在 pending 理由里点名。

### 3.3 `ApprovalCapabilities`（`types.go:295-309`）—— 部分消费

| 字段 | 定义 | 消费点 | 建议 |
|---|---|---|---|
| `FreezeRules` | 300 | `lower.go:417` **KERN-017 诊断** | 已可见（诊断） |
| `BypassTo` | 296 | **零消费**（`approval_test.go` 生产者断言） | 标 pending |
| `Steps` | 297 | **零消费** | 标 pending |
| `ExcludeInitiator` | 298 | **零消费** | 标 pending（**WD-24 合规要求**，见 `types.go:721` 注释） |
| `When` | 299 | **零消费** | 标 pending |
| `CandidateRoleNames` | 301 | **零消费** | 标 pending |
| `EntryAction` | 304 | **零消费**（且无生产者） | **移除或接线** |
| `OnApprove`/`OnReject`/`OnRecall` | 305-307 | **零消费**（无生产者） | **移除或接线** |
| `PendingState` | 308 | **零消费**（无生产者） | **移除或接线**（`approval.go` 用它生成 `FreezeOnSubmitGuard`，见 `interaction.go:187`，但**不经本字段**） |

### 3.4 `SequenceCapabilities`（`types.go:754-778`）—— 8/8 零消费

`Field`(756)、`Mask`(759)、`Reset`(762)、`AllocateOn`(765)、`GapTolerance`(768)、
`Admin`(771)、`FloorPresent`(774)、`CeilingPresent`(777)。随 `pattern:sequence` pending。

⚠️ `FloorPresent`/`CeilingPresent`(774,777) 是 **bool 存在性标记**，承载「admin 覆盖了
floor/ceiling」这一事实，而**具体的 floor/ceiling 数值根本没有字段**。
`sequence.go:96-106` 校验了它们，IR 却记不下数值 ⇒ **不可逆的信息丢失**。

### 3.5 `ReportCapabilities`（`types.go:317-326`）—— 3/7 零消费（**半接线，最需注意**）

| 字段 | 定义 | 消费点 | 建议 |
|---|---|---|---|
| `Metrics` | 318 | `lower/reporting.go:36-113`、`projection/wire/wire.go:633-659` | 已接线 |
| `Ranges` | 319 | `lower/reporting.go:49`、`lower/export.go:126-128` | 已接线 |
| `Dimensions` | 320 | `lower/reporting.go:68-328` | 已接线 |
| `Breakdowns` | 321 | `lower/reporting.go:226-284` | 已接线 |
| `Filters` | 323 | **零消费**（`reporting.go:229` 生产者） | 标 pending（`types.go:316` 自称「carried verbatim until DP L3 grows a consumer」） |
| `SortFields` | 324 | **零消费**（`reporting.go:235` 生产者） | 标 pending（同上） |
| `MaxPageSize` | 325 | **零消费**（`reporting.go:232` 生产者） | 标 pending（同上） |

⚠️ 这一组是**最典型的「半接线」**：`types.go:311-316` 的注释**预先声明了**
「request-side surface 逐字承载直到 DP L3 长出消费者」，而 DP L3 **在 S3c 已经交付**
（`batchPatterns` 含 reporting，`lower.go:352-354` 注释称「L2 和 L3 自 S3c 起已消费」）
⇒ **注释的前提已不成立，但字段仍未接线**。这是一条**过期承诺**，应登记。

### 3.6 `ImportExportCapabilities`（`types.go:657-682`）—— 4/7 零消费

| 字段 | 定义 | 消费点 | 建议 |
|---|---|---|---|
| `Directions` | 659 | `lower/lower.go:341-343`（pending 判定） | 已消费 |
| `Fields` | 665 | `lower/export.go:48` | 已消费 |
| `Export` | 681 | `lower/export.go:26-140`（Format/Columns/Filters/Scope.Range 全消费） | 已消费 |
| `MatchOn` | 662 | **零消费**（`importexport.go:108` 生产者） | 标 pending（`lower.go:341-351` 已登记 `import-export:import`） |
| `FormatsCeiling` | 669 | **零消费**（`importexport.go:110` 生产者） | 标 pending |
| `WriteModesCeiling` | 672 | **零消费**（`importexport.go:111` 生产者） | 标 pending |
| `StreamExport` | 676 | **零消费**（无生产者） | **接线或移除** |

⚠️ `StreamExport`(676) 注释：「**MUST** support server-side streaming (not load-all-into-memory)」。
**MUST 级要求，零生产零消费** ⇒ 一个「必须」实际上不存在。

### 3.7 `AttachmentCapabilities`（`types.go:179-186`）—— 3/6 零消费

`StorageBackend`(180)/`MaxFileSizeBytes`(181)/`FileTypes`(182) 被
`lower.go:432-433` 的 KERN-017 诊断读取（已可见）。
`AccessInheritance`(183)、`ThumbnailGeneration`(184)、`VirusScan`(185) **零消费**。
⚠️ `VirusScan` 是**安全相关**（恶意文件扫描），零消费 ⇒ 声明了防护却无防护。

### 3.8 其余嵌套结构体

| 结构体 | 零消费子字段 | 建议 |
|---|---|---|
| `Lifecycle`(492-501) | 无（`TerminalState`/`TerminalStates`/`FieldRules` 均已接线：`lower/endpoint.go:144-152`、`lower/lower.go:593-597`、`lower/frontend.go:111-113`、`pass/contract.go:149,258`） | — |
| `PermissionPolicy`(504-513) | 无（`RequiredOwner`/`OwnershipTarget` 已接线：`lower/endpoint.go:367-369`） | — |
| `FieldGrant`(573-589) | 无（`Mask`/`Exportable`/`Searchable`/`WhenOverrides` 已接线：`lower/fields.go:179-201`；`Storage`/`ProfileName` 显式 pending：`lower.go:317-324`） | — |
| `EntityRelation`(789-802) | 无（`ParentField`/`LineOrderField`/`DeleteBehavior`/`SelfTree` 已接线：`lower/lower.go:525-560`） | — |
| `LedgerCapabilities`(200-209) | 全部 8 个（随 `pattern:ledger` pending） | 标 pending |
| `SnapshotCapabilities`(235-242) | 全部 6 个（随 `pattern:snapshot` pending） | 标 pending |
| `StakeholderCapabilities`(743-748) | 全部 4 个（随 `pattern:stakeholder` pending） | 标 pending |
| `AssignmentCapabilities`(592-600) | 全部 7 个（随 `pattern:assignment` pending） | 标 pending |
| `WebhookCap`(404-412) | 全部 7 个 + `DeliveryStrategyCap`(415-421) 5 个 + `WebhookDeadLetterQueue`(424-428) 3 个（随 `pattern:webhook` pending） | 标 pending |
| `MultiCompanyCapabilities`(262-266) | 无（已接线） | — |
| `DocumentFlowCapabilities`(222-230) | 无（已接线） | — |

### 3.9 二级零消费字段合计

**43 个**（含 §3.1-3.7 的展开 + `Ledger`/`Snapshot`/`Stakeholder`/`Assignment`/`Webhook` 全族）。

---

## 4. 疑似缺口清单（最高价值，汇总）

按「危害 × 确定性」排序。**这 10 项是缺口，不是设计上的 pending。**

| 排名 | 字段 | 危害 | 确定性 | 缺口一句话 |
|---|---|---|---|---|
| 1 | **G2 `ValidationKinds`** | **数据完整性** | 高（零消费，连 TIR 都没进） | 声明了 acyclic/not_self_parent/not_descendant_parent 三条**正确性不变量**，一条都不检查 ⇒ 树可成环 |
| 2 | **G3 `OptimisticLockField`** | 并发数据损坏 | 中（guard 生成见 `crud_behaviors.go:145-147`，但 lock_field 无可见性） | 注释写 MUST compare on update，字段本身零消费 |
| 3 | **G4 `Paginated`** | v1 等价 | 高（同组 4 个字段全接线，唯独总闸门零消费） | `00-decisions.md:200` v1 等价要求「分页 envelope」，`Paginated` 是它的承载位却零消费 |
| 4 | **G5 `PerContextPageSizeOverrides`** | v1 等价 | 高（全仓库仅定义行一处命中） | 同组孤儿 map，连生产者都没有 |
| 5 | **G6 `DisplayI18n`** | 国际化 | 高（`DisplayField` 已接线，正交维度丢失） | lookup 声明了 display_field 是本地化类型，目标按非本地化渲染 |
| 6 | **G7 `CodeField`** | 数据传递 | 高（CatalogRole 族全接线，唯独它丢失） | 缺稳定 Kernel 键 |
| 7 | **G9 `SiblingOrderField`** | 功能缺失 | 高（注释写 required） | 声明了兄弟排序必需字段，目标拿不到字段名 |
| 8 | **G8 `ChildrenRelation`** | 功能缺失 | 高（同组 4 个已接线） | 目标不知从哪个 relation 下钻子节点 |
| 9 | **G1 `QueryIntents`** | 功能缺失 | 中（已进 TIR，但无执行点；测试只断言长度） | 声明 Target MUST implement 的 3 个遍历意图，测试只数长度 |
| 10 | **G10 `Filter`** | 死字段 | 最高（零生产零消费） | 连元数据都不是 |

**外加三条「安全/合规相关」的零消费项**（建议一并登记）：

- `NotificationCapabilities.BroadcastMode`（`types.go:613`）：`full` 模式**绕过数据可见性**发通知，只能取常量 `scoped`（`notification.go:180`）。
- `AuditLogCapabilities.RetentionDays`（`types.go:640`）：审计留存期，合规相关。
- `AttachmentCapabilities.VirusScan`（`types.go:185`）：恶意文件扫描，安全相关。

**外加两条「不可逆信息丢失」**：

- `SequenceCapabilities`（`types.go:774,777`）：`FloorPresent`/`CeilingPresent` 只记 bool，
  **具体 floor/ceiling 数值无字段可存**，IR 无法还原。
- `ReportCapabilities.Filters`/`SortFields`/`MaxPageSize`（`types.go:323-325`）：
  `types.go:316` 的承诺前提（「until DP L3 grows a consumer」）**已过期**——DP L3 已在 S3c 交付。

---

## 5. 给 owner 的裁决建议（按处置分组）

### A. 建议「接线」（10 项，其中 9 项是缺口）

`ValidationKinds`、`OptimisticLockField`、`Paginated`、`PerContextPageSizeOverrides`、
`DisplayI18n`、`CodeField`、`ChildrenRelation`、`SiblingOrderField`、`QueryIntents`、
`Filter`。

**理由**：这 10 项全部落在**已接线字段的同族**里（同族其余成员都有真实消费点），
或带有 **MUST/required** 级注释，或有 **v1 等价要求**。
它们不是「预留扩展位」，而是**同族字段接线时漏掉的那几个**。

**建议手法**：与 `Paginated`/`DefaultPageSize` 同组的 4 个字段接线点在
`projection/requests.go:60-75`，补 `Paginated` 应在同一函数；
`ChildrenRelation`/`SiblingOrderField` 同族在 `lower/lower.go:568-575`；
`DisplayI18n`/`CodeField` 同族在 `lower/fields.go:67-73`。
**接线后必须加探针锁定**，否则下一个人还会漏。

### B. 建议「标 pending」（已有 pending 覆盖，9 个顶层 + 大量嵌套）

`Notification`、`AuditLog`、`Sequence`、`WebhookEndpoints`、`AllowedWebhookEvents`、
`Snapshot`、`Ledger`、`Assignment`、`Stakeholder` + §3 全部嵌套字段。

**理由**：`lower.go:275-356` 的 `collectPending` 已为对应 Pattern 登记
`pattern:<name>`，`capabilities_probe_test.go:37-53` 断言 pending 精确等于 15 项。
**处置已到位，无需逐项裁决。**

⚠️ 但 §3.5（`ReportCapabilities` 的 3 个字段）与 §3.3（`Approval` 的 5 个字段）
**不在**这 15 项 pending 覆盖内（它们的 Pattern 已在 `batchPatterns` 里），
需要单独补 pending 或接线。

### C. 建议「移除」（零生产零消费，5 项）

`NotificationCapabilities.DedupMode`、`ApprovalCapabilities.EntryAction`、
`ApprovalCapabilities.OnApprove`/`OnReject`/`OnRecall`、
`ApprovalCapabilities.PendingState`、`ImportExportCapabilities.StreamExport`、
`AttachmentCapabilities.AccessInheritance`（若不接线）。

**理由**：这些字段**没有任何生产者**——不是「声明了没接线」，而是
「IR 里有个位置，从来没人往里写」。留着只会让 IR 看起来支持某能力。
⚠️ 删除需同步 pattern 层、capir schema、golden（`S3-0-estimate.md:646`：
「若人审同意删除，须作为独立任务执行并同步 golden」）。

### D. 维持现状

`Validatable`（owner 已裁决保留；本轮新增证据：`capabilities_probe_test.go:147`
已把它锁进探针）。

---

## 6. 未完成项

⚠️ **如实登记，以下没做完**：

1. **未跑 `go build` / `go test` 验证**。本报告全部结论基于静态检索（ripgrep + shell grep 两手段）。
   「有消费点」的判断是「代码里读到了这个字段」，**未验证该消费路径是否真被执行**
   （例如 `lowerOneEndpoint` 的某些分支可能不可达）。owner 若要据此改代码，
   建议先用探针测试把「已接线」的 12 项也锁一遍，建立反向基线。

2. **`ActionGuard` 的端到端链路未逐跳验证**。`00-decisions.md:117` 称
   「目前零消费的 `ActionGuard` 合取进对应的 Contract」，`capabilities_probe_test.go`
   未覆盖 G3/G4 涉及的 guard 到达路径。`crud_behaviors.go:145` 生成的
   version guard 是否到达最终产物，**本轮未确认**。这直接影响 G3 的严重度定级。

3. **`.jet` 模板未逐文件通读**。我对 31 个零消费候选做了 `grep -E` 全量扫描（342 个
   `.jet` 文件，0 命中），但**未人工阅读**模板确认「是否用别名/下标绕过了字段名」
   （如 `{{ .Capabilities.0 }}` 这类不出现字段名的写法）。这是本轮方法上的
   **已知盲区**，虽然风险低（模板几乎都按字段名取值），但未穷尽。

4. **`capabilities_probe_test.go` 的 15 项 pending 未逐项核对**。我只确认了
   `wantProbePending`（`:37-53`）与 `collectPending` 的登记逻辑一致，
   未逐一验证 15 个 Pattern 中每个的**全部字段**是否都被探针覆盖。

5. **未检查 `examples/` 与 `packages/` 目录**。本轮只扫了 `internal/` + `templates/` + `cmd/`。
   若存在其他 Go 模块消费 CapIR 字段，本报告的「零消费」结论会漏。

---

## 7. 证据索引

| 主题 | 位置 |
|---|---|
| `EntityCapabilities` 定义 | `internal/capir/types.go:31-172` |
| 嵌套结构体 | `internal/capir/types.go:179-850` |
| 「14」的源头（Pattern 口径） | `reports/S3-0-estimate.md:452` |
| 「14」的转述 | `reports/S3-0-decisions.md:454` |
| `Validatable` 既有裁决 | `reports/S3-0-decisions.md:352-370` |
| v1 等价要求清单 | `docs/planning/integrate-sc-mini/00-decisions.md:200` |
| pending 登记机制 | `internal/lower/lower.go:275-356` |
| 未接线 Pattern 名单 | `internal/lower/lower.go:52-72` |
| 探针锁定（pending 精确断言） | `internal/compile/capabilities_probe_test.go:37-53, 68-114` |
| 探针锁定（CapIR 投影） | `internal/compile/capabilities_probe_test.go:120-160` |
| KERN-017 已声明未执行诊断 | `internal/lower/lower.go:396-437` |
| `HasSemanticContent` 存在性判定 | `internal/capir/types.go:433-462` |
| 已接线代表（分页） | `internal/projection/requests.go:60-75` |
| 已接线代表（tree） | `internal/lower/lower.go:568-575` |
| 已接线代表（lookup） | `internal/lower/fields.go:67-73`、`internal/lower/frontend.go:142-162` |
| 已接线代表（export） | `internal/lower/export.go:24-140` |
| S3a-5 零消费专题处置 | `reports/S3a-5.md:29-36` |