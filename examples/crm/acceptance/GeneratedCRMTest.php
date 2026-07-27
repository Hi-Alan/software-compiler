<?php

namespace Tests\Feature;

use App\Models\Contact;
use App\Models\Customer;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class GeneratedCRMTest extends TestCase
{
    use RefreshDatabase;

    public function test_generated_customer_and_contact_crud_api(): void
    {
        $customerResponse = $this->postJson('/api/customers', [
            'name' => 'Acme',
            'phone' => '555-0100',
            'level' => 'vip',
        ]);

        $customerResponse
            ->assertCreated()
            ->assertJsonPath('name', 'Acme')
            ->assertJsonPath('level', 'vip');

        $customerId = $customerResponse->json('id');
        $this->assertIsInt($customerId);
        $this->assertDatabaseHas('customers', [
            'id' => $customerId,
            'name' => 'Acme',
        ]);

        $contactResponse = $this->postJson('/api/contacts', [
            'name' => 'Ada',
            'email' => 'ada@example.com',
            'customer' => $customerId,
        ]);

        $contactResponse
            ->assertCreated()
            ->assertJsonPath('name', 'Ada')
            ->assertJsonPath('customer', $customerId);

        $contactId = $contactResponse->json('id');
        $this->assertDatabaseHas('contacts', [
            'id' => $contactId,
            'customer_id' => $customerId,
        ]);
        $this->assertTrue(Contact::findOrFail($contactId)->customer->is(Customer::findOrFail($customerId)));
        $this->assertTrue(Customer::findOrFail($customerId)->contacts->contains('id', $contactId));

        $this->getJson('/api/customers?search=Acm')
            ->assertOk()
            ->assertJsonPath('data.0.id', $customerId);

        $this->getJson('/api/contacts?search=Ada')
            ->assertOk()
            ->assertJsonPath('data.0.id', $contactId);

        $this->putJson('/api/contacts/'.$contactId, [
            'name' => 'Ada Lovelace',
            'email' => 'ada@example.com',
            'customer' => $customerId,
        ])
            ->assertOk()
            ->assertJsonPath('name', 'Ada Lovelace');

        $this->deleteJson('/api/contacts/'.$contactId)->assertNoContent();
        $this->assertDatabaseMissing('contacts', ['id' => $contactId]);
    }

    public function test_generated_validation_rejects_invalid_input(): void
    {
        $this->postJson('/api/customers', [
            'level' => 'not-a-level',
        ])
            ->assertUnprocessable()
            ->assertJsonValidationErrors(['name', 'level']);

        $this->postJson('/api/contacts', [
            'name' => 'Grace',
            'customer' => 999999,
        ])
            ->assertUnprocessable()
            ->assertJsonValidationErrors(['customer']);
    }
}
