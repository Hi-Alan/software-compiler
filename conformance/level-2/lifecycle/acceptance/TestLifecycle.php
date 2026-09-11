<?php

namespace Tests\Feature;

use App\Models\ProcurementOrder;
use Tests\TestCase;

class TestLifecycle extends TestCase
{
    /**
     * Enum Co-Presence: status values match BIR lifecycle states.
     *
     * The compiler must generate the status abstract with each state
     * declared in the BIR lifecycle spec.
     */
    public function test_lifecycle_status_enum_co_present(): void
    {
        $declared = [
            'draft',
            'submitted',
            'under_review',
            'approved',
            'ordered',
            'received',
            'rejected',
            'cancelled',
        ];

        $order = new ProcurementOrder();

        /** @var array<string, int> $available */
        $available = $order->getAvailableStatuses();

        $this->assertCount(8, $declared);
        $this->assertEqualsCanonicalizing(
            array_flip($declared),
            $available
        );
    }

    /* ------------------------------------------------------------------
     * 2. Positive-guard: initial(S) (draft) → submitted via submit()
     * ------------------------------------------------------------------ */
    public function test_submit_from_draft(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Buy widgets',
            'status'  => 'draft',
        ]);

        $this->assertTrue($order->submit());
        $order->refresh();
        $this->assertSame('submitted', $order->status);
    }

    /* ------------------------------------------------------------------
     * 3. Positive-guard: submitted → under_review → approved
     * ------------------------------------------------------------------ */
    public function test_review_and_approve(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Buy gadgets',
            'status'  => 'submitted',
        ]);

        $this->assertTrue($order->review());
        $order->refresh();
        $this->assertSame('under_review', $order->status);

        $this->assertTrue($order->approve());
        $order->refresh();
        $this->assertSame('approved', $order->status);
    }

    /* ------------------------------------------------------------------
     * 4. Positive-guard: approved → ordered → received
     * ------------------------------------------------------------------ */
    public function test_order_and_receive(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Buy equipment',
            'status'  => 'approved',
        ]);

        $this->assertTrue($order->order());
        $order->refresh();
        $this->assertSame('ordered', $order->status);

        $this->assertTrue($order->receive());
        $order->refresh();
        $this->assertSame('received', $order->status);
    }

    /* ------------------------------------------------------------------
     * 5. Ambiguity + don't-care transition: escalate (under_review → approved)
     * ------------------------------------------------------------------ */
    public function test_escalate_same_as_approve(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Escalation test',
            'status'  => 'under_review',
        ]);

        $this->assertTrue($order->escalate());
        $order->refresh();
        $this->assertSame('approved', $order->status);
    }

    /* ------------------------------------------------------------------
     * 6. Negative-guard: unreachable transitions MUST be rejected.
     * ------------------------------------------------------------------ */
    public function test_unreachable_submit_from_submitted(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Already submitted',
            'status'  => 'submitted',
        ]);

        // submitted → submitted (self) via submit is NOT valid
        $this->assertFalse($order->submit());
        $order->refresh();
        $this->assertSame('submitted', $order->status);
    }

    public function test_unreachable_order_from_submitted(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Skip review',
            'status'  => 'submitted',
        ]);

        // submitted → ordered is NOT valid (must go through under_review first)
        $this->assertFalse($order->order());
        $order->refresh();
        $this->assertSame('submitted', $order->status);
    }

    public function test_unreachable_cancel_from_ordered(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Can\'t cancel once ordered',
            'status'  => 'ordered',
        ]);

        // ordered → cancelled is NOT valid
        $this->assertFalse($order->cancel());
        $order->refresh();
        $this->assertSame('ordered', $order->status);
    }

    public function test_unreachable_cancel_from_received(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Received order',
            'status'  => 'received',
        ]);

        // received → cancelled is NOT valid
        $this->assertFalse($order->cancel());
        $order->refresh();
        $this->assertSame('received', $order->status);
    }

    public function test_unreachable_receive_from_ordered(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Already ordered',
            'status'  => 'ordered',
        ]);

        // ordered → ordered (self) via receive is NOT valid (already past that)
        $this->assertFalse($order->receive());
        $order->refresh();
        $this->assertSame('ordered', $order->status);
    }

    public function test_unreachable_reject_from_approved(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Approved order',
            'status'  => 'approved',
        ]);

        // approved → rejected is NOT valid
        $this->assertFalse($order->reject());
        $order->refresh();
        $this->assertSame('approved', $order->status);
    }

    public function test_unreachable_reject_from_received(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Received already',
            'status'  => 'received',
        ]);

        // received → rejected is NOT valid
        $this->assertFalse($order->reject());
        $order->refresh();
        $this->assertSame('received', $order->status);
    }

    public function test_unreachable_submit_from_cancelled(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Cancelled order',
            'status'  => 'cancelled',
        ]);

        // cancelled → submitted (send a new order) is NOT the right transition
        $this->assertFalse($order->submit());
        $order->refresh();
        $this->assertSame('cancelled', $order->status);
    }

    /* ------------------------------------------------------------------
     * 7. Negative-guard: cancel to cancelled from multiple source states
     * ------------------------------------------------------------------ */
    public function test_cancel_from_submitted(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Cancelled during review',
            'status'  => 'submitted',
        ]);

        $this->assertTrue($order->cancel());
        $order->refresh();
        $this->assertSame('cancelled', $order->status);
    }

    public function test_cancel_from_under_review(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Cancelled while under review',
            'status'  => 'under_review',
        ]);

        $this->assertTrue($order->cancel());
        $order->refresh();
        $this->assertSame('cancelled', $order->status);
    }

    /* ------------------------------------------------------------------
     * 8. Negative-guard: reject to rejected from multiple source states
     * ------------------------------------------------------------------ */
    public function test_reject_from_submitted(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Rejected item',
            'status'  => 'submitted',
        ]);

        $this->assertTrue($order->reject());
        $order->refresh();
        $this->assertSame('rejected', $order->status);
    }

    public function test_reject_from_under_review(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Rejected during review',
            'status'  => 'under_review',
        ]);

        $this->assertTrue($order->reject());
        $order->refresh();
        $this->assertSame('rejected', $order->status);
    }

    /* ------------------------------------------------------------------
     * 9. Terminal-state immutability: rejected orders can't transition further
     * ------------------------------------------------------------------ */
    public function test_reject_is_terminal(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Already rejected',
            'status'  => 'rejected',
        ]);

        // No transitions defined FROM rejected state
        $this->assertFalse($order->submit());
        $this->assertFalse($order->receive());
        $this->assertFalse($order->cancel());
        $this->assertFalse($order->approve());

        $order->refresh();
        $this->assertSame('rejected', $order->status);
    }

    /* ------------------------------------------------------------------
     * 10. Terminal-state immutability: cancelled orders can't transition further
     * ------------------------------------------------------------------ */
    public function test_cancel_is_terminal(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Already cancelled',
            'status'  => 'cancelled',
        ]);

        // No transitions defined FROM cancelled state
        $this->assertFalse($order->submit());
        $this->assertFalse($order->receive());
        $this->assertFalse($order->approve());

        $order->refresh();
        $this->assertSame('cancelled', $order->status);
    }

    /* ------------------------------------------------------------------
     * 11. Terminal-state immutability: received orders can't transition further
     * ------------------------------------------------------------------ */
    public function test_receive_is_terminal(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Already received',
            'status'  => 'received',
        ]);

        // No transitions defined FROM received state
        $this->assertFalse($order->submit());
        $this->assertFalse($order->order());
        $this->assertFalse($order->cancel());
        $this->assertFalse($order->reject());

        $order->refresh();
        $this->assertSame('received', $order->status);
    }

    /* ------------------------------------------------------------------
     * 12. Cross-entity lifecycle chain: submit → receive completes full flow
     * ------------------------------------------------------------------ */
    public function test_full_lifecycle_flow(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Full lifecycle test',
            'status'  => 'draft',
        ]);

        $this->assertTrue($order->submit());
        $this->assertSame('submitted', $order->fresh()->status);

        $this->assertTrue($order->review());
        $this->assertSame('under_review', $order->fresh()->status);

        $this->assertTrue($order->approve());
        $this->assertSame('approved', $order->fresh()->status);

        $this->assertTrue($order->order());
        $this->assertSame('ordered', $order->fresh()->status);

        $this->assertTrue($order->receive());
        $this->assertSame('received', $order->fresh()->status);
    }

    /* ------------------------------------------------------------------
     * 13. Cross-entity lifecycle chain: submit → reject at branch point
     * ------------------------------------------------------------------ */
    public function test_full_lifecycle_reject_under_review(): void
    {
        $order = ProcurementOrder::create([
            'title'   => 'Reject during review',
            'status'  => 'draft',
        ]);

        $this->assertTrue($order->submit());
        $this->assertSame('submitted', $order->fresh()->status);

        $this->assertTrue($order->review());
        $this->assertSame('under_review', $order->fresh()->status);

        $this->assertTrue($order->reject());
        $this->assertSame('rejected', $order->fresh()->status);
    }
}
