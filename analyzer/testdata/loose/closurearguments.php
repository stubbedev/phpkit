<?php
namespace Closurearguments;
class U {
  /** @var array<int, int> */
  private array $ints = [];
  /** @var array<int, int|string> */
  private array $mix = [];
  /** @var array<int, string> */
  private array $strs = [];
  /** @var array<int, array<int, int>> */
  private array $deep = [];
  private function k(): int { return rand(); }
  public function a(int $i): void { $this->ints[$this->k()][$i] = 1; }
  public function b(int $i): void { $this->ints[$i][$i] = 1; }
  public function c(int $i): void { $this->ints[$this->k()][] = 1; }
  public function d(int $i): void { $this->mix[$this->k()][$i] = 1; }
  public function e(int $i): void { $this->mix[$i][$i] = 1; }
  public function f(int $i): void { $this->strs[$this->k()][$i] = 'a'; }
  public function g(int $i): void { $this->strs[$i][$i] = 'a'; }
  public function h(int $i): void { $this->deep[$this->k()][$i] = 'a'; }
  public function i(int $i): void { $this->deep[$this->k()][$i] = 1; }
  public function j(int $i): void { $this->ints[$this->k()] = 'a'; }
  public function k2(int $i): void { $this->deep[$this->k()][$i][$i] = 1; }
  public function l(int $i): void { $x = [1 => 5]; $x[$this->k()][$i] = 1; }
  public function m(int $i): void { $this->ints[$this->k()] = 'a'; $this->ints[$this->k()][$i] = 1; }
  public function n(int $i): void { $this->ints[$i] = 'a'; $this->ints[$i][$i] = 1; }
  public function o(int $i): void { $this->ints[$this->k()][$i] = 1; $this->ints[$i][$i] = 1; }
  /** @return array<int, mixed> */
  public function r(): array { return [$this->ints, $this->mix, $this->strs, $this->deep]; }
  public function cl(\Closure $c): void {}
  public function cb(callable $c): void {}
  /** @param list<int> $l @param array{int,string} $p
   * @param non-empty-array<int> $ne */
  public function ca(array $arr, $l, $p, $ne, callable $cc, string $s, object $ob, iterable $it): void { $this->cl($arr); $this->cl([]); $this->cl($l); $this->cl($ne); $this->cl($p); $this->cl($cc);
    $this->cl($s);
    $this->cl($ob);
    $this->cl($it);
    $this->cb($arr);
    $this->cb($l);
    $this->cb($ne);
    $this->cb($it);
  }
}
class W {
  /** @param callable(int): int $c */
  public function cs($c): void {}
  /** @param callable|array<int> $c */
  public function cu($c): void {}
  /** @param callable|null $c */
  public function cn($c): void {}
  /** @param array<string> $as @param mixed $x */
  /** @param array<string|int> $asi
   * @param array<object> $ao
   * @param list<object|string> $aos
   * @param array{object, string} $sh
   * @param array{object, int} $si
   * @param list<class-string> $cs
   * @param array<mixed> $am */
  public function go($asi, $ao, $aos, $sh, $si, $cs, $am, array $arr): void {
    $this->cs($asi);
    $this->cs($ao);
    $this->cs($aos);
    $this->cs($sh);
    $this->cs($si);
    $this->cs($cs);
    $this->cs($am);
    $this->cs($arr);
    $this->cu($arr);
    $this->cu($asi);
    $this->cn($arr);
    $this->cn($am);
    $this->cn($cs);
  }
}
