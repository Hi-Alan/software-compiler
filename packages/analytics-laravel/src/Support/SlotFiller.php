<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

use Closure;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\UnreplacedSlotException;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;

/**
 * Fills the `:scc_auth_<n>` predicate tokens the compiler left in the SQL.
 *
 * The tokens are placeholders for row-visibility predicates; the host only
 * REPLACES them (D-36 #3 — PHP never rewrites SELECT/JOIN/GROUP BY, and the
 * hole for a whole-query template sits inside the inner subquery, not on the
 * median's outer layer).
 *
 * Noop mode substitutes `1 = 1` — the faithful no-op the committed value gate
 * and generator use. Sra mode substitutes the current subject's predicate,
 * extracted from sra-laravel's Authorizer via a probe query built with the
 * compiler-given alias. With no authorization source the authorizer's own
 * fallback (`whereRaw('0 = 1')`) is what lands in the statement.
 *
 * A token that cannot be filled — undeclared by the slots manifest, or with an
 * empty predicate — refuses execution.
 */
final class SlotFiller
{
    /**
     * @param array<string, mixed> $config the analytics config (models, connection)
     * @param (Closure(): Authorizer)|null $authorizer resolved lazily; never touched in Noop mode
     */
    public function __construct(
        private readonly Artifacts $artifacts,
        private readonly array $config,
        private readonly ?Closure $authorizer = null,
    ) {}

    /**
     * @return array{0: string, 1: array<string, mixed>} the filled SQL and the named bindings the fill introduced
     */
    public function fill(string $sql, string $queryId, mixed $user, SlotMode $mode): array
    {
        $slotsEntry = $this->artifacts->slotsFor($queryId);

        return $this->fillWithSlots($sql, $queryId, $slotsEntry['slots'] ?? [], $user, $mode);
    }

    /**
     * The same fill, for a hole list that did not come from the committed
     * slots artifact.
     *
     * A session-compiled statement has no entry in analytics.slots.json — it
     * was not in the build — so its holes travel with the compiler's answer
     * (SessionCompiler). Everything after the hole list is identical to the
     * precompiled path: one token, one predicate, one fill, and a token left
     * behind refuses execution. That is deliberate: the two paths differ in
     * where the SQL and its holes were BORN, never in how they are guarded.
     *
     * @param list<array<string, mixed>> $slots
     * @return array{0: string, 1: array<string, mixed>} the filled SQL and the named bindings the fill introduced
     */
    public function fillWithSlots(string $sql, string $queryId, array $slots, mixed $user, SlotMode $mode, array $tables = []): array
    {
        $slotsByToken = [];
        foreach ($slots as $slot) {
            $slotsByToken[(string) ($slot['token'] ?? '')] = $slot;
        }

        $namedBindings = [];
        // The positional-to-named counter runs ACROSS slots, not per slot: two
        // slots each numbering from zero would collide (`:scc_w_0` bound
        // twice), and with differing predicates the second binding would
        // silently win — executing a predicate neither source declared.
        $next = 0;

        $filled = preg_replace_callback(
            '/:scc_auth_\d+/',
            function (array $matches) use ($queryId, $slotsByToken, $user, $mode, $tables, &$namedBindings, &$next): string {
                $token = $matches[0];

                if ($mode === SlotMode::Noop) {
                    return '1 = 1';
                }

                $slot = $slotsByToken[$token] ?? null;
                if ($slot === null) {
                    throw new UnreplacedSlotException($queryId, $token);
                }

                [$predicate, $bindings] = $this->predicateFor($slot, $user, $tables);

                if ($predicate === '') {
                    throw new UnreplacedSlotException($queryId, $token);
                }

                [$predicate, $named] = self::toNamedParameters($predicate, $bindings, $next);
                $namedBindings = array_merge($namedBindings, $named);

                return $predicate;
            },
            $sql,
        );

        if ($filled === null) {
            throw new UnreplacedSlotException($queryId, '(regex failure)');
        }

        if (SqlScanner::hasSlotToken($filled)) {
            throw new UnreplacedSlotException($queryId, '(token left in statement)');
        }

        return [$filled, $namedBindings];
    }

    /**
     * The row-visibility predicate for one slot, extracted from the SRA
     * authorizer through a probe query carrying the compiler-given alias.
     *
     * @param array<string, mixed> $slot
     * @param array<string, string> $tables entity → physical table, for holes the
     *                                     host's committed projection may not
     *                                     know (a session query's own scans)
     * @return array{0: string, 1: list<mixed>}
     */
    private function predicateFor(array $slot, mixed $user, array $tables = []): array
    {
        if ($this->authorizer === null) {
            throw new UnreplacedSlotException('*', '(no authorizer configured)');
        }

        $entity = (string) ($slot['entity'] ?? '');
        $alias = (string) ($slot['alias'] ?? '');

        if ($entity === '' || $alias === '') {
            throw new UnreplacedSlotException('*', '(slot without entity or alias)');
        }

        $builder = $this->probeQuery($entity, $alias, $tables);

        // scopeVisible mutates the builder in place and returns it; with no
        // contributing source its own fallback is whereRaw('0 = 1').
        ($this->authorizer)()->scopeVisible($user, $builder);

        return WhereExtractor::from($builder);
    }

    /**
     * A query for the entity's model, FROM the physical table AS the slot's
     * alias, on the analytics connection (so the extracted predicate is
     * quoted by the same grammar that will run the statement).
     */
    private function probeQuery(string $entity, string $alias, array $tables = []): Builder
    {
        $model = $this->modelFor($entity, $tables);
        $connection = (string) ($this->config['connection'] ?? 'mysql');

        $model->setConnection($connection);

        return $model->newQuery()->from($model->getTable(), $alias);
    }

    private function modelFor(string $entity, array $tables = []): Model
    {
        $configured = $this->config['models'][$entity] ?? null;

        if (is_string($configured) && class_exists($configured)) {
            return new $configured;
        }

        // No host model declared for this entity: build one from the physical
        // table. The authorizer sees the same class for every entity, so grant
        // sources keyed on model class must be configured with a real model —
        // the fallback is for hosts whose authorization does not discriminate
        // by class.
        //
        // The caller's own table map wins over the committed projection: a
        // session query may scan an entity no committed query ever touched, so
        // the projection legitimately says nothing about it. Both names come
        // from the compiler, and the map is the compiler's answer for THIS
        // statement.
        $table = $tables[$entity] ?? $this->artifacts->tableFor($entity);

        if ($table === null) {
            throw new UnreplacedSlotException('*', "(no physical table known for entity {$entity})");
        }

        $model = new class extends Model
        {
            public $timestamps = false;

            protected $guarded = [];
        };
        $model->setTable($table);

        return $model;
    }

    /**
     * Rewrites positional `?` placeholders to named ones so the finished
     * statement stays all-named (PDO refuses to mix the two), keeping the
     * quote-aware rule: a `?` inside a string literal or identifier quote is
     * data, not a placeholder.
     *
     * `$next` is carried in and out so names stay unique across the whole
     * statement — including across slots, which is the only way a multi-slot
     * query (EXISTS inner + outer relation) can bind both predicates.
     *
     * @param list<mixed> $bindings
     * @return array{0: string, 1: array<string, mixed>}
     */
    private static function toNamedParameters(string $sql, array $bindings, int &$next): array
    {
        $out = '';
        $named = [];
        $position = 0;
        $len = strlen($sql);
        $inSingle = false;
        $inBacktick = false;

        for ($i = 0; $i < $len; $i++) {
            $c = $sql[$i];

            if ($inSingle) {
                $out .= $c;
                if ($c === '\\' && $i + 1 < $len) {
                    $out .= $sql[++$i];
                } elseif ($c === "'") {
                    $inSingle = false;
                }
                continue;
            }

            if ($inBacktick) {
                $out .= $c;
                if ($c === '`') {
                    $inBacktick = false;
                }
                continue;
            }

            if ($c === "'") {
                $inSingle = true;
                $out .= $c;
                continue;
            }

            if ($c === '`') {
                $inBacktick = true;
                $out .= $c;
                continue;
            }

            if ($c === '?') {
                // $position indexes THIS predicate's bindings (they start at 0
                // per predicate); $next only names the parameter, so names stay
                // unique across the whole statement. Conflating the two would
                // make a second slot's first placeholder look for binding 1 of
                // its own one-binding predicate.
                if (! array_key_exists($position, $bindings)) {
                    throw new UnreplacedSlotException('*', '(predicate placeholder without binding)');
                }
                $name = 'scc_w_'.$next;
                $named[$name] = $bindings[$position];
                $position++;
                $next++;
                $out .= ':'.$name;
                continue;
            }

            $out .= $c;
        }

        if ($position !== count($bindings)) {
            throw new UnreplacedSlotException('*', '(predicate has more bindings than placeholders)');
        }

        return [$out, $named];
    }
}
