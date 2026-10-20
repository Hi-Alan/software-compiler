# 能力审计 · impl-61 closeout（gin 运行时契约回归守门）

- **日期**：2026-10-20
- **批次**：波次 10 / impl-61（M 面 — 回归守门）
- **依据**：`reports/cap-audit-impl-59-closeout.md` §5 R1、`reports/cap-audit-impl-60-closeout.md` §5 R4；
  `templates/gin/target.yaml` `runtime.prepare`；`templates/gin/skeleton/scc/subject.go`
- **范围**：仓库侧新增**一个**测试文件（两个用例）、`docs/mvp/extending-targets.md` 一句。
  **未**改任何模板 / target 配方 / `verify` / 生成物 / CapIR / registry；**未** commit、**未**写 memory

## 1. 缺口事实（改动前）

`target.yaml` 写凭据表、skeleton 解凭据表，这两件事在改动前**没有任何一处被同时读到**：

| 事实 | 改动前 |
|------|--------|
| 表的形状 | `target.yaml:317-326` 的 shell heredoc，YAML 块标量里的字符串 |
| 解码结构 | `skeleton/scc/subject.go` 的 `Named`，json tag 在 Go 源码里 |
| 谁保证两者对齐 | 只有 `subject.go:41-44` 的注释与 impl-59 closeout §2 |
| impl-59 的 skeleton 单测 | fixture 是**表的副本**（`subject_test.go` 自己写一遍同形 JSON），不是从 `target.yaml` 读出来的 ⇒ 改配方（`id` → `subject_id`）它仍绿 |
| 仓库根 `go test ./...` | 不覆盖 `templates/gin/skeleton`（嵌套 module）⇒ 上一条与 impl-60 的 `db_test.go` 都没有自动执行路径 |

⇒ impl-59 修好了 tag，但**配对关系仍靠人记着**。这条缺口不是行为缺陷，是缺陷的**复发通道**：
下一个改配方的人不会先读 closeout。本批把「表的形状」与「结构的 tag」放进同一次断言。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 契约测试 | `internal/render/v2/gin_runtime_contract_test.go` | 两个用例，见 §2.1 / §2.2 |
| 文档 | `docs/mvp/extending-targets.md:69` | 一句：`runtime.prepare` 的键名就是 skeleton 解码结构体的契约，改一边要改另一边，gin 由该测试守门 |

### 2.1 `TestGinSubjectTableMatchesSkeletonNamed`

三段断言，缺一段就有一段是空话：

| # | 断言 | 守的失败形态 |
|---|------|--------------|
| 1 | 用 `go/parser` 读 `skeleton/scc/subject.go` 的 `Named`，字段 → json tag 的映射与被测结构体**双向相等**（`SubjectID`→`id`、`RoleList`→`roles`、`Recognized`→`-`） | 删 tag（impl-59 的原缺陷）、改 tag、**新增**一个可解码字段（表里没有它的键） |
| 2 | 从 `target.yaml` 的 `prepare` 里抽出 heredoc 正文 → `json.Decoder{DisallowUnknownFields}` 解成 `map[token]struct` → 每个 token 的 `id` 非空、`roles` 非空、`Recognized` 为假 | 配方改键名（静默落空）、值描成字符串而非数组（解码报错）、出现一个结构体不认识的键 |
| 3 | 一行 `{"id":…,"roles":[…],"recognized":true}` 解出来 `Recognized` 仍为假 | 有人把 `json:"-"` 去掉或换成 `"recognized"`（表可以自我认证） |

被测结构体是测试内的**替身**（`ginNamedContract`），原因是 `templates/gin/skeleton` 是嵌套 module，仓库根无法 import。
替身不是第二份真值：第 1 段断言把它和 skeleton 的 tag 钉在一起，任一侧漂移都红。
**`DisallowUnknownFields` 是刻意的**——`encoding/json` 遇到不认识的键默认静默丢弃，正是 impl-59 的缺陷机制；
在守门测试里必须把它转成错误。

### 2.2 `TestGinMigrationListIsNotEmpty`

impl-60 的账本只有在产物**带脚本**时才有意义（`//go:embed migrations/*.sql` 为空则产物构建失败，
账本再幂等也是空转）。断言两件事：`migration` overlay 渲染出 `CREATE TABLE <table>`；
`paths.migration` 落在 `<root>/migrations/*.sql`（即产物内嵌的那一套）。

### 2.3 没有做的事

- **没有**把 `go test ./...` 加进 gin `verify`：这会把 T1 检查数从 18 改到 19，历史验收报告的计数口径随之漂移
  （impl-59 §5 R1 / impl-60 §5 R4 已记为「不在本批自决」）⇒ 转 §4 R1，需要 owner 裁。
- **没有**复制 `subject_test.go` / `db_test.go` 的用例：它们测中间件与事务行为，本批测的是**配方↔结构**的配对，两者不重叠。

## 3. 证据

### 3.1 GREEN（仓库根可跑）

```console
$ cd <repo> && go test ./internal/render/v2/ -run 'GinSubjectTable|GinMigrationList' -v -count=1
=== RUN   TestGinSubjectTableMatchesSkeletonNamed
--- PASS: TestGinSubjectTableMatchesSkeletonNamed (0.00s)
=== RUN   TestGinMigrationListIsNotEmpty
--- PASS: TestGinMigrationListIsNotEmpty (0.01s)
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2	0.267s
```

### 3.2 塞垃圾 A：删掉 skeleton 的 `json:"id"` / `json:"roles"`

```console
--- FAIL: TestGinSubjectTableMatchesSkeletonNamed (0.00s)
    gin_runtime_contract_test.go:162: scc.Named's json tags drifted from the table's decode contract
         subject.go: map[Recognized:-]
         test:       map[Recognized:- RoleList:roles SubjectID:id]
         the table target.yaml writes must reach these fields
```

⇒ 绿状态**依赖** `subject.go` 的 tag 存在。恢复文件后 `git diff --stat` 为空。

### 3.3 塞垃圾 B：把 `target.yaml` 的 `"id"` 改成 `"subject_id"`（六行）

```console
          "tok-viewer": {"subject_id": "viewer", "roles": ["viewer"]},
          ...
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/render/v2	0.249s
```

⇒ 绿状态**依赖**配方与结构同名。恢复后 `git diff --stat` 为空。
两次塞垃圾分别打在配方的两侧，任一侧单独漂移都红——这是本批唯一要成立的性质。

### 3.4 全仓

```console
$ go test ./... -count=1
…ok  	github.com/Alan/SoftwareCompiler/internal/render/v2	7.177s
（30 个包行全绿：28 ok + 2 no test files）
```

> 环境备注同 impl-59 §4：本机沙箱 `GOPROXY` 不通，所有 go 命令加
> `GOMODCACHE=/Users/edo/go/pkg/mod GOPROXY=off`；与产物无关。

## 4. 残余

| # | 残余 | 归属 / 处置 |
|---|------|-------------|
| R1 | **skeleton 自身两个单测仍无自动执行路径**（`subject_test.go`、`db_test.go`；嵌套 module）。本批新增的契约测试在仓库根跑，覆盖的是「配方↔tag」；中间件行为与事务边界仍只在 `cd templates/gin/skeleton && go test ./scc/...` 下可验 | **需 owner 裁**：给 gin `verify` 加 `go test ./...` 会把 T1 18→19，历史报告计数口径漂移；替代方案是给 verify 增一个**只跑单测**的命名检查（同样 +1）或接受 18 不变、只在批次报告里留手工命令 |
| R2 | 替身结构体只钉**字段名 + tag**：skeleton 若给字段改名（`SubjectID`→`ID`）而 tag 不变，第 1 段红、但若同时改替身则绿——`ID()`/`Roles()` 的行为仍由 skeleton 自己的单测守 | 可接受；两处测试职责分离 |
| R3 | `TestGinMigrationListIsNotEmpty` 渲染的是**单个模板 + 合成实体**，不是整条编译：不证明产物里 DDL 与 saved_views 两个脚本**同时**存在且文件名有序 | impl-60 §3.2 手工实跑已证；全链断言的落点是 conformance（R5） |
| R4 | 表与 `runtime.auth.roles` 未对账：auth 引用 `{token_x}` 变量、变量由 `prepare` 的 `save_output` 打印，若某行从表里删掉而 auth 仍引用，该角色会**静默匿名**（与本批守的缺陷同族） | 记录在案：属同一「配方自洽」家族，本批未做；若下一批再动 gin 运行时，这是第一顺位 |
| R5 | 无 conformance T2 场景走完「`prepare` → 鉴权 → 响应」；本批证据全是静态断言 | 与波次 9 R5 / impl-59 R4 同源 |

## 5. 本轮 `[自决]` 清单

| 条目 | 依据 | 影响面 |
|------|------|--------|
| 用替身结构体 + AST 对账，不在仓库根 import skeleton | 嵌套 module 无法 import（impl-59 §3.1 同因）；替身由 tag 相等断言钉住 | 测试文件自足；skeleton 保持可独立 `go test` |
| `DisallowUnknownFields` | 缺陷机制就是未知键静默丢弃 | 配方多写一个键即红 |
| 断言 `Recognized` 的两个方向（tag 为 `-` + 伪造行解不出） | impl-59 §2.1 的语义（凭据表只命名、不认证） | 防止 `json:"-"` 被「顺手」改回 |
| 迁移断言只到模板 + slot，不建整条编译 | KISS；全链属 conformance | 见 §4 R3 |
| 不加 verify 的 `go test` | §5 S12 / 计数口径；两份 closeout 已记「不自决」 | 见 §4 R1 |

## 6. 自评

- 本批交付的是**一条断言**，不是新能力：把 impl-59 修好的东西变成不可回退的东西。
- 两个用例各自有「塞垃圾即红」的证据，且红在**不同的**一侧（结构 / 配方）。
- 只碰一个新增测试文件与一行文档；未动模板、未动 target 配方、未动 verify、未 commit、未写 memory。
- 波次 10 三个 impl 全部闭合；R1 是**门槛口径**问题而非缺陷，留给 owner。
