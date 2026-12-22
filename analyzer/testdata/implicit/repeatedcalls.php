<?php
namespace Repeatedcalls;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U {
  /** @var array<int, int> */
  public array $ints = [];
  public int $n = 0;
  public function k(): int { return $this->n; }
  /** @phpstan-impure */
  public function imp(): int { return $this->n++; }
  /** @param array<int, int|null> $a */
  public function f(array $a, U $u): void {
    if (isset($a[$this->k()])) { show($a[$this->k()]); $this->n = 5; show($a[$this->k()]); }
    if (isset($a[$this->k()])) { $this->imp(); show($a[$this->k()]); }
    if (isset($a[$this->k()])) { $a[1] = null; show($a[$this->k()]); }
    if (isset($a[$u->k()])) { $u = new U; show($a[$u->k()]); }
    if (isset($a[$u->k()])) { $u->n = 3; show($a[$u->k()]); }
    if (isset($a[$u->k()])) { foo($u); show($a[$u->k()]); }
    if (isset($a[$u->k()])) { bar(1); show($a[$u->k()]); }
    if (isset($a[$u->imp()])) { show($a[$u->imp()]); }
    if (isset($this->ints[$u->k()])) { $u->k(); show($this->ints[$u->k()]); $u->imp(); show($this->ints); }
    if ($a[$u->k()] !== null) { show($a[$u->k()]); }
    $a[$this->k()] = 7; show($a[$this->k()]); show($a);
    $a[$this->k()] ??= 8; show($a[$this->k()]);
    if ($this->k() > 3) { $a[$this->k()] = 9; show($a[$this->k()]); }
  }
}
function foo(U $u): void { $u->n++; }
function bar(int $u): void { }
