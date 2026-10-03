# 审查报告：Data Projection 两层投影改造计划

> **历史存档，不再作为执行规格。** 2026-10-03 的修订已合并到本目录 README、00-decisions 和任务正文；原意见的采纳、改写或否决见 [修订报告](reports/plan-revision-2026-10-03.md)。以下保留原文及其历史事实/判断，执行者不需叠加勘误。

**As-of:** 2026-10-02
**审查对象：** `docs/planning/2026-10-02-data-projection-two-layer-plan.md`（原计划存档）
**审查方式：** 全部声明逐条实测核验（代码阅读 + `go build`/`go vet`/`go test`/`scc conformance` 复跑 + fixture 解剖），非转述、非推断。
**审查结论：** 有条件通过。事实底盘扎实，裁决合理，但存在 1 个 P0 级 Phase 1 语义缺口与 1 个 P1 级跨仓事实混用，修复后方可执行。

---

## 一、总判定

| 维度 | 判定 |
|---|---|
| 事实底盘（F1–F12、Phase 0 基线） | ✅ 全部实测吻合 |
| 裁决 D1/D2/D3 | ✅ 有据、可执行 |
| Phase 1 规格 | ❌ P0 缺口，须先补 per-entity 受限集的规格与序列化决策 |
| §5 Wire 吸收分析 | ⚠️ P1，需声明跨仓事实来源并更正计数 |
| Phase 2–5 | ✅ 结构合理（3.5 必要性已验证；Phase 4 的父仓实质缺口属实） |

**建议处理顺序**：① 补 Phase 1 的 per-entity 受限集规格（含 `deriveProjection` 同步修 D1 分拣、序列化口径、x6 golden 预期改写）；② §5 加来源声明 + 更正计数；③ 修 P2 三条。完成后即可按 Phase 0 → 1 顺序执行。

---

## 二、事实核验结果（全部实测）

| 项 | 计划声明 | 实测结果 |
|---|---|---|
| F1 `buildResource` 仅 1 调用点 | lower.go:82 | ✅ |
| F2 `pass → projection` 无环 | projection 依赖 = {trace, diagnostic, tir, presentation} | ✅（`go list -deps` 复核，presentation 不依赖 pass） |
| F3 `presentation.Project` 只接受 `*tir.FrontendIR` | spec.go:384 | ✅ |
| F4 `deriveProjection` 只需 spec+BIR+Cap | compile.go:285-306 | ✅ |
| F5 view kind 三处硬约束 `{list, form}` | pattern/crud.go:12、spec.go:141、schema:37 | ✅ |
| F6 list/get 共享 `tir.Resource` | crud_backend_vm.go:584-590 `toAPIResource` 无条件输出全部 Fields | ✅ |
| F7 `field_grants` 仅 1 套 golden | conformance/extensions/presentation.x6 | ✅ |
| F9 `set[""]` 死键 | lower.go:605 无条件 `set[g.Field]=true` | ✅ |
| F10 FieldGrant 双语义载体 | capir/types.go（实际不止 13 字段，还含 Mask/Storage/WhenOverrides 等多维） | ✅ |
| F11 授权维度全丢弃 | `ReadableBy`/`WritableBy`/`Mask` 在 internal/pass、internal/render **零引用** | ✅ |
| F12 SraAuthorizer 无字段集接口 | 7 个 public 方法（check/abilities/explain/subjectCategories/subjects/scopeVisible/scopeAbility）无一返回字段集 | ✅ |
| floor/ceiling/admin 解析后零引用 | 仅 struct 声明，无消费（注意：sequence 模式的 `FloorPresent`/`CeilingPresent` 是另一特性，勿混淆） | ✅ |
| 基线：build/vet/conformance 全绿 | — | ✅ 新构建 `scc conformance` 全部 ✓（含 level2.backend_projection / frontend_projection / determinism） |
| 基线：5 处既存测试失败 | — | ✅ 逐字复现：bir lifecycle PROC-004（`resources` 字段不存在）+ pattern 4 处（KnownNames 28 vs 30、PAT-002→003 ×2、PAT-SRCH-003 漂移） |
| 基线：37 项在途改动 | — | ✅（26 M + 11 ??，render/pipeline 三文件在途 Gin 改造，lower/compile/projection 干净） |
| 3.5 `projectPage` 不感知 restricted | lower.go:149 无 restricted 参数；x6 backend.ir.yaml:100 `search_fields` 含 ssn | ✅ |
| Phase 4：注释 100 vs 模板 20 | capir/types.go:94 注释 "defaults to 100"；laravel-cap `list.php.jet:59` 实为 `per_page', 20` | ✅ |
| Phase 4：QueryIntents/DefaultPageSize 零下游消费 | pattern 包内仅构建/merge，pass/render/compile 零消费 | ✅ |

**审查中额外核实的有利事实**（计划未列）：
- `LowerToTargetPass` 仅 1 个调用点（compile.go:245）——1.2 的签名改动 ripple 为零。
- 全 conformance 无 `writable_by` fixture——D1 的行为变化（writable-only 不再裁）不被任何现有 golden 捕获（详见 P2-3）。

---

## 三、P0：Phase 1 的 `croppedSet` 语义自相矛盾（阻塞执行）

计划断言（§6 Phase 1）：「cropped 集合 = 现在 `restrictedFieldSet` 的语义」，并预期 x6 的 `ssn`（Field + `ReadableBy: [finance]`）保持裁出、golden 不变。**这个等式在现有 DP 数据结构上不成立**：

1. DP 的 `Cropped` 是 **per-view「消费集 ∩ 受限集」**（projection.go:128-151）——只有被 PS 视图消费的受限字段才进 Cropped。
2. x6 实测：PS 视图（`customer.list.default` / `customer.form.default`）只消费 `name`/`tier`，`ssn` **未被任何视图消费** → expected/`data.projection.yaml` 中 **cropped 为空**。
3. 因此「`proj.croppedSet(entity)`」若按现有 DP 数据实现得到空集 → `ssn` 从「裁出」翻转为「不裁」→ backend golden 变化，且是**过度返回**——恰是 lower.go:316-318 注释警告的 "hide the column, still return full data" security illusion。这与计划自家表格「裁出（保持——golden 不变）」直接冲突。

### 修复要求（Phase 1 必须补的规格）

1. **DP 侧需新增 per-entity 授权受限集**（按 D1 三类分拣：`ReadableBy` 非空→受限；仅 `WritableBy`→不受限；`Field==""` 记录级→不混入）。`Projection` 结构今天不携带任何此类数据（只有 `Views`），`croppedSet` 无从实现。
2. **必须定夺序列化口径**：
   - 若序列化进 `data.projection.yaml` → G3 的「entities 两段」部分提前到 Phase 1，x6 的 `data.projection.yaml` golden 在 Phase 1 就变；
   - 若仅内存携带不落盘 → 需在 `Projection` 结构上加字段并说明为何不落盘。
   - 二者计划均未指定。
3. **同源遗漏**：`compile.go` `deriveProjection` 的 grants 构建（:291-295）把**所有** FieldGrants（含 `Field==""` 记录级、含 writable-only）一律塞进受限集——现状下 writable-only 字段被 PS 消费会误触 `PRES-PROJ-001`，与 D1 裁决冲突。计划的 1.4 只写了 lower.go 侧；此处必须同步修，且 D1 三类分拣逻辑应**集中一处**（建议放 projection 包）而非两处各写。

R1 的缓解方向（只传 cropped 不传 granted）正确；问题在于「cropped」这个名字在 DP 里已有 per-view 含义，被计划复用为 per-entity 语义而未落规格。

---

## 四、P1：§5 混用 sc-mini 码表为父仓设计依据

父仓**全仓不存在** `WIRE-*`、`PRES-WIRE-*`、`WRN-006`、`WireContract` 类型、`modeByID`、`tir/analytics.go`（`internal/tir/` 下只有 types.go）——这些全部是 **sc-mini 仓库**的事实。具体影响：

| # | 问题 | 建议 |
|---|---|---|
| 1 | §5.2 引用「`tir/analytics.go:6` 明说……」作为证据——该文件在 sc-mini，非父仓 | 改为标注来源仓库，或删 |
| 2 | §5 计数不自洽：标题「不能吸收（9 项）」实际列 **10 个码**；结论「7/16 + 9/16」中可吸收侧把 WIRE-004 拆两行凑 7（按码算是 6/16 vs 10/16） | 更正计数；定性结论（DP 是前置层非替代品）不受影响 |
| 3 | 3.3「消掉 Wire 侧 `modeByID` 反查」、Phase 4 标题「G-wire-007」在父仓无对应物 | 若意图是跨仓前瞻兼容（父仓 DP 为将来与 sc-mini Wire 收敛预留语义），应在 §5 开头声明事实来源是 sc-mini 码表 |

执行层面 Phase 1–3 无实质影响（§5 是 rationale）；但执行者在父仓 grep 这些码会得到空集，「已核实，非推断」的整体可信度会被反噬。

---

## 五、P2：精度问题

| # | 问题 | 建议 |
|---|---|---|
| 1 | G2 验收「跨角色断言进 run.sh」——父仓**无 run.sh**（那是 sc-mini 设施，父仓是 conformance 体系） | 改为 conformance 负例或明确新建 harness |
| 2 | Phase 1 验证 `go vet ./internal/...` 与 Phase 0 的 `go vet ./internal/compile/...` 口径不一 | 统一为全量并固定进每阶段验证 |
| 3 | D1 验收矩阵第 3 条（writable-only 不裁）依赖 writable_by fixture，但全 conformance 无一处 `writable_by` | **必须新增 fixture**，否则 D1 的决定性验收无从执行 |

---

## 六、裁决审查

- **D1 ✅ 成立且比计划表述的更重要**：writable-only 字段被裁不仅误伤读路径，还直接破坏写路径——`Resource.Fields` 驱动模型 `$fillable`（lower.go:339-346 注释自证），裁掉即写入静默丢失（NOT NULL 违约）。D1 同时修一个安全幻觉和一个功能缺陷。
- **D2 ✅**：二分判定 + 角色表空退化不判定，逻辑闭环；`PRES-PROJ-005` 编号实测空闲；「不顺手修 PAT 漂移」符合越界纪律。
- **D3 ✅**：floor/ceiling/admin 零引用实测成立；「禁止顺手透传」条款写得很好。
- **§8 验收纪律 ✅**：负例先行、golden 逐行 diff、文档不超前——与仓库一贯惯例一致。

---

## 七、审查方法附记（复现命令）

```bash
cd /Users/edo/Projects/software-compiler
go build ./internal/... && go vet ./internal/compile/...
go test ./internal/bir/ ./internal/pattern/          # 5 处既存失败复现
go build -o /tmp/scc-parent ./cmd/scc && /tmp/scc-parent conformance   # 全绿
grep -rn "buildResource(" internal/ --include="*.go"                  # 仅 1 调用点
grep -rlnE "ReadableBy|WritableBy|Mask" internal/pass internal/render  # 零命中
grep -rhoE "WIRE-[0-9]+" internal/ --include="*.go" | sort -u         # 零命中（父仓无 WIRE 码族）
```

审查关键 fixture 证据：`conformance/extensions/presentation.x6/` 的 `presentation.yaml`（视图仅消费 name/tier）、`expected/data.projection.yaml`（cropped 为空）、`expected/backend.ir.yaml`（Resource.Fields 无 ssn，search_fields:100 有 ssn）。

> ⚠️ 审查中亦踩中 BSD grep `\|` 交替静默返空陷阱（本仓既有教训）：凡「或」检索一律 `-E` 或 ripgrep。
