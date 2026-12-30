<?php

namespace spec\Shop;

use PhpSpec\ObjectBehavior;
use Shop\Order;

abstract class Base extends ObjectBehavior
{
    public function it_is_inherited(): void
    {
        $this->shouldHaveType(Order::class);
    }
}
