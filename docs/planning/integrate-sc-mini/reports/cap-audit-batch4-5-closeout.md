# 能力审计 batch 4.5 closeout — Presentation Spec (X6)

- **日期**：2026-10-19
- **任务**：`tasks/capability-audit-wb-prompt-4.5.txt`（GAP-PRESENT-1…7）
- **执行者**：WorkBuddy 主会话
- **性质**：纯文本；不改 Go、不改 schema、不 regen golden、不 commit
- **编号**：RFC-0025（Presentation）；未使用 0024（target 词汇）

## 1. 必读与取证

| 材料 | 用途 |
|------|------|
| `tasks/capability-audit-rulings-workbuddy.md` | R4 口径；批次边界；诊断/编号禁令 |
| `reports/sc-mini-capability-audit-2026-10-19/CAP-PRESENT-review.md` §2、§4 | GAP-PRESENT-1…7 的最小 MUST 与 4 项 STALE |
| `internal/presentation/{spec,spec_v2,interact,layout}.go` | 结构校验、额外页、交互、布局的实际行为 |
| `internal/prespec/types.go` | 作者面字段形态与闭集注释 |
| `internal/layouttree/tree.go` | 五 mode、slot 集、`$main`、arrange、深度、PRES-051…055 |
| `schemas/presentation.spec.schema.yaml` | 序列化形状；与 Go 交叉核对 |
| `theory/INTERACTION.md` §2.3.1–2.3.3、§9.1 | 三分法与 advisory 四限制的语义来源（informative） |
| `docs/rfcs/README.md`、`spec/08 §4.2` | 序号规则与 RFC 必备章节 |

## 2. 产出

| 文件 | 说明 |
|------|------|
| `docs/rfcs/RFC-0025-presentation-spec-x6.md` | 新建 draft RFC：GAP-PRESENT-1…7 的作者面 MUST + 诊断契约；含 X6/Profile 边界、指针、STALE 登记、测试计划 |
| `docs/rfcs/README.md` | Index 增加 RFC-0025；规范落点台账增加 0025 |
| `reports/cap-audit-batch4-5-closeout.md` | 本文件 |

**未改动**：Go、schema、golden、templates `cel_types`、`spec/` 正文。

## 3. 关键裁决

1. **边界**：PS 仍在 X6，且不在 Level 1/2 Profile 符合性范围内（D-37、spec/README §2.2）。RFC-0025 是**作者面 MUST 与诊断契约**，不是 Profile 变更；阶段 B 才落 `spec/`。
2. **不重复立法**：`when` 十算子指向 RFC-0020 §6/F18；label 坐标指向 RFC-0007 §11.1 表 #3/#4/#6/#7。RFC-0025 不复制第二份清单。
3. **GAP-PRESENT-1**：交互按 Kind 三分（5/4/3）；规则绑定类写 `binding`、不写 `when`；纯呈现类固定 effect、写闭集 `when`；归业务层 Kind 一律 `PRES-023`。advisory 是标志而非第四类，四限制映射 `PRES-070…073`。
4. **GAP-PRESENT-2**：layout 两形互斥；五 mode 与 slot 集；`$main` 恰一处；深度 ≤3 且仅三 mode 可嵌套；arrange 三值；legacy position 三值。
5. **GAP-PRESENT-3/4**：`path`+`api` 成对、form-only、路由自持、派生自 Pattern form 页、独立 component；path-less 仅作 overlay，冗余 path-less MUST 诊断（复用 `PRES-001`，不开新号）。
6. **GAP-PRESENT-5/6/7**：并入 §7.1（views 作者面）、§7.5（区域 kind 选择面）、§7.4.3（component 折叠律）。
7. **STALE**：`PRES-015`、`frontend_blocks`/`PAT-REG-012`、`groups[].interaction`、`presentation_defaults` 四项只在 RFC §10.2 登记；本批不补 Go、不开新码。

## 4. 验收 grep

```sh
rg -n "0025" docs/rfcs/README.md
# 38:| [RFC-0025](RFC-0025-presentation-spec-x6.md) | ... | GAP-PRESENT-1…7 | draft |
# 78:| 0025 | draft | RFC 决策（X6 作者面；Profile 外） | ... |

rg -n "GAP-PRESENT-[1-7]" docs/rfcs/RFC-0025-presentation-spec-x6.md
# 覆盖表 + §7.1/§7.2/§7.3/§7.4/§7.5/§7.4.3 落点，共 8 行

rg -n "STALE-PRESENT-[1-4]" docs/rfcs/RFC-0025-presentation-spec-x6.md | wc -l
# 4

rg -n "PRES-015" docs/rfcs/RFC-0025-presentation-spec-x6.md
# 命中 STALE-PRESENT-1 与诊断汇总表的 absent 行

rg -n "RFC-0020|F18|RFC-0007|§11\.1" docs/rfcs/RFC-0025-presentation-spec-x6.md
# 命中 Related、§3.2 指针表、§7.2.3、Decision Record

rg -n "spec/06 §5\.3" docs/rfcs/RFC-0025-presentation-spec-x6.md
# 2 处：Spec Impact 与 Residual，均标「留给 4.7」

rg -n "Level Profile|Profile 外|D-37" docs/rfcs/RFC-0025-presentation-spec-x6.md
# 边界声明 ≥6 处
```

结果：全部命中。RFC 结构含 `Summary / Motivation / Corpus Evidence / Alternatives / Pattern vs Kernel / Normative Text / Spec Impact / Conformance Impact / Migration / Test Plan`，满足 `spec/08 §4.2`。

## 5. 残余与后续

| 项 | 类型 | 处置 |
|----|------|------|
| `spec/06 §5.3` 尚无 `PRES-*` 命名空间与码表 | 文本缺口 | **留给批次 4.7**；RFC §7.6 已固定码义与严重级 |
| 同 `(entity, kind)` 多条 path-less 视图仍静默取首条 | 实现缺口 | RFC §7.4.2 第 3 条已写 MUST；代码批次另行派发 |
| `PRES-015` 未注册且 `validateRuleBound` 不校验 form 宿主 | STALE / 实现缺口 | RFC §10.2 登记；不写入现行 MUST |
| `render_touches.frontend_blocks` / `PAT-REG-012` 未迁移 | STALE | RFC §10.2 登记；父项目以 PS `layout` 替代 |
| RFC-0011 §4.2/§5.4 的 `groups[].interaction` 作者形 | STALE / 文档勘误 | RFC §10.3 给出勘误指针；本批不改 RFC-0011 |
| `presentation_defaults` loader 未实现 | STALE / 未立法提案 | RFC §10.2 登记；作者不可声明 |
| `presentation.x6` manifest `tests: []` | 覆盖缺口 | RFC §11 给出 T1–T42 用例清单；补 manifest 属后续批 |
| 其它域报告曾建议 RFC-0025（KERN 系统列、分层符合性） | 编号争用 | RFC §12 第 5 条登记；后续域另取号 |

## 6. 边界确认

- 未改 `templates/*/target.yaml` 的 `cel_types`。
- 未开新诊断号；`PRES-001` / `PRES-002` 等均为既有码。
- 未运行 `targets.x6` 全量，未 regen，未 commit。
- 未与 RFC-0024（target 词汇）、RFC-0027（Data Projection）撞主题。
- `docs/rfcs/README.md` 中 0007/0027 的相关行是进入本批前工作区已有的未提交改动；本批未回退、未改写，只追加 0025 的 Index 与台账行。
