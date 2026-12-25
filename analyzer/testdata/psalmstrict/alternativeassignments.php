<?php

namespace AlternativeAssignments;

function returned(mixed $m, bool $b): bool
{
    return $b || ($x = $m);
}

function statement(mixed $m, bool $b): void
{
    $b || ($x = $m);
    $b or $y = $m;
}

function loops(mixed $m, bool $b): void
{
    while ($b || ($x = $m)) {
        echo 1;
    }
}

function repeated(mixed $m, bool $b): void
{
    for (; $b || ($x = $m);) {
        echo 1;
    }
}

function inside(mixed $m, bool $b, bool $c): void
{
    if ($c && ($b || ($x = $m))) {
        echo 1;
    }
    if (!($b || ($y = $m))) {
        echo 1;
    }
}

function leftMixed(mixed $m, bool $b, bool $c): void
{
    if ($b || is_string($x = $m)) {
        echo 1;
    }
    if ($b || $c && ($y = $m)) {
        echo 1;
    }
    echo $b || ($z = $m) === null ? 1 : 2;
}

function typed(mixed $m, bool $b, bool $c): void
{
    if ($b || ($x = $m)) {
        echo 1;
    }
    if ($b || !($y = $m) || $c) {
        echo 1;
    } elseif ($c || !is_string($z = $m)) {
        echo 2;
    }
    echo $b || ($w = $m) !== null ? 1 : 2;
}
