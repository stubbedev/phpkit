<?php

namespace App\NewInstanceOf;

class Base
{
}

class Child extends Base
{
}

interface Marker
{
}

/** @template T */
class Box
{
    /** @param T $value */
    public function __construct(public $value)
    {
    }
}

/** @param Box<Base> $box */
function takes(Box $box): void
{
}

function built(): void
{
    $base = new Base();
    if ($base instanceof Child) {
        echo 1;
    }
    if ($base instanceof Marker) {
        echo 2;
    }
    $either = rand(0, 1) === 1 ? new Base() : new Child();
    if ($either instanceof Child) {
        echo 3;
    }
    takes(new Box(new Base()));
}

function declared(Base $base): void
{
    if ($base instanceof Child) {
        echo 4;
    }
}
