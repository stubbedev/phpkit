<?php

namespace App;

use CodeIgniter\Test\FeatureTestTrait;

final class OrdersTest
{
    use FeatureTestTrait;

    public function testShow(): void
    {
        $this->get('orders/7');
    }
}
