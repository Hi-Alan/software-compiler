# BM Editor 构建与嵌入（C 类）

## 产物

- **服务**：`go build -o bm-editor ./cmd/bm-editor`；`//go:embed editor` 加载 `editor/dist/`（缺失时只嵌入明确的“先构建”提示页，不再提供 legacy UI）。
- **UI 源**：`templates/vue-bm-editor/skeleton/app`（Vite + Vue 3 + TypeScript）。该目录不含 `node_modules/` 或 `dist/`。
- **生成声明**：`scc compile examples/bm-editor-ui -o <staging> --backend gin --frontend vue-bm-editor` 由 BIR/PS 产出 `frontend/src/generated/editor-manifest.json` 与 `editor-routes.ts`。
- **构建器**：`scc compile-editor-ui` 把 skeleton/app 与生成声明复制到临时 staging，运行确定性 npm 生产构建，然后原子发布到 `cmd/bm-editor/editor/dist/`。

## 命令

```bash
# 1. 编译 Web UI 自身的 BIR/PS 到 Target IR 与生成声明
go run ./cmd/scc compile examples/bm-editor-ui -o /tmp/bm-editor-target \
  --backend gin --frontend vue-bm-editor --pipeline v2

# 2. 构建并嵌入 Vue3 工作台（compile-editor-ui 内部复用第 1 步）
go run ./cmd/scc compile-editor-ui -o cmd/bm-editor/editor/dist

go build ./cmd/bm-editor
go run ./cmd/bm-editor --allowed-dirs examples --dir examples/crm
```

任何 npm、Vite、生成声明或 Go 生成步骤失败都使命令失败。没有 legacy `editor/app.js` 回退，没有静默降级，也不会在模板源树安装依赖或留下构建残留。

## 安全（本机 / 内网）

- 监听默认 `127.0.0.1`；`--allowed-dirs`（`;` 分隔）限制项目目录与编译输出。
- `/login?token=<startup-token>` 一次性把 token 写入浏览器 sessionStorage，随后从 URL 移除；API 只接受 `X-BM-Editor-Token` 请求头，不接受 `?token=`。
- token 比较使用 constant-time；unsafe 方法要求 CSRF 头；检查 Origin/Referer；JSON 请求有大小上限；静态资源有 CSP。
- 项目目录经 symlink 解析后必须位于允许根内；双文档写入在临时目录完成统一 BIR+PS 校验，再原子发布。

## 浏览器回归

`scripts/bm-editor-e2e.mjs` 用真实 Chromium 驱动工作台，逐场景验证「渲染 → 修改 → 保存返回 200 →
重载保留」，并断言全站没有通用 JSON 编辑器。

前置：`playwright-core`（可复用宿主已有安装，不写入本仓库）与 Chrome（`CHROME_PATH`、Playwright
缓存或 `/Applications/Google Chrome.app` 三者之一）。

```bash
# 先确保 embed 是最新的，否则测的是旧 UI
go run ./cmd/scc compile-editor-ui -o cmd/bm-editor/editor/dist

PLAYWRIGHT_CORE=/path/to/node_modules/playwright-core \
GOCACHE=/tmp/scc-regress/gocache \
node scripts/bm-editor-e2e.mjs --repo . --out /tmp/bm-editor-e2e --port 18768
```

脚本先 `go build` 出二进制再直接启动，退出时释放端口；启动前有端口预检，若端口已被占用会直接失败
并提示 `lsof -nP -iTCP:<port> -sTCP:LISTEN`。这条预检是必要的：陈旧的 `bm-editor` 仍在监听时，
新实例绑不上端口，页面会误报 `token, Origin/Referer, or CSRF check failed`。

## 多语言

默认 `zh-CN`，`en` 全量并行。`templates/vue-bm-editor/skeleton/app/src/i18n/messages.ts` 的 `zhCN`
是键集真值源，`en` 由 `Record<MessageKey, string>` 强制对齐。除该文件外，`src/` 不得出现中文字面量；
新增文案、以及新建对象的默认值（字段标签、约束消息、能力标题等）都必须走 `t()`。

## Fixture

`examples/bm-editor-ui/{business.ir.yaml,presentation.yaml}` 是 Web UI 自身的正式编译输入。`examples/bm-editor-ui/fixture.yaml` 只保留为早期测试夹具，不参与客户 `scc compile` 默认路径。
