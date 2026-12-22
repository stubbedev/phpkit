<?php
namespace Agreed\Listkeeping;
class L {
  /** @param list<int> $a
   * @param non-negative-int $i
   * @param int $m
   * @param array<int,int> $h
   * @param non-empty-list<int> $n */
  function a(array $a, int $i, int $m, array $h, array $n): void {
    if ($i < count($a)) { $b = $a; $a[$i] = 5; \Agreed\shown($a); }
  }
  /** @param list<int> $a
   * @param non-negative-int $i */
  function a2(array $a, int $i): void {
    if ($i >= count($a)) { return; }
    $a[$i] = 5; \Agreed\shown($a);
  }
  /** @param list<int> $a
   * @param non-negative-int $i */
  function a3(array $a, int $i): void {
    if (count($a) > $i) { $a[$i] = 5; \Agreed\shown($a); }
  }
  /** @param list<int> $a
   * @param non-negative-int $i */
  function a4(array $a, int $i): void {
    if ($i < count($a) - 1) { $a[$i] = 5; \Agreed\shown($a); }
  }
  /** @param list<int> $a
   * @param non-negative-int $i */
  function a5(array $a, int $i): void {
    if ($i <= count($a) - 1) { $a[$i + 1] = 5; \Agreed\shown($a); }
  }
  /** @param list<int> $a
   * @param non-negative-int $i */
  function a6(array $a, int $i): void {
    if ($i <= count($a) - 1) { $a[1 + $i] = 5; \Agreed\shown($a); }
  }
  /** @param list<int> $a
   * @param int $i */
  function a7(array $a, int $i): void {
    if ($i < count($a)) { $a[$i] = 5; \Agreed\shown($a); }
  }
  /** @param list<int> $a
   * @param int $i */
  function a8(array $a, int $i): void { $a[0] = 5;  }
  /** @param non-empty-list<int> $a
   * @param int $i */
  function a9(array $a, int $i): void { $a[count($a) - 1] = 5; \Agreed\shown($a); }
  /** @param non-empty-list<int> $a
   * @param int $i */
  function b1(array $a, int $i): void { $a[array_key_last($a)] = 5; \Agreed\shown($a); }
  /** @param non-empty-list<int> $a
   * @param int $i */
  function b2(array $a, int $i): void { $a[array_search(5, $a, true)] = 5; \Agreed\shown($a); }
  /** @param list<int> $a
   * @param int $i */
  function b3(array $a, int $i): void { if (isset($a[$i])) { $a[$i] = 5;  } if (isset($a[3])) { $a[3] = 5;  }  }
  /** @param list<int> $a
   * @param int $i */
  function b4(array $a, int $i): void { if (array_key_exists($i, $a)) { $a[$i] = 5; \Agreed\shown($a); } $a[$i] = 6; $a[$i] = 7; \Agreed\shown($a); }
  /** @param list<list<int>> $a
   * @param int $i */
  function b5(array $a, int $i): void { foreach ($a as $k => $v) { foreach ($v as $q => $w) { $a[$k][$q] = $w + 1; } } \Agreed\shown($a); }
  /** @param list<list<int>> $a
   * @param int $i */
  function b6(array $a, int $i): void { foreach ($a as $k => $v) { $a[$k][] = 1; } \Agreed\shown($a); }
  /** @param list<array{a: int}> $a
   * @param int $i */
  function b7(array $a, int $i): void { foreach ($a as $k => $v) { $a[$k]['a'] = 1; } \Agreed\shown($a); foreach ($a as $k => $v) { $a[$k]['b'] = 1; } \Agreed\shown($a); }
  /** @var list<array{a: int}> */
  private array $p = [];
  /** @var list<int> */
  private array $q = [];
  function b8(int $i): void { foreach ($this->p as $k => $v) { $this->p[$k]['a'] = 1; $this->p[$k] = $v; } \Agreed\shown($this->p); 
    if (isset($this->q[$i])) { $this->q[$i] = 5; } $this->q[$i] = 7; foreach ($this->q as $k => $_) { $this->q[$k] = 1; }  }
  /** @param array<int, string> $c
   * @param array<string, string> $d
   * @param non-empty-array<int, string> $ne
   * @param array<string> $k
   * @param iterable<int, string> $it
   * @param array{0?: int, 1?: string} $sh */
  function sp(array $c, array $d, array $ne, array $k, iterable $it, array $sh, bool $b): void {
   \Agreed\shown([...$ne]);
   \Agreed\shown([...$c, ...$ne]);
   \Agreed\shown([...$k]);
   \Agreed\shown([...$it]);
   \Agreed\shown([...$sh]);
   
   
   \Agreed\shown(['a' => 5, ...$c]);
   \Agreed\shown(['a' => 5, ...$d]);
   \Agreed\shown([...$b ? [1, 'k' => 2] : [2, 3]]);
  }
}
