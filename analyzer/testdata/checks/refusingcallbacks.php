<?php

namespace RefusingCallbacks;

function number(int $n): string
{
    return (string) $n;
}

/** @param array<string> $match */
function first(array $match): string
{
    return $match[0] ?? '';
}

final class Replacing
{
    public static function named(string $match): string
    {
        return $match;
    }

    /** @param array<string> $match */
    public static function matched(array $match): string
    {
        return $match[0] ?? '';
    }
}

function refused(string $s): void
{
    echo preg_replace_callback_array(['/a/' => 'phpversion'], $s);
    echo preg_replace_callback_array(['/a/' => 'strtolower'], $s);
    echo preg_replace_callback_array(['/a/' => 'RefusingCallbacks\number'], $s);
    echo preg_replace_callback_array(['/a/' => [Replacing::class, 'named']], $s);
    echo preg_replace_callback_array(['/a/' => 'RefusingCallbacks\first', '/b/' => fn (int $n): string => (string) $n], $s);
}

/**
 * @param callable(array<string>): string $whole
 * @param callable(array<int|string, string>): string $keyed
 */
function taken(callable $whole, callable $keyed, callable $any, string $s): void
{
    echo preg_replace_callback_array(['/a/' => $whole, '/b/' => $keyed, '/c/' => $any], $s);
    echo preg_replace_callback_array(['/a/' => 'implode', '/b/' => 'count', '/c/' => 'RefusingCallbacks\first'], $s);
    echo preg_replace_callback_array(['/a/' => [Replacing::class, 'matched'], '/b/' => [new Replacing(), 'matched']], $s);
    echo preg_replace_callback_array(['/a/' => fn (array $match): string => 'x', '/b/' => fn (): string => 'y'], $s);
    echo preg_replace_callback_array(['/a/' => fn ($match) => 'x', '/b/' => fn (array|string $match): string => 'z'], $s);
    echo preg_replace_callback_array(['/a/' => first(...)], $s);
}
