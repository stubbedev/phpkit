<?php

namespace Features\Named;

use function PHPStan\dumpType;

class Point
{
    public function __construct(public int $x = 0, public int $y = 0, string ...$labels)
    {
        dumpType($labels);
    }

    public function move(int $dx, int $dy = 0): static
    {
        return $this;
    }

    /** @no-named-arguments */
    public function positional(int $a, int $b): void
    {
    }
}

function f(int $a, string $b = 'b', ?int $c = null): void
{
}

function variadic(int ...$n): void
{
    dumpType($n);
}

/** @param array{a: int, b: string} $shape @param array<string, int> $map @param list<int> $list */
function calls(Point $p, array $shape, array $map, array $list): void
{
    f(a: 1, c: 5);
    f(1, c: 5);
    f(b: 'x', a: 1);
    f(b: 'x');
    f(1, a: 2);
    f(a: 1, d: 5);
    f(a: 'x');
    f(...$shape);
    f(...['a' => 1, 'c' => 'x']);
    f(...['a' => 1, 'z' => 2]);
    f(...$map);
    f(...$list);
    new Point(y: 5);
    new Point(y: 'x');
    new Point(z: 'x');
    new Point(1, 2, z: 5);
    $p->move(dy: 5);
    $p->move(dy: 5, dx: 1);
    $p->positional(a: 1, b: 2);
    variadic(a: 1, b: 2);
    variadic(a: 'x');
    dumpType(json_encode(value: 1, flags: JSON_THROW_ON_ERROR));
    dumpType(in_array(needle: 1, haystack: [1, 2], strict: true));
    dumpType(array_slice(array: [1, 2, 3], offset: 1));
    strlen(str: 'a');
    f(...[1], b: 'x');
    f(...[1, 'x'], b: 'x');
    $c = fn (int $q) => $q;
    $c(q: 1);
    $c(z: 1);
}
