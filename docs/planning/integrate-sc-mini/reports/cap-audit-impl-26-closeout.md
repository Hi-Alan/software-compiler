# 能力审计 · impl-26 closeout（GAP-INFRA-2 · Profile 码位表去重）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-2 / impl-26（选项 A，M 面中的文档子集）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) GAP-INFRA-2 推荐 **A**；
  `spec/06` §5.3.1（语义归属）、§5.3.3 N7（条件表只保留一份）、§5.3.5（PROC 码表）；
  `spec/02` §5、`spec/03` §5（KERN / PAT 条件表）
- **先例**：[`cap-audit-impl-11-closeout.md`](cap-audit-impl-11-closeout.md)（Profile 去重改指针）

## 1. 事实基线（只读核对）

| 项 | 结论 | 证据 |
|----|------|------|
| §5.3 是唯一 normative | 命名空间、子段词表、状态语义的唯一规范来源；归属章节承载 Condition | `spec/06-processing-and-diagnostics.md:94-122` |
| N7 | 每个码族的 Condition 表 SHOULD 只保留一份；多份并存 MUST NOT 冲突，冲突以归属章节为准 | `spec/06-processing-and-diagnostics.md:171` |
| Profile 旧表 | 16 行 `Code/Severity/Condition`，与 `spec/02` §5、`spec/03` §5、`spec/06` §5.3.5 三处重复 | `spec/level-1-profile.md:172-191`（改前） |
| 已存在漂移 | ① Profile 未列 `PROC-002/003`；② `PROC-004` 缺「多个 YAML document」；③ `KERN-005` 多出「或重复」 | 见下表逐行 diff |

## 2. 逐行 diff（旧表 16 行）

| 旧表行 | 归属章节（唯一 Condition） | 判定 | 处置 |
|--------|---------------------------|------|------|
| `PROC-001` | `spec/06` §5.3.5 | 同义 | 删；由指针覆盖 |
| `PROC-004` | `spec/06` §5.3.5 | **漂移**：旧表缺「多个 YAML document」 | 删；归属章节为准 |
| `KERN-001`…`KERN-004` | `spec/02` §5 | 同义 | 删；由指针覆盖 |
| `KERN-005` | `spec/02` §5 / `codes.go:59` | **漂移**：旧表「非法或重复」vs「引用不存在的 field」 | 删表；§4.4 的「或重复」作为残余单列（§5） |
| `KERN-006`…`KERN-009` | `spec/02` §5 | 同义 | 删；由指针覆盖 |
| `KERN-010` | `spec/02` §5 + 本 Profile §4.3 | **Level 特有**（Level 1 基数） | 保留为一条补充 |
| `KERN-011` | `spec/02` §5 + 本 Profile §4.3 | 同义 | 删；由指针覆盖 |
| `PAT-001`、`PAT-002` | `spec/03` §5 | 同义（`PAT-002` 另见 §3.1 实例良构性） | 删；由指针覆盖 |
| `PAT-003` | `spec/03` §5 + 本 Profile | **Level 特有**（`crud` fields 前置已由 `KERN-007` 覆盖） | 保留 Level 注记，Condition 主体回指针 |
| `PROC-002/003` | `spec/06` §5.3.5 | **旧表漏列** | 随表删除；Level 码位清单不列举（避免第二份全集） |

## 3. 交付

| 项 | 路径 | 行号 | 说明 |
|----|------|------|------|
| Profile 去重 | `spec/level-1-profile.md` §7 | 旧 `172-191` → 新 `172-182` | 16 行条件表改为：码位清单 + `MUST` 指向 §5.3.1 归属章节 + N7 说明；保留 `KERN-010`、`PAT-003` 两条 Level 补充 |
| DECISION 事实列 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` | `22` | 改为「号位纪律已由 §5.3.3 N1–N7 立法；Profile 条件表已去重改指针（impl-26）」 |
| DECISION 脚注 | 同上 | `41` | 新增 GAP-INFRA-2 收口脚注（选项 A、漂移三例、边界） |
| DECISION 下一批 | 同上 | `79` | GAP-INFRA-2 移入「已收口」；下一批建议 **GAP-INFRA-5**（STALE-INFRA-1 依赖） |
| PROGRESS | `docs/planning/integrate-sc-mini/PROGRESS.md` | `43` | 「下一步」同步至 impl-26 与 GAP-INFRA-5 |
| 本报告 | `reports/cap-audit-impl-26-closeout.md` | — | — |

## 4. 为什么没有削弱既有 MUST

- `L1-DIAG-001`（结构化诊断）原文未动：`spec/level-1-profile.md:158-170`。
- severity 的符合性判据仍指向 `spec/06` §5.3.4.1；`warning MUST 出现在编译结果及 ir/diagnostics.json` 未动。
- 旧表本身不含 MUST 模态词，只重复归属章节的 `severity` / `Condition`；新句以 `MUST 以……为准` 把同一约束落到唯一 normative 源。
- Level 1 的码位范围仍以显式清单保留；`KERN-010`（Level 1 基数）与 `PAT-003`（`crud` 前置已由 `KERN-007` 覆盖）两条 Level 特有语义逐字保留。
- 未改 `spec/06`、未改码表、未改 conformance/golden。

## 5. 残余（不在本单范围，需另裁）

1. **`KERN-005` 的「重复」**：本 Profile §4.4 `:118` 仍写「未知或重复名称报 `KERN-005` warning」，
   而 `spec/02` §5 与 `codes.go:59` 只有「引用不存在的 field」。删「或重复」会削弱一条现行
   MUST（实现目前不检测重复），保留则与归属章节冲突 ⇒ 需 owner 决定「补实现」或「改 §4.4」。
2. **Profile 码位清单的第二份全集**：新句只列 Level 1 码位、不列 Condition，不构成 N7 意义上的条件表；
   若后续增删码位，清单仍需同步（码表为逐码真值）。
3. **`PAT-002` 的「重复 Pattern 实例」**：该 Condition 在 `spec/03` §3.1 `:95` 与 §5 表之间本身存在表述差；
   本单以 §5 为指针目标，未改 `spec/03`。

## 6. 验收

```bash
# 1. Profile 不再有码位条件表
rg -n '^\| `(PROC|KERN|PAT)-' spec/level-1-profile.md
# expect: 无输出

# 2. 指针与保留条目在位
rg -n 'Level 1 涉及的诊断码位|Level 1 特有的补充|KERN-010|PAT-003' spec/level-1-profile.md
# → 172 / 179 / 181 / 182

# 3. DECISION 收口
rg -n 'GAP-INFRA-2 已收口|impl-26 收口|下一实现批' docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md
# → 41 / 22 / 79

# 4. 链接目标存在（锚点由渲染器解析）
ls spec/02-kernel.md spec/03-patterns.md spec/06-processing-and-diagnostics.md
```

`go test ./internal/conformance -run 'TestSpecMarkdownLinksResolve|TestReleaseClausesHaveCoverage'`
未能在本机执行：模块依赖（`yaml.v3`、`cel-go`、`jet`）未缓存，`proxy.golang.org` 连接超时。
本单未改 Go；链接检查仅解析文件路径，三处目标文件均存在。

## 7. 边界遵守

- 未改 Go（含码表、测试）。
- 未改 `spec/06`、`spec/02`、`spec/03`。
- 未 commit。
- 未写入 `.workbuddy/memory/**`。
- 改动仅：`spec/level-1-profile.md`、DECISION 报告、`PROGRESS.md`、本 closeout。
