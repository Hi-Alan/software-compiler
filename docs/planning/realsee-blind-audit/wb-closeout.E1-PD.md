# E1-PD 交回小结（商品与规格域）

> **Doc-status:** snapshot
> **As-of:** 2026-11-24
> **Authority:** no（WorkBuddy 交回的原文；批次未冻结）

**census**（`data/census.E1-PD.jsonl`，49 行）：全局锚点实跑 133 Models｜123 migrations｜30 Policies｜117 Request｜75 Controllers｜742 行 api.php｜44 Enum，与 §5 逐项相等，差 0。本批 15 模型（12 有需求点、3 记 na_reason）｜3 Policy｜21 Request｜9 控制器；路由 90 行 → 82 个动作（mini 与 web 双挂载按同一动作计一次，24 行 `product-developing` 属范围外未计）。

**点数**：309 行。kind 分布 entity 11｜field 123｜relation 25｜constraint 14｜rule 29｜action 79｜state 7｜permission 18｜infra 3。

**权重**：分母内 **435**；blocked **3 条单列，权重 4**；合计 439（=11+123+25+14+58+158+14+36+0）。

**偏差提示**：批次表预估 ~110，实测 435。原因是 §10.1 机械口径（逐字段 123 行、79 个动作×2）在商品域体量大，不是点数膨胀判断，可逐条溯源到 `文件:行`。

**§4 自检实跑**：
```
$ grep -nE 'CapIR|BIR|presentation\.x6|document_flow|master-detail|audit-log|field_rules|usable_in|PRES-[0-9]|KERN-[0-9]|RFC-00|column_types|cel_types' data/requirements.E1-PD.jsonl
（无输出，exit=1）
```
另跑 python 校验：每行合法 JSON、309 个 id 唯一且形如 `REQ-PD-NNN`、十字段齐全、weight 与 §10.1 对照表逐条一致（errors 0）；intent/assertion 无框架词（Eloquent/belongsTo/hasMany/FormRequest 等），无输出。

**§4 硬覆盖（本批三项，全部覆盖）**：
- 2 规格×价格矩阵 → REQ-PD-098/111-114/146/149/162/163/184/185/186（唯一维度定 SKU、加价基线、驱动价、等级折扣）
- 3 money 精度 → REQ-PD-021/022/056/057/063/113/170/171（decimal(15,2) 与 (12,2)；加价列是字符串不做数值校验；商品与规格价格表均无币种列，币种只出现在销售单/收款单，故本批只登记精度）
- 5 媒体/附件 → REQ-PD-011/023/024/051/052/129-133/164/165/192/193/194（媒体编号数组、共享引用计数、封面回退链）

**blocked（3，不进分母）**：
- REQ-PD-304 规格名称唯一性：新建由请求规则拦（StoreProductSpecRequest.php:26 + ProductSpecController.php:115），修改请求不校验（UpdateProductSpecRequest.php:27）却由控制器按请求体编号自查（ProductSpecController.php:174）。
- REQ-PD-305 型号售罄/常规标记是否必填：StoreProductVariantRequest.php:48-49 可空且落库默认「售罄」，UpdateProductVariantRequest.php:49-50 必填。
- REQ-PD-306 新建型号的规格裁剪：ProductVariantController.php:124 引用未赋值的分类信息（必然失败）vs 同文件 :368 先校验分类与规格组再裁剪。

**未覆盖硬项**：无（本批 2/3/5 三项全交；1/4/6/7/8/9/10 分属其它批次）。

**范围边界与冲突登记**（只记录，未改任何代码）：
- `product-developing` 全流程 24 条路由不在「Product/Category/Spec/Variant/SpecValuePrice」内，未登记；仅其定价规则被 REQ-PD-184/185/186 引用，census 已写 na_reason。
- `doc/product-model.d2` 把 stage/brand/industry/category/spec_group 画在型号表，实际列都在商品表，型号只有 product_id 与 specs；以代码为准。
- 型号 `model_early`、`spec_id` 两列全仓无写入路径，按 §3 判 infra 未登记。
- 无路由的 `ProductSpecValuePriceController/Service` 未登记（其下拉查询选取了不存在的 name 列）；`ProductSeries`/`ProductType` 建表被注释、表不存在，计 na_reason。
