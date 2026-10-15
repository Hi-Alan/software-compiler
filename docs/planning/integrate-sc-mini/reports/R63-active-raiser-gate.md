# R63 — Active ⇒ raiser 闸门

**基线 SHA**:`eb5b4584aed239840403243f24b1d8f72d4f75a6`(`git rev-parse HEAD`,与派发一致)

**任务**:补上 `TestActiveAnalysisCodesHaveARaisingSite` 名字与注释承诺、正文却缺失的 Active 半边断言,使「StatusActive ⇒ 存在 raiser」这条语义真正被钉住。**本批补断言,不改名**。

**文件域**(遵守):可改 `internal/diagnostic/analysis_codes_test.go`;可新增本报告。阶段 3 临时改过 `internal/diagnostic/codes.go`,已还原。未触碰 `internal/conformance/targetlayer.go`、`.workbuddy/memory/2026-10-14.md`、`PROGRESS.md`、`DECISION-R63-*`。未执行 `git add` / `git commit`。

---

## 阶段 0 — 现状事实(只读)

### 0.1 既有测试确实只断言 Reserved 半边

`internal/diagnostic/analysis_codes_test.go:141-204` 的 `TestActiveAnalysisCodesHaveARaisingSite`:

- 注释(:141-153)自称是「the Status-vs-consumer check」,并称「a code is Active exactly when a raising call site exists」(该句同时逐字出现在 `codes.go` 注册表注释中,见 0.3)。
- 正文(:161-174)只构造 `reserved` 集合(`d.Status == diagnostic.StatusReserved`)。
- 断言(:184-203)只做一件事:**对每个 Reserved 码,若扫描结果里有非自证站点命中,则报错**(「a Reserved code must not be raised」)。
- **全文没有任何针对 `StatusActive` 的断言**。这正是 `codes.go:263-264` 逐字承认的「`TestActiveAnalysisCodesHaveARaisingSite` enforces the **Reserved half**」。

结论:名实不符属实。Reserved 半边已实现且**未被改动**(新断言另起函数,见阶段 1)。

### 0.2 `scanCodeLiterals` / `repoRoot` 语义

`scanCodeLiterals`:`internal/diagnostic/codes_lockstep_test.go:118`;`repoRoot`:`codes_lockstep_test.go:186`。

- **扫哪些文件**:从 `repoRoot` 起 `filepath.Walk`,只处理 `*.go`;跳过目录 `.git` / `node_modules` / `vendor`(:126-132)。**包含 `_test.go`**——注释(:136-140)明确「Test files are included」,唯一被排除的是 `codes_lockstep_test.go` 自己(它含未注册的负例字面量)。因此 `analysis_codes_test.go` **会**被扫描。
- **返回形态**:`map[string][]string`,键是码,值是站点切片,每个站点是 `"path:line"`,path 为相对仓库根的路径(:163 `fmt.Sprintf("%s:%d", rel, line)`)。
- **扫的是什么**:用 `go/ast` 只取 `*ast.BasicLit` 且 `Kind == token.STRING`(:150-158),再用 `codeToken` + `hasNamespace` 过滤。**只扫 Go 字符串字面量,不扫注释**——注释不是 BasicLit,天然不会被计入。字符串里的偶然命中(如 `"POST /PRES-034/..."`)会被计入,这是本扫描器的已知宽口径(见 0.3 风险评估)。
- **既有「按路径排除」惯例**:有。正文 `analysis_codes_test.go:194-199` 已有两处 `continue`,分别排除 `internal/diagnostic/analysis_codes_test.go` 与 `internal/diagnostic/codes.go`。新断言沿用同一路径字符串约定,不新造惯例。

### 0.3 `codes.go` 对两个 Status 的**逐字**定义

`internal/diagnostic/codes.go:20-30`(逐字引用):

```go
// Status distinguishes codes the compiler can raise today from codes that are
// registered ahead of the implementation that will raise them.
type Status string

const (
	// StatusActive marks a code that call sites may raise today.
	StatusActive Status = "active"
	// StatusReserved marks a code whose number is claimed and whose meaning is
	// fixed, but which no call site raises yet. Reserved codes exist so that a
	// later task can land the check without renumbering.
	StatusReserved Status = "reserved"
)
```

注册表内的二次陈述(`codes.go:259-267`,逐字):「**StatusActive = the code is raised somewhere; StatusReserved = the number is allocated and its meaning is fixed, but nothing raises it yet. So a code is Active exactly when a raising call site exists, and TestActiveAnalysisCodesHaveARaisingSite enforces the Reserved half by scanning the tree.**」

⇒ 语义锚点:`StatusActive` 的定义是「call sites may raise today / the code is raised somewhere」。新断言即照此定义实现:**Active 码必须存在一个(注册表与测试文件之外的)raiser 站点**。断言与定义一致,不与直觉一致。

### 0.4 Active 分析码准确计数

- 匹配 `analysisCodePattern`(`PRES-0(3[3-9]|4[0-7]|6[1-6]|8[69])`)的注册行:**21 行** = **20 个 `StatusActive`** + 1 个 `StatusReserved`(PRES-040)。
- `PRES-086` / `PRES-089` 在 `codes.go` 中**不存在**(grep 命中 0 行),故模式第三分支当前为空匹配。
- 另有 `WIRE-014`(`codes.go:304`)为 `StatusReserved`,但不在`PRES-*` 形态内,测试单独列出(既有 `wire014` 常量)。不计入「分析码」计数。
- **统计手段**:`git show HEAD:internal/diagnostic/codes.go | /usr/bin/grep -cE '\{Code: "PRES-0(3[3-9]|4[0-7]|6[1-6]|8[69])"'`(=21)与同式再 `grep -c StatusActive`(=20)/`StatusReserved`(=1)。行号经 `git show` 核实,:268-288。

**因此:今天 Active 分析码 = 20 个。**

---

## 阶段 1 — 断言设计与出口

### 设计

新增函数 `TestActiveAnalysisCodesHaveARaisingSiteActiveHalf`(`analysis_codes_test.go:249`)。逻辑:

1. 构造 `active` 集合:遍历 `diagnostic.AllCodes()`,对 `wire014` 与匹配 `analysisCodePattern` 的码,取 `StatusActive` 者。
2. `len(active) == 0` ⇒ `t.Fatal`(防真空通过:集合空意味着注册表或模式变了,不是"干净")。
3. `found := scanCodeLiterals(t, repoRoot(t))`——**复用既有扫描器,不新写第二套**。
4. 对每个 Active 码:若 `found[code]` 不存在 ⇒ `Errorf`(全仓无任何 Go 字符串字面量提到它);否则遍历站点,只要存在一个站点其文件**既不是** `internal/diagnostic/codes.go` **也不是** `internal/diagnostic/analysis_codes_test.go`,即判为「有 raiser」;否则 `Errorf`。

### 为什么这样排除自证

两个被排除的文件都是「**只命名不 raising**」的:

- `internal/diagnostic/codes.go` —— 注册表行**承载**该码的 Status。它必然提到该码,但「声明 status」不等于「有 consumer」。若不排除,任何 Active 码都能靠注册表行自证通过,断言退化为恒真。
- `internal/diagnostic/analysis_codes_test.go` —— 本文件**列出**它期望为 Active 的码(经由 `analysisCodePattern` 的期望集合)。若不排除,断言只会证明「测试与自己一致」,不证明生产侧存在 raiser。

⇒ 排除后,「存在 raiser」才指向**测试与注册表之外**的调用点。

### 为什么另起函数(而非并入同一函数)

1. 既有 Reserved 半边断言得以**逐字不动**(满足「保留既有断言原样不动」的最强读法)。
2. 既有函数在 `len(reserved)==0` 时 `t.Skip`(:175-181);这是一个**合法的未来状态**(全 Active)。若把 Active 断言追加在该 skip 之后,恰好在最需要它的那个状态下被静默跳过。另起函数可保证 Active 断言**无条件运行**。

命名:Go `-run` 对测试名做**非锚定子串/正则匹配**,`TestActiveAnalysisCodesHaveARaisingSiteActiveHalf` 含子串 `TestActiveAnalysisCodesHaveARaisingSite`,故任务给定的出口命令能同时匹配新函数(实跑已验证,见下)。

### 阶段 1 出口(硬)

```
go test ./internal/diagnostic/ -run TestActiveAnalysisCodesHaveARaisingSite -v
```

结果:**绿**。

```
--- PASS: TestActiveAnalysisCodesHaveARaisingSite (0.07s)
--- PASS: TestActiveAnalysisCodesHaveARaisingSiteActiveHalf (0.06s)
ok  	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.599s
```

注:既有 Reserved 半边函数打印的是 `PASS` 而非 `SKIP`,说明 `reserved` 非空(PRES-040 与 WIRE-014),其断言真实执行,未被新函数掩盖。

⇒ 20 个 Active 码**全部**在注册表与测试文件之外存在 raiser 站点(集中在 `internal/analytics/validate.go`、`sqlgen.go` 等)。未触发「红 ⇒ 停」分支,无需撤销施工、无需列失败清单。

---

## 假阴性风险声明(绿 ≠ 在管这件事)

`scanCodeLiterals` 的宽口径带来一个**必须显式声明的假阴性风险**:

- 它扫描**任意**非 lockstep 的 Go 文件里的字符串字面量,**包含其它包的 `_test.go`**。因此,一个码若**只**出现在别的包的测试期望里(例如某 conformance 测试的 `[]string{"PRES-044"}`),也会**满足**本断言——尽管没有任何生产调用点 raising 它。
- 即:本闸门排除的是「**编号从未被任何地方接线**」;它**不能**证明「**存在非测试的生产调用点**」。这一档更强的语义,需要改造 `scanCodeLiterals` 区分生产/测试文件,属另一层改动,超出本批范围。
- 反向的宽口径:字符串里**偶然**包含码形状(如某路径串含 `PRES-034`)也会被计入。故「绿」应读作「编号至少在一个字符串字面量里出现过」,而非「有语义正确的 raiser」。
- 注释**不会**被误计(scanner 只取 `ast.BasicLit` 的 STRING,注释不是节点),这一点是确定的。

结论:闸门钉住的是**Registered/Active 与"被提到"之间的一致性**,是消除 PAT-RPT-028 式静默漂移(Active 却零接线)**必要但非充分**的一道闸。上述假阴性档位留作未决项。

---

## 阶段 2 — 门禁

| 项 | 命令 | 结果 |
|---|---|---|
| 定向 | `go test ./internal/diagnostic/ -run 'TestActiveAnalysisCodesHaveARaisingSite\|TestEveryCodeLiteralIsRegistered\|TestAnalysisCodesMatchMappingTable' -v` | **全 ok**(3 个函数 + 新函数,均 PASS) |
| 构建 | `go build ./...` | **exit 0** |
| 全量 | `go test ./...` | **20 包 ok / 0 FAIL**(FAIL 行数 0) |
| 格式 | `gofmt -l internal/diagnostic/analysis_codes_test.go` | **输出为空** |

全量测试无其它红。未修任何生产者,未改任何既有断言。

---

## 阶段 3 — 突变验证(证明新断言承重)

采用**首选一行语义突变**(存在 Reserved 分析码 PRES-040,其无 raiser,满足首选条件):

- **先决核实**:`PRES-040` 在注册表与测试文件之外**零命中**(`/usr/bin/grep -rn 'PRES-040' --include='*.go' .` 排除两文件后 exit=1,无输出)。⇒ 它是合法突变靶。
- **突变点**:`internal/diagnostic/codes.go:275`,把 `PRES-040` 的 `Status: StatusReserved` 临时改为 `Status: StatusActive`(仅此一处、仅此一行)。
- **只跑目标测试**:

```
go test ./internal/diagnostic/ -run TestActiveAnalysisCodesHaveARaisingSite -v
```

- **变红的断言**:`TestActiveAnalysisCodesHaveARaisingSiteActiveHalf`,精确指名:

```
analysis_codes_test.go:295: PRES-040 is Active but its only mentions are the registry row and
this test's expectation list — no raising site exists. Flip it to Reserved or add the raiser
--- FAIL: TestActiveAnalysisCodesHaveARaisingSiteActiveHalf (0.07s)
FAIL	github.com/Alan/SoftwareCompiler/internal/diagnostic	0.531s
```

⇒ 新断言**确实承重**:把一个无 raiser 的码翻成 Active,唯有它变红。旧函数 `TestActiveAnalysisCodesHaveARaisingSite` 在同一次突变下仍 `PASS`——正是「只查 Reserved 半边」的实证。

- **连带情况**:按任务只跑目标测试判定。突变期未跑其它测试,故不宣称连带实测结论。按代码推理(未实测、仅推理):`TestAnalysisCodesMatchMappingTable` 与 `TestEveryCodeLiteralIsRegistered` 不读 Status,应不受影响;Reserved 半边函数的 `reserved` 集合会失去 PRES-040 但保留 WIRE-014,故不会因集合空而 skip。

- **还原证据**:`git checkout -- internal/diagnostic/codes.go`;还原后 `git diff --name-only`:

```
.workbuddy/memory/2026-10-14.md
internal/conformance/targetlayer.go
internal/diagnostic/analysis_codes_test.go
```

`internal/diagnostic/codes.go` **已不在列表中**(`git diff --stat -- internal/diagnostic/codes.go` 亦为空),即还原干净。还原后目标测试复绿(`ok`)。前两行是兄弟会话在途未提交改动,与本任务无关、未触碰。

---

## 未决项

1. **假阴性档位**:闸门接受「其它包测试期望里的提及」作为 raiser 证据,不能证明非测试生产调用点存在。若要收紧,需让 `scanCodeLiterals` 能区分生产/测试(或为 Active 断言单独加生产路径过滤),属对共享扫描器的改动,建议另开小批。
2. **字符串偶然命中**:路径串/消息串中偶然出现码形状亦计入,进一步放宽。与未决项 1 同源。
3. **命名债务**:`TestActiveAnalysisCodesHaveARaisingSite` 现在名(Active)与其 body(Reserved)仍不符,本批按指示**未改名**,改由新函数 `...ActiveHalf` 补齐。若后续要正名,建议将旧函数更名为 `TestReservedAnalysisCodesHaveNoRaisingSite`,并把新函数提名为 `TestActiveAnalysisCodesHaveARaisingSite`。
4. **PRES-086/089 空档**:`analysisCodePattern` 第三分支 `8[69]` 当前在注册表零匹配。属模式预留,非本批范围,仅记录。

---

## 后续更正(2026-10-15 · lead 收口)

- 🔴 **未决项 3 已当场结清,不再留作债务**:未决项 3 建议的「正名」在 lead 收口时**已执行** ——
  `internal/diagnostic/analysis_codes_test.go` 的旧函数更名为 `TestReservedAnalysisCodesHaveNoRaisingSite`(其 body 一直只查 Reserved 方向),
  本批新增的函数提名为 `TestActiveAnalysisCodesHaveARaisingSite`(即本报告通篇写作 `...ActiveHalf` 的那一个);
  `internal/diagnostic/codes.go:259-267` 中逐字引用旧名的注释已同步改为引用两个新名。
  **理由**:批内只新增 `...ActiveHalf`、把错名函数原样留着,会造成「名字正确的那个做 Reserved 检查、名字错误的那个做 Active 检查」,
  比修前更难读 —— 缺口(**名实不符**)并未闭合,只是被绕开。
- ⚠️ **本报告正文里的 `...ActiveHalf` 名称现已不存在**:凡读到「突变使 `...ActiveHalf` 变红」处,
  请对应到**今天名为 `TestActiveAnalysisCodesHaveARaisingSite`** 的函数(**断言体未变,故阶段 3 的突变承重证据仍然有效**)。
- 正名后 lead 复核(实跑):`git grep 'ActiveHalf' -- '*.go'` **零命中** · `gofmt -l internal/diagnostic/` 空 · `go build ./...` exit 0 ·
  两个方向均 **PASS**(`TestReservedAnalysisCodesHaveNoRaisingSite` + `TestActiveAnalysisCodesHaveARaisingSite`) ·
  **全量 `go test ./...` = 20 包 ok / 0 FAIL**。

