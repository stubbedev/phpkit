<?php

namespace Proof\ClosuresMade;

final class Setter
{
    public function set(): void
    {
        $GLOBALS['n'] = 'x';
    }

    public static function setStatically(): void
    {
        $GLOBALS['n'] = 'x';
    }
}

function set(): void
{
    $GLOBALS['n'] = 'x';
}

function madeOnly(mixed &$n): int
{
    $n = 1;
    $function = set(...);
    $method = (new Setter())->set(...);
    $static = Setter::setStatically(...);
    return $n;
}

function made(mixed &$n): int
{
    $n = 1;
    $function = set(...);
    $function();
    return $n;
}
