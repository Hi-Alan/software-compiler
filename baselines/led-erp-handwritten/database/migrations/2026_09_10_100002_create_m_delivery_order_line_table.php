<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_delivery_order_line', function (Blueprint $table) {
            $table->id();
            $table->unsignedBigInteger('delivery_order_id');
            $table->unsignedBigInteger('product_id');
            $table->unsignedInteger('shipped_qty');
            $table->unsignedInteger('seq')->nullable();
            $table->timestamps();

            $table->foreign('delivery_order_id')
                ->references('id')->on('m_delivery_order')
                ->cascadeOnDelete();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_delivery_order_line');
    }
};
