<?php

namespace App\Model\Table;

use Cake\ORM\Table;

final class OrdersTable extends Table
{
    public function initialize(): void
    {
        $this->addBehavior('Timestamp');
        $this->hasMany('Lines');
    }

    public function shown(): string
    {
        return 'orders';
    }
}
