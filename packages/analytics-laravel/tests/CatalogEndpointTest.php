<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;

/**
 * D-36 completion line, item 1: the catalog endpoint returns the business
 * queryable fields intersected with the subject's authorization — and NEVER a
 * table name or a column name (D-36 #4).
 *
 * The intersection itself is computed by the compiler at compile time and
 * shipped as catalog.json; the host's job is to serialize it directly and not
 * to re-derive (or leak) anything else.
 */
final class CatalogEndpointTest extends TestCase
{
    #[Test]
    public function catalog_returns_the_committed_intersection_verbatim(): void
    {
        $response = $this->getJson('/analytics-test/session-analytics/catalog');

        $response->assertOk();

        $expected = json_decode(
            (string) file_get_contents(TestCase::artifactsPath().'/catalog.json'),
            true,
        );

        $this->assertSame($expected, $response->json());
    }

    #[Test]
    public function catalog_response_carries_no_table_or_column_names(): void
    {
        $response = $this->getJson('/analytics-test/session-analytics/catalog');
        $response->assertOk();

        $body = $response->getContent();

        // Physical relation names and physical column names. Every one of
        // these is absent from the committed catalog.json itself — this
        // assertion would be vacuous if it listed something the golden
        // contains (e.g. `amount`, a business field that is also a column).
        foreach ([
            'visits',
            'deals',
            'customer_id',
            'internal_token',
            'remark',
            'first_on',
            'dur0',
            'reqvisit',
        ] as $physicalName) {
            $this->assertStringNotContainsString($physicalName, $body, "catalog leaked physical name {$physicalName}");
        }

        // The business side of the contract is still there: every field carries
        // its authorization basis.
        $fields = $response->json('fields');
        $this->assertCount(12, $fields);
        foreach ($fields as $field) {
            $this->assertArrayHasKey('basis', $field);
            $this->assertArrayHasKey('entity', $field);
            $this->assertArrayHasKey('field', $field);
            $this->assertArrayNotHasKey('table', $field);
            $this->assertArrayNotHasKey('column', $field);
        }
    }
}
