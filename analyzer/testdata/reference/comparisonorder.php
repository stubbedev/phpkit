<?php

namespace Comparisonorder;

function sameWay(int $a, int $b): void
{
    if ($a > $b) {
        return;
    }
    if ($a > $b) {
        echo 1;
    }
    if ($b < $a) {
        echo 2;
    }
    if ($b >= $a) {
        echo 3;
    }
}

function rewritten(int $a, int $b): void
{
    if ($a > $b) {
        return;
    }
    $b = random_int(0, 5);
    if ($a > $b) {
        echo 1;
    }
}

function either(int $a, int $b, bool $c): void
{
    if ($c) {
        if ($a > $b) {
            return;
        }
    } elseif ($a <= $b) {
        return;
    }
    if ($a > $b) {
        echo 1;
    }
}

function floats(float $a, float $b): void
{
    if ($a > $b) {
        return;
    }
    if ($b >= $a) {
        echo 1;
    }
}

function looped(int $limit): void
{
    $i = 0;
    while ($i < $limit) {
        $i += random_int(1, 2);
        if ($i < $limit) {
            echo $i;
        }
    }
}

function onMixed(mixed $m): void
{
    echo $m::$x;
    $m::$y = 1;
    echo $m::class::$z;
}

/**
 * @param (callable(int): bool)|string $either
 * @param callable $plain
 */
function tagged($either, $plain): void
{
    /** @var callable $a */
    $a = $either;
    /** @var callable(int): int $b */
    $b = $plain;
    $a();
    $b(1);
}

final class Clock
{
    public function now(): int
    {
        return time();
    }

    public function waits(int $until): void
    {
        if ($this->now() >= $until) {
            return;
        }
        if ($this->now() >= $until) {
            echo 1;
        }
    }
}
