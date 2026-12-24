<?php

namespace PropertyFacts;

class P
{
    public ?string $id = null;

    public function clear(): void
    {
        $this->id = null;
    }
}

function touch(P $p): void
{
    $p->id = null;
}

function a1(P $i, string $m): int
{
    $d = $i->id !== null && $i->id !== 'x' ? 'x' : null;

    return $d !== null && $i->id === null ? 1 : 2;
}

function a2(P $i, string $m): int
{
    $d = $i->id !== null ? strrev($m) : null;

    return $d !== null && $i->id === null ? 1 : 2;
}

function a3(P $i, string $m, bool $b): int
{
    $d = $i->id !== null && $b ? strrev($m) : null;

    return $d !== null && $i->id === null ? 1 : 2;
}

function a4(P $i, bool $b): int
{
    $d = null;
    if ($i->id !== null && $i->id !== 'x') {
        $d = 'x';
    }

    return $d !== null && $i->id === null ? 1 : 2;
}

function b2(P $i, string $m): int
{
    $d = null;
    if ($i->id !== null) {
        $d = $m;
    }

    return $d !== null && $i->id === null ? 1 : 2;
}

function b3(P $i, int $m): int
{
    $d = null;
    if ($i->id !== null) {
        $d = $m + 1;
    }

    return $d !== null && $i->id === null ? 1 : 2;
}

function written(P $i, string $m): int
{
    $d = $i->id !== null ? strrev($m) : null;
    $i->id = rand(0, 1) ? 'a' : null;

    return $d !== null && $i->id === null ? 1 : 2;
}

function called(P $i, string $m): int
{
    $d = $i->id !== null ? strrev($m) : null;
    $i->clear();

    return $d !== null && $i->id === null ? 1 : 2;
}

function passed(P $i, string $m): int
{
    $d = $i->id !== null ? strrev($m) : null;
    touch($i);

    return $d !== null && $i->id === null ? 1 : 2;
}

function replaced(P $i, P $j, string $m): int
{
    $d = $i->id !== null ? strrev($m) : null;
    $i = $j;

    return $d !== null && $i->id === null ? 1 : 2;
}

function subject(P $i, ?string $m): int
{
    $d = $i->id !== null ? strrev('ab') : null;
    $d = $m;

    return $d !== null && $i->id === null ? 1 : 2;
}

class Q extends P
{
    public int $n = 0;
}

/** @param list<P> $ns */
function l1(array $ns): int
{
    $a = null;
    $b = null;
    foreach ($ns as $p) {
        if ($p instanceof Q && $p->n !== 7) {
            $a = $a === null ? $p->n : min($a, $p->n);
            $b = $b === null ? $p->n : max($b, $p->n);
        }
    }
    if ($a === null || $b === null) {
        return 1;
    }

    return $a;
}

/** @param list<int> $ns */
function l2(array $ns): int
{
    $a = null;
    $b = null;
    foreach ($ns as $n) {
        if ($n !== 7) {
            $a = $a === null ? $n : min($a, $n);
            $b = $b === null ? $n : max($b, $n);
        }
    }
    if ($a === null || $b === null) {
        return 1;
    }

    return $a;
}

/** @param list<int> $ns */
function l3(array $ns): int
{
    $a = null;
    $b = null;
    foreach ($ns as $n) {
        if ($n > 7) {
            $a = $a === null ? $n : min($a, $n);
            $b = $b === null ? $n : max($b, $n);
        } else {
            echo 1;
        }
    }
    if ($a === null || $b === null) {
        return 1;
    }

    return $a;
}
