<?php

declare(strict_types=1);

namespace FinishedPositions;

/** @return \Generator<int, int, int, void> */
function counted(): \Generator
{
    yield 1;
}

function currentPast(): bool
{
    $given = counted();
    $given->next();

    return $given->current() === null;
}

function keyPast(): bool
{
    $given = counted();
    $given->next();
    $key = $given->key();

    return is_int($key);
}

function sentPast(): bool
{
    $given = counted();
    $value = $given->send(2);

    return $value !== null;
}

function thrownPast(): bool
{
    $given = caught();
    $value = $given->throw(new \LogicException());

    return $value === null;
}

/** @return \Generator<int, int, int, void> */
function caught(): \Generator
{
    try {
        yield 1;
    } catch (\LogicException) {
        return;
    }
}

function iteratorPast(): bool
{
    $given = new \ArrayIterator([1]);
    $given->next();

    return $given->current() === null;
}

final class Own
{
    public function current(): int
    {
        return 1;
    }
}

function own(): bool
{
    return (new Own())->current() === null;
}
