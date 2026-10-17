<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests\Support;

use Closure;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * Minimal grant source for the row-level slot tests: its compileScope is
 * whatever the test says it is. A null scope means "this source cannot
 * contribute", which drives ScopeCompiler to its documented no-source
 * fallback (whereRaw('0 = 1')).
 */
final class ProbeGrantSource implements GrantSource
{
    public function __construct(private readonly ?Closure $scope) {}

    public function name(): string
    {
        return 'probe';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->scope !== null;
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        return $this->scope !== null;
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        if ($this->scope === null) {
            return null;
        }

        return new ExplainPath(path: ReasonCode::L1, description: 'probe grant');
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        return [new SubjectCategory(path: ReasonCode::L1, description: 'probe')];
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        return false;
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        return null;
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        return $this->scope;
    }
}
