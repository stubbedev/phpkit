<?php

namespace App;

use App\Box as Carton;
use App\{Crate, Size};
use function App\total as sum;

const LIMIT = 10;

function total(Shape ...$shapes): int
{
    $sum = 0;
    foreach ($shapes as $shape) {
        $sum += $shape->area();
    }

    return min($sum, LIMIT);
}

/**
 * @param array<Crate> $crates
 * @return list<int>
 */
function areas(array $crates, $any, string $method): array
{
    $any->area();
    $any->areas();
    $box = new Carton(width: 3);
    $box->$method();
    echo $box, $box->inner?->area(), Carton::$made, Size::Small->value;
    $summed = 'App\\total';
    array_map($summed, [$box]);
    $box->inner = new \App\Box(1);
    $either = $method === 'x' ? new Room() : $box;
    $either->area();
    $name = 'area';
    $box->$name();
    [$box, 'area']();
    usort($crates, fn (Crate $a, Crate $b) => $a->Area() <=> $b->area());

    return array_map([Room::class, 'none'], [sum($box), total(...$crates), strlen('App\Box')]);
}

function sizes(): array
{
    return array_map('App\total', [new Box(1)]) + array_map(total(...), [new Box(2)]) + [Size::DEFAULT];
}
