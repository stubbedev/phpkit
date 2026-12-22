<?php
namespace Iterationkinds;
use function PHPStan\dumpType;
class P { /** @var list<int> */ public array $l = [];
  /** @param list<int> $a
   * @param array<string, int> $b
   * @param list<int>|\ArrayObject<int, int> $c
   * @param array{a?: int, b?: string} $d
   * @param iterable<int> $e
   * @param list<int>|null $n */
  function f(array $a, array $b, $c, array $d, iterable $e, mixed $m, ?array $n, int|array $i): void {
    foreach ($a as $x) { dumpType($a); }
    dumpType($a);
    foreach ($b as $k => $x) { dumpType($b); } dumpType($b);
    foreach ($c as $x) { dumpType($c); } dumpType($c);
    foreach ($d as $k => $x) { dumpType($d); } dumpType($d);
    foreach ($e as $x) { dumpType($e); } dumpType($e);
    foreach ($m as $x) { dumpType($m); } dumpType($m);
    foreach ($n as $x) { dumpType($n); } dumpType($n);
    foreach ($i as $x) { dumpType($i); } dumpType($i);
    foreach ($this->l as $x) { dumpType($this->l); } dumpType($this->l);
    foreach ($a as $x) { $a[] = 1; } dumpType($a);
    foreach ($b as $k => $x) { unset($b[$k]); } dumpType($b);
    foreach ($b as $k => $x) { $b[$k] = 's'; } dumpType($b);
  }
}
