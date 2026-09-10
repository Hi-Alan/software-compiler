<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

/**
 * Track A Product (realsee m_product practice). Public master data:
 * accessAll policy short-circuits applyRoleScope (no owner/tenant dimension).
 * `category` is a lookup reference to ProductCategory (BIR lookup pattern).
 */
class Product extends Model
{
    protected $table = 'm_product';

    protected $fillable = [
        'sku',
        'name',
        'unit_price_cents',
        'product_category_id',
        'status',
    ];

    protected function casts(): array
    {
        return [
            'unit_price_cents' => 'integer',
            'product_category_id' => 'integer',
            'status' => 'string',
        ];
    }

    public function category(): BelongsTo
    {
        return $this->belongsTo(ProductCategory::class, 'product_category_id');
    }
}
