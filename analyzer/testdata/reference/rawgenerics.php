<?php
namespace Rawgenerics;
use function PHPStan\dumpType;
/** @template TValue = mixed
 * @template TReason = mixed */
interface PI {}
class Lazy implements PI { function buildPromise(): PI { throw new \Exception; } }
/** @template TKey of array-key
 * @template TValue
 * @template TReason */
class EP {
 /** @param iterable<TKey, TValue|PI<TValue, TReason>> $i
  * @param array{f?: callable(TValue, TKey, PI<mixed, mixed>): mixed, r?: callable(TReason, TKey, PI<mixed, mixed>): mixed, c?: int|(callable(int): int)} $c */
 function __construct($i, array $c = []) {}
}
class PR { /** @var Lazy|PI|null */ protected $p; /** @return Lazy|PI|null */ function getPromise() { return $this->p; } }
class B {
 /** @var array<array-key, PR> */ protected $requests = [];
 function s(): void {
  $o = ['f' => function ($a1, $a2) { dumpType($a1); dumpType($a2); }, 'r' => function ($b1, $b2) { dumpType($b1); dumpType($b2); }];
  $g = function () { foreach ($this->requests as $key => $item) { $p = $item instanceof PR ? $item->getPromise() : $item; dumpType($p); yield $key => $p instanceof Lazy ? $p->buildPromise() : $p; } };
  dumpType($g());
  new EP($g(), $o);
  dumpType(new EP($g(), $o));
  new EP($g(), ['f' => function ($c1, $c2) { dumpType($c1); dumpType($c2); }, 'r' => function ($d1, $d2) { dumpType($d1); dumpType($d2); }]);
 }
 /** @param \Generator<int, PI|null> $g
  * @param \Generator<int, PI> $h
  * @param list<PI<int, string>> $i */
 function t($g, $h, $i): void {
  dumpType(new EP($g)); dumpType(new EP($h)); dumpType(new EP($i));
 }
}
