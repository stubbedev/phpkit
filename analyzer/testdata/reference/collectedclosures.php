<?php
namespace Collectedclosures;
use function PHPStan\dumpType;
/** @template TKey of array-key
 * @template TValue */
class E {
 /** @param iterable<TKey, TValue> $i
  * @param array{f?: callable(TValue, TKey): mixed, r?: callable(int, string): bool, c?: int} $c */
 function __construct($i, array $c) {}
}
/** @param list<callable(int): void> $c */
function lst(array $c): void {}
/** @param array<string, callable(int, float): void> $c */
function map(array $c): void {}
class P {
 /** @param \Generator<string, \stdClass> $g */
 function m($g, bool $b, array $plain): void {
  $a = ['f' => function ($a1, $a2) { dumpType($a1); dumpType($a2); }, 'r' => fn ($a3, $a4) => dumpType($a3) . dumpType($a4)];
  $a['c'] = 1;
  new E($g, $a);
  $b1 = [function ($e1) { dumpType($e1); }, fn ($e2) => dumpType($e2)];
  lst($b1);
  $c1 = ['q' => function ($d1, $d2) { dumpType($d1); dumpType($d2); }];
  if ($b) { map($c1); }
  $d1 = ['q' => function ($f1) { dumpType($f1); }];
  $d1['q'](1);
  $e1 = ['q' => function ($h1) { dumpType($h1); }];
  $e1['q'](1); lst($e1);
  $f1 = ['q' => function ($i1) { dumpType($i1); }];
  $f1['q'](1); $f1['q']('a');
  $g1 = ['q' => function ($j1) { dumpType($j1); }];
  $g1['r'] = function ($j2) { dumpType($j2); };
  map($g1);
  $h1 = ['q' => ['z' => function ($k1) { dumpType($k1); }]];
  $i1 = ['q' => function ($l1) { dumpType($l1); }];
  echo count($i1);
  $j1 = ['q' => function ($m1) { dumpType($m1); }];
  foreach ($j1 as $jf) { $jf(1); }
 }
}
/** @param \Generator<string, \stdClass> $g */
function nw($g): void {
  $f = function ($a1) { dumpType($a1); };
  new W($f);
  $f2 = function ($b1) { dumpType($b1); };
  $o = new class($f2) { /** @param callable(int): void $c */ function __construct($c) {} };
}
class W { /** @param callable(int): void $c */ function __construct($c) {} }
