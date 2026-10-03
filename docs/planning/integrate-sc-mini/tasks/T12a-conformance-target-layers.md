# T12a：验证分层的 T1（target 静态层）和 T2（行为层）：用声明式机制取代 run.sh

- **依赖**：S2b、S3b（所验收 target 模板已交付）、S3c；进入 S3d 前必须覆盖四套既有 target
- **性质**：代码（Go）+ YAML 场景
- **规模**：L。按机制、既有能力场景分批；新增能力迁移由 T12b 负责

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

   conformance 增加 `kind: target_verify`，参数为样例和 target。日常工具链缺失时标为 skipped，报告必须显示数量；S3d 发布闸门的必需检查 skipped 必须为零，不能以零失败代替实际通过。
2. **once ABI 锁在 TIR 层**：把 sc-mini 的"XSelect 列集与 ScanX 签名"golden 推广为一条规则——once 文件依赖的 TIR 子集（例如某实体 ReadShape 的列集、某个 Service 的方法签名）生成一个 golden，与 target 无关。哪些 TIR 字段属于 once ABI，由 overlay 注册表中 `once: true` 条目声明的 `abi:` 字段列出。本任务负责声明校验、TIR 子集提取与比较，S2b 仅负责 once 写入/保留，S3b 的加载层兼容 `abi` 扩展。契约签名检查归 T0，手写实现可构建归 T1。
3. **SQL 方言 golden**：以 target 为维度，为 L3 过滤、breakdown、metrics 生成的 SQL 片段做 golden。这一项在 S4 之后启用，本任务只预留机制。
4. **T2：`target.yaml` 增加 `runtime:` 段**：
   - `prepare`（迁移、种子数据）、`start`（启动服务，带端口占位符）、`ready`（健康检查 URL）、`reset`（每个场景之前把数据库恢复到干净状态）、`stop`；
   - runner 用 Go 实现进程管理，失败时打印服务日志的最后若干行。
5. **YAML HTTP 场景**：
   - 格式：`steps: [{request: {method, path, body, as_role}, expect: {status, json: {<JSONPath>: <值或匹配器>}}, save: {var: <JSONPath>}}]`；
   - 场景文件放在样例目录的 `scenarios/*.yaml`，与 target 无关；
   - conformance 增加 `kind: behavior`。
6. **自动派生场景**：由 L4 WireContract 为每个读端点派生"在授权主体与存在记录前提下能返回 200、键集等于当前主体授权后的 ReadShape"的冒烟场景，为每个写端点派生"缺少必填字段时返回 422 或 400"的场景。缺参测试先满足授权条件，避免授权错误掩盖输入校验。角色条件字段的预期来自独立的场景授权矩阵，静态 ReadShape 只是候选上界；拒绝字段必须缺席，不能调用被测过滤逻辑生成期望。派生场景与手写场景放在一起执行。

### 既有能力迁移与覆盖清单

对 mini-crm 每个 step 建立映射表，区分「v1 既有能力」与「新增能力」。前者全部在本任务实现，后者登记 T12b 或对应 S6a/S7a，不以 pending 冒充通过。

- step 1 / 1.5 / 7.5：复用 T0；仅迁入既有能力相关 IR golden / 负例。
- step 2 / 2.5 / 3 / 3.5：T1 构建、once ABI、前端产物检查；可移植语义断言归 T0。
- step 4：T2 runtime；既有 CRUD、关系、lifecycle、ownership/rbac、field-security 等行为在 v2 上验证。
- step 5 / 6 / 6.5 / 7：逐条映射，已有能力在 T12a 验证；新增 Action、metrics、export/service 场景归 T12b，禁止整段隐式跳过。
- 手写文件不被覆盖：T1 编译、修改 once 文件、重新编译、比较内容。
- `WT/examples.sh` 的每条检查均列入映射表；仅在全部既有职责有等价检查后才移除。SC 中的 run.sh 不修改。

## 以父项目行为为准的必需覆盖

- 使用 S3-0 获批的既有行为矩阵逐项落实检查 ID，不能仅从 mini-crm 步骤推断父项目覆盖。覆盖 CRM、quote-to-cash、procurement、led-erp-full 及矩阵内其他样例。
- 原 transition 路由、直接更新状态拒绝、分页 envelope、错误行为、CEL、关系、权限以及 decimal/money/quantity/address 的数据库/JSON 契约必须验证。金额含不能由二进制浮点准确表达的值、scale 边界、货币/单位不可篡改和地址子键；预期从父项目规范/验收独立提供。
- 对已存在的专用 hook 使用获批声明方案验证；既有缺陷与新增回归逐项登记。
- “编译成功”“IR golden 通过”不替代 PHP HTTP acceptance；四套 target 必需检查实际执行且 skipped 为零才可切换。

## 不做

- 在 Go 代码里写任何 `php`、`composer`、`npm` 字面量。所有工具链命令都写在 `target.yaml` 里。
- 为 gin target 写 runtime（S7c）。

## 验收

- `rg -n "\"(php|composer|npm|artisan|go build)\"" WT/internal/conformance` 无命中。
- 至少一个 `behavior` 场景在 laravel v2 产物上跑通，并有一个负例证明断言有效：故意改错期望值时，场景必须失败。
- 自动派生场景：对 `examples/crm` 派生出的冒烟场景全部通过。
- once 检查不等待 S5：先用最小测试 overlay/TIR fixture 验证机制，S5 交付后再验证真实 Service。修改 once 文件后重新编译，修改仍然保留；再修改 once ABI 对应的 TIR，ABI golden 必须报 diff。
- `scc conformance` 输出 T0/T1/T2 三层各自的通过数和 skipped 数。
- 映射表覆盖 mini-crm run.sh 和 WT examples.sh 的全部检查；v1 既有能力必须等价且通过，新增能力明确归 T12b/S6a/S7a。
- 在 laravel/vue-tdesign、laravel-cap/vue-cap 两组 v2 产物上分别执行后端行为和前端构建/静态检查；原有 PHP acceptance 在 v2 产物通过。S3d 必需项 skipped 为零。

## 交付物

- 代码、场景文件、`reports/T12a.md`（含映射表）
