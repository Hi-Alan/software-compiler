<?php

namespace Tests\Acceptance;

use App\Models\Quote;
use App\Models\QuoteLine;
use App\Models\SalesOrder;
use App\Models\OrderLine;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

/**
 * Master-detail cascade-delete acceptance (RFC-0005).
 *
 * Verifies that a master-detail (header → line) strong ownership relationship
 * deletes its detail rows when the master is removed. The strength bit is a
 * Kernel EdgeCarrier predicate; master_detail projects on_delete=cascade onto
 * the detail foreign key, so deleting a Quote/SalesOrder must cascade to its
 * QuoteLine/OrderLine. Weak (lookup) references must NOT cascade.
 *
 * Run against the generated Laravel app backed by MySQL:
 *   php artisan test --filter=GeneratedMasterDetailTest
 */
class GeneratedMasterDetailTest extends TestCase
{
    use RefreshDatabase;

    public function test_quote_cascade_deletes_quote_lines(): void
    {
        $quote = Quote::factory()->create();
        $line = QuoteLine::factory()->for($quote)->create();

        $this->assertDatabaseHas('quote_lines', ['id' => $line->id]);

        $quote->delete();

        $this->assertDatabaseMissing('quotes', ['id' => $quote->id]);
        $this->assertDatabaseMissing('quote_lines', ['id' => $line->id]);
    }

    public function test_sales_order_cascade_deletes_order_lines(): void
    {
        $order = SalesOrder::factory()->create();
        $line = OrderLine::factory()->for($order)->create();

        $order->delete();

        $this->assertDatabaseMissing('sales_orders', ['id' => $order->id]);
        $this->assertDatabaseMissing('order_lines', ['id' => $line->id]);
    }

    public function test_lookup_reference_does_not_cascade(): void
    {
        // Customer → Contact is a weak (lookup) reference and must NOT cascade.
        $customer = \App\Models\Customer::factory()->create();
        $contact = \App\Models\Contact::factory()->for($customer)->create();

        $customer->delete();

        // Contact remains because the FK is RESTRICT (no cascade).
        $this->assertDatabaseHas('contacts', ['id' => $contact->id]);
    }
}
