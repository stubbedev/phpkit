<?php

namespace NewFromObject;

final class Point
{
    public function __construct(public int $x)
    {
    }
}

function fromObject(Point $point): void
{
    $copy = new $point('not an int', 2, 3);
    echo $copy->x;
    new $point(1);
}

/** @param class-string<Point> $class */
function fromClassString(string $class): void
{
    $made = new $class('not an int', 2, 3);
    echo $made->x;
    new $class(1);
}
