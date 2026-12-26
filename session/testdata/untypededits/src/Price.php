<?php

namespace Shop;

final class Price
{
    private $amount;

    public function __construct(int $amount)
    {
        $this->amount = $amount . ' kr';
    }

    public function amount()
    {
        return $this->amount;
    }

    public function up($left)
    {
        return 'up';
    }
}
