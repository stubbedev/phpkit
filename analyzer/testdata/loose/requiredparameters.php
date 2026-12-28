<?php

namespace Loose\Requiredparameters;

/** @param callable(int=): int $maybe */
function optional(callable $maybe): void
{
    $maybe();
}

/** @param callable(int...): int $any */
function variadic(callable $any): void
{
    $any();
}

/** @param callable(int): int $one */
function required(callable $one): void
{
    $one(1);
}

function called(): void
{
    $needs = static fn(int $x): int => $x;
    $omits = static fn(int $x = 1): int => $x;
    $gathers = static fn(int ...$x): int => count($x);
    optional($needs);
    optional($omits);
    optional($gathers);
    variadic($needs);
    variadic($omits);
    variadic($gathers);
    required($needs);
    required($omits);
    required($gathers);
}
