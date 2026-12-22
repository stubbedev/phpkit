<?php
namespace Mixedconditions;
use function PHPStan\dumpType;
/** @template TV */
class C {
    /** @param TV $v
     *  @param TV|array{0,0} $w */
    public function r1($v, mixed $m, $w, $u): void {
      $v[0] = 1; $v['a']->foo(); dumpType($v);
    }
    /** @param TV $v
     *  @param TV|array{0,0} $w */
    public function r2($v, mixed $m, $w, $u): void {
      $m[0] = 1; $m['a']->foo(); dumpType($m);
    }
    /** @param TV $v
     *  @param TV|array{0,0} $w */
    public function r3($v, mixed $m, $w, $u): void {
      $w[0] = 1; $w['a']->foo(); dumpType($w);
    }
    /** @param TV $v
     *  @param TV|array{0,0} $w */
    public function r4($v, mixed $m, $w, $u): void {
      $u[0] = 1; $u['a']->foo(); dumpType($u);
    }
}
