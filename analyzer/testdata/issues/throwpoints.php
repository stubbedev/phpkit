<?php

namespace App\ThrowPoints;

/** @param positive-int $divisor */
function divideByPositive(int $value, int $divisor): int|float
{
    try {
        return $value / $divisor;
    } catch (\DivisionByZeroError $e) {
        return 0;
    }
}

function moduloByLiteral(int $value): int
{
    try {
        return $value % 3;
    } catch (\ArithmeticError $e) {
        return 0;
    }
}

function divideByFloat(int $value, float $divisor): int|float
{
    try {
        return $value / $divisor;
    } catch (\DivisionByZeroError $e) {
        return 0;
    }
}

function divideAssignNumericString(int $value): int|float
{
    try {
        $value /= '4';
    } catch (\Error $e) {
    }
    return $value;
}

/** @throws \DivisionByZeroError */
function halve(int $value): int|float
{
    return $value / 2;
}
