# S3-0 交付报告：后半段移植前的盘点与工作量估算

- **执行日期**：2026-10-03
- **任务**：[`../tasks/S3-0-pattern-relanding-estimate.md`](../tasks/S3-0-pattern-relanding-estimate.md)
- **性质**：只调研、不改代码。**产出报告后停下等人审。**
- **结论**：⚠️ **盘点完成，但有 3 项阻塞级发现必须先裁决**，其中 1 项触及 D-base 决策的可行性前提（见 §7 待人审决策清单 D1–D3）。

---

## 0. 环境与基线自证

| 项 | 值 |
|---|---|
| WT | `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` |
| 分支 / HEAD | `integrate/sc-mini` / `91843de` |
| SC | `/Users/edo/Projects/sc-mini`（只读，`go list -deps` 可跑） |
| PARENT | 未触碰（本次零写操作） |
| 硬闸门 | `go build -o /tmp/scc-scout ./cmd/scc` → **exit 0**；`/tmp/scc-scout conformance` → **42/42 ✓，0 ✗**（与 S0 基线一致） |

### 0.1 途中遇到的一次停止条件（已解除，未绕过）

盘点开始时 `go build -o /tmp/scc-scout ./cmd/scc` **失败**：

```
internal/conformance/closedset.go:65:70: cannot use otherValue (variable of interface type any) as []Patch value in argument to mustCompileTree: need type assertion
internal/conformance/closedset.go:110:15: undefined: compileForCoverage
```

`git status --short` 当时显示 `?? internal/conformance/closedset.go`、`?? internal/conformance/negativepatch.go`，属并行 **T0 任务的在途未完成产物**。按纪律我**没有触碰、删除或回退**它们，期间改用 S0 留下的 `/tmp/scc-wt` 完成全部实证。

**报告写完前复验**：T0 已完成，`go build -o /tmp/scc-scout ./cmd/scc` 现 **exit 0**，`/tmp/scc-scout conformance` **42/42 ✓、0 ✗**。硬闸门已按 README §4.7 的字面要求（现编到 `/tmp` 再跑）通过。

> ⚠️ 但 **F0 仍需登记**：T0 曾在未完成状态下破坏 `go build ./...`，而 README §4.7 的硬闸门依赖它。这说明**并行任务与硬闸门之间没有隔离**。建议 T0 收尾时确认 `go build ./...` 与 `conformance` 同时为绿，再宣告完成。

**实证期间使用的二进制**：`/tmp/scc-wt`（S0 基线，commit `8a08cc8`）与末尾复验的 `/tmp/scc-scout`（同 commit，T0 修复后现编）。二者只读模板与 IR 渲染路径，**与被破坏的 `internal/conformance` 包无编译依赖关系**，故全部盘点结论有效。

---

## 1. Pattern 表

### 1.1 注册集合的权威来源

`DefaultRegistry()`（`internal/pattern/registry.go:131`）实际注册 **28** 个。我用临时测试导出 `KnownNames()` 并与 `patterns/registry/*.yaml` 做双向差集：

```
YAML 有但未注册：（空）
注册有但 YAML 无：（空）
```

**两者完全一致，28 ↔ 28。** 「审查快照 28 个」成立。

**与 `docs/patterns/README.md` 机器校验块的差异**：README 的 `executable:` 列表同样是 28 项且与注册集合一致，**但 README 的「实现进度」表格只列了 23 行**，缺 5 行：`attachment`、`validation`、`webhook`、`reporting`、`search`（`tree` 在表里，`sequence`/`snapshot`/`document-flow`/`import-export`/`ledger`/`multi-company` 在表里）。这 5 个 Pattern **有 Go 实现、有 registry YAML、有注册**，但状态索引表未记录 —— 状态索引与实际注册集合存在**文档缺口**，非代码缺口。

### 1.2 未注册的草案 Pattern（单列，不与 YAML 一一等同）

| 草案 | 文件 | 是否注册 | 有无 YAML | 说明 |
|---|---|---|---|---|
| `freeze-fieldlock` | 只有 `internal/pattern/freeze_fieldlock_test.go` | ❌ | ❌ | **无任何 `Name()` 实现、无 YAML**。测试文件测的是 `approval.freeze_on_submit` × `field-security.writable_by` 的 `applyFreezeConjoin` 组合行为（`registry.go:265`），**不是独立 Pattern**。S0 报告发现 #2 说的「registry 缺 `freeze-fieldlock` 与 `merge` 两个 yaml」需要修正：`merge` 是 `internal/pattern/merge.go`（capabilityMerger 组合代数），`freeze-fieldlock` 是测试名。**两者都不是缺失的 Pattern**，`TestDefaultRegistryHasExpectedPatterns` 期望 30 是**测试期望过时**。 |
| `merge` | `internal/pattern/merge.go` | ❌（不应注册） | ❌ | 这是合并代数实现（`capabilityMerger.merge`），被 `ExpandEntity` 内部调用，**不是 Pattern**。 |

> **结论**：不存在「未注册的草案 Pattern」。S0 发现 #2 的表述需更正（见 §8 F1）。

### 1.3 逐 Pattern 盘点表

**证据说明**：
- 「消费证据」列的 `lower.go:X` 指 `internal/pass/lower.go` 第 X 行；`documentflow_lower.go:X`、`multicompany_lower.go:X` 同理。
- 所有 `rg` 检索在 `internal/pass`、`internal/render`、`templates` 三个目录下用 `grep -rnE` 执行，**排除 `_test.go`**。BSD grep 不支持 `\b` 词边界，首轮用 `\b` 得到全 0 的**假阴性**并已重做（见 §8 F2）。
- 「状态」三分类：**已落地** = CapIR 字段被 lower 或模板消费；**只校验** = 只做静态断言，无能力投影；**部分** = 有投影但投影字段未被消费。

| # | Pattern | 产出的 CapIR 字段 | 消费证据（`rg` 命中） | 状态 | 新 TIR 承载结构 | 工作量 |
|---|---|---|---|---|---|---|
| 1 | `crud` | `EmitSchema` / `Endpoints[]` / `APIs[]` / `Menus[]` / `Pages[]`（`crud.go:32-60`，动作词表 `crudActions` = list/create/get/update/delete，页面种类 `crudPageKinds` = list/form） | ✅ `lower.go:79` `if ec.EmitSchema`；`lower.go:85` `for _, ep := range ec.Endpoints`；`lower.go:114` `ec.APIs`；`lower.go:122` `ec.Menus`；`lower.go:130` `ec.Pages` | **已落地** | 复用 sc-mini `tir.Entity` + `tir.Route`/`tir.Action`；`Endpoint.Style/Path/Param` 需**改名**为 sc-mini 的 `BasePath/Param/Handler` | **L**（动词表与页面壳是全批次最大面） |
| 2 | `crud-behaviors` | `DeleteSemantics` / `DeletedAtColumn`（lower 补）/ `OptimisticLock` / `OptimisticLockField` / `SystemFields[]` | ✅ 部分：`lower.go:101-103` 消费 `DeleteSemantics`；`crud_backend_vm.go:259` 读 `ep.DeleteSemantics`；`crud_backend.go:241-259` 发 soft-delete migration。❌ `OptimisticLock` / `OptimisticLockField` / `SystemFields` **在 `internal/pass` 与 `internal/render` 全无命中** | **部分** | `DeleteSemantics` → 复用 sc-mini `tir.Field.System` + target 声明；`OptimisticLock` 需**新增** `tir.Endpoint.OptimisticLock{Field, Compare}`；`SystemFields` 需**新增** `tir.Endpoint.SystemFields[]` | **M** |
| 3 | `master-detail` | `Relations[]`（`Kind`/`Target`/`Strength`/`ParentField`/`LineOrderField`/`OnDelete`） | ✅ `lower.go:365-390` 遍历 `e.Relations` 建 `ResourceRelation`；⚠️ **读的是 `bir.Entity.Relations`（`e.Relations`），不是 `ec.Relations`** —— CapIR 的 `Relations` 在 lower 中**无命中** | **部分**（CapIR 字段未被读；等价的 BIR 关系被读了） | 复用 sc-mini `tir.Relation`（`From/FromTable/To/ToTable/Column/Strength/OnDelete/Collection`）—— **形状高度吻合，`master_detail` 强度语义可直接搬** | **S**（TIR 侧）/ **M**（若要让 lower 改读 CapIR） |
| 4 | `lookup` | `CatalogRole` / `DisplayField` / `SentinelField` / `SortField` / `AllowInactive` / `Filter` / `DisplayI18n` / `CodeField` | ⚠️ **lower 完全不读这些字段**。`lower.go:440 lookupCatalogMeta(e)` 直接从 `bir.Entity.Patterns` 的 params 重新解析 `is_sentinel`/`sort_order` 默认值。命中的是 TIR 侧的 `SentinelColumn`（`lower.go:108`）与 `PageField.SentinelField/SortField`（`lower.go:202-205`），其值来自 BIR 而非 CapIR | **部分**（投影存在但 lower 绕道重解析 BIR） | 复用 sc-mini `tir.Field.Display{Column, FromTable, Source, SentinelColumn, SentinelField}` —— **这是 sc-mini 更强的结构，含 join 别名与 sentinel 双名**，`PageField.SortField/SentinelField` 可整体删除 | **M** |
| 5 | `lifecycle` | `Lifecycle{Field,States,Initial,Transitions[],TerminalState,TerminalStates,FieldRules}` / `Transition.Guard` | ✅ `lower.go:99` `out.Lifecycle = projectLifecycle(ec.Lifecycle)`；`projectLifecycle`（`lower.go:508`）只搬 Field/States/Initial/Transitions。❌ **`TerminalState` / `TerminalStates` / `FieldRules` / `Transition.Guard` 在 `projectLifecycle` 中被丢弃**；`crud_backend_vm.go:382-387` 的 `lifecycleVM` 只有 Field/Initial/Transitions | **部分** | 复用 sc-mini `tir.Transition{Entity,Field,Initial,States,Terminal[],Rules[]}` —— **`Terminal` 已在 sc-mini 存在，父项目 `TerminalState/TerminalStates` 可直接映射**；`FieldRules` 需**新增** `tir.Transition.FieldRules map[string]FieldRules` | **M** |
| 6 | `ownership` | `Permissions{OwnershipField,OwnershipActions,RequiredOwner,OwnershipTarget}` | ✅ `lower.go:100` `projectPermissions(ec.Permissions)`；`crud_backend_vm.go:388-394` → `permissionVM`；`policy.php.jet:19,30` 消费。❌ `RequiredOwner` / `OwnershipTarget` **在 `projectPermissions`（`lower.go:524`）中被丢弃** | **部分** | 复用 sc-mini `tir.Guard` 的 ownership 语义（sc-mini 无 ownership 概念，需**新增** `tir.Endpoint.Ownership{Field,Actions,Required,TargetKind}`） | **M** |
| 7 | `rbac` | `Permissions.Roles[]{Role,Actions[]{Action,Scope}}` / `SoDConstraints{ConflictsWith[]}` | ✅ `projectPermissions` 搬 Roles；`policy.php.jet:16-24` 渲染 `ROLE_GRANTS`；`permissionVM` 供 `HasPermissions` 决策（`crud_backend.go:113`）。❌ `SoDConstraints` 在 `internal/pass` 与 `internal/render` **全无命中** | **部分** | 复用 sc-mini `tir.Guard` + `tir.Action.FilterFields`；`SoDConstraints` 需**新增** `tir.Endpoint.SoD[]{RoleA,RoleB}` | **M** |
| 8 | `field-security` | `FieldGrants[]{Field,ReadableBy,WritableBy,Mask,Exportable,Searchable,Storage,WhenOverrides,ProfileName}` | ⚠️ **只消费一个投影**：`lower.go:78 restricted := restrictedFieldSet(ec.FieldGrants)` → `restrictedFieldSet`（`lower.go:599`）**只取 `g.Field` 做集合**，用途是把受限字段**从 Resource 形状里剔除**。❌ `ReadableBy` / `WritableBy` / `Mask` / `Exportable` / `Searchable` / `Storage` / `WhenOverrides` / `ProfileName` 全部**未进入 TIR** | **部分**（且现有投影是「剔除」而非「按角色授权」，**语义弱于 S1 计划**） | 复用 sc-mini `tir.Field.WriteOnly` / `Sensitive`（布尔裁剪）+ `ReadShape.AuthTrimmed`；`WhenOverrides` 需**新增** `tir.Field.WhenOverrides`；`Mask` 需**新增**（sc-mini 无掩码分级） | **L** |
| 9 | `stakeholder` | `Stakeholder{Roles[],SubjectTypes[],ActionVocabulary[],GrantActions[]}` | ❌ `internal/pass`、`internal/render`、`templates` 全无命中（`grep -rnE "Stakeholder" ... \| grep -v _test.go` → 0） | **部分**（投影完整、零消费） | `SubjectTypes` 需**新增** `tir.Endpoint.SubjectTypes[]`；`Roles` 可并入 `tir.Guard` 的角色词表 | **M** |
| 10 | `assignment` | `Assignment{Mode,Field,GroupField,AllowGroup,Multiplicity,Actions[],ClaimOwnCreated}` | ❌ 全无命中 | **部分**（零消费） | 需**新增** `tir.Action{Kind:"assign"}` 族（sc-mini 的 `tir.Action` 已有 `Kind`，可复用其形状）+ `tir.ServiceParam{From:"selection"}` | **M** |
| 11 | `notification` | `Notification{Watch,Events[],AutoSubscribe[],Rules[],BroadcastMode,DedupMode}` | ❌ 全无命中 | **部分**（零消费） | 需**新增** `tir.Endpoint.Notification{Events,Subscribers[],Rules[]}`；sc-mini 无对应物 | **M** |
| 12 | `audit-log` | `AuditLog{Events[],FieldLevel,RetentionDays,MergeApprovalEvents,IncludeActions[],MergedEvents[]}` | ❌ 全无命中 | **部分**（零消费） | 需**新增** `tir.Endpoint.AuditLog{Events,FieldLevel,Retention}` | **S** |
| 13 | `approval` | `Approval{BypassTo,Steps[],ExcludeInitiator,When,FreezeRules,CandidateRoleNames,EntryAction,OnApprove,OnReject,OnRecall,PendingState}` | ❌ `Approval` 在 `internal/pass`/`internal/render`/`templates` 全无命中。⚠️ **但有间接消费**：`EndpointCap.Guards` 由 `FreezeOnSubmitGuard`（`contract.go` 家族 / `interaction.go`）在**交互阶段**注入，而 `Guards` 在 lower 中**无命中**（`grep -rn "Guards" internal/pass internal/render` → 0） | **部分**（投影完整、零消费） | 复用 sc-mini `tir.Transition.Terminal` + 新增 `tir.Action{LifecycleVerb}`（sc-mini `PageAction.LifecycleVerb/TargetState/StateField/FromStates` **已存在**，是现成承载）；`Steps`/`BypassTo` 需新增 | **L** |
| 14 | `sequence` | `Sequence{Field,Mask,Reset,AllocateOn,GapTolerance,Admin,FloorPresent,CeilingPresent}` | ❌ 全无命中 | **部分**（投影完整、零消费） | 需**新增** `tir.Entity.Sequence{Field,Mask,Reset,AllocateOn}`；sc-mini 无对应物 | **M** |
| 15 | `snapshot` | `Snapshot{OnState,Fields[],Captures[],Artifacts[],Scope,LineSet}` | ❌ 全无命中 | **部分**（投影完整、零消费） | 需**新增** `tir.Transition.OnStateSnapshot` | **M** |
| 16 | `ledger` | `Ledger{BalanceKey[],Buckets[],SoftEventsInJournal,AllowNegativeOnHand,PostingOrder,AdjustSemantics,EventMatrix,OnTransition}` | ❌ 全无命中 | **部分**（投影完整、零消费） | 复用 sc-mini `tir.Metric`+`tir.Filter` 的**闭集谓词**形状；`EventMatrix` 需新增 | **M** |
| 17 | `document-flow` | `DocumentFlow{SourceEntity,To,DeriveAction,CopyRefs[],TraceRefField,AllowRederive,SourceGate}` | ✅ `documentflow_lower.go:10 attachDocumentFlowDerives` → `buildDeriveAction` → `tir.DeriveAction`；`crud_backend_vm.go:405-431` → `deriveVM`；`crud_backend.go:103` `HasDerive` | **已落地** | 复用 sc-mini `tir.Action{Kind:"command", Method, Path}` + `tir.ServiceParam{From:"selection"}`；但 **line-level copy（`LineFieldMap`/`LineParentFK`/`SourceLineFKColumn`）在 sc-mini 无对应结构，需新增** `tir.DeriveSpec{LineMap, ParentFK}` | **L** |
| 18 | `import-export` | `ImportExport{Directions[],MatchOn[],Fields[],FormatsCeiling[],WriteModesCeiling[],StreamExport}` | ❌ 全无命中 | **部分**（投影完整、零消费） | 复用 sc-mini `tir.Service`（`Format`/`Columns`/`Filters`/`ContractFile`/`ImplFile`/`ScopeRange*`）—— **这是 sc-mini 已验证的 export 承载，形状高度吻合** | **S**（TIR 侧） |
| 19 | `multi-company` | `MultiCompany{PartitionDimensions[],SharedDefinition,CrossPartition}` | ✅ `multicompany_lower.go:8 attachMultiCompanyPartitions` → `tir.MultiCompanyPolicy`；`crud_backend_vm.go:395-404` → `multiCompanyVM`；`crud_backend.go:296` `isPartitionField` 跳过表单规则；`list.php.jet:2` `scopeRead` | **已落地** | 需**新增** `tir.Endpoint.Partition{Fields[],Mode}`；sc-mini 无分区概念（**单角色基线**） | **M** |
| 20 | `webhook` | `WebhookEndpoints[]{Path,DeliveryMethod,EventVersion,HMACAlgorithm,URLMaxLength,DeliveryStrategy,DeadLetterQueue}` / `AllowedWebhookEvents[]` | ❌ 全无命中 | **部分**（投影完整、零消费） | 复用 sc-mini `tir.Service{Kind:"command"}` + `tir.Route` | **M** |
| 21 | `reporting` | `Reporting{HasReportingQueries,Metrics[]{Name,EntityField,Expression},Dimensions[]{Name,EntityField,DataType},Filters[]{Field,Operator,Expression},MaxPageSize,SortFields[]}` | ❌ `Reporting` 在 `internal/pass`/`internal/render`/`templates` 全无命中 | **部分**（投影完整、零消费） | 复用 sc-mini `tir.Metric{Name,Label,Entity,Table,Agg,Column,DateColumn,Distinct,Unit,Filter[]}` + `tir.Range` + `tir.Breakdown` + `tir.Metrics`；**但 `MetricCap.Expression` 是自由 DSL 字符串，必须按 D-Metrics 换成 `{name,agg,field,date_field,unit,filter}` 闭集**（S4 负责） | **M**（TIR 映射）/ **L**（语义重定义，S4） |
| 22 | `search` | `Paginated` / `CursorSupport` / `StableSortColumn` / `DefaultPageSize` / `MaxPageSize` / `PerContextPageSizeOverrides` / `PageCap.Search/SearchFields` | ⚠️ `PageCap.Search/SearchFields` ✅ 被消费（`lower.go:76-77 capabilitySearchField/capabilitySearchFields` → `ep.Search`/`ep.SearchFields`）。❌ `Paginated` / `CursorSupport` / `StableSortColumn` / `DefaultPageSize` / `MaxPageSize` / `PerContextPageSizeOverrides` 全无命中 | **部分** | `Search/SearchFields` → 复用 sc-mini `tir.Entity.Searchable` + `tir.Entity.ListFilters`/`ListSorts` + `tir.Source.QueryKeys/FilterKeys`。分页 → 复用 sc-mini `tir.Source.Pagination{PaginationShape}`。**注意：现产物分页是 Laravel `paginate()` 默认 envelope，页大小硬编码 20/100（`list.php.jet:47-51`），与 CapIR 的 `DefaultPageSize=100`/`MaxPageSize` 无关** —— 见 §4 语义变化登记 | **M** |
| 23 | `org-scope` | `FieldGrants[]{Name,Predicate,Actions[],Compose}` | ⚠️ 与 field-security 共用 `FieldGrants` 通道，`lower.go:78 restrictedFieldSet` 会把 `g.Field`（org-scope 时为空串）加入集合 → **空串被当作受限字段名**，实际无害但语义混淆。❌ `Predicate` / `Compose` 未进 TIR | **部分** | 复用 sc-mini `tir.EntityScope{Name,Filters[]}` + 闭集 `tir.Filter{Column,Type,Op,Values}`；`FieldGrant.Predicate`（CEL 字符串）须换成闭集谓词（D-expr 判据：需同时编译到 SQL + guard → 必须闭集） | **M** |
| 24 | `sharing` | `FieldGrants[]`（record-level flat grant） | ⚠️ 同上，共用 `FieldGrants`。❌ `Predicate`/`Compose`/`Actions` 未进 TIR | **部分** | 同 org-scope，复用 `tir.EntityScope` | **M** |
| 25 | `permission-propagation` | **无能力投影**（`propagation.go` 只做静态断言） | ❌ 无投影可查 | **只校验** | 需**新增** `tir.Relation.Propagation{From,Via,Direction}`；sc-mini 无对应物 | **S** |
| 26 | `validation` | `Validatable`(bool) / `Constraints[]{Kind:"validation"}` | ✅ `Constraints` 被消费（`lower.go:98` `out.Constraints = projectExpressionRules(ec.Constraints)` → `crud_backend_vm.go:372-381` → `controller.php.jet`）。❌ `Validatable` 全无命中 | **部分** | `Constraints` → 复用 sc-mini `tir.Guard`（**结构化闭集，不是 CEL 字符串**）。`Validatable` 需新增或删除（见 D3） | **S**（Constraints）/ **S**（Validatable 决策） |
| 27 | `tree` | `HasTree` / `RootMode` / `ChildrenRelation` / `OnDeleteChildren` / `MaxDepth` / `SiblingOrderField` / `QueryIntents[]` / `ValidationKinds[]` / `Relations[]{SelfTree,DeleteBehavior}` | ❌ 全部无命中（`HasTree`/`RootMode`/`ChildrenRelation`/`OnDeleteChildren`/`MaxDepth`/`SiblingOrderField`/`QueryIntents`/`ValidationKinds` 在 `internal/pass`+`internal/render`+`templates` 逐个 grep 全 0） | **部分**（投影完整、零消费；`led-erp` 用了 `tree` 但产物无树形结构） | 需**新增** `tir.Entity.Tree{RootMode,MaxDepth,ChildrenRelation,OnDeleteChildren}` + `QueryIntents`；sc-mini 无对应物 | **M** |
| 28 | `attachment` | ❌ **无任何 CapIR 字段** | ❌ 无投影 | **只校验** | 需**新增** `tir.Endpoint.Attachment{Storage,MaxSize,MimeTypes[]}` | **M** |

### 1.4 汇总结论

- **已落地：3 个**（`crud`、`document-flow`、`multi-company`）。
- **部分（投影存在但未被消费）：21 个**。
- **只校验：2 个**（`permission-propagation`、`attachment`；后者连 CapIR 字段都没有）。
- **完全未被 lower 消费的 CapIR 顶层键**（用探针样例实跑后做键集差集，见 §9 命令 8）：`allocate_on`、`approval`、`assignment`、`audit_log`、`balance_key`、`buckets`、`candidate_roles`、`catalog_role`、`code`、`compose`、`directions`、`display_field`、`emit_schema`、`events`、`field_grants`、`guards`、`import_export`、`ledger`、`mask`、`max_page_size`、`metrics`、`mode`、`multiplicity`、`notification`、`predicate`、`readable_by`、`reporting_capabilities`、`reporting_queries`、`reset`、`sequence`、`stakeholder`、`stream_export`、`subject_types`、`system_fields`、`validatable`、`watch`。

  > 其中 `emit_schema`、`field_grants`、`guards`、`compose` 属于**被读但只用于极窄用途**（分别是「是否建表」、「剔除字段集合的入参」、「CapIR 里有但 lower 完全不读」、「FieldGrant 的 org-scope 槽位」）。`catalog_role`/`display_field`/`sentinel_field`/`sort_field`/`system_fields` 等虽在此列表，但它们的**等价信息被 lower 从 BIR 重新解析了一遍**（`lookupCatalogMeta`、crud.go 硬编码），属于**双轨**。

---

## 2. 旧 lowering 功能清单

「新 TIR 承载位置」列的 `sc-mini tir.X` 指 `/Users/edo/Projects/sc-mini/internal/tir/{backend,frontend}.go` 的类型。

| # | 产物类 | 旧实现符号（`file:line`） | 新 TIR 承载位置 | 新模板 overlay（scope / slot） |
|---|---|---|---|---|
| 1 | **migration** | `crud_backend.go:161-174`（`migration.php.jet`）；列片段经 `reg.Resolve("columns", col.Type)` | `sc-mini tir.Table{Name,Columns[],Indexes[]}` + `tir.Column{Type,Nullable,NotNull,Unique,MaxLen,Enum,Ref,System}` | `app` / `schema`（gin 有 `schema.sql.tmpl`；Laravel 需新增）。列片段沿用现有 `columns` slot：`registry.yaml: columns.{id,string,enum,foreignId,integer,boolean,timestamp,decimal}` |
| 2 | **model** | `crud_backend.go:176-185`（`model.php.jet`）；`crud_backend_vm.go:317 toModel` → `fillable`/`casts`/`booted()` 常量默认值/`relations` | `sc-mini tir.Entity` + `tir.Field` + `tir.Relation` | `entity` / `model` |
| 3 | **form_request** | `crud_backend.go:282-309 buildFormRequest`；`composeFieldRules`（`crud_backend.go:311`）按 `constraints` slot 拼 PHP 规则串 | `sc-mini tir.Guard`（结构化）**或**保留 `tir.EndpointValidation`（见 D1） | `entity` / `form_request`；规则片段 `constraints.{required,string,enum,integer,exists,conditional_required,numeric,unique}` |
| 4 | **api_resource** | `crud_backend.go:201-210`（`resource.php.jet`）；`crud_backend_vm.go:584 toAPIResource` 把 `Resource.Fields` 逐条映射 JSON 名→列 | **DP L2 `ReadShape.ListKeys/GetKeys`**（S1 已建的 `tir.Resource` 只是过渡）；`sc-mini tir.ReadShape` 是同构物 | `entity` / `api_resource`。**新增 SRA `visibleFields` 运行时过滤**（D-decision §6） |
| 5 | **controller** | `crud_backend.go:212-239`（`controller.php.jet`）；方法体经 `render.ComposeFragments(tmpls, reg, "actions", ep.Actions, ...)`（`crud_backend.go:106`） | `sc-mini tir.Endpoint` + `tir.Route` + `tir.Action` | `app` / `router` + `entity` / `handler`；动作片段 `actions.{list,create,get,update,delete}` |
| 6 | **routes** | `crud_backend.go:261-267`（`scc_api.php.jet`）；`routeVM{Path,Controller,Parameter,Only,HasTransition,HasDerive}` | `sc-mini tir.Route{Method,Path,Handler,ActionKind,ActionName,Entity,Style}` —— **方法名映射已在 `registry.yaml: action_methods`**（index/store/show/update/destroy） | `app` / `routes` |
| 7 | **policy** | `crud_backend.go:229-238`（`policy.php.jet`）；数据源 `crud_backend_vm.go:388 permissionVM` | `sc-mini tir.Guard` + **需新增** `tir.Endpoint.Ownership` | `entity` / `policy`。⚠️ `laravel`（非 `-cap`）target **无此 slot**，见 §6 风险 R4 |
| 8 | **soft_delete** | `crud_backend.go:241-259` + `crud_backend_vm.go:257-277`（`softDeleteVM{Table,Model,DeletedAt,Timestamps,Index}`）；模板 `soft_delete_migration.php.jet` + 列片段 `columns/soft_deletes.php.jet` | `sc-mini tir.Field{System,Nullable,NotNull}` + `tir.Column.System` | `app` / `soft_delete_migration`（**仅 `laravel-cap` 有，`laravel` 缺** → 见 §8 F4）+ `columns` / `soft_deletes` |
| 9 | **current_subject** | `crud_backend.go:268-277`：`vm.HasPermissions` 为真时发 `current_subject.php.jet` + `laravel_current_subject.php.jet` 到 `app/Contracts/` 与 `app/Auth/` | 需**新增** `tir.App.AuthSubject{Interface, Impl}`；sc-mini 无（SRA 是**运行时**装配，D-decision §3 明确「本包独立于编译器权限 MVP」） | `app` / `current_subject` + `app` / `laravel_current_subject`（optional） |
| 10 | **document-flow derive** | `documentflow_lower.go:10-111`（`buildDeriveAction`）；`crud_backend_vm.go:405-444 deriveVM`；`crud_backend.go:103 HasDerive`；前端 `crud_frontend.go:206-215` | `sc-mini tir.Action{Kind:"command",Method,Path,Params[]}` + `tir.Service`；**行级复制需新增** `tir.DeriveSpec{LineMap map[string]string, ParentFK, SourceLineFK, TargetInitialState, TargetOwnerField, CopyScalars[]}` | `entity` / `handler`（后端）+ `page` / `form`（前端 derive 按钮）。⚠️ sc-mini 的 `Service.ImplFile` 是 `once`，与 derive 不同 |
| 11 | **multi-company 字段注入** | `multicompany_lower.go:8-46`；`crud_backend_vm.go:395-404` + `403-404`（`HasAuthSubject`/`HasPartitionScope`）；`crud_backend.go:296 isPartitionField` 从表单规则剔除；`list.php.jet:2 scopeRead` | 需**新增** `tir.Endpoint.Partition{Fields[],Columns[],Primary,InjectOnCreate,SharedDefinition}` | `entity` / `handler`（list/create 段）+ `entity` / `policy`（`PARTITION_COLUMN`）。**laravel 模板无 partition slot，需新增** |
| 12 | **field_expand · money** | `field_expand.go:41-50 compositeColumns`（+`_currency` 卫星列，宽 3）；`:86-93 compositeResourceFields`（`ConstValue=f.Currency`）；`:148-163 compositeFieldConstraints`（`ConstValue` 不进客户端规则）；`:192-201 projectCompositePageField`（`pf.Currency`/`pf.Scale`） | `sc-mini tir.Field{Type:"money", MaxLen:3, System:true}` + **需新增** `tir.Field.ConstValue`（sc-mini 用 `Default` 表达，但语义是「客户端不可写、目标在 create 时填」，与 sc-mini 的 `Default` 不同） | `columns` / `decimal` + `string`；`entity` / `model`（`booted()` 常量）；`entity` / `api_resource`；`page` / `field_init`（`fields/money/*`） |
| 13 | **field_expand · quantity** | `field_expand.go:51-61`（+`_unit`，宽 16）；`:94-101`；`:148-163`；`:192-201` | 同上，`tir.Field{Type:"quantity", MaxLen:16, System:true}` + `ConstValue` | 同上 + `fields/quantity/*` |
| 14 | **field_expand · decimal** | `field_expand.go:35-39`（`Scale: bir.FieldScale(f)`，默认 2，`bir/field_types.go:39`）；`:84-85`；`:141-147`（`numeric` 约束）；`:186-191` | `sc-mini tir.Field{Type:"decimal"}`；⚠️ **sc-mini gin `target.yaml:35,54` 把 decimal 映成 `float64` / `REAL`**，与 D-decision §12「父项目金额不退化为 float64/REAL」**直接冲突** → 见 D2 | `columns` / `decimal` + `constraints` / `numeric` + `fields/decimal/*` |
| 15 | **field_expand · address** | `field_expand.go:62-73`（六子列，**required 只传播到 line1**）；`:102-110`（六个平铺 API 字段）；`:165-176`（每子列 string 约束）；`:124-130 compositeKeys` | 需**新增** `tir.Address{SubFields[]{Name,Required,MaxLen}}`（sc-mini 无复合类型概念） | `columns` / `string` ×6 + `constraints` / `string` + `page` / `fields/address/*` |
| 16 | **reference 关系** | `crud_backend_vm.go:336-353 toModel` → `hasMany`/`belongsTo`；`relation.go:13 RelationPass` 双向配对校验 + `FKName`/`TableName` 派生 | `sc-mini tir.Relation{From,FromTable,To,ToTable,Column,Strength,OnDelete,Collection}` | `entity` / `model` |
| 17 | **CEL computed / constraints** | `expand.go:39-67`（`expression.Check` 类型检查 + `expressionParams`）；`lower.go:97-98`；`crud_backend_vm.go:366-381` + `phpParamMap` | 两条路：**（甲）**保留 CEL 字符串（D-expr 判据：只在后端求值）；**（乙）**换成 `tir.Guard` 结构化谓词（sc-mini 路线）。`lower.go:504` 的 `ExpressionRule.Params map[string]string` 是**标量类型映射**，sc-mini 的 `tir.Guard.WhenFieldType/ThenFieldType` 是同类信息 | `entity` / `handler`（后端求值）+ `page` / `widgets`（前端只做 disabled 投影） |
| 18 | **search / filter / sort** | `lower.go:76-77`（从 `PageCap` 取）→ `crud_backend_vm.go:485-514`（`SearchCol`/`SearchFields`/`FilterableMap`/`SortableMap` PHP 字面量）；`list.php.jet:6-45` | `sc-mini tir.Entity.ListFilters[]{Name,Type,Column}` + `ListSorts[]` + `tir.Source.QueryKeys/FilterKeys`；`FilterableMap`/`SortableMap` 的**「逻辑名→物理列」映射应改为 target 词汇表声明**（D-target） | `entity` / `handler`（list 段）+ `app` / `api_client`（前端参数） |
| 19 | **分页** | `list.php.jet:47-51`：硬编码 `per_page` 默认 20、上限 100 | `sc-mini tir.Source.Pagination{PaginationShape{Mode,PageKey,SizeKey,TotalKey,ItemsKey}}` | `entity` / `handler`。⚠️ **现产物用 Laravel `paginate()` 默认 envelope（`data`/`links`/`meta`），CRM acceptance 断言 `data.0.id`** → 见 §4 语义变化 V1 |
| 20 | **前端 list / form / api / routes / menu** | `crud_frontend.go:113-177`；`buildFormData`（`:183-275`）；`composeFieldKind`（`:277-300`）按 `widgets`/`field_init`/`field_setup`/`field_mount` 四类 slot 组合 | `sc-mini tir.Frontend{Routes,Pages,Menu,Types}` + `tir.Page{Columns,Fields,Blocks,Layout,Shells,RelatedLists,Actions}` + **`tir.WireContract`（L4，DP 产出，模板只读）** | `page` / `list`、`page` / `form`、`app` / `api_client`、`app` / `router`、`app` / `menu` |
| 21 | **presentation 投影（X6）** | `presentation/spec.go:384 Project(frontend, spec)`（**Lower 之后**改 FrontendIR）；`compile.go:255-268` | D-decision §8 要求改为 `PS Load → Interaction Expand → DP Derive → Lower → DP Wire → Render`，即 **PS 必须在 Lower 之前**。现有 `PageCol.Format/Parts/Emphasis/CellExpr`（`tir/types.go:301-304`）是 X6 增量 | `page` / `list`+`form`（列格式化） |
| 22 | **数据投影（L1）** | `compile.go:285-306 deriveProjection` → `projection.Derive`（`internal/projection/projection.go`）；产物 `ir/data.projection.yaml` | **已是 DP L1**，但 ❌ **未被 lower 消费**（`grep -rn "projection\." internal/pass internal/render` → 0） | 无（不渲染） |

---

## 3. TIR 差异表

### 3.1 `tir.BackendIR` 每个字段 → sc-mini `tir.Backend`

父项目 `internal/tir/types.go:6-13` 共 7 个顶层字段。

| 父 `BackendIR` 字段 | sc-mini `tir.Backend` 对应 | 判定 |
|---|---|---|
| `Version string` | `Backend` 无 version 字段 | **删除**（sc-mini 靠 `buildinfo` 与 TIR 文件名） |
| `Target string` | `Backend` 无 target 字段 | **删除**（sc-mini 靠 `target.yaml` 的 `name`，不烧进 IR） |
| `App AppMeta{Name,Title}` | `tir.App{Name,Title,TitleKey,Module,DBFile,APIPrefix,Addr}` | 复用（父项目 `AppMeta` 是 sc-mini `App` 的真子集，**需扩展 5 个字段**） |
| `Schema Schema{Tables[]}` | 摊平进 `Backend.Entities[].Fields[]`（sc-mini 无独立 Schema 节点，字段自带 `Column`） | **结构删除**：父项目把「表」与「实体」分成两层，sc-mini 合成一层。**语义等价**（`tir.Field.Column` 即列名），但迁移时 `tir.Table{Name,Source,Indexes}` 的信息需重新落到 `tir.Entity{Table,Plural}` |
| `Resources []Resource` | `tir.Entity` + `tir.Field`；**读侧键集由 DP L2 `ReadShape.ListKeys/GetKeys` 承担**（D-decision §2） | **重组**：`Resource.Fields[]{Name,Column,Type,Computed,Expression,ConstValue,PHP,Source}` ≈ `tir.Field{Name,Label,Type,Column,Widget,System,WriteOnly,Sensitive,I18n}`。父项目的 `ConstValue` 在 sc-mini 无对应（sc-mini 用 `Default`） |
| `Endpoints []Endpoint` | `tir.Endpoint` + `tir.Route` + `tir.Action` **三件套** | **重组**：父项目把「端点 + 路由 + 动作」压在一个 `Endpoint` 里；sc-mini 拆成三份。**这是差异最大的一项** |

#### `tir.Endpoint` 子字段逐项

| 父 `Endpoint` 字段 | sc-mini 对应 | 判定 |
|---|---|---|
| `Resource` | `tir.Endpoint.Entity` | 改名复用 |
| `Style`（`rest_resource`） | `tir.Endpoint.Style` | 复用 |
| `Path` | `tir.Endpoint.BasePath` | 改名复用（**注意：父项目 `Path` 不含 `/api` 前缀，sc-mini `BasePath` 含**；`App.APIPrefix` 承担前缀） |
| `Parameter` | `tir.Endpoint.Param` | 改名复用 |
| `Actions []string` | `tir.Route.ActionKind/ActionName` + `tir.Action.Kind` | **重组** |
| `Search` / `SearchFields` | `tir.Entity.Searchable` + `tir.Entity.ListFilters/ListSorts` + `tir.Source.QueryKeys/FilterKeys` | 重组（父项目挂在 Endpoint，sc-mini 挂在 Entity 与 Source） |
| `Validation EndpointValidation{Create,Update}` | `tir.Guard`（结构化）+ `tir.Field.Required` | **重组**：见 D1 |
| `Computed []ExpressionRule` | `tir.Guard{Synthesised:true}` | 重组（CEL 字符串 vs 结构化谓词，见 D1） |
| `Constraints []ExpressionRule` | `tir.Guard` | 同上 |
| `Lifecycle *Lifecycle` | `tir.Transition{Entity,Field,Initial,States,Terminal[],Rules[]}` | 重组（父项目是 per-endpoint 内嵌，sc-mini 是 Backend 顶层数组） |
| `Permissions *PermissionPolicy` | `tir.Guard` + **需新增** `tir.Endpoint.Ownership` | 重组 + 新增 |
| `MultiCompany *MultiCompanyPolicy` | **无对应** | **新增**（sc-mini 单角色基线，无分区） |
| `SentinelColumn` / `ProtectedColumn` | `tir.Display.SentinelColumn` / `tir.Display.SentinelField` | 重组（sc-mini 双名设计更完整） |
| `DeleteSemantics` / `DeletedAtColumn` | `tir.Field{System,Nullable,NotNull}` | 重组（sc-mini 用字段级 System 标记代替端点级策略） |
| `Derives []DeriveAction` | `tir.Action{Kind:"command"}` + **需新增** `tir.DeriveSpec` | 重组 + 新增（行级复制无对应） |
| `TransitionHooks []TransitionHook` | **无对应** | **新增**（见 §5 专用行为 H1） |
| `Source *trace.SourceRef` | sc-mini TIR **不带 provenance** | **删除**（⚠️ 但 `PROC-TRACE-001` / `TestTraceabilityMandatory` 是 conformance 门禁，见 D4） |

#### 父项目 `tir` 中 sc-mini **没有**的其余类型（全部需新增）

`Index`（sc-mini 无索引声明）、`ScalarCopy`/`LineFieldCopy`/`DeriveAction`/`TransitionHook`（derive 与 hook）、`MultiCompanyPolicy`、`EndpointValidation`/`FieldConstraints`/`Constraint`（若走 D1 甲路线则保留）、`Menu`（sc-mini 是 `MenuItem`，形状近）、`PageCol`（sc-mini `Column` 多 `Kind/Enum/EnumKeys/LabelKey`）、`PageBlock`（sc-mini `Block` 多 `Kind/Position/Endpoint/Ranges/Metrics/Breakdown`）、`PageField`（sc-mini `FormField` 多 `Widget/MaxLength/Help/Default/Options/ReadOnly/Ref/RevealOn`；父项目多 `Currency/Unit/Scale/Keys/RevealField/RevealLabel`）、`API`（sc-mini 无独立 API 客户端节点，**融进 `tir.Source`**）。

### 3.2 `tir.FrontendIR` 每个字段 → sc-mini `tir.Frontend`

父项目 `internal/tir/types.go:16-23` 共 7 个顶层字段。

| 父 `FrontendIR` 字段 | sc-mini `tir.Frontend` 对应 | 判定 |
|---|---|---|
| `Version` | 无 | **删除** |
| `Target` | 无 | **删除** |
| `App` | `tir.App` | 复用 |
| `Menus []Menu` | `tir.MenuItem[]` | 复用（sc-mini 多 `Name`/`TitleKey`） |
| `Pages []Page` | `tir.Page[]` | 复用（sc-mini 多 `ID/Mode/APIBase/Component/ViewMode/Layout/Shells/RelatedLists/Actions/MenuLabel`；父项目多 `Columns` 的 `Format/Parts/Emphasis/CellExpr` 与 `PageBlock` 的 X6 形态） |
| `Apis []API` | **无独立节点** → 融进 `tir.Page.Sources`（经 `tir.WireContract.ViewShape[].Sources`） | **删除并入 L4**（D-decision §6「vue/vue-cap 的 API 客户端直接从 `Sources` 取 path 和 keys」） |

### 3.3 sc-mini TIR 中父项目**完全没有**的（需新增）

`tir.App` 的 `Module/DBFile/APIPrefix/Addr/TitleKey`；`tir.Backend` 的 `Routes/Actions/Services/Metrics/AnalyticsPublish/AnalyticsSession/Transitions/Guards/Relations/Locales/SourceLocale`；`tir.Entity` 的 `Plural/Role/Catalog/Searchable/ListFilters/ListSorts/Scopes/I18nPayload`；`tir.Field` 的 `Nullable/NotNull/Unique/Default/MaxLen/Enum/System/NoList/NoForm/WriteOnly/Sensitive/Widget/Ref/Display/I18n`；`tir.Ref`/`tir.Display`；`tir.Service` 全族（含 `ContractFile/ImplFile/ScopeRange*`）；`tir.Metric`/`tir.Range`/`tir.Bound`/`tir.Filter`/`tir.Metrics`/`tir.Breakdown`/`tir.BreakdownJoin`；`tir.Guard` 全族；`tir.ListFilter`/`tir.EntityScope`；`tir.WireContract`/`ReadShape`/`ViewShape`/`Source`/`PaginationShape`/`StatsShape`/`Cell`/`BreakdownShape`/`BreakdownRow`；`tir.LayoutNode`/`tir.Shell`/`tir.RelatedList`/`tir.PageAction`/`tir.ParamSpec`/`tir.TypeDef`/`tir.TypeField`/`tir.Column`（前端）；`tir.Analytics`（analytics.go 148 行）、`tir.I18n`（i18n.go 20 行）。

---

## 4. 新旧并行策略

**结论：默认方案（`--pipeline v2` 并存 → S3d 切换删除）可行，但需两处修改。**

### 4.1 可行的证据

1. `compile.Run`（`internal/compile/compile.go:60`）的四个阶段（Check → runPasses → render → publish）都有单一入口；`runPasses`（`:240`）在 `Check` 之后调 `pass.LowerToTargetPass`。加 `--pipeline` 开关只需在 `runPasses` 分叉，**不需要改任何 pass 内部**。
2. `tir.BackendIR` / `tir.FrontendIR` 是**纯数据结构**，`internal/render/pipeline` 只读它（`crud_backend.go:49 renderBackendCRUD(backend *tir.BackendIR, ...)`）。新 TIR 可以是**新类型**（`tir/v2`），v1 冻结不动 —— 这正是 D-freeze 要求的。
3. 目标发现是**按目录扫描**的（`pipeline.DiscoverTargets(opts.TemplatesDir)`，`compile.go:76`），`target.yaml` 的 `name` 决定注册名（`templates/vue/target.yaml: name: vue-tdesign`）。新增 `laravel-v2` / `vue-v2` target 目录即可与 v1 并存，**不触碰 v1 模板**。
4. `scc conformance` 的 42 项检查**全部走 v1**（`internal/conformance/runner.go`），v2 不影响硬闸门。

### 4.2 必须做的两处修改

**修改 1：v2 首批不能与 v1 共用 `--backend` 名字空间。**
现 `target.yaml` 的 `name`（`laravel` / `laravel-cap` / `vue-tdesign` / `vue-cap`）就是 CLI 值。若 v2 复用同名，`render.LookupBackend` 会取到错误 target。建议 v2 用 `laravel-cap-v2` 之类的显式名，并在 S3d 切换时改默认值 —— 而不是让 `--pipeline v2` 隐式改写 target 解析。**理由**：让开关只管「走哪条 lower/render」，不管「用哪套模板」，两者可独立测试。

**修改 2：`publishStagingDir` 的清理语义必须先落地（S2b）。**
`compile.go:141 publishStagingDir` 已存在，但 D-output 要求「不在 manifest 里、也不是 `once` 的文件，发布时会被清掉」。若 S3a 在 S2b 之前跑 v2，v2 产物会被 v1 的清理逻辑误删或反之。**这是批次顺序的硬依赖**：S3a 第一批必须等 S2b（或至少等 `once` 语义 + manifest 落盘），README 依赖图里 S2b 与 S3a 是并列的，**建议在 S3a 第一批的准入条件里显式加上 S2b**。

### 4.3 建议的替代方案（不推荐，仅记录）

若人审认为「双份 TIR 类型」成本过高，另一条路是**在现有 `tir` 包内加 v2 字段**（`BackendIRv2` / `FrontendIRv2`），共享 `Column`/`Index` 等不变子结构。代价是 v1 的 `tir` 包会长期携带两套类型，违反 D-freeze「v1 冻结」的意图。**不推荐**。

---

## 5. 专用行为清单

每项列出来源。「来源」列的 `BIR` 指 `examples/*/business.ir.yaml`。

| # | 行为 | 来源 | 现状 | 处置建议 |
|---|---|---|---|---|
| **H1** | **Receipt → SalesOrder `received_cents` 硬编码 hook** | `internal/pass/documentflow_lower.go:113-151 attachReceiptTransitionHooks`。**实体名、字段名、动作名全部硬编码**：`entityByName["Receipt"]`、`entityByName["SalesOrder"]`、`findField(order,"received_cents")`、`findField(receipt,"sales_order")`、`findField(receipt,"amount_cents")`、`entityHasCompleteTransition(&receipt)` 里的 `m["action"]=="complete"`、`Action: "complete"`、`Kind: "increment_reference"` | 产出 `tir.TransitionHook`，被 `crud_backend_vm.go:445-450` → `controller.php.jet` 消费。**无任何声明来源** | **必须由可移植契约建模，或列为待人审移除。** 建议建模为 `ledger` pattern 的 `on_transition` 事件 + `SalesOrder.received_cents` 作为 `balance_key`/累计字段 —— `ledger` 已有 `OnTransition *LedgerTransitionCap{Kind,Name,Events}`（`capir/types.go:158`）和 `AdjustSemantics`，是现成的语义落点。**但注意：`ledger` 当前零消费**，所以这不是「接线」而是「新建一条落线」。**列入 D5 待人审** |
| **H2** | **默认 PS / 无 PS API** | `compile.go:255-278`：`presentation.LoadFromDir` 返回 `found=false` 时，`proj` 为 nil，**不写 `ir/data.projection.yaml`**（`compile.go:125` `if proj != nil`），前端完全由 BIR 的 `FormFields`/`ListCols` 决定（`lower.go:310`、`:161`） | 已落地。实测：`crm`、`quote-to-cash`、`procurement`、`led-erp*`、`lookup-demo` **全部无 `presentation.yaml`**，只有 `crm` 有 | 保留。v2 必须支持「无 PS」路径，且此时 L1 退化为「BIR form surface ∩ 授权」。**新契约要求**：无 PS 时 L2 `GetKeys ≡ ListKeys`（与 S1 阶段性一致，D-decision §11） |
| **H3** | **lookup 目录五元组** | `lower.go:440-461 lookupCatalogMeta` —— **不从 CapIR 读，而是从 `bir.Entity.Patterns` 的 params 重新解析** `sentinel_field`（默认 `is_sentinel`）/`sort_field`（默认 `sort_order`） | 已落地（`lower.go:108-109` → `ep.SentinelColumn/ProtectedColumn`；`:202-205` → `pf.SentinelField/SortField` → vue 模板 `fields/reference/setup.vue.jet:6-7`） | **新 lower 必须改读 CapIR**（`ec.SentinelField`/`SortField`），否则 CapIR 的 lookup 投影永远无效。这也是 D-base「不让新 lower 回读 BIR」的第一处硬冲突 |
| **H4** | **edit-prefill** | `crud_frontend.go:183-275 buildFormData` **只渲染空表单**（`init`/`setup`/`mount` 三个 slot 都不含「按 id 拉取后回填」逻辑）；`api.ts.jet` 有 `getCustomer(id)` 但 form 页不调用 | **部分缺失**：无 prefill 逻辑 | **登记为「新增能力」而非「既有行为」**。任务书已明示「writable-only 入参不要求出现在读侧预填」—— 但注意当前 v1 **连可写字段的 prefill 也没有**。S6a 需明确 prefill 是否进本轮；**若不进，须在行为矩阵里显式标 `pending`，不得写「已交付」** |
| **H5** | **关联 alias / label** | 父项目 **无 alias 概念**：`ResourceRelation.FK` 直接是列名（`crud_backend_vm.go:346` `FK: rel.FK`），模板用 `$this->{{ .Attr }}` 直接取列（`resource.php.jet`） | **v1 缺失**。sc-mini 有完整设计：`tir.Ref{Entity,Table,Alias,Column,Strength,OnDelete,Label}` + `tir.Display{Column,FromTable,Source,SentinelColumn,SentinelField}`，且注释明确「自引用需要不同别名，决定在这里就没有模板会自己编别名」 | **登记为「新增能力」**。S3a 首批若不做 alias，则单表 join 场景与 v1 等价；**自引用场景（如 tree 的 parent）会退化**。需在行为矩阵里标注「自引用关系」为 v2 新增 |
| **H6** | **系统键（system_fields）** | `crud-behaviors` params。⚠️ **registry YAML 与 Go struct 形状不一致**：`patterns/registry/crud-behaviors.yaml:49-56` 声明 `type: array`（`items: string`，enum 含 `deleted_at`），而 `internal/pattern/crud_behaviors.go:45-50` 的 `SystemFields` 是 **struct**（`created_at`/`updated_at`/`created_by`/`updated_by` 四个 string 键）。实测：按 YAML 声明写数组 → `PAT-002 cannot unmarshal array into Go struct field ... system_fields`；按 struct 写 map → 通过。测试（`crud_behaviors_test.go:26,282,383`）**只测 map 形式** | **既有缺陷（YAML↔Go 契约漂移）**，且 `SystemFields` 在 lower/render 零消费 | ① 修正 `crud-behaviors.yaml` 的 `type` 为 `object`（或改 Go 接受两种形状）—— **属 S2a 或独立修复，不在本任务范围**；② 新 CapIR 契约里 `system_fields` 必须**显式定一个形状**并在 S3a 首批实现。**建议 `[]string` 闭集**（与 `created_at/updated_at/created_by/updated_by/deleted_at` 的 YAML enum 一致，且排序稳定） |
| **H7** | **复合键（composite keys）** | `field_expand.go:115-132 compositeKeys`（money→`[name, name_currency]`；quantity→`[name, name_unit]`；address→`name_{6 subfields}`）→ `pf.Keys`（`tir/types.go:334`） | **已落地**，但 ❌ `pf.Keys` 在 render 中**无消费**（`grep -rn "\.Keys" internal/render` → 0）。`crud_frontend.go` 遍历 `form.Fields` 时按 `f.Type` 选 slot，各 slot 自己拼 v-model | 登记：CapIR→TIR 有 `Keys`，**模板不用**。新契约须决定：money/quantity 在前端是**一个控件两个 payload 键**还是**两个控件**。这直接影响 `fields/money/init.vue.jet` 的改写量。**建议在 S3a 首批的 TIR 契约里显式定案** |

---

## 6. 风险清单

| # | 风险 | 严重度 | 证据 | 建议 |
|---|---|---|---|---|
| **R1** | **`examples/crm/acceptance/GeneratedCRMTest.php` 依赖 v1 特有的响应形状，新管线下不一定能沿用** | **高** | 该文件断言：`assertJsonPath('data.0.id', ...)`（Laravel `paginate()` 的 `data` envelope）、`assertJsonPath('customer', $customerId)`（关联以**裸 id** 返回，**无 label 键**）、`assertJsonPath('level','vip')`、`assertJsonValidationErrors(['name','level'])`、`deleteJson(...)->assertNoContent()`。而 sc-mini 的 `tir.Source.Pagination{PaginationShape{Mode,PageKey,SizeKey,TotalKey,ItemsKey}}` 是**目标无关的五键契约**，`tir.ReadShape.ListKeys/GetKeys` 是**闭集**，`tir.Field.Display` 会给 reference **多返回一个 label 列** | **不能直接沿用。** 三处必然变化：① 分页 envelope 键名（`data` → 目标声明的 `ItemsKey`）；② reference 响应会多 `*_label`；③ `GetKeys` 闭集化后可能**多出或少掉**键。**必须逐条重写断言，并按 README「切换前 T12a 的四套 target 必需原 PHP acceptance 全部实际执行且 skipped 为零」执行。** 建议 S3a 首批就把 CRM acceptance 改写为**参数化断言**（键集来自 L4），使 target 差异不影响断言 |
| **R2** | **v1 存在一处可复现的 target 组合编译失败** | **中** | 实跑 6 样例 × 2 target 组合（12 次），11 次成功、1 次失败：<br>`scc compile examples/led-erp --backend laravel --frontend vue-tdesign` →<br>`target.yaml: steps[1].id=crud op=backend_crud: get soft_delete_migration.php.jet: template /soft_delete_migration.php.jet could not be found` | **既有缺陷**（非迁移回归）。根因：`internal/render/pipeline/crud_backend.go:43 defaultBackendCRUDPaths()` **无条件**设 `SoftDeletesMigration` 为非空路径，而 `templates/laravel/`（非 `-cap`）**没有** `soft_deletes.php.jet` 列片段和 `soft_delete_migration.php.jet` 模板；`backendPathsFromStep`（`ops.go:68-95`）也**没有** `soft_deletes_migration` 的覆盖分支（只覆盖 7 个路径键，漏了这个）。<br>**修复归属**：属「目标/模板」缺陷，建议 **S3b** 修（它就是「target 声明驱动」要解决的核心问题）；**S3a 之前需在行为矩阵里登记为已知失败**，不得在 S3d 切换时把它当成 v2 引入的回归 |
| **R3** | **`laravel` 与 `laravel-cap` 的产物能力不对等，行为矩阵不能把它们当同一 target** | **中** | `laravel/target.yaml` 无 `policy` 路径 → `crud_backend.go:229` 的 `paths.Policy != ""` 不成立 → **不发 Policy**。`laravel` 也无 `soft_deletes_migration`、`columns/soft_deletes.php.jet`、`policy.php.jet`、`AuthController.php`、`personal_access_tokens` 迁移。`laravel-cap` 有全部四项 + `laravel_current_subject.php.jet` | 行为矩阵必须**按 target 分别登记**。S3d 的「四套 target」要明确是「`laravel`/`laravel-cap`/`vue`/`vue-cap` 四套目录」还是「laravel/vue 两套 × cap/non-cap 两变体」—— **建议前者**（`vue` 与 `vue-tdesign` 是同一份 `templates/vue`） |
| **R4** | **`packages/sra-laravel` 的 README 与编译器产物矛盾** | **中** | `packages/sra-laravel/README.md`：「本包独立于编译器权限 MVP：**`scc` 不生成 Policy**；运行时装配由应用代码完成。」但 `templates/laravel-cap/overlays/policy.php.jet` 确实生成 `app/Policies/XxxPolicy.php`，`crud_backend.go:229-238` 会 emit | 文档过时（编译器已生成 Policy）。**须在 S3a 首批确定 SRA 的边界**：Policy 是编译产物还是运行时装配？D-decision §3 只讲了 Service 的 once 语义，没讲 Policy。**列入 D6 待人审** |
| **R5** | **注入式 PHP acceptance 无任何自动化执行入口** | **高** | `find . -maxdepth 2 -name '*.yml'` 无 `.github/workflows`（**仓库根本没有 CI 目录**）；`examples.sh` 只有一行 `go run ./cmd/scc compile examples/crm -o output`；`conformance/level-2/COVERAGE.md` 声称「CI executes it against MySQL 8 and also runs Composer audit, Vue audit, typecheck, and production build」，`docker-compose.yml` 也只提供 MySQL 8 —— **但仓库内无任何脚本或 CI 配置执行这些**。`grep -rn "acceptance\|phpunit" --include='*.md' --include='*.json' --include='*.yaml' .`（排除 docs/planning）→ **0 命中** | **这是最大的验证缺口。** S1 依赖的「真实 HTTP 跨角色验证」和 T12a 的「原 PHP acceptance 全部实际执行且 skipped 为零」在当前仓库里**无法自动验证**。**必须在 S3a 首批之前（或同期）建立执行入口**，否则 S3d 的切换闸门不可判定。**列入 D7 待人审（阻塞级）** |
| **R6** | **`internal/bir` 反向依赖 `internal/pattern`，与「DP/L1–L3 只在 projection、lower 只消费」的包分层冲突** | **中** | `go list -deps`：`bir -> capir diagnostic expression pattern trace`。直接 import：`internal/bir/types.go:27`（`Patterns []pattern.PatternRef`）、`internal/bir/validate.go:124-125`（`pattern.DefaultRegistry().IsKnown` / `.KnownNames()`） | 要让新 lower **只读 CapIR**，必须先解开这个环。方案：`bir.Document` 不再持有 `pattern.PatternRef`（改为持有中立的 `PatternRef{Name,Params}` 定义在 `bir` 或新 `patternref` 包），`pattern` 反向依赖 `bir`。**这是 S3a 首批的前置重构**，工作量 **M**，且会改 `schemas/business.ir.schema.yaml` 的引用方式。**建议列入 S3a 第一批** |
| **R7** | **`internal/conformance` 有在途未完成代码，导致 `go build ./...` 失败** | **中** | 见 §0。`internal/conformance/closedset.go:65,110` 编译错误 | **非本任务范围**。但它使「`go build -o /tmp/scc ./cmd/scc` 后跑 conformance」这条 README §4.7 硬闸门**当前无法执行**。**须由 T0 任务完成后恢复。列入 §8 F0** |
| **R8** | **money/decimal 的存储契约与 sc-mini 冲突** | **高** | sc-mini `templates/gin/target.yaml:35` `decimal: float64`、`:54` `decimal: REAL`。父项目实跑产物：`$table->decimal('order_total', 19, 2)` （`/tmp/scout-out/procurement-laravel-cap-vue-cap/backend/database/migrations/..._03_create_purchase_orders_table.php:18`） | D-decision §12 明文「父项目金额不退化为 float64/REAL」。**sc-mini 的 `storage.column_types.decimal: REAL` 不可复用。** 新 target 词汇表必须把 decimal/money 映到定点类型（MySQL `DECIMAL(19,scale)`、SQLite 的整数分或 decimal 扩展）。**列入 D2 待人审** |

---

## 7. 基础契约

### 7.1 CapIR 输入契约

#### 7.1.1 三类来源的划分

| 来源类 | 含义 | 字段举例 |
|---|---|---|
| **（甲）当前已有** | `capir/types.go` 已有且 lower 已在读 | `EmitSchema`、`Endpoints[]{Resource,Style,Path,Parameter,Actions}`、`APIs`、`Menus`、`Pages[]{Kind,Entity,Label,Path,API,Search,SearchFields,ListColumns,FormFields}`、`Computed/Constraints`（CEL 字符串）、`Lifecycle{Field,States,Initial,Transitions}`、`Permissions{OwnershipField,OwnershipActions,Roles}`、`FieldGrants[].Field`、`DeleteSemantics`、`DocumentFlow`、`MultiCompany` |
| **（乙）前半段 Kernel 规范化新增** | Kernel 层（`internal/pass/normalize.go`、`relation.go`、`internal/bir/field_types.go`）应规范化进 CapIR、但当前**不存在**的字段 | **实体字段全表**（名称/类型/必填/唯一/label/enum values/scale/currency/unit/reveal_field/computed/source）、**关系全表**（基数/强度/on_delete/parent_field/line_order_field）、`ListCols`/`FormFields` 的解析结果、物理名列名（`Enrichment.EntityTable/FieldColumn/CollectionFK`） |
| **（丙）Pattern 展开新增** | 由 `internal/pattern/*.go` 投影、但 lower 未读的字段 | `Relations[]`（master-detail 投影）、`CatalogRole/DisplayField/SentinelField/SortField/AllowInactive/Filter/DisplayI18n/CodeField`、`HasTree/RootMode/ChildrenRelation/OnDeleteChildren/MaxDepth/SiblingOrderField/QueryIntents/ValidationKinds`、`OptimisticLock/OptimisticLockField/SystemFields`、`Lifecycle.TerminalState/TerminalStates/FieldRules`、`Transition.Guard`、`Permissions.RequiredOwner/OwnershipTarget`、`FieldGrant.{ReadableBy,WritableBy,Mask,Exportable,Searchable,Storage,WhenOverrides,ProfileName,Name,Predicate,Actions,Compose}`、`Stakeholder`、`Assignment`、`Notification`、`AuditLog`、`Approval`、`Sequence`、`Snapshot`、`Ledger`、`ImportExport`、`Paginated/CursorSupport/StableSortColumn/DefaultPageSize/MaxPageSize/PerContextPageSizeOverrides`、`Validatable`、`WebhookEndpoints/AllowedWebhookEvents`、`Reporting`、`SoDConstraints`、`EndpointCap.Guards[]` |

#### 7.1.2 输入契约逐项（新 lower 可只读 CapIR 的最小完备集）

**不含物理表名/列名/框架词法** —— 这是硬约束。当前 `tir.Column.Name` 是**物理列名**（`lower.go:250 colName := enr.ColumnFor(e.Name, f.Name)`），`tir.Resource.Table` 是**物理表名**（`lower.go:305 Table: enr.TableFor(e.Name)`）。**新契约必须把物理名留给 target 词汇表或 `Enrichment` 派生层，不能进 CapIR。**

| 项 | 契约 | 现状 | 归类 |
|---|---|---|---|
| **实体字段全表** | `Entity.Fields[]{Name, Label, Type, Required, Unique, Values(enum), Computed, Editable, Source, TypeParams}` | ❌ CapIR **完全没有**。`lower.go:249` 直接遍历 `e.Fields`（BIR） | **（乙）新增** |
| **默认值** | 每字段一个 `Default`（标量或 by-type 零值） | ❌ 无。`tir.Field.Default` 在 sc-mini 存在，父项目无 | **（乙）新增** |
| **必填** | `Required bool` | ❌ CapIR 无。`lower.go:466` 读 `f.Required`（BIR） | **（乙）新增** |
| **唯一** | `Unique bool`（Level 2 限每实体一个） | ❌ CapIR 无。`lower.go:468-474` 读 `f.Unique`（BIR）并生成 `Constraint{Kind:"unique", Table, Column}` | **（乙）新增**。注意 `Constraint.Table/Column` 是**物理名**（`lower.go:471-472`），新契约应只留字段名 + 目标自己解析 |
| **decimal scale** | `Scale *int`，0–8，**默认 2**（`bir/field_types.go:30,39`） | ⚠️ 规则在 `bir.FieldScale`，`field_expand.go:38,44,55` 调用它，但**结果只进 TIR**。CapIR 无 | **（乙）新增** |
| **money currency** | `Currency string`，必填，`^[A-Z]{3}$`（`bir/field_types.go:25`）；卫星列名 `<col>_currency`，宽 3（`field_expand.go:13,47`） | ⚠️ 校验在 `bir/field_types.go:88-97`；投影在 `field_expand.go:91`（`ConstValue: f.Currency`）。**CapIR 无** | **（乙）新增**（值）+ **（丙）**（卫星列由 target 词汇表派生） |
| **quantity unit** | `Unit string`，必填，`^[A-Za-z0-9]{1,16}$`（`field_types.go:26`）；卫星列名 `<col>_unit`，宽 16（`field_expand.go:15,58`） | ⚠️ 同上，**CapIR 无** | **（乙）新增** |
| **address 子字段** | 固定六项 `line1, line2, city, region, country, postal_code`（`bir.AddressSubFields`，`field_types.go:33`）；**required 只传播到 `line1`**（`field_expand.go:69`）；每项 string max 255 | ⚠️ `bir.AddressSubFields` 是**父项目自有的规范常量**（sc-mini 无对应）。CapIR 无 | **（乙）新增**（子字段清单）+ **（乙）**（required 传播规则） |
| **关系基数** | `Kind: collection \| reference`（`bir/types.go` Relation.Type） | ❌ CapIR 无。`lower.go:366,379` 读 `r.Type`/`f.Type`（BIR） | **（乙）新增** |
| **关系强度** | `Strength: lookup \| master_detail`（RFC-0005），默认 `lookup`；`master_detail` 时 `on_delete` 默认 `cascade`（`lower.go:292-300 edgeOnDelete`） | ⚠️ 投影在 `capir.EntityRelation.Strength`（`capir/types.go:641`），**但 lower 读 BIR**（`lower.go:372,385`） | **（甲）+（乙）**：字段已在 CapIR，需在 S3a 首批让 lower 改读它 |
| **on_delete** | `restrict \| set_null \| cascade`；显式值优先，否则 `master_detail`→`cascade`，`lookup`→空（DB 默认 RESTRICT，`lower.go:289-300`） | ⚠️ 同上，`capir.EntityRelation.OnDelete`（`:644`）已存在但未被读 | **（甲）+（乙）** |
| **来源定位（provenance）** | 每个能力与字段带 `Source *trace.SourceRef` | ✅ 已有：`capir.ExpressionRule.Source`（`:363`）、`Lifecycle.Source`（`:389`）、`PermissionPolicy.Source`（`:397`）、`ActionGuard.Source`（`:670`）、`tir.*.Source`。❌ 但 `EndpointValidation`/`FieldConstraints.Source` 有（`tir/types.go:252`），**CapIR 侧无字段级 Source** | **（乙）新增字段级 Source**（⚠️ 见 D4：sc-mini TIR 不带 provenance，会与 `PROC-TRACE-001` 冲突） |
| **权限** | 三条正交轴：① 对象/动作（`Permissions.Roles[]{Role,Actions[]{Action,Scope}}`）② 记录级（`OwnershipField/OwnershipActions` + `FieldGrants[].Predicate`）③ 字段级（`FieldGrants[].ReadableBy/WritableBy`） | ⚠️ ①②部分有、③**只有 `Field` 名被读**（`lower.go:599 restrictedFieldSet`）。**且 `restrictedFieldSet` 的语义是「剔除」而非「按角色授权」** —— 它把受限字段从 Resource 里删掉，等于「所有人都看不到」，而不是「有角色的人看得到」。**这是语义损失，必须在 S1/S3a 修正** | **（丙）新增**（`ReadableBy`/`WritableBy` 的角色语义） |

#### 7.1.3 其他必须登记的输入事实

- **`Enrichment`（`internal/pass/relation.go:5-15`）**：物理表名/列名/FK 列名的派生结果，**当前只在 lower 内部流转，不进 CapIR**。新契约须明确：这些是 **target 词汇表职责**（D-target），还是保留一个独立的 `PhysicalNames` 中间层。**建议后者**—— 因为 `FKName(target) = ToSnake(target)+"_id"`（`naming.go:53`）是**跨 target 的约定**，不是 Laravel 词法。
- **双向关系强校验**（`relation.go:99-131`）：每个 reference 必须有唯一 reciprocal collection，反之亦然；同一 (from,to) 方向不得有两个 reference（会共享 FK 列）。**这是 BIR 级不变量，须在 Kernel 规范化阶段保留，不能只存在于 lower。**
- **`ListCols`/`FormFields` 缺省**（`normalize.go:44-62 NormalizePass`）：`ListCols` 缺省 = 全部字段名；`FormFields` 缺省 = 非 computed 且非 principal 的字段名。**新契约须把这两个缺省规则的产物写进 CapIR**，否则新 lower 无法复现 `buildResource` 的第二遍（`lower.go:335-359`，那条「form 之外的字段按 computed/principal/enum/reference 条件补投影」的规则是**实测过的踩坑注释**）。

### 7.2 既有行为矩阵

**基线**：`/tmp/scc-wt`（commit `8a08cc8`）+ 实跑产物（§9 命令 6、7）+ 现有 PHP acceptance 源文件。**未接线的 CapIR 不是既有行为**（下表严格按此原则）。

| 样例 | 触发 | 路由 / method | 请求 | 分页 envelope | 响应键 / 类型 | 主体权限 | 关系 | CEL | 生命周期与失败行为 | 四套 target 覆盖 | T12a 检查 ID（建议） |
|---|---|---|---|---|---|---|---|---|---|---|---|
| **crm** | `Customer`/`Contact` 各挂 `crud`（`business.ir.yaml:28,38`） | `Route::apiResource('customers', …)->only([index,store,show,update,destroy])`（实跑 `scc_api.php:15-20`）；`GET/POST /api/{resource}`、`GET/PUT/DELETE /api/{resource}/{param}` | POST body = **逻辑字段名**（`name`/`phone`/`level`/`customer`），非列名（`toController` 的 `FieldMaps` 做 `logical→column`，`crud_backend_vm.go:481-483`） | Laravel `paginate()` 默认：`data[]` + `links` + `meta`（`list.php.jet:55-57`）。**page size 硬编码 20，>100 回落 20**（`:47-51`）；参数名 `per_page` | `apiResourceFieldVM{JSON: f.Name, Attr: f.Column}`（`crud_backend_vm.go:587`）。**create 响应 201 + 完整字段**；**update 响应 200**；**delete 204 No Content**。`assertJsonPath('customer', $customerId)` → reference 返回**裸 id，无 label 键** | ❌ 无。`crm` 无 `rbac`/`ownership` → `vm.HasPermissions=false` → **不发 `CurrentSubject`**，`HasAuthSubject=false` → list 不 `scopeRead`。**任何已认证请求都能全量读写** | `Contact.customer` reference + `Customer.contacts` collection（`crud_frontend.go:41-51` 断言双向可达）。`master_detail` 未用 | ❌ 无 computed/constraints | ❌ 无 lifecycle。**失败行为**：`assertUnprocessable` + `assertJsonValidationErrors(['name','level'])`（枚举越值 + 必填缺失）；`customer: 999999` 触发 `exists` 规则 → 422 | ✅ `laravel`/`vue` **实测通过**（107 文件）；✅ `laravel-cap`/`vue-cap` **实测通过**（114 文件）。**注意 crm 有 `presentation.yaml`**，是唯一有 PS 的样例 | `v2.crm.crud` / `v2.crm.validation` |
| **quote-to-cash** | `crud` × 8 实体；`SalesOrder` 另挂 `master-detail`/`lifecycle`/`ownership`/`rbac`（实跑 `capability.ir.yaml:174-179`） | 同上；`SalesOrder` 因 `lifecycle != nil` → `routeVM.HasTransition=true`（`crud_backend.go:102`） | 同上 | 同上 | 同上 | ✅ `SalesOrder` 有 `Permissions` → `HasPermissions=true` → 发 `current_subject.php.jet` + `laravel_current_subject.php.jet`（`crud_backend.go:268-277`）；`HasAuthSubject=true` → list `scopeRead`。acceptance `GeneratedLevel2Test.php` / `GeneratedMasterDetailTest.php` | `Quote.lines`/`SalesOrder.lines` master_detail → `edgeOnDelete` 默认 **cascade**（`lower.go:296-297`）；模板 `foreignId.php.jet` 消费 `OnDelete` | `QuoteLine` 等有 `computed`（`lower.go:97` → `crud_backend_vm.go:366`；`phpParamMap` 生成 PHP 数组字面量 `crud_backend_vm.go:180-190`）。后端求值（`controller.php.jet`），前端只做投影 | ✅ `lifecycle{field: state}`。**transition 走 `methods/*.php.jet` 的独立路由**（`crud_backend.go:106 ComposeFragments`），**直接更新 state 字段的拒绝规则由 `crud_backend.go` 之外的何处实施需 T12a 逐条验证**（本次未逐条确认，见 §8 F4） | ✅ 两组合均通过（153 / 161 文件）。**无 `presentation.yaml`** | `v2.q2c.crud` / `v2.q2c.master_detail` / `v2.q2c.lifecycle` / `v2.q2c.authz` / `v2.q2c.cel` |
| **procurement** | `PurchaseOrder`/`PurchaseOrderLine` 挂 `crud`+`master-detail`；`lifecycle` 在多实体 | 同上 | 同上 | 同上 | 同上 | 视实体而定 | master_detail，FK 在子表 | 未见 | ✅ `lifecycle`（实跑有 `from: confirmed, to: received` 等 transition） | ✅ 两组合均通过（124 / 131 文件）。**conformance 有 `negative.procurement-version-mismatch`** | `v2.procurement.*`；⚠️ 任务书要求「不把采购类型兼容延期到 S7c」→ 采购的**类型**（`qty`/`unit_price` 的 quantity/decimal）必须在**首批**覆盖 |
| **led-erp-full** | 样例中 Pattern 最全：`crud`/`lifecycle`/`lookup`/`master-detail`/`multi-company`/`approval`/`crud-behaviors`/`document-flow`/`field-security`/`tree`/`rbac`/`ownership`/`audit-log` | 全部 | 全部 | 全部 | 全部 | ✅ 全部 | ✅ 含 tree 自引用 | ✅ | ✅ 含 `document-flow` derive | ✅ 两组合均通过（207 / 219 文件） | `v2.lederp.*`；⚠️ 实测 `multi-company` 只落地到 `MultiCompanyPolicy`（分区字段注入 + `scopeRead`），**`CrossPartition`（`read_all`/`declared_pairs`）未落地** |
| **led-erp** | 含 `tree`/`crud-behaviors`/`field-security`/`approval`/`audit-log` | 同上 | 同上 | 同上 | 同上 | ✅ | ✅ tree | ✅ | ✅ | ⚠️ **`laravel` 实测编译失败**（R2：`soft_delete_migration.php.jet` 缺失）；✅ `laravel-cap` 通过（202 文件） | `v2.lederp.soft_delete` / `v2.lederp.tree` |
| **lookup-demo** | `crud`+`lookup` | 同上 | 同上 | 同上 | 同上 | ❌ | lookup reference | ❌ | ❌ | ✅ 两组合均通过（106 / 113 文件） | `v2.lookup.*` |

#### 7.2.1 三类登记（严格区分）

**（甲）已交付行为**（v1 产物实证存在）：

| 行为 | 证据 |
|---|---|
| 5 动词 REST（list/create/get/update/delete） | `crudActions`（`crud.go:10`）+ `registry.yaml: action_methods` + 实跑 `scc_api.php` |
| Form Request 校验（8 种约束：`required`/`string`/`enum`/`integer`/`exists`/`conditional_required`/`numeric`/`unique`） | `registry.yaml: constraints`（8 项）+ `composeFieldRules`（`crud_backend.go:311`） |
| migration 列片段 8 种（`id`/`string`/`enum`/`foreignId`/`integer`/`boolean`/`timestamp`/`decimal`） | `registry.yaml: columns`（8 项）+ `toMigTable`（`crud_backend_vm.go:290`） |
| 逻辑名↔物理列映射（`FieldMaps`、`FilterableMap`、`SortableMap`、`apiResourceFieldVM`） | `crud_frontend.go`… 实跑 `CustomerController.php` |
| Laravel `paginate()` envelope（`data`/`links`/`meta`），`per_page` 默认 20 上限 100 | `list.php.jet:47-57` |
| 关键字搜索（`keywords` 参数 + `SearchFields` 白名单，`LIKE %kw%` OR 串联） | `list.php.jet:6-23` |
| 白名单过滤（`filter[logical]=value`，支持 `in` / 逗号分隔多值） | `list.php.jet:25-38` |
| 白名单排序（`sort` + `sort_dir`，默认 `orderByDesc('id')`） | `list.php.jet:39-45` |
| 白名单 eager-load（`with=rel`，仅 `belongsTo`） | `list.php.jet:47-52` |
| 生命周期 transition 路由 | `crud_backend.go:102` + `render.ComposeFragments("actions", …)` |
| document-flow derive（含行级复制、`allow_rederive: once` 幂等、`source_gate` 状态门） | `documentflow_lower.go` + `crud_backend_vm.go:405-444` + `deriveVM.RederiveOnce`（`:413`） |
| multi-company 分区注入（create 注入 + list scope + 表单剔除） | `multicompany_lower.go` + `crud_backend.go:296` + `list.php.jet:2` |
| soft delete（专用 migration + 模型 trait） | `crud_backend.go:241-259` + `columns/soft_deletes.php.jet` |
| lookup sentinel 保护（destroy 拒绝 sentinel 行、update 拒绝改 sentinel 行的 display 列） | `lower.go:106-110` + `controllerVM.SentinelCol/ProtectedCol`（`crud_backend_vm.go:100-101`）+ `policy.php.jet` |
| conditional_required（选 sentinel 行时必填 reveal 字段，服务端查目录表） | `lower.go:412-427`（`DependsOn`/`When:"sentinel"` + `Table`/`Column`）+ `constraints/conditional_required.rule.jet` |
| CEL computed/constraints 后端求值 + 参数类型强转 | `expand.go:39-67` + `crud_backend_vm.go:366-390` + `phpParamMap` |
| RBAC Policy 生成（角色×动作矩阵 + ownership + 分区断言） | `policy.php.jet` + `permissionVM` |
| CurrentSubject 契约 + Laravel 实现 | `crud_backend.go:268-277` |
| 复合类型 money/quantity/address/decimal（列、API 键、约束、前端 scale/currency/unit/keys） | `field_expand.go` 全部 + `registry.yaml: columns.decimal` + `constraints.numeric` + `fields/{money,quantity,address,decimal}/*` |
| 前端 9 种字段控件 × 4 个 slot（widgets/field_init/field_setup/field_mount） | `templates/vue/overlays/registry.yaml`（4 组 × 9 项） |
| 菜单 / 路由 / API 客户端生成 | `crud_frontend.go:152-177` |

**（乙）已有缺陷**（v1 现状，非迁移引入）：

| # | 缺陷 | 证据 |
|---|---|---|
| D1 | `led-erp` + `laravel` 编译失败（R2） | 实跑报错原文 |
| D2 | `crud-behaviors.system_fields` 的 YAML（array）与 Go（struct）形状不一致（H6） | 实跑 `PAT-002` + `crud-behaviors.yaml:49-56` vs `crud_behaviors.go:45-50` |
| D3 | `restrictedFieldSet` 把「按角色授权」退化为「全员剔除」 | `lower.go:599-608` + 注释自述「hide the column, still return full data security illusion」——但它修的是**反方向**问题（避免无条件返回），代价是**授权角色也拿不到** |
| D4 | `scc` 生成了 Policy，但 `packages/sra-laravel/README.md` 声称不生成（R4） | 两侧文件原文 |
| D5 | 无 CI / 无 acceptance 执行入口（R5） | `.github/` 不存在；`examples.sh` 单行 |
| D6 | `internal/bir` → `internal/pattern` 反向依赖（R6） | `go list -deps` |
| D7 | `internal/conformance` 在途代码破坏 `go build`（F0） | 编译错误原文 |
| D8 | `scc` 仓库根的 `scc` 二进制可能过期（README §4.8 已警告）；本次未使用它，全部现编/用 S0 基线 | — |

**（丙）新增能力**（v1 **没有**，S3a/S3b 引入；**不得写成「已交付」**）：

L4 WireContract（五键分页 + `ReadShape.ListKeys/GetKeys/AuthTrimmed`）、L3 请求限定闭集（`tir.Source.QueryKeys/FilterKeys/LookupKeys`）、`tir.EntityScope`（命名切片）、`tir.Guard` 结构化谓词（替代/并行 CEL）、`tir.Service`（command/export，`ContractFile` 每次重写 + `ImplFile` once）、`tir.Metric`/`Range`/`Breakdown`、`tir.Display`（reference label）、`tir.Ref.Alias`（自引用别名）、`tir.Field.WriteOnly/Sensitive/NoList/NoForm`、`detail` 页面种类、`mode: create|edit`、`tir.Page.Layout/Shells/RelatedLists/Actions`、self-target 的 `abi`/`verify:`/`runtime:`（T1/T2）、Data Projection 三段产物（`views`/`entities`/`wire`）。

### 7.3 目标差异表

| 维度 | 父项目现状（laravel/vue） | sc-mini（gin） | 判定 | 负责人 |
|---|---|---|---|---|
| **Go 表达式** | ❌ 不生成 Go。CEL 在 **PHP 运行时**求值（`skeleton/app/Services/CelEvaluator.php`） | `BuildGuardView`（`context_guard.go:18`）生成 Go 条件（`guardCondition` + `naming.Pascal`） | **需重新实现**（Laravel 侧）；**Go 侧可复用 `context_guard.go` 的谓词→Go 拼装思路**（但 PHP 拼装是新的） | S3b（Go 表达式）+ S7c（Gin） |
| **PHP 表达式** | `crud_backend_vm.go:180-190 phpParamMap`（生成 PHP 数组字面量）；`:527-547 phpAssocMap`（生成 PHP 关联字面量） | ❌ 无 | **需重新实现**。⚠️ D-target 明文要求「不在 Go 里拼 PHP 字面量」——**`crud_backend_vm.go` 正是这样做的**，必须改成 `target.yaml` 词汇表声明 | **S3b** |
| **JS/TS 表达式** | `PageCol.CellExpr`（`tir/types.go:304`，注释自述「generated JS expression」）—— **由谁生成？** 本次未找到生成点（`grep -rn "CellExpr" internal/` → 仅 `types.go:304` 与 `presentation/`）→ **疑似死字段** | sc-mini `Shell.WhenOp/WhenValues` → 前端谓词 | **需核实并重新实现**。⚠️ 见 §8 F3 | **S3b / S6a** |
| **SQLite SQL** | ❌ 不用（MySQL 8，`docker-compose.yml`） | `filter_sql.go:19 FilterSQL`（`?` 占位）+ `:35 FilterSQLInline`（内联字面量，**`today` 锚点显式报错**）；`context_metrics.go` 聚合 | **unsupported（当前轮）** —— 父项目 v1 只承诺 MySQL | S7c |
| **MySQL SQL** | Laravel 查询构造器（`list.php.jet`）；`exists.rule.jet` 走 `Rule::exists()` | `filterSQL` 的方言是 SQLite 风格（`?`、函数名 `date()`） | **需重新实现**（Laravel 侧已有；sc-mini 的 `filterSQL` 只适用于 gin+SQLite） | S3b |
| **精确数值** | `decimal(19, scale)`（实跑产物实证），scale 默认 2、上限 8（`bir/field_types.go:31,132`）；JSON 侧 `ResourceField{Type:"decimal"}` | `target.yaml:35,54` → `float64` / `REAL` | **unsupported（sc-mini 的 decimal 映射不可复用）**。D-decision §12 明禁 float64/REAL。⚠️ **PHP 侧 `json_encode` 对无 cast 的 decimal 会输出字符串还是浮点需 T12a 实测**（`toModel` 只对 `enum` 加 cast，`crud_backend_vm.go:332-334`）——**这是一个未验证的兼容风险，列入 §8 F5** | **S3b**（target 词汇表）+ T12a（实测） |
| **JSON 类型** | Laravel `JsonResource` + `AnonymousResourceCollection`（`list.php.jet:55`） | `tir.Source.Response` + `PaginationShape{ItemsKey}` 抽象 | **需重新实现**（`ItemsKey` 由 target 声明） | S3b |
| **生命周期接口** | 无独立 transition 路由生成器：`routeVM.HasTransition=true` 只影响 `scc_api.php.jet` 的 `->only([...])` 是否含 transition 动词；实际 transition 路由**由 `methods/*.php.jet` 片段承担**（`crud_backend.go:106`）。**⚠️ 本次未找到「独立 transition 路由」的生成代码** —— 见 §8 F4 | `tir.Transition` + `tir.Route{ActionKind:"transition"}` + `PageAction.LifecycleVerb/TargetState/StateField/FromStates` | **需重新实现**。⚠️ **D-decision §12 明文把「生命周期独立 transition 路由」列入 v1 等价范围，但 v1 是否真有？本次盘点未确证** | **S3a 首批（阻塞）** |
| **分页 envelope** | Laravel `paginate()`：`data`/`links`/`meta`，`per_page`（默认 20/上限 100） | `PaginationShape{Mode,PageKey,SizeKey,TotalKey,ItemsKey}` 五键抽象 | **需重新实现**（target 声明 `PageKey`/`SizeKey`/`ItemsKey` 的具体值）。⚠️ 语义变化 V1 | **S3b** + T12a |
| **认证 / RBAC / 审计 / 乐观锁** | ✅ 父项目 v1 有：`rbac`（Policy 生成）+ `ownership` + `field-security` + `CurrentSubject` + `packages/sra-laravel`（RFC-0001 单调 OR）+ `packages/sra-schema` | ❌ **sc-mini 是单角色基线**。`tir.Guard` 只做行级断言，**不提供认证、不提供 RBAC 角色矩阵、不提供审计、不提供乐观锁** | **sc-mini 不提供等价证据**。D-decision §12 已明文：「认证/RBAC/审计/乐观锁不由其提供等价证据」。全部需父项目自有实现（`packages/sra-laravel` 是资产） | **S1**（权限闭环）+ S3a（`OptimisticLock` 需新增） |
| **i18n** | 父项目 v1 无 i18n 输出 | `internal/pass/i18n_*.go`（9 文件）+ `tir/i18n.go`（20 行） | **需重新实现**。⚠️ 且 sc-mini 的 i18n 输出**全部绕过 `emit.Writer`**（见 §7.6） | **S6b** |
| **分析 / analytics** | 父项目 v1 无 | `tir/analytics.go`（148 行）+ `analyticsexec/`（6 文件）+ `sessionanalytics/`（4 文件）+ `internal/analytics{,host,publish,session}` | **需重新实现**，且**部署假设完全不同**（见 §7.6） | **S7a/S7b** |

#### 语义变化登记（**不得用「预期改进」掩盖**）

| # | 变化 | v1 现状 | v2 目标 | 性质 | 人审 |
|---|---|---|---|---|---|
| **V1** | 分页 envelope 键名 | `data`（Laravel 默认） | `ItemsKey`（target 声明） | **兼容性变化** —— CRM acceptance 的 `data.0.id` 断言会失败 | **必须** |
| **V2** | reference 响应多 label 键 | 裸 id | `{ref}_id, {ref}_label}` 或按 `tir.Display.Column` | **兼容性变化** —— CRM acceptance 的 `assertJsonPath('customer', $customerId)` 会失败 | **必须** |
| **V3** | 读侧键集闭集化 | `Resource.Fields` 全投影 | `ReadShape.GetKeys` 闭集 | **兼容性变化** —— 多余键消失 | **必须** |
| **V4** | 字段授权语义反转 | `restrictedFieldSet`：**剔除**受限字段（全员不可见） | 按 `ReadableBy` **授权**（有角色者可见） | **语义修正**，但会**新增**可见字段 | **必须** |
| **V5** | 目标无关的 decimal 存储 | `decimal(19,2)` | 同（保持） | ✅ **无变化**（D-decision §12 要求） | — |
| **V6** | transition 路由形态 | **已确证（§10.4 复核更正）**：模板 `scc_api.php.jet:21-23` 生成独立 `POST {path}/{param}/transitions/{action}`，实测 `quote-to-cash` / `level-2 procurement` 均产出 | 复现同一形态 | ✅ **无变化**（原判「需先确证 v1 现状」已解除） | — |
| **V7** | `Currency`/`Unit` 卫星列的 API 暴露 | `ConstValue` → 模型 `booted()` 填 + **进 `apiResource`**（`toAPIResource` 遍历全部 `Resource.Fields`，`crud_backend_vm.go:586`） | ⚠️ 卫星键在**响应里出现**（`currency`/`unit`）；`crud_frontend.go` 已用 `pf.Keys` 声明双键 | **需确认现状**：`currency` 键**当前就在响应里**。这是不是期望行为？ | **必须** |

### 7.4 依赖与批次

#### 7.4.1 现有包依赖（`go list -deps` 实证，非推断）

```
bir         -> capir diagnostic expression pattern trace      ← ⚠️ 反向依赖 pattern
capir       -> trace
pattern     -> capir diagnostic trace
pass        -> bir capir diagnostic expression pattern tir trace
tir         -> trace
projection  -> diagnostic presentation tir trace
presentation-> diagnostic tir trace
render      -> tir trace
render/pipeline -> render tir
sra         -> （无内部依赖）
expression  -> （无内部依赖）
diagnostics -> （无内部依赖）
trace       -> （无内部依赖）
compile     -> bir buildinfo capir diagnostic expression pass pattern
              presentation projection render render/pipeline tir trace
```

#### 7.4.2 目标无环依赖图（D-decision §11 要求 S3a 编码前给出）

```
  PS (presentation)
        │  Load
        ▼
  Interaction Expand                     ← S6a 新增
        │
        ▼
  DP Derive  ──────────────────── internal/projection （L1 读投影 / L2 聚合 / L3 请求限定）
        │                                        │
        │ 只消费                                 │ 只消费
        ▼                                        ▼
  CapIR  ──────────────►  Lower  ──────────────►  TIR  ────────►  Render
（可移植语义快照）      （不读 BIR）        （Backend/Frontend）  （只读 TIR + L4）
   ▲                                                             ▲
   │ 读                                                          │ 只读
  BIR + Pattern 展开                                    Wire（L4）· 只读，绝不回流 Lower
```

**必须成立的无环约束**（逐条给出验证方式）：

| 约束 | 验证方式 | 现状 |
|---|---|---|
| `lower` 不 import `bir` | `go list -deps ./internal/pass` 应不含 `bir` | ❌ **当前含**（`pass/lower.go:6` import bir）。**S3a 首批必须解开** |
| `wire` 不被 `lower` 依赖 | `go list -deps ./internal/pass` 应不含 `wire` | ✅ 尚无 `wire` 包。S3a 新建时须保证 |
| `render` 不 import `bir`/`capir`/`pass` | `go list -deps ./internal/render ./internal/render/pipeline` | ⚠️ **当前含 `pass`**：`render/pipeline/crud_frontend.go:10` import `internal/pass`（用 `pass.ResourcePath`）。**须解开** —— 改由 target 词汇表提供路径命名 |
| `projection` 不被 `lower` 依赖 | `go list -deps ./internal/pass` | ✅ 当前不含（但 DP 也未被 lower 消费，是「双向都未接」） |
| `bir` 不 import `pattern` | `go list -deps ./internal/bir` | ❌ **当前含**（R6）。**S3a 首批必须解开** |
| `capir` 不 import `bir` | `go list -deps ./internal/capir` | ✅ 只有 `trace` |

> **两处必须解开的反向依赖**（都在 S3a 首批）：
> 1. `bir → pattern`（`types.go:27` 的 `[]pattern.PatternRef`；`validate.go:124-125` 的 `DefaultRegistry()`）
> 2. `render/pipeline → pass`（`crud_frontend.go:10` 的 `pass.ResourcePath`）
>
> 外加 3. `pass → bir`（lower 读 BIR，即 D-base 要消除的）。三者一起构成「让新 lower 只读 CapIR」的**最小重构集**，工作量合计 **L**。

#### 7.4.3 批次与配对

| 批次 | 内容 | 涉及 Pattern | 产物 | 验收样例 | 与 S3b / T12a 配对 | 工作量 |
|---|---|---|---|---|---|---|
| **S3a-0（前置，不产出产物）** | 解开 3 处反向依赖；建 `tir/v2` 类型骨架；建立 `--pipeline` 开关（不接新 lower）；把 CapIR 补成完备输入契约（§7.1.2 全表） | 无（纯结构） | 无 | `go build ./...` 绿；`conformance` 42/42；**新增 CapIR golden 快照** | 与 **S2b** 配对（`once` 语义必须先落地，见 §4.2 修改 2） | **L** |
| **S3a-1（首批）** | **crud + lookup + lifecycle** + laravel/vue 基线 | `crud`、`lookup`、`lifecycle`、`crud-behaviors`(soft_delete 部分) | migration / model / form_request / api_resource / controller / routes / policy / current_subject / soft_delete / 前端 9 控件 / 分页 envelope | `examples/crm`、`examples/lookup-demo`、`examples/led-erp`(lifecycle 部分) | 与 **S3b 第一批**（laravel-cap / vue-cap 的 target 词汇表：`language.types`、`storage.column_types`、`paths`）+ **T12a 第一批**（`v2.crm.*`）配对 | **L** |
| **S3a-2** | 关系与生命周期完整化 | `master-detail`、`tree` | FK 双向、`cascade/restrict`、独立 transition 路由、terminal 拒绝 | `examples/quote-to-cash`、`examples/procurement`、`examples/led-erp` | + S3b / T12a | **L** |
| **S3a-3** | 权限与分区 | `rbac`、`ownership`、`field-security`、`org-scope`、`sharing`、`multi-company` | Policy、`CurrentSubject`、分区注入、字段级授权 | `examples/led-erp-full` | + S3b / T12a。**依赖 S1 完成**（README 依赖图） | **L** |
| **S3a-4** | 复合类型与专用行为 | money/quantity/address/decimal + H1（`received_cents` hook，需先裁决 D5） | 卫星列、常量默认值、精确数值、hook | procurement（**不得延期到 S7c**，README 依赖图 S3a←S7c） | + S3b（decimal target 映射，D2）/ T12a | **M** |
| **S3a-5** | 零消费能力的承载决策 | `notification`、`audit-log`、`approval`、`sequence`、`snapshot`、`ledger`、`import-export`、`reporting`、`assignment`、`stakeholder`、`webhook`、`validation`、`attachment`、`permission-propagation` | **每项须显式决策**：接线 / 标 pending / 待人审移除 | — | 与 S4（reporting）、S5（service/export）、S5b（action）配对 | 每项 S–M，合计 **L** |

**README 依赖图的两条约束核对**：
- 「不把 v1 生命周期兼容延期到 S5b」→ ✅ 生命周期在 **S3a-1/2**，不依赖 S5b。
- 「不把采购类型兼容延期到 S7c」→ ✅ 采购的 quantity/decimal 在 **S3a-4**，不依赖 S7c。⚠️ 但需在 S3a-1 就把 `columns.decimal` 与 `constraints.numeric` 的 target 映射做对，否则 S3a-4 会被迫返工。

### 7.5 分析与输出范围

#### 7.5.1 分析轨的授权规则

D-decision §2 已定：「分析轨独立声明消费集合，共用授权分拣规则，不复用 PS 的消费结果作为查询上限。catalog 和查询字段由业务可查询契约与当前主体授权相交。」

**落地位置**：`internal/projection` 内新增分析投影入口（与 L1–L3 平级，**不放在 `pass`**），复用 L2 的 `FieldAuthorizations` 做分拣。**验证任务**：T12b（随 S4/S5b）。

#### 7.5.2 `RunAnalytics` 的完整依赖闭包（`go list -deps ./internal/pass` 实证）

```
internal/pass 依赖（sc-mini 内部包）：
  internal/tir  analyticsexec  internal/diagnostics  internal/bir  internal/analytics
  internal/analyticspublish  internal/analyticssession  internal/capir
  internal/layouttree  internal/naming  internal/registry  internal/presentation
  internal/emit  internal/render  internal/render/pipeline
```

**部署资产（被 `AttachAnalyticsSession` 复制到产物）**（`analytics_session.go:34-52`）：

| 资产 | 源 | 目标 |
|---|---|---|
| BIR | `birPath` | `backend/internal/sessionanalytics/assets/business.ir.yaml` |
| **pattern registry** | `filepath.Join(scMiniRoot, "patterns", "registry")` | `assets/registry/` |
| **analytics SQL target** | `filepath.Join(scMiniRoot, "templates", "sql")` | `assets/sql/` |

**本地 replace（部署阻塞）**：`analytics_session.go:55-68` 用 `filepath.Rel(backendOutDir, scMiniRoot)` 计算 `tir.AnalyticsSession.SCMiniReplace`，**写进生成的 `go.mod`**。这意味着**生成的应用 `go.mod` 含一条指向开发机源码树的相对路径 replace**。D-decision §12 明文：「部署不依赖开发机绝对路径或本地源码 replace。」

**迁移影响**：`scMiniRoot` 是「sc-mini 模块根」，在父项目里**不存在对应物**。要么让 S7 声明等价的「分析运行时资产根」，要么改为发布到内部 module 并去掉 replace。**列入 §7.7 治理项。**

#### 7.5.3 绕过 `emit.Writer` 的输出（治理责任）

`emit.Writer`（`internal/emit/writer.go:45`）提供 `Write`（每次重写，记 `ModeGenerated`）+ `WriteOnce`（仅在不存在时写，记 `ModeWrittenOnce`；已存在则记 `ModePreserved`）+ `Records()`（含 sha256）。**以下输出全部绕过它，直接 `os.WriteFile` / `os.MkdirAll`**（Grep 实证，路径为 SC）：

| 输出 | 符号 | 写入方式 | 治理归属 |
|---|---|---|---|
| i18n 消息目录 | `internal/pass/i18n_emit.go:28,62` | `os.WriteFile` | **S2b**（once writer）+ S6b |
| i18n 缺失键报告 | `internal/pass/i18n_missing_emit.go:32` | `os.WriteFile` | **S6b** |
| i18n 骨架 | `internal/pass/i18n_scaffold.go:64` | `os.WriteFile` | **S6b**（应为 `WriteOnce`） |
| i18n 后端 | `internal/pass/i18n_backend_emit.go:90` | `os.WriteFile` | **S6b** |
| **i18n source-locale lock（输入写入）** | `internal/pass/i18n_source_lock.go:27,42` | `os.WriteFile` | **S6b**。**语义特殊**：这是**读输入目录**（`i18n/.source`），缺失则 seed、存在则比对，不同则 `I18N-007` warn。**它写的是开发者拥有的输入文件，不是产物** —— S2b 的 `once writer` 语义不适用，需要单独一条「输入侧锁文件」策略 |
| analytics publish 资产 | `internal/pass/analytics_publish.go:50` | `os.MkdirAll` | **S7a** |
| **agent skill** | `internal/pass/analytics_skill.go:19,54`（`.agents/skills/<name>/SKILL.md`） | `os.MkdirAll` + `os.WriteFile` | **S7a**。**注意：这是开发者可编辑的资产（agent 会读它），却每次编译无条件重写** —— 应为 `WriteOnce` 或 `WriteGenerated` + 显式覆盖开关 |
| analytics session 资产 + replace | `internal/pass/analytics_session.go:35,106,109,129` | `os.MkdirAll` + `os.Create` + `copyTree` | **S7b** |
| **IR 输出** | 父项目 `compile.go:107-129`（`writeYAML`/`writeJSON`） | `os.WriteFile` | **S2b**。父项目同样绕过 manifest/once 机制 |

**结论**：`emit.Writer` 的 `Record{SHA256, Mode}` 机制在 sc-mini 里**只覆盖 overlays 走的那条路**；上表 9 类输出**全部无 manifest 记录、无 once 保护、无 sha256**。D-output 契约（「不在 manifest 里、也不是 `once` 的文件，发布时会被清掉」）若直接套用，**i18n 目录、skill、session 资产会被误清**。**S2b 必须先扩 manifest 覆盖面，否则 S6b/S7 交付时会被破坏。**

#### 7.5.4 明确划入后续任务的（不在 S3a 范围）

| 输出 | 任务 | 理由 |
|---|---|---|
| i18n 全族（9 个文件） | S6b | 依赖 S3b（target 的 i18n 机制）+ T12a |
| analytics publish / session / skill | S7a / S7b | 依赖 S4（分析 RFC） |
| analytics SQL target 复制与 `go.mod` replace | S7b | 部署形态问题，需先定「分析运行时资产根」 |
| i18n source-locale lock | S6b | 属输入侧策略，须与 S2b 的 once writer 分开设计 |

---

## 8. 发现（任务范围外，仅记录不处理）

| # | 发现 | 证据 | 建议归属 |
|---|---|---|---|
| **F0** | **T0 曾在未完成状态下破坏 `go build ./...`**，使 README §4.7 的硬闸门（`go build -o /tmp/scc-wt ./cmd/scc` → `conformance`）**一度无法按字面执行**。盘点期间已修复（现 exit 0 / 42/42） | 当时的编译错误原文（`closedset.go:65` 类型断言、`:110` 未定义符号）；`git status` 显示两文件为 `??`（未跟踪）。**修复后已复验通过** | **T0 收尾时须确认 `go build ./...` 与 `conformance` 同时为绿再宣告完成**；并行任务与硬闸门之间建议加隔离 |
| **F1** | **S0 报告的「`freeze-fieldlock` 与 `merge` 两个 pattern 的 yaml 缺失」表述需更正**。实测：`merge.go` 是 capabilityMerger 组合代数（无 `Name()`、不注册、不该注册）；`freeze_fieldlock_test.go` 测的是 `applyFreezeConjoin`（approval × field-security 组合），不是独立 Pattern。**不存在「缺失的 Pattern」** | `internal/pattern/merge.go:14` `type capabilityMerger struct`（无 `Name()`）；`registry.go:265 applyFreezeConjoin(&merger.out)`；`freeze_fieldlock_test.go` 无 `Name()` 引用；`patterns/registry/` 无 `freeze-fieldlock.yaml`。`TestDefaultRegistryHasExpectedPatterns` 期望 30 是**测试期望过时** | 修正 S0 报告 §3.1 #2 的表述；`registry_test.go:24` 的 `want` 应改为 28 |
| **F2** | **BSD grep 不支持 `\b` 词边界**，与 README §4.8 已警告的 `\|` 陷阱同源。首轮用 `grep -rnE "\b${f}\b"` 扫描 39 个 CapIR 字段，得到**全 0 的假阴性**并据此险些写出「全部无消费」的结论 | 改用 `(^\|[^A-Za-z0-9_])X([^A-Za-z0-9_]\|$)` 后得到正确结果 | **README §4.8 应补一条**：BSD grep 也不支持 `\b`；本机**无 `rg` 二进制**（`which rg` → not found），跨 agent 协作时不能假设 `rg` 可用 |
| **F3** | **`tir.PageCol.CellExpr` 疑似死字段**：注释写「generated JS expression for composed columns」，但 `grep -rn "CellExpr" internal/` 只命中 `tir/types.go:304` 的声明本身，**未找到生成点，也未找到消费点** | `internal/tir/types.go:304`；`internal/render/pipeline/crud_frontend.go` 全文无 `CellExpr` | 需确认：要么补生成器，要么删字段。**若 D-expr 要求前端可见表达式，这里是父项目本该承载 CEL 降级诊断的位置**。**不擅自删**（S3a 首批核实） |
| **F4** | **「生命周期独立 transition 路由」在 v1 中的实现位置未确证**。`routeVM.HasTransition` 只被 `scc_api.php.jet` 用来决定 `->only([...])` 是否含额外动词；实际的 transition 路由由 `render.ComposeFragments(tmpls, reg, "actions", ep.Actions, ...)`（`crud_backend.go:106`）按 `ep.Actions` 拼，而 `ep.Actions` 来自 `crudActions`（**只有 list/create/get/update/delete**，`crud.go:10`）。**`lifecycle.Transitions` 的 action 名（`submit`/`approve`/`ship`/…）不在 `registry.yaml: actions` 的 5 个键里** | `crud.go:10` `crudActions`；`templates/laravel-cap/overlays/registry.yaml: actions` 只有 5 项；`crud_backend.go:102-104`；`crud_backend.go:229`（方法体由 Actions 决定） | ⚠️ **这是 V6（阻塞）**。可能性：(a) transition 复用 `update` 动词 + 请求体内 `action` 字段；(b) 有我没找到的生成路径。**必须在 S3a 首批确证**，否则「生命周期独立 transition 路由」的 v1 等价无从判定。**本报告不做推断** |
| **F5** | **decimal/money 的 JSON 响应类型未实测**。`toModel` 只对 `enum` 加 `casts`（`crud_backend_vm.go:332-334`），**decimal 无 cast**。Laravel 对 `DECIMAL` 列的 Eloquent 缺省返回**字符串**，但本报告未执行 PHP acceptance，**无法确认 `assertJsonPath` 看到的是 `"12.34"` 还是 `12.34`** | `crud_backend_vm.go:317-335 toModel`（`if f.Type == "enum" { m.Casts[f.Column] = "string" }`）；实跑产物 `202…_03_create_purchase_orders_table.php:18` 有 `decimal('order_total', 19, 2)`，但无对应 `casts` 条目 | **T12a 实测项**。D-decision §12 要求「金额不退化为 float64/REAL」，但「decimal 以字符串返回」与「以数字返回」是**两个不同的契约**，须显式决策。**列入 D8** |
| **F6** | **`docs/patterns/README.md` 的「实现进度」表缺 5 行**：`attachment`、`validation`、`webhook`、`reporting`、`search`（有 Go 实现、有 YAML、已注册，但状态索引未记录） | `docs/patterns/README.md` 表格 23 行 vs `executable:` 28 项 vs `KnownNames()` 28 | 补文档。**由文档 owner 处理，本任务不改**（README §「不要修改 README.md 的状态表」同理适用于 `docs/patterns/README.md`） |
| **F7** | **`docs/patterns/README.md` 的「已知债务（merge 白名单）」段落已过时**。该段称 `sequence`/`tree`/`pagination`/`webhook`/`reporting`/`SoDConstraints` 等单值能力字段经 `capabilityMerger.merge()` 后会丢失。实测 `merge.go` 对这些字段**均有 `m.out.X` 赋值**（`Sequence` 4 处、`Paginated` 3 处、`Reporting` 4 处、`SoDConstraints` 3 处、`WebhookEndpoints` 1 处、`CursorSupport`/`StableSortColumn`/`DefaultPageSize`/`MaxPageSize` 各 4 处），且探针样例实跑证实它们**确实出现在 `capability.ir.yaml` 中** | `grep -cE "m\.out\.\|out\." internal/pattern/merge.go` 逐字段计数；探针产物 `/tmp/scout-out/probe/ir/capability.ir.yaml` 含 `sequence`/`notification`/`audit_log`/`ledger`/`reporting_capabilities`/`stakeholder`/`assignment`/`import_export` | 修正该段。**注意区分**：merge 白名单的债务已修，但**「投影出来无人消费」的债务仍在**（本报告 §1.4）——**两者不可混淆** |
| **F8** | **`docs/patterns/README.md` 把 `document-flow`/`ledger`/`multi-company`/`snapshot` 标为「由 validation-only 转为完整投影」，与代码注释 `registry.go:126-130` 仍称它们为 validation-only 不一致** | `registry.go:126-130`：「Validation-only expanders (sequence / audit-log / snapshot / permission-propagation / ledger / multi-company / import-export / document-flow) ... project no capability in this wave」；但 `merge.go` 对这些字段**都有赋值**，README 也说已转完整投影 | 修正 `registry.go` 的注释。**注意 `sequence`/`audit-log`/`permission-propagation`/`import-export` 确实在列表里且部分无投影**（`permission-propagation` 确认无 CapIR 字段），**注释需要按字段逐个改，不能整体删** |

---

## 9. 验收自证

| 任务文件 §验收 要求 | 本报告的对应 | 判定 |
|---|---|---|
| 报告包含 6 节主体 | §1 Pattern 表 / §2 旧 lowering 功能清单 / §3 TIR 差异表 / §4 新旧并行策略 / §5（分散在 §7.4.3 批次表与 §7.4.2 约束表；**专用行为集中在 §5**）/ §6 风险清单 | ✅ §5 即「专用行为清单」H1–H7 |
| Pattern 表覆盖实际注册集合 | §1.1 用 `KnownNames()` 实测 28，与 YAML 双向差集为空；§1.3 表 28 行 | ✅ |
| 未注册草案单列，不强行与所有 YAML 一一等同 | §1.2 单列 `freeze-fieldlock`/`merge`，并**更正** S0 的表述（它们不是缺失的 Pattern） | ✅ |
| 每个「已被消费」结论附 `rg` 命令和命中行 | §1.3 每行给 `file:line`；§9 列出全部检索命令 | ✅ |
| 基础契约 CapIR 输入契约（字段/默认值/必填唯一/scale/currency/unit/address/关系/on_delete/来源/权限；三类来源；不含物理名） | §7.1.1（三类来源）+ §7.1.2（逐项契约表，14 项）+ §7.1.3（Enrichment 与双向校验） | ✅ |
| 既有行为矩阵（CRM/q2c/procurement/led-erp-full 及其他；触发/路由/请求/envelope/响应键/主体权限/关系/CEL/生命周期/四套 target/T12a ID） | §7.2（6 样例 × 12 列）+ §7.2.1 三类登记 | ✅ |
| 未接线的 CapIR 不是既有行为；已有缺陷/已交付/新增分别登记 | §7.2.1（甲）21 项已交付 / （乙）8 项缺陷 / （丙）13 项新增 | ✅ |
| 专用行为清单（received_cents hook、默认 PS/无 PS、lookup、edit-prefill、alias/label、系统键、复合键 + 来源） | §5 H1–H7，每项有来源符号 | ✅ |
| hook 要么建模要么待人审移除，不静默删除、不硬编码复制 | §5 H1 建议用 `ledger.on_transition` 建模，并**列入 D5 待人审**（明确不擅自处理） | ✅ |
| writable-only 入参不要求出现在读侧预填 | §5 H4 采纳该原则，但**额外发现 v1 连可写字段也无 prefill**，登记为「新增能力/pending」 | ✅ |
| 目标差异表（Go/PHP/JS 表达式、SQLite/MySQL SQL、精确数值/JSON 类型、生命周期接口、分页 envelope；可复用/需重实现/unsupported/负责人；sc-mini 单角色不提供等价证据） | §7.3（12 行 × 5 列，含负责人与 sc-mini 免责声明） | ✅ |
| 依赖与批次（PS/CapIR/L1–L3/TIR/Wire/Render 无环图，`go list -deps` 实证；首批含 CapIR 快照与兼容契约；与 S3b/T12a 配对；不把 v1 生命周期延期到 S5b；不把采购类型延期到 S7c） | §7.4.1（实测依赖表）+ §7.4.2（无环图 + 6 条约束的验证方式与现状）+ §7.4.3（6 批次表，含两条延期约束的核对） | ✅ |
| 分析与输出范围（分析独立消费集合共用授权规则；RunAnalytics 依赖闭包 + 部署资产 + 本地 replace；绕过 emit.Writer 的输出与 source-locale lock） | §7.5.1 / §7.5.2（`go list -deps` 实证 + 3 类资产 + `SCMiniReplace` 阻塞）/ §7.5.3（9 类绕过输出逐条登记 + 治理归属） | ✅ |
| 批准标准：每项行为/输入/目标差异都有承载位置、实现任务、验证任务 | §1.3（新 TIR 承载结构列）、§2（新 TIR 承载位置列）、§7.2（T12a 检查 ID 列）、§7.4.3（批次与配对列） | ✅ |
| 范围删除与语义改变必须单列待人审 | §7.3 末尾「语义变化登记」V1–V7（V5 为唯一无变化项）；§10 待人审清单 | ✅ |
| 只调研不改代码 | `git status --short` 与开工时一致（唯一新增是我要写的本报告）；临时测试文件 `internal/pattern/zz_scout_dump_test.go` 已删除并验证 | ✅ |

---

## 10. 未完成项 / 需人审决策清单

### 10.1 需人审决策（阻塞级优先）

| # | 决策 | 建议 | 影响面 | 阻塞什么 |
|---|---|---|---|---|
| **D1** | **新 lower 的表达式/校验承载：保留 CEL 字符串，还是换成 `tir.Guard` 结构化闭集谓词？** | **分层**：单运行时求值的（BIR 级 invariant、后端 422）保留 CEL；需同时投影到前端 disabled 的换成 `tir.Guard`。但需先裁定「`validation`/`field-security.when` 这类要前端可见的，走哪条** | `tir.EndpointValidation`/`FieldConstraints`/`Constraint` 三类型是否保留；`crud_backend_vm.go:180-190 phpParamMap` 的去留；`FormRequest` 生成逻辑；D-expr 的 `EXPR-PROJ-001`/`CAP-PROJ-001` 降级诊断的触发点 | **S3a-1**（form_request + 前端投影） |
| **D2** | **decimal/money 的 target 存储与 JSON 类型契约** | 存储：MySQL `DECIMAL(19, scale)`（**保持 v1**，D-decision §12 已定）。**JSON 类型须二选一**：① 字符串（PHP 缺省、Laravel `decimal:2` cast 可转数值）② 数值（须显式 cast）。sc-mini 的 `float64`/`REAL` **一律不采纳** | `toModel` 的 `casts` 生成规则；`apiResource` 的序列化；前端 `fields/decimal`、`fields/money` 的 payload 处理；T12a 断言写法 | **S3a-4**，且影响 S3a-1 的 `columns.decimal` slot 落地 |
| **D3** | **15 个「零消费」能力的处置** | 分三档：① **接线**（`field-security` 授权语义、`lifecycle` terminal/field_rules —— v1 等价要求）；② **标 pending 并给出任务归属**（`notification`/`audit-log`/`sequence`/`snapshot`/`ledger`/`webhook`/`attachment`/`stakeholder`/`assignment`/`permission-propagation`）；③ **待人审移除**（`Validatable` 无任何消费点，且无模板读取 `Validatable`）。⚠️ **本报告不擅自移除任何一项** | 决定 S3a-5 的实际工作量（当前估 L）；决定 T12b 的「新增能力」清单起点 | **S3a-5**；也决定「未迁移能力显式 pending」的登记口径 |
| **D4** | **provenance（来源定位）在 v2 TIR 中的存废** | ⚠️ sc-mini TIR **完全不带 `Source`**，但父项目 `PROC-TRACE-001` / `TestTraceabilityMandatory` 是 conformance 门禁。建议：**CapIR 层保留完整 provenance，v2 TIR 层新增可选的 `trace` 旁挂文件**（不污染 TIR 本体，与 sc-mini 的「TIR 只记结构事实」原则兼容） | `tir.*.Source` 全部字段的取舍；conformance 的 `PROC-TRACE-001` 是否仍可执行；`traceability.yaml` 样例 | **S3a-0**（类型骨架必须先定） |
| **D5** | **H1 的 `received_cents` hook：建模还是移除？** | **建议建模**：用 `ledger` 的 `on_transition`（`capir.LedgerTransitionCap{Kind,Name,Events}`）+ `SalesOrder.received_cents` 作为累计字段。**但必须由用户确认业务语义**（是否「收款额累加进订单已收额」？是否要处理退款/负数？多币种怎么办？） | 若建模：需新增 `tir.Transition.SideEffects[]` 与 Laravel 模板片段（`laravel-cap` 的 `methods/*.php.jet` 都要改）。若移除：CRUD 行为变化，**必须显式批准** | **S3a-4**；且是 T12a「生命周期与失败行为」项的必查点 |
| **D6** | **SRA Policy 的边界：编译产物还是运行时装配？** | 建议：**Policy 保持编译产物**（v1 已是，`policy.php.jet`），SRA 提供 `AuthzCompiler` 供 Policy 内部调用；`packages/sra-laravel/README.md` 的「`scc` 不生成 Policy」应更新为过时描述 | `crud_backend.go:229-238` 的保留与否；`packages/sra-laravel` 的安装与装配文档；S1 的「真实 HTTP 跨角色验证」的落点 | **S3a-3** |
| **D7** | **PHP acceptance / Vue build 的执行入口由谁建？**（R5：仓库**无 CI 目录**，`examples.sh` 只有一行，acceptance 无任何自动执行入口） | 建议：**在 S3a-1 同期建立**最小可执行入口（本地脚本即可，不强制 CI）：`compile → composer install → php artisan migrate → php artisan test` + `npm ci && npm run typecheck && npm run build`。**先落本地脚本，CI 化另议** | README「切换规则」要求 T12a 四套 target 的 acceptance **skipped 必须为零**；无入口则 S3d 闸门不可判定 | **S3a-1（阻塞）** |
| **D8** | **V1–V7 七项语义变化的逐条批准** | 见 §7.3 末尾表格。**每条都写明「v1 现状 → v2 目标 → 影响的既有断言」**，请逐条裁决 | CRM acceptance 的 4 处断言（`data.0.id`、`customer`、`level`、`NoContent`）必然需要改写 | **S3a-1** |
| **D9** | ~~F4：v1 是否真有「生命周期独立 transition 路由」？~~ **✅ 已查实：有（人审复核推翻本报告原推断，详见 §10.4）** | **v1 确实生成独立 transition 路由**：`templates/laravel/overlays/scc_api.php.jet:21-23` 在 `HasTransition` 为真时额外发一条 `Route::post('{path}/{param}/transitions/{action}')`。实测 `examples/quote-to-cash` → `POST quotes/{quote}/transitions/{action}`，`conformance/level-2/procurement` → `POST purchase_orders/{purchase_order}/transitions/{action}`。原推断错在只看了 `crudActions` 与 registry 的 `actions` 闭集（那是 **CRUD 动词**，transition 是**独立第三条路由**，不经该闭集） | **无需修正 §12**，「v1 等价包括生命周期独立 transition 路由」成立 → **S3a-2 必须复现它**（不是新增）。V6 由「未确证」转为「已确证，行为不变」 | ~~S3a-2（阻塞）~~ → **解除阻塞**，转为 S3a-2 的实现约束 |
| **D10** | **S3a 是否必须等 S2b？**（README 依赖图里两者并列，但 `publishStagingDir` 的清理语义依赖 S2b） | ✅ **事实前提已由 S2b 满足**（2026-10-03 lead 复核）：`internal/compile/manifest.go:18` 定义 `.scc-manifest.json`，`compile.go:159/164` 已接入 `preserveOnceFiles` + `buildOutputManifest`，`publishStagingDir` 的原子语义未变。**S3a-0 的准入条件「S2b 的 manifest + once 语义已落地」自动成立** | v1/v2 并存的正确性 | ~~S3a-0~~ **解除**：S2b 已交付，S3a-0 无需额外等待 |

> **D10 补充说明**：本项原为「建议加一条准入条件」。S2b 已于同日交付（commit `5e30659`），该条件现已由事实满足，无需再作为阻塞项。**但 S3a 仍须等 S0-adr 获批**（依赖图未变）。另需注意：v1/v2 并存时 v2 产物目录与 v1 同名（均为 `backend/` + `frontend/`），S3a 需保证 v2 写自己的输出目录，不与 v1 互相 `publishStagingDir`——这是 S3a-0 `--pipeline` 开关的实现约束，不是 S2b 的范围。

### 10.4 人审复核更正（2026-10-03，lead agent 实测）

本报告 §10.1 的 D9 与 §7.3 的 V6 原为「未确证」，复核后**结论被推翻**。记录于此以免后续任务沿用错误前提。

#### D9：v1 **确有**独立 transition 路由 — 原推断错误

**原推断**：`crudActions`（`internal/pattern/crud.go:9`）只有 5 个 CRUD 动词，`laravel-cap/overlays/registry.yaml` 的 `actions` 也只有 5 键，而 lifecycle 的 `submit`/`approve`/`ship` 不在其中，故推断「无独立 transition 路由」。

**错在哪**：`actions` 闭集是 **CRUD 动词表**（决定 controller 方法与 `Route::apiResource(...)->only([...])`），而 transition 走的是**模板里额外的第三条路由**，不经过该闭集。原证据只能证明「CRUD 动词表里没有 submit」，不能证明「没有 transition 路由」——**这是从缺失证据推断不存在**。

**实测证据**（`templates/laravel/overlays/scc_api.php.jet:20-24`）：

```
{{- if .HasTransition }}
Route::post('{{ .Path }}/{{ .Parameter }}/transitions/{action}',
    [{{ .Controller }}::class, 'transition']);
{{- end }}
```

端到端复现：

| 样例 | 产物中的 transition 路由 |
|---|---|
| `examples/quote-to-cash` | `Route::post('quotes/{quote}/transitions/{action}', …)` |
| `conformance/level-2/procurement` | `Route::post('purchase_orders/{purchase_order}/transitions/{action}', …)` |
| `examples/crm` | 无（该样例未用 lifecycle，`HasTransition=false`，符合预期） |

**对决策的影响**：
- `00-decisions.md` §12「v1 等价包括生命周期独立 transition 路由」**成立**，无需修正为「v2 新增」。
- S3a-2 的约束由「复现或新建」改为「**必须复现既有形态**」，且落点明确为 `scc_api.php.jet` 的 `HasTransition` 分支。
- **D9 阻塞解除。**

#### V7：`currency` / `unit` 卫星键**确实在响应里** — 原描述属实

复核确认 S3-0 的描述正确，未推翻。`conformance/level-2/procurement` 实测产物中，`toArray` 含 6 个卫星键：

```
ProductResource:          'list_price_currency', 'stock_level_unit'
PurchaseOrderLineResource:'qty_unit', 'unit_price_currency'
PurchaseOrderResource:    'order_total_currency'
SupplierResource:         'credit_limit_currency'
```

即 money/quantity 的卫星常量列**当前就在 API 响应中**。D8 仍需裁决「这是不是期望行为」——若期望维持，V7 无需改动；若期望剔除，则属**响应键集收窄**，须单列。

> 复核过程中的一次自身失误：首轮用 `grep -c "currency\|'unit'"` 统计得 0 处，差点误判为「不在响应里」。实际键名带后缀（`list_price_currency`），模式漏配。改用 `grep -oE "'[a-z_]+_(currency|unit)'"` 后得 6 处。**若当时未复核，就会把 V7 判反。**

#### 未受影响的项

D1–D8 与 §10.2 的 X1/X2 维持原状。**D7** 另经独立复核成立：仓库确无 `.github/` 目录，`examples.sh` 为单行无换行，而 `conformance/level-2/COVERAGE.md:33` 确实声称「CI executes it against MySQL 8」。

**D10 已解除**：其事实前提（S2b 的 manifest + once 语义）由同日交付的 S2b 满足——`internal/compile/manifest.go:18` 的 `.scc-manifest.json`、`compile.go:159/164` 的 `preserveOnceFiles` + `buildOutputManifest` 接入点均在位，`publishStagingDir` 原子语义未变。**剩余阻塞仅 D7 一项。**

#### 复核后需你裁决的清单（已收敛）

| 类别 | 项 | 说明 |
|---|---|---|
| **事实已定，无需裁决** | D9、V6 | v1 有独立 transition 路由，§12 成立 |
| **事实已定，条件已满足** | D10 | S2b 已交付，S3a-0 无需额外等待 |
| **仍需你裁决（技术选型）** | **D1、D2、D4** | 表达式承载、decimal JSON 类型、provenance 存废——三者共同决定 S3a-0 的 TIR 类型骨架 |
| **仍需你裁决（业务语义）** | **D5、V4、V7** | `received_cents` 累加语义、字段授权反转、卫星键是否该在响应里——**这三项编译器无法替你决定** |
| **仍需你裁决（范围）** | **D3、D6、D8** | 15 个零消费能力的三档处置、Policy 边界、V1–V7 逐条批准 |
| **仍需你裁决（缺入口）** | **D7** | acceptance 执行入口由谁建；这是唯一剩余阻塞项 |

### 10.2 范围删除（需显式批准）

| # | 拟删除 | 现状 | 若不删的后果 |
|---|---|---|---|
| **X1** | `capir.EntityCapabilities.Validatable` | 投影完整（`validation.go:165`），**lower/render/templates 零消费** | 死字段；违反「新增的闭集取值必须改变产物」纪律（README §4.5） |
| **X2** | `tir.PageCol.CellExpr` | 声明在 `tir/types.go:304`，**生成点与消费点均未找到**（F3） | 死字段；若它本应是「CEL 前端投影的降级落点」，删掉会丢掉 D-expr 的一个应有位置 |

> ⚠️ 这两项**本报告一律不删**。若人审同意删除，须作为**独立任务**执行并同步 golden（README §4.6：golden 不直接全量刷新）。

### 10.3 未完成项（本轮确实没做完的）

| # | 未完成 | 原因 | 建议 |
|---|---|---|---|
| **U1** | 「四套 target 覆盖」的准确定义 | R3：`vue` 与 `vue-tdesign` 是同一份 `templates/vue`（`target.yaml: name: vue-tdesign`），实际是「2 个 backend × 2 个 frontend 目录 = 3 个不同实现（laravel / laravel-cap / vue）」。本报告按「4 个目录」登记，但 T12a 的检查粒度需裁定 | 随 D8 一并裁定 |
| **U2** | `tir.PageCol.Format/Parts/Emphasis` 的生成点 | 与 F3 同源，未逐条追 | S3a-1 核实 |
| **U3** | `examples/quote-to-cash/ir/*.yaml` 五个 golden 与 `conformance/level-2/*/expected/` 的对应关系 | 本次只确认了 42/42 全绿，未逐文件 diff golden | S3a-0 建「新旧产物逐字节 diff」工具时一并做 |
| **U4** | `documents` 目录（`internal/presentation/docs/`）的 PS 完整语义 | 本次只读了 `spec.go` 的 `Project` 与 `Spec` 结构，未通读 PS 规范 | S6a |
| **U5** | sc-mini 的 `context_metrics.go` 聚合 SQL 生成细节 | 只读了 `filter_sql.go` 的 `FilterSQL`/`FilterSQLInline` | S4 / S7a |

---

## 11. 执行自评

### 11.1 实际执行的验证命令清单

| # | 命令 | 结论 |
|---|---|---|
| 1 | `go test ./internal/pattern -run TestDefaultRegistryHasExpectedPatterns` | ❌ `KnownNames() count = 28, want 30`（**确认 S0 基线 #2 未变**） |
| 2 | `go doc ./internal/pattern` | 列出 28 个 Pattern 类型 + `HasRenderTouches`/`RenderTouches` 契约 |
| 3 | `for f in internal/pattern/*.go; do grep -A3 ') Name() string' ...` | 提取 26 个 `Name()` 返回值（`crud_behaviors`/`master_detail`/`multi_company`/`crud-behaviors`/`master-detail`/`multi-company` 三处为单行体，`grep -A3` 漏掉；第 27/28 个 `reporting`/`search` 也是单行体，单独用 `grep -A3` 补齐 → 共 28） |
| 4 | 临时测试 `internal/pattern/zz_scout_dump_test.go`（打印 `KnownNames()`）→ `go test -run TestScoutDumpNames -v` → **删除** | 28 个名字，与 `patterns/registry/*.yaml`（28 个）做 `comm -23`/`comm -13` 双向差集 → **均为空**。`git status --short internal/pattern/` 验证临时文件已清理 |
| 5 | `grep -oE 'yaml:"[a-z_0-9]+' internal/capir/types.go \| sort -u` | 提取 **221** 个 CapIR yaml 字段名 |
| 6 | `for f in <39 个 CapIR 顶层字段>; do grep -rnE "(^\|[^A-Za-z0-9_])$f([^A-Za-z0-9_]\|$)" internal/pass internal/render templates \| grep -v _test.go; done` | 逐字段消费证据。**首轮用 `\b` 得到全 0 假阴性**（F2），改用字符类边界后得到正确结果：`MultiCompany`(3)、`DeleteSemantics`(2)、`SentinelField`(2)、`SortField`(2) 有命中；`Notification`/`AuditLog`/`Approval`/`Sequence`/`Paginated`/`Reporting`/`SoDConstraints`/`Stakeholder`/`Assignment`/`Ledger`/`Snapshot`/`Validatable`/`WebhookEndpoints`/`OptimisticLock`/`SystemFields`/`CatalogRole`/`DisplayField`/`AllowInactive`/`FieldGrants`/`HasTree`/`RootMode`/`QueryIntents` 等 **0 命中** |
| 7 | `grep -rnE "capir\.[A-Za-z]+" internal/pass/*.go \| grep -v _test.go` | 列出 lower 对 CapIR 的**全部**类型引用（只有 `Document`/`EntityCapabilities`/`FieldGrant`/`Lifecycle`/`PermissionPolicy`/`ExpressionRule`/`DocumentFlowCapabilities`/`AppMeta`） |
| 8 | `grep -rn "Guards" internal/pass internal/render`、`grep -rn "FieldGrants" ...`、`grep -rn "EmitSchema" ...` | `Guards` **0 命中**；`FieldGrants` 仅 `lower.go:78`；`EmitSchema` 仅 `lower.go:79` |
| 9 | `grep -rn "projection\." internal/pass internal/render` | **0 命中** → **DP 当前不被 lower 消费**（产物落盘但无下游） |
| 10 | `go list -deps ./internal/<pkg>` × 13 | 产出 §7.4.1 的实测依赖表；发现 `bir -> pattern` 与 `render/pipeline -> pass` 两处反向依赖 |
| 11 | `grep -rn "SoftwareCompiler/internal" internal/bir/*.go`、`grep -rn "SoftwareCompiler/internal/bir" internal/capir internal/pattern internal/tir` | 定位 `bir/types.go:27`、`bir/validate.go:124-125` import pattern；确认 capir/pattern/tir **不** import bir（无环） |
| 12 | `go build -o /tmp/scc-scout ./cmd/scc` | ❌ **盘点初期失败**：`internal/conformance/closedset.go:65,110`（T0 在途代码）。**触发停止条件，未绕过**，改用 S0 基线 `/tmp/scc-wt`。**报告写完前复验：T0 已修复 → exit 0**（F0） |
| 13 | `/tmp/scc-wt conformance`（盘点全程）→ 报告写完前 `/tmp/scc-scout conformance`（现编） | ✅ 两者均 **42/42 ✓，0 ✗**，`checks: 42`，与 S0 基线一致。逐条列出 42 个检查 ID |
| 14 | `for ex in <6 样例>; do for be in laravel laravel-cap; do /tmp/scc-wt compile examples/$ex -o /tmp/scout-out/... --backend $be --frontend $fe; done; done` | **12 次实跑**：11 成功（crm 107/114、quote-to-cash 153/161、procurement 124/131、led-erp-full 207/219、lookup-demo 106/113、led-erp-cap 202 文件），**1 失败**：`led-erp` + `laravel` → `soft_delete_migration.php.jet could not be found`（R2/F4 发现） |
| 15 | 构造探针样例 `/tmp/scout-probe/business.ir.yaml`（27 个 Pattern 里挑 22 个挂到 4 个实体），迭代 `scc validate` **11 次** | 逐个撞出参数契约错误并修正。**发现 3 个真实缺陷**：① `crud-behaviors.system_fields` YAML(array) vs Go(struct) 不一致（`PAT-002`）② `reporting` 的 `host` 是 YAML 声明的**必填**参数，但 `Expand` 用 `cfg.Host` 填 `Entity`，缺 `host` 即 `PAT-INV-001`（`merge.go:52`）③ `rbac` 的 `actions` 需 map 而非数组。另实测 `snapshot` 强制要求宿主有 lifecycle、`ledger` 强制 4 个 canonical 桶、`permission-propagation` 强制 DAG |
| 16 | `/tmp/scc-wt compile /tmp/scout-probe -o /tmp/scout-out/probe --backend laravel-cap --frontend vue-cap` | ✅ 成功（4 实体 / 4 表 / 12 页）。产物在 `/tmp/scout-out/probe/ir/` |
| 17 | 探针产物键集差集（自写 `/tmp/scout-dump2/main.go`，Go + `gopkg.in/yaml.v3` 递归收集三层 IR 的全部映射键） | 产出 §1.4 的**未消费 CapIR 键清单**（37 个），排除 60 个结构性 TIR 键 |
| 18 | `grep -rn "system_fields" patterns/registry/crud-behaviors.yaml internal/pattern/crud_behaviors.go internal/pattern/*_test.go` | 确认 YAML `type: array`（`crud-behaviors.yaml:49-56`，enum 含 `deleted_at`）vs Go `struct`（`crud_behaviors.go:45-50`，4 键）vs 测试只测 map（`crud_behaviors_test.go:26,282,383`）→ **三方不一致**（H6） |
| 19 | `grep -n "Entity:" internal/pattern/<15 个 Pattern>.go` | 对比各 Pattern 的 `Entity` 赋值：`reporting` 是**唯一**用 `cfg.Host`（参数）而非 `ctx.Entity.Name` 的 → 解释 F15 的根因 |
| 20 | `grep -cE "m\.out\.$f\|out\.$f" internal/pattern/merge.go` × 19 字段 | 全部 ≥1 命中 → **README 的「merge 白名单债务」已过时**（F7） |
| 21 | `grep -rn "PAT-RPT-003" patterns/ docs/ internal/` | ✅ 确认存在于 `patterns/registry/reporting.yaml:214`（交叉校验任务书给的历史事实，无误） |
| 22 | `head -20 patterns/registry/reporting.yaml` | ✅ 确认 `status: proposal-draft`、`normative_status: level-2-proposed` |
| 23 | `find . -maxdepth 2 -name '*.yml' -o -name '*.yaml' -o -name 'Makefile' -o -name '*.sh'`；`ls .github/workflows` | **无 `.github/` 目录**；`examples.sh` 只有一行 → R5/F5（acceptance 无执行入口） |
| 24 | `cat templates/{laravel,laravel-cap,vue,vue-cap}/target.yaml` + `overlays/registry.yaml` | 4 个 target 声明；`laravel` 缺 `policy`/`soft_deletes_migration`；`laravel-cap` 的 `policy` 声明了但**不覆盖** `soft_deletes_migration`（靠 `defaultBackendCRUDPaths()` 兜底）→ R2/R3 根因 |
| 25 | `grep -n "SoftDeletesMigration" internal/` | 确认 4 处：`crud_backend.go:29,32,43,242`；`ops.go:68-95 backendPathsFromStep` **无对应覆盖分支** → R2 根因确认 |
| 26 | 实跑产物抽查：`/tmp/scout-out/crm-laravel-cap-vue-cap/backend/routes/scc_api.php`、`frontend/src/api/customers.ts`、`/tmp/scout-out/procurement-laravel-cap-vue-cap/backend/database/migrations/*`、`/tmp/scout-out/crm-laravel-cap-vue-cap/ir/data.projection.yaml` | 确认 `apiResource()->only([5])`、前端 API 客户端 5 个函数、`decimal('order_total', 19, 2)`、DP 产物含 `views[].{fields,granted}` |
| 27 | `cat internal/conformance/README.md conformance/README.md conformance/level-2/COVERAGE.md` | 发现 COVERAGE.md 声称「CI executes it against MySQL 8 and also runs Composer audit...」但仓库无 CI → R5 |
| 28 | `go list -deps`（SC）`./internal/pass` | 产出 §7.5.2 的 14 个 sc-mini 内部依赖 |
| 29 | Grep 工具（ripgrep）搜索 `os\.(WriteFile\|Create\|MkdirAll)\(` 于 `SC/internal` | 定位 9 类绕过 `emit.Writer` 的输出点 + `emit/writer.go` 自身的 4 处 |
| 30 | `sed -n '1,60p' SC/internal/pass/analytics_session.go` + `grep -rn SCMiniReplace SC/internal` | 确认部署资产 3 类 + `SCMiniReplace` 用 `filepath.Rel(backendOutDir, scMiniRoot)` 算相对路径写进 `go.mod` → D-decision §12 的部署阻塞 |
| 31 | `grep -n "decimal" SC/templates/gin/target.yaml` | 确认 `language.types.decimal: float64`（:35）、`storage.column_types.decimal: REAL`（:54）→ 与 D-decision §12 冲突（R8/D2） |
| 32 | `grep -rn "CellExpr" internal/` | 仅 `tir/types.go:304` 一处 → F3（疑似死字段） |
| 33 | `ls -a .github/workflows`（失败）+ `cat examples.sh` | 确认无 CI；`examples.sh` 是单行 `scc compile examples/crm -o output` |
| 34 | `git status --short`（末次核对） | 变更集与开工时一致，**唯一新增为本报告文件**；探针样例与临时 Go 程序全在 `/tmp`，未污染仓库 |
| 35 | `python3` 脚本解析全部样例的 `patterns:` 段 | 得出样例实际使用的 Pattern 集合（`crud`/`master-detail`/`lifecycle`/`lookup`/`multi-company`/`ownership`/`rbac`/`approval`/`crud-behaviors`/`document-flow`/`field-security`/`tree`/`audit-log`），并得出**15 个已注册 Pattern 在全部样例中零使用** |

### 11.2 未执行的命令（及原因）

| 命令 | 未执行原因 |
|---|---|
| `go build -o /tmp/scc-scout ./cmd/scc` | ❌ 被在途的 T0 代码阻塞（F0）。用 `/tmp/scc-wt` 替代 |
| `php artisan test` / `composer install` / `npm run build` | 属破坏性/重量级操作（会写 `vendor/`、`node_modules/`），且任务禁止写仓库；**这正是 R5 的缺口本身**，需 D7 裁定后由实施任务建立入口 |
| `go test ./...` 完整运行 | S0 报告已记录基线（18 包、2 FAIL、5 处失败），本任务只跑了 `internal/pattern` 的单个测试确认基线未变。**未跑全量是为了不产生非必要差异**；硬闸门是 conformance（已跑，42/42） |
| 在 SC / PARENT 下的任何写操作 | 纪律禁止。全部 SC 访问为只读（`go list -deps`、读文件、Grep） |

### 11.3 纪律自证

- **只写 WT 的一个文件**：`docs/planning/integrate-sc-mini/reports/S3-0-estimate.md`（本文件）。
- **SC 零写、PARENT 零写**（含 stash/commit/checkout/格式化）。
- **未修改任何 Go 文件、模板、YAML、golden**。临时探针（`/tmp/scout-probe/`）、临时 Go 程序（`/tmp/scout-dump{,2}/`）、临时测试文件（`internal/pattern/zz_scout_dump_test.go`，已删）全部在仓库外或已清理。
- **未修改 `docs/planning/integrate-sc-mini/README.md` 的状态表**（按任务要求）。
- **触发停止条件一次**（`go build` 因 T0 在途代码失败），**未绕过**：改用 S0 基线二进制完成盘点，并把问题写进 §0.1 与 §8 F0；**报告写完前复验已通过（exit 0 / 42/42）**。
- **同一失败尝试两次无新进展**：探针的 `tree` 参数失败 2 次（`root_mode` → `on_delete_children` → `parent_field` 必须自引用），**每次都有新进展**（逐步暴露了 tree 的 3 个必填参数），第 3 次失败后按纪律**停止**并改用 `led-erp`（已含 `tree`）作为 tree 的证据来源。
- **纠正了一处假阴性**：`\b` 词边界导致的全 0 结果（F2），已重做并把这条陷阱写进 F2 建议 README §4.8 补充。

---

## 12. 结论与下一步

**盘点结论**：

1. **Pattern 面**：28 个注册 Pattern 中，**已落地 3 个、部分 21 个、只校验 2 个**。CapIR 投影的 37 个顶层键在旧 lower/render 中**完全无消费**。旧 lower 对 `crud` 的依赖是「读 BIR 而非 CapIR」，`lookup`/`crud-behaviors` 存在**双轨**（CapIR 投影 + BIR 重解析）。
2. **TIR 面**：父项目 `tir` 的 `Endpoint` 承载了 sc-mini 拆成 `Endpoint`+`Route`+`Action` 三份的内容；`Resource` 承载了 sc-mini `Entity`+`Field`+`ReadShape(L4)` 的内容。差异**不是字段改名，而是结构重组 + 约 40 类新类型**。
3. **阻塞项 3 个**：D9（v1 生命周期 transition 路由未确证）、D7（acceptance 无执行入口）、D10（是否等 S2b）。**D1/D2 是契约裁决项**，会改变 S3a-1 的实现形态。
4. **S3a 工作量**：**6 个批次，S3a-0 与 S3a-1/2/3 各为 L**，S3a-4 为 M，S3a-5 视 D3 裁决为 S–L。**总工作量显著超过「中等」**，建议 S3a 至少 5 个批次、每批独立验收。

**下一步（本报告产出后停下等人审）**：

1. 审阅本报告，**优先裁决 D9 / D7 / D10**（三个阻塞项）与 **D1 / D2**（两个契约项）。
2. 批准后：编写 **S0-adr**（把 D1–D10 的裁决整理成父项目正式 ADR）。
3. **S3a 另须 S1 与 S2a 完成**（README 依赖图）；**建议追加 S2b**（见 D10）。
4. S0-adr 获批后才能派发 S1 / S2a；S3a-0 可在 ADR 获批后立即开始。
