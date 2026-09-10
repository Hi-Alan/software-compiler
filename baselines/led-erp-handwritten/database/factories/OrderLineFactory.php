<?php

namespace Database\Factories;

use App\Models\OrderLine;
use App\Models\Product;
use App\Models\SalesOrder;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends \Illuminate\Database\Eloquent\Factories\Factory<\App\Models\OrderLine>
 */
class OrderLineFactory extends Factory
{
    protected $model = OrderLine::class;

    public function definition(): array
    {
        return [
            'sales_order_id' => SalesOrder::factory(),
            'product_id' => Product::factory(),
            'qty' => fake()->numberBetween(1, 100),
            'unit_price_cents' => fake()->numberBetween(500, 200000),
            'seq' => null,
        ];
    }
}
