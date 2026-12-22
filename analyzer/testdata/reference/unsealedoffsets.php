<?php
namespace Unsealedoffsets;
/** @param array{a: int, ...<string, int>} $s
 * @param array{a: int, ...} $o
 * @param array{a: int, b?: int} $c
 * @param array{a: int, ...<string, int>}|null $n
 * @param array{...<int, string>} $w */
function f(array $s, array $o, array $c, ?array $n, array $w, string $k, int $i): void {
    echo $s['a'];
    echo $s['q'];
    echo $s[0];
    echo $s[$k];
    echo $s[$i];
    var_dump($o['q']);
    var_dump($o[$k]);
    var_dump($o[3]);
    echo $c['b'];
    echo $c[$k];
    echo $n['q'];
    echo $w['q'];
    echo $w[4];
    if (isset($s['q'])) { echo $s['q']; }
    echo $s['z'] ?? 1;
}
