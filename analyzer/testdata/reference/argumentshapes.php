<?php
namespace Argumentshapes;
use function PHPStan\dumpType;
/** @template TKey of array-key
 * @template TValue */
class E {
 /** @param iterable<TKey, TValue> $i
  * @param array{f?: callable(TValue, TKey): mixed, r?: callable(int, string): bool} $c */
 function __construct($i, array $c) {}
}
/** @param array{f: callable(int): void, g?: array{h: callable(string): void}} $c */
function shape(array $c): void {}
/** @param array<string, callable(int, float): void> $c */
function map(array $c): void {}
/** @param list<callable(int): void> $c */
function lst(array $c): void {}
/** @param array{f: \Closure(int): void}|null $c */
function nul(?array $c): void {}
class P { /** @var array{f?: callable(int): void} */ public array $p = [];
 /** @return array{f: callable(int): void} */
 function r(): array { return ['f' => function ($x9) { dumpType($x9); }]; }
 /** @param \Generator<string, \stdClass> $g */
 function m($g, \Closure $any): void {
  new E($g, ['f' => function ($a1, $a2) { dumpType($a1); dumpType($a2); }, 'r' => fn ($a3, $a4) => dumpType($a3) . dumpType($a4)]);
  new E(['x' => 1], ['f' => function ($b1, $b2) { dumpType($b1); dumpType($b2); }]);
  shape(['f' => function ($c1) { dumpType($c1); }, 'g' => ['h' => function ($c2) { dumpType($c2); }]]);
  map(['q' => function ($d1, $d2) { dumpType($d1); dumpType($d2); }]);
  lst([function ($e1) { dumpType($e1); }, fn ($e2) => dumpType($e2)]);
  nul(['f' => function ($f1) { dumpType($f1); }]);
  $this->p = ['f' => function ($g1) { dumpType($g1); }];
  shape(['f' => true ? function ($h1) { dumpType($h1); } : fn ($h2) => dumpType($h2)]);
  shape(['f' => function (mixed $i1) { dumpType($i1); }] + []);
 }
}
