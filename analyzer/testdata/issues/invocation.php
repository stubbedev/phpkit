<?php

namespace App\Invocation;

class Handler
{
    public function __invoke(int $value): int
    {
        return $value;
    }
}

class Plain
{
}

/**
 * @param (callable(int): int)|int $either
 * @param callable-string $named
 */
function invoke(?\Closure $maybe, Handler $handler, Plain $plain, int $number, string $text, $either, string $named): void
{
    $maybe(1);
    $handler(1);
    $plain(1);
    $number(1);
    $text(1);
    $either(1);
    $named(1);
    'strlen'('x');
}
