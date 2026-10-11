<?php

namespace Tests\Acceptance;

use Illuminate\Foundation\Testing\TestCase as BaseTestCase;

/**
 * Shared acceptance ENGINE (protocol-free).
 *
 * Reads the framework-agnostic spec (led-erp-m1.yaml) and orchestrates
 * scenario execution. Every protocol decision is delegated to a DIALECT
 * (transport adapter) composed into the same test class:
 *
 *   - specAuthMaterialize(?string $role): ?string   — actor → opaque handle
 *   - specCall(...): array{status,payload}          — semantic action → HTTP
 *   - specCreatedId(array $payload): ?int           — create envelope → id
 *
 * Dialect discipline (must be enforced at review):
 *   1. a dialect ONLY does: URL/method mapping, request-body assembly,
 *      response-field extraction — no business judgment, no default-value
 *      filling, no state inference.
 *   2. every dialect method stays <= 20 lines.
 *   3. A-only scenarios (track: A) never enter the equivalence denominator.
 *
 * @mixin \Illuminate\Foundation\Testing\TestCase
 */
trait RunnerEngine
{
    /** @var array<string,array{resource:string,id:int}> created entities by ref */
    protected array $specRefs = [];

    /** @var array<string,string|null> role => actor handle (dialect-provided) */
    protected array $specActors = [];

    /** @var array<string,int> action/seed ref => recorded http status (error cases) */
    protected array $specHttpErrors = [];

    /** @var array<string,array<int>> list action ref => extracted row ids */
    protected array $specListResults = [];

    /** @var array<string,bool> one-time dialect setup guard */
    protected array $specDialectReady = [];

    protected string $specPath = '';

    /** @var array<string,array{seed:int,action:int,assert:int}> TEMP probe */
    protected array $specProbe = [];

    /** @var string TEMP probe: scenario currently being run */
    protected string $specCurrentId = '';

    protected function specLoad(string $yamlPath): void
    {
        $this->specPath = $yamlPath;
    }

    /**
     * Run EVERY scenario, then judge.
     *
     * The engine used to `throw` on the first failing scenario, which made
     * two things true at once: the remaining scenarios never executed, and
     * the SPEC_REPORT file was never written (it is written after the loop).
     * A caller then read "N/M passed" off the scenario count and counted the
     * unexecuted ones as passes — a FAIL-FAST runner turns "not run" into
     * "run and green", which overstates equivalence in exactly the direction
     * that matters at a cutover gate.
     *
     * So: collect every scenario's real outcome first, persist the report
     * (including the summary), and only then fail. The test still goes red
     * when any scenario failed — the verdict is unchanged, only the
     * denominator becomes true.
     */
    protected function specRunAll(): void
    {
        $spec = $this->specParse($this->specPath);
        $this->assertIsArray($spec, 'spec parse failed: '.$this->specPath);
        $rows = [];
        $failed = [];
        foreach ($spec['scenarios'] as $scenario) {
            $startedAt = hrtime(true);
            try {
                $this->specRunScenario($scenario);
                $rows[] = $this->specReportRow($scenario, 'pass', $startedAt, '');
            } catch (\Throwable $e) {
                $rows[] = $this->specReportRow($scenario, 'fail', $startedAt, $e->getMessage());
                $failed[] = $scenario['id'];
            }
        }

        $summary = [
            'total' => count($rows),
            'executed' => count($rows),
            'passed' => count($rows) - count($failed),
            'failed' => count($failed),
            'failed_ids' => $failed,
        ];
        $this->specWriteReport($rows, $summary);

        if ($failed !== []) {
            $this->fail(
                'spec '.$this->specPath."\n"
                ."  {$summary['passed']}/{$summary['total']} passed, {$summary['failed']} failed\n"
                .'  failed: '.implode(', ', $failed)
            );
        }
    }

    /**
     * Persist the per-scenario report. Written on the failing path too — a
     * gate that only leaves evidence when it is green cannot be audited.
     */
    protected function specWriteReport(array $rows, array $summary): void
    {
        $reportPath = getenv('SPEC_REPORT');
        if ($reportPath === false || $reportPath === '') {
            return;
        }
        file_put_contents($reportPath, json_encode([
            'version' => 2,
            'generated_at' => date('c'),
            'summary' => $summary,
            'scenarios' => $rows,
        ], JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES).PHP_EOL);
    }

    /**
     * Per-case report row: business status only — the HTTP envelope that led
     * there is a transport detail and intentionally not recorded.
     */
    protected function specReportRow(array $scenario, string $status, int $startedNs, string $detail): array
    {
        return [
            'case_id' => $scenario['id'],
            'title' => $scenario['title'] ?? '',
            'weight' => $scenario['weight'] ?? 1,
            'status' => $status,
            'duration_ms' => (int) round((hrtime(true) - $startedNs) / 1e6),
            'detail' => $detail,
        ];
    }

    /**
     * Parse a YAML spec file. Prefers symfony/yaml (pure PHP, shipped in the
     * generated composer.json) and falls back to ext-yaml when present.
     */
    protected function specParse(string $path): array
    {
        if (class_exists(\Symfony\Component\Yaml\Yaml::class)) {
            $parsed = \Symfony\Component\Yaml\Yaml::parseFile($path);
            if (is_array($parsed)) {
                return $parsed;
            }
        }
        if (function_exists('yaml_parse_file')) {
            $parsed = yaml_parse_file($path);
            if (is_array($parsed)) {
                return $parsed;
            }
        }
        $this->fail('no yaml parser available: install symfony/yaml or ext-yaml');

        return [];
    }

    protected function specRunScenario(array $scenario): void
    {
        $id = $scenario['id'];
        $this->specRefs = [];
        $this->specHttpErrors = [];
        $this->specCurrentId = $id;
        $this->specProbe[$id] = ['seed' => 0, 'action' => 0, 'assert' => 0];
        $errors = [];

        foreach ($scenario['seed'] ?? [] as $seed) {
            try {
                $this->specSeed($seed);
            } catch (\Throwable $e) {
                $errors[] = "seed {$seed['ref']}: {$e->getMessage()}";
            }
        }

        foreach ($scenario['actions'] ?? [] as $action) {
            try {
                $this->specAction($action);
            } catch (\Throwable $e) {
                $errors[] = "action {$action['ref']} ({$action['call']}): {$e->getMessage()}";
            }
        }

        foreach ($scenario['asserts'] ?? [] as $assert) {
            try {
                $this->specAssert($assert);
            } catch (\Throwable $e) {
                $errors[] = "assert {$assert['on']}: {$e->getMessage()}";
            }
        }

        if ($errors !== []) {
            $this->fail("[{$id}] {$scenario['title']}\n  - ".implode("\n  - ", $errors));
        }
    }

    protected function specSeed(array $seed): void
    {
        $data = $this->specResolveRefs($seed['data'] ?? []);
        $actor = $this->specActorFor($seed['as'] ?? null);
        [$status, $payload] = $this->specCall('create', $seed['resource'], null, null, [], $data, $actor);
        if ($status >= 400) {
            $this->specHttpErrors[$seed['ref']] = $status;
            $this->fail("seed {$seed['ref']} create failed with HTTP {$status}: ".substr($this->specBodyText($payload), 0, 300));
        }
        $this->assertTrue($status >= 200 && $status < 300, "seed {$seed['ref']} create status {$status}");
        $createdId = $this->specCreatedId($payload);
        $this->assertNotNull($createdId, "seed {$seed['ref']}: no id in create response");
        $this->specRefs[$seed['ref']] = ['resource' => $seed['resource'], 'id' => (int) $createdId];
    }

    protected function specAction(array $action): void
    {
        $call = $action['call'];
        $resource = $action['resource'];
        $id = isset($action['id']) ? $this->specRefValue($action['id']) : null;
        $actor = $this->specActorFor($action['as'] ?? null);
        $expectError = (bool) ($action['expect_error'] ?? false);
        $data = $this->specResolveRefs($action['data'] ?? []);
        [$status, $payload] = $this->specCall($call, $resource, $id, $action['action'] ?? null, $action['query'] ?? [], $data, $actor);

        if (isset($action['ref'])) {
            if ($expectError) {
                $this->specHttpErrors[$action['ref']] = $status;
            }
            if ($call === 'list') {
                $this->specListResults[$action['ref']] = $this->specExtractIds($payload);
            }
            if (! $expectError && in_array($call, ['create', 'derive'], true)) {
                $createdId = $this->specCreatedId($payload);
                $this->assertNotNull($createdId, "action {$action['ref']} ({$call}): no id in response");
                $targetResource = $action['target'] ?? $resource;
                if ($call === 'derive') {
                    $targetResource = $action['target'] ?? 'delivery-order';
                }
                $this->specRefs[$action['ref']] = [
                    'resource' => $targetResource,
                    'id' => (int) $createdId,
                ];
            }
        }
        $this->specRecordOutcome($action['ref'] ?? null, $status, $expectError, $payload);
    }

    protected function specAssert(array $assert): void
    {
        $on = $assert['on'];

        if (array_key_exists('http_error', $assert)) {
            $actual = $this->specHttpErrors[$on] ?? null;
            $this->assertSame((int) $assert['http_error'], (int) ($actual ?? 0), "{$on} http error mismatch (expected {$assert['http_error']}, got ".($actual ?? 'no-error').')');
            return;
        }
        // List refs never re-fetch a single entity: contains/not_contains are
        // decided on the ids captured by the list action itself.
        if (array_key_exists('contains_id', $assert)) {
            $ids = $this->specListResults[$on] ?? [];
            $this->assertContains($this->specRefValue($assert['contains_id']), $ids, "{$on} should contain {$assert['contains_id']}");
            return;
        }
        if (array_key_exists('not_contains_id', $assert)) {
            $ids = $this->specListResults[$on] ?? [];
            $this->assertNotContains($this->specRefValue($assert['not_contains_id']), $ids, "{$on} should NOT contain {$assert['not_contains_id']}");
            return;
        }
        // An earlier seed/action step failed for this ref (already surfaced in
        // the scenario error list); value asserts on a broken fixture add no
        // signal, so skip them.
        if (isset($this->specHttpErrors[$on])) {
            return;
        }
        [$status, $payload] = $this->specFetchLatest($on);

        if (array_key_exists('expect_missing', $assert) && $assert['expect_missing']) {
            $this->assertSame(404, $status, "expected {$on} to be missing, got {$status}");
            return;
        }
        $expected = $assert['eq'];
        if (is_string($expected) && str_starts_with($expected, '$')) {
            $expected = $this->specRefValue($expected);
        }
        $value = $this->specValueAt($payload, $assert['path']);
        $this->assertSame($expected, $value, "{$on}.{$assert['path']} expected ".var_export($expected, true).' got '.var_export($value, true));
    }

    // ---- engine helpers (protocol-free) ----

    /**
     * Resolve the actor handle for a spec role, asking the dialect once per
     * role. null (no `as:`) means "default fixture creator": the Compiler
     * dialect keeps it anonymous, the Realsee dialect maps it to manager —
     * the identity of fixture seeding is a transport concern.
     */
    protected function specActorFor(?string $role): ?string
    {
        $key = $role ?? '__default__';
        if (array_key_exists($key, $this->specActors)) {
            return $this->specActors[$key];
        }
        if (! ($this->specDialectReady['setup'] ?? false)) {
            $this->specDialectSetup();
            $this->specDialectReady['setup'] = true;
        }
        $this->specActors[$key] = $this->specAuthMaterialize($role);

        return $this->specActors[$key];
    }

    protected function specRecordOutcome(?string $ref, int $status, bool $expectError, array $payload): void
    {
        if ($expectError) {
            $this->assertTrue($status >= 400, "expected error status, got {$status}");

            return;
        }
        $this->assertTrue($status < 400, "unexpected error status {$status}: ".substr($this->specBodyText($payload), 0, 300));
    }

    /**
     * Value assertions read the authoritative business state, so fetch as the
     * widest reader created so far (manager > sales > sales_b). Track scopes
     * record reads by ownership, so an anonymous GET would 401/403 and
     * masquerade as "state is null".
     *
     * @return array{0:int,1:array}
     */
    protected function specFetchLatest(string $ref): array
    {
        if (! isset($this->specRefs[$ref])) {
            throw new \RuntimeException("unknown ref {$ref}");
        }
        $resource = $this->specRefs[$ref]['resource'];
        $id = (int) $this->specRefs[$ref]['id'];

        $actor = null;
        foreach (['manager', 'manager_ta', 'manager_tb', 'warehouse', 'finance', 'sales', 'sales_ta', 'sales_tb', 'sales_b'] as $role) {
            if (isset($this->specActors[$role])) {
                $actor = $this->specActors[$role];
                break;
            }
        }

        return $this->specCall('get', $resource, $id, null, [], [], $actor);
    }

    /**
     * Replace spec refs ($name) with recorded ids. Value substitution only —
     * logical-to-physical FIELD renaming (partner → partner_id) is the
     * dialect's job.
     */
    protected function specResolveRefs(array $data): array
    {
        foreach ($data as $k => $v) {
            if (is_string($v) && str_starts_with($v, '$')) {
                $name = substr($v, 1);
                if (! isset($this->specRefs[$name])) {
                    throw new \RuntimeException("ref {$v} not created yet");
                }
                $data[$k] = (int) $this->specRefs[$name]['id'];
            }
        }

        return $data;
    }

    protected function specRefValue(string $ref): int
    {
        return (int) ($this->specRefs[substr($ref, 1)]['id'] ?? 0);
    }

    protected function specExtractIds(array $payload): array
    {
        $rows = $payload['data'] ?? $payload ?? [];

        return array_map(static fn ($r) => (int) ($r['id'] ?? 0), $rows);
    }

    /**
     * Read a business value from a show/fetch payload. Both dialects expose
     * the fetched entity under `data.*` on their show endpoints.
     */
    protected function specValueAt(array $payload, string $path)
    {
        return data_get($payload, 'data.'.$path, data_get($payload, $path));
    }

    /**
     * Error text snippet from a payload for failure messages.
     */
    protected function specBodyText(array $payload): string
    {
        return json_encode($payload, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES) ?: '';
    }

    // ---- dialect contract (implemented by the composed dialect trait) ----

    abstract protected function specDialectSetup(): void;

    abstract protected function specAuthMaterialize(?string $role): ?string;

    /**
     * @return array{0:int,1:array} [http status, decoded json payload]
     */
    abstract protected function specCall(string $call, string $resource, ?int $id, ?string $action, array $query, array $data, ?string $actor): array;

    abstract protected function specCreatedId(array $payload): ?int;
}
