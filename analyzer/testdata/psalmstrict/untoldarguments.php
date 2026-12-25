<?php

namespace UntoldArguments;

/**
 * @template K of array-key
 * @template V
 * @implements \IteratorAggregate<K, V>
 */
class Bag implements \IteratorAggregate
{
    /** @param array<K, V> $items */
    public function __construct(private array $items)
    {
    }

    public function getIterator(): \ArrayIterator
    {
        return new \ArrayIterator($this->items);
    }
}

/** @template T */
class Listing implements \IteratorAggregate
{
    /** @param array<T> $items */
    public function __construct(private array $items)
    {
    }

    public function getIterator(): \ArrayIterator
    {
        return new \ArrayIterator($this->items);
    }
}

/** @param Bag<array-key, string> $bag */
function texts(Bag $bag): void
{
    foreach ($bag as $text) {
        echo $text;
    }
}

/** @param Bag<array-key, mixed> $bag */
function anything(Bag $bag): void
{
    echo $bag::class;
}

/** @param iterable<string> $texts */
function each(iterable $texts): void
{
    foreach ($texts as $text) {
        echo $text;
    }
}

/** @param \Traversable<string, \DateTime> $dates */
function dates(\Traversable $dates): void
{
    foreach ($dates as $date) {
        echo $date->format('c');
    }
}

/**
 * @param Listing<string> $listing
 * @param Bag<int, string> $known
 * @param \Iterator<int, string> $strings
 */
function passes(Bag $bag, Listing $listing, Bag $known, \Iterator $iterator, \Iterator $strings): void
{
    texts($bag);
    texts($known);
    anything($bag);
    each($bag);
    each($known);
    each($listing);
    each($iterator);
    each($strings);
    dates($bag);
    dates($iterator);
    dates($listing);
}
