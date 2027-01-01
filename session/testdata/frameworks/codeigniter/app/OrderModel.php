<?php

namespace App;

use CodeIgniter\Model;

final class OrderModel extends Model
{
    protected $returnType = 'array';

    public function shown(): string
    {
        return 'orders';
    }
}
