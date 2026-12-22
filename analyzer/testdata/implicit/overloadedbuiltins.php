<?php
namespace Overloadedbuiltins;
class D {
  /** @param array<int> $a
   * @param non-empty-array<int> $ne
   * @param array{} $e
   * @param array{a?: int} $o
   * @param iterable<int> $it
   * @param mixed $m
   * @param array<int>|null $n */
  public function m($a, $ne, $e, $o, $it, $m, $n, string|int $si, int $i, array $p): void {
    echo max($a) === 1;
    echo max($ne) === 1;
    echo max($e) === 1;
    echo max($o) === 1;
    echo max($it) === 1;
    echo max($m) === 1;
    echo max($n) === 1;
    echo max($si) === 1;
    echo max($i) === 1;
    echo max($p) === 1;
    echo max($i, $a) === 1;
    echo max(...$a) === 1;
    echo max(...$ne) === 1;
    echo max([]) === 1;
    echo max(value: $a) === 1;
    echo min($a) === 1;
    echo min($i) === 1;
    echo max([1, 2]) === 1;
    echo max(array_map(fn ($x) => $x, $a)) === 1;
    if ($a) { echo max($a); }
  }
  public function sl(): void {
    setlocale(\LC_CTYPE, 0);
    $x = setlocale(\LC_CTYPE, null);
    setlocale(\LC_CTYPE, $x);
    setlocale(LC_ALL, ['a', 'b']);
    setlocale(LC_ALL, 'a', 'b');
    setlocale(LC_ALL, 'a', 1);
    setlocale(LC_ALL, ['a'], 'b');
    setlocale(LC_ALL, 1.5);
    setlocale(LC_ALL, [1]);
    setlocale(LC_ALL, 'a', null);
    setlocale(LC_ALL, 'a', ['b']);
    setlocale(LC_ALL, null, 'b');
    setlocale(LC_ALL);
    setlocale('a', 'b');
  }
}
