# 能力审计 · WorkBuddy 派发令（Cursor → WB）

- **日期**：2026-10-19
- **CLI**：`docs/planning/integrate-sc-mini/scripts/workbuddy-cli.local.sh`
- **cwd**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- **已完成（勿重做）**：批次 1–3、`reports/cap-audit-batch{1,2,3}-closeout.md`；4.1/4.2、`reports/cap-audit-batch4-closeout.md`
- **权威**：[`capability-audit-rulings-workbuddy.md`](capability-audit-rulings-workbuddy.md)（R1–R17）优先于 INDEX

## 全局纪律（每条派发给 subagent 时附带）

- ⛔ 不改 `templates/*/target.yaml` 的 `cel_types`
- ⛔ 不开新诊断号；⛔ 不 regen golden；⛔ 不写 `.workbuddy/memory/**`
- ⛔ 不跑全量 `targets.x6`；⛔ 除非 owner 指示不 commit
- 同一文件编辑失败两次无新证据 ⇒ 停该条，写 closeout

---

## WorkBuddy CLI 派发记录

| 时间 | 任务 | 结果 |
|------|------|------|
| 2026-10-19 | WB-4.3（`capability-audit-wb-prompt-4.3.txt`） | CLI 返回 **无 Write/Edit 权限**；见 `reports/cap-audit-wb-4.3-run.log`。Cursor 已按 WB 定稿补落盘 → `cap-audit-batch4-3-closeout.md` |
| 2026-10-19 | WB-3b（`capability-audit-wb-prompt-3b.txt`） | ✅ `reports/cap-audit-batch3b-closeout.md`；日志 `cap-audit-wb-3b-run.log` |
| 2026-10-19 | WB-4.2b（`capability-audit-wb-prompt-4.2b.txt`） | ✅ 更新 `cap-audit-batch4-closeout.md` §4.2；日志 `cap-audit-wb-4.2b-run.log` |
| 2026-10-19 | WB-4.4（`capability-audit-wb-prompt-4.4.txt`） | ✅ `cap-audit-batch4-4-closeout.md` + `spec/09` + RFC-0027；日志 `cap-audit-wb-4.4-run.log` |
| 2026-10-19 | WB-4.5（`capability-audit-wb-prompt-4.5.txt`） | ✅ RFC-0025 draft + `cap-audit-batch4-5-closeout.md`；日志 `cap-audit-wb-4.5-run.log` |
| 2026-10-19 | WB-4.6（`capability-audit-wb-prompt-4.6.txt`） | ✅ RFC-0026 draft + `cap-audit-batch4-6-closeout.md`；日志 `cap-audit-wb-4.6-run.log` |
| 2026-10-19 | WB-4.7（`capability-audit-wb-prompt-4.7.txt`） | ✅ `spec/06` §5.3 扩写 + `cap-audit-batch4-7-closeout.md`；日志 `cap-audit-wb-4.7-run.log` |
| 2026-10-19 | WB-4.8（`capability-audit-wb-prompt-4.8.txt`） | ✅ RFC-0032 draft + `spec/07` §4.4 + `cap-audit-batch4-8-closeout.md`；日志 `cap-audit-wb-4.8-run.log` |
| 2026-10-19 | WB-impl-5（`capability-audit-wb-prompt-impl-5.txt`） | ✅ `cap-audit-impl-5-closeout.md`；日志 `cap-audit-wb-impl-5-run.log` |
| 2026-10-19 | WB-impl-8（`capability-audit-wb-prompt-impl-8.txt`） | ✅ Cursor 等价 → `cap-audit-impl-8-closeout.md`（CLI 未跑通） |
| 2026-10-19 | WB-impl-9（`capability-audit-wb-prompt-impl-9.txt`） | ✅ Cursor 等价 → `cap-audit-impl-9-closeout.md` |
| 2026-10-19 | WB-impl-10（`capability-audit-wb-prompt-impl-10.txt`） | ✅ Cursor 等价 → `DECISION-2026-10-19-index-mechanism-gaps.md` + impl-10 closeout |
| 2026-10-19 | WB-impl-11（`capability-audit-wb-prompt-impl-11.txt`） | ✅ `cap-audit-impl-11-closeout.md`；日志 `cap-audit-wb-impl-11-run.log` |
| 2026-10-19 | WB-impl-12（`capability-audit-wb-prompt-impl-12.txt`） | ✅ `cap-audit-impl-12-closeout.md`；日志 `cap-audit-wb-impl-12-run.log` |
| 2026-10-19 | WB-impl-13（`capability-audit-wb-prompt-impl-13.txt`） | ✅ `cap-audit-impl-13-closeout.md`；日志 `cap-audit-wb-impl-13-run.log` |
| 2026-10-19 | WB-impl-14（`capability-audit-wb-prompt-impl-14.txt`） | ✅ `cap-audit-impl-14-closeout.md`；日志 `cap-audit-wb-impl-14-run.log` |
| 2026-10-19 | WB-impl-15（`capability-audit-wb-prompt-impl-15.txt`） | ✅ `cap-audit-impl-15-closeout.md`；日志 `cap-audit-wb-impl-15-run.log` |
| 2026-10-19 | WB-impl-16（`capability-audit-wb-prompt-impl-16.txt`） | ✅ `cap-audit-impl-16-closeout.md`；日志 `cap-audit-wb-impl-16-run.log` |
| 2026-10-19 | WB-impl-17（`capability-audit-wb-prompt-impl-17.txt`） | ✅ `cap-audit-impl-17-closeout.md`；日志 `cap-audit-wb-impl-17-run.log` |
| 2026-10-19 | WB-impl-18（`capability-audit-wb-prompt-impl-18.txt`） | ✅ `cap-audit-impl-18-closeout.md`；日志 `cap-audit-wb-impl-18-run.log` |
| 2026-10-19 | WB-impl-19（`capability-audit-wb-prompt-impl-19.txt`） | ✅ `cap-audit-impl-19-closeout.md`；日志 `cap-audit-wb-impl-19-run.log` |
| 2026-10-19 | WB-impl-20（`capability-audit-wb-prompt-impl-20.txt`） | ✅ `cap-audit-impl-20-closeout.md`；日志 `cap-audit-wb-impl-20-run.log` |
| 2026-10-19 | WB-impl-21（`capability-audit-wb-prompt-impl-21.txt`） | ✅ `cap-audit-impl-21-closeout.md`；日志 `cap-audit-wb-impl-21-run.log` |
| 2026-10-19 | WB-impl-22（`capability-audit-wb-prompt-impl-22.txt`） | ✅ `cap-audit-impl-22-closeout.md`；日志 `cap-audit-wb-impl-22-run.log` |
| 2026-10-19 | WB-impl-23（`capability-audit-wb-prompt-impl-23.txt`） | ✅ `cap-audit-impl-23-closeout.md`；日志 `cap-audit-wb-impl-23-run.log` |
| — | MCP `run_workbuddy_task` | **需 /login** |

**本机重跑（需放行写权限）**：

```bash
codebuddy -p -y --permission-mode bypassPermissions \
  "$(cat docs/planning/integrate-sc-mini/tasks/capability-audit-wb-prompt-4.3.txt)"
```

后续 prompt：`capability-audit-wb-prompt-{3b,4.2b,4.3–4.8,impl-1..5,impl-8}.txt`。**文本批 4.4–4.8 + impl 5–7 已完成**；impl-1..4、6–7 由 Cursor 补做。

**实现批 closeout**：`cap-audit-impl-{1..8}-closeout.md`（impl-8 待 WB）。

**本机派 impl-11**：

```bash
docs/planning/integrate-sc-mini/scripts/workbuddy-cli.local.sh -y --permission-mode bypassPermissions --model Deepseek-V4.1-Flash \
  -p "$(cat docs/planning/integrate-sc-mini/tasks/capability-audit-wb-prompt-impl-11.txt)" \
  2>&1 | tee docs/planning/integrate-sc-mini/reports/cap-audit-wb-impl-11-run.log
```

---

## 派发顺序（一章一单，验收后再派下一单）

| 序 | 任务文件 | closeout 产出 |
|---|---|---|
| **WB-4.3** | 本节 Prompt A | `reports/cap-audit-batch4-3-closeout.md` |
| **WB-3b** | 本节 Prompt B | `reports/cap-audit-batch3b-closeout.md` |
| **WB-4.2b** | 本节 Prompt C | 更新 `cap-audit-batch4-closeout.md` §4.2 |
| **WB-4.4** | Prompt D | `reports/cap-audit-batch4-4-closeout.md` |
| **WB-4.5–4.8** | [`capability-audit-batch4-backlog.md`](capability-audit-batch4-backlog.md) | 各写 `batch4-{5,6,7,8}-closeout.md` |

---

## Prompt A — WB-4.3 target 词汇表（当前应派）

```text
角色：WorkBuddy 主会话（可派 1 个 subagent 写 spec/RFC，你自己做 grep 验收）。

仓库 cwd：/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini

必读：
- docs/planning/integrate-sc-mini/tasks/capability-audit-rulings-workbuddy.md（R3 R4 R9 R17）
- docs/planning/integrate-sc-mini/reports/sc-mini-capability-audit-2026-10-19/CAP-TARGET-VOCAB-review.md §4（GAP-1…6、STALE-1/2）
- internal/render/v2/target.go LoadTarget KnownFields
- templates/gin/target.yaml 现行 16 键形状（对照 schemas/target.manifest.schema.yaml 与 docs/mvp/extending-targets.md 的旧形状）

任务（4.3）：
1. 新建 spec/10-target-vocabulary.md（INDEX §6 编号；Data Projection 用 spec/09 留给 4.4）。
2. 新建 docs/rfcs/RFC-0024-target-manifest-vocabulary.md（draft）：Informative 附表可列方言名示例；Normative 指针 spec/10。
3. 重写 schemas/target.manifest.schema.yaml 与 docs/mvp/extending-targets.md 到现行 manifest（STALE-1）；五份 target.yaml 头注释 internal/tir2→internal/tir（STALE-2，仅注释）。
4. 立法：封闭顶层键、覆盖契约 vs 可缺省、成员槽 R9（逻辑槽/target 路由语法，本单只写 spec 不写生成代码）、分页 mode 闭集（page|cursor 与 author offset 的归一规则写清）。
5. 不写 storage.i18n 策略选型（D-45）；只写「声明 localized_string 且无 storage.i18n ⇒ 构建失败」与指针 RFC-0007。
6. 写 reports/cap-audit-batch4-3-closeout.md（grep 证据 + 未完成项）。

禁止：改 Go（除若你误判需要 — 本单应零 Go）；改 cel_types。
```

**CLI 一键派（编排者）**：

```bash
docs/planning/integrate-sc-mini/scripts/workbuddy-cli.local.sh --model Deepseek-V4.1-Flash -p "$(sed -n '/^## Prompt A/,/^## Prompt B/p' docs/planning/integrate-sc-mini/tasks/capability-audit-wb-dispatch.md | sed '1d;$d')"
```

---

## Prompt B — WB-3b 18 个 PAT active 零抛出

```text
角色：WorkBuddy 主会话，逐码单线程（禁止批量改 reserved）。

必读：reports/sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md CONF-INFRA-2 列表；internal/diagnostic/codes.go；code-mapping.md §5「有 raiser⇒active」。

任务：对 registry 承诺且 active 但零抛出的 PAT 码逐条：找作者路径 → 补抛出点或改 StatusReserved + spec/03 registry 注释；看不清就停该码记入 closeout。

测试：go test ./internal/diagnostic/... ./internal/pattern/... 窄范围。

产出：reports/cap-audit-batch3b-closeout.md
```

---

## Prompt C — WB-4.2b reporting Profile 补全

```text
补全 spec/03 与 level-2-profile 中 reporting 的 MUST（非仅 L2-RPT-001 informative）；对照 patterns/registry/reporting.yaml 与 internal/pattern/reporting.go。不展开分析轨 session（留给 4.6）。

产出：更新 cap-audit-batch4-closeout.md §4.2 为「完成」。
```

---

## Prompt D — WB-4.4 Data Projection

```text
新建 spec/09-data-projection.md + docs/rfcs/RFC-0027-data-projection.md（draft）；吸收 ADR-0001 / internal/projection 四层 L1–L4；R4 声明未执行与 DP 裁剪关系写一句。

产出：reports/cap-audit-batch4-4-closeout.md
```
| 2026-10-19 | WB-impl-24（`capability-audit-wb-prompt-impl-24.txt`） | ✅ `cap-audit-impl-24-closeout.md`；日志 `cap-audit-wb-impl-24-run.log` |
| 2026-10-19 | WB-impl-25（`capability-audit-wb-prompt-impl-25.txt`） | ✅ `cap-audit-impl-25-closeout.md`；日志 `cap-audit-wb-impl-25-run.log` |
| 2026-10-19 | WB-impl-26（`capability-audit-wb-prompt-impl-26.txt`） | ✅ `cap-audit-impl-26-closeout.md`；日志 `cap-audit-wb-impl-26-run.log` |
| 2026-10-19 | WB-impl-27（`capability-audit-wb-prompt-impl-27.txt`） | ✅ `cap-audit-impl-27-closeout.md`；日志 `cap-audit-wb-impl-27-run.log` |
| 2026-10-19 | WB-impl-28（`capability-audit-wb-prompt-impl-28.txt`，续派 A） | ✅ `cap-audit-impl-28-closeout.md`；日志 `cap-audit-wb-impl-28-run.log` |
| 2026-10-19 | WB-impl-29（`capability-audit-wb-prompt-impl-29.txt`） | ✅ `cap-audit-impl-29-closeout.md`；日志 `cap-audit-wb-impl-29-run.log` |
| 2026-10-19 | WB-impl-30（`capability-audit-wb-prompt-impl-30.txt`） | ✅ `cap-audit-impl-30-closeout.md`；日志 `cap-audit-wb-impl-30-run.log` |
| 2026-10-19 | WB-impl-31（`capability-audit-wb-prompt-impl-31.txt`） | ✅ `cap-audit-impl-31-closeout.md` + D6 test；日志 `cap-audit-wb-impl-31-run.log` |
| 2026-10-19 | WB-impl-32（`capability-audit-wb-prompt-impl-32.txt`） | ✅ RFC-0032 M6a/M6b；`cap-audit-impl-32-closeout.md` |
| 2026-10-19 | WB-impl-33（`capability-audit-wb-prompt-impl-33.txt`） | ✅ M3/M9 清单校验 `loadExtensionManifest` + 6 单测；`cap-audit-impl-33-closeout.md` |
| 2026-10-19 | WB-impl-34 | ✅ `cap-audit-index-reconciliation-2026-10-19.md` |
| 2026-10-19 | WB-impl-35（`capability-audit-wb-prompt-impl-35.txt`） | ✅ RFC-0025/0026/0032 `accepted` + README/spec 指针；`cap-audit-impl-35-closeout.md` |
| 2026-10-19 | WB-impl-37 | ✅ CONF-REL-04 structured validation predicates |
| 2026-10-19 | WB-impl-38 | ✅ CONF-KERN-TYPES-6 L2-EXPR-001 gate |
| 2026-10-19 | WB-impl-39 | ✅ GAP-KERN-TYPES-4 system column shadow KERN-002 |
| 2026-10-19 | WB-impl-40 | ✅ P2 STALE text (spec/05 §7 + extending-targets) |
| 2026-10-20 | WB-impl-41（`capability-audit-wb-prompt-impl-41.txt`） | ✅ CONF-REL-01 KERN-REL-002…009；`cap-audit-impl-41-closeout.md`；日志 `cap-audit-wb-impl-41-run.log` |
| 2026-10-20 | WB-impl-42（`capability-audit-wb-prompt-impl-42.txt`） | ✅ CONF-REL-02 schema/注释对齐 §2.5.1；`cap-audit-impl-42-closeout.md`；日志 `cap-audit-wb-impl-42-run.log` |
| 2026-10-20 | WB-impl-43（`capability-audit-wb-prompt-impl-43.txt`） | ✅ STALE-CAP-TARGET-VOCAB-1 + 对账 refresh；`cap-audit-impl-43-closeout.md`；日志 `cap-audit-wb-impl-43-run.log` |
| 2026-10-20 | WB-impl-44（`capability-audit-wb-prompt-impl-44.txt`） | ✅ CONF-REL-03 search registry + render 路由；`cap-audit-impl-44-closeout.md`；日志 `cap-audit-wb-impl-44-run.log` |
| 2026-10-20 | WB-impl-45（`capability-audit-wb-prompt-impl-45.txt`） | ✅ CONF-REL-02 lower last mile（`onDeleteClosedSet` 四值 + 错误文本 + `relation_facts_test.go`）；`cap-audit-impl-45-closeout.md`；日志 `cap-audit-wb-impl-45-run.log` |
| 2026-10-20 | WB-impl-46（`capability-audit-wb-prompt-impl-46.txt`） | ✅ GAP-KERN-TYPES-1（schema `unique` + 标量守卫、`L2-FTS-008`、led-erp-full 语料勘误、`TestSchemaDeclaresUniqueFieldFlag`）；`cap-audit-impl-46-closeout.md`；日志 `cap-audit-wb-impl-46-run.log` |
| 2026-10-20 | WB-impl-47（`capability-audit-wb-prompt-impl-47.txt`） | ✅ STALE-CAP-ACT-SVC-2 spec/05 指针化；`cap-audit-impl-47-closeout.md`；日志 `cap-audit-wb-impl-47-run.log` |
| 2026-10-20 | WB-impl-48（`capability-audit-wb-prompt-impl-48.txt`） | ✅ spec/11 + RFC-0025 吸收；`cap-audit-impl-48-closeout.md`；日志 `cap-audit-wb-impl-48-run.log` |
| 2026-10-20 | WB-impl-49（`capability-audit-wb-prompt-impl-49.txt`） | ✅ spec/12 + RFC-0026 吸收；INDEX 31/31；`cap-audit-impl-49-closeout.md`；日志 `cap-audit-wb-impl-49-run.log` |
| 2026-10-20 | WB-impl-50（`capability-audit-wb-prompt-impl-50.txt`） | ✅ search 前端 kind + wire 路由 + vue-cap compile；`cap-audit-impl-50-closeout.md`；日志 `cap-audit-wb-impl-50-run.log` |
| 2026-10-20 | WB-impl-51（`capability-audit-wb-prompt-impl-51.txt`） | ✅ reparent 渲染闭集 + 列片段 omit FK；`cap-audit-impl-51-closeout.md`；日志 `cap-audit-wb-impl-51-run.log` |
| 2026-10-20 | WB-impl-52（`capability-audit-wb-prompt-impl-52.txt`） | ✅ TIR Index.Unique + migration unique()；`cap-audit-impl-52-closeout.md`；日志 `cap-audit-wb-impl-52-run.log` |
| 2026-10-20 | WB-impl-53（`capability-audit-wb-prompt-impl-53.txt`） | ✅ saved_views 伴生表 + 第二 migration + 五段真实持久化（laravel/laravel-cap/gin）；`cap-audit-impl-53-closeout.md`；日志 `cap-audit-wb-impl-53-run.log` |
| 2026-10-20 | WB-impl-54（`capability-audit-wb-prompt-impl-54.txt`） | ✅ analytics.x6 golden regen（CONF-RPT-02 执行核验）：median 去 `COALESCE` 的 3 文件、全仓测试绿；`cap-audit-impl-54-closeout.md`；日志 `cap-audit-wb-impl-54-run.log` |
| 2026-10-20 | WB-impl-55（`capability-audit-wb-prompt-impl-55.txt`） | ✅ vue-tdesign SearchAction list 页；`cap-audit-impl-55-closeout.md` |
| 2026-10-20 | WB-impl-56（`capability-audit-wb-prompt-impl-56.txt`） | ✅ search `params.search` + filter 信封测试；`cap-audit-impl-56-closeout.md` |
| 2026-10-20 | WB-impl-57（`capability-audit-wb-prompt-impl-57.txt`） | ✅ saved_views UNIQUE(subject,name) + 422；`cap-audit-impl-57-closeout.md` |
| 2026-10-20 | WB-impl-58（`capability-audit-wb-prompt-impl-58.txt`） | ✅ run_saved_view 服务端执行：三 target 共享集合查询体、gin `filter[logical]` 信封；`cap-audit-impl-58-closeout.md`；日志 `cap-audit-wb-impl-58-run.log` |
| 2026-10-20 | WB-impl-59 | ✅ gin `Named` json tags + loadSubjects；`cap-audit-impl-59-closeout.md` |
| 2026-10-20 | WB-impl-60 | ✅ `schema_migrations` 幂等；`cap-audit-impl-60-closeout.md` |
| 2026-10-20 | WB-impl-61 | ✅ `gin_runtime_contract_test.go` + extending-targets 一句；`cap-audit-impl-61-closeout.md` |
