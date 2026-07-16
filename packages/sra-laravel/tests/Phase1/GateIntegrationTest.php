<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase1;

use Illuminate\Support\Facades\Gate;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\Gate\SraGate;
use SoftwareCompiler\SraLaravel\GrantSources\DataRoleGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Stakeholders\DataRoleStakeholderResolver;
use SoftwareCompiler\SraLaravel\Tests\Support\TestProject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

final class GateIntegrationTest extends TestCase
{
    #[Test]
    public function gate_before_delegates_to_sra_authorizer(): void
    {
        $resolver = new DataRoleStakeholderResolver([
            'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
        ]);

        $authz = new SraAuthorizer(
            grantSources: [
                new DataRoleGrantSource(
                    resolver: $resolver,
                    roleAbilities: ['assistant' => ['view' => true]],
                ),
            ],
        );

        SraGate::registerBefore($authz);

        $project = new TestProject('proj_A', assistant_ids: ['u_zhang']);
        $user = new TestUser('u_zhang');

        $this->assertTrue(Gate::forUser($user)->allows('view', $project));
        $this->assertFalse(Gate::forUser(new TestUser('u_outsider'))->allows('view', $project));
    }
}
