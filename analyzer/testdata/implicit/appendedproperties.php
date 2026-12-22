<?php
namespace Appendedproperties;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U {
  /** @var array<int, string> */
  private array $strs = [];
  /** @var list<string> */
  private array $l = [];
  public function a(): void { array_push($this->strs, 1); show($this->strs); }
  public function b(): void { array_unshift($this->strs, 'a'); show($this->strs); }
  public function c(): void { array_splice($this->strs, 0, 1, [1]); show($this->strs); }
  public function d(): void { array_push($this->l, 1); show($this->l); }
  public function e(): void { array_unshift($this->l, 1); show($this->l); }
  public function f(): void { array_splice($this->l, 0, 1, [1]); show($this->l); }
  public function g(): void { $this->l[] = 'x'; $this->strs[0]++; }
  public function h(): void { $x = $this->strs; array_push($x, 1); show($x); $x = $this->strs; array_unshift($x, 1);  show($x); $x = $this->strs; array_splice($x, 0, 1, [1]);  show($x); $y = $this->l; array_splice($y, 0, 1);  show($y); }
}
class W {
  /**
   * @param list<int> $l
   * @param non-empty-list<string> $n
   * @param array{a: int, 0: string, 1?: bool} $sh
   * @param array<string, int> $m
   * @param array|string $u
   * @param array{0: string, 1: bool} $t
   * @param array<int|string, bool> $r
   */
  public function a(array $l, array $n, array $sh, array $m, $u, array $t, array $r, array $any, mixed $mx): void {
    $x = $l; array_push($x, ...$n); show($x);
    $x = $l; array_push($x, ...$l); show($x);
    $x = $sh; array_push($x, 1.5); show($x);
    $x = $sh; array_unshift($x, 1.5); show($x);
    $x = $t; array_push($x, 1.5, 2); show($x);
    $x = $t; array_unshift($x, 1.5, 2); show($x);
    $x = $m; array_push($x, 1.5); show($x);
    $x = $m; array_unshift($x, 1.5); show($x);
    $x = $m; array_splice($x, 0, 1); show($x);
    $x = $m; array_splice($x, 0, 1, 'x'); show($x);
    $x = $r; array_splice($x, 0, 1, ['x']); show($x);
    $x = $any; array_push($x, 1); show($x);
    $x = $any; array_unshift($x, 1); show($x);
    $x = $any; array_splice($x, 1, 1); show($x);
    $x = $any; array_splice($x, 1, 1, $mx); show($x);
    $x = $any; array_splice($x, 1); show($x);
    $x = []; array_push($x, 1); show($x);
    $x = []; array_unshift($x, 1, 'a'); show($x);
    $x = []; array_push($x, ...$t); show($x);
    $x = $t; array_push($x, ...$l); show($x);
    $x = $t; array_unshift($x, ...$l); show($x);
    $x = $u; array_push($x, 1); show($x);
    $x = $t; array_splice($x, 0, 1); show($x);
    $x = $mx; array_push($x, 1); show($x);
    $x = $l; array_splice($x, 0); show($x);
    foreach ($l as $i) { $q[] = 1; array_unshift($q, $i); } show($q);
  }
}
