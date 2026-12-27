<?php

namespace UsedContract;

trait Empties
{
    public function isEmpty(): bool
    {
        return random_int(0, 1) === 1;
    }

    protected function shared(): int
    {
        return random_int(0, 1);
    }
}
