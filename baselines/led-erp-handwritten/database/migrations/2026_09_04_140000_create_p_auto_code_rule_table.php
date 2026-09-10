<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('p_auto_code_rule', function (Blueprint $table) {
            $table->id();
            $table->string('for_model')->comment('生成编号的模型类');
            $table->string('for_field')->default('_')->comment('生成编号的字段');
            $table->string('unique_expr', 200)->nullable()->comment('唯一表达式（按它分组自增）');
            $table->string('part_prefix', 100)->nullable()->comment('前缀表达式');
            $table->string('part_appenidx', 100)->nullable()->comment('后缀表达式');
            $table->unsignedInteger('start')->default(1)->comment('自增起点');
            $table->unsignedInteger('min_length')->default(4)->comment('自增最小位数');
            $table->string('descr')->nullable()->comment('备注');
            $table->boolean('is_valid')->default(true)->comment('是否有效');
            $table->timestamps();

            $table->index(['for_model', 'for_field']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('p_auto_code_rule');
    }
};
