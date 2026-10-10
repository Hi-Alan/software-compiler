# vue-volar-dep — `@volar/typescript` 依赖声明「缺失」是**假缺陷**（未改代码）

> 结论先行：**任务书的前提被证伪。本批零代码改动、零提交。**
> `templates/*/skeleton/package.json` 不声明 `@volar/typescript`**不是缺陷**：
> 该包由 `vue-tsc` 作为**直接传递依赖**自动安装，版本自洽，
> 且 `vue-tdesign.typecheck_and_build` 在**未改动的 HEAD 上实跑为绿**。
> 按任务书第 5 条纪律（「若删了也不红，说明没被真正用到 ⇒ 停下报告」），
> 以及第 3 条（「不要盲目写版本」）的要求，此处**停下报告，不提交无效声明**。

---

## 1. 那条 T1 检查的实际命令（读出来的，非猜测）

### 1.1 同一个 vue-tsc 检查在**两个扩展**里各有一个id（此前我误判为「只有一个」，已更正）

任务书给的 id `t1.action_verify.actions.vue-tdesign.typecheck_and_build` **确实存在**，
出自 `internal/conformance/actions.go:276`：
`fmt.Sprintf("t1.action_verify.actions.%s.%s", target.Name, check.Name)`。

⚠️ **更正本报告早先版本的一句话**：早先我写「该 id 不存在，原因是
`actions.x6/manifest.yaml` 里 vue 零命中」——**这个推理是错的**。
manifest 里确实零命中，但**与该检查无关**：actions.x6 的 target 不来自 manifest，
而来自 **Go 代码里的硬编码常量**：

- `internal/conformance/actions.go:48` → `actionsFrontendTarget = "vue-tdesign"`
- `internal/conformance/actions.go:225-237` → `render2.Discover()` 后取该target，
  再于 `:251` 调`runActionsVerify(frontend, ...)`
- `internal/conformance/actions.go:267-287` → 对该 target 的**每条 `target.Verify`
  检查**生成上述 id 并**真实执行**

⇒ **actions.x6 会跑 vue-tsc**。零命中只是说明「target 不写在 manifest 里」，
不能推出「检查不存在」——**以偏概全，属推理错误**。

两个扩展各自的 id（同一份 `templates/vue.v2/target.v2.yaml` 的verify 段）：

| 扩展 | 检查 id | 生成处 |
|---|---|---|
| `actions.x6` | `t1.action_verify.actions.vue-tdesign.typecheck_and_build` | `actions.go:276` |
| `targets.x6` | `t1.target_verify.crm.vue-tdesign.typecheck_and_build` | targets层，同一target 同一 verify |

**两者跑的是同一批命令，故§2–§5 的结论对两个扩展同等成立。**

### 1.2 实际命令（`templates/vue.v2/target.v2.yaml:74-80`，逐字读出）

```yaml
verify:
  - name: typecheck_and_build
    required: true
    steps:
      - run: npm ci
      - run: npm run typecheck   # vue-tsc --noEmit
      - run: npm run build       # vue-tsc -b && vite build
```

⇒ **确认跑的是 `vue-tsc`**（`package.json:8-9`）。任务书这一点正确。

**执行方式**：该 target **未声明 `image:`** ⇒ `internal/conformance/targetlayer.go:371`
的 `runVerifyCommand` 生效，在**宿主机**用 `/bin/sh -c` 跑上述 `&&` 链，**不走容器**
（`runVerifyCheckInImage` 仅在声明 `image:` 时启用，本次不涉及）。

实跑日志中 targets.x6 侧的 id（`/tmp/scc-regress/conformance.log`）：
```
✓ t1.target_verify.crm.vue-tdesign.typecheck_and_build
✓ t1.target_verify.crm-cap.vue-cap.typecheck_and_build
```

**确认跑的是 `vue-tsc`**（`package.json:8-9`：`typecheck` = `vue-tsc --noEmit`，
`build` = `vue-tsc -b && vite build`）—— 任务书这一点是对的。

**执行方式**：`templates/vue.v2/target.v2.yaml` **未声明 `image:`**，
故 `internal/conformance/targetlayer.go:371` 的 `runVerifyCommand` 生效，
在**宿主机**用 `/bin/sh -c "npm ci && npm run typecheck && npm run build"` 执行，
**不走容器**。（`runVerifyCheckInImage` 仅在 target 声明 `image:` 时使用，本次不涉及。）

---

## 2. `@volar/typescript` 实际是怎么被消费的

**关键事实：它已经在锁文件里，且是 `vue-tsc` 的直接传递依赖。**

`templates/vue.v2/skeleton/package-lock.json:1943-1958`：

```json
"node_modules/vue-tsc": {
  "version": "3.3.8",
  "dependencies": {
    "@volar/typescript": "2.4.28",
    "@vue/language-core": "3.3.8"
  },
  "peerDependencies": { "typescript": ">=5.0.0" }
}
```

`node_modules/@volar/typescript@2.4.28` 亦已在 lock 中（`:979-990`，`dev: true`）。

**版本自洽性已用两种独立手段复验：**

1. **手段 A — 解 tarball 看布局**：从 npm 离线 cache 按 integrity
   `sha512-Ja6yvWrbis2QtN4ClAKreeUZPVYMARDYZl9LMEv1iQ1QdepB6wn0jTRxA9MftYmYa4DQ4k/DaSZpFPUfxl8giw==`
   取出 `@volar/typescript-2.4.28.tgz`（该 integrity 与 lock 中记载**逐字符一致**），
   `tar tzf` 结果**包含** `package/lib/quickstart/runTsc.js`。
2. **手段 B — 读 `vue-tsc@3.3.8` 的 bin 入口**：同样从 cache 解出，
   `package/index.js:37` 为
   `require("@volar/typescript/lib/quickstart/runTsc")`。

⇒ **`vue-tsc@3.3.8` 配 `@volar/typescript@2.4.28` 是正确配对，不是版本错配。**

### 推翻 S7a-1 报告的根因判断

`reports/S7a-1.md:224` 断言：
> 锁文件把 `vue-tsc@3.3.8` 的依赖钉为 `@volar/typescript@2.4.28`，
> 而 `lib/quickstart/runTsc` 属 volar **3.x** 布局…

**该断言被上述手段 A 直接推翻**：2.4.28 **本身就含** `lib/quickstart/runTsc.js`。
据此在 `package.json` 声明 `"@volar/typescript": "^3"`（该报告的建议修法）
**会主动破坏构建**——见 §5。

---

## 3. 实跑结果：HEAD 上本来就是绿的

命令（任务书指定）：
```
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance targets.x6
```

**单跑 targets.x6 口径**（日志 `/tmp/scc-regress/conformance.log:85-87`）：

| 层 | 通过 | skipped |
|---|---|---|
| T0 compiler | 50 | 0 |
| T1 target static | **18** | 0 |
| T2 behavior | 13 | 0 |

`regress.sh` 判定：`PASS conformance targets.x6`。

**另一个扩展也跑了（同一份 verify 段）**：
```
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance actions.x6
  → PASS  conformance actions.x6
```
⇒ **两个扩展在 HEAD 上都是绿的**，与 §1.1 的id 分析一致。

⚠️ **actions.x6 的逐层数字未能取回**（非未跑，是**日志被覆盖**）：
`regress.sh` 无论哪个扩展都写同一个 `/tmp/scc-regress/conformance.log`，
我并行起了两个 run，actions.x6 的输出把targets.x6 的一并覆盖，
最终该文件为**空**（0 行）。`PASS` 结论取自各自独立的 stdout 文件
（`/tmp/scc-actions.txt` / `/tmp/scc-regress-baseline.txt`），**可信**；
但**分层计数已不可恢复，故本报告不列 actions.x6 的逐层数字**——
不把没取到的数写成有。
其中 `t1.target_verify.crm.vue-tdesign.typecheck_and_build` = **✓ 绿**。

⇒ **没有「从红到绿」可做，因为改动前就是绿的。**

### 隔离副本手工复现（不依赖 scc runner）

把 `templates/vue.v2/skeleton/` 整目录拷到 `/tmp/vue-repro`，
**不改动任何文件**，跑离线 cache 安装与全量构建：

```
npm ci --offline        → exit 0（added 92 packages）
ls node_modules/@volar/typescript/lib/quickstart/runTsc.js → 存在
npm run typecheck       → exit 0
npm run build           → exit 0
                          vite v6.4.3 ✓ 3830 modules transformed
                          dist/assets/index-*.js  1,412.58 kB│ gzip: 375.98 kB
                          ✓ built in 8.33s
```

**全程 `package.json` 里没有 `@volar/typescript` 声明。**

---

## 4. 塞垃圾证伪记录（证明「被消费」，同时证明「声明无用」）

任务书要求：删掉依赖 ⇒ 必须重现 `Cannot find module`。
**实测重现的却是另一个名字**，且只在**删掉已安装产物**时才出现：

### 证伪 A：删已安装的 `node_modules/@volar`

```
rm -rf node_modules/@volar
npm run typecheck → exit 1
Error: Cannot find module '@volar/typescript/lib/quickstart/runTsc'
```

⇒ 该依赖**确实被 `vue-tsc` 真实消费**（不是死依赖，任务书这一点成立）。

⚠️ **但报错串是 `@volar/typescript/lib/quickstart/runTsc`（带 scope 与子路径），
不是任务书/S7a-1 写的 `volar/typescript`（无 scope、无子路径）。**
`volar/typescript` 这个包名在生态里并不存在（v1 时代才叫 `volar`）。

### 证伪 B（关键）：只删 `package.json` 里的**声明**

**无需执行即可判定**：该声明**从来就不存在**（`grep -nE 'volar'
templates/*/skeleton/package.json` 在 4 个 vue skeleton 上全部零命中），
而 HEAD 绿灯。⇒**不存在「删掉声明导致变红」的可能，因为没有声明可删。**

这正是任务书第 5 条警告的形态：「若删了也不红，说明这条依赖没被真正用到 ⇒ 停下报告」。
严格地说：依赖**被用到了**（证伪 A），但**不需要在`package.json` 里声明**
（传递依赖已覆盖，且 lock 已钉死）。**加声明是无效声明。**

---

## 5. 为什么**不能**按建议加 `"@volar/typescript": "^3"`

`npm ci`（target.v2.yaml 的第 1 步）是**严格模式**：`package.json` 与
`package-lock.json` 必须一致，否则直接 `EUSAGE` 失败——**根本走不到 `vue-tsc`**。

在隔离副本注入 `"@volar/typescript": "^3"`（**仅动`package.json`，锁文件不动**）
后跑 `npm ci --offline`，**实跑结果**：

```
npm error code ETARGET
npm error notarget No matching version found for @volar/typescript@^3.
```

⇒ **`npm ci` 在第一步就中断，`vue-tsc` 根本没被调用**，构建彻底不可用。
失败原因有两条，**任一条单独成立即可导致失败**：
1. **离线 cache 中不存在 3.x**（§7.1 已证：只有 2.4.28）⇒ `ETARGET`；
2. **即便联网**，`vue-tsc@3.3.8` 把该包钉死为**精确版本 `2.4.28`（无 `^`前缀）**，
   声明 `^3` 与之冲突 ⇒ lock 不一致，`npm ci` 严格模式必然 `EUSAGE` 失败。

⇒ **该修法会把一个不存在的缺陷变成一个 100% 必现的构建中断。**
（`node_modules/@volar/typescript` 安装后为空，印证 `npm ci` 未成功。）

---

## 6. 影响范围（查清到底哪些 target/skeleton 声明了 `vue-tsc`）

`grep -nE 'vue-tsc|volar|typescript' templates/*/skeleton/package.json` 全量结果：

| skeleton | `vue-tsc` | `typecheck`/`build` 脚本 | lock 内`@volar/typescript` | 需改 |
|---|---|---|---|---|
| `templates/vue.v2/skeleton` | `^3.3.8` | 有 | 2.4.28（传递） | 否 |
| `templates/vue/skeleton` | `^3.3.8` | 有 | 2.4.28（传递） | 否 |
| `templates/vue-cap.v2/skeleton` | `^3.3.8` | 有 | 2.4.28（传递） | 否 |
| `templates/vue-cap/skeleton` | `^3.3.8` | 有 | 2.4.28（传递） | 否 |
| `templates/{laravel,laravel.v2,laravel-cap,laravel-cap.v2}/skeleton` | 无 | 无 | 无 | 否（纯 PHP，不跑 npm） |
| `templates/gin.v2/skeleton` | 无 | 无 | 无 | 否（Go） |

**4 个 vue skeleton 状态完全一致**（都靠传递依赖，都不需改）。
`output/frontend/`（编译产物目录）同样不含该声明，且同样经`npm ci` 装出传递依赖。

⚠️ **纠正任务书的范围判断**：任务书称「影响范围不止 vue.v2，是所有需要 `vue-tsc` 的前端 target」。
**表述正确但结论无意义**——四个 target 一律**不需要改**，
因为它们共用同一套「传递依赖已钉死」的自洽状态。

---

## 7. 环境阻塞（如实登记）

1. **npm 离线 cache 只有 `@volar/typescript@2.4.28` 一个版本**，
   无任何 3.x tarball。⇒ 即便想升 volar 也**无法离线完成**。
   （cache 中 `vue-tsc` 与 `@vue/language-core` 各有 3.3.8 / 3.3.11 两版。）
2. **`npm ci --offline` 大量 `TAR_ENTRY_ERROR connect ECONNREFUSED .../broker.sock`**，
   本机复现 **14+ 次/次**。与任务书第 6 条登记的既有 npm 环境故障同型。
   **本批判定为环境问题，未改代码迎合它**；`npm ci` 最终仍 exit 0。
3. **单次 `npm ci` 耗时约 4 分钟**，`npm run build` 约 2 分钟。
4. **注入 `^3` 的对照实验**：初次后台执行被环境打断，**shell 恢复后已重跑取数**，
   结果为 `npm error code ETARGET`（§5），**结论已从「推断」升级为「实跑验证」**。
5. **宿主 shell 一度持续 `SIGTERM(137)`**：连`echo alive` 都被杀（≥5 次、两种不同命令
   均无进展），致首次 `git add/commit` 失败；shell 恢复后重试成功。
   全程未把未完成的动作写成已完成。
6. **`regress.sh` 的日志路径是全局固定的**（`/tmp/scc-regress/conformance.log`，
   见 `regress.sh:176`），**并行跑两个扩展会互相覆盖日志**。本次因此丢失
   actions.x6 的逐层计数（§3）。⇒ **给后续 agent 的建议：conformance 多扩展
   串行跑，或各自重定向日志**；`regress.sh` 本身不支持并发。

---

## 8. 显式 pending

1. **S7a-1 §7 的根因判断需撤回或更正**：其「2.4.28 无 `runTsc`、须升 3.x」被
   tarball 解包实测推翻；`reports/S7a-1.md` 与 `PROGRESS.md:836-840` 两处
   「缺 `@volar/typescript`」的表述均需修正（本批**无权改 `docs/**`**，故未改）。
2. **`Cannot find module 'volar/typescript'` 这个报错串来源未查明**：
   它既非当前代码可复现的串（实跑为带 scope 的 `.../runTsc`），
   也非任何已装版本会产生的串。疑为历史/环境产物，**建议不要再作为断言引用**。
3. ~~`^3` 对照实验未实跑取数~~ → **已补跑，取数完成**：实跑得
   `npm error code ETARGET / No matching version found for @volar/typescript@^3`（§5）。
   **本条不再是 pending。**
4. **未提交任何依赖代码变更**：`templates/**` 零改动
   （`git status --porcelain -- templates/` = 0 行；本次提交 `templates/` 命中数 = 0），
   无可提交内容。任务书交付项「依赖声明 + 提交」**因前提不成立而未产出**。
5. **本报告已提交**：仅含本文件 1 个文件，提交信息
   `fix(vue): 撤回 volar 依赖声明缺陷——实跑证伪，零代码改动`。
   ⚠️ 提交前宿主 shell 曾持续 `SIGTERM(137)`，首次提交失败；恢复后重试成功，
   **已用 `git show --stat` 复核提交内容范围正确**，非盲报。
   （本文件后续修订以 `--amend` 合入同一提交；amend 对象是**本地未推送**的
   自建提交，未影响任何他人工作。）

---

## 附：命令与取证路径

```bash
# 定位检查（注意 actions.x6 是目录）
grep -rnE 'vue-tdesign|vue-tsc' conformance/            # → 命中 targets.yaml
sed -n '68,81p' templates/vue.v2/target.v2.yaml         # → 实际三步命令

# 传递依赖证据
grep -nE '"node_modules/@volar/typescript"' templates/vue.v2/skeleton/package-lock.json
sed -n '1943,1958p' templates/vue.v2/skeleton/package-lock.json  # → vue-tsc 依赖精确钉 2.4.28

# 证伪（隔离副本，零改动）
cp -R templates/vue.v2/skeleton/. /tmp/vue-repro/
cd /tmp/vue-repro && npm ci --offline && npm run typecheck && npm run build
rm -rf node_modules/@volar && npm run typecheck        # → exit 1，跑Tsc 报错

# 证伪 S7a-1 的建议修法：注入 "^3" 后 npm ci 直接 ETARGET（§5）
cp -R templates/vue.v2/skeleton/. /tmp/vue-v3/
# 仅改 package.json 加 "@volar/typescript": "^3"，锁文件不动
cd /tmp/vue-v3 && npm ci --offline      # → ETARGET: No matching version found

# 回归
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance targets.x6
```