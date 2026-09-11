<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;

class DeliveryOrder extends Model
{
    protected $table = 'm_delivery_order';

    protected $fillable = [
        'delivery_no',
        'sales_order_id',
        'partner_id',
        'carrier',
        'tracking_no',
        'owner',
        'state',
    ];

    protected function casts(): array
    {
        return [
            'sales_order_id' => 'integer',
            'partner_id' => 'integer',
            'owner' => 'integer',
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

    public function lines(): HasMany
    {
        return $this->hasMany(DeliveryOrderLine::class, 'delivery_order_id');
    }

    /** @deprecated use lines() */
    public function deliveryLines(): HasMany
    {
        return $this->lines();
    }
}
