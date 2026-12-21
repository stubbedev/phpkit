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

/** @template-covariant T */
readonly class Frozen
{
    public int $amount;

    /** @param T $value */
    public function __construct(public mixed $value)
    {
        $this->amount = 1;
    }
}

/** @param Frozen<int> $f */
function freeze(Frozen $f): void
{
    $f->amount = 2;
    $f->value = 3;
}
