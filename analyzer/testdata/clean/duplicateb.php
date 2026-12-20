<?php

namespace Clean\Duplicates;

class Twice
{
    public function second(): int
    {
        return 2;
    }
}

/** @param class-string<Twice> $class */
function second(string $class, Twice $twice): int
{
    return strlen($class) + $twice->second();
}
