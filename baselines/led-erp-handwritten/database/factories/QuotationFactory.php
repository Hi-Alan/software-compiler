<?php

namespace Database\Factories;

use App\Models\Partner;
use App\Models\Quotation;
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends \Illuminate\Database\Eloquent\Factories\Factory<\App\Models\Quotation>
 */
class QuotationFactory extends Factory
{
    protected $model = Quotation::class;

    public function definition(): array
    {
        return [
            'quote_no' => 'QT-'.fake()->unique()->numerify('####'),
            'partner_id' => Partner::factory(),
            'owner' => User::factory(),
            'state' => 'draft',
        ];
    }
}
