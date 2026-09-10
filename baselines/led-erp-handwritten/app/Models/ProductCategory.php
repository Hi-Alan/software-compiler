<?php

namespace App\Models;

use App\Models\BaseModel as Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

/**
 * Track A ProductCategory (flat lookup dictionary; tree hierarchy is M2).
 *
 * Public master data: accessAll policy short-circuits applyRoleScope.
 * Mirrors BIR lookup pattern params: display_field=name, sort_field
 * = sort_order, sentinel_field=is_sentinel — the list endpoint exposes
 * @sort by sort_order for the frontend lookup source.
 */
class ProductCategory extends Model
{
    protected $table = 'm_product_category';

    protected $fillable = [
        'name',
        'sort_order',
        'is_sentinel',
    ];

    protected function casts(): array
    {
        return [
            'sort_order' => 'integer',
            'is_sentinel' => 'boolean',
        ];
    }

    public function products(): HasMany
    {
        return $this->hasMany(Product::class, 'product_category_id');
    }
}
