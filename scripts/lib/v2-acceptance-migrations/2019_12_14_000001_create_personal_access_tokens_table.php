<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

// acceptance harness 迁移（T12a）：v2 产物上执行原 PHP acceptance 的前提。
// 注入到产物 database/migrations/，RefreshDatabase 会完整重放迁移，因此
// 鉴权基建（Sanctum 令牌表）必须是迁移文件而不是运行期 tinker 临时建表。
// 有 hasTable 守卫：无论 Sanctum 包是否自动注册迁移都不会重复建表。
return new class extends Migration
{
    public function up(): void
    {
        if (Schema::hasTable('personal_access_tokens')) {
            return;
        }

        Schema::create('personal_access_tokens', function (Blueprint $table) {
            $table->id();
            $table->morphs('tokenable');
            $table->string('name');
            $table->string('token', 64)->unique();
            $table->text('abilities')->nullable();
            $table->timestamp('last_used_at')->nullable();
            $table->timestamp('expires_at')->nullable();
            $table->timestamps();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('personal_access_tokens');
    }
};
