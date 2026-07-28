<?php

namespace Tests\Feature;

use App\Models\Customer;
use App\Models\Product;
use App\Models\Quote;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class GeneratedLevel2Test extends TestCase
{
    use RefreshDatabase;

    private function subject(string $email, string $role): User
    {
        $user = User::factory()->create(['email' => $email]);
        $user->forceFill(['role' => $role]);

        return $user;
    }

    public function test_level_2_expression_lifecycle_and_permissions(): void
    {
        $customer = Customer::create(['name' => 'Acme']);
        $product = Product::create(['name' => 'Widget', 'sku' => 'W-1']);
        $salesA = $this->subject('sales-a@example.test', 'sales');
        $salesB = $this->subject('sales-b@example.test', 'sales');
        $manager = $this->subject('manager@example.test', 'general_manager');

        $created = $this->actingAs($salesA)->postJson('/api/quotes', [
            'quote_number' => 'Q-1',
            'customer' => $customer->id,
        ])->assertCreated()->json();

        $quote = Quote::findOrFail($created['id']);
        $this->assertSame((string) $salesA->id, (string) $quote->owner);
        $this->assertSame('draft', $quote->state);

        $this->actingAs($salesA)->getJson('/api/quotes')
            ->assertOk()->assertJsonCount(1, 'data');
        $this->actingAs($salesB)->getJson('/api/quotes')
            ->assertOk()->assertJsonCount(0, 'data');
        $this->actingAs($manager)->getJson('/api/quotes')
            ->assertOk()->assertJsonCount(1, 'data');

        $unprivileged = $this->subject('none@example.test', 'none');
        $this->actingAs($unprivileged)->getJson('/api/quotes')->assertForbidden();
        $this->actingAs($salesB)->getJson('/api/quotes/'.$quote->id)->assertForbidden();

        $this->actingAs($salesA)
            ->postJson('/api/quotes/'.$quote->id.'/transitions/submit')
            ->assertOk()->assertJsonPath('state', 'pending_approval');
        $this->actingAs($salesA)
            ->postJson('/api/quotes/'.$quote->id.'/transitions/approve')
            ->assertOk()->assertJsonPath('state', 'sent');
        $this->actingAs($salesA)
            ->postJson('/api/quotes/'.$quote->id.'/transitions/approve')
            ->assertUnprocessable();
        $this->actingAs($salesA)
            ->putJson('/api/quotes/'.$quote->id, ['state' => 'won'])
            ->assertUnprocessable();

        $lineInput = [
            'quote' => $quote->id,
            'product' => $product->id,
            'qty' => 3,
            'unit_price' => 125,
        ];
        $this->actingAs($salesA)->postJson('/api/quote_lines', $lineInput + [
            'line_total' => 999999,
        ])->assertUnprocessable()->assertJsonValidationErrors('line_total');
        $this->actingAs($salesA)->postJson('/api/quote_lines', $lineInput)
            ->assertCreated()->assertJsonPath('line_total', 375);

        $this->actingAs($salesA)->postJson('/api/quote_lines', [
            'quote' => $quote->id,
            'product' => $product->id,
            'qty' => 0,
            'unit_price' => 125,
        ])->assertUnprocessable()->assertJsonValidationErrors('qty');
    }
}
