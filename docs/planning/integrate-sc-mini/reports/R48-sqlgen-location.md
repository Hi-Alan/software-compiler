# R48 — sqlgen 两条 fail-closed 诊断补 location

批次：`r48-sqlgen-location`　分支：`integrate/sc-mini`　基线：`HEAD=a693449`

## 1. 问题

analytics 生成器里两条 fail-closed 诊断**可断言但不可定位**：`PRES-064`（per 与兄弟 measure 并存）、
`PRES-066`（duration 与兄弟 measure 并存）的 `diagnostic.Diagnostic.Location` 恒为空串。
调用方拿得到注册码（可 switch），却不知道该去 spec 的哪一处修。

## 2. 取证（调用链与既有范式）

- `internal/analytics/sqlgen.go:626`（HEAD 锚点）`func unloweredRefusal(code, message string) error`
  内部 `pres(code, "", message)`（`:627`）——第二参即 location，**现为空串**。
- 两个调用点：`internal/analytics/sqlgen.go:573` → `PRES-064`；`:593` → `PRES-066`。
  两者都在 `func (b *sqlBuilder) build(q *QueryIR) error`（`:557`）内，判据是
  `len(q.Measure) != 1`（per/duration 独占语句，不能与兄弟 measure 共享）。
- `func GenerateSQL(res *CompileResult, vocab SQLVocabulary)` 在 `internal/analytics/sqlgen.go:312`；
  location 不需要加签名参数——`build` 已持有 `q *QueryIR`。
- `pres` 定义于 `internal/analytics/validate.go:692`，将 `Location` 原样写入 `diagnostic.Diagnostic`。

### location 取值范式（照抄校验期诊断，未自创路径语法）

校验期 measure 诊断的路径由两段拼成，均在 `internal/analytics/validate.go`：

- `validate.go:50`　`path := "queries[" + q.ID + "]"`（`q.ID` 为空时才退化为 `queries[N]` 下标，`:52`）
- `validate.go:409`　`mpath := path + ".measures[" + m.Name + "]"`

叶节点按码取字段：`PRES-064` 用 `path+".per"`（`validate.go:576/585`），
`PRES-066` 的 duration 块基址是 `dpath := path + ".duration"`（`validate.go:492`）。

故本批两条诊断的 location 形态 = `queries[<id>].measures[<name>].per` /
`queries[<id>].measures[<name>].duration`，与校验期同码诊断指向同一文档位置。

### CompileResult 是否已携带 measure 的 spec 位置

**没有**。`MeasureIR`（`internal/analytics/compile.go:173`）与 `QueryIR`（`compile.go:23`）都不带路径字段；
`QueryIR` 只带 `ID`，而 `compile.go:369` 里 `ID: q.ID` 说明它就是 spec 里声明的 id（非合成下标）。
装配点在同包 `compile.go:450` 的 `MeasureIR{...}` 字面量——本批无需改它：生成器可从
`q.ID` + `m.Name` 就地重建路径（见下）。任务提示的 `internal/compile` 是整规格编译器，与本路径无关。

## 3. 改动（唯一可改域内）

### `internal/analytics/sqlgen.go`

| 位置 | 改动 |
|---|---|
| `build` per 分支（原 `:573`） | `unloweredRefusal("PRES-064", measureSpecPath(q, m)+".per", ...)` |
| `build` duration 分支（原 `:593`） | `unloweredRefusal("PRES-066", measureSpecPath(q, m)+".duration", ...)` |
| `unloweredRefusal`（原 `:626`） | 签名 `code, message` → `code, location, message`；`pres(code, location, message)` |
| 新增 `measureSpecPath` | `func measureSpecPath(q *QueryIR, m MeasureIR) string { return "queries[" + q.ID + "].measures[" + m.Name + "]" }` |

`measureSpecPath` 的 doc 明确注明其语法来自 `validate.go:50` / `:409`，**不新增**第二套路径语法；
空 id 不会到达此处（`generateQuery` 的 `safeQueryID` 先于 `build` 拦截）。

### `internal/analytics/sqlgen_test.go`

| 位置（HEAD 锚点） | 改动 |
|---|---|
| 用例表结构（`:707-708`） | 新增字段 `location string`（并加注释：**精确**断言，不接受任意路径） |
| per 用例（`:719`） | 期望 location `queries[per_plus_count].measures[n].per` |
| 表驱动断言（`:742`） | `refusalCarriesCode(err, tc.code)` → `refusalCarriesCode(err, tc.code, tc.location)` |
| `refusalCarriesCode`（`:761`） | 签名加 `location string`；**location 为空直接返回 false**，命中条件 `d.Code == code && d.Location == location` |
| `TestDurationBesideASiblingFailsClosed`（`:1307`） | 期望 location `queries[decision_days].measures[decision_days].duration` |

既有断言（码 + 散文片段）**均未删除或放宽**，仅在其上增加 location 的精确断言。

## 4. E1 受控实验

对 `internal/analytics/sqlgen.go` 的 PRES-064 传入 location 做临时扰动，跑
`go test ./internal/analytics -run TestUnloweredShapesAreRefusedNotSilentlyDropped -count=1`。

### E1b — 空 location（复现原缺陷）

把传入 location 改为 `""`：

```
--- FAIL: TestUnloweredShapesAreRefusedNotSilentlyDropped (0.00s)
    --- FAIL: TestUnloweredShapesAreRefusedNotSilentlyDropped/per_beside_another_measure (0.00s)
        sqlgen_test.go:752: refusal for per beside another measure must carry the registered code PRES-064 at location "queries[per_plus_count].measures[n].per" (an empty location is unlocatable), got: query per_plus_count: PRES-064: measure n declares per "customer" beside 1 other measure(s); a per-reference average owns its statement and cannot share one
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.456s
```

→ 证明「非空」这一半真的在断言里：原缺陷形态现在会变红。

### E1a — 非空但错的 location

把叶节点改为 `.perTYPO`：

```
--- FAIL: TestUnloweredShapesAreRefusedNotSilentlyDropped (0.00s)
    --- FAIL: TestUnloweredShapesAreRefusedNotSilentlyDropped/per_beside_another_measure (0.00s)
        sqlgen_test.go:752: refusal for per beside another measure must carry the registered code PRES-064 at location "queries[per_plus_count].measures[n].per" (an empty location is unlocatable), got: query per_plus_count: PRES-064 at queries[per_plus_count].measures[n].perTYPO: measure n declares per "customer" beside 1 other measure(s); a per-reference average owns its statement and cannot share one
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.456s
```

→ 证明断言做的是**精确等值**（不是只看到「非空」），且 location 确实进入了渲染后的
`diagnostic`（`PRES-064 at queries[...].perTYPO`）。实验后已还原为正确值，`grep E1a|E1b|perTYPO` 无残留。

## 5. 低成本回归（`regress.sh`）

```
[build] scc -> /tmp/scc-regress/integrate-sc-mini-501/scc (reused if sources unchanged)
[test] running 2 package(s) with -count=1 ...
  PASS  ./internal/analytics
  PASS  ./internal/diagnostic
[conformance] analytics.x6 ...
  PASS  conformance analytics.x6
```

conformance 日志尾部摘要（验收硬指标）：

```
  extension: analytics.x6
  T0 compiler: 133 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
```

**计数 = 133，与基线一致**；无 golden 变化，未改任何 golden。

## 6. 影响面 / 未完成项

- 影响面：仅两条诊断的 `Location` 从空串变为 measure 的 spec 路径；码、severity、message
  一律未动，故所有只断言「码 + 散文」的既有消费方不受影响（它们是子集断言）。
- 未完成项：**无**。跨域门槛未触发（无需改 `internal/diagnostic/**`、`internal/conformance/**`、
  `cmd/**`、golden）。
- 备注：`git diff --stat` 另显示 `docs/planning/integrate-sc-mini/PROGRESS.md`、
  `internal/conformance/targetlayer.go` 有改动——那是兄弟会话（r48-*）在途工作，**非本批产物**，本批未触碰。
