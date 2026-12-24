<?php
namespace Objectshapestrings;

final class Named
{
    public int $a = 0;

    public function __toString(): string { return 'named'; }
}

/**
 * @param object{a: int} $shape
 * @param object{a: int}|string $either
 */
function texts($shape, $either, Named $named): string
{
    return "shape $shape either $either named $named";
}
