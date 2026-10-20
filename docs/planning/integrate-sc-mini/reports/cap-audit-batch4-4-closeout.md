# 能力审计 batch 4.4 closeout — Data Projection

- **日期**：2026-10-19
- **任务**：`capability-audit-wb-prompt-4.4.txt`（GAP-PERM-1）
- **执行者**：Cursor
- **性质**：纯文本；不改 Go、不改 schema、不 regen golden、不 commit

## 1. 必读与取证

| 材料 | 用途 |
|------|------|
| `tasks/capability-audit-rulings-workbuddy.md` | R4 口径；批次边界；诊断/编号禁令 |
| `reports/sc-mini-capability-audit-2026-10-19/CAP-PERM-review.md` | GAP-PERM-1 的最小 MUST 集合、L1–L4 能力清单、DP 接线残余 |
| `docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md` §3/§7 | D-dp-1…11、D-wire-1…4、两段编译、V1/V7 |
| `internal/projection/**`、`internal/projection/wire/**` | L1–L4 的实际产物字段与判定顺序 |

## 2. 产出

| 文件 | 说明 |
|------|------|
| `spec/09-data-projection.md` | 新建规范正文：L1–L4、D1/D2、`auth_trimmed`、诊断、R4 边界、符合性 |
| `docs/rfcs/RFC-0027-data-projection.md` | 新建 draft RFC：吸收 ADR-0001 决策、备选方案、迁移与测试计划 |
| `spec/README.md` | §2.1 规范性材料表增加 `09-data-projection.md` 一行 |
| `docs/rfcs/README.md` | Index 增加 RFC-0027；落点台账增加 0027 |

**编号**：`spec/09` + `RFC-0027`。`spec/10` 保持 target 词汇，不撞号。

## 3. 关键裁决

1. **四层职责**：L1 视图读写投影；L2 实体闭集聚合；L3 请求面闭集；L4 线缆形状。L1–L3 在 Lower 前，L4 在 Lower 后且只读、不回流。
2. **授权分拣**：D1 只把非空 `readable_by` 判为受限；D2 区分 Reachable / Unreachable / Unknown，Unknown ≠ Empty。
3. **`auth_trimmed`**：按 GAP-PERM-1 最小 MUST ③ 写成「永不暴露（类型层隐藏 + 被裁）∪ 运行时受限（保留但需过滤）」全集，而不是只记被裁集。
4. **R4 边界**：在 spec/09 §4.9 写一句——声明未执行的能力允许声明 + warning，但 MUST NOT 被 DP 当作已执行的裁剪/放行依据。
5. **符合性**：DP 不在 Level 1/2 闭集内；本章约束「产出四层契约」的实现，作为 Level 3 数据/分析族候选，不追溯增加 L1/L2 符合性要求。
6. **类型层可见性**：本章只写 `write_only`/`sensitive` 的 DP 后果；作者面 Kernel 条款仍归 GAP-PERM-2，未越界改 `spec/02`。

## 4. 验收 grep

```sh
rg -n "09-data-projection" spec/README.md docs/rfcs/RFC-0027-data-projection.md docs/rfcs/README.md
rg -n "R4|PRES-PROJ-001/002/003/004/008|auth_trimmed" spec/09-data-projection.md
rg -n "RFC-0027" docs/rfcs/README.md
```

结果：

- `spec/README.md`、`docs/rfcs/README.md`、`docs/rfcs/RFC-0027-data-projection.md` 均指向 `09-data-projection`；
- RFC index 与落点台账均含 `0027`；
- spec/09 含 R4 句、`PRES-PROJ-001/002/003/004/008` 语义表、`auth_trimmed` 全集定义。

## 5. 残余与后续

| 项 | 类型 | 处置 |
|----|------|------|
| `auth_trimmed` 当前参考实现按「裁剪集 + 类型层隐藏集」生成，Reachable 受限字段未并入 | 实现落后于规范 | 记入 RFC-0027 §12；后续实现批补齐，本批不改 Go |
| `resolveRelationTarget` 仍返回关系名占位，include 目标实体未接真实 BIR | 实现进行态 | 记入 RFC-0027 §12；不据此声称 include 键集符合性 |
| `PRES-PROJ-*`/`WIRE-*` 尚未进 `spec/06 §5.3` 命名空间表 | 文本缺口 | 批次 4.7 收口；spec/09 §5 已先固定码义 |
| GAP-PERM-2（`write_only`/`sensitive` Kernel 条款） | 文本缺口 | 仍归 `spec/02`，本批不触碰 |
| GAP-PERM-3…6（SoD、field-security 多维、org-scope、multi-company） | 文本缺口 | 未在本批范围 |
| L4 CrossCheck 的「构造保证 / 独立检查」逐项证明 | 验证缺口 | 记入 RFC-0027 §12；待 CrossCheck 批 |

## 6. 未做

- 未修改 `spec/10-target-vocabulary.md`；
- 未修改 `spec/02-kernel.md`、`spec/06-processing-and-diagnostics.md`；
- 未新增/重编号诊断码；
- 未运行 `targets.x6`、未改 golden、未 commit。
