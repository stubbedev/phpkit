<?php

namespace Resting;

trait Asks
{
    public function __get(string $name): int
    {
        return 1;
    }
}
