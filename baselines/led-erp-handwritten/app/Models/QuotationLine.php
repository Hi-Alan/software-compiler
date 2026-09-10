<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

/**
 * Track A Quotation detail line. Master-detail: `quotation_id` carries a
 * cascade delete FK (QA-01). `line_total_cents` is a computed column
 * (qty × unit_price_cents) — always derived server-side, never trusted from
 * the request (CM-01 read-only).
 */
class QuotationLine extends Model
{
    protected $table = 'm_quotation_line';

    protected $fillable = [
        'quotation_id',
        'product_id',
        'qty',
        'unit_price_cents',
        'line_total_cents',
        'seq',
    ];

    protected function casts(): array
    {
        return [
            'quotation_id' => 'integer',
            'product_id' => 'integer',
            'qty' => 'integer',
            'unit_price_cents' => 'integer',
            'line_total_cents' => 'integer',
            'seq' => 'integer',
        ];
    }

    protected static function booted(): void
    {
        static::creating(function (QuotationLine $line) {
            // computed: 行金额 = 数量 × 单价（BIR computed: "qty * unit_price_cents"）
            $line->line_total_cents = $line->qty * $line->unit_price_cents;
        });

        static::updating(function (QuotationLine $line) {
            $line->line_total_cents = $line->qty * $line->unit_price_cents;
        });
    }

    public function quotation(): BelongsTo
    {
        return $this->belongsTo(Quotation::class, 'quotation_id');
    }

    public function product(): BelongsTo
    {
        return $this->belongsTo(Product::class, 'product_id');
    }
}
