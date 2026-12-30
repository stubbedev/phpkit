<?php

use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('first', function ($table) {
            $table->bigIncrements('pk');
            $table->string('label');
        });
        Schema::create('items', function ($table) {
            $table->string('replaced_by_later_create');
        });
    }
};
