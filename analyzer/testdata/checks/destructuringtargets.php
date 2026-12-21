<?php
namespace Checks\DestructuringTargets;
class Obj {}
enum E { case A; }
/**
 * @template TA of array
 * @template TM
 * @template TI of int
 * @param TA $ta
 * @param TM $tm
 * @param TI $ti
 * @param mixed $em
 * @param array{int, string} $sh
 * @param iterable<int> $it
 * @param array<array<int>|int> $nested
 * @param array{a: array{int}|null, b: int} $sh2
 * @param callable-array $ca
 * @param int|string $is
 * @param list<int>|false $lf
 */
function f($ta, $tm, $ti, $em, $im, array $sh, iterable $it, array $nested, array $sh2, $ca, $is, $lf, int $i, ?array $na, string $s, Obj $o, \ArrayAccess $aa, \ArrayObject $ao, ?\ArrayObject $nao, object $ob, null $null, callable $cb, bool $b, float $f, E $e, array|Obj $ao2, \Countable&\ArrayAccess $caa): void {
    [$x] = $ta;
    [$x] = $tm;
    [$x] = $ti;
    [$x] = $em;
    [$x] = $im;
    [$x] = $sh;
    [$x] = $it;
    [$x] = $nested;
    [[$x]] = $nested;
    ['a' => [$x]] = $sh2;
    ['b' => [$x]] = $sh2;
    ['b' => list($x)] = $sh2;
    [$x] = $ca;
    [$x] = $is;
    [$x] = $lf;
    [$x] = $i;
    [$x] = $na;
    [$x] = $s;
    [$x] = $o;
    [$x] = $aa;
    [$x] = $ao;
    [$x] = $nao;
    [$x] = $ob;
    [$x] = $null;
    [$x] = $cb;
    [$x] = $b;
    [$x] = $f;
    [$x] = $e;
    [$x] = $ao2;
    [$x] = $caa;
    [$x] = $undef;
    list($x) = 5;
    list(, list($x)) = $sh;
    foreach ($nested as [$x]) {}
    foreach ([1, 2] as [$x]) {}
    [$x, [$y]] = [1, null];
}
