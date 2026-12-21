<?php

namespace Loose\IssetOffsets;

interface Shape
{
}

final class Sealed
{
}

class Open
{
}

/**
 * @param array<int, int>|Sealed $either
 */
function probe(object $object, Sealed $sealed, ?Sealed $maybe, Shape $shape, Open $open, \Closure $closure, int $number, string $text, bool $flag, $either): void
{
    var_dump(isset($object[1]), isset($sealed[1]), isset($maybe[1]), isset($shape[1]), isset($open[1]));
    var_dump(isset($closure[1]), isset($number[1]), isset($text[1]), isset($flag[1]), isset($either[1]));
    var_dump(empty($sealed[1]), $sealed[1] ?? 0, $number[1] ?? 0);
}

function drop(object $object, Sealed $sealed, int $number): void
{
    unset($object[1]);
    unset($sealed[1]);
    unset($number[1]);
}
