<?php

namespace LastConditions;

function chained(string|int $value): int
{
    if (is_string($value)) {
        return 1;
    } elseif (is_int($value)) {
        return 2;
    }
}

function thrownAfter(string|int $value): int
{
    if (is_string($value)) {
        return 1;
    } elseif (is_int($value)) {
        return 2;
    }

    throw new \LogicException();
}

function thrownInElse(string|int $value): int
{
    if (is_string($value)) {
        return 1;
    } elseif (is_int($value)) {
        return 2;
    } else {
        throw new \LogicException();
    }
}

function single(string $value): int
{
    if (is_string($value)) {
        return 1;
    }

    throw new \LogicException();
}

function matched(string|int $value): int
{
    return match (true) {
        is_string($value) => 1,
        is_int($value) => 2,
    };
}

function asksMethod(string|\ArrayObject $value): int
{
    if (is_string($value)) {
        return 1;
    } elseif (method_exists($value, 'count')) {
        return 2;
    }

    return 3;
}

function asksFirstMethod(\ArrayObject $value): int
{
    if (method_exists($value, 'count')) {
        return 2;
    }

    return 3;
}

function overflowed(int $a, int $b): int
{
    $sum = $a + $b;
    if (is_int($sum)) {
        return $sum;
    }

    throw new \OverflowException();
}

function overflowedLater(int $a, int $b): int
{
    $sum = $a + $b;
    if (!is_int($sum)) {
        throw new \OverflowException();
    }

    return $sum;
}

function joined(string $a, string $b): int
{
    $text = $a . $b;

    return is_string($text) ? 1 : 2;
}

if (\PHP_VERSION_ID < 80000) {
    function preempted(int $value): int
    {
        return is_int($value) ? 1 : 2;
    }
}

if (\PHP_VERSION_ID < 90000) {
    function present(int $value): int
    {
        return is_int($value) ? 1 : 2;
    }
}

if (\PHP_VERSION_ID >= 90000) {
    function later(int $value): int
    {
        return is_int($value) ? 1 : 2;
    }
}
