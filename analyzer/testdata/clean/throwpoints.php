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
