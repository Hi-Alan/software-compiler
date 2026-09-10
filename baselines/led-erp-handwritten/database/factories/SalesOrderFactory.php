<?php

namespace Database\Factories;

use App\Models\Partner;
use App\Models\SalesOrder;
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends \Illuminate\Database\Eloquent\Factories\Factory<\App\Models\SalesOrder>
 */
class SalesOrderFactory extends Factory
{
    protected $model = SalesOrder::class;

    public function definition(): array
    {
        return [
            'order_no' => 'SO-'.fake()->unique()->numerify('####'),
            'partner_id' => Partner::factory(),
            'source_quote_id' => null,
            'owner' => User::factory(),
            'state' => 'draft',
        ];
    }
}
