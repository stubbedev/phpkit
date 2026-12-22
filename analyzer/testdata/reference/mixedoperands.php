<?php
namespace Mixedoperands;
use function PHPStan\dumpType;
/** @template TV */
class C {
    /** @param TV $v
     *  @param mixed $m
     *  @param TV|non-empty-array $a */
    public function r1($v, mixed $m, $a, $u): void {
      if ($v[1]) { dumpType($v); dumpType($v[0]); $v[0]->foo(); echo $v[0] / 2; }
      if ($m[1]) { dumpType($m); dumpType($m[0]); $m[0]->foo(); echo $m[0] / 2; }
      if ($a[1]) { dumpType($a); dumpType($a[0]); $a[0]->foo(); echo $a[0] / 2; }
      if (isset($m['a'])) { dumpType($m); $m['b']->foo(); $m['a']->foo(); }
      if (!$m[1]) { dumpType($m); $m[0]->foo(); }
      $m[0]->foo();
    }
}
