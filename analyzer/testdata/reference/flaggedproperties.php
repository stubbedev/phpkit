<?php

namespace FlaggedProperties;

interface I
{
}
class A
{
    public ?A $p = null;
    public ?int $n = null;

    public function self(): void
    {
        if ($this instanceof I) {
            echo 1;
        }
        echo gettype($this);
    }
}

function plain(A $a): void
{
    if ($a instanceof I) {
        echo 1;
    }
    echo gettype($a);
}

function pathFact(A $a, ?int $s): int
{
    $over = $a->p instanceof A ? [1] : [];
    if ($over !== []) {
        return $a->p === null ? 1 : 2;
    }

    return 3;
}

function pathFactAnd(A $a, ?int $s): int
{
    $over = $a->p instanceof A && $s !== null ? [1] : [];
    if ($over !== []) {
        return $a->p === null ? 1 : 2;
    }

    return 3;
}

function localFactAnd(?A $a, ?int $s): int
{
    $over = $a instanceof A && $s !== null ? [1] : [];
    if ($over !== []) {
        return $a === null ? 1 : 2;
    }

    return 3;
}

function boolFactAnd(A $a, ?int $s): int
{
    $over = $a->p instanceof A && $s !== null;
    if ($over) {
        return $a->p === null ? 1 : 2;
    }

    return 3;
}

function ifFactAnd(A $a, ?int $s): int
{
    if ($a->p instanceof A && $s !== null) {
        $over = [1];
    } else {
        $over = [];
    }
    if ($over !== []) {
        return $a->p === null ? 1 : 2;
    }

    return 3;
}
