<?php

namespace Database\Factories;

use App\Models\Linkman;
use App\Models\Partner;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends \Illuminate\Database\Eloquent\Factories\Factory<\App\Models\Linkman>
 */
class LinkmanFactory extends Factory
{
    protected $model = Linkman::class;

    public function definition(): array
    {
        return [
            'name' => fake()->name(),
            'phone' => fake()->phoneNumber(),
            'email' => fake()->safeEmail(),
            'is_primary' => false,
            'partner_id' => Partner::factory(),
        ];
    }
}
