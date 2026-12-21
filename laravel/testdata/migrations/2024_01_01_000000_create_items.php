<?php

use App\Models\Item;
use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('items', function (Blueprint $table) {
            $table->id();
            $table->integer('count');
            $table->integer('maybe_count')->nullable();
            $table->integer('not_null_count')->nullable(false);
            $table->unsignedInteger('positive');
            $table->integer('unsigned_count')->unsigned();
            $table->timestamp('published_at')->nullable();
            $table->string('name')->default('x');
            $table->json('meta')->nullable();
            $table->boolean('active');
            $table->decimal('price');
            $table->geometry('shape');
            $table->tinyText('note');
            $table->enum('kind', ['a', 'b']);
            $table->set('flags', ['x'])->nullable();
            $table->enum('open_kind', $kinds);
            $table->timestamps();
            $table->softDeletes();
            $table->rememberToken();
            $table->uuid();
            $table->morphs('target');
            $table->nullableMorphs('maybe');
            $table->numericMorphs('owner');
            $table->uuidMorphs('ref');
            $table->addColumn('integer', 'added');
            $table->index('name');
        });
    }

    public function down(): void
    {
        Schema::create('down_only', function (Blueprint $table) {
            $table->id();
        });
    }
};
