<?php

namespace App\Models;

use App\Models\AutoCodeExpr;
use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

/**
 * Track A AutoCodeRule (realsee AutoCodeRule port, M1-trimmed).
 *
 * Rule-driven order-number generation: every business document number
 * (order_no / quote_no / …) is produced by a rule row + a runtime counter
 * row (AutoCodeExpr keyed on unique_expr). Ported subset: realsee's
 * tenant_id dimension collapses to 0 (global rules, M1 is tenant-free);
 * prepareModel() tenant-code injection is dropped.
 *
 * genCode($model, $field) flow (realsee-faithful):
 *   1. resolve rule for (for_model, for_field), falling back to ('any','_')
 *   2. expand unique_expr against the model → locate/create the AutoCodeExpr
 *      counter and increment part_autoinc
 *   3. expand part_prefix / part_appenidx (fillExpr supports {Y}{m}{d}…,
 *      {code} and {modelAttribute} placeholders)
 *   4. return prefix + zero-padded counter + appenidx
 */
class AutoCodeRule extends Model
{
    protected $table = 'p_auto_code_rule';

    protected $fillable = [
        'for_model',
        'for_field',
        'unique_expr',
        'part_prefix',
        'part_appenidx',
        'start',
        'min_length',
        'descr',
        'is_valid',
    ];

    protected function casts(): array
    {
        return [
            'start' => 'integer',
            'min_length' => 'integer',
            'is_valid' => 'boolean',
        ];
    }

    public function exprs(): HasMany
    {
        return $this->hasMany(AutoCodeExpr::class, 'rule_id');
    }

    /**
     * 生成编号（realsee AutoCodeRule::genCode 的 M1 无租户裁剪版）。
     */
    public static function genCode(\Illuminate\Database\Eloquent\Model $model, string $fieldName = '_'): string
    {
        $rule = static::query()
            ->where('for_model', get_class($model))
            ->where('for_field', $fieldName)
            ->where('is_valid', true)
            ->first();

        if (! $rule) {
            $rule = static::query()
                ->where('for_model', 'any')
                ->where('for_field', '_')
                ->where('is_valid', true)
                ->first();
        }

        if (! $rule) {
            return '-no-rule-';
        }

        // 唯一表达式 → 运行时计数实例（同表达式共享递增序列）
        $uniqueExpr = $rule->fillExpr($model, $rule->unique_expr ?? '');

        $expr = AutoCodeExpr::query()
            ->where('rule_id', $rule->id)
            ->where('unique_expr', $uniqueExpr)
            ->first();

        if (! $expr) {
            $expr = AutoCodeExpr::create([
                'rule_id' => $rule->id,
                'unique_expr' => $uniqueExpr,
                'part_autoinc' => $rule->start,
            ]);
            $autoinc = $rule->start;
        } else {
            $expr->increment('part_autoinc');
            $autoinc = $expr->fresh()->part_autoinc;
        }

        $prefix = $rule->fillExpr($model, $rule->part_prefix ?? '');
        $appenidx = $rule->fillExpr($model, $rule->part_appenidx ?? '');
        $autoincStr = sprintf('%0'.$rule->min_length.'d', $autoinc);

        return $prefix.$autoincStr.$appenidx;
    }

    /**
     * 展开编号表达式中的 {xxx} 占位（realsee fillExpr 移植）。
     * 支持：{Y}{y}{m}{d}{H}{i}{s}（日期）、{code}（模型 code/name 回退）、
     * {modelMethod}（调用模型方法）、{modelField}（读模型属性）。
     */
    public function fillExpr(\Illuminate\Database\Eloquent\Model $model, string $expr): string
    {
        if ($expr === '') {
            return '';
        }

        return (string) preg_replace_callback('/\{(.*?)\}/', function ($matches) use ($model) {
            $key = $matches[1];

            switch ($key) {
                case 'Y': return date('Y');
                case 'y': return date('y');
                case 'm': return date('m');
                case 'd': return date('d');
                case 'H': return date('H');
                case 'i': return date('i');
                case 's': return date('s');
                case '_m_': return get_class($model);
                case 'code':
                    $code = $model->getAttribute('code');
                    if ($code !== null && $code !== '') {
                        return (string) $code;
                    }
                    $name = $model->getAttribute('name');
                    if ($name !== null && $name !== '') {
                        return (string) $name;
                    }

                    return '';
                default:
                    if (method_exists($model, $key)) {
                        return (string) $model->{$key}();
                    }
                    $val = $model->getAttribute($key);

                    return $val !== null ? (string) $val : '';
            }
        }, $expr);
    }
}
