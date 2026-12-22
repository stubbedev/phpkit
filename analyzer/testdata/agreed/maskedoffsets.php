<?php
namespace Agreed\Maskedoffsets;
/**
 * @psalm-type Values = array<string, \DateTime|\Exception> what a value can be, by what
 * @psalm-type V2 = array<string, int>
 * @phpstan-type V3 = array<string, int> trailing text
 * @phpstan-type V4 array<string, int> trailing text
 * @psalm-type Mask = int-mask<
 *     self::A,
 *     self::B,
 * >
 * @psalm-type M2 = int-mask<self::A, self::B>
 * @psalm-type M3 = int-mask<1, 2>
 * @psalm-type M4 = int-mask-of<self::*>
 */
class T {
  const A = 1; const B = 2;
  /** @param Values $a
   * @param V2 $b
   * @param V3 $c
   * @param V4 $d
   * @param Mask $e
   * @param M2 $f
   * @param M3 $g
   * @param M4 $h */
  function f($a, $b, $c, $d, $e, $f, $g, $h): void { \Agreed\shown($a); \Agreed\shown($b); \Agreed\shown($c); \Agreed\shown($d); \Agreed\shown($e); 
    \Agreed\shown($f); 
    \Agreed\shown($g); 
    \Agreed\shown($h); }
}
/** @psalm-import-type Mask from T
 * @psalm-import-type Values from T
 * @psalm-import-type V3 from T */
class U {
  /** @param array<string, Mask> $m
   * @param array{a: Mask} $n
   * @param Values $v 
   * @param V3 $w */
  function g($m, $n, $v, int $i, $w): void { \Agreed\shown($m); \Agreed\shown($n); \Agreed\shown($v);
   \Agreed\shown($w);
   (new T)->f($v, [], [], [], $m['a'], 1, 1, 1); (new T)->f($v, [], [], [], $i, 1, 1, 1);  (new T)->f($v, [], [], [], 5, 1, 1, 1);
   (new T)->f($v, [], [], [], $m['a'] & ~T::A, 1, 1, 1); (new T)->f($v, [], [], [], $m['a'] | $n['a'], $m['a'] & $n['a'], 1, 1);
   $z = 0; foreach ($m as $q) { $z |= $q; } (new T)->f($v, [], [], [], $z, 1, 1, 1);
   \Agreed\shown($z);
   \Agreed\shown($m['a'] & ~T::A);
   \Agreed\shown($m['a'] | $n['a']);
 }
}
