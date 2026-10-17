# R69 收口 —— §3 #26 / #27

**结论**：#26 闭合（删孤儿断言链 + 两处无读者字段）。#27 **停住并回退**：`vue-cap` 变红的成因是「布局载体」为 vue 独有机制，不是「漏测已有目标」，故按令不改模板、不放宽断言。

## #26 删掉 `absent_frontend_mentions` / `expect_resource_fields`

改动（`internal/conformance/negativepatch.go` 净 −76 行；`interact.x6/manifest.yaml`）：
1. 删 `assertFrontendOutputOmits`（原 `:518-571`）：唯一读点在它自己体内，全仓无调用点。
2. 删 `manifestTest.ExpectResourceFields`/`AbsentFrontendMentions`、`positivePatchCase` 两同名字段、`loadPositivePatchCases` 两行赋值、`declares no assertion` 守卫（原 `:249-259`）对应对。
3. `interact.x6/manifest.yaml`：删 `:289` `absent_frontend_mentions: ["ssn"]` 与 `:290-291` `expect_resource_fields`；`:262` 注释改写为「已退役 + 成因 + 不接回 v1」的**记录**而非删除。
4. 两处因删字段而悬空的注释引用一并改（`AbsentResourceFields` 的「its mirror」、后端孪生注释里的 `AbsentFrontendMentions`）。

- **无装载失败**：`yaml.Unmarshal` 非严格模式；`t0.advisory_is_frontend_only` 仍有 `expect_codes` + `absent_backend_artifact_contains`，守卫不触发。未改任何解析器。
- **代价（须知）**：v2 正向用例确实产出 `output/frontend`，该断言若接线是可跑的；删后本仓**再无门控读「已生成前端产物里是否出现 `ssn`」**（`absent_backend_*` 只扫 `.php/.go/.sql`）。
- 证据：`regress.sh conformance interact.x6` → **T0 61 passed / 0 skipped**（单扩展、脚本内 `--level all`、2026-10-17 未提交工作区、`regress.sh` 已删）。

## #27 停住：遍历两目标后，cap 只在第 4 条断言上红

实测（临时探针，跑完即删；同一拒绝态 wire + 同一 `patch`）：

| target | filterShapes | relColumns | fetchCall | `"filter-bar"`/`"related-list"` |
|---|---|---|---|---|
| vue | false ✅ | false ✅ | false ✅ | true ✅ |
| vue-cap | false ✅ | false ✅ | false ✅ | **false ❌** |

- 根因：`templates/vue-cap/overlays/list.vue.jet:246` 只有 `{{- if .Filters }}`，cap **不读布局树**，区域由 shape 驱动；第 4 条断言查的恰是「布局载体仍到页」，cap 上没有对象可查。前三条拒绝断言 cap 全过 ⇒ 拒绝语义本身无缺口。
- 判定：被测机制是 vue 独有的 ⇒ **不是漏测**。已把 `renderRealList(t, "vue", …)` 回退，函数注释改写为 `SCOPE: vue only` 并写明上表与原因。**未改模板、未放宽断言**。该条仍留 §3 #27 待裁，两个选项：给 cap 一个等价载体，或第 4 条按 target 分叉（需 owner 批）。
- 证据：`regress.sh test ./internal/render/v2` → PASS（含改动前后两次）。

## 未触碰
#23/#24/#25/#28、S6b-B §9 七项、PRES-073、`code-mapping.md` 统计、T2 24 条、KERN-023/024/025、visits 内层孔、`projection.go`、`packages/analytics-laravel/**`、`targetlayer.go`、`AGENTS.md`、`templates/**`。**未提交**。

## 旁注（须 owner 知悉）
1. 本会话期间**兄弟会话**把 HEAD 从 `a85db84` 推到 `4f4f2d6`（含 `1b05ee4` 大提交），`pipeline_frontend_blocks_l4_test.go` 由未跟踪变已跟踪 ⇒ 本批 diff 现以 `4f4f2d6` 为基线。提交非本会话所为。
2. 同族死读者未动（超 #26 范围）：`absent_resource_fields`/`expect_page_columns`/`absent_page_columns`/`expect_field_authorizations`/`absent_field_authorizations`/`expect_write_rejected_fields`/`absent_write_rejected_fields` 在 `runPositivePatchCase` 同样无读者。
3. `interact.x6/manifest.yaml:256` 注释「(no expect_codes)」与 `:292` 已有 `expect_codes` 不符（先于本批，未改）。
