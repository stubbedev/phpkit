<?php

namespace Inspect\GetClass;

class Plain
{
    public function own(): void
    {
        $name = get_class($this);
        $name = get_class();
    }
}

final class Sealed
{
}

trait Shared
{
    public function shared(): void
    {
        $name = get_class($this);
    }
}

class Sharing
{
    use Shared;
}

/**
 * @template T of Plain
 * @template U
 * @param T $bounded
 * @param U $free
 * @param Plain|null $maybe
 */
function names(Plain $plain, object $any, Sealed $sealed, $bounded, $free, $maybe, mixed $unknown): void
{
    $name = get_class($plain);
    $name = get_class($any);
    $name = get_class($sealed);
    $name = get_class($bounded);
    $name = get_class($free);
    $name = get_class($maybe);
    $name = get_class($unknown);
}
