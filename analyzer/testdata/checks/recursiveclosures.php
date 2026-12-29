<?php

namespace Checks\RecursiveClosures;

use Generator;
use TypeError;

function fibonacci(int $of): int
{
    $next = static function (int $n) use (&$next): int {
        return $n < 2 ? $n : $next($n - 1) + $next($n - 2);
    };

    return $next($of);
}

/** @param array<mixed> $tree */
function leaves(array $tree): int
{
    $count = static function (array $node) use (&$count): int {
        $leaves = 0;
        foreach ($node as $child) {
            $leaves += is_array($child) ? $count($child) : 1;
        }

        return $leaves;
    };

    return $count($tree);
}

/**
 * @param array<mixed> $tree
 * @return Generator<mixed>
 */
function flattened(array $tree): Generator
{
    $walk = static function (array $node) use (&$walk): Generator {
        foreach ($node as $child) {
            if (is_array($child)) {
                yield from $walk($child);
            } else {
                yield $child;
            }
        }
    };

    return $walk($tree);
}

/** @param array<mixed> $tree */
function careless(array $tree): int
{
    $count = static function (array $node) use (&$count): int {
        $leaves = 0;
        foreach ($node as $child) {
            $leaves += $count($child);
        }

        return $leaves;
    };

    return $count($tree);
}

function short(int $of): int
{
    $next = static function (int $n, int $step) use (&$next): int {
        return $n < 2 ? $n : $next($n - $step);
    };

    return $next($of, 1);
}

print(fibonacci(9) . ' ' . leaves([1, [2, 3], [[4]]]) . ' ' . iterator_count(flattened([1, [2]])));
foreach ([static fn(): int => careless([1]), static fn(): int => short(3)] as $refused) {
    try {
        print($refused());
    } catch (TypeError $error) {
        print(' ' . $error::class);
    }
}
