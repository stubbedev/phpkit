<?php

declare(strict_types=1);

namespace IteratorKeys;

/**
 * @template K of array-key
 * @template V
 * @param \Iterator<K, V> $values
 */
function iterated(\Iterator $values): void
{
    echo get_class($values);
}

/** @param iterable<array-key, int> $values */
function walked(iterable $values): void
{
    echo gettype($values);
}

/** @param \Traversable<array-key, int> $values */
function traversed(\Traversable $values): void
{
    echo get_class($values);
}

/**
 * @template K
 * @param \Iterator<K, int> $any
 * @param \Iterator<float, int> $floats
 * @param \Iterator<object, int> $objects
 */
function given(\Iterator $any, \Iterator $floats, \Iterator $objects): void
{
    iterated($any);
    walked($any);
    traversed($any);
    iterated($floats);
    walked($floats);
    traversed($floats);
    iterated($objects);
    walked($objects);
}
