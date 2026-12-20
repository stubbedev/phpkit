<?php

namespace Clean\RecursiveAliases;

/**
 * @phpstan-type Tree array<string, Tree|int>
 */
final class Trees
{
    /** @param Tree $tree */
    public function sum(array $tree): int
    {
        $sum = 0;
        foreach ($tree as $value) {
            $sum += is_int($value) ? $value : $this->sum($value);
        }
        return $sum;
    }
}
