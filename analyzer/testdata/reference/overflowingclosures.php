<?php

namespace OverflowingClosures;

/**
 * @template T
 *
 * @param callable(): T $callback
 *
 * @return T
 */
function result(callable $callback)
{
    return $callback();
}

/** @param callable(int): int $callback */
function applied(callable $callback): int
{
    return $callback(1);
}

final class Runner
{
    /**
     * @template T
     *
     * @param callable(): T $callback
     *
     * @return T
     */
    public function result(callable $callback)
    {
        return $callback();
    }
}

/** @param list<int> $list */
function mayBeFloat(int $a, int $b, array $list, Runner $runner): void
{
    $sum = fn () => $a + $b;
    $values = [
        $sum(),
        $sum->__invoke(),
        (function () use ($a) {
            if ($a === 1) {
                return 1;
            }

            return $a * 2;
        })(),
        (fn (): int|float => $a + 1)(),
        call_user_func($sum),
        result($sum),
        $runner->result(fn () => $a - $b),
        array_reduce($list, fn (int $carry, int $item) => $carry + $item, 0),
    ];
    foreach ($values as $value) {
        if (is_int($value)) {
            echo 1;
        }
    }
    foreach (array_map(fn (int $item) => $item + 1, $list) as $item) {
        if (is_int($item)) {
            echo 1;
        }
    }
    foreach (array_map(fn (int $item) => [$item * 2], $list) as [$item]) {
        if (is_float($item)) {
            echo 1;
        }
    }
}

/** @param list<int> $list */
function stayInteger(int $a, array $list, Runner $runner): void
{
    $one = (fn () => 1)();
    if (is_int($one)) {
        echo 1;
    }
    $cast = (fn (): int => $a + 1)();
    if (is_int($cast)) {
        echo 1;
    }
    $applied = applied(fn (int $item) => $item + 1);
    if (is_int($applied)) {
        echo 1;
    }
    $given = $runner->result(fn () => $a);
    if (is_int($given)) {
        echo 1;
    }
    foreach (array_map(fn (int $item) => $item % 2, $list) as $item) {
        if (is_int($item)) {
            echo 1;
        }
    }
    foreach (array_filter($list, fn (int $item) => $item + 1 > 2) as $item) {
        if (is_int($item)) {
            echo 1;
        }
    }
    $unused = (function () use ($a) {
        $sum = $a + 1;
        echo $sum;

        return $a;
    })();
    if (is_int($unused)) {
        echo 1;
    }
}

function returnsFloat(int $a): int|float
{
    return $a + 1;
}

function neverFloat(int $a): int|float
{
    return $a % 2;
}
