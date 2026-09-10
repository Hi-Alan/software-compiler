<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_sales_order_line', function (Blueprint $table) {
            $table->id();
            $table->unsignedBigInteger('sales_order_id');
            $table->unsignedBigInteger('product_id');
            $table->unsignedBigInteger('qty');
            $table->unsignedBigInteger('unit_price_cents');
            $table->unsignedBigInteger('line_total_cents')->nullable();
            $table->unsignedBigInteger('seq')->nullable();
            $table->timestamps();

            $table->foreign('sales_order_id')->references('id')->on('m_sales_order')->cascadeOnDelete();
            $table->foreign('product_id')->references('id')->on('m_product');
            $table->index(['sales_order_id']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_sales_order_line');
    }
};
