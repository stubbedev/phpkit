<?php

namespace CalledByNames;

function pattern(string $pattern, bool $all): int|false
{
    $match = $all ? 'preg_match_all' : 'preg_match';

    return $match($pattern, 'a');
}

function nullable(?string $text, bool $upper): string
{
    $case = $upper ? 'strtoupper' : 'strtolower';

    return $case($text);
}

function excess(string $text, bool $upper): string
{
    $case = $upper ? 'strtoupper' : 'strtolower';

    return $case($text, 1);
}

function takenByOne(int $value, bool $upper): string
{
    $case = $upper ? 'strtoupper' : 'dechex';

    return $case($value);
}

/** @param \Closure(array<string>): string|string $to */
function replaced(string|\Closure $to): ?string
{
    $replace = $to instanceof \Closure ? 'preg_replace_callback' : 'preg_replace';

    return $replace('/a/', $to, 'a');
}
