<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_product', function (Blueprint $table) {
            $table->id();
            $table->string('sku');
            $table->string('name');
            $table->unsignedBigInteger('unit_price_cents');
            $table->unsignedBigInteger('product_category_id')->nullable();
            $table->string('status')->default('active');
            $table->timestamps();

            $table->index(['sku']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_product');
    }
};
