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

function unhandledDigit(int $value): string
{
    return match ($value) {
        1 => 'one',
        2 => 'two',
    };
}

function caughtAround(int $value): string
{
    try {
        $name = match ($value) {
            1 => 'one',
        };
    } catch (\LogicException $e) {
        $name = 'other';
    }
    return $name;
}

enum Suit
{
    case Hearts;
    case Spades;
}

function suitName(Suit $suit): string
{
    try {
        return match ($suit) {
            Suit::Hearts => 'hearts',
            Suit::Spades => 'spades',
        };
    } catch (\UnhandledMatchError $e) {
        return 'unknown';
    }
}

function withDefault(int $value): string
{
    try {
        return match ($value) {
            1 => 'one',
            default => 'many',
        };
    } catch (\UnhandledMatchError $e) {
        return 'none';
    }
}

/** @throws \UnhandledMatchError */
function flag(bool $value): int
{
    return match ($value) {
        true => 1,
        false => 0,
    };
}
