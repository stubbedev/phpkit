<?php

namespace FinalClassArms;

class A
{
}
final class F extends A
{
}
final class G extends A
{
}
class K
{
    /** @var F|G */
    public A $p;

    public function m(): int
    {
        return match ($this->p::class) {
            F::class => 1,
            G::class => 2,
        };
    }
}

function one(F $x): int
{
    return match ($x::class) {
        F::class => 1,
    };
}

function both(F|G $x): int
{
    return match ($x::class) {
        F::class => 1,
        G::class => 2,
    };
}

function part(F|G $x): int
{
    return match ($x::class) {
        F::class => 1,
    };
}

function called(F|G $x): int
{
    return match (get_class($x)) {
        F::class => 1,
        G::class => 2,
    };
}

/** @param class-string<F>|class-string<G> $c */
function named(string $c): int
{
    return match ($c) {
        F::class => 1,
        G::class => 2,
    };
}

function truthy(F|G $x): int
{
    return match (true) {
        $x::class === F::class => 1,
        $x::class === G::class => 2,
    };
}

function switched(F|G $x): int
{
    switch ($x::class) {
        case F::class:
            return 1;
        case G::class:
            return 2;
    }
}

function ifs(F|G $x): int
{
    if ($x::class === F::class) {
        return 1;
    }
    if ($x::class === G::class) {
        return 2;
    }
}
