<?php
namespace Shapefits;
class U {
  /** @param array{a: int, b: int} $p */
  public function s($p): void {}
  /** @param array{a: int, b?: int} $p */
  public function so($p): void {}
  /** @param list<int> $p */
  public function l($p): void {}
  /** @param array{a: int, ...} $p */
  public function su($p): void {}
  /** @param array{b: int} $b
   * @param array{a?: int, b: int} $ob
   * @param array{b: int, ...} $ub
   * @param array{a: int, b: int, c: int} $abc
   * @param array{a: string, b: int} $as
   * @param array{a: int|string, b: int} $am
   * @param array<int<1, max>, int> $a1
   * @param array<int<0, 5>, int> $a05
   * @param array<int, int> $ai
   * @param array<string, int> $as2
   * @param non-empty-array<int<1, max>, int> $n1
   * @param array<int> $x
   * @param array<int|string, int> $is
   * @param array{b: int}|array{a: int, b: int} $un */
  public function t($b, $ob, $ub, $abc, $as, $am, $a1, $a05, $ai, $as2, $n1, $x, $is, $un): void {
    $this->s($b);
    $this->s($ob);
    $this->s($ub);
    $this->s($as);
    $this->s($am);
    $this->s($un);
    $this->s([]);
    $this->so($b);
    $this->so($ob);
    $this->so(['b' => 1]);
    $this->su($b);
    $this->su($ob);
    $this->su($ub);
    $this->l($a1);
    $this->l($a05);
    $this->l($ai);
    $this->l($as2);
    $this->l($n1);
    $this->l($x);
    $this->l($is);
    unset($zz['a']);
    unset($zq->a);
    unset($zu);
    unset($zr[$zs]);
  }
}
