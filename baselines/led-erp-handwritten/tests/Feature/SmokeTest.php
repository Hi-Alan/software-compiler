<?php

namespace Tests\Feature;

use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Silber\Bouncer\Database\Role;
use Tests\TestCase;

/**
 * M1-3 skeleton smoke tests: the Track A baseline boots, the response
 * contract helpers work, and the Bouncer role layer (sales/manager) is
 * wired so M1-4 entity policies can be granted on top.
 */
class SmokeTest extends TestCase
{
    use RefreshDatabase;

    public function test_health_route_responds(): void
    {
        $this->getJson('/health')
            ->assertOk()
            ->assertJson(['status' => 'ok']);
    }

    public function test_spa_host_route_renders_app_shell(): void
    {
        $this->get('/panel')
            ->assertOk()
            ->assertSee('id="app"', false);
    }

    public function test_roles_and_abilities_seeder_creates_m1_roles(): void
    {
        $this->seed(\Database\Seeders\RolesAndAbilitiesSeeder::class);

        $this->assertTrue(Role::where('name', 'sales')->exists());
        $this->assertTrue(Role::where('name', 'manager')->exists());
    }

    public function test_user_can_be_assigned_sales_role_via_bouncer(): void
    {
        $this->seed(\Database\Seeders\RolesAndAbilitiesSeeder::class);

        $user = User::factory()->create();
        $user->assign('sales');

        $this->assertTrue($user->isA('sales'));
        $this->assertFalse($user->isA('manager'));
    }
}
