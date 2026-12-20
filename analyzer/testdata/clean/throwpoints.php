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

/** @return array<string, mixed> */
function decoded(string $json): array
{
    try {
        $decoded = json_decode($json, true, 512, JSON_BIGINT_AS_STRING | JSON_THROW_ON_ERROR);
    } catch (\JsonException $e) {
        return [];
    }
    return is_array($decoded) ? $decoded : [];
}

function encodedWith(int $flags): string
{
    try {
        return (string) json_encode([], $flags);
    } catch (\JsonException $e) {
        return '';
    }
}

function quotient(int $value, int $divisor): int
{
    try {
        return intdiv($value, $divisor);
    } catch (\DivisionByZeroError $e) {
        return 0;
    }
}

function caller(): string|false
{
    try {
        return get_called_class();
    } catch (\Error $e) {
        return '';
    }
}

function warn(string $message): void
{
    try {
        trigger_error($message);
    } catch (\RuntimeException $e) {
    }
}

function restore(string $data): mixed
{
    try {
        return unserialize($data);
    } catch (\TypeError $e) {
        return null;
    }
}

final class Inspected
{
    public static int $count = 0;
}

function counter(): ?\ReflectionProperty
{
    try {
        return new \ReflectionProperty(Inspected::class, 'count');
    } catch (\ReflectionException $e) {
        return null;
    }
}

function parsed(string $date): ?\DateTimeImmutable
{
    try {
        return new \DateTimeImmutable($date);
    } catch (\DateMalformedStringException $e) {
        return null;
    }
}

function earlier(\DateTimeImmutable $date, \DateInterval $interval): ?\DateTimeImmutable
{
    try {
        return $date->sub($interval);
    } catch (\DateInvalidOperationException $e) {
        return null;
    }
}

function element(\DOMDocument $document, string $name): ?\DOMElement
{
    try {
        return $document->createElement($name);
    } catch (\DOMException $e) {
        return null;
    }
}

function work(): void
{
}

/** @throws \RuntimeException */
function risky(): void
{
    throw new \RuntimeException('risky');
}

function sameClause(): void
{
    try {
        work();
    } catch (\Exception | \RuntimeException $e) {
    }
}

function declaredTwice(): void
{
    try {
        risky();
    } catch (\Throwable $e) {
    } catch (\Throwable $e) {
    }
}
