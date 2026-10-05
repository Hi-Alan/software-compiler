<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase5;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/**
 * visibleFields — the field axis of SRA.
 *
 * The compiler keeps a readable_by field in the resource shape when some
 * declared role may read it, and hands the role list to the target. This is the
 * runtime half of that contract: the field is in the response shape, so the
 * only thing standing between an unauthorized reader and the value is this
 * filter. A no-op implementation would leave the compile-time warning
 * (PRES-PROJ-008) describing a protection that does not exist.
 *
 * Every case below pairs a role that may read with one that may not, so an
 * implementation that returned the input unchanged, or returned nothing, fails.
 */
final class VisibleFieldsTest extends TestCase
{
    /**
     * field => roles permitted to read it. Plain data, exactly as the compiler
     * emits it: no framework, no serializer, no resource class.
     */
    private const CUSTOMER_AUTHZ = [
        'ssn' => ['finance'],
        'cost_price' => ['finance', 'gm'],
    ];

    /** The full resource shape as Lower emits it, authorization metadata aside. */
    private const CUSTOMER_FIELDS = ['id', 'name', 'tier', 'ssn', 'cost_price'];

    private function authorizer(): SraAuthorizer
    {
        return new SraAuthorizer(userRoles: fn (mixed $user) => $user instanceof TestUser ? $user->roles : []);
    }

    #[Test]
    public function authorized_role_sees_the_restricted_fields(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_finance', roles: ['finance']),
            self::CUSTOMER_FIELDS,
            self::CUSTOMER_AUTHZ,
        );

        $this->assertSame(self::CUSTOMER_FIELDS, $visible);
    }

    #[Test]
    public function unauthorized_role_loses_exactly_the_restricted_fields(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_sales', roles: ['sales']),
            self::CUSTOMER_FIELDS,
            self::CUSTOMER_AUTHZ,
        );

        // Not "fewer fields" — exactly the unrestricted ones. An implementation
        // that also dropped `name` would pass a count-only assertion and hide
        // the field from everyone.
        $this->assertSame(['id', 'name', 'tier'], $visible);
    }

    #[Test]
    public function a_role_named_in_only_one_field_gets_only_that_field(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_gm', roles: ['gm']),
            self::CUSTOMER_FIELDS,
            self::CUSTOMER_AUTHZ,
        );

        $this->assertSame(['id', 'name', 'tier', 'cost_price'], $visible);
    }

    /**
     * A subject with no roles at all must see no restricted field. This is the
     * case a "return the input when the role list is empty" shortcut gets wrong
     * in the dangerous direction.
     */
    #[Test]
    public function subject_with_no_roles_sees_no_restricted_field(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_nobody'),
            self::CUSTOMER_FIELDS,
            self::CUSTOMER_AUTHZ,
        );

        $this->assertSame(['id', 'name', 'tier'], $visible);
    }

    /**
     * Holding one of several permitted roles is enough — readable_by is an
     * OR over roles (RFC-0001 monotone composition), not an AND.
     */
    #[Test]
    public function any_one_of_the_permitted_roles_grants_the_field(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_multi', roles: ['warehouse', 'gm']),
            self::CUSTOMER_FIELDS,
            self::CUSTOMER_AUTHZ,
        );

        $this->assertContains('cost_price', $visible);
        $this->assertNotContains('ssn', $visible, 'gm is not in ssn\'s readable_by');
    }

    /**
     * No authorization metadata means no field is restricted, so every field
     * passes. This is the no-PS / no-field-security path and it must not become
     * an accidental deny-all.
     */
    #[Test]
    public function absent_authorization_metadata_passes_every_field_through(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_sales', roles: ['sales']),
            self::CUSTOMER_FIELDS,
            [],
        );

        $this->assertSame(self::CUSTOMER_FIELDS, $visible);
    }

    /**
     * Metadata naming a field that is not in the shape is inert rather than
     * fatal. The compiler keeps the two sets consistent, but a stale artifact
     * must not turn every response into a 500.
     */
    #[Test]
    public function metadata_for_an_absent_field_is_ignored(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_sales', roles: ['sales']),
            ['id', 'name'],
            ['legacy_ssn' => ['finance']],
        );

        $this->assertSame(['id', 'name'], $visible);
    }

    /**
     * A field declared readable by nobody is cropped at compile time, so it
     * never reaches the filter. If one does arrive, no role satisfies it and it
     * is dropped — the runtime must not be the place that invents access.
     */
    #[Test]
    public function a_field_no_role_can_read_is_dropped_even_if_it_arrives(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_finance', roles: ['finance']),
            ['id', 'orphan'],
            ['orphan' => ['ghost_role']],
        );

        $this->assertSame(['id'], $visible);
    }

    /** Order is the response's order: reordering keys would churn every client. */
    #[Test]
    public function field_order_is_preserved(): void
    {
        $visible = $this->authorizer()->visibleFields(
            new TestUser('u_finance', roles: ['finance']),
            ['id', 'name', 'tier', 'ssn', 'cost_price'],
            self::CUSTOMER_AUTHZ,
        );

        $this->assertSame(['id', 'name', 'tier', 'ssn', 'cost_price'], array_values($visible));
    }

    /**
     * The filter decides nothing about the record: the same subject sees the
     * same field set whatever the resource is. A field-axis filter that varied
     * per record would make response shape data-dependent.
     */
    #[Test]
    public function the_filter_is_record_independent(): void
    {
        $authz = $this->authorizer();
        $user = new TestUser('u_sales', roles: ['sales']);

        $first = $authz->visibleFields($user, self::CUSTOMER_FIELDS, self::CUSTOMER_AUTHZ);
        $second = $authz->visibleFields($user, self::CUSTOMER_FIELDS, self::CUSTOMER_AUTHZ);

        $this->assertSame($first, $second);
    }
}
