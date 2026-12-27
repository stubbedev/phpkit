<?php

namespace Inspect\UnsettledCaptures;

/** @return array{int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string} */
function passedOnByClosure(int $steps): array
{
    $a = $b = $c = $d = $e = $f = $g = $h = $i = $j = 0;
    $pass = function () use (&$a, &$b, &$c, &$d, &$e, &$f, &$g, &$h, &$i, &$j): void {
        $j = $i;
        $i = $h;
        $h = $g;
        $g = $f;
        $f = $e;
        $e = $d;
        $d = $c;
        $c = $b;
        $b = $a;
        $a = 'new';
    };
    array_map($pass, array_fill(0, max($steps, 0), null));

    return [$a, $b, $c, $d, $e, $f, $g, $h, $i, $j];
}

/** @return list<array{int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string, int|string}> */
function passedOnByClosureThroughout(): array
{
    return [passedOnByClosure(0), passedOnByClosure(4), passedOnByClosure(12)];
}
