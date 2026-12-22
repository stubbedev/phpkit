<?php
namespace Reducers;
use function PHPStan\dumpType;
/** @template TV */
class C {
    /**
     * @template TI
     * @template TR
     * @param  callable(TI|TR, TV): TR  $callback
     * @param  TI  $initial
     * @return TI|TR
     */
    public function reduce(callable $callback, $initial = null) { throw new \Exception; }
    /**
     * @template TR
     * @param  callable(TR, TV): TR  $callback
     * @return TR
     */
    public function only(callable $callback) { throw new \Exception; }
    /**
     * @template TR
     * @param  callable(TR, TV): TR  $callback
     * @param  TR  $initial
     * @return TR
     */
    public function acc(callable $callback, $initial) { throw new \Exception; }
}
/** @param C<int> $c
 *  @param C<mixed> $m */
function run(C $c, C $m): void {
  dumpType($c->reduce(function ($r, $v) { dumpType($r); return $r + $v; }, 0));
  dumpType($c->reduce(function ($r, $v) { dumpType($r); return $v; }, 0));
  dumpType($c->reduce(function ($r, $v) { dumpType($r); return $r; }, 0));
  dumpType($c->reduce(function ($r, $v) { dumpType($r); $r[0] += $v; dumpType($r); $r[1]++; return $r; }, [0, 0]));
  dumpType($c->reduce(function ($r, $v) { dumpType($r); $r[] = $v; return $r; }, []));
  dumpType($c->only(function ($r, $v) { dumpType($r); return $r; }));
  dumpType($c->only(function ($r, $v) { dumpType($r); return $v; }));
  dumpType($c->acc(function ($r, $v) { dumpType($r); $r[] = $v; return $r; }, []));
  dumpType($c->reduce(function ($r, $v) { dumpType($r); return $r . $v; }));
  dumpType($c->reduce(function (int $r, $v) { dumpType($r); return $r . $v; }, 1));
  dumpType($m->reduce(static function (&$r, $v) {
    if (rand(0, 1)) { $r[0] += $v; $r[1]++; }
    return $r; }, [0, 0]));
}
