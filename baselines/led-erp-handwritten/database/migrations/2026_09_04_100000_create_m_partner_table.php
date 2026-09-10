<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_partner', function (Blueprint $table) {
            $table->id();
            $table->string('name', 100)->default('')->comment('单位名');
            $table->string('code', 40)->default('')->comment('编码');
            $table->string('level', 20)->default('regular')->comment('等级;regular/silver/gold');
            $table->string('phone', 40)->default('')->comment('电话');
            $table->string('region', 60)->default('')->comment('区域');
            $table->timestamps();
            $table->comment('经销商/合作伙伴主档');
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_partner');
    }
};
