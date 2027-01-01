<?php

namespace App;

final class CreateOrders
{
    public function up(): void
    {
        $limit = 10;
        $this->forge->addField(['title' => ['type' => 'VARCHAR', 'constraint' => $limit]]);
        $this->forge->createTable('orders');
    }
}
