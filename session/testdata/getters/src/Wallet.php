<?php

namespace Shop;

final class Wallet extends Purse
{
    protected int $amount;

    public function __construct()
    {
        $this->fill();
    }

    public function amount(): int
    {
        return $this->amount;
    }
}
