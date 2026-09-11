<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class DeliveryOrderLine extends Model
{
    protected $table = 'm_delivery_order_line';

    protected $fillable = [
        'delivery_order_id',
        'product_id',
        'shipped_qty',
        'seq',
    ];

    protected function casts(): array
    {
        return [
            'delivery_order_id' => 'integer',
            'product_id' => 'integer',
            'shipped_qty' => 'integer',
            'seq' => 'integer',
        ];
    }

    public function deliveryOrder(): BelongsTo
    {
        return $this->belongsTo(DeliveryOrder::class, 'delivery_order_id');
    }

    public function product(): BelongsTo
    {
        return $this->belongsTo(Product::class, 'product_id');
    }
}
