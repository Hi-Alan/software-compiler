<?php

namespace Database\Factories;

use App\Models\Product;
use App\Models\Quotation;
use App\Models\QuotationLine;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends \Illuminate\Database\Eloquent\Factories\Factory<\App\Models\QuotationLine>
 */
class QuotationLineFactory extends Factory
{
    protected $model = QuotationLine::class;

    public function definition(): array
    {
        return [
            'quotation_id' => Quotation::factory(),
            'product_id' => Product::factory(),
            'qty' => fake()->numberBetween(1, 100),
            'unit_price_cents' => fake()->numberBetween(500, 200000),
            'seq' => null,
        ];
    }
}
