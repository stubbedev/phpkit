<?php

namespace StaticsReferred;

final class Kept
{
    public static int|string $shared = 1;
    public static int|string $other = 1;
}

function touch(): void
{
    Kept::$shared = 'text';
}

function referred()
{
    $x = &Kept::$shared;
    $x = 5;
    touch();
    $result = $x;
    $read = Kept::$shared;

    return [$result, $read];
}

function untouched()
{
    $x = &Kept::$other;
    $x = 5;
    touch();
    $result = $x;
    $read = Kept::$other;

    return [$result, $read];
}
