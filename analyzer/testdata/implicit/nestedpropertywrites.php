<?php
namespace Nestedpropertywrites;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U {
  /** @var array<int, string> */
  private array $strs = [];
  /** @var array<int, int> */
  private array $ints = [];
  /** @var array<int, array<int, int>> */
  private array $deep = [];
  /** @var array<string, string> */
  private array $ss = [];
  private function k(): int { return rand(); }
  public function f(int $i): void { $this->strs[$this->k()][$i] = 'a'; show($this->strs); }
  public function g(int $i): void { $this->strs[$i][$i] = 'a'; show($this->strs); }
  public function g2(int $i): void { $this->strs[$i][0] = 'a'; show($this->strs); }
  public function g3(int $i, string $s): void { $this->ss[$s][$i] = 'a'; show($this->ss); }
  /** @param array<int, string> $x */
  public function g4(int $i, array $x): void { $x[$i][$i] = 'a'; show($x); $x[$this->k()][$i] = 'b'; show($x); }
  public function h(int $i): void { $this->deep[$this->k()][$i] = 'a'; show($this->deep); }
  public function i(int $i): void { $this->deep[$i][$i] = 'a'; show($this->deep); }
  public function l(int $i): void { $x = [1 => 5]; $x[$this->k()][$i] = 1; show($x); }
  public function m(int $i): void { $this->ints[$this->k()] = 'a'; show($this->ints); $this->ints[$this->k()][$i] = 1; show($this->ints); }
  public function m2(int $i, int $j): void { $this->ints[$i] = 'a'; $this->ints[$j][$i] = 1; show($this->ints); }
  public function m3(int $i, int $j): void { $this->ints[$i] = 'a'; $this->ints[$j][$i] = 'b'; show($this->ints); }
  /** @return array<int, mixed> */
  public function r(): array { return [$this->ints, $this->strs, $this->deep, $this->ss]; }
}
