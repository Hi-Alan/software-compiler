# T12：验证分层的 T1（target 静态层）和 T2（行为层）：用声明式机制取代 run.sh

- **依赖**：S3b（至少有 laravel 和 vue 的 v2 产物）、S3c
- **性质**：代码（Go）+ YAML 场景
- **规模**：L。按"机制 → 逐段迁移"分批

## 背景

按 §9 决策，验证分三层：

- **T0**：编译器层，与 target 无关，已由 T0 任务完成；
- **T1**：target 静态层，检查产物能否构建，以及 once ABI 是否稳定；
- **T2**：行为层，场景与 target 无关，按 target 执行。

sc-mini 的 `run.sh` 共约 2200 行，把三层混在 bash 里，例如 `go build`、`curl`、`jq` 断言、手写文件不被覆盖。父项目根目录有一个 `examples.sh`。用户的决定是：run.sh 要迁移，但要分层，并且**不再用 .sh**。

T1 和 T2 中与 target 有关的命令一律写进 `target.yaml`。编译器和 runner 不硬编码任何语言工具链。

## 必读

- `../00-decisions.md` §9
- `SC/examples/mini-crm/run.sh`：重点是 step 2、2.5、3、3.5、4、5、6、6.5、7、7.5
- `SC/examples/agent-analytics/run.sh`、`SC/examples/layout-showcase/run.sh`
- `SC/scripts/once_abi_golden.sh`（如果存在）及其 golden
- `WT/internal/conformance/runner.go`、`WT/conformance/README.md`、`WT/conformance/level-*`
- `WT/examples.sh`
- `WT/templates/*/target.yaml`：S3b 之后的 v2 版本

## 目标

### 机制（第一批）

1. **T1：`target.yaml` 增加 `verify:` 段**，内容是一组命令及期望（退出码为 0，或输出匹配某个正则），在产物目录中执行。例如：
   - laravel：`composer install --no-interaction`、`php artisan route:list --json`；
   - vue：`npm ci`、`npm run build`。

   conformance 增加 `kind: target_verify`，参数为样例和 target。工具链缺失时标为 skipped，不算失败，但报告里必须显示 skipped 的数量。
2. **once ABI 锁在 TIR 层**：把 sc-mini 的"XSelect 列集与 ScanX 签名"golden 推广为一条规则——once 文件依赖的 TIR 子集（例如某实体 ReadShape 的列集、某个 Service 的方法签名）生成一个 golden，与 target 无关。哪些 TIR 字段属于 once ABI，由 overlay 注册表中 `once: true` 条目声明的 `abi:` 字段列出。
3. **SQL 方言 golden**：以 target 为维度，为 L3 过滤、breakdown、metrics 生成的 SQL 片段做 golden。这一项在 S4 之后启用，本任务只预留机制。
4. **T2：`target.yaml` 增加 `runtime:` 段**：
   - `prepare`（迁移、种子数据）、`start`（启动服务，带端口占位符）、`ready`（健康检查 URL）、`reset`（每个场景之前把数据库恢复到干净状态）、`stop`；
   - runner 用 Go 实现进程管理，失败时打印服务日志的最后若干行。
5. **YAML HTTP 场景**：
   - 格式：`steps: [{request: {method, path, body, as_role}, expect: {status, json: {<JSONPath>: <值或匹配器>}}, save: {var: <JSONPath>}}]`；
   - 场景文件放在样例目录的 `scenarios/*.yaml`，与 target 无关；
   - conformance 增加 `kind: behavior`。
6. **自动派生场景**：由 L4 WireContract 为每个读端点派生"能返回 200、返回的键集等于 ReadShape"的冒烟场景，为每个写端点派生"缺少必填字段时返回 422 或 400"的场景。派生场景与手写场景放在一起执行。

### 逐段迁移（后续批次）

以 mini-crm 为主，各段迁移去向如下：

- step 1：已由 T0 覆盖。
- step 1.5：T0 的 IR golden。
- step 2：T1 `verify`。
- step 2.5：once ABI golden。
- step 3（前端静态断言）：逐条判断。属于产物结构的，改为 T0 的 TIR 断言；属于前端代码拼写的，改为 T1 中 vue target 的 `verify`（用 `rg` 匹配）。
- step 3.5：T1。
- step 4：T2 的 `runtime`。
- step 5、6、6.5、7：T2 场景。其中依赖 S4/S5b 的部分，等对应任务完成后再迁。
- step 7.5：T0 的 `negative_patch`。
- "手写文件不被覆盖"：用一个 T1 检查实现——编译、修改 once 文件、重新编译、断言修改仍在。

agent-analytics 和 layout-showcase 的各段，分别在 S7a 和 S6a 时迁入。

每迁完一段，在报告的"run.sh 段落映射表"中登记：原段落 → 新位置 → 是否等价。全部迁完后，在 `WT/examples.sh` 的开头标注"deprecated，见 conformance"，然后删除。

## 不做

- 在 Go 代码里写任何 `php`、`composer`、`npm` 字面量。所有工具链命令都写在 `target.yaml` 里。
- 为 gin target 写 runtime（S7c）。

## 验收

- `rg -n "\"(php|composer|npm|artisan|go build)\"" WT/internal/conformance` 无命中。
- 至少一个 `behavior` 场景在 laravel v2 产物上跑通，并有一个负例证明断言有效：故意改错期望值时，场景必须失败。
- 自动派生场景：对 `examples/crm` 派生出的冒烟场景全部通过。
- once 检查：修改 once 文件后重新编译，修改仍然保留；再修改 once ABI 对应的 TIR，ABI golden 必须报 diff。
- `scc conformance` 输出 T0/T1/T2 三层各自的通过数和 skipped 数。
- 映射表覆盖 mini-crm run.sh 的全部 step；"不等价"的条目必须写明原因和去向。

## 交付物

- 代码、场景文件、`reports/T12-<批次>.md`（含映射表）
