<?php
namespace Inspect\Facts;

interface Sizer
{
    /** @param positive-int $size */
    public function size(int $size): int;
}

final class Box implements Sizer
{
    public function size(int $size): int
    {
        return $size;
    }

    /** @param list<int> $documented */
    public function params(int $native, array $documented, $untyped, ?int $nullable = null, string $plain = 'a'): void
    {
    }
}

/**
 * @param array{a: int, b?: int} $shape
 * @param array{a: int}|array{a: string, c: int} $union
 * @param array<string, int> $map
 */
function offsets(array $shape, array $union, array $map, string $key): void
{
    $shape['a'];
    $shape['b'];
    $union['a'];
    $union['c'];
    $map['a'];
    $map[$key];
    $local = ['x' => 1];
    $local['x'];
    $local['y'] ?? null;
}

function closures(): void
{
    array_map(fn ($inferred) => $inferred, [1]);
    array_map(fn (int $typed) => $typed, [1]);
}
