<?php

namespace Sizedbranches;

use function PHPStan\dumpType;

/** @param array<string, array<int, string>> $deep
 * @param array<int, int> $n
 * @param non-empty-list<int> $l */
function u(array $deep, string $k, int $i, mixed $m, array $n, array $l): void
{
    $d = [];
    $d[$m] = 1;
    dumpType($d);
    unset($d['z']);
    dumpType($d);
    $e = [];
    $e['q'] = 1;
    $e[$m] = 1;
    dumpType($e);
    unset($e['q']);
    dumpType($e);
    $n[$i] = 4;
    dumpType($n);
    unset($n[$i]);
    dumpType($n);
    unset($l[0]);
    dumpType($l);
    if (isset($deep[$k])) {
        dumpType($deep);
        unset($deep[$k]);
        dumpType($deep);
    }
    if (isset($deep['a']['b'])) {
        dumpType($deep);
        dumpType($deep['a']);
        unset($deep['a']['b']);
        dumpType($deep);
    }
    if (! empty($deep[$k])) { dumpType($deep); }
    if ($deep[$k] !== []) { dumpType($deep); }
    if ($n[$i] === 3) { dumpType($n); }
    if (isset($n[$i])) { dumpType($n); $w = $n; dumpType($w[$i]); }
}

/** @param array{0: int, 1?: int} $o
 * @param array{int, int}|array{int} $q
 * @param list<int>|array{a: int} $r
 * @param array{0: int, 1?: int, 2?: int} $t
 * @param array{a?: int, b?: int} $v
 */
function shapes(array $o, array $q, array $r, array $t, array $v): void
{
    if (count($o) === 2) { dumpType($o); } else { dumpType($o); }
    if (count($o) === 1) { dumpType($o); } else { dumpType($o); }
    if (count($q) === 2) { dumpType($q); } else { dumpType($q); }
    if (count($r) === 1) { dumpType($r); } else { dumpType($r); }
    if (count($t) === 2) { dumpType($t); } else { dumpType($t); }
    if (count($t) >= 2) { dumpType($t); } else { dumpType($t); }
    if (count($v) === 1) { dumpType($v); } else { dumpType($v); }
    if (count($v) === 2) { dumpType($v); } else { dumpType($v); }
    if (count($r, COUNT_RECURSIVE) === 1) { dumpType($r); }
}

/** @param int<2, 4> $size
 * @param list<int> $l */
function ranged(int $size, array $l): void
{
    if (count($l) === $size) { dumpType($l); }
    if (count($l) > 1 && count($l) < 4) { dumpType($l); }
}
