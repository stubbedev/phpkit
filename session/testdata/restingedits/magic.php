<?php

namespace Resting;

class Lazy extends Held
{
    public function __get(string $name): int
    {
        return 1;
    }
}
