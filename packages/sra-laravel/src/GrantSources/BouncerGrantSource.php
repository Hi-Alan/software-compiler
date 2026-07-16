<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * Thin adapter for Silber\Bouncer when present in the host application.
 *
 * Phase 0 ships the interface; host apps wire Bouncer abilities into this source.
 */
final class BouncerGrantSource implements GrantSource
{
    public function __construct(
        private readonly GrantSource $delegate,
    ) {}

    public function name(): string
    {
        return 'bouncer';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->delegate->supports($ability, $resource, $user);
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        return $this->delegate->check($user, $ability, $resource);
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        $path = $this->delegate->explain($user, $ability, $resource);

        if ($path === null) {
            return null;
        }

        return new ExplainPath(
            path: ReasonCode::L1,
            l1Role: $path->l1Role,
            description: 'via Bouncer',
        );
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        return array_map(
            fn (SubjectCategory $c) => new SubjectCategory(
                path: ReasonCode::L1,
                l1Role: $c->l1Role,
                description: 'via Bouncer',
            ),
            $this->delegate->describeSubjects($ability, $target),
        );
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        return $this->delegate->isBoundedForSubjectLookup($ability, $target);
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        return $this->delegate->compileSubjects($ability, $target);
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        return $this->delegate->compileScope($user, $ability);
    }

    public static function fromRoleGrantSource(RoleGrantSource $source): self
    {
        return new self($source);
    }
}
