<?php

namespace App;

use Acme\Clock\Clock;

final class Invoice extends Entity
{
    public function due(Clock $clock): string
    {
        $now = $clock->now();
        return $now;
    }
}
