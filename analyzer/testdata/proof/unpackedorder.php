<?php

namespace Proof\UnpackedOrder;

function taking(int ...$given): int
{
    return count($given);
}

/** @param array<int> $given */
function anyKeys(array $given): int
{
    return taking(...$given);
}

/** @param array<int, int> $given */
function positions(array $given): int
{
    return taking(...$given);
}

/** @param array<string, int> $given */
function names(array $given): int
{
    return taking(...$given);
}

/** @param array{a: int, 0: int} $given */
function eitherOrder(array $given): int
{
    return taking(...$given);
}

/** @param array{a: int, ...<string, int>} $given */
function moreNames(array $given): int
{
    return taking(...$given);
}

/** @param array{a: int, ...<int, int>} $given */
function morePositions(array $given): int
{
    return taking(...$given);
}

function written(): int
{
    return taking(...[1, 'b' => 2]) + taking(...['b' => 2], ...[1]);
}

function wronglyWritten(): int
{
    return taking(...['b' => 2, 0 => 1]);
}

/** @param \Traversable<int|string, int> $given */
function traversed(\Traversable $given): int
{
    return taking(...$given);
}

function handedOn(int ...$given): int
{
    if ($given === []) {
        return 0;
    }
    $inner = static fn (): int => taking(...$given);
    $own = static fn (int ...$passed): int => taking(...$passed);
    $captured = static function () use ($given): int {
        return taking(...$given);
    };

    return taking(...$given) + $inner() + $own(1) + $captured();
}

function changed(int ...$given): int
{
    $given[] = 1;

    return taking(...$given);
}
