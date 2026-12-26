<?php

namespace Shop;

trait Counts
{
    private $count = 0;

    private $rate;

    final public function counted()
    {
        $this->count++;
        $this->rate = rate();

        return $this->count;
    }
}
