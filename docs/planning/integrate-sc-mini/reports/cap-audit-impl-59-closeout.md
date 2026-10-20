# 能力审计 · impl-59 closeout（gin `subjects.json` 解码）

- **日期**：2026-10-20
- **批次**：波次 10 / impl-59（M 面 — 必要）
- **依据**：`reports/cap-audit-impl-57-closeout.md` §3.1（冒烟改用结构体拼写）与 §5 R2；
  `templates/gin/target.yaml` `runtime.prepare` 写出的 `subjects.json`；
  `templates/gin/skeleton/scc/subject.go`；`templates/gin/overlays/main.go.jet`
- **范围**：`scc.Named` 的 JSON 契约、`loadSubjects` 的一处后处理、skeleton 新增一个单测。
  **未** commit、未写 memory、未改 `action.cel_types`、未改 CapIR / 前端 / 三 target 的其他模板

## 1. 缺口事实（改动前）

`target.yaml:317-326` 写出的凭据表是「token → `{"id", "roles"}`」：

```json
{"tok-finance": {"id": "finance", "roles": ["finance"]}}
```

而 `scc.Named` 的字段是 `SubjectID` / `RoleList` / `Recognized`，**无 json tag**。
`encoding/json` 的默认匹配只认字段名（大小写不敏感），`id` / `roles` 两个键
既不等于 `SubjectID` 也不等于 `RoleList` ⇒ 解码成功、两个字段全空。

后果不是报错，是**静默的错主体**：

| 事实 | 改动前 |
|------|--------|
| 按 `target.yaml` 配方启动 | `subjects.json` 每行都解成 `Named{}` |
| 中间件命中 token 后 | `Recognized = true`（`subject.go:84`）⇒ **已认证**但 `ID() == ""`、`Roles() == nil` |
| 授权判定看到的操作数 | 空 ownership 操作数 + 空角色集 |
| 空操作数的危险面 | 「`owner = subject`」比较里，空串是**唯一一个能偶然相等**的值 |
| 发现路径 | 只能靠授权结果异常；impl-57 的冒烟因此改用 Go 结构体拼写（closeout §3.1） |

⇒ 按声明配方跑 gin 验收时，主体全部匿名或主体身份错误。这是**配方不可用**，不是命名不一致。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| JSON 契约 | `templates/gin/skeleton/scc/subject.go:39-53` | `SubjectID` → `json:"id"`，`RoleList` → `json:"roles"`，`Recognized` → `json:"-"`；注释写明「名字在文件里、识别在中间件里」 |
| 表后处理 | `templates/gin/overlays/main.go.jet:97-107` | `loadSubjects` 丢弃 `SubjectID == ""` 的行并 `log.Printf`；该 token 之后解析为匿名（策略裁决，不是传输拒绝） |
| 单测 | `templates/gin/skeleton/scc/subject_test.go` | 用 `target.yaml` **同形**（逐字同键、同值形状）的 JSON 解码 → `SubjectMiddleware` → 断言 `Authenticated()` / 非空 `ID()` / 非空 `Roles()`；第二个用例锁「表外的凭据一律匿名」 |

### 2.1 为什么 `Recognized` 是 `json:"-"`

`Recognized` 的语义是「这张表**命中**了这个 token」，是中间件的动作
（`subject.go:84`）。把它留在解码面有两个坏处，且都不报错：

1. 文件可以写 `"recognized": false`，看起来像「吊销」——实际被中间件覆盖，
   是**假的开关**；
2. 文件可以写 `"recognized": true`，看起来像「授权」——实际只在 token 命中
   时才生效，同一句 `true` 在两张表里含义不同。

用 `json:"-"` 让「凭据表只命名主体、不认证主体」成为结构上的事实，而不是注释里的约定。
万一以后有人删掉中间件那一行赋值，解码面也**给不出**已认证的 `Named`（fail-closed）。

### 2.2 为什么丢空 id 行而不是启动失败

- **空 id 是危险值**：它让 ownership 比较可能偶然命中（§1 表第 4 行）。
- **不是启动级错误**：`subjects.json` 由宿主写，编译器不该因为宿主的表里多一行
  就拒绝启动整台服务；丢行 + 日志是「局部失效、整体可用」。
- **丢行是 fail-closed**：该 token 解析为匿名，能不能动由策略答，与既有约定
  （`loadSubjects` 对**缺失整份表**的处理，`main.go.jet:82-84`）一致。
- **留日志**：静默丢行会让「我改了表怎么没生效」无从排查，一行 `log.Printf` 把
  行名说出来。

空 **token** 行不处理：中间件对空 token 直接返回匿名（`subject.go:77-82`），
该行不可达。

## 3. 证据

### 3.1 skeleton 单测（绿）

```console
$ cd templates/gin/skeleton && gofmt -l . && go test ./scc/...
ok  	sccapp/scc	0.524s
```

### 3.2 塞垃圾：删掉三个 tag ⇒ RED，恢复 ⇒ GREEN

```console
$ # 去掉 json:"id" / json:"roles" / json:"-"
$ go test ./scc/...
--- FAIL: TestCredentialTableResolvesIdentities (0.00s)
    subject_test.go:71: tok-finance: subject id is empty — the table's `id` did not reach Named.SubjectID
    subject_test.go:77: tok-finance: role set is empty — the table's `roles` did not reach Named.RoleList
    ...（四行 token 全部同形）
FAIL	sccapp/scc	0.455s
$ # 恢复
ok  	sccapp/scc	(cached)
```

⇒ 这个测试的绿状态**依赖** tag 存在；它不是「跑通就算过」的空跑。

### 3.3 真实产物（渲染 → 构建 → vet → test）

```console
$ scc compile conformance/level-2/crud-search/input -o /tmp/out59-gin --backend gin --frontend ""
$ cd /tmp/out59-gin/backend && go build ./... && go vet ./... && go test ./...
?   	crud_search	[no test files]
ok  	crud_search/scc	0.456s
```

skeleton 的单测随产物交付并就地通过（与 laravel skeleton 自带 `tests/Feature/ExampleTest.php`
同一惯例）。

### 3.4 运行期：空 id 行被丢弃（真实进程）

`subjects.json` 写一行合法 + 一行缺 `id`（`{"tok-broken": {"roles": ["finance"]}}`）：

```console
$ ./sccapp -addr 127.0.0.1:8099 -db /tmp/out59-smoke.db
healthz=200
invoice=200                       # Authorization: Bearer tok-finance
2026/10/20 02:45:55 subjects: dropping "tok-broken": the row names no id
```

### 3.5 仓库侧

```console
$ go test ./internal/render/v2/ -run 'Target|Gin|Skeleton'
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2	0.500s
```

## 4. 环境备注（复现用）

本机沙箱把 `GOMODCACHE` 指到临时目录且 `proxy.golang.org`（IPv6）超时，
故所有 go 命令加 `GOMODCACHE=/Users/edo/go/pkg/mod GOPROXY=off`。
这是**本机沙箱**问题，与产物无关（`target.yaml` 的 T1 仍按原样 `go mod tidy`）。

## 5. 残余

| # | 残余 | 归属 / 处置 |
|---|------|-------------|
| R1 | 新增的 skeleton 单测**没有任何自动执行路径**：仓库根 `go test ./...` 不覆盖嵌套 module（`templates/gin/skeleton/go.mod`），gin 的 verify 也没有 `go test` 步 | **impl-61**（其定义是「skeleton 单测 + render 断言 subjects 配方可加载」——单测本批已交，61 只剩 **render 侧断言 + 让它有执行路径**）。⚠️ 给 gin `verify` 加 `go test ./...` 会把 T1 检查数从 18 改到 19，历史验收报告的数字口径随之漂移 ⇒ 不在本批自决 | 
| R2 | 中间件接受**裸 token**（无 `Bearer ` 前缀时 `TrimPrefix` 不生效，整串当 token），测试未钉住该行为 | 记录在案；`Bearer` 之外的传输形态是否收紧是策略问题，不属本批 |
| R3 | `loadSubjects` 只查 `SubjectID == ""`，不 trim 空白 | 全空白 id 属配置错误；trim 会掩盖它，故不做 |
| R4 | 无 conformance 运行时场景走完「`runtime.prepare` 写 `subjects.json` → 鉴权判定」端到端 | 与波次 9 R5 同源（gin 缺运行时场景），非本批 |

## 6. 本轮 `[自决]` 清单

| 条目 | 依据 | 影响面 |
|------|------|--------|
| `Recognized` 用 `json:"-"` 而非无 tag | §3 授权 A（可逆、不动不变量、单测兜底）+ §5 S10 | 只影响解码面；`Named` 由中间件构造的路径不变 |
| 空 id 行**丢弃 + log**，不 `log.Fatalf` | 同上；与 `loadSubjects` 对缺表已有的 fail-closed 约定对齐 | 非法行的 token 解析为匿名；服务仍启动 |
| 不把 `go test` 加进 gin `verify` | §5 S12（引用随时间移动的计数口径）；R1 | 单测暂只在 skeleton/产物内可跑，由 impl-61 接执行路径 |
