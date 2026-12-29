<?php

namespace PerhapsStatic;

class Shared
{
    public static mixed $value = 1;

    public static function fill(): void
    {
        self::$value = 'filled';
    }
}

function onOnePath(bool $refers): mixed
{
    $held = 1;
    if ($refers) {
        $held = &Shared::$value;
    }
    $held = 0.5;
    Shared::fill();
    return $held;
}

/** @param list<int> $numbers */
function inLoop(array $numbers): mixed
{
    $held = 1;
    foreach ($numbers as $number) {
        $held = &Shared::$value;
    }
    $held = 0.5;
    Shared::fill();
    return $held;
}
