<?php

namespace App\AbsentKeys;

/** @param array<int, string> $i
 * @param array<string, int> $s
 * @param array<int, string>|array<string, int> $u
 * @param array<'a'|'b', int> $l
 * @param array<positive-int, int> $p
 * @param list<int> $li */
function absentKeys(array $i, array $s, array $u, array $l, array $p, array $li): void {
    $t = $i['a'];
    $t = $i['1'];
    $t = $s[1];
    $t = $s['1'];
    $t = $u['a'];
    $t = $l['c'];
    $t = $p[0];
    $t = $li[-1];
    $t = $li['a'];
    $t = $i['a'] ?? 5;
    $i['a']['b'] = 1;
    $s[1]['b'] = 1;
    $l['c']['b'] = 1;
}
