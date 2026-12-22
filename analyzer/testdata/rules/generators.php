<?php

namespace Generators;

function wrongReturn(): int
{
    yield 1;
}

function arrayReturn(): array
{
    yield 1;
}

function voidReturn(): void
{
    yield 1;
}

function mixedReturn(): mixed
{
    yield 1;
}

function objectReturn(): object
{
    yield 1;
}

function iterableReturn(): iterable
{
    yield 1;
}

function iteratorReturn(): \Iterator
{
    yield 1;
}

function nullableReturn(): ?\Generator
{
    yield 1;
}

function unionReturn(): \Generator|int
{
    yield 1;
}

function arrayIterator(): \ArrayIterator
{
    yield 1;
}

/** @return \Generator<int, string, int, void> */
function from(int $i, ?array $maybe, mixed $m, \Traversable $t): \Generator
{
    yield from $i;
    yield from $maybe;
    yield from $m;
    yield from $t;
    yield from [1, 2];
    yield from ['a' => 'b'];
    $x = yield 'a';
    $y = yield from inner();
    yield from inner();
}

/** @return \Generator<int, string, void, void> */
function inner(): \Generator
{
    $a = yield 'x';
    yield 'y';
}

/** @return \Generator<int, string, string, int> */
function sends(): \Generator
{
    $x = yield from from(1, null, 1, new \ArrayIterator([]));

    return 1;
}

$closure = function (): int {
    yield 1;
};
$arrow = fn(): array => yield 1;
yield 5;
yield from [1];
