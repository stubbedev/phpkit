<?php

namespace Strict\Iterables;

/** @param iterable<int, string> $rows */
function rows(iterable $rows): void
{
}

/**
 * @param \Traversable<mixed, mixed> $mixed
 * @param \Traversable<int, mixed> $values
 * @param \Traversable<int, int> $numbers
 * @param iterable<mixed, mixed> $iterable
 * @param \IteratorAggregate<mixed, mixed> $aggregate
 */
function sends(\Traversable $mixed, \Traversable $values, \Traversable $numbers, iterable $iterable, \IteratorAggregate $aggregate): void
{
    rows($mixed);
    rows($values);
    rows($aggregate);
    rows($aggregate->getIterator());
    rows($numbers);
    rows($iterable);
}
