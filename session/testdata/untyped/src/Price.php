<?php

namespace Shop;

final class Price
{
    private $amount;

    public function __construct(int $amount)
    {
        $this->amount = $amount;
    }

    public function amount()
    {
        return $this->amount;
    }

    public function up($left)
    {
        return $left > 0 ? (new Basket())->down($left - 1) : false;
    }
}
