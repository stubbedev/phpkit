<?php
namespace Capturedarrays;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/** @template TK of array-key */
class EP {
  /** @param iterable<TK, int> $it
   * @param array{f?: callable(string, TK): mixed, c?: int} $cfg
   * @param (callable(int): void)|null $cb */
  public function __construct(iterable $it, array $cfg = [], ?callable $cb = null) { }
}
class U {
  /** @var list<int> */ private array $l = [];
  public function a(?int $c): void {
    $r = [];
    $o = ['f' => function ($x, $k) use (&$r) { show($x); show($k); $r[$k] = $x; }];
    if ($c !== null) { $o['c'] = $c; }
    $g = function () { foreach ($this->l as $k => $v) { yield $k => $v; } };
    (new EP($g(), $o))->foo();
    $h = function ($x) { show($x); };
    new EP([], [], $h);
    $m = function ($x) { show($x); };
    new class([], [], $m) extends EP {};
  }
}
