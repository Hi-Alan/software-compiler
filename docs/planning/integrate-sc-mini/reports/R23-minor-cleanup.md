# R23-minor 清账报告（两项）

> 本批派发两项「已登记很久的欠账」。派发前核实结论：**项 1 的前提已过期（实际已修复），项 2 真实存在并已修**。
> ⛔ 未提交（未 `git add` / 未 `git commit`），改动留工作区。

---

## 项 1：`cmd/scc/main.go` help 文本漂移 —— **实际已修复，本批未改**

### 派发前提（二手信息）
> help 文本仍写 `v1` 是默认管线，而实际默认已是 v2；待修位置约在 `cmd/scc/main.go:244`。

### 复核结果：前提不成立（反证）
- `cmd/scc/main.go:33`：`pipeline := compile.PipelineV2`（默认确为 v2，这一点与派发一致）。
- `cmd/scc/main.go:244`（**Read 原文**）：
  ```
    --pipeline  Compiler pipeline: v2 (default; S3a/S3b batches: CapIR →
                internal/lower → internal/tir2, writes the .v2 IR artifacts
                and renders the requested targets via templates/*.v2 —
                laravel backend and vue-tdesign frontend) or v1
                (full compile + render)
  ```
  help 文本**已经**写 `v2 (default; …)`，与 `:33` 一致，**无矛盾**。
- 溯源：`docs/planning/integrate-sc-mini/reports/R18-v2-ps-gate.md:86-95` 明载
  「`--pipeline` help 文本原写 `v1 (default, full compile + render)`，与 `main.go:33` …矛盾 ⇒ **已改为以 v2 为默认**」。
  ⇒ 该欠账在 **R18** 批已清掉，本批的派发来自未同步的待办表。

### 结论
- ⛔ **未改任何代码**（help 文本已正确，任何「顺手改」都会引入无谓 diff）。
- 待办表腐化证据：`docs/planning/integrate-sc-mini/PROGRESS.md:136` 与 `:1408` 仍把此项列为未完成，
  内容与 `main.go:244` 现文矛盾 ⇒ 该表条目已过期（本批不在我的文件归属内，未动 PROGRESS.md）。
- 是否与派发描述一致：**不一致**。实际状态 =「已修复」；派发描述 =「待修」。

---

## 项 2：`docs/patterns/i18n.md` 悬空链接 —— **真实存在，已修**

### 位置
`docs/patterns/i18n.md:43`

### 改前原文
```
每实体集中 JSON、每字段 JSON、翻译表等都是实现候选；集中 JSON 不构成约束或默认实现。候选比较见 [RFC-0007 §4 A.1](../rfcs/RFC-0007-i18n-localization.md)。不同实现须满足同一份语义契约，……
```

### 改后原文
```
……候选比较见 [RFC-0007 §11.6](../rfcs/RFC-0007-i18n-localization.md)。不同实现须满足同一份语义契约，……
```
（仅把链接**文字**中的 `§4 A.1` 改为 `§11.6`；链接路径 `../rfcs/RFC-0007-i18n-localization.md` 及全句其余部分不变。）

### 依据（改法由 RFC 自行指定）
- `docs/rfcs/RFC-0007-i18n-localization.md:394` 存在真实锚点：`### 11.6 动态轨：物理实现候选比较与选择`。
- 同文件 `:396` 自注：「`docs/patterns/i18n.md` §3.2 写『候选比较见 RFC-0007 §4 A.1』——该锚点在本 RFC 原稿中不存在（悬空引用），**本节即其应指向的位置**（修链接需改 `docs/patterns/i18n.md`…）」。
- 格式一致性：`docs/patterns/i18n.md` 内其它链接（`:4 / :16 / :20 / :28 / :37 / :62 / :86 / :92-96`）**均为 `[文字](路径)`、无 `#fragment`、§ 号写在链接文字里**。故本处只改 § 号，不自创 anchor 风格,与同文件一致。

### 验证方式与结果
- `git diff -- docs/patterns/i18n.md`：单行改动（`- …§4 A.1…` / `+ …§11.6…`），已确认。
- `go build ./cmd/scc`：`BUILD_OK`（exit 0）。

### 是否与派发描述一致
**一致**。派发的行号 `:43`、原文引用、目标锚点 `§11.6`（约 `:394`）、改法均由复核逐字命中。

---

## 验证汇总
| 项 | 改动 | 验证 | 结果 |
|---|---|---|---|
| 1 | 无（前提已过期） | Grep/Read 复核 + R18 报告溯源 | 已修复，跳过 |
| 2 | `docs/patterns/i18n.md:43` 一行 | `git diff` + `go build ./cmd/scc` | 通过（BUILD_OK） |

- 未跑 conformance（本批不涉及）。
- 未跑 `go test ./cmd/scc`：项 1 未改代码/文案，help 文本无变化 ⇒ 无测试受影响（`cmd/scc` 下亦未见断言 help 文本的测试）。

## 文件清单（工作区，未提交）
- `docs/patterns/i18n.md` —— 修改（项 2，1 行）
- `docs/planning/integrate-sc-mini/reports/R23-minor-cleanup.md` —— 新增（本报告）
