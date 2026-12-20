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

/** @param array<string, int> $value */
function encode(array $value): string
{
    try {
        return (string) json_encode($value, JSON_PRETTY_PRINT);
    } catch (\JsonException $e) {
        return '';
    }
}

function decode(string $json): mixed
{
    try {
        return json_decode($json, true, 512, JSON_BIGINT_AS_STRING);
    } catch (\JsonException $e) {
        return null;
    }
}

function halves(int $value): int
{
    try {
        return intdiv($value, 2);
    } catch (\ArithmeticError $e) {
        return 0;
    }
}

function now(): int
{
    try {
        return time();
    } catch (\Exception $e) {
        return 0;
    }
}

/**
 * @param list<int> $values
 * @return list<list<int>>
 */
function pairs(array $values): array
{
    try {
        return array_chunk($values, 2);
    } catch (\ValueError $e) {
        return [];
    }
}

function newer(string $left, string $right): bool
{
    try {
        return version_compare($left, $right, '>=');
    } catch (\ValueError $e) {
        return false;
    }
}

function checked(bool $value): void
{
    try {
        assert($value);
    } catch (\AssertionError $e) {
    }
}

/**
 * @param array<string, int> $value
 * @throws \JsonException
 */
function encoded(array $value): string|false
{
    return json_encode($value);
}

final class Inspected
{
    public int $count = 0;

    public function run(): void
    {
    }
}

/**
 * @param class-string|object $class
 * @return \ReflectionClass<object>|null
 */
function reflect(string|object $class): ?\ReflectionClass
{
    try {
        return new \ReflectionClass($class);
    } catch (\ReflectionException $e) {
        return null;
    }
}

function runner(): ?\ReflectionMethod
{
    try {
        return new \ReflectionMethod(Inspected::class, 'run');
    } catch (\ReflectionException $e) {
        return null;
    }
}

function today(): ?\DateTimeImmutable
{
    try {
        return new \DateTimeImmutable();
    } catch (\Exception $e) {
        return null;
    }
}

function work(): void
{
}

function caughtTwice(): void
{
    try {
        work();
    } catch (\Exception $e) {
    } catch (\RuntimeException $e) {
    }
}

function throwableTwice(): void
{
    try {
        throw new \LogicException('logic');
    } catch (\Throwable $e) {
    } catch (\LogicException | \Throwable $e) {
    }
}

function stubbedThrows(string $data): string
{
    try {
        return hash('sha256', $data);
    } catch (\RuntimeException $e) {
        return '';
    }
}

function stubbedNamespacedThrows(): int
{
    try {
        return random_int(1, 6);
    } catch (\RuntimeException $e) {
        return 0;
    }
}

function stubbedThrowsCaught(): int
{
    try {
        return random_int(1, 6);
    } catch (\Random\RandomException $e) {
        return 0;
    }
}

function untaggedBuiltin(string $data): int
{
    try {
        return strlen($data);
    } catch (\RuntimeException $e) {
        return 0;
    }
}
