<?php

namespace Nestedwrites;

final class Nothing
{
}

function show(Nothing $type): void
{
}

/** @param 'a'|'b' $k */
function a(string $k): void
{
    $n = ['a' => ['b' => 1]];
    $n[$k]['c'] = 1;
    show($n);
    $m = ['a' => ['b' => 1]];
    $m[$k]['b'] = 'x';
    show($m);
    $o = ['a' => ['b' => 1]];
    $o[$k][] = 2;
    show($o);
}
