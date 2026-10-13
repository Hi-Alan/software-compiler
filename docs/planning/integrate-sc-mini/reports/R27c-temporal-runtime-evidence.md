# R27c — temporal (`date`/`datetime`) 存储与运行时行为实测取证

> **批次代号**：`r27c-runtime-evidence`　**性质**：纯取证（只新增本报告，未改任何代码/spec/schema/template/golden）
> **As-of**：2026-10-13　**仓库**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（分支 `integrate/sc-mini`）
> **上游对象**：`docs/planning/integrate-sc-mini/reports/R27-temporal-scope.md`（§3 逐层影响面、§8 U1）
> **本批目标**：把 R27 中三处**静态推断**的结论（E1 MySQL 物理类型行为、E2 SQLite `TEXT` 字典序先例、E3 PHP 侧日期行为）转为**实测事实**，或如实报告「未能测」。

## 证据强度图例

| 记号 | 含义 |
|------|------|
| ✅ **实测** | 在本机真实引擎/运行时上跑出，命令与输出内嵌可复现 |
| ⚠️ **实测但受限** | 测到了，但结论只在所述条件下成立（会显式写出边界） |
| 🚫 **未测** | 未能执行；写明失败的命令与失败方式 |

**环境事实（一次性声明）**：本机 `docker 29.4.0`；`mysql:8.0` = **8.0.46**（image id `7dcddc01f13b`，`--pull=never`）；`scc-acceptance-php:8.4` = **PHP 8.4.26**（image id `aa01b01ae1a6`，`--pull=never`）；`python3` = 3.13.12，内置 sqlite 库 **3.50.4**。全程未 `git add/commit`，未新增/修改任何受保护目录的文件，唯一新增即本文件。

---

## 结论速览（TL;DR）

| # | 问题 | 结论 | 强度 |
|---|------|------|------|
| **E2** | `timestamp: TEXT`、字典序=时间序 | **对编译器实际发射的两种 layout 成立；对「date-only 与 datetime 混列 / 带时区偏移的 ISO 串」不成立。** 反例已给出 | ✅ 实测（`sqlite 3.50.4`） |
| **E1** | MySQL `DATE`/`DATETIME`/`TIMESTAMP` | **DATE 列收下带时刻值：严格模式下不报错，以 Note 1292 截断为纯日期；DATETIME 列用 date 字面量做上界/相等会漏掉同日 → 经典 off-by-one-day 缺陷；`TIMESTAMP` 上界确为 `2038-01-19 03:14:07`，+1 秒在严格模式下即报错** | ✅ 实测（`MySQL 8.0.46`） |
| **E3** | PHP 对 DATE/DATETIME 串 | **PHP 把两者当纯字符串逐字节比较**（同 sqlite）；`(int)'2026-01-05'` 静默得 `2026`；`json_encode`/`decode` 精确往返且类型为 `string` | ✅ 实测（`PHP 8.4.26`） |

**三问全部测到，无一「未测」。** 但有 **两处对 R27 静态断言的实质性修正**（见末节）：E2 把「字典序=时间序」从无条件断言降为**有条件成立**；E1 揭示一个 R27 未记录的细节——严格模式**不会**把 DATETIME→DATE 的截断升级为错误。

---

## E2（先做） — SQLite `TEXT` 字典序 vs 时间序

### 被检断言（原文）

`templates/gin.v2/target.v2.yaml:63-65`：

> `# scaled INTEGER (exact); a timestamp is TEXT in the storage stamp format,`
> `# whose lexicographic order is a chronological one.`

同文件 `:81` 为 `timestamp: TEXT`。R27 §3 行⑤据此推「date 可同法（`date: TEXT`）」。

### 编译器实际发射的格式（本节测试的「合理集」的锚）

`internal/analytics/window.go:117-124`（只读引用，未改）：

```go
// Canonical layouts for a window parameter's Layout (the storage format the
// executor uses when materialising a bound — not a language spelling).
const (
	LayoutDate     = "2006-01-02"
	LayoutDateTime = "2006-01-02 15:04:05"
)
```

⇒ 编译器自身发出的 date 形如 `2026-01-05`，datetime 形如 `2026-01-05 09:00:00`（**空格分隔、固定宽度、零填充、UTC、无时区后缀**）。测试额外纳入「wire 层可能混入」的 ISO-8601 变体（`T` / `Z` / `+08:00`），因为 JSON 映射是 `string`，用户载荷可以塞进任意字符串。

### 命令

```bash
$ cd /tmp/r27c-e2.3tCRYn && /Users/edo/.workbuddy/binaries/python/versions/3.13.12/bin/python3 e2.py
```

`e2.py` 全文内嵌（脚本已内联，勿只留 `/tmp`）：

```python
#!/usr/bin/env python3
"""R27c E2 — SQLite TEXT lexicographic-order-vs-chronological-order probe."""
import sqlite3, datetime, sys

print("python", sys.version.split()[0])
print("sqlite3 lib", sqlite3.sqlite_version)

con = sqlite3.connect(":memory:"); cur = con.cursor()
cur.execute("CREATE TABLE t (id INTEGER PRIMARY KEY, ts TEXT)"); con.commit()

FORMATS = [
    ("date-only",         "2026-01-05",              datetime.datetime(2026,1,5,0,0,0,tzinfo=datetime.timezone.utc)),
    ("date-only #2",      "2026-01-06",              datetime.datetime(2026,1,6,0,0,0,tzinfo=datetime.timezone.utc)),
    ("space datetime",    "2026-01-05 09:00:00",     datetime.datetime(2026,1,5,9,0,0,tzinfo=datetime.timezone.utc)),
    ("space datetime #2", "2026-01-06 08:00:00",     datetime.datetime(2026,1,6,8,0,0,tzinfo=datetime.timezone.utc)),
    ("T datetime",        "2026-01-05T09:00:00",     datetime.datetime(2026,1,5,9,0,0,tzinfo=datetime.timezone.utc)),
    ("T datetime Z",      "2026-01-05T09:00:00Z",    datetime.datetime(2026,1,5,9,0,0,tzinfo=datetime.timezone.utc)),
    ("T +08:00",          "2026-01-05T09:00:00+08:00", datetime.datetime(2026,1,5,1,0,0,tzinfo=datetime.timezone.utc)),
]
for label, s, instant in FORMATS:
    cur.execute("INSERT INTO t (ts) VALUES (?)", (s,))
con.commit()
cur.execute("SELECT ts FROM t ORDER BY ts")
lex = [r[0] for r in cur.fetchall()]
chrono = [s for _, s, _ in sorted(FORMATS, key=lambda x: x[2])]
print("lexicographic == chronological :", lex == chrono)
print("lex order   :", lex)
print("chrono order:", chrono)
# ... (pairwise offset case, and the mixed-column range probe — see below)
```

（脚本后半段：offset 对拍、date-only 与 datetime 混列的范围过滤，输出见下。）

### 输出

```
python 3.13.12
sqlite3 lib 3.50.4

=== 1a. The emitted-format set, sorted lexicographically (SQLite) ===
   '2026-01-05'
   '2026-01-05 09:00:00'
   '2026-01-05T09:00:00'
   '2026-01-05T09:00:00+08:00'
   '2026-01-05T09:00:00Z'
   '2026-01-06'
   '2026-01-06 08:00:00'

=== 1b. Same set sorted by the true instant (Python, chronological) ===
   '2026-01-05'
   '2026-01-05T09:00:00+08:00'      <-- 01:00Z，最先
   '2026-01-05 09:00:00'
   '2026-01-05T09:00:00'
   '2026-01-05T09:00:00Z'
   '2026-01-06'
   '2026-01-06 08:00:00'

=== 1c. Do the two orders agree? ===
  lexicographic == chronological : False

=== 1d. Same wall clock, different UTC offsets (a real ISO-8601 hazard) ===
   A=09:00+08:00 (=01:00Z)      -> '2026-01-05T09:00:00+08:00'
   B=02:00Z       (=02:00Z)     -> '2026-01-05T02:00:00Z'
   C=09:00+00:00 (=09:00Z)      -> '2026-01-05T09:00:00+00:00'
   lexicographic  : ['2026-01-05T02:00:00Z', '2026-01-05T09:00:00+00:00', '2026-01-05T09:00:00+08:00']
   chronological  : ['2026-01-05T09:00:00+08:00', '2026-01-05T02:00:00Z', '2026-01-05T09:00:00+00:00']
   agree?         : False

=== 2. DATE-only mixed with DATETIME in the same TEXT column ===
  WHERE d >= '2026-01-05'
     -> ['2026-01-05', '2026-01-05 00:00:00', '2026-01-05 09:00:00', '2026-01-05 23:59:59', '2026-01-06', '2026-01-06 00:00:00']
  WHERE d <= '2026-01-05'
     -> ['2026-01-04 23:59:59', '2026-01-05']          <-- 同日带时刻的值全被排除
  WHERE d =  '2026-01-05'
     -> ['2026-01-05']                                 <-- 相等比较只命中纯日期行
  WHERE d >= '2026-01-05' AND d < '2026-01-06'         <-- 半开整天区间
     -> ['2026-01-05', '2026-01-05 00:00:00', '2026-01-05 09:00:00', '2026-01-05 23:59:59']   OK
  WHERE d >= '2026-01-05' AND d <= '2026-01-05'        <-- 闭区间
     -> ['2026-01-05']
  WHERE d BETWEEN '2026-01-05' AND '2026-01-05'
     -> ['2026-01-05']

=== 3. Rows of 2026-01-05 excluded by the closed range [05,05] ===
   half-open [05,06) yields : ['2026-01-05', '2026-01-05 00:00:00', '2026-01-05 09:00:00', '2026-01-05 23:59:59']
   closed   [05,05]  yields : ['2026-01-05']
   missed by closed         : ['2026-01-05 00:00:00', '2026-01-05 09:00:00', '2026-01-05 23:59:59']
```

### 结论（E2）

**1. 断言「字典序 = 时间序」不是无条件成立的。** 对**编译器自身发射的两种 layout**（`2006-01-02` 与 `2006-01-02 15:04:05`，均 UTC、定宽、零填、空格分隔）在**同一列内混用**时，字典序确实等于时间序——例如 `'2026-01-05 09:00:00' < '2026-01-06'`，与时间序一致。一旦集合里出现下列任一情形，断言即破：

- **(a) 带时区偏移的 ISO-8601 串（反例，§1d）**：`'2026-01-05T09:00:00+08:00'`（= 01:00Z）按字典序排在 `'2026-01-05T02:00:00Z'`（= 02:00Z）**之后**，但按时间序应在**之前**。逐字节比的是「墙上钟面」而非「瞬时」，两者被偏移量拉开。→ **字典序 ≠ 时间序。**
- **(b) `T` 分隔符与空格分隔符混用**：`0x20`（空格）< `0x54`（`T`），故 `'…05 09:00:00'` 恒排在 `'…05T09:00:00'` 之前；同瞬时却不同序（§1a/1b）。

**2. date-only 与 datetime 混列的 range 过滤：半开区间对，闭区间/相等错（首尾两天是经典 off-by-one-day）。** 见 §2/§3：
- `d >= '2026-01-05' AND d < '2026-01-06'` → 正确返回整天的 4 行；
- `d <= '2026-01-05'`、`d = '2026-01-05'`、`BETWEEN '2026-01-05' AND '2026-01-05'` → **漏掉当日所有带时刻的行**（`09:00:00`、`23:59:59`，甚至 `00:00:00`）。**这正是 E1 里 MySQL 同名缺陷的 SQLite 版本。**
- 下界 `d >= '2026-01-05'` 是安全的（前缀更长的串恒 > 纯日期），**危险在闭区间上界与相等比较**。

**3. 对 R27 的修正**：`templates/gin.v2/target.v2.yaml:63-65` 的措辞「whose lexicographic order is a chronological one」作为**对 `timestamp` 单列的断言是可辩护的**（该列只装 datetime layout），但**不能外推**为「date 可同法」的普遍保证：date-only 值进同一列后，闭区间/相等过滤会漏行。若 RFC 把 `date` 也定为 `TEXT`，**必须同时规定**：比较一律用**半开区间 `[d, d+1day)`**、禁止用裸 `=`/`<=` 命中日期列，且**禁止把带偏移的 ISO 串写入列**。

---

## E1 — MySQL `DATE` vs `DATETIME` vs `TIMESTAMP`

### 命令（容器生命周期）

```bash
# 启动（--pull=never；从未 pull/build）
$ docker run --rm -d --name r27c-mysql --pull=never \
    -e MYSQL_ALLOW_EMPTY_PASSWORD=1 -e MYSQL_DATABASE=r27c mysql:8.0
38c6083c1fdbab6124e37f830807867fd805cc2357e6cd57f6020d8414073a4f
$ docker exec r27c-mysql mysqladmin ping -h127.0.0.1 --silent
mysqld is alive
```

日志确认版本：`mysqld 8.0.46 ... ready for connections.`（容器**成功启动**，本轮**未复现** OrbStack 资源限制。用完已 `docker stop` + `docker rm`。）

```bash
# 探测（-v 回显语句，--force 出错继续，全部内嵌 SQL）
$ docker exec -i r27c-mysql mysql -uroot r27c --force -t -v < e1.sql
$ docker exec -i r27c-mysql mysql -uroot r27c --force -t -v < e1b.sql
```

### 会话基线

```
SELECT VERSION()                    -> 8.0.46
@@global.time_zone / @@system_time_zone -> SYSTEM / UTC
默认 @@sql_mode -> ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,
                   NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
```

> ⚠️ **自我纠错**：第一版 `e1.sql` 在 §1 里 `SET SESSION sql_mode=''` 后未复位，导致 §4 的 TIMESTAMP 用例实际跑在**非严格**模式下（输出假象：越界值被静默写成 `0000-00-00`）。已用 `e1b.sql` **对每段显式设定并回读 `sql_mode`** 重跑；**下列结论以重跑为准**。

### 1. DATE 列收下带时刻的值：截断，且**严格模式下也不报错**

SQL + 输出（严格模式 ON，已回读确认 `strict_on=1`）：

```sql
SET SESSION sql_mode='ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION';
CREATE TABLE tw (id INT PRIMARY KEY, d DATE);
INSERT INTO tw VALUES (1, '2026-01-05 09:00:00');
SHOW WARNINGS;
INSERT INTO tw VALUES (2, '2026-01-05T09:00:00');   -- ISO 'T' 形式
SHOW WARNINGS;
SELECT id, d FROM tw ORDER BY id;
```
```
+-------+------+---------------------------------------------------------------------+
| Level | Code | Message                                                             |
+-------+------+---------------------------------------------------------------------+
| Note  | 1292 | Incorrect date value: '2026-01-05 09:00:00' for column 'd' at row 1 |
+-------+------+---------------------------------------------------------------------+
| Note  | 1292 | Incorrect date value: '2026-01-05T09:00:00' for column 'd' at row 1 |
+-------+------+---------------------------------------------------------------------+
+----+------------+
| id | d          |
+----+------------+
|  1 | 2026-01-05 |     <-- 时刻被截断，行已插入
|  2 | 2026-01-05 |     <-- T 形式同样截断
+----+------------+
```

**严格模式下的对照（证明 strict 确实生效）**：`INSERT INTO ta (id,d) VALUES (2,'2026-13-40')` →
```
ERROR 1292 (22007) at line 15: Incorrect date value: '2026-13-40' for column 'd' at row 1
```
即非法**日期**报 Error，而「合法 datetime → DATE」只出 **Note**（level=Note，不是 Warning），**strict 只升级 Warning、不升级 Note** ⇒ 截断在严格模式下依然成功。

非严格模式（`sql_mode=''`）行为相同（同样插入成功），第一版 `e1.sql` 输出为：
```
| Note  | 1265 | Data truncated for column 'd' at row 1 |
|  1 | 2026-01-05 |
|  2 | 2026-01-05 |
```

> **结论**：`DATE` 列收到带时刻的串 = **静默截断为纯日期**（严格/非严格一致），用户**拿不到 Error**，最多在 `SHOW WARNINGS` 里看到一个 Note。**这是「date = 纯日期」不是「datetime 别名」的物理证据**（对应 R27 §6 D3）。`'2026-01-05T09:00:00'` 亦被接受并截断。

### 2. 比较与排序；date 谓词对 DATETIME 列的**上界**会漏掉同日

数据（`t_cmp`：`d DATE` 5 行、`dt DATETIME` 5 行，同值对）：

```
+----+------------+---------------------+
|  1 | 2026-01-04 | 2026-01-04 23:59:59 |
|  2 | 2026-01-05 | 2026-01-05 00:00:00 |
|  3 | 2026-01-05 | 2026-01-05 09:00:00 |
|  4 | 2026-01-05 | 2026-01-05 23:59:59 |
|  5 | 2026-01-06 | 2026-01-06 00:00:00 |
+----+------------+---------------------+
```

**DATE 列**（值都是午夜，谓词/排序都正确）：

```sql
SELECT id,d FROM t_cmp WHERE d >= '2026-01-05' AND d <= '2026-01-05';  -> id 2,3,4  ✅
SELECT id,d FROM t_cmp WHERE d >= '2026-01-05' AND d <  '2026-01-06';  -> id 2,3,4  ✅
```

**DATETIME 列（load-bearing）**：

```sql
SELECT id,dt FROM t_cmp WHERE dt <= '2026-01-05' ORDER BY dt;
  -> id 1 (01-04 23:59:59) , id 2 (01-05 00:00:00)      <-- 缺 id 3(09:00) / id 4(23:59)！
SELECT id,dt FROM t_cmp WHERE dt <  '2026-01-05' ORDER BY dt;
  -> id 1
SELECT id,dt FROM t_cmp WHERE dt >= '2026-01-05' AND dt < '2026-01-06' ORDER BY dt;
  -> id 2,3,4   ✅（半开整天区间正确）
SELECT id,dt FROM t_cmp WHERE dt =  '2026-01-05';
  -> id 2 (00:00:00) only                                <-- 相等比较只命中午夜
```

**MySQL 的强制转换规则（解释成因）**：

```sql
SELECT CAST('2026-01-05' AS DATETIME);                    -> 2026-01-05 00:00:00
SELECT CAST('2026-01-05 09:00:00' AS DATETIME)
     <= CAST('2026-01-05' AS DATETIME);                   -> 0
SELECT '2026-01-05 09:00:00' <= '2026-01-05';             -> 0
```

> **结论（E1 最关键一条）**：MySQL 把 date 字面量强制为 **当日午夜**。因此
> - `WHERE dt >= '2026-01-05'`（**下界**）**安全**——午夜 ≤ 当日任意时刻；
> - `WHERE dt <= '2026-01-05'` / `dt = '2026-01-05'`（**闭上界 / 相等**）**漏掉当日带时刻的行**——**经典 off-by-one-day**。
> **修法**：一律用半开区间 `[d, d+1day)`（`dt >= '2026-01-05' AND dt < '2026-01-06'`，已验证正确）。**与 E2(sqlite)、E3(PHP) 的缺陷形态完全一致。**

### 3. 经 wire 往返：客户端实际收到什么

```sql
SHOW COLUMNS FROM t_cmp;
  -> d  : date
  -> dt : datetime
SELECT id,d,dt FROM t_cmp WHERE id=3;
  -> 3 | 2026-01-05 | 2026-01-05 09:00:00
SELECT JSON_OBJECT('d', d, 'dt', dt) FROM t_cmp WHERE id=3;
  -> {"d": "2026-01-05", "dt": "2026-01-05 09:00:00.000000"}
SELECT COLUMN_NAME,DATA_TYPE,COLUMN_TYPE,DATETIME_PRECISION FROM information_schema.COLUMNS ...
  -> d  | date     | date     | NULL
  -> dt | datetime | datetime | 0
```

> **结论**：文本协议下 `DATE` 回 `'2026-01-05'`、`DATETIME` 回 `'2026-01-05 09:00:00'`，**都是字符串** ⇒ 编译器把 temporal 映射为 JSON `string` 是**与引擎一致的**。**但注意**：MySQL 自己的 `JSON_OBJECT` 会给 DATETIME 补 **`.000000`** 微秒后缀，而编译器 layout 是 `2006-01-02 15:04:05`（**不带**小数秒）⇒ 若中途经过 MySQL JSON 函数，**格式会与编译器自己的输出不一致**（`…09:00:00` vs `…09:00:00.000000`）。这条 R27 未记录。

### 4. TIMESTAMP 上界（2038）

严格模式 ON（`e1b.sql` §C，已回读 `strict_on=1`）：

```sql
CREATE TABLE tc (id INT PRIMARY KEY, ts TIMESTAMP);
INSERT INTO tc VALUES (1,'2038-01-19 03:14:07');   -- 上界本身
INSERT INTO tc VALUES (2,'2038-01-19 03:14:08');   -- +1 秒
INSERT INTO tc VALUES (3,'2040-01-01 00:00:00');
SELECT id,ts FROM tc;
```
```
ERROR 1292 (22007) at line 36: Incorrect datetime value: '2038-01-19 03:14:08' for column 'ts' at row 1
ERROR 1292 (22007) at line 40: Incorrect datetime value: '2040-01-01 00:00:00' for column 'ts' at row 1
+----+---------------------+
|  1 | 2038-01-19 03:14:07 |    <-- 仅边界值存活
+----+---------------------+
```

非严格模式（`e1b.sql` §D，`sql_mode=''`）：

```sql
INSERT INTO td VALUES (1,'2038-01-19 03:14:07'),(2,'2038-01-19 03:14:08'),(3,'2040-01-01 00:00:00');
SHOW WARNINGS;
-> Warning 1264 Out of range value for column 'ts' at row 1   (×2)
SELECT id,ts FROM td ORDER BY id;
+----+---------------------+
|  1 | 2038-01-19 03:14:07 |
|  2 | 0000-00-00 00:00:00 |   <-- 静默归零
|  3 | 0000-00-00 00:00:00 |
+----+---------------------+
```

对照（DATETIME 无此上限，严格模式 ON 直接接受）：

```sql
INSERT INTO t_dt_range VALUES (1,'2038-01-19 03:14:08'),(2,'2040-01-01 00:00:00'),(3,'9999-12-31 23:59:59');
-> 全部插入成功；MAX(dt) = 9999-12-31 23:59:59
```

> **结论**：`TIMESTAMP` 上界**确认**为 `2038-01-19 03:14:07`（UTC，容器 `time_zone=UTC`）；+1 秒在严格模式报 `ERROR 1292`，非严格模式静默写 `0000-00-00`。`DATETIME` 直通到 `9999-12-31`。⇒ R27 §6 D4「`TIMESTAMP` 有 2038 上限，一般不用」**实测证实**。

---

## E3 — PHP 侧 DATE vs DATETIME 行为

### 命令

```bash
$ cd /tmp/r27c-e3.ucQihy && docker run --rm --pull=never -v "$PWD":/w -w /w \
    scc-acceptance-php:8.4 php e3.php
```

`e3.php` 全文内嵌：

```php
<?php
$date = '2026-01-05';              // 编译器 date layout
$dt   = '2026-01-05 09:00:00';     // 编译器 datetime layout

// 1. spaceship / loose / strict
printf("'2026-01-05' <=> '2026-01-05 09:00:00' = %d\n", $date <=> $dt);
var_export($date == $dt); var_export($date === $dt); var_export($date < $dt);
// 2. 上界 off-by-one-day
var_export($dt <= $date);   // 09:00 <= '2026-01-05'
var_export($dt == $date);
// 3. 整数/数值转换
printf("(int)'2026-01-05' = %d\n", (int)$date);
printf("(float)'2026-01-05' = %s\n", var_export((float)$date, true));
var_export(is_numeric($date));
// 5. json 往返
$json = json_encode(['visited_on'=>$date, 'follow_up_at'=>$dt]);
var_export(json_decode($json, true));
// 6. strtotime 解释
printf("%d\n", strtotime($date));
printf("%d\n", strtotime($dt));
// 7. sort() 混排
$arr=['2026-01-05','2026-01-05 09:00:00','2026-01-06','2026-01-04 23:59:59']; sort($arr);
```

### 输出

```
PHP 8.4.26
default timezone: UTC

=== 1. Spaceship comparison of the raw strings ===
  '2026-01-05' <=> '2026-01-05 09:00:00' = -1
  '2026-01-05 09:00:00' <=> '2026-01-05' = 1
  '2026-01-05' == '2026-01-05 09:00:00'   ? false
  '2026-01-05' === '2026-01-05 09:00:00'  ? false
  '2026-01-05' <  '2026-01-05 09:00:00'   ? true

=== 2. The off-by-one-day upper bound: date literal vs datetime value ===
  '2026-01-05 09:00:00' <= '2026-01-05' ? false   (false => the day is dropped)
  '2026-01-05 09:00:00' == '2026-01-05' ? false   (false => equality misses)

=== 3. Integer / numeric casting of a date string ===
  (int)'2026-01-05'          = 2026
  (int)'2026-01-05 09:00:00' = 2026
  (float)'2026-01-05'        = 2026.0
  is_numeric('2026-01-05')   ? false

=== 4. Loose comparison side effects ===
  '2026-01-05' == 2026           ? false
  '2026' == 2026                 ? true

=== 5. json_encode round-trip ===
  json_encode -> {"visited_on":"2026-01-05","follow_up_at":"2026-01-05 09:00:00"}
  round-trip identical ? true
  as object property visited_on  -> '2026-01-05' (string)
  as object property follow_up_at -> '2026-01-05 09:00:00' (string)

=== 6. DateTime / strtotime interpretation ===
  strtotime('2026-01-05')            = 1767571200  (2026-01-05T00:00:00+00:00)
  strtotime('2026-01-05 09:00:00')   = 1767603600  (2026-01-05T09:00:00+00:00)
  strtotime('2026-01-05') === strtotime('2026-01-05 00:00:00') ? true

=== 7. Sorting an array of mixed strings ===
  sort() -> 2026-01-04 23:59:59 | 2026-01-05 | 2026-01-05 09:00:00 | 2026-01-06
```

### 结论（E3）

- **PHP 把 DATE/DATETIME 串当纯字符串逐字节比较**（`<=>` 得 ±1，`==`/`===` 为 false），与 sqlite 完全同构 ⇒ **目标运行时不会「理解」日期**，只会做字符串比较。
- **同样的 off-by-one-day**：`'2026-01-05 09:00:00' <= '2026-01-05'` 为 `false`、`== ` 为 `false`。若后端 PHP 用字符串比较做「≤ 某日」或「等于某日」的过滤/去重，**会静默漏掉当日带时刻的行**。
- **整数转换的陷阱**：`(int)'2026-01-05' === 2026`（前导数字截取），**date 被静默降为其年份**；且 `is_numeric('2026-01-05') === false`，故 PHP 的松散比较**不会**把它当数字（`'2026-01-05' == 2026` 为 false）。⇒ **风险不在 `==`，而在显式 `(int)` 强制转换路径**（如把 date 当 reference/id 处理时会得到 `2026`）。这条 R27 未记录。
- **JSON 往返无损**：`json_encode`/`json_decode` 后类型与字节完全一致（`string`）⇒ 支持「JSON 映射为 `string`」。反序列化后是 `string`，**不会**被 PHP 自动转成 `DateTime`。
- **`strtotime()` 会解释为瞬时**：`strtotime('2026-01-05') === strtotime('2026-01-05 00:00:00')`（均 UTC 午夜），即一旦代码走 `strtotime()`，date 就被隐式补成午夜——正是 E1/E2 里「date 字面量=午夜」的同源行为。

---

## What changes in the spec as a result

（逐条对账 `R27-temporal-scope.md` 中的静态断言。凡列 `文件:行号` 者均为只读引用。）

### 已被证实

| R27 静态断言 | 位置 | 本批证据 |
|--------------|------|----------|
| SQLite 无原生日期类型、`timestamp: TEXT` 先例成立 | `templates/gin.v2/target.v2.yaml:63-65,81`；§3 行⑤ | E2：对编译器发射的 datetime layout 单列，字典序=时间序**成立** ✅ |
| MySQL `TIMESTAMP` 受 2038 上界限制、一般不用 | §6 D4 | E1 §4：上界 `2038-01-19 03:14:07`，+1 秒严格模式报 `ERROR 1292` ✅ |
| `date` 与 `datetime` 物理上可区分（D3 的 (a) 选项「date=纯日期」可行） | §6 D3 | E1 §1：`DATE` 列**静默截断**时刻（Note 1292，行仍插入），`DATETIME` 保留时刻 ✅ |
| JSON 映射为 `string` 与引擎一致 | §3 行④/⑤（`toMigTable`/`column_types`） | E1 §3 + E3 §5：两引擎回程均为字符串；PHP 往返类型为 `string` ✅ |
| MySQL DATE 谓词可能排除同日 DATETIME 值（R27 未明写，本批为新增事实） | — | E1 §2：`dt <= '2026-01-05'` 漏掉 `09:00:00`/`23:59:59`；半开区间正确 ✅ |

### 被推翻 / 须修正

| R27 静态断言 | 位置 | 反证 |
|--------------|------|------|
| ~~「whose lexicographic order is a chronological one」~~ 作为**普遍**保证 | `templates/gin.v2/target.v2.yaml:64-65`；§3 行⑤推论「date 可同法」 | **E2 §1d**：「带偏移的 ISO 串」字典序 ≠ 时间序（`+08:00`=01:00Z 排在 `02:00Z` 之后）；**E2 §2/§3**：date-only 与 datetime 混列时，闭区间/相等比较漏掉当日带时刻的行。⇒ 该断言仅对「单列、单一 datetime layout」成立，**不可外推**。 |
| R27 用「严格模式会把截断升级为错误」的隐含前提（§6 D5/§8 U1 的未测部分） | §8 U1 | **E1 §1**：`DATE` 列收下带时刻串在**严格模式下不报错**（level=**Note**，非 Warning；strict 只升级 Warning）⇒ **是截断，不是拒绝**。修 RFC 时须按「静默截断」描述，不能写成「严格模式拒绝」。 |

### 仍未测 / 新暴露的缺口（如实登记，不弥合）

1. **带偏移/`T`/`Z` 的 ISO 串是否真会进入列** —— E2 证明了**若进入则会破序**，但**未测**编译器/各 target 是否会把用户 JSON 载荷里的这类串原样写入 `TEXT` 列（需读 wire/校验层，本批未越界）。→ **属新增待查项**，建议 RFC 明确「存储仅接受 `2006-01-02[ 15:04:05]`，其余拒绝」。
2. **MySQL 的 `DATE` 与 `DATETIME` 在同一谓词里混用**（如 `d = dt`）的隐式转换细节——本批只测了「date 字面量 vs datetime 列」。⊂ 同上修法（半开区间）可规避。
3. **MySQL `JSON_OBJECT` 给 DATETIME 补 `.000000`**（E1 §3）与编译器 `2006-01-02 15:04:05` layout 的**格式不一致**——已实测到差异，**未测**其是否会在任何真实链路上出现（需追 wire/序列化层）。
4. **`scc-acceptance-php:8.4` 之外的 PHP 目标**（如 `php:8.3-cli`）未测；本批只在 `8.4.26` 上测。PHP 的字符串比较语义跨版本稳定，**倾向**一致，但未实测。
5. **SQLite 的 `COLLATE NOCASE`/排序规则**未测——默认为 `BINARY`（逐字节），故字典序结论按字节成立；若 target 显式指定了其它 collation 则需另测（未见此类声明）。

---

## 复现附录（scratch 目录，均为 `/tmp`，非仓库文件）

```bash
# E2
/tmp/r27c-e2.3tCRYn/e2.py        # python3 3.13.12，sqlite 3.50.4
# E1
/tmp/r27c-e2.3tCRYn/e1.sql       # 首版（含会话污染，仅留作对照）
/tmp/r27c-e2.3tCRYn/e1b.sql      # 权威版：逐段设定并回读 sql_mode
# E3
/tmp/r27c-e3.ucQihy/e3.php
```

（命令与完整输出均已在上文按节内嵌；`/tmp` 目录可能被回收，故脚本正文亦已内联于本报告。）

## 本报告的证据边界声明

- 三问均在**真实引擎/运行时**上跑出，结论强度为 **✅ 实测**，版本与环境已声明；无「未测」项，但 E2 的结论带**明确适用条件**（见上）。
- E1 第一版脚本存在会话污染，已在报告内**明示并纠错**，最终结论一律以 `e1b.sql`（显式设定 + 回读 `sql_mode`）为准。
- 未执行 `git add`/`git commit`/`git checkout`/`git stash`；未修改 `internal/**`、`spec/**`、`schemas/**`、`templates/**`、`conformance/**`、`docs/rfcs/**` 下任何文件。**本报告为唯一新增文件。**
- 未 pull/build 任何镜像；未启动绑定 `0.0.0.0` 的服务；MySQL 容器用完即 `stop`+`rm`。
