# 能力审计 · impl-40 closeout（P2 文本：`spec/05` §7 inventory + `extending-targets.md` 旧 `globals`）

- **日期**：2026-10-19
- **批次**：波次 5 / impl-40（S 面，纯文本）
- **依据**：[`cap-audit-index-reconciliation-2026-10-19.md`](cap-audit-index-reconciliation-2026-10-19.md) §4 P2
  （`STALE-ACT-SVC-2` 残余 + `STALE-CAP-TARGET-VOCAB-1` 残余）
- **范围**：只改两份文档；未改 Go、未 commit、未写 memory

## 1. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| §7 inventory 五行 | `spec/05-actions-and-capabilities.md` §7 | `Capability Registry 语法` / `Declared Function` / `Declared Service` / `Capability Catalog 接口` / `ActionRule / 副作用动作` 由 `Unspecified` 改为语义指针：§2.1–§2.3、§5、RFC-0019 / RFC-0020–0022、现行 `internal/capir` 产物 |
| 符合性状态句 | 同节表后 | 补一句「指针不改变符合性状态」：本章仍 Future Level 3，五行无现行 Profile MUST（对应 `spec/00` §3 `Unspecified` 语义，防止指针被读成符合性声明） |
| v1 形状措辞 | `docs/mvp/extending-targets.md` 新增 Target 检查清单第 2 步 | 删除「调整 `paths` 与 `globals`」，改为按 `spec/10` 调整 `paths` / `language` / `transport` 词汇键，并明示 `globals` / `steps` 已废弃、加载器拒绝 |
| 前端措辞 | 同文件检查清单末句 | 原「改 `frontend_crud` 的 `paths` / `icons`」拆清归属：`paths` / `language` / `transport` 属 `target.yaml`，`icons` 属 `overlays/registry.yaml` 语义键 |

## 2. 依据核对

- `spec/10-target-vocabulary.md` §2：顶层键闭集含 `paths` / `language` / `transport`，并明示 `globals`、`steps` 已废弃、`LoadTarget` 拒绝。
- `templates/laravel/target.yaml`、`templates/vue/target.yaml` 顶层键与上述一致；`icons` 只出现在 `templates/vue/overlays/registry.yaml`。
- `internal/capir/types.go`：`Document.Services`（`services`）与 `EntityCapabilities.ActionContracts`（`action_contracts`）为现行产物字段；示例见 `testdata/crm/capability.ir.yaml`。

## 3. 验收

```bash
# 五行不再含 Unspecified
sed -n '/## 7. Conformance/,/## 8./p' spec/05-actions-and-capabilities.md | grep -c Unspecified
# 0

# 文档不再把 globals 作为可调键
grep -n 'globals' docs/mvp/extending-targets.md
# 仅剩两处「已废弃 / 加载器拒绝」的否定式提示（第 41、95 行）

grep -n '^[a-z_]*:' templates/laravel/target.yaml templates/vue/target.yaml
# 无 globals / steps
```

## 4. 残余

1. `STALE-ACT-SVC-2` 的码义半边已在 D-47 Q1 收口批闭合；本次只闭 inventory 五行，
   §2.1 / §3.3 / §4.1 中仍标 `Unspecified` 的事件词汇表、扩展统计方法与事务语义
   不在本任务范围，保持原状。
2. RFC-0021 仍为 `draft`；`ActionRule / 副作用动作` 行指向 RFC-0020–0022 只作
   「决策档案」指针，不因此把 RFC-0021 的草案内容升为规范。
3. `extending-targets.md` 第 35 行仍写 `scc compile --pipeline v2`。该标志现行仍被
   接受（默认即 v2），不属于 v1 形状残留，故未改。

## 5. 边界遵守

- 未改 `internal/**` 任何 Go 文件。
- 未 commit，未写 memory。
- 改动仅：`spec/05-actions-and-capabilities.md`、`docs/mvp/extending-targets.md`、
  `docs/planning/integrate-sc-mini/tasks/capability-audit-wave5.md`、
  `docs/planning/integrate-sc-mini/PROGRESS.md`、本 closeout、
  对账报告附录。
