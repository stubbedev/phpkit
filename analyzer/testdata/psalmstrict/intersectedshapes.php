<?php

namespace IntersectedShapes;

/** @param array{a: int}&array{b: string} $x */
function read(array $x): int
{
    if ($x['b'] === 'x') {
        return $x['b'];
    }
    return $x['a'];
}

/** @return array{a: int}&array{b: string} */
function whole(): array
{
    return ['a' => 1, 'b' => 'x'];
}

/** @return array{a: int}&array{b: string} */
function part(): array
{
    return ['a' => 1];
}

/** @param array{a: int, b?: string}&array{b: string} $x */
function required(array $x): string
{
    return $x['b'];
}

/** @param array{a: int}&array{a: string} $x */
function contradicts(array $x): mixed
{
    return $x['a'];
}

/**
 * @psalm-type A = array{a: int}
 * @psalm-type B = array{b: string}
 */
final class Aliased
{
    /** @param A&array{c: int}&B $x */
    public function sum(array $x): int
    {
        return $x['a'] + $x['c'] + strlen($x['b']);
    }
}

echo read(whole()), read(['a' => 1, 'b' => 'x']), read(['a' => 1]);
