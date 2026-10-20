# 能力审计批次 3b closeout · active 零抛出 PAT 码逐条对账

- **日期**：2026-10-19
- **范围**：`CAP-INFRA-DIAG-CONF-review.md` CONF-INFRA-2 的 18 个码；逐码单线程处理
- **判据**：`code-mapping.md` §5 第 3 条（`active` ⇔ 有抛出点；无抛出点 ⇒ `reserved`）
- **改动面**：`internal/diagnostic/codes.go`、`internal/pattern/{notification,masterdetail,search}.go`、对应 registry YAML 注释、`spec/03` §5 注记、两份 pattern 文档、两个测试文件
- **未做**：不新增诊断号、不 regen golden、不跑全量 `targets.x6`、不 commit

## 1. 结论

- 18 个码中 **2 个补齐结构化抛出点**（`PAT-005`、`PAT-DG-001`），**16 个改 `StatusReserved`**。
- 对账中新发现 **1 个同型码**：`PAT-SRCH-WARN-001` 在 `search.go` 里只有 `_ = fmt.Errorf(...)`，**字面量存在但诊断被丢弃**，审计的字面量代理把它误计为“有站点”。本批一并改 `reserved` 并删除死构造，合计 **17 个码落 `reserved`**。
- `scc codes` 由 **180 active / 13 reserved** 变为 **163 active / 30 reserved**。
- 16 个 `reserved` 的共性根因只有三类：**运行期/目标侧条件无法在 Expand 判定**、**Pattern Expand 没有 warning 通道**、**registry 拼写与 Go 拼写待 RFC-0031 收敛**。这三类都不是“补一行抛出”能解决的，故按规则保留号位与含义。

## 2. 逐码表

| # | 码 | registry 条件 | 作者路径 | 结论 | 依据 |
|---|---|---|---|---|---|
| 1 | `PAT-VAL-002` | cross_field_dependency 规则成环 | 无：实现只解一个 `cross_field_dependency` 对象（`fields` + `condition_expr`），没有规则图 | **reserved** | `internal/pattern/validation.go:38-41`；`patterns/registry/validation.yaml` 注记 |
| 2 | `PAT-VAL-003` | format_pattern 正则编译失败 | 有参数，但编译引擎属 target（registry 明写 PCRE 或 RE2）；Expand 无 target 上下文，Go 侧检查会误杀 PCRE-only 模式 | **reserved** | `validation.go:33-36,110-116`；`patterns/registry/validation.yaml:171` |
| 3 | `PAT-VAL-004` | 同一实体两条规则同名 | 无：实现参数面没有规则名；`code-mapping.md` §4.4 把同名约束分给未登记的 `PAT-VAL-006` | **reserved** | `code-mapping.md` §4.4（CST-002）；`validation.go:48-56` |
| 4 | `PAT-VAL-WARN-001` | range 边界窄于字段类型范围 | 有（params + host 字段类型） | **reserved**：无 warning 通道 | 同上；`patternDiagnostic` 只造 error |
| 5 | `PAT-VAL-WARN-002` | unique 落在 admin-only 字段 | 有（需读 field-security） | **reserved**：无 warning 通道 | 同上 |
| 6 | `PAT-ATTC-001` | 宿主字段缺失 | 有，但同一条件当前以 `PAT-ATT-001` 发出 | **reserved**：registry 拼写别名，待 RFC-0031 收敛 | `internal/pattern/attachment.go:57-61` |
| 7 | `PAT-ATTC-002` | 上传 MIME 不在白名单 | 无：运行期上传检查 | **reserved** | `patterns/registry/attachment.yaml` |
| 8 | `PAT-ATTC-003` | 上传文件超过 max size | 无：运行期上传检查；编译期 1KB 下限是 `PAT-ATT-003`（码表 Meaning 已按 registry 更正） | **reserved** | `attachment.go:73-81` |
| 9 | `PAT-ATTC-004` | storage provider 无 target adapter | 无：target 能力，Expand 无 target 上下文 | **reserved** | `patterns/registry/attachment.yaml` |
| 10 | `PAT-ATTC-WARN-001` | same_access 无父实体关系 | 有（params + host relations） | **reserved**：无 warning 通道 | `attachment.go:19-26` |
| 11 | `PAT-WB-004` | base_interval 1–4 | 有（params） | **reserved**：无 warning 通道 | `internal/pattern/webhook.go:19-25` |
| 12 | `PAT-WB-005` | 生产模式使用 http:// | 无：endpoint URL 是运行期投递配置，不是声明参数 | **reserved** | `webhook.go:33-41` |
| 13 | `PAT-005` | rules 中重复 `(event, when, recipients)` | 有 | **active，补抛出点** | `notification.go:138-149`；测试 `TestNotificationRejectsDuplicateRuleTuple` |
| 14 | `PAT-020` | soft_delete 但缺 deleted_at | 有（params），但条件是合法声明 + auto-inject | **reserved**：无 warning 通道 | `patterns/registry/crud-behaviors.yaml` |
| 15 | `PAT-DEPTH-001` | 运行期树深超限 | 无：运行期数据检查；max_depth 只作为 target intent 投影 | **reserved** | `internal/pattern/tree.go:145-155` |
| 16 | `PAT-DG-001` | delete_guard 但宿主无 lifecycle | 有 | **active，补抛出点**（替换原来的裸 `PAT-003` 文本通道） | `masterdetail.go:49-51`；测试 `TestMasterDetailDeleteGuardRequiresLifecycle` |
| 17 | `PAT-RPT-WARN-001` | reporting 宿主无 crud | 有（ctx.Patterns） | **reserved**：无 warning 通道；`Requires()` 有意为空 | `internal/pattern/reporting.go:23-26` |
| 18 | `PAT-SRCH-WARN-002` | fields 为空且宿主无 list_columns | 有 | **reserved**：无 warning 通道 | `internal/pattern/search.go:99-104` |
| 19 | `PAT-SRCH-WARN-001` | saved_views + cursor | 有 | **reserved**：原实现 `_ = fmt.Errorf(...)` 丢弃诊断，不是 raiser；死构造已删除 | `search.go:130-135` |

## 3. 关键取证

### 3.1 `PAT-005`（补抛出）

`notification.go` 在逐条规则校验之后、投影之前，用声明原文做键：

```go
key := rule.Event + "\x00" + rule.When + "\x00" + strings.Join(rule.Recipients, "\x00")
```

- 收件人顺序参与元组：`[owner, creator]` 与 `[creator, owner]` 是两条不同声明，避免编译器替作者重排后误拒。
- 返回 `patternDiagnostic(..., "PAT-005", ...)`，走 `diagnostic.Error` 结构化通道，不再依赖 `passDiagnosticCode` 的文本正则。

### 3.2 `PAT-DG-001`（补抛出）

`masterdetail.go` 原来返回：

```go
fmt.Errorf("entity %s: delete_guard requires lifecycle pattern on host (PAT-003)")
```

`PAT-003` 的 registry 条件是「host child/relation requirements」，与 delete_guard 无关；该错误实际经 `compile.passDiagnostic` 的文本通道发布成 `PAT-003`。现改为 `patternDiagnostic("master-detail", ..., "PAT-DG-001", ...)`，与 registry 的 `PAT-DG-001` 条件逐字对应。

### 3.3 `PAT-SRCH-WARN-001`（审计代理的假阳性）

```go
_ = fmt.Errorf("entity %s: ... (PAT-SRCH-WARN-001)", entityName)
```

该构造没有返回值、没有写入任何诊断集合。审计的「字面量出现即算站点」口径把它计入，但它**永不发布**。本批删除该构造，码表改 `reserved`，并在 `search.yaml` 写明原因。

### 3.4 未新增 warning 通道

7 个 warning 码（`PAT-VAL-WARN-001/002`、`PAT-ATTC-WARN-001`、`PAT-WB-004`、`PAT-020`、`PAT-RPT-WARN-001`、`PAT-SRCH-WARN-001/002`）的阻塞点相同：

- `Pattern.Expand` 只返回 `(capir.EntityCapabilities, error)`；
- `patternDiagnostic` 固定 `SeverityError`；
- `ExpandPass` 只向上返回 error，`compile.Check` 把 pattern 错误当失败；
- 因此 warning 无法在不改变 `ExpandPass`/`Expand` 契约的前提下发布。

本批不扩接口（避免把码位对账变成跨包签名改造）。该缺口记入 §5，属于 GAP-INFRA-3 的「双向闸门」与 warning 通道后续单。

## 4. 验证

```bash
GOMODCACHE=/Users/edo/go/pkg/mod go test ./internal/diagnostic/... ./internal/pattern/...
# ok  internal/diagnostic
# ok  internal/pattern

GOMODCACHE=/Users/edo/go/pkg/mod go run ./cmd/scc codes
# 163 active / 30 reserved（改动前 180 / 13）
```

说明：沙箱默认 `GOMODCACHE` 指向空临时缓存且无网络，故显式指向本机模块缓存；测试范围仍是任务指定的两个包。

逐码复扫（排除 `codes.go`、`*_test.go`、行注释）：

- `PAT-005`、`PAT-DG-001` 各 1 个非测试站点；
- 其余 17 个 `reserved` 码 0 个非测试站点。

## 5. 未关闭项

1. **Pattern warning 通道**：7 个 warning 码因此保持 `reserved`。需要一次跨包改造（`Expand`/`ExpandPass` 携带诊断，warning 不失败构建），建议单列任务；不要在码位批次里夹带。
2. **双向 Status 闸门**：`analysis_codes_test.go` 只对 `PRES` 分析码做了 active/reserved 双向检查；PAT 族仍无机器闸门。`GAP-INFRA-3` 的「每个 active 码必须存在可定位抛出点」应随批次 4.7（诊断命名空间立法）落地为通用测试，届时把本批的 19 个码作为回归基线。
3. **`PAT-ATTC-*` 与 `PAT-ATT-*` 拼写收敛**：本批只登记状态与注释；改名会改变可观察诊断，须 RFC-0031 裁定。
4. **`PAT-VAL-004` 与 `PAT-VAL-006`**：同名约束在 `code-mapping.md` §4.4 分给 `PAT-VAL-006`，但该号尚未登记；本批只把 `PAT-VAL-004` 标 `reserved`，未新增 006。
5. **`PAT-VAL-003`**：若未来 target 声明了 regex 引擎（PCRE/RE2），可在 target 层而不是 Expand 层实现；本批不做。

## 6. 旁证（不在本批范围，留 4.7 码表收口）

- `PAT-WB-002`/`PAT-WB-003` 的码表 Meaning 与 `webhook.go`/registry 的实际条件不一致：002 在码表是「endpoint_url 超长」，实现与 registry 是「max_retries>=3 时必须启用 DLQ」；003 在码表是「retry/delivery 配置非法」，实现与 registry 是「max_retries>100」。两者都有抛出点，不属于零抛出，故未改。
- `PAT-WB-000` 已登记但 registry 无此行；`PAT-WB-REQ-001` 只出现在 registry 的 `requires:`，码表未登记。两个方向都说明「registry 是权威」这句话目前没有锁步闸门。
- `code-mapping.md` §4.4 分配给约束声明校验的 `PAT-VAL-005..019`（CST-001..015）在码表中全部未登记；其中 `PAT-VAL-015/016/021` 是后来 RFC-0020 另批落地的，005..014、017..019 仍是缺口。本批只处理 `PAT-VAL-002/003/004` 的 active 账实，不扩到未登记号位。
