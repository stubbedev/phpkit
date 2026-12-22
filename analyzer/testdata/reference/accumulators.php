<?php
namespace Accumulators;
use function PHPStan\dumpType;
/** @template V */ class Col {
 /** @template I
  * @template R
  * @param callable(I|R, V): R $cb
  * @param I $initial
  * @return I|R */ function reduce(callable $cb, $initial = null) { return $initial; }
 /**
  * @template A
  * @param A $init
  * @param callable(A, V): A $cb
  * @return A
  */ function fold($init, callable $cb) { return $init; }
 /**
  * @template A
  * @param callable(A, V): A $cb
  * @param A $init
  * @return A
  */ function foldr(callable $cb, $init) { return $init; }
 /**
  * @template R
  * @param callable(R|null, V): R $cb
  * @return R|null
  */ function one(callable $cb) { return null; }
 /**
  * @template R of array<string, int>
  * @param callable(R, V): R $cb
  * @return R
  */ function bounded(callable $cb) { throw new \Exception; }
 /**
  * @template R
  * @param callable(list<R>, V): R $cb
  * @return list<R>
  */ function lst(callable $cb) { return []; }
}
/** @param Col<string> $c */
function a(Col $c): void {
 $a = $c->reduce(function (&$r, $v) { dumpType($r); $r[0] += 1; $r[1]++; dumpType($r); return $r; }, [0, 0]);
 dumpType($a);
 $b = $c->reduce(function ($r, $v) { dumpType($r); return $r; }, [0, 0]);
 dumpType($b);
 $d = $c->reduce(function ($r, $v) { dumpType($r); return $r + 1; }, 0);
 dumpType($d);
 $e = $c->reduce(function ($r, $v) { dumpType($r); return $r . $v; }, '');
 dumpType($e);
 $f = $c->reduce(function ($r, $v) { dumpType($r); $r[] = $v; return $r; }, []);
 dumpType($f);
 $g = $c->reduce(fn ($r, $v) => $r ?? $v);
 dumpType($g);
 $h = $c->reduce(fn ($r, $v) => strlen($v), null);
 dumpType($h);
 $i = $c->reduce(function ($r, $v) { dumpType($r); $r[$v] = true; return $r; }, []);
 dumpType($i);
 $j = $c->reduce(function (array $r, $v) { dumpType($r); $r[$v] = true; return $r; }, []);
 dumpType($j);
 $k = $c->reduce(function (?int $r, string $v): int { dumpType($r); return $r + 1; });
 dumpType($k);
 $l = $c->reduce(function ($r, $v) { dumpType($r); return ['n' => $v, 'p' => $r]; }, null);
 dumpType($l);
 $m = $c->reduce(function ($r, $v) { if ($v === 'x') { return $r; } return $v; }, false);
 dumpType($m);
}
/** @param Col<string> $c */
function b(Col $c): void {
 dumpType($c->fold(0, function ($r, $v) { dumpType($r); return $r + 1; }));
 dumpType($c->fold([], function ($r, $v) { dumpType($r); $r[] = $v; return $r; }));
 dumpType($c->fold('', fn ($r, $v) => $r . $v));
 dumpType($c->fold([0, 0], function (&$r, $v) { dumpType($r); $r[0] += 1; $r[1]++; return $r; }));
 dumpType($c->foldr(function ($r, $v) { dumpType($r); return $r + 1; }, 0));
 dumpType($c->foldr(function ($r, $v) { dumpType($r); $r[$v] = 1; return $r; }, []));
 dumpType($c->one(function ($r, $v) { dumpType($r); return $v; }));
 dumpType($c->one(function ($r, $v) { dumpType($r); $r[0] = $v; return $r; }));
 dumpType($c->one(function ($r, $v) { dumpType($r); return $r; }));
 dumpType($c->bounded(function ($r, $v) { dumpType($r); $r[$v] = 1; return $r; }));
 dumpType($c->lst(function ($r, $v) { dumpType($r); return $r; }));
}
/** @param list<string> $x */
function c(array $x): void {
 dumpType(array_reduce($x, function ($r, $v) { dumpType($r); return $r + 1; }, 0));
 dumpType(array_reduce($x, function ($r, $v) { dumpType($r); $r[] = $v; return $r; }, []));
 dumpType(array_reduce($x, function ($r, $v) { dumpType($r); return $r . $v; }));
 dumpType(array_reduce($x, fn ($r, $v) => max($r, strlen($v)), 0));
}
/** @template T */ class Out { /** @var T */ public $t;
 /**
  * @template Z
  * @param Col<string> $c
  * @param Z $z
  * @return Z
  */
 function own(Col $c, $z) { dumpType($c->reduce(function ($r, $v) { dumpType($r); return $r; }, $z));
  $n = $c->reduce(function ($r, $v) use ($c) { $q = $c->reduce(function ($s, $w) use ($r) { dumpType($s); return $r; }, 1); dumpType($q); return $q; }, 'a'); dumpType($n);
  return $z; }
}
