<?php
namespace Capturedtypes;
use function PHPStan\dumpType;
class P { }
/** @template T
 *  @param T $v
 *  @return T */
function id($v) { return $v; }
function run(P $o, int $i, bool $b): void {
  $s = [$o->t()]; $u = [$o->t(), 1]; $w = [$o->t(), $o->t()]; $k = ['a' => $o->t(), 'b' => 1];
  dumpType($s[0]);
  dumpType($u[0]);
  dumpType($u[1]);
  dumpType($w[0]);
  dumpType($k['a']);
  dumpType($s[$i]);
  $q = ['x' => $u[0]]; id($q);
  $q = ['x' => $s[0]]; id($q);
  [$l, $n] = $u;
  dumpType($l);
  [$l] = $s;
  dumpType($l);
  foreach ($s as $l) { dumpType($l); }
  foreach ($u as $l) { dumpType($l); }
  dumpType($b ? $o->t() : 1);
  dumpType($b ? 1 : $o->t());
  $g = [$b ? $o->t() : 1]; id($g);
}
