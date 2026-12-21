<?php

namespace Inspect\Sealed;

/** @phpstan-sealed Circle|Square|Blob */
abstract class Figure
{
}

class Circle extends Figure
{
}

final class Square extends Figure
{
}

final class Blob extends Figure
{
}

final class UnitCircle extends Circle
{
}

function split(Figure $figure): void
{
    if ($figure instanceof UnitCircle) {
        return;
    }
    $whole = $figure;
    if ($figure instanceof Circle) {
        return;
    }
    $two = $figure;
    if ($figure instanceof Square) {
        return;
    }
    $last = $figure;
}
