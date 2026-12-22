<?php
namespace Variadicproperties;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
interface V {}
final class F { public function __construct(V ...$v) { show($v); foreach ($v as $k => $x) { show($k); } } }
class U {
  /** @var list<V> */
  private array $vis = [];
  /** @param V ...$v */
  public function d1(...$v): void { show($v); $this->vis = $v; }
  /** @no-named-arguments */
  public function d2(V ...$v): void { show($v); $this->vis = $v; }
  private function d3(V ...$v): void { show($v); $this->vis = $v; }
  /** @param list<V> $v */
  public function d4(...$v): void { show($v); }
  public function d5(...$v): void { show($v); $this->li($v); $this->li(array_values($v)); foreach ($v as $k => $x) { show($k); } $this->d1(...$v); }
  /** @param list<mixed> $l */
  public function li(array $l): void {}
  public function d6(string ...$v): void { show(array_map('trim', $v)); show($v[0]); show(array_shift($v)); show($v); show(array_slice($v, 1)); show(func_get_args()); [$a, $b] = $v; }
  public function m(int $k): void {}
}
function f(string ...$v): void { show($v); $c = function (int ...$w) { show($w); }; $d = fn (int ...$w) => show($w); foreach ($v as $k => $x) { (new U)->m($k); } if ($v === []) { return; } show($v); show(count($v)); }
