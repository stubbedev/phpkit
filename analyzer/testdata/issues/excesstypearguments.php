<?php

namespace App\ExcessTypeArguments;

final class Plain
{
}

/**
 * @implements \IteratorAggregate<int, string>
 */
final class Bag implements \IteratorAggregate
{
    /** @return \Iterator<int, string> */
    public function getIterator(): \Iterator
    {
        return new \ArrayIterator([]);
    }
}

/**
 * @template T
 */
class Box
{
}

/**
 * @template K
 * @template V = int
 */
final class Pair
{
}

/**
 * @param Plain<int> $plain
 * @param Bag<int> $bag
 * @param Bag<int, string, bool> $crowded
 * @param Box<int, string> $box
 * @param Pair<int, string, bool> $pair
 * @param list<Plain<int>> $nested
 * @param \Exception<int> $builtin
 */
function take(Plain $plain, Bag $bag, Bag $crowded, Box $box, Pair $pair, array $nested, \Exception $builtin): void
{
}

/**
 * @extends Box<int, string>
 */
final class Child extends Box
{
}

final class Holder
{
    /** @var Box<int, int>|null */
    public ?Box $box = null;
}
