<?php

namespace App;

final class CreateOrders
{
    public function change(): void
    {
        $limit = 10;
        $this->table('orders')->addColumn('title', 'string', ['limit' => $limit]);
    }
}
