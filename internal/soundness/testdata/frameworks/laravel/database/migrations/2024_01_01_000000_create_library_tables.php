<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('authors', function (Blueprint $table): void {
            $table->id();
            $table->string('name');
            $table->string('email')->nullable();
            $table->boolean('active')->default(true);
            $table->timestamps();
        });
        Schema::create('books', function (Blueprint $table): void {
            $table->id();
            $table->foreignId('author_id')->nullable();
            $table->string('title');
            $table->integer('pages');
            $table->float('rating')->nullable();
            $table->decimal('price', 8, 2);
            $table->json('tags')->nullable();
            $table->string('genre');
            $table->date('published_on')->nullable();
            $table->timestamps();
            $table->softDeletes();
        });
    }
};
