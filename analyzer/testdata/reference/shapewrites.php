<?php

namespace ShapeWrites;

/** @param object{a: int, b: ?string} $o */
function written(object $o): void
{
    $o->a = 2;
    $o->b = null;
    echo $o->a;
}

final class Pool
{
    /** @var array<string, object{available: bool}> */
    private array $items = [];

    public function release(string $key): void
    {
        $this->items[$key]->available = true;
    }
}

function plain(\stdClass $o): void
{
    $o->a = 2;
}
