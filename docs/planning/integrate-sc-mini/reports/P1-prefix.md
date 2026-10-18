# P1-prefix 报告：对外 URL 前缀收成一份真值

任务：`docs/planning/integrate-sc-mini/tasks/P-production-audit-remediation.md` 的 P1-prefix。
工作区：`integrate-sc-mini`（未 commit）。

## 结论

对外 URL 的前缀现在只有一个来源：`target.yaml` 的 `transport.api_prefix`。

- Laravel 两份骨架不再吃框架默认的 `api` 前缀，改为读生成常量 `App\Support\SccTransport::API_PREFIX`，该常量的值由现有 app-scope overlay 通道从 `.Transport.APIMount` 渲染。
- T2 派生场景不再把 wire 的资源路径当 HTTP 路径，改用 `render2.Target.TransportURL` 拼接（与 Gin 的 `APIMount`、Vue 客户端路径同一个函数），没有第二份拼接实现。
- 默认 `/api` 的既有请求路径不变（服务端 `api/customers`，派生请求 `/api/customers`）。

## 1. 起点：两处第二真值

### 1.1 Laravel 挂载

`templates/laravel/skeleton/bootstrap/app.php` 与 `templates/laravel-cap/skeleton/bootstrap/app.php` 的 `withRouting()` 不传 `apiPrefix`，于是框架用自身默认值 `'api'`。框架默认值和 `target.yaml` 的 `transport.api_prefix` 是两份真值：改 target 的声明不会移动挂载点。

### 1.2 派生场景

在 `internal/conformance/derived.go`：

- `listSourcePath` 返回 wire 契约 `Views[].Sources[].Path`，而该字段的值是资源路径。
- 证据链：`internal/projection/wire/wire.go:252-253`（`baseByAPI[api.Name] = api.Base`）→ `wire.go:398`（`listSource.Source.Path = base`）→ `examples/crm` 编译出的 `ir/frontend.ir.yaml` 中 `base: /customers`（无前缀）。
- 改动前 `deriveScenario` 直接把这个值当 HTTP path（旧 `listPath + "/{id}"`），所以真实路径是 `/customers`，服务端挂在 `/api/customers` ⇒ 404。审计报告 §4「挂载前缀」记的就是这一条。

单元测试没有抓住它，是因为夹具把 wire 的资源路径写成了 `"/api/customers"`（旧 `derived_test.go` 的 `derivedViewWire`）。夹具比 wire 契约「多带了一层前缀」，正好把缺口遮住。

## 2. 改动

### 2.1 生成常量（复用既有 overlay 通道）

新增 app-scope overlay，走的就是 `i18n_config`（`config/scc_i18n.php`）同一条通道：registry 声明 → `paths` 声明输出路径 → 模板从 render context 取值。

| 文件 | 作用 |
| --- | --- |
| `templates/laravel/overlays/transport_mount.php.jet`（新增） | 生成 `app/Support/SccTransport.php`，`public const API_PREFIX = '{{ phpStr(.Transport.APIMount) }}'` |
| `templates/laravel-cap/overlays/transport_mount.php.jet`（新增） | 同上（两个 target 的模板按既有约定各存一份） |
| `templates/laravel/overlays/registry.yaml` / `laravel-cap/…` | 各加一行 `transport_mount`，`scope: app`、非 optional |
| `templates/laravel/target.yaml` / `laravel-cap/…` | 各加 `paths.transport_mount: "app/Support/SccTransport.php"` |

`.Transport.APIMount` 就是 `internal/render/v2/context.go:328` 用 `r.Target.Transport.APIPrefix` 填的视图字段，没有新增取值路径。

### 2.2 bootstrap 只读生成值

两份 `bootstrap/app.php` 各加一行（`templates/laravel/skeleton/bootstrap/app.php:19`、`templates/laravel-cap/skeleton/bootstrap/app.php:20`）：

```php
apiPrefix: SccTransport::API_PREFIX,
```

没有字面量默认值：文件缺失就是类不存在（fatal），而不是悄悄退回 `/api`。

为什么不用 `config()` / `env()`：`withRouting()` 在 `bootstrap/app.php` 执行时就把 `$apiPrefix` 求值并捕获进路由闭包（`buildRoutingCallback` 的 `use ($apiPrefix)`），而 `LoadEnvironmentVariables` / `LoadConfiguration` 是之后的 bootstrapping 阶段。那一刻可用的只有 `vendor/autoload.php` 已注册的类常量（`public/index.php`、`artisan` 都先加载 autoload）。这也决定了没有走「bootstrap 里 `require config/xxx.php`」的写法。

框架签名按本骨架锁定的版本核对，不凭记忆：

- `templates/laravel/skeleton/composer.lock`：`laravel/framework v12.63.0`。
- vendored 源 `packages/sra-laravel/vendor/laravel/framework/src/Illuminate/Foundation/Configuration/ApplicationBuilder.php:152` 起：`withRouting(?Closure $using = null, …, string $apiPrefix = 'api', ?callable $then = null)`。签名接受 `apiPrefix`。
- 更强的证据是端到端跑了：容器内按该 lock `composer install` 后 `php artisan route:list --json`，`/v1` 产物输出 `v1/customers`（见 §3）。

### 2.3 派生请求走同一个拼接

- `deriveSmokeScenarios(..., transport func(string) string)`（`internal/conformance/derived.go:89`）。
- 调用点传目标自己的 join：`deriveSmokeScenarios(matrix, contract, result.BackendV2, backend.TransportURL)`（`internal/conformance/targetlayer.go:262`，`backend` 本来就是已发现的 `*render2.Target`）。
- 场景里：`listPath := transport(resourcePath)`（`derived.go:173`），实体读 `transport(resourcePath + "/{id}")`（`derived.go:212`）。
- 没有复制 `TransportURL` 的拼接逻辑：conformance 本来已 import `render2`（`targetlayer.go:17`），不存在包环，因此不需要往叶子包抽第三份函数，`TransportURL` 保持唯一实现。

### 2.4 夹具修正与新增测试

- `derivedViewWire` 的 `Source.Path` 改为 `"/customers"`（wire 契约真实的拼写），让测试重新看得见前缀这一步。
- 形状测试断言四步路径：`/api/customers`、`/api/customers`、`/api/customers/{id}`、`/api/customers`。
- 新增 `TestDerivedSmokeFollowsTargetPrefix`：前缀 `/v1` 时四步一起变成 `/v1/customers`（含 `/{id}`）。
- `derivedTransport(prefix)` 用真实的 `render2.Target.TransportURL` 构造，不在测试里另写拼接。

## 3. 验证

| 检查 | 命令 | 结果 |
| --- | --- | --- |
| 构建 | `regress.sh build` | `scc -> /tmp/scc-regress/scc` |
| Go 包测试 | `regress.sh test ./internal/conformance ./internal/render/v2 ./internal/compile` | 3/3 PASS |
| 默认 `/api` 编译 | `scc compile examples/crm --backend laravel` | `app/Support/SccTransport.php` 中 `API_PREFIX = '/api'` |
| 默认 `/api` 挂载 | 容器内 `composer install`（用骨架 lock）+ `php artisan route:list --json` | `GET|HEAD api/customers`、`POST api/customers`、`GET|HEAD api/customers/{customer}`、`PUT|PATCH …`、`DELETE …` |
| `/v1` 夹具（laravel） | 仓库 `templates/` 拷到 `/tmp/tpl-v1`，仅把 `api_prefix` 改 `/v1`，`scc compile -templates /tmp/tpl-v1 --backend laravel` | 生成常量 `'/v1'`；route:list 输出 `v1/customers` 等 5 条 |
| `/v1` 夹具（laravel-cap） | 同上 `--backend laravel-cap` | 生成常量 `'/v1'`；route:list 输出 `v1/customers` 等 5 条 |
| 派生请求 `/api` | `TestDerivedSmokeScenarioShape` | `/api/customers`、`/api/customers/{id}` |
| 派生请求 `/v1` | `TestDerivedSmokeFollowsTargetPrefix` | `/v1/customers`、`/v1/customers/{id}` |
| 反向探针 | 把 `derived.go:173` 临时改回 `listPath := resourcePath` | `TestDerivedSmokeScenarioShape` 与 `…FollowsTargetPrefix` 同时变红（`step 0 path = "/customers"`）；还原后复绿 |

`/v1` 只存在于 `/tmp/tpl-v1` 这份拷贝里；仓库五份 `target.yaml` 的 `api_prefix` 仍是 `/api`，未改。

## 4. 残留（本批未动，留作后续）

- `templates/laravel/target.yaml` 与 `templates/laravel-cap/target.yaml` 的 `runtime.ready_url` 仍写死 `http://127.0.0.1:{{ .Port }}/api/customers`。它和 `transport.api_prefix` 在同一个 manifest 里，但不是同一个字段：前缀改 `/v1` 时该探针会打到 404（`ready_url` 只要求任意 HTTP 状态，因此不会变红，属于「绿着但没在管这件事」）。不在本批允许修改范围，未改。
- `templates/gin/skeleton/scc/mount.go` 仍静态写着 `const APIMount = "/api"`，由 `mount.go.jet` 覆盖。Gin 模板在禁改列表，未动。
- 手写场景（`examples/*/scenarios/*.yaml`）的 `path:` 仍是显式 `/api/...`，它们不是派生场景，本批不改。
- 未跑 `targets.x6`（按派发要求）；`regress.sh conformance` 的全量模式包含它，所以也没有跑全量 conformance。

## 5. 复现说明

`regress.sh` 不在仓库里，来自 `.workbuddy/skills/scc-lowcost-regress.zip`。解压后脚本按自身位置向上找 `go.mod`，所以复制到 `/tmp` 后需要把 `SCRIPT_DIR` 指到仓库根（本次用 `/tmp/rc/regress.sh`），未在仓库内新增任何脚本文件。
