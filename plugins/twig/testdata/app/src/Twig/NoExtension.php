<?php

namespace App\Twig;

use App\Order;

class NoExtension
{
    public function getGlobals(): array
    {
        return ['never_given' => new Order()];
    }
}
