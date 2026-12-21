<?php

declare(strict_types=1);

namespace Sealed;

/** @phpstan-sealed Whole|Fraction */
abstract class Amount
{
}

final class Whole extends Amount
{
}

final class Fraction extends Amount
{
    public function plus(Amount $other): Amount
    {
        return $other;
    }
}

function plus(Amount $left, Amount $right): Amount
{
    if ($left instanceof Whole) {
        return $left;
    }

    return $left->plus($right);
}
