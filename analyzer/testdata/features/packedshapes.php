<?php
namespace Packedshapes;
/** @param array{0: int, 1?: int} $p */ function one(array $p): void { echo 1; }
/** @param array{0?: int, 1?: int} $p */ function none(array $p): void { echo 1; }
/** @param array{int, int} $p */ function two(array $p): void { echo 1; }
/** @param array{a?: int} $p */ function named(array $p): void { echo 1; }
/** @param array{a?: int, b: string} $p */ function namedTwo(array $p): void { echo 1; }
/** @param array{a?: int, ...} $p */ function open(array $p): void { echo 1; }
/** @param array{a: int, ...} $p */ function openReq(array $p): void { echo 1; }
/** @param array{a: int, ...<string, int>} $p */ function openStr(array $p): void { echo 1; }
/** @param non-empty-list<int> $n
 * @param list<int> $l
 * @param non-empty-list<string> $s
 * @param array<int, int> $a
 * @param array<string, int> $m
 * @param array<string, int|string> $u
 * @param array<int|string, mixed> $x
 * @param non-empty-array<'a'|'b', int> $ab
 * @param non-empty-array<mixed> $plain */
function f(array $n, array $l, array $s, array $a, array $m, array $u, array $x, array $ab, array $plain): void {
one($n);
one($l);
one($s);
one($a);
one($x);
one($plain);
one($m);
none($n);
none($l);
none($s);
none($a);
none($m);
two($n);
two($a);
two($plain);
named($n);
named($m);
named($u);
named($x);
named($ab);
namedTwo($m);
namedTwo($u);
open($n);
open($m);
open($u);
open($x);
openReq($m);
openReq($u);
openReq($ab);
openStr($m);
openStr($u);
}
