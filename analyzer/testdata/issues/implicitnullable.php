<?php

namespace ImplicitNullable;

interface Left
{
}

interface Right
{
}

function declared(int $plain = null, ?int $nullable = null, int|null $union = null, mixed $anything = null, $untyped = null, Left&Right $both = null, int $upper = NULL, int|string $scalar = null, (Left&Right)|int $dnf = null, int $qualified = \null, int $zero = 0): void
{
}

final class Holder
{
    public function __construct(public int $promoted = null)
    {
    }

    public function method(\stdClass $object = null, self $own = null, array $list = null): void
    {
        $closure = function (int $inClosure = null): void {
        };
        $arrow = fn (string $inArrow = null): int => 1;
    }
}
