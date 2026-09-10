<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('m_quotation', function (Blueprint $table) {
            $table->id();
            $table->string('quote_no')->nullable();
            $table->unsignedBigInteger('partner_id');
            $table->unsignedBigInteger('owner');
            $table->string('state')->default('draft');
            $table->timestamps();

            $table->index(['quote_no']);
            $table->index(['owner']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('m_quotation');
    }
};
