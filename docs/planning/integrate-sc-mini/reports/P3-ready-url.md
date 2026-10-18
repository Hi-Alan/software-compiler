# P3-ready-url — 就绪探针的前缀取自 transport.api_prefix

> **版本锚点**：基线 `fa84f8b`（`git log -1`），本文所有 `文件:行号` 指**本批改动后的工作区**（未提交）。
> 复核方式：`git show HEAD:<file> | grep -n` 对应的是**改前**行号，不可直接与本文比对；改后行号见 §2 表。

## 1. 结论

两份 Laravel 清单的 `runtime.ready_url` 不再自带前缀字面量 `/api`，改为引用 `{{ .APIPrefix }}`；该占位符由 `internal/conformance/targetruntime.go` 在展开时从**同一份 target.yaml 的 `transport.api_prefix`** 取值。

- 默认 `/api`：展开为 `http://127.0.0.1:<port>/api/customers`（与改动前逐字节相同）。
- 改为 `/v1`：展开为 `http://127.0.0.1:<port>/v1/customers`。
- 空前缀：展开为 `http://127.0.0.1:<port>/customers`，不产生双斜杠。
- `/customers` 保留为字面量；`templates/gin/target.yaml` 的 `/healthz` 未动。

改动前的问题不是「探针报错」，而是**探针不再测量被声明的挂载点**：`awaitReady`（`internal/conformance/targetruntime.go:245`）只要求任意 HTTP 状态，框架对未挂载路径返回 404 也算就绪 ⇒ 前缀迁移时闸门仍绿。

## 2. 变更清单

| 文件 | 行 | 变更 |
|---|---|---|
| `templates/laravel/target.yaml` | 572–575 | 注释 + `ready_url: http://127.0.0.1:{{ .Port }}{{ .APIPrefix }}/customers` |
| `templates/laravel-cap/target.yaml` | 512–515 | 同上（两份清单口径一致） |
| `internal/conformance/targetruntime.go` | 202–237 | `expand` / `expandInContainer` 收敛到 `expandWith`；新增 `apiPrefix()` |
| `internal/conformance/targetruntime_test.go` | 1–109（新文件） | 三个单测：展开器两侧、两份真实清单、gin 不变 |

`targetruntime.go` 的形态：

- `expandWith(text, repo)`（`:224`）负责 `{{ .Port }}`、`{{ .Repo }}`、`{{ .APIPrefix }}` 三处替换；`expand`（`:203`）与 `expandInContainer`（`:211`）只在 repo 取值上分叉（宿主路径 vs `/repo`），替换顺序不再有两份。
- `apiPrefix()`（`:234`）返回 `s.target.TransportURL("")`，**不复制前缀拼接**：尾斜杠裁剪与空前缀分支只存在于 `internal/render/v2/target.go:299` 一处（`TransportURL`），本批只是复用它的空路径入口。这同时解释了「空前缀不得变成双斜杠」——空前缀时 `TransportURL("")` 返回 `""`，`/customers` 自带前导斜杠。

## 3. 验证

### 3.1 单测（钉住 `/api` 与 `/v1`）

`go test ./internal/conformance -run 'TestExpandReadyURLFollowsTheTargetsAPIPrefix|TestLaravelManifestsProbeTheirOwnMountedPrefix|TestGinReadyURLIsUnchanged' -v` → 全 PASS。

| 用例 | 输入 | 断言 |
|---|---|---|
| `TestExpandReadyURLFollowsTheTargetsAPIPrefix/default` | prefix `/api` | `…:8099/api/customers` |
| `…/moved` | prefix `/v1` | `…:8099/v1/customers` |
| `…/root` | prefix `""` | `…:8099/customers`（无 `//`） |
| `…/trailing slash` | prefix `/api/` | `…:8099/api/customers` |
| `TestLaravelManifestsProbeTheirOwnMountedPrefix/{laravel,laravel-cap}` | 真实清单 | 默认前缀等于 `TransportURL("/customers")`；把 `Transport.APIPrefix` 改成 `/v1` 后必须跟随 |
| `TestGinReadyURLIsUnchanged` | 真实 gin 清单 | `…:8099/healthz` |

清单用例采用**换变量**形式（同一份已加载 Target 只改 `APIPrefix` 再展开），因此单看 `/api` 一例无法通过「写死也能过」的路径蒙过去——第二个断言才是判别面。

### 3.2 证伪（两轮，均已还原）

| 轮次 | 临时改动 | 预期红 | 实测 |
|---|---|---|---|
| 一（按任务要求的「展开改回字面量」） | `expandWith` 内替换值由 `s.apiPrefix()` 改为字面量 `"/api"` | `/v1` 例 | `…/moved` 红：`ready URL with prefix "/v1" = "http://127.0.0.1:8099/api/customers", want "…/v1/customers"`；`…/root` 同红；两份清单用例同红；`…/default` **仍绿**（正是「绿着但没在管」的形态） |
| 二（清单侧） | 仅把 `templates/laravel/target.yaml` 的 `ready_url` 改回 `{{ .Port }}/api/customers` | laravel 子例 | 红：`../../templates/laravel ready URL does not follow transport.api_prefix: got "…/api/customers", want "…/v1/customers"`；`laravel-cap` 子例仍绿（证明该用例按清单逐一判别，不是整体连带） |

还原后复跑三项全 PASS，`git diff --stat` 仅剩本批 3 个文件（+36/−5）。

### 3.3 闸门

| 命令 | 结果 |
|---|---|
| `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build` | `[build] scc -> /tmp/scc-regress/integrate-sc-mini-501/scc`（二进制已重建，25,145,650 B；`cmd/scc/main.go` 导入 `internal/conformance`，故本批改动进入二进制） |
| `…/regress.sh test ./internal/conformance` | `PASS ./internal/conformance`，包日志 `ok … 5.244s`（包内 116 个顶层测试） |

`gofmt -l` 对两个 `.go` 文件无输出。按任务要求**未跑** `targets.x6`。

## 4. 边界与残留

1. **`ready_url` 的消费点唯一**：全仓 `ReadyURL` 的非测试命中只有 `internal/conformance/targetruntime.go:199`（`readyURL()`）与 `internal/render/v2/target.go` 的结构体/校验声明，`scripts/` 下零命中 ⇒ 无第二处需要同步的前缀。
2. **空前缀只有单测覆盖**：两份真实清单当前都是 `/api`，本仓没有 `api_prefix: ""` 的 backend 清单；`root` 例是唯一的判别手段（`TransportURL("")` 的实现在 `target.go:299-311`）。
3. **`docs/planning/integrate-sc-mini/reports/P1-prefix.md:95` 的陈述已失效**（原文记「该探针写死 `/api`，不在本批范围，未改」）。按本仓「修订另存新文件、不改旧报告」的惯例，本批只在此登记，不回改旧报告。
4. **本批只收前缀**：探针仍打 `/customers`。若某 target 的 API 不挂 `customers` 资源（gin 的 `/healthz` 即是），探针形态属于该 target 自己的声明，不在「前缀来自 api_prefix」这条机制的覆盖范围内。
5. 前缀取自**加载后的 Target**（`LoadTarget` 解析 `target.yaml`），不是运行时再读文件；清单与探针因此不可能读到不同副本，但这也意味着 `Transport.APIPrefix` 的任何运行期改写都会同样作用于探针（清单用例正是利用这一点做换变量）。
