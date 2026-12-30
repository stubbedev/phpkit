<?php

namespace App;

final class Shipping
{
    use Rounds;

    public const GROUP = 'shipping';

    public function cost(int $weight): int
    {
        return $weight * 2;
    }
}
