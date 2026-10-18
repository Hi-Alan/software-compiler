# P1-pagination — 前端页大小读已投影的 caps

日期：2026-10-17
范围：`internal/render/v2/context_frontend.go`、`internal/render/v2` 新单测、`patterns/registry/{crud,search}.yaml`

## 问题

审计报告 §4「分页」：同一个 list 请求有两份页大小。

- 后端：`internal/projection/requests.go` 的 `DeriveRequests` 在实体未声明时写 `DefaultSize: 20, MaxSize: 100`，声明了则用 `DefaultPageSize` / `MaxPageSize`；lowering 把这份投影原样搬到 `tir.Endpoint.Pagination`，后端上下文经 `context.go:464` 的 `buildPager(r.Target, ep)` 读取。
- 前端：`context_frontend.go` 的 `buildListPageContext` 只读 `r.Target.Pagination`（五份 `target.yaml` 都是 20/100），完全不看端点上已经投影的 caps。业务声明 50/80 时，服务端按 50/80 服务、客户端仍按 20/100 发请求。
- registry：`crud.yaml` 的 `pagination` 默认写 `max_page_size: 500`，而这段 `proposed_params` 没有执行器；`search.yaml` 一边引用 `offset/20/500`，一边把 `max_page_size` 默认写成 100。

## 改动

### 1. 前端读投影值（`internal/render/v2/context_frontend.go`）

- `buildListPageContext` 增加 `be *tir.Backend` 参数；`buildFrontendPageContexts` 把它传下去（唯一调用点）。
- Pager 的构造改为用共享的 `buildPager(r.Target, ep)`：
  - 端点：`endpointFor(be, p.Entity)`，即 lowering 已放好的 L3 投影，不在前端重新 `DeriveRequests`。
  - `SizeKey` / `PageKey`：仍取 target 词汇（`per_page` / `page`），`buildPager` 本来就是这么拼的。
  - `DefaultSize` / `MaxSize`：投影值优先；投影缺省（20/100）原样生效。
- 没有投影端点时（前端 fixture 用空 backend 半边渲染页面）退回 target 声明的 caps，保持改动前行为，避免把 fixture 逼成必须构造端点。
- 原先前端自己那两条 `size_key` / caps 完整性检查由 `buildPager` 的同名检查承担；错误文案里的能力名仍是 `pagination.size_key` / `pagination.default_size` / `pagination.max_size`。

后端一行未动：`context.go` 的 `buildPager` 本来就读 `ep.Pagination`，本次只是把前端接到同一个解析器上，两份真值合成一份。

### 2. 单测（`internal/render/v2/context_frontend_pager_test.go`）

- `TestFrontendPagerUsesProjectedCaps`：端点投影 `DefaultSize=50, MaxSize=80` → 前端 `Pager` 是 50/80，`SizeKey` 仍是 `per_page`。
- `TestFrontendPagerUsesProjectedBaseline`：端点投影 `20/100`（未声明时 `DeriveRequests` 的产物）→ 前端仍是 20/100。

### 3. registry

- `crud.yaml`：`max_page_size: 500` → `100`；描述里明确写「本段是文档性默认值，没有 expansion 执行器；活缺省由 `internal/projection/requests.go` 的 `DeriveRequests` 应用——未声明 20/100，声明了以声明为准」。没有实现那段 expansion。
- `search.yaml`：指向 crud 的句子由 `offset/20/500` 改为 `offset/20/100`，与同文件 `max_page_size: 100` 一致，并注明活缺省在 `DeriveRequests`。示例里的 `max_page_size: 50` / `100` 是两个不同示例的入参，不是默认值，未动。

## 验证

改动前（把 `context_frontend.go` 临时还原到 HEAD，测试文件保留）：

```text
--- FAIL: TestFrontendPagerUsesProjectedCaps
    context_frontend_pager_test.go:46: pager caps = 20/100, want the projected 50/80
FAIL
```

改动后：

```text
.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
  [build] scc -> /tmp/scc-regress/.../scc   (ok)

.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/render/v2 ./internal/projection
  PASS  ./internal/render/v2
  PASS  ./internal/projection

.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/pattern
  PASS  ./internal/pattern        # registry YAML 改动的门禁
```

- 默认路径不变：`TestRenderFrontendFixture` 仍断言 `pager per_page/20/100` 并通过；仓库内 CapIR 样例没有声明 `default_page_size` / `max_page_size`，所以前端产物 golden 没有变化，无需归因或回退。
- 50/80 只出现在新单测里，没有写进任何 conformance 样例。

## 未动 / 边界

- 未改：路由枚举、`formSeen`、`scc_routes.ts.jet`、`internal/pattern/naming.go`、Laravel bootstrap、`derived.go`、五份 `target.yaml` 的 20/100、`lower.go` 的 `pagination:host_caps` pending。
- 运行时上限仍是 100；没有把 500 抬进来，也没有新增一套 20/100 常量——投影是唯一来源，target 只在没有投影端点时兜底。
- `context_frontend.go` 动手前工作区无未提交改动（`git status` 确认），Pager 段是原语义，不存在与他人改动的重叠。
