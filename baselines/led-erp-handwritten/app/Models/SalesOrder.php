<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;

/**
 * Track A SalesOrder header (realsee sales-order practice).
 *
 * Owner-scoped business document with a three-state lifecycle
 * (draft → approved | cancelled): approve is direct from draft (unlike
 * Quotation's submit → pending_approval → approved).
 *
 * Same owner-scope machinery as Quotation: getTenantIdField() === '' but the
 * model IS owner-scoped, so applyRoleScope must NOT short-circuit to
 * access-all — see SalesOrderPolicy dataRoles + accessAll (RB-03).
 */
class SalesOrder extends Model
{
    protected $table = 'm_sales_order';

    protected $fillable = [
        'order_no',
        'partner_id',
        'source_quote_id',
        'owner',
        'state',
    ];

    protected function casts(): array
    {
        return [
            'partner_id' => 'integer',
            'source_quote_id' => 'integer',
            'owner' => 'integer',
            'state' => 'string',
        ];
    }

    public function partner(): BelongsTo
    {
        return $this->belongsTo(Partner::class, 'partner_id');
    }

    public function sourceQuote(): BelongsTo
    {
        return $this->belongsTo(Quotation::class, 'source_quote_id');
    }

    public function lines(): HasMany
    {
        return $this->hasMany(OrderLine::class, 'sales_order_id');
    }
}
