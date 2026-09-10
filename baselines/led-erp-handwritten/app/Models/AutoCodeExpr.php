<?php

namespace App\Models;

use App\Models\AutoCodeRule;
use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

/**
 * Track A AutoCodeExpr — runtime counter instance of an AutoCodeRule.
 *
 * One row per (rule_id, unique_expr): the counter advances on every
 * genCode() call sharing the same unique expression, so numbers restart
 * per period when unique_expr carries a date part (e.g. {Y}{m}{d}).
 */
class AutoCodeExpr extends Model
{
    protected $table = 'p_auto_code_expr';

    protected $fillable = [
        'rule_id',
        'unique_expr',
        'part_autoinc',
    ];

    protected function casts(): array
    {
        return [
            'rule_id' => 'integer',
            'part_autoinc' => 'integer',
        ];
    }

    public function rule(): BelongsTo
    {
        return $this->belongsTo(AutoCodeRule::class, 'rule_id');
    }
}
