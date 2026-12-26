<?php

namespace Undeclared\PartialOperations;

final class Counter {}

function scalars(bool|float|int|string|null $any, int $by): void
{
    $sum = $any + $by;
    $difference = $any - $by;
    $product = $any * $by;
    $power = $any ** 2;
    $shifted = $any << 1;
    $masked = $any & 6;
    $joined = $any | $by;
    $negated = -$any;
    $kept = +$any;
}

function divided(bool|float|int|string|null $any, bool $by): void
{
    $half = $any / 2;
    $rest = $any % 3;
    $quotient = 6 / $by;
    $left = 6 % $by;
}

function fractions(bool|float|int|string|null $any, float $by): void
{
    $sum = $any + $by;
    $product = $by * $any;
}

/** @param numeric-string $digits */
function texts(int|string $one, null|string $other, string $digits, int $by): void
{
    $either = $one & $other;
    $number = $digits & $by;
}

function besideUnknown(mixed $any, int|string|null $by, array|int|null $rows): void
{
    $sum = $any + $rows;
    $product = $any * $by;
    $difference = $by - $any;
    $masked = $any & $by;
}

function lists(array|int $one, array|int|null $other): void
{
    $sum = $one + $other;
    $product = $one * 2;
    $difference = 1 - $one;
}

/** @param 0|2|3 $by */
function byZero(int $any, int $by): void
{
    $rest = $any % $by;
    $quotient = $any / $by;
}

function literals(): void
{
    $fruit = '12 apples' * 2;
}

/**
 * @param class-string<Counter>|null $maybe
 * @param Counter|int|string $any
 */
function created(?string $maybe, Counter|int|string $any, bool|string|null $text): void
{
    $counter = new $maybe();
    $object = new $any();
    $other = new $text();
}

function never(array $items, Counter $counter): void
{
    $product = $items * 2;
    $difference = $counter - 1;
    $fruit = 'apples' * 2;
    $quotient = 1 / 0;
}
