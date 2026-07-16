<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase0;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\Exceptions\AbilityNotSubjectListableException;
use SoftwareCompiler\SraLaravel\Exceptions\UnboundedSubjectLookupException;
use SoftwareCompiler\SraLaravel\GrantSources\RoleGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestContract;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-R6-00 — unbounded type-level subjects lookup hard-rejects. */
final class SubjectLookupTest extends TestCase
{
    #[Test]
    public function tc_r6_00_unbounded_type_level_subjects_throws(): void
    {
        $l1 = new RoleGrantSource(
            roleAbilities: [
                'tenant-admin' => ['read' => true],
            ],
            boundedForTypeLevelSubjects: false,
        );

        $authz = new SraAuthorizer(
            grantSources: [$l1],
            subjectListableAbilities: ['read'],
        );

        $categories = $authz->subjectCategories('read', TestContract::class);

        $this->assertNotEmpty($categories);
        $this->assertSame(ReasonCode::L1, $categories[0]->path);
        $this->assertSame('tenant-admin', $categories[0]->l1Role);

        $this->expectException(UnboundedSubjectLookupException::class);
        $authz->subjects('read', TestContract::class);
    }

    #[Test]
    public function type_level_subjects_without_subject_listable_declaration_throws(): void
    {
        $authz = new SraAuthorizer(grantSources: []);

        $this->expectException(AbilityNotSubjectListableException::class);
        $authz->subjects('read', TestContract::class);
    }
}
