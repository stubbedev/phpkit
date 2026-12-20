<?php

namespace ThrowPoints;

function divide(int $value, int $divisor): int|float
{
    try {
        return $value / $divisor;
    } catch (\DivisionByZeroError $e) {
        return 0;
    }
}

/** @param int<0, 5> $divisor */
function moduloAssign(int $value, int $divisor): int
{
    try {
        $value %= $divisor;
    } catch (\ArithmeticError $e) {
    }
    return $value;
}

/** @param numeric-string $divisor */
function divideByNumericText(int $value, string $divisor): int|float
{
    try {
        return $value / $divisor;
    } catch (\Error $e) {
        return 0;
    }
}

/** @throws \DivisionByZeroError */
function ratio(int $value, int $divisor): int|float
{
    return $value / $divisor;
}

function digit(int $value): string
{
    try {
        return match ($value) {
            1 => 'one',
            2 => 'two',
        };
    } catch (\UnhandledMatchError $e) {
        return 'other';
    }
}

function sign(int $value): string
{
    try {
        return match (true) {
            $value > 0 => 'positive',
            $value < 0 => 'negative',
        };
    } catch (\Error $e) {
        return 'zero';
    }
}

/** @throws \UnhandledMatchError */
function name(string $value): string
{
    return match ($value) {
        'a' => 'first',
        'b' => 'second',
    };
}
