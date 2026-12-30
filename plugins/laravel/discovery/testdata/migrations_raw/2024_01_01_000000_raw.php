<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('kept', fn (Blueprint $table) => $table->id());
        Schema::create('altered', fn (Blueprint $table) => $table->id());
        Schema::create('quoted', fn (Blueprint $table) => $table->id());
        Schema::create('qualified', fn (Blueprint $table) => $table->id());
        Schema::create('dropped', fn (Blueprint $table) => $table->id());
        Schema::create('also_dropped', fn (Blueprint $table) => $table->id());
        Schema::create('commented', fn (Blueprint $table) => $table->id());
        Schema::create('second', fn (Blueprint $table) => $table->id());
        Schema::create('conditional', fn (Blueprint $table) => $table->id());
        Schema::create('split_off', fn (Blueprint $table) => $table->id());
        Schema::create('column_renamed', fn (Blueprint $table) => $table->id());
        DB::statement('ALTER TABLE altered MODIFY id VARCHAR(20) NULL');
        DB::connection('other')->statement("alter table `quoted` add column x int");
        DB::statement('ALTER TABLE IF EXISTS ONLY public."qualified" ALTER COLUMN id TYPE text');
        DB::statement(query: 'DROP TABLE IF EXISTS dropped, also_dropped CASCADE');
        DB::unprepared("
            -- widen the key
            /* twice */ ALTER TABLE commented MODIFY id INT;
            ALTER TABLE second MODIFY id INT;
        ");
        if (! DB::statement('ALTER TABLE conditional MODIFY id INT')) {
            return;
        }
        DB::statement('ALTER TABLE column_renamed RENAME COLUMN id TO key');
        DB::statement('CREATE TEMPORARY TABLE created(id int)');
        DB::statement('CREATE INDEX kept_id ON kept (id)');
        DB::statement("UPDATE {$this->table} SET id = 1");
        DB::statement('INSERT INTO ' . $this->table . ' VALUES (1)');
        DB::affectingStatement('DELETE FROM kept');
        DB::unprepared("INSERT INTO notes VALUES ('; DROP TABLE kept; ')");
        DB::unprepared('CREATE FUNCTION wipe() RETURNS trigger AS $$ BEGIN DROP TABLE kept; RETURN NEW; END; $$ LANGUAGE plpgsql');
        DB::statement('ALTER TABLE altered RENAME INDEX old_name TO new_name');
        DB::statement('CREATE NONSENSE THAT NO DATABASE READS');
        DB::unprepared("GIBBERISH 'a;b'; ALTER TABLE split_off MODIFY id INT; -- done; DROP TABLE kept");
    }
};
