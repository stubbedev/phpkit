<?php

declare(strict_types=1);

namespace Proof\ThrownInCaptures;

use RuntimeException;

function needsInt(int $number): int
{
    return $number;
}

/** @throws RuntimeException */
function throwing(bool $throws): void
{
    if ($throws) {
        throw new RuntimeException('no');
    }
}

/** @param callable(): void $callable */
function catches(callable $callable): void
{
    try {
        $callable();
    } catch (RuntimeException) {
    }
}

function returns(): int
{
    $value = 0;
    $write = function () use (&$value): void {
        $value = 'x';
        $value = 5;
    };
    $write();

    return needsInt($value);
}

function returnsInTry(bool $throws): int
{
    $value = 0;
    $write = function () use (&$value, $throws): void {
        $value = 'x';
        throwing($throws);
        $value = 5;
    };
    try {
        $write();
    } catch (RuntimeException) {
        return 0;
    }

    return needsInt($value);
}

/** @param array<int> $items */
function mapped(array $items): int
{
    $value = 0;
    array_map(function (int $item) use (&$value): int {
        $value = 'x';
        $value = 5;

        return $item;
    }, $items);

    return needsInt($value);
}

function caught(bool $throws): int
{
    $value = 0;
    $write = function () use (&$value, $throws): void {
        $value = 'x';
        throwing($throws);
        $value = 5;
    };
    try {
        $write();
    } catch (RuntimeException) {
        return needsInt($value);
    }

    return 0;
}

function caughtInCallee(bool $throws): int
{
    $value = 0;
    catches(function () use (&$value, $throws): void {
        $value = 'x';
        throwing($throws);
        $value = 5;
    });

    return needsInt($value);
}
