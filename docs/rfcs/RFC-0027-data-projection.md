# RFC-0027: Data Projection（L1–L4）与授权分拣

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-10-19 |
| **Task** | 能力审计批次 4.4（`capability-audit-wb-prompt-4.4`） |
| **Normative landing** | [spec/09-data-projection.md](../../spec/09-data-projection.md) |
| **Closes** | `GAP-PERM-1`（Data Projection 四层无 spec 正文） |
| **Related** | [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §3/§7；[CAP-PERM-review](../../docs/planning/integrate-sc-mini/reports/sc-mini-capability-audit-2026-10-19/CAP-PERM-review.md) |
| **Numbering note** | 本 RFC 使用 `0027`；`spec/10` 已被 target 词汇占用，本批不占用 `spec/10`，新章为 `spec/09` |

## 1. Summary

把 Data Projection（DP）的 L1–L4 从 `ADR-0001` 的决策记录与 `internal/projection` 的实现事实，收编为一份规范正文：[spec/09-data-projection.md](../../spec/09-data-projection.md)。内容覆盖视图读写投影、实体闭集聚合、请求面闭集、线缆形状、D1/D2 授权分拣、`auth_trimmed` 语义、诊断与 R4 的声明-执行边界。

本章不新增 Kernel 概念，不改变 BIR 序列化；它把「编译器已经产出、但只有代码单一真值」的读契约变成可审计的规范条款。

## 2. Normative landing

**已落地，见 [spec/09-data-projection.md](../../spec/09-data-projection.md)。** 本节不再构成第二份 MUST；RFC 保留决策档案与迁移/验证计划。

## 3. Motivation

`CAP-PERM-review` 的 blocking 结论是：L1 `field_readable`/D1 restricted 判定、L2 `ListKeys`/`GetKeys`/`AggregateViews`、D2 角色交集（Unknown≠Empty）、`AuthTrimmed`、L3 请求面可见性排除、`PRES-PROJ-001/002/003/004/008`，**作者可经 readable_by 与呈现声明触发，但 `spec/` 无「数据投影」章**。唯一事实来源是 `ADR-0001`（决策记录，不是 `spec/README §1.1` 权威链内的规范正文）、planning 报告与 Go 代码。产物真值由代码单方面决定，符合性无法声称。

同时，ADR-0001 中已经裁决但尚未正文化的约束包括：

- 四层职责与两段编译（L1–L3 在 Lower 前，L4 在 Lower 后且不回流）；
- L2 由 L1 派生、方向不可逆；L2 是 Wire 读侧的唯一来源；
- 角色语义以父项目为准：受限字段「编译期裁剪」与「运行时过滤」二选一，不许两套口径；
- `write_only` / `sensitive` 是类型层，与 `readable_by` 授权层叠加而非替代；
- 卫星常量键无条件进入响应、不参与授权分拣；
- L4 的包隔离与「模板只读 L4」。

这些约束在本批之前没有规范落点，因此本 RFC 的动机是**把已裁决事实写成可判定条款**，而不是重新设计 DP。

## 4. Decision record absorbed from ADR-0001

| ADR-0001 决策 | 内容 | spec/09 落点 |
|---------------|------|-------------|
| D-dp-1 | L1 = 每视图读写投影 = 消费集 ∩ 授权；读写分开 | §2.1、§4.1 |
| D-dp-2 | L2 = 每实体聚合（`ListKeys`/`GetKeys`/`AuthTrimmed`/`FieldAuthorizations`） | §2.2、§4.5、§4.6 |
| D-dp-3 | L3 = 请求限定闭集（filter/sort/pagination） | §2.3、§4.7 |
| D-dp-4 | L4 = 线缆形状（method/path/response/stats/block） | §2.4、§4.8 |
| D-dp-5 | 两段编译；L4 只读、不回流 Lower | §4.1、§4.8 |
| D-dp-6 | 产物 `data.projection.yaml` 三段：`views`/`entities`/`wire` | §3 |
| D-dp-7 | DP 语义只在 DP 层；lowering 只消费；L2 是 Wire 唯一来源 | §4.1 |
| D-dp-8 | 角色语义以父项目为准；类型层与授权层叠加 | §4.3、§4.4 |
| D-dp-9 | 分析轨独立声明消费集合，共用授权分拣 | §4.7 末段 |
| D-dp-10 | V1 两层可见性（`write_only`/`sensitive`） | §4.4、§4.5 |
| D-dp-11 | V7 卫星常量键无条件输出、不参与授权分拣 | §2.2 |
| D-wire-1 | `internal/projection/wire` 分包；lower 不依赖 Wire | §2.4、§4.8 |
| D-wire-2 | CrossCheck 逐项证明；不得要求 writable-only 读回预填 | §4.8 |
| D-wire-3 | WIRE 码族前缀作为 DP 子段 | §5 |
| D-wire-4 | 模板只读 L4 | §2.4、§4.8 |

### 4.1 四层与两段编译

```
Presentation Spec 消费集 ─┐
Capability IR 授权声明 ───┼─> L1 视图投影 ─> L2 实体聚合 ─> L3 请求面
                          │                                   │
                          │                                   v
                          │                                 Lower
                          │                                   │
                          └──────────────> L4 线缆形状 <──────┘
                                              （只读，不回流）
```

硬约束只有两条：DP 语义只在 DP 层；L2 是 L4 读侧的唯一来源。下面的条款都可由这两条推出。

### 4.2 D1 / D2 / `auth_trimmed` 的三句话

1. **D1**：有非空 `readable_by` 的字段才受限；只有写授权不构成读限制；记录级授权不进入字段集。
2. **D2**：有角色表且交集非空 = Reachable（保留 + 运行时过滤）；有角色表且交集为空 = Unreachable（裁剪）；无角色表 = Unknown（仍裁剪，但不得声称角色不存在）——Unknown ≠ Empty。
3. **`auth_trimmed`**：必须记录「永不暴露」与「保留但需运行时过滤」两类字段的并集；只记被裁集不足以让读者知道运行时还需过滤谁。

### 4.3 R4 的边界

R4 把「假执行」与「声明未执行」分开：前者 error，后者允许声明 + warning。DP 只依据**已执行**的规则裁剪或放行；声明未执行的能力不得被 DP 假执行为裁剪，也不得被假执行为放行。该句已写入 spec/09 §4.9。

## 5. Corpus evidence

本 RFC 不是 Kernel/Pattern 的语料扩充，不以行业语料作为立法依据；因此不声称语料完备，也不把语料证据列为 MUST 的来源。

| 证据 | 类型 | 强度 | 用途 |
|------|------|------|------|
| sc-mini 的 Data Projection 实现与被整合机制 | 代码事实 | `observation` | 说明 L1–L4 的来源与已投产形态 |
| `ADR-0001` §3/§7 | 决策记录 | — | 记录 owner 已裁决的四层、两段编译、V1/V7 |
| `CAP-PERM-review` | 静态审计 | `single`（单仓取证） | 证明当前 `spec/` 无 DP 正文、符合性无法声称 |
| `theory/DATA-PROJECTION.md` | 设计论述 | Informative | 仅作旁证，不单独支撑规范扩展 |

## 6. Alternatives

| 方案 | 优点 | 缺点 | 结论 |
|------|------|------|------|
| **A. 新章 `spec/09` + 本 RFC（采纳）** | 四层有独立落点；不挤压 Kernel/Pattern；编号避开 `spec/10`；可独立演进 L3/L4 | 新增一章，需索引与诊断命名空间配套 | 采纳 |
| B. 并入 `spec/06` 处理与诊断 | 复用现有阶段章节 | DP 是数据契约，不是 Pass 机制；会把 L1–L4 与诊断/确定性混在一起 | 拒绝 |
| C. 只保留 ADR-0001 | 零新增文本 | ADR 不在权威链；符合性仍无法声称，GAP 原样保留 | 拒绝 |
| D. 并入 `spec/05` Action/Capability | 靠近能力声明 | DP 是读侧数据切片，与动作/副作用正交；会误导读者把 DP 当能力语义 | 拒绝 |
| E. 拆成 Kernel 新章 | 形式统一 | DP 不新增 BIR 概念，不是 Kernel；会破坏 Kernel 概念数纪律 | 拒绝 |

## 7. Pattern vs Kernel

DP **既不进 Kernel，也不作为 Pattern**：

- **不进 Kernel**：Kernel 的最小元模型是 Entity/Field/Relation/Constraint。DP 是编译期派生契约，不增加作者书写的 BIR 结构；L1–L4 全部由既有声明推导，删除 DP 不会改变 BIR 的良构条件。
- **不作为 Pattern**：Pattern 是可参数化、可复用的业务模式；DP 是跨 Pattern 的编译器投影层，任何 Pattern 的展开结果都要经过它。把 DP 做成 Pattern 会让「每个业务模式自带一套投影代数」，产生多个真值源。
- **落点**：独立规范章 `spec/09`，与 `spec/10` target 词汇平级。

## 8. Spec impact

- 新增 [spec/09-data-projection.md](../../spec/09-data-projection.md)；
- [spec/README.md](../../spec/README.md) §2.1 规范性材料表增加一行；
- [docs/rfcs/README.md](README.md) 增加 RFC-0027 索引与规范落点台账行；
- **不改** [spec/10-target-vocabulary.md](../../spec/10-target-vocabulary.md)；`spec/10` 的编号与 target 词汇归属保持不变；
- **不改** `spec/02-kernel.md`：`write_only`/`sensitive` 的作者面条款仍属 `GAP-PERM-2`，本批只写 DP 后果；
- `spec/06 §5.3` 的 `PRES-PROJ-*`/`WIRE-*` 命名空间登记仍待批次 4.7；本章先固定码义。

## 9. Conformance impact

- **不新增 Level 1/2 的符合性 MUST。** Level 1 排除 Presentation Spec 与 Permission；Level 2 排除 Presentation Spec 与 field-security。DP 只是参考实现已经产出的编译期契约。
- **Level 3 候选**：数据/分析族纳入时，可把 `DP-CONF-001…004` 作为该族的门。
- 任何**声称支持 DP** 的实现，一旦产出四层契约，MUST 满足本章；声明了未执行的层 MUST 以 warning 可见，且 MUST NOT 声称该层符合。

## 10. Migration

- **BIR 无迁移**：本章不新增/删除 BIR 字段，不改变序列化版本。
- **产物形状**：`views`/`entities`/`wire` 三段成为规范形状；已有实现若缺少某段，须显式声明该层未执行，而不是静默省略。
- **`auth_trimmed` 语义收口**：本章要求记录「永久隐藏 ∪ 运行时受限」全集。当前参考实现若只记录裁剪集，属于实现落后于规范，须在实现批补齐；本批不改 Go。
- **诊断编号**：`PRES-PROJ-001/002/003/004/008` 的语义以本章为准；`005/006/007` 保持既有占用/保留，不得挪用。

## 11. Test plan

| 目标 | 用例 |
|------|------|
| 四层产物 | golden 中 `data.projection.yaml` 同时含 `views`/`entities`/`wire` 三段，键集稳定排序 |
| L1 裁剪 | PS 消费 Unreachable 字段 → `PRES-PROJ-001` error；消费 Unknown 字段 → 裁剪 + `PRES-PROJ-001`，但无角色存在性 warning |
| D2 可达 | 有角色表且交集非空 → 字段保留、`PRES-PROJ-008` warning、`field_authorizations` 带匹配角色 |
| AuthTrimmed | 类型层隐藏 + 裁剪 + Reachable 三类字段同时出现时，`auth_trimmed` 为三者并集 |
| L2 闭集 | `list_keys`/`get_keys` 只来自 L1 granted；不得出现全字段或资源形状回读 |
| L3 闭集 | 未知搜索/排序字段 → `WIRE-007`；类型层隐藏/裁剪/computed 字段不得进入 |
| L4 单向 | `go list -deps` 证明 `internal/lower` 不依赖 `internal/projection/wire`；Wire 调用后输入 IR 深度快照不变 |
| 模板只读 | 生成物的路径/键集来自 L4；模板中无自行拼接路径的分支 |
| R4 | 声明未执行层 → warning 可见；实现不得以「已裁剪」宣称该层已执行 |

## 12. Open items / residuals

- **实现缺口（本章不修）**：
  - `internal/projection` 的 `auth_trimmed` 当前按裁剪集 + 类型层隐藏集生成；Reachable 受限字段未并入，需按 §4.5 补齐；
  - include 的 `resolveRelationTarget` 仍返回关系名占位（`TODO: wire with real BIR during compiler integration`），include 目标实体解析未接通，影响 L1/L2 include 键集的取证强度；
  - L4 CrossCheck 的逐项「构造保证 / 独立检查」证明仍待 CrossCheck 批。
- **文本缺口（其他 GAP）**：`GAP-PERM-2`（`write_only`/`sensitive` Kernel 条款）、`GAP-PERM-3`（SoD）、`GAP-PERM-4`（field-security 多维）、`GAP-PERM-5`（org-scope 谓词）、`GAP-PERM-6`（multi-company）。
- **命名空间**：`spec/06 §5.3` 的 `PRES-PROJ-*`/`WIRE-*` 登记归批次 4.7。
- **Profile**：DP 纳入 Level 3 的时点与门槛未定，本 RFC 不代裁。

## 13. Traceability

| 主题 | 链接 |
|------|------|
| 规范正文 | [spec/09-data-projection.md](../../spec/09-data-projection.md) |
| 决策来源 | [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) §3（D-dp-1…11）、§7（D-wire-1…4） |
| 审计取证 | [CAP-PERM-review](../../docs/planning/integrate-sc-mini/reports/sc-mini-capability-audit-2026-10-19/CAP-PERM-review.md) |
| 参考实现 | `internal/projection/{projection,entities,roles,requests,baseline,psdriven,reporting}.go`、`internal/projection/wire/{wire,actions,blocks}.go` |
| 旁证 | [theory/DATA-PROJECTION.md](../../theory/DATA-PROJECTION.md)、[RFC-0018](RFC-0018-reporting-metrics-breakdown.md) §10 |
