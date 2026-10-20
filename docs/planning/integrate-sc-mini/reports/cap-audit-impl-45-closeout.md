# 能力审计 · impl-45 closeout（CONF-REL-02 lower 残余：`onDeleteClosedSet` 四值）

- **日期**：2026-10-20
- **批次**：波次 7 / impl-45（M 面，lower 行为）
- **依据**：`spec/02-kernel.md` §2.5.1（`on_delete` 闭集 = `restrict|set_null|cascade|reparent`，
  `KERN-REL-006`）；`internal/bir/validate.go:47`（`allowedOnDelete` 四值）；
  `reports/cap-audit-impl-41-closeout.md` §8 残余 1–2；
  `reports/cap-audit-index-reconciliation-2026-10-19.md` §9 末条
- **范围**：`internal/lower/lower.go` 的 `onDeleteClosedSet` 与两处错误文本；
  新增 `internal/lower/relation_facts_test.go`。未 regen golden（无需）、未开诊断号、
  未 commit、未写 memory

## 1. 缺口事实（改动前）

| 位置 | 改动前 | 后果 |
|------|--------|------|
| `internal/lower/lower.go:329` | `onDeleteClosedSet` 只有 `"" / restrict / set_null / cascade` | 自引用边声明 `on_delete: reparent` 已过 BIR（`KERN-REL-001` 与 `KERN-REL-006` 都放行），却在 lower 以 `KERN-008` 文本被拒 |
| `internal/lower/lower.go:343,356` | 错误文本写「closed set (restrict\|set_null\|cascade)」 | 文本本身是作者唯一能读到的闭集说明，三值文本会把人导回错误登记 |
| BIR ↔ lower | 声明面四值、后半防御三值 | 同一条 MUST 的第二份真值（`CONF-REL-02` 的原始形态） |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 闭集 | `internal/lower/lower.go:327-337` | `onDeleteClosedSet` 加 `reparent`，与 `allowedOnDelete` 等值；注释写明「reparent 仅运行时投影、无 FK 子句可表达，但它是合法声明面词汇，后半不得收窄」，并指向 §2.5.1 / `KERN-REL-006` |
| 错误文本 | `internal/lower/lower.go:349,362` | 两处（Relation 边、reference Field 边）同步为 `restrict\|set_null\|cascade\|reparent` |
| 单测 | `internal/lower/relation_facts_test.go` | ① 两条载体（`relations[]`、`fields[]` reference）各自声明自引用 `reparent` → `validateRelationFacts` 返回 nil；② 第五值 `orphan` 在两条载体上仍被拒，且错误文本同时含 `orphan`、`restrict\|set_null\|cascade\|reparent`、`KERN-008` |

选择写在 lower 而非 BIR 的理由：BIR 已在 `validateEdgeVocabulary` 判过闭集
（`KERN-REL-005/006`），lower 这一层是「输入可能是 CapIR」的后半防御
（impl-41 §8 残余 2）；两层判同一个四值集才不产生第二份真值，但不必删掉后半。

## 3. 验证

```
# 模块缓存在沙箱临时目录时联网超时 ⇒ 指向本机缓存并离线
$ GOMODCACHE=/Users/edo/go/pkg/mod GOFLAGS=-mod=mod GOPROXY=off \
    go test ./internal/lower/... ./internal/bir/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/lower	0.978s
ok  	github.com/Alan/SoftwareCompiler/internal/bir	0.555s
```

未 regen 任何 golden：闭集是放宽（新接受的只有此前必失败的输入），既有正例产物不变。

## 4. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | `internal/render/v2/context_fragments.go:84` 的 `onDeleteValues` 仍是三值，`checkOnDelete("reparent")` 有意返回错误（同文件注释：reparent 无 FK 子句可渲染；`pipeline_test.go:282-293` 钉住该行为）。⇒ **门控后的**自引用 reference 字段若显式写 `reparent`，lower 现在放行，但 v2 渲染会以「outside the known set」失败 | 投影决策：把 reparent 投影成空子句＝静默丢约束，需要 owner 裁；tree pattern 路径不受影响（`lower.go:681-688` 只把 restrict/cascade 映到父边 FK，policy 走 `DeleteBehavior`） |
| R2 | 无 tree pattern 的普通自引用边即使投影成功，运行时也没有 reparent 语义的执行者（`tir.Relation.DeleteBehavior` 仅在 `SelfTree` 时被填写） | tree/runtime 面 |

（既有注释「bir validate 不判闭集」随本批一并改为「BIR 判文档面、lower 判 CapIR 侧」——
那句在 impl-41 之后已过期，且与本批新增段落直接相邻。）

## 5. 自评

- 只碰闭集一行、两处错误文本、一个新增测试文件；`validateRelationFacts` 的判定结构未动。
- `CONF-REL-02` 的 last mile（lower 三值）已消除；R1 是**下一层**的投影缺口，
  与本条同源但判据不同（BIR/lower 判「词汇是否合法」，render 判「本条边能否渲染」），
  因此不并入本条闭合判据，也不在此静默放宽。
