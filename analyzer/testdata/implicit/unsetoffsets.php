<?php
namespace Unsetoffsets;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class Ct {
  /** @var array<class-string, true> */
  private array $c = [];
  /** @var non-empty-array<string, int> */
  private array $ne = ['a' => 1];
  /** @var list<int> */
  private array $l = [];
  /** @var array{a: int, b: int} */
  private array $sh = ['a' => 1, 'b' => 2];
  /** @var array<string, array<string, non-empty-list<int>>> */
  private array $deep = [];
  /** @var array<string, int>|null */
  private ?array $n = null;
  /** @var array<string, int>|\ArrayObject<string, int> */
  private $ao = [];
  /** @var array<string, int> */
  private static array $st = [];
  /** @var non-empty-array<string, int> */
  private static array $sn = ['a' => 1];
  public function a(string $abs, int $i): void {
    $this->c[$abs] = true; unset($this->c[$abs]); show($this->c);
  }
  public function b(string $abs, int $i): void { unset($this->ne[$abs]); show($this->ne); }
  public function c(string $abs, int $i): void { unset($this->l[$i]); show($this->l); }
  public function d(string $abs, int $i): void { unset($this->sh['a']); show($this->sh); }
  public function e(string $abs, int $i): void { unset($this->deep[$abs][$abs]); show($this->deep); }
  public function f(string $abs, int $i): void { unset($this->deep[$abs][$abs][$i]); show($this->deep); }
  public function g(string $abs, int $i): void { unset($this->n[$abs]); show($this->n); }
  public function h(string $abs, int $i): void { unset($this->ao[$abs]); show($this->ao); }
  public function i(string $abs, int $i): void { unset(self::$st[$abs]); show(self::$st); }
  public function j(string $abs, int $i): void { unset(self::$sn[$abs]); show(self::$sn); }
  public function k(string $abs, int $i): void { unset($this->ne['x']); show($this->ne); }
  public function l(string $abs, int $i): void { unset($this->l[0]); show($this->l); }
  public function m(Ct $o, string $abs, int $i): void { unset($o->l[0]); show($o->l); }
  public function n(Ct $o, string $abs, int $i): void { if (isset($this->st2[$abs])) { unset($this->st2[$abs]); show($this->st2); } }
  /** @var array<string, int> */
  private array $st2 = [];
  public function o(string $abs, int $i): void { unset($this->l[count($this->l) - 1]); show($this->l); }
  public function p(string $abs, int $i): void { foreach ($this->l as $k => $v) { unset($this->l[$k]); } show($this->l); }
  /** @return array<int, mixed> */
  public function r(): array { return [$this->c, $this->ne, $this->l, $this->sh, $this->deep, $this->n, $this->ao, self::$st, self::$sn]; }
}
class Un {
  /** @param array<string, array<string, int>> $a
   * @param array{a: array{b: int, c: int}, d: int} $sh
   * @param list<list<int>> $ll
   * @param array<string, int> $k */
  public function a($a, $sh, $ll, $k, string $s, string $t, int $i, $m): void {
    unset($a[$s][$t]); show($a);
    unset($a[$s]['x']); show($a);
    unset($sh['a']['b']); show($sh);
    unset($sh['a'][$t]); show($sh);
    unset($sh[$t]['c']); show($sh);
    unset($ll[$i][0]); show($ll);
    unset($ll[0][0]); show($ll);
    unset($m['a']['b']); show($m);
    unset($zz['a']);
    if (isset($k[$s])) { unset($k[$s]); show($k); show($k[$s] ?? null); }
    $x = ['a' => ['b' => 1]]; unset($x['a']['b']); show($x);
    $x = ['a' => ['b' => 1]]; unset($x['q']['b']); show($x);
    $y = ['a' => 1, 'b' => 2]; unset($y[strtolower('A')]); show($y);
  }
}
