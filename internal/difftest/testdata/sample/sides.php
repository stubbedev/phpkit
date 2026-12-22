<?php

namespace Sample;

final class Sides
{
    /**
     * @return list<bool>
     */
    public static function both(Pair $left, Pair $right): array
    {
        return [$left && mt_rand(), $right && mt_rand()];
    }
}
