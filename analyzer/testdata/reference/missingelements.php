<?php

namespace Missingelements;

final class Nothing
{
}

function show(Nothing $type): void
{
}

/** @param array<string, array{b: int}> $g
 * @param array{a?: array{b: int}} $o
 * @param array<string, list<int>> $l
 * @param array<string, array<string, int>> $m */
function a(string $k, array $g, array $o, array $l, array $m): void
{
    $g[$k]['c'] = 1;
    show($g);
    show($g[$k]);
    $o['a']['c'] = 1;
    show($o);
    $l[$k][] = 1;
    show($l);
    $m[$k]['x'] = 1;
    show($m);
    $z = $g['z']['b'];
}

/** @param array<string, array{b: int}> $g */
function b(string $k, array $g): int
{
    $g[$k]['c'] = 1;

    return $g[$k]['b'];
}
