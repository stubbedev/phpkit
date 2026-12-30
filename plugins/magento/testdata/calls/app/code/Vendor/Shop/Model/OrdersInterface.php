<?php

namespace Vendor\Shop\Model;

interface OrdersInterface
{
    public function save(int $id): int;
}
