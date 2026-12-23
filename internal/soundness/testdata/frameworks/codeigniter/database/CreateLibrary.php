<?php

namespace App\Database\Migrations;

use CodeIgniter\Database\Migration;

class CreateLibrary extends Migration
{
    public function up(): void
    {
        $this->forge->addField([
            'id' => ['type' => 'INTEGER', 'auto_increment' => true],
            'title' => ['type' => 'VARCHAR', 'constraint' => 100],
            'body' => ['type' => 'TEXT', 'null' => true],
            'published' => ['type' => 'BOOLEAN'],
            'rating' => ['type' => 'DECIMAL', 'constraint' => '4,2', 'null' => true],
            'score' => ['type' => 'DOUBLE'],
            'options' => ['type' => 'TEXT'],
            'flags' => ['type' => 'TEXT'],
            'labels' => ['type' => 'VARCHAR', 'constraint' => 100],
            'website' => ['type' => 'VARCHAR', 'constraint' => 100],
            'created_at' => ['type' => 'DATETIME', 'null' => true],
            'printed_at' => ['type' => 'DATETIME'],
        ]);
        $this->forge->addKey('id', true);
        $this->forge->createTable('articles');
    }

    public function down(): void
    {
        $this->forge->dropTable('articles');
    }
}
