<?php

namespace App\Twig;

use App\Order;

class OrderRuntime
{
    public function latest(int $userId): Order
    {
        return new Order($userId);
    }
}
