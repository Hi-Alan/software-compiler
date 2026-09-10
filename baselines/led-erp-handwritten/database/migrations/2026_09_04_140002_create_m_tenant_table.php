<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_tenant', function (Blueprint $table) {
            $table->id();
            $table->string('name')->comment('租户名称');
            $table->string('code', 40)->nullable()->comment('编码');
            $table->string('descr')->nullable()->comment('备注');
            $table->boolean('is_valid')->default(true)->comment('是否有效');
            $table->timestamps();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_tenant');
    }
};
