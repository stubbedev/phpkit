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
/** @param array{a?: int|null, b: string|null, ...} $o
 * @param array{a?: int|null, b: string|null, ...<string, float>} $f
 * @param 'a'|'b' $k
 * @param 'a'|'z' $n */
function g(array $o, array $f, string $k, string $n): void {
    \PHPStan\dumpType($o[$k] ?? 1, $f[$k] ?? 1, $f[$n] ?? 'q');
    if (array_key_exists($k, $o)) { \PHPStan\dumpType($o[$k]); }
    if (array_key_exists($n, $f)) { \PHPStan\dumpType($f[$n]); }
}
