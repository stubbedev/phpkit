<?php

namespace RecursiveNull;

/** @phpstan-type Chain null|array{0: int, 1: Chain} */
final class Links
{
    /** @param Chain $chain */
    public function ends(mixed $value, $chain, bool $given): bool
    {
        if ($value === null || $value instanceof Links) {
            return true;
        }
        $held = $given ? $value : $chain;
        return $held === null;
    }
}
