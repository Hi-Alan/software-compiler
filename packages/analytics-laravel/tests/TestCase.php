<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use Orchestra\Testbench\TestCase as Orchestra;
use SoftwareCompiler\AnalyticsLaravel\AnalyticsServiceProvider;
use SoftwareCompiler\AnalyticsLaravel\Tests\Support\SeedFixture;

abstract class TestCase extends Orchestra
{
    /** @var list<string> */
    private array $tempDirs = [];

    protected function getPackageProviders($app): array
    {
        // The analytics provider pulls in SraServiceProvider transitively (row-level
        // authorization is composed, not reimplemented).
        return [AnalyticsServiceProvider::class];
    }

    protected function defineEnvironment($app): void
    {
        $app['config']->set('database.default', 'testing');
        $app['config']->set('database.connections.testing', [
            'driver' => 'sqlite',
            'database' => ':memory:',
            'prefix' => '',
        ]);

        $app['config']->set('analytics', [
            'artifacts_path' => self::artifactsPath(),
            'connection' => 'testing',
            'dialect' => 'sqlite',
            'prefix' => 'analytics-test',
            // The committed corpus's reference instant (gen_results.py BASE).
            'base_date' => '2026-01-01',
            'models' => [
                'Visit' => \SoftwareCompiler\AnalyticsLaravel\Tests\Support\ProbeVisitModel::class,
                'Deal' => \SoftwareCompiler\AnalyticsLaravel\Tests\Support\ProbeDealModel::class,
            ],
            'user_resolver' => null,
        ]);
    }

    protected function setUp(): void
    {
        parent::setUp();

        $this->loadCommittedSeed();
    }

    /**
     * The committed analytics.x6 artifacts. Env-overridable so the clean-directory
     * acceptance can point at its own copy; never defaulted to a packages/ copy.
     */
    public static function artifactsPath(): string
    {
        $env = getenv('ANALYTICS_ARTIFACTS_DIR');

        return $env !== false && $env !== ''
            ? rtrim($env, '/')
            : dirname(__DIR__, 3).'/conformance/extensions/analytics.x6/expected';
    }

    /**
     * Loads the committed schema+seed (single source: agui-e2e/gen_results.py)
     * into the in-memory sqlite testing connection.
     */
    protected function loadCommittedSeed(): void
    {
        $fixture = SeedFixture::fromArtifactsPath(self::artifactsPath());

        foreach ($fixture->schemaStatements() as $ddl) {
            \Illuminate\Support\Facades\DB::connection('testing')->statement($ddl);
        }

        \Illuminate\Support\Facades\DB::connection('testing')->table('customers')->insert($fixture->customerRows());
        \Illuminate\Support\Facades\DB::connection('testing')->table('visits')->insert($fixture->visitRows());
        \Illuminate\Support\Facades\DB::connection('testing')->table('deals')->insert($fixture->dealRows());
    }

    /**
     * Configures the row-level grant sources for this test. A null scope means
     * "no source can contribute" — the SRA path's documented deny-all.
     */
    protected function configureGrants(?\Closure $scope): void
    {
        config(['sra.grant_sources' => $scope === null
            ? []
            : [new \SoftwareCompiler\AnalyticsLaravel\Tests\Support\ProbeGrantSource($scope)]]);

        // SraAuthorizer is a singleton that captures its grant sources at
        // construction (SraServiceProvider reads config('sra.grant_sources')
        // once). A host configures them at boot; a test that reconfigures
        // mid-test must let the next resolution rebuild the authorizer,
        // otherwise the second configuration would silently not apply.
        $this->app->forgetInstance(\SoftwareCompiler\SraLaravel\Contracts\Authorizer::class);
    }

    /**
     * A grant source that grants every row — the SRA-path equivalent of the
     * no-op fill, used when an endpoint test wants real values through the
     * runtime path rather than the golden no-op path.
     */
    protected function grantAllRows(): void
    {
        $this->configureGrants(function (\Illuminate\Database\Eloquent\Builder $query): void {
            $query->whereRaw('1 = 1');
        });
    }

    /**
     * A grant source restricting Visit/Deal rows to the given customer ids —
     * discriminating: customer 4 owns no visit and its one deal is the row the
     * INNER JOIN drops.
     */
    protected function grantCustomers(array $customerIds): void
    {
        $this->configureGrants(function (\Illuminate\Database\Eloquent\Builder $query) use ($customerIds): void {
            $query->whereIn('customer_id', $customerIds);
        });
    }

    /**
     * Builds a runtime-only copy of the committed artifacts directory
     * (symlinks, plus optional mutations) for the negative gates that need a
     * doctored manifest or a missing SQL file. Nothing is copied into the
     * package; the temp dir is removed in tearDown.
     *
     * @param list<string> $skipSqlFiles
     */
    protected function makeTempArtifacts(array $skipSqlFiles = [], ?string $dropSlotsForQuery = null, ?string $dropManifestForQuery = null): string
    {
        $source = self::artifactsPath();
        $temp = sys_get_temp_dir().'/analytics-artifacts-'.getmypid().'-'.random_int(1000, 9999);
        mkdir($temp);
        $this->tempDirs[] = $temp;

        if ($dropManifestForQuery !== null) {
            // A manifest entry dropped while its SQL file stays: the shape
            // exists on disk but was never declared, which must be refused
            // rather than executed.
            $manifest = json_decode((string) file_get_contents($source.'/analytics.json'), true);
            $manifest['queries'] = array_values(array_filter(
                $manifest['queries'],
                static fn (array $query): bool => ($query['id'] ?? null) !== $dropManifestForQuery,
            ));
            file_put_contents($temp.'/analytics.json', json_encode($manifest, JSON_PRETTY_PRINT));
        } else {
            symlink($source.'/analytics.json', $temp.'/analytics.json');
        }

        foreach (['catalog.json', 'analytics.projection.json'] as $file) {
            symlink($source.'/'.$file, $temp.'/'.$file);
        }

        if ($dropSlotsForQuery !== null) {
            $slots = json_decode((string) file_get_contents($source.'/analytics.slots.json'), true);
            $slots['queries'] = array_values(array_filter(
                $slots['queries'],
                static fn (array $entry): bool => $entry['query_id'] !== $dropSlotsForQuery,
            ));
            file_put_contents($temp.'/analytics.slots.json', json_encode($slots, JSON_PRETTY_PRINT));
        } else {
            symlink($source.'/analytics.slots.json', $temp.'/analytics.slots.json');
        }

        mkdir($temp.'/sql');
        foreach (glob($source.'/sql/*') ?: [] as $sqlFile) {
            if (in_array(basename($sqlFile), $skipSqlFiles, true)) {
                continue;
            }
            symlink($sqlFile, $temp.'/sql/'.basename($sqlFile));
        }

        return $temp;
    }

    protected function tearDown(): void
    {
        foreach ($this->tempDirs as $dir) {
            foreach (glob($dir.'/sql/*') ?: [] as $file) {
                @unlink($file);
            }
            @rmdir($dir.'/sql');
            foreach (glob($dir.'/*') ?: [] as $file) {
                @unlink($file);
            }
            @rmdir($dir);
        }
        $this->tempDirs = [];

        parent::tearDown();
    }
}
