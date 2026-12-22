<?php
namespace Closurearrays;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/** @template TValue
 */
interface PI {}
/** @template TK of array-key
 * @template TValue
 * @template TReason */
class EP {
  /** @param iterable<TK, TValue|PI<TValue>> $it
   * @param array{f?: callable(TValue, TK): mixed, r?: callable(TReason, TK): mixed, c?: int} $cfg */
  public function __construct(iterable $it, array $cfg = []) { }
}
class U {
  private array $l = [];
  public function a(?int $c): void {
    $o = ['f' => function ($x, $k) { show($x); show($k); }, 'r' => function ($x, $k) { show($x); show($k); }];
    if ($c !== null) { $o['c'] = $c; }
    $g = function () { foreach ($this->l as $k => $v) { yield $k => $v; } };
    new EP($g(), $o);
  }
  public function b(): void {
    $o = ['f' => function ($x, $k) { show($x); show($k); }, 'r' => function ($x, $k) { show($x); show($k); }];
    new EP([], $o);
  }
  public function c(): void {
    new EP([], ['f' => function ($x, $k) { show($x); show($k); }, 'r' => function ($x, $k) { show($x); show($k); }]);
  }
  public function d(PI $raw, mixed $m, LP|PI $u): void {
    $o = ['f' => function ($x, $k) { show($x); show($k); }, 'r' => function ($x, $k) { show($x); show($k); }];
    $g = function () use ($raw) { yield 'a' => $raw; };
    new EP($g(), $o);
  }
  public function e(PI $raw, mixed $m, LP|PI $u): void {
    $o = ['f' => function ($x, $k) { show($x); show($k); }, 'r' => function ($x, $k) { show($x); show($k); }];
    new EP([$raw], $o);
  }
  /** @param PI<int> $p
   * @param iterable<int, PI<int>|string> $q */
  public function f(PI $p, iterable $q): void {
    $o = ['f' => function ($x, $k) { show($x); show($k); }, 'r' => function ($x, $k) { show($x); show($k); }];
    new EP([$p], $o);
    $o = ['f' => function ($x, $k) { show($x); show($k); }, 'r' => function ($x, $k) { show($x); show($k); }];
    new EP($q, $o);
  }
}
class LP { function b(): PI { return new class implements PI {}; } }
