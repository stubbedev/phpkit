<?php

namespace App\Proof;

/**
 * @param list<int> $numbers
 */
function thrown(string $text, int $offset, int $n, array $numbers, string $encoding): void
{
    echo strpos($text, 'a', $offset);
    echo max($numbers);
    echo intdiv(10, $n);
    echo 10 % $n;
    echo str_repeat('a', $n);
    echo mb_strlen($text, $encoding);
    echo constant($text);
}

/**
 * @param non-empty-list<int> $filled
 * @param int<0, max> $times
 */
function settled(string $text, array $filled, int $times): void
{
    echo strpos($text, 'a');
    echo max($filled);
    echo str_repeat('a', $times);
    echo mb_strlen($text, 'UTF-8');
    echo hash('sha256', $text);
    echo constant('PHP_VERSION');
    echo sprintf('%s: '
        . '%s', $text, $text);
    echo random_int(1, 6);
}

function handled(int $n): int
{
    try {
        return intdiv(10, $n);
    } catch (\ArithmeticError) {
        return 0;
    }
}

/**
 * @throws \DivisionByZeroError
 */
function declared(int $n): int
{
    return 10 % $n;
}
