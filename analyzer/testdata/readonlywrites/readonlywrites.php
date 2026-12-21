<?php

namespace ReadonlyWrites;

final class Point
{
    public function __construct(public readonly int $x)
    {
    }
}

class Base
{
    public readonly int $z;

    public function __construct()
    {
        $this->z = 1;
    }
}

class Child extends Base
{
    public function __construct()
    {
        $this->z = 2;
    }
}

final class Hidden
{
    public function __construct(private readonly int $secret)
    {
    }
}

function write(Point $p, Base $b, Hidden $h): void
{
    $p->x = 2;
    $b->z = 3;
    $h->secret = 4;
}
