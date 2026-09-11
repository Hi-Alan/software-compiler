<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

/**
 * Track A SalesOrder detail line. Master-detail: `sales_order_id` carries a
 * cascade delete FK (same contract as m_quotation_line, BIR
 * cascade_delete: true). `line_total_cents` is computed (qty ×
 * unit_price_cents) server-side, never trusted from the request (CM-01).
 */
class OrderLine extends Model
{
    protected $table = 'm_sales_order_line';

    protected $fillable = [
        'tenant_id',
        'sales_order_id',
        'product_id',
        'qty',
        'unit_price_cents',
        'line_total_cents',
        'seq',
    ];

    public function getTenantIdField()
    {
        return 'tenant_id';
    }

    protected function casts(): array
    {
        return [
            'sales_order_id' => 'integer',
            'product_id' => 'integer',
            'qty' => 'integer',
            'unit_price_cents' => 'integer',
            'line_total_cents' => 'integer',
            'seq' => 'integer',
        ];
    }

    protected static function booted(): void
    {
        static::creating(function (OrderLine $line) {
            // computed: 行金额 = 数量 × 单价（BIR computed: "qty * unit_price_cents"）
            $line->line_total_cents = $line->qty * $line->unit_price_cents;
        });

        static::updating(function (OrderLine $line) {
            $line->line_total_cents = $line->qty * $line->unit_price_cents;
        });
    }

    public function salesOrder(): BelongsTo
    {
        return $this->belongsTo(SalesOrder::class, 'sales_order_id');
    }

    public function product(): BelongsTo
    {
        return $this->belongsTo(Product::class, 'product_id');
    }
}
