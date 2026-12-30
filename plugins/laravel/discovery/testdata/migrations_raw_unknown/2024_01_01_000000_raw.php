<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('kept', fn (Blueprint $table) => $table->id());
        DB::statement("ALTER TABLE {$this->table} MODIFY id INT");
    }
};
