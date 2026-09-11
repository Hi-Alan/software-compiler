<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Receipt extends Model
{
    protected $table = 'm_receipt';

    protected $fillable = [
        'receipt_no',
        'sales_order_id',
        'partner_id',
        'amount_cents',
        'payment_method',
        'operator',
        'state',
    ];

    protected function casts(): array
    {
        return [
            'sales_order_id' => 'integer',
            'partner_id' => 'integer',
            'amount_cents' => 'integer',
            'operator' => 'integer',
            'state' => 'string',
        ];
    }

    public function salesOrder(): BelongsTo
    {
        return $this->belongsTo(SalesOrder::class, 'sales_order_id');
    }

    public function partner(): BelongsTo
    {
        return $this->belongsTo(Partner::class, 'partner_id');
    }
}
