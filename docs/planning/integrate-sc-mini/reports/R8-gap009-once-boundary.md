# R8 GAP-009：v2 once 声明路径越界校验

- **提交**：`e1b6d6a`（分支 `integrate/sc-mini`）
- **改动文件**：`internal/render/overlay_registry.go`、`internal/render/v2/target.go`、
  `internal/render/v2/pipeline_test.go`
- **日期**：2026-10-11

---

## 1. 结论摘要

**GAP-009 不是「无可利用面」，而是一条真实可达的越界写。** 任务交办时 lead 给出的前提
（「v2 的 `paths` 表没有字面量槽位 ⇒ 构造不出等价攻击输入」）经代码核实**不成立**，已推翻。
修复已落地：v2 与 v1 现在共用同一条越界校验规则。

| 项 | 交办时的判断 | 实测结论 |
| --- | --- | --- |
| 可利用性 | 预期不可利用 | **可利用**（`../` 越界写，实测文件落到输出目录之外） |
| 绝对路径 `/etc/passwd` | 预期不可构造 | 构造得出，但被 `filepath.Join(root, …)` 折叠进 root，**不外泄** |
| 相对路径 `../outside.php` | — | **外泄**，写入输出树之外 |

---

## 2. v1 校验位置

| 位置 | 内容 |
| --- | --- |
| `internal/render/overlay_registry.go:94`（修复前） | `normalizeOncePaths` —— v1 的 `once` 声明校验：空串、`/` 开头绝对路径、`..` 逃逸 |
| `internal/render/overlay_registry.go:77` | `LoadOverlayRegistry` 的唯一调用点，registry 加载即校验 |
| `internal/compile/manifest_test.go:427` | `TestOnceDeclarationValidation`，6 个子用例锁定上述行为 |
| `internal/compile/compile.go:659` | `declaredOnceOutputs` → `pipeline.OnceOutputsForTarget` → `render.LoadOverlayRegistry`，v1 编译路径经此校验 |

v1 的判定是**加载期**拒绝：registry 一旦声明越界路径，整个编译失败。

---

## 3. v2 缺口成因

v2 的 overlay 声明确实没有 v1 那样的字面量路径字段：

- `internal/render/v2/registry.go:73` —— `Overlay.Slot string`，只承载**槽位名**，不承载路径。
- `internal/render/v2/registry.go:208` —— 加载期只校验「槽位必须在 `paths` 表中声明过」。

但**槽位名不是路径本身**。路径在 `internal/render/v2/target.go` 的 `Target.Slot` 里现算：

```go
tpl, _ := template.New("slot:" + name).Parse(raw)   // raw 来自 t.Paths[name]
tpl.Execute(&buf, ctx)                              // 对 IR 上下文展开
out := buf.String()
if t.Root != "" { out = filepath.Join(t.Root, out) } // 直接交给 writer
```

`Paths` 的类型是 `map[string]string`，值是 **Go 模板**（如 `templates/laravel.v2/target.v2.yaml:191`
的 `"database/migrations/{{ .Timestamp }}_{{ .Index }}_create_{{ .Entity.Table }}_table.php"`）。
所以 v2 的槽位是一个**路径表达式**，展开结果才是落到磁盘的路径 —— 而展开结果**从未被校验**。

**缺口的准确表述不是「v2 少了一道针对字面量的校验」，而是「v2 的路径来自模板展开，
展开产物没有过 v1 那道关」。** 形态不同不等于豁免：闸门该拦的是「写到输出树之外」这件事，
不是「用哪种语法写出来的路径」。

下游无兜底：`internal/render/v2/emit.go:31`（`Write`）与 `:42`（`WriteOnce`）都只是
`filepath.Join(w.root, rel)` 后直接 `os.WriteFile`，不做边界检查。

---

## 4. 可利用性实测

用一个一次性探测测试（`zz_probe_test.go`，已删除，不在提交内）驱动真实
`RenderBackend`，把 fixture 的 `routes` 槽改成越界路径，并置 `once: true`：

```
PROBE[parent escape]  rel="../../escaped.php"  err=<nil>
PROBE file written at /var/folders/.../T/escaped.php   ← 输出目录之外，确认外泄
```

三条结论，逐条对应 lead 的前提：

1. **`../` 逃逸 —— 成立且外泄。** `../../../escaped.php` 经 `filepath.Join` 折叠后仍是
   `../../escaped.php`，`os.WriteFile` 把文件写到了输出目录之外（`T/escaped.php`）。
   `once: true` 时同样成立：该路径被登记进 manifest 成为「开发者拥有、永不清除」的文件。
2. **绝对路径 —— 构造得出，但被 root 折叠挡住。** `/tmp/pwned_absolute.php` 展开后经
   `filepath.Join("backend", …)` 变成 `backend/tmp/pwned_absolute.php`，落在树内。
   **lead 关于绝对路径的判断是对的**，但它只覆盖了绝对路径这一半。
3. **深层逃逸 —— 受权限限制而非校验拦截。** `a/../../../../../../tmp/pwned_deep.php`
   报 `mkdir /var/folders/lb/tmp: permission denied` —— 是文件系统拒绝，不是校验拒绝。
   换一个可写目录同样会写出去。

**为何 lead 的核实会漏掉这一半**：`paths` 的值确实不是纯字面量，但「不是字面量」只说明
**不能直接照抄 v1 的 `/etc/passwd` 用例**，不等于**无法表达越界路径**。`../` 是纯字面量就能写的，
连模板展开都不需要 —— 缺口比原判断更靠前一层。

**攻击面**：需要能写 `templates/*.v2/target.v2.yaml`。这是模板作者权限，不是任意输入可达，
因此定级为「模板作者可越界写」而非「任意输入 RCE」。但 A 批已把默认管线翻成 v2，
该路径是**默认可达**的代码路径，且越界写的产物会被 manifest 记为 once 文件长期留存。

---

## 5. 修复方案

**DRY：抽出 v1 的规则，v2 复用，不复制第二份。**

1. `internal/render/overlay_registry.go` —— 把 `normalizeOncePaths` 的内层判定抽成导出函数
   `render.NormalizeOutputPath(raw, source string) (string, error)`；
   `normalizeOncePaths` 改为逐条调用它。**校验语义逐字不变**，v1 行为零变化。
2. `internal/render/v2/target.go:486` —— `Target.Slot` 在模板展开后、拼 root 前调用
   `render.NormalizeOutputPath`；越界即返回错误，与 v1 同样在**产出任何文件之前**失败。

导入方向已核实：`internal/render/v2/pipeline.go:14` 本就 import `internal/render`，
无循环依赖，只需在 `target.go` 补一条 import。

校验点选在**展开后**而非展开前：模板语法 `{{ .Entity.Name }}` 本身无害，
危险的是它渲染出来的字节 —— 只有展开结果才是磁盘上的路径。错误信息带上
`target.v2.yaml` 路径，指向可编辑的文件。

### 行为对照

| 输入 | 修复前 v2 | 修复后 v2 | v1 |
| --- | --- | --- | --- |
| `../../escaped.php` | 写到输出树外 | 拒绝（`escapes the output directory`） | 拒绝 |
| `a/../../outside.php` | 写到输出树外 | 拒绝 | 拒绝 |
| `/etc/passwd` | 折叠进 root | 拒绝（`must be relative`） | 拒绝 |
| `a/../routes/api.php` | 正常 | 正常（归一为 `routes/api.php`） | 正常 |
| 空串 | 写入异常路径 | 拒绝（`is empty`） | 拒绝 |

最后一行是顺带收紧：v2 原先的空展开会拼出 root 本身。这是同一函数覆盖的输入，未外扩改动范围。

---

## 6. 「塞垃圾变红」验证记录

按项目纪律，提交前验证新测试**确实能变红**：

1. 先确认带修复时 `TestSlotRejectsPathsOutsideOutputRoot` 为 **PASS**。
2. **塞垃圾**：把 `target.go` 里的校验块整段删除（`out := buf.String()` 直接返回），
   先因 `render` 包「imported and not used」编译失败 —— 这是**假红**，不算数。
3. 补 `_ = render.NormalizeOutputPath` 让其可编译后重跑，得到**真红**：

```
--- FAIL: TestSlotRejectsPathsOutsideOutputRoot (0.01s)
    --- FAIL: .../parent_escape_rejected    expected "../../escaped.php" to be rejected
    --- FAIL: .../nested_escape_rejected     expected "a/../../outside.php" to be rejected
    --- FAIL: .../absolute_rejected          expected "/etc/passwd" to be rejected
```

3 个否定用例全红，正向用例（`a/../routes/api.php`）仍绿 —— 证明测试**咬住的正是那道校验**，
而不是别的东西。

4. **回滚**：`cp` 备份还原。备份是在插入 `_ = err` 之后拍的，残留了一行垃圾注释，
   已用 Edit 工具删除并复核（`grep GARBAGE` 为空、`gofmt -l` 为空、`go build ./...` 通过）。
   一次性探测文件 `zz_probe_test.go` 已删除。

---

## 7. 回归摘要

```
regress.sh test ./internal/render ./internal/render/v2 ./internal/render/pipeline ./internal/compile
  PASS  ./internal/render
  PASS  ./internal/render/v2
  PASS  ./internal/render/pipeline
  PASS  ./internal/compile
```

`internal/compile` 通过 ⇒ v1 的 `TestOnceDeclarationValidation` 6 个子用例未受影响，
即重构 `normalizeOncePaths` 未改变 v1 语义。

全量 `./internal/...`（18 个有测试的包，`regress.sh test -r Test`）：

```
ok  internal/analytics / bir / buildinfo / compile / conformance / diagnostic /
    expression / lower / pass / pattern / presentation / projection /
    projection/wire / render / render/pipeline / render/v2 / sra/golden / tir2
FAIL 计数 = 0
```

未使用 `--level 2`，未触发前端 typecheck。gofmt：三个改动文件均干净（改前已确认干净）。

---

## 8. 未完成项 / 遗留

1. **`gap.md` 未更新**。GAP-009 登记的「当前无可利用面」已被本报告推翻，
   状态应改为已修复且**实际可利用**。未改是因为交办限定「只碰这一个缺口」，
   `gap.md` 属lead 的裁决面，留给 owner。
2. **`manifest_test.go:410-426` 的注释已过时**：它写着「v2 下四个否定用例是
   空过的（vacuously），这是格式差异不是 v2 宽松」。本次修复后该说法不再准确
   （v2 现在真的会拒）。未改：该文件属 v1 测试族，且 lead 交代不动 `internal/pass`
   的取证线文件，`manifest_test.go` 紧邻其上，**建议 owner 裁决时一并订正**。
3. **未跑 conformance 全量**（交办明确禁止）。已跑 `internal/conformance` 包测试，通过。
4. **绝对路径的折叠依赖 root 非空**。`target.go:356` 已强制 `root` 必填，
   故 `filepath.Join` 恒定折叠绝对路径；但本次修复让绝对路径在**折叠前**即被拒绝，
   不再依赖这条隐式保证 —— 这是修复的附带收益，非刻意设计。