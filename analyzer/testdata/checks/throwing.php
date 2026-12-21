<?php

namespace Checks\Throwing;

enum Suit: string
{
    case Hearts = 'h';
}

/**
 * @pure
 * @throws \InvalidArgumentException
 */
function parse(string $value): int
{
    if ($value === '') {
        throw new \InvalidArgumentException();
    }
    return 1;
}

/**
 * @pure
 * @throws void
 */
function quiet(string $value): int
{
    return strlen($value);
}

function discard(string $value, int $divisor): void
{
    Suit::from($value);
    Suit::from('h');
    Suit::tryFrom($value);
    intdiv(1, $divisor);
    intdiv(1, 2);
    parse($value);
    quiet($value);
    version_compare($value, $value, $value);
    str_split($value, 0);
}
