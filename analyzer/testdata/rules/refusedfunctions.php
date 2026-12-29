<?php

namespace Rules\RefusedFunctions;

use Attribute;
use Countable;
use Generator;
use Iterator;
use IteratorAggregate;
use Override;
use Traversable;

/** @param array<int, mixed> $items */
function readsAppended(array $items): mixed
{
    return $items[];
}

/**
 * @param array<int, mixed> $items
 * @return mixed
 */
function &createsItem(array &$items)
{
    return $items[];
}

/**
 * @param array<int, list<int>> $items
 * @return int
 */
function &createsNested(array &$items)
{
    return $items[][0];
}

/**
 * @param array<int, mixed> $items
 * @return Generator<int, mixed, mixed, void>
 */
function &yieldsCreated(array &$items): Generator
{
    yield $items[];
}

/**
 * @param array<int, mixed> $items
 * @return Generator<int, mixed, mixed, void>
 */
function yieldsAppended(array $items): Generator
{
    yield $items[];
}

/** @var array<int, int> $held */
$held = [];
$creates = fn &() => $held[];
$reads = fn () => $held[];

#[Attribute]
function marked(): void
{
}

#[Override]
function overriding(): void
{
}

$overriding = #[Override] fn (): int => 1;

function yieldsVoid(): void
{
    yield 1;
}

function yieldsInt(): int
{
    yield 1;
}

/** @return IteratorAggregate<int, int> */
function yieldsAggregate(): IteratorAggregate
{
    yield 1;
}

/** @return \ArrayIterator<int, int> */
function yieldsArrayIterator(): \ArrayIterator
{
    yield 1;
}

/** @return ?Generator<int, int, mixed, void> */
function yieldsNullable(): ?Generator
{
    yield 1;
}

/** @return int|Generator<int, int, mixed, void> */
function yieldsUnion(): int|Generator
{
    yield 1;
}

function yieldsObject(): object
{
    yield 1;
}

/** @return Iterator<int, int> */
function yieldsIterator(): Iterator
{
    yield 1;
}

/** @return Traversable<int, int> */
function yieldsTraversable(): Traversable
{
    yield 1;
}

/** @return iterable<int, int>|Countable */
function yieldsIterable(): iterable|Countable
{
    yield 1;
}
