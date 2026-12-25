<?php

function negativeStart(): int
{
    return array_fill(-3, 3, 'a');
}

function negativeCount(): string
{
    return array_fill(0, -1, 'a');
}

function unequal(): string
{
    return array_combine(['a'], [1, 2]);
}

/** @param array{0: int, 1?: int} $values */
function maybeUnequal(array $values): string
{
    return array_combine(['a', 'b'], $values);
}

/** @param array{0: int, 1?: int} $values */
function longerWithTheSecond(array $values): string
{
    return array_combine(['a'], $values);
}

/** @param non-empty-list<int> $values */
function unknownLength(array $values): string
{
    return array_combine(['a', 'b'], $values);
}

function equal(): string
{
    return array_combine(['a', 'b'], [1, 2]);
}

function emptyChunks(): string
{
    return array_chunk([1], 0);
}

function negativeTimes(): int
{
    return str_repeat('a', -1);
}

function looselyFound(): string
{
    return array_search('a', [0]);
}

function leadingNumber(): string
{
    return array_sum(['5x']);
}
