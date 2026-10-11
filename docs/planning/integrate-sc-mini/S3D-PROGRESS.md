# S3d 收尾进展交接（跨会话续跑用）

> **新会话读这一个文件即可续跑**，不必重读全部历史报告。
> 最后更新：2026-10-10 19:00 · lead: team-lead

---

## 0. 当前状态一句话

裁决点 1已按owner 裁决「先更正记录再裁决」完成：**记录已更正，实跑证据已入库**，
真实缺口是**5 项 v2 回归**（原记录只认2 项）。修复批次已派发，**尚未回收结果**。

---

## 1. 已完成（commit `cb43399` / `be40f32`）

| 项 | 内容 |
|---|---|
| runner 改造 | `specRunAll` 由fail-fast 改为「跑完全部 → 聚合 → 写报告 → 统一 fail」；报告加 `summary{}`；`shared/` 与 `baselines/` 两份同步 |
| 实跑取证 | M1 **7/10**、OTC **3/5**；双轨对照确认 **5 项 v2 回归**，v1 侧全绿 |
| 记录更正 | `T12a.md` §4.1/§4.6/§4.7、`S3d-prebatch.md` §6.1/§6.2、`PROGRESS.md` §4 裁决点 1 |
| 证据入库 | `reports/evidence/v{1,2}-led-erp-{m1,otc}.spec-report.json`（含逐场景 detail） |
| 决策材料 | `reports/S3d-decision-1-acceptance-gate.md` |
| 顺带修复 | `PROGRESS.md` 此前从未入库，已入库（它承载四个裁决点记录） |

---

## 2. 五项回归的真实形态

| # | 场景 | 现象 | 根因层次 | 归属 |
|---|---|---|---|---|
| 1 | SR-01 | `k1` 不该含 $p2 实含（查询未生效） | **L4 已声明、模板未渲染** | S3b |
| 2 | SR-02 | 同上 | 同上 | S3b |
| 3 | RC-02 | `received_cents` = NULL | effect 词汇无累加算子 | S5/S5b |
| 4 | **RB-02** | 期望 403 实得 **422** | 授权环被校验环遮蔽 | **未定** |
| 5 | ~~DF-02~~ | ~~`derive.partner_id` = NULL~~ | ⚠️ **已撤销：不是回归**（见下） | — |

⚠️ 4 是新发现，**原表从未登记**。

### 2.1 ✅ DF-02 已撤销（2026-10-10 19:2x，`df-diag` 诊断 + lead 复核）

**原判定「DF-02 = v2 回归」是错的。** 写入侧完整，失败在读取侧的键名：

- 写入完整：`business.ir.yaml:355` `preserve: [partner, lines, tenant]`
  → `internal/pattern/documentflow.go:96` → `internal/lower/documentflow.go:57-68`
  → `fieldCopies` 产出 FieldCopy → `derive.php.jet:29-32` 渲染 `$header['partner_id']`
  ⇒ **DB 里 partner_id = 5**
- 读取键名不同：`templates/laravel.v2/overlays/resource.php.jet:27-33` 刻意分离
  「线上键」与「存储列」，实跑输出 `'partner' => $this->partner_id`，**无 `partner_id` 键**
- v1 为何过：`baselines/.../DeliveryOrderController.php:67-76` 的 show 直接
  `'data' => $deliveryOrder` 吐裸 Eloquent 模型，**把存储拼写泄漏成了线上拼写**

⇒ **v2 的行为才是正确的那个**；spec 断言用了 v1 的泄漏拼写。
`RunnerEngine.php:384-391` 的注释已把「logical-to-physical renaming」划归 dialect 职责，
但**此处应修 spec，不应加方言回退**——加回退等于让 v2 去匹配 v1 的泄漏形态。

**处置（待owner 裁决后执行）**：改spec 键名 `partner_id` → `partner`，
且**必须同步**改 `baselines/.../tests/Acceptance/led-erp-otc.yaml` 对应行，
否则 v1 对照轨会红、双轨对照失效。
`shared/acceptance/led-erp-tenant.yaml` 的 `tenant_id`（:15,:56）属同一类问题，需同批。

⚠️ lead 已**否决** `df-diag` 提出的方案 A（在 dialect 加 `_id` 回退），
理由见上。报告：`reports/DF-02-diagnosis.md`（含 11 条已排除可能性清单）。

---

## 3. 🔑 关键发现：SR-01/02 是模板移植，不是新功能

**`templates/laravel-cap.v2/overlays/methods/list.php.jet` 已完整实现**多字段搜索
（C1）、白名单过滤（C2）、白名单排序（C3）、eager-load（C5）——**`laravel.v2` 没有**。

且渲染上下文字段**已存在且通用**：
- `SearchColumns []string` — `internal/render/v2/context.go:214-218`
- `QueryMaps []FieldMapView` — `internal/render/v2/context.go:219-223`
- 填充点 `context.go:507-508`（`searchColumns(ep, ctx.Entity)` / `queryMaps(ctx.Entity)`）

⇒ SR-01/02 的修复是**纯模板移植**，不需新增Go 逻辑、不需改契约。

---

## 4. 在途批次（派发 2026-10-10 19:00，并行 3 个=本项目实测上限）

| agent | 任务 | 拥有文件 | 状态 |
|---|---|---|---|
| `sr-fix` | SR-01/02：把 cap 的 C1/C2/C3 移植到 `laravel.v2` | `templates/laravel.v2/**` | 🔄 在途 |
| `rb-diag` | RB-02 诊断（**只诊断不改码**） | 只读，只写 `reports/RB-02-diagnosis.md` | 🔄 在途 |
| `df-diag` | DF-02 诊断（**只诊断不改码**） | 只读，只写 `reports/DF-02-diagnosis.md` | 🔄 在途 |

**RC-02 未派发**——需在 BIR/effect 词汇层新增累加算子，属 S5/S5b 代码阶段，
不是模板批能闭合的，且需 owner 先定是否纳入本轮。

### 4.1 派发时写进 prompt 的纪律（每个 agent 都已写明）

- 同一失败两次无进展 → **停下报告**，不试第三次
- shell 连续 3 次 exit 137 → 停止 shell，改用 Grep/Read/Glob，报告说明
- 一律用 `scripts/regress.sh`，**不手工跑 `go test ./...`**；输出读摘要不粘原文
- 不读 500 行以上文件全文；Grep 定位 + Read 带 offset/limit
- 禁止 `git add -A`、禁止 `--amend`、逐个 `git add`
- 证据必须是仓库文件路径:行号，不是 `/tmp` 脚本
- **「/tmp 隔离副本验证 ⇒ 断言必须回迁入库」**（本项目已因此出过两次「结论对但无回归保护」）
- agent 内嵌 30 分钟/20 分钟预算感，到点停下报告卡点
- 明确告知「你只管你那一项，不要顺手修别的」——防范围蔓延

---

## 5. 下一步（按序）

1. 收 `sr-fix` → 跑 v2 acceptance 确认 SR-01/02 转绿（**注意：并发期间 shell 可能被 SIGTERM，
   此时改用非 shell 工具核实，不要误判 agent 失败**）
2. 收 `rb-diag` / `df-diag` → 定归属批次，再派修复
3. 全量复验：`regress.sh all` + 五扩展聚合 + v2 acceptance
4. 更新本文件 → 决定 S3d 是否放行

### 5.1 待你（owner）决定的一项

**RC-02 是否纳入本轮**。它是 5 项里唯一需要**新增语言能力**（effect 累加算子）
的，成本量级与 SR/RB/DF 不同。

---

## 6. 纪律速查（本项目踩过的坑）

| 坑 | 规避 |
|---|---|
| 本机无 `rg` | 用 Grep 工具；**不得假设 `rg` 可用** |
| BSD grep的 `\|` 静默返回 0 | 用 `grep -E`；凡 `\|` 出现在 grep 参数里即视为缺陷 |
| 并行上限 **3 个** 代码 agent | 过多并行跑 docker 会触发全端口 SIGTERM |
| shell 可能连续 SIGTERM 数小时 | 判据：①进程 ②日志 mtime/size ③**非 shell 工具**；**不要重试 shell** |
| 容器只用本机现有镜像 | `scc-acceptance-php:8.4`；`--pull=never`；composer `--no-dev`（**例外**：v1 baseline 需 dev，PHPUnit 在 require-dev） |
| **禁止** `git add -A` | 工作区常驻他人改动；逐个 `git add` |
| **禁止** `git commit --amend` | 会卷入他人已暂存改动 |
| 「已验证」须有仓库位置 | 证据必须是仓库里的文件，不是 `/tmp` 脚本 |
| 报「已保护」前先塞垃圾 | 绿而空的闸门比不交付更坏 |

**低成本回归**：`scripts/regress.sh`（见 `.workbuddy/skills/scc-lowcost-regress/`）
`build` / `test` / `test ./pkg1 ./pkg2` / `conformance <ext>` / `regen <kind>` / `all`
输出落`/tmp/scc-regress/*.log`，**只读摘要，绝不把原始日志粘进上下文**。