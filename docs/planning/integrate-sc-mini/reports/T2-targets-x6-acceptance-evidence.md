# T2 / targets.x6 验收证据（实跑）

- **日期**：2026-10-15
- **环境**：macOS (darwin/arm64)，Go 1.26.4，docker 守护进程 UP（OrbStack）
- **镜像**：`scc-acceptance-php:8.4`（已存在；全程 `--pull=never`，未拉取/未构建）
- **编译器产物**：仓库内 `./scc`（mtime 2026-10-13 08:58）已**落后于当前源码**（见 §1 脚注），故从当前源码（含兄弟会话在途的 `internal/conformance/targetlayer.go` 改动）重新 `go build` 到 `/tmp/scc_relay` 后实跑。重建**不改任何源码**。
- **约束遵守**：未提交、未改源码、未触碰 `internal/conformance/targetlayer.go`、只写本报告。

---

## 1. Harness 定位（≥2 个独立探针）

**探针 A —— CLI 分发链**
- `cmd/scc/main.go:174-206`：`case "conformance"` → `conformance.Run(conformance.Options{..., Extensions: extensions})`。
- `cmd/scc/main.go:230-231` 的 `usage()` 明确列出合法扩展 id：`presentation.x6, wire.x6, targets.x6`。
- `internal/conformance/runner.go:230-237`：当 `requestedExtensions["targets.x6"]` 为真时调用 `runTargetsLayer(opts, recordPass, recordSkip)`。
- ⇒ target-layer 验收入口 = **`scc conformance --extension targets.x6`**。

**探针 B —— 清单声明**
- `conformance/targets.yaml:15`：`extension: targets.x6`。
- 清单登记 6 个条目：`crm / crm-gin / crm-cap / led-erp-full-cap / quote-to-cash / procurement`。
- `internal/conformance/targetlayer.go:91-128` 的 `runTargetsLayer` 读取 `conformance/targets.yaml`（`suiteDir/targets.yaml`）并按条目执行 T1（`verify:`）与 T2（`scenarios:`，经 `runEntryScenarios`）。
- ⇒ 实跑对象即该清单；GAP-008 关心的 `crm-gin` 条目在 `conformance/targets.yaml:71-78`，`scenarios: false`、`required: true`。

**精确命令**

```bash
# 标准入口（仓库内已提交二进制若与源码同步，直接可用）
./scc conformance --extension targets.x6

# 本次实跑所用（因已提交二进制过期，重建到 /tmp 后执行；等价于上面）
go build -o /tmp/scc_relay ./cmd/scc      # 不改源码，仅编译
/tmp/scc_relay conformance --extension targets.x6
```

> 全程从仓库根目录运行，使 `templates/`、`conformance/`、`examples/` 等相对路径可被解析；T1 的 laravel 校验与全部 T2 运行时会话经 `runVerifyCheckInImage` 复用已存在的 `scc-acceptance-php:8.4`（未拉取、未构建）。

---

## 2. 实跑观察结果（计数 + 关键行）

退出码 **EXIT=0**。报告尾部三档分层汇总（原样摘录）：

```
  extension: targets.x6
  T0 compiler: 50 passed, 0 skipped
  T1 target static: 20 passed, 0 skipped
  T2 behavior: 15 passed, 0 skipped
```

- 全量 `checks: 85`（50 + 20 + 15），**skipped 计数为 0**（`grep -c '⊘' = 0`，无任何跳过）。
- T1（20）= 17 条 `t1.target_verify.*` + 3 条 `t1.once_abi.*`（crm / crm-gin / crm-cap 各 1）。
- T2（15）分布：crm 5、crm-cap 5、led-erp-full-cap 2、quote-to-cash 2、procurement 1。

`crm-gin` 条目实际记录到的检查（原样摘录，行 62–67）：

```
  ✓ t1.target_verify.crm-gin.gin.go_mod_tidy
  ✓ t1.target_verify.crm-gin.gin.go_build
  ✓ t1.target_verify.crm-gin.gin.go_vet
  ✓ t1.target_verify.crm-gin.gin.migrations
  ✓ t1.target_verify.crm-gin.gin.action_contract_is_declared_not_silently_dropped
  ✓ t1.once_abi.crm-gin
```

**`crm-gin` 的 T1（含 once_abi）全部实际执行且通过；但其 T2 行为层记录数 = 0**（`grep -c 't2.behavior.crm-gin' = 0`）。对照同清单中 `scenarios: true` 的 `crm` 条目（行 57–61）：

```
  ✓ t2.behavior.crm.crm_crud_flow
  ✓ t2.behavior.crm.crm_export_projection
  ✓ t2.behavior.crm.crm_metrics_windows
  ✓ t2.behavior.crm.derived.customer
  ✓ t2.behavior.crm.derived.contact
```

---

## 3. GAP-008（crm-gin T2）是否仍 hollow —— **确认 hollow（yes）**

**是，且本次为实跑确认，非假设。**

机制链路（对照源码）：
- `conformance/targets.yaml:76`：`crm-gin` 声明 `scenarios: false`。
- `internal/conformance/targetlayer.go:181`：`if entry.Scenarios { runEntryScenarios(...) }` —— 条件为假时整块 T2 **不进入**，既不 `recordPass` 也不 `recordSkip`。
- 实跑结果印证：报告里 `crm-gin` 仅有 `t1.*` / `t1.once_abi.crm-gin`，**没有任何 `t2.behavior.crm-gin.*`**；且全局 T2 的 15 个 pass 中不含 crm-gin 的任何一项，crm-gin 对 T2 计数既无 pass 也无 skip 贡献。

因此 `targets.x6` 的 T2 数字（15 passed / 0 skipped）**看似干净，但 crm-gin 行为层覆盖为零**——正是 `gap.md:550-564` 与 `PROGRESS.md §3.1 #2` 所描述的「闸门绿而空 / hollow」。

> 旁证：`crm-gin` 的 T1 用的是 **Go 工具链**（`templates/gin.v2/target.v2.yaml:266-293` 的 `go mod tidy / go build / go vet / go run . -check / SCC_UNSUPPORTED` 断言），不依赖 docker；其 `required: true` 在 T1 维度已实达成，但 T2 维度因 `scenarios: false` 从未运行。

---

## 4. 对 `gap.md:552` / §3.1 #2 的解释

- `gap.md:552` 记 GAP-008 为 **open（已登记，不阻断 S3d）**，并断言 `targetlayer.go:180` 的 `if entry.Scenarios` 使 `scenarios: false` 时整个 T2 块不执行、pass/skip 都不记。
- 本次实跑 **逐字印证**了这一描述：清单 `scenarios: false` → 分发条件为假 → `runEntryScenarios` 未被调用 → 报告中 `crm-gin` 零条 `t2.*`。
- `PROGRESS.md §3.1 #2` 提到的「`targetlayer.go:180` 仍是 `if entry.Scenarios`（整块 T2 不执行）」在当前源码中位于 `targetlayer.go:181`（行号随兄弟会话在途编辑略有偏移，语义未变）。
- 结论：GAP-008 的「**hollow**」属性已由**实跑**坐实；它不是红（失败），而是**看不见的空**——这与 gap.md 的定性完全一致，验证了该登记项的准确性。

---

## 5. proven vs still-open 声明

**PROVEN（已用实跑证实）**
1. target-layer conformance（`targets.x6` 扩展）真实可执行并按文档分层：本次 EXIT=0，T1 20 passed/0 skip、T2 15 passed/0 skip、全局 0 skipped。
2. GAP-008 的「crm-gin T2 为 hollow」**成立且已被实跑确认**：`crm-gin` 的 T2 行为层记录数为 0，对 T2 计数既无 pass 也无 skip 贡献；非假设、非推断。
3. 兄弟会话在途改动的 `targetlayer.go` 经重建后，crm-gin 仍保持 hollow（与 gap.md 登记一致），说明该 hollow 是清单 `scenarios: false` 的确定性结果，而非偶发。

**STILL-OPEN（仍属未关闭缺口，与 gap.md 一致）**
1. GAP-008 **保持 open**：`crm-gin` 条目 `required: true` 但 T2 行为层覆盖为零。要真正「密封」该条目（按 `conformance/targets.yaml:55-64` 的 unseal 顺序）必须满足：(a) gin 的 reset 能被运行中的服务观察到（重启服务 / 原地 truncate / 不再持有被删 inode）；(b) 为 `metrics.yaml` / `export.yaml` 声明 gin 侧造数步骤；(c) 之后才能把 `scenarios: false` 翻成 `true`。三者未齐前翻转会把该条目变成 required-skipped（红且无法转绿），故刻意保持 `false`。
2. 本条 **不阻断 S3d**（gap.md:552 已登记为 open 但不阻断），但 owner 据此批准 S3d 切换时须清楚：T2 全绿、skipped 为零的表象**不含 gin 引擎的行为回归能力**——删除 v1 管线后将失去在 gin 上做行为回归的手段。

---

## 6. 复现备注（降耗纪律）

- 只跑目标扩展（`--extension targets.x6`），未跑全量 `go test ./...` 或其余扩展；只收分层计数与 `crm-gin` 关键行，未留全日志。
- 首轮用仓库内过期 `./scc` 时，运行在 T0 `positive.frontend_projection`（quote-to-cash `frontend.ir.v2.yaml` golden）处报错退出——这是**过期二进制 vs 当前源码**的产物，非 targets 层问题；重建后 T0 通过并顺利抵达 targets 层。该 golden 文件本身未被改动（`git status` 中 `frontend.ir.v2.yaml` 为干净已提交状态）。
- 实跑消耗约 30 分钟（6 个条目的 v2 编译 + docker 内 laravel 校验/T2 运行时会话），在 90 分钟墙时预算内。
