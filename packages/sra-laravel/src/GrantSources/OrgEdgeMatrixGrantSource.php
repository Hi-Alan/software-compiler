<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;
use SoftwareCompiler\SraLaravel\Support\SubjectType;

/**
 * L2-D org-edge matrix: M(rel_code, l1_role) → abilities (R5).
 *
 * @phpstan-type MatrixRow array{rel: string, l1_role: string, abilities: string[]}
 */
final class OrgEdgeMatrixGrantSource implements GrantSource
{
    /**
     * @param  MatrixRow[]  $matrix
     * @param  (Closure(string, string): string[])  $membership  (deptId, l1Role) → user ids
     * @param  (Closure(mixed): array<int, array{dept: string, l1_role: string}>)  $userMemberships
     */
    public function __construct(
        private readonly array $matrix,
        private readonly string $entityClass,
        private readonly Closure $membership,
        private readonly Closure $userMemberships,
        private readonly string $stakeholderTable = 'sra_stakeholders',
    ) {}

    public function name(): string
    {
        return 'l2d_org_edge';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->hit($user, $ability, $resource) !== null;
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        return $this->hit($user, $ability, $resource) !== null;
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        $hit = $this->hit($user, $ability, $resource);

        if ($hit === null) {
            return null;
        }

        return new ExplainPath(
            path: ReasonCode::L2dOrgEdge,
            roleCode: $hit['rel'],
            l1Role: $hit['l1_role'],
            orgRel: $hit['rel'],
            description: "org_edge {$hit['rel']} × {$hit['l1_role']}",
        );
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        if (! $this->targetsEntity($target)) {
            return [];
        }

        $categories = [];

        foreach ($this->matrix as $row) {
            if (! in_array($ability, $row['abilities'], true) && $ability !== 'visible') {
                continue;
            }

            if ($ability === 'visible' && ! in_array('project.read', $row['abilities'], true)
                && ! in_array('read', $row['abilities'], true)) {
                continue;
            }

            $categories[] = new SubjectCategory(
                path: ReasonCode::L2dOrgEdge,
                roleCode: $row['rel'],
                l1Role: $row['l1_role'],
                orgRel: $row['rel'],
                description: "matrix {$row['rel']}×{$row['l1_role']}",
            );
        }

        return $categories;
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        return ! $this->isTypeLevel($target) && $this->targetsEntity($target);
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        if ($this->isTypeLevel($target) || ! $this->targetsEntity($target)) {
            return null;
        }

        $entityId = $this->entityId($target);
        if ($entityId === null) {
            return [];
        }

        $users = [];

        foreach ($this->matrix as $row) {
            if (! in_array($ability, $row['abilities'], true)) {
                continue;
            }

            $depts = $this->orgEdges($entityId, $row['rel']);
            foreach ($depts as $dept) {
                $users = array_merge($users, ($this->membership)($dept, $row['l1_role']));
            }
        }

        return array_values(array_unique(array_map('strval', $users)));
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        // Full SQL org⋈member compile deferred; instance path + R6 covered in Phase 4.
        return null;
    }

    /**
     * @return array{rel: string, l1_role: string}|null
     */
    private function hit(mixed $user, string $ability, mixed $resource): ?array
    {
        if (! $this->targetsEntity($resource)) {
            return null;
        }

        $entityId = $this->entityId($resource);
        if ($entityId === null) {
            return null;
        }

        $memberships = ($this->userMemberships)($user);

        foreach ($this->matrix as $row) {
            if (! in_array($ability, $row['abilities'], true)) {
                continue;
            }

            $depts = $this->orgEdges($entityId, $row['rel']);
            foreach ($memberships as $m) {
                if ($m['l1_role'] !== $row['l1_role']) {
                    continue;
                }
                if (in_array($m['dept'], $depts, true)) {
                    return ['rel' => $row['rel'], 'l1_role' => $row['l1_role']];
                }
            }
        }

        return null;
    }

    /**
     * @return string[]
     */
    private function orgEdges(string $entityId, string $rel): array
    {
        return Stakeholder::query()
            ->from($this->stakeholderTable)
            ->where('entity_type', $this->entityClass)
            ->where('entity_id', $entityId)
            ->where('role_code', $rel)
            ->where('subject_type', SubjectType::Org->value)
            ->pluck('subject_id')
            ->map(fn ($id) => (string) $id)
            ->all();
    }

    private function targetsEntity(mixed $resource): bool
    {
        if (is_string($resource)) {
            return $resource === $this->entityClass;
        }

        return is_object($resource) && $resource::class === $this->entityClass;
    }

    private function entityId(mixed $resource): ?string
    {
        if (! is_object($resource)) {
            return null;
        }

        if (property_exists($resource, 'id')) {
            return (string) $resource->id;
        }

        return method_exists($resource, 'getKey') ? (string) $resource->getKey() : null;
    }

    private function isTypeLevel(mixed $target): bool
    {
        return is_string($target) && class_exists($target);
    }
}
