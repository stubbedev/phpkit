<?php

namespace IteratedUnknowns;

function sink(mixed $value): void
{
    echo gettype($value);
}

function parameter(Missing $items): void
{
    foreach ($items as $item) {
        sink($item);
    }
}

function created(): void
{
    foreach (new Missing() as $item) {
        sink($item);
    }
}

/**
 * @param Missing|Other $either
 * @param Missing|\Countable $partly
 * @param Missing&\Traversable<int, int> $traversable
 * @param array<int, Missing> $list
 */
function parts($either, $partly, $traversable, array $list): void
{
    foreach ($either as $item) {
        sink($item);
    }
    foreach ($partly as $item) {
        sink($item);
    }
    foreach ($traversable as $item) {
        sink($item);
    }
    foreach ($list as $items) {
        foreach ($items as &$item) {
            sink($item);
        }
    }
}

/**
 * @template T of Missing
 * @param T $items
 */
function templated($items): void
{
    foreach ($items as $item) {
        sink($item);
    }
}

/**
 * @param Missing|array<int, int> $items
 * @param Missing|\ArrayObject<int, int>|array<int, int> $wider
 */
function besideArrays($items, $wider, ?Missing $nullable, object $any): void
{
    foreach ($items as $item) {
        sink($item);
    }
    foreach ($wider as $item) {
        sink($item);
    }
    foreach ($nullable as $item) {
        sink($item);
    }
    foreach ($any as $item) {
        sink($item);
    }
}

function called(Missing $object, ?Missing $nullable): void
{
    sink(clone $object);
    sink($object(1));
    sink(clone $nullable);
    sink($nullable(1));
}

function guarded(Missing $items): void
{
    if (class_exists(Missing::class)) {
        foreach ($items as $item) {
            sink($item);
        }
        sink(clone $items);
        sink($items(1));
    }
    if (interface_exists('IteratedUnknowns\Missing')) {
        foreach ($items as $item) {
            sink($item);
        }
    }
    if (!class_exists(Missing::class)) {
        return;
    }
    foreach ($items as $item) {
        sink($item);
    }
}

/**
 * @param \ArrayObject<int, int> $object
 * @param \Traversable<int, int> $traversable
 * @param iterable<int, int> $iterable
 * @param callable(int): int $callable
 */
function known(\ArrayObject $object, \Traversable $traversable, iterable $iterable, callable $callable): void
{
    foreach ($object as $item) {
        sink($item);
    }
    foreach ($traversable as $item) {
        sink($item);
    }
    foreach ($iterable as $item) {
        sink($item);
    }
    sink(clone $object);
    sink($callable(1));
}

trait Iterates
{
    public function each(): void
    {
        foreach ($this as $item) {
            sink($item);
        }
    }

    public function other(self $other): void
    {
        foreach ($other as $item) {
            sink($item);
        }
        sink(clone $other);
    }
}

/** @implements \IteratorAggregate<int, int> */
class Collection implements \IteratorAggregate
{
    use Iterates;

    public function getIterator(): \Iterator
    {
        return new \ArrayIterator([1]);
    }
}

/** @return \Generator<int, mixed, mixed, void> */
function delegated(Missing $items): \Generator
{
    yield from $items;
}

/** @param (Missing&\Traversable<int, int>)|array<int, int> $items */
function traversable($items): void
{
    foreach ($items as $item) {
        sink($item);
    }
}
