<?php

use App\Models\Item;
use App\Models\Unresolved;
use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('links', function (Blueprint $table) {
            $table->foreignIdFor(Item::class);
            $table->foreignIdFor(Item::class, 'other_item')->nullable();
            $table->foreignIdFor('App\Models\Missing');
            $table->foreignIdFor(\App\Models\Missing::class, 'unsigned_missing')->unsigned();
            $table->foreignUuidFor(Item::class, 'uuid_item');
            $table->string('renamed_from');
            $table->string('dropped');
            $table->string('dropped_a');
            $table->string('dropped_b');
            $table->string('changed');
            if ($this->wide) {
                $table->string('conditional');
            }
            foreach ($columns as $column) {
                $table->string('looped');
            }
            $other->string('not_the_blueprint');
        });
        Schema::table('links', function (Blueprint $table) {
            $table->renameColumn('renamed_from', 'renamed_to');
            $table->dropColumn('dropped');
            $table->dropColumn(['dropped_a', 'dropped_b']);
            $table->string('changed')->nullable()->change();
            $table->after('changed', function (Blueprint $table) {
                $table->string('after_column')->nullable();
            });
        });
        Schema::connection('other')->create('arrowed', fn (Blueprint $table) => $table->boolean('flag'));
        Schema::create('renamed_tables', function (Blueprint $table) {
            $table->id();
            $table->rename('final_tables');
            $table->string('after_rename');
        });
        Schema::create('dropped_table', function ($table) {
            $table->id();
        });
        Schema::dropIfExists('dropped_table');
        Schema::create('moved', function (Blueprint $table) {
            $table->id();
        });
        Schema::rename('moved', 'moved_to');
        Schema::create('unknown_model', function (Blueprint $table) {
            $table->id();
            $table->foreignIdFor(Unresolved::class);
        });
        Schema::create('constant_column', function (Blueprint $table) {
            $table->id();
            $table->string(Item::NAME_COLUMN);
        });
        Schema::create('untyped_closure', function (NotABlueprint $table) {
            $table->id();
        });
        Schema::create(callback: function (Blueprint $table) {
            $table->id();
            $table->addColumn(name: 'named_added', type: 'integer');
        }, table: 'named_items');
        Schema::create('named_moved', function (Blueprint $table) {
            $table->id();
            $table->rename(to: 'named_renamed');
        });
        Schema::create('named_dropped', fn (Blueprint $table) => $table->id());
        Schema::drop(table: 'named_dropped');
        Schema::create('named_from', fn (Blueprint $table) => $table->id());
        Schema::rename(to: 'named_to', from: 'named_from');
        \DB::statement('create table raw (id int)');
    }
};
