<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_quotation_line', function (Blueprint $table) {
            $table->id();
            $table->unsignedBigInteger('quotation_id');
            $table->unsignedBigInteger('product_id');
            $table->unsignedBigInteger('qty');
            $table->unsignedBigInteger('unit_price_cents');
            $table->unsignedBigInteger('line_total_cents')->nullable();
            $table->unsignedBigInteger('seq')->nullable();
            $table->timestamps();

            $table->foreign('quotation_id')->references('id')->on('m_quotation')->cascadeOnDelete();
            $table->foreign('product_id')->references('id')->on('m_product');
            $table->index(['quotation_id']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_quotation_line');
    }
};
