<?php

namespace Database\Factories;

use App\Models\Product;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends \Illuminate\Database\Eloquent\Factories\Factory<\App\Models\Product>
 */
class ProductFactory extends Factory
{
    protected $model = Product::class;

    public function definition(): array
    {
        return [
            'sku' => fake()->unique()->bothify('??-####'),
            'name' => fake()->unique()->words(2, true),
            'unit_price_cents' => fake()->numberBetween(500, 200000),
            'product_category_id' => null,
            'status' => 'active',
        ];
    }
}
