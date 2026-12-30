<?php

namespace App\Models;

use CodeIgniter\Model;

final class OrderModel extends Model
{
    protected $beforeInsert = ['number'];

    protected function number(array $data): array
    {
        return $data;
    }

    public static function onPaid(int $id): void
    {
    }
}
