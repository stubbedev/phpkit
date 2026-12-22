<?php
namespace MixedAccumulators;
use function PHPStan\dumpType;
/** @template V */ class Col {
 /**
  * @template I
  * @template R
  * @param callable(I|R, V): R $cb
  * @param I $initial
  * @return I|R */
 function reduce(callable $cb, $initial = null) { return $initial; }
 /** @param callable $x */
 function s(callable $x, mixed $m): void {
   $z = $this->reduce(fn ($r, $i) => $r + $x($i), 0); dumpType($z);
   echo gettype($this->reduce(function ($r, $i) use ($x) { dumpType($r); $q = $r + $x($i); dumpType($q); return $q; }, 0));
   echo gettype($this->reduce(function ($r, $i) use ($m) { dumpType($r); $q = $r + $m; dumpType($q); return $q; }, 0));
   echo gettype($this->reduce(function ($r, $i) use ($m) { dumpType($r); $q = $r . $m; dumpType($q); return $q; }, 0));
   echo gettype($this->reduce(function ($r, $i) use ($m) { dumpType($r); $q = $r * $m; dumpType($q); return $q; }, 0));
   $z = $this->reduce(function ($r, $i) use ($m) { dumpType($r); return $m; }, 0); dumpType($z);
 }
}
class P { public function failed(): bool { return true; } public function output(): string { return ''; } public function self(): P { return $this; } }
/** @param Col<P> $c */
function pipe(Col $c, ?callable $o): P {
  return $c->reduce(function ($prev, $p) {
    dumpType($prev);
    if ($prev && $prev->failed()) { return $prev; }
    dumpType($prev);
    strlen($prev);
    return $p->self();
  });
}
/** @param Col<P> $c */
function pipe2(Col $c): void {
  $a = $c->reduce(function ($prev, $p) { dumpType($prev); if ($prev && $prev->failed()) { return $prev; } return $p->self(); });
  dumpType($a);
  $a->failed();
}
