<?php

namespace Vendor\Shop\Plugin;

use Vendor\Shop\Model\Orders;

class Audit
{
    public function beforeSave(Orders $orders, int $id): array
    {
        return [$id];
    }

    public function afterSave(Orders $orders, int $result): int
    {
        return $result;
    }

    public function never(): void
    {
    }
}
