<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Scope;

use Illuminate\Database\Eloquent\Builder;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;

/**
 * Compiles GrantSource::compileScope results into a single OR-ed Eloquent constraint.
 */
final class ScopeCompiler
{
    /**
     * @param  GrantSource[]  $sources
     */
    public function applyVisible(mixed $user, Builder $query, array $sources): Builder
    {
        return $this->apply($user, 'visible', $query, $sources);
    }

    /**
     * @param  GrantSource[]  $sources
     */
    public function applyAbility(mixed $user, string $ability, Builder $query, array $sources): Builder
    {
        return $this->apply($user, $ability, $query, $sources);
    }

    /**
     * @param  GrantSource[]  $sources
     */
    private function apply(mixed $user, string $ability, Builder $query, array $sources): Builder
    {
        $query->where(function (Builder $outer) use ($user, $ability, $sources) {
            $any = false;

            foreach ($sources as $source) {
                $compiled = $source->compileScope($user, $ability);

                if ($compiled === null) {
                    continue;
                }

                $outer->orWhere($compiled);
                $any = true;
            }

            if (! $any) {
                $outer->whereRaw('0 = 1');
            }
        });

        return $query;
    }
}
