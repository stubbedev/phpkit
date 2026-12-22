<?php
namespace Pairoffsets;
use function PHPStan\dumpType;
class O { function m(): int { return 1; } }
/** @template TV */
class C {
    /** @param TV $v
     *  @param O|TV $o */
    public function r($v, $o): void {
      $v->foo();
      $o->foo();
      $o->m();
      if (is_null($o)) { return; }
      $o->m();
      echo $v[0];
      $v[1] = 1;
    }
    /** @param TV $v */
    public function r1($v): void { $v[1] = 1; }
    /** @param TV $v */
    public function r2($v): void { $v[1] += 1; dumpType($v); }
    /** @param TV $v */
    public function r3($v): void { $v[1]++; }
    /** @param TV $v */
    public function r4($v): void { echo $v + 1; echo $v->a; echo "$v"; strlen($v); foreach ($v as $x) { echo 1; } clone $v; $v(); }
    /** @param TV|array{0,0} $v */
    public function r5($v): void { $v[1] += 1; dumpType($v); }
    /** @param TV|array{0,0} $v */
    public function r6($v): void { $v[1] = 1; dumpType($v); }
}
