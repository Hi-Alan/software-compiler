<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_product_category', function (Blueprint $table) {
            $table->id();
            $table->string('name');
            $table->integer('sort_order')->default(0);
            $table->boolean('is_sentinel')->default(false);
            $table->timestamps();

            $table->index(['sort_order']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_product_category');
    }
};
