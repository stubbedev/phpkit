<?php

use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('earlier', fn (Blueprint $table) => $table->string('a'));
        Schema::table($this->table, fn (Blueprint $table) => $table->integer('a')->change());
        Schema::create('later', fn (Blueprint $table) => $table->string('a'));
    }
};
