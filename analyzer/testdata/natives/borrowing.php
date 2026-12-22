<?php

namespace Natives\Lent;

class Child extends Named
{
    use Filled;

    public function __construct()
    {
        $this->fill('a');
    }
}
