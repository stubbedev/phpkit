<?php

namespace App\CountedSteps;

function before(int $i): void
{
    if (--$i >= 0) {
        $kept = $i;
    } else {
        $below = $i;
    }
    if (3 < ++$i) {
        $above = $i;
    }
}

function after(int $i): void
{
    if ($i-- > 0) {
        $kept = $i;
    } else {
        $below = $i;
    }
    if ($i++ < 10) {
        $most = $i;
    }
}

/** @param list<int> $all */
function counted(array $all): void
{
    $i = count($all);
    while ($i--) {
        $index = $i;
    }
    $left = $i;
}

/** @param positive-int $i */
function decided(int $i, int $j, int $k, int $l): void
{
    if (--$i) {
        $more = $i;
    } else {
        $none = $i;
    }
    if ($j-- > 0 && ($j = -5)) {
        $written = $j;
    }
    if ($k-- > 0 && $k-- > 0) {
        $twice = $k;
    }
    if ($l-- > 0 || $l < -5) {
        $either = $l;
    } else {
        $neither = $l;
    }
}

function other(float $f, ?int $n, string $s): void
{
    if ($f-- > 0) {
        $float = $f;
    }
    if ($n-- > 0) {
        $null = $n;
    }
    if ($s++ > 0) {
        $text = $s;
    }
}
