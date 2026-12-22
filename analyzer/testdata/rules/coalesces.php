<?php

namespace Rules\Coalesces;

class Box
{
    public ?int $value = null;
    public ?Box $next = null;
    public ?int $typed;
}

/**
 * @param array{a: ?int, b?: ?int} $shape
 * @param array<string, ?int> $map
 */
function coalesces(?int $n, Box $box, array $shape, array $map, ?Box $maybe): void
{
    var_dump($n ?? null);
    var_dump($box->value ?? null);
    var_dump($box->next->value ?? null);
    var_dump($box->next?->value ?? null);
    var_dump($box->typed ?? null);
    var_dump($shape['a'] ?? null);
    var_dump($shape['b'] ?? null);
    var_dump($map['b'] ?? null);
    var_dump($maybe->value ?? null);
    var_dump($maybe?->value ?? null);
    var_dump(maybe() ?? null);
    $n ??= null;
    $shape['a'] ??= null;
    var_dump($n ?? quiet());
    var_dump($n ?? loud());
    var_dump($n ?? ($x = null));
    var_dump($n ?? 1);
    $none = null;
    var_dump($n ?? $none);
}

function maybe(): ?int
{
    return rand(0, 1) === 1 ? 1 : null;
}

function quiet(): null
{
    return null;
}

function loud(): null
{
    echo 1;

    return null;
}
