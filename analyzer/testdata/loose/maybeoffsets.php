<?php

namespace App\Loose\MaybeOffsets;

class Open
{
}

enum Suit
{
    case Hearts;
}

/**
 * @template T of object
 * @param T $bounded
 * @param iterable<int>&Open $both
 */
function probe($bounded, $both, Suit $suit, iterable $items): void
{
    var_dump(isset($bounded[1]), isset($both[1]), isset($items[1]));
    var_dump(isset($suit[1]));
    var_dump($bounded[1], $both[1], $items[1]);
}
