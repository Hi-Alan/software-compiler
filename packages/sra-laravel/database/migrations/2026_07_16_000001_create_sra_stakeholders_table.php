<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('sra_stakeholders', function (Blueprint $table) {
            $table->id();
            $table->string('entity_type');
            $table->string('entity_id');
            $table->string('role_code');
            $table->string('subject_type'); // user | org
            $table->string('subject_id');
            $table->timestamps();

            $table->unique(
                ['entity_type', 'entity_id', 'role_code', 'subject_type', 'subject_id'],
                'sra_stakeholders_unique_edge'
            );
            $table->index(
                ['subject_type', 'subject_id', 'role_code'],
                'sra_stakeholders_subject_idx'
            );
            $table->index(
                ['entity_type', 'entity_id', 'role_code'],
                'sra_stakeholders_entity_role_idx'
            );
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('sra_stakeholders');
    }
};
