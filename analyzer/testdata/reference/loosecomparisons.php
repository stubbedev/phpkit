<?php
namespace Loosecomparisons;
use function PHPStan\dumpType;
interface Coll extends \Traversable {}
/** @template T
 * @extends \Traversable<int, T> */
interface G extends \Traversable {}
class C {
  /** @param array|int[] $a
   * @param array|int[]|string[] $b
   * @param iterable|int[] $c
   * @param array<string>|int[] $d
   * @param array{a: int}|int[] $e
   * @param array{a: mixed}|int[] $f
   * @param Coll|int[] $g
   * @param G<int>|int[] $h
   * @param list<int|string>|int[] $i
   * @param non-empty-array|int[] $j
   * @param array<string, mixed>|int[] $k
   * @param \Traversable|int[] $l
   * @param list|int[] $m
   * @param array|C[]|null $n
   * @param array|mixed[] $o */
  function a($a, $b, $c, $d, $e, $f, $g, $h, $i, $j, $k, $l, $m, $n, $o): void {
    dumpType($a); 
    dumpType($b); 
    dumpType($c); 
    dumpType($d); 
    dumpType($e); 
    dumpType($f); 
    dumpType($g); 
    dumpType($h); 
    dumpType($i); 
    dumpType($j); 
    dumpType($k); 
    dumpType($l); 
    dumpType($m); 
    dumpType($n); 
    dumpType($o); 
  }
  /** @param array<string>|false $a
   * @param array<int>|int $b
   * @param array<int, int> $ar
   * @param array{a: int} $sh
   * @param non-empty-array<int> $ne */
  function p($a, $b, array $ar, array $sh, array $ne, int $i, string|false $sf, mixed $m, ?array $na, int|string $is): void {
    dumpType($ar + $a);
    dumpType($a + $ar);
    dumpType($a + $a);
    dumpType($a + $b);
    dumpType($b + $i);
    dumpType($ne + $a);
    dumpType($sh + $a);
    dumpType($ar + $i);
    dumpType($sf + $a);
    dumpType($m + $a);
    dumpType($na + $ar);
    dumpType($na + $a);
    dumpType($na + $na);
    dumpType($i + $a);
    dumpType($is + $b);
    dumpType($m + $m);
    dumpType($b + $m);
  }
}
