<?php

namespace Chosenkeys;

final class Nothing
{
}

function show(Nothing $type): void
{
}

/** @param 0|1 $i
 * @param 'a'|'b' $k
 * @param array{a: int, c: int} $s
 * @param 0|1|2 $m */
function a(int $i, string $k, array $s, string $v, int $m): void
{
    $p = ['x'];
    $p[$i] = $v;
    show($p);
    $q = ['x'];
    $q[$i] .= $v;
    show($q);
    $s[$k] = 'z';
    show($s);
    $t = [];
    $t[$k] = $v;
    show($t);
    $u = ['x', 'y'];
    $u[$m] = $v;
    show($u);
    $w = ['x', 'y'];
    $w[$k] = $v;
    show($w);
    $n = ['a' => ['b' => 1]];
    $n[$k]['c'] = 1;
    show($n);
}
