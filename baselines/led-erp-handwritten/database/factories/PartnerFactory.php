<?php

namespace Database\Factories;

use App\Models\Partner;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends \Illuminate\Database\Eloquent\Factories\Factory<\App\Models\Partner>
 */
class PartnerFactory extends Factory
{
    protected $model = Partner::class;

    public function definition(): array
    {
        return [
            'name' => fake()->unique()->company(),
            'code' => 'P-'.fake()->unique()->numerify('####'),
            'level' => fake()->randomElement(['regular', 'silver', 'gold']),
            'phone' => fake()->phoneNumber(),
            'region' => fake()->randomElement(['华东', '华南', '华北', '西南']),
        ];
    }
}
