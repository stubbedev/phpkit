<?php

namespace PsalmStrict\EachCallee;

final class Text
{
    public function take(string $value): string
    {
        return $value;
    }
}

final class Number
{
    public function take(int $value): int
    {
        return $value;
    }
}

final class Either
{
    public function take(int|string $value): int
    {
        return (int) $value;
    }
}

function replaces(string|callable $to): ?string
{
    $replace = \is_array($to) ? 'preg_replace_callback' : 'preg_replace';

    return $replace('/a/', $to, 'b');
}

function measures(string $text, bool $upper): string
{
    $change = $upper ? 'strtoupper' : 'strrev';

    return $change($text);
}

function takes(Text|Number $taker, string $value, int|string $either): void
{
    echo $taker->take($value);
    echo $taker->take($either);
}

function fits(Text|Either $taker, string $value): void
{
    echo $taker->take($value);
}
