<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('p_auto_code_expr', function (Blueprint $table) {
            $table->id();
            $table->unsignedBigInteger('rule_id');
            $table->string('unique_expr', 200)->nullable()->comment('唯一表达式（运行时实例）');
            $table->unsignedInteger('part_autoinc')->default(1)->comment('自增计数');
            $table->timestamps();

            $table->index(['rule_id', 'unique_expr']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('p_auto_code_expr');
    }
};
