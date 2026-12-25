<?php

declare(strict_types=1);

namespace Reference\OverflowedTests;

final class Totals
{
    /** @var int */
    public $loose = 0;

    public int $strict = 0;

    public function steps(): string
    {
        $this->loose++;
        if (is_float($this->loose)) {
            return 'reached';
        }
        $this->strict++;
        if (is_float($this->strict)) {
            return 'never';
        }

        return 'integer';
    }
}

function added(int $a, int $b): string
{
    if (is_int($a + $b)) {
        return 'integer';
    }

    return 'reached';
}

function subtracted(int $a, int $b): string
{
    $a -= $b;
    if (is_float($a)) {
        return 'reached';
    }

    return 'integer';
}

function multiplied(int $a, int $b): int
{
    $product = $a * $b;
    if (!is_int($product)) {
        throw new \OverflowException();
    }

    return is_int($product) ? $product : 0;
}

function negated(int $a): string
{
    return is_int(-$a) ? 'integer' : 'reached';
}

function raised(int $a): string
{
    $square = $a ** 2;

    return is_int($square) ? 'integer' : 'reached';
}

function divided(int $a): string
{
    $quotient = $a / -1;

    return is_int($quotient) ? 'integer' : 'reached';
}

function incremented(int $a): string
{
    $a++;

    return is_int($a) ? 'integer' : 'reached';
}

function decremented(int $a): string
{
    return is_int(--$a) ? 'integer' : 'reached';
}

function kept(int $a): string
{
    $before = $a++;

    return is_int($before) ? 'always' : 'never';
}

function compared(int $a, int $b): string
{
    $sum = $a + $b;
    if ($sum === 9.3e18) {
        return 'reached';
    }
    if ($sum === null) {
        return 'never';
    }

    return is_string($sum) ? 'never' : 'always';
}

function searched(int $a, int $b): bool
{
    return in_array($a + $b, [9.3e18, 9.4e18], true);
}

function searchedSmall(int $a, int $b): bool
{
    return in_array($a + $b, [1.5, 2.5], true);
}

function named(int $a, int $b): string
{
    $sum = $a + $b;

    return gettype($sum) === 'double' ? 'reached' : 'integer';
}

function matched(int $a, int $b): string
{
    $sum = $a + $b;

    return match (true) {
        is_float($sum) => 'reached',
        default => 'integer',
    };
}

function switched(int $a, int $b): string
{
    switch (true) {
        case is_int($a * $b):
            return 'integer';
        default:
            return 'reached';
    }
}

function remembered(int $a, int $b): string
{
    $sum = $a + $b;
    $fits = is_int($sum);
    if ($fits) {
        return 'integer';
    }

    return 'reached';
}

function copied(int $a, int $b): string
{
    $sum = $a + $b;
    $copy = $sum;
    if (is_float($sum)) {
        return is_float($copy) ? 'reached' : 'never';
    }

    return is_int($copy) ? 'always' : 'never';
}

function joined(int $a, int $b, bool $summed, ?int $held): string
{
    $sum = $summed ? $a + $b : 0;
    if ($summed) {
        echo is_float($sum) ? 'reached' : 'integer';
    }
    $either = $held ?? $a * 2;

    return is_float($either) ? 'reached' : 'integer';
}

/** @return int */
function looped(int $i, int $times)
{
    while ($times-- > 0) {
        if (is_float($i)) {
            return 0;
        }
        $i++;
    }

    return $i;
}

/** @param int<0, 10> $small */
function bounded(int $small): string
{
    for ($i = 0; $i < 10; $i++) {
        echo is_int($i) ? 'always' : 'never';
    }
    if (is_int($small + 1)) {
        return 'always';
    }

    return 'never';
}

/** @param int<1, max> $positive */
function ranged(int $positive): string
{
    $next = $positive + 1;
    if ($next < 1) {
        return 'never';
    }
    switch ($next) {
        case 1:
            return 'never';
    }

    return is_numeric($next) ? 'always' : 'never';
}

/** @phpstan-assert-if-true positive-int $x */
function isPositive(int $x): bool
{
    return $x > 0;
}

/** @param int<1, max> $positive */
function passed(int $positive): string
{
    return isPositive($positive + 1) ? 'always' : 'never';
}

function converted(int $a, int $b): string
{
    if (!is_int((int) ($a + $b))) {
        return 'never';
    }
    if (!is_int(($a + $b) | 1)) {
        return 'never';
    }

    return is_int($a % 3) ? 'always' : 'never';
}

function taken(int $n): int
{
    return $n;
}

function returned(int $a, int $b): int
{
    $sum = $a + $b;
    $sum++;

    return taken($sum) + taken($a * $b);
}

echo -PHP_INT_MIN;

function cast(int $a, int $b): int
{
    $before = $a;
    $a += $b;

    return (int) $a + (int) $before;
}

function measured(\InflateContext $context, string $data): int
{
    $before = inflate_get_read_len($context);
    inflate_add($context, $data);

    return (int) (inflate_get_read_len($context) - $before);
}
