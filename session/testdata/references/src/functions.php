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

/**
 * Not {@see total}, which would be a class, but {@see total()} and {@link sum() the sum} and @see \strlen().
 *
 * @see Carton::area() with its {@see \App\Box::$made} and {@see Size::Small}
 * @see Size::DEFAULT
 * @see \App\Box
 * @see https://example.org/Box::area()
 * @see Carton::area
 * @see Carton::nothing()
 * @see Shape::
 * @uses Room::none()
 */
function pointing(): void
{
}

class Pointing extends Carton
{
    /** Is {@see self::here()} and {@see static::area()}. */
    public function here(): void
    {
    }
}
