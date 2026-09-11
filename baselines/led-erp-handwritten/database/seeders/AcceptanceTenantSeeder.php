<?php

namespace Database\Seeders;

use App\Models\Tenant;
use Illuminate\Database\Seeder;

/**
 * Seeds two tenants for shared acceptance TN-* scenarios (Track A).
 */
class AcceptanceTenantSeeder extends Seeder
{
    private static ?int $tenantAId = null;

    private static ?int $tenantBId = null;

    public static function tenantAId(): int
    {
        return self::$tenantAId ?? 0;
    }

    public static function tenantBId(): int
    {
        return self::$tenantBId ?? 0;
    }

    public function run(): void
    {
        $a = Tenant::query()->firstOrCreate(
            ['code' => 'TN-A'],
            ['name' => 'Acceptance Tenant A', 'descr' => '', 'is_valid' => true],
        );
        $b = Tenant::query()->firstOrCreate(
            ['code' => 'TN-B'],
            ['name' => 'Acceptance Tenant B', 'descr' => '', 'is_valid' => true],
        );
        self::$tenantAId = (int) $a->id;
        self::$tenantBId = (int) $b->id;
    }
}
