<?php

namespace App\Newest;

use function App\sink;

final readonly class Point
{
    public function __construct(public string $x, public string $y = 'y')
    {
    }
}

function wrap(string $text): string
{
    return $text . 'wrapped';
}

function newest(): void
{
    sink('piped' |> wrap(...) |> trim(...));
    $point = clone(new Point('x at first'), ['x' => 'x by clone']);
    sink($point->x);
    sink(array_first(['the first']));
    sink(array_find(['found by a call'], fn(string $each): bool => $each !== ''));
}
