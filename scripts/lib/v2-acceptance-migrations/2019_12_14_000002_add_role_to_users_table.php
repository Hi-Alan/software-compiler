<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

// acceptance harness 迁移（T12a）：users.role 列。CompilerDialect 的
// specAuthMaterialize 用 role 列驱动 v2 产物生成的 role×action 策略，
// 而产物骨架的 users 表没有该列。做成迁移文件以在 RefreshDatabase 下存活。
return new class extends Migration
{
    public function up(): void
    {
        if (Schema::hasColumn('users', 'role')) {
            return;
        }

        Schema::table('users', function (Blueprint $table) {
            $table->string('role')->nullable();
        });
    }

    public function down(): void
    {
        if (Schema::hasColumn('users', 'role')) {
            Schema::table('users', function (Blueprint $table) {
                $table->dropColumn('role');
            });
        }
    }
};
